package p84

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p78"
	"unsafe"
)

func Fn154(m *base.Module, l0 int32) {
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
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn156(m, c, 1)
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
	Fn4598(m, d)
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
	Fn4966(m, d)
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
	Fn155(m, c)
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
	Fn18598(m, d)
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
	Fn18598(m, e)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, d, A, B, h, i, C, q, j, k, l, r, s, t, n int32
	var u, o, D, v, E, F, e, G, H, I, w, J, K, L, N, O int32
	var p, P, Q, x, f, R, S, T, g, U, V, y, W, X, Y int32
	z = m.G0
	c = z - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if h != l4 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = D
c:
	m.StepsLeft = b - 1
	G = Fn173(m, d, l2, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if l2 != 0 {
		goto j
	}
	w = e
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+52))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn174(m, l0, d+48, e, w, l2, int32(uint32(J&8388608)>>23), K&805306368)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if N&16 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(O)+120))
	if p&1 != 0 {
		goto l
	}
	x = p
m:
	f = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	Fn177(m, c+16, f, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if X&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4665(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = A
	goto c
g:
	e = 0
	goto c
d:
	m.StepsLeft = b - 1
	v = Fn3245(m, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if v != 0 {
		e = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8710855, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != C {
		goto d
	}
	q = 16
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = l4 + q
	l = h + q
	r = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == t {
		goto p
	}
	o = s - t
e:
	if o != 0 {
		goto d
	}
	goto i
p:
	n = 1
	u = r - n
	if u != 0 {
		k = k + n
		l = l + n
		r = u
		goto o
	}
	o = j
	goto e
a:
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	w = I
	goto k
l:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+p)))
	x = Q
	goto m
n:
	m.StepsLeft = b - 1
	Fn4404(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn251(m *base.Module, l0 int32) {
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
	Fn4966(m, g)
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
	Fn4966(m, h)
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
	Fn4966(m, d)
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
	Fn4966(m, f)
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
	Fn4682(m, e)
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
	Fn18598(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn18598(m, h)
	a = m.M
	b = m.StepsLeft
	goto e
j:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	m.StepsLeft = b - 1
	Fn4966(m, c)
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn18598(m, f)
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
	Fn18598(m, j)
	a = m.M
	b = m.StepsLeft
g:
	goto f
	goto f
}
func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, w, l, h, x, f, y, c, i, z, A, B, n, C, o, p int32
	var D, E, F, q, r, G, H, I, g, J, j, K, L, d, k, N int32
	var O, P, s, Q, t, u, R, S, v int32
	if l2 != 0 {
		goto g
	}
	g = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	if uint32(J) <= uint32(g) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1+g<<2)))
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+64))
	L = *(*int32)(unsafe.Add(b, uint32(j)+60))
	d = L
	k = K * 24
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(d+20)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = *(*int32)(unsafe.Add(b, uint32(s)+4))
	t = int32(uint32(Q) >> 6)
	u = 1
	R = P | t&u
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(R)
	if (l4^t)&u != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn376(m, O, s, l0, 0, l3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	v = 24
	d = d + v
	k = k - v
	goto i
b:
	m.StepsLeft = a
	return
g:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	if uint32(w) <= uint32(e) {
		goto b
	}
	l = e << 2
	h = *(*int32)(unsafe.Add(b, uint32(l1+l)))
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)+64))
	f = l2 + l
	y = *(*int32)(unsafe.Add(b, uint32(h)+60))
	c = y
	i = x * 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4598(m, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn5011(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
e:
	e = e + 1
	goto j
l:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(c+20)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	C = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = int32(uint32(C) >> 6)
	p = 1
	D = B | o&p
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(D)
	if (l4^o)&p != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn376(m, A, n, l0, E, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	q = 24
	c = c + q
	i = i - q
	goto k
a:
	m.StepsLeft = a
	return
c:
	g = g + 1
	goto h
}
func Fn385(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, k, x, l, y, n, o, e, z, A, g, h, B int32
	var C, D, f, i, E, c, F, j, p, G, H, I, q, J, r, K int32
	var s, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, t, ah, ai, aj, ak, al, am int32
	_, _, _ = G, ah, al
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u&4 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l + (y|l0)<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto c
	}
	e = o + l
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l0 == z {
		goto g
	}
h:
	n = e + 12
	goto f
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f = C
	i = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn373(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak&-524297 | 8
	m.StepsLeft = b - 1
	al = Fn4597(m, d, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	goto i
c:
	g = 0
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(v) <= uint32(l0) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = w + l0<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if x != 0 {
		g = k
		goto d
	}
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A == 0 {
		g = e
		goto d
	}
	goto h
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if E == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F {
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
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aa = Fn348(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 2 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn347(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = f + (B<<1&8 ^ 24)
	i = i - 1
	goto j
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 1
	m.StepsLeft = b - 1
	ah = Fn366(m, ae, af, ag, t, t)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn371(m, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 2 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn372(m, U, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = c + 160
	J = *(*int32)(unsafe.Add(a, uint32(c)+316))
	r = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	s = Fn387(m, q, J, r, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 2 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+316))
	O = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn388(m, q, N, r, O, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p&524288 == 0 {
		goto b
	}
	G = 13689184
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = p << 8 >> 31 & j
	m.StepsLeft = b - 1
	Fn385(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = H
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn483(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn710(m, p, 8765743, c)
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
	u = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	m.StepsLeft = b - 1
	w = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	y = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	h = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4581(m, K, 8603760, 8, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+140))
	m.StepsLeft = b - 1
	Q = Fn4574(m, N, P, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8895451, 0)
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
	Fn737(m, g, d)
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
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, A, g, a8, ax, B, ad, C, a9, ay, D, ae, E, ba, af, F int32
	var ag, G, bb, az, aA, h, i, u, aB, bc, H, ah, bd, aC, aD, aE int32
	var aF, ai, aG, aj, o, p, I, aH, be, aI, aJ, aK, v, bf, bg, bh int32
	var w, e, J, bi, K, ak, L, bj, N, al, O, bk, aL, P, am, Q int32
	var bl, aM, j, k, x, bm, R, an, bn, aN, aO, aP, aQ, ao, aR, ap int32
	var q, r, S, aS, bo, aT, aU, y, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, f, T, by, aV, U, aq, V, bz, aW, W, ar, X, bA, as, Y int32
	var at, Z, bB, aX, aY, l, n, z, bC, aa, au, bD, aZ, a0, a1, a2 int32
	var av, a3, aw, s, t, ab, a4, bE, a5, a6, ac, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, d, a7 int32
	c = 0
	A = m.G0
	g = A + -64
	m.G0 = g
	if base.B2i32(l0&3 == c)|base.B2i32(l1 == c) == c {
		goto n
	}
	h = l0
	i = l1
	u = base.B2i32(l1 != c)
f:
	if u == 0 {
		goto i
	}
	aB = 0
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(aB == bc)|base.B2i32(uint32(i) < 4) == aB {
		goto o
	}
	aG = h
	aj = i
p:
	if aj == 0 {
		goto i
	}
	o = aG
	p = aj
c:
	I = o
	aH = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if 0 == be {
		goto r
	}
	aI = 1
	aJ = aH - aI
	if aJ != 0 {
		I = I + aI
		aH = aJ
		goto q
	}
i:
	aK = 0
s:
	if aK != 0 {
		goto t
	}
	if uint32(l1) < 2 {
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bh != 91 {
		goto j
	}
	w = l0 + 1
	e = l1 - 2
	J = 0
	if base.B2i32(w&3 == J)|base.B2i32(e == J) == J {
		goto u
	}
	j = w
	k = e
	x = base.B2i32(e != J)
g:
	if x == 0 {
		goto k
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(93 == bm)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	aR = j
	ap = k
w:
	if ap == 0 {
		goto k
	}
	q = aR
	r = ap
d:
	S = q
	aS = r
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if 93 == bo {
		goto y
	}
	aT = 1
	aU = aS - aT
	if aU != 0 {
		S = S + aT
		aS = aU
		goto x
	}
k:
	y = 0
z:
	if y != 0 {
		goto A
	}
B:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = l0
	m.StepsLeft = a - 1
	bq = Fn4482(m, 0, 8933243, g)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bq
	d = c
a:
	m.G0 = g - -64
	m.StepsLeft = a
	return d
n:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if a8 == 0 {
		goto C
	}
	ax = 1
	B = l1 - ax
	ad = 0
	C = l0 + ax
	if base.B2i32(C&3 == ad)|base.B2i32(B == ad) != 0 {
		h = C
		i = B
		u = base.B2i32(B != ad)
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a9 == 0 {
		o = C
		p = B
		goto c
	}
	ay = 2
	D = l1 - ay
	ae = 0
	E = l0 + ay
	if base.B2i32(E&3 == ae)|base.B2i32(D == ae) != 0 {
		h = E
		i = D
		u = base.B2i32(D != ae)
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ba == 0 {
		o = E
		p = D
		goto c
	}
	af = 3
	F = l1 - af
	ag = 0
	G = l0 + af
	if base.B2i32(G&af == ag)|base.B2i32(F == ag) != 0 {
		h = G
		i = F
		u = base.B2i32(F != ag)
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == 0 {
		o = G
		p = F
		goto c
	}
	az = 4
	aA = l1 - az
	h = l0 + az
	i = aA
	u = base.B2i32(aA != 0)
	goto f
C:
	o = l0
	p = l1
	goto c
o:
	H = h
	ah = i
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = *(*int32)(unsafe.Add(b, uint32(H)))
	aC = bd ^ 0
	aD = -2139062144
	if (16843008-aC|aC)&aD != aD {
		o = H
		p = ah
		goto c
	}
	aE = 4
	aF = H + aE
	ai = ah - aE
	if 3 < uint32(ai) {
		H = aF
		ah = ai
		goto D
	}
	aG = aF
	aj = ai
	goto p
r:
	aK = I
	goto s
t:
	m.StepsLeft = a - 1
	v = Fn4994(m)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 171798691840
		*(*int64)(unsafe.Add(b, uint32(v))) = 94489280513
		base.MemoryCopy(m, v+16, int32(8491388), int32(40))
		*(*int32)(unsafe.Add(b, uint32(l4))) = v
		bg = 0
		*(*uint8)(unsafe.Add(b, uint32(v)+56)) = uint8(bg)
		d = c
		goto a
	}
b:
	m.StepsLeft = a
	return 0
j:
	if l1 == 0 {
		goto l
	}
	f = l1 - 1
	T = 0
	if base.B2i32(l0&3 == T)|base.B2i32(f == T) == T {
		goto E
	}
	l = l0
	n = f
	z = base.B2i32(f != T)
h:
	if z == 0 {
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(58 == bC)|base.B2i32(uint32(n) < 4) == 0 {
		goto F
	}
	a3 = l
	aw = n
G:
	if aw == 0 {
		goto m
	}
	s = a3
	t = aw
e:
	ab = s
	a4 = t
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if 58 == bE {
		goto I
	}
	a5 = 1
	a6 = a4 - a5
	if a6 != 0 {
		ab = ab + a5
		a4 = a6
		goto H
	}
m:
	ac = 0
J:
	if ac == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	bF = Fn817(m, ac+1, l2)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if bF == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	bJ = Fn5024(m, l0, ac-l0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	d = bJ
	goto a
L:
	m.StepsLeft = a - 1
	bs = Fn817(m, y+2, l2)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	bw = Fn5024(m, w, y+(l0^-1))
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	d = bw
	goto a
u:
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bi == 93 {
		goto N
	}
	K = e - 1
	ak = 0
	L = l0 + 2
	if base.B2i32(L&3 == ak)|base.B2i32(K == ak) != 0 {
		j = L
		k = K
		x = base.B2i32(K != ak)
		goto g
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bj == 93 {
		q = L
		r = K
		goto d
	}
	N = e - 2
	al = 0
	a7 = 3
	O = l0 + a7
	if base.B2i32(O&a7 == al)|base.B2i32(N == al) != 0 {
		j = O
		k = N
		x = base.B2i32(N != al)
		goto g
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bk == 93 {
		q = O
		r = N
		goto d
	}
	aL = 3
	P = e - aL
	am = 0
	Q = l0 + 4
	if base.B2i32(Q&aL == am)|base.B2i32(P == am) != 0 {
		j = Q
		k = P
		x = base.B2i32(P != am)
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bl == 93 {
		q = Q
		r = P
		goto d
	}
	aM = e - 4
	j = l0 + 5
	k = aM
	x = base.B2i32(aM != 0)
	goto g
N:
	q = w
	r = e
	goto d
v:
	R = j
	an = k
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = *(*int32)(unsafe.Add(b, uint32(R)))
	aN = bn ^ 1566399837
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		q = R
		r = an
		goto d
	}
	aP = 4
	aQ = R + aP
	ao = an - aP
	if 3 < uint32(ao) {
		R = aQ
		an = ao
		goto O
	}
	aR = aQ
	ap = ao
	goto w
y:
	y = S
	goto z
A:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(y)+1)))
	if bp == 58 {
		goto L
	}
	goto B
M:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = l0
	m.StepsLeft = a - 1
	bu = Fn4482(m, 0, 8933177, A+-48)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bu
	d = c
	goto a
l:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = l0
	m.StepsLeft = a - 1
	bL = Fn4482(m, 0, 8933214, A+-32)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bL
	d = c
	goto a
E:
	by = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if by == 58 {
		goto P
	}
	aV = 1
	U = f - aV
	aq = 0
	V = l0 + aV
	if base.B2i32(V&3 == aq)|base.B2i32(U == aq) != 0 {
		l = V
		n = U
		z = base.B2i32(U != aq)
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bz == 58 {
		s = V
		t = U
		goto e
	}
	aW = 2
	W = f - aW
	ar = 0
	X = l0 + aW
	if base.B2i32(X&3 == ar)|base.B2i32(W == ar) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ar)
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if bA == 58 {
		s = X
		t = W
		goto e
	}
	as = 3
	Y = f - as
	at = 0
	Z = l0 + as
	if base.B2i32(Z&as == at)|base.B2i32(Y == at) != 0 {
		l = Z
		n = Y
		z = base.B2i32(Y != at)
		goto h
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bB == 58 {
		s = Z
		t = Y
		goto e
	}
	aX = 4
	aY = f - aX
	l = l0 + aX
	n = aY
	z = base.B2i32(aY != 0)
	goto h
P:
	s = l0
	t = f
	goto e
F:
	aa = l
	au = n
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = *(*int32)(unsafe.Add(b, uint32(aa)))
	aZ = bD ^ 976894522
	a0 = -2139062144
	if (16843008-aZ|aZ)&a0 != a0 {
		s = aa
		t = au
		goto e
	}
	a1 = 4
	a2 = aa + a1
	av = au - a1
	if 3 < uint32(av) {
		aa = a2
		au = av
		goto Q
	}
	a3 = a2
	aw = av
	goto G
I:
	ac = ab
	goto J
K:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+48)) = l0
	m.StepsLeft = a - 1
	bH = Fn4482(m, 0, 8933177, A+-16)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bH
	d = c
	goto a
}
func Fn1148(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, j, t, u, k, v, w, l, x, y, z, A, h, B int32
	var C, n, d, e, D, o, E, F, G, p, f, g, H, q, I, i int32
	var J, K int32
	var L int64
	_, _, _ = v, z, J
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn1109(m, 8417243, 13, s, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if u&64 != 0 {
		goto c
	}
	k = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	v = Fn4579(m, l1, 8650164, 4, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+212))
	if x != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = 6
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(l)+216))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	z = Fn4579(m, l1, 8660432, 13, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+216))
	switch B - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
j:
	m.StepsLeft = b - 1
	J = Fn4579(m, l1, 8667785, 8, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	f = Fn18585(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5014(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if f != 0 {
		goto k
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(I)
	i = g
	goto b
g:
	L = int64(*(*int32)(unsafe.Add(a, uint32(h)+56)))
	m.StepsLeft = b - 1
	F = Fn1150(m, L)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+64))
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	d = Fn18585(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5014(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto m
	}
n:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(E)
	i = e
	goto b
m:
	base.MemoryCopy(m, o, n, d)
	goto n
k:
	base.MemoryCopy(m, q, p, f)
	goto l
}
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var d, u, v, w, x, f, r, J, j, y, K, k, z, A, B, C int32
	var g, s, L, l, D, N, n, o, h, E, F, G, H, i, t, O int32
	var p, I, P, q, b, c int32
	d = -1
	switch l1 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		o = 127
		h = 9544880
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8, 9, 10:
		goto n
	case 11, 12:
		goto o
	default:
		c = d
	}
b:
	m.StepsLeft = a
	return c
a:
	*(*int32)(unsafe.Add(e, uint32(l2))) = b
	c = 0
	goto b
n:
	if 93 < uint32(l0-32) {
		c = d
		goto b
	}
	b = l0
	goto a
o:
	if l0 == 92 {
		c = d
		goto b
	}
	if 4294967202 <= uint32(l0-126) {
		b = l0
		goto a
	}
	c = d
	goto b
c:
	if uint32(l0) < 128 {
		b = l0
		goto a
	}
	E = 0
	if 65535 < uint32(l0) {
		q = E
		goto d
	}
	F = h
	G = h + o<<2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 4
	i = F
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(H) < uint32(i) {
		q = E
		goto d
	}
	t = 2
	O = base.I32_div_s((H-i)>>(uint(t)%32), t)
	p = i + O<<(uint(t)%32)
	I = int32(*(*uint16)(unsafe.Add(e, uint32(p))))
	if l0 < I {
		F = i
		G = p
		goto p
	}
	if uint32(I) < uint32(l0) {
		goto r
	}
	P = int32(*(*uint8)(unsafe.Add(e, uint32(p)+2)))
	q = P
d:
	if q != 0 {
		b = q
		goto a
	}
	c = d
	goto b
k:
	o = 128
	h = 9545904
	goto c
m:
	o = 128
	h = 9545392
	goto c
l:
	if l0 == 127 {
		c = d
		goto b
	}
	o = 128
	h = 9544368
	goto c
h:
	if base.B2i32(uint32(l0) < 128)|base.B2i32(uint32(l0-160) < 96) != 0 {
		b = l0
		goto a
	}
	z = 0
	if 65535 < uint32(l0) {
		n = z
		goto e
	}
	A = 9544256
	B = 9544364
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = B - 4
	g = A
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(C) < uint32(g) {
		n = z
		goto e
	}
	s = 2
	L = base.I32_div_s((C-g)>>(uint(s)%32), s)
	l = g + L<<(uint(s)%32)
	D = int32(*(*uint16)(unsafe.Add(e, uint32(l))))
	if l0 < D {
		A = g
		B = l
		goto s
	}
	if uint32(D) < uint32(l0) {
		goto u
	}
	N = int32(*(*uint8)(unsafe.Add(e, uint32(l)+2)))
	n = N
e:
	if n != 0 {
		b = n
		goto a
	}
	c = d
	goto b
i:
	if base.B2i32(uint32(l0) < 164)|base.B2i32(uint32(l0-191) < 65) != 0 {
		b = l0
		goto a
	}
	u = 0
	if 65535 < uint32(l0) {
		k = u
		goto f
	}
	v = 9544144
	w = 9544252
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w - 4
	f = v
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(x) < uint32(f) {
		k = u
		goto f
	}
	r = 2
	J = base.I32_div_s((x-f)>>(uint(r)%32), r)
	j = f + J<<(uint(r)%32)
	y = int32(*(*uint16)(unsafe.Add(e, uint32(j))))
	if l0 < y {
		v = f
		w = j
		goto v
	}
	if uint32(y) < uint32(l0) {
		goto x
	}
	K = int32(*(*uint8)(unsafe.Add(e, uint32(j)+2)))
	k = K
f:
	if k != 0 {
		b = k
		goto a
	}
	c = d
	goto b
j:
	if base.B2i32(l0 == 173)|base.B2i32(uint32(l0) < 161) != 0 {
		b = l0
		goto a
	}
	if l0 == 8470 {
		goto y
	}
	if l0 == 167 {
		goto z
	}
	if base.B2i32(l0 == 1037)|base.B2i32(94 < uint32(l0-1025))|(base.B2i32(l0 == 1104)|base.B2i32(l0 == 1117)) != 0 {
		c = d
		goto b
	}
	b = l0 - 864
	goto a
g:
	if uint32(l0) <= 255 {
		b = l0
		goto a
	}
	c = d
	goto b
y:
	b = 240
	goto a
z:
	b = 253
	goto a
x:
	f = j + 4
	goto w
u:
	g = l + 4
	goto t
r:
	i = p + 4
	goto q
}
func Fn1571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, q, l, r, n, e, o, h, s, t, u, c, f, p, i, v int32
	var w, x, j, d, A, B, C, D, g, E, y, F, k int32
	z = m.G0
	q = z - 256
	m.G0 = q
	l = l0 + 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = l + r
	if l1&1 == 0 {
		c = l
		goto a
	}
	e = l
	o = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto g
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if 32 < uint32(h) {
		c = e
		goto a
	}
	if h&59 == 9 {
		goto c
	}
	s = h - 10
	if int32(1)<<(uint(s)%32)&4194311 != 0 {
		goto h
	}
	t = 0
i:
	if t != 0 {
		goto c
	}
	if h != 0 {
		c = e
		goto a
	}
c:
	u = 1
	e = e + u
	o = o - u
	goto f
a:
	if l1&2 == 0 {
		j = n
		goto d
	}
	f = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == c {
		goto j
	}
	p = f - 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if uint32(i) <= 32 {
		goto k
	}
l:
	j = f
d:
	d = j - c
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == A {
		goto m
	}
	if j == c {
		goto n
	}
	m.StepsLeft = a - 1
	g = Fn5014(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if d != 0 {
		goto p
	}
q:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(F)
	k = g
b:
	m.G0 = q + 256
	m.StepsLeft = a
	return k
g:
	c = n
	goto a
h:
	t = base.B2i32(uint32(s) <= 22)
	goto i
j:
	j = c
	goto d
k:
	if i&59 == 9 {
		f = p
		goto e
	}
	v = 0
	w = i - 10
	if int32(1)<<(uint(w)%32)&4194311 != 0 {
		goto r
	}
	x = v
s:
	if base.B2i32(i == v)|x != 0 {
		f = p
		goto e
	}
	goto l
r:
	x = base.B2i32(uint32(w) <= 22)
	goto s
m:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if B&64 != 0 {
		k = l0
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = C + 1
	k = l0
	goto b
n:
	D = *(*int32)(unsafe.Add(b, _consts[5]))
	k = D
	goto b
o:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, y, c, d)
	goto q
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[6]))))
	c = base.I32_extend8_s(a2)
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(a1)+uint32(_consts[7]))))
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
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[7]))))
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+uint32(_consts[6]))))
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
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(co)+uint32(_consts[7]))))
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(ac+i))))
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(cq)+uint32(_consts[7]))))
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
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn703(m, e, 1)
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
	Fn678(m, 1, 4, e)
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
	Fn4682(m, G)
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
	y = Fn703(m, b, 2)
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
	Fn678(m, 2, 4, b)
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
	Fn4682(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1648(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn690(m, i, o)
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
	Fn673(m, r, q, 0, t, s)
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
	c = Fn5014(m, g&-8+24)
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
	Fn672(m, l, l)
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
func Fn1689(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, c, z, i, A, j, d, B, e, C, D, k, E, F, f int32
	var G, l, n, H, I, J, g, o, K, p, L, N, O, P, q, Q int32
	var R, S, r, T, s, t, u, v, w, x, U int32
	var V int64
	h = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-12)))
	B = *(*int32)(unsafe.Add(a, uint32(j-16)))
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 4 {
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	E = Fn697(m, e, c+28, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		s = e
		t = k
		goto c
	}
h:
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto i
	}
	n = 2
	m.StepsLeft = b - 1
	H = Fn697(m, f, c+24, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		s = f
		t = n
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = J
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g < o {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(B)+8))
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if p != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c+8, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = q + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_convert_i64_u(int64(uint64(V)>>1)), float64(4.656612873077393e-10)), base.F64_add(base.F64_sub(base.F64_convert_i32_s(Q), base.F64_convert_i32_s(q)), float64(1))))
l:
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	x = 0
	m.StepsLeft = b - 1
	Fn673(m, w, v, x, x, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	i = 2
	m.StepsLeft = b - 1
	Fn672(m, i, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		u = h
		v = h
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	u = s
	v = t
	w = 9
	goto e
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	g = l
	goto j
k:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8908945, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	R = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, o, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
	goto l
}
func Fn1707(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, E, V, W, X, bT int64
	var bU, d, c, bV, e, bW, n, bX, bY, Y, Z, a0, bZ, aa, F, a1 int32
	var o, ab, a2, a3, i, ac, ad, a4, b0, ae, G, a5, p, af, a6, a7 int32
	var a8, ag, ah, a9, b1, ai, H, ba, q, aj, bb, bc, j, ak, al, bd int32
	var b2, am, I, be, r, an, bf, bg, ao, ap, bh, b3, aq, J, bi, s int32
	var ar, bj, bk, b4, t, b5, b6, as, at, bl, b7, au, K, bm, u, av int32
	var bn, bo, L, b8, N, b9, v, bp, bq, br, bs, aw, w, ax, bt, bu int32
	var ca, ay, O, bv, x, az, bw, bx, cb, cc, f, aA, aB, by, cd, aC int32
	var P, bz, y, aD, bA, bB, k, ce, z, cf, cg, g, aE, aF, bC, ch int32
	var aG, Q, bD, A, aH, bE, bF, ci, h, aI, aJ, aK, bG, cj, aL, R int32
	var bH, B, aM, bI, bJ, bK, l, ck, C, aN, S, bL, bM, bN, bO, bP int32
	var bQ, bR, D, T, U, cl, cm, cn, co, cp, cq, bS, cr, aO, aP int32
	_, _, _ = bX, b5, cf
	aQ = 0
	bU = m.G0
	d = bU - 192
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+188)) = l0
	c = d + 96
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(c))) = -1167088121787636991
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = d + 80
	bW = m.G0
	n = bW - 16
	m.G0 = n
	if e != 0 {
		goto n
	}
o:
	m.G0 = n + 16
	Y = 16
	Z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a0 = Z + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a0
	bZ = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = bZ + base.B2i32(uint32(a0) < uint32(Z)) + 0
	aa = int32(uint32(Z)>>3) & 63
	F = 64 - aa
	if uint32(Y) < uint32(F) {
		goto p
	}
	a1 = d + 124
	if F != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn1536(m, c, a1)
	b = m.M
	a = m.StepsLeft
	o = F
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) <= uint32(o+63) {
		goto t
	}
	m.StepsLeft = a - 1
	Fn1536(m, c, e+o)
	b = m.M
	a = m.StepsLeft
	o = o - -64
	goto s
n:
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 0
	m.StepsLeft = a - 1
	bX = Fn18408(m, 0, 1000, n+8)
	b = m.M
	a = m.StepsLeft
	aR = *(*int64)(unsafe.Add(b, uint32(n)+8))
	aS = 1000000000
	aT = base.I64_div_u_s(aR, aS)
	*(*int64)(unsafe.Add(b, uint32(e))) = aT
	bY = base.I32_div_u_s(base.I32_wrap_i64(aR-aT*aS), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(bY)
	goto o
u:
	if bV == 0 {
		goto v
	}
	h = d + 96
	aI = l0 + 1
	aJ = 20
	aK = *(*int32)(unsafe.Add(b, uint32(h)+20))
	bG = aK + 160
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bG
	cj = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = cj + base.B2i32(uint32(bG) < uint32(aK)) + 0
	aL = int32(uint32(aK)>>3) & 63
	R = 64 - aL
	if uint32(aJ) < uint32(R) {
		goto w
	}
	bH = d + 124
	if R != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn1536(m, h, bH)
	b = m.M
	a = m.StepsLeft
	B = R
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aJ) <= uint32(B+63) {
		goto A
	}
	m.StepsLeft = a - 1
	Fn1536(m, h, aI+B)
	b = m.M
	a = m.StepsLeft
	B = B - -64
	goto z
a:
	a3 = Y - ab
	if a3 != 0 {
		goto B
	}
C:
	goto u
p:
	ab = 0
	a2 = aa
	goto a
q:
	base.MemoryCopy(m, aa+a1, e, F)
	goto r
t:
	ab = o
	a2 = 0
	goto a
B:
	base.MemoryCopy(m, c+a2+28, e+ab, a3)
	goto C
b:
	l = d + 96
	ck = m.G0
	C = ck - 16
	m.G0 = C
	aN = *(*int32)(unsafe.Add(b, uint32(l)+20))
	S = 16711935
	bL = 8
	bM = 24
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = base.I32_rotr(aN&S, bL) | base.I32_rotr(aN, bM)&S
	bN = *(*int32)(unsafe.Add(b, uint32(l)+24))
	*(*int32)(unsafe.Add(b, uint32(C)+8)) = base.I32_rotr(bN&S, bL) | base.I32_rotr(bN, bM)&S
	bO = 56
	bP = int32(uint32(aN)>>3) & 63
	if uint32(bP) < uint32(bO) {
		goto D
	}
	bQ = 120
E:
	m.StepsLeft = a - 1
	Fn1533(m, l, 9616160, bQ-bP)
	b = m.M
	a = m.StepsLeft
	bR = 8
	m.StepsLeft = a - 1
	Fn1533(m, l, C+bR, bR)
	b = m.M
	a = m.StepsLeft
	D = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 20 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn18570(m, l, 92)
	b = m.M
	a = m.StepsLeft
	m.G0 = C + 16
	cq = *(*int32)(unsafe.Add(b, uint32(d)+188))
	bS = 1
	*(*uint8)(unsafe.Add(b, uint32(cq))) = uint8(bS)
	cr = *(*int32)(unsafe.Add(b, uint32(d)+188))
	aP = cr + bS
	V = aQ
	X = aQ
	aO = aP
	E = V
	W = X
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 64 {
		goto I
	}
	bT = int64(*(*uint8)(unsafe.Add(b, uint32(aO))))
	aP = aO + 1
	V = E + 8
	X = bT<<(uint(E)%64) | W
	aO = aP
	E = V
	W = X
	goto H
v:
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 1
	i = d + 72
	ac = 4
	ad = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a4 = ad + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a4
	b0 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b0 + base.B2i32(uint32(a4) < uint32(ad)) + 0
	ae = int32(uint32(ad)>>3) & 63
	G = 64 - ae
	if uint32(ac) < uint32(G) {
		goto J
	}
	a5 = d + 124
	if G != 0 {
		goto K
	}
L:
	m.StepsLeft = a - 1
	Fn1536(m, c, a5)
	b = m.M
	a = m.StepsLeft
	p = G
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ac) <= uint32(p+63) {
		goto N
	}
	m.StepsLeft = a - 1
	Fn1536(m, c, i+p)
	b = m.M
	a = m.StepsLeft
	p = p - -64
	goto M
O:
	a8 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = a8
	ag = 4
	ah = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a9 = ah + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a9
	b1 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b1 + base.B2i32(uint32(a9) < uint32(ah)) + a8
	ai = int32(uint32(ah)>>3) & 63
	H = 64 - ai
	if uint32(ag) < uint32(H) {
		goto P
	}
	ba = d + 124
	if H != 0 {
		goto Q
	}
R:
	m.StepsLeft = a - 1
	Fn1536(m, c, ba)
	b = m.M
	a = m.StepsLeft
	q = H
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ag) <= uint32(q+63) {
		goto T
	}
	m.StepsLeft = a - 1
	Fn1536(m, c, i+q)
	b = m.M
	a = m.StepsLeft
	q = q - -64
	goto S
c:
	a7 = ac - af
	if a7 != 0 {
		goto U
	}
V:
	goto O
J:
	af = 0
	a6 = ae
	goto c
K:
	base.MemoryCopy(m, ae+a5, i, G)
	goto L
N:
	af = p
	a6 = 0
	goto c
U:
	base.MemoryCopy(m, c+a6+28, i+af, a7)
	goto V
W:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = d + 188
	j = d + 76
	ak = 4
	al = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bd = al + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bd
	b2 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b2 + base.B2i32(uint32(bd) < uint32(al)) + 0
	am = int32(uint32(al)>>3) & 63
	I = 64 - am
	if uint32(ak) < uint32(I) {
		goto X
	}
	be = d + 124
	if I != 0 {
		goto Y
	}
Z:
	m.StepsLeft = a - 1
	Fn1536(m, c, be)
	b = m.M
	a = m.StepsLeft
	r = I
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ak) <= uint32(r+63) {
		goto ab
	}
	m.StepsLeft = a - 1
	Fn1536(m, c, j+r)
	b = m.M
	a = m.StepsLeft
	r = r - -64
	goto aa
d:
	bc = ag - aj
	if bc != 0 {
		goto ac
	}
ad:
	goto W
P:
	aj = 0
	bb = ai
	goto d
Q:
	base.MemoryCopy(m, ai+ba, i, H)
	goto R
T:
	aj = q
	bb = 0
	goto d
ac:
	base.MemoryCopy(m, c+bb+28, i+aj, bc)
	goto ad
ae:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = c
	ao = 4
	ap = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bh = ap + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bh
	b3 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b3 + base.B2i32(uint32(bh) < uint32(ap)) + 0
	aq = int32(uint32(ap)>>3) & 63
	J = 64 - aq
	if uint32(ao) < uint32(J) {
		goto af
	}
	bi = d + 124
	if J != 0 {
		goto ag
	}
ah:
	m.StepsLeft = a - 1
	Fn1536(m, c, bi)
	b = m.M
	a = m.StepsLeft
	s = J
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ao) <= uint32(s+63) {
		goto aj
	}
	m.StepsLeft = a - 1
	Fn1536(m, c, j+s)
	b = m.M
	a = m.StepsLeft
	s = s - -64
	goto ai
e:
	bg = ak - an
	if bg != 0 {
		goto ak
	}
al:
	goto ae
X:
	an = 0
	bf = am
	goto e
Y:
	base.MemoryCopy(m, am+be, j, I)
	goto Z
ab:
	an = r
	bf = 0
	goto e
ak:
	base.MemoryCopy(m, c+bf+28, j+an, bg)
	goto al
am:
	b4 = m.G0
	t = b4 - 16
	m.G0 = t
	if e != 0 {
		goto an
	}
ao:
	m.G0 = t + 16
	as = 16
	at = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bl = at + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bl
	b7 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b7 + base.B2i32(uint32(bl) < uint32(at)) + 0
	au = int32(uint32(at)>>3) & 63
	K = 64 - au
	if uint32(as) < uint32(K) {
		goto ap
	}
	bm = d + 124
	if K != 0 {
		goto aq
	}
ar:
	m.StepsLeft = a - 1
	Fn1536(m, c, bm)
	b = m.M
	a = m.StepsLeft
	u = K
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(as) <= uint32(u+63) {
		goto at
	}
	m.StepsLeft = a - 1
	Fn1536(m, c, e+u)
	b = m.M
	a = m.StepsLeft
	u = u - -64
	goto as
f:
	bk = ao - ar
	if bk != 0 {
		goto au
	}
av:
	goto am
af:
	ar = 0
	bj = aq
	goto f
ag:
	base.MemoryCopy(m, aq+bi, j, J)
	goto ah
aj:
	ar = s
	bj = 0
	goto f
au:
	base.MemoryCopy(m, c+bj+28, j+ar, bk)
	goto av
an:
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 0
	m.StepsLeft = a - 1
	b5 = Fn18408(m, 0, 1000, t+8)
	b = m.M
	a = m.StepsLeft
	aU = *(*int64)(unsafe.Add(b, uint32(t)+8))
	aV = 1000000000
	aW = base.I64_div_u_s(aU, aV)
	*(*int64)(unsafe.Add(b, uint32(e))) = aW
	b6 = base.I32_div_u_s(base.I32_wrap_i64(aU-aW*aV), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(b6)
	goto ao
aw:
	base.MemoryFill(m, d, int32(0), int32(65))
	L = 64
	b8 = m.G0
	N = b8 - 400
	m.G0 = N
	m.StepsLeft = a - 1
	b9 = Fn18453(m, N+10)
	b = m.M
	a = m.StepsLeft
	if b9 != 0 {
		aw = -1
		goto g
	}
	v = 0
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(v+(N+75)))))
	*(*uint8)(unsafe.Add(b, uint32(d+v))) = uint8(bp)
	if bp == 0 {
		br = v
		goto ay
	}
	bq = v + 1
	if L != bq {
		v = bq
		goto ax
	}
	br = L
ay:
	if br != L {
		aw = 0
		goto g
	}
	bs = 0
	*(*uint8)(unsafe.Add(b, uint32(d+L-1))) = uint8(bs)
	aw = bs
g:
	m.G0 = N + 400
	if aw == 0 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	cb = Fn1706(m, d, 16)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto aB
	}
	if cb == 0 {
		goto aC
	}
aD:
	k = d + 80
	ce = m.G0
	z = ce - 16
	m.G0 = z
	if k != 0 {
		goto aE
	}
aF:
	m.G0 = z + 16
	g = d + 96
	aE = 16
	aF = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bC = aF + 128
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = bC
	ch = *(*int32)(unsafe.Add(b, uint32(g)+24))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = ch + base.B2i32(uint32(bC) < uint32(aF)) + 0
	aG = int32(uint32(aF)>>3) & 63
	Q = 64 - aG
	if uint32(aE) < uint32(Q) {
		goto aG
	}
	bD = d + 124
	if Q != 0 {
		goto aH
	}
aI:
	m.StepsLeft = a - 1
	Fn1536(m, g, bD)
	b = m.M
	a = m.StepsLeft
	A = Q
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aE) <= uint32(A+63) {
		goto aK
	}
	m.StepsLeft = a - 1
	Fn1536(m, g, k+A)
	b = m.M
	a = m.StepsLeft
	A = A - -64
	goto aJ
h:
	bo = as - av
	if bo != 0 {
		goto aL
	}
aM:
	goto aw
ap:
	av = 0
	bn = au
	goto h
aq:
	base.MemoryCopy(m, au+bm, e, K)
	goto ar
at:
	av = u
	bn = 0
	goto h
aL:
	base.MemoryCopy(m, c+bn+28, e+av, bo)
	goto aM
az:
	m.StepsLeft = a - 1
	w = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bt = 3
	bu = ax + w<<(uint(bt)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bu
	ca = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ca + base.B2i32(uint32(bu) < uint32(ax)) + int32(uint32(w)>>29)
	ay = int32(uint32(ax)>>(uint(bt)%32)) & 63
	O = 64 - ay
	if uint32(w) < uint32(O) {
		goto aN
	}
	bv = d + 124
	if O != 0 {
		goto aO
	}
aP:
	m.StepsLeft = a - 1
	Fn1536(m, c, bv)
	b = m.M
	a = m.StepsLeft
	x = O
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(w) <= uint32(x+63) {
		goto aR
	}
	m.StepsLeft = a - 1
	Fn1536(m, c, d+x)
	b = m.M
	a = m.StepsLeft
	x = x - -64
	goto aQ
i:
	bx = w - az
	if bx != 0 {
		goto aS
	}
aT:
	goto aA
aN:
	az = 0
	bw = ay
	goto i
aO:
	base.MemoryCopy(m, ay+bv, d, O)
	goto aP
aR:
	az = x
	bw = 0
	goto i
aS:
	base.MemoryCopy(m, c+bw+28, d+az, bx)
	goto aT
aB:
	m.StepsLeft = a
	return 0
aC:
	f = d + 96
	aA = 16
	aB = *(*int32)(unsafe.Add(b, uint32(f)+20))
	by = aB + 128
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = by
	cd = *(*int32)(unsafe.Add(b, uint32(f)+24))
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = cd + base.B2i32(uint32(by) < uint32(aB)) + 0
	aC = int32(uint32(aB)>>3) & 63
	P = 64 - aC
	if uint32(aA) < uint32(P) {
		goto aU
	}
	bz = d + 124
	if P != 0 {
		goto aV
	}
aW:
	m.StepsLeft = a - 1
	Fn1536(m, f, bz)
	b = m.M
	a = m.StepsLeft
	y = P
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aA) <= uint32(y+63) {
		goto aY
	}
	m.StepsLeft = a - 1
	Fn1536(m, f, d+y)
	b = m.M
	a = m.StepsLeft
	y = y - -64
	goto aX
j:
	bB = aA - aD
	if bB != 0 {
		goto aZ
	}
a0:
	goto aD
aU:
	aD = 0
	bA = aC
	goto j
aV:
	base.MemoryCopy(m, aC+bz, d, P)
	goto aW
aY:
	aD = y
	bA = 0
	goto j
aZ:
	base.MemoryCopy(m, f+bA+28, d+aD, bB)
	goto a0
aE:
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 0
	m.StepsLeft = a - 1
	cf = Fn18408(m, 0, 1000, z+8)
	b = m.M
	a = m.StepsLeft
	aX = *(*int64)(unsafe.Add(b, uint32(z)+8))
	aY = 1000000000
	aZ = base.I64_div_u_s(aX, aY)
	*(*int64)(unsafe.Add(b, uint32(k))) = aZ
	cg = base.I32_div_u_s(base.I32_wrap_i64(aX-aZ*aY), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = base.I64_extend_i32_u(cg)
	goto aF
a1:
	ci = *(*int32)(unsafe.Add(b, uint32(d)+188))
	bK = ci
	goto b
k:
	bF = aE - aH
	if bF != 0 {
		goto a2
	}
a3:
	goto a1
aG:
	aH = 0
	bE = aG
	goto k
aH:
	base.MemoryCopy(m, aG+bD, k, Q)
	goto aI
aK:
	aH = A
	bE = 0
	goto k
a2:
	base.MemoryCopy(m, g+bE+28, k+aH, bF)
	goto a3
a4:
	bK = l0
	goto b
l:
	bJ = aJ - aM
	if bJ != 0 {
		goto a5
	}
a6:
	goto a4
w:
	aM = 0
	bI = aL
	goto l
x:
	base.MemoryCopy(m, aL+bH, aI, R)
	goto y
A:
	aM = B
	bI = 0
	goto l
a5:
	base.MemoryCopy(m, h+bI+28, aI+aM, bJ)
	goto a6
D:
	bQ = bO
	goto E
G:
	T = bK + 1 + D
	U = l + D
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(U)+3)))
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(cl)
	cm = int32(*(*uint16)(unsafe.Add(b, uint32(U)+2)))
	*(*uint8)(unsafe.Add(b, uint32(T+1))) = uint8(cm)
	cn = *(*int32)(unsafe.Add(b, uint32(U)))
	co = int32(uint32(cn) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(T+2))) = uint8(co)
	cp = *(*int32)(unsafe.Add(b, uint32(U)))
	*(*uint8)(unsafe.Add(b, uint32(T+3))) = uint8(cp)
	D = D + 4
	goto F
m:
	m.StepsLeft = a
	return W
I:
	m.G0 = d + 192
	goto m
	goto m
}
func Fn1765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, s, h, t, d, i, u, v, L, j, N, O, e, w, k int32
	var x, y, P, l, z, n, A, o, f, B, C, Q, p, R, S, D int32
	var g, q, E, F, T, r, U, G, H, I, J int32
	K = m.G0
	c = K - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if s != 0 {
		l = s + 16
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if h < 0 {
			t = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(t)
			d = t - h
			i = c + 30
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				u = 10
				v = base.I32_div_u_s(d, u)
				L = d - v*u | 48
				*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(L)
				j = i - 1
				if 9 < uint32(d) {
					d = v
					i = j
					continue
				}
				break
				break
			}
			N = 45
			*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(N)
			l = j
		} else {
			O = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(O)
			e = h
			w = c + 31
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = w - 1
				x = 10
				y = base.I32_div_u_s(e, x)
				P = e - y*x | 48
				*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(P)
				if 9 < uint32(e) {
					e = y
					w = k
					continue
				}
				break
				break
			}
			l = k
		}
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if z != 0 {
		r = z + 16
	} else {
		n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if n < 0 {
			A = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(A)
			o = c + 18
			f = A - n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				B = 10
				C = base.I32_div_u_s(f, B)
				Q = f - C*B | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(Q)
				p = o - 1
				if 9 < uint32(f) {
					o = p
					f = C
					continue
				}
				break
				break
			}
			R = 45
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(R)
			r = p
		} else {
			S = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(S)
			D = c + 19
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = D - 1
				E = 10
				F = base.I32_div_u_s(g, E)
				T = g - F*E | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(T)
				if 9 < uint32(g) {
					D = q
					g = F
					continue
				}
				break
				break
			}
			r = q
		}
	}
	U = *(*int32)(unsafe.Add(b, _consts[11]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[11])) = 30490640
	} else {
	}
	m.StepsLeft = a - 1
	G = Fn18578(m, l, r)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		J = base.B2i32(uint32(I) < uint32(H)) - base.B2i32(uint32(H) < uint32(I))
	} else {
		J = G
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return J
}
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if w != 0 {
		goto d
	}
	f = l1 + 8
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	h = Fn4536(m, y+44, 8607030, 4)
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
	A = Fn1983(m, l0, f, c+12, l)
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
	Fn3240(m, z, p, D, g, 3, c+16, q, q)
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
	Fn791(m, J, s, d+16, K)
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
	Fn4966(m, d)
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
	G = Fn4721(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, g)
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
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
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
	di = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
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
func Fn2108(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, C, c, n, D, g, E, F, o, p, G, h, e, H, q, I int32
	var r, J, K, L, i, s, N, j, k, l, t, u, v, w, O, P int32
	var x, y, z, Q, R, d, A, S, T, U, V, B int32
	f = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto i
	}
	g = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto j
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn690(m, g, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto e
	}
	j = g
	k = o
	l = 4
f:
	t = l
	u = j
	v = k
	w = 9
k:
	m.StepsLeft = b - 1
	Fn673(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto l
	}
	if y != 0 {
		goto m
	}
	if 3 < uint32(z) {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[14])))
	d = R
c:
	if d == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	A = Fn2106(m, h, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != A {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	B = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto b
s:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	x = P
	goto g
i:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		u = f
		v = f
		w = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch H - 1 {
	case 0:
		goto t
	default:
	case 3:
		goto u
	case 5:
		goto v
	}
	r = 2
	m.StepsLeft = b - 1
	J = Fn704(m, e, c+12, c+8, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	j = e
	k = r
	l = 29
	goto f
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	h = F
	goto e
d:
	if n == 2 {
		x = 0
		goto g
	}
	s = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 7 {
		goto s
	}
	j = s
	k = 3
	l = 6
	goto f
h:
	i = 0
	goto d
v:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = 1
	goto d
u:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	i = q
	goto d
l:
	d = 9629840
	goto c
m:
	m.StepsLeft = b - 1
	Q = Fn2104(m, y)
	a = m.M
	b = m.StepsLeft
	d = Q
	goto c
n:
	d = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	B = 3
	goto r
}
func Fn2126(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, o, i, b, p, q, j, r, k, s, t, u, v, w, x, y int32
	var c, z, A, g, l, h, d int32
	var n int64
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != l0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(q-16180) {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j != r {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if y == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != l0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 31 < uint32(A-16180) {
		d = e
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = -4294967295
	h = c + 1340
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	d = g
a:
	m.StepsLeft = f
	return d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = f - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, t, k)
	a = m.M
	f = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x == 0 {
		d = e
		goto a
	}
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	goto c
h:
	m.StepsLeft = f
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l & 1
	goto f
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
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
	I = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = I + 1
	Y = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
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
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[18])))
	x = 2
	n = g + (w-l)<<(uint(x)%32) + x
	if l == l2 {
		goto s
	}
	m.StepsLeft = b - 1
	A = Fn2358(m, l, n)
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
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16]))) = e + n
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[18]))) = e
	R = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = e + (R - Q)
	goto l
s:
	m.StepsLeft = b - 1
	i = Fn2357(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[18])))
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
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[16])))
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
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	if uint32(o) < uint32(r+4) {
		goto c
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = r + s
	V = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(V)
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = E + s
	t = 63
	F = 128
	W = int32(uint32(c)>>12)&t | F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(W)
	G = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = G + s
	X = int32(uint32(c)>>6)&t | F
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(X)
	k = c&t | -128
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = H + 1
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
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	if uint32(o) < uint32(p+2) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = p + 1
	S = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	k = c&63 | -128
	goto d
v:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	if uint32(o) < uint32(q+3) {
		goto c
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = q + B
	T = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(T)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[17]))) = C + B
	D = 63
	U = int32(uint32(c)>>6)&D | 128
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	k = c&D | -128
	goto d
	goto b
}
func Fn2680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8993003
f:
	m.StepsLeft = a - 1
	Fn2621(m)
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
	A = Fn2629(m, l0, 0, v, w, 13, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n != 13683920 {
		g = A
		goto c
	}
	m.StepsLeft = a - 1
	Fn2622(m)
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
	Fn2671(m, l2, 8428735)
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
	J = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	K = Fn18585(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	L = Fn2603(m, c+8, J, l, K)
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
	Fn5043(m)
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
func Fn2982(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn697(m, d, c+44, h)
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
	D = Fn697(m, e, c+40, i)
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
	Fn673(m, o, n, p, p, l)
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
	s = Fn18399(m, c+24)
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
	I = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn672(m, g, g)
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
	Fn680(m, 1, 8896230, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8896230, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[20])) = s
	t = -1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	m.StepsLeft = b - 1
	Fn4509(m, 8639436, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	J = Fn4540(m)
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
	Fn722(m, l1, 8500979, 7, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn722(m, l1, 8500929, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3000(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn694(m, x, w)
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
	Fn673(m, g, i, 0, j, h)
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
	K = Fn1429(m, z)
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
	N = Fn1322(m)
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
	Fn4505(m, A, 8532951, A)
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
	Fn672(m, p, 2)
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
	G = Fn18585(m, f+t)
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
	r = Fn690(m, e, q)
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
	Q = Fn325(m, 8439998, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = Q
	m.StepsLeft = a - 1
	R = Fn325(m, 8444259, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = R
	m.StepsLeft = a - 1
	S = Fn325(m, 8598358, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = S
	m.StepsLeft = a - 1
	T = Fn325(m, 8708148, n)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = T
	m.StepsLeft = a - 1
	U = Fn325(m, 8625405, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = U
	m.StepsLeft = a - 1
	V = Fn652(m, z, c)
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
	X = Fn1317(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
n:
	m.StepsLeft = a - 1
	Z = Fn1321(m, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn1320(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	i = Fn4481(m, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	d = 8774729
c:
	if l2&8 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn5022(m, 1, 28)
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
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = l
	m.StepsLeft = b - 1
	Fn4539(m, l, 8, 1715, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	n = C
h:
	m.StepsLeft = b - 1
	D = Fn18585(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn4536(m, n, d, D)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto i
	}
	g = h + -48
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1716
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	m.StepsLeft = b - 1
	F = Fn18585(m, d)
	a = m.M
	b = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if G&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	J = Fn4990(m)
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
	N = Fn4579(m, q, d, F, h+-16)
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
	Fn3090(m, d, l1, 0, 2, 1, l3, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto m
e:
	m.StepsLeft = b - 1
	x = Fn5023(m, d)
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
	H = Fn4964(m, 28)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = H
	goto k
}
func Fn3170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, y, W, u, z, i, d, g, v, h, l, A, X, Y, B, n int32
	var Z, o, p, q, C, j, D, aa, ab, e, E, f, F, G, ac, H int32
	var I, ad, ae, J, K, c, L, w, x, N, af, ag, O, P, Q, ah int32
	var ai, R, S, T, aj, ak, al, am, U, an, r, s, k, ao, V int32
	_ = ae
	t = 0
	if l2 != 0 {
		goto g
	}
	y = l1
h:
	if y != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	u = l2
	z = W
	i = l1
	d = l1
	g = t
	v = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = u - 1
	l = z
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if l != A {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if ah&8 != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	if l1 == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	if uint32(h) < uint32(R) {
		goto m
	}
	S = R
n:
	T = S
o:
	m.StepsLeft = a - 1
	aj = Fn3159(m, l0, T)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	if aj != -1 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+65)))
	if al&2 == 0 {
		goto e
	}
	if l1 != 0 {
		V = 0
		goto f
	}
	m.StepsLeft = a - 1
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
g:
	y = t
	goto h
f:
	m.StepsLeft = a
	return V
p:
	if k == 0 {
		goto c
	}
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(ao)
	if l3 != 0 {
		goto q
	}
r:
	V = s
	goto f
a:
	goto p
k:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	n = Y - B
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	o = Z + B
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if p&4 != 0 {
		goto s
	}
	if p&8 != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	ab = Fn18571(m, o, 10, n)
	b = m.M
	a = m.StepsLeft
	e = ab
b:
	E = l + X
	if e != 0 {
		goto u
	}
	f = A - l
v:
	F = 0
	G = base.B2i32(e != F)
	if l1 == F {
		goto w
	}
	ae = base.B2i32(uint32(f) < uint32(h))
	if uint32(f) < uint32(h) {
		goto x
	}
	J = h
y:
	if uint32(f) < uint32(h) {
		goto z
	}
	K = 1
A:
	c = J
	L = K
	w = i
	x = d
	N = v
B:
	if c != 0 {
		goto C
	}
D:
	af = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = af + c
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	O = ag + c
	*(*int32)(unsafe.Add(b, uint32(l0)+116)) = O
	P = c + g
	Q = c + w
	if L == 0 {
		u = u - c
		z = O
		i = Q
		d = x
		g = P
		v = N
		goto i
	}
	r = Q
	s = x
	k = P
	goto a
s:
	m.StepsLeft = a - 1
	q = Fn18571(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	C = 0
	m.StepsLeft = a - 1
	j = Fn18571(m, o, 10, n)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(q == C)|base.B2i32(j == q+1) == C {
		goto E
	}
	if j == 0 {
		e = 0
		goto b
	}
F:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = p & -5
	e = j
	goto b
E:
	if uint32(j) < uint32(q) {
		goto G
	}
	D = 0
H:
	if D != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = p&-13 | 8
	e = q
	goto b
G:
	D = j
	goto H
t:
	m.StepsLeft = a - 1
	aa = Fn18571(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	e = aa
	goto b
u:
	f = e - E + 1
	goto v
w:
	ac = *(*int32)(unsafe.Add(b, _consts[22]))
	if ac != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	H = f + v + 1
	m.StepsLeft = a - 1
	I = Fn5015(m, d, H)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		c = f
		L = G
		w = I + g
		x = I
		N = H
		goto B
	}
d:
	m.StepsLeft = a
	return 0
x:
	J = f
	goto y
z:
	K = G
	goto A
C:
	base.MemoryCopy(m, w, E, c)
	goto D
e:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	an = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if U != an {
		l = U
		goto j
	}
	r = i
	s = d
	k = g
	goto a
l:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	T = ai
	goto o
m:
	S = h
	goto n
q:
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
	goto r
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, d, t, c, u, v, w, g, x, y, i, z, j, A, B int32
	var h, C, k, l, n, D, E, F, o, G, H, I, J, p, K, L int32
	var q, N, r, O, P, Q, e int32
	var R int64
	f = 0
	s = m.G0
	d = s - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 11 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if u == 65 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = F & 64
	if o == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	H = Fn598(m, d+16, c+8, l1, d+15, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4681(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	if H != 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if L == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4681(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	e = f
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
d:
	e = -1
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	g = Fn414(m, v, l1, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if y == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4681(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if k&65280 == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l&15 != 8 {
		goto j
	}
	n = 0
k:
	if n == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4686(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		e = f
		goto a
	}
b:
	m.StepsLeft = b
	return 0
j:
	n = l & 128
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	e = f
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	goto i
}
func Fn3426(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn3425(m, l0, l1, c, d)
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
	Fn4966(m, O)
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
	J = Fn4769(m, e, f)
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
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3425(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3328(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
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
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4966(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4769(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3428(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3425(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3328(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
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
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4966(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4769(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3435(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3425(m, l0, l1, d, c)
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
	Fn4966(m, P)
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
	K = Fn4769(m, e, f)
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
func Fn3436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3425(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3328(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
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
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4966(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4769(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3425(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3328(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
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
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4966(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4769(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3443(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn3442(m, l0, l1, c, d)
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
	Fn4966(m, O)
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
	J = Fn4769(m, e, f)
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
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3442(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3328(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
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
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4966(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4769(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3442(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3328(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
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
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4966(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4769(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3452(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3442(m, l0, l1, d, c)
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
	if base.F64_ne(o, p) != 0 {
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
	Fn4966(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	if g == 0 {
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
	if B == C {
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
	K = Fn4769(m, e, f)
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
func Fn3480(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4665(m, f)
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
	Fn4681(m, P)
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
	Fn3309(m, d, c, 1, int32(uint32(A)>>31))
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
	Fn4681(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	E = Fn4388(m, l1, l2)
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
	Fn4757(m, c)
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
	Fn4387(m, f, l3+v, l2, l3)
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
	Fn4389(m, l1, c, d, l2, l3)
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
	Fn4755(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3851(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn4707(m, i)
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
	Fn4966(m, d)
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
	Fn3305(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
		p = w
		i = 13689280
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn5010(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4135(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, r, s, t, u, v, w, x, y, d, j, z, k, e, l, A int32
	var n, f, B, g, h, C, i, D, E, o, p, F, G, H, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if r&2 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4682(m, b+56)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4682(m, b+72)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if x&16 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if n&65280 == 0 {
		goto b
	}
	f = l
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if i&65280 != 0 {
		goto g
	}
	o = i
h:
	if o&255 != 4 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p <= F {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
d:
	m.StepsLeft = c - 1
	s = Fn4136(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = c
		return s
	}
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	Fn4499(m, 8, 8703744, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if k&65280 != 0 {
		f = j
		goto f
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	o = E
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	goto j
}
func Fn4251(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3757(m, d, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = 13689280
a:
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	if v != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn4681(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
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
	Fn4681(m, A)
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
	Fn3314(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4401(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, d, q, B, C, D, r, E, F, G, s, H, f, g, c int32
	var I, h, t, i, j, k, l, J, K, L, N, O, P, Q, u, R int32
	var S, T, U, n, V, o, W, e, X, Y, v, p, w, x, y, Z int32
	_ = T
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 1073741824 <= uint32(z) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	e = Fn4397(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e)+16))
	v = *(*int32)(unsafe.Add(b, uint32(Y)+24))
	if v != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn4399(m, e, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
d:
	A = m.G0
	d = A - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q < 0 {
		goto f
	}
	r = q
g:
	if r&1073741824 == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	s = Fn4610(m, 13689916, G)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(s)))
	f = H
j:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn4397(m, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+24))
	t = 4
	i = h
	j = h<<2 - t
	k = c + h<<(uint(t)%32) + 28
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i <= 0 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(k-4))) = 0
	Q = *(*int32)(unsafe.Add(b, uint32(g)+184))
	u = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	if u != 0 {
		goto m
	}
n:
	i = i - 1
	j = j - 4
	k = k - 16
	goto k
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return o
o:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	T = Fn719(m, d, S)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	V = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = V | 256
	o = n
	goto b
f:
	m.StepsLeft = a - 1
	B = Fn4413(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = D
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	E = Fn4401(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = E
	goto b
i:
	f = 0
	goto j
l:
	m.StepsLeft = a - 1
	l = Fn4992(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.MemoryCopy(m, l, f, int32(48))
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	L = Fn4401(m, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = L
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = O
	m.StepsLeft = a - 1
	Fn4412(m, c, l)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = c
	goto b
m:
	R = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(c+32+(R-32)&-16)+12)) = 5
	goto n
e:
	p = e + 40
	w = v << 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	x = 16
	y = w - x
	if y != 0 {
		p = p + x
		w = y
		goto p
	}
	goto c
	goto c
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4393(m, l0, e)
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
	Fn3306(m, x+24, d)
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
	Fn4600(m, c)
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
	Fn4966(m, l1)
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
	Fn4600(m, l2)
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
	Fn4600(m, c)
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
func Fn4419(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, v, c, w, x, y, i, j, z, A, k, B, h, n, o int32
	var C, p, e, D, q, E, d, r, s, F, f, G, H, I, J, K int32
	var L, N, O, t, P, u, Q, R, S, T int32
	var U int64
	l = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	c = Fn4543(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4551(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = l
	j = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z <= i {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+184))
	k = *(*int32)(unsafe.Add(a, uint32(A+j)))
	if k == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	h = l0 + B
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 10 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 1 {
		goto f
	}
	p = h
g:
	e = p
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if D != 0 {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r + 1
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	s = r * 24
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = s + F
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I & -17
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 == 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(d)+12))
		m.StepsLeft = b - 1
		O = Fn4521(m, d+16, N)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = (t | P) << 2
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(u+Q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(S+u))) = s
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T + 1
c:
	i = i + 1
	j = j + 4
	goto d
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return c
e:
	if n != 0 {
		e = h
		goto h
	}
	goto c
f:
	p = o + 8
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	goto j
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	goto m
}
func Fn4564(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, q, A, c, h, i, B, j, C, e, r, D, E, s, t int32
	var f, F, k, u, v, G, H, g, l, n, d, I, o, w, x, y int32
	z = *(*int32)(unsafe.Add(a, _consts[26]))
	p = *(*int32)(unsafe.Add(a, _consts[27]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if q != 255 {
		goto c
	}
d:
	c = p
	h = z * 12
	i = 0 - p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	s = E*12 + 96
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	if t == 13690076 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn5015(m, t, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = v
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	g = H
	l = v
b:
	*(*int32)(unsafe.Add(a, _consts[26])) = g + 8
	n = 12
	d = l + g*n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	base.MemoryFill(m, d+n, int32(0), int32(84))
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	o = base.I32_div_s(d-I, n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	w = o
	x = o + 1
h:
	*(*int32)(unsafe.Add(a, _consts[28])) = x
	y = w
i:
	m.StepsLeft = b
	return y
c:
	A = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(A)
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	C = *(*int32)(unsafe.Add(a, _consts[27]))
	e = base.I32_div_s(0-(C+i), int32(12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	r = e + 1
	D = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(D) < uint32(r) {
		w = e
		x = r
		goto h
	}
	y = e
	goto i
j:
	j = 12
	c = c + j
	h = h - j
	i = i - j
	goto e
g:
	m.StepsLeft = b - 1
	f = Fn5014(m, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = f
	k = *(*int32)(unsafe.Add(a, _consts[26]))
	u = k * 12
	if u == 0 {
		g = k
		l = f
		goto b
	}
	base.MemoryCopy(m, f, int32(13690076), u)
	g = k
	l = f
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, O, al, j, k, am, P, an, ao, ap, aq, Q, ar, as, y int32
	var z, at, R, A, S, n, o, au, T, av, aw, U, B, V, C, D int32
	var ax, W, ay, g, az, aA, aB, d, c, p, aC, q, E, r, aD, s int32
	var F, t, aE, X, u, G, v, aF, Y, e, f, l, aG, w, H, aH int32
	var Z, aa, ab, ac, I, ad, J, h, i, x, ae, aI, af, ag, K, aJ int32
	var ah, L, N, aK, aL, aM, aN, aO, aP, aQ, aR, ai int32
	_ = ar
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ak == 92 {
		goto l
	}
	switch l1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if l4 == 0 {
		goto e
	}
	if l3 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	W = Fn4537(m, l4, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if W == 0 {
		goto e
	}
	g = W
p:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&64 != 0 {
		ai = g
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
	m.StepsLeft = b
	return g
l:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(O)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = al - O
	m.StepsLeft = b - 1
	k = Fn5014(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	P = k + 16
	if j != 0 {
		goto q
	}
r:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(j+P))) = uint8(an)
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
q:
	base.MemoryCopy(m, P, l0+17, j)
	goto r
g:
	m.StepsLeft = b
	return l0
f:
	m.StepsLeft = b
	return ai
c:
	m.StepsLeft = b - 1
	aQ = Fn4841(m, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = aQ
	goto f
n:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aP)
	goto c
m:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&64 != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + 1
	goto g
e:
	d = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	if base.B2i32(d&3 == p)|base.B2i32(c == p) == p {
		goto s
	}
	e = d
	f = c
	l = base.B2i32(c != p)
d:
	if l == 0 {
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(92 == aG)|base.B2i32(uint32(f) < 4) == 0 {
		goto t
	}
	ad = e
	J = f
u:
	if J == 0 {
		goto h
	}
	h = ad
	i = J
b:
	x = h
	ae = i
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 92 == aI {
		goto w
	}
	af = 1
	ag = ae - af
	if ag != 0 {
		x = x + af
		ae = ag
		goto v
	}
h:
	K = 0
x:
	if K == 0 {
		goto c
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aJ)
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	if ah == 0 {
		goto c
	}
	L = K - d
	m.StepsLeft = b - 1
	N = Fn4535(m, ah, d, L)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	aN = Fn4892(m, N+16, aL, d+L+1, aM+(L^-1))
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return aN
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == 0 {
		goto y
	}
	y = Q
z:
	z = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(at|y)<<2)))
	if R == -1 {
		goto i
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == l0 {
		C = A
		goto j
	}
	n = A
	o = S
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(au != y) != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != av {
		goto k
	}
	m.StepsLeft = b - 1
	aw = Fn18572(m, o+16, l0+16, T)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		C = n
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto i
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != l0 {
		n = B
		o = V
		goto A
	}
	C = B
j:
	D = C
B:
	if D == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	g = ax
	goto p
y:
	m.StepsLeft = b - 1
	ar = Fn4520(m, l0)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = as
	goto z
i:
	D = 0
	goto B
s:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC == 92 {
		goto C
	}
	q = c - 1
	E = 0
	r = l0 + 17
	if base.B2i32(r&3 == E)|base.B2i32(q == E) != 0 {
		e = r
		f = q
		l = base.B2i32(q != E)
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD == 92 {
		h = r
		i = q
		goto b
	}
	s = c - 2
	F = 0
	t = l0 + 18
	if base.B2i32(t&3 == F)|base.B2i32(s == F) != 0 {
		e = t
		f = s
		l = base.B2i32(s != F)
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 92 {
		h = t
		i = s
		goto b
	}
	X = 3
	u = c - X
	G = 0
	v = l0 + 19
	if base.B2i32(v&X == G)|base.B2i32(u == G) != 0 {
		e = v
		f = u
		l = base.B2i32(u != G)
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aF == 92 {
		h = v
		i = u
		goto b
	}
	Y = c - 4
	e = l0 + 20
	f = Y
	l = base.B2i32(Y != 0)
	goto d
C:
	h = d
	i = c
	goto b
t:
	w = e
	H = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = aH ^ 1549556828
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		h = w
		i = H
		goto b
	}
	ab = 4
	ac = w + ab
	I = H - ab
	if 3 < uint32(I) {
		w = ac
		H = I
		goto D
	}
	ad = ac
	J = I
	goto u
w:
	K = x
	goto x
}
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	I = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aE = Fn4731(m, f+Q, k, P+Q, k)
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
	Fn4913(m, g)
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
	Fn4501(m, 64, 8673150, 0)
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
	Fn4850(m, d+8, l1)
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
	aq = Fn4812(m, l0, 109, 0, d+8)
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ah = Fn4731(m, c+y, j, x+y, j)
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
	Fn4913(m, e)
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
	Fn4966(m, c)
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
	Z = Fn4731(m, c+t, l, s+t, l)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(a, _consts[0]))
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
	ad = Fn4731(m, c+v, h, u+v, h)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[0]))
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
	A = Fn4899(m, c, 0)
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
	F = Fn4830(m, l1)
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
	aw = Fn4731(m, f+K, o, J+K, o)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[0]))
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
	aA = Fn4731(m, f+N, i, L+N, i)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[0]))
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
	S = Fn4830(m, l1)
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
func Fn5089(m *base.Module, l0 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[30]))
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
	C = *(*int32)(unsafe.Add(a, _consts[31]))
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
func Fn5165(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, n, d, e, o, B, C, f, p, q, r, i, s, t, j int32
	var u, D, v, E, w, F, k, G, x, y, H, z, I, J, K, l int32
	var g, A int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = h - c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(n+d-e) {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f-e) < uint32(l1) {
		goto f
	}
	if uint32(l1) < uint32(d) {
		goto g
	}
	i = l1 + e
	s = 100
	if uint32(f-s) < uint32(i) {
		goto h
	}
	t = i + s
i:
	j = t
j:
	u = j + 1
	if c == h {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	k = m.T0[F].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = H + 1
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, k, y, z)
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = k
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
n:
	g = 0
b:
	m.StepsLeft = b
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A | 1
	m.StepsLeft = b
	return -1
e:
	o = e + 1
	if o != 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + n
	goto n
o:
	base.MemoryCopy(m, c, h, o)
	goto p
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p&3 != 0 {
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p | 2
	m.StepsLeft = b
	return -1
g:
	q = 1
	if uint32(int32(uint32(f)>>(uint(q)%32))) < uint32(d) {
		goto q
	}
	r = d << (uint(q) % 32)
r:
	j = r
	goto j
q:
	r = f
	goto r
h:
	t = i
	goto i
k:
	D = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	v = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if v != 0 {
		l = v
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w&3 != 0 {
		g = -1
		goto b
	}
	A = w
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x&3 != 0 {
		g = -1
		goto b
	}
	A = x
	goto d
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var t, l, u, E, n, o, a, p, c, h, i, v, F, G, w, x int32
	var H, y, I, z, J, K, A, q, r, B, C, s, j, k, D, d int32
	var e, f int32
	t = 0
	if l3 == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l4)))
	if u <= 0 {
		j = l1
		k = l3
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = l1 + E
	o = l3 + u
	a = l3
	p = l1
	c = t
e:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	h = l1 + c
	i = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if 0 <= i {
		goto f
	}
	v = i & 255
	if uint32(i) <= 4294967263 {
		goto g
	}
	x = -2
	if 4294967279 < uint32(i) {
		d = a
		e = x
		f = c
		goto a
	}
	if o-a < 3 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v&47))))
	y = 6
	I = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	z = 63
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H<<(uint(y)%32)+I&z)+48)))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+J<<(uint(y)%32)+K&z)+48)))
	if A == 0 {
		d = a
		e = x
		f = c
		goto a
	}
	if uint32(n) <= uint32(h) {
		goto i
	}
	q = A
	r = 3
c:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(q)
	B = 1
	C = c + B
	s = a + r
	if uint32(s) < uint32(o) {
		a = s
		p = p + B
		c = C
		goto e
	}
	j = l1 + C
	k = s
b:
	D = j - l1
	d = k
	e = D
	f = D
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	*(*int32)(unsafe.Add(b, uint32(l4))) = d - l3
	m.StepsLeft = g
	return e
d:
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	*(*int32)(unsafe.Add(b, uint32(l4))) = l
	m.StepsLeft = g
	return l
f:
	if uint32(h) < uint32(n) {
		q = i
		r = 1
		goto c
	}
	d = a
	e = -3
	f = c
	goto a
g:
	if o-a < 2 {
		j = h
		k = a
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v&31))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0+F<<6+G&63)+48)))
	if w == 0 {
		goto j
	}
	if uint32(n) <= uint32(h) {
		goto k
	}
	q = w
	r = 2
	goto c
j:
	d = a
	e = -2
	f = c
	goto a
k:
	d = a
	e = -3
	f = c
	goto a
h:
	j = p
	k = a
	goto b
i:
	d = a
	e = -3
	f = c
	goto a
}
func Fn5296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, J, u, K, L, N, v, O, w, P, x, Q, f, l, R, S int32
	var n, y, T, z, U, V, A, c, g, W, X, h, i, B, C, Y int32
	var Z, o, aa, ab, p, d, ac, D, E, ad, F, ae, af, G, q, H int32
	var r, s, ag, ah, j, I, k, e int32
	t = 0
	if l0 == t {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto b
	}
	if l1 < 0 {
		goto j
	}
	u = 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	L = Fn5172(m, K, l2, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		e = u
		goto a
	}
	v = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		k = l1
		goto d
	}
	A = v
l:
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	if c == 0 {
		goto m
	}
	g = 0
	if c == g {
		h = g
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if W&3 != 0 {
		h = g
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = X
f:
	if uint32(h) < 4000 {
		k = g
		goto d
	}
	i = h
	B = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	if 2147483646 < uint32(i) {
		e = C
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	if c == o {
		p = o
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aa&3 != 0 {
		p = o
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ab
g:
	m.StepsLeft = b - 1
	d = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, Z, p, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if d < 0 {
		goto o
	}
	if uint32(i) <= uint32(d-1) {
		e = C
		goto a
	}
	E = 0
	if base.B2i32(c == E)|base.B2i32(d == E) != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ad&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(F) < uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F - d
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + d
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af - d
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = d + G
	if base.B2i32(G < 0)^base.B2i32(q < d) != 0 {
		goto p
	}
	H = q
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	r = d + B
	s = 0
	if c == s {
		j = s
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ag&3 != 0 {
		j = s
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = ah
h:
	if 3999 < uint32(j) {
		i = j
		B = r
		goto n
	}
	if r < 0 {
		goto r
	}
	I = r
s:
	k = I
d:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	goto b
c:
	m.StepsLeft = b
	return 0
k:
	w = l0 + 20
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto t
	}
u:
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	if l == f {
		n = f
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if R&3 != 0 {
		n = f
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = S
i:
	if 256 <= uint32(n) {
		goto v
	}
	z = f
w:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 0 {
		A = w
		goto l
	}
	k = z
	goto d
t:
	m.StepsLeft = b - 1
	x = Fn5159(m, 4000)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		e = u
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	y = Fn5280(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if y < 0 {
		goto b
	}
	z = y
	goto w
m:
	m.StepsLeft = b
	return 0
o:
	if d == -1 {
		goto x
	}
	D = 0 - d
y:
	e = D
	goto a
x:
	D = 1546
	goto y
p:
	H = q>>31 ^ -2147483648
	goto q
r:
	I = 2147483647
	goto s
}
func Fn5411(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = Fn5366(m, l0, g, 525, 2, g, g, g, g, 8957306, c)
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
	f = Fn5418(m, aa, I, c+32, 50)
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
	ag = *(*int32)(unsafe.Add(a, _consts[32]))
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
	N = 8811059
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
	am = Fn5366(m, l0, d, 531, 2, T, U, q, q, 8988796, c+16)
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
	Fn5363(m, l0)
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
	Q = 8598368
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
func Fn5467(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, f, k, q, K, L, N, r, l, s, O, c, P, Q int32
	var R, S, t, u, v, T, w, U, d, x, y, z, g, A, h, V int32
	var B, C, n, D, W, o, X, Y, E, p, F, Z, i, G, e, H int32
	j = 0
	if base.B2i32(l0 == j)|base.B2i32(l1 == j) != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 18 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J == 18 {
		goto a
	}
	f = l1
	k = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if q != K {
		goto k
	}
	l = k
l:
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if s != 0 {
		f = s
		k = l
		goto j
	}
	if l != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P != 3 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != 3 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != S {
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if u == t {
		p = t
		goto d
	}
	v = -1
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	w = Fn5071(m, T, u, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if w == 0 {
		p = v
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(d == 0)|base.B2i32(d == c+44) != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if x == 0 {
		o = d
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if y == 0 {
		o = d
		goto f
	}
	z = -1
	if d == 0 {
		n = z
		goto g
	}
	g = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		n = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if A != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if C != 0 {
		g = C
		goto n
	}
	n = 0
g:
	D = n
q:
	if D != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = W
f:
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	p = E
d:
	if p < 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn5431(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if F != 0 {
		i = F
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	e = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if H != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	G = i
	goto i
c:
	i = l1
	goto h
k:
	m.StepsLeft = b - 1
	L = Fn5459(m, f, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L < 0 {
		goto t
	}
	r = k
u:
	l = r
	goto l
b:
	m.StepsLeft = b
	return
t:
	r = 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	G = l1
	goto i
o:
	h = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(h+20) {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(V) < uint32(d)) {
		D = 1
		goto q
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != 0 {
		h = B
		goto v
	}
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	e = H
	goto r
}
func Fn5497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, n, o, z, A, c, B, p, C, q, D, E, F, G, H int32
	var I, J, r, K, d, s, t, u, h, v, i, L, w, x, j, y int32
	var N, k, O, P, f, Q int32
	var e int64
	g = 0
	if l0 == g {
		goto i
	}
	l = 0
	if base.B2i32(l1 == l)|base.B2i32(l2 <= l) != 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 11 < uint32(n) {
		f = g
		goto b
	}
	o = int32(1) << (uint(n) % 32)
	if o&408 == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	r = Fn5071(m, J, l1, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(d == 0)|base.B2i32(d == l0+44) != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		k = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+80))
	if t == 0 {
		k = d
		goto d
	}
	u = -1
	if d == 0 {
		j = u
		goto e
	}
	h = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		j = u
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if v != 0 {
		goto m
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if x != 0 {
		h = x
		goto l
	}
	j = 0
e:
	y = j
n:
	if y != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = N
d:
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	f = g
b:
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	Fn5431(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
j:
	if o&2054 == 0 {
		f = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		f = -1
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10697384
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	m.StepsLeft = b - 1
	p = Fn5057(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	if p == 0 {
		goto g
	}
	q = 0
	D = *(*int32)(unsafe.Add(a, _consts[33]))
	if D == q {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	m.StepsLeft = b - 1
	H = Fn5468(m, l0, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	f = q
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return -1
m:
	i = v
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(i+20) {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(L) < uint32(d)) {
		y = 1
		goto n
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		i = w
		goto o
	}
	goto f
	goto f
}
func Fn5550(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn5557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn5522(m, c+136)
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
	K = Fn5523(m, t, w, I, d, u, 12, v, 2, d, d, y, d, d, J-y, d, l2, l3)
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
	Fn5520(m, N, 0, O, 12, f+136)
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
	H = *(*int32)(unsafe.Add(a, _consts[35]))
	t = 0
	u = r
	v = s
	w = H
	x = 13691308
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
	Fn5555(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	o = Fn5058(m, n)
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
func Fn5711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	e = Fn6024(m, l1, 8775412)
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
	d = Fn5841(m)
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
	W = 8639930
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
	Z = 8639904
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
	ac = 8639917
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
	af = 8639891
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
	ai = 8467981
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
	al = 8467966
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
	ao = 8556170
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
	ar = 8568641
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
	au = 8706831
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
	ax = 8614529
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
	aA = 8614546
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
	aD = 8614595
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
	aW = Fn5855(m, d, e, 0)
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
	a3 = Fn6044(m, d, T, a2, l4, T, T)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	U = a3
p:
	m.StepsLeft = a - 1
	Fn5843(m, d)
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
	Fn5843(m, d)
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
	Fn5843(m, d)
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
	a0 = Fn6044(m, d, aG, aZ, l4, l5, aG)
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
func Fn5763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, c, d, aa, ab, aT, v, ac, w, x, ad, aU, ae, k, aV, y int32
	var af, z, A, ag, aW, ah, l, aX, aY, aZ, B, ai, C, D, aj, a0 int32
	var ak, n, a1, E, al, F, G, am, a2, an, o, e, a3, ao, p, ap int32
	var a4, aq, ar, g, as, at, H, au, a5, h, q, I, J, K, av, a6 int32
	var aw, ax, ay, L, a7, N, O, az, a8, aA, i, a9, ba, aB, bb, bc int32
	var bd, be, P, aC, Q, R, aD, bf, aE, r, bg, S, aF, T, U, aG int32
	var bh, aH, s, V, aI, aJ, W, aK, X, Y, aL, bi, aM, t, aN, aO int32
	var u, bj, aP, aQ, bk, bl, bm, aR, j, bn, bo, bp, aS, f int32
	Z = 0
	if l0 == Z {
		goto q
	}
	c = l0
	d = Z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ab = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l1 == 0 {
		goto s
	}
	if aa == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aZ != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ai = 8668804
	if B == ai {
		goto t
	}
	if B == 0 {
		goto u
	}
	C = B
	D = ai
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aj != a0 {
		goto w
	}
	ak = 1
	if aj != 0 {
		C = C + ak
		D = D + ak
		goto v
	}
	n = 1
f:
	if n == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	E = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	al = 8895560
	if E == al {
		goto x
	}
	if E == 0 {
		goto y
	}
	F = E
	G = al
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if am != a2 {
		goto A
	}
	an = 1
	if am != 0 {
		F = F + an
		G = G + an
		goto z
	}
	o = 1
g:
	if o == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5506(m, c, 8674312)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ao = 0
	if e == ao {
		goto h
	}
	p = ao
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = e + p
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	aq = a4 - 9
	ar = 0
	if base.B2i32(23 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&8388627 == ar) == ar {
		goto C
	}
	if p == 0 {
		goto D
	}
	h = e
	q = ap
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	switch I {
	case 0:
		L = h
		goto i
	default:
		aw = I
		ax = q
	case 9, 10, 13, 32:
		goto F
	}
G:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(aw)
	ay = 1
	h = h + ay
	q = ax + ay
	goto E
q:
	m.StepsLeft = a
	return 0
H:
	m.StepsLeft = a
	return f
c:
	if ab != 0 {
		c = ab
		d = f
		goto r
	}
	goto H
a:
	bd = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bd == 0 {
		f = d
		goto c
	}
	be = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if be != 1 {
		f = d
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aC = 8687181
	if P == aC {
		goto I
	}
	if P == 0 {
		goto J
	}
	Q = P
	R = aC
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aD != bf {
		goto L
	}
	aE = 1
	if aD != 0 {
		Q = Q + aE
		R = R + aE
		goto K
	}
	r = 1
j:
	if r == 0 {
		f = d
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(c)+36))
	S = *(*int32)(unsafe.Add(b, uint32(bg)+8))
	aF = 8895560
	if S == aF {
		goto M
	}
	if S == 0 {
		goto N
	}
	T = S
	U = aF
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if aG != bh {
		goto P
	}
	aH = 1
	if aG != 0 {
		T = T + aH
		U = U + aH
		goto O
	}
	s = 1
k:
	if s == 0 {
		f = d
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if V == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if aI == 0 {
		j = d
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)+12))
	if aJ == 0 {
		j = d
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	aK = 8541375
	if W == aK {
		goto Q
	}
	if W == 0 {
		goto R
	}
	X = W
	Y = aK
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if aL != bi {
		goto T
	}
	aM = 1
	if aL != 0 {
		X = X + aM
		Y = Y + aM
		goto S
	}
	t = 1
l:
	if t == 0 {
		j = d
		goto d
	}
	aN = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(b, uint32(aN)+12))
	if aO == 0 {
		goto o
	}
	u = aO
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if bj == 1 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(b, uint32(u)+24))
	if aP != 0 {
		u = aP
		goto U
	}
o:
	aQ = 0
W:
	bk = *(*int32)(unsafe.Add(b, uint32(aQ)+12))
	m.StepsLeft = a - 1
	bl = Fn5763(m, bk, l1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		goto X
	}
	aR = d
Y:
	j = aR
d:
	bn = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	bo = Fn5763(m, bn, l1)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		goto Z
	}
	aS = j
aa:
	f = aS
	goto c
s:
	if aa == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aT != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ac = 8430246
	if v == ac {
		goto ab
	}
	if v == 0 {
		goto ac
	}
	w = v
	x = ac
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ad != aU {
		goto ae
	}
	ae = 1
	if ad != 0 {
		w = w + ae
		x = x + ae
		goto ad
	}
	k = 1
m:
	if k == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, uint32(c)+36))
	y = *(*int32)(unsafe.Add(b, uint32(aV)+8))
	af = 8895560
	if y == af {
		goto af
	}
	if y == 0 {
		goto ag
	}
	z = y
	A = af
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ag != aW {
		goto ai
	}
	ah = 1
	if ag != 0 {
		z = z + ah
		A = A + ah
		goto ah
	}
	l = 1
n:
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5470(m, c)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5431(m, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	f = 1
	goto c
ab:
	k = 1
	goto m
ac:
	k = 0
	goto m
ae:
	k = 0
	goto m
af:
	l = 1
	goto n
ag:
	l = 0
	goto n
ai:
	l = 0
	goto n
b:
	m.StepsLeft = a
	return 0
t:
	n = 1
	goto f
u:
	n = 0
	goto f
w:
	n = 0
	goto f
x:
	o = 1
	goto g
y:
	o = 0
	goto g
A:
	o = 0
	goto g
aj:
	if e == 0 {
		f = d
		goto c
	}
	if l1 == e {
		goto ak
	}
	if l1 == 0 {
		goto al
	}
	if e == 0 {
		goto am
	}
	N = l1
	O = e
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if az != a8 {
		goto ao
	}
	aA = 1
	if az != 0 {
		N = N + aA
		O = O + aA
		goto an
	}
	i = 1
e:
	if i != 0 {
		goto ap
	}
	aB = d
aq:
	bb = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	m.T0[bb].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	f = aB
	goto c
h:
	goto aj
C:
	p = p + 1
	goto B
i:
	a7 = 0
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(a7)
	goto h
D:
	g = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch as {
	case 0:
		goto h
	default:
	case 9, 10, 13, 32:
		goto ar
	}
	g = g + 1
	goto p
ar:
	at = as
	H = g
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch at & 255 {
	case 0:
		L = g
		goto i
	default:
	case 9, 10, 13, 32:
		goto at
	}
	g = H
	goto p
at:
	au = H + 1
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	at = a5
	H = au
	goto as
F:
	J = I
	K = q
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch J & 255 {
	case 0:
		L = h
		goto i
	default:
		aw = J
		ax = K
		goto G
	case 9, 10, 13, 32:
	}
	av = K + 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	J = a6
	K = av
	goto au
ak:
	i = 1
	goto e
al:
	i = 0
	goto e
am:
	i = 0
	goto e
ao:
	i = 0
	goto e
ap:
	m.StepsLeft = a - 1
	Fn5470(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5431(m, c)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aB = 1
	goto aq
I:
	r = 1
	goto j
J:
	r = 0
	goto j
L:
	r = 0
	goto j
M:
	s = 1
	goto k
N:
	s = 0
	goto k
P:
	s = 0
	goto k
Q:
	t = 1
	goto l
R:
	t = 0
	goto l
T:
	t = 0
	goto l
V:
	aQ = u
	goto W
X:
	aR = 1
	goto Y
Z:
	aS = 1
	goto aa
}
func Fn5994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, k, f, g, y, c, z, h, A, B, C, D, l, n, o int32
	var E, F, p, q, i, r, G, H, I, J, d, K, j, L, N, O int32
	var P, s, t, u, Q, R, S, v, w int32
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if k != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if I != 0 {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = v
	w = v
h:
	m.StepsLeft = b
	return w
b:
	w = -1
	goto h
c:
	f = e
	g = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
l:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		f = c
		g = p
		goto i
	}
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	h = 0
	if l0 != 0 {
		goto m
	}
	l = h
	n = h
	o = h
n:
	m.StepsLeft = b - 1
	Fn5520(m, o, l, n, 16, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = D
	n = C
	o = B
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	goto l
e:
	i = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto o
	}
	goto f
g:
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	d = m.T0[J].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
		*(*int64)(unsafe.Add(a, uint32(d))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		S = *(*int32)(unsafe.Add(a, uint32(R)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
		m.StepsLeft = b
		return 0
	}
	j = 0
	if l0 != 0 {
		goto p
	}
	s = j
	t = j
	u = j
q:
	m.StepsLeft = b - 1
	Fn5520(m, u, s, t, 16, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	m.StepsLeft = b
	return -1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = P
	t = O
	u = N
	goto q
}
func Fn6030(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6128(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, d, z, A, B, C, n, D, E, F, G, H, I, J, K int32
	var o, f, c, e, i, p, j, q, r, s, k, L, t, N, O, P int32
	var g, u, Q, R, S, v, l, w, T, h, U, V int32
	x = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	y = *(*int32)(unsafe.Add(b, _consts[31]))
	m.StepsLeft = a - 1
	d = m.T0[y].(func(*base.Module, int32) int32)(m, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(b, uint32(B)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if 10 <= uint32((n-48)&255) {
		h = d
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(n)
	m.StepsLeft = a - 1
	Fn6059(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(b, uint32(E)+16))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 46 {
		h = d
		goto b
	}
	H = 46
	*(*uint8)(unsafe.Add(b, uint32(d)+1)) = uint8(H)
	m.StepsLeft = a - 1
	Fn6059(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	K = *(*int32)(unsafe.Add(b, uint32(J)+16))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if 9 < uint32((o-48)&255) {
		goto f
	}
	if x&524288 != 0 {
		goto g
	}
	f = 50000
h:
	c = 10
	e = d
	i = 2
	p = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + 1
	if j < c {
		goto j
	}
	if 0 < c {
		goto k
	}
	k = 1
l:
	L = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	t = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, k)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		g = t
		u = k
		goto c
	}
	m.StepsLeft = a - 1
	Fn6049(m, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = e
b:
	U = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6049(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	T = 0
	*(*uint8)(unsafe.Add(b, uint32(l+w))) = uint8(T)
	m.StepsLeft = a
	return l
f:
	l = d
	w = 2
	goto d
g:
	f = 10000000
	goto h
m:
	l = g
	w = j
	goto d
c:
	*(*uint8)(unsafe.Add(b, uint32(g+i))) = uint8(p)
	m.StepsLeft = a - 1
	Fn6059(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(b, uint32(R)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if uint32((v-48)&255) < 10 {
		c = u
		e = g
		i = j
		p = v
		goto i
	}
	goto m
j:
	g = e
	u = c
	goto c
n:
	m.StepsLeft = a - 1
	Fn6054(m, l0, 110, 8590093)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = e
	goto b
k:
	if uint32(f) <= uint32(c) {
		goto n
	}
	q = 1
	r = int32(uint32(c+q) >> (uint(q) % 32))
	if f-r < c {
		goto o
	}
	s = r + c
p:
	k = s
	goto l
o:
	s = f
	goto p
}
func Fn6147(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, i, c, o, e, f, j, g, p, u, v, w, x, y, z, d int32
	var A, B, C, D, E, F, k, h, G, q, H, I, J, K, L, N int32
	var r, l, s, n, O, P, Q int32
	_, _, _ = x, D, P
	t = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < t {
		goto a
	}
	i = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = o
	f = i
	j = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == 32 {
		goto c
	}
	if 2 <= uint32((g-9)&255) {
		goto h
	}
	if g != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + p
i:
	r = f + 1
	if r < f {
		goto j
	}
	l = r
k:
	s = 1
	n = e + s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		e = n
		f = l
		j = j + s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	P = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	i = l
	goto e
a:
	m.StepsLeft = b
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + 1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if f < 5 {
		d = c
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if v&64 != 0 {
		d = c
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < w-j {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = z
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if A&64 != 0 {
		k = d
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 249 < B-C {
		k = d
		goto f
	}
	m.StepsLeft = b - 1
	D = Fn6056(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = F
f:
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G != 60 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if q != 33 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if I != 45 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if J != 45 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6119(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if L < 2 {
		i = 0
		goto e
	}
	goto a
h:
	if g != 13 {
		goto l
	}
	goto c
b:
	m.StepsLeft = b
	return
m:
	if q != 63 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6120(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto n
j:
	l = 2147483647
	goto k
}
func Fn6192(m *base.Module, l0 int32) {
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
	Fn5431(m, l0)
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
	Fn6188(m, p, c, d)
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
	Fn5430(m, l0)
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
	C = *(*int32)(unsafe.Add(b, _consts[32]))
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
	Fn6190(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5210(m, l0)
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
	Fn5435(m, l0)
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
	w = *(*int32)(unsafe.Add(b, _consts[32]))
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
	y = *(*int32)(unsafe.Add(b, _consts[32]))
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
	A = *(*int32)(unsafe.Add(b, _consts[32]))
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
	Fn5426(m, i)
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
	Fn5151(m, j, 3038, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn5151(m, k, 3038, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, G, c, q, r, H, s, e, f, h, t, u, k, v, d, g int32
	var i, l, I, w, J, K, x, y, z, A, L, B, N, C, O, P int32
	var Q, n, D, o, E, R, F, S, T, U, V, W, X, p int32
	j = 0
	G = m.G0
	c = G - 144
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	if uint32(r) <= 127 {
		goto d
	}
	s = 0
e:
	if s != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, C, 8672221)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	Fn11734(m, 55, 103, 8504558, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = C
c:
	m.G0 = c + 144
	m.StepsLeft = a
	return p
h:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+32+d))) = uint8(n)
	if g == n {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8672221)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = W
	m.StepsLeft = a - 1
	Fn11734(m, 55, 100, 8504558, c+16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = n
	goto c
d:
	H = int32(*(*uint16)(unsafe.Add(b, uint32(r<<1)+uint32(_consts[36]))))
	s = base.B2i32(3&H != 0)
	goto e
f:
	e = q
	f = j
	h = j
	t = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 98 < uint32(f) {
		goto j
	}
	u = 32
	k = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if uint32(k-65) < 26 {
		goto k
	}
	v = k
l:
	*(*uint8)(unsafe.Add(b, uint32(c+u+f))) = uint8(v)
	d = f + 1
	g = h
m:
	i = e + 1
	l = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	if l == 95 {
		e = i
		f = d
		h = g
		goto b
	}
	if uint32(l) <= 127 {
		goto n
	}
	w = 0
o:
	if w != 0 {
		e = i
		f = d
		h = g
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J != 46 {
		goto h
	}
	if 98 < uint32(d) {
		goto p
	}
	K = 46
	*(*uint8)(unsafe.Add(b, uint32(c+32+d))) = uint8(K)
	x = d + 1
	y = g
q:
	z = e + 2
	A = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	if uint32(A) <= 127 {
		goto r
	}
	B = 0
s:
	if B != 0 {
		e = z
		f = x
		h = y
		t = 1
		goto b
	}
	goto g
j:
	d = f
	g = 1
	goto m
k:
	v = k ^ u
	goto l
n:
	I = int32(*(*uint16)(unsafe.Add(b, uint32(l<<1)+uint32(_consts[36]))))
	w = base.B2i32(7&I != 0)
	goto o
p:
	x = d
	y = 1
	goto q
r:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(A<<1)+uint32(_consts[36]))))
	B = base.B2i32(3&L != 0)
	goto s
a:
	m.StepsLeft = a
	return 0
i:
	D = e
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = D + 1
	E = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	if uint32(E) <= 127 {
		goto u
	}
	F = 0
v:
	if F != 0 {
		D = o
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	m.StepsLeft = a - 1
	S = Fn6289(m, l0, c+32, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = S
	p = 1
	goto c
u:
	R = int32(*(*uint16)(unsafe.Add(b, uint32(E<<1)+uint32(_consts[36]))))
	F = base.B2i32(8&R != 0)
	goto v
}
func Fn6357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, g, q, r, h, k, l, d, c, e, i, s, y, t, u, z int32
	var A, v, B, C, D, E, F, G, j, w, x, n, o, p int32
	var H, I int64
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g <= f {
		goto h
	}
	q = f
	r = f
	h = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = l1 + 8 + h*24
	l = q
	d = r
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = l0 + l*24
	e = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c+16)))
	if i == 2 {
		goto l
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y <= h {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(c+8)))
	u = *(*int32)(unsafe.Add(b, uint32(k)))
	if u < t {
		n = e
		o = d
		goto f
	}
	if t != u {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(c+12)))
	A = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if z == A {
		goto m
	}
	v = 1
n:
	if v == i {
		goto o
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c+20))))
	if B&1 != 0 {
		x = d
		goto g
	}
	m.StepsLeft = a
	return -1
h:
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a
	return p
b:
	goto p
f:
	if n < g {
		q = n
		r = o
		h = h + 1
		goto i
	}
	p = o
	goto b
q:
	n = e + 1
	o = x
	goto f
l:
	s = e + 1
	if s < g {
		c = c + 24
		e = s
		goto k
	}
	p = d
	goto b
g:
	goto q
e:
	C = *(*int32)(unsafe.Add(b, uint32(c+12)))
	switch C {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
c:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c+20))))
	if G&1 != 0 {
		j = d
		goto d
	}
	m.StepsLeft = a
	return -1
m:
	H = *(*int64)(unsafe.Add(b, uint32(c+24)))
	I = *(*int64)(unsafe.Add(b, uint32(k)+16))
	v = base.B2i32(H != I)
	goto n
o:
	x = d + 1
	goto g
d:
	w = e + 1
	if w < g {
		l = w
		d = j
		goto j
	}
	p = j
	goto b
a:
	j = d + 1
	goto d
r:
	switch i {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto a
	}
s:
	if i == 1 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c+20))))
	if D&1 != 0 {
		j = d
		goto d
	}
	m.StepsLeft = a
	return -1
t:
	F = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if F != 2 {
		goto c
	}
	goto a
u:
	E = *(*int32)(unsafe.Add(b, uint32(c+24)))
	if E != 2 {
		goto a
	}
	goto c
	goto c
}
func Fn6393(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, k, e, c, u, l, n, v, g, w, h, x, i, d, y int32
	var o, z, A, B, p, C, D, q, E, r, f, F, G, H, I, J int32
	var K, L, s, N, O, P, Q, R, S int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j
	t = m.G0
	k = 16
	e = t - k
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn11737(m, k, 8993003, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if c == 0 {
		f = 0
		goto b
	}
	l = c + 4
	m.StepsLeft = b - 1
	n = Fn11738(m, 1024, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		i = n
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn11736(m, 1024, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	if g != 0 {
		i = g
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = h
b:
	m.G0 = e + 16
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	if F != 0 {
		goto g
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn11750(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn6271(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6392(m, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn11740(m, l0, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	base.MemoryFill(m, i, int32(0), int32(1024))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 15
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	d = Fn11745(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		p = l0 + 32
		C = *(*int32)(unsafe.Add(a, uint32(p)))
		D = *(*int32)(unsafe.Add(a, uint32(e+12)))
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 16
		q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
		*(*int32)(unsafe.Add(a, uint32(d))) = 3100
		E = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
		r = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r
		f = r
		goto b
	}
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11740(m, z, 8993003, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = o
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11744(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	Fn11740(m, N, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn11740(m, P, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, a2, A, c, B, i, a3, a4, C, ad, D, E, ae, af, d int32
	var e, f, ag, j, F, G, H, ah, ai, aj, n, I, J, K, L, k int32
	var ak, o, N, al, am, l, p, q, r, s, O, P, an, t, u, ao int32
	var ap, Q, R, S, aq, ar, a5, as, at, au, av, aw, ax, ay, az, aA int32
	var T, U, aB, g, h, V, aC, a6, aD, aE, aF, aG, a7, aH, W, a8 int32
	var aI, X, a9, aJ, Y, aK, aL, aM, Z, v, ba int32
	var aN, aO, bb, bc, aP, bd, be, w, aQ, bf, bg, aR, bh, bi, aS, aa int64
	var aT, aU, bj, bk, aV, ab, aW, bl, bm, aX, bn, bo, x, aY, bp, bq int64
	var aZ, br, bs, a0, a1, ac int64
	_ = a2
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a2 = base.B2i32(y < z)
	if y < z {
		goto c
	}
	A = l2
d:
	c = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if y < z {
		goto e
	}
	B = l1
f:
	i = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	a3 = Fn6502(m, l0, i+1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	if a3 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if i != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return 1
c:
	A = l1
	goto d
e:
	B = l2
	goto f
g:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = c << 2
	D = C + ad
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	aN = 0
	af = 0
	if c <= af {
		goto k
	}
	if 4 <= uint32(c) {
		goto l
	}
	I = C
	J = E
	K = ae
	L = c
	aT = aN
m:
	aU = aT
	k = af
	ak = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(K+k))))
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(J+k))))
	aV = bj + (aU + bk)
	*(*uint32)(unsafe.Add(a, uint32(I+k))) = uint32(aV)
	ab = int64(uint64(aV) >> 32)
	o = k + 4
	N = ak - 1
	if N != 0 {
		aU = ab
		k = o
		ak = N
		goto n
	}
	if uint32(L) < 4 {
		ac = ab
		goto a
	}
	al = 0
	am = al
	aW = ab
	l = al
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = l + (I + o)
	q = l + (K + o)
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	r = l + (J + o)
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	aX = bl + (aW + bm)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(aX)
	s = 4
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(q+s))))
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(r+s))))
	x = 32
	aY = bn + (bo + int64(uint64(aX)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+s))) = uint32(aY)
	O = 8
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(q+O))))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(r+O))))
	aZ = bp + (bq + int64(uint64(aY)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+O))) = uint32(aZ)
	P = 12
	br = int64(*(*uint32)(unsafe.Add(a, uint32(q+P))))
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(r+P))))
	a0 = br + (bs + int64(uint64(aZ)>>(uint(x)%64)))
	*(*uint32)(unsafe.Add(a, uint32(p+P))) = uint32(a0)
	a1 = int64(uint64(a0) >> (uint(x) % 64))
	an = am + s
	if N != an {
		am = an
		aW = a1
		l = l + 16
		goto o
	}
	ac = a1
a:
	t = base.I32_wrap_i64(ac)
p:
	u = i - c
	if u == 0 {
		Z = D
		v = t
		goto b
	}
	ao = E + ad
	ap = u & 3
	if ap != 0 {
		goto q
	}
	aA = ao
	T = D
	U = t
	aB = u
r:
	if 4294967292 < uint32(c-i) {
		Z = T
		v = U
		goto b
	}
	g = aA
	h = T
	V = U
	aC = aB
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = a6 + V
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	aE = 4
	aF = 0
	aG = base.B2i32(aD == aF) & V
	a7 = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	aH = aG + a7
	*(*int32)(unsafe.Add(a, uint32(h+aE))) = aH
	if aH != 0 {
		goto t
	}
	W = aG
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aI = W + a8
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aI
	if aI != 0 {
		goto v
	}
	X = W
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aJ = X + a9
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aJ
	if aJ != 0 {
		goto x
	}
	Y = X
y:
	aK = 16
	aL = h + aK
	aM = aC - 4
	if aM != 0 {
		g = g + aK
		h = aL
		V = Y
		aC = aM
		goto s
	}
	Z = aL
	v = Y
b:
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba + v
	goto j
k:
	t = 0
	goto p
l:
	d = C
	e = E
	f = ae
	ag = c
	aO = aN
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	aP = bb + (aO + bc)
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(aP)
	j = 4
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(f+j))))
	be = int64(*(*uint32)(unsafe.Add(a, uint32(e+j))))
	w = 32
	aQ = bd + be + int64(uint64(aP)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+j))) = uint32(aQ)
	F = 8
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(f+F))))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(e+F))))
	aR = bf + bg + int64(uint64(aQ)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+F))) = uint32(aR)
	G = 12
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(f+G))))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e+G))))
	aS = bh + bi + int64(uint64(aR)>>(uint(w)%64))
	*(*uint32)(unsafe.Add(a, uint32(d+G))) = uint32(aS)
	aa = int64(uint64(aS) >> (uint(w) % 64))
	H = 16
	ah = d + H
	ai = f + H
	aj = e + H
	n = ag - j
	if uint32(j) <= uint32(n) {
		d = ah
		e = aj
		f = ai
		ag = n
		aO = aa
		goto z
	}
	if n == 0 {
		ac = aa
		goto a
	}
	I = ah
	J = aj
	K = ai
	L = n
	aT = aa
	goto m
q:
	Q = ao
	R = D
	S = t
	aq = u
	ar = ap
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	as = a5 + S
	*(*int32)(unsafe.Add(a, uint32(R))) = as
	at = 4
	au = R + at
	av = Q + at
	aw = 1
	ax = aq - aw
	ay = base.B2i32(as == 0) & S
	az = ar - aw
	if az != 0 {
		Q = av
		R = au
		S = ay
		aq = ax
		ar = az
		goto A
	}
	aA = av
	T = au
	U = ay
	aB = ax
	goto r
t:
	W = aF
	goto u
v:
	X = 0
	goto w
x:
	Y = 0
	goto y
}
func Fn6553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, k, v, l, n, d, o, P, w, p, h, x, Q, y, c, z int32
	var R, S, T, A, q, U, B, C, r, D, E, F, V, G, H, W int32
	var X, I, Y, Z, J, K, s, L, i, aa, j, t, ab, N, u, O int32
	var ac, e, ad, ae, g int32
	f = 0
	if l1 == f {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if k == 0 {
		g = k
		goto c
	}
	if k == 45 {
		goto e
	}
	l = l1
	n = f
f:
	d = f
	o = 31
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(l+d))))
	if uint32(P-48) < 10 {
		goto h
	}
	if d == 0 {
		e = f
		goto a
	}
	p = d + n
	if l0 == 0 {
		g = p
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		goto i
	}
	y = 0
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = y
	c = h
j:
	if 536870904 < uint32(d) {
		e = c
		goto a
	}
	z = int32(uint32(o) >> 5)
	R = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if R < z {
		goto k
	}
l:
	A = 0
	q = 9
	U = base.I32_div_u_s(d, q)
	B = U * q
	if d != B {
		goto m
	}
	C = A
n:
	r = l
	D = C
	E = A
	F = d + 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	G = V + E*10 - 48
	H = D + 1
	if H != 9 {
		goto p
	}
	m.StepsLeft = a - 1
	W = Fn6479(m, c, 1000000000)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		e = c
		goto a
	}
	I = 0
	m.StepsLeft = a - 1
	Y = Fn6477(m, c, G)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		e = c
		goto a
	}
	J = I
	K = I
q:
	s = 1
	L = F - s
	if uint32(s) < uint32(L) {
		r = r + s
		D = J
		E = K
		F = L
		goto o
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 < i {
		goto r
	}
	O = i
s:
	if O == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	ac = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if ac == 0 {
		g = p
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	g = p
c:
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a
	return 0
e:
	v = 1
	l = l1 + v
	n = v
	goto f
a:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ad != 0 {
		g = 0
		goto c
	}
	m.StepsLeft = a - 1
	Fn6498(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
h:
	w = d + 1
	if w != 536870912 {
		d = w
		o = o + 4
		goto g
	}
	e = f
	goto a
i:
	m.StepsLeft = a - 1
	x = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if x != 0 {
		c = x
		goto j
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	S = Fn6499(m, c, z)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		e = c
		goto a
	}
	goto l
m:
	C = B - d + q
	goto n
p:
	J = H
	K = G
	goto q
r:
	aa = *(*int32)(unsafe.Add(b, uint32(c)))
	j = i
	t = aa + i<<2 - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int32)(unsafe.Add(b, uint32(t)))
	if ab != 0 {
		u = j
		goto w
	}
	N = 1
	if N < j {
		j = j - N
		t = t - 4
		goto v
	}
	u = 0
w:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	O = u
	goto s
t:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	goto u
}
func Fn6623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, f, u, g, v, w, h, x, y, z, i, A, c, B, C int32
	var j, D, d int32
	var k, E, l, F, n, G, o, H, p, I, q, J, r, K, e int64
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g&-257 != 2 {
		goto d
	}
	if 256 <= uint32(g) {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 9 <= uint32(c) {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d == 0 {
		goto g
	}
	if c == 0 {
		e = 0
		goto b
	}
	k = int64(*(*uint8)(unsafe.Add(b, uint32(d))))
	if c == 1 {
		e = k
		goto b
	}
	E = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	l = E | k<<8
	if c == 2 {
		e = l
		goto b
	}
	F = int64(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	n = F | l<<8
	if c == 3 {
		e = n
		goto b
	}
	G = int64(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	o = G | n<<8
	if c == 4 {
		e = o
		goto b
	}
	H = int64(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	p = H | o<<8
	if c == 5 {
		e = p
		goto b
	}
	I = int64(*(*uint8)(unsafe.Add(b, uint32(d)+5)))
	q = I | p<<8
	if c == 6 {
		e = q
		goto b
	}
	J = int64(*(*uint8)(unsafe.Add(b, uint32(d)+6)))
	r = J | q<<8
	if c == 7 {
		e = r
		goto b
	}
	K = int64(*(*uint8)(unsafe.Add(b, uint32(d)+7)))
	e = K | r<<8
b:
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	m.StepsLeft = a
	return 1
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8871656)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 786690, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8871656)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 225, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8871656)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 226, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8871701)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 223, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
}
func Fn6812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, c, O, P, w, g, l, Q, R, S, k, n, d, T, e, x int32
	var o, U, y, p, z, V, A, h, q, B, C, W, D, E, f, r int32
	var F, X, G, i, Y, Z, s, t, u, aa, ab, ac, H, I, ad, J int32
	var j, ae, K, af, L, ag, v int32
	N = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	c = Fn6801(m, l1, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	if c == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)))
	w = P
h:
	if w <= 0 {
		v = 1
		goto c
	}
	g = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(c == l)|base.B2i32(g < l) != 0 {
		k = l
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	if Q <= g {
		k = 0
		goto d
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+4))
	S = *(*int32)(unsafe.Add(b, uint32(R+g<<2)))
	k = S
d:
	n = *(*int32)(unsafe.Add(b, uint32(k)+4))
	d = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	T = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn18573(m, d, 44, T+1)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto j
	}
	x = e + 1
	if d == e {
		goto k
	}
	o = 171
	U = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if U == 0 {
		j = o
		goto b
	}
	y = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = y + 1
	z = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	if uint32(z) <= 127 {
		goto m
	}
	A = 0
n:
	if A != 0 {
		y = p
		goto l
	}
	h = d
	q = e - d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if uint32(C) <= 127 {
		goto p
	}
	D = 0
q:
	if D != 0 {
		h = h + B
		q = q - B
		goto o
	}
	E = e
	f = q
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = E - 1
	F = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	if uint32(F) <= 127 {
		goto s
	}
	G = 0
t:
	if G != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	i = Fn11736(m, f+1, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i == 0 {
		j = o
		goto b
	}
	if f != 0 {
		goto v
	}
w:
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(i+f))) = uint8(Z)
	s = p
	t = i
	u = i
e:
	m.StepsLeft = a - 1
	aa = Fn6571(m, s, n, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, u, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if aa != 0 {
		goto x
	}
	j = 171
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, K, 8446014)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, j, L, L)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	v = K
c:
	m.StepsLeft = a
	return v
a:
	m.StepsLeft = a
	return 0
f:
	j = 172
	goto b
g:
	w = -1
	goto h
j:
	s = d
	t = n
	u = 0
	goto e
k:
	s = x
	t = n
	u = 0
	goto e
m:
	V = int32(*(*uint16)(unsafe.Add(b, uint32(z<<1)+uint32(_consts[36]))))
	A = base.B2i32(8&V != 0)
	goto n
p:
	W = int32(*(*uint16)(unsafe.Add(b, uint32(C<<1)+uint32(_consts[36]))))
	D = base.B2i32(8&W != 0)
	goto q
s:
	X = int32(*(*uint16)(unsafe.Add(b, uint32(F<<1)+uint32(_consts[36]))))
	G = base.B2i32(8&X != 0)
	goto t
u:
	if r != h {
		E = r
		f = f - 1
		goto r
	}
	j = o
	goto b
v:
	base.MemoryCopy(m, i, h, f)
	goto w
x:
	H = 1
	I = g + H
	if c == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)))
	J = ad
z:
	if J <= I {
		v = H
		goto c
	}
	g = I
	goto i
y:
	J = -1
	goto z
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, y, c, g, z, A, h, B, C, i, j, D, E, k, F, G int32
	var l, H, f, I, n, J, K, o, L, N, O, P, p, q, Q, R int32
	var r, S, T, s, t, u, U, V, v, w, W, X, x, e int32
	_, _, _ = z, D, Q
	d = l0
	y = m.G0
	c = y - 48
	m.G0 = c
	if 65536 <= uint32(d) {
		goto c
	}
	if 256 <= uint32(d) {
		goto d
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+47)) = uint8(d)
	if 128 <= uint32(d) {
		goto e
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[37]))))
	f = H & l1
f:
	if f&97 != 0 {
		goto g
	}
	if f&1030 != 0 {
		goto h
	}
	t = 0
	if base.B2i32(l1&1039 == t)|base.B2i32(d != 92) == t {
		goto i
	}
	w = 1
	m.StepsLeft = a - 1
	W = Fn6848(m, l3, c+47, w)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto j
	}
	x = -1
k:
	e = x
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return e
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	g = c + 36
	m.StepsLeft = a - 1
	z = Fn6348(m, g, 11, 8781823, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 10
	m.StepsLeft = a - 1
	B = Fn6848(m, l3, g, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	i = -1
m:
	e = i
	goto b
a:
	m.StepsLeft = a
	return 0
l:
	i = h
	goto m
d:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	j = c + 36
	m.StepsLeft = a - 1
	D = Fn6348(m, j, 11, 8781831, c+16)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 6
	m.StepsLeft = a - 1
	F = Fn6848(m, l3, j, k)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
	l = -1
o:
	e = l
	goto b
n:
	l = k
	goto o
e:
	f = l1 & 4
	goto f
g:
	if f&8 != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	L = Fn6848(m, l3, 8778354, 1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = -1
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn6848(m, l3, c+47, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto q
	}
	p = -1
r:
	e = p
	goto b
p:
	if l2 != 0 {
		goto s
	}
t:
	n = 1
	m.StepsLeft = a - 1
	J = Fn6848(m, l3, c+47, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto u
	}
	o = -1
v:
	e = o
	goto b
s:
	I = 1
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(I)
	goto t
u:
	o = n
	goto v
q:
	p = 2
	goto r
h:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = d
	q = c + 36
	m.StepsLeft = a - 1
	Q = Fn6348(m, q, 11, 8782653, c+32)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 3
	m.StepsLeft = a - 1
	S = Fn6848(m, l3, q, r)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto w
	}
	s = -1
x:
	e = s
	goto b
w:
	s = r
	goto x
i:
	u = 2
	m.StepsLeft = a - 1
	U = Fn6848(m, l3, 8778310, u)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto y
	}
	v = -1
z:
	e = v
	goto b
y:
	v = u
	goto z
j:
	x = w
	goto k
}
func Fn6908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, bo, ah, bp, bq, br, bs, bt, ai, bu, v, w, x, bv, aj, bw int32
	var y, d, ak, al, am, z, an, ao, A, B, ap, aq, C, D, ar, E int32
	var F, as, G, H, at, au, av, aw, ax, ay, az, aA, bx, I, aB, aC int32
	var J, aD, K, L, aE, N, O, aF, P, Q, aG, aH, c, aI, R, S int32
	var aJ, by, bz, bA, T, U, V, aK, bB, bC, bD, W, aL, bE, bF, aM int32
	var aN, X, e, bG, f, aO, g, aP, aQ, bH, aR, bI, aS, aT, h, Y int32
	var bJ, bK, aU, aV, Z, i, bL, j, aW, k, aX, aY, bM, aZ, bN, a0 int32
	var a1, l, aa, bO, bP, a2, a3, a4, ab, n, bQ, o, a5, p, a6, a7 int32
	var bR, a8, bS, a9, ba, q, ac, bb, bc, bT, bU, bd, be, bf, ad, r int32
	var bV, s, bg, t, bh, bi, bW, bj, bX, bk, bl, u, ae, af, bY, bZ int32
	var bm, b0, ag int32
	if l0 == 0 {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bq == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8683870)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ai = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 115, ai, ai)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
b:
	ag = 0
i:
	m.StepsLeft = b
	return ag
s:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8683870)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 786690, ah, ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
v:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = w - 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bv&4 != 0 {
		goto w
	}
	if w == 0 {
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(bx+x<<2)))
	aB = 0
	aC = 16
	J = int32(uint32(I) >> (uint(aC) % 32))
	if J != 0 {
		goto y
	}
	aD = aB
z:
	if J != 0 {
		goto A
	}
	K = I
B:
	L = int32(uint32(K) >> 8)
	if L != 0 {
		goto C
	}
	aE = 0
D:
	if L != 0 {
		goto E
	}
	N = K
F:
	O = int32(uint32(N) >> 4)
	if O != 0 {
		goto G
	}
	aF = 0
H:
	if O != 0 {
		goto I
	}
	P = N
J:
	Q = int32(uint32(P) >> 2)
	if Q != 0 {
		goto K
	}
	aG = 0
L:
	if Q != 0 {
		goto M
	}
	aH = P
N:
	c = x<<5 | base.B2i32(I != aB) | aD | aE | aF | aG + base.B2i32(1 < uint32(aH))
j:
	if c == 1 {
		goto O
	}
	R = c - 2
	S = 0
	if R < S {
		T = S
		goto k
	}
	aJ = int32(uint32(R) >> 5)
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if by <= aJ {
		T = S
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+aJ<<2)))
	T = int32(uint32(bA)>>(uint(R)%32)) & 1
k:
	if T != 0 {
		goto l
	}
	U = c - 3
	V = 0
	if U < V {
		W = V
		goto m
	}
	aK = int32(uint32(U) >> 5)
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bB <= aK {
		W = V
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+aK<<2)))
	W = int32(uint32(bD)>>(uint(U)%32)) & 1
m:
	if W != 0 {
		goto l
	}
	aL = -100
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bE = Fn6906(m, 2, l0, c+1, -1, 0, l2)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto b
	}
	if l1 != 0 {
		goto Q
	}
	aM = 0
R:
	if aM == 0 {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if X != 0 {
		goto T
	}
	e = 1
U:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if X != bG {
		h = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aO < f {
		h = e
		goto c
	}
	if aO <= f {
		goto V
	}
W:
	if X != 0 {
		goto X
	}
	aT = -1
Y:
	h = aT
c:
	Y = h
n:
	if Y < 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bJ = Fn6464(m, l0, l0, l1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto b
	}
	if l1 != 0 {
		goto Z
	}
	aU = 0
aa:
	if aU == 0 {
		goto ab
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		goto ac
	}
	i = 1
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Z != bL {
		l = i
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aW < j {
		l = i
		goto e
	}
	if aW <= j {
		goto ae
	}
af:
	if Z != 0 {
		goto ag
	}
	a1 = -1
ah:
	l = a1
e:
	aa = l
o:
	if aa < 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bO = Fn6464(m, l0, l0, l1)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto d
	}
	goto b
t:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(br == 0) == 0 {
		goto v
	}
	goto u
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < aj {
		goto ai
	}
	az = v
aj:
	if w != 0 {
		goto ak
	}
	aA = 0
al:
	c = aA
	goto j
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = bw
	d = x
	ak = v
	al = aj
	am = v
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto an
	}
	z = -1
ao:
	an = 0
	ao = 16
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	B = int32(uint32(A) >> (uint(ao) % 32))
	if B != 0 {
		goto ap
	}
	ap = an
aq:
	aq = 0
	if B != 0 {
		goto ar
	}
	C = A
as:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto at
	}
	ar = aq
au:
	if D != 0 {
		goto av
	}
	E = C
aw:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto ax
	}
	as = 0
ay:
	if F != 0 {
		goto az
	}
	G = E
aA:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto aB
	}
	at = 0
aC:
	if H != 0 {
		goto aD
	}
	au = G
aE:
	if d != 0 {
		goto aF
	}
	av = ap | base.B2i32(A != aq) | ar | as | at + base.B2i32(1 < uint32(au))
aG:
	aw = (z^-1)&32 + ak + av
	ax = 1
	ay = al - ax
	if ay != 0 {
		y = y + 4
		d = d - ax
		ak = aw
		al = ay
		am = z
		goto am
	}
	az = aw
	goto aj
an:
	z = am
	goto ao
ap:
	ap = ao
	goto aq
ar:
	C = B
	goto as
at:
	ar = 8
	goto au
av:
	E = D
	goto aw
ax:
	as = 4
	goto ay
az:
	G = F
	goto aA
aB:
	at = 2
	goto aC
aD:
	au = H
	goto aE
aF:
	av = an
	goto aG
ak:
	aA = az
	goto al
x:
	c = 0
	goto j
y:
	aD = aC
	goto z
A:
	K = J
	goto B
C:
	aE = 8
	goto D
E:
	N = L
	goto F
G:
	aF = 4
	goto H
I:
	P = O
	goto J
K:
	aG = 2
	goto L
M:
	aH = Q
	goto N
O:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	ag = 1
	goto i
p:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8683870)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	bm = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 113, bm, bm)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
f:
	ag = af
	goto i
l:
	bb = -100
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 0
	m.StepsLeft = b - 1
	bT = Fn6906(m, 2, l0, c, -1, bc, l2)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		af = bc
		goto f
	}
	bd = bb + 1
	if bd == 0 {
		goto p
	}
	if l1 != 0 {
		goto aI
	}
	be = 0
aJ:
	if be == 0 {
		goto aK
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad != 0 {
		goto aL
	}
	r = 1
aM:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ad != bV {
		u = r
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bg < s {
		u = r
		goto g
	}
	if bg <= s {
		goto aN
	}
aO:
	if ad != 0 {
		goto aP
	}
	bl = -1
aQ:
	u = bl
g:
	ae = u
q:
	if 0 <= ae {
		bb = bd
		goto aH
	}
	af = 1
	goto f
aR:
	af = 1
	goto f
d:
	a2 = aL + 1
	if a2 == 0 {
		goto p
	}
	if l1 != 0 {
		goto aS
	}
	a3 = 0
aT:
	if a3 == 0 {
		goto aU
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab != 0 {
		goto aV
	}
	n = 1
aW:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ab != bQ {
		q = n
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a5 < o {
		q = n
		goto h
	}
	if a5 <= o {
		goto aX
	}
aY:
	if ab != 0 {
		goto aZ
	}
	ba = -1
a0:
	q = ba
h:
	ac = q
r:
	if 0 <= ac {
		aL = a2
		goto P
	}
	goto aR
Q:
	aM = l0
	goto R
S:
	if l0 != 0 {
		goto a1
	}
	aN = base.B2i32(l1 != 0)
a2:
	Y = aN
	goto n
a1:
	aN = -1
	goto a2
T:
	e = -1
	goto U
V:
	g = f<<2 - 4
	aP = f + 1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP - 1
	if aQ <= 0 {
		goto a4
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(bH+g)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(bI+g)))
	if uint32(aS) < uint32(aR) {
		h = e
		goto c
	}
	if uint32(aS) <= uint32(aR) {
		g = g - 4
		aP = aQ
		goto a3
	}
	goto W
a4:
	Y = 0
	goto n
X:
	aT = 1
	goto Y
Z:
	aU = l0
	goto aa
ab:
	if l0 != 0 {
		goto a5
	}
	aV = base.B2i32(l1 != 0)
a6:
	aa = aV
	goto o
a5:
	aV = -1
	goto a6
ac:
	i = -1
	goto ad
ae:
	k = j<<2 - 4
	aX = j + 1
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = aX - 1
	if aY <= 0 {
		goto a8
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(bM+k)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(bN+k)))
	if uint32(a0) < uint32(aZ) {
		l = i
		goto e
	}
	if uint32(a0) <= uint32(aZ) {
		k = k - 4
		aX = aY
		goto a7
	}
	goto af
a8:
	aa = 0
	goto o
ag:
	a1 = 1
	goto ah
aS:
	a3 = l0
	goto aT
aU:
	if l0 != 0 {
		goto a9
	}
	a4 = base.B2i32(l1 != 0)
ba:
	ac = a4
	goto r
a9:
	a4 = -1
	goto ba
aV:
	n = -1
	goto aW
aX:
	p = o<<2 - 4
	a6 = o + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 - 1
	if a7 <= 0 {
		goto bc
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(bR+p)))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(bS+p)))
	if uint32(a9) < uint32(a8) {
		q = n
		goto h
	}
	if uint32(a9) <= uint32(a8) {
		p = p - 4
		a6 = a7
		goto bb
	}
	goto aY
bc:
	ac = 0
	goto r
aZ:
	ba = 1
	goto a0
aI:
	be = l0
	goto aJ
aK:
	if l0 != 0 {
		goto bd
	}
	bf = base.B2i32(l1 != 0)
be:
	ae = bf
	goto q
bd:
	bf = -1
	goto be
aL:
	r = -1
	goto aM
aN:
	t = s<<2 - 4
	bh = s + 1
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bh - 1
	if bi <= 0 {
		goto bg
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(bW+t)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(bX+t)))
	if uint32(bk) < uint32(bj) {
		u = r
		goto g
	}
	if uint32(bk) <= uint32(bj) {
		t = t - 4
		bh = bi
		goto bf
	}
	goto aO
bg:
	ae = 0
	goto q
aP:
	bl = 1
	goto aQ
}
func Fn6924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, q, aw, P, ax, r, j, Q, R, S, s, T, U, t, u int32
	var V, W, v, w, X, x, y, Y, z, A, Z, aa, ab, ac, ad, ae int32
	var af, ag, ay, B, ah, ai, C, aj, D, E, ak, F, G, al, H, I int32
	var am, an, d, c, az, aA, aB, aC, ao, J, aD, K, L, k, ap, N int32
	var g, l, n, h, O, aq, ar, i, aE, e, as, o, aF, aG, at, aH int32
	var aI, aJ, au, aK, av int32
	f = 0
	p = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	q = p - 1
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l3)+16)))
	if aw&4 != 0 {
		goto e
	}
	if p == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l3)))
	B = *(*int32)(unsafe.Add(b, uint32(ay+q<<2)))
	ah = 0
	ai = 16
	C = int32(uint32(B) >> (uint(ai) % 32))
	if C != 0 {
		goto g
	}
	aj = ah
h:
	if C != 0 {
		goto i
	}
	D = B
j:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto k
	}
	ak = 0
l:
	if E != 0 {
		goto m
	}
	F = D
n:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto o
	}
	al = 0
p:
	if G != 0 {
		goto q
	}
	H = F
r:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto s
	}
	am = 0
t:
	if I != 0 {
		goto u
	}
	an = H
v:
	d = q<<5 | base.B2i32(B != ah) | aj | ak | al | am + base.B2i32(1 < uint32(an))
c:
	m.StepsLeft = a - 1
	c = Fn11736(m, d<<2+4, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != 0 {
		goto w
	}
	av = f
x:
	m.StepsLeft = a
	return av
e:
	P = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if 0 < P {
		goto y
	}
	af = f
z:
	if p != 0 {
		goto A
	}
	ag = 0
B:
	d = ag
	goto c
y:
	ax = *(*int32)(unsafe.Add(b, uint32(l3)))
	r = ax
	j = q
	Q = f
	R = P
	S = f
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto D
	}
	s = -1
E:
	T = 0
	U = 16
	t = *(*int32)(unsafe.Add(b, uint32(r)))
	u = int32(uint32(t) >> (uint(U) % 32))
	if u != 0 {
		goto F
	}
	V = T
G:
	W = 0
	if u != 0 {
		goto H
	}
	v = t
I:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto J
	}
	X = W
K:
	if w != 0 {
		goto L
	}
	x = v
M:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto N
	}
	Y = 0
O:
	if y != 0 {
		goto P
	}
	z = x
Q:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto R
	}
	Z = 0
S:
	if A != 0 {
		goto T
	}
	aa = z
U:
	if j != 0 {
		goto V
	}
	ab = V | base.B2i32(t != W) | X | Y | Z + base.B2i32(1 < uint32(aa))
W:
	ac = (s^-1)&32 + Q + ab
	ad = 1
	ae = R - ad
	if ae != 0 {
		r = r + 4
		j = j - ad
		Q = ac
		R = ae
		S = s
		goto C
	}
	af = ac
	goto z
D:
	s = S
	goto E
F:
	V = U
	goto G
H:
	v = u
	goto I
J:
	X = 8
	goto K
L:
	x = w
	goto M
N:
	Y = 4
	goto O
P:
	z = y
	goto Q
R:
	Z = 2
	goto S
T:
	aa = A
	goto U
V:
	ab = T
	goto W
A:
	ag = af
	goto B
f:
	d = 0
	goto c
g:
	aj = ai
	goto h
i:
	D = C
	goto j
k:
	ak = 8
	goto l
m:
	F = E
	goto n
o:
	al = 4
	goto p
q:
	H = G
	goto r
s:
	am = 2
	goto t
u:
	an = I
	goto v
a:
	m.StepsLeft = a
	return 0
w:
	aA = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if aA <= 0 {
		goto X
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l3)))
	aC = *(*int32)(unsafe.Add(b, uint32(aB)))
	ao = aC & 1
Y:
	if ao == 0 {
		o = f
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if J <= 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l3)))
	K = 0
	L = J
	k = J << 5
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = L - 1
	N = *(*int32)(unsafe.Add(b, uint32(aD+ap<<2)))
	if N != 0 {
		goto ab
	}
	i = K
ac:
	if 1 < L {
		K = i
		L = ap
		k = k - 32
		goto aa
	}
	if i <= 0 {
		e = i
		goto d
	}
	aE = *(*int32)(unsafe.Add(b, uint32(c)))
	if 661 < aE {
		o = 0
		goto b
	}
	e = i
d:
	if d < e {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(c+e<<2))) = -1
	as = e + 1
	if as != 0 {
		goto ae
	}
	o = as
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8596326)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn11734(m, 3, 106, at, at)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	au = o
af:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	av = au
	goto x
ae:
	m.StepsLeft = a - 1
	aI = Fn6921(m, l0, l1, l2, c, l4)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	au = aI
	goto af
X:
	ao = 0
	goto Y
Z:
	e = 0
	goto d
ab:
	g = K
	l = -2147483648
	n = 32
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l&N != 0 {
		goto ah
	}
	h = g
ai:
	if N&int32(uint32(l)>>1) != 0 {
		goto aj
	}
	O = h
ak:
	aq = 2
	ar = n - aq
	if ar != 0 {
		g = O
		l = int32(uint32(l) >> (uint(aq) % 32))
		n = ar
		goto ag
	}
	i = O
	goto ac
ah:
	if g <= d {
		goto al
	}
am:
	h = g + 1
	goto ai
al:
	*(*int32)(unsafe.Add(b, uint32(c+g<<2))) = k + n - 33
	goto am
aj:
	if h <= d {
		goto an
	}
ao:
	O = h + 1
	goto ak
an:
	*(*int32)(unsafe.Add(b, uint32(c+h<<2))) = k + n - 34
	goto ao
ad:
	o = e + 1
	goto b
}
func Fn7094(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, r, s, t, f, u, g, h, v, i, j, k, d, w, l int32
	var n, x, y, z, A, B, C, D, E, e int32
	var F, o, G, H, p, I int64
	q = m.G0
	b = q - 176
	m.G0 = b
	m.StepsLeft = c - 1
	r = Fn7089(m, b+128, l1)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != 24 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < 16 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if v != 46 {
		goto a
	}
	i = 15
	j = g - i
	k = h + i
	d = 0
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(d+k))))
	if base.B2i32(uint32(w-48) < 10) == 0 {
		goto f
	}
	l = d + 1
	if j != l {
		d = l
		goto e
	}
	n = j
g:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = n
	*(*int32)(unsafe.Add(a, uint32(b+120))) = k
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b+124))) = x + 1900
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	o = 32
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(F, o)
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = base.I64_rotl(G, o)
	y = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y<<2 + 10745088
	m.StepsLeft = c - 1
	z = Fn6342(m, l0, 8786355, b+96)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = base.B2i32(0 < z)
c:
	m.G0 = b + 176
	m.StepsLeft = c
	return e
d:
	m.StepsLeft = c - 1
	s = Fn6326(m, l0, 8643911, 14)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto h
	}
	f = 0
i:
	e = f
	goto c
b:
	m.StepsLeft = c
	return 0
h:
	f = -1
	goto i
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = B + 1900
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	p = 32
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = base.I64_rotl(H, p)
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = base.I64_rotl(I, p)
	C = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C<<2 + 10745088
	m.StepsLeft = c - 1
	D = Fn6342(m, l0, 8786389, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = base.B2i32(0 < D)
	goto c
f:
	if d == 0 {
		goto a
	}
	n = d
	goto g
}
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, g, a3, W, q, h, a4, i, X, j, Y, Z, a5, aa, a6, ab int32
	var ac, k, r, a7, a8, a9, ad, ae, af, ba, bb, bc, ag, ah, ai, bd int32
	var be, bf, aj, s, t, u, bg, ak, bh, v, l, al, am, an, w, ao int32
	var ap, x, y, aq, ar, z, A, as, B, C, at, D, E, au, av, aw int32
	var ax, ay, az, aA, aB, bi, F, aC, aD, G, aE, H, I, aF, J, K int32
	var aG, L, N, aH, aI, e, aJ, n, O, aK, f, d, aL, aM, o, aN int32
	var aO, aP, aQ, aR, p, aS, bj, bk, bl, P, aT, aU, bm, aV, bn, bo int32
	var bp, bq, br, Q, bs, aW, R, bt, bu, bv, S, T, bw, c int32
	var aX, U, aY, bx, by, aZ, bz, V, a0, bA, bB, a1 int64
	_ = a3
	a2 = m.G0
	g = a2 - 16
	m.G0 = g
	a3 = 13188376
	if l0 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto m
	}
	h = 1
n:
	a4 = *(*int32)(unsafe.Add(a, _consts[38]))
	if q != a4 {
		k = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, _consts[39]))
	if X < i {
		k = h
		goto d
	}
	if X <= i {
		goto o
	}
p:
	if q != 0 {
		goto q
	}
	ac = -1
r:
	k = ac
d:
	r = k
f:
	if r <= 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a7 <= 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = a9 & 1
u:
	if ad != 0 {
		goto v
	}
	ah = 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ai == 1 {
		goto w
	}
x:
	aj = base.B2i32(ah|ai == 0)
y:
	c = aj
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
l:
	if l0 != 0 {
		goto z
	}
	W = 1
A:
	r = W
	goto f
z:
	W = -1
	goto A
m:
	h = -1
	goto n
o:
	j = i<<2 - 4
	Y = i + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = Y - 1
	if Z <= 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(a5+j)))
	a6 = *(*int32)(unsafe.Add(a, _consts[40]))
	ab = *(*int32)(unsafe.Add(a, uint32(a6+j)))
	if uint32(ab) < uint32(aa) {
		k = h
		goto d
	}
	if uint32(ab) <= uint32(aa) {
		j = j - 4
		Y = Z
		goto B
	}
	goto p
C:
	r = 0
	goto f
q:
	ac = 1
	goto r
s:
	c = 0
	goto a
D:
	if l3 == 0 {
		goto b
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = t - 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bg&4 != 0 {
		goto E
	}
	if t == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(bi+u<<2)))
	aC = 0
	aD = 16
	G = int32(uint32(F) >> (uint(aD) % 32))
	if G != 0 {
		goto G
	}
	aE = aC
H:
	if G != 0 {
		goto I
	}
	H = F
J:
	I = int32(uint32(H) >> 8)
	if I != 0 {
		goto K
	}
	aF = 0
L:
	if I != 0 {
		goto M
	}
	J = H
N:
	K = int32(uint32(J) >> 4)
	if K != 0 {
		goto O
	}
	aG = 0
P:
	if K != 0 {
		goto Q
	}
	L = J
R:
	N = int32(uint32(L) >> 2)
	if N != 0 {
		goto S
	}
	aH = 0
T:
	if N != 0 {
		goto U
	}
	aI = L
V:
	e = u<<5 | base.B2i32(F != aC) | aE | aF | aG | aH + base.B2i32(1 < uint32(aI))
g:
	if e < 513 {
		n = 64
		goto e
	}
	if uint32(e) < 1025 {
		n = 128
		goto e
	}
	if uint32(e) < 2049 {
		n = 384
		goto e
	}
	if uint32(e) < 4097 {
		goto W
	}
	aJ = 2048
X:
	n = aJ
e:
	O = 10759282
	aK = n - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aX = 0
	if f == 0 {
		goto Z
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d <= 0 {
		goto aa
	}
	U = base.I64_extend_i32_u(f)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1 {
		goto ab
	}
	aR = d
	a0 = aX
ac:
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(aL+aR<<2-4))))
	bB = base.I64_rem_u_s(bA|a0<<32, U)
	a1 = bB
ad:
	p = base.I32_wrap_i64(a1)
h:
	switch p + 1 {
	case 0:
		c = p
		goto a
	case 1:
		goto ae
	default:
	}
	aT = aK - 1
	if aT != 0 {
		O = O + 2
		aK = aT
		goto Y
	}
	if l4 == 0 {
		goto b
	}
	aU = -1
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch bm - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		c = aU
		goto a
	}
t:
	ad = 0
	goto u
v:
	ae = 3
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af == 1 {
		goto ah
	}
ai:
	ag = base.B2i32(ae|af == 0)
aj:
	if ag == 0 {
		goto D
	}
	c = 1
	goto a
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = base.B2i32(bc == 0)
	goto aj
ah:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb == ae {
		goto ak
	}
	goto ai
al:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = base.B2i32(bf == 0)
	goto y
w:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be == ah {
		goto al
	}
	goto x
b:
	if l2 != 0 {
		aW = l2
		R = 0
		goto i
	}
	m.StepsLeft = b - 1
	Q = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if Q != 0 {
		aW = Q
		R = Q
		goto i
	}
	S = 0
	T = -1
j:
	m.StepsLeft = b - 1
	Fn6431(m, S)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	c = T
	goto a
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < ak {
		goto am
	}
	aA = s
an:
	if t != 0 {
		goto ao
	}
	aB = 0
ap:
	e = aB
	goto g
am:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = bh
	l = u
	al = s
	am = ak
	an = s
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto ar
	}
	w = -1
as:
	ao = 0
	ap = 16
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	y = int32(uint32(x) >> (uint(ap) % 32))
	if y != 0 {
		goto at
	}
	aq = ao
au:
	ar = 0
	if y != 0 {
		goto av
	}
	z = x
aw:
	A = int32(uint32(z) >> 8)
	if A != 0 {
		goto ax
	}
	as = ar
ay:
	if A != 0 {
		goto az
	}
	B = z
aA:
	C = int32(uint32(B) >> 4)
	if C != 0 {
		goto aB
	}
	at = 0
aC:
	if C != 0 {
		goto aD
	}
	D = B
aE:
	E = int32(uint32(D) >> 2)
	if E != 0 {
		goto aF
	}
	au = 0
aG:
	if E != 0 {
		goto aH
	}
	av = D
aI:
	if l != 0 {
		goto aJ
	}
	aw = aq | base.B2i32(x != ar) | as | at | au + base.B2i32(1 < uint32(av))
aK:
	ax = (w^-1)&32 + al + aw
	ay = 1
	az = am - ay
	if az != 0 {
		v = v + 4
		l = l - ay
		al = ax
		am = az
		an = w
		goto aq
	}
	aA = ax
	goto an
ar:
	w = an
	goto as
at:
	aq = ap
	goto au
av:
	z = y
	goto aw
ax:
	as = 8
	goto ay
az:
	B = A
	goto aA
aB:
	at = 4
	goto aC
aD:
	D = C
	goto aE
aF:
	au = 2
	goto aG
aH:
	av = E
	goto aI
aJ:
	aw = ao
	goto aK
ao:
	aB = aA
	goto ap
F:
	e = 0
	goto g
G:
	aE = aD
	goto H
I:
	H = G
	goto J
K:
	aF = 8
	goto L
M:
	J = I
	goto N
O:
	aG = 4
	goto P
Q:
	L = K
	goto R
S:
	aH = 2
	goto T
U:
	aI = N
	goto V
W:
	aJ = 1024
	goto X
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS == 1 {
		goto aL
	}
aM:
	P = base.B2i32(f|aS == 0)
k:
	c = P
	goto a
Z:
	p = -1
	goto h
aa:
	p = 0
	goto h
ab:
	aM = d & 2147483646
	o = d<<2 + aL - 8
	aN = d
	aY = aX
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(o+4))))
	aZ = 32
	bz = base.I64_rem_u_s(by|aY<<(uint(aZ)%64), U)
	V = base.I64_rem_u_s(bx|bz<<(uint(aZ)%64), U)
	aO = 2
	aP = aN - aO
	aQ = aM - aO
	if aQ != 0 {
		aM = aQ
		o = o - 8
		aN = aP
		aY = V
		goto aN
	}
	if d&1 == 0 {
		a1 = V
		goto ad
	}
	aR = aP
	a0 = V
	goto ac
aO:
	if f == 0 {
		goto aP
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = base.B2i32(bl == 0)
	goto k
aL:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk == f {
		goto aO
	}
	goto aM
aP:
	P = 1
	goto k
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, 1, -1, l4)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if bq == 0 {
		c = aU
		goto a
	}
	goto b
af:
	aV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aV == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32, int32, int32))(m, 1, -1, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	bt = Fn7243(m, l0, l1, aW, l4, 0, g+12)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	if bt == 0 {
		S = R
		T = -1
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = R
	T = base.B2i32(bv == 3)
	goto j
}
func Fn7599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, c, r, s, g, t, h, u, i, v, j, w, x, y, f int32
	var z, k, A, B, C, D, l, E, F, G, H, I, J, n, K, L int32
	var N, o, p, O, P, Q, R, S, T, d int32
	_, _ = A, L
	q = m.G0
	e = q - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if h&2048 != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	if x != 256 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if y == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+100))
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = h | 2048
	k = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	A = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+24))
	D = *(*int32)(unsafe.Add(b, uint32(f)+100))
	m.StepsLeft = a - 1
	l = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, C, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < l {
		goto e
	}
	m.StepsLeft = a - 1
	F = Fn6312(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400886)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if k != 0 {
		goto h
	}
	n = 8993003
i:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(e))) = J
	m.StepsLeft = a - 1
	Fn11734(m, 6, 234, 8504874, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	L = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = l
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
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
	Fn11733(m, 8993003, 0, 8400886)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 134, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, i, 8400886)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 188, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = i
	goto b
d:
	m.StepsLeft = a - 1
	Q = Fn7595(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		goto j
	}
	m.StepsLeft = a - 1
	S = Fn7598(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = S
	goto b
c:
	o = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)+112))
	if p == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	O = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto b
h:
	n = k
	goto i
j:
	d = -1
	goto b
}
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, c, r, s, t, u, v, h, d, w, x, y, i, z, j int32
	var A, B, C, D, k, E, l, e, F, n, G, H, I, J, K, L int32
	var o, N, O, f, p, P int32
	g = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if g != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	c = Fn11737(m, 12, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if l0 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	t = Fn6568(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 746 {
		goto j
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 0 {
		j = h
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn6253(m, 3558)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	if d != 0 {
		j = d
		goto e
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8687360)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524299, i, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
h:
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	if uint32(g) <= uint32(q) {
		goto d
	}
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	if l4 != 0 {
		goto k
	}
l:
	I = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = I + 1
	if l2 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = J + 1
	m.StepsLeft = a
	return c
j:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = c
	goto c
e:
	m.StepsLeft = a - 1
	A = Fn6261(m, j, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8687360)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524303, k, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8687360)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524303, o, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c == O {
		goto n
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = p - 1
g:
	goto b
k:
	l = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	if l == 0 {
		goto o
	}
	n = l
p:
	m.StepsLeft = a - 1
	G = Fn6261(m, n, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	goto l
o:
	m.StepsLeft = a - 1
	e = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3)+16)) = e
	if e == 0 {
		goto f
	}
	n = e
	goto p
m:
	m.StepsLeft = a
	return c
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto b
}
func Fn7745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, E, ah, F, ai, e, aj, ak, f, G, al, H, am, g, an, ao int32
	var h, I, ap, J, aq, i, ar, as, j, K, at, L, au, k, av, aw int32
	var l, N, ax, O, ay, n, az, aA, o, P, aB, Q, aC, p, aD, aE int32
	var q, R, aF, S, aG, r, aH, aI, s, T, aJ, U, aK, t, aL, aM int32
	var u, V, aN, W, aO, v, aP, aQ, w, X, aR, Y, aS, x, aT, aU int32
	var y, Z, aV, aa, aW, z, aX, aY, A, ab, aZ, ac, a0, ad, B, a1 int32
	var a2, C, ae, a3, af, a4, ag, D, a5, a6, d int32
	c = 0
	if base.B2i32(l1 == c)|0 != 0 {
		e = c
		goto c
	}
	E = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah <= E {
		e = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F == 0 {
		e = c
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F+E))))
	e = int32(uint32(ai)>>7) & 1
c:
	if e != 0 {
		goto z
	}
	h = 0
	if base.B2i32(l1 == h)|0 != 0 {
		i = h
		goto d
	}
	I = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ap <= I {
		i = h
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		i = h
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	i = int32(uint32(aq)>>6) & 1
d:
	if i == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	ar = Fn6330(m, l0, 8806953)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = c
		goto b
	}
C:
	j = 0
	if base.B2i32(l1 == j)|0 != 0 {
		k = j
		goto e
	}
	K = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at <= K {
		k = j
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		k = j
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	k = int32(uint32(au)>>5) & 1
e:
	if k == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	av = Fn6330(m, l0, 8951942)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto r
	}
	d = c
b:
	m.StepsLeft = b
	return d
f:
	d = 1
	goto b
s:
	m.StepsLeft = b - 1
	a5 = Fn6330(m, l0, 8787878)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		d = c
		goto b
	}
	goto f
D:
	C = 0
	if base.B2i32(l1 == C)|0 != 0 {
		D = C
		goto g
	}
	ae = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a3 <= ae {
		D = C
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if af == 0 {
		D = C
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(af+ae))))
	ag = 1
	D = int32(uint32(a4)>>(uint(ag)%32)) & ag
g:
	if D == 0 {
		goto f
	}
	goto s
t:
	A = 0
	if base.B2i32(l1 == A)|0 != 0 {
		B = A
		goto h
	}
	ab = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ <= ab {
		B = A
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		B = A
		goto h
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+ab))))
	ad = 1
	B = int32(uint32(a0)>>(uint(ad)%32)) & ad
h:
	if B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a1 = Fn6330(m, l0, 8951942)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto s
	}
	d = c
	goto b
u:
	m.StepsLeft = b - 1
	aX = Fn6330(m, l0, 8813958)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		d = c
		goto b
	}
	goto t
E:
	y = 0
	if base.B2i32(l1 == y)|0 != 0 {
		z = y
		goto i
	}
	Z = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aV <= Z {
		z = y
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		z = y
		goto i
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa+Z))))
	z = int32(uint32(aW)>>2) & 1
i:
	if z == 0 {
		goto D
	}
	goto u
v:
	w = 0
	if base.B2i32(l1 == w)|0 != 0 {
		x = w
		goto j
	}
	X = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aR <= X {
		x = w
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == 0 {
		x = w
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Y+X))))
	x = int32(uint32(aS)>>2) & 1
j:
	if x == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aT = Fn6330(m, l0, 8951942)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto u
	}
	d = c
	goto b
w:
	m.StepsLeft = b - 1
	aP = Fn6330(m, l0, 8783909)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		d = c
		goto b
	}
	goto v
F:
	u = 0
	if base.B2i32(l1 == u)|0 != 0 {
		v = u
		goto k
	}
	V = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN <= V {
		v = u
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		v = u
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(W+V))))
	v = int32(uint32(aO)>>3) & 1
k:
	if v == 0 {
		goto E
	}
	goto w
x:
	s = 0
	if base.B2i32(l1 == s)|0 != 0 {
		t = s
		goto l
	}
	T = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aJ <= T {
		t = s
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		t = s
		goto l
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U+T))))
	t = int32(uint32(aK)>>3) & 1
l:
	if t == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aL = Fn6330(m, l0, 8951942)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto w
	}
	d = c
	goto b
y:
	m.StepsLeft = b - 1
	aH = Fn6330(m, l0, 8827075)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		d = c
		goto b
	}
	goto x
G:
	q = 0
	if base.B2i32(l1 == q)|0 != 0 {
		r = q
		goto m
	}
	R = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF <= R {
		r = q
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S == 0 {
		r = q
		goto m
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(S+R))))
	r = int32(uint32(aG)>>4) & 1
m:
	if r == 0 {
		goto F
	}
	goto y
q:
	o = 0
	if base.B2i32(l1 == o)|0 != 0 {
		p = o
		goto n
	}
	P = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB <= P {
		p = o
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		p = o
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q+P))))
	p = int32(uint32(aC)>>4) & 1
n:
	if p == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aD = Fn6330(m, l0, 8951942)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto y
	}
	d = c
	goto b
r:
	m.StepsLeft = b - 1
	az = Fn6330(m, l0, 8820006)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		d = c
		goto b
	}
	goto q
A:
	l = 0
	if base.B2i32(l1 == l)|0 != 0 {
		n = l
		goto o
	}
	N = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax <= N {
		n = l
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		n = l
		goto o
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	n = int32(uint32(ay)>>5) & 1
o:
	if n == 0 {
		goto G
	}
	goto r
z:
	m.StepsLeft = b - 1
	aj = Fn6330(m, l0, 8806724)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = c
		goto b
	}
	f = 0
	if base.B2i32(l1 == f)|0 != 0 {
		g = f
		goto p
	}
	G = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al <= G {
		g = f
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		g = f
		goto p
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H+G))))
	g = int32(uint32(am)>>6) & 1
p:
	if g == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	an = Fn6330(m, l0, 8951942)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto B
	}
	d = c
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, w, f, x, l, g, i, y, z, A, d, B, C, h, D, E int32
	var F, G, H, I, J, K, L, N, O, n, o, P, p, Q, q, r int32
	var R, S, T, U, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, j, s, aj, ak, t, u, al, v, c int32
	k = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	if l1 == k {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = x
f:
	if l <= 0 {
		c = 1
		goto b
	}
	g = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = 0
	if base.B2i32(l1 == i)|base.B2i32(g < i) != 0 {
		d = i
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if y <= g {
		d = 0
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(b, uint32(z+g<<2)))
	d = A
c:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = 8993003
	*(*int32)(unsafe.Add(b, uint32(f))) = l3
	m.StepsLeft = a - 1
	B = Fn6342(m, l2, 8503683, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		goto h
	}
	h = 0
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	switch D {
	case 0:
		goto i
	case 1:
		goto j
	default:
		c = h
	}
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return c
e:
	l = -1
	goto f
k:
	c = t
	goto b
a:
	m.StepsLeft = a
	return 0
h:
	c = 0
	goto b
d:
	if s <= 0 {
		c = j
		goto b
	}
	m.StepsLeft = a - 1
	aj = Fn6330(m, l2, 8992977)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj <= 0 {
		c = j
		goto b
	}
	t = 1
	u = g + t
	if l1 == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(b, uint32(l1)))
	v = al
m:
	if u < v {
		g = u
		goto g
	}
	goto k
j:
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	P = *(*int32)(unsafe.Add(b, uint32(o)+4))
	p = *(*int32)(unsafe.Add(b, uint32(n)))
	Q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	q = *(*int32)(unsafe.Add(b, uint32(o)))
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	R = Fn6568(m, r)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn6568(m, q)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn6545(m, l2, r)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		goto n
	}
	m.StepsLeft = a - 1
	X = Fn6330(m, l2, 8853619)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto o
	}
	e = 0
	m.StepsLeft = a - 1
	Z = Fn6883(m, l2, R, Q, e)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	ab = Fn6330(m, l2, 8949780)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab <= 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn6545(m, l2, q)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	af = Fn6330(m, l2, 8853619)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af <= 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	ah = Fn6883(m, l2, T, P, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = e
	s = ah
	goto d
i:
	E = *(*int32)(unsafe.Add(b, uint32(d)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E)))
	m.StepsLeft = a - 1
	G = Fn6545(m, l2, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn6330(m, l2, 8949780)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		c = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+4))
	L = *(*int32)(unsafe.Add(b, uint32(K)+4))
	m.StepsLeft = a - 1
	N = Fn6545(m, l2, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = h
	s = N
	goto d
n:
	c = 0
	goto b
o:
	c = 0
	goto b
l:
	v = -1
	goto m
}
func Fn7778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, H, j, I, J, p, k, q, r, K, L, s, N, O, P, Q int32
	var R, S, ac, T, U, ad, t, V, u, v, w, l, W, x, y, d int32
	var ae, af, z, ag, ah, ai, aj, X, ak, al, am, an, c, n, ao, ap int32
	var Y, aq, Z, A, B, ar, as, at, C, au, g, o, av, e, aw, aa int32
	var D, E, F, ax, ay, ab, az, h, i, aA, aB, G int32
	f = 0
	H = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if H == f {
		D = f
		E = f
		F = 124
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	I = 8671332
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		goto g
	}
	p = j + 1
	k = I
	q = 7
	r = J
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 0
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(q == K)|(base.B2i32(r != L)|base.B2i32(L == K)) != 0 {
		P = k
		Q = r
		goto i
	}
	s = 1
	N = k + s
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if O != 0 {
		p = p + s
		k = N
		q = q - s
		r = O
		goto h
	}
	P = N
	Q = 0
i:
	R = P
	S = Q
j:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if S-ac == 0 {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	V = int32(*(*uint8)(unsafe.Add(b, _consts[41])))
	if base.B2i32(t == 0)|base.B2i32(t != V) != 0 {
		x = t
		y = V
		goto e
	}
	u = j + 1
	v = 8671431
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if l == 0 {
		x = l
		y = w
		goto e
	}
	W = 1
	if l == w {
		u = u + W
		v = v + W
		goto l
	}
	x = l
	y = w
e:
	if x-y != 0 {
		G = f
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6587(m, 13225512)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d == 0 {
		G = -1
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	z = Fn7772(m, l1, af)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if z == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	al = Fn8497(m, d, z)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7773(m, l1, z)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	n = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	Fn6858(m, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if al == 0 {
		h = c
		i = n
		goto b
	}
	if c == 0 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)))
	Y = ap
o:
	if Y <= 0 {
		h = c
		i = n
		goto b
	}
	if c == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(b, uint32(c)))
	Z = aq
q:
	A = Z - 1
	B = 0
	if base.B2i32(c == B)|base.B2i32(A < B) != 0 {
		C = B
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)))
	if ar <= A {
		C = 0
		goto f
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+4))
	at = *(*int32)(unsafe.Add(b, uint32(as+A<<2)))
	C = at
f:
	au = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if au != 0 {
		goto r
	}
	g = 0
	o = c
s:
	av = *(*int32)(unsafe.Add(b, uint32(l0)))
	if av != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	e = Fn6587(m, 13245524)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if e == 0 {
		goto u
	}
	if g != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = o
	aa = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = aa
	m.StepsLeft = a
	return aa
d:
	m.StepsLeft = a
	return G
b:
	m.StepsLeft = a - 1
	Fn6264(m, i, 3457)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6264(m, h, 3207)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = -1
	goto d
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8671849)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, F, ab, ab)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	h = D
	i = E
	goto b
r:
	D = c
	E = n
	F = 161
	goto c
g:
	R = I
	S = 0
	goto j
k:
	T = 0
	m.StepsLeft = a - 1
	U = Fn7780(m, l1, H)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if U != 0 {
		g = U
		o = T
		goto s
	}
	h = T
	i = f
	goto b
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	Fn6858(m, d)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8671849)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 150, X, X)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
n:
	Y = -1
	goto o
p:
	Z = -1
	goto q
t:
	D = o
	E = g
	F = 160
	goto c
u:
	h = o
	i = g
	goto b
v:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	m.StepsLeft = a
	return 1
}
func Fn8151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, h, d, c, i, j, R, t, u, S, T, U, v, w, V, x int32
	var W, y, e, k, X, l, Y, z, A, Z, B, aa, C, ab, f, n int32
	var ac, o, ad, D, E, ae, F, af, G, H, I, J, ag, K, L, g int32
	var p, ah, q, ai, N, O, aj, P, Q, r int32
	s = 0
	h = s
	d = s
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = l1 + d
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = -1
	R = base.B2i32(i == j)
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if R == base.B2i32(t != j) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if u != -1 {
		goto g
	}
h:
	if i == j {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == i {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != t {
		goto a
	}
c:
	v = l1 + h*40
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto l
	}
d:
	K = l1 + d
	L = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if L == 0 {
		goto m
	}
	g = I
	p = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	q = Fn6282(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	m.StepsLeft = b - 1
	N = Fn6282(m, ai)
	a = m.M
	b = m.StepsLeft
	if q != N {
		P = N
		goto o
	}
	O = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj != 0 {
		g = g + O
		p = p + O
		goto n
	}
	P = q
o:
	if q-P == 0 {
		r = v
		goto b
	}
a:
	Q = d + 40
	if l2*40 != Q {
		h = h + 1
		d = Q
		goto f
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return r
m:
	r = K
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S&u == 0 {
		goto a
	}
	goto h
i:
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if w != V {
		goto a
	}
	r = v
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	switch W {
	case 0, 2:
	default:
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if y == 0 {
		goto e
	}
	e = x
	k = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	l = Fn6282(m, X)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	z = Fn6282(m, Y)
	a = m.M
	b = m.StepsLeft
	if l != z {
		B = z
		goto q
	}
	A = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Z != 0 {
		e = e + A
		k = k + A
		goto p
	}
	B = l
q:
	if l-B != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = 0
	H = aa
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	m.StepsLeft = b
	return c
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1+d+24)))
	if C == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = ab
	n = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	o = Fn6282(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	D = Fn6282(m, ad)
	a = m.M
	b = m.StepsLeft
	if o != D {
		F = D
		goto t
	}
	E = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ae != 0 {
		f = f + E
		n = n + E
		goto s
	}
	F = o
t:
	if o-F != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = af
	H = 0
	goto r
k:
	m.StepsLeft = b
	return 0
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != J {
		goto a
	}
	goto d
	goto d
}
func Fn8175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, n, c, e, f, o, p, q, r, s, t, u, v, w, x, y int32
	var j, z, A, g, B, C, h, D, E, F, G, H, I, J, K, k int32
	var L, l, N, O, P, Q, R, S, T, U, V, W, d int32
	i = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	f = Fn8235(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f <= 407 {
		goto e
	}
	if f == 408 {
		goto f
	}
	if f != 920 {
		goto d
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	switch s - 2 {
	case 0:
		goto h
	default:
		d = 0
	case 3:
		goto i
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	T = Fn8152(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11740(m, V, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = T
	goto b
i:
	m.StepsLeft = b - 1
	O = Fn8234(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn7270(m, O, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = Q
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	goto c
d:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, k, 8402666)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 224, l, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = k
	goto b
f:
	j = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 5 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn7235(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+48))
	m.StepsLeft = b - 1
	h = Fn6427(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if h == 0 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn6929(m, E, F, 2, c+12, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = G
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	m.StepsLeft = b - 1
	Fn6431(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	w = Fn8231(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(w)+64))
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = y
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	if f == 28 {
		goto g
	}
	if f != 116 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 2 {
		goto j
	}
	d = 0
	goto b
h:
	m.StepsLeft = b - 1
	t = Fn8234(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = v
	goto c
}
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, e, A, B, o, C, D, E, F, G, H, I, i, J, j int32
	var p, q, k, g, l, K, L, N, h, O, r, P, Q, n, s, t int32
	var u, R, S, c, T, v, U, w, V, x, W, X, y, Y, f int32
	d = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if base.B2i32(l1 == d)|base.B2i32(l4 == d) == d {
		goto f
	}
	if l0 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn8221(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		f = 1
		goto b
	}
c:
	i = e + 12
	if l2 != 0 {
		goto j
	}
	u = 0
	if l1 == u {
		c = u
		goto d
	}
	m.StepsLeft = b - 1
	R = Fn8828(m, i, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
d:
	if l4|c == 0 {
		goto k
	}
	x = 1
	if l0 == 0 {
		f = x
		goto b
	}
	if l4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if c != 0 {
		goto n
	}
	y = -1
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
p:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	f = x
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8660102)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 786691, o, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = d
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if E == 0 {
		goto i
	}
	goto h
j:
	if l3 == -1 {
		goto q
	}
	j = l3
r:
	if i != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, _consts[42]))
	if p != 0 {
		goto u
	}
	k = 15
v:
	g = k
	l = k<<2 + 13264956
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= 15 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	N = Fn6266(m, L, g-16)
	a = m.M
	b = m.StepsLeft
	h = N
y:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if O&1 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	P = Fn18585(m, r)
	a = m.M
	b = m.StepsLeft
	if P != j {
		goto e
	}
	m.StepsLeft = b - 1
	Q = Fn6307(m, r, l2, j)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		t = h
		goto z
	}
e:
	n = 1
	s = g - n
	if uint32(n) < uint32(s+n) {
		g = s
		l = l - 4
		goto w
	}
A:
	t = 0
z:
	c = t
	goto d
q:
	m.StepsLeft = b - 1
	J = Fn18585(m, l2)
	a = m.M
	b = m.StepsLeft
	j = J
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto t
u:
	m.StepsLeft = b - 1
	q = Fn6265(m, p)
	a = m.M
	b = m.StepsLeft
	if q < -14 {
		goto A
	}
	k = q + 15
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	h = K
	goto y
k:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, v, 8660102)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 156, w, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = v
	goto b
l:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l4
	goto m
n:
	if l1 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	y = X
	goto o
}
func Fn8295(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, x, c, y, z, g, A, h, B, l, C, e, n, i, D, E int32
	var F, o, G, p, H, q, I, r, J, j, K, s, L, N, O, t int32
	var P, Q, R, S, T, U, u, k, V, v, W, w, X, Y, Z, d int32
	f = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 912 {
		d = f
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	h = Fn7234(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(h)+72))
	if l == 0 {
		goto e
	}
	C = m.G0
	e = C - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 0
	n = 12
	i = c + 4
	m.StepsLeft = a - 1
	D = Fn7896(m, l, c+n, c+8, i, e+n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		j = f
		goto c
	}
	if i == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(i)))
	if 0 <= F {
		goto d
	}
	p = 150
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, q, 8594653)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, p, r, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = q
c:
	m.G0 = e + 16
	if j == 0 {
		d = f
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	s = Fn8576(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s <= 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	R = Fn6495(m, Q)
	b = m.M
	a = m.StepsLeft
	S = base.I32_div_s(R+7, int32(8))
	T = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	U = Fn6495(m, T)
	b = m.M
	a = m.StepsLeft
	u = 1
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if S-s-base.B2i32(U&7 == u) < k {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(g)+36)) = k
	Y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = Y
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = k
	Z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(g)+28)) = Z
	d = u
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	d = 1
	goto b
d:
	o = 1
	G = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if G == o {
		j = o
		goto c
	}
	p = 139
	goto f
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8445436)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 143, t, t)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = f
	goto b
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, v, 8445436)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 150, w, w)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = v
	goto b
}
func Fn8481(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, h, x, i, y, j, z, A, k, B, l, C, n, d int32
	var D, E, o, F, G, H, I, p, g, J, K, L, N, q, O, r int32
	var P, Q, R, s, t, S, f, T, U, V, W, X, u, Y, Z, e int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	if j == 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = l0 + base.B2i32(n == 45)
	D = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if D != 48 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if E|32 != 120 {
		goto c
	}
	o = d + 2
	m.StepsLeft = a - 1
	F = Fn6552(m, c+12, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = o
	g = F
f:
	if g != 0 {
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6498(m, K)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, q, 8802991)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 100, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, h, 8802991)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 109, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, k, 8802991)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524291, l, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = k
	goto b
i:
	if n == 45 {
		goto j
	}
	s = 1
k:
	t = 0
	S = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	f = Fn6626(m, S, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6498(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	if s == 0 {
		goto m
	}
n:
	e = f
	goto b
c:
	m.StepsLeft = a - 1
	H = Fn6553(m, c+12, d)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = d
	g = H
	goto f
g:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(p+g))))
	if J == 0 {
		goto i
	}
	goto h
j:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	s = base.B2i32(base.B2i32(R == 0) != 0)
	goto k
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8802991)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 101, u, u)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = t
	goto b
m:
	Z = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = Z | 256
	goto n
}
func Fn8734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, g, p, q, r, s, f, t, j, u, v, w, x, y, z int32
	var A, B, C, D, E, e, l, h, F, i, G, H, k, I, J, K int32
	var L, N, d int32
	var n, O, P int64
	o = m.G0
	c = o - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = l3
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	p = Fn8695(m, g, c+212)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if r != 6 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if s == 0 {
		goto h
	}
	e = c + 32
	l = c + 80
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 128
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8719398
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(h))) = n
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = F
	O = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = P
	i = 0
	m.StepsLeft = b - 1
	G = Fn8413(m, g, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		d = i
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if k == 0 {
		d = i
		goto b
	}
	if l3 != 0 {
		goto i
	}
j:
	if l4 != 0 {
		goto k
	}
c:
	d = 3
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
f:
	d = 0
	goto b
g:
	d = 2
	goto b
d:
	m.StepsLeft = b - 1
	Fn6418(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = 0
	goto b
h:
	m.StepsLeft = b - 1
	f = Fn8714(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		d = 0
		goto b
	}
	if l4 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn6416(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	v = Fn6558(m, 912)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn8025(m, l4, v, 16, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6418(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6418(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	goto b
e:
	m.StepsLeft = b - 1
	B = Fn6558(m, 912)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn8025(m, l3, B, 16, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	d = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	m.StepsLeft = b - 1
	I = Fn8022(m, c+220, h, k)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = i
		goto b
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 80
	m.StepsLeft = b - 1
	K = Fn8022(m, c+216, c+12, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = i
		goto b
	}
	goto c
	goto c
}
func Fn8772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, d, f, k, y, z, A, l, B, g, C, D, n, E, o int32
	var F, p, G, H, I, q, J, c, h, K, i, L, N, O, r, P int32
	var s, Q, R, S, T, t, U, u, V, W, X, Y, e, v, Z, aa int32
	var ab, w int32
	j = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	k = -1
	y = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if y == j {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if A == 0 {
		goto c
	}
	l = 0
	B = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if B == l {
		c = l
		h = k
		goto d
	}
	m.StepsLeft = a - 1
	g = Fn6417(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn7839(m, f, g+8)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = p
	if 0 < p {
		c = g
		h = 16
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8699346)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 524301, q, q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = g
b:
	v = 0
	Z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11740(m, Z, 8993003, v)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6418(m, e)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = v
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return w
d:
	K = *(*int32)(unsafe.Add(b, uint32(f)+64))
	m.StepsLeft = a - 1
	i = Fn6626(m, K, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	s = Fn6599(m, i, d+12)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6418(m, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s <= 0 {
		goto h
	}
	m.StepsLeft = a - 1
	u = Fn6558(m, 116)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u == 0 {
		e = c
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	X = Fn7412(m, l0, u, h, c, W, s)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		w = 1
		goto f
	}
	e = c
	goto b
c:
	c = 0
	h = k
	goto d
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, n, 8699346)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = n
	goto b
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8699346)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 524301, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = c
	goto b
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8699346)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 524301, t, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn8777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, s, d, i, t, u, v, j, w, c, x, y, k, z, l, A int32
	var B, n, C, D, E, o, F, G, H, f, I, J, K, p, L, g int32
	var N, O, P, Q, q, R, S, T, U, V, W, X, Y, e, Z, r int32
	h = 0
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if i != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689524)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 101, j, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = h
b:
	m.StepsLeft = a - 1
	Fn6418(m, e)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = 0
e:
	m.G0 = d + 16
	m.StepsLeft = a
	return r
f:
	m.StepsLeft = a - 1
	c = Fn6417(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	n = Fn7839(m, B, c+8)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	if n <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 16
	G = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(b, uint32(G)+68))
	m.StepsLeft = a - 1
	f = Fn6626(m, H, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	g = Fn6599(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6421(m, f)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g <= 0 {
		goto j
	}
	m.StepsLeft = a - 1
	S = Fn6558(m, 116)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	V = Fn7886(m, l0, S, 16, c, U, g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		r = 1
		goto e
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11742(m, X, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = c
	goto b
c:
	t = *(*int32)(unsafe.Add(b, uint32(i)+68))
	if t != 0 {
		goto f
	}
	goto d
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, k, 8689524)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 524301, l, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = k
	goto b
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689524)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = c
	goto b
i:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689524)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 109, p, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = c
	goto b
j:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689524)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11734(m, 10, 109, q, q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn8805(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, q, r, s, t, u, h, v, i, f, w, g, x, y int32
	var z, j, A, B, C, D, k, E, F, G, H, I, J, l, K, L int32
	var N, n, o, O, P, e int32
	var Q, R, S, T, U, V, W int64
	p = m.G0
	c = p - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = W
	q = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	r = Fn8801(m, c+8, c+4, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	i = 1
	f = c + 16
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w | i
	m.StepsLeft = b - 1
	g = Fn7000(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g <= 0 {
		goto d
	}
	m.StepsLeft = b - 1
	C = Fn6558(m, 408)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	G = Fn7886(m, l0, C, k, E, F, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8689459)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 524301, l, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11742(m, L, g, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = k
e:
	o = 0
	if n != 16 {
		e = o
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn6418(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = o
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8689459)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 142, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 0
	goto b
d:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8689459)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 524304, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = B
	goto e
}
func Fn8838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, c, o, B, p, f, q, g, r, h, s, C, i, t, e int32
	var j, u, v, k, D, w, E, x, F, y, G, z, H, l int32
	var d int64
	n = 0
	A = m.G0
	c = A - 80
	m.G0 = c
	if l0 == n {
		goto c
	}
	p = l0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	*(*int64)(unsafe.Add(a, uint32(c+32))) = d
	*(*int64)(unsafe.Add(a, uint32(c+24))) = d
	f = c + 16
	*(*int64)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 64
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if uint32(l2) <= 63 {
		goto e
	}
	if l1 == 0 {
		goto a
	}
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = l1 + e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == 0 {
		goto a
	}
	v = 8
	k = c + v + e
	D = u & 223
	*(*uint8)(unsafe.Add(a, uint32(k+v))) = uint8(D)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if w == 0 {
		goto a
	}
	E = w & 223
	*(*uint8)(unsafe.Add(a, uint32(k+9))) = uint8(E)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if x == 0 {
		goto a
	}
	F = x & 223
	*(*uint8)(unsafe.Add(a, uint32(k+10))) = uint8(F)
	y = e + 3
	if y != 63 {
		e = y
		goto f
	}
a:
	G = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	z = Fn6396(m, G, c+8)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	l = H
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return l
c:
	m.StepsLeft = b - 1
	o = Fn8834(m, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto h
	}
	if o == 0 {
		l = n
		goto b
	}
	p = o
	goto d
h:
	m.StepsLeft = b
	return 0
e:
	q = 0
	if base.B2i32(l1 == q)|base.B2i32(l2 == q) != 0 {
		goto a
	}
	g = l1
	r = l2
	h = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if s == 0 {
		goto a
	}
	C = s & 223
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(C)
	i = 1
	t = r - i
	if t != 0 {
		g = g + i
		r = t
		h = h + i
		goto i
	}
	goto a
g:
	l = 0
	goto b
}
func Fn8881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, z, u, A, R, B, C, k, S, T, l, D, v, E, U int32
	var F, G, n, V, W, o, H, w, I, X, J, K, x, Y, d, e int32
	var h, p, Z, L, f, i, q, aa, N, ab, g, j, r, ac, O, ad int32
	var s, y, ae, af, ag, t int32
	var ah, ai, aj, ak, P, al, am int64
	Q = m.G0
	c = Q - 160
	m.G0 = c
	if l1 == 0 {
		d = l2
		e = l3
		goto a
	}
	if l3 != 0 {
		l = l3
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		goto d
	}
	u = l1
	A = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	R = Fn18578(m, 8426843, A)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto i
	}
	B = u + 20
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		u = B
		A = C
		goto h
	}
d:
	k = 0
j:
	if k == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if S != 4 {
		t = 0
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = T
c:
	if l2 != 0 {
		o = l2
		goto e
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto f
	}
	v = l1
	E = D
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	U = Fn18578(m, 8535465, E)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto m
	}
	F = v + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		v = F
		E = G
		goto l
	}
f:
	n = 0
n:
	if n == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if V != 4 {
		t = 0
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = W
e:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H == 0 {
		goto g
	}
	w = l1
	I = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	X = Fn18578(m, 8668577, I)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		goto q
	}
	J = w + 20
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		w = J
		I = K
		goto p
	}
g:
	x = 0
r:
	if x == 0 {
		d = o
		e = l
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Y == 4 {
		d = o
		e = l
		goto a
	}
	t = 0
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return t
a:
	if e != 0 {
		goto s
	}
	f = c + 32
t:
	if d != 0 {
		goto u
	}
	g = f
v:
	if l4 != 0 {
		goto w
	}
	s = g
x:
	y = c + 12
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(y))) = P
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ae
	al = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(s))) = am
	m.StepsLeft = b - 1
	af = Fn8655(m, l0, c+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto y
	}
	t = af
	goto b
i:
	k = u
	goto j
k:
	l = 0
	goto c
m:
	n = v
	goto n
o:
	o = 0
	goto e
q:
	x = w
	goto r
s:
	h = c + 32
	p = 0
	if base.B2i32(e == p)|p == p {
		goto z
	}
	L = p
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8426843
	f = c + 52
	goto t
z:
	m.StepsLeft = b - 1
	Z = Fn18585(m, e)
	a = m.M
	b = m.StepsLeft
	L = Z
	goto A
u:
	i = c + 12
	q = 0
	if base.B2i32(d == q)|q == q {
		goto B
	}
	N = q
C:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = 8535465
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	ah = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	g = f + 20
	goto v
B:
	m.StepsLeft = b - 1
	aa = Fn18585(m, d)
	a = m.M
	b = m.StepsLeft
	N = aa
	goto C
w:
	j = c + 12
	r = 0
	if base.B2i32(l4 == r)|r == r {
		goto D
	}
	O = r
E:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8498048
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ad
	aj = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	s = g + 20
	goto x
D:
	m.StepsLeft = b - 1
	ac = Fn18585(m, l4)
	a = m.M
	b = m.StepsLeft
	O = ac
	goto E
y:
	m.StepsLeft = b
	return 0
}
func Fn9472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, o, p, q, r, F, d, s, i, t, u, e, v, f, g int32
	var G, j, H, w, I, x, J, k, y, z, l, n, A, K, B, C int32
	var D, L, N int32
	var h int64
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = -1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	o = l1 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	r = 64 - q
	if r != 0 {
		goto c
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	Fn9471(m, l1, o, F)
	a = m.M
	b = m.StepsLeft
	if p&3 != 0 {
		goto e
	}
	d = l0
f:
	s = p + 3
	i = int32(uint32(s) >> 2)
	if i == 0 {
		goto a
	}
	t = i & 3
	u = 0
	if 16 <= uint32(s) {
		goto g
	}
	y = u
h:
	z = y << 2
	l = d + z
	n = l1 + z
	A = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	B = 4
	C = A - 1
	if C != 0 {
		l = l + B
		n = n + B
		A = C
		goto i
	}
a:
	if l0 != d {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn6408(m, l1, 120)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return 1
c:
	base.MemoryFill(m, o+q, int32(0), r)
	goto d
e:
	d = c
	goto f
g:
	e = 0
	v = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + d
	g = l1 + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	j = 4
	H = *(*int32)(unsafe.Add(a, uint32(g+j)))
	*(*int32)(unsafe.Add(a, uint32(f+j))) = H
	w = 8
	I = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = I
	x = 12
	J = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = J
	k = v + j
	if i&1073741820 != k {
		e = e + 16
		v = k
		goto l
	}
	if t == 0 {
		goto a
	}
	y = k
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if D != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn6408(m, d, 32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto k
m:
	base.MemoryCopy(m, l0, d, D)
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn9637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, d, e, x, q, i, c, y, z, A, B, C, D, E, F int32
	var r, G, H, j, s, k, o, I, l, J, K, p, L, N, O, P int32
	var Q, R, S, T, t, n, u, v, g, U, V, h int32
	f = 0
	w = m.G0
	d = w - 80
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn8576(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e <= 0 {
		h = f
		goto c
	}
	q = base.I32_div_u_s(l6, e)
	if l5 == 0 {
		h = f
		goto c
	}
	i = q + base.B2i32(l6 != q*e)
	if 255 < uint32(i) {
		h = f
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn8660(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		h = f
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn8657(m, c, l1, l2, l0, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		g = f
		goto d
	}
	if i == 0 {
		goto e
	}
	B = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(B)
	m.StepsLeft = a - 1
	C = Fn8658(m, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn8658(m, c, d+15, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	r = d + 16
	m.StepsLeft = a - 1
	G = Fn8659(m, c, r, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if uint32(e) < uint32(l6) {
		goto f
	}
	j = l6
g:
	if j != 0 {
		goto h
	}
i:
	s = 1
	if i == s {
		g = s
		goto d
	}
	k = j
	o = 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = o + 1
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(I)
	l = 0
	m.StepsLeft = a - 1
	J = Fn8657(m, c, l, l, l, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	p = d + 16
	m.StepsLeft = a - 1
	L = Fn8658(m, c, p, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn8658(m, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Q = Fn8658(m, c, d+15, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	S = Fn8659(m, c, p, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	t = l6 - k
	if uint32(e) < uint32(t) {
		goto k
	}
	n = t
l:
	if n != 0 {
		goto m
	}
n:
	u = 1
	v = o + u
	if uint32(v) < uint32(i) {
		k = k + n
		o = v
		goto j
	}
	g = u
d:
	m.StepsLeft = a - 1
	Fn6408(m, d+16, 64)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8661(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = g
c:
	m.G0 = d + 80
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	g = 1
	goto d
b:
	g = 0
	goto d
f:
	j = e
	goto g
h:
	base.MemoryCopy(m, l5, r, j)
	goto i
k:
	n = e
	goto l
m:
	base.MemoryCopy(m, k+l5, p, n)
	goto n
}
func Fn9695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, w, d, x, y, k, z, j, A, B, C, D, E, r, l, i int32
	var F, c, G, H, I, J, s, K, t, e, L, N, O, P, o, Q int32
	var R, S, T, U, p, u, q, v, f, g, h, V, W, X int32
	n = 0
	w = m.G0
	d = w - 80
	m.G0 = d
	m.StepsLeft = a - 1
	x = Fn8651(m, l0, l1, l2, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		q = n
		goto c
	}
	m.StepsLeft = a - 1
	k = Fn8650(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn8649(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	if l3 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	D = Fn8653(m, j, d+16, d+12, 64)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		p = j
		goto d
	}
	r = j
	l = l5
	i = l6
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7015(m, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn8649(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	I = Fn8652(m, c, d+16, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		q = c
		goto c
	}
	if uint32(i) <= uint32(k) {
		e = 0
		goto f
	}
	m.StepsLeft = a - 1
	s = Fn8649(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto f
	}
	t = 0
	f = t
	g = t
	h = c
b:
	m.StepsLeft = a - 1
	Fn7015(m, h)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7015(m, g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, d+16, 64)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.G0 = d + 80
	m.StepsLeft = a
	return f
c:
	v = 0
	f = v
	g = v
	h = q
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	q = n
	goto c
d:
	u = 0
	f = u
	g = p
	h = u
	goto b
g:
	m.StepsLeft = a - 1
	B = Fn8652(m, j, l3, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		p = j
		goto d
	}
	goto h
k:
	f = o
	g = e
	h = 0
	goto b
j:
	p = 0
	goto d
f:
	if l3 == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	L = Fn8652(m, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = 0
		g = e
		h = c
		goto b
	}
l:
	if uint32(i) <= uint32(k) {
		goto m
	}
	o = 0
	m.StepsLeft = a - 1
	Q = Fn8653(m, c, l, o, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		f = o
		g = e
		h = c
		goto b
	}
	m.StepsLeft = a - 1
	Fn7015(m, c)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn8653(m, e, d+16, d+12, 64)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		r = e
		l = l + k
		i = i - k
		goto i
	}
	goto k
m:
	m.StepsLeft = a - 1
	O = Fn8653(m, c, d+16, d+12, 64)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto n
	}
	if i != 0 {
		goto o
	}
p:
	f = 1
	g = e
	h = c
	goto b
n:
	f = 0
	g = e
	h = c
	goto b
o:
	base.MemoryCopy(m, l, d+16, i)
	goto p
}
func Fn9755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, A, as, B, C, d, at, au, av, D, e, E, aw, F, G int32
	var f, ax, ay, az, H, g, I, aA, J, K, h, aB, aC, aD, L, i int32
	var N, aE, O, P, j, aF, aG, aH, Q, k, R, aI, S, T, l, aJ int32
	var aK, aL, U, n, V, aM, W, X, o, aN, aO, aP, Y, p, Z, aQ int32
	var aa, ab, q, aR, aS, aT, ac, r, ad, aU, ae, af, s, aV, aW, aX int32
	var ag, t, ah, aY, ai, aj, u, aZ, a0, a1, ak, v, al, a2, am, an int32
	var w, a3, a4, ao, x, ap, a5, aq, ar, y, a6, a7 int32
	var a8, a9 int64
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto c
	}
	c = l1
	A = z
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	as = Fn18578(m, 8648399, A)
	b = m.M
	a = m.StepsLeft
	if as == 0 {
		goto z
	}
	B = c + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		c = B
		A = C
		goto y
	}
c:
	d = 0
A:
	if d == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	au = Fn6706(m, d, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto d
	}
b:
	m.StepsLeft = a
	return 0
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	if D == 0 {
		goto e
	}
	e = l1
	E = D
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aw = Fn18578(m, 8612652, E)
	b = m.M
	a = m.StepsLeft
	if aw == 0 {
		goto C
	}
	F = e + 20
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	if G != 0 {
		e = F
		E = G
		goto B
	}
e:
	f = 0
D:
	if f == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	ay = Fn6706(m, f, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto f
	}
	goto b
z:
	d = c
	goto A
a:
	m.StepsLeft = a
	return 0
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	if H == 0 {
		goto g
	}
	g = l1
	I = H
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aA = Fn18578(m, 8585679, I)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		goto F
	}
	J = g + 20
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	if K != 0 {
		g = J
		I = K
		goto E
	}
g:
	h = 0
G:
	if h == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	aC = Fn6712(m, h, aB)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto h
	}
	goto b
C:
	f = e
	goto D
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L == 0 {
		goto i
	}
	i = l1
	N = L
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aE = Fn18578(m, 8585664, N)
	b = m.M
	a = m.StepsLeft
	if aE == 0 {
		goto I
	}
	O = i + 20
	P = *(*int32)(unsafe.Add(b, uint32(O)))
	if P != 0 {
		i = O
		N = P
		goto H
	}
i:
	j = 0
J:
	if j == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	m.StepsLeft = a - 1
	aG = Fn6712(m, j, aF)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto j
	}
	goto b
F:
	h = g
	goto G
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		goto k
	}
	k = l1
	R = Q
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn18578(m, 8586014, R)
	b = m.M
	a = m.StepsLeft
	if aI == 0 {
		goto L
	}
	S = k + 20
	T = *(*int32)(unsafe.Add(b, uint32(S)))
	if T != 0 {
		k = S
		R = T
		goto K
	}
k:
	l = 0
M:
	if l == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	aK = Fn6712(m, l, aJ)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto l
	}
	goto b
I:
	j = i
	goto J
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)))
	if U == 0 {
		goto m
	}
	n = l1
	V = U
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn18578(m, 8586001, V)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		goto O
	}
	W = n + 20
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	if X != 0 {
		n = W
		V = X
		goto N
	}
m:
	o = 0
P:
	if o == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	aO = Fn6712(m, o, aN)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto n
	}
	goto b
L:
	l = k
	goto M
n:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Y == 0 {
		goto o
	}
	p = l1
	Z = Y
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aQ = Fn18578(m, 8585898, Z)
	b = m.M
	a = m.StepsLeft
	if aQ == 0 {
		goto R
	}
	aa = p + 20
	ab = *(*int32)(unsafe.Add(b, uint32(aa)))
	if ab != 0 {
		p = aa
		Z = ab
		goto Q
	}
o:
	q = 0
S:
	if q == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	aS = Fn6712(m, q, aR)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto p
	}
	goto b
O:
	o = n
	goto P
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ac == 0 {
		goto q
	}
	r = l1
	ad = ac
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aU = Fn18578(m, 8585920, ad)
	b = m.M
	a = m.StepsLeft
	if aU == 0 {
		goto U
	}
	ae = r + 20
	af = *(*int32)(unsafe.Add(b, uint32(ae)))
	if af != 0 {
		r = ae
		ad = af
		goto T
	}
q:
	s = 0
V:
	if s == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	m.StepsLeft = a - 1
	aW = Fn6712(m, s, aV)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto r
	}
	goto b
R:
	q = p
	goto S
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ag == 0 {
		goto s
	}
	t = l1
	ah = ag
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aY = Fn18578(m, 8463099, ah)
	b = m.M
	a = m.StepsLeft
	if aY == 0 {
		goto X
	}
	ai = t + 20
	aj = *(*int32)(unsafe.Add(b, uint32(ai)))
	if aj != 0 {
		t = ai
		ah = aj
		goto W
	}
s:
	u = 0
Y:
	if u == 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	m.StepsLeft = a - 1
	a0 = Fn6712(m, u, aZ)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto t
	}
	goto b
U:
	s = r
	goto V
t:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ak == 0 {
		goto u
	}
	v = l1
	al = ak
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a2 = Fn18578(m, 8669590, al)
	b = m.M
	a = m.StepsLeft
	if a2 == 0 {
		goto aa
	}
	am = v + 20
	an = *(*int32)(unsafe.Add(b, uint32(am)))
	if an != 0 {
		v = am
		al = an
		goto Z
	}
u:
	w = 0
ab:
	if w == 0 {
		goto v
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(l0)+104))
	m.StepsLeft = a - 1
	a3 = Fn6718(m, w, a8)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto v
	}
	goto b
X:
	u = t
	goto Y
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ao == 0 {
		goto w
	}
	x = l1
	ap = ao
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a5 = Fn18578(m, 8602388, ap)
	b = m.M
	a = m.StepsLeft
	if a5 == 0 {
		goto ad
	}
	aq = x + 20
	ar = *(*int32)(unsafe.Add(b, uint32(aq)))
	if ar != 0 {
		x = aq
		ap = ar
		goto ac
	}
w:
	y = 0
ae:
	if y == 0 {
		goto x
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	a6 = Fn6718(m, y, a9)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto x
	}
	goto b
aa:
	w = v
	goto ab
x:
	m.StepsLeft = a
	return 1
ad:
	y = x
	goto ae
}
func Fn9784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, o, N, f, g, p, O, q, h, r, P, s, t, i, u int32
	var Q, R, S, T, v, U, V, w, j, x, W, y, z, k, A, X int32
	var Y, Z, aa, ab, ac, B, l, C, ad, D, E, F, n, G, ae, af int32
	var e, ag, H, I, ah, ai, J, aj, K, ak, al, am, d int32
	L = m.G0
	c = L - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if o == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(o)+4))
	f = N
g:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	p = 1
	if l1 == g {
		d = p
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	if O == 0 {
		d = p
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if q == 0 {
		goto c
	}
	h = l1
	r = q
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn18578(m, 8397658, r)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto i
	}
	s = h + 20
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	if t != 0 {
		h = s
		r = t
		goto h
	}
c:
	i = 0
j:
	if i != 0 {
		goto k
	}
l:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto d
	}
	j = l1
	x = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn18578(m, 8702323, x)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto n
	}
	y = j + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		j = y
		x = z
		goto m
	}
d:
	k = 0
o:
	if k != 0 {
		goto p
	}
q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto e
	}
	l = l1
	C = B
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ad = Fn18578(m, 8426843, C)
	b = m.M
	a = m.StepsLeft
	if ad == 0 {
		goto s
	}
	D = l + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		l = D
		C = E
		goto r
	}
e:
	F = 0
t:
	if F == 0 {
		d = 1
		goto b
	}
	n = 0
	G = l0 + 4
	m.StepsLeft = a - 1
	ae = Fn8879(m, G, l1, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		d = n
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(G)))
	if e != 0 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	al = Fn8882(m, l0, l1, 8830214, 0, f)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = al
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	f = 0
	goto g
i:
	i = h
	goto j
k:
	u = 0
	m.StepsLeft = a - 1
	Q = Fn6724(m, i, c+12, u, c+8)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = u
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	m.StepsLeft = a - 1
	Fn11740(m, S, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		v = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+168)) = v
		U = *(*int32)(unsafe.Add(b, uint32(c)+12))
		*(*int32)(unsafe.Add(b, uint32(l0)+152)) = U
		V = *(*int32)(unsafe.Add(b, uint32(c)+8))
		*(*int32)(unsafe.Add(b, uint32(l0)+160)) = V
		*(*int32)(unsafe.Add(b, uint32(c)+12)) = v
		goto l
	}
a:
	m.StepsLeft = a
	return 0
n:
	k = j
	goto o
p:
	A = 0
	m.StepsLeft = a - 1
	X = Fn6724(m, k, c+12, A, c+8)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = A
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	m.StepsLeft = a - 1
	Fn11740(m, Z, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+168)) = 0
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+156)) = ab
	ac = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+164)) = ac
	goto q
s:
	F = l
	goto t
u:
	if e == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(b, uint32(e)+12))
	H = 1
	I = int32(uint32(ag)>>(uint(H)%32)) & H
x:
	if I != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	K = Fn8576(m, e)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if K <= 0 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = K
	goto v
w:
	I = 0
	goto x
y:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8483866)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 183, J, J)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = n
	goto b
}
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, Y, e, Z, aa, ab, ac, g, y, ad, ae, z, af, ag, f, A int32
	var B, c, C, ah, ai, D, aj, d, ak, al, am, an, E, r, h, ao int32
	var i, F, j, G, H, ap, I, aq, J, K, k, s, L, N, t, l int32
	var ar, n, O, o, P, Q, as, R, at, S, T, p, u, au, av, aw int32
	var U, ax, ay, v, w, V, W, az, aA, q, aB, X int32
	_ = an
	x = 0
	if l1&135 == x {
		goto l
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	e = Fn6427(m, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	X = x
n:
	m.StepsLeft = a
	return X
l:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return 0
m:
	if l1&4 != 0 {
		goto o
	}
	g = 1
p:
	if l1&2 == 0 {
		f = g
		goto b
	}
	if l2 == 1 {
		goto q
	}
	z = 0
	if g == z {
		f = z
		goto b
	}
	m.StepsLeft = a - 1
	af = Fn8122(m, l0, e)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = base.B2i32(af != 0)
b:
	if l1&1 != 0 {
		goto r
	}
	w = f
s:
	V = 3
	if l1&V != V {
		q = w
		goto c
	}
	W = 0
	if w == W {
		q = W
		goto c
	}
	m.StepsLeft = a - 1
	az = Fn8124(m, l0, e)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = base.B2i32(az != 0)
c:
	m.StepsLeft = a - 1
	Fn6431(m, e)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	X = q
	goto n
o:
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	ab = Fn8797(m, aa, e)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = base.B2i32(ab != 0)
	goto p
q:
	y = 0
	if g == y {
		f = y
		goto b
	}
	m.StepsLeft = a - 1
	ad = Fn8121(m, l0, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = base.B2i32(ad != 0)
	goto b
r:
	A = 0
	if f == A {
		q = A
		goto c
	}
	if l0 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if B == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if C != 0 {
		goto t
	}
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8607860)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11734(m, 53, 786690, D, D)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	v = 0
h:
	w = base.B2i32(v != 0)
	goto s
t:
	m.StepsLeft = a - 1
	d = Fn6500(m, C)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	al = Fn6478(m, d, 1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto e
	}
	an = 13188376
	if c == 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != 0 {
		goto v
	}
	h = 1
w:
	ao = *(*int32)(unsafe.Add(b, _consts[38]))
	if r != ao {
		k = h
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	F = *(*int32)(unsafe.Add(b, _consts[39]))
	if F < i {
		k = h
		goto f
	}
	if F <= i {
		goto x
	}
y:
	if r != 0 {
		goto z
	}
	K = -1
A:
	k = K
f:
	s = k
i:
	if s < 0 {
		goto j
	}
	if d != 0 {
		goto B
	}
	L = 0
C:
	if L == 0 {
		goto D
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t != 0 {
		goto E
	}
	l = 1
F:
	ar = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if t != ar {
		p = l
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+4))
	O = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if O < n {
		p = l
		goto g
	}
	if O <= n {
		goto G
	}
H:
	if t != 0 {
		goto I
	}
	T = -1
J:
	p = T
g:
	u = p
k:
	if 0 <= u {
		goto j
	}
	m.StepsLeft = a - 1
	Fn6498(m, d)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	v = 1
	goto h
e:
	m.StepsLeft = a - 1
	Fn6498(m, d)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	v = 0
	goto h
j:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8607860)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = a - 1
	Fn11734(m, 53, 113, U, U)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
u:
	if c != 0 {
		goto K
	}
	E = 1
L:
	s = E
	goto i
K:
	E = -1
	goto L
v:
	h = -1
	goto w
x:
	j = i<<2 - 4
	G = i + 1
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	if H <= 0 {
		goto N
	}
	ap = *(*int32)(unsafe.Add(b, uint32(c)))
	I = *(*int32)(unsafe.Add(b, uint32(ap+j)))
	aq = *(*int32)(unsafe.Add(b, _consts[40]))
	J = *(*int32)(unsafe.Add(b, uint32(aq+j)))
	if uint32(J) < uint32(I) {
		k = h
		goto f
	}
	if uint32(J) <= uint32(I) {
		j = j - 4
		G = H
		goto M
	}
	goto y
N:
	s = 0
	goto i
z:
	K = 1
	goto A
B:
	L = c
	goto C
D:
	if c != 0 {
		goto O
	}
	N = base.B2i32(d != 0)
P:
	u = N
	goto k
O:
	N = -1
	goto P
E:
	l = -1
	goto F
G:
	o = n<<2 - 4
	P = n + 1
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = P - 1
	if Q <= 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)))
	R = *(*int32)(unsafe.Add(b, uint32(as+o)))
	at = *(*int32)(unsafe.Add(b, uint32(d)))
	S = *(*int32)(unsafe.Add(b, uint32(at+o)))
	if uint32(S) < uint32(R) {
		p = l
		goto g
	}
	if uint32(S) <= uint32(R) {
		o = o - 4
		P = Q
		goto Q
	}
	goto H
R:
	u = 0
	goto k
I:
	T = 1
	goto J
}
func Fn10056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, v, h, T, U, i, w, V, e, W, X, Y, d, x, g, Z int32
	var u, aa, y, ab, ac, ad, z, j, ae, A, k, B, l, af, n, ag int32
	var C, ah, ai, D, aj, ak, E, al, am, F, G, H, an, ao, I, o int32
	var ap, J, p, K, q, aq, r, ar, L, as, at, N, au, av, O, aw int32
	var ax, P, Q, R, S, f, ay, az, s, t int32
	c = 0
	if l0 == c {
		t = c
		goto c
	}
	v = l1 & 3
	if v == 0 {
		goto f
	}
	h = 0
	if l1&3 == h {
		i = h
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if T == 0 {
		i = h
		goto d
	}
	if l1&1 != 0 {
		goto g
	}
h:
	i = 1
d:
	if i == 0 {
		t = c
		goto c
	}
	if v != 3 {
		t = 1
		goto c
	}
	w = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if W == w {
		s = c
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if X == 0 {
		s = c
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	x = d << 11
	m.StepsLeft = b - 1
	g = Fn11736(m, x, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if g == 0 {
		s = c
		goto e
	}
	m.StepsLeft = b - 1
	u = Fn8429(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if u == 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	y = g + d<<10
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	m.StepsLeft = b - 1
	ab = Fn10041(m, l0, u, e+8, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if d != ad {
		f = c
		goto a
	}
	if d != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	f = base.B2i32(ao == 0)
a:
	m.StepsLeft = b - 1
	Fn8430(m, u)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11742(m, g, x, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	s = f
e:
	m.G0 = e + 16
	t = s
c:
	m.StepsLeft = b
	return t
f:
	m.StepsLeft = b
	return 1
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if U == 0 {
		i = h
		goto d
	}
	goto h
b:
	m.StepsLeft = b
	return 0
j:
	I = d
	o = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	J = 0
	p = J
	K = J
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = o + y + p
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = ap + o + p
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q+L))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r+L))))
	N = 2
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q+N))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r+N))))
	O = 3
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q+O))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r+O))))
	P = K | (aq ^ ar) | (as ^ at) | (au ^ av) | (aw ^ ax)
	Q = p + 4
	if 1024 != Q {
		p = Q
		K = P
		goto l
	}
	if P&255 == 0 {
		goto m
	}
	f = 0
	goto a
i:
	z = d
	j = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	A = 0
	k = A
	B = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = j + g + k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = ae + j + k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l+C))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
	D = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
	E = 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l+E))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
	F = B | (af ^ ag) | (ah ^ ai) | (aj ^ ak) | (al ^ am)
	G = k + 4
	if 1024 != G {
		k = G
		B = F
		goto o
	}
	if F&255 != 0 {
		f = c
		goto a
	}
	H = z - 1
	if H != 0 {
		z = H
		j = j + 1024
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if d != an {
		f = c
		goto a
	}
	goto j
m:
	R = 1
	S = I - R
	if S != 0 {
		I = S
		o = o + 1024
		goto k
	}
	f = R
	goto a
}
func Fn10163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, F, c, g, G, n, H, o, I, J, K, p, i, q, L, r int32
	var s, j, N, O, t, k, u, P, v, w, l, Q, R, S, f, h int32
	var T, x, U, y, V, z, W, A, X, B, Y, C, Z, D, aa, E int32
	var ab, ac, ad, ae, af, e int32
	d = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	if base.B2i32(l1&3 == d)|base.B2i32(l0 == d) != 0 {
		e = d
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	G = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if G != 0 {
		e = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(b, uint32(o)+12))
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	K = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if base.B2i32(l2 == 0)|0 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2)))
	if p == 0 {
		goto c
	}
	i = l2
	q = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	L = Fn18578(m, 8766569, q)
	b = m.M
	a = m.StepsLeft
	if L == 0 {
		goto g
	}
	r = i + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		i = r
		q = s
		goto f
	}
c:
	j = 0
h:
	if j != 0 {
		goto i
	}
j:
	if l1&1 == 0 {
		f = d
		goto d
	}
	if base.B2i32(l2 == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	if t == 0 {
		goto e
	}
	k = l2
	u = t
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	P = Fn18578(m, 8415747, u)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto l
	}
	v = k + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		k = v
		u = w
		goto k
	}
e:
	l = 0
m:
	if l == 0 {
		f = d
		goto d
	}
	m.StepsLeft = a - 1
	Q = Fn6740(m, l, c+8, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 1 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	f = S
d:
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h|f == 0 {
		goto n
	}
	z = 0
	if base.B2i32(h == z)|base.B2i32(h == J+K) == z {
		goto o
	}
	C = 0
	if base.B2i32(f == C)|base.B2i32(f == H+I) == C {
		goto p
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	ae = Fn10153(m, l0, ac, h, ad, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
g:
	j = i
	goto h
i:
	m.StepsLeft = a - 1
	N = Fn6740(m, j, c+12, c+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		e = d
		goto b
	}
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	l = k
	goto m
n:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, x, 8769440)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 128, y, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = x
	goto b
o:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, A, 8769440)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, B, B)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = A
	goto b
p:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, D, 8769440)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, E, E)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = D
	goto b
}
func Fn10198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, y, b, i, p, z, q, A, e, B, r, C, j, D, t, k int32
	var l, f, n, E, u, F, o, s, G, v, H, I, J, K, L, N int32
	var w, O, P, Q, R, g, S int32
	var d, T, U, x, V, W int64
	h = 0
	y = m.G0
	b = y - 160
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+144))
	q = *(*int32)(unsafe.Add(a, uint32(z)+12))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto c
	}
	e = b + 32
	B = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.StepsLeft = c - 1
	r = Fn8574(m, B)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	if base.B2i32(r == j)|j == j {
		goto d
	}
	t = j
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8426843
	k = b + 52
	l = *(*int32)(unsafe.Add(a, uint32(p)+136))
	if l != 0 {
		goto f
	}
	o = k
g:
	s = b + 12
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(s))) = x
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = G
	V = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(o))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	v = b + 32
h:
	m.StepsLeft = c - 1
	H = Fn8651(m, i, l1, q, v)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 1 {
		g = h
		goto b
	}
	m.StepsLeft = c - 1
	J = Fn8652(m, i, l2, q)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 1 {
		g = h
		goto b
	}
	m.StepsLeft = c - 1
	L = Fn8652(m, i, l3, l4)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 1 {
		g = h
		goto b
	}
	w = b + 96
	m.StepsLeft = c - 1
	O = Fn8653(m, i, w, 0, 64)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 1 {
		g = h
		goto b
	}
	m.StepsLeft = c - 1
	Q = Fn6699(m, l5, w, q)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = base.B2i32(Q != 0)
b:
	m.StepsLeft = c - 1
	Fn6408(m, b+96, 64)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 160
	m.StepsLeft = c
	return g
c:
	v = 0
	goto h
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	D = Fn18585(m, r)
	a = m.M
	c = m.StepsLeft
	t = D
	goto e
f:
	f = b + 12
	n = 0
	if base.B2i32(l == n)|n == n {
		goto i
	}
	u = n
j:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8498048
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(k))) = U
	o = b + 72
	goto g
i:
	m.StepsLeft = c - 1
	E = Fn18585(m, l)
	a = m.M
	c = m.StepsLeft
	u = E
	goto j
}
func Fn10657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, r, s, e, t, u, i, v, w, x, j, y, k, l, z, A int32
	var f, c, B, n, C, g, D, E, F, G, o, H, p, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, d, h int32
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(q)+20))
	m.StepsLeft = a - 1
	s = Fn6495(m, r)
	b = m.M
	a = m.StepsLeft
	e = base.I32_div_s(s+7, int32(8))
	if e == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if uint32(l3) < uint32(e) {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if l == 4 {
		goto g
	}
	m.StepsLeft = a - 1
	U = Fn7850(m, l5, l4, l1, k, l)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
h:
	if d < 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
i:
	h = 1
b:
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8430915)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 158, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	goto i
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8430915)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 106, j, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	z = *(*int32)(unsafe.Add(b, uint32(k)+20))
	m.StepsLeft = a - 1
	A = Fn6495(m, z)
	b = m.M
	a = m.StepsLeft
	f = base.I32_div_s(A+7, int32(8))
	m.StepsLeft = a - 1
	c = Fn11736(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		h = 0
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if n != 0 {
		p = n
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	g = Fn8447(m, C, 8891837, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = g
	if g != 0 {
		p = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8430915)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786691, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	N = Fn8641(m, I, c, f, l4, l5, J, K, p, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	R = Fn7850(m, f, c, l1, Q, 3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = R
	goto h
j:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn11240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, h, k, v, p, f, i, l, w, q, x, g, y, j, o int32
	var n, z, r, A, e, d, B, C, D, E, F, G, H, I, s int32
	var J, K, L, N, O, P, Q, R, t, S, T int64
	u = m.G0
	b = u - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	if l4 == 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
	f = b + 32
d:
	if l2 != 0 {
		goto e
	}
	g = f
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y != 0 {
		goto g
	}
	e = g
h:
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8665746
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	O = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = P
	C = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8772219
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	Q = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = F
	S = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = T
	m.StepsLeft = c - 1
	G = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, b+32, l6)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6645(m, l4)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = G
i:
	m.G0 = b + 160
	m.StepsLeft = c
	return s
b:
	s = 1
	goto i
c:
	h = b + 32
	k = 0
	if base.B2i32(l3 == k)|k == k {
		goto j
	}
	p = k
k:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8660764
	f = b + 52
	goto d
j:
	m.StepsLeft = c - 1
	v = Fn18585(m, l3)
	a = m.M
	c = m.StepsLeft
	p = v
	goto k
e:
	i = b + 12
	l = 0
	if base.B2i32(l2 == l)|l == l {
		goto l
	}
	q = l
m:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = 8660625
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = K
	g = f + 20
	goto f
l:
	m.StepsLeft = c - 1
	w = Fn18585(m, l2)
	a = m.M
	c = m.StepsLeft
	q = w
	goto m
g:
	j = b + 12
	o = l0 + 4
	n = 0
	if base.B2i32(o == n)|n == n {
		goto n
	}
	r = n
o:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8656010
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	L = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = N
	e = g + 20
	goto h
n:
	m.StepsLeft = c - 1
	z = Fn18585(m, o)
	a = m.M
	c = m.StepsLeft
	r = z
	goto o
a:
	m.StepsLeft = c
	return 0
}
func Fn11491(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, f, k, l, n, c, o, p, q, g, r, s, d, t int32
	var u, v, h, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V int32
	_ = u
	if l0 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e == 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if U&1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn8862(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j&1 != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn11553(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn6809(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn11740(m, G, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn11740(m, I, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn6264(m, K, 7343)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	Fn11750(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn11750(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn11750(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, l0, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if k&1 != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c != 0 {
		goto i
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn11740(m, z, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		C = B & 254
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	o = Fn11751(m, 13694732, 7577)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	if q == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if g != 0 {
		goto k
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	Fn11740(m, x, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(r == 1) == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto l
	}
e:
	goto b
l:
	d = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	u = Fn6238(m, t, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = d + 8
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if w != 0 {
		d = h
		goto m
	}
	goto e
	goto e
}
func Fn11537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, c, d, aj, ak, B, i, r, al, am, an, s, C, ao, D, ap int32
	var aq, E, ar, as, at, l, F, G, H, n, I, J, au, av, t, K int32
	var f, L, aw, N, O, g, P, Q, u, v, w, ax, R, ay, az, x int32
	var aA, S, j, y, aB, aC, aD, k, aE, aF, T, U, o, V, h, W int32
	var aG, X, Y, p, Z, aa, ab, q, z, A, aH, ac, aI, aJ, ad, aK int32
	var ae, aL, af, ag, ah, aM, aN, aO, aP, e int32
	_, _, _ = av, ay, aI
	ai = m.G0
	c = ai - 512
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn6801(m, l4, l3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	if l0 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	aO = Fn11497(m, l1+12, l2, l3)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
b:
	m.G0 = c + 512
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
l:
	if l5 == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l5)))
	B = ak
o:
	if B <= 0 {
		goto c
	}
	i = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 0
	if base.B2i32(l5 == r)|base.B2i32(i < r) != 0 {
		s = r
		goto d
	}
	al = *(*int32)(unsafe.Add(b, uint32(l5)))
	if al <= i {
		s = 0
		goto d
	}
	am = *(*int32)(unsafe.Add(b, uint32(l5)+4))
	an = *(*int32)(unsafe.Add(b, uint32(am+i<<2)))
	s = an
d:
	if s != l3 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603398)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11734(m, 14, 126, E, E)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = -1
	goto b
c:
	m.StepsLeft = a - 1
	as = Fn6261(m, l5, l3)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
	x = 0
t:
	if d == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(b, uint32(d)))
	S = aA
v:
	if S <= 0 {
		goto e
	}
	j = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 0
	if base.B2i32(d == y)|base.B2i32(j < y) != 0 {
		k = y
		goto f
	}
	aB = *(*int32)(unsafe.Add(b, uint32(d)))
	if aB <= j {
		k = 0
		goto f
	}
	aC = *(*int32)(unsafe.Add(b, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(b, uint32(aC+j<<2)))
	k = aD
f:
	aE = *(*int32)(unsafe.Add(b, uint32(k)+4))
	m.StepsLeft = a - 1
	aF = Fn18585(m, aE)
	b = m.M
	a = m.StepsLeft
	if 512 <= uint32(aF+x) {
		goto x
	}
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(c+x))) = uint8(U)
	o = *(*int32)(unsafe.Add(b, uint32(k)+4))
	V = 512
	h = U
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = c + h
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aG == 0 {
		goto z
	}
	X = h + 1
	if V != X {
		h = X
		goto y
	}
	ac = o
A:
	m.StepsLeft = a - 1
	aI = Fn18585(m, ac)
	b = m.M
	a = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	ad = Fn11537(m, l0, l1, c, aJ, l4, l5)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 <= ad {
		goto B
	}
	if l5 == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l5)))
	if ag == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = ag - 1
g:
	e = ad
	goto b
n:
	B = -1
	goto o
q:
	C = i + 1
	if l5 == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l5)))
	D = ao
D:
	if C < D {
		i = C
		goto p
	}
	goto c
C:
	D = -1
	goto D
r:
	e = -1
	goto b
s:
	l = 0
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = c + l
	G = l2 + l
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if H == 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(H)
	n = l + 1
	if 511 != n {
		l = n
		goto E
	}
	I = c + n
	J = l2 + n
G:
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(au)
	m.StepsLeft = a - 1
	av = Fn18585(m, J)
	b = m.M
	a = m.StepsLeft
	t = 8903129
	K = 512
	f = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = c + f
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aw == 0 {
		goto I
	}
	N = f + 1
	if K != N {
		f = N
		goto H
	}
	R = t
J:
	m.StepsLeft = a - 1
	ay = Fn18585(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	az = Fn18585(m, c)
	b = m.M
	a = m.StepsLeft
	x = az
	goto t
F:
	I = F
	J = G
	goto G
I:
	if f == 511 {
		goto K
	}
	O = c + f
	g = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = g + O
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[46]))))
	if Q == 0 {
		goto M
	}
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(Q)
	u = g + 1
	if f^-1+K != u {
		g = u
		goto L
	}
	v = g + 8903130
	w = u + O
h:
	ax = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ax)
	R = v
	goto J
K:
	v = t
	w = L
	goto h
M:
	v = t + g
	w = P
	goto h
e:
	if l5 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l5)))
	if ah == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = ah - 1
i:
	e = 1
	goto b
u:
	S = -1
	goto v
x:
	if l5 == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(b, uint32(l5)))
	if T == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = T - 1
j:
	e = -1
	goto b
z:
	if h == 511 {
		goto N
	}
	Y = c + h
	p = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = p + Y
	aa = o + p
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if ab == 0 {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(Z))) = uint8(ab)
	q = p + 1
	if h^-1+V != q {
		p = q
		goto O
	}
	z = o + q
	A = q + Y
k:
	aH = 0
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(aH)
	ac = z
	goto A
N:
	z = o
	A = W
	goto k
P:
	z = aa
	A = Z
	goto k
B:
	ae = j + 1
	if d == 0 {
		goto Q
	}
	aL = *(*int32)(unsafe.Add(b, uint32(d)))
	af = aL
R:
	if af <= ae {
		goto e
	}
	j = ae
	goto w
Q:
	af = -1
	goto R
m:
	m.StepsLeft = a - 1
	aM = Fn11497(m, l0+36, l2, l3)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = aM
	goto b
}
func Fn11667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, c, d, g, n, o, p, q, r, s, t, u, v, h int32
	var i, j, w, x, y, z, A, B, C, D int32
	var e, k int64
	if l1|l2 != 0 {
		goto a
	}
b:
	return 1
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	if l2 != 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto b
c:
	l = m.G0
	f = 16
	c = l - f
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	d = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g = 0
	if base.B2i32(f < d)|base.B2i32(d == g) == g {
		goto f
	}
g:
	if l1 != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	return 1
f:
	base.MemoryCopy(m, c-d+16, l2, d)
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	goto e
}
func Fn11741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, o, p, q, g, r, h, s, t, i, j, u, v, w, k int32
	var e, x, l, y, c, z, A, n, B int32
	if l0 == 0 {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	if uint32(l2) < uint32(l1) {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, _consts[47]))
	if i != 7380 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if v == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	k = Fn18597(m, l2)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		e = k
		goto d
	}
c:
	if l3|l4 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, l3, l4, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786688, n, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return c
e:
	f = *(*int32)(unsafe.Add(b, _consts[47]))
	if f != 7380 {
		goto l
	}
	if l2 == 0 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[48])))
	if p == 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	g = Fn18597(m, l2)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		c = g
		goto b
	}
	goto c
l:
	m.StepsLeft = a - 1
	d = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l2 == 0 {
		c = d
		goto b
	}
	if d == 0 {
		goto c
	}
	c = d
	goto b
a:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a
	return 0
n:
	q = 1
	*(*uint8)(unsafe.Add(b, _consts[48])) = uint8(q)
	goto o
f:
	if l1 != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(b, _consts[49]))
	if h != 7382 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn18598(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
p:
	m.StepsLeft = a - 1
	Fn6408(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn6408(m, l0+l2, l1-l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return l0
d:
	if l1 != 0 {
		goto s
	}
t:
	if l1 != 0 {
		goto u
	}
v:
	l = *(*int32)(unsafe.Add(b, _consts[49]))
	if l != 7382 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn18598(m, l0)
	b = m.M
	a = m.StepsLeft
x:
	c = e
	goto b
h:
	m.StepsLeft = a - 1
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	e = j
	goto d
i:
	w = 1
	*(*uint8)(unsafe.Add(b, _consts[48])) = uint8(w)
	goto j
s:
	base.MemoryCopy(m, e, l0, l1)
	goto t
u:
	m.StepsLeft = a - 1
	Fn6408(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32, int32, int32))(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = a
	return 0
}
func Fn12086(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, f, r, d, s, t, u, v, w, x, i, y int32
	var z, A, B, e, C, j, k, g, D, E, F, l, h, G, H, I int32
	_ = A
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	p = Fn710(m, o, 8389516, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f <= 0 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn5014(m, f&2147483640+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	m.StepsLeft = b - 1
	t = Fn8524(m, d+16, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < t {
		e = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn12019(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	i = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	A = Fn507(m, z, 8705267, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
c:
	if e != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if G != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4683(m, h+8)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8896842, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	goto c
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C+16))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == j {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if D != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4683(m, g+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 3
	goto b
h:
	m.StepsLeft = b - 1
	Fn778(m, g, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn778(m, h, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = 8993003
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(p) {
		goto e
	}
	s = i
f:
	m.StepsLeft = b - 1
	t = Fn4536(m, s, d, l4)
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
	g = Fn4568(m, f)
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
	Q = Fn4579(m, P, d, l4, c)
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
	S = Fn4587(m, o, c)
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
	j = Fn4568(m, z)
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
	l = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn4539(m, l, 8, u, u)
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
	Fn4581(m, I, d, l4, c)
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
func Fn12660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, f, p, q, r, g, s, t, u, h, v, w int32
	var d, x, y, z, A, B, i, C, D, E, j, F, G, e, H, I int32
	var J, K, L int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto c
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto d
	}
	if c != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if k != 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12620(m, l, n, 14)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = p | 4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if q&16 == 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if s&1 != 0 {
		goto h
	}
	h = g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto j
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
b:
	m.StepsLeft = b
	return l2
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn12620(m, K, l1, 41)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8161
	m.StepsLeft = b
	return l1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8144
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if A&16 == 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if C&1 != 0 {
		goto n
	}
	j = i
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J
	m.StepsLeft = b
	return l1 + 1
d:
	m.StepsLeft = b
	return l1 + 1
c:
	if c == 62 {
		goto k
	}
	if c != 32 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn12736(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = u
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn12735(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn12736(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = E
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
}
func Fn12722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn12633(m, l0, 10556544, 3)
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
	Fn12620(m, Q, l1, 45)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8222
c:
	m.StepsLeft = b
	return l1 + 1
b:
	m.StepsLeft = b
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8222
	c = l1
	goto b
e:
	if e != 60 {
		goto h
	}
	m.StepsLeft = b - 1
	l = Fn12633(m, l0, l1, 1)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8221
	goto c
h:
	if e != 45 {
		goto g
	}
	m.StepsLeft = b - 1
	j = Fn12633(m, l0, l1, 1)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8220
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn12620(m, q, r, 15)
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
	Fn12735(m, l0)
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
	Fn12736(m, l0)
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
func Fn13026(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b - 1
	Fn4549(m, e)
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
	F = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn13127(m, F, h, 5, 8482406)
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
	I = Fn4586(m, e, c+16)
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
	Fn671(m)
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
	Fn4505(m, 0, 8793108, c)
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
	q = Fn13128(m, i, 0)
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
	N = Fn4586(m, e, c+16)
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
	d = Fn4989(m)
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
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	E = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(E)
	o = d
	goto j
l:
	r = 6
	goto m
}
func Fn13037(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn673(m, q, o, p, s, r)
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
	Fn672(m, u, u)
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
	Fn5470(m, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, n, l1, C)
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
	Fn4505(m, 0, 8793108, c)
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
	Fn4505(m, 0, 8793108, c+16)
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
	H = 11210920
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	m.StepsLeft = b - 1
	Fn12438(m, 8, aa)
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
func Fn13043(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, o, p, q, h, j, k, r, s, t, u, v, w, x int32
	var y, g, z, l, A, B, e, f, C, n, D, E, F, G int32
	i = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -12
	m.StepsLeft = b - 1
	p = Fn710(m, o, 8515944, d+-48)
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
	j = h - 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	g = Fn13044(m, j, u, w, x, y, d+-17)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn18585(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if E != 1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if l == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if A == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
e:
	base.MemoryCopy(m, n, g, e)
	goto f
}
func Fn13132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, j, t, d, u, f, v, k, g, w, l, x, y, z, A, c int32
	var B, n, o, p, C, D, E, F, G, H, q, r, I, J, K, L int32
	var N, i, O, s int32
	var e int64
	_ = I
	h = 0
	if l0 == h {
		d = h
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		d = h
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	d = t
d:
	if d == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 8 < uint32(f) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 1 {
		goto i
	}
	k = l1
j:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if int32(1)<<(uint(f)%32)&408 == 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn5496(m, d, g+16, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	s = O + 1
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
e:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
i:
	k = 13687440
	goto j
k:
	if f == 1 {
		goto c
	}
	if f != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13221(m, l0, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if x != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn13536(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	q = 0
n:
	r = q
o:
	m.StepsLeft = b - 1
	I = Fn5468(m, d, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn13536(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10697384
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	o = g + 16
	if o == n {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn5057(m, o, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5431(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	goto o
f:
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[34]))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	q = c
	goto n
}
func Fn13152(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12438(m, 11, 1)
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
	x = 8598245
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
	as = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if base.B2i32(z == 0)|base.B2i32(z != as) != 0 {
		D = z
		E = as
		goto m
	}
	A = i + 1
	B = 8705942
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
	G = 8482406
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
	az = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if base.B2i32(I == 0)|base.B2i32(I != az) != 0 {
		N = I
		O = az
		goto p
	}
	J = i + 1
	K = 8896996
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
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if base.B2i32(P == 0)|base.B2i32(P != aC) != 0 {
		T = P
		U = aC
		goto q
	}
	Q = aB + 1
	R = 8482407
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
	aG = 11210920
N:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+9)))
	m.StepsLeft = b - 1
	Fn12438(m, 14, aW)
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
	aL = Fn5425(m, g, a2, d)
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
	Fn12438(m, 14, 1)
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
func Fn13344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, u, g, v, e, w, x, y, d, h, n, z, A, o int32
	var B, C, D, i, E, F, p, G, j, H, I, f, k, J, K, L int32
	var q, r, N, O, P, Q, R, S, T, U, l int32
	var V int64
	c = l0 - 40
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto h
	}
c:
	g = 13690504
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[56])) = v
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = x
	h = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	n = d + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if A == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	if o == B {
		goto j
	}
	i = o
k:
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	F = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = F + 16
e:
	d = d + (w<<1&8 ^ 24)
	h = h - 1
	goto i
b:
	m.StepsLeft = b
	return l
h:
	m.StepsLeft = b - 1
	T = Fn4422(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = I
	k = H * 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if J != 0 {
		goto o
	}
p:
	q = 24
	f = f + q
	k = k - q
	goto n
j:
	m.StepsLeft = b - 1
	Fn4678(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[56]))
		i = D
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn13336(m, p, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	N = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (N - r) >> 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if Q != 0 {
		goto g
	}
	l = 0
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn13336(m, K, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
g:
	m.StepsLeft = b - 1
	R = Fn4420(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = R
	goto b
}
func Fn13394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	n = Fn12819(m, V, l4, l3)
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
func Fn13483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, q, f, r, s, g, t, u, c, v, w, x int32
	var y, e, h, z, A, B, C, D, E, F, G, H, I, J, K, j int32
	var L, N, k, O, P, i int32
	var Q, R, S int64
	_ = J
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if o != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	r = Fn4420(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4568(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		i = g
		goto b
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(u)
	m.StepsLeft = b - 1
	c = Fn4991(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(w)
	Q = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(c)+30)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = y
	h = x * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	k = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(P)
	i = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	p = Fn4423(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = p
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+20)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0-16, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 8 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4682(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
e:
	m.StepsLeft = b - 1
	J = Fn4572(m, g, A, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	j = 24
	e = e + j
	h = h - j
	goto g
}
func Fn13645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, c, q, g, x, h, y, d, z, e, A, B, f int32
	var C, r, s, D, k, t, u, E, F, v, w, G, H, I, J, i int32
	var j int64
	l = 0
	if l0 == l {
		goto f
	}
	n = 6
	if l1 == 0 {
		i = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if o == 0 {
		goto g
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if g <= p {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	h = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if g == 0 {
		d = h
		goto c
	}
	base.MemoryFill(m, h, int32(0), g)
	d = h
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	e = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, 12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	t = 64
	if d == 0 {
		i = t
		goto b
	}
	v = t
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if w != 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, c, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = v
b:
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b
	return 35
g:
	m.StepsLeft = b
	return 34
h:
	if g == 0 {
		d = l
		goto c
	}
	i = n
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b
	return 64
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = u
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	f = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, 36)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	r = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if r != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	m.StepsLeft = b
	return 0
m:
	u = 64
	goto e
n:
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		u = s
		goto e
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	goto q
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, c, w)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, H, I, f, J, r, s, K, t, c, L, u, v, w, g int32
	var x, h, i, N, j, O, y, P, z, Q, k, A, B, l, n, C int32
	var R, D, E, F, d, o, G, e int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if p == 0 {
		goto d
	}
	f = p
e:
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l1) < uint32(t) {
		goto h
	}
	c = t
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+781)))
	if L != 0 {
		goto j
	}
	if c == 0 {
		goto k
	}
	F = c << 2
	if F == 0 {
		d = c
		goto a
	}
	base.MemoryFill(m, l2, int32(0), F)
	d = c
a:
	o = 0
	if uint32(l1) <= uint32(d) {
		e = o
		goto b
	}
	G = (l1 - d) << 2
	if G == 0 {
		e = o
		goto b
	}
	base.MemoryFill(m, l2+d<<2, int32(0), G)
	e = o
b:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	q = Fn13810(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if q != 0 {
		e = q
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	f = I
	goto e
c:
	m.StepsLeft = b
	return 0
f:
	r = 0
	m.StepsLeft = b - 1
	s = Fn13808(m, l0, r, r, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if s != 0 {
		e = s
		goto b
	}
	goto g
h:
	c = l1
	goto i
j:
	if c == 0 {
		goto l
	}
	u = c & 3
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = 0
	if 4 <= uint32(c) {
		goto m
	}
	A = w
n:
	B = A << 2
	l = v + B
	n = l2 + B
	C = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	D = 4
	E = C - 1
	if E != 0 {
		l = l + D
		n = n + D
		C = E
		goto o
	}
	d = c
	goto a
l:
	d = 0
	goto a
m:
	g = 0
	x = w
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g + l2
	i = g + v
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	j = 4
	O = *(*int32)(unsafe.Add(a, uint32(i+j)))
	*(*int32)(unsafe.Add(a, uint32(h+j))) = O
	y = 8
	P = *(*int32)(unsafe.Add(a, uint32(i+y)))
	*(*int32)(unsafe.Add(a, uint32(h+y))) = P
	z = 12
	Q = *(*int32)(unsafe.Add(a, uint32(i+z)))
	*(*int32)(unsafe.Add(a, uint32(h+z))) = Q
	k = x + j
	if c&-4 != k {
		g = g + 16
		x = k
		goto p
	}
	if u == 0 {
		d = c
		goto a
	}
	A = k
	goto n
k:
	d = 0
	goto a
}
func Fn13896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z int32
	switch l2 - 1 {
	case 0:
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return
	case 1:
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + d
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e + f
		return
	case 2:
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1))) = g + (h + (i + j))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k + (l + (n + o))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + (q + (r + s))
		return
	default:
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(l1))) = t + (u + (v + (w + (x + (y + (z + A))))))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B + (C + (D + (E + (F + (G + (H + I))))))
		J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		O = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J + (K + (L + (N + (O + (P + (Q + R))))))
		S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S + (T + (U + (V + (W + (X + (Y + Z))))))
		return
	}
}
func Fn13939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, h, n, s, t, u, v, w, x, i, f, g, j, o int32
	var p, q, y, z, A, B, C, D, E, F, k, l, G, H, I, J int32
	var d int32
	r = m.G0
	c = r - 16
	m.G0 = c
	e = 7
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&8 == 0 {
		d = e
		goto a
	}
	n = l3 & 16
	if n == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if v == 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w&2147418112|h&32768 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+788)))
	if x&16 == 0 {
		d = e
		goto a
	}
b:
	if l2 == 0 {
		goto f
	}
	i = int32(uint32(n) >> 4)
	f = 0
	if l2 == 1 {
		l = f
		goto c
	}
	g = l4
	j = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = l1 + j
	p = c + 12
	q = c + 14
	y = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	z = *(*int32)(unsafe.Add(a, uint32(y)+168))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, i, o, p, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	D = *(*int32)(unsafe.Add(a, uint32(C)+168))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, i, o+1, p, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = F
	k = j + 2
	if l2&-2 != k {
		g = g + 8
		j = k
		goto g
	}
	if l2&1 != 0 {
		l = k
		goto c
	}
	d = f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
e:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+250)))
	if s == 0 {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&2147418112|h&32768 == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+788)))
	if u&2 != 0 {
		goto b
	}
	d = e
	goto a
f:
	d = 0
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	H = *(*int32)(unsafe.Add(a, uint32(G)+168))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, i, l1+l, c+12, c+14)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
		*(*int32)(unsafe.Add(a, uint32(l4+l<<2))) = J
		d = f
		goto a
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn13940(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bD, s, t, bE, bF, bG, bH, bI, bJ, bK, bL, bM, d, am, c, bN int32
	var an, ao, bO, bP, bQ, bR, bS, bT, bU, u, v, bV, bW, ap, w, x int32
	var aq, ar, as, f, l, y, at, bX, j, z, au, bY, g, av, n, bZ int32
	var aw, ax, A, b0, ay, Q, az, aA, aB, k, o, R, aC, aD, b1, aE int32
	var B, C, aF, D, E, p, aG, aH, aI, aJ, aK, aL, F, aM, aN, aO int32
	var S, G, b2, aP, aQ, q, T, aR, aS, U, aT, b3, b4, b5, aU, r int32
	var aV, aW, V, b6, b7, W, h, b8, aX, b9, ca, cb, aY, cc, cd, X int32
	var aZ, Y, Z, a0, H, ce, e, I, cf, aa, ab, a1, ac, a2, a3, ad int32
	var J, cg, ae, af, a4, ag, a5, a6, ch, a7, a8, ah, ci, cj, ck, a9 int32
	var ba, i int32
	var ai, bb, bc, aj, cl, bd, be, bf, cm, cn, bg, bh, bi, co, ak, bj int64
	var bk, bl, bm, bn, bo, al, cp, bp, K, L, N, cq, bq, cr, br, cs int64
	var bs, bt, O, bu, bv, bw, bx, ct, by, P, bz, bA, bB, bC, cu int64
	_, _, _, _, _ = bK, bZ, b0, cf, cg
	bD = m.G0
	s = bD - 16
	m.G0 = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bE&2 != 0 {
		goto l
	}
	d = t
m:
	am = 0
	c = *(*int32)(unsafe.Add(a, uint32(d)+88))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bN&1 != 0 {
		goto n
	}
	C = c + 12
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ak
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(C))) = ak
	aF = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF
	aN = 20
	aO = aF
o:
	*(*int32)(unsafe.Add(a, uint32(aN+c))) = aO
	S = 0
f:
	G = S
g:
	if G != 0 {
		i = G
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+760))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+3076))
	q = 0
	T = *(*int32)(unsafe.Add(a, uint32(aP)))
	if T == q {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if aR == 0 {
		goto q
	}
	aS = T + 20
	U = aS
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	m.StepsLeft = b - 1
	b5 = Fn18578(m, b4, 8529446)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto s
	}
	aU = U + 4
	if uint32(aU) < uint32(aS+aR<<2) {
		U = aU
		goto r
	}
	r = 0
d:
	aV = 0
	if base.B2i32(r == aV)|base.B2i32(aQ == aV) != 0 {
		i = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aW == 0 {
		i = q
		goto a
	}
	m.StepsLeft = b - 1
	V = m.T0[aW].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if V == 0 {
		i = q
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(b7)+760))
	h = *(*int32)(unsafe.Add(a, uint32(W)+1436))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aY = 0
	cc = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	m.T0[cc].(func(*base.Module, int32, int32, int32, int32, int32))(m, b9, ca, cb, aY, aY)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+2020))
	if X == 0 {
		i = q
		goto a
	}
	aZ = X << 2
	Y = W + aZ + 2020
	Z = aX + aZ
	a0 = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if e != h {
		goto u
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a7 = H
	a8 = ch
v:
	ah = 0
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	m.T0[cj].(func(*base.Module, int32, int32, int32, int32, int32))(m, ci, a7, a8, ah, ah)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	a9 = 4
	ba = a0 - 1
	if ba != 0 {
		Y = Y - a9
		Z = Z - a9
		a0 = ba
		goto t
	}
	i = ah
a:
	m.G0 = s + 16
	m.StepsLeft = b
	return i
l:
	bF = *(*int32)(unsafe.Add(a, uint32(t)+580))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	m.StepsLeft = b - 1
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, t, l1, s+12)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = -1
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bM
	goto m
b:
	m.StepsLeft = b
	return 0
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	bK = Fn13941(m, l0, bJ)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	i = 0
	goto a
h:
	aJ = 23
	aK = (aH + 32) >> 6
	if 65535 < aK {
		S = aJ
		goto f
	}
	aL = (aI + 32) >> 6
	if 65535 < aL {
		S = aJ
		goto f
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(aL)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(aK)
	al = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	cp = int64(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	bp = al * cp
	K = 63
	L = 32768
	N = 16
	F = -64
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.I32_wrap_i64(int64(uint64(bp+bp>>(uint(K)%64)+L)>>(uint(N)%64))) & F
	cq = int64(*(*int16)(unsafe.Add(a, uint32(d)+70)))
	bq = al * cq
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = (base.I32_wrap_i64(int64(uint64(bq+bq>>(uint(K)%64)+L)>>(uint(N)%64))) + 63) & F
	cr = int64(*(*int16)(unsafe.Add(a, uint32(d)+74)))
	br = al * cr
	aM = 32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = (base.I32_wrap_i64(int64(uint64(br+br>>(uint(K)%64)+L)>>(uint(N)%64))) + aM) & F
	cs = int64(*(*int16)(unsafe.Add(a, uint32(d)+76)))
	bs = cs * base.I64_extend_i32_s(aG)
	aN = 36
	aO = (base.I32_wrap_i64(int64(uint64(bs+bs>>(uint(K)%64)+L)>>(uint(N)%64))) + aM) & F
	goto o
c:
	bj = int64(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	bk = bj * base.I64_extend_i32_s(E)
	bl = 63
	bm = 32768
	bn = 16
	bo = base.I64_extend_i32_s(p) * bj
	aG = p
	aH = base.I32_wrap_i64(int64(uint64(bo+bo>>(uint(bl)%64)+bm) >> (uint(bn) % 64)))
	aI = base.I32_wrap_i64(int64(uint64(bk+bk>>(uint(bl)%64)+bm) >> (uint(bn) % 64)))
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	E = D
	p = D
	goto c
n:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch an {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	default:
		f = am
		l = am
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if at != 0 {
		goto C
	}
	j = y
D:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if au != 0 {
		goto E
	}
	g = z
F:
	if y != 0 {
		goto G
	}
	av = 1
H:
	if av != 0 {
		goto I
	}
J:
	if f == 0 {
		goto K
	}
	A = 0
	bd = base.I64_extend_i32_s(j)
	b0 = base.B2i32(j < A)
	if j < A {
		goto L
	}
	be = bd
M:
	bf = base.I64_extend_i32_u(f)
	cm = base.I64_div_u_s(be<<16+int64(uint64(bf)>>1), bf)
	ay = base.I32_wrap_i64(cm)
	if j < A {
		goto N
	}
	Q = ay
O:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	k = Q
	o = j
P:
	if z == 0 {
		goto Q
	}
	aD = g
R:
	switch an {
	case 0:
		aG = k
		aH = o
		aI = aD
		goto h
	default:
	case 3:
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = b1
	p = k
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	E = B
	p = B
	goto c
e:
	aq = 31
	ar = x >> (uint(aq) % 32)
	as = w >> (uint(aq) % 32)
	f = w ^ as - as
	l = ar ^ x - ar
	goto j
y:
	bV = int32(*(*int16)(unsafe.Add(a, uint32(d)+70)))
	bW = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	ap = bV - bW
	w = ap
	x = ap
	goto e
B:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	if u == 0 {
		B = v
		goto k
	}
	if v != 0 {
		E = v
		p = u
		goto c
	}
	D = u
	goto i
A:
	bS = int32(*(*int16)(unsafe.Add(a, uint32(d)+76)))
	bT = int32(*(*int16)(unsafe.Add(a, uint32(d)+70)))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	w = bS
	x = bT - bU
	goto e
z:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+56))
	w = bO - bP
	x = bQ - bR
	goto e
x:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	f = ao
	l = ao
	goto j
C:
	bX = base.I32_div_s(y*at+36, int32(72))
	j = bX
	goto D
E:
	bY = base.I32_div_s(au*z+36, int32(72))
	g = bY
	goto F
T:
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	cn = base.I64_div_u_s(aj*base.I64_extend_i32_u(f)+bb, ai)
	aA = base.I32_wrap_i64(cn)
	if g < n {
		goto U
	}
	aB = aA
V:
	k = az
	o = aB
	goto P
G:
	av = z
	goto H
I:
	if l == 0 {
		goto W
	}
	n = 0
	ai = base.I64_extend_i32_u(l)
	bb = int64(uint64(ai) >> 1)
	bc = base.I64_extend_i32_s(g)
	bZ = base.B2i32(g < n)
	if g < n {
		goto X
	}
	aj = bc
Y:
	cl = base.I64_div_u_s(bb+aj<<16, ai)
	aw = base.I32_wrap_i64(cl)
	if g < n {
		goto Z
	}
	ax = aw
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	if y == 0 {
		goto T
	}
	goto J
W:
	G = 133
	goto g
X:
	aj = 0 - bc
	goto Y
Z:
	ax = n - aw
	goto aa
K:
	G = 133
	goto g
L:
	be = 0 - bd
	goto M
N:
	Q = A - ay
	goto O
U:
	aB = 0 - aA
	goto V
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	if f != 0 {
		goto ab
	}
	R = 2147483647
ac:
	if o < 0 {
		goto ad
	}
	aC = R
ae:
	aD = aC
	goto R
ab:
	bg = base.I64_extend_i32_s(o)
	if o < 0 {
		goto af
	}
	bh = bg
ag:
	bi = base.I64_extend_i32_u(f)
	co = base.I64_div_u_s(base.I64_extend_i32_u(l)*bh+int64(uint64(bi)>>1), bi)
	R = base.I32_wrap_i64(co)
	goto ac
af:
	bh = 0 - bg
	goto ag
ad:
	aC = 0 - R
	goto ae
S:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k < aE {
		D = k
		goto i
	}
	B = aE
	goto k
p:
	r = 0
	goto d
q:
	r = 0
	goto d
s:
	r = aT
	goto d
u:
	I = 0
	bt = base.I64_extend_i32_s(e)
	cf = base.B2i32(e < I)
	if e < I {
		goto ah
	}
	O = bt
ai:
	if O == 0 {
		goto aj
	}
	bu = base.I64_extend_i32_s(h)
	if h < 0 {
		goto ak
	}
	bv = bu
al:
	bw = base.I64_extend_i32_s(H)
	if H < 0 {
		goto am
	}
	bx = bw
an:
	ct = base.I64_div_u_s(bv*bx+int64(uint64(O)>>1), O)
	aa = base.I32_wrap_i64(ct)
ao:
	ab = 0
	a1 = H>>31 | 1
	if h < ab {
		goto ap
	}
	ac = a1
aq:
	if e < I {
		goto ar
	}
	a2 = ac
as:
	if a2 < 0 {
		goto at
	}
	a3 = aa
au:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = 0
	by = base.I64_extend_i32_s(e)
	cg = base.B2i32(e < J)
	if e < J {
		goto av
	}
	P = by
aw:
	if P == 0 {
		goto ax
	}
	bz = base.I64_extend_i32_s(h)
	if h < 0 {
		goto ay
	}
	bA = bz
az:
	bB = base.I64_extend_i32_s(ad)
	if ad < 0 {
		goto aA
	}
	bC = bB
aB:
	cu = base.I64_div_u_s(bA*bC+int64(uint64(P)>>1), P)
	ae = base.I32_wrap_i64(cu)
aC:
	af = 0
	a4 = ad>>31 | 1
	if h < af {
		goto aD
	}
	ag = a4
aE:
	if e < J {
		goto aF
	}
	a5 = ag
aG:
	if a5 < 0 {
		goto aH
	}
	a6 = ae
aI:
	a7 = a3
	a8 = a6
	goto v
ah:
	O = 0 - bt
	goto ai
aj:
	aa = 2147483647
	goto ao
ak:
	bv = 0 - bu
	goto al
am:
	bx = 0 - bw
	goto an
ap:
	ac = ab - a1
	goto aq
ar:
	a2 = ab - ac
	goto as
at:
	a3 = I - aa
	goto au
av:
	P = 0 - by
	goto aw
ax:
	ae = 2147483647
	goto aC
ay:
	bA = 0 - bz
	goto az
aA:
	bC = 0 - bB
	goto aB
aD:
	ag = af - a4
	goto aE
aF:
	a5 = af - ag
	goto aG
aH:
	a6 = J - ae
	goto aI
}
func Fn13967(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, z, e, c, n, A, d, B, o, C, g, p, D, E, F, q int32
	var G, H, I, i, r, j, k, h, s, t, u, J, K, v, w, L int32
	var N, x, y, O, l int32
	f = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if c == f {
		l = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+3128))
	if n == 0 {
		goto e
	}
	x = f
	y = n
f:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(O)
	l = x
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	d = Fn13649(m, A, 2, e+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		l = o
		goto b
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(C)
	g = *(*int32)(unsafe.Add(a, uint32(c)+1496))
	if g == 65535 {
		goto a
	}
	if 391 <= uint32(g) {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+3080))
	if q == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	i = H
h:
	if i == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn18593(m, i, 8666680)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto a
	}
	j = r + 7
	m.StepsLeft = b - 1
	k = Fn18593(m, j, 8635555)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(k == 0)|base.B2i32(k == j) != 0 {
		goto a
	}
	h = j
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((s-48)&255) <= 9 {
		goto j
	}
	v = s - 10
	if base.B2i32(22 < uint32(v))|base.B2i32(int32(1)<<(uint(v)%32)&4194313 == 0) != 0 {
		goto d
	}
k:
	w = h + 1
	if w != k {
		h = w
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c)+3128)) = d
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = N
	y = d
	goto f
c:
	m.StepsLeft = b
	return 0
g:
	p = g - 391
	D = *(*int32)(unsafe.Add(a, uint32(c)+1356))
	if uint32(D) <= uint32(p) {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+1360))
	F = *(*int32)(unsafe.Add(a, uint32(E+p<<2)))
	i = F
	goto h
l:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(L)
	goto a
d:
	goto l
j:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if 6551 < uint32(t) {
		goto d
	}
	u = t * 10
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(u)
	J = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	K = u + J - 48
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(K)
	goto k
}
func Fn13998(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, h, d, i, j, p, e, k, q, r, l, s, t, f, n int32
	var u, o, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if g != 0 {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b - 1
	Fn13604(m, c, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	m.StepsLeft = b - 1
	Fn13604(m, c, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	m.StepsLeft = b - 1
	Fn13604(m, c, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	Fn13604(m, c, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn13604(m, c, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	m.StepsLeft = b - 1
	Fn13604(m, c, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+300)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn13604(m, c, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	m.StepsLeft = b - 1
	Fn13604(m, c, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn13604(m, c, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	m.StepsLeft = b - 1
	Fn13604(m, c, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	m.StepsLeft = b - 1
	Fn13604(m, c, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = 0
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if h != 0 {
		goto f
	}
	o = g
g:
	m.StepsLeft = b - 1
	Fn13604(m, c, o)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = 0
	goto e
f:
	d = 4
	i = h
	j = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	e = p + d
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto i
	}
	f = i
j:
	n = j + 1
	if uint32(n) < uint32(f) {
		d = d + 8
		i = f
		j = n
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	o = u
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn13604(m, c, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	m.StepsLeft = b - 1
	Fn13604(m, c, l)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(l0)+300))
		f = t
		goto j
	}
a:
	m.StepsLeft = b
	return
}
func Fn14035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, N, d, O, r, i, s, k, t, e, P, u, j, Q, v, w int32
	var l, n, o, x, y, z, A, B, C, D, E, F, G, f, g, H int32
	var c, p, I, J, K, L, R, h int32
	q = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	O = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if O != 0 {
		h = q
		goto a
	}
	r = 8
	i = l0 + 1
	if uint32(l1) < uint32(i) {
		h = r
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = s & 15
	t = int32(uint32(s) >> 4)
	e = k + t
	if uint32(l1) < uint32(i+e<<1) {
		h = r
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = 0
	m.StepsLeft = b - 1
	j = Fn13660(m, P, 4, u, e, u, d+12)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 0 {
		h = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = j + k<<2
	w = 0
	if e == w {
		h = w
		goto a
	}
	l = e & 3
	if l != 0 {
		goto d
	}
	D = e
	E = j
	F = i
e:
	if 3 <= uint32(e-1) {
		goto f
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = R
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b
	return 0
d:
	n = j
	o = i
	x = l
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	z = 8
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_extend16_s(y<<(uint(z)%32) | int32(uint32(y)>>(uint(z)%32)))
	A = o + 2
	B = n + 4
	C = x - 1
	if C != 0 {
		n = B
		o = A
		x = C
		goto g
	}
	D = k + t - l
	E = B
	F = A
	goto e
f:
	G = D
	f = E
	g = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_extend16_s(H<<(uint(c)%32) | int32(uint32(H)>>(uint(c)%32)))
	p = 4
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	*(*int32)(unsafe.Add(a, uint32(f+p))) = base.I32_extend16_s(I<<(uint(c)%32) | int32(uint32(I)>>(uint(c)%32)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g+p))))
	*(*int32)(unsafe.Add(a, uint32(f+c))) = base.I32_extend16_s(J<<(uint(c)%32) | int32(uint32(J)>>(uint(c)%32)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = base.I32_extend16_s(K<<(uint(c)%32) | int32(uint32(K)>>(uint(c)%32)))
	L = G - p
	if L != 0 {
		G = L
		f = f + 16
		g = g + c
		goto h
	}
	goto b
	goto b
}
func Fn14278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, D, E, F, n, as, g, o, p, h, q, G, k, H, I, J int32
	var K, L, r, s, N, O, P, Q, R, f, at, S, T, au, av, U int32
	var V, aw, ax, ay, i, l, c, W, t, X, u, Y, v, j, Z, d int32
	var az, aA, aB, aa, ab, ac, w, ad, ae, af, ag, ah, ai, aj, e, x int32
	var ak, y, al, aC, am, an, ao, ap, z, A, aq, aD, aE, aF, B, aG int32
	var ar int32
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = 16711935
	n = base.I32_rotr(E&F, int32(8)) | base.I32_rotr(E, int32(24))&F
	if n == C {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = as + l2
	o = n
	p = C
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(uint32(o+p) >> 1)
	q = D + h*12
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	k = 16711935
	H = 8
	I = 24
	J = base.I32_rotr(G&k, H) | base.I32_rotr(G, I)&k
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	L = base.I32_rotr(K&k, H) | base.I32_rotr(K, I)&k
	if uint32(L) <= uint32(g) {
		goto h
	}
	r = p
	s = h
i:
	if uint32(r) < uint32(s) {
		o = s
		p = r
		goto g
	}
	f = 0
j:
	if l2 != 0 {
		goto k
	}
	ar = f
l:
	m.StepsLeft = b
	return ar
f:
	m.StepsLeft = b
	return 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(q)+24))
	O = 16711935
	P = base.I32_rotr(N&O, int32(8)) | base.I32_rotr(N, int32(24))&O
	Q = g - L
	if uint32(P) <= uint32(Q^-1) {
		goto n
	}
	R = 0
o:
	f = R
	goto j
h:
	if uint32(g) <= uint32(J) {
		goto m
	}
	r = h + 1
	s = o
	goto i
n:
	R = P + Q
	goto o
k:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= uint32(J) {
		T = h
		goto a
	}
	S = h + 1
	if S != n {
		T = S
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(au)
	if f != 0 {
		goto p
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(V) <= uint32(U) {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = aw + 1
	l = U
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = ax + l*12
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	t = W << 16
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	u = X << 24
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	v = Y << 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	Z = t | u | v | j
	if uint32(Z) < uint32(i) {
		goto s
	}
	d = Z
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	aa = az<<16 | aA<<24 | aB<<8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	ac = aa | ab
	if uint32(ac) < uint32(d) {
		goto u
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	ae = ad << 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	ag = af << 16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	ai = ah << 24
	aj = d ^ -1
	e = 0
	x = aj + (t + u + v + j)
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(w|(ae|(ag|ai))) {
		goto c
	}
	ak = e + (ai + d + ag + ae + w - j - v - t - u)
	if ak != 0 {
		goto w
	}
	if e == aj {
		goto b
	}
	y = 1
	al = e + y
	if uint32(d+al-y) < uint32(ac) {
		e = al
		x = x - y
		goto v
	}
	A = aa + ab + 1
d:
	aq = l + 1
	if aq != V {
		i = A
		l = aq
		goto r
	}
b:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aD)
x:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if aE == 0 {
		goto y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = aF
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	ar = B
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	B = f
	goto e
p:
	av = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if uint32(f) < uint32(av) {
		goto z
	}
	goto q
s:
	d = i
	goto t
u:
	A = d
	goto d
c:
	A = e + d
	goto d
w:
	aC = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if uint32(aC) <= uint32(ak) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	am = Y << 8
	an = X << 24
	ao = W << 16
	ap = am | (an | ao) | j
	if uint32(ap) < uint32(i) {
		goto A
	}
	z = ap
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z + e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + ah<<24 + af<<16 + ad<<8 + w - j - am - ao - an + e
	goto x
A:
	z = i
	goto B
y:
	B = 0
	goto e
}
func Fn14456(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn14447(m, l0, l1)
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
	r = Fn14447(m, 4, l1)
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
	t = Fn14447(m, 4, l0)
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
	c = Fn5026(m, 7300)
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
	l = Fn5026(m, l1<<2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[62]))) = l
	if l == 0 {
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[63]))) = o
	h = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[64]))) = h
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[65]))) = o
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
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[66]))) = k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[67]))) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[68]))) = 1
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[69]))) = 412316860512
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[70]))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[71]))) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[72]))) = 4294967296
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[73]))) = 3
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[74]))) = l1 - k
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[75]))) = l0 - k
	f = c
b:
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn4966(m, c)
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
	x = Fn5027(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(b, uint32(z+e))) = x
	A = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[62])))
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
	F = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[62])))
	m.StepsLeft = a - 1
	Fn4966(m, F)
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
	C = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[62])))
	D = *(*int32)(unsafe.Add(b, uint32(C+i)))
	m.StepsLeft = a - 1
	Fn4966(m, D)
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
func Fn14643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, v, c, k, w, x, l, n, y, z, A, e, B, i, C, D int32
	var g, E, d, F, o, p, G, q, H, I, h, J, K, r, s, t int32
	var L, N, O, P, u, Q, R, S, f int32
	_, _, _ = w, y, Q
	j = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+788))
	switch k {
	case 0:
		goto c
	case 1:
		goto f
	default:
	}
	l = 1
	n = k - l
	*(*int32)(unsafe.Add(b, uint32(l0)+788)) = n
	if n != l {
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn14607(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14562(m, l0, 8683051)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
c:
	e = l2 + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(B) < uint32(e) {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if i != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	g = Fn14549(m, l0, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = g
	d = g
k:
	m.StepsLeft = a - 1
	Fn14600(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	p = 768
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if G&32 != 0 {
		goto l
	}
	q = base.B2i32(o&2048 == 0)
m:
	if q == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	I = Fn2123(m, H, d, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = I
e:
	h = 0
	m.StepsLeft = a - 1
	J = Fn14607(m, l0, h, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		f = h
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+d))) = uint8(r)
	m.StepsLeft = a - 1
	s = Fn18585(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	t = d + s + base.B2i32(l2 != s)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
	m.StepsLeft = a - 1
	L = Fn18585(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = L
	m.StepsLeft = a - 1
	N = Fn14571(m, l0, l1, c+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn14562(m, l0, 8395119)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = h
	goto b
f:
	m.StepsLeft = a - 1
	w = Fn14607(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		f = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	u = 0
	m.StepsLeft = a - 1
	Q = Fn14607(m, l0, l2, u)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14562(m, l0, 8395119)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = u
	goto b
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(e) <= uint32(C) {
		d = i
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn14546(m, l0, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	base.MemoryFill(m, g, int32(0), e)
	goto j
l:
	q = base.B2i32(o&p != p)
	goto m
n:
	f = 3
	goto b
}
func Fn14756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn14752(m, l0, l1+i, l4)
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
func Fn14796(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, e, v, d, f, w, x, h, i, y, j, z, A, k int32
	var l, B, g, n, C, o, p, D, E, q, r, F, s, G int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76])))
	if c == -1000 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77])))
	u = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[78])))
	if 0 < c {
		goto d
	}
	e = l0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77]))) = e
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = v + c
	f = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76]))) = d
	if d < 8 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn14797(m, f&255, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77])))
	h = 8
	i = int32(uint32(x) >> (uint(h) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77]))) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76])))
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
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[79])))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[80])))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z <= A {
		goto h
	}
	if j == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[79]))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = k
	l = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = int32(int64(l<<(uint(k)%32)) ^ int64(l))
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76]))) = -1000
	m.StepsLeft = b - 1
	Fn14798(m, l1)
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
	Fn14797(m, p&255, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77])))
	q = 8
	r = int32(uint32(E) >> (uint(q) % 32))
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77]))) = r
	F = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76])))
	s = F - q
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76]))) = s
	o = s
	p = r
	goto k
}
func Fn14917(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, af, d, ag, ah, ai, aj, ak, c, al, B, f, am, g, an, h int32
	var ao, ap, u, k, aq, ar, as, at, C, D, i, E, l, F, n, o int32
	var G, au, j, H, I, J, p, v, av, w, K, q, L, x, y, aw int32
	var N, O, P, e, r, z, s, t, ax, ay, Q, az, R, aA, S, aB int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	A = 0
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	ah = Fn710(m, 1, 8806630, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = *(*int32)(unsafe.Add(a, uint32(ak-40)))
	if c == 0 {
		ad = A
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if al != 0 {
		goto e
	}
	B = 9491
f:
	f = A
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am <= f {
		ad = 1
		goto b
	}
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < an {
		goto i
	}
	f = f + 1
	goto g
b:
	if ad != 0 {
		goto j
	}
	ae = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto d
e:
	B = 9490
	goto f
i:
	m.StepsLeft = b - 1
	h = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, g, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if ap != 0 {
		goto l
	}
	k = h << 2
	aq = *(*int32)(unsafe.Add(a, uint32(c+6200+k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k+(c+2064))))
	as = *(*int32)(unsafe.Add(a, uint32(k+(c+1040))))
	at = *(*int32)(unsafe.Add(a, uint32(k+(c+16))))
	C = ar
	D = as
	i = aq
	E = at
m:
	l = 255 - E
	F = 255
	n = F - D
	o = F - C
	G = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if au == G {
		goto n
	}
	x = n<<8 + l<<16 + o + i<<24
o:
	if x == -1 {
		goto p
	}
	ac = x
q:
	m.StepsLeft = b - 1
	Fn14469(m, c, g, f, ac)
	a = m.M
	b = m.StepsLeft
	g = g + 1
	goto h
l:
	u = 255
	C = h & u
	D = int32(uint32(h)>>8) & u
	i = int32(uint32(h)>>24) & 127
	E = int32(uint32(h)>>16) & u
	goto m
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = 0
	if H < j {
		goto r
	}
	I = H
s:
	J = c + 3088
	p = G
	v = J
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != I {
		goto u
	}
	if j == 256 {
		L = -1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
	w = j
w:
	K = w << 2
	*(*int32)(unsafe.Add(a, uint32(J+K))) = 0
	q = c + K
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = n
	*(*int32)(unsafe.Add(a, uint32(q+16))) = l
	*(*int32)(unsafe.Add(a, uint32(q+2064))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84]))) = i
	L = w
v:
	x = L
	goto o
r:
	I = j
	goto s
u:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if av != 0 {
		w = p
		goto w
	}
	p = p + 1
	v = v + 4
	goto t
p:
	y = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if aw == y {
		goto x
	}
	ab = n<<8 + l<<16 + o + i<<24
y:
	ac = ab
	goto q
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = 0
	if O < N {
		goto z
	}
	P = O
A:
	e = c + 6200
	r = -1
	z = 1
	s = y
	t = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == P {
		ab = r
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if ax == 0 {
		goto C
	}
	Y = r
	Z = z
	aa = t
D:
	e = e + 4
	r = Y
	z = Z
	s = s + 1
	t = aa
	goto B
z:
	P = N
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	Q = ay - n
	az = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	R = az - l
	aA = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	S = aA - o
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	T = aB - i
	U = Q*Q + R*R + S*S + T*T
	V = z | base.B2i32(U < t)
	if V != 0 {
		goto E
	}
	W = t
F:
	if V != 0 {
		goto G
	}
	X = r
H:
	Y = X
	Z = 0
	aa = W
	goto D
E:
	W = U
	goto F
G:
	X = s
	goto H
j:
	ae = 3
	goto k
}
func Fn15004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, d, H, l, g, n, s, I, t, h, i, j, o, c, u int32
	var J, v, K, w, x, y, p, L, z, N, A, O, B, C, D, q int32
	var P, E, F int32
	var G, k, e int64
	f = l0 + 104
	r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = r & 7
	H = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	G = base.I64_extend_i32_u(l2 << 3)
	l = 0
	g = 95
	k = G
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	if base.B2i32(l == n)&base.B2i32(k == 0)|base.B2i32(g+-64 < n) == n {
		goto b
	}
	h = 8 - d
	i = l1
	j = r
	o = 0 - l2<<3
	c = H
	e = G
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 <= uint64(e) {
		goto d
	}
	if base.B2i32(e == 0) == 0 {
		goto e
	}
f:
	E = c
	F = j - o
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = E
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = F
	m.StepsLeft = a
	return
b:
	s = l0 + g
	I = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	t = I + (base.I32_wrap_i64(k)&255 + l)
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(t)
	l = int32(uint32(t) >> 8)
	g = g - 1
	k = int64(uint64(k) >> 8)
	goto a
d:
	u = c + f
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	K = J | int32(uint32(v)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(K)
	w = j + h
	if w != 512 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn15005(m, l0)
	b = m.M
	a = m.StepsLeft
	x = 0
	y = x
	p = x
i:
	L = v << (uint(h) % 32)
	*(*uint8)(unsafe.Add(b, uint32(p+f))) = uint8(L)
	i = i + 1
	j = y + d
	o = o + 8
	c = p
	e = e - 8
	goto c
h:
	y = w
	p = c + 1
	goto i
j:
	B = j + h
	if B != 512 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn15005(m, l0)
	b = m.M
	a = m.StepsLeft
	C = 0
	D = C
	q = C
l:
	P = A << (uint(h) % 32)
	*(*uint8)(unsafe.Add(b, uint32(q+f))) = uint8(P)
	E = q
	F = D + d
	goto g
e:
	z = c + f
	N = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	O = N | int32(uint32(A)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(O)
	if e == 8 {
		goto j
	}
	goto f
k:
	D = B
	q = c + 1
	goto l
}
func Fn15217(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0&255<<2)+uint32(_consts[85])))
	if g < 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	E = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[85])))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0&255<<(uint(e)%32))+uint32(_consts[85])))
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
func Fn15239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var j, k, t, d, c, a, l, u, n, o, p, v, q, r, g, s int32
	var w, f, h, i, x int32
	j = l2 + l3<<2 - 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + t&-2
	c = k
	a = l2
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(j) <= uint32(a))|base.B2i32(uint32(d) <= uint32(c)) == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		f = c
		h = g
		i = a
		goto c
	}
	s = 0
	if base.B2i32(g&1 == s)|base.B2i32(uint32(j) <= uint32(a)) == s {
		goto f
	}
	f = d
	h = g
	i = a
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x - f + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return (i - l2) >> 2
d:
	c = l
	a = a + 4
	goto a
e:
	l = c + 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = u | n<<8
	switch n&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = o
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = p
	a = a + 8
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(a))) = o<<10&1047552 | r&1023 + 65536
	c = p
	a = a + 4
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto d
g:
	if uint32(d) <= uint32(l) {
		goto b
	}
	p = c + 4
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	r = v | q<<8
	switch q&252 - 216 {
	case 0:
		goto b
	default:
		goto h
	case 4:
		goto i
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = d + 1
	h = w
	i = a + 4
	goto c
}
func Fn15240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var j, k, t, d, c, a, l, u, n, o, p, v, q, r, g, s int32
	var w, f, h, i, x int32
	j = l2 + l3<<2 - 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + t&-2
	c = k
	a = l2
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(j) <= uint32(a))|base.B2i32(uint32(d) <= uint32(c)) == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		f = c
		h = g
		i = a
		goto c
	}
	s = 0
	if base.B2i32(g&1 == s)|base.B2i32(uint32(j) <= uint32(a)) == s {
		goto f
	}
	f = d
	h = g
	i = a
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x - f + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return (i - l2) >> 2
d:
	c = l
	a = a + 4
	goto a
e:
	l = c + 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	o = u | n<<8
	switch n&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = o
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = p
	a = a + 8
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(a))) = o<<10&1047552 | r&1023 + 65536
	c = p
	a = a + 4
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto d
g:
	if uint32(d) <= uint32(l) {
		goto b
	}
	p = c + 4
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	r = v | q<<8
	switch q&252 - 216 {
	case 0:
		goto b
	default:
		goto h
	case 4:
		goto i
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = d + 1
	h = w
	i = a + 4
	goto c
}
func Fn15241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	s = Fn15192(m, l2, b+12, b+8, i)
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
	Fn15439(m, d, 9913, l2)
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
	G = Fn15192(m, l2, b+12, b+8, f-4)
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
	v = Fn15192(m, l2, b+12, b+8, f)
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
func Fn15247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, l, b, f, g, c, h, i, j int32
	if uint32(l0-9400) <= 270 {
		goto a
	}
	if uint32(l0-9964) <= 375 {
		goto b
	}
	j = 0
c:
	return j
a:
	switch l0 - 9408 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if uint32(l0-9541) <= 5 {
		goto f
	}
	if l0 == 9660 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[88]))))
	if 57344 < uint32(b) {
		goto h
	}
	f = b
i:
	if 61440 < uint32(b) {
		goto j
	}
	g = f
k:
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127479
	return 127482
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127466
	return 127480
f:
	d = l0 << 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))))
	e = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + e
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))))
	return l + e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 35
	return 8419
h:
	f = b | 983040
	goto i
j:
	g = b | 65536
	goto k
b:
	if l0 == 10064 {
		goto l
	}
	if uint32(l0-10150) <= 8 {
		goto m
	}
	if l0 != 10288 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 48
	return 8419
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127471
	return 127477
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 10101
	return 8419
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[89]))))
	if 57344 < uint32(c) {
		goto p
	}
	h = c
q:
	if 61440 < uint32(c) {
		goto r
	}
	i = h
s:
	j = i
	goto c
n:
	if l0 != 10231 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127482
	return 127480
p:
	h = c | 983040
	goto q
r:
	i = c | 65536
	goto s
}
func Fn15301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var o, p, E, q, e, b, c, r, f, g, s, h, i, t, u, v int32
	var F, w, j, x, y, z, A, B, C, k, D, l, n int32
	o = l2 + l3<<2
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + E
	e = q - 1
	b = p
	c = l2
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(o) <= uint32(c))|base.B2i32(uint32(e) <= uint32(b)) == 0 {
		goto d
	}
	if base.B2i32(b != e)|base.B2i32(uint32(o) <= uint32(c)) == 0 {
		goto e
	}
	C = c
	k = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = d
	return (C - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	b = l
	c = c + 4
	goto c
b:
	l = r
	n = D
	goto a
d:
	r = b + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	g = f & 255
	if 0 <= f {
		goto g
	}
	s = -1
	if base.B2i32(g == 128)|base.B2i32(uint32(g-254) < 2) != 0 {
		D = s
		goto b
	}
	h = b + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 189 < uint32((i-65)&255) {
		goto h
	}
	if uint32(f) < 4294967239 {
		goto i
	}
	if uint32(i) < 161 {
		w = 0
		goto j
	}
	t = 11679200
	u = 188
	v = -37734
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v+(t+u*g+i<<1)))))
	w = F
j:
	j = w & 65535
	if j != 0 {
		goto l
	}
	x = r
m:
	if f == -55 {
		goto n
	}
	y = h
o:
	if j != 0 {
		goto p
	}
	z = -1
q:
	l = y
	n = z
	goto a
g:
	D = g
	goto b
h:
	l = h
	n = s
	goto a
i:
	t = 11652592
	u = 380
	v = -49150
	goto k
l:
	x = h
	goto m
n:
	y = x
	goto o
p:
	z = j
	goto q
e:
	A = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if A < 0 {
		goto r
	}
	B = A & 255
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = c + 4
	k = q
	goto f
r:
	B = -1
	goto s
}
func Fn15561(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, c, l, n, I, h, J, K, o, p, L, i, q, j, r int32
	var s, t, N, u, v, w, x, y, z, A, O, P, e, Q, B, f int32
	var R, C, D, E, F, G, S, T, U, V, W, k, g int32
	d = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn690(m, h, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		i = p
		goto e
	}
	u = h
	v = o
	w = 4
h:
	x = 9
	y = u
	z = w
	A = v
i:
	m.StepsLeft = b - 1
	Fn673(m, x, A, 0, z, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	B = -2
	m.StepsLeft = b - 1
	f = Fn15492(m, e, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		g = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 0
	E = 1
	F = C + E
	if base.B2i32(47 <= uint32(F))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(136339844497535))>>(uint(base.I64_extend_i32_u(F))%64)))&E == D) == D {
		goto k
	}
	G = base.B2i32(uint32(C-79) < 3)
l:
	if G != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+40, c+16, 5, c+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 <= k {
		goto o
	}
	g = k
d:
	if g == -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	e = P
	goto c
f:
	n = 1
	m.StepsLeft = b - 1
	Fn672(m, n, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		x = n
		y = d
		z = d
		A = d
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 1 {
		e = d
		goto c
	}
	j = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto p
	}
	if r == 1 {
		e = d
		goto c
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn690(m, j, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto c
	}
	u = j
	v = s
	w = 5
	goto h
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	i = K
	goto e
j:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
k:
	G = 1
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn4509(m, 8630702, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = B
	goto d
n:
	g = -1
	goto d
}
func Fn15640(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, i, z, d, T, U, V, A, B, W, X, C, Y, r, e int32
	var s, Z, D, j, t, aa, ab, k, u, ac, ad, l, E, f, F, G int32
	var ae, v, w, H, af, g, I, ag, J, n, ah, h, ai, K, L, x int32
	var y, N, O, aj, ak, P, o, Q, p, R, al, q, am, an, ao, ap int32
	var aq, ar, as, at, au int32
	_ = at
	S = m.G0
	c = S - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = i - 56
	m.StepsLeft = b - 1
	d = Fn15588(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto h
	}
	A = i - 36
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto i
	}
	C = B
j:
	Y = *(*int32)(unsafe.Add(a, _consts[27]))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = *(*int32)(unsafe.Add(a, uint32(Y+C*12+4)))
	if uint32(e) < uint32(r) {
		goto k
	}
	s = e
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = Z & 4
	if D != 0 {
		goto m
	}
	k = e
	u = e*24 + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == s {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+u))))
	if ad != 0 {
		l = k
		goto f
	}
	k = k + 1
	u = u + 24
	goto n
b:
	m.StepsLeft = b
	return
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	Fn15602(m, d, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	C = X
	goto j
d:
	if f == 0 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 12 {
		goto p
	}
	v = F
	w = f
q:
	if v&255 == 10 {
		goto r
	}
	g = w
	I = v
s:
	if I&255 != 8 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i-32))))
	if ag&4 != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if n != h {
		goto u
	}
	q = J
v:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto a
k:
	s = r
	goto l
c:
	f = 0
	goto d
f:
	if uint32(r) <= uint32(l) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D != 0 {
		goto w
	}
	f = E + l*24
	goto d
m:
	j = e
	t = e<<4 | 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+t))))
	if ab != 0 {
		l = j
		goto f
	}
	j = j + 1
	t = t + 16
	goto x
w:
	f = E + l<<4
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	v = ae
	w = G
	goto q
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	aq = *(*int32)(unsafe.Add(a, uint32(i-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	m.StepsLeft = b - 1
	at = Fn720(m, l1, as, 2, c, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	g = H + 8
	I = af
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ai&1 != 0 {
		goto y
	}
	P = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(o == h)
	if o == h {
		p = Q
		goto e
	}
	if o != 0 {
		P = o
		goto z
	}
	p = Q
e:
	R = p
A:
	if R == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	q = al
	goto v
y:
	K = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if K == 0 {
		goto B
	}
	L = K + 1
	x = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = L - 1
	N = 0
	O = base.B2i32(y != N)
	if y == N {
		p = O
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+x)))
	if ak != h {
		L = y
		x = x + 4
		goto C
	}
	p = O
	goto e
B:
	R = 0
	goto A
}
func Fn15843(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn15819(m, i-4168)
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
	Fn4509(m, 8390918, 0)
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
	Fn671(m)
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
	G = Fn18430(m, l, c+4112, 4095)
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
	e = Fn5014(m, d&-8+24)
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
	C = Fn1434(m, l, c+16, h, h, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		m.StepsLeft = b - 1
		F = Fn18430(m, c+16, c+4112, 4095)
		a = m.M
		b = m.StepsLeft
		d = F
		goto f
	}
	n = 0
	m.StepsLeft = b - 1
	Fn18325(m, n, 2, 8393939, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, _consts[90]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, _consts[11]))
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
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[91]))))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	L = Fn18481(m, J+12303128, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	N = Fn528(m, H, 0, 8511610, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	q = 30490640
	*(*int32)(unsafe.Add(a, _consts[11])) = q
	r = q
	goto k
l:
	s = o
	goto m
h:
	base.MemoryCopy(m, u, t, d)
	goto i
}
func Fn16002(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn710(m, q, 8515951, d+-48)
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
	x = Fn1892(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	n = d + -12
	m.StepsLeft = b - 1
	f = Fn1898(m, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	B = Fn1899(m, f, d+-32, e+A, n)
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
	h = Fn1898(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	J = Fn1899(m, h, d+-32, e+I, g)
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
	Fn1897(m, g, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn15976(m, N, h)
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
	Fn15979(m, k, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, l)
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
	Fn1893(m, P)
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
	U = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	V = Fn528(m, U, 0, 8491532, c)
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
	Fn1893(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16029(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn710(m, x, 8605104, e)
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
	N = Fn16021(m, d, c)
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
	Fn680(m, 1, 8896230, 0)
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
	K = Fn5015(m, J, l)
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
	Fn16030(m, d)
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
	q = Fn5031(m, D, c, 16, 0)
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
	Fn4682(m, n)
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
func Fn16196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, i, r, s, g, h, t, u, v, w, e int32
	var x, y, j, k, z, A, B, C, D, E, F, G, H, I, f, J int32
	var K, L, N, O, P, Q, R, l, S int32
	_ = z
	n = m.G0
	c = n - 80
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	d = l0 + 32
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn4536(m, 13709788, d, 5)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = s
g:
	if g != 0 {
		goto h
	}
	h = 8851480
i:
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	v = Fn4482(m, 0, 8514164, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if x != 2 {
		goto l
	}
	j = c - -64
	k = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	z = Fn719(m, j, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[50]))
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn795(m, B, C, 8685999, 7, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn796(m, E, F, 8700398, 4, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	f = c + 48
	m.StepsLeft = b - 1
	Fn738(m, f, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn735(m, f, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn790(m, k, L, 8554173, 9, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn530(m, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	l = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	d = l1 + 8
	goto e
f:
	g = 0
	goto g
h:
	h = g
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	t = Fn4482(m, 0, 8511540, c+32)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = t
		goto k
	}
a:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8795111, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, e, q, E, r, F, G, c, g, H, I, s, t, J, u int32
	var v, w, x, K, h, L, N, O, P, Q, y, d, R, z, S, T int32
	var U, V, W, X, Y, Z, aa, ab, A, ac, i, B, j, k, l, f int32
	var C, n, o, ad int32
	p = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	q = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != q {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(G-8)))
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn690(m, g, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t != 0 {
		h = t
		goto c
	}
	u = 9
	v = g
	w = s
	x = 4
i:
	m.StepsLeft = b - 1
	Fn673(m, u, w, 0, x, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == 0 {
		goto j
	}
	O = int32(*(*uint16)(unsafe.Add(a, _consts[94])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(O)
	P = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if Q != 0 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if V == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	m.StepsLeft = b - 1
	A = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
g:
	r = 1
	m.StepsLeft = b - 1
	Fn672(m, r, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		u = q
		v = p
		w = p
		x = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = I
	goto c
j:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = y
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	z = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == y {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4665(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto l
o:
	m.StepsLeft = b - 1
	Fn4404(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8719778, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if base.B2i32(i == 0)|base.B2i32(i != B) != 0 {
		n = i
		o = B
		goto e
	}
	j = c + 33
	k = 8894990
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if f == 0 {
		n = f
		o = l
		goto e
	}
	C = 1
	if f == l {
		j = j + C
		k = k + C
		goto p
	}
	n = f
	o = l
e:
	if n-o != 0 {
		goto q
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	m.StepsLeft = b - 1
	Fn16197(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn16274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, c, B, C, D, e, j, k, l, n, E, F, G, o, p int32
	var H, I, J, K, L, N, g, q, r, s, t, O, P, Q, u, v int32
	var R, h, S, T, U, V, i, w, x, y, z, W, X, Y, Z, d int32
	f = 0
	A = m.G0
	c = A - 96
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto c
	}
	if l2&1 == 0 {
		d = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, c+92)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		d = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	N = Fn18402(m, L)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto d
	}
	h = f
e:
	S = *(*int32)(unsafe.Add(a, uint32(c)+92))
	T = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		d = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[20]))
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if w == 0 {
		goto f
	}
	y = w
g:
	if uint32(i) <= 76 {
		goto h
	}
	z = 0
i:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[91]))))
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.StepsLeft = b - 1
	Y = Fn18481(m, W+12303128, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8653506
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 48796
	m.StepsLeft = b - 1
	Fn16233(m, 4106, 8515028, c+32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = h
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if e == 44 {
		d = 5898
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	if j == 0 {
		goto j
	}
	l = j
k:
	if uint32(e) <= 76 {
		goto l
	}
	n = 0
m:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[91]))))
	F = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	G = Fn18481(m, E+12303128, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = G
	if l1 != 0 {
		goto n
	}
	o = 8993003
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8606515
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = 48784
	p = 2570
	m.StepsLeft = b - 1
	Fn16233(m, p, 8515028, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = p
	goto b
j:
	k = 30490640
	*(*int32)(unsafe.Add(a, _consts[11])) = k
	l = k
	goto k
l:
	n = e
	goto m
n:
	o = l1
	goto o
d:
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	if q == 0 {
		goto p
	}
	s = q
q:
	if uint32(g) <= 76 {
		goto r
	}
	t = 0
s:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[91]))))
	P = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	Q = Fn18481(m, O+12303128, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+80))) = Q
	if l1 != 0 {
		goto t
	}
	u = 8993003
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8761356
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48794
	v = 1290
	m.StepsLeft = b - 1
	Fn16233(m, v, 8515028, c - -64)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = v
	goto e
p:
	r = 30490640
	*(*int32)(unsafe.Add(a, _consts[11])) = r
	s = r
	goto q
r:
	t = g
	goto s
t:
	u = l1
	goto u
f:
	x = 30490640
	*(*int32)(unsafe.Add(a, _consts[11])) = x
	y = x
	goto g
h:
	z = i
	goto i
}
func Fn16523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, E, b, c, w, x, y, z, A, d, F, G, H, B, C, D int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	f = e & 255
	if 0 <= e {
		b = f
		c = l1
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = l1 + 1
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = l1 + 2
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				l = k&127 | j<<7
				if 0 <= k {
					b = l
					c = l1 + 3
				} else {
					n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					o = n&127 | l<<7
					if 0 <= n {
						b = o
						c = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						q = p&127 | o<<7
						if 0 <= p {
							b = q
							c = l1 + 5
						} else {
							r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							s = r&127 | q<<7
							if 0 <= r {
								b = s
								c = l1 + 6
							} else {
								t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								u = 7
								v = t&127 | s<<(uint(u)%32)
								if 0 <= t {
									b = v
									c = l1 + u
								} else {
									E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									b = E&127 | v<<7
									c = l1 + 8
								}
							}
						}
					}
				}
			}
		}
	}
	w = c + 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(x) {
		y = 4
		z = b - l1 + w
		if uint32(z) <= uint32(y) {
			A = y
		} else {
			A = z
		}
		D = A
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		G = *(*int32)(unsafe.Add(a, uint32(F)+40))
		H = base.I32_rem_u_s(b-d, G-4)
		B = d + H
		if uint32(x) < uint32(B) {
			C = d
		} else {
			C = B
		}
		D = w - l1 + C + 4
	}
	return D & 65535
}
func Fn16600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, aB, k, G, aC, H, p, I, aD, q, aE, J, K, L, N, O int32
	var P, i, Q, r, s, aF, R, t, b, n, l, u, d, S, v, T int32
	var aG, w, aH, U, V, W, X, Y, Z, j, aa, x, y, aI, f, ab int32
	var aJ, aK, ac, c, ad, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, ae int32
	var aV, af, aW, aX, aY, aZ, ag, ah, ai, a0, z, a1, a2, aj, ak, a3 int32
	var A, al, B, am, a4, an, C, a5, a6, a7 int32
	var ao, D, ap, aq, ar, as, at, a8, g, au, E, av, aw, ax, ay, az int64
	var a9, h, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	var bo, bp, bq, br, bs, bt, bu, F, aA int64
	o = 0
	aB = m.G0
	k = aB - 16
	m.G0 = k
	*(*uint8)(unsafe.Add(a, uint32(l2)+22)) = uint8(o)
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if o <= H {
		goto g
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	I = p & 255
	if 0 <= p {
		goto h
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	if 0 <= q {
		goto i
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	ao = base.I64_extend_i32_u(J) & 255
	if 0 <= J {
		g = ao
		i = l1
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	D = 255
	ap = base.I64_extend_i32_u(K)&D ^ (base.I64_extend_i32_u(p)&D<<14 ^ base.I64_extend_i32_u(q)&D<<7 ^ ao<<21) ^ 270548992
	if 0 <= K {
		g = ap
		i = l1 + 3
		goto b
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	aq = base.I64_extend_i32_u(L)&255 ^ ap<<7 ^ 16384
	if 0 <= L {
		g = aq
		i = l1 + 4
		goto b
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
	ar = base.I64_extend_i32_u(N)&255 ^ aq<<7 ^ 16384
	if 0 <= N {
		g = ar
		i = l1 + 5
		goto b
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
	as = base.I64_extend_i32_u(O)&255 ^ ar<<7 ^ 16384
	if 0 <= O {
		g = as
		i = l1 + 6
		goto b
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
	at = base.I64_extend_i32_u(P)&255 ^ as<<7 ^ 16384
	if 0 <= P {
		g = at
		i = l1 + 7
		goto b
	}
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	g = a8 | at<<8 ^ 32768
	i = l1 + 8
b:
	if 4294967296 <= uint64(g) {
		goto j
	}
	Q = base.I32_wrap_i64(g)
k:
	r = Q
	s = i - l1 + 1
d:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = r
	aF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	R = s & 255
	t = aF
l:
	b = aC
	n = R
	l = t
	u = o
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(l0) < uint32(l))|base.B2i32(uint32(t) <= uint32(n)) != 0 {
		al = l
		B = u
		goto n
	}
	d = l1 + n
	S = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= S {
		goto o
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	T = v & 255
	if 0 <= v {
		goto p
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= w {
		goto q
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	au = base.I64_extend_i32_u(U) & 255
	if 0 <= U {
		h = au
		j = d
		goto c
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	E = 255
	av = base.I64_extend_i32_u(V)&E ^ (base.I64_extend_i32_u(v)&E<<14 ^ base.I64_extend_i32_u(w)&E<<7 ^ au<<21) ^ 270548992
	if 0 <= V {
		h = av
		j = d + 3
		goto c
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	aw = base.I64_extend_i32_u(W)&255 ^ av<<7 ^ 16384
	if 0 <= W {
		h = aw
		j = d + 4
		goto c
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	ax = base.I64_extend_i32_u(X)&255 ^ aw<<7 ^ 16384
	if 0 <= X {
		h = ax
		j = d + 5
		goto c
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	ay = base.I64_extend_i32_u(Y)&255 ^ ax<<7 ^ 16384
	if 0 <= Y {
		h = ay
		j = d + 6
		goto c
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	az = base.I64_extend_i32_u(Z)&255 ^ ay<<7 ^ 16384
	if 0 <= Z {
		h = az
		j = d + 7
		goto c
	}
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	h = a9 | az<<8 ^ 32768
	j = d + 8
c:
	if 4294967296 <= uint64(h) {
		goto r
	}
	aa = base.I32_wrap_i64(h)
s:
	x = aa
	y = j - d + 1
e:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = x
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = aI
	ab = y & 255
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b+18))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aK
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+8))) = ac
	c = l1 + l
	switch f {
	case 0, 11:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8, 9:
		goto C
	case 10:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32(f-12) >> (uint(z) % 32))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(f&z<<(uint(z)%32))+uint32(_consts[99]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a1)
a:
	if 128 <= uint32(f) {
		goto E
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))))
	aj = a2
F:
	ak = l + aj
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	A = u + 1
	if uint32(A&65535) < uint32(a3) {
		b = b + 40
		n = n + ab
		l = ak
		u = A
		goto m
	}
	al = ak
	B = A
n:
	am = B & 65535
	if base.B2i32(am == 0)|base.B2i32(uint32(al) <= uint32(l0)) != 0 {
		goto f
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if uint32(am) < uint32(a4) {
		goto G
	}
	an = 0
H:
	C = b + an
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(C+17))))
	if a5&144 != 0 {
		goto I
	}
	a7 = 1
	*(*uint16)(unsafe.Add(a, uint32(C+16))) = uint16(a7)
f:
	*(*uint16)(unsafe.Add(a, uint32(l2)+20)) = uint16(B)
	m.G0 = k + 16
	m.StepsLeft = e
	return
g:
	R = 1
	t = H
	goto l
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = aD&127<<7 | I
	s = 2
	goto d
i:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	r = q&255 | (I<<7&16256 | aE&127<<14)
	s = 3
	goto d
j:
	Q = -1
	goto k
o:
	f = S
	ab = 1
	goto t
p:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	x = aG&127<<7 | T
	y = 2
	goto e
q:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	x = w&255 | (T<<7&16256 | aH&127<<14)
	y = 3
	goto e
r:
	aa = -1
	goto s
C:
	a0 = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a0)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(f - 8)
	goto a
B:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	F = bn + (bo<<48 | bp<<56 | bq<<40 | br<<32 | bs<<24 | bt<<16 | bu<<8)
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	ag = 8
	if F&4503599627370495 != 0 {
		goto J
	}
	ah = ag
K:
	aA = 9218868437227405312
	if F&aA != aA {
		goto L
	}
	ai = ah
M:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ai)
	goto a
A:
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	aZ = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aZ)
	*(*int64)(unsafe.Add(a, uint32(b))) = bf + (bl<<48 | bm<<56 | bk<<40 | bj<<32 | bi<<24 | bh<<16 | bg<<8)
	goto a
z:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aY)
	*(*int64)(unsafe.Add(a, uint32(b))) = bb | (bd<<16 | be<<24 | bc<<8) | base.I64_extend_i32_u(aW|aX<<8)<<32
	goto a
y:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aV)
	af = 16711935
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(base.I32_rotr(ae, int32(24))&af | base.I32_rotr(ae&af, int32(8)))
	goto a
x:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aT = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	aU = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aU)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(aR | (aS<<8 | aT<<16))
	goto a
w:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	aQ = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_s(aO | aP<<8)
	goto a
v:
	ba = int64(*(*int8)(unsafe.Add(a, uint32(c))))
	aN = 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	goto a
u:
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aM)
	goto a
D:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	aL = 1025
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto a
J:
	ah = 1
	goto K
L:
	ai = ag
	goto M
E:
	aj = int32(uint32(f-12) >> 1)
	goto F
G:
	an = -40
	goto H
I:
	m.StepsLeft = e - 1
	Fn16300(m, C)
	a = m.M
	e = m.StepsLeft
	a6 = m.ExcPending
	if a6 == 0 {
		goto f
	}
	m.StepsLeft = e
	return
}
func Fn16702(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, e, j, k, l, n, o, p, q, r, s, t, f, u, c int32
	var d, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L int32
	var g int64
	_, _, _, _ = o, q, G, I
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if h != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = i - 8
	g = *(*int64)(unsafe.Add(a, uint32(e)))
	if 2 <= uint64(g) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[101]))
	if j != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
l:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	goto f
i:
	*(*int64)(unsafe.Add(a, uint32(e))) = g - 1
	goto l
j:
	k = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = 13710252
		p = *(*int32)(unsafe.Add(a, _consts[103]))
		*(*int32)(unsafe.Add(a, _consts[103])) = p - l
		q = 13710288
		r = *(*int32)(unsafe.Add(a, _consts[104]))
		*(*int32)(unsafe.Add(a, _consts[104])) = r - 1
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(v) <= uint32(c) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(w) <= uint32(c) {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(y) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
c:
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	if C != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if A == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16238(m, d, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto b
n:
	D = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 13710252
	H = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = H - E
	I = 13710288
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = J - 1
	goto o
}
func Fn16736(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, h, b, i, j, k, l, n, o, d, p, e, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L int32
	var f, N int64
	_, _, _ = n, B, D
	g = 0
	h = m.G0
	b = h + -64
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	N = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(N)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	m.StepsLeft = c - 1
	n = Fn16700(m, b, g)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	if p != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn16362(m, J, d, K, 0, 10717)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(q) <= uint32(d) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(r) <= uint32(d) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(d) < uint32(t) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	Fn16364(m, H)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
c:
	x = *(*int32)(unsafe.Add(a, _consts[101]))
	if x != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = c - 1
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if v == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn16238(m, e, d)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = d
	goto b
h:
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = c - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 13710252
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = C - z
	D = 13710288
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = E - 1
	goto i
}
func Fn16767(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h, q, r, s, t, i, u, v, w, d, x, y, z, A, B int32
	var e, C, D, E, f, F, G, H, I, g, c, J int32
	var j, k, l, n, o, K int64
	_ = D
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if p == 3 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[101]))
	if s != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	g = H
g:
	if g == 0 {
		goto a
	}
	c = g
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = K
	J = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = c
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	q = Fn16258(m, h, 16)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		g = q
		goto g
	}
b:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, _consts[107]))
	m.StepsLeft = b - 1
	i = m.T0[t].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	if uint32(v) <= 15 {
		goto h
	}
i:
	j = *(*int64)(unsafe.Add(a, _consts[109]))
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[103])))
	l = base.I64_extend_i32_s(i)
	if j-l <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
d:
	w = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	e = z + B
	*(*int32)(unsafe.Add(a, _consts[103])) = e
	C = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(C) < uint32(e) {
		goto k
	}
l:
	D = 13710288
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	f = E + 1
	*(*int32)(unsafe.Add(a, _consts[104])) = f
	F = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(f) <= uint32(F) {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = f
	c = d
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[108])) = 16
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[110])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[113]))
	if base.B2i32(n == 0)|base.B2i32(k < n-l) != 0 {
		goto d
	}
	goto a
k:
	*(*int32)(unsafe.Add(a, _consts[111])) = e
	goto l
}
func Fn16818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, I, c, q, k, r, s, t, u, v, d, w, g, l, x, e int32
	var J, K, y, L, z, N, O, P, h, Q, R, i, A, B, S, C int32
	var D, T, U, n, E, o, p, F, G, H, j int32
	_ = O
	f = 0
	I = m.G0
	c = I - 32
	m.G0 = c
	if l1 == f {
		j = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = q & -134254609
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10781
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10782
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = q & 134254608
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r < u {
		goto b
	}
	G = k
	H = t
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G | H
	j = f
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
b:
	v = u
	d = s
	w = k
	g = t
	l = l1 + 8
	x = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e != 0 {
		goto e
	}
	n = v
	E = d
	o = w
	p = g
f:
	F = x + 1
	if F < n {
		v = n
		d = E
		w = o
		g = p
		l = l + 16
		x = F
		goto d
	}
	G = o
	H = p
	goto c
e:
	J = *(*int32)(unsafe.Add(a, uint32(d)+248))
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = J + K
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = y
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(L)+140))
	if z < y {
		goto g
	}
	m.StepsLeft = b - 1
	O = Fn16396(m, c+4, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+248))
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = Q - R
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = i & 134254608
	if A == 0 {
		goto i
	}
	B = i & -134254609
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S | i&32784
	C = B
	D = g | A
j:
	T = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 < T {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = U
	E = h
	o = C
	p = D
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	m.StepsLeft = b - 1
	Fn16295(m, d, 8912795, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		j = 1
		goto a
	}
h:
	m.StepsLeft = b
	return 0
i:
	C = i
	D = g
	goto j
k:
	j = 1
	goto a
}
func Fn16845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, j, q, r, s, t, u, e, k, v, l, n, w, d, x int32
	var g, y, z, A, B, f, o, h, C, D, E, F, G, H, i, I int32
	_ = z
	p = m.G0
	c = p - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto c
	}
	e = j
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if k == 0 {
		goto e
	}
	n = k - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(n)
	w = *(*int32)(unsafe.Add(a, uint32(l0+n&255<<2)+132))
	d = w
f:
	if l1 <= 1 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)+108))
	y = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if y <= g {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = g + 1
	B = *(*int32)(unsafe.Add(a, uint32(e)+104))
	f = B + g*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = 146
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if o != 0 {
		goto k
	}
	h = l0
l:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h)+27)))
	D = C | 2
	*(*uint16)(unsafe.Add(a, uint32(h)+27)) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F+l2<<4)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn16825(m, l0, 8757375, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(i) {
		goto b
	}
	I = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0+i<<2)+132)) = d
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q == 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	t = Fn16397(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto d
m:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	s = r | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(s)
	goto n
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	l = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l
	d = l
	goto f
g:
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8774994, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	z = Fn16410(m, e, 146, l1, d, l2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	h = o
	goto l
}
func Fn16862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, c, d, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, i, E, j, F, f, G, e, H, k, I, J int32
	var K, L, g int32
	_, _ = y, A
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	if h&1 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if uint32(n) <= uint32(c) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(o) <= uint32(c) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+360))
	if uint32(c) < uint32(q) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
c:
	if l3 != 0 {
		goto i
	}
	f = l2
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn16258(m, G, 16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e
	if e == 0 {
		goto k
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+13)))
	L = K | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+13)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	g = 1
f:
	m.StepsLeft = b
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	l = h & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(l)
	goto c
d:
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	if u != 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if s == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn16238(m, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = c
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 13710252
	z = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = z - w
	A = 13710288
	B = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = B - 1
	goto m
i:
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn16846(m, E, l2, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		g = i
		goto f
	}
	f = j
	goto j
k:
	k = 0
	if f == k {
		g = k
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn16640(m, I, f, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn16918(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, f, z, A, g, h, i, B, j, C, D, E, F, G, k int32
	var H, o, p, l, q, n, I, J, r, s, K, L, N, O, P, Q int32
	var t, R, u, S, v, w, e, T, x, d int32
	var U int64
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	m.StepsLeft = b - 1
	f = Fn16244(m, U+1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f
	if f != 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if N != 0 {
		d = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if O != 0 {
		d = c
		goto a
	}
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < Q {
		goto e
	}
f:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(t)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = R + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if u == t {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn16295(m, u, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 7
	w = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if w == 0 {
		d = c
		goto a
	}
	e = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	T = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = T + 1
	x = *(*int32)(unsafe.Add(a, uint32(e)+164))
	if x != 0 {
		e = x
		goto g
	}
	d = c
a:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
d:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if A != 0 {
		goto h
	}
	r = c
	s = f
i:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(s+r))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = L
	goto a
h:
	g = 8
	h = 0
	i = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*int16)(unsafe.Add(a, uint32(B+h))))
	if 0 <= j {
		goto k
	}
	if j == -1 {
		k = 68
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(E+g)))
	m.StepsLeft = b - 1
	G = Fn16909(m, F)
	a = m.M
	b = m.StepsLeft
	k = G
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = 65
	p = base.I32_extend8_s(k)
	if p <= o {
		goto l
	}
	l = p
m:
	if 67 <= l {
		goto n
	}
	q = l
o:
	*(*uint8)(unsafe.Add(a, uint32(H+i))) = uint8(q)
	n = i + 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if uint32(n) < uint32(I) {
		g = g + 16
		h = h + 2
		i = n
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = n
	s = J
	goto i
k:
	C = *(*int32)(unsafe.Add(a, uint32(y)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+j*12)+5)))
	k = D
	goto c
l:
	l = o
	goto m
n:
	q = 67
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto f
}
func Fn17001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, l, t, u, v, e, n, h, f, w, o, x, y, z, c int32
	var i, p, j, A, B, C, D, d, q, k, E, F, G, H, I, r int32
	_, _ = t, B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if s <= g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = v + g*20
	n = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(e))) = 72
c:
	if l3 != 0 {
		goto d
	}
	h = 35
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if w <= f {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = z + f*20
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(i)
	p = f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if A <= j {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = j + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	d = D + j*20
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 95
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if 0 < k {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+83)))
	if H != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	r = I + p*20
m:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	m.StepsLeft = b
	return
b:
	l = 0
	m.StepsLeft = b - 1
	t = Fn16410(m, l0, 72, l, l2, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	h = 31
	goto e
f:
	o = 0
	m.StepsLeft = b - 1
	x = Fn16410(m, l0, h, l1, o, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = x
	goto g
h:
	m.StepsLeft = b - 1
	B = Fn16410(m, l0, 95, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	F = 128
	*(*uint16)(unsafe.Add(a, uint32(E+k*20-18))) = uint16(F)
	goto k
l:
	r = 13710664
	goto m
}
func Fn17088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, i, l, A, n, o, d, B, C, e, D, E, p, F, q int32
	var f, g, G, r, j, h, H, s, k, I, J, K, t, u, L, N int32
	var O, P, v, Q, w, x, R, y int32
	_ = N
	z = m.G0
	c = z - 32
	m.G0 = c
	i = l3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = l0 + 8 + i*48
	A = *(*int32)(unsafe.Add(b, uint32(l)+8))
	n = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if n != 0 {
		goto g
	}
h:
	x = i + 1
	R = *(*int32)(unsafe.Add(b, uint32(l0)))
	if x < R {
		i = x
		goto f
	}
	y = 0
i:
	m.G0 = c + 32
	m.StepsLeft = a
	return y
g:
	o = *(*int32)(unsafe.Add(b, uint32(l)+16))
	d = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if B == 0 {
		goto b
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(d)+50)))
	if C == 0 {
		goto b
	}
	e = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+4))
	E = int32(*(*uint16)(unsafe.Add(b, uint32(D+e<<1))))
	if E != 65534 {
		goto a
	}
	p = e << 4
	F = *(*int32)(unsafe.Add(b, uint32(d)+40))
	q = *(*int32)(unsafe.Add(b, uint32(p+F)+8))
	f = 0
	if l2 == f {
		j = f
		goto c
	}
	g = l2
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g)+5)))
	if G&32 == 0 {
		j = g
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if r != 0 {
		g = r
		goto l
	}
	j = 0
c:
	if q == 0 {
		k = f
		goto d
	}
	h = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h)+5)))
	if H&32 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if s != 0 {
		h = s
		goto m
	}
	k = f
d:
	m.StepsLeft = a - 1
	I = Fn16989(m, 0, j, k, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	if I != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+40))
	t = *(*int32)(unsafe.Add(b, uint32(K+p)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 10731
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 10732
	u = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	L = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+24)) = uint16(L)
	if t == u {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn16396(m, c+4, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	P = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = -2
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	y = 1
	goto i
b:
	w = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if w != 0 {
		d = w
		goto j
	}
	goto h
a:
	v = e + 1
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(d)+50)))
	if uint32(v) < uint32(Q) {
		e = v
		goto k
	}
	goto b
n:
	k = h
	goto d
e:
	m.StepsLeft = a
	return 0
}
func Fn17134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, o, p, q, r, b, h, s, t, u, v, w, x, i, y int32
	var j, k, z, A, e, l, B, C, D, E, F, G, f, n, H, I int32
	var J, K, L int32
	var N, O, P, Q, R int64
	_, _ = D, J
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(g)+16)))
	if 0 <= o {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = r
f:
	if b == 0 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	N = int64(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if base.B2i32(int64(1)<<(uint(N)%64)&-6148914691236517206 == 0) == 0 {
		goto g
	}
	if h != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	n = f & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(n)
	if f&18 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if H&32 != 0 {
		goto a
	}
	I = n | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(I)
	m.StepsLeft = c - 1
	J = Fn16360(m, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
c:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	p = Fn16379(m, l0, 40)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		b = p
		goto f
	}
b:
	m.StepsLeft = c
	return
g:
	if h == 0 {
		goto a
	}
	goto c
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(v+w*20-4)))
	m.StepsLeft = c - 1
	i = Fn16568(m, b, d, x)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	j = 0
	if t != 0 {
		goto i
	}
	k = base.B2i32(i <= j)
j:
	if k == 0 {
		goto k
	}
	goto c
i:
	k = base.B2i32(j <= i)
	goto j
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if z&144 != 0 {
		goto l
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	l = e & -4097
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(l)
	if e&18 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if B&32 != 0 {
		goto a
	}
	C = l | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(C)
	m.StepsLeft = c - 1
	D = Fn16360(m, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	m.StepsLeft = c
	return
l:
	m.StepsLeft = c - 1
	Fn16300(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn17168(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var x, b, c, d, k, l, n, o, p, q, r, s, t, u, v int32
	var w int64
	var e, f, y, z, A, B, C, g, h, D, E, F, G, H, i, j float64
	var I, J, K, L, N float64
	x = m.G0
	b = x - 32
	if uint64(l1-4503599627370496) <= 18437736874454810624 {
		w = base.I64_rem_s(l1, int64(16384))
		e = base.F64_convert_i64_s(l1 - w)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(f, e)
		c = b + 16
		d = b + 24
		k = base.F64_gt(base.F64_abs(f), base.F64_abs(e))
		if k != 0 {
			l = c
		} else {
			l = d
		}
		y = *(*float64)(unsafe.Add(a, uint32(l)))
		z = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if k != 0 {
			n = d
		} else {
			n = c
		}
		A = *(*float64)(unsafe.Add(a, uint32(n)))
		B = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(z, base.F64_add(A, base.F64_sub(y, B)))
		C = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = C
		g = base.F64_convert_i64_s(w)
		*(*float64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*float64)(unsafe.Add(a, uint32(l0)))
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = h
		*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(h, g)
		o = base.F64_gt(base.F64_abs(h), base.F64_abs(g))
		if o != 0 {
			p = c
		} else {
			p = d
		}
		D = *(*float64)(unsafe.Add(a, uint32(p)))
		E = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		if o != 0 {
			q = d
		} else {
			q = c
		}
		F = *(*float64)(unsafe.Add(a, uint32(q)))
		G = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(E, base.F64_add(F, base.F64_sub(D, G)))
		H = *(*float64)(unsafe.Add(a, uint32(b)+8))
		*(*float64)(unsafe.Add(a, uint32(l0))) = H
		return
	}
	i = base.F64_convert_i64_s(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(j, i)
	r = b + 16
	s = b + 24
	t = base.F64_gt(base.F64_abs(j), base.F64_abs(i))
	if t != 0 {
		u = r
	} else {
		u = s
	}
	I = *(*float64)(unsafe.Add(a, uint32(u)))
	J = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		v = s
	} else {
		v = r
	}
	K = *(*float64)(unsafe.Add(a, uint32(v)))
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(J, base.F64_add(K, base.F64_sub(I, L)))
	N = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	return
}
func Fn17199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, v, w, h, x, d, e, f, n, o, y, p, q, r, z int32
	var i, j, k, s, A, B, t, u, l, C, D, E, F, G, H, I int32
	var J, K, L int32
	_, _ = G, I
	if l1 == 186 {
		goto c
	}
	g = l3 + 1
	m.StepsLeft = a - 1
	c = Fn16244(m, base.I64_extend_i32_s(g))
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
f:
	if l3 != 0 {
		goto g
	}
h:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(h)+uint32(_consts[114]))))
	if x < 0 {
		goto i
	}
j:
	if l4 == 0 {
		goto k
	}
	i = c
	j = l4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if k == s {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[115]))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[115]))))
	t = A - B
	if t != 0 {
		l = t
		goto b
	}
n:
	u = 1
	i = i + u
	j = j + u
	goto l
c:
	*(*int32)(unsafe.Add(b, uint32(l5))) = 1
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn16364(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 7
e:
	base.MemoryFill(m, c, int32(0), g)
	goto f
g:
	base.MemoryCopy(m, c, l2, l3)
	goto h
i:
	if h == 91 {
		goto o
	}
	d = h
p:
	e = 1
	f = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e+c))))
	if d == n {
		goto r
	}
	p = n
	q = e
s:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(p)
	r = 1
	e = q + r
	f = f + r
	goto q
o:
	d = 93
	goto p
t:
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(z)
	goto j
r:
	o = e + 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
	if d != y {
		goto t
	}
	p = d
	q = o
	goto s
b:
	*(*int32)(unsafe.Add(b, uint32(l5))) = l
	C = *(*int32)(unsafe.Add(b, _consts[101]))
	if C != 0 {
		goto u
	}
v:
	K = *(*int32)(unsafe.Add(b, _consts[105]))
	m.StepsLeft = a - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
k:
	l = 1
	goto b
m:
	if k != 0 {
		goto n
	}
	l = 0
	goto b
u:
	D = *(*int32)(unsafe.Add(b, _consts[102]))
	m.StepsLeft = a - 1
	E = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 13710252
	H = *(*int32)(unsafe.Add(b, _consts[103]))
	*(*int32)(unsafe.Add(b, _consts[103])) = H - E
	I = 13710288
	J = *(*int32)(unsafe.Add(b, _consts[104]))
	*(*int32)(unsafe.Add(b, _consts[104])) = J - 1
	goto v
}
func Fn17202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, o, p, u, v, w, x, i, c, k, y, z, q, f, A int32
	var B, C, D, r, E, F, G, g, s, H, I, l, J, h, K int32
	var t, L, N, d int64
	var n float64
	_, _ = D, F
	j = 0
	t = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == j {
		i = j
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	p = 514
	if o&p != p {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if u != 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = v
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if k&36 != 0 {
		goto f
	}
	if k&8 != 0 {
		goto g
	}
	if k&18 == 0 {
		d = t
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		d = t
		goto a
	}
	z = m.G0
	q = 16
	f = z - q
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	D = Fn16391(m, A, f+8, B, C)
	a = m.M
	b = m.StepsLeft
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + q
	d = N
a:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	F = Fn16299(m, E, i, -1, r, -1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	g = base.I32_wrap_i64(d)
	if g != 0 {
		goto h
	}
	s = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if I&1 != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
d:
	if o&1 != 0 {
		i = j
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn16251(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = w
		goto c
	}
e:
	m.StepsLeft = b
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	d = L
	goto a
g:
	n = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(n, float64(-9.223372036854775e+18)) != 0 {
		goto l
	}
	if base.F64_gt(n, float64(9.223372036854775e+18)) != 0 {
		goto m
	}
	d = base.I64_trunc_sat_f64_s(n)
	goto a
l:
	d = int64(-9223372036854775807 - 1)
	goto a
m:
	d = 9223372036854775807
	goto a
h:
	s = g
	goto i
j:
	switch g - 100 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if g == 516 {
		h = 8813357
		goto b
	}
	l = g & 255
	if base.B2i32(28 < uint32(l))|int32(1)<<(uint(l)%32)&21037060 != 0 {
		h = 8523106
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[116])))
	h = J
b:
	m.StepsLeft = b - 1
	Fn16362(m, l0, h, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	goto k
o:
	h = 8680656
	goto b
n:
	h = 8680400
	goto b
}
func Fn17463(m *base.Module, l0 int32, l1 int32) {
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
	Y = Fn710(m, X, 8805808, c+32)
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
	af = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if af != 1 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+236)))
	if ag&128 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[118]))
	z = 0
	m.StepsLeft = b - 1
	ai = Fn528(m, ah, z, 8398395, z)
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
	ac = *(*int32)(unsafe.Add(a, _consts[118]))
	y = 0
	m.StepsLeft = b - 1
	ad = Fn528(m, ac, y, 8455263, y)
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
	ap = Fn18572(m, h+16, d+16, E)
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
	aJ = Fn17527(m, aI, c+44)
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
	aL = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	aM = Fn528(m, aL, 0, 8515931, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4966(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	ak = Fn4520(m, d)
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
	as = Fn17360(m, f)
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
	aF = Fn18572(m, j+16, e+16, O)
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
	aw = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	ax = Fn528(m, aw, 0, 8646865, c+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	aA = Fn4520(m, e)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = aB
	goto s
g:
	R = 0
	goto u
}
func Fn17464(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn710(m, t, 8805808, d+-16)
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
	C = Fn17353(m, e+16, B)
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
	J = Fn18408(m, 0, s, f+8)
	a = m.M
	b = m.StepsLeft
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ad = base.I64_div_u_s(ac, s)
	m.G0 = f + 16
	m.StepsLeft = b - 1
	h = Fn17366(m, G, e+n, H, 8768800, 2, d+-4, base.I32_wrap_i64(ad))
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
	Fn17525(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	V = Fn17527(m, U, d+-4)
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
	X = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	Y = Fn528(m, X, 0, 8515931, d+-32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4966(m, aa)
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
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	k = 0
	m.StepsLeft = b - 1
	z = Fn528(m, y, k, 8455263, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	D = *(*int32)(unsafe.Add(a, _consts[118]))
	l = 0
	m.StepsLeft = b - 1
	E = Fn528(m, D, l, 8394526, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Q = Fn528(m, o, 0, 8729262, c)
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
	L = Fn528(m, o, 0, 8513329, d+-48)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4966(m, O)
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
func Fn17738(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn719(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	x = 13689604
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = d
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
	*(*int32)(unsafe.Add(a, _consts[121])) = y
	if e != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	T = Fn528(m, S, 0, 8464959, c)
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
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if f != 0 {
		goto e
	}
f:
	g = 0
	m.StepsLeft = b - 1
	Fn4505(m, g, 8455441, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	t = *(*int32)(unsafe.Add(a, _consts[120]))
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
	Fn3240(m, e, n, L, o, j, k, l, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[10]))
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
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	F = Fn528(m, E, 0, 8791710, c+16)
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
	Fn4682(m, l1)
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
func Fn17790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if D == 2737 {
		h = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = *(*int32)(unsafe.Add(a, _consts[122]))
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
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	J = Fn528(m, I, 0, 8791538, e+-48)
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
	p = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	q = Fn528(m, p, 0, 8790304, c)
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
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	v = Fn528(m, u, 0, 8790212, e+-16)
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
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	A = Fn528(m, z, 0, 8789906, e+-32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17819(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, t, u, H, I, v, J, K, L, w, N, O int32
	var i, l, P, Q, n, R, f, S, T, o, x, g, p, q, U, j int32
	var y, h, V, r, s, z, A, d, k, W, X, B, e, Y, Z, aa int32
	var ab, ac, C int32
	_, _ = Z, ab
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(G-16)))
	if t == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	K = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	w = *(*int32)(unsafe.Add(a, _consts[123]))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	O = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i = O
	l = N * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+84))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if Q != R {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if f == 0 {
		o = 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		o = 6
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	o = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p <= 47 {
		goto j
	}
k:
	j = g + 16
	y = c + 28
	h = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = base.B2i32(V == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(j+r))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		e = h
		goto a
	}
	z = q - r
	A = 10
	if base.B2i32(A < z)|base.B2i32(z == A)&base.B2i32(51 <= s) != 0 {
		e = h
		goto a
	}
	d = s - 48
	k = r + 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	if q == k {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	B = (X - 48) & 255
	if 9 < uint32(B) {
		e = h
		goto a
	}
	d = d*10 + B
	k = k + 1
	goto l
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	if u != 0 {
		goto n
	}
o:
	v = 0
	m.StepsLeft = b - 1
	Fn4505(m, v, 8455441, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	if H == I {
		goto c
	}
	goto o
d:
	C = 24
	i = i + C
	l = l - C
	goto i
e:
	m.StepsLeft = b - 1
	ab = Fn4572(m, x, g, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto d
j:
	if p != 45 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((U-58)&255) < 246 {
		goto e
	}
	goto k
p:
	if e == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Z = Fn4588(m, x, Y, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto d
a:
	goto p
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 45 {
		goto q
	}
	if d < 0 {
		e = h
		goto a
	}
r:
	e = 1
	goto a
q:
	if d-1 < 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - d
	goto r
}
func Fn17871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, g, k, u, v, l, w, x, h, y, z, f int32
	var i, A, j, B, n, d, e, C, o, D, E, p, F, G, H, I int32
	_ = H
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = int32(uint32(x) >> 8)
	if h == 8388607 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	z = *(*int32)(unsafe.Add(a, _consts[125]))
	f = z
	i = y * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	H = Fn528(m, G, 0, 8790735, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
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
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	if k != 0 {
		goto i
	}
j:
	l = 0
	m.StepsLeft = b - 1
	Fn4505(m, l, 8455441, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	if u == v {
		goto a
	}
	goto j
f:
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if A == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if B != h {
		goto c
	}
	if l2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn17594(m, l1, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
c:
	p = 24
	f = f + p
	i = i - p
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	d = Fn18585(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5014(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(D)
	goto a
l:
	base.MemoryCopy(m, o, n, d)
	goto m
}
func Fn17894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn17895(m, e, l1)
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
	E = Fn18396(m, p, n)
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
	h = Fn5014(m, g&-8+24)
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
	Z = Fn18404(m, H, 0, j)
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
	k = Fn18410(m, I, d+8, 1, d+4)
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
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	f = 0
	goto b
e:
	if k == 76 {
		goto h
	}
	s = k
i:
	*(*int32)(unsafe.Add(a, _consts[20])) = s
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
	Fn18325(m, y, 2, 8723358, y)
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
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	f = -1
	goto b
j:
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	u = *(*int32)(unsafe.Add(a, _consts[11]))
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
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[91]))))
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	P = Fn18481(m, N+12303128, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8912244, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto k
l:
	v = 30490640
	*(*int32)(unsafe.Add(a, _consts[11])) = v
	w = v
	goto m
n:
	x = t
	goto o
}
func Fn17959(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn710(m, k, 8943812, d)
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
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	if o != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17936(m, 2, 8638703)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[126]))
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if r&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn17934(m, 8437724)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	t = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4991(m)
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
	H = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn4701(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn319(m, c, e)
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
	Fn4966(m, c)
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
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18053(m *base.Module, l0 int32, l1 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	A = Fn710(m, z, 8944947, c)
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
	d = Fn6218(m, E)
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
	g = Fn18014(m, u, t)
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
	Fn6221(m, g, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6219(m, g, h, 0)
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
	C = Fn715(m, j)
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
	Fn679(m, 1, 8687452, 0)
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
	Fn18325(m, k, 2, 8439708, k)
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
	Fn18325(m, w, 2, 8428520, w)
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
	q = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	t = 0
	u = q
	goto o
m:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+304))
	m.StepsLeft = b - 1
	P = Fn4538(m, i+44, O)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	R = *(*int32)(unsafe.Add(a, _consts[132]))
	if Q != R {
		s = r
		goto n
	}
	goto d
	goto d
}
func Fn18394(m *base.Module, l0 int32, l1 int64, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var K, b, i, l, L, e, N, n, o, p int32
	var q, f, r, s, j, t, u, v, g, w, x, y, z, A, B, O int64
	var C, D, E, h, d, F, k, G, H, I, J, P, Q int64
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1|int64(-9223372036854775807-1) == 0 {
		goto a
	}
	if uint64(l1) < 2 {
		goto b
	}
	i = 16
	l = b + i
	L = m.G0
	e = L - i
	m.G0 = e
	N = m.G0
	n = N - i
	m.G0 = n
	q = 3087900671
	f = 3671234140
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(f) {
		goto d
	}
	j = f
e:
	t = -4 - j*-1266874889709551616
	u = 4000000000
	v = base.I64_div_u_s(t, u)
	g = v
	w = t - v*u
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(g) {
		goto g
	}
	z = g
h:
	A = z + j<<32
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	B = 9223372036
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	o = 16
	m.G0 = n + o
	*(*int64)(unsafe.Add(a, uint32(l))) = A
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = B
	m.G0 = e + o
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	D = 0
	if C == D {
		goto i
	}
	p = base.B2i32(uint64(C) < uint64(D))
j:
	if p != 0 {
		goto a
	}
b:
	E = 1000000000
	h = 0
	d = 32
	F = int64(uint64(l1) >> (uint(d) % 64))
	k = 4294967295
	G = l1 & k
	H = G * E
	I = int64(uint64(H)>>(uint(d)%64)) + G*h
	J = E*F + I&k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h + h*l1 + F*h + int64(uint64(I)>>(uint(d)%64)) + int64(uint64(J)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = H&k | J<<(uint(d)%64)
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
d:
	r = f - 1
	s = q + 4000000000
	if uint64(s) < 4294967296 {
		q = s
		f = r
		goto c
	}
	j = r
	goto e
g:
	x = g - 1
	y = w + 4000000000
	if uint64(y) < 4294967296 {
		g = x
		w = y
		goto f
	}
	z = x
	goto h
i:
	p = base.B2i32(uint64(O) < uint64(l1))
	goto j
}
func Fn18520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, g, h, n, o, p, C, q, r, s, i, j, t, u, v int32
	var w, d, x, y, k, e, z, A, l, B int32
	if l3 != 0 {
		goto d
	}
	c = 30491024
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		l = -2
		goto b
	}
	if f != 0 {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if n != 0 {
		goto i
	}
	o = 30490640
	*(*int32)(unsafe.Add(a, _consts[11])) = o
	p = o
j:
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C == 0 {
		goto k
	}
	q = g - 194
	if 50 < uint32(q) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[133])))
	s = l2 - 1
	if s == 0 {
		B = r
		goto c
	}
	i = l1 + 1
	j = r
	t = s
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(uint32(u) >> 3)
	if 7 < uint32(v-16|(j>>26+v)) {
		goto a
	}
	w = 1
	d = t - w
	x = j
	y = u
	k = i + w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = y&255 - 128 | x<<6
	if 0 <= e {
		goto n
	}
	if d == 0 {
		B = e
		goto c
	}
	z = 1
	A = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if A < -64 {
		d = d - z
		x = e
		y = A
		k = k + z
		goto m
	}
a:
	*(*int32)(unsafe.Add(a, _consts[20])) = 25
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	l = -1
b:
	m.StepsLeft = b
	return l
d:
	c = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b
	return -2
f:
	if f != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	i = l1
	j = f
	t = l2
	goto l
h:
	if l0 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return base.B2i32(h != 0)
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto p
i:
	p = n
	goto j
k:
	if l0 == 0 {
		l = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h & 57343
	m.StepsLeft = b
	return 1
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if l0 != 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return l2 - d
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto r
}
func Fn18579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, c int32
	var d, e, B, C, D, n, E, F, o, f, G, p, g, h, q, H int32
	var I, J, K int32
	if (l1^l0)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		c = l1
		d = l0
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r == 0 {
		goto a
	}
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		goto e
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
		goto f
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
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	c = l1 + A
	d = l0 + A
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		p = c
		g = e
		h = d
		goto c
	}
	C = c
	D = e
	n = d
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
		C = o
		D = f
		n = F
		goto h
	}
	p = o
	g = f
	h = F
c:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if g&255 == 0 {
		goto a
	}
	q = p + 1
	H = h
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
a:
	m.StepsLeft = b
	return l0
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = l1
	g = L
	h = l0
	goto c
e:
	c = i
	d = t
	goto b
f:
	c = j
	d = w
	goto b
g:
	c = l
	d = y
	goto b
}
func Fn18739(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, d, f, H, g, I, J, p, q, K, r, h, L, N, s int32
	var t, O, u, i, P, Q, v, R, S, j, w, x, y, T, U, e int32
	var z, V, W, k, X, Y, A, B, l, n, o, C, D, E, F, Z int32
	c = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn690(m, g, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	r = q
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn690(m, h, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		A = h
		B = s
		goto d
	}
	u = t
k:
	if f == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto l
	}
	v = 3
	m.StepsLeft = b - 1
	R = Fn697(m, i, d+12, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	l = i
	n = v
	o = 0
f:
	C = o
	D = l
	E = n
	F = 9
m:
	m.StepsLeft = b - 1
	Fn673(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn672(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = c
		E = c
		F = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
d:
	l = A
	n = B
	o = 4
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	r = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	u = N
	goto k
b:
	m.StepsLeft = b - 1
	z = Fn15492(m, e, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	k = Fn15504(m, l2, r, u, W, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(k) <= 4294967279 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn15499(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	if f != 4 {
		e = c
		goto b
	}
	j = l0 + 96
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if w != 6 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	goto e
o:
	if w == 1 {
		e = c
		goto b
	}
	x = 4
	m.StepsLeft = b - 1
	y = Fn690(m, j, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto b
	}
	l = j
	n = x
	o = 5
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
}
func Fn18754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn673(m, l, h, k, j, i)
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
	Fn709(m, t)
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
	Q = Fn1790(m, d+8, c, y, l2)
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
	Fn672(m, 2, 3)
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
	I = Fn708(m, s, d+8, t, d+4)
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
	E = Fn4568(m, e)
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
	Fn18325(m, x, 8192, l3, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	if P != 0 {
		goto d
	}
	goto l
m:
	y = l0 + 80
	goto n
}
func Fn18755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, g, d, s, c, l, t, u, v, n, w, x, h, y, f int32
	var z, A, B, o, C, D, E, F, j, G, e, k, H, I, J, i int32
	var K, L, N, O, P, Q, R, p, S, T int32
	_, _ = N, P
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.G0
	c = s - 48
	m.G0 = c
	l = d - 16
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(t) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != 0 {
		h = n
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4418(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
c:
	y = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = b - 1
	f = Fn4543(m, y+3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4606(m, f, h, 303)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	o = c + 32
	m.StepsLeft = b - 1
	Fn15584(m, g, 8489495, 5, f, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E&1 | 2
	m.StepsLeft = b - 1
	Fn15584(m, g, 8726302, 11, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(e) < uint32(H) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn15584(m, g, 8548070, 4, f, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn671(m)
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
e:
	m.StepsLeft = b - 1
	u = Fn4416(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+28))
	i = I + J*e
	K = *(*int32)(unsafe.Add(a, _consts[134]))
	if K == g {
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn4588(m, j, e, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
b:
	e = e + 1
	goto f
h:
	m.StepsLeft = b - 1
	Fn16070(m, c, i, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4588(m, j, e, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
