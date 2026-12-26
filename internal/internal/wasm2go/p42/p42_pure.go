package p42

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p36"
	"math"
	"unsafe"
)

func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, E, t, F, G, H, h, I, J, u, v, K, L, N, i int32
	var O, P, w, Q, R, S, j, T, U, k, V, W, x, c, d, X int32
	var y, Y, Z, aa, l, z, ab, ac, n, ad, ae, o, af, ag, ah, f int32
	var p, A, ai, g, aj, B, ak, al, am, q, an, ao, r, s, C, ap int32
	var aq, ar, as int64
	e = 12717112
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+129)))
	if E != 0 {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if u != 0 {
		goto i
	}
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	if P != 0 {
		goto k
	}
l:
	k = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if V != 2 {
		s = k
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if W != 0 {
		s = k
		goto b
	}
	x = l0 + 180
	c = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if d == 0 {
		s = c
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	if X&1 != 0 {
		goto n
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == l {
		n = l
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ab == 1 {
		n = l
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = ac
d:
	m.StepsLeft = b - 1
	ad = Fn3288(m, d, n, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = ad
o:
	if o == 0 {
		r = c
		goto c
	}
	if c == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = ag
	p = ah
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if A != 12 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	g = ai
r:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aj == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if B == ak {
		goto s
	}
	q = B
t:
	as = *(*int64)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(q))) = as
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ao + 16
f:
	f = f + (af<<1&8 ^ 24)
	p = p - 1
	goto p
g:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == F {
		goto u
	}
	h = t
v:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(h))) = aq
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = J + 16
	goto h
u:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		H = *(*int32)(unsafe.Add(a, _consts[1]))
		h = H
		goto v
	}
a:
	m.StepsLeft = b
	return 0
i:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if v == K {
		goto w
	}
	i = v
x:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = O + 16
	goto j
w:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	i = N
	goto x
k:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if w == Q {
		goto y
	}
	j = w
z:
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(j))) = ar
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = U + 16
	goto l
y:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	j = S
	goto z
b:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (ap - C) >> 4
	m.StepsLeft = b
	return s
c:
	x = d + 32
	c = r
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+196)))
	if Y&1 == 0 {
		r = c
		goto c
	}
	m.StepsLeft = b - 1
	Z = Fn200(m, e, y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = Z
	goto o
e:
	r = o
	goto c
q:
	if A != 0 {
		g = f
		goto r
	}
	goto f
s:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	q = am
	goto t
}
func Fn304(m *base.Module, l0 int32) int32 {
	var k, d, a, l, e, b, n, f, c, o, g, h, i, j int32
	_, _, _, _ = k, l, n, o
	k = base.B2i32(uint32(l0) < 65536)
	if uint32(l0) < 65536 {
		d = 16
	} else {
		d = 0
	}
	if uint32(l0) < 65536 {
		a = l0 << 16
	} else {
		a = l0
	}
	l = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		e = d | 8
	} else {
		e = d
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	n = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		f = e | 4
	} else {
		f = e
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	o = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		g = f | 2
	} else {
		g = f
	}
	if uint32(c) < 1073741824 {
		h = c << 2
	} else {
		h = c
	}
	if uint32(h) < 1073741824 {
		i = 32
	} else {
		i = g + 1
	}
	if h < 0 {
		j = g
	} else {
		j = i
	}
	return j
}
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ap, c, l, aq, G, H, ar, I, J, n, K, L, as, at, au int32
	var k, N, av, o, O, P, Q, R, aw, S, T, U, h, p, ax, ay int32
	var az, V, aA, aB, aC, e, W, X, aD, Y, Z, aa, ab, ac, q, r int32
	var f, aE, ad, s, aF, ae, aG, t, aH, aI, af, u, aJ, ag, aK, ah int32
	var aL, d, aM, g, ai, v, w, x, y, aN, aO, aj, ak, z, aP, aQ int32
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
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, uint32(aE)+264))
	s = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s != aF {
		goto b
	}
	ae = 16
	m.StepsLeft = b - 1
	aG = Fn4695(m, f+ae, s, ad+ae, s)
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
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aM == g {
		goto u
	}
v:
	if r == 0 {
		goto w
	}
	i = r
x:
	m.StepsLeft = b - 1
	A = Fn350(m, l0, d)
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
	aS = Fn351(m, A, i)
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
	Fn390(m, A, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn390(m, i, e)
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
	Fn390(m, N, k)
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
	au = Fn349(m, l0, at)
	a = m.M
	b = m.StepsLeft
	k = au
	goto G
H:
	m.StepsLeft = b - 1
	N = Fn350(m, l0, k)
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
	ay = Fn352(m, l0, c+24, l2, c+16)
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
	aC = Fn349(m, l2, aB)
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
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	af = *(*int32)(unsafe.Add(a, uint32(aI)+260))
	u = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u != aJ {
		d = f
		goto c
	}
	ag = 16
	m.StepsLeft = b - 1
	aK = Fn4695(m, f+ag, u, af+ag, u)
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
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[4]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[4]))))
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
	aP = Fn350(m, l2, e)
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
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, u, n, v, J, w, o, x, g, h, K, y, L, N, z int32
	var p, A, q, i, j, d, r, O, B, e, C, D, E, P, Q, R int32
	var S, T, U, V, f, W, X, Y, Z, aa, ab, s, k, ac, ad, ae int32
	var af, ag, ah, ai, t, l, aj, ak, al, F, G, H, am int32
	_ = X
	I = m.G0
	c = I - 96
	m.G0 = c
	u = l0 + 132
	n = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n+(v|J)<<2)))
	if w == -1 {
		goto e
	}
	o = w + n
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == l2 {
		q = o
		goto f
	}
	g = o
	h = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(K != v) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if y != L {
		goto g
	}
	m.StepsLeft = b - 1
	N = Fn10583(m, h+16, l2+16, y)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		q = g
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto e
	}
	p = z + n
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != l2 {
		g = p
		h = A
		goto h
	}
	q = p
f:
	i = q
i:
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == r {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B&32 != 0 {
		goto k
	}
	if l0 != r {
		goto l
	}
	e = B
	C = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = 7
	if uint32(e&E) < uint32(D&E) {
		goto n
	}
	if C|int32(uint32(e&4)>>2) == 0 {
		goto o
	}
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if P&4 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Q&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	R = Fn370(m, l1, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	switch R + 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return base.B2i32(i == 0)
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if t&2 != 0 {
		goto s
	}
	if t&1 != 0 {
		goto t
	}
	if t&268435456 != 0 {
		goto u
	}
	l = 8437280
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = al
	if aj&1 != 0 {
		goto v
	}
	F = 8471890
w:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if e&4 != 0 {
		goto x
	}
	G = 8581714
y:
	if e&1 != 0 {
		goto z
	}
	H = G
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8455158, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s&2 != 0 {
		goto B
	}
	if s&1 != 0 {
		goto C
	}
	if s&268435456 != 0 {
		goto D
	}
	k = 8437543
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8429342, c+32)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Z
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8619610, c - -64)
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
	i = 0
	goto i
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = O
	C = base.B2i32(l0 != j)
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D & -268435457
	goto p
q:
	m.StepsLeft = b - 1
	U = Fn366(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4968(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	m.StepsLeft = b - 1
	X = Fn4551(m, U, c+80)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn371(m, d, l1, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
B:
	k = 8420919
	goto d
C:
	k = 8569804
	goto d
D:
	k = 8505365
	goto d
s:
	l = 8420911
	goto c
t:
	l = 8569652
	goto c
u:
	l = 8503436
	goto c
v:
	F = 8762000
	goto w
x:
	G = 8540116
	goto y
z:
	H = 8606182
	goto A
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, x, i, r, P, c, Q, e, s, y, z, R, j, S, A, k int32
	var f, T, B, C, U, l, V, W, X, Y, Z, D, aa, ab, t, E int32
	var F, ac, n, o, u, v, ad, ae, G, g, H, p, I, af, ag, ah int32
	var J, ai, aj, K, ak, w, al, am, an, ao, ap, aq, ar, q, L, as int32
	var d, N, at, au, av, aw, h int32
	O = m.G0
	x = 16
	i = O - x
	m.G0 = i
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	P = base.B2i32(r == 92)
	if r == 92 {
		goto h
	}
	c = l0 + x
i:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	e = Q - P
	s = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == 0 {
		goto k
	}
	y = s - 1
	z = y + c
	R = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if R != 58 {
		s = y
		goto j
	}
	j = z
l:
	if uint32(j) <= uint32(c) {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j-1))))
	if S != 58 {
		goto c
	}
	A = c ^ -1 + j
	k = e - A - 2
	m.StepsLeft = a - 1
	f = Fn4978(m, k&-8+24)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	B = f + 16
	if k != 0 {
		goto m
	}
n:
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(k+B))) = uint8(C)
	U = *(*int32)(unsafe.Add(b, _consts[5]))
	m.StepsLeft = a - 1
	l = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, A, C)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn412(m, l, f, l1, l2)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l)+4)))
	if Y&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l)))
	D = Z - 1
	*(*int32)(unsafe.Add(b, uint32(l))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, l)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = W
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return h
c:
	t = e
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		goto p
	}
	E = t - 1
	F = E + c
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ac != 92 {
		t = E
		goto o
	}
	n = F
q:
	if n != 0 {
		goto r
	}
	if r != 92 {
		goto s
	}
	m.StepsLeft = a - 1
	aq = Fn409(m, c, e)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	q = aq
e:
	if q != 0 {
		d = q
		goto f
	}
t:
	if l2&256 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = c
	L = 0
	m.StepsLeft = a - 1
	Fn4470(m, L, 8708766, i)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = L
	goto b
h:
	c = l0 + 17
	goto i
k:
	j = 0
	goto l
a:
	m.StepsLeft = a
	return 0
m:
	base.MemoryCopy(m, B, j+1, k)
	goto n
g:
	h = 0
	goto b
f:
	if l2&256 != 0 {
		h = d
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if N&20 != 4 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = N | 16
	at = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn3251(m, d, at)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = av & -17
	aw = *(*int32)(unsafe.Add(b, _consts[6]))
	if aw == 0 {
		h = d
		goto b
	}
	goto g
p:
	n = 0
	goto q
r:
	o = n - c
	u = e - o
	v = e + 1
	if 32769 <= uint32(v) {
		goto u
	}
	G = i - (e+16)&-16
	m.G0 = G
	g = G
v:
	H = n + 1
	p = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = c + p
	if uint32(I) < uint32(c+o) {
		goto x
	}
	ah = 0
	*(*uint8)(unsafe.Add(b, uint32(g+o))) = uint8(ah)
	J = o + g
	ai = 92
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(ai)
	if u != 0 {
		goto y
	}
z:
	aj = *(*int32)(unsafe.Add(b, _consts[7]))
	m.StepsLeft = a - 1
	K = Fn4501(m, aj, g, e)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto A
	}
	w = 0
B:
	if 32769 <= uint32(v) {
		goto C
	}
D:
	if w != 0 {
		d = w
		goto f
	}
	if l2&2048 == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	am = Fn409(m, H, u-1)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = am
	goto e
u:
	m.StepsLeft = a - 1
	ad = Fn4978(m, v)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = ad
	goto v
x:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(b, uint32(g+p))) = uint8(ag)
	p = p + 1
	goto w
y:
	base.MemoryCopy(m, J+1, H, u)
	goto z
A:
	ak = *(*int32)(unsafe.Add(b, uint32(K)))
	w = ak
	goto B
C:
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto D
s:
	m.StepsLeft = a - 1
	ao = Fn411(m, l0)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = ao
	goto e
}
func Fn645(m *base.Module, l0 int32) int32 {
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
	y = Fn550(m, l0, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn70(m, 12715500, l0)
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
	Fn4466(m, 64, 8592950, 0)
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
	Y = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Z = Fn537(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8528917, c)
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
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = l0
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == -1 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if C == 1 {
		goto i
	}
	o = i
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = G
	r = o
k:
	*(*int32)(unsafe.Add(a, _consts[12])) = e
	*(*int32)(unsafe.Add(a, _consts[9])) = e
	*(*int32)(unsafe.Add(a, _consts[13])) = e + r
	if e == 0 {
		goto l
	}
m:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if L != 0 {
		goto n
	}
	s = 8
o:
	*(*int32)(unsafe.Add(a, _consts[15])) = s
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
	*(*int32)(unsafe.Add(a, _consts[16])) = d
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
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	if f != 0 {
		goto t
	}
u:
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(v)
	*(*int32)(unsafe.Add(a, _consts[20])) = 1
	w = v
	goto f
v:
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	I = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	J = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12622648, 12622652, H, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	e = p
	r = q
	goto k
i:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = l
	*(*int32)(unsafe.Add(a, _consts[22])) = i
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[21])) = D
	m.StepsLeft = b - 1
	Fn640(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[25]))
	if n != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = F
	goto j
l:
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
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
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	goto u
}
func Fn649(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, i, c, e, j, w, x, f, y, z, d, A, B, o, p, C int32
	var D, k, q, l, E, g, F, G, H, I, r, J, K, L, N, O int32
	var P, n, s, Q, t, R, S, T, h, U, V, u, W, X, Y, Z int32
	var aa int32
	v = m.G0
	i = v - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = e + 32
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn4983(m, c, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z & -513
	k = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	q = 16
	l = 0
	base.MemoryFill(m, k+e+q, l, int32(33))
	*(*int32)(unsafe.Add(a, _consts[9])) = l
	*(*int32)(unsafe.Add(a, _consts[10])) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E + q
	F = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if F == l {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = e
	*(*int32)(unsafe.Add(a, _consts[21])) = g
	m.StepsLeft = b - 1
	G = Fn541(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn640(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	if r != 0 {
		goto f
	}
	n = g
	s = e
g:
	*(*int32)(unsafe.Add(a, _consts[12])) = n
	*(*int32)(unsafe.Add(a, _consts[13])) = n + s
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	if Q != 0 {
		goto h
	}
	t = n
i:
	*(*int32)(unsafe.Add(a, _consts[9])) = t
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if R&64 == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[16])) = l1
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(T)
	*(*int32)(unsafe.Add(a, _consts[20])) = 1
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	if h != 0 {
		goto l
	}
m:
	m.G0 = i + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	d = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = B + 1
	if o != 0 {
		goto n
	}
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		k = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D - 1
	k = d
	goto c
a:
	m.StepsLeft = b
	return
n:
	p = 16
	base.MemoryCopy(m, d+p, c+p, o)
	goto o
p:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Y = Fn537(m, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8528917, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[12])) = g
	*(*int32)(unsafe.Add(a, _consts[13])) = g + e
	t = g
	goto i
f:
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	L = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12622648, 12622652, J, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, _consts[24]))
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	n = P
	s = O
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
	goto k
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if U&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	goto m
}
func Fn968(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var aU, S, f, x, aV, T, U, aW, V, y, aX, aY, aZ, a0, a1, W int64
	var g, z, a2, X, Y, a3, Z, A, a4, a5, a6, a7, a8, aa, h, B int64
	var a9, ab, ac, ba, ad, C, bb, bc, bd, be, bf, ae, i, D, bg, af int64
	var ag, bh, ah, E, bi, bj, bk, bl, ai, q, F, bm, aj, ak, bn, al int64
	var G, bo, bp, bq, br, am, bs, bt, an, H, ao, ap, j, bu, bv, aq int64
	var bw, I, ar, bx, by, as, at, au, av, aw, ax, bz, ay, az, bA, bB int64
	var r, aA, aB, aC, aD, s, J, bC, aE, aF, bD, aG, K, bE, bF, bG int64
	var bH, k, bI, bJ, bK, t, l, L, N, bL, aH, bM, bN, aI, n, O int64
	var aJ, aK, aL, u, P, bO, aM, aN, bP, aO, Q, bQ, bR, bS, bT int64
	var o, v, p, d, e, w, b, aP, R, aQ, bU, aR, aS, aT int32
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aU != -9999999 {
		goto f
	}
g:
	a1 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a1 == -9999999 {
		goto a
	}
	W = 0
	g = 60
	p = l0 + 40
	d = l0 + 32
	z = *(*int64)(unsafe.Add(a, uint32(p)))
	if z < W {
		goto h
	}
	A = z
i:
	if g <= A {
		goto j
	}
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if a8 == -9999999 {
		goto a
	}
	aa = 0
	h = 60
	e = l0 + 24
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	if B < aa {
		goto l
	}
	C = B
m:
	if h <= C {
		goto n
	}
o:
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if bf == -9999999 {
		goto a
	}
	ae = 0
	i = 24
	w = l0 + 16
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	if D < ae {
		goto p
	}
	E = D
q:
	if i <= E {
		goto r
	}
a:
	ai = 1
	q = 12
	b = l0 + 8
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	if F < ai {
		goto s
	}
	G = F
t:
	if 13 <= G {
		goto u
	}
v:
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	if am != 1970 {
		goto c
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	if bs != 1 {
		goto c
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	an = bt - 1
	H = an + 719468
	if H < 0 {
		goto w
	}
	ao = H
x:
	ap = base.I64_div_s(ao, int64(146097))
	j = ap*-146097 + H
	bu = base.I64_div_u_s(j, int64(36524))
	bv = base.I64_div_u_s(j, int64(146096))
	aq = 1460
	bw = base.I64_div_u_s(j, aq)
	I = bu + j - (bv + bw)
	ar = base.I64_div_u_s(I, int64(365))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar + ap*400
	bx = base.I64_div_u_s(I, aq)
	by = base.I64_div_u_s(I, int64(36500))
	as = j - bx + by + ar*-365
	at = 5
	au = 2
	av = as*at + au
	aw = 153
	ax = base.I64_div_u_s(av, aw)
	bz = base.I64_div_u_s(ax*aw+au, at)
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = as - bz + 1
	if uint64(av) < 1530 {
		goto y
	}
	ay = -9
z:
	az = ay + ax
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	bA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA + base.I64_extend_i32_u(base.B2i32(az < 3))
	m.StepsLeft = c
	return
f:
	S = 0
	f = 1000000
	o = l0 + 48
	v = l0 + 40
	x = *(*int64)(unsafe.Add(a, uint32(o)))
	if x < S {
		goto A
	}
	y = x
B:
	if f <= y {
		goto C
	}
D:
	goto g
A:
	aV = *(*int64)(unsafe.Add(a, uint32(v)))
	T = -1
	U = base.I64_div_s(S+(x^T), f)
	*(*int64)(unsafe.Add(a, uint32(v))) = aV + (U ^ T)
	aW = *(*int64)(unsafe.Add(a, uint32(o)))
	V = aW + (U+1)*f
	*(*int64)(unsafe.Add(a, uint32(o))) = V
	y = V
	goto B
C:
	aX = *(*int64)(unsafe.Add(a, uint32(v)))
	aY = base.I64_div_u_s(y, f)
	*(*int64)(unsafe.Add(a, uint32(v))) = aX + aY
	aZ = *(*int64)(unsafe.Add(a, uint32(o)))
	a0 = base.I64_rem_s(aZ, f)
	*(*int64)(unsafe.Add(a, uint32(o))) = a0
	goto D
h:
	a2 = *(*int64)(unsafe.Add(a, uint32(d)))
	X = -1
	Y = base.I64_div_s(W+(z^X), g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a2 + (Y ^ X)
	a3 = *(*int64)(unsafe.Add(a, uint32(p)))
	Z = a3 + (Y+1)*g
	*(*int64)(unsafe.Add(a, uint32(p))) = Z
	A = Z
	goto i
j:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	a5 = base.I64_div_u_s(A, g)
	*(*int64)(unsafe.Add(a, uint32(d))) = a4 + a5
	a6 = *(*int64)(unsafe.Add(a, uint32(p)))
	a7 = base.I64_rem_s(a6, g)
	*(*int64)(unsafe.Add(a, uint32(p))) = a7
	goto k
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(e)))
	ab = -1
	ac = base.I64_div_s(aa+(B^ab), h)
	*(*int64)(unsafe.Add(a, uint32(e))) = a9 + (ac ^ ab)
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = ba + (ac+1)*h
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	C = ad
	goto m
n:
	bb = *(*int64)(unsafe.Add(a, uint32(e)))
	bc = base.I64_div_u_s(C, h)
	*(*int64)(unsafe.Add(a, uint32(e))) = bb + bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)))
	be = base.I64_rem_s(bd, h)
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	goto o
p:
	bg = *(*int64)(unsafe.Add(a, uint32(w)))
	af = -1
	ag = base.I64_div_s(ae+(D^af), i)
	*(*int64)(unsafe.Add(a, uint32(w))) = bg + (ag ^ af)
	bh = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = bh + (ag+1)*i
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	E = ah
	goto q
r:
	bi = *(*int64)(unsafe.Add(a, uint32(w)))
	bj = base.I64_div_u_s(E, i)
	*(*int64)(unsafe.Add(a, uint32(w))) = bi + bj
	bk = *(*int64)(unsafe.Add(a, uint32(e)))
	bl = base.I64_rem_s(bk, i)
	*(*int64)(unsafe.Add(a, uint32(e))) = bl
	goto a
s:
	bm = *(*int64)(unsafe.Add(a, uint32(l0)))
	aj = -1
	ak = base.I64_div_s(ai+(F^aj), q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm + (ak ^ aj)
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	al = bn + (ak+1)*q
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	G = al
	goto t
u:
	bo = *(*int64)(unsafe.Add(a, uint32(l0)))
	bp = base.I64_div_u_s(G, q)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo + bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)))
	br = base.I64_rem_s(bq, q)
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	goto v
c:
	bB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	r = bB
	aA = am
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint64(r-146097) <= 18446744073709259422 {
		goto F
	}
G:
	aD = 1
	s = 12
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	if J < aD {
		goto H
	}
	K = J
I:
	if 13 <= K {
		goto J
	}
K:
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(k&3 == 0) == 0 {
		R = 9192960
		goto d
	}
	bI = base.I64_rem_s(k, int64(100))
	if base.B2i32(bI == 0) == 0 {
		R = 9192896
		goto d
	}
	bJ = base.I64_rem_s(k, int64(400))
	if bJ == 0 {
		goto L
	}
	aP = 9192960
M:
	R = aP
d:
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	t = bK
	aQ = 1
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 0 < t {
		goto e
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	if l <= 0 {
		goto e
	}
	L = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l - L
	bU = base.B2i32(l == L)
	if l == L {
		goto O
	}
	aR = base.I32_wrap_i64(l) - 1
P:
	N = k - base.I64_extend_i32_u(bU)
	if N&3 == 0 {
		goto Q
	}
R:
	aS = 9192960
S:
	bN = int64(*(*int32)(unsafe.Add(a, uint32(aR<<2+aS))))
	aI = t + bN
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aI
	t = aI
	aQ = 0
	goto N
w:
	ao = an + 573372
	goto x
y:
	ay = 3
	goto z
T:
	aL = 1
	u = 12
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	if P < aL {
		goto U
	}
	Q = P
V:
	if 13 <= Q {
		goto W
	}
X:
	m.StepsLeft = c
	return
F:
	aB = 146097
	aC = base.I64_div_s(r, aB)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r - aC*aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA + aC*400
	goto G
H:
	bC = *(*int64)(unsafe.Add(a, uint32(l0)))
	aE = -1
	aF = base.I64_div_s(aD+(J^aE), s)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC + (aF ^ aE)
	bD = *(*int64)(unsafe.Add(a, uint32(b)))
	aG = bD + (aF+1)*s
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	K = aG
	goto I
J:
	bE = *(*int64)(unsafe.Add(a, uint32(l0)))
	bF = base.I64_div_u_s(K, s)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bE + bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	bH = base.I64_rem_s(bG, s)
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	goto K
L:
	aP = 9192896
	goto M
Y:
	n = t
	aT = aQ
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n <= 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	if 12 < O {
		goto b
	}
	aJ = int64(*(*int32)(unsafe.Add(a, uint32(R+base.I32_wrap_i64(O)<<2))))
	if n <= aJ {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O + 1
	aK = n - aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aK
	n = aK
	aT = 0
	goto Z
e:
	goto Y
O:
	aR = 12
	goto P
Q:
	bL = base.I64_rem_s(N, int64(400))
	aH = 0
	bM = base.I64_rem_s(N, int64(100))
	if base.B2i32(bL == aH)|base.B2i32(bM != aH) != 0 {
		aS = 9192896
		goto S
	}
	goto R
aa:
	if aT == 0 {
		r = n
		aA = k
		goto E
	}
	goto T
b:
	goto aa
U:
	bO = *(*int64)(unsafe.Add(a, uint32(l0)))
	aM = -1
	aN = base.I64_div_s(aL+(P^aM), u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO + (aN ^ aM)
	bP = *(*int64)(unsafe.Add(a, uint32(b)))
	aO = bP + (aN+1)*u
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Q = aO
	goto V
W:
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	bR = base.I64_div_u_s(Q, u)
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ + bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)))
	bT = base.I64_rem_s(bS, u)
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	goto X
}
func Fn1013(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, h, q, H, r, I, j, J, K, s, t, L, u, v, w int32
	var x, N, k, O, l, P, Q, y, e, i, R, c, S, T, z, U int32
	var V, d, W, X, Y, n, f, Z, A, g, B, aa, C, ab, D, ac int32
	var ad, ae, E, af, o, ag, ah, ai int32
	var aj, ak, al, am, an, ao, F, ap, aq int64
	_ = ah
	p = 0
	G = m.G0
	h = G - 16
	m.G0 = h
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != q {
		goto i
	}
	j = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto j
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn689(m, j, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t != 0 {
		k = t
		goto d
	}
	u = j
	v = 9
	w = s
	x = 4
k:
	m.StepsLeft = b - 1
	Fn672(m, v, w, 0, x, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return
d:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = k + 16
	m.StepsLeft = b - 1
	P = Fn10596(m, l)
	a = m.M
	b = m.StepsLeft
	if O != P {
		goto l
	}
	y = 12
	e = h + y
	i = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	m.StepsLeft = b - 1
	S = Fn10596(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn988(m, l, S, c+28, c+24, c+20, c+16, c+y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if U <= 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	g = i
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C != 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D != 0 {
		goto s
	}
t:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn982(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = c + 32
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	o = Fn1006(m, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aq
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn1007(m, o)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
i:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		u = p
		v = q
		w = p
		x = 0
		goto k
	}
a:
	m.StepsLeft = b
	return
j:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	k = K
	goto d
l:
	m.StepsLeft = b - 1
	Fn1002(m, 17)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
v:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if W != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Y == -1 {
		goto x
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
c:
	g = 0
	goto e
m:
	V = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if V <= 0 {
		goto v
	}
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
	goto c
x:
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 < aj {
		goto g
	}
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if 0 < ak {
		goto g
	}
	al = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if al <= 0 {
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16
	goto c
y:
	n = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	m.StepsLeft = b - 1
	f = Fn10607(m, n)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	A = 0
	if base.B2i32(Z&3 == A)|base.B2i32(n == A) != 0 {
		goto h
	}
	base.MemoryFill(m, f, int32(0), n)
h:
	am = *(*int64)(unsafe.Add(a, uint32(d)+40))
	an = *(*int64)(unsafe.Add(a, uint32(d)+32))
	ao = *(*int64)(unsafe.Add(a, uint32(d)+24))
	F = am + (an*60 + ao*3600)
	if !(uint64(F) <= 9223372035) {
		*(*int32)(unsafe.Add(a, uint32(e))) = 10
		m.StepsLeft = b - 1
		Fn10608(m, f)
		a = m.M
		b = m.StepsLeft
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	g = f
	goto e
o:
	m.StepsLeft = b - 1
	Fn973(m, B)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn973(m, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn977(m, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn1002(m, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1027(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, K, g, L, N, k, l, O, n, h, P, Q, o, p, R int32
	var q, i, r, s, t, S, T, d, u, e, U, V, W, X, v, c int32
	var Y, Z, w, aa, x, ab, ac, y, ad, ae, z, af, ag, ah, A, ai int32
	var B, C, D, E, F, G, H, I, J, aj int32
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto k
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto l
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn689(m, g, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		B = g
		C = k
		goto d
	}
	n = l
m:
	h = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto n
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn689(m, h, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if p == 0 {
		B = h
		C = o
		goto d
	}
	q = p
o:
	if j == 2 {
		d = f
		goto b
	}
	i = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r != 6 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	d = T
b:
	u = 16
	m.StepsLeft = b - 1
	e = Fn1025(m, n+u, q+u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	switch V - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8464822, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn672(m, J, I, 0, H, G)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		G = f
		H = f
		I = f
		J = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	G = D
	H = F
	I = E
	J = 9
	goto f
d:
	D = B
	E = C
	F = 4
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	n = N
	goto m
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	q = Q
	goto o
p:
	if r == 1 {
		d = f
		goto b
	}
	s = 3
	m.StepsLeft = b - 1
	t = Fn689(m, i, s)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	D = i
	E = s
	F = 5
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
t:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if af == 15649 {
		goto h
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag == 15932 {
		goto h
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ah != 25966 {
		goto e
	}
h:
	if e != 0 {
		goto u
	}
	A = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	m.StepsLeft = b
	return
c:
	if e != 0 {
		goto w
	}
	z = 3
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
y:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ab != 15678 {
		goto z
	}
A:
	if e == -1 {
		goto B
	}
	y = 3
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b
	return
i:
	if e == 1 {
		goto D
	}
	x = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b
	return
F:
	c = d + 16
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Y != 15676 {
		goto G
	}
H:
	if e == 1 {
		goto I
	}
	w = 3
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
j:
	if e == -1 {
		goto K
	}
	v = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	m.StepsLeft = b
	return
s:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if X != 29804 {
		goto F
	}
	goto j
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch W - 60 {
	case 0:
		goto j
	case 1:
		goto c
	case 2:
		goto i
	default:
		goto e
	}
K:
	v = 3
	goto L
M:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aa != 29799 {
		goto y
	}
	goto i
G:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if Z != 25964 {
		goto M
	}
	goto H
I:
	w = 2
	goto J
D:
	x = 3
	goto E
N:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ad == 15677 {
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae != 29029 {
		goto t
	}
	goto c
z:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ac != 25959 {
		goto N
	}
	goto A
B:
	y = 2
	goto C
w:
	z = 2
	goto x
u:
	A = 3
	goto v
}
func Fn1080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, k, e, C, D, E, F, l, G, H, I, J, K, n, L int32
	var N, O, P, Q, o, R, S, T, U, V, p, W, X, Y, Z, aa int32
	var q, ab, ac, ad, ae, af, r, ag, ah, ai, aj, ak, f, al, g, h int32
	var s, t, u, i, v, w, am, an, ao, ap, x, aq, ar, as int32
	var at, au, y, c, z, j, A float64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if B == 0 {
		goto c
	}
	d = l0 - 16
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 6 {
		goto e
	}
	g = l1 + 16
	h = 8409665
	s = 6
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t == u {
		goto g
	}
	w = t - u
h:
	if w != 0 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am == 4 {
		goto i
	}
	m.StepsLeft = b - 1
	ao = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = ao
j:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = x
b:
	m.StepsLeft = b
	return l2
c:
	m.StepsLeft = b - 1
	ar = Fn4408(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b
	return ar
e:
	if k != 1 {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch e - 100 {
	case 0:
		goto k
	case 1, 3, 6, 7, 8:
		goto c
	case 2:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 9:
		goto o
	default:
	}
	if e == 115 {
		goto p
	}
	if e != 121 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if C == 4 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = E
r:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_s(l)
	goto b
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ah == 5 {
		goto s
	}
	m.StepsLeft = b - 1
	au = Fn4670(m, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = au
t:
	c = base.F64_mul(y, float64(1e+06))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto u
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto v
	}
	f = base.I32_trunc_sat_f64_s(c)
d:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(al)+48)) = base.I64_extend_i32_s(f)
	goto b
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ac == 4 {
		goto w
	}
	m.StepsLeft = b - 1
	ae = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = ae
x:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = base.I64_extend_i32_s(r)
	goto b
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X == 4 {
		goto y
	}
	m.StepsLeft = b - 1
	Z = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Z
z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = base.I64_extend_i32_s(q)
	goto b
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S == 4 {
		goto A
	}
	m.StepsLeft = b - 1
	U = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = U
B:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = base.I64_extend_i32_s(p)
	goto b
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if N == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	P = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = P
D:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_s(o)
	goto b
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H == 4 {
		goto E
	}
	m.StepsLeft = b - 1
	J = Fn4660(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = J
F:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_s(n)
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = D
	goto r
a:
	m.StepsLeft = b
	return 0
E:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = I
	goto F
C:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = O
	goto D
A:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = T
	goto B
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = Y
	goto z
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = ad
	goto x
s:
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = at
	goto t
u:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
	goto d
v:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), z)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto G
	}
	A = j
H:
	f = base.I32_trunc_sat_f64_u(A)
	goto d
G:
	A = base.F64_add(base.F64_ceil(j), z)
	goto H
g:
	i = 1
	v = s - i
	if v != 0 {
		g = g + i
		h = h + i
		s = v
		goto f
	}
	w = 0
	goto h
i:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = an
	goto j
}
func Fn1569(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, j, G, q, H, I, J, u, K, v, L, N, k, d, r int32
	var e, s, l, w, n, x, y, z, g, h, t, A, o, B, O, P int32
	var Q, p, f, R, S, i, T, C, D, E, U int32
	F = m.G0
	c = F - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if G == 6 {
		k = l1
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if q&65280 != 0 {
		goto j
	}
	u = q
k:
	if u&255 == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn702(m, c, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v != 0 {
		k = c
		d = v
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	E = c
m:
	m.StepsLeft = b - 1
	Fn4647(m, E)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	r = d + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = r
	l = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == e {
		goto p
	}
	w = l + r
	n = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 32 < uint32(n) {
		goto q
	}
	if n&59 == 9 {
		goto f
	}
	x = n - 10
	if int32(1)<<(uint(x)%32)&4194311 != 0 {
		goto r
	}
	y = 0
s:
	if y != 0 {
		goto f
	}
	if n != 0 {
		g = w
		goto c
	}
f:
	z = 1
	s = s + z
	l = l + z
	goto o
j:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	u = J
	goto k
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	k = c
	d = K
	goto b
a:
	m.StepsLeft = b
	return
t:
	h = d - g
	t = d
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = t + e
	if g != A+16 {
		goto v
	}
	if e == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[26]))
	i = O
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if T&64 != 0 {
		goto w
	}
	C = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	if k != c {
		goto n
	}
	E = k
	goto m
c:
	goto t
p:
	g = r + e
	goto c
q:
	g = s
	goto c
r:
	y = base.B2i32(uint32(x) <= 22)
	goto s
e:
	D = 1
	h = h - D
	t = t - D
	goto u
y:
	p = h + e + 16
	m.StepsLeft = b - 1
	f = Fn4978(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if p != 0 {
		goto z
	}
A:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e+h+32))) = uint8(S)
	i = f
	goto d
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		i = d
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	i = d
	goto d
h:
	if h != -16 {
		goto y
	}
	goto g
i:
	if o == 0 {
		goto e
	}
	goto h
v:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(A+15))))
	if 32 < uint32(o) {
		goto h
	}
	if o&59 == 9 {
		goto e
	}
	B = o - 10
	if 22 < uint32(B) {
		goto i
	}
	if int32(1)<<(uint(B)%32)&4194311 != 0 {
		goto e
	}
	goto i
z:
	base.MemoryCopy(m, f+16, g, p)
	goto A
w:
	C = 6
	goto x
}
func Fn1589(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, e, p, K, q, L, r, j, N, O, s, t, P, u, v, w int32
	var x, Q, d, R, S, k, y, g, T, l, U, f, V, W, c, X int32
	var z, Y, Z, n, A, B, h, C, D, E, aa, ab, ac, ad, F, G int32
	var H, i, ae, I, af, o, ag, ah int32
	J = m.G0
	e = J - 32
	m.G0 = e
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != p {
		goto h
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn689(m, j, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto c
	}
	u = s
	v = j
	w = 9
	x = 4
j:
	m.StepsLeft = b - 1
	Fn672(m, w, u, 0, x, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R == 0 {
		goto k
	}
	k = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = base.B2i32(uint32(k+y) <= uint32(g))
	if uint32(k+y) <= uint32(g) {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(uint32((l-123)&255) < 181)|base.B2i32(uint32(l-58) < 7) != 0 {
		goto d
	}
	if 5 < uint32(l-91) {
		g = g + 1
		goto l
	}
d:
	if T == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if V != 48 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	m.StepsLeft = b - 1
	Fn679(m, 1, 8560318, e+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 0
		u = r
		v = 0
		w = p
		x = r
		goto j
	}
a:
	m.StepsLeft = b
	return
i:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	d = O
	goto c
k:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8438994, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	z = c + 16
	if f != 0 {
		goto n
	}
o:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = Z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = c + n
	B = A + 15
	h = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if h == 48 {
		goto q
	}
	if base.B2i32(h != 97)&base.B2i32(h != 65) != 0 {
		goto r
	}
	C = h + 25
s:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	D = n - 1
	if D != 0 {
		n = D
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E != 1 {
		G = E
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn679(m, 1, 8560318, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
n:
	base.MemoryCopy(m, z, d+16, f)
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
f:
	H = G - 1
	m.StepsLeft = b - 1
	i = Fn4978(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	I = i + 16
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = af - 1
	if o != 0 {
		goto t
	}
u:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(I+o))) = uint8(ag)
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
r:
	ac = h - 1
	*(*uint8)(unsafe.Add(a, uint32(A+15))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ad != 48 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) <= 1 {
		goto g
	}
	G = F
	goto f
q:
	C = 57
	goto s
t:
	base.MemoryCopy(m, I, c+17, o)
	goto u
}
func Fn1608(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aa, bz, n, aC, bA, ab, bB, bC, aD, aE, bD, C, ac, bE, bF, aF int32
	var aG, bG, D, ad, bH, aH, aI, bI, bJ, bK, E, aJ, bL, aK, aL, v int32
	var w, bM, aM, x, ae, c, d, o, f, F, bN, aN, G, af, H, bO int32
	var aO, I, ag, J, bP, ah, K, ai, L, bQ, aP, aQ, h, i, y, aR int32
	var bR, N, aj, bS, aS, aT, aU, aV, ak, aW, al, p, q, O, aX, bT int32
	var aY, aZ, a0, a1, am, a2, a3, a4, a5, bU, e, r, g, P, bV, a6 int32
	var Q, an, R, bW, a7, S, ao, T, bX, ap, U, aq, V, bY, a8, a9 int32
	var j, k, z, ba, bZ, W, ar, b0, bb, bc, bd, be, as, bf, at, s int32
	var t, X, bg, b1, bh, bi, u, b2, au, av, aw, bj, bk, bl, ax, bm int32
	var ay, b3, A, Y, Z, az, b4, bn, bo, l, B, b5, b6, b7, b8, bp int32
	var aA, aB, bq, br, bs, bt, bu, bv, bw, bx, by, b9 int32
	aa = 0
	bz = m.G0
	n = bz - 16
	m.G0 = n
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = aa
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aC&-2 != 2 {
		goto r
	}
	ab = l0 + 48
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bB == 6 {
		goto s
	}
	aD = 1
	m.StepsLeft = a - 1
	aE = Fn689(m, ab, aD)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aE == 0 {
		bq = ab
		br = aD
		goto j
	}
	C = aE
t:
	ac = l0 - -64
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bE == 6 {
		goto u
	}
	aF = 2
	m.StepsLeft = a - 1
	aG = Fn689(m, ac, aF)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aG == 0 {
		bq = ac
		br = aF
		goto j
	}
	D = aG
v:
	if aC == 2 {
		goto w
	}
	ad = l0 + 80
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bH == 4 {
		goto x
	}
	aI = 3
	m.StepsLeft = a - 1
	bI = Fn696(m, ad, n+12, aI)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		bs = ad
		bt = aI
		bu = 0
		goto k
	}
	bK = *(*int32)(unsafe.Add(b, uint32(n)+12))
	E = bK
y:
	if E < 0 {
		goto z
	}
	aJ = E
A:
	bL = *(*int32)(unsafe.Add(b, uint32(C)+12))
	v = aJ
	w = bL
B:
	if uint32(v) <= uint32(w) {
		goto C
	}
D:
	m.StepsLeft = a - 1
	Fn679(m, 3, 8691262, 0)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	m.G0 = n + 16
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Fn672(m, by, bx, 0, bv, bw)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto g
r:
	m.StepsLeft = a - 1
	Fn671(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA == 0 {
		bv = 0
		bw = aa
		bx = aa
		by = 1
		goto l
	}
a:
	m.StepsLeft = a
	return
k:
	bv = bu
	bw = bs
	bx = bt
	by = 9
	goto l
j:
	bs = bq
	bt = br
	bu = 4
	goto k
s:
	bC = *(*int32)(unsafe.Add(b, uint32(ab)))
	C = bC
	goto t
u:
	bF = *(*int32)(unsafe.Add(b, uint32(ac)))
	D = bF
	goto v
C:
	aM = 16
	x = D + aM
	ae = C + aM
	c = ae + v
	d = *(*int32)(unsafe.Add(b, uint32(D)+12))
	switch d {
	case 0:
		aB = c
		goto h
	case 1:
		goto E
	default:
	}
	a1 = w - v
	if uint32(a1) < uint32(d) {
		goto d
	}
	am = w + ae
	if base.B2i32(8 < uint32(d))&base.B2i32(1024 <= uint32(a1)) == 0 {
		goto F
	}
	b3 = m.G0
	A = b3 - 1024
	m.G0 = A
	if uint32(am-c) <= uint32(d-1) {
		goto i
	}
	Y = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == 1024 {
		goto H
	}
	*(*int32)(unsafe.Add(b, uint32(Y+A))) = d + 1
	Y = Y + 4
	goto G
z:
	aK = *(*int32)(unsafe.Add(b, uint32(C)+12))
	aL = aK + E
	if aL < 0 {
		goto D
	}
	v = aL
	w = aK
	goto B
w:
	aJ = 0
	goto A
x:
	aH = *(*int32)(unsafe.Add(b, uint32(ad)))
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = aH
	E = aH
	goto y
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = aB - ae
	goto g
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto g
m:
	if aA != 0 {
		aB = aA
		goto h
	}
	goto d
E:
	o = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	f = w - v
	F = 0
	if base.B2i32(c&3 == F)|base.B2i32(f == F) == F {
		goto I
	}
	h = c
	i = f
	y = base.B2i32(f != F)
e:
	if y == 0 {
		goto n
	}
	aR = o & 255
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(aR == bR)|base.B2i32(uint32(i) < 4) == 0 {
		goto J
	}
	aW = h
	al = i
K:
	if al == 0 {
		goto n
	}
	p = aW
	q = al
b:
	O = p
	aX = q
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if o&255 == bT {
		goto M
	}
	aY = 1
	aZ = aX - aY
	if aZ != 0 {
		O = O + aY
		aX = aZ
		goto L
	}
n:
	a0 = 0
N:
	aA = a0
	goto m
I:
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bN == o&255 {
		goto O
	}
	aN = 1
	G = f - aN
	af = 0
	H = c + aN
	if base.B2i32(H&3 == af)|base.B2i32(G == af) != 0 {
		h = H
		i = G
		y = base.B2i32(G != af)
		goto e
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bO == o&255 {
		p = H
		q = G
		goto b
	}
	aO = 2
	I = f - aO
	ag = 0
	J = c + aO
	if base.B2i32(J&3 == ag)|base.B2i32(I == ag) != 0 {
		h = J
		i = I
		y = base.B2i32(I != ag)
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bP == o&255 {
		p = J
		q = I
		goto b
	}
	ah = 3
	K = f - ah
	ai = 0
	L = c + ah
	if base.B2i32(L&ah == ai)|base.B2i32(K == ai) != 0 {
		h = L
		i = K
		y = base.B2i32(K != ai)
		goto e
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bQ == o&255 {
		p = L
		q = K
		goto b
	}
	aP = 4
	aQ = f - aP
	h = c + aP
	i = aQ
	y = base.B2i32(aQ != 0)
	goto e
O:
	p = c
	q = f
	goto b
J:
	N = h
	aj = i
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bS = *(*int32)(unsafe.Add(b, uint32(N)))
	aS = bS ^ aR*16843009
	aT = -2139062144
	if (16843008-aS|aS)&aT != aT {
		p = N
		q = aj
		goto b
	}
	aU = 4
	aV = N + aU
	ak = aj - aU
	if 3 < uint32(ak) {
		N = aV
		aj = ak
		goto P
	}
	aW = aV
	al = ak
	goto K
M:
	a0 = O
	goto N
F:
	a2 = d - 2
	a3 = am - d
	a4 = 1
	a5 = d - a4
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(x+a5))))
	e = c
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a3) < uint32(e) {
		goto d
	}
	r = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	g = a3 + a4 - e
	P = 0
	if base.B2i32(e&3 == P)|base.B2i32(g == P) == P {
		goto R
	}
	j = e
	k = g
	z = base.B2i32(g != P)
f:
	if z == 0 {
		goto o
	}
	ba = r & 255
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(ba == bZ)|base.B2i32(uint32(k) < 4) == 0 {
		goto S
	}
	bf = j
	at = k
T:
	if at == 0 {
		goto o
	}
	s = bf
	t = at
c:
	X = s
	bg = t
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if r&255 == b1 {
		goto V
	}
	bh = 1
	bi = bg - bh
	if bi != 0 {
		X = X + bh
		bg = bi
		goto U
	}
o:
	u = 0
W:
	if u == 0 {
		goto d
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(u+a5))))
	if b2 == bU {
		goto X
	}
Y:
	e = u + 1
	goto Q
R:
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bV == r&255 {
		goto Z
	}
	a6 = 1
	Q = g - a6
	an = 0
	R = e + a6
	if base.B2i32(R&3 == an)|base.B2i32(Q == an) != 0 {
		j = R
		k = Q
		z = base.B2i32(Q != an)
		goto f
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bW == r&255 {
		s = R
		t = Q
		goto c
	}
	a7 = 2
	S = g - a7
	ao = 0
	T = e + a7
	if base.B2i32(T&3 == ao)|base.B2i32(S == ao) != 0 {
		j = T
		k = S
		z = base.B2i32(S != ao)
		goto f
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bX == r&255 {
		s = T
		t = S
		goto c
	}
	ap = 3
	U = g - ap
	aq = 0
	V = e + ap
	if base.B2i32(V&ap == aq)|base.B2i32(U == aq) != 0 {
		j = V
		k = U
		z = base.B2i32(U != aq)
		goto f
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bY == r&255 {
		s = V
		t = U
		goto c
	}
	a8 = 4
	a9 = g - a8
	j = e + a8
	k = a9
	z = base.B2i32(a9 != 0)
	goto f
Z:
	s = e
	t = g
	goto c
S:
	W = j
	ar = k
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(W)))
	bb = b0 ^ ba*16843009
	bc = -2139062144
	if (16843008-bb|bb)&bc != bc {
		s = W
		t = ar
		goto c
	}
	bd = 4
	be = W + bd
	as = ar - bd
	if 3 < uint32(as) {
		W = be
		ar = as
		goto aa
	}
	bf = be
	at = as
	goto T
V:
	u = X
	goto W
X:
	au = 0
	if a2 == au {
		ay = au
		goto p
	}
	av = D + 17
	aw = u + 1
	bj = a2
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if bk == bl {
		goto ac
	}
	ay = bk - bl
p:
	if ay == 0 {
		aB = u
		goto h
	}
	goto Y
ac:
	ax = 1
	bm = bj - ax
	if bm != 0 {
		av = av + ax
		aw = aw + ax
		bj = bm
		goto ab
	}
	ay = au
	goto p
ad:
	aA = bp
	goto m
q:
	m.G0 = A + 1024
	goto ad
i:
	bp = 0
	goto q
H:
	Z = d
	az = x
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Z != 0 {
		goto af
	}
	bo = am - d
	l = c
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bo) < uint32(l) {
		goto i
	}
	B = 0
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == B {
		bp = l
		goto q
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(x+B))))
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(l+B))))
	if b5 == b6 {
		B = B + 1
		goto ah
	}
	if l == bo {
		goto i
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(l+d))))
	b8 = *(*int32)(unsafe.Add(b, uint32(A+b7<<2)))
	l = l + b8
	goto ag
af:
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	*(*int32)(unsafe.Add(b, uint32(A+b4<<2))) = Z
	bn = 1
	Z = Z - bn
	az = az + bn
	goto ae
}
func Fn1609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bj, c, C, bk, ad, bl, bm, bn, aC, bo, D, aD, bp, bq, E, h int32
	var F, br, ae, bs, bt, bu, aE, bv, aF, bw, bx, G, w, aG, x, e int32
	var g, d, p, H, by, I, af, J, bz, K, ag, L, bA, aH, N, ah int32
	var O, bB, aI, j, k, y, aJ, bC, P, ai, bD, aK, aL, aM, aN, aj int32
	var aO, ak, q, r, Q, aP, bE, aQ, aR, aS, al, aT, aU, aV, aW, bF int32
	var f, s, i, R, bG, aX, S, am, T, bH, aY, U, an, V, bI, ao int32
	var W, ap, X, bJ, aZ, a0, l, n, z, a1, bK, Y, aq, bL, a2, a3 int32
	var a4, a5, ar, a6, as, t, u, Z, a7, bM, a8, a9, v, bN, at, au int32
	var av, ba, bb, bc, aw, bd, ax, bO, A, aa, ab, ay, bP, be, bf, o int32
	var B, bQ, bR, bS, bT, bg, az, aA, ac, bh, bi, bU, aB, bV int32
	bj = m.G0
	c = bj - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bk == 6 {
		E = l1
		h = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl
	if ad&65280 != 0 {
		goto r
	}
	aC = ad
s:
	if aC&255 == 6 {
		goto t
	}
	D = c + 16
	m.StepsLeft = b - 1
	aD = Fn702(m, D, 1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aD != 0 {
		E = D
		h = aD
		goto g
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 4, D)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	bh = D
	bi = l2
u:
	m.StepsLeft = b - 1
	Fn4647(m, bh)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = bi
v:
	if aB == c {
		goto w
	}
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if br == 6 {
		G = l2
		w = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bs
	if ae&65280 != 0 {
		goto x
	}
	aE = ae
y:
	if aE&255 == 6 {
		goto z
	}
	m.StepsLeft = b - 1
	aF = Fn702(m, c, 2)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aF != 0 {
		G = c
		w = aF
		goto h
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 4, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ac = c
l:
	if E != c+16 {
		aB = ac
		goto v
	}
	bh = E
	bi = ac
	goto u
r:
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bm + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aC = bn
	goto s
t:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = c + 16
	h = bo
	goto g
a:
	m.StepsLeft = b
	return
h:
	aG = 16
	x = w + aG
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = h + aG
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	switch d {
	case 0:
		aA = g
		goto i
	case 1:
		goto A
	default:
	}
	if uint32(e) < uint32(d) {
		goto d
	}
	al = g + e
	if base.B2i32(8 < uint32(d))&base.B2i32(1024 <= uint32(e)) == 0 {
		goto B
	}
	bO = m.G0
	A = bO - 1024
	m.G0 = A
	if uint32(al-g) <= uint32(d-1) {
		goto j
	}
	aa = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 1024 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aa+A))) = d + 1
	aa = aa + 4
	goto C
x:
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bt + 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aE = bu
	goto y
z:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	G = c
	w = bv
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = aA - g
	ac = G
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	ac = G
	goto l
m:
	if az != 0 {
		aA = az
		goto i
	}
	goto d
A:
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	H = 0
	if base.B2i32(g&3 == H)|base.B2i32(e == H) == H {
		goto E
	}
	j = g
	k = e
	y = base.B2i32(e != H)
e:
	if y == 0 {
		goto n
	}
	aJ = p & 255
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aJ == bC)|base.B2i32(uint32(k) < 4) == 0 {
		goto F
	}
	aO = j
	ak = k
G:
	if ak == 0 {
		goto n
	}
	q = aO
	r = ak
b:
	Q = q
	aP = r
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if p&255 == bE {
		goto I
	}
	aQ = 1
	aR = aP - aQ
	if aR != 0 {
		Q = Q + aQ
		aP = aR
		goto H
	}
n:
	aS = 0
J:
	az = aS
	goto m
E:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if by == p&255 {
		goto K
	}
	I = e - 1
	af = 0
	J = h + 17
	if base.B2i32(J&3 == af)|base.B2i32(I == af) != 0 {
		j = J
		k = I
		y = base.B2i32(I != af)
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bz == p&255 {
		q = J
		r = I
		goto b
	}
	K = e - 2
	ag = 0
	L = h + 18
	if base.B2i32(L&3 == ag)|base.B2i32(K == ag) != 0 {
		j = L
		k = K
		y = base.B2i32(K != ag)
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bA == p&255 {
		q = L
		r = K
		goto b
	}
	aH = 3
	N = e - aH
	ah = 0
	O = h + 19
	if base.B2i32(O&aH == ah)|base.B2i32(N == ah) != 0 {
		j = O
		k = N
		y = base.B2i32(N != ah)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bB == p&255 {
		q = O
		r = N
		goto b
	}
	aI = e - 4
	j = h + 20
	k = aI
	y = base.B2i32(aI != 0)
	goto e
K:
	q = g
	r = e
	goto b
F:
	P = j
	ai = k
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	aK = bD ^ aJ*16843009
	aL = -2139062144
	if (16843008-aK|aK)&aL != aL {
		q = P
		r = ai
		goto b
	}
	aM = 4
	aN = P + aM
	aj = ai - aM
	if 3 < uint32(aj) {
		P = aN
		ai = aj
		goto L
	}
	aO = aN
	ak = aj
	goto G
I:
	aS = Q
	goto J
B:
	aT = d - 2
	aU = al - d
	aV = 1
	aW = d - aV
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(x+aW))))
	f = g
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aU) < uint32(f) {
		goto d
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	i = aU + aV - f
	R = 0
	if base.B2i32(f&3 == R)|base.B2i32(i == R) == R {
		goto N
	}
	l = f
	n = i
	z = base.B2i32(i != R)
f:
	if z == 0 {
		goto o
	}
	a1 = s & 255
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(a1 == bK)|base.B2i32(uint32(n) < 4) == 0 {
		goto O
	}
	a6 = l
	as = n
P:
	if as == 0 {
		goto o
	}
	t = a6
	u = as
c:
	Z = t
	a7 = u
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if s&255 == bM {
		goto R
	}
	a8 = 1
	a9 = a7 - a8
	if a9 != 0 {
		Z = Z + a8
		a7 = a9
		goto Q
	}
o:
	v = 0
S:
	if v == 0 {
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(v+aW))))
	if bN == bF {
		goto T
	}
U:
	f = v + 1
	goto M
N:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG == s&255 {
		goto V
	}
	aX = 1
	S = i - aX
	am = 0
	T = f + aX
	if base.B2i32(T&3 == am)|base.B2i32(S == am) != 0 {
		l = T
		n = S
		z = base.B2i32(S != am)
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bH == s&255 {
		t = T
		u = S
		goto c
	}
	aY = 2
	U = i - aY
	an = 0
	V = f + aY
	if base.B2i32(V&3 == an)|base.B2i32(U == an) != 0 {
		l = V
		n = U
		z = base.B2i32(U != an)
		goto f
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bI == s&255 {
		t = V
		u = U
		goto c
	}
	ao = 3
	W = i - ao
	ap = 0
	X = f + ao
	if base.B2i32(X&ao == ap)|base.B2i32(W == ap) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ap)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bJ == s&255 {
		t = X
		u = W
		goto c
	}
	aZ = 4
	a0 = i - aZ
	l = f + aZ
	n = a0
	z = base.B2i32(a0 != 0)
	goto f
V:
	t = f
	u = i
	goto c
O:
	Y = l
	aq = n
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	a2 = bL ^ a1*16843009
	a3 = -2139062144
	if (16843008-a2|a2)&a3 != a3 {
		t = Y
		u = aq
		goto c
	}
	a4 = 4
	a5 = Y + a4
	ar = aq - a4
	if 3 < uint32(ar) {
		Y = a5
		aq = ar
		goto W
	}
	a6 = a5
	as = ar
	goto P
R:
	v = Z
	goto S
T:
	at = 0
	if aT == at {
		ax = at
		goto p
	}
	au = w + 17
	av = v + 1
	ba = aT
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bb == bc {
		goto Y
	}
	ax = bb - bc
p:
	if ax == 0 {
		aA = v
		goto i
	}
	goto U
Y:
	aw = 1
	bd = ba - aw
	if bd != 0 {
		au = au + aw
		av = av + aw
		ba = bd
		goto X
	}
	ax = at
	goto p
Z:
	az = bg
	goto m
q:
	m.G0 = A + 1024
	goto Z
j:
	bg = 0
	goto q
D:
	ab = d
	ay = x
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 0 {
		goto ab
	}
	bf = al - d
	o = g
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bf) < uint32(o) {
		goto j
	}
	B = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == B {
		bg = o
		goto q
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+B))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	if bQ == bR {
		B = B + 1
		goto ad
	}
	if o == bf {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	bT = *(*int32)(unsafe.Add(a, uint32(A+bS<<2)))
	o = o + bT
	goto ac
ab:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(A+bP<<2))) = ab
	be = 1
	ab = ab - be
	ay = ay + be
	goto aa
w:
	m.StepsLeft = b - 1
	Fn4647(m, aB)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, l, f, B, a6, au, C, V, D, a7, av, E, W, F, a8 int32
	var X, G, Y, H, a9, aw, ax, h, i, w, ay, ba, I, Z, bb, az int32
	var aA, aB, aC, aa, aD, ab, n, o, J, aE, bc, aF, aG, ac, aH, e int32
	var bd, ad, ae, c, p, q, g, K, be, aI, L, af, N, bf, aJ, O int32
	var ag, P, bg, ah, Q, ai, R, bh, aK, aL, j, k, x, aM, bi, S int32
	var aj, bj, aN, aO, aP, aQ, ak, aR, al, r, s, T, aS, bk, aT, aU int32
	var U, am, aV, aW, an, ao, bl, y, bm, bn, z, bo, bp, t, bq, aX int32
	var br, bs, ap, aq, ar, aY, aZ, a0, as, a1, at, u, bt, a2, a3, a4 int32
	var A, bu, a5, bv int32
	if 1 < uint32(l1) {
		goto l
	}
	if l1 != 0 {
		goto m
	}
f:
	m.StepsLeft = b - 1
	A = Fn4978(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	a5 = A + 16
	if l1 != 0 {
		goto n
	}
o:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+a5))) = uint8(bv)
	m.StepsLeft = b
	return A
g:
	m.StepsLeft = b
	return a4
l:
	v = 0
	d = l0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	f = l0 + l1 - d
	B = 0
	if base.B2i32(d&3 == B)|base.B2i32(f == B) == B {
		goto q
	}
	h = d
	i = f
	w = base.B2i32(f != B)
d:
	if w == 0 {
		goto h
	}
	ay = l & 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(ay == ba)|base.B2i32(uint32(i) < 4) == 0 {
		goto r
	}
	aD = h
	ab = i
s:
	if ab == 0 {
		goto h
	}
	n = aD
	o = ab
b:
	J = n
	aE = o
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if l&255 == bc {
		goto u
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		J = J + aF
		aE = aG
		goto t
	}
h:
	ac = 0
v:
	if ac != 0 {
		goto w
	}
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	e = Fn4981(m, v, 11, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v*11 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ad = l0 + l1
	ae = e + 16
	c = l0
	p = ae
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*int8)(unsafe.Add(a, _consts[27])))
	g = ad - c
	K = 0
	if base.B2i32(c&3 == K)|base.B2i32(g == K) == K {
		goto y
	}
	j = c
	k = g
	x = base.B2i32(g != K)
e:
	if x == 0 {
		goto i
	}
	aM = q & 255
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(aM == bi)|base.B2i32(uint32(k) < 4) == 0 {
		goto z
	}
	aR = j
	al = k
A:
	if al == 0 {
		goto i
	}
	r = aR
	s = al
c:
	T = r
	aS = s
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if q&255 == bk {
		goto C
	}
	aT = 1
	aU = aS - aT
	if aU != 0 {
		T = T + aT
		aS = aU
		goto B
	}
i:
	U = 0
D:
	if U != 0 {
		goto E
	}
	if uint32(c) < uint32(ad) {
		goto F
	}
	ao = p
G:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bl)
	y = ao - ae
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bm&64 != 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	z = Fn4983(m, e, 1, y, 24)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	bp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bp & -513
	m.StepsLeft = b
	return z
q:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 == l&255 {
		goto H
	}
	au = 1
	C = f - au
	V = 0
	D = d + au
	if base.B2i32(D&3 == V)|base.B2i32(C == V) != 0 {
		h = D
		i = C
		w = base.B2i32(C != V)
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a7 == l&255 {
		n = D
		o = C
		goto b
	}
	av = 2
	E = f - av
	W = 0
	F = d + av
	if base.B2i32(F&3 == W)|base.B2i32(E == W) != 0 {
		h = F
		i = E
		w = base.B2i32(E != W)
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a8 == l&255 {
		n = F
		o = E
		goto b
	}
	X = 3
	G = f - X
	Y = 0
	H = d + X
	if base.B2i32(H&X == Y)|base.B2i32(G == Y) != 0 {
		h = H
		i = G
		w = base.B2i32(G != Y)
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a9 == l&255 {
		n = H
		o = G
		goto b
	}
	aw = 4
	ax = f - aw
	h = d + aw
	i = ax
	w = base.B2i32(ax != 0)
	goto d
H:
	n = d
	o = f
	goto b
r:
	I = h
	Z = i
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	az = bb ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		n = I
		o = Z
		goto b
	}
	aB = 4
	aC = I + aB
	aa = Z - aB
	if 3 < uint32(aa) {
		I = aC
		Z = aa
		goto I
	}
	aD = aC
	ab = aa
	goto s
u:
	ac = J
	goto v
w:
	aH = 1
	v = v + aH
	d = ac + aH
	goto p
a:
	m.StepsLeft = b
	return 0
y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if be == q&255 {
		goto J
	}
	aI = 1
	L = g - aI
	af = 0
	N = c + aI
	if base.B2i32(N&3 == af)|base.B2i32(L == af) != 0 {
		j = N
		k = L
		x = base.B2i32(L != af)
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bf == q&255 {
		r = N
		s = L
		goto c
	}
	aJ = 2
	O = g - aJ
	ag = 0
	P = c + aJ
	if base.B2i32(P&3 == ag)|base.B2i32(O == ag) != 0 {
		j = P
		k = O
		x = base.B2i32(O != ag)
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bg == q&255 {
		r = P
		s = O
		goto c
	}
	ah = 3
	Q = g - ah
	ai = 0
	R = c + ah
	if base.B2i32(R&ah == ai)|base.B2i32(Q == ai) != 0 {
		j = R
		k = Q
		x = base.B2i32(Q != ai)
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bh == q&255 {
		r = R
		s = Q
		goto c
	}
	aK = 4
	aL = g - aK
	j = c + aK
	k = aL
	x = base.B2i32(aL != 0)
	goto e
J:
	r = c
	s = g
	goto c
z:
	S = j
	aj = k
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	aN = bj ^ aM*16843009
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		r = S
		s = aj
		goto c
	}
	aP = 4
	aQ = S + aP
	ak = aj - aP
	if 3 < uint32(ak) {
		S = aQ
		aj = ak
		goto K
	}
	aR = aQ
	al = ak
	goto A
C:
	U = T
	goto D
E:
	am = U - c
	if am != 0 {
		goto L
	}
M:
	aV = p + am
	aW = 12
	base.MemoryCopy(m, aV, int32(8707916), aW)
	c = U + 1
	p = aV + aW
	goto x
L:
	base.MemoryCopy(m, p, c, am)
	goto M
F:
	an = ad - c
	if an != 0 {
		goto N
	}
O:
	ao = p + an
	goto G
N:
	base.MemoryCopy(m, p, c, an)
	goto O
j:
	m.StepsLeft = b - 1
	t = Fn4978(m, y&-8+24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aX = y + 1
	if aX != 0 {
		goto P
	}
Q:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if br&64 != 0 {
		a4 = t
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bs - 1
	m.StepsLeft = b
	return t
P:
	base.MemoryCopy(m, t+16, ae, aX)
	goto Q
R:
	m.StepsLeft = b - 1
	u = Fn4978(m, 32)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	a2 = 12
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a2
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	base.MemoryCopy(m, u+16, int32(8707916), a2)
	*(*uint8)(unsafe.Add(a, uint32(u+28))) = uint8(a3)
	a4 = u
	goto g
m:
	ap = 0
	if l1 == ap {
		at = ap
		goto k
	}
	aq = l0
	ar = 9387675
	aY = l1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if aZ == a0 {
		goto T
	}
	at = aZ - a0
k:
	if at == 0 {
		goto R
	}
	goto f
T:
	as = 1
	a1 = aY - as
	if a1 != 0 {
		aq = aq + as
		ar = ar + as
		aY = a1
		goto S
	}
	at = ap
	goto k
n:
	base.MemoryCopy(m, a5, l0, l1)
	goto o
}
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g, C, D, r, k, s, t, c, E, d, F, i, u, v, w int32
	var G, l, n, o, x, H, I, p, y, q, e, J, K, f, L, N int32
	var j, z, O, P, A, Q, R, S, h int32
	B = m.G0
	g = B - 256
	m.G0 = g
	switch l3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	base.MemoryFill(m, g, int32(0), int32(256))
	l = l1
	n = l2
	o = l3
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto g
	}
	y = l0 + 16
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == e {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
	if K != 0 {
		goto i
	}
	e = e + 1
	goto h
a:
	m.G0 = g + 256
	m.StepsLeft = b
	return h
b:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&64 != 0 {
		h = l0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 1
	h = l0
	goto a
e:
	r = l0 + 16
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == k {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c+r))))
	if t == E {
		goto k
	}
	c = c + 1
	goto j
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if C&64 != 0 {
		h = l0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
	h = l0
	goto a
l:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(u+17))) = uint8(G)
	h = d
	goto a
k:
	m.StepsLeft = b - 1
	d = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if c != 0 {
		goto m
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(s)
	i = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = d + i
	if i == k-1 {
		goto l
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+(l0+17)))))
	if v == t {
		goto p
	}
	w = v
q:
	*(*uint8)(unsafe.Add(a, uint32(u+17))) = uint8(w)
	i = i + 1
	goto o
c:
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, d+16, r, c)
	goto n
p:
	w = s
	goto q
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = H - x
	*(*uint8)(unsafe.Add(a, uint32(g+x))) = uint8(I)
	p = 1
	l = l + p
	n = n + p
	o = o - p
	goto f
i:
	m.StepsLeft = b - 1
	f = Fn4978(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if e != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = e + 16
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+z))))
	P = O + z
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(P)
	A = j + 1
	if uint32(j-15) < uint32(N) {
		j = A
		goto t
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+A))) = uint8(Q)
	h = f
	goto a
r:
	base.MemoryCopy(m, f+16, y, e)
	goto s
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, b, g, N, r, O, P, Q, w, R, h, x, S, T, i, j int32
	var k, U, s, V, W, X, y, Y, l, z, Z, aa, d, n, o, ab int32
	var t, ac, ad, ae, A, af, B, ag, ah, p, q, ai, aj, C, D, E int32
	var F, G, ak, al, H, e, f, I, J, K, am, u, v, an, ao int32
	L = m.G0
	b = L - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 6 {
		i = l1
		j = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	if r&65280 != 0 {
		goto g
	}
	w = r
h:
	if w&255 == 6 {
		goto i
	}
	h = b + 32
	m.StepsLeft = c - 1
	x = Fn702(m, h, 1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		i = h
		j = x
		goto b
	}
	m.StepsLeft = c - 1
	Fn677(m, 1, 4, h)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	I = h
	J = l2
	K = l3
j:
	m.StepsLeft = c - 1
	Fn4647(m, I)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = J
	v = K
k:
	if b+16 == u {
		goto l
	}
m:
	if v == b {
		goto n
	}
f:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U == 6 {
		d = l2
		n = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if s&65280 != 0 {
		goto o
	}
	y = s
p:
	if y&255 == 6 {
		goto q
	}
	l = b + 16
	m.StepsLeft = c - 1
	z = Fn702(m, l, 2)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if z != 0 {
		d = l
		n = z
		goto c
	}
	m.StepsLeft = c - 1
	Fn677(m, 2, 4, l)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = l
	f = l3
d:
	if i != b+32 {
		u = e
		v = f
		goto k
	}
	I = i
	J = e
	K = f
	goto j
g:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	w = Q
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = b + 32
	j = R
	goto b
a:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if ab == 6 {
		p = l3
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if t&65280 != 0 {
		goto r
	}
	A = t
s:
	if A&255 == 6 {
		goto t
	}
	m.StepsLeft = c - 1
	B = Fn702(m, b, 3)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if B != 0 {
		p = b
		q = B
		goto e
	}
	m.StepsLeft = c - 1
	Fn677(m, 3, 4, b)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = d
	f = b
	goto d
o:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	y = X
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = b + 16
	n = Y
	goto c
e:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ai == 0 {
		goto u
	}
	C = 16
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if uint32(D) < uint32(E) {
		goto v
	}
	F = E
w:
	m.StepsLeft = c - 1
	G = Fn1629(m, j, n+C, q+C, F)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al&64 != 0 {
		goto x
	}
	H = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	e = d
	f = p
	goto d
r:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	A = ae
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	p = b
	q = af
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	e = d
	f = p
	goto d
v:
	F = D
	goto w
x:
	H = 6
	goto y
l:
	m.StepsLeft = c - 1
	Fn4647(m, u)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = c - 1
	Fn4647(m, v)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ao, d, K, L, ap, c, N, f, O, aq, ar, r, s, as, P int32
	var t, Q, j, k, at, R, au, av, S, u, T, v, i, U, V, W int32
	var w, X, aw, l, ax, Y, ay, az, aA, aB, aC, n, aD, x, y, aE int32
	var Z, z, A, B, aa, ab, ac, C, ad, D, aF, E, h, aG, aH, F int32
	var aI, aJ, aK, g, aL, aM, aN, aO, aP, aQ, aR, ae, aS, af, ag, ah int32
	var aT, G, aU, aV, aW, o, H, aX, aY, aZ, ai, aj, a0, ak, I, a1 int32
	var a2, a3, a4, al, p, a5, a6, am, J, a7, an, a8, e int32
	_, _, _ = aq, aB, aO
	q = 0
	ao = m.G0
	d = ao - 48
	m.G0 = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if K == 10 {
		goto m
	}
	c = l2
	N = K
n:
	switch N&255 - 6 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ai == 10 {
		goto q
	}
	ak = c
	I = ai
r:
	switch I {
	case 0:
		al = 8510066
		goto e
	default:
	case 2:
		goto s
	case 3:
		goto t
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	a4 = Fn667(m, I)
	a = m.M
	b = m.StepsLeft
	p = a4
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8498290, d)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a6 != 0 {
		goto v
	}
	am = 0
w:
	e = am
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return e
f:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a7 == 0 {
		e = J
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a8 & -33
	e = J
	goto a
p:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aS != 0 {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	o = aV
	H = aW
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto A
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aX != 0 {
		goto B
	}
C:
	o = o + (aU<<1&8 ^ 24)
	H = H - 1
	goto z
o:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O == 0 {
		goto D
	}
	r = O
E:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(s+(as|r)<<2)))
	if P == -1 {
		goto g
	}
	t = P + s
	Q = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if Q == f {
		v = t
		goto h
	}
	j = t
	k = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(at != r) != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R != au {
		goto i
	}
	m.StepsLeft = b - 1
	av = Fn10583(m, k+16, f+16, R)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		v = j
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if S == -1 {
		goto g
	}
	u = S + s
	T = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if T != f {
		j = u
		k = T
		goto F
	}
	v = u
h:
	i = v
G:
	if i == 0 {
		goto j
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if U == 12 {
		goto H
	}
	w = i
	X = U
I:
	if X == 10 {
		goto J
	}
	l = w
K:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ax != 0 {
		goto L
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aB = Fn4537(m, az, aA, l)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	e = q
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	c = L + 8
	N = ap
	goto n
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	if n != x {
		goto N
	}
O:
	aF = *(*int32)(unsafe.Add(a, _consts[28]))
	E = 0
	h = aF
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		g = E
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aG == 8 {
		goto Q
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != 0 {
		goto R
	}
S:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = aK
	goto P
D:
	m.StepsLeft = b - 1
	aq = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = ar
	goto E
g:
	i = 0
	goto G
H:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if W == 0 {
		goto j
	}
	w = V
	X = W
	goto I
J:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	l = aw + 8
	goto K
L:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
	goto M
b:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8621494, d+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	if aR != 0 {
		goto T
	}
	ae = 0
U:
	e = ae
	goto a
N:
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if y != aE {
		goto k
	}
	Z = 16
	z = 0
	if y == z {
		D = z
		goto l
	}
	A = n + Z
	B = x + Z
	aa = y
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab == ac {
		goto W
	}
	D = ab - ac
l:
	if D != 0 {
		goto k
	}
	goto O
W:
	C = 1
	ad = aa - C
	if ad != 0 {
		A = A + C
		B = B + C
		aa = ad
		goto V
	}
	D = z
	goto l
X:
	if g == 0 {
		e = q
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aO = Fn4537(m, aM, aN, d+32)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	e = q
	goto a
c:
	goto X
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	g = aH
	goto c
R:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aI != 1 {
		g = E
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if aJ != 0 {
		g = E
		goto c
	}
	goto S
T:
	ae = -1
	goto U
x:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(af)+4)) = ag | 32
		goto y
	}
	ah = 0
	m.StepsLeft = b - 1
	Fn4470(m, ah, 8581762, ah)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	e = -1
	goto a
A:
	J = 0
	goto f
B:
	m.StepsLeft = b - 1
	aY = Fn1795(m, l0, l1, o, l3)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == -1 {
		J = -1
		goto f
	}
	goto C
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	ak = aj + 8
	I = a0
	goto r
e:
	p = al
	goto d
t:
	al = 8535465
	goto e
s:
	p = 8542427
	goto d
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	p = a3 + 16
	goto d
v:
	am = -1
	goto w
}
func Fn1826(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, S, c, A, T, B, U, o, V, C, D, E, F, W, X, Y int32
	var Z, aa, p, ab, ac, G, q, e, j, ad, ae, af, d, r, H, I int32
	var s, J, ag, t, K, ah, ai, u, aj, ak, al, am, an, ao, v, L int32
	var h, w, x, ap, k, N, i, aq, y, z, O, P, f, l, ar, as int32
	var Q, g, at, au, av, aw, ax, R, ay int32
	_, _, _ = al, au, aw
	n = 0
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
	C = o
	D = 1
	E = 9
	F = 6
i:
	m.StepsLeft = b - 1
	Fn672(m, E, D, 0, F, C)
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
	Z = Fn4508(m, Y)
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
	G = 0
	q = ab
	e = ac
	j = n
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
	H = j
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
	Fn10345(m, R, 2, 8589796, R)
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
	j = H
	goto k
g:
	B = 1
	m.StepsLeft = b - 1
	Fn671(m, B, B)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		C = n
		D = n
		E = A
		F = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
l:
	d = G
	r = j
	H = j + 1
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
	k = h + 16
	N = c + 28
	i = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = base.B2i32(aq == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(k+y))))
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
	l = y + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	if x == l {
		goto v
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	Q = (as - 48) & 255
	if 9 < uint32(Q) {
		g = i
		goto b
	}
	f = f*10 + Q
	l = l + 1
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
	al = Fn4553(m, aj, ak, c+8)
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
	aw = Fn4537(m, L, h, c+8)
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
	au = Fn4553(m, L, at, c+8)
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
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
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
func Fn1883(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, ag, ae, 0, ad, af)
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
	Fn678(m, 1, 8546287, 0)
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
	Fn671(m, ab, ab)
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
	Fn4464(m, 8192, 8599317, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bR = Fn10583(m, t+16, g+16, aE)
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
	Fn3261(m, j)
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
	Fn4656(m, d)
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
	Fn4656(m, d)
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
	Fn4657(m, d)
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
	bM = Fn4485(m, g)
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
	cf = Fn10583(m, B+16, e+16, aZ)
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
	ca = Fn4485(m, e)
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
func Fn1885(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aa, o, ab, I, ac, J, K, ad, L, ae, u, v, w, x, af int32
	var p, y, q, ag, ah, ai, aj, ak, al, am, i, d, z, N, O, A int32
	var j, an, ao, r, ap, aq, ar, as, at, au, P, av, e, f, Q, B int32
	var C, aw, s, R, k, ax, D, E, S, T, g, t, ay, az, U, h int32
	var aA, aB, aC, aD, aE, l, aF, aG, V, aH, c, aI, aJ, n, W, F int32
	var aK, X, aL, Y, Z, G int32
	H = 0
	aa = m.G0
	o = aa - 16
	m.G0 = o
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab != 2 {
		goto j
	}
	J = 6
	K = 9
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 7 {
		goto k
	}
	L = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae == 7 {
		goto l
	}
	u = J
	v = K
	w = L
	x = 2
g:
	m.StepsLeft = b - 1
	Fn672(m, v, x, 0, u, w)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	m.G0 = o + 16
	m.StepsLeft = b
	return
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(p)+24))
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if y != ag {
		goto m
	}
	if y == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	ai = Fn4508(m, y)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, uint32(p)+16))
	am = *(*int32)(unsafe.Add(a, uint32(p)+20))
	i = 0
	d = al
	z = am
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N == 0 {
		G = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(O) < uint32(i) {
		goto p
	}
	A = O
q:
	j = i
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == A {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = an + (ao<<1&8^24)*j
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ap != 0 {
		goto t
	}
	j = j + 1
	goto r
j:
	I = 2
	m.StepsLeft = b - 1
	Fn671(m, I, I)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		u = H
		v = 1
		w = H
		x = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
k:
	u = J
	v = K
	w = l0 + 48
	x = 1
	goto g
m:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8432811, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto e
f:
	i = G
	d = d + (ak<<1&8 ^ 24)
	z = z - 1
	goto o
p:
	A = i
	goto q
u:
	G = j + 1
	goto f
s:
	G = A
	goto f
t:
	switch N - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	m.StepsLeft = b - 1
	P = Fn4671(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = P
	f = P
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B <= 47 {
		goto y
	}
z:
	s = f + 16
	R = o + 12
	k = 0
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	D = base.B2i32(ax == 45)
	E = int32(*(*int8)(unsafe.Add(a, uint32(s+D))))
	if base.B2i32(E == 48)&base.B2i32(2 <= uint32(C)) != 0 {
		h = k
		goto b
	}
	S = C - D
	T = 10
	if base.B2i32(T < S)|base.B2i32(S == T)&base.B2i32(51 <= E) != 0 {
		h = k
		goto b
	}
	g = E - 48
	t = D + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = g
	if C == t {
		goto B
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	U = (az - 48) & 255
	if 9 < uint32(U) {
		h = k
		goto b
	}
	g = g*10 + U
	t = t + 1
	goto A
c:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aI == 0 {
		goto h
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(aJ != 10)|base.B2i32(W != 1) == 0 {
		goto C
	}
	Y = W
	Z = n
D:
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
h:
	goto u
w:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 0
	f = au
	goto x
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	as = Fn4553(m, aq, ar, r)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	goto c
i:
	if e == 0 {
		c = l
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aF&64 != 0 {
		c = l
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aG - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		c = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = l
	goto c
d:
	m.StepsLeft = b - 1
	aD = Fn4537(m, Q, f, r)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = aD
	goto i
y:
	if B != 45 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((aw-58)&255) < 246 {
		goto d
	}
	goto z
E:
	if h == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	aB = Fn4553(m, Q, aA, r)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = aB
	goto i
b:
	goto E
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ay == 45 {
		goto F
	}
	if g < 0 {
		h = k
		goto b
	}
G:
	h = 1
	goto b
F:
	if g-1 < 0 {
		h = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - g
	goto G
C:
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if X&65280 == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	Y = aL
	Z = F
	goto D
}
func Fn1971(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ao, i, ap, G, aq, H, I, s, ar, j, f, as, at, k, au int32
	var J, K, t, u, L, N, av, aw, O, l, P, n, Q, ax, v, ay int32
	var R, S, T, w, x, y, z, A, az, aA, aB, d, aC, U, aD, o int32
	var aE, aF, aG, aH, V, aI, g, aJ, W, aK, p, aL, aM, aN, aO, q int32
	var aP, aQ, aR, e, X, Y, B, aS, Z, C, aa, aT, aU, aV, aW, aX int32
	var D, aY, ab, aZ, E, ac, ad, c, a0, ae, af, F, ag, r, ah, ai int32
	var a1, a2, aj, ak, al, a3, am, an int32
	h = 0
	ao = m.G0
	i = ao - 16
	m.G0 = i
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ap != 2 {
		goto h
	}
	I = l1 + 48
	s = 9
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if ar != s {
		goto i
	}
	j = l1 - -64
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if as == 8 {
		goto j
	}
	v = f
k:
	if v != 0 {
		goto l
	}
	R = s
	S = h
	T = 18
m:
	w = 2
	x = j
	y = R
	z = S
	A = T
e:
	m.StepsLeft = b - 1
	Fn672(m, y, w, z, A, x)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	m.StepsLeft = b
	return
c:
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	d = Fn84(m, aA, 8565394, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	U = 0
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	o = Fn794(m, U, aD, 8423076, 6, U, i)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if o == 0 {
		goto n
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aG == 10 {
		goto o
	}
	V = o
p:
	aI = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	g = Fn85(m, V, 8422985, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	W = 0
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	p = Fn794(m, W, aK, 8610482, 4, W, i)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if p == 0 {
		c = g
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	if aM != 0 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aN == 10 {
		goto q
	}
	q = p
r:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if aP == 0 {
		goto s
	}
	e = g
t:
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if X == B {
		goto u
	}
	Z = 1
	if uint32(B) <= uint32(Z) {
		goto v
	}
	C = B
w:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if aT == 1 {
		goto x
	}
	m.StepsLeft = b - 1
	aW = Fn4979(m, aa, C)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	D = aW
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	E = ab
	ac = aZ
	ad = D
z:
	if E == 0 {
		c = e
		goto f
	}
	base.MemoryCopy(m, ad, ac+16, E)
	c = e
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a2 + 1
B:
	if l0 != 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if am != 0 {
		goto D
	}
	an = d
E:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	goto b
h:
	G = 2
	m.StepsLeft = b - 1
	Fn671(m, G, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq == 0 {
		H = 0
		w = H
		x = h
		y = 1
		z = h
		A = H
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	w = 1
	x = I
	y = s
	z = h
	A = 14
	goto e
j:
	if f == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if k == f {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if au&1 != 0 {
		goto F
	}
	O = k
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(l == f)
	if l == f {
		n = P
		goto d
	}
	if l != 0 {
		O = l
		goto G
	}
	n = P
d:
	Q = n
H:
	if Q != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	v = ax
	goto k
F:
	J = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if J == 0 {
		goto I
	}
	K = J + 1
	t = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = K - 1
	L = 0
	N = base.B2i32(u != L)
	if u == L {
		n = N
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+288))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t)))
	if aw != f {
		K = u
		t = t + 4
		goto J
	}
	n = N
	goto d
I:
	Q = 0
	goto H
l:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	R = 3
	S = ay + 16
	T = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8389608, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
o:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	V = aH + 8
	goto p
q:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aO + 8
	goto r
s:
	m.StepsLeft = b - 1
	aQ = Fn1376(m, g)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = aQ
	goto t
u:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = X
	ac = Y
	ad = aS
	goto z
v:
	C = Z
	goto w
x:
	m.StepsLeft = b - 1
	aU = Fn4985(m, aa, C)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	D = aU
	goto y
A:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae != 0 {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		r = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = F
	r = F
g:
	if r == 0 {
		goto L
	}
	ai = r
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = a1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto B
K:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	r = af
	goto g
L:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == 0 {
		goto N
	}
	ai = ah
	goto M
C:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c != aj {
		goto O
	}
P:
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak != 0 {
		goto Q
	}
	al = d
R:
	*(*int32)(unsafe.Add(a, uint32(al))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	goto P
Q:
	al = ak
	goto R
D:
	an = am
	goto E
}
func Fn2354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2346(m, S, e)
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
	Fn2346(m, x, j)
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
	Fn2346(m, I, c)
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
	Fn2346(m, C, l1)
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
	Fn2346(m, F, l1)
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
	Fn2346(m, W, d)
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
	Fn2346(m, P, l1)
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
func Fn2749(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, af, e, k, w, ag, x, g, y, d, ah, h, ai, z, A, l int32
	var n, B, C, aj, ak, D, i, E, j, F, al, G, o, H, I, am int32
	var p, q, r, s, t, an, J, K, u, v, c, L, ao, ap, N, O int32
	var aq, ar, P, Q, as, at, R, S, au, av, T, U, aw, ax, V, W int32
	var ay, az, X, Y, aA, aB, Z, aa, aC, aD, ab, aE, aF, ac, ad, aG int32
	var aH, aI, aJ, aK, aL, ae int32
	_, _ = aH, aK
	f = 0
	af = m.G0
	e = af - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(k) {
		goto h
	}
	x = 0
	if k == x {
		u = f
		v = x
		goto e
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto i
	}
	G = y
j:
	o = 1
	if G&255 == o {
		J = f
		goto f
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	if I == H {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(I)+4))
	p = am + 16
	q = 0
	r = g
	s = o
	t = 4
g:
	m.StepsLeft = b - 1
	Fn672(m, t, s, p, q, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = c + 32
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ao == 10 {
		goto l
	}
	N = L
m:
	O = c + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aq == 10 {
		goto n
	}
	P = O
o:
	Q = c - -64
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if as == 10 {
		goto p
	}
	R = Q
q:
	S = c + 80
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if au == 10 {
		goto r
	}
	T = S
s:
	U = c + 96
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if aw == 10 {
		goto t
	}
	V = U
u:
	W = c + 112
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if ay == 10 {
		goto v
	}
	X = W
w:
	Y = c + 128
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if aA == 10 {
		goto x
	}
	Z = Y
y:
	aa = c + 144
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if aC == 10 {
		goto z
	}
	ab = aa
A:
	if u != 0 {
		goto B
	}
	ac = 0
C:
	m.StepsLeft = b - 1
	ad = Fn2633(m, ac, N, P, R, T, V, X, Z, ab, v)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if ad == 0 {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	aK = Fn718(m, l1, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ae-4))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae-8))) = 10334192
	goto b
f:
	if k == 2 {
		goto E
	}
	K = 0
F:
	u = J
	v = K
	goto e
c:
	J = g
	goto f
h:
	w = 0
	m.StepsLeft = b - 1
	Fn671(m, w, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		p = w
		q = 0
		r = f
		s = f
		t = 1
		goto g
	}
a:
	m.StepsLeft = b
	return
i:
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	if d == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if h == d {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto G
	}
	D = h
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(i == d)
	if i == d {
		j = E
		goto d
	}
	if i != 0 {
		D = i
		goto H
	}
	j = E
d:
	F = j
I:
	if F != 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	G = al
	goto j
G:
	z = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if z == 0 {
		goto J
	}
	A = z + 1
	l = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		j = C
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+l)))
	if ak != d {
		A = n
		l = l + 4
		goto K
	}
	j = C
	goto d
J:
	F = 0
	goto I
k:
	p = H
	q = 19
	r = g
	s = o
	t = 9
	goto g
E:
	K = l0 - -64
	goto F
l:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ap + 8
	goto m
n:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ar + 8
	goto o
p:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = at + 8
	goto q
r:
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	T = av + 8
	goto s
t:
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ax + 8
	goto u
v:
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	X = az + 8
	goto w
x:
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aB + 8
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aD + 8
	goto A
B:
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE-4)))
	ac = aF
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(e))) = 10397548
	m.StepsLeft = b - 1
	aH = Fn2674(m, v, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	d = Fn2773(m, l0, l1, l3, l5, c+588, c+584, c+580, c+576)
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
	A = Fn3130(m, d, 8761852, 8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn2774(m, d, c+48)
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
	p = Fn2775(m, d, c+32, c+572)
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
	I = Fn4445(m, e+12, 0, 8603124, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(e)+12))
	h = 0
	m.StepsLeft = a - 1
	f = Fn814(m, K, I, 8, 2, h, h, h, h, h)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	Fn4930(m, N)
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
	u = 8683458
j:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	m.StepsLeft = a - 1
	Fn3138(m, d, 8761577, c+16)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn2774(m, d, c+48)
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
	Y = Fn3120(m, f, 3)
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
	Fn3059(m, l0, l5, l3, 60, 8455820, c)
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
	Fn2672(m, s)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn4952(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(k))) = f
	m.StepsLeft = a - 1
	x = Fn3118(m, 10338656, k, 0, l2)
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
	Fn3161(m, f, l5)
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
	T = Fn815(m, f, 57, 0)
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
	Fn3059(m, l0, l5, l3, 56, 8563501, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto l
p:
	m.StepsLeft = a - 1
	V = Fn816(m, f, 1)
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
	Fn2672(m, v)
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
	Fn3125(m, l5, 9, 2, c+48, i, w, w)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	m.StepsLeft = a - 1
	ad = Fn3120(m, d, 3)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, af, d, r, L, ag, k, ah, l, s, t, N, ai, u, aj, O int32
	var P, Q, ak, v, R, al, am, f, an, ao, g, ap, n, o, w, aq int32
	var S, x, y, z, T, U, V, A, W, B, p, q, C, ar, X, D int32
	var E, F, Y, Z, aa, G, ab, H, I, J, ac, as, at, i, h, au int32
	var av, aw, ax, ay, ad, az, aA, aB, aC, aD, ae, aE, aF, aG, e, aH int32
	var aI, K, aJ, aK, aL, aM, aN, aO, j int32
	_, _ = aJ, aN
	c = 0
	af = m.G0
	d = af - 608
	m.G0 = d
	if l4 == c {
		k = c
		goto d
	}
	m.StepsLeft = a - 1
	r = Fn3164(m, l4, 8478607, 8436357)
	b = m.M
	a = m.StepsLeft
	if r == 0 {
		k = c
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(r)+8)))
	if L == 1 {
		k = c
		goto d
	}
	if L != 6 {
		l = c
		goto j
	}
	ag = *(*int32)(unsafe.Add(b, uint32(r)))
	k = ag
d:
	m.StepsLeft = a - 1
	ah = Fn2669(m, k)
	b = m.M
	a = m.StepsLeft
	l = ah
j:
	if l == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	am = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn2671(m, l, l1, am)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f == 0 {
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	ao = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn2671(m, l, l2, ao)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	if n == 0 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if o == 0 {
		e = c
		goto b
	}
	if n != o {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if p == 0 {
		e = c
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if q == 0 {
		e = c
		goto b
	}
	if p != q {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(b, uint32(f)+16))
	J = *(*int32)(unsafe.Add(b, uint32(g)+16))
	ac = 0
	if base.B2i32(base.B2i32(I == J)|base.B2i32(I*J == ac) == ac)&base.B2i32(I+J != 21) != 0 {
		e = c
		goto b
	}
	as = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if as == 0 {
		e = c
		goto b
	}
	at = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if at == 0 {
		e = c
		goto b
	}
	i = 0
	m.StepsLeft = a - 1
	h = Fn2773(m, l0, l1, i, l4, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(b, uint32(f)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+80)) = ax
	m.StepsLeft = a - 1
	Fn3138(m, h, 8761737, d+80)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	ad = d + 96
	m.StepsLeft = a - 1
	az = Fn2774(m, h, ad)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if uint32(az-400) <= 4294967195 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(b, uint32(g)+20))
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = aC
	m.StepsLeft = a - 1
	Fn3138(m, h, 8761759, d - -64)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ae = d + 96
	m.StepsLeft = a - 1
	aE = Fn2774(m, h, ae)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 4294967195 < uint32(aE-300) {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(d)+48)) = ae
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 25, 8459024, d+48)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	e = h
b:
	m.StepsLeft = a - 1
	Fn2672(m, f)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
e:
	K = 0
	if e == K {
		j = K
		goto c
	}
	m.StepsLeft = a - 1
	aJ = Fn3120(m, e, 3)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	j = K
c:
	m.G0 = d + 608
	m.StepsLeft = a
	return j
k:
	s = 0
	t = *(*int32)(unsafe.Add(b, _consts[28]))
	if t == s {
		v = s
		goto f
	}
	N = *(*int32)(unsafe.Add(b, uint32(t)+12))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ai == 1 {
		Q = N
		goto g
	}
	m.StepsLeft = a - 1
	u = Fn3189(m, t)
	b = m.M
	a = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	switch aj - 1 {
	case 0:
		Q = u
		goto g
	case 1:
		goto u
	default:
		v = s
	}
f:
	R = v
v:
	*(*int32)(unsafe.Add(b, uint32(d))) = R
	m.StepsLeft = a - 1
	Fn4474(m, 8485265, d)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = c
	goto c
g:
	ak = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	v = ak + 16
	goto f
u:
	O = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if O != 0 {
		goto w
	}
	P = 8496529
x:
	R = P
	goto v
w:
	P = O + 16
	goto x
a:
	m.StepsLeft = a
	return 0
r:
	m.StepsLeft = a - 1
	Fn2672(m, f)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2672(m, g)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn3120(m, h, 3)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	j = 1
	goto c
l:
	w = *(*int32)(unsafe.Add(b, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if w != aq {
		e = c
		goto b
	}
	S = 16
	x = 0
	if w == x {
		B = x
		goto h
	}
	y = n + S
	z = o + S
	T = w
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if U == V {
		goto z
	}
	B = U - V
h:
	if B != 0 {
		e = c
		goto b
	}
	goto m
z:
	A = 1
	W = T - A
	if W != 0 {
		y = y + A
		z = z + A
		T = W
		goto y
	}
	B = x
	goto h
n:
	C = *(*int32)(unsafe.Add(b, uint32(p)+12))
	ar = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if C != ar {
		e = c
		goto b
	}
	X = 16
	D = 0
	if C == D {
		H = D
		goto i
	}
	E = p + X
	F = q + X
	Y = C
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if Z == aa {
		goto B
	}
	H = Z - aa
i:
	if H != 0 {
		e = c
		goto b
	}
	goto o
B:
	G = 1
	ab = Y - G
	if ab != 0 {
		E = E + G
		F = F + G
		Y = ab
		goto A
	}
	H = D
	goto i
p:
	av = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = av
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 66, 8623037, d+16)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = c
	goto b
q:
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = ad
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 25, 8459024, d+32)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn2672(m, g)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, z, c, d, A, h, i, B, C, D, E, F, e, G, H, I int32
	var J, j, K, L, s, N, O, P, Q, t, R, u, S, n, T, g int32
	var k, U, V, W, X, v, o, Y, Z, p, aa, w, x, ab, q, ac int32
	var ad, r, ae, y, af, ag, ah, l int32
	_, _ = ac, ag
	f = 0
	z = m.G0
	c = z - 640
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+636)) = f
	m.StepsLeft = a - 1
	d = Fn2773(m, l0, l1, f, l4, f, c+636, f, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 66, 8456594, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+636))
	if w == 0 {
		l = f
		goto b
	}
	x = w
g:
	m.StepsLeft = a - 1
	Fn2672(m, x)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	if d == q {
		l = q
		goto b
	}
	m.StepsLeft = a - 1
	ac = Fn3120(m, d, 3)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = q
b:
	m.G0 = c + 640
	m.StepsLeft = a
	return l
e:
	m.StepsLeft = a - 1
	Fn2672(m, h)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn3120(m, d, 3)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = base.B2i32(uint32(y-200) < 100)
	goto b
c:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		y = r
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	h = *(*int32)(unsafe.Add(b, uint32(c)+636))
	i = *(*int32)(unsafe.Add(b, uint32(h)+20))
	if i == 0 {
		goto h
	}
	if l3&1 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	e = Fn4988(m, i+16, F)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(h)+20))
	I = *(*int32)(unsafe.Add(b, uint32(H)+12))
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	J = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn10584(m, e, 47, J+1)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto k
	}
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if L != 0 {
		goto l
	}
	s = 8683458
m:
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = s
	m.StepsLeft = a - 1
	Fn3138(m, d, 8761607, c+96)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn2774(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 99 < uint32(O-200) {
		goto j
	}
	Q = 47
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(Q)
	t = j
n:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if R != 0 {
		goto o
	}
	u = 8683458
p:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = u
	m.StepsLeft = a - 1
	Fn3138(m, d, 8761616, c+80)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn2774(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 99 < uint32(n-200) {
		r = n
		goto c
	}
	g = t
	k = n
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == e+I {
		r = k
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if U != 0 {
		p = k
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(g+1))))
	if V == 0 {
		p = k
		goto d
	}
	W = 47
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(W)
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = e
	m.StepsLeft = a - 1
	Fn3138(m, d, 8761616, c - -64)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = c + 112
	m.StepsLeft = a - 1
	o = Fn2774(m, d, v)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 4294967195 < uint32(o-300) {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = v
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 26, 8461360, c+48)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = o
	goto c
h:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, l3, 2, 1, 19, 8457267, c+16)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	x = h
	goto g
i:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = i
	m.StepsLeft = a - 1
	Fn3138(m, d, 8761802, c+32)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn2774(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	y = D
	goto e
k:
	t = e
	goto n
l:
	s = e
	goto m
o:
	u = e
	goto p
d:
	g = g + 1
	k = p
	goto q
}
func Fn2804(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, i, q, g, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, j, c, G, k, d, e, H, l, I, J, K int32
	var L, N, n, O, P, h, Q, R, S, T, U, V int32
	o = m.G0
	f = o - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch s - 1 {
	case 0:
		goto d
	case 1, 2:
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
	case 8:
		goto k
	default:
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = b - 1
	Fn672(m, 1, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = b - 1
	n = Fn4575(m, 12620148, N)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	h = P
m:
	if h != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+192))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(F)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if G&4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
i:
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto a
h:
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+120))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	goto a
g:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+220))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto a
f:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto a
e:
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+212))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto a
d:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+248))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto a
o:
	k = c + 16
	m.StepsLeft = b - 1
	d = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
	goto a
q:
	base.MemoryCopy(m, l, k, d)
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
l:
	h = 0
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	m.StepsLeft = b - 1
	Q = Fn4447(m, 0, 8689754, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	goto a
}
func Fn2865(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, V, c, n, W, X, Y, o, p, g, q, r, h, s, F, d int32
	var Z, i, aa, ab, G, ac, t, H, u, v, w, I, e, x, f, y int32
	var J, z, j, A, ad, K, L, k, N, O, l, P, Q, R, S, ae int32
	var af, T, U, B, C, ag, ah, ai, aj, D int32
	E = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 32
	m.StepsLeft = b - 1
	X = Fn709(m, W, 8510146, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = base.B2i32(g == s) & base.B2i32(h == s) & base.B2i32(uint32(r) < uint32(p))
	if F != 0 {
		goto f
	}
	d = o
g:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	i = Fn4992(m, Z+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	G = Fn4992(m, ab+1, 4, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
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
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
d:
	D = p * g
	goto c
e:
	D = r * h
	goto c
f:
	d = q
	goto g
h:
	if F != 0 {
		goto i
	}
	t = q
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = -1
	v = i
	w = E
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	u = u + 1
	v = v + 4
	w = w + g
	goto k
i:
	t = o
	goto j
l:
	I = 16
	x = i
	y = G
	z = H
	A = E
	e = x
	f = y
	J = z
	j = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(j) < uint32(ad) {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+J<<2)))
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = ag
	goto c
n:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = K + h
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	k = 0
	N = K
	O = L
	l = 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if !(uint32(k) < uint32(P)) {
		x = f
		y = e
		z = P
		A = j + 1
		e = x
		f = y
		J = z
		j = A
		goto m
	}
	Q = O + g
	R = *(*int32)(unsafe.Add(a, uint32(e+l)))
	S = R + h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+(t+I)))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+(d+I)))))
	if ae != af {
		goto p
	}
	T = 0
q:
	U = T + N
	if S < U {
		goto r
	}
	B = U
s:
	if Q < B {
		goto t
	}
	C = B
u:
	*(*int32)(unsafe.Add(a, uint32(f+l))) = C
	k = k + 1
	N = R
	O = C
	l = l + 4
	goto o
p:
	T = s
	goto q
r:
	B = S
	goto s
t:
	C = Q
	goto u
}
func Fn2942(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aJ, f, V, aK, W, aL, n, aM, X, Y, aN, Z, aO, o, aa int32
	var ab, aP, z, A, B, C, aQ, ac, p, g, aR, aS, c, aT, ad, ae int32
	var aU, q, e, d, aV, r, aW, aX, aY, aZ, s, D, h, E, af, ag int32
	var F, t, G, H, ah, ai, I, aj, ak, al, am, an, ao, a0, ap, a1 int32
	var J, aq, K, a2, u, ar, i, L, v, a3, a4, w, N, as, O, at int32
	var au, a5, a6, j, av, aw, P, ax, a7, ay, az, aA, k, Q, aB, R int32
	var aC, S, T, x, aD, aE, U, aF, aG, a8, a9, ba, bb, bc, bd, l int32
	var aH, be, aI, bf int32
	_ = aX
	y = 0
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	V = 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != V {
		goto l
	}
	n = l0 + 48
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aM != 6 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		o = Z
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, 12))
	ac = 0
	p = aO
n:
	if p != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8399382, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn672(m, B, C, 0, A, z)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
l:
	W = 1
	m.StepsLeft = b - 1
	Fn671(m, W, W)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		z = y
		A = y
		B = V
		C = y
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	aa = 16
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	aP = Fn10596(m, o+aa)
	a = m.M
	b = m.StepsLeft
	if ab == aP {
		ac = o
		p = ab
		goto n
	}
	z = n
	A = aa
	B = 9
	C = 1
	goto c
m:
	X = 1
	m.StepsLeft = b - 1
	Y = Fn689(m, n, X)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if Y != 0 {
		o = Y
		goto g
	}
	z = n
	A = 16
	B = 9
	C = X
	goto c
q:
	m.StepsLeft = b - 1
	c = Fn4989(m, g, p)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ad = 61
	m.StepsLeft = b - 1
	ae = Fn10588(m, g, ad)
	a = m.M
	b = m.StepsLeft
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aU == ad {
		goto r
	}
	q = 0
s:
	if q != 0 {
		goto t
	}
	e = p
u:
	m.StepsLeft = b - 1
	d = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if e != 0 {
		goto v
	}
w:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(aW)
	m.StepsLeft = b - 1
	aX = Fn4559(m, 12711204, d)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[33]))
	s = aZ
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	if s == D {
		J = D
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if h == 0 {
		J = D
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		goto y
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af == 0 {
		goto z
	}
	ag = 1
	F = h + ag
	t = r
	G = E - ag
	H = af
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(G == ah)|(base.B2i32(H != ai)|base.B2i32(ai == ah)) != 0 {
		al = t
		am = H
		goto B
	}
	I = 1
	aj = t + I
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ak != 0 {
		F = F + I
		t = aj
		G = G - I
		H = ak
		goto A
	}
	al = aj
	am = 0
B:
	an = al
	ao = am
C:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ap = ao - a0
D:
	if ap == 0 {
		goto E
	}
F:
	s = s + 4
	goto x
o:
	g = ac + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aR != 61 {
		goto q
	}
	goto p
r:
	q = ae
	goto s
t:
	e = q - g
	goto u
v:
	base.MemoryCopy(m, r, g, e)
	goto w
G:
	if q == 0 {
		goto H
	}
	O = 0
	m.StepsLeft = b - 1
	at = Fn10588(m, c, 61)
	a = m.M
	b = m.StepsLeft
	if c != at {
		goto I
	}
J:
	m.StepsLeft = b - 1
	a6 = Fn10463(m, c)
	a = m.M
	b = m.StepsLeft
	aF = a6
K:
	if aF != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	aG = Fn4536(m, 12711204, d, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aG != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	goto G
y:
	ap = 0
	goto D
z:
	an = r
	ao = 0
	goto C
E:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E+h))))
	if a1 == 61 {
		J = h
		goto d
	}
	goto F
L:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH&64 != 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = be - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto e
	}
	if aH&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	m.StepsLeft = b - 1
	aq = Fn10588(m, c, 61)
	a = m.M
	b = m.StepsLeft
	if c != aq {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, _consts[34])) = 28
S:
	goto M
T:
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, _consts[33]))
	if u == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar == 0 {
		goto f
	}
	i = u
	L = u
	v = ar
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a3 = Fn10598(m, c, v, K)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto h
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v+K))))
	if a4 != 61 {
		goto h
	}
	w = i
V:
	N = L + 4
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if as != 0 {
		i = w
		L = N
		v = as
		goto U
	}
	if w == N {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
f:
	goto S
Q:
	K = aq - c
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	if a2 == 0 {
		goto T
	}
	goto R
h:
	if i != L {
		goto W
	}
X:
	w = i + 4
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	goto X
Y:
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, _consts[33]))
	if j == 0 {
		k = O
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if av == 0 {
		k = O
		goto i
	}
	aw = av
	P = j
	ax = O
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a7 = Fn10598(m, c, aw, au+1)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		goto aa
	}
	ay = ax + 1
	az = P + 4
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		aw = aA
		P = az
		ax = ay
		goto Z
	}
	k = ay
i:
	Q = k << 2
	aB = Q + 8
	R = *(*int32)(unsafe.Add(a, _consts[35]))
	if R == j {
		goto ab
	}
	m.StepsLeft = b - 1
	S = Fn10607(m, aB)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto j
	}
	T = 0
	if base.B2i32(k == T)|base.B2i32(Q == T) == T {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn10608(m, R)
	a = m.M
	b = m.StepsLeft
	x = S
ae:
	*(*int32)(unsafe.Add(a, _consts[35])) = x
	*(*int32)(unsafe.Add(a, _consts[33])) = x
	aD = x + k<<2
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = aE
	U = aE
k:
	aF = U
	goto K
I:
	au = at - c
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+au))))
	if a5 != 0 {
		goto Y
	}
	goto J
aa:
	*(*int32)(unsafe.Add(a, uint32(P))) = c
	U = 0
	goto k
j:
	m.StepsLeft = b - 1
	Fn10608(m, 0)
	a = m.M
	b = m.StepsLeft
	U = -1
	goto k
ab:
	m.StepsLeft = b - 1
	aC = Fn10610(m, R, aB)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		x = aC
		goto ae
	}
	goto j
ac:
	base.MemoryCopy(m, S, j, Q)
	goto ad
N:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if a9&128 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	bc = Fn4952(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	l = bc
ag:
	*(*int32)(unsafe.Add(a, uint32(aG))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	goto O
af:
	m.StepsLeft = b - 1
	ba = Fn4928(m, 12)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	l = ba
	goto ag
P:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
}
func Fn2952(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, T, g, o, w, U, r, V, W, x, y, X, e, s, Y, Z int32
	var z, aa, ab, p, A, B, C, ac, D, q, ad, ae, h, E, t, F int32
	var G, H, af, j, k, l, I, J, K, L, ag, ah, f, d, n, ai int32
	var u, N, aj, ak, al, O, P, v, am, an, ao, ap, aq, ar, as, Q int32
	var at, au, i, R, S int32
	_ = aq
	c = 0
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(o-5) <= 4294967291 {
		goto i
	}
	r = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V == 6 {
		goto j
	}
	x = 1
	m.StepsLeft = a - 1
	y = Fn689(m, r, x)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto g
	}
	j = r
	k = x
	l = 4
d:
	I = 9
	J = l
	K = j
	L = k
k:
	m.StepsLeft = a - 1
	Fn672(m, I, L, 0, J, K)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	m.G0 = g + 16
	m.StepsLeft = a
	return
b:
	n = -1
	ai = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch ai - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	m.StepsLeft = a - 1
	Fn10340(m, e+16, 5)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	i = 0
c:
	R = i
q:
	if R != 0 {
		goto r
	}
	S = 3
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = S
	goto l
t:
	ah = *(*int32)(unsafe.Add(b, uint32(t)))
	f = ah
	d = h
	goto b
i:
	w = 1
	m.StepsLeft = a - 1
	Fn671(m, w, 4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		I = w
		J = 0
		K = c
		L = c
		goto k
	}
a:
	m.StepsLeft = a
	return
g:
	if o == 1 {
		f = c
		d = c
		goto b
	}
	s = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Y == 4 {
		goto u
	}
	z = 2
	m.StepsLeft = a - 1
	aa = Fn696(m, s, g+12, z)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto h
	}
	j = s
	k = z
	l = 0
	goto d
j:
	W = *(*int32)(unsafe.Add(b, uint32(r)))
	e = W
	goto g
h:
	if uint32(o) < 3 {
		f = c
		d = c
		goto b
	}
	p = l0 + 80
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if A != 6 {
		goto v
	}
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	if D == 0 {
		h = c
		goto f
	}
	q = D
w:
	ad = *(*int32)(unsafe.Add(b, uint32(q)+12))
	m.StepsLeft = a - 1
	ae = Fn10596(m, q+16)
	b = m.M
	a = m.StepsLeft
	if ad == ae {
		h = q
		goto f
	}
	j = p
	k = 3
	l = 17
	goto d
u:
	Z = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = Z
	goto h
f:
	E = 0
	if o != 4 {
		f = E
		d = h
		goto b
	}
	t = l0 + 96
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if F == 6 {
		goto t
	}
	if F == 1 {
		f = E
		d = h
		goto b
	}
	G = 4
	m.StepsLeft = a - 1
	H = Fn689(m, t, G)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H != 0 {
		f = H
		d = h
		goto b
	}
	j = t
	k = G
	l = 5
	goto d
v:
	if A == 1 {
		h = c
		goto f
	}
	B = 3
	m.StepsLeft = a - 1
	C = Fn689(m, p, B)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if C != 0 {
		q = C
		goto w
	}
	j = p
	k = B
	l = 17
	goto d
p:
	Q = *(*int32)(unsafe.Add(b, _consts[37]))
	if Q == 0 {
		i = n
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, e+16, -1)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
o:
	if d != 0 {
		goto x
	}
	O = 0
y:
	P = 0
	m.StepsLeft = a - 1
	v = Fn3160(m, O, 8613439, 8, P, P)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if v == 0 {
		i = n
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	ao = Fn3130(m, v, e+16, an)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn3120(m, v, 3)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if ao == as {
		goto e
	}
	i = n
	goto c
n:
	m.StepsLeft = a - 1
	Fn4474(m, 8528197, 0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = -1
	goto q
m:
	if d == 0 {
		i = n
		goto c
	}
	u = 16
	if f != 0 {
		goto z
	}
	N = 0
A:
	m.StepsLeft = a - 1
	aj = Fn2799(m, d+u, 8561229, e+u, N, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	i = n
	goto c
z:
	N = f + u
	goto A
x:
	O = d + 16
	goto y
r:
	S = 2
	goto s
}
func Fn2966(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, F, d, r, G, s, H, i, I, t, u, J, v, j, w, K int32
	var L, l, n, o, p, N, g, O, P, x, Q, y, R, S, c, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, e, q int32
	var z, ay, A, B, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, C, aO, aP, aQ, h, aR, aS, aT, aU, aV, aW, aX, D int32
	var aY, E, aZ, a0, a1, f, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be int64
	_, _, _, _, _, _, _, _, _ = ae, at, aA, aF, aM, aP, aU, a3, a5
	k = 0
	F = m.G0
	d = F - 176
	m.G0 = d
	r = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != r {
		goto g
	}
	i = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 6 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		j = v
		goto e
	}
	g = 0
i:
	m.StepsLeft = b - 1
	O = Fn1317(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto j
	}
	y = 0
	base.MemoryFill(m, d, y, int32(40))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if R&64 == y {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	c = d + 40
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	V = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	X = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	Z = 12622576
	a8 = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = a8
	a9 = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = a9
	m.StepsLeft = b - 1
	Fn414(m, Z, 4)
	a = m.M
	b = m.StepsLeft
	ba = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ba
	aa = 12622612
	bb = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bb
	m.StepsLeft = b - 1
	Fn414(m, aa, 8)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ab
	bc = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bd
	m.StepsLeft = b - 1
	Fn531(m)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ad
	ae = 12715468
	be = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(be, int64(32))
	af = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = al
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = am
	an = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ao
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	ap = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ap
	m.StepsLeft = b - 1
	aq = Fn645(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		goto m
	}
	ax = m.G0
	e = ax - 16
	m.G0 = e
	q = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	z = Fn653(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	A = z - 392
	switch A {
	case 0, 1:
		f = q
		goto b
	case 2, 3, 4, 6:
		goto o
	case 5:
		goto p
	case 7:
		goto q
	default:
	}
	if z == 0 {
		goto r
	}
o:
	h = 0
	aR = *(*int32)(unsafe.Add(a, _consts[39]))
	aS = *(*int32)(unsafe.Add(a, _consts[38]))
	aT = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, aR, aS)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if uint32(A) < 6 {
		f = h
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aW != 6 {
		f = h
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aX == 0 {
		f = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aY - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		f = h
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4930(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	q = f
	goto n
c:
	m.G0 = d + 176
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn672(m, n, o, 0, p, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
g:
	s = 1
	m.StepsLeft = b - 1
	Fn671(m, s, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		l = k
		n = r
		o = k
		p = k
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	w = 16
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	L = Fn10596(m, j+w)
	a = m.M
	b = m.StepsLeft
	if K == L {
		g = j
		goto i
	}
	l = i
	n = 9
	o = 1
	p = w
	goto d
h:
	t = 1
	m.StepsLeft = b - 1
	u = Fn689(m, i, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 0 {
		j = u
		goto e
	}
	l = i
	n = 9
	o = t
	p = 16
	goto d
j:
	x = 0
	m.StepsLeft = b - 1
	Fn4470(m, x, 8471693, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	goto l
m:
	m.StepsLeft = b - 1
	Fn638(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn1312(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn555(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aw = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	goto c
s:
	m.StepsLeft = b - 1
	Fn638(m, d+40)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn1316(m, l1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a5 = Fn1315(m)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn555(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	m.G0 = e + 16
	goto s
q:
	aC = *(*int32)(unsafe.Add(a, _consts[39]))
	aD = *(*int32)(unsafe.Add(a, _consts[38]))
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn653(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 397 {
		goto t
	}
f:
	C = 1
	aO = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, 8761975, C)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	f = C
	goto b
p:
	B = 1
	if q != 0 {
		f = B
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, 8724185, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = B
	goto b
t:
	aJ = *(*int32)(unsafe.Add(a, _consts[39]))
	aK = *(*int32)(unsafe.Add(a, _consts[38]))
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, aJ, aK)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3092(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, S, i, q, T, j, U, r, s, V, t, k, u, W, X, v int32
	var l, w, Y, x, y, Z, z, n, aa, ab, A, B, C, D, E, d int32
	var e, f, g, ac, o, F, ad, ae, af, ag, G, H, ah, c, I, h int32
	var ai, J, aj, K, ak, al, am, an, L, N, ao, O, P, ap, aq, ar int32
	var Q, as, at, au, av, aw, R, ax int32
	p = 0
	S = m.G0
	i = S - 16
	m.G0 = i
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q&-2 != 2 {
		goto h
	}
	j = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if U != 6 {
		goto i
	}
	t = *(*int32)(unsafe.Add(b, uint32(j)))
	if t != 0 {
		k = t
		goto e
	}
	v = 0
j:
	l = l0 - -64
	w = 16
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Y != 6 {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(l)))
	if z != 0 {
		n = z
		goto f
	}
	A = 0
l:
	B = 0
	if q == 2 {
		o = B
		goto d
	}
	C = l0 + 80
	D = 9
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if E == D {
		goto m
	}
	if E == 1 {
		o = B
		goto d
	}
	d = C
	e = 15
	f = D
	g = 3
b:
	m.StepsLeft = a - 1
	Fn672(m, f, g, 0, e, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = i + 16
	m.StepsLeft = a
	return
d:
	F = v + 16
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, _consts[53]))
	if G != 0 {
		c = G
		goto g
	}
	m.StepsLeft = a - 1
	H = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[53])) = H
	c = H
g:
	I = 0
	m.StepsLeft = a - 1
	h = Fn3155(m, F, I, I)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h != 0 {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn3051(m, c)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn10345(m, K, 2, 8470648, K)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
h:
	m.StepsLeft = a - 1
	Fn671(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		d = p
		e = p
		f = 1
		g = p
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	u = 16
	W = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	X = Fn10596(m, k+u)
	b = m.M
	a = m.StepsLeft
	if W == X {
		v = k
		goto j
	}
	d = j
	e = u
	f = 9
	g = 1
	goto b
i:
	r = 1
	m.StepsLeft = a - 1
	s = Fn689(m, j, r)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s != 0 {
		k = s
		goto e
	}
	d = j
	e = 16
	f = 9
	g = r
	goto b
f:
	aa = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	ab = Fn10596(m, n+16)
	b = m.M
	a = m.StepsLeft
	if aa == ab {
		A = n
		goto l
	}
	d = l
	e = w
	f = 9
	g = 2
	goto b
k:
	x = 2
	m.StepsLeft = a - 1
	y = Fn689(m, l, x)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y != 0 {
		n = y
		goto f
	}
	d = l
	e = w
	f = 9
	g = x
	goto b
m:
	o = C
	goto d
n:
	ae = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	af = Fn85(m, o, 8403716, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
	goto g
q:
	al = *(*int32)(unsafe.Add(b, uint32(J)+28))
	if al == 0 {
		goto r
	}
	O = A + 16
	P = 0
	m.StepsLeft = a - 1
	ap = Fn3155(m, O, P, P)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != h {
		goto s
	}
	at = *(*int32)(unsafe.Add(b, uint32(h)))
	au = *(*int32)(unsafe.Add(b, uint32(at)+28))
	m.StepsLeft = a - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, F, O, 8, c)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto t
	}
	R = 2
u:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = R
	m.StepsLeft = a - 1
	Fn3051(m, c)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
o:
	J = *(*int32)(unsafe.Add(b, uint32(h)))
	if J != 0 {
		goto q
	}
	goto p
r:
	m.StepsLeft = a - 1
	Fn3051(m, c)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(h)))
	L = *(*int32)(unsafe.Add(b, uint32(an)+20))
	if L != 0 {
		goto v
	}
	N = 8565952
w:
	*(*int32)(unsafe.Add(b, uint32(i))) = N
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8527433, i)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
v:
	N = L
	goto w
s:
	m.StepsLeft = a - 1
	Fn3051(m, c)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn10345(m, Q, 2, 8449341, Q)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
t:
	R = 3
	goto u
}
func Fn3240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, N, y, at, e, z, A, l, B, au, av, aw, ax, O, ay, i int32
	var az, aA, aB, aC, aD, aE, n, aF, aG, P, aH, Q, R, aI, S, aJ int32
	var f, aK, o, aL, T, U, C, D, V, W, aM, aN, X, p, Y, q int32
	var Z, r, aO, aP, aa, aQ, ab, ac, aR, ad, aS, g, aT, s, aU, ae int32
	var af, E, F, ag, ah, aV, aW, ai, t, aj, u, ak, G, k, aX, aY int32
	var aZ, a0, j, H, a1, a2, I, a3, a4, a5, J, h, a6, v, a7, al int32
	var am, K, L, an, ao, a8, a9, ap, w, aq, x, ar, as, ba, bb, bc int32
	var bd, be, bf, c int32
	d = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if N == 10 {
		goto o
	}
	e = l1
	z = N
	A = 0
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if int32(uint32(l)>>(uint(z)%32))&1 != 0 {
		c = d
		goto a
	}
	if base.B2i32(l&29360128 == 0)|base.B2i32(z&255 != 8) != 0 {
		goto c
	}
	if l&4194304 != 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aO&32 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ad = Fn3216(m, r, 388)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if ad == 0 {
		goto c
	}
	g = ad
j:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if s == g {
		c = d
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aU&1 != 0 {
		goto s
	}
	ai = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(t == g)
	if t == g {
		u = aj
		goto e
	}
	if t != 0 {
		ai = t
		goto t
	}
	u = aj
e:
	ak = u
u:
	if ak != 0 {
		c = d
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G&4096 != 0 {
		goto v
	}
w:
	if G&32768 == 0 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aZ != 8 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[28]))
	j = a0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if a1 == 8 {
		goto y
	}
	if H != 0 {
		J = H
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 0 {
		goto z
	}
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	j = a5
	goto x
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	e = y + 8
	z = at
	A = y
	goto p
a:
	m.StepsLeft = b
	return c
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&524288 != 0 {
		goto B
	}
	O = B + 4
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	i = O
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O+ay<<3) <= uint32(i) {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if az&8 != 0 {
		goto D
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aF&32 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	S = Fn3216(m, n, 388)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if S == 0 {
		goto g
	}
	f = S
l:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if o == f {
		c = d
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aL&1 != 0 {
		goto F
	}
	X = o
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(p == f)
	if p == f {
		q = Y
		goto h
	}
	if p != 0 {
		X = p
		goto G
	}
	q = Y
h:
	Z = q
H:
	if Z != 0 {
		c = d
		goto a
	}
g:
	i = i + 8
	goto C
B:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	m.StepsLeft = b - 1
	aw = Fn3241(m, B, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		m.StepsLeft = b
		return aw
	}
b:
	m.StepsLeft = b
	return 0
D:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	m.StepsLeft = b - 1
	aD = Fn3241(m, aA, aC)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		goto g
	}
	c = d
	goto a
E:
	aG = *(*int32)(unsafe.Add(a, _consts[55]))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(int32(uint32(P-1)>>2)) < uint32(aG) {
		goto I
	}
J:
	m.StepsLeft = b - 1
	R = Fn3209(m, n, 0, 128)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if R != 0 {
		f = R
		goto l
	}
	goto g
I:
	aH = *(*int32)(unsafe.Add(a, _consts[56]))
	Q = *(*int32)(unsafe.Add(a, uint32(aH+P)))
	if Q != 0 {
		f = Q
		goto l
	}
	goto J
F:
	T = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if T == 0 {
		goto K
	}
	U = T + 1
	C = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = U - 1
	V = 0
	W = base.B2i32(D != V)
	if D == V {
		q = W
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+288))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+C)))
	if aN != f {
		U = D
		C = C + 4
		goto L
	}
	q = W
	goto h
K:
	Z = 0
	goto H
r:
	aP = *(*int32)(unsafe.Add(a, _consts[55]))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(int32(uint32(aa-1)>>2)) < uint32(aP) {
		goto M
	}
N:
	m.StepsLeft = b - 1
	ac = Fn3209(m, r, 0, 128)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if ac != 0 {
		g = ac
		goto j
	}
	goto c
M:
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	ab = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	if ab != 0 {
		g = ab
		goto j
	}
	goto N
s:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if ae == 0 {
		goto O
	}
	af = ae + 1
	E = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = af - 1
	ag = 0
	ah = base.B2i32(F != ag)
	if F == ag {
		u = ah
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+288))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+E)))
	if aW != g {
		af = F
		E = E + 4
		goto P
	}
	u = ah
	goto e
O:
	ak = 0
	goto u
v:
	k = 0
	m.StepsLeft = b - 1
	aX = Fn769(m, e, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX != 0 {
		c = d
		goto a
	}
	goto w
d:
	if A != 0 {
		goto Q
	}
m:
	bb = *(*int32)(unsafe.Add(a, _consts[28]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	be = Fn3229(m, G, e, int32(uint32(bd)>>31), 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	c = be
	goto a
n:
	if h == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if v == h {
		c = d
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a7&1 != 0 {
		goto R
	}
	ap = v
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aq = base.B2i32(w == h)
	if w == h {
		x = aq
		goto i
	}
	if w != 0 {
		ap = w
		goto S
	}
	x = aq
i:
	ar = x
T:
	if ar != 0 {
		c = d
		goto a
	}
	goto d
k:
	h = 0
	goto n
U:
	h = J
	goto n
f:
	goto U
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = a2
	goto f
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a3 != 1 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if a4 != 0 {
		J = 0
		goto f
	}
	goto A
R:
	al = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if al == 0 {
		goto V
	}
	am = al + 1
	K = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = am - 1
	an = 0
	ao = base.B2i32(L != an)
	if L == an {
		x = ao
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+288))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+K)))
	if a9 != h {
		am = L
		K = K + 4
		goto W
	}
	x = ao
	goto i
V:
	ar = 0
	goto T
Q:
	as = 0
	ba = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if ba == as {
		goto m
	}
	c = as
	goto a
	goto m
}
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3718(m, l1)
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
	Fn4565(m, l0)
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
	Fn3261(m, l1)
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
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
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
	J = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn4464(m, 8192, 8599244, 0)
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
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn3263(m, l3)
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
	u = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn4656(m, c)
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
	Fn4656(m, c)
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
	Fn4657(m, c)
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
func Fn3481(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3460(m)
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
	v = Fn4533(m, g)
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
	h = Fn4551(m, l, Z)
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
	Fn3469(m)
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
	Fn3458(m, e, 0, A, l1, l0)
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
	Fn4369(m, e)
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
	I = Fn3267(m, t)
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
	f = Fn4505(m)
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
	Fn3252(m)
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
	Fn4565(m, f)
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
	Fn3260(m)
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
func Fn3497(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, w, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 12715888
o:
	m.StepsLeft = b - 1
	Fn3488(m, d, y, l1, l0)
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
	e = 12715888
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
	Fn4646(m, au)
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
	Fn3270(m, n, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		f = 12715888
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
	Fn4930(m, c)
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
	j = Fn4668(m, i)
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
	Fn3270(m, s, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	i = 12715888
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
func Fn3518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, p, G, H, I, q, J, r, s, t, u, K, L, N, O int32
	var d, v, w, x, y, P, Q, f, R, S, T, U, V, j, W, z int32
	var X, Y, Z, aa, A, ab, k, ac, e, ad, ae, i, l, af, B, ag int32
	var g, ah, n, ai, aj, o, C, ak, h, al, D, am, an, ao, ap, E int32
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if G != 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch H {
	case 0:
		goto i
	case 1:
		goto e
	default:
	}
c:
	t = c + 12
	m.StepsLeft = b - 1
	u = Fn3268(m, t, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		d = u
		v = t
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 != 0 {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = O
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return E
f:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if P == 0 {
		goto m
	}
	f = y
n:
	R = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if R&33554431 != 0 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if U == 0 {
		e = d
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V == 10 {
		goto p
	}
	k = d
q:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	e = k
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 10 {
		goto r
	}
	i = f
s:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if B&65280 == 0 {
		g = e
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag + 1
	g = e
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + aj
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if C&65280 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	D = al - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D == 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if an&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = ap + 56
	goto l
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = J + p
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if s == 0 {
		goto c
	}
	d = s
	v = r + 8
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = 1
	if uint32(q) < uint32(I&15-q) {
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto k
m:
	m.StepsLeft = b - 1
	Fn3270(m, x, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 12715888
	goto n
o:
	m.StepsLeft = b - 1
	S = Fn3489(m, w, d, f, c+8, 1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = S
	goto d
p:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if W != 0 {
		goto u
	}
	A = j + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if ab == 0 {
		e = A
		goto g
	}
	k = A
	goto q
u:
	z = 8
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.StepsLeft = b - 1
	Z = Fn3273(m, d, f, z, int32(uint32(Y)>>31), c+z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = Z
	goto d
r:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	i = ae + 8
	goto s
t:
	m.StepsLeft = b - 1
	Fn4646(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, p, F, G, H, I, c, J, K, i, L, q, N, r, O int32
	var P, Q, R, h, j, S, s, t, T, u, U, V, W, k, v, w int32
	var X, d, x, y, Y, Z, e, aa, ab, z, ac, l, ad, A, ae, B int32
	var af, ag, ah, n, f, ai, aj, ak, C, al, am, D, an, o int32
	var ao, ap, aq int64
	E = m.G0
	g = E - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = l0 + 4
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3289(m, p, G, g+12, H+I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(j) <= 12 {
		goto h
	}
	s = j - 1
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(t) <= uint32(s) {
		goto i
	}
	u = s
j:
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+u*20)+11)))
	if V&6 == 0 {
		goto c
	}
k:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + W
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if v == 12 {
		goto l
	}
	d = k
	x = v
m:
	if x&255 == 10 {
		goto n
	}
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	z = e
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ad == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ae - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	o = l1 + 28
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = Q
	goto e
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ah
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ai == 10 {
		goto p
	}
	aq = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = f
b:
	o = l1 + 28
	goto e
h:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if int32(uint32(S)>>(uint(j<<1)%32))&192 != 0 {
		goto k
	}
	goto c
i:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if T&64 == 0 {
		goto c
	}
	u = t
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	d = w
	x = X
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	z = Z
	goto o
p:
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ak - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C == 0 {
		goto q
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if am == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
	goto b
q:
	m.StepsLeft = b - 1
	Fn4974(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, r, s, G, H, k, I, J, K, L, t, N, f, O, P int32
	var u, Q, R, c, S, h, T, U, V, W, l, X, d, g, Y, v int32
	var w, n, Z, aa, x, ab, ac, o, i, ad, y, ae, af, z, A, B int32
	var p, ag, q, ah, ai, e, C, D, aj, j, ak int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(E+F)))
	if r == 0 {
		goto f
	}
	t = r
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + N
	m.StepsLeft = b - 1
	O = Fn718(m, f, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if T != 60 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 56
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.StepsLeft = b
	return l1 + 28
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w != 2 {
		o = w
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 != 0 {
		goto j
	}
	x = n
k:
	if x != 0 {
		o = 2
		goto e
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	o = ac
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = i + ad + 3
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 1 {
		goto l
	}
	B = y
m:
	p = B << 4
	ag = *(*int32)(unsafe.Add(a, _consts[58]))
	q = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(ag-q) < uint32(p) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = q + p
	e = q
	C = 2097928
o:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
	j = e
	goto b
p:
	l = h<<4 + 48
	X = *(*int32)(unsafe.Add(a, _consts[58]))
	d = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(X-d) < uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = d + l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10373136
	j = d
	goto b
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return W
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	k = Fn3219(m, G, H, 512)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(K+L))) = k
	t = k
	goto g
a:
	m.StepsLeft = b
	return 0
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto c
d:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if V == 0 {
		goto p
	}
	goto c
q:
	m.StepsLeft = b - 1
	g = Fn3225(m, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10373136
	j = g
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+n)))
	x = aa
	goto k
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(z) < uint32(i) {
		goto s
	}
	A = i
t:
	B = af + y - A
	goto m
s:
	A = z
	goto t
n:
	m.StepsLeft = b - 1
	ah = Fn3225(m, p)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = ah
	C = 2360072
	goto o
}
func Fn3764(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3760(m, L, I, l1, l0)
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
	Fn4646(m, aX)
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
	aw = Fn3265(m, e, h, d, l0)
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
	g = 12715888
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
	aF = Fn10583(m, r+16, c+16, V)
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
	Fn3256(m, c)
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
	aA = Fn4485(m, c)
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
	Fn3254(m, F)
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
func Fn3770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, F, G, H, I, p, J, h, K, L, i, N, O, q, d int32
	var r, P, Q, R, c, S, T, U, s, V, W, t, u, v, X, j int32
	var w, Y, f, Z, x, aa, ab, e, y, ac, ad, k, l, ae, z, af int32
	var ag, n, ah, A, ai, B, aj, ak, al, o, am, C, an, D, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F != 8 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if i != 0 {
		q = i
		d = i
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ah == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ai - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if am == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	D = an - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn665(m, g, l0+G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	r = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, q, r, r, l0+P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+W != c {
		goto j
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab != 10 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if z&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	q = L
	d = 0
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto g
	}
	if t&255 == 10 {
		goto l
	}
	j = c
m:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
	f = j
g:
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(x))) = ar
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if X == 0 {
		f = v
		goto g
	}
	j = v
	goto m
k:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, g, J, o, p, K, L, q, N, O, r, s, t, u, P, Q int32
	var h, v, R, i, S, T, w, d, x, U, V, W, c, X, Y, Z int32
	var y, aa, ab, z, A, B, ac, j, C, ad, f, ae, D, af, ag, e int32
	var E, ah, ai, k, l, aj, F, ak, al, n, am, G, an, H, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if J != 8 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if u != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3270(m, s, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	h = 12715888
	v = Q
i:
	if v&255 == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if i != 0 {
		w = i
		d = i
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	H = an - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if K != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3270(m, o, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 12715888
l:
	m.StepsLeft = b - 1
	Fn665(m, g, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
	goto b
k:
	q = p
	goto l
a:
	m.StepsLeft = b
	return 0
d:
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(r)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	c = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, w, x, x, l0+U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	y = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ab != c {
		goto m
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = E - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if F&65280 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
	goto b
h:
	h = t
	v = u
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	w = R
	d = 0
	goto d
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&65280 == 0 {
		f = c
		goto f
	}
	if z&255 == 10 {
		goto o
	}
	j = c
p:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
	f = j
f:
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(D))) = ar
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = A + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A)+17)))
	if ac == 0 {
		f = B
		goto f
	}
	j = B
	goto p
n:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3776(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn665(m, t, l0+L)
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
	Fn4646(m, ao)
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
	i = Fn4668(m, h)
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
	Fn3264(m, l0)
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
	Fn4930(m, d)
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
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, f, n, o, p, q, r, s, t, P, u, v, Q, R, w, S int32
	var T, x, y, z, A, B, U, V, h, C, W, i, X, Y, d, D int32
	var E, Z, aa, ab, c, ac, ad, ae, F, af, ag, G, H, I, ah, j int32
	var J, ai, g, aj, K, ak, al, e, L, am, an, k, l, ao, N, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + O
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch n - 8 {
	case 0:
		x = f
		goto d
	default:
		s = n
		t = f
	case 2:
		goto g
	}
h:
	if s == 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Q != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3270(m, u, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 12715888
l:
	m.StepsLeft = b - 1
	Fn665(m, t, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 1
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
d:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3270(m, z, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	h = 12715888
	C = V
n:
	if C&255 == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if i != 0 {
		d = i
		D = i
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = 8
	q = o + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if r == p {
		x = q
		goto d
	}
	s = r
	t = q
	goto h
i:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	w = v
	goto l
e:
	E = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	m.StepsLeft = b - 1
	c = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, y, D, E, E, l0+Z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ag != c {
		goto p
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if N&65280 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
	goto b
m:
	h = A
	C = B
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	D = W
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G&65280 == 0 {
		g = c
		goto f
	}
	if G&255 == 10 {
		goto r
	}
	j = c
s:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	g = j
f:
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(K))) = ar
	goto b
r:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if ah == 0 {
		g = I
		goto f
	}
	j = I
	goto s
q:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3813(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, l, E, F, g, s, t, G, H, h, I, c, J, u int32
	var K, v, j, L, N, w, O, e, n, P, Q, o, R, S, T, f int32
	var U, V, k, W, X, Y, Z, aa, x, ab, ac, y, ad, ae, af, z int32
	var ag, p, ah, A, ai, i, aj, q, r, ak, B, al, am, an int32
	var ao int64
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
	g = l
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if G == 0 {
		goto j
	}
	h = t
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch J - 8 {
	case 0:
		v = g
		goto d
	default:
	case 2:
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn3488(m, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if ag == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	if A != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj != 12 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	if B&65280 == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
f:
	m.StepsLeft = b - 1
	Fn4646(m, p)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return an + 28
h:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	g = F
	goto i
j:
	m.StepsLeft = b - 1
	Fn3270(m, s, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = 12715888
		goto k
	}
a:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if L == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	w = Fn4671(m, h)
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
	o = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 2, d)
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
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
l:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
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
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	n = N
	goto o
p:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	f = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 2, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == f {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ao = *(*int64)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(f))) = ao
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3814(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, N, 2, f)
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
	an = Fn10583(m, l+16, j+16, J)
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
	Fn3236(m, e, 8395837)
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
	B = *(*int32)(unsafe.Add(a, _consts[60]))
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
	aa = Fn4392(m, Z, p)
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
	V = Fn3199(m)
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
	Fn3234(m, e)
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
	F = Fn4533(m, E)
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
	i = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, N, 2, f, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if c == i {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn4974(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, l, F, G, h, s, t, H, I, i, J, c, K, u int32
	var L, v, j, N, O, w, P, e, n, Q, R, o, S, T, U, f int32
	var V, W, k, X, Y, Z, aa, x, y, ab, ac, z, ad, ae, A, af int32
	var p, ag, B, ah, g, ai, q, r, aj, C, ak, al, am int32
	var an int64
	D = m.G0
	d = D - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F == 12 {
		goto h
	}
	h = l
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if H == 0 {
		goto j
	}
	i = t
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch K - 8 {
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
	A = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if af == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	B = ag - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if C&65280 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
f:
	m.StepsLeft = b - 1
	Fn4646(m, p)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return am + 28
h:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	h = G
	goto i
j:
	m.StepsLeft = b - 1
	Fn3270(m, s, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = 12715888
		goto k
	}
b:
	m.StepsLeft = b
	return 0
a:
	if e == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	z = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if N == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	w = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = w
	n = w
p:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	m.StepsLeft = b - 1
	o = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 5, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if o == 0 {
		goto q
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x == 15 {
		goto n
	}
	if x != 0 {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if L != 8 {
		goto m
	}
	v = u + 8
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
o:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	e = 0
	n = O
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	f = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 5, d, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if c == f {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	if aa == 0 {
		y = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if W != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X != 1 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, z, d, R, S, T, f, U, o, g, V, e, A, B, W int32
	var p, X, Y, Z, aa, ab, q, ac, r, ad, C, ae, af, ag, ah, h int32
	var D, ai, aj, E, F, ak, s, j, t, G, al, H, u, I, k, l int32
	var am, J, an, ao, K, v, L, w, x, N, ap, aq, y, ar, as, at int32
	var i, au, av, n, aw, ax, ay, az, O, P, aA int32
	var aB int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + Q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = S + T
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if R == U {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+36))
	m.StepsLeft = b - 1
	y = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, N, 5, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if y == 0 {
		goto j
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if O == 15 {
		goto k
	}
	if O != 0 {
		P = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA + 28
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= o {
		goto l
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
		goto m
	}
	s = h
n:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(G|al)<<2)))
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
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(am != G) != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J != an {
		goto g
	}
	m.StepsLeft = b - 1
	ao = Fn10583(m, l+16, j+16, J)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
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
		goto o
	}
	w = v
f:
	x = w
p:
	if x == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto a
l:
	g = o + d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if V == 0 {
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
		goto q
	}
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac == 8 {
		goto s
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if af&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3236(m, e, 8395837)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
q:
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	if B == 0 {
		goto v
	}
	p = B
w:
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p == X {
		goto x
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if Y&8 == 0 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m.StepsLeft = b - 1
	ab = Fn4392(m, aa, p)
	a = m.M
	b = m.StepsLeft
	q = ab
h:
	if q != 0 {
		goto a
	}
	goto r
v:
	m.StepsLeft = b - 1
	W = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	p = W
	goto w
x:
	q = 1
	goto h
y:
	q = 0
	goto h
s:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if C&65280 == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
	goto a
t:
	m.StepsLeft = b - 1
	Fn3234(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto u
	}
b:
	m.StepsLeft = b
	return 0
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ai&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D - 1
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	E = aj
A:
	m.StepsLeft = b - 1
	F = Fn4533(m, E)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	s = F
	goto n
z:
	E = h
	goto A
e:
	x = 0
	goto p
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto a
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	m.StepsLeft = b - 1
	i = m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, N, 5, f, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if c == i {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	if az == 0 {
		P = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if av != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if aw != 1 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(n)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(i))) = aB
	m.StepsLeft = b - 1
	Fn4974(m, n)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, S, e, T, U, r, s, V, t, j, W, X, Y, Z, u int32
	var g, aa, ab, k, ac, v, ad, w, ae, af, l, x, ag, y, ah, ai int32
	var aj, n, ak, z, al, A, am, an, ao, c, B, ap, h, aq, C, D int32
	var E, i, f, F, ar, G, as, at, au, av, o, aw, H, ax, I, ay int32
	var az, aA, J, aB, aC, p, aD, K, aE, L, aF, aG, aH, aI, N, aJ int32
	var q, aK, O, aL, P, aM, aN, aO, aP, Q int32
	R = m.G0
	d = R - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T != 8 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if y == 0 {
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if c == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&1 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == aq {
		goto c
	}
	if B&4 == 0 {
		goto l
	}
m:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4426(m, c, at, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aw == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ax - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = aP
n:
	m.G0 = d + 32
	m.StepsLeft = b
	return Q
j:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r == 10 {
		goto o
	}
	t = e
	j = r
p:
	switch j {
	case 0:
		u = 8510066
		goto f
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	Z = Fn667(m, j)
	a = m.M
	b = m.StepsLeft
	g = Z
d:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	m.StepsLeft = b - 1
	Fn4472(m, 8498114, d+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ac == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	j = V
	goto p
f:
	g = u
	goto d
r:
	u = 8535465
	goto f
q:
	g = 8542427
	goto d
s:
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g = Y + 16
	goto d
a:
	m.StepsLeft = b
	return 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8622442, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ak == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	A = al - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
c:
	m.StepsLeft = b - 1
	J = m.T0[y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if J == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + aI
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(N))) = J
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aK == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aL - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = aO + 28
	goto n
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C != 0 {
		goto u
	}
	D = c
v:
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = E
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto x
	}
	if h != i {
		goto y
	}
	G = 1
z:
	if G != 0 {
		goto c
	}
	goto m
u:
	D = C
	goto v
y:
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = as
	goto w
x:
	f = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 0
	if base.B2i32(f == F)|base.B2i32(E == f) != 0 {
		G = base.B2i32(f != F)
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = ar
	goto A
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aD == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aE - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 0
	goto b
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, x, y, e, z, n, A, o, B, C, D, E, g, F, G int32
	var p, i, H, I, d, J, K, h, L, N, O, j, P, q, Q, r int32
	var R, S, T, s, U, V, f, W, X, t, Y, u, k, Z, v, aa int32
	var w, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj int64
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
	Fn4464(m, 8, 8567139, 0)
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
	Fn4646(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn3932(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.StepsLeft = b
	return ae
d:
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567139, 0)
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
	g = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
		ah = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = ah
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
	Fn4646(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
i:
	ag = *(*int64)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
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
	Fn4646(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	h = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149697
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T == 10 {
		goto l
	}
	m.StepsLeft = b - 1
	f = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149698
	aj = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aj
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
func Fn3947(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3938(m, x, P)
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
	Fn3282(m, c)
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
	ar = *(*int32)(unsafe.Add(a, _consts[58]))
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(ar-p) < uint32(o) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = p + o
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
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	if O != 0 {
		goto b
	}
	x = 12715888
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(z+4)))
	d = U
	goto c
l:
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3257(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+l)))
	B = aj
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	D = i
	n = 0
	goto p
q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+60))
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
	as = Fn3225(m, o)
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
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4470(m, Q, 8526454, Q)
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
	k = Fn3219(m, T, U, 512)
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
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn3282(m, c)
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
	au = *(*int32)(unsafe.Add(a, _consts[58]))
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(au-t) < uint32(s) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = t + s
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
	ac = Fn4429(m, d, y, 0)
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
	z = *(*int32)(unsafe.Add(a, uint32(d)+260))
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
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3257(m, d, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+o)))
	A = aj
	goto p
i:
	m.StepsLeft = b - 1
	Fn3258(m, c)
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
	D = *(*int32)(unsafe.Add(a, uint32(f)+272))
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
	ao = *(*int32)(unsafe.Add(a, uint32(f)+288))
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
	at = *(*int32)(unsafe.Add(a, uint32(c)+60))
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
	av = Fn3225(m, s)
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
func Fn3955(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, k, V, v, W, X, l, Y, w, Z, x, aa, ab, y, ac, d int32
	var z, ad, ae, af, ag, c, ah, ai, aj, ak, n, al, A, am, B, an int32
	var ao, ap, o, aq, ar, C, as, at, p, au, D, av, E, aw, ax, ay int32
	var az, F, G, f, aA, H, I, q, r, J, K, aB, aC, L, g, N int32
	var h, O, aD, s, i, j, aE, P, aF, aG, Q, R, S, t, aH, u int32
	var aI, aJ, e, T, aK, aL, aM int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if V != 6 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn4429(m, d, y, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
j:
	if c == 0 {
		goto k
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 2 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o&1 != 0 {
		goto l
	}
	C = o
m:
	if C != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if au == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	E = av - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&16 != 0 {
		s = d
		i = 0
		goto f
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if az != 8 {
		goto g
	}
	F = 776
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if d == f {
		goto n
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aA&1 != 0 {
		goto o
	}
	L = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(g == d)
	if g == d {
		h = N
		goto c
	}
	if g != 0 {
		L = g
		goto p
	}
	h = N
c:
	O = h
q:
	if O == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = aD
	i = F
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = j + aE + 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF != 1 {
		goto r
	}
	S = P
s:
	t = S << 4
	aH = *(*int32)(unsafe.Add(a, _consts[58]))
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(aH-u) < uint32(t) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = u + t
	e = u
	T = i
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aM
h:
	v = 0
	m.StepsLeft = b - 1
	Fn4470(m, v, 8526454, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	ad = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto j
k:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if ah == 0 {
		goto v
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	B = am - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
v:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3257(m, d, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto w
l:
	aq = *(*int32)(unsafe.Add(a, _consts[56]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+o)))
	C = ar
	goto m
g:
	m.StepsLeft = b - 1
	Fn3258(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
n:
	s = G
	i = F
	goto f
o:
	H = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if H == 0 {
		goto x
	}
	I = H + 1
	q = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = I - 1
	J = 0
	K = base.B2i32(r != J)
	if r == J {
		h = K
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+q)))
	if aC != d {
		I = r
		q = q + 4
		goto y
	}
	h = K
	goto c
x:
	O = 0
	goto q
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(Q) < uint32(j) {
		goto z
	}
	R = j
A:
	S = aG + P - R
	goto s
z:
	R = Q
	goto A
t:
	m.StepsLeft = b - 1
	aI = Fn3225(m, t)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = aI
	T = i | 262144
	goto u
}
func Fn4134(m *base.Module, l0 int32, l1 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(af*24) <= uint32(G) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[62]))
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
	ak = 12716056
	y = *(*int32)(unsafe.Add(a, _consts[62]))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, _consts[63]))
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
	ao = Fn10583(m, n+16, c+16, Q)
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
	aw = *(*int32)(unsafe.Add(a, _consts[62]))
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
	g = Fn4954(m)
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
	C = Fn4539(m, 12716056, c, 12715888)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		ar = *(*int32)(unsafe.Add(a, uint32(r)))
		as = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn4630(m, Y)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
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
func Fn4149(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(S))) = 10397548
c:
	m.StepsLeft = b
	return l1 + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	c = Fn4508(m, d)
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
	Fn4514(m, c)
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
	ad = *(*int32)(unsafe.Add(a, uint32(E)+60))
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
func Fn4345(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4630(m, g)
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
	ak = Fn3293(m, l0, F)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if J != 1 {
		v = y
		goto d
	}
	F = y
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = l1 + L
	N = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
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
	Fn3274(m, e, c, 8, int32(uint32(U)>>31))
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
	Fn4646(m, g)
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
func Fn4492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[65]))
	aj = *(*int32)(unsafe.Add(a, _consts[66]))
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
	f = Fn4928(m, l1&-8+24)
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
	ao = Fn4539(m, 12714056, f, h)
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
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, A, B, c, C, D, E, F, G, e, H, I, J, K, L int32
	var N, O, g, P, Q, l, R, S, T, U, V, W, n, o, p, f int32
	var X, q, Y, Z, aa, r, s, ab, t, u, v, w, h, i, x, y int32
	var z, ac, d, ad, ae, af int32
	_, _, _, _, _ = A, D, F, R, V
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 != 0 {
		goto g
	}
	if j&8 != 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T) < uint32(U) {
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n * 24
	f = o + p
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = (X | l1) << 2
	Y = *(*int32)(unsafe.Add(a, uint32(o+q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Z+q))) = p
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa <= l1 {
		goto i
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	m.StepsLeft = b
	return d
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = l1 << 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(v) {
		goto d
	}
	w = v << 4
	h = u - w
	i = t + w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	x = 16
	h = h - x
	i = i + x
	goto l
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(k) {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(C) <= uint32(int32(uint32(c)>>1)) {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn4511(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	A = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	if uint32(c) <= uint32(k) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	F = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto o
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto p
	}
	m.StepsLeft = b - 1
	R = Fn4517(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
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
	N = Fn4978(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
f:
	P = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = g - Q<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(l-8))) = -1
	goto c
q:
	m.StepsLeft = b - 1
	I = Fn4928(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = I
	goto f
r:
	m.StepsLeft = b - 1
	K = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto f
i:
	r = l1 + 1
	if r < l1 {
		goto s
	}
	s = r
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	goto j
s:
	s = 2147483647
	goto t
d:
	y = 1
	z = l1 + y
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ac + y
	d = t + u
	goto k
}
func Fn4559(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4930(m, d)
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
	ai = *(*int32)(unsafe.Add(a, _consts[67]))
	aj = *(*int32)(unsafe.Add(a, _consts[68]))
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
	w = Fn4486(m, l1+16, U)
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
	Fn10608(m, d)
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
func Fn4795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, V, W, X, s, Y, aT, aU, aV, g, t, Z, aW, aa, aX, aY int32
	var aZ, j, ab, ac, a0, ad, a1, ae, h, u, af, f, a2, ag, ah, ai int32
	var v, w, x, y, a3, a4, aj, ak, z, a5, A, B, a6, al, a7, a8 int32
	var C, am, an, ao, ap, a9, ba, D, E, bb, aq, F, ar, k, l, bc int32
	var as, bd, be, at, G, au, H, I, av, bf, bg, aw, bh, ax, ay, bi int32
	var bj, J, K, bk, az, L, aA, n, o, bl, aB, bm, bn, aC, N, aD int32
	var O, P, aE, bo, d, e, bp, Q, R, bq, aF, i, S, br, bs, aG int32
	var bt, aH, T, bu, aI, aJ, aK, aL, p, bv, aM, q, bw, bx, aN, aO int32
	var aP, aQ, aR, by, c, U, bz, aS int32
	_, _ = a9, bi
	r = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+260))
	s = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if V == s {
		goto r
	}
	g = V
	t = W
s:
	Z = *(*int32)(unsafe.Add(a, uint32(t)+264))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aW == g {
		goto t
	}
	j = g
	ab = t
u:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if a0 != j {
		goto v
	}
	ad = 16
	m.StepsLeft = b - 1
	a1 = Fn4695(m, l1+ad, j, ac+ad, j)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		goto w
	}
	ae = 3
x:
	h = ae
b:
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	if u != 0 {
		goto y
	}
	if h != 0 {
		c = r
		goto a
	}
d:
	av = 0
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if bf&64 != 0 {
		c = av
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	aw = Fn4502(m, bg, l1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	if aw == 0 {
		c = av
		goto a
	}
	ax = aw + 132
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ay == 0 {
		goto z
	}
	J = ay
A:
	K = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = *(*int32)(unsafe.Add(a, uint32(K+(bk|J)<<2)))
	if az == -1 {
		goto e
	}
	L = az + K
	aA = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aA == l2 {
		O = L
		goto f
	}
	n = L
	o = aA
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(bl != J) != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aB != bm {
		goto g
	}
	m.StepsLeft = b - 1
	bn = Fn10583(m, o+16, l2+16, aB)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		O = n
		goto f
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aC == -1 {
		goto e
	}
	N = aC + K
	aD = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aD != l2 {
		n = N
		o = aD
		goto B
	}
	O = N
f:
	P = O
C:
	if P == 0 {
		goto h
	}
	aE = P
D:
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	d = bo
E:
	e = 0
	if d == e {
		c = e
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[70]))
	if bp&256 != 0 {
		c = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q&2048 != 0 {
		c = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if bq&2 != 0 {
		c = e
		goto a
	}
	if Q&1 != 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, _consts[69]))
	if Q&4 == 0 {
		goto F
	}
	if R != aF {
		c = e
		goto a
	}
i:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(aH) <= 6 {
		goto G
	}
	if aH != 7 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = m.G0
	aM = 16
	q = bv - aM
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 50
	m.StepsLeft = b - 1
	bw = Fn4866(m, p, q+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + aM
	if bw == 0 {
		c = e
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	aO = 1
	if aN&65280 == 0 {
		c = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aP&15 != 8 {
		goto H
	}
	aQ = 0
I:
	if aQ != 0 {
		aR = aO
		goto j
	}
	U = p
J:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz + aS
	m.StepsLeft = b
	return aS
r:
	Y = 16
	m.StepsLeft = b - 1
	aT = Fn4695(m, l1+Y, s, X+Y, s)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		aU = *(*int32)(unsafe.Add(a, _consts[3]))
		aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = aV
		t = aU
		goto s
	}
	h = 1
	goto b
t:
	aa = 16
	m.StepsLeft = b - 1
	aX = Fn4695(m, l1+aa, g, Z+aa, g)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		aY = *(*int32)(unsafe.Add(a, _consts[3]))
		aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = aZ
		ab = aY
		goto u
	}
	h = 2
	goto b
v:
	h = 0
	goto b
w:
	ae = 0
	goto x
a:
	m.StepsLeft = b
	return c
h:
	d = 0
	goto E
y:
	switch h {
	case 0:
		goto K
	case 1:
		goto L
	default:
		c = r
		goto a
	}
k:
	ao = an + 132
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ap == 0 {
		goto M
	}
	D = ap
N:
	E = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(E+(bb|D)<<2)))
	if aq == -1 {
		goto l
	}
	F = aq + E
	ar = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ar == l2 {
		H = F
		goto m
	}
	k = F
	l = ar
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(bc != D) != 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if as != bd {
		goto n
	}
	m.StepsLeft = b - 1
	be = Fn10583(m, l+16, l2+16, as)
	a = m.M
	b = m.StepsLeft
	if be == 0 {
		H = k
		goto m
	}
n:
	at = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if at == -1 {
		goto l
	}
	G = at + E
	au = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if au != l2 {
		k = G
		l = au
		goto O
	}
	H = G
m:
	I = H
P:
	if I != 0 {
		aE = I
		goto D
	}
	goto h
L:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	if B == A {
		C = A
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+6)))
	if a6&64 != 0 {
		C = A
		goto o
	}
	al = *(*int32)(unsafe.Add(a, _consts[69]))
	if al == 0 {
		goto Q
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	C = base.B2i32(a8&2 == 0)
o:
	am = C
R:
	if am == 0 {
		c = r
		goto a
	}
	an = u
	goto k
K:
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = *(*int32)(unsafe.Add(a, uint32(af)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != a2 {
		goto d
	}
	ag = 16
	ah = l1 + ag
	ai = af + ag
	if ah == ai {
		goto S
	}
	v = ah
	w = ai
	x = f
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto U
	}
	y = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[4]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto T
	}
	z = aj - ak
p:
	if z != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[69]))
	an = a5
	goto k
S:
	z = 0
	goto p
U:
	z = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto p
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	am = base.B2i32(a7 != 0)
	goto R
M:
	m.StepsLeft = b - 1
	a9 = Fn4485(m, l2)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = ba
	goto N
l:
	I = 0
	goto P
c:
	m.StepsLeft = b
	return 0
z:
	m.StepsLeft = b - 1
	bi = Fn4485(m, l2)
	a = m.M
	b = m.StepsLeft
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = bj
	goto A
e:
	P = 0
	goto C
F:
	i = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aF {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if S == 0 {
		c = e
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if br&2 != 0 {
		i = S
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	aG = Fn4502(m, bs, S)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if aG != 0 {
		i = aG
		goto q
	}
	c = e
	goto a
j:
	m.StepsLeft = b - 1
	Fn4651(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	c = aR
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	aJ = 1
	if aI&65280 == 0 {
		c = aJ
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aK&15 != 8 {
		goto V
	}
	aL = 0
W:
	if aL != 0 {
		aR = aJ
		goto j
	}
	U = T
	goto J
V:
	aL = aK & 128
	goto W
H:
	aQ = aP & 128
	goto I
}
func Fn4942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, G, d, g, c, H, I, r, s, J, K, h, t, L, i, N int32
	var O, P, u, v, Q, R, S, w, T, j, U, V, W, k, x, y int32
	var f, l, X, Y, z, A, Z, aa, e, ab, B, ac, n, ad, o, C int32
	var D, E, F, p, ae, af, ag int32
	_ = J
	q = 0
	G = m.G0
	d = G - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, _consts[73]))
	c = (l1 + g - 1) & (q - g)
	if uint32(c) < uint32(l1) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(uint32(s) <= uint32(r))&base.B2i32(uint32(c) <= uint32(r-s)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn4931(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(t&1 == 0)&base.B2i32(uint32(L-i) < uint32(c)) != 0 {
		goto f
	}
	if base.B2i32(uint32(i) <= uint32(h))&base.B2i32(uint32(c) <= uint32(h-i)) != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[74]))
	if N == 0 {
		goto g
	}
	u = t
h:
	if u != 0 {
		p = 0
		goto c
	}
b:
	m.StepsLeft = b - 1
	v = Fn4972(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		goto i
	}
	j = v
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = W + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(k) < uint32(x) {
		goto k
	}
	y = k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Z = Fn4940(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Z
n:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	B = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if B != 0 {
		goto o
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(l0)+164)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	n = ac + c
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = n
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = ad + c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(n) < uint32(C) {
		goto q
	}
	D = n
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(o) < uint32(E) {
		goto s
	}
	F = o
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	p = j
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return p
u:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4938(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn4937(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b - 1
	Fn4925(m, H, 8687912, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		p = q
		goto c
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	m.StepsLeft = b - 1
	Fn4935(m, d+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	u = P
	goto h
i:
	m.StepsLeft = b - 1
	R = Fn4931(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn4972(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	j = w
	goto j
k:
	y = x
	goto l
m:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	e = f
	goto n
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = X ^ (Y ^ (f + 12))
	A = 16711935
	if l != base.I32_rotr(z&A, int32(8))|base.I32_rotr(z, int32(24))&A {
		goto u
	}
	goto w
o:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = e
	goto p
q:
	D = C
	goto r
s:
	F = E
	goto t
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, e, c, Q, s, f, t, g, R, k, u, S, T, U, v, V int32
	var w, x, d, W, X, l, y, Y, n, Z, aa, ab, z, o, A, ac int32
	var ad, B, h, ae, C, D, p, E, F, G, H, af, ag, ah, ai, aj int32
	var I, ak, al, am, an, q, ao, r, J, K, L, N, O, i, ap, j int32
	_ = W
	P = m.G0
	e = P - 32
	m.G0 = e
	m.StepsLeft = b - 1
	c = Fn4949(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if uint32(l2) < 2093057 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[73]))
	f = (l2 + s - 1) & (0 - s)
	if c == f {
		goto g
	}
	if uint32(f) < uint32(c) {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	d = f - c
	if base.B2i32(uint32(x) <= uint32(w))&base.B2i32(uint32(d) <= uint32(w-x)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	W = Fn4931(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(y&1 == 0)&base.B2i32(uint32(Y-n) < uint32(d)) != 0 {
		goto i
	}
	if base.B2i32(uint32(d) <= uint32(l-n))&base.B2i32(uint32(n) <= uint32(l)) != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[74]))
	if Z != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	m.StepsLeft = b - 1
	Fn4935(m, e+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	z = ab
k:
	if z != 0 {
		j = 0
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto l
	}
	B = -1
	m.StepsLeft = b - 1
	h = Fn10400(m, d, 3, 34, B, 0)
	a = m.M
	b = m.StepsLeft
	if h == B {
		goto m
	}
	if h == l1+c {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if d != ae {
		goto n
	}
	m.StepsLeft = b - 1
	Fn10608(m, h-24)
	a = m.M
	b = m.StepsLeft
	C = 0
o:
	if C == 0 {
		goto b
	}
	D = 8735321
p:
	p = *(*int32)(unsafe.Add(a, _consts[34]))
	E = *(*int32)(unsafe.Add(a, _consts[75]))
	if E == 0 {
		goto q
	}
	G = E
r:
	if uint32(p) <= 76 {
		goto s
	}
	H = 0
t:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[76]))))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	ah = Fn10499(m, af+11740984, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	ai = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	Fn10554(m, ai, D, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	if uint32(c) < uint32(l3) {
		goto u
	}
	I = l3
v:
	m.StepsLeft = b - 1
	ak = Fn4946(m, l0, l1, l2, I)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	j = ak
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
f:
	O = l0 + 168
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i != 0 {
		goto x
	}
y:
	j = l1
	goto c
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	q = an + d
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = q
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = ao + d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(q) < uint32(J) {
		goto z
	}
	K = q
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(L) {
		goto B
	}
	N = r
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	goto f
i:
	m.StepsLeft = b - 1
	Fn4937(m, l0, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = l0 + 168
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if g != 0 {
		goto E
	}
F:
	j = l1
	goto c
G:
	t = g + 8
	goto D
E:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R != l1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	goto F
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if u == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	S = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, l1, c, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	v = c - f
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = U - v
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V - v
	goto f
j:
	z = y
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if A == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ac = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l1, c, f)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	goto e
m:
	D = 8735290
	goto p
n:
	*(*int32)(unsafe.Add(a, _consts[34])) = 28
	C = -1
	goto o
q:
	F = 29503808
	*(*int32)(unsafe.Add(a, _consts[75])) = F
	G = F
	goto r
s:
	H = p
	goto t
u:
	I = c
	goto v
z:
	K = J
	goto A
B:
	N = L
	goto C
H:
	O = i + 8
	goto w
x:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap != l1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	goto y
}
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, i, q, j, r, s, K, k, t, u, e, l, L, v int32
	var N, w, x, O, P, Q, R, S, T, f, y, n, z, U, o, V int32
	var A, g, W, B, C, D, h, E, X, F, Y, G, Z, H, I, J int32
	var aa, ab int32
	p = 8
	if uint32(l2) <= uint32(p) {
		goto e
	}
	c = l2
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2) <= 3072 {
		goto g
	}
	if uint32(l2) <= 2093056 {
		goto h
	}
	m.StepsLeft = b - 1
	S = Fn4942(m, l0, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
d:
	y = 0
	if f == y {
		J = y
		goto i
	}
	n = f
j:
	if l3 != 0 {
		goto k
	}
l:
	z = l1 & 2097151
	if z == 0 {
		goto m
	}
	o = l1 & -2097152
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V != l0 {
		goto b
	}
	A = int32(uint32(z) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(o|A<<2)+432))
	if g < 0 {
		goto n
	}
	if l1&4095|base.B2i32(uint32(g) <= 1073741823) != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y - G<<12
	m.StepsLeft = b - 1
	Fn4944(m, l0, o, A, G)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(H) < uint32(d) {
		goto o
	}
	I = H
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	J = n
i:
	m.StepsLeft = b
	return J
e:
	c = p
	goto f
b:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = c - 1
	if uint32(l2) <= 64 {
		goto r
	}
	q = base.I32_clz(i)
	j = int32(uint32(i)>>(uint(29-q)%32)) - q<<2 + 104
s:
	r = j << 2
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[78])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = s + K
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	if uint32(k) < uint32(d) {
		goto t
	}
	t = k
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = l0 + r + 20
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	O = Fn4940(m, l0, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
	goto d
r:
	j = int32(uint32(i) >> 3)
	goto s
t:
	t = d
	goto u
v:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	n = e
	goto j
w:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = e + s - 4
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = L ^ (N ^ v)
	x = 16711935
	if l != base.I32_rotr(w&x, int32(8))|base.I32_rotr(w, int32(24))&x {
		goto b
	}
	goto x
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Q = Fn4941(m, l0, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
	goto d
k:
	base.MemoryCopy(m, n, l1, l3)
	goto l
m:
	if l1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4943(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = g << 2 & 124
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W - C
	D = l0 + B
	h = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if l1 == h {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	E = l1 + C - 4
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = 16711935
	*(*int32)(unsafe.Add(a, uint32(E))) = X ^ (E ^ (base.I32_rotr(h, int32(24))&F | base.I32_rotr(h&F, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(D+20))) = l1
	goto c
o:
	I = d
	goto p
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ad, d, ae, b, e, af, ag, p, w, ah, ai, x, i, j, q int32
	var C, D, y, aj, ak, al, r, E, F, G, k, am, H, z, A, an int32
	var ao, ap, s, t, aq, ar, as, at, au, av, I, J, aw, B, K, L int32
	var h, l, u, ax, ay, N, O, az, aA, v, P, f, Q, R, S, aB int32
	var aC, T, U, V, W, X, aD, Y, aE, aF, aG, Z, aa, n, aH, aI int32
	var ab, ac, aJ, aK, o int32
	g = 0
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == g {
		p = g
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if af&3 != 0 {
		p = g
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = ag
e:
	if p|l2 == 0 {
		o = g
		goto a
	}
	w = 0
	if e == w {
		x = w
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if ah&3 != 0 {
		x = w
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ai
f:
	i = ae
	j = p
	q = x
	C = g
	D = g
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = 0
	if b == y {
		r = y
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aj&3 != 0 {
		r = y
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = ak - al
g:
	E = base.B2i32(uint32(j) < 1073741824)
	if uint32(j) < 1073741824 {
		goto p
	}
	F = 1073741823
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	G = 1073741823
	if uint32(G) <= uint32(r) {
		goto r
	}
	k = r
s:
	am = base.B2i32(uint32(k) < uint32(i))
	if uint32(k) < uint32(i) {
		goto t
	}
	H = i
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	if b == A {
		s = A
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if an&3 != 0 {
		s = A
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = ao + ap
h:
	t = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if aq&2 != 0 {
		goto v
	}
	if t == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+12))
	I = base.B2i32(l2 != 0) & E
	m.StepsLeft = c - 1
	J = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, av, s, d+12, q, d+8, I)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = 0
	if I&base.B2i32(J == K) == K {
		h = J
		l = B
		goto k
	}
	if B != au {
		goto w
	}
	L = 0
x:
	h = L
	l = B
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ax&7 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ay-N) < uint32(u) {
		goto b
	}
	O = u + N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aA+O))) = uint8(az)
b:
	v = h >> 31 & h
	switch v + 4 {
	case 0:
		T = v
		goto l
	case 1, 4:
		goto y
	case 2:
		goto z
	default:
		U = v
		V = 1
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = V
	o = U
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return o
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 81
	o = v
	goto a
i:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if b == n {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aH&7 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aI-ab) < uint32(n) {
		goto c
	}
	ac = n + ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(aK+ac))) = uint8(aJ)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	o = -1
	goto a
B:
	X = 0
	if base.B2i32(e == X)|base.B2i32(f == X) != 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aD&3 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(Y) < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y - f
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + f
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aF - f
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = f + aG
	if uint32(Z) < uint32(f) {
		goto C
	}
	aa = Z
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	o = 0
	goto a
p:
	F = j
	goto q
r:
	k = G
	goto s
t:
	H = k
	goto u
v:
	if t == 0 {
		goto i
	}
	m.StepsLeft = c - 1
	ar = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, d+12, q, d+8)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(d)+8))
		h = ar
		l = at
		goto k
	}
j:
	m.StepsLeft = c
	return 0
w:
	L = -2
	goto x
m:
	goto B
n:
	if W == 0 {
		i = i - u
		j = j - l
		q = l + q
		C = f
		D = P
		goto o
	}
	goto m
l:
	U = T
	V = 2
	goto A
y:
	P = u + D
	f = l + C
	if base.B2i32(am == 0)&base.B2i32(uint32(j) <= 1073741823) != 0 {
		goto m
	}
	Q = 0
	R = base.B2i32(h == -3)&base.B2i32(uint32(i) <= uint32(k)) | E&base.B2i32(Q <= h)
	if R != 0 {
		goto E
	}
	S = Q
F:
	if R|base.B2i32(h != -3) != 0 {
		W = S
		goto n
	}
	m.StepsLeft = c - 1
	aB = Fn5128(m, b, 4096)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto j
	}
	if 0 <= aB {
		W = 0
		goto n
	}
	T = -4
	goto l
E:
	S = 3
	goto F
C:
	aa = -1
	goto D
}
func Fn5304(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, h, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	var H, e, I, J, c, i, j, K, L, N, O, P, Q, R, k, S int32
	var T, U, V, W, X, Y, d, f, l, Z, aa, ab, ac, ad, n, o int32
	var ae, af, ag, ah, ai, p, aj, ak, al, g, am, an, ao, q, r, ap int32
	var aq, ar, as, at int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s, u, w, z, B, E, G, I, K, N, Q, U, X, ab, af, aj
	_, _, _ = am, aq, as
	m.StepsLeft = a - 1
	s = Fn5260(m, l0, 10, 8722391)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if h != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn5291(m, l0, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn5260(m, l0, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	switch D - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2, 3:
		goto l
	default:
	}
b:
	m.StepsLeft = a - 1
	as = Fn5260(m, l0, 2, 8753962)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	u = Fn5291(m, l0, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5260(m, l0, 1, 8665135)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
l:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if e == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn5260(m, l0, 1, 8702575)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = e
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	switch i - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
d:
	d = c
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == e {
		g = d
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if 1 < uint32(l-3) {
		goto f
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)))
	if Z == l {
		goto r
	}
s:
	m.StepsLeft = a - 1
	ab = Fn5260(m, l0, 1, 8702443)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(b, uint32(d)+4))
	n = 2
	o = ad - n
	if uint32(o) <= uint32(n) {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if d != ah {
		d = f
		goto q
	}
	ai = *(*int32)(unsafe.Add(b, uint32(f)))
	switch ai - 3 {
	case 0:
		p = 8723886
		goto g
	case 1:
		goto v
	default:
	}
w:
	al = *(*int32)(unsafe.Add(b, uint32(f)+16))
	g = al
e:
	if g != e {
		c = g
		goto m
	}
	m.StepsLeft = a - 1
	am = Fn5260(m, l0, 1, 8702443)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e)+4))
	q = 2
	r = ao - q
	if uint32(q) < uint32(r) {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(r<<2)+uint32(_consts[79])))
	m.StepsLeft = a - 1
	aq = Fn5260(m, l0, 1, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	G = Fn5260(m, l0, 3, 8614887)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	E = Fn5260(m, l0, 5, 8614537)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	X = Fn5260(m, l0, 7, 8647925)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
p:
	if c == e {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if k == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	if S == i {
		goto x
	}
y:
	m.StepsLeft = a - 1
	U = Fn5260(m, l0, 1, 8702575)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = W
	goto e
o:
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if j != 0 {
		goto z
	}
A:
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Q = Fn5291(m, l0, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
z:
	m.StepsLeft = a - 1
	K = Fn5291(m, l0, j)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn5260(m, l0, 1, 8665135)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto A
x:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if T == 1 {
		goto c
	}
	goto y
r:
	aa = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aa == 1 {
		goto f
	}
	goto s
t:
	ae = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[79])))
	m.StepsLeft = a - 1
	af = Fn5260(m, l0, 1, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto u
g:
	m.StepsLeft = a - 1
	aj = Fn5260(m, l0, 3, p)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto w
v:
	p = 8719686
	goto g
}
func Fn5305(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, n, o, p, q, r, s, f, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, g, d, U, V, W, X, Y, Z, h, aa, ab, ac, ad int32
	var i, e, ae, af, ag, ah, ai, aj, j, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, k, az, aA, aB, aC, aD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l, p, r, t, v, y, B, D, F, H, J, L, O, Q, S, V
	_, _, _, _, _, _, _, _, _, _, _, _ = Y, aa, ac, af, ai, ak, an, ap, ar, au, aA, aC
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	l = Fn5260(m, c, 10, 8722380)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	m.StepsLeft = a - 1
	p = Fn5291(m, c, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn5260(m, c, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if f != 0 {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	y = Fn5291(m, c, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	switch A - 1 {
	case 0:
		goto h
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
	case 8:
		goto p
	case 9:
		goto q
	default:
	}
b:
	am = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	switch am - 2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
c:
	at = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if at != 0 {
		goto u
	}
v:
	m.StepsLeft = a - 1
	aC = Fn5260(m, c, 2, 8753962)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	t = Fn5291(m, c, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn5260(m, c, 1, 8665135)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
q:
	m.StepsLeft = a - 1
	ac = Fn5260(m, c, 11, 8702565)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if i == 0 {
		goto d
	}
	e = i
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	af = Fn5291(m, c, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(e)))
	if ah == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ai = Fn5260(m, c, 3, 8719686)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	if j != 0 {
		e = j
		goto w
	}
d:
	m.StepsLeft = a - 1
	ak = Fn5260(m, c, 1, 8702443)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = a - 1
	S = Fn5260(m, c, 2, 8702574)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if g == 0 {
		goto e
	}
	d = g
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	V = Fn5291(m, c, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(d)))
	if X == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Y = Fn5260(m, c, 3, 8719686)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h != 0 {
		d = h
		goto x
	}
e:
	m.StepsLeft = a - 1
	aa = Fn5260(m, c, 1, 8702443)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = a - 1
	Q = Fn5260(m, c, 9, 8626889)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	O = Fn5260(m, c, 8, 8634243)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	L = Fn5260(m, c, 9, 8627508)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = a - 1
	J = Fn5260(m, c, 7, 8614625)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	H = Fn5260(m, c, 7, 8627282)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	F = Fn5260(m, c, 6, 8640529)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	D = Fn5260(m, c, 3, 8645606)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	B = Fn5260(m, c, 6, 8647948)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = a - 1
	ar = Fn5260(m, c, 7, 8645670)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
s:
	m.StepsLeft = a - 1
	ap = Fn5260(m, c, 9, 8646390)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = a - 1
	an = Fn5260(m, c, 10, 8646197)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
u:
	m.StepsLeft = a - 1
	au = Fn5260(m, c, 2, 8718296)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	ay = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ay != 0 {
		goto y
	}
	k = 3
z:
	m.StepsLeft = a - 1
	Fn5259(m, aw, ax, -1, k)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aA = Fn5260(m, c, 1, 8718297)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
y:
	k = 1
	goto z
}
func Fn5409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, c, y, g, q, z, A, l, B, C, j, n, D, d int32
	var E, r, F, G, H, I, J, h, s, K, o, t, L, N, O, u int32
	var P, k, v, Q, R, S, T, p, U int32
	var f, e int64
	i = 0
	if l0 == i {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 1 {
		goto d
	}
	p = i
e:
	m.StepsLeft = b
	return p
b:
	m.StepsLeft = b - 1
	Fn5399(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	x = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[x].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		p = i
		goto e
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	if l0 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	l = i
f:
	m.StepsLeft = b - 1
	B = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = l
	n = B
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n == 0 {
		goto b
	}
	if l3 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	d = m.T0[D].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10465352
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3
	m.StepsLeft = b - 1
	r = Fn5022(m, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = r
	if r == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[82]))
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	h = d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	K = *(*int32)(unsafe.Add(a, uint32(h)+24))
	o = K
p:
	if o != 0 {
		h = o
		goto n
	}
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn5351(m, j, l0, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t < 0 {
		goto b
	}
	if t != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	N = Fn5346(m, c, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		goto b
	}
c:
	if l0 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
i:
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	if Q == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[82]))
	if R == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	p = c
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	if g == 0 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if q == 0 {
		l = g
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn5506(m, q, l2, -1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = g
	n = z
	goto l
r:
	l = 0
	goto f
q:
	k = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if v != 0 {
		k = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = c
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
m:
	m.StepsLeft = b - 1
	Fn5395(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
o:
	o = s
	goto p
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dm, bk, ae, aA, w, bl, v, x, af, dn, bm, aB, E, bn, bo, bp int32
	var F, V, bq, W, do, br, e, c, t, y, dp, dq, aC, aD, dr, ds int32
	var bs, X, dt, bt, bu, aE, du, aF, bv, dv, dw, bw, bx, ag, ah, ai int32
	var g, aj, G, ak, al, dx, by, Y, dy, bz, bA, aG, dz, aH, bB, dA int32
	var Z, H, Q, aI, bC, bD, am, dB, bE, bF, aJ, bG, aK, p, dC, dD int32
	var aL, aM, dE, dF, i, j, dG, dH, an, bH, ao, bI, bJ, bK, n, bL int32
	var bM, ap, bN, bO, bP, bQ, I, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var aN, b0, b1, dI, dJ, dK, dL, dM, dN, dO, b2, b3, aO, R, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, aP, cd, ce, dP, dQ, dR, dS, dT, dU int32
	var dV, cf, cg, aQ, z, A, aR, aS, ch, dW, dX, dY, dZ, aT, aU, d0 int32
	var d1, ci, aV, J, q, cj, d2, ck, cl, cm, aW, cn, aX, K, aa, S int32
	var co, cp, cq, cr, f, d, u, B, d3, d4, aY, aZ, d5, d6, cs, ab int32
	var d7, ct, cu, a0, d8, a1, cv, d9, ea, cw, cx, aq, ar, as, h, at int32
	var L, au, av, eb, cy, ac, ec, cz, cA, a2, ed, a3, cB, ee, ad, N int32
	var T, a4, cC, cD, aw, ef, cE, cF, a5, cG, a6, r, eg, eh, a7, a8 int32
	var ei, ej, k, l, ek, el, ax, cH, ay, cI, cJ, cK, o, cL, cM, az int32
	var cN, cO, cP, cQ, O, cR, cS, cT, cU, cV, cW, cX, cY, cZ, a9, c0 int32
	var c1, em, en, eo, ep, eq, er, es, c2, c3, ba, U, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, bb, dd, de, et, eu, ev, ew, ex, ey, ez, df int32
	var dg, bc, C, D, bd, be, dh, eA, eB, eC, eD, bf, bg, eE, eF, di int32
	var bh, P, s, dj, dk, eG, bi, bj, dl, eH, eI, eJ int32
	dm = m.G0
	bk = 16
	ae = dm - bk
	m.G0 = ae
	aA = l1 + l2<<3
	w = *(*int32)(unsafe.Add(a, uint32(aA-bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = *(*int32)(unsafe.Add(a, uint32(aA-12)))
	x = *(*int32)(unsafe.Add(a, uint32(aA-4)))
	if uint32(v) < uint32(x) {
		goto J
	}
	af = x
K:
	dn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(dn) < uint32(af) {
		goto L
	}
	E = bl
M:
	if uint32(v) < uint32(x) {
		goto N
	}
	aW = v + w
	cn = x << 2
	if cn != 0 {
		goto O
	}
P:
	aX = x + aW
	if uint32(aX) <= uint32(w) {
		goto m
	}
	K = x
	aa = aX<<2 + l0 - 4
	S = aW
	co = aX
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = 0
	if base.B2i32(K == cp)|base.B2i32(uint32(S) <= uint32(w)) == cp {
		goto R
	}
	if K == 0 {
		goto m
	}
	dk = K - 1
	eG = *(*int32)(unsafe.Add(a, uint32(E+dk<<2)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = eG
	bi = dk
	bj = S
x:
	dl = co - 1
	if uint32(w) < uint32(dl) {
		K = bi
		aa = aa - 4
		S = bj
		co = dl
		goto Q
	}
m:
	m.G0 = ae + 16
	m.StepsLeft = b
	return
S:
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm
	eH = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	Fn10554(m, eH, 8447458, ae)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn10466(m, 1)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	af = v
	goto K
L:
	bm = af << 2
	m.StepsLeft = b - 1
	aB = Fn10610(m, bl, bm)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aB
	E = aB
	goto M
N:
	bn = v << 2
	if bn != 0 {
		goto T
	}
U:
	bo = v + w
	bp = bo + x
	if uint32(bp) <= uint32(w) {
		goto m
	}
	F = 0
	V = l0 + w<<2
	bq = x + v
	W = bo
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = base.B2i32(uint32(v) <= uint32(F))
	if do|base.B2i32(uint32(bp) <= uint32(W)) == 0 {
		goto W
	}
	if uint32(v) <= uint32(F) {
		goto m
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(E+F<<2)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d2
X:
	ck = F + 1
	cl = W
Y:
	cm = bq - 1
	if cm != 0 {
		F = ck
		V = V + 4
		bq = cm
		W = cl
		goto V
	}
	goto m
T:
	base.MemoryCopy(m, E, l0+w<<2, bn)
	goto U
W:
	br = 2
	e = *(*int32)(unsafe.Add(a, uint32(E+F<<(uint(br)%32))))
	c = *(*int32)(unsafe.Add(a, uint32(l0+W<<(uint(br)%32))))
	t = 0
	if e == t {
		goto Z
	}
	if c == 0 {
		goto aa
	}
	if e == c {
		goto ab
	}
	y = 1
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch dp - y {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2, 3, 6, 7:
		goto ae
	default:
		g = e
		aj = t
		G = t
		ak = y
	case 17:
		J = y
		goto c
	}
r:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(al) {
		Z = t
		goto n
	}
	if int32(1)<<(uint(al)%32)&408 == 0 {
		goto af
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if by != 0 {
		goto ag
	}
	bA = c
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if aG == 0 {
		Z = c
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if dz != 1 {
		Z = c
		goto n
	}
	aH = aG
	bB = 2
ai:
	dA = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	if 0 <= dA {
		Z = c
		goto n
	}
	H = aH
	Q = bB
	aI = c
z:
	if H == g {
		goto aj
	}
	if base.B2i32(Q != 3)|base.B2i32(uint32(G) < 2) != 0 {
		goto A
	}
	bF = g
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if aJ == 0 {
		goto A
	}
	if aJ != H {
		bF = aJ
		goto ak
	}
i:
	q = 1
a:
	cj = 0
	if base.B2i32(q != -2)&base.B2i32(q < cj) == cj {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c
	ck = F
	cl = W + 1
	goto Y
Z:
	q = -2
	goto a
aa:
	q = -2
	goto a
ab:
	q = 0
	goto a
d:
	q = -1
	goto a
c:
	q = J
	goto a
e:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if dG == j {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if dH == j {
		goto d
	}
	an = 0
	bH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bH != 0 {
		goto am
	}
	n = an
	bL = i
an:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bM != 0 {
		goto ao
	}
	bQ = j
	I = an
ap:
	if bQ != bL {
		goto aq
	}
	if I <= n {
		aO = j
		R = I
		goto B
	}
	bR = (I - n) & 7
	if bR == 0 {
		goto ar
	}
	bS = I
	bT = j
	bU = bR
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = 1
	bW = bS - bV
	bX = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	bY = bU - bV
	if bY != 0 {
		bS = bW
		bT = bX
		bU = bY
		goto as
	}
	bZ = bW
	aN = bX
at:
	if 4294967288 < uint32(n-I) {
		aO = aN
		R = n
		goto B
	}
	b0 = bZ
	b1 = aN
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b1)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(dO)+20))
	b3 = b0 - 8
	if n < b3 {
		b0 = b3
		b1 = b2
		goto au
	}
	aO = b2
	R = n
B:
	if n <= R {
		aQ = i
		goto C
	}
	b4 = (n - R) & 7
	if b4 == 0 {
		goto av
	}
	b5 = n
	b6 = i
	b7 = b4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = 1
	b9 = b5 - b8
	ca = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	cb = b7 - b8
	if cb != 0 {
		b5 = b9
		b6 = ca
		b7 = cb
		goto aw
	}
	cc = b9
	aP = ca
ax:
	if 4294967288 < uint32(R-n) {
		aQ = aP
		goto C
	}
	cd = cc
	ce = aP
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ce)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	cg = cd - 8
	if R < cg {
		cd = cg
		ce = cf
		goto ay
	}
	aQ = cf
C:
	z = aQ
	A = aO
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aR == aS {
		goto aA
	}
	if aR == 0 {
		goto aB
	}
	if aS != 0 {
		z = aS
		A = aR
		goto az
	}
	q = -2
	goto a
s:
	i = c
	j = e
	goto e
p:
	g = ag
	aj = e
	G = ah
	ak = ai
	goto r
D:
	ag = bw
	ah = bx
	ai = 0
	goto p
ad:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bw = dw
	bx = 1
	goto D
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bs != 0 {
		goto aC
	}
	bu = e
aD:
	aE = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	if aE == 0 {
		goto aE
	}
	du = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if du != 1 {
		goto aF
	}
	aF = aE
	bv = 2
aG:
	dv = *(*int32)(unsafe.Add(a, uint32(aF)+40))
	if dv < 0 {
		bw = aF
		bx = bv
		goto D
	}
	ag = e
	ah = 0
	ai = y
	goto p
ac:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dq != 1 {
		g = e
		aj = t
		G = t
		ak = y
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 0 <= aC {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= aD {
		goto s
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dr != ds {
		goto s
	}
	if aD < aC {
		goto i
	}
	if !(aD <= aC) {
		goto d
	}
	g = e
	aj = 0
	G = t
	ak = y
	goto r
aC:
	X = bs
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if dt == 1 {
		aF = X
		bv = 3
		goto aG
	}
	bt = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if bt != 0 {
		X = bt
		goto aH
	}
	bu = X
	goto aD
aE:
	ag = e
	ah = t
	ai = y
	goto p
aF:
	ag = e
	ah = t
	ai = y
	goto p
t:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dC != 1 {
		i = p
		j = g
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dD != 1 {
		i = p
		j = g
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= aL {
		i = p
		j = g
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if 0 <= aM {
		i = p
		j = g
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if dE != dF {
		i = p
		j = g
		goto e
	}
	if aM < aL {
		goto i
	}
	if aM <= aL {
		i = p
		j = g
		goto e
	}
	goto d
n:
	if ak != 0 {
		p = c
		goto t
	}
	H = c
	Q = 0
	aI = Z
	goto z
af:
	if al == 2 {
		dx = *(*int32)(unsafe.Add(a, uint32(c)+20))
		H = dx
		Q = 1
		aI = c
		goto z
	}
	if al != 18 {
		Z = t
		goto n
	}
	goto i
ag:
	Y = by
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if dy == 1 {
		aH = Y
		bB = 3
		goto ai
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if bz != 0 {
		Y = bz
		goto aI
	}
	bA = Y
	goto ah
aj:
	if Q == G {
		goto aJ
	}
	if G < Q {
		goto aK
	}
	bE = -1
aL:
	q = bE
	goto a
aJ:
	bC = aI
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = -1
	am = *(*int32)(unsafe.Add(a, uint32(bC)+28))
	if am == 0 {
		J = bD
		goto c
	}
	if am == aj {
		goto i
	}
	dB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if dB != 1 {
		bC = am
		goto aM
	}
	J = bD
	goto c
aK:
	bE = 1
	goto aL
A:
	if base.B2i32(G != 3)|base.B2i32(Q < 2) != 0 {
		p = H
		goto t
	}
	bG = H
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if aK == 0 {
		p = H
		goto t
	}
	if aK != g {
		bG = aK
		goto aN
	}
	J = -1
	goto c
am:
	ao = bH
	bI = an
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == j {
		J = 1
		goto c
	}
	bJ = bI + 1
	bK = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bK != 0 {
		ao = bK
		bI = bJ
		goto aO
	}
	n = bJ
	bL = ao
	goto an
ao:
	ap = bM
	bN = an
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == ap {
		goto d
	}
	bO = bN + 1
	bP = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bP != 0 {
		ap = bP
		bN = bO
		goto aP
	}
	bQ = ap
	I = bO
	goto ap
aq:
	q = -2
	goto a
ar:
	bZ = I
	aN = j
	goto at
av:
	cc = n
	aP = i
	goto ax
aA:
	ch = 1
	dW = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if A == dW {
		J = ch
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if dX == A {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if dY != 1 {
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if dZ != 1 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if 0 <= aT {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if 0 <= aU {
		goto j
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if d0 != d1 {
		goto j
	}
	if aU < aT {
		goto i
	}
	if aU <= aT {
		goto j
	}
	goto d
aB:
	q = -2
	goto a
j:
	ci = A
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+24))
	if aV == 0 {
		goto d
	}
	if z != aV {
		ci = aV
		goto aQ
	}
	J = ch
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	goto X
O:
	base.MemoryCopy(m, E, l0+aW<<2, cn)
	goto P
R:
	cq = 2
	cr = 4
	f = *(*int32)(unsafe.Add(a, uint32(l0+S<<(uint(cq)%32)-cr)))
	d = *(*int32)(unsafe.Add(a, uint32(E+K<<(uint(cq)%32)-cr)))
	u = 0
	if f == u {
		goto aR
	}
	if d == 0 {
		goto aS
	}
	if f == d {
		goto aT
	}
	B = 1
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch d3 - B {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2, 3, 6, 7:
		goto aW
	default:
		h = f
		at = u
		L = u
		au = B
	case 17:
		P = B
		goto f
	}
u:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 18 < uint32(av) {
		ad = u
		goto o
	}
	if int32(1)<<(uint(av)%32)&408 == 0 {
		goto aX
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cy != 0 {
		goto aY
	}
	cA = d
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if a2 == 0 {
		ad = d
		goto o
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if ed != 1 {
		ad = d
		goto o
	}
	a3 = a2
	cB = 2
a0:
	ee = *(*int32)(unsafe.Add(a, uint32(a3)+40))
	if 0 <= ee {
		ad = d
		goto o
	}
	N = a3
	T = cB
	a4 = d
E:
	if N == h {
		goto a1
	}
	if base.B2i32(T != 3)|base.B2i32(uint32(L) < 2) != 0 {
		goto F
	}
	cF = h
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(cF)+20))
	if a5 == 0 {
		goto F
	}
	if a5 != N {
		cF = a5
		goto a2
	}
k:
	s = 1
b:
	dj = 0
	if base.B2i32(s == -2)|base.B2i32(dj <= s) == dj {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d
	bi = K - 1
	bj = S
	goto x
aR:
	s = -2
	goto b
aS:
	s = -2
	goto b
aT:
	s = 0
	goto b
g:
	s = -1
	goto b
f:
	s = P
	goto b
h:
	ek = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if ek == l {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if el == l {
		goto g
	}
	ax = 0
	cH = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cH != 0 {
		goto a4
	}
	o = ax
	cL = k
a5:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cM != 0 {
		goto a6
	}
	cQ = l
	O = ax
a7:
	if cQ != cL {
		goto a8
	}
	if O <= o {
		ba = l
		U = O
		goto G
	}
	cR = (O - o) & 7
	if cR == 0 {
		goto a9
	}
	cS = O
	cT = l
	cU = cR
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 1
	cW = cS - cV
	cX = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	cY = cU - cV
	if cY != 0 {
		cS = cW
		cT = cX
		cU = cY
		goto ba
	}
	cZ = cW
	a9 = cX
bb:
	if 4294967288 < uint32(o-O) {
		ba = a9
		U = o
		goto G
	}
	c0 = cZ
	c1 = a9
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	en = *(*int32)(unsafe.Add(a, uint32(em)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+20))
	es = *(*int32)(unsafe.Add(a, uint32(er)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(es)+20))
	c3 = c0 - 8
	if o < c3 {
		c0 = c3
		c1 = c2
		goto bc
	}
	ba = c2
	U = o
G:
	if o <= U {
		bc = k
		goto H
	}
	c4 = (o - U) & 7
	if c4 == 0 {
		goto bd
	}
	c5 = o
	c6 = k
	c7 = c4
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 1
	c9 = c5 - c8
	da = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	db = c7 - c8
	if db != 0 {
		c5 = c9
		c6 = da
		c7 = db
		goto be
	}
	dc = c9
	bb = da
bf:
	if 4294967288 < uint32(U-o) {
		bc = bb
		goto H
	}
	dd = dc
	de = bb
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(de)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+20))
	df = *(*int32)(unsafe.Add(a, uint32(ez)+20))
	dg = dd - 8
	if U < dg {
		dd = dg
		de = df
		goto bg
	}
	bc = df
H:
	C = bc
	D = ba
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)+20))
	be = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bd == be {
		goto bi
	}
	if bd == 0 {
		goto bj
	}
	if be != 0 {
		C = be
		D = bd
		goto bh
	}
	s = -2
	goto b
v:
	k = d
	l = f
	goto h
q:
	h = aq
	at = f
	L = ar
	au = as
	goto u
I:
	aq = cw
	ar = cx
	as = 0
	goto q
aV:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cw = ea
	cx = 1
	goto I
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cs != 0 {
		goto bk
	}
	cu = f
bl:
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+20))
	if a0 == 0 {
		goto bm
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if d8 != 1 {
		goto bn
	}
	a1 = a0
	cv = 2
bo:
	d9 = *(*int32)(unsafe.Add(a, uint32(a1)+40))
	if d9 < 0 {
		cw = a1
		cx = cv
		goto I
	}
	aq = f
	ar = 0
	as = B
	goto q
aU:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if d4 != 1 {
		h = f
		at = u
		L = u
		au = B
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if 0 <= aY {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 0 <= aZ {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if d5 != d6 {
		goto v
	}
	if aZ < aY {
		goto k
	}
	if !(aZ <= aY) {
		goto g
	}
	h = f
	at = 0
	L = u
	au = B
	goto u
bk:
	ab = cs
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if d7 == 1 {
		a1 = ab
		cv = 3
		goto bo
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if ct != 0 {
		ab = ct
		goto bp
	}
	cu = ab
	goto bl
bm:
	aq = f
	ar = u
	as = B
	goto q
bn:
	aq = f
	ar = u
	as = B
	goto q
w:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eg != 1 {
		k = r
		l = h
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if eh != 1 {
		k = r
		l = h
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= a7 {
		k = r
		l = h
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if 0 <= a8 {
		k = r
		l = h
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if ei != ej {
		k = r
		l = h
		goto h
	}
	if a8 < a7 {
		goto k
	}
	if a8 <= a7 {
		k = r
		l = h
		goto h
	}
	goto g
o:
	if au != 0 {
		r = d
		goto w
	}
	N = d
	T = 0
	a4 = ad
	goto E
aX:
	if av == 2 {
		eb = *(*int32)(unsafe.Add(a, uint32(d)+20))
		N = eb
		T = 1
		a4 = d
		goto E
	}
	if av != 18 {
		ad = u
		goto o
	}
	goto k
aY:
	ac = cy
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ec == 1 {
		a3 = ac
		cB = 3
		goto a0
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	if cz != 0 {
		ac = cz
		goto bq
	}
	cA = ac
	goto aZ
a1:
	if T == L {
		goto br
	}
	if L < T {
		goto bs
	}
	cE = -1
bt:
	s = cE
	goto b
br:
	cC = a4
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = -1
	aw = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	if aw == 0 {
		P = cD
		goto f
	}
	if aw == at {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ef != 1 {
		cC = aw
		goto bu
	}
	P = cD
	goto f
bs:
	cE = 1
	goto bt
F:
	if base.B2i32(L != 3)|base.B2i32(T < 2) != 0 {
		r = N
		goto w
	}
	cG = N
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if a6 == 0 {
		r = N
		goto w
	}
	if a6 != h {
		cG = a6
		goto bv
	}
	P = -1
	goto f
a4:
	ay = cH
	cI = ax
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == l {
		P = 1
		goto f
	}
	cJ = cI + 1
	cK = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if cK != 0 {
		ay = cK
		cI = cJ
		goto bw
	}
	o = cJ
	cL = ay
	goto a5
a6:
	az = cM
	cN = ax
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == az {
		goto g
	}
	cO = cN + 1
	cP = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if cP != 0 {
		az = cP
		cN = cO
		goto bx
	}
	cQ = az
	O = cO
	goto a7
a8:
	s = -2
	goto b
a9:
	cZ = O
	a9 = l
	goto bb
bd:
	dc = o
	bb = k
	goto bf
bi:
	dh = 1
	eA = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if D == eA {
		P = dh
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if eB == D {
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eC != 1 {
		goto l
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if eD != 1 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if 0 <= bf {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)+40))
	if 0 <= bg {
		goto l
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if eE != eF {
		goto l
	}
	if bg < bf {
		goto k
	}
	if bg <= bf {
		goto l
	}
	goto g
bj:
	s = -2
	goto b
l:
	di = D
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(di)+24))
	if bh == 0 {
		goto g
	}
	if C != bh {
		di = bh
		goto by
	}
	P = dh
	goto f
a3:
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	bi = K
	bj = S - 1
	goto x
y:
	m.StepsLeft = b
	return
}
func Fn5530(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, o, H, e, I, J, j, K, L, d, N, p, q, O int32
	var r, s, P, Q, R, S, T, U, t, u, v, k, h, w, V, f int32
	var W, x, X, y, Y, Z, z, aa, ab, ac, ad, ae, g, A, af, B int32
	var ag, ah, l, C, ai, D, aj, E, ak, al int32
	var i, n int64
	F = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[F].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	E = 0
i:
	m.StepsLeft = b
	return E
d:
	ak = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	if l0 == o {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	e = m.T0[H].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	if e == 0 {
		goto d
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 10
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J == 18 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aj+D<<2))) = l0
e:
	E = c
	goto i
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K == 18 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	d = m.T0[L].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto o
	}
p:
	goto d
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ai+C<<2))) = l
	goto e
k:
	l = l0
	goto c
l:
	l = l0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	l = d
	goto c
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 18
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		goto q
	}
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn5022(m, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	if s != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
s:
	T = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
q:
	m.StepsLeft = b - 1
	q = Fn5022(m, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	if q == 0 {
		goto s
	}
	goto r
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < u {
		goto t
	}
	B = t
u:
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto p
t:
	v = 0
	k = v
	h = u
	w = v
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(V+k)))
	if f == 0 {
		g = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W != 18 {
		g = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == 0 {
		g = h
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if X == 18 {
		g = h
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y != 0 {
		goto w
	}
x:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z != 0 {
		goto y
	}
g:
	ac = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ae
b:
	A = w + 1
	if A < g {
		k = k + 4
		h = g
		w = A
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = af
	goto u
w:
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto x
y:
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5586(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, c, Y, o, Z, y, aa, z, ab, ac, A, ad, ae, h, B int32
	var C, D, E, F, p, af, G, H, i, I, d, j, J, ag, ah, ai int32
	var e, K, L, N, aj, O, P, f, Q, ak, k, l, al, am, an, ao int32
	var ap, R, S, T, U, q, r, s, t, u, v, aq, V, W, w, X int32
	var x, ar, as, at, au, av, aw, ax int32
	n = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	if l0 == n {
		goto b
	}
	if l1 != 2 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 1 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	if aa == 4 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if ad == 4 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, g+-48)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, g+-16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if R == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	S = Fn10596(m, R)
	a = m.M
	b = m.StepsLeft
	T = 0
	if T < S {
		goto p
	}
	U = T
q:
	q = U
r:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if base.B2i32(r == s)|base.B2i32(q <= 0) != 0 {
		goto e
	}
	if r == 0 {
		goto s
	}
	if s == 0 {
		goto t
	}
	t = r
	u = s
	v = q - 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = aq - V
	if W != 0 {
		X = W
		goto v
	}
	if v == 0 {
		goto e
	}
	w = 1
	if V != 0 {
		t = t + w
		u = u + w
		v = v - w
		goto u
	}
e:
	X = 0
v:
	x = X
f:
	m.StepsLeft = b - 1
	ar = Fn5585(m, l0, base.B2i32(x == 0))
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, au, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aw, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, al, k)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, an, l)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, g+-32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	I = H + i<<2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == j {
		e = i
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag == 4 {
		e = i
		goto h
	}
	m.StepsLeft = b - 1
	Fn5580(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ai
h:
	if e <= 0 {
		k = j
		l = d
		goto c
	}
	K = 1
	L = e - K
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != K {
		goto w
	}
	O = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = N + L<<2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if f == Q {
		k = j
		l = d
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == 4 {
		goto n
	}
	k = f
	l = d
	goto c
i:
	af = *(*int32)(unsafe.Add(a, uint32(p+E<<2-8)))
	G = af
	H = p
	i = F
	goto g
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto y
	}
	B = 1
	C = h - B
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == B {
		G = n
		H = D
		i = 0
		goto g
	}
	E = h
	F = C
	p = D
	goto i
l:
	z = o - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = o
	F = z
	p = ab
	goto i
y:
	k = 0
	l = n
	goto c
w:
	aj = *(*int32)(unsafe.Add(a, uint32(N+e<<2-8)))
	O = aj
	goto x
o:
	q = 0
	goto r
p:
	U = S
	goto q
s:
	x = -1
	goto f
t:
	x = 1
	goto f
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, c, s, y, e, t, z, A, l, B, d, n, f, C, g int32
	var D, E, o, F, G, H, u, I, q, J, i, K, L, N, O, P int32
	var Q, R, S, h, T, U, p, V, j, W, X, Y, Z, aa, ab, v int32
	var w, ac, ad, r int32
	k = 0
	x = m.G0
	c = x - 80
	m.G0 = c
	if l3 == k {
		d = k
		n = k
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn5470(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if s != 0 {
		d = s
		n = k
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l2
	t = 1
	m.StepsLeft = a - 1
	z = Fn5494(m, e, e, e, e, l0, 20, 1650, 2, e, l2, l3, e, e, 8757515, c - -64)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 <= z {
		d = e
		n = t
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn5484(m, l, l, l, 20, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = e
	n = t
b:
	m.StepsLeft = a - 1
	f = Fn5470(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	if n == 0 {
		goto i
	}
d:
	if d != 0 {
		goto j
	}
k:
	u = 0
	if f != 0 {
		v = f
		w = u
		goto e
	}
	r = u
f:
	m.G0 = c + 80
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
e:
	ac = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, v)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = w
	goto f
i:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	q = Fn5457(m, I, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5170(m, f, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	h = 0
	m.StepsLeft = a - 1
	T = Fn5494(m, h, h, h, h, l0, 20, 1651, 2, h, l2, l4, f, h, 8735915, c+16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		j = h
		goto c
	}
	p = 0
	m.StepsLeft = a - 1
	Fn5484(m, p, p, p, 20, p)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = h
c:
	if d != 0 {
		goto m
	}
n:
	Y = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[Y].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto o
	}
g:
	if i == 0 {
		r = j
		goto f
	}
	v = i
	w = j
	goto e
h:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	D = Fn5494(m, g, g, g, g, l0, 20, 1650, 2, g, l2, l4, g, g, 8757515, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 <= D {
		goto d
	}
	o = 0
	m.StepsLeft = a - 1
	Fn5484(m, o, o, o, 20, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
j:
	G = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
l:
	L = *(*int32)(unsafe.Add(b, _consts[84]))
	if 2 <= L {
		goto p
	}
q:
	m.StepsLeft = a - 1
	R = Fn5635(m, l1, d, f, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = R
	goto c
p:
	if d != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l2
	m.StepsLeft = a - 1
	Fn5633(m, 8757922, c+32)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l2
	m.StepsLeft = a - 1
	Fn5633(m, 8757970, c+48)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5635(m, l1, d, f, i, l5, l6)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = O
	goto c
m:
	W = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto n
o:
	aa = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5725(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, T, U, V, W, X, d, s, h, i, t, u, Y, j, v, Z int32
	var aa, ab, ac, w, ad, k, l, x, n, ae, af, ag, ah, ai, y, z int32
	var A, o, B, C, aj, p, ak, al, am, an, ao, ap, q, D, aq, E int32
	var ar, as, F, at, au, c, e, G, H, I, J, av, K, L, aw, f int32
	var N, O, P, Q, R, ax, S, ay, r, az, aA, aB, aC int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if y != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if F != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if c != 0 {
		goto m
	}
n:
	aB = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
e:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < s {
		goto o
	}
	n = d
p:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto h
o:
	h = 0
	i = d
	t = s
	u = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = *(*int32)(unsafe.Add(a, uint32(Y+h)))
	if j != 0 {
		goto r
	}
	k = i
	l = t
s:
	x = u + 1
	if x < l {
		h = h + 4
		i = k
		t = l
		u = x
		goto q
	}
	n = k
	goto p
r:
	v = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if v != 0 {
		goto t
	}
u:
	ab = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	k = w
	l = ad
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto u
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < z {
		goto v
	}
	E = y
w:
	ar = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto j
v:
	A = 0
	o = A
	B = z
	C = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	p = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	if p != 0 {
		goto y
	}
	q = B
z:
	D = C + 1
	if D < q {
		o = o + 4
		B = q
		C = D
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	E = aq
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	al = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = ap
	goto z
k:
	at = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto l
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e <= 0 {
		r = c
		goto b
	}
	G = 1
	H = e - G
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = H
	I = c + H<<2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if e != G {
		goto A
	}
	K = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	if J == 0 {
		r = c
		goto b
	}
	L = J
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5049(m, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f <= 0 {
		goto D
	}
	N = 1
	O = f - N
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Q = P + O<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	if f != N {
		goto E
	}
	S = 0
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = S
	if R != 0 {
		L = R
		goto C
	}
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = ay
b:
	az = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto n
A:
	av = *(*int32)(unsafe.Add(a, uint32(c+e<<2-8)))
	K = av
	goto B
E:
	ax = *(*int32)(unsafe.Add(a, uint32(P+f<<2-8)))
	S = ax
	goto F
}
func Fn5809(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, h, v, i, w, j, x, k, y, l, z, n, A, o, B int32
	var c, C, p, d, D, E, F, q, G, r, H, I, J, K, e, s int32
	var L, N, f, t, O, P, Q, R, S, T int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if g != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if h != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i != 0 {
		goto j
	}
k:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if j != 0 {
		goto l
	}
m:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if n != 0 {
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if o != 0 {
		goto t
	}
u:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if c != 0 {
		goto v
	}
w:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	L = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	f = s
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	O = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[O].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		f = t
		goto x
	}
b:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	m.StepsLeft = a - 1
	Fn5501(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	Fn5102(m, g, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5102(m, h, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn5102(m, i, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn5102(m, j, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn5102(m, k, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn5102(m, l, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn5102(m, n, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn5102(m, o, 2979)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto u
v:
	C = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 0 < C {
		goto y
	}
z:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	if r != 0 {
		goto A
	}
c:
	J = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto w
y:
	p = 0
	d = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)))
	E = *(*int32)(unsafe.Add(b, uint32(D+d)))
	m.StepsLeft = a - 1
	Fn5811(m, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = p + 1
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q < G {
		p = q
		d = d + 4
		goto B
	}
	goto z
A:
	H = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5811(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, c, g, p, q, r, s, h, t, d, i, u, v, w, x int32
	var j, e, k, y, z, A, l, B, C, n, D, E, F int32
	if l0 != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5812(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5812(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i != 0 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if j != 0 {
		goto m
	}
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if A != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5402(m, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	if C != 1 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if n == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5809(m, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	E = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
i:
	p = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	u = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto l
m:
	e = j
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	y = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto n
	}
	goto d
	goto d
}
func Fn5833(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, d, B, C, o, D, c, E, F, G, H, I, J, p, g int32
	var K, q, L, j, N, r, h, O, P, Q, R, S, T, k, s, t int32
	var U, V, u, W, v, X, f, Y, w, Z, aa, e, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, l, x, an, ao, y, ap, aq, i int32
	var z int32
	n = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	m.StepsLeft = b - 1
	B = Fn5978(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	if base.B2i32(l0 == n)|base.B2i32(B < o) == o {
		goto f
	}
	z = n
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return z
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[D].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	p = 0
	base.MemoryFill(m, c, p, int32(84))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	if g == p {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == 0 {
		goto j
	}
	r = q
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	S = Fn5835(m, l0, h, O, P, Q, R, h, h, h, d+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	switch S + 1 {
	case 0:
		goto b
	case 1:
		goto l
	default:
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al == 0 {
		i = c
		goto d
	}
m:
	m.StepsLeft = b - 1
	Fn5809(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == l {
		i = l
		goto d
	}
	m.StepsLeft = b - 1
	Fn5816(m, x)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	i = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	z = i
	goto g
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8541851, 8588614)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, G, H, I, 16, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = b - 1
	Fn5809(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	j = Fn5834(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	r = j
	goto k
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ac = Fn5836(m, l0, c, k)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	af = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	m.StepsLeft = b - 1
	aj = Fn5837(m, l0, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto b
	}
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s != 0 {
		goto q
	}
	e = 0
	m.StepsLeft = b - 1
	Fn5822(m, l0, 1757, e, e, 8565739, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
q:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	m.StepsLeft = b - 1
	Fn5832(m, d+12, l0, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	u = Fn5036(m, V, 8703502)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	m.StepsLeft = b - 1
	v = Fn5036(m, u, 8756649)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	f = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1757, f, f, v, s, f, f, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = b - 1
	Fn5816(m, y)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto o
}
func Fn6055(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aI, j, n, aa, k, aJ, p, ab, ac, ad, y, aK, aL, ae, aM int32
	var aN, aO, af, ag, d, aP, c, z, ah, ai, A, aj, ak, B, al, am int32
	var C, an, ao, D, ap, E, F, aq, ar, G, as, at, e, h, f, o int32
	var aQ, H, q, r, I, au, J, av, aw, K, s, L, t, ax, ay, az int32
	var N, O, u, aA, P, aB, aC, Q, g, i, aR, aD, aE, v, aS, R int32
	var S, aT, T, aU, aV, aF, aW, aX, aY, U, aZ, V, aG, w, a0, a1 int32
	var W, a2, a3, a4, a5, a6, X, Y, aH, x, a7, l int32
	Z = 0
	aI = m.G0
	j = aI - 32
	m.G0 = j
	n = -1
	if base.B2i32(l0 == Z)|base.B2i32(l1 == Z) != 0 {
		l = n
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k <= aa {
		goto h
	}
	af = aa
i:
	ag = 0
	if af != 0 {
		V = ag
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		V = ag
		goto e
	}
	aP = m.G0
	c = aP - 1024
	m.G0 = c
	if d != 0 {
		goto j
	}
	U = 0
k:
	m.G0 = c + 1024
	if U != 0 {
		V = U
		goto e
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	l = n
c:
	m.G0 = j + 32
	m.StepsLeft = b
	return l
l:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8596652
	x = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, x, x, x, x, 8461360, j+16)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = n
	goto c
h:
	if k <= 0 {
		goto m
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if aJ&8 != 0 {
		goto n
	}
	p = 20
o:
	if uint32(p) <= uint32(k) {
		goto l
	}
	ab = 1
	ac = int32(uint32(k+ab) >> (uint(ab) % 32))
	if uint32(p-ac) < uint32(k) {
		goto p
	}
	ad = ac + k
q:
	y = ad
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aL = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	ae = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, aK, y<<2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ae == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	af = aO
	goto i
m:
	y = 5
	goto r
n:
	p = 40
	goto o
p:
	ad = p
	goto q
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	l = n
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aG == 2147483647 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(a1+W<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if W == 0 {
		goto u
	}
	X = aG
	Y = W
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = X
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = X + aH
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y + aH
	l = Y
	goto c
j:
	z = 1023
	if (c^d)&3 != 0 {
		goto w
	}
	if d&3 == 0 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	if ah == 0 {
		goto y
	}
	ai = 1
	A = c + ai
	aj = 1022
	ak = 0
	B = d + ai
	if base.B2i32(B&3 == ak)|0 == ak {
		goto z
	}
	e = aj
	h = B
	f = A
	o = 1
d:
	if o == 0 {
		Q = f
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 0 {
		goto A
	}
	if uint32(e) < 4 {
		s = e
		L = h
		t = f
		goto g
	}
	H = e
	q = h
	r = f
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	au = -2139062144
	if (16843008-I|I)&au != au {
		ax = H
		ay = q
		az = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	J = 4
	av = r + J
	aw = q + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		q = aw
		r = av
		goto B
	}
	s = K
	L = aw
	t = av
g:
	if s == 0 {
		Q = t
		goto f
	}
	ax = s
	ay = L
	az = t
C:
	N = ax
	O = ay
	u = az
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aA)
	if aA == 0 {
		goto E
	}
	P = 1
	aB = u + P
	aC = N - P
	if aC != 0 {
		N = aC
		O = O + P
		u = aB
		goto D
	}
	Q = aB
f:
	g = 0
	i = Q
b:
	if g != 0 {
		goto F
	}
G:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1023)) = uint8(aR)
	m.StepsLeft = b - 1
	aD = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	aE = c + aD
	if aD != 0 {
		goto H
	}
	S = aE
I:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aT != 47 {
		aF = 8686401
		goto J
	}
	T = S
K:
	if T == c {
		goto L
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aV)
M:
	aF = c
J:
	aW = *(*int32)(unsafe.Add(a, _consts[86]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = aX
	goto k
w:
	s = z
	L = d
	t = c
	goto g
x:
	e = z
	h = d
	f = c
	o = 1
	goto d
y:
	g = z
	i = c
	goto b
z:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(al)
	if al == 0 {
		g = aj
		i = A
		goto b
	}
	am = 2
	C = c + am
	an = 1021
	ao = 0
	D = d + am
	if base.B2i32(D&3 == ao)|0 != ao {
		e = an
		h = D
		f = C
		o = 1
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ap)
	if ap == 0 {
		g = an
		i = C
		goto b
	}
	E = 3
	F = c + E
	aq = 1020
	ar = 0
	G = d + E
	if base.B2i32(G&E == ar)|0 != ar {
		e = aq
		h = G
		f = F
		o = 1
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(as)
	if as == 0 {
		g = aq
		i = F
		goto b
	}
	at = 4
	e = 1019
	h = d + at
	f = c + at
	o = 1
	goto d
A:
	g = e
	i = f
	goto b
E:
	g = N
	i = u
	goto b
F:
	base.MemoryFill(m, i, int32(0), g)
	goto G
H:
	v = aE
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS == 47 {
		T = v
		goto K
	}
	R = v - 1
	if uint32(c) < uint32(R) {
		v = R
		goto N
	}
	S = R
	goto I
L:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aU)
	goto M
t:
	*(*int32)(unsafe.Add(a, uint32(j))) = 8727575
	w = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, w, w, w, w, 8461360, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	l = n
	goto c
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	a3 = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = V
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	X = a6
	Y = a5
	goto v
}
func Fn6074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, P, g, d, Q, R, x, o, p, y, q, z, A, r, B, s int32
	var C, D, h, E, i, F, G, H, I, J, j, t, K, L, N, S int32
	var u, v, w, O, T, U, k, b, l, V, n, W, e int32
	f = 0
	P = m.G0
	g = P - 32
	m.G0 = g
	d = *(*int32)(unsafe.Add(c, uint32(l1)))
	if d == f {
		e = f
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	if Q != 38 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if R != 35 {
		goto e
	}
	x = d + 2
	o = int32(*(*uint8)(unsafe.Add(c, uint32(d)+2)))
	if o == 59 {
		goto h
	}
	if o != 120 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(d)+3)))
	if D == 59 {
		goto j
	}
	h = D
	E = f
	i = d + 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = E << 4
	G = 255
	H = h & G
	I = 48
	if uint32((h-I)&G) <= 9 {
		j = F + H - I
		goto f
	}
	J = F + H
	if uint32((h-97)&255) <= 5 {
		j = J - 87
		goto f
	}
	if 5 < uint32((h-65)&255) {
		goto l
	}
	j = J - 55
f:
	if 1114112 <= j {
		goto m
	}
	t = j
n:
	K = i + 1
	L = int32(*(*uint8)(unsafe.Add(c, uint32(K))))
	if L != 59 {
		h = L
		E = t
		i = K
		goto k
	}
	k = i + 2
	b = t
c:
	*(*int32)(unsafe.Add(c, uint32(l1))) = k
	if 1114112 <= b {
		goto o
	}
	if b <= 255 {
		goto p
	}
	if uint32(b-65536) < 4294957056 {
		goto q
	}
	if 8190 <= uint32(b-57344) {
		goto g
	}
	e = b
a:
	m.G0 = g + 32
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a - 1
	Fn6018(m, l0, 8, 0)
	c = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = f
	goto a
l:
	O = 0
	m.StepsLeft = a - 1
	Fn6018(m, l0, 6, O)
	c = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	k = i
	b = O
	goto c
d:
	k = v + w
	b = u
	goto c
h:
	u = f
	v = 1
	w = x
	goto d
r:
	N = 0
	m.StepsLeft = a - 1
	Fn6018(m, l0, 7, N)
	c = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	u = N
	v = 0
	w = q
	goto d
i:
	p = o
	y = f
	q = x
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 < uint32((p-48)&255) {
		goto r
	}
	z = 1114112
	A = y*10 + p&255 - 48
	if z <= A {
		goto t
	}
	r = A
u:
	B = 1
	s = q + B
	C = int32(*(*uint8)(unsafe.Add(c, uint32(s))))
	if C != 59 {
		p = C
		y = r
		q = s
		goto s
	}
	u = r
	v = B
	w = s
	goto d
t:
	r = z
	goto u
j:
	k = d + 4
	b = f
	goto c
m:
	t = 1114112
	goto n
b:
	m.StepsLeft = a
	return 0
o:
	*(*int32)(unsafe.Add(c, uint32(g))) = b
	l = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, 1, 9, 3, l, l, l, b, 8731757, g)
	c = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	e = l
	goto a
g:
	*(*int32)(unsafe.Add(c, uint32(g)+16)) = b
	n = 0
	m.StepsLeft = a - 1
	Fn6015(m, l0, 1, 9, 3, n, n, n, b, 8744836, g+16)
	c = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	e = n
	goto a
p:
	if 31 < b {
		goto v
	}
	if base.B2i32(int32(1)<<(uint(b)%32)&9728 == 0)|base.B2i32(13 < uint32(b)) != 0 {
		goto g
	}
	e = b
	goto a
v:
	e = b
	goto a
q:
	e = b
	goto a
}
func Fn6086(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, h, ab, c, u, v, ac, e, n, ad, ae, i, af, o, w, x int32
	var y, z, ag, ah, ai, A, B, p, C, aj, ak, D, q, E, F, al int32
	var G, H, I, am, j, J, K, L, an, N, O, ao, P, ap, aq, d int32
	var k, ar, as, Q, r, R, S, T, s, U, g, V, at, W, au, av int32
	var X, t, Y, Z, l, aw, ax, f, ay, az, aA, aB, aC int32
	_ = aB
	aa = m.G0
	h = aa - 16
	m.G0 = h
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(ab)+64))
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = u & -9
	if u&2 == 0 {
		goto c
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j <= 0 {
		goto g
	}
	J = 1
	K = j - J
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != J {
		goto h
	}
	N = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = L + K<<2
	ao = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	P = ao
j:
	m.StepsLeft = b - 1
	Fn6032(m, P)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if k != 0 {
		goto k
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k != 0 {
		goto m
	}
	r = l0 + 468
n:
	R = -1
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = S + aq
	if uint32(T) < uint32(S) {
		goto o
	}
	s = T
p:
	U = s + 20
	if uint32(U) < uint32(s) {
		goto q
	}
	g = U
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if base.B2i32(V == 0)|base.B2i32(uint32(g) < 1000001) != 0 {
		f = d
		goto b
	}
	if g != -1 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8755024
	l = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 114, 3, l, l, l, l, 8461360, h)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = ax
b:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if ay&64 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 249 < az-aA {
		goto d
	}
	m.StepsLeft = b - 1
	aB = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ac
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = ad - ae
	if uint32(i) < 81 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	o = Fn5127(m, af, i-80)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto u
	}
	z = i
v:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	Fn5139(m, ag, e, z)
	a = m.M
	b = m.StepsLeft
e:
	m.StepsLeft = b - 1
	ah = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 < ah {
		goto c
	}
	A = -1
	B = *(*int32)(unsafe.Add(a, uint32(c)+76))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(a, uint32(p)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	D = C + (aj - ak)
	if uint32(D) < uint32(C) {
		goto w
	}
	q = D
x:
	E = B + q
	if uint32(E) < uint32(B) {
		goto y
	}
	F = E
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al == 5 {
		goto A
	}
B:
	am = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am | 2
	goto f
u:
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	x = w + o
	if uint32(x) < uint32(w) {
		goto C
	}
	y = x
D:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	z = i - o
	goto v
C:
	y = -1
	goto D
a:
	m.StepsLeft = b
	return
w:
	q = A
	goto x
y:
	F = A
	goto z
A:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	H = q + G
	if uint32(H) < uint32(G) {
		goto E
	}
	I = H
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = I
	goto B
E:
	I = -1
	goto F
g:
	P = 0
	goto j
h:
	an = *(*int32)(unsafe.Add(a, uint32(L+j<<2-8)))
	N = an
	goto i
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	if ar&2 != 0 {
		f = d
		goto b
	}
	goto l
m:
	r = k + 76
	goto n
o:
	s = R
	goto p
q:
	g = R
	goto r
s:
	at = base.I32_div_u_s(g, V)
	W = -1
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = Q + (au - av)
	if uint32(X) < uint32(Q) {
		goto G
	}
	t = X
H:
	Y = t + as
	if uint32(Y) < uint32(t) {
		goto I
	}
	Z = Y
J:
	if uint32(at) <= uint32(Z) {
		f = d
		goto b
	}
	goto t
G:
	t = W
	goto H
I:
	Z = W
	goto J
}
func Fn6091(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, i, g, h, p, w, x, y, z, A, B, e, d int32
	var C, D, E, F, G, H, I, J, q, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, r, ac, ad, ae, af, ag int32
	var s, ah, ai, aj, ak, al, j, am, an, ao, t, k, u, l, ap, aq int32
	var ar, v, as, at, au int32
	_, _, _, _, _ = z, N, P, W, aq
	n = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = o
	i = o
	g = n
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h == 32 {
		goto c
	}
	if 2 <= uint32((h-9)&255) {
		goto i
	}
	if h != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w + p
j:
	t = g + 1
	if t < g {
		goto k
	}
	k = t
l:
	u = 1
	l = f + u
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap != 0 {
		f = l
		i = i + u
		g = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	aq = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = k
	goto g
m:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 34, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	goto m
c:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao + 1
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if g < 5 {
		e = c
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if x&64 != 0 {
		e = c
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < y-i {
		e = c
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = B
d:
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 101 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if D != 110 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if E != 99 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if F != 111 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G != 100 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H != 105 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if I != 110 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if J != 103 {
		goto b
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d + q
	K = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L == 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	P = Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T != 61 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn6059(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch aa - 34 {
	case 0:
		goto r
	default:
	case 5:
		goto s
	}
	m.StepsLeft = b - 1
	Fn6018(m, l0, 33, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	if h != 13 {
		goto n
	}
	goto c
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	N = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 75, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6031(m, l0, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn6093(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak == 39 {
		j = s
		goto f
	}
	v = s
	goto e
r:
	m.StepsLeft = b - 1
	Fn6023(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn6093(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 34 {
		j = r
		goto f
	}
	v = r
	goto e
k:
	k = 2147483647
	goto l
}
func Fn6133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, ah, e, c, ai, aj, ak, al, O, am, an, ao, ap, z, aq, ar int32
	var as, at, au, av, aw, P, A, d, ax, ay, az, aA, aB, B, aC, Q int32
	var C, R, D, i, j, E, aD, aE, S, T, U, s, t, aF, aG, aH int32
	var k, aI, l, aJ, V, aK, n, F, G, H, W, u, X, aL, o, I int32
	var J, K, Y, v, aM, aN, L, aO, aP, aQ, aR, aS, aT, w, aU, Z int32
	var aa, ab, f, p, aV, ac, aW, aX, x, aY, ad, ae, af, g, q, aZ int32
	var ag, a0, a1, h, a2, a3, a4, a5, y, a6, r int32
	_, _, _, _, _ = ao, aq, as, au, aw
	N = 0
	ah = m.G0
	e = ah - 16
	m.G0 = e
	c = -1
	m.StepsLeft = a - 1
	ai = Fn3139(m, l0, N, N)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		r = c
		goto c
	}
	m.StepsLeft = a - 1
	ak = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 60 {
		r = c
		goto c
	}
	O = 0
	m.StepsLeft = a - 1
	am = Fn3139(m, l0, O, O)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		r = c
		goto c
	}
	ao = 12717888
	ap = *(*int32)(unsafe.Add(b, _consts[87]))
	z = 0
	*(*int32)(unsafe.Add(b, _consts[87])) = z
	aq = 12717876
	ar = *(*int32)(unsafe.Add(b, _consts[88]))
	*(*int32)(unsafe.Add(b, _consts[88])) = z
	as = 12717892
	at = *(*int32)(unsafe.Add(b, _consts[89]))
	*(*int32)(unsafe.Add(b, _consts[89])) = z
	au = 12717896
	av = *(*int32)(unsafe.Add(b, _consts[90]))
	*(*int32)(unsafe.Add(b, _consts[90])) = 0
	aw = 12717884
	P = *(*int32)(unsafe.Add(b, _consts[91]))
	*(*int32)(unsafe.Add(b, _consts[91])) = 1
	A = 0
	m.StepsLeft = a - 1
	d = Fn5804(m, 3021, A, l0, A, A, 2144)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = ap
	*(*int32)(unsafe.Add(b, _consts[88])) = ar
	*(*int32)(unsafe.Add(b, _consts[89])) = at
	*(*int32)(unsafe.Add(b, _consts[90])) = av
	*(*int32)(unsafe.Add(b, _consts[91])) = P
	if P == 0 {
		goto i
	}
j:
	if d == 0 {
		r = c
		goto c
	}
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ay = Fn5754(m, d)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 1 {
		y = c
		goto d
	}
	m.StepsLeft = a - 1
	aA = Fn5786(m, d)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 1 {
		goto k
	}
	m.StepsLeft = a - 1
	B = Fn5788(m, d)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if B == 0 {
		y = c
		goto d
	}
	Q = 8522088
	C = 0
	R = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if R == C {
		s = Q
		t = C
		goto e
	}
	D = B + 1
	i = Q
	j = R
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		goto m
	}
	if j == E {
		goto h
	}
	m.StepsLeft = a - 1
	aD = Fn10497(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aE = Fn10497(m, E)
	b = m.M
	a = m.StepsLeft
	if aD == aE {
		goto h
	}
	s = i
	t = j
e:
	m.StepsLeft = a - 1
	aF = Fn10497(m, t)
	b = m.M
	a = m.StepsLeft
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	m.StepsLeft = a - 1
	aH = Fn10497(m, aG)
	b = m.M
	a = m.StepsLeft
	if aF-aH != 0 {
		y = c
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn5780(m, d, 8518958)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5780(m, d, 8421415)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if base.B2i32(k == 0)|base.B2i32(l == 0) != 0 {
		h = c
		goto b
	}
	V = 0
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if 9 < uint32((aK-48)&255) {
		u = V
		goto f
	}
	n = k + 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F == 0 {
		goto o
	}
	if uint32((F-48)&255) < 10 {
		n = n + 1
		goto n
	}
	if 25 < uint32((F&223-65)&255) {
		u = V
		goto f
	}
o:
	*(*int32)(unsafe.Add(b, uint32(e+12))) = n
	G = n
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	W = base.B2i32(H == 0)
	if H == 0 {
		u = W
		goto f
	}
	if uint32((H&223-65)&255) < 26 {
		G = G + 1
		goto p
	}
	u = W
f:
	if u == 0 {
		h = c
		goto b
	}
	X = 0
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if 9 < uint32((aL-48)&255) {
		v = X
		goto g
	}
	o = l + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if I == 0 {
		goto r
	}
	if uint32((I-48)&255) < 10 {
		o = o + 1
		goto q
	}
	if 25 < uint32((I&223-65)&255) {
		v = X
		goto g
	}
r:
	*(*int32)(unsafe.Add(b, uint32(e+8))) = o
	J = o
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	Y = base.B2i32(K == 0)
	if K == 0 {
		v = Y
		goto g
	}
	if uint32((K&223-65)&255) < 26 {
		J = J + 1
		goto s
	}
	v = Y
g:
	if v == 0 {
		h = c
		goto b
	}
	if l1 == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	aM = Fn4986(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = aM
	L = 0
	m.StepsLeft = a - 1
	aO = Fn10580(m, k, L, 10)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(aQ))) = aO
	m.StepsLeft = a - 1
	aR = Fn10580(m, l, 0, 10)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(aT)+4)) = aR
	w = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aU != 0 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(b, uint32(e)+8))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aY == 0 {
		h = L
		goto b
	}
	if x == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	ad = Fn10596(m, x)
	b = m.M
	a = m.StepsLeft
	ae = 0
	if ae < ad {
		goto x
	}
	af = ae
y:
	g = af
z:
	m.StepsLeft = a - 1
	q = Fn4978(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(q))) = 94489280513
	ag = q + 16
	if g != 0 {
		goto A
	}
B:
	a0 = 0
	*(*uint8)(unsafe.Add(b, uint32(g+ag))) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(a1)+12)) = q
	h = L
b:
	a2 = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[a2].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	m.T0[a4].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	y = h
d:
	m.StepsLeft = a - 1
	Fn5778(m, d)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	r = y
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, _consts[92])) = 1
	goto j
C:
	s = T
	t = C
	goto e
m:
	s = i
	t = j
	goto e
h:
	S = 1
	T = i + S
	U = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if U != 0 {
		D = D + S
		i = T
		j = U
		goto l
	}
	goto C
t:
	h = 0
	goto b
u:
	if w == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Z = Fn10596(m, w)
	b = m.M
	a = m.StepsLeft
	aa = 0
	if aa < Z {
		goto E
	}
	ab = aa
F:
	f = ab
G:
	m.StepsLeft = a - 1
	p = Fn4978(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(p))) = 94489280513
	ac = p + 16
	if f != 0 {
		goto H
	}
I:
	aW = 0
	*(*uint8)(unsafe.Add(b, uint32(f+ac))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(aX)+8)) = p
	goto v
D:
	f = 0
	goto G
E:
	ab = Z
	goto F
H:
	base.MemoryCopy(m, ac, w, f)
	goto I
w:
	g = 0
	goto z
x:
	af = ad
	goto y
A:
	base.MemoryCopy(m, ag, x, g)
	goto B
}
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[93]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<8+10513408+c&127<<1))))
	Z = *(*int32)(unsafe.Add(a, uint32(Y*12)+uint32(_consts[94])))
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
	C = *(*int32)(unsafe.Add(a, _consts[95]))
	if o < C {
		goto i
	}
	p = o
j:
	j = o
	q = 10469120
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
	ac = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[96])))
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
func Fn6335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, f, y, i, j, k, z, d, l, b, R, S, T, A, U, V int32
	var g, W, X, Y, Z, aa, ab, n, r, B, ac, ad, s, C, D, ae int32
	var E, F, e, af, t, ag, ah, ai, G, aj, ak, al, u, am, an, o int32
	var H, ao, ap, I, aq, h, v, p, q, J, w, K, L, N, ar, as int32
	var O, P, x int32
	var at, au, av int64
	Q = m.G0
	f = Q - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = l1
	j = l2
	k = 0
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = 2147483647
	if uint32(z) <= uint32(j) {
		goto h
	}
	d = j
i:
	l = 0
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	if b == l {
		p = l
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if R != 31153 {
		p = l
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		goto j
	}
k:
	A = 0
	m.StepsLeft = c - 1
	Fn6326(m, b, A, A)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d < 0 {
		goto l
	}
	g = 0
	if d == g {
		h = g
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if W == 0 {
		goto m
	}
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+96))
	if base.B2i32(at == 0) == 0 {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(d) < uint32(ab) {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	u = d
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	m.StepsLeft = c - 1
	am = Fn6330(m, b, 0)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av + base.I64_extend_i32_u(u-o)
	if am == -1 {
		goto u
	}
	if o != 0 {
		u = o
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
v:
	h = d
b:
	v = h
e:
	p = v
c:
	q = p
w:
	if q <= 0 {
		goto x
	}
	O = q + k
	P = j - d
	if P != 0 {
		i = i + q
		j = P
		k = O
		goto g
	}
	x = O
f:
	m.G0 = f + 16
	m.StepsLeft = c
	return x
h:
	d = z
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		p = l
		goto c
	}
	goto k
a:
	m.StepsLeft = c
	return 0
l:
	m.StepsLeft = c - 1
	Fn6326(m, b, -3, 8412441)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	goto w
m:
	m.StepsLeft = c - 1
	X = Fn6328(m, b)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		h = g
		goto b
	}
	goto n
o:
	m.StepsLeft = c - 1
	Z = Fn6329(m, b)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		h = g
		goto b
	}
	goto p
q:
	n = d
	r = i
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B != 0 {
		goto z
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	C = s
	D = s
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = B + D
	F = ae + (C - E)
	if uint32(F) < uint32(n) {
		goto B
	}
	e = n
C:
	if e != 0 {
		goto D
	}
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e + af
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au + base.I64_extend_i32_u(e)
	t = n - e
	if t == 0 {
		goto v
	}
	m.StepsLeft = c - 1
	ag = Fn6330(m, b, 0)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		n = t
		r = e + r
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai != 0 {
		goto F
	}
	G = 0
G:
	v = G
	goto e
z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	C = ac
	D = ad
	goto A
B:
	e = F
	goto C
D:
	base.MemoryCopy(m, E, r, e)
	goto E
F:
	G = d - t
	goto G
r:
	m.StepsLeft = c - 1
	ak = Fn6330(m, b, 0)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		h = g
		goto b
	}
	goto s
u:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap != 0 {
		goto H
	}
	I = H
I:
	v = I
	goto e
H:
	I = d - o
	goto I
x:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	w = *(*int32)(unsafe.Add(a, uint32(y)))
	K = f + 12
	if w == J {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(L != 31153)&base.B2i32(L != 7247) != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if K != 0 {
		goto J
	}
K:
	if N != -4 {
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(ar == 0)|k != 0 {
		x = k
		goto f
	}
	m.StepsLeft = c - 1
	Fn6336(m, l0, d, 8539623)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = -1
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	goto K
	goto d
}
func Fn6355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, x, y, z, A, j, B, C, D, E, F, G, H, k, c int32
	var l, n, I, d, J, K, L, N, O, P, f, o, Q, R, S, T int32
	var U, V, W, g, X, Y, p, Z, aa, ab, ac, ad, q, r, s, t int32
	var u, ae, af, ag, ah, e, v, ai, aj, h, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	_, _, _, _, _ = B, K, ag, ap, ar
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i&1 != 0 {
		goto e
	}
	j = i
f:
	if j&2 != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto h
	}
	g = 23
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	m.StepsLeft = b - 1
	X = Fn4978(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = X
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = Z | 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r&q != 0 {
		goto j
	}
	s = 2
k:
	t = r & 8
	if t != 0 {
		goto l
	}
	u = s
m:
	m.StepsLeft = b - 1
	ae = Fn6320(m, l0, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch ae {
	case 0:
		goto n
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	ar = Fn6317(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return 0
e:
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	x = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	y = Fn6316(m, l0, w, 8, x, 9, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = A
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	B = Fn6317(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D&8 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[97]))
	F = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	G = Fn6316(m, l0, E, 8, F, 9, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	m.StepsLeft = b
	return k
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(n) < uint32(c) {
		goto o
	}
	f = c
	o = l
p:
	if f != 0 {
		goto q
	}
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = S - T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = U + V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(W), float64(1.015))) + 23
	goto i
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	d = Fn4979(m, l, I+(c+n))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
		N = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = N + O
		P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = P
		o = d
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn6317(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, o+Q, R, f)
	goto r
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto s
	}
	h = p
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = h
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = al + (ak - h)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = am - an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ao&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn6317(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
n:
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn6317(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	s = 3
	goto k
l:
	u = q
	goto m
s:
	if e != 0 {
		goto u
	}
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = aj
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, v, v+ai-e, e)
	goto v
}
func Fn6371(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, A, c, B, C, D, j, o, p, E, F, q, G, k, r, H int32
	var s, I, J, K, L, f, N, O, g, P, l, Q, R, S, T, U int32
	var V, d, e, W, t, u, v, h, w, n, x, X, Y, Z, y, aa int32
	var ab, ac, ad, ae, af, ag, z, ah, ai, aj int32
	_ = U
	i = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 15
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	m.StepsLeft = b - 1
	C = Fn709(m, B, 8647839, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if o == 8 {
		goto e
	}
	k = j
	r = o
f:
	switch r - 7 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		f = 0
	}
c:
	m.StepsLeft = b - 1
	N = Fn6372(m, f, 8400776, 6, c+40)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(g-16) <= 4294967287 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if base.B2i32(l == -15)|base.B2i32(l == 15)|base.B2i32(l == 31) == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	R = Fn6373(m, f, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	U = Fn718(m, l1, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d-52))) = 3104
	*(*int32)(unsafe.Add(a, uint32(d-56))) = 3105
	e = d - 32
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	t = d - 24
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d-28))) = v
	h = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = 15
	if h < v {
		goto k
	}
	n = g + h - w
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n
	x = d - 88
	m.StepsLeft = b - 1
	X = Fn2092(m, x, n)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto m
	}
	if base.B2i32(u == 0)|base.B2i32(h != -15) != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	ad = Fn2096(m, x, ab, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto n
	}
	z = 0
	m.StepsLeft = b - 1
	Fn10345(m, z, 2, 8691408, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4930(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	f = 10397548
	goto c
e:
	p = 0
	m.StepsLeft = b - 1
	Fn10345(m, p, 8192, 8598118, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if F != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	k = q
	r = G
	goto f
h:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+56))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	f = H
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn4474(m, 8669136, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8641526, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	n = h - g + w
	goto l
m:
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn10345(m, y, 2, 8403439, y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4930(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto b
}
func Fn6460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn689(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn689(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 12718924
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn696(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn672(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[100])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn6456(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn6456(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn6423(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn6416(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn6401(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[102]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn527(m, af, w, 8481610, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6461(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, j, H, e, I, J, k, l, K, n, f, L, N, o int32
	var p, O, q, r, g, P, s, Q, R, t, S, u, T, h, v, i int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, w, ag, ah, ai int32
	var aj, ak, al, am, an, x, y, z, A, B, C, D, E, F, ao int32
	_ = ag
	d = 0
	G = m.G0
	c = G - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto g
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn689(m, e, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		x = e
		y = k
		goto d
	}
	n = l
i:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn689(m, f, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		x = f
		y = o
		goto d
	}
	q = p
k:
	r = 12718924
	if j == 2 {
		h = r
		goto c
	}
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch P - 1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	}
	s = 3
	m.StepsLeft = b - 1
	Q = Fn696(m, g, c+284, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto n
	}
	z = g
	A = s
	B = 1
o:
	C = B
	D = z
	E = A
	F = 9
p:
	m.StepsLeft = b - 1
	Fn672(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = c + 288
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = d
		E = d
		F = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	z = x
	A = y
	B = 4
	goto o
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	n = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	q = N
	goto k
c:
	*(*int32)(unsafe.Add(a, _consts[100])) = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U + 1
	*(*int32)(unsafe.Add(a, uint32(c+272))) = i
	m.StepsLeft = b - 1
	V = Fn6456(m, c+280, n)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto q
	}
	m.StepsLeft = b - 1
	Y = Fn6456(m, c+276, q)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+280))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+276))
	m.StepsLeft = b - 1
	ad = Fn6426(m, ab, ac, c+272, v)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+272))
	m.StepsLeft = b - 1
	aj = Fn6416(m, ai, v)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
b:
	m.StepsLeft = b - 1
	Fn6401(m, c+280)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+276)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+272)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[100])) = 0
	goto e
f:
	if 0 <= u {
		h = c + 284
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 3, 8604362, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)+284))
	u = S
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 0
	h = r
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = t
	u = t
	goto f
q:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	af = *(*int32)(unsafe.Add(a, _consts[102]))
	w = 0
	m.StepsLeft = b - 1
	ag = Fn527(m, af, w, 8481595, w)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, g, F, G, H, h, I, i, J, K, L, N, j, O, k, P int32
	var Q, R, S, T, U, V, l, W, n, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, o, ag, ah, ai, p, aj, ak, f, al, am, an, d int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto j
	}
	g = c
k:
	d = g
b:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return c + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
e:
	c = c + 1
	goto h
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = c
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ae&16 == 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+44)))
	if ag&1 != 0 {
		goto o
	}
	p = o
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = an
	goto c
r:
	m.StepsLeft = b - 1
	T = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		d = l2
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	n = Fn6668(m, V, l, W-l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(Y)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3457
	goto c
f:
	m.StepsLeft = b - 1
	K = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = l2
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	k = Fn6668(m, N, j, O-j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3462
	goto c
g:
	if e == 62 {
		goto s
	}
	if e == 47 {
		goto r
	}
	if e != 32 {
		goto e
	}
	goto f
i:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 13 < uint32(e) {
		goto g
	}
	if e != 0 {
		goto t
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if q == 1 {
		goto u
	}
	m.StepsLeft = b - 1
	x = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	z = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = l2
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, B, c, 45)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
t:
	if int32(1)<<(uint(e)%32)&13824 == 0 {
		goto g
	}
	goto f
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	Fn6730(m, t, v, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return l2
	}
a:
	m.StepsLeft = b
	return 0
j:
	g = l2
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	m.StepsLeft = b - 1
	F = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = l2
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	i = Fn6668(m, H, h, I-h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = ai
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if am != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn6797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, w, x, y, z, A, B, C, D, E, n, F, G, H, o int32
	var I, J, h, K, L, N, e, O, P, Q, R, S, f, p, i, T int32
	var q, r, U, V, W, j, X, Y, Z, s, aa, ab, ac, ad, ae, t int32
	var af, ag, ah, u, ai, aj, k, ak, al, am, an, ao, ap, aq, l, ar int32
	var as, v, d int32
	_ = T
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto f
	}
	v = c
g:
	d = v
b:
	m.StepsLeft = b
	return d
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	U = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		d = l2
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if W == 1 {
		goto i
	}
	m.StepsLeft = b - 1
	an = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, ap, c, 45)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	l = c
c:
	c = l + 1
	goto d
h:
	if g != 13 {
		goto j
	}
	e = c + 1
	if uint32(l2) <= uint32(e) {
		goto k
	}
	m.StepsLeft = b - 1
	Q = Fn6744(m, l0, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		d = l2
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = 10
	*(*uint8)(unsafe.Add(a, uint32(S-1))) = uint8(f)
	p = c + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = p
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	T = base.B2i32(i == f)
	if i == f {
		goto l
	}
	q = e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = q
	if i == f {
		goto n
	}
	r = c
o:
	l = r
	goto c
j:
	if g != 62 {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	m.StepsLeft = b - 1
	w = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = l2
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if D&16 == 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+44)))
	if F&1 != 0 {
		goto r
	}
	o = n
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	h = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	if h == 0 {
		goto t
	}
	base.MemoryFill(m, h, int32(0), int32(48))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = N
	m.StepsLeft = b
	return c + 1
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = H
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if L != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
k:
	m.StepsLeft = b - 1
	O = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3477
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3425
	m.StepsLeft = b
	return e
l:
	q = p
	goto m
n:
	r = e
	goto o
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if X != 0 {
		goto u
	}
	s = j
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ad&16 == 0 {
		goto w
	}
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t)+44)))
	if af&1 != 0 {
		goto y
	}
	u = t
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, u, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	if k == 0 {
		goto A
	}
	base.MemoryFill(m, k, int32(0), int32(48))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = am
	m.StepsLeft = b
	return l2
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = Z
	goto v
w:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = ah
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if al != 0 {
		d = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
f:
	v = l2
	goto g
}
func Fn6874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, d, e, aV, h, F, G, H, aW, i, I, J, K, j, L, N int32
	var O, aX, k, aY, P, Q, R, l, S, n, T, aZ, a0, o, U, V int32
	var W, X, a1, p, Y, Z, a2, a3, q, aa, ab, ac, ad, r, ae, s int32
	var af, a4, a5, t, ag, ah, ai, aj, a6, u, ak, al, a7, a8, a9, ba int32
	var am, bb, an, ao, ap, v, aq, w, ar, bc, bd, x, as, at, au, av int32
	var be, y, aw, ax, bf, bg, bh, bi, ay, az, aA, bj, z, aB, aC, aD int32
	var A, f, bk, aE, bl, aF, g, bm, aG, aH, aI, B, aJ, C, aK, bn int32
	var bo, D, aL, aM, aN, aO, bp, E, aP, aQ, bq, br, aR, aS, aT, bs int32
	var bt, bu, c int32
	_, _ = a3, br
	aU = m.G0
	d = aU - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aV&1 != 0 {
		goto p
	}
	q = e - 179
	if 10 < uint32(q) {
		goto e
	}
	aa = int32(1) << (uint(q) % 32)
	if aa&161 != 0 {
		goto c
	}
	if aa&66 == 0 {
		goto q
	}
	am = 0
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, am)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	v = base.B2i32(ap == an)
	aq = ao
	w = an
	ar = ap
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto r
	}
	x = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = as - 179
	if int32(1)<<(uint(at)%32)&165 != 0 {
		goto t
	}
	au = 0
u:
	av = 0
	if base.B2i32(au == av)&base.B2i32(as != 101) == av {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	y = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax == y {
		x = y
		goto s
	}
	v = 0
	aq = aw
	w = y
	ar = ax
	goto f
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	bt = Fn6876(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	c = bt
	goto a
d:
	aT = 1
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, aT)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	c = aT
	goto a
h:
	aR = e - 31
	if int32(1)<<(uint(aR)%32)&1553 != 0 {
		goto x
	}
	aS = 0
y:
	if aS != 0 {
		goto d
	}
	if e != 101 {
		goto g
	}
	goto d
c:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(az)))
	z = bj + aA<<2 - 4
	aB = aA + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 0
	aD = aB - 1
	if aD == aC {
		g = aC
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+4))
	switch f - 184 {
	case 0, 2:
		goto A
	case 1:
		goto j
	default:
	}
	if f != 179 {
		goto j
	}
A:
	bk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bk == 2 {
		g = A
		goto i
	}
j:
	aE = 0
	if base.B2i32(197 < uint32(f))|0 == aE {
		goto B
	}
	aF = 0
C:
	if base.B2i32(aF != 0) == 0 {
		z = z - 4
		aB = aD
		goto z
	}
	g = aE
i:
	if g == 0 {
		goto D
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	B = base.B2i32(aI == aG)
	aJ = aH
	C = aG
	aK = aI
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto E
	}
	D = C
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = aL - 179
	if int32(1)<<(uint(aM)%32)&165 != 0 {
		goto G
	}
	aN = 0
H:
	aO = 0
	if base.B2i32(aN == aO)&base.B2i32(aL != 101) == aO {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	E = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ == E {
		D = E
		goto F
	}
	B = 0
	aJ = aP
	C = E
	aK = aQ
	goto k
p:
	h = e - 178
	if 11 < uint32(h) {
		goto h
	}
	F = int32(1) << (uint(h) % 32)
	if F&322 == 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	i = aW + H<<2 - 4
	I = H + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 0
	K = I - 1
	if K == J {
		k = J
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(e == N)&base.B2i32(L == 2) != 0 {
		k = j
		goto l
	}
	O = 0
	m.StepsLeft = b - 1
	aX = Fn6886(m, N, L, 64)
	a = m.M
	b = m.StepsLeft
	if aX == O {
		i = i - 4
		I = K
		goto L
	}
	k = O
l:
	if k == 0 {
		goto M
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	l = base.B2i32(R == P)
	S = Q
	n = P
	T = R
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto N
	}
	o = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = U - 179
	if int32(1)<<(uint(V)%32)&165 != 0 {
		goto P
	}
	W = 0
Q:
	X = 0
	if base.B2i32(W == X)&base.B2i32(U != 101) == X {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	p = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z == p {
		o = p
		goto O
	}
	l = 0
	S = Y
	n = p
	T = Z
	goto m
K:
	if F&2180 != 0 {
		goto d
	}
	if h != 0 {
		goto h
	}
	goto c
M:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 25)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		c = 1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	a3 = Fn2339(m, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	c = 1
	goto a
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+T<<2-4)))
	l = 1
	n = a0
	goto m
P:
	W = base.B2i32(uint32(V) <= 7)
	goto Q
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a1 == 2 {
		goto T
	}
	goto S
e:
	ay = e - 35
	if base.B2i32(6 < uint32(ay))|base.B2i32(int32(1)<<(uint(ay)%32)&97 == 0) != 0 {
		goto g
	}
	goto c
q:
	if q != 10 {
		goto e
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	r = base.B2i32(ad == ab)
	ae = ac
	s = ab
	af = ad
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto U
	}
	t = s
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ah = ag - 179
	if int32(1)<<(uint(ah)%32)&165 != 0 {
		goto W
	}
	ai = 0
X:
	aj = 0
	if base.B2i32(ai == aj)&base.B2i32(ag != 101) == aj {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	Fn6865(m, l0)
	a = m.M
	b = m.StepsLeft
	u = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al == u {
		t = u
		goto V
	}
	r = 0
	ae = ak
	s = u
	af = al
	goto n
aa:
	m.StepsLeft = b - 1
	a7 = Fn6863(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	c = 1
	goto a
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+af<<2-4)))
	r = 1
	s = a5
	goto n
W:
	ai = base.B2i32(uint32(ah) <= 7)
	goto X
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a6 == 2 {
		goto aa
	}
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+144)) = 3
	c = 1
	goto a
ac:
	base.MemoryCopy(m, d, l1, int32(48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 189
	m.StepsLeft = b - 1
	bf = Fn6863(m, l0, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3519
	c = am
	goto a
r:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+ar<<2-4)))
	v = 1
	w = bd
	goto f
t:
	au = base.B2i32(uint32(at) <= 7)
	goto u
v:
	be = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if be == 2 {
		goto ac
	}
	goto w
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+144)) = 3
	c = 1
	goto a
B:
	bl = *(*int32)(unsafe.Add(a, uint32(f<<5)+uint32(_consts[103])))
	aF = bl & 64
	goto C
o:
	c = base.B2i32(g == 0)
	goto a
D:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 25)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto o
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	br = Fn2339(m, bq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3518
	goto o
E:
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+aK<<2-4)))
	B = 1
	C = bo
	goto k
G:
	aN = base.B2i32(uint32(aM) <= 7)
	goto H
I:
	bp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bp == 2 {
		goto ae
	}
	goto J
x:
	aS = base.B2i32(uint32(aR) <= 10)
	goto y
}
func Fn7401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, ac, ad, n, G, o, p, H, ae, I, i, af, q, J, r int32
	var s, K, ag, L, j, ah, t, N, u, v, O, ai, P, k, aj, ak int32
	var al, d, am, an, ao, ap, Q, w, R, x, y, aq, ar, S, z, T int32
	var A, B, as, at, au, C, av, aw, ax, ay, az, aA, aB, U, f, V int32
	var l, aC, W, g, aD, X, aE, e, aF, Y, aG, D, aH, aI, Z, E int32
	var aJ, h, F, aK, aa int32
	_, _, _, _, _ = at, av, ax, az, aB
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ab
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 0 {
		goto n
	}
	at = 12717888
	au = *(*int32)(unsafe.Add(a, _consts[87]))
	C = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = C
	av = 12717876
	aw = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = C
	ax = 12717892
	ay = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = C
	az = 12717896
	aA = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	aB = 12717884
	U = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = 1
	f = -1
	if l0 == 0 {
		h = f
		goto b
	}
	if l0 == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V == 0 {
		goto j
	}
	l = V
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aC == 1 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if W != 0 {
		l = W
		goto o
	}
j:
	g = 0
q:
	if g == 0 {
		h = f
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aD == 18 {
		h = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if X == 0 {
		h = f
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	e = m.T0[aE].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e == 0 {
		h = f
		goto b
	}
	Y = 0
	base.MemoryFill(m, e+16, Y, int32(76))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = l2 | 32768
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG == 18 {
		E = f
		goto k
	}
	m.StepsLeft = b - 1
	D = Fn5660(m, e, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if D < 0 {
		E = D
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 0 < aI {
		goto r
	}
	Z = D
s:
	E = Z
k:
	m.StepsLeft = b - 1
	Fn5659(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = E
b:
	*(*int32)(unsafe.Add(a, _consts[87])) = au
	*(*int32)(unsafe.Add(a, _consts[88])) = aw
	*(*int32)(unsafe.Add(a, _consts[89])) = ay
	*(*int32)(unsafe.Add(a, _consts[90])) = aA
	*(*int32)(unsafe.Add(a, _consts[91])) = U
	if U == 0 {
		goto t
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aa = aK + 1
	if aa == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
l:
	m.StepsLeft = b
	return h
n:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac != 1 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ad == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = 8562020
	if n == G {
		goto v
	}
	if n == 0 {
		goto w
	}
	o = n
	p = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != ae {
		goto y
	}
	I = 1
	if H != 0 {
		o = o + I
		p = p + I
		goto x
	}
	i = 1
g:
	if i == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+36))
	q = *(*int32)(unsafe.Add(a, uint32(af)+8))
	J = 8562028
	if q == J {
		goto z
	}
	if q == 0 {
		goto A
	}
	r = q
	s = J
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if K != ag {
		goto C
	}
	L = 1
	if K != 0 {
		r = r + L
		s = s + L
		goto B
	}
	j = 1
h:
	if j == 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn6186(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7402(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = al
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6186(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7402(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 1 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != 0 {
		d = Q
		goto e
	}
m:
	w = d
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if R != 0 {
		d = R
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if c == x {
		goto G
	}
	if x != 0 {
		w = x
		goto F
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4470(m, y, 8686027, y)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = y
	goto e
f:
	z = c
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if T != 0 {
		c = T
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if l0 == A {
		goto I
	}
	if A != 0 {
		z = A
		goto H
	}
	B = 0
	m.StepsLeft = b - 1
	Fn4470(m, B, 8686027, B)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = B
	goto c
d:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar != 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != 0 {
		c = S
		goto c
	}
	goto f
v:
	i = 1
	goto g
w:
	i = 0
	goto g
y:
	i = 0
	goto g
z:
	j = 1
	goto h
A:
	j = 0
	goto h
C:
	j = 0
	goto h
D:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	t = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	N = 8562060
	if t == N {
		goto J
	}
	if t == 0 {
		goto K
	}
	u = t
	v = N
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O != ai {
		goto M
	}
	P = 1
	if O != 0 {
		u = u + P
		v = v + P
		goto L
	}
	k = 1
i:
	if k == 0 {
		goto d
	}
	goto E
J:
	k = 1
	goto i
K:
	k = 0
	goto i
M:
	k = 0
	goto i
a:
	m.StepsLeft = b
	return 0
G:
	d = 0
	goto e
I:
	c = 0
	goto c
p:
	g = l
	goto q
r:
	Z = -1
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	goto u
}
func Fn7586(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var X, f, v, g, Y, k, w, Z, d, x, y, aa, z, ab, ac, A int32
	var ad, B, C, D, ae, E, af, F, ag, G, ah, H, ai, I, aj, J int32
	var ak, K, al, L, am, N, an, ao, ap, O, aq, b, l, P, Q, n int32
	var e, R, ar, as, o, p, at, S, q, T, h, i, au, U, av, aw int32
	var V, r, W, s, t, ax, j, u, ay, az int32
	_, _ = ar, ay
	X = m.G0
	f = X - 16
	m.G0 = f
	if l0 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if g == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 16
d:
	m.G0 = f + 16
	m.StepsLeft = c
	return
b:
	k = 0
	if l2 == k {
		d = k
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if w == 0 {
		d = k
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+24)))
	d = base.B2i32(Z == 2)
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch x - 1 {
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
	default:
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9, 13:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 14, 16:
		goto w
	case 17:
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8604433, f)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
a:
	if l2 == 0 {
		u = b
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == 0 {
		u = b
		goto g
	}
	if l == 0 {
		j = b
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if P != 0 {
		goto y
	}
	Q = 10786296
z:
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	if n == 0 {
		j = b
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R == 0 {
		goto A
	}
	o = R
B:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	S = *(*int32)(unsafe.Add(a, uint32(p+(at|o)<<2)))
	if S == -1 {
		goto h
	}
	q = S + p
	T = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if T == e {
		s = q
		goto i
	}
	h = q
	i = T
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(au != o) != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U != av {
		goto j
	}
	m.StepsLeft = c - 1
	aw = Fn10583(m, i+16, e+16, U)
	a = m.M
	c = m.StepsLeft
	if aw == 0 {
		s = h
		goto i
	}
j:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if V == -1 {
		goto h
	}
	r = V + p
	W = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if W != e {
		h = r
		i = W
		goto C
	}
	s = r
i:
	t = s
D:
	if t == 0 {
		j = b
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	j = ax
c:
	u = j
g:
	m.StepsLeft = c - 1
	ay = Fn7626(m, l1, u, l0, l2)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	goto d
r:
	if d != 0 {
		goto E
	}
	O = 12720652
F:
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	b = aq
	goto a
x:
	ao = *(*int32)(unsafe.Add(a, _consts[104]))
	b = ao
	goto a
u:
	if d != 0 {
		goto G
	}
	N = 12721364
H:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	b = an
	goto a
t:
	if d != 0 {
		goto I
	}
	L = 12720508
J:
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	b = am
	goto a
n:
	if d != 0 {
		goto K
	}
	K = 12721260
L:
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	b = al
	goto a
w:
	if d != 0 {
		goto M
	}
	J = 12721460
N:
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	b = ak
	goto a
o:
	if d != 0 {
		goto O
	}
	I = 12721556
P:
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	b = aj
	goto a
p:
	if d != 0 {
		goto Q
	}
	H = 12721652
R:
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	b = ai
	goto a
q:
	if d != 0 {
		goto S
	}
	G = 12721252
T:
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	b = ah
	goto a
m:
	if d != 0 {
		goto U
	}
	F = 12721156
V:
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	b = ag
	goto a
l:
	if d != 0 {
		goto W
	}
	E = 12720960
X:
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	b = af
	goto a
k:
	if d != 0 {
		goto Y
	}
	D = 12721056
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	b = ae
	goto a
s:
	if d != 0 {
		goto aa
	}
	z = 12721268
ab:
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	b = ab
	goto a
v:
	if d != 0 {
		goto ac
	}
	y = 12720652
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	b = aa
	goto a
ac:
	y = 12720700
	goto ad
aa:
	z = 12721316
	goto ab
Y:
	ac = *(*int32)(unsafe.Add(a, _consts[105]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A == 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	ad = Fn6525(m, A, ac)
	a = m.M
	c = m.StepsLeft
	B = ad
af:
	if B != 0 {
		goto ag
	}
	C = 12721104
ah:
	D = C
	goto Z
ae:
	B = 0
	goto af
ag:
	C = 12721152
	goto ah
W:
	E = 12721008
	goto X
U:
	F = 12721204
	goto V
S:
	G = 12721256
	goto T
Q:
	H = 12721700
	goto R
O:
	I = 12721604
	goto P
M:
	J = 12721508
	goto N
K:
	K = 12721264
	goto L
I:
	L = 12720556
	goto J
G:
	N = 12721412
	goto H
f:
	m.StepsLeft = c
	return
E:
	O = 12720704
	goto F
y:
	Q = P
	goto z
A:
	m.StepsLeft = c - 1
	ar = Fn4485(m, e)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = as
	goto B
h:
	t = 0
	goto D
}
func Fn7679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, t, u, h, v, w, x, n, e, d, y, o, p, z, i int32
	var A, B, C, q, D, j, E, F, G, H, k, I, l, J, K, L int32
	var f, r, N, O, P, Q, R, S, T, U, c int32
	s = m.G0
	g = s - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 321 <= uint32(u) {
		goto d
	}
	n = l1 & 1048576
	if n != 0 {
		goto e
	}
	e = 1072
f:
	m.StepsLeft = b - 1
	d = Fn4978(m, (e+24)&1272)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if e != 0 {
		goto g
	}
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(z)
	m.StepsLeft = b - 1
	i = Fn6260(m, d, g+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
c:
	if i == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	k = Fn6261(m, H, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	O = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	P = Fn6253(m, i, r+16, N, f, f, k, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6262(m, k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if 0 <= P {
		c = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if S != 0 {
		c = f
		goto a
	}
	if l1&268435456 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = f
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
d:
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 0 {
		c = h
		goto a
	}
	if l1&268435456 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = h
	goto a
m:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		c = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = h
	goto a
e:
	e = 1097
	goto f
g:
	if n != 0 {
		goto o
	}
	p = 10806704
p:
	base.MemoryCopy(m, o, p, e)
	goto h
o:
	p = 10805600
	goto p
i:
	j = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if E != 0 {
		c = j
		goto a
	}
	if l1&268435456 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = j
	goto a
q:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = j
	goto a
j:
	l = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J != 0 {
		c = l
		goto a
	}
	if l1&268435456 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = l
	goto a
s:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = l
	goto a
k:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = f
	goto a
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, e, f, j, v, w, x, y, g, k, z, A, B, l, C int32
	var D, E, n, F, G, H, I, J, K, L, c, N, O, P, Q, R int32
	var S, T, o, U, p, V, q, W, r, X, Y, Z, aa, s, ab, h int32
	var i, ac, t, ad int32
	var ae, af, ag, ah int64
	_, _, _ = J, S, Y
	u = m.G0
	d = u - 32
	m.G0 = d
	e = d + 20
	f = -264
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = f + 12
	if j == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	if v != l1 {
		f = j
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y == 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch D - 6 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4664(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
i:
	if l2&268435456 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Y = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
c:
	if l3 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aa != 7 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l2&134217728 != 0 {
		goto m
	}
	if s != 2 {
		goto a
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	h = Fn4501(m, ab, 8419624, 7)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if t&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	af = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(e))) = af
	goto f
g:
	g = -264
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = g + 12
	if k == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	if z != 516 {
		g = k
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
q:
	goto h
p:
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	ah = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	goto q
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(E)+16))
	F = *(*int32)(unsafe.Add(a, uint32(n)+224))
	if F != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if l2&268435456 != 0 {
		goto r
	}
	if l2&134217728 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
b:
	m.StepsLeft = b
	return
r:
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	I = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	J = Fn527(m, I, 0, 8571759, d+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	P = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == -1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	r = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto c
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	R = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	S = Fn527(m, R, 0, 8707157, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	p = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	if o&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
x:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
w:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
m:
	if s == 1 {
		goto n
	}
	goto a
	goto a
}
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var o, e, X, x, y, p, q, r, s, Y, z, A, B, t, u, j int32
	var k, Z, C, aa, D, E, f, ab, ac, ad, ae, F, G, H, v, g int32
	var h, af, I, ag, J, ah, K, L, N, O, P, w, c, d, ai, Q int32
	var aj, R, ak, S, al, T, am, U, an, V, W, i, l, ao, ap, aq int32
	var n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l1 + o
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	switch X - 2 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
d:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n - l1
	goto d
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch ae - 8 {
	case 0:
		goto g
	default:
		goto d
	case 8:
		goto h
	}
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch x - 8 {
	case 0:
		goto i
	default:
		goto d
	case 8:
		goto j
	}
b:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(x)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ac != 4 {
		n = f
		goto a
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	n = f
	goto a
j:
	B = l1 + 2
	if l2 != 0 {
		goto k
	}
	t = B
l:
	if l2 != 0 {
		goto m
	}
	u = l1 + 4
n:
	if uint32(e) <= uint32(u) {
		f = t
		goto b
	}
	j = u
	k = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Z)
	C = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j+C))))
	*(*uint8)(unsafe.Add(a, uint32(k+C))) = uint8(aa)
	D = k + 2
	E = j + 4
	if uint32(E) < uint32(e) {
		j = E
		k = D
		goto o
	}
	f = D
	goto b
i:
	y = l1 + 1
	if l2 != 0 {
		goto p
	}
	p = y
q:
	if l2 != 0 {
		goto r
	}
	q = l1 + 2
s:
	if uint32(e) <= uint32(q) {
		f = p
		goto b
	}
	r = q
	s = p
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Y)
	z = s + 1
	A = r + 2
	if uint32(A) < uint32(e) {
		r = A
		s = z
		goto t
	}
	f = z
	goto b
p:
	p = l1
	goto q
r:
	q = y
	goto s
k:
	t = l1
	goto l
m:
	u = B
	goto n
c:
	ao = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(l)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ap != 6 {
		n = i
		goto a
	}
	aq = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aq)
	n = i
	goto a
h:
	if l2 != 0 {
		goto u
	}
	N = 6
v:
	O = l1 + N
	P = 48
	if l2 != 0 {
		goto w
	}
	w = 8
x:
	if uint32(o) <= uint32(w) {
		i = O
		l = P
		goto c
	}
	c = l1 + w
	d = O
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ai)
	Q = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+Q))))
	*(*uint8)(unsafe.Add(a, uint32(d+Q))) = uint8(aj)
	R = 2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+R))))
	*(*uint8)(unsafe.Add(a, uint32(d+R))) = uint8(ak)
	S = 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+S))))
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(al)
	T = 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+T))))
	*(*uint8)(unsafe.Add(a, uint32(d+T))) = uint8(am)
	U = 5
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+U))))
	*(*uint8)(unsafe.Add(a, uint32(d+U))) = uint8(an)
	V = d + 6
	W = c + 8
	if uint32(W) < uint32(e) {
		c = W
		d = V
		goto y
	}
	i = V
	l = P
	goto c
g:
	if l2 != 0 {
		goto z
	}
	F = 3
A:
	G = l1 + F
	H = 24
	if l2 != 0 {
		goto B
	}
	v = 4
C:
	if uint32(o) <= uint32(v) {
		i = G
		l = H
		goto c
	}
	g = l1 + v
	h = G
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(af)
	I = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g+I))))
	*(*uint8)(unsafe.Add(a, uint32(h+I))) = uint8(ag)
	J = 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g+J))))
	*(*uint8)(unsafe.Add(a, uint32(h+J))) = uint8(ah)
	K = h + 3
	L = g + 4
	if uint32(L) < uint32(e) {
		g = L
		h = K
		goto D
	}
	i = K
	l = H
	goto c
z:
	F = 0
	goto A
B:
	v = 1
	goto C
u:
	N = 0
	goto v
w:
	w = 2
	goto x
}
func Fn7825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, c, f, X, u, Y, v, Z, w, aa, ab, ac, ad, x, y int32
	var z, n, o, A, g, B, p, ae, af, ag, C, D, E, F, ah, ai int32
	var aj, ak, al, am, an, ao, e, h, i, j, k, G, H, I, J, K int32
	var L, N, O, l, q, ap, aq, ar, as, at, au, av, aw, ax, P, r int32
	var Q, R, ay, az, S, s, aA, T, aB, U, t int32
	var V int64
	d = l1
	W = m.G0
	c = W + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if f != 0 {
		goto i
	}
j:
	if d == 1229209940 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	e = al
	h = ak
	i = am
	j = an
	k = ao
c:
	if 16384 < uint32(l2) {
		l = e
		goto d
	}
	G = l2 + 262
	H = 1
	I = H << (uint(e-H) % 32)
	if uint32(I) < uint32(G) {
		l = e
		goto d
	}
	J = I
	K = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K - L
	O = int32(uint32(J) >> (uint(L) % 32))
	if uint32(G) <= uint32(O) {
		J = O
		K = N
		goto l
	}
	l = N
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if q&2 == 0 {
		r = q
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if ap != j {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if aq != i {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if ar != l {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if as != h {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if at == k {
		r = q
		goto e
	}
a:
	m.StepsLeft = b - 1
	au = Fn6317(m, l0+232)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		goto m
	}
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	P = ax & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = P
	r = P
e:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = V
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = V
	Q = l0 + 232
	if r&2 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	S = Fn6318(m, Q)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		s = S
		goto f
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = d
	t = 0
g:
	m.G0 = c - -64
	m.StepsLeft = b
	return t
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8619060
	t = -2
	goto g
i:
	X = 8250
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(f)
	u = 8
	Y = int32(uint32(f) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Y)
	v = 16
	Z = int32(uint32(f) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(Z)
	w = 24
	aa = int32(uint32(f) >> (uint(w) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(d)
	ab = int32(uint32(d) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ab)
	ac = int32(uint32(d) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ac)
	ad = int32(uint32(d) >> (uint(w) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ad)
	x = 10
	y = 0
	if base.B2i32(c == y)|0 == y {
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn7787(m, l0, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ag == 1229209940 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto j
r:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if z == 0 {
		p = x
		goto h
	}
	n = 8507244
	o = x
	A = z
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(A)
	g = o + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B == 0 {
		p = g
		goto h
	}
	if uint32(g) < 63 {
		n = n + 1
		o = g
		A = B
		goto t
	}
	p = g
h:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(ae)
	goto s
b:
	m.StepsLeft = b
	return 0
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if ah&1 == 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+438)))
		e = D
		h = C
		i = E
		j = F
		k = base.B2i32(aj != 8)
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	e = D
	h = C
	i = E
	j = F
	k = ai
	goto c
m:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8692614)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto n
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if aA == 0 {
		goto u
	}
v:
	t = s
	goto g
o:
	m.StepsLeft = b - 1
	R = Fn6316(m, Q, j, i, l, h, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if R != 0 {
		s = R
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = az | 2
	goto p
u:
	T = s + 7
	if uint32(T) <= 9 {
		goto w
	}
	U = 8564267
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = U
	goto v
w:
	aB = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[114])))
	U = aB
	goto x
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, s, ae, i, t, af, ag, u, f, v, d, w, x, ah, g, ai int32
	var aj, j, y, z, k, A, ak, B, C, D, E, F, G, H, I, h int32
	var J, K, L, al, N, am, O, P, e, l, n, Q, o, R, S, p int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, an, q, r, ao, ap, c int32
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = b - 1
	s = Fn7825(m, l0, l1, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if s != 0 {
		c = s
		goto a
	}
	i = 1024
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = i
	t = l2 + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = t
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = i
	f = l0 + 288
	v = ag
	d = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = v
	if u == 0 {
		goto d
	}
	z = f
	k = d
e:
	m.StepsLeft = b - 1
	A = Fn6320(m, l0+232, 4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if A == C {
		u = D
		f = z
		v = B
		d = k
		goto c
	}
	E = D
	F = A
	G = B
	H = k
f:
	I = E
	h = F
	J = H
	K = base.B2i32(G == 0)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	L = J - I
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = L
	if 2147483647 <= uint32(L+l3) {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if al == 0 {
		goto i
	}
j:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = P
	if base.B2i32(h == 1)&K == P {
		c = h
		goto a
	}
	e = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 16384 < uint32(l) {
		c = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if n&15 != 8 {
		c = e
		goto a
	}
	Q = n & 240
	if 112 < uint32(Q) {
		c = e
		goto a
	}
	o = int32(uint32(n) >> 4)
	R = int32(128) << (uint(o) % 32)
	if uint32(R) < uint32(l) {
		c = e
		goto a
	}
	S = o << 12
	p = o - 1
	T = Q + 8
	U = S ^ -2048
	V = S | 2048
	W = R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = T - 16
	Y = 4096
	Z = U + Y
	aa = V - Y
	if p == 0 {
		goto l
	}
	ab = 1
	ac = int32(uint32(W) >> (uint(ab) % 32))
	if uint32(l) <= uint32(ac) {
		p = p - ab
		T = X
		U = Z
		V = aa
		W = ac
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(X)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	q = an & 224
	r = 31
	ao = base.I32_div_u_s(q+aa, r)
	ap = q | (q - ao*r - Z) ^ r
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(ap)
	c = e
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
d:
	w = 0
	if l3+d < w {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == 0 {
		goto n
	}
	j = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = j + 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = y
	z = j
	k = y + d
	goto e
m:
	E = w
	F = -4
	G = 0
	H = d
	goto f
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	m.StepsLeft = b - 1
	g = Fn7782(m, l0, ah+4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		j = g
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	I = aj
	h = -4
	J = d
	K = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8523236
	m.StepsLeft = b
	return -4
i:
	N = h + 7
	if uint32(N) <= 9 {
		goto p
	}
	O = 8564267
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = O
	goto j
p:
	am = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[114])))
	O = am
	goto q
}
func Fn8113(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, R, c, S, z, T, l, j, U, V, n, W, A, B, q, r int32
	var C, D, X, Y, E, o, F, p, G, Z, s, H, t, aa, ab, I int32
	var ac, ad, ae, u, af, ag, J, ah, ai, v, K, aj, ak, al, am, w int32
	var an, ao, L, ap, aq, x, ar, N, O, as, at, e, f, g, h, i int32
	var au, av, y, aw, k, ax, P, Q, ay, az, aA, aB int32
	d = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 6 {
		goto j
	}
	l = l0 + 48
	j = *(*int32)(unsafe.Add(a, _consts[115]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 8 {
		goto k
	}
	s = j
l:
	H = 1
	if s != 0 {
		goto m
	}
	e = 18
	f = l
	g = H
	h = d
	i = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	k = *(*int32)(unsafe.Add(a, uint32(aw-40)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	if ax != 0 {
		goto o
	}
	Q = y
p:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn7730(m, k, ay, az, aA, aB, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto n
q:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = av
	goto e
j:
	z = 6
	m.StepsLeft = b - 1
	Fn671(m, z, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	u = l0 + 80
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if af == 4 {
		goto r
	}
	J = 3
	m.StepsLeft = b - 1
	ah = Fn696(m, u, c+24, J)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto g
	}
	e = 0
	f = u
	g = J
	h = d
	i = 9
	goto a
m:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = 0
	f = l
	g = H
	h = ae + 16
	i = 3
	goto a
c:
	t = l0 - -64
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 4 {
		goto s
	}
	I = 2
	m.StepsLeft = b - 1
	ac = Fn696(m, t, c+28, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto f
	}
	e = 0
	f = t
	g = I
	h = d
	i = 9
	goto a
k:
	if j == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if n == j {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if W&1 != 0 {
		goto t
	}
	E = n
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(o == j)
	if o == j {
		p = F
		goto d
	}
	if o != 0 {
		E = o
		goto u
	}
	p = F
d:
	G = p
v:
	if G != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[115]))
	s = Z
	goto l
t:
	A = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if A == 0 {
		goto w
	}
	B = A + 1
	q = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = B - 1
	C = 0
	D = base.B2i32(r != C)
	if r == C {
		p = D
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+q)))
	if Y != j {
		B = r
		q = q + 4
		goto x
	}
	p = D
	goto d
w:
	G = 0
	goto v
s:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	goto f
g:
	v = l0 + 96
	K = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aj == K {
		goto y
	}
	m.StepsLeft = b - 1
	al = Fn696(m, v, c+20, 4)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al != 0 {
		goto h
	}
	e = 0
	f = v
	g = K
	h = d
	i = 9
	goto a
r:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag
	goto g
h:
	w = l0 + 112
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if an == 4 {
		goto z
	}
	L = 5
	m.StepsLeft = b - 1
	ap = Fn696(m, w, c+16, L)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		goto i
	}
	e = 0
	f = w
	g = L
	h = d
	i = 9
	goto a
y:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	goto h
i:
	x = l0 + 128
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ar == 4 {
		goto A
	}
	O = 6
	m.StepsLeft = b - 1
	as = Fn696(m, x, c+12, O)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		goto q
	}
	e = 0
	f = x
	g = O
	h = d
	i = 9
	goto a
z:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	goto i
A:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	y = N
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117]))) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118]))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116]))) = 1
	P = -7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	Q = P
	goto p
}
func Fn8168(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ag, d, ah, G, ai, q, H, I, aj, r, ak, s, t, u, v int32
	var al, am, an, ao, ap, aq, J, c, l, j, ar, as, at, K, au, L int32
	var av, N, O, n, aw, ax, e, P, Q, ay, w, x, az, k, aA, aB int32
	var aC, R, aD, S, aE, T, U, o, aF, aG, f, V, W, aH, y, z int32
	var aI, g, h, i, X, aJ, aK, p, A, aL, aM, aN, aO int32
	var aP, aQ, Y, aR, aS, Z, aT, aU, aa, ab, ac, ad, B, C, D, ae float64
	var E, af, aV float64
	F = 0
	ag = m.G0
	d = ag - 176
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 2 {
		goto h
	}
	q = l0 + 48
	H = 9
	I = 6
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj != 7 {
		s = I
		t = H
		u = q
		v = 1
		goto g
	}
	r = l0 - -64
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ak == 7 {
		goto i
	}
	s = I
	t = H
	u = r
	v = 2
g:
	m.StepsLeft = b - 1
	Fn672(m, t, v, 0, s, u)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = d + 176
	m.StepsLeft = b
	return
i:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != 6 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8432995, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
h:
	G = 2
	m.StepsLeft = b - 1
	Fn671(m, G, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		s = F
		t = 1
		u = F
		v = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8432995, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn678(m, 2, 8517812, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	m.StepsLeft = b - 1
	Fn678(m, 1, 8517812, d+16)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
k:
	J = 0
	c = J
	l = J
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 6 {
		goto o
	}
	g = d + 32
	h = d + 128
	i = d + 80
	aT = *(*float64)(unsafe.Add(a, uint32(i)+32))
	aU = *(*float64)(unsafe.Add(a, uint32(i)+40))
	aa = *(*float64)(unsafe.Add(a, uint32(h)+32))
	ab = *(*float64)(unsafe.Add(a, uint32(h)+40))
	ac = *(*float64)(unsafe.Add(a, uint32(h)))
	ad = *(*float64)(unsafe.Add(a, uint32(h)+8))
	B = *(*float64)(unsafe.Add(a, uint32(i)))
	C = *(*float64)(unsafe.Add(a, uint32(i)+16))
	D = *(*float64)(unsafe.Add(a, uint32(i)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(h)+16))
	E = *(*float64)(unsafe.Add(a, uint32(i)+24))
	af = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = base.F64_add(base.F64_mul(D, ae), base.F64_mul(E, af))
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_add(base.F64_mul(B, ae), base.F64_mul(C, af))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = base.F64_add(base.F64_mul(ac, D), base.F64_mul(ad, E))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_add(base.F64_mul(ac, B), base.F64_mul(ad, C))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = base.F64_add(aU, base.F64_add(base.F64_mul(D, aa), base.F64_mul(E, ab)))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_add(aT, base.F64_add(base.F64_mul(B, aa), base.F64_mul(C, ab)))
	m.StepsLeft = b - 1
	X = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	m.StepsLeft = b - 1
	Fn4514(m, X)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	p = 0
	A = d + 32
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 6 {
		goto b
	}
	aV = *(*float64)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn730(m, l1, p, aV)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	p = p + 1
	A = A + 8
	goto p
o:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ar&4 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = L + (av|c)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto c
	}
	n = O + L
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if c == aw {
		goto s
	}
t:
	N = n + 12
	goto r
u:
	if e != 0 {
		goto v
	}
w:
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aA&4 != 0 {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = S + (aE|c)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto d
	}
	o = U + S
	aF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c == aF {
		goto z
	}
A:
	T = o + 12
	goto y
e:
	goto u
c:
	e = 0
	goto e
q:
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(as) <= uint32(c) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+16))
	K = at + c<<4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if au != 0 {
		e = K
		goto e
	}
	goto c
s:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ax == 0 {
		e = n
		goto e
	}
	goto t
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P == 10 {
		goto B
	}
	w = e
	x = P
C:
	if 2 < uint32((x-4)&255) {
		goto m
	}
	if x == 5 {
		goto D
	}
	m.StepsLeft = b - 1
	aQ = Fn4670(m, w)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = aQ
E:
	*(*float64)(unsafe.Add(a, uint32(d+128+l))) = Y
	goto w
B:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	w = Q + 8
	x = ay
	goto C
D:
	aP = *(*float64)(unsafe.Add(a, uint32(w)))
	Y = aP
	goto E
F:
	if f != 0 {
		goto G
	}
H:
	c = c + 1
	l = l + 8
	goto n
f:
	goto F
d:
	f = 0
	goto f
x:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aB) <= uint32(c) {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	R = aC + c<<4
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aD != 0 {
		f = R
		goto f
	}
	goto d
z:
	aG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aG == 0 {
		f = o
		goto f
	}
	goto A
G:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V == 10 {
		goto I
	}
	y = f
	z = V
J:
	if 2 < uint32((z-4)&255) {
		goto l
	}
	if z == 5 {
		goto K
	}
	m.StepsLeft = b - 1
	aS = Fn4670(m, y)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Z = aS
L:
	*(*float64)(unsafe.Add(a, uint32(d+80+l))) = Z
	goto H
I:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	y = W + 8
	z = aH
	goto J
K:
	aR = *(*float64)(unsafe.Add(a, uint32(y)))
	Z = aR
	goto L
}
func Fn8185(m *base.Module, l0 int32, l1 int32) {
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
			S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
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
func Fn8299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var z, A, B, e, f, g, C, D, E, F, G, H, I, J, K, L int64
	var q, r, s, t, N, h, i, j, u, O, v, P, w, Q, x int64
	var d, R, k, y, S, l, b, o, n, p int32
	if l1 == 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z + base.I64_extend_i32_u(l2)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(d+l2) <= 31 {
		goto b
	}
	k = l1 + l2
	if d != 0 {
		goto c
	}
	l = l1
d:
	if uint32(l+32) <= uint32(k) {
		goto e
	}
	n = l
f:
	if uint32(k) <= uint32(n) {
		goto a
	}
	p = k - n
	if p != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p
a:
	m.StepsLeft = c
	return
b:
	if l2 != 0 {
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = R + l2
	m.StepsLeft = c
	return
i:
	base.MemoryCopy(m, l0+d+40, l1, l2)
	goto j
c:
	y = 32 - d
	if y != 0 {
		goto k
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	e = -4417276706812531889
	f = 31
	g = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(A+B*e, f) * g
	C = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_rotl(C+D*e, f) * g
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(E+F*e, f) * g
	G = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_rotl(G+H*e, f) * g
	l = l1 - S + 32
	goto d
k:
	base.MemoryCopy(m, l0+40+d, l1, y)
	goto l
e:
	I = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b = l
	q = I
	r = J
	s = K
	t = L
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	h = -4417276706812531889
	i = 31
	j = -7046029288634856825
	u = base.I64_rotl(N*h+t, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	O = *(*int64)(unsafe.Add(a, uint32(b+8)))
	v = base.I64_rotl(O*h+s, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b+16)))
	w = base.I64_rotl(P*h+r, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b+24)))
	x = base.I64_rotl(Q*h+q, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	o = b + 32
	if uint32(o) <= uint32(k-32) {
		b = o
		q = x
		r = w
		s = v
		t = u
		goto m
	}
	n = o
	goto f
g:
	base.MemoryCopy(m, l0+40, n, p)
	goto h
}
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, d, h, x, y, e, i, z, n, A, B, C, D, E, f int32
	var F, G, o, H, I, g, J, K, p, L, c, j, q, N, r, O int32
	var P, s, Q, k, t, u, R, v, S, T, U, V int32
	var W int64
	_, _, _ = C, T, V
	l = 0
	w = m.G0
	d = w - 48
	m.G0 = d
	base.MemoryFill(m, l0, l, int32(576))
	if l1 == l {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4501(m, l1, 8595691, 4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		e = l
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 10 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	e = y + 8
f:
	m.StepsLeft = b - 1
	i = Fn4501(m, l1, 8422902, 6)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D == 10 {
		goto j
	}
	f = i
k:
	if e != 0 {
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 6 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if J&64 != 0 {
		c = g
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	c = g
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= 135 {
		goto o
	}
	if 257 <= uint32(j) {
		goto p
	}
	k = j
q:
	t = l0 + 576
	if k != 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&64 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto d
	}
	if u&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	T = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, k)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	V = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	e = h
	goto f
i:
	if e == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 4 {
		goto u
	}
v:
	W = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	C = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, W)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	n = 0
	m.StepsLeft = b - 1
	Fn10345(m, n, 8192, 8588641, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B != 4 {
		goto c
	}
	goto v
a:
	m.StepsLeft = b
	return
j:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	f = E + 8
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l4
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8489740, d+32)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	p = Fn4668(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	c = p
	goto g
m:
	o = 0
	m.StepsLeft = b - 1
	Fn10345(m, o, 8192, 8445258, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if I != 6 {
		goto w
	}
	goto n
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q&64 != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto e
	}
	if q&128 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8587509, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
x:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
p:
	s = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8595706, d+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = s
	goto q
r:
	base.MemoryCopy(m, t, c+16, k)
	goto s
t:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var l, D, f, c, a, e, d, n, h, o, E, p, q, r, s, F int32
	var t, u, v, w, i, x, j, y, z, A, B, k, G, C int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = l + D
	c = l2
	a = l
a:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if base.B2i32(uint32(f) <= uint32(a))|base.B2i32(uint32(l2+l3<<2) <= uint32(c)) == 0 {
		goto g
	}
	i = a
	x = c
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = f - i
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	m.StepsLeft = g
	return (x - l2) >> 2
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	c = c + 4
	a = e
	goto a
d:
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	c = c + 4
	a = e
	goto a
i:
	if base.I32_extend8_s(d) < 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(l4)))
	C = G
	goto d
j:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if 93 < uint32((j-33)&255) {
		k = -1
		goto e
	}
	if uint32(d) <= 70 {
		goto k
	}
	if base.B2i32(d == 73)|base.B2i32(125 < uint32(d)) != 0 {
		goto b
	}
	y = 11148512
	z = 188
	A = -13414
l:
	B = int32(*(*uint16)(unsafe.Add(b, uint32(A+(y+d*z+j<<1)))))
	if B != 0 {
		k = B
		goto e
	}
b:
	k = -1
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	c = c + 4
	a = a + 2
	goto a
g:
	e = a + 1
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d - 14 {
	case 0:
		goto m
	case 1:
		t = e
		goto n
	default:
	}
	if d != 27 {
		goto o
	}
	if f-e <= 2 {
		goto p
	}
	q = a + 4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if base.B2i32(r != 36)|base.B2i32(s != 41) != 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if F != 67 {
		goto f
	}
	t = q
n:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	a = t
	goto a
o:
	if 93 < uint32((d-33)&255) {
		goto i
	}
	w = *(*int32)(unsafe.Add(b, uint32(l4)))
	if w != 1 {
		C = w
		goto d
	}
	if e != f {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	i = f
	x = c + 4
	goto h
m:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	a = e
	goto a
f:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	if r == 36 {
		goto q
	}
	u = a + 2
r:
	if s == 41 {
		goto s
	}
	v = u
t:
	c = c + 4
	a = v
	goto a
p:
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	n = c + 4
	if uint32(f) <= uint32(e) {
		c = n
		a = e
		goto a
	}
	h = a + 2
	if uint32(h) < uint32(f) {
		goto u
	}
	o = h
v:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if E == 36 {
		goto w
	}
	p = h
x:
	c = n
	a = p
	goto a
u:
	o = a + 3
	goto v
w:
	p = o
	goto x
q:
	u = a + 3
	goto r
s:
	v = q
	goto t
k:
	if base.B2i32(d != 34)|base.B2i32(uint32(j) < 102) != 0 {
		y = 11121904
		z = 380
		A = -254
		goto l
	}
	goto b
	goto b
}
func Fn8526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.StepsLeft
	d := m.M
	var u, C, e, c, n, v, i, r, j, f, D, g, w, k, h, o int32
	var s, x, y, z, p, A, q, t, B, a, b int32
	u = *(*int32)(unsafe.Add(d, uint32(l0)))
	C = *(*int32)(unsafe.Add(d, uint32(l1)))
	e = u + C
	c = u
	n = 0
g:
	l--
	if l < 0 {
		l = base.StepsOut(m, l)
	}
	if uint32(e) <= uint32(c) {
		goto d
	}
	v = l2 + n
	if uint32(l2+l3<<2) <= uint32(v) {
		goto d
	}
	i = c + 1
	r = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
	j = base.I32_extend8_s(r)
	if 0 <= j {
		goto h
	}
	if 6 <= uint32((j+95)&255) {
		goto i
	}
	if uint32(e) <= uint32(i) {
		a = -1
		b = i
		goto a
	}
j:
	o = c + 2
	s = -1
	x = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	if 93 < uint32((x+95)&255) {
		a = s
		b = o
		goto a
	}
	y = r*94 + x
	if 23985 < uint32(y) {
		a = s
		b = o
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(d, uint32(y<<1)+uint32(_consts[120]))))
	if z == 0 {
		a = s
		b = o
		goto a
	}
	a = z
	b = o
a:
	*(*int32)(unsafe.Add(d, uint32(v))) = a
	c = b
	n = n + 4
	goto g
e:
	p = c + 4
	A = int32(*(*uint8)(unsafe.Add(d, uint32(c)+3)))
	if uint32((A+1)&255) < 162 {
		a = f
		b = p
		goto a
	}
	q = h*94 + A - 15134
	if g|base.B2i32(8852 <= uint32(q)) == 0 {
		t = 11324432
		goto f
	}
	if base.B2i32(g != 1)|base.B2i32(7811 <= uint32(q)) == 0 {
		t = 11341824
		goto f
	}
	if base.B2i32(g != 13)|base.B2i32(6750 < uint32(q)) != 0 {
		a = f
		b = p
		goto a
	}
	t = 11357136
f:
	B = int32(*(*uint16)(unsafe.Add(d, uint32(t+q<<1-322))))
	if B == 0 {
		a = f
		b = p
		goto a
	}
	a = B
	b = p
	goto a
b:
	if uint32(e) <= uint32(k) {
		a = f
		b = k
		goto a
	}
	goto e
d:
	*(*int32)(unsafe.Add(d, uint32(l1))) = e - c
	*(*int32)(unsafe.Add(d, uint32(l0))) = c
	m.StepsLeft = l
	return n >> 2
h:
	a = r
	b = i
	goto a
c:
	if base.B2i32(g != 13)|base.B2i32(231 < uint32(h))|base.B2i32(uint32(e) <= uint32(k)) != 0 {
		a = f
		b = k
		goto a
	}
	goto e
k:
	if g != 1 {
		goto c
	}
	if uint32(h) < 243 {
		goto b
	}
	goto c
i:
	if base.B2i32(base.B2i32(j == -61)|base.B2i32(59 < uint32((j+62)&255)) == 0)&base.B2i32(uint32(i) < uint32(e)) != 0 {
		goto j
	}
	f = -1
	if base.B2i32(j != -114)|base.B2i32(uint32(e) <= uint32(i)) != 0 {
		a = f
		b = i
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(d, uint32(c)+1)))
	g = D - 161
	w = c + 2
	if base.B2i32(13 < uint32(g))|base.B2i32(int32(1)<<(uint(g)%32)&8195 == 0)|base.B2i32(uint32(e) <= uint32(w)) != 0 {
		a = f
		b = w
		goto a
	}
	k = c + 3
	h = int32(*(*uint8)(unsafe.Add(d, uint32(c)+2)))
	if uint32(h) < 161 {
		a = f
		b = k
		goto a
	}
	if g != 0 {
		goto k
	}
	if uint32(h) < 167 {
		goto b
	}
	if base.B2i32(h == 195)|base.B2i32(60 <= uint32((h+62)&255)) != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn8543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var o, z, e, b, c, j, g, k, h, p, A, B, C, l, q, r int32
	var s, t, u, v, n, i, w, x, d, D, y int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = o + z
	b = o
	c = l2
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(l2+l3<<2) <= uint32(c))|base.B2i32(uint32(e) <= uint32(b)) == 0 {
		goto g
	}
	k = b
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = f
	return (c - l2) >> 2
d:
	b = h
	c = c + 4
	goto a
i:
	l = base.I32_extend8_s(g)
	q = 255
	r = (l - 33) & q
	if base.B2i32(8 < uint32(r))&base.B2i32(71 < uint32((l-48)&q))|base.B2i32(uint32(e) <= uint32(j)) == 0 {
		goto j
	}
	if l < 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = D
k:
	if y != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
l:
	b = j
	c = c + 4
	goto a
m:
	h = b + 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch p - 123 {
	case 0:
		goto n
	case 1:
		goto c
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	if p == 10 {
		b = h
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto d
g:
	j = b + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 126 {
		goto i
	}
	if j != e {
		goto m
	}
	k = e
	goto h
p:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 126
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	b = h
	goto a
o:
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	b = h
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto l
j:
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s != 1 {
		y = s
		goto k
	}
	t = -1
	if 93 < uint32(r) {
		d = t
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((u-33)&255) {
		d = t
		goto b
	}
	v = 192
	n = g*v + u
	i = n - v
	switch n - 6378 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if i == 6180 {
		d = 12539
		goto b
	}
r:
	if base.B2i32(i&32736 == 7200)|base.B2i32(uint32(i-6368) < 11) != 0 {
		goto f
	}
	w = n - 128
	if base.B2i32(w == 6499)|base.B2i32(uint32(i-7547) < 10) != 0 {
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[121]))))
	if x != 0 {
		d = x
		goto b
	}
f:
	d = -1
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	b = b + 2
	c = c + 4
	goto a
s:
	d = 8741
	goto b
q:
	d = 8213
	goto b
}
func Fn8754(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, c, B, X, h, Y, Z, C, D, aa, E, ab, i, F, q int32
	var ac, ad, G, H, ae, I, j, af, ag, J, K, ah, k, l, n, o int32
	var ai, aj, L, e, g, r, ak, al, am, an, ao, ap, N, aq, O, P int32
	var p, f, s, Q, R, ar, t, as, u, at, au, av, v, S, aw, w int32
	var x, ax, ay, T, y, U, az, z, A, V, aA int32
	d = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 != 2 {
		goto j
	}
	h = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch Y - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	C = 1
	m.StepsLeft = b - 1
	D = Fn689(m, h, C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if D == 0 {
		goto m
	}
	E = D
n:
	i = E
	F = 0
o:
	q = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto p
	}
	G = 2
	m.StepsLeft = b - 1
	H = Fn689(m, q, G)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if H != 0 {
		I = H
		goto e
	}
	k = q
	l = 4
	n = G
	o = 9
d:
	m.StepsLeft = b - 1
	Fn672(m, o, n, 0, l, k)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	r = Fn8721(m, I, 2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	if g != 0 {
		goto q
	}
	if e == 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	ao = Fn8715(m, e+16, an, c+12, c+8, 0, 3)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == -1 {
		goto b
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 <= uint32(N) {
		goto t
	}
	u = N
u:
	if u != 0 {
		v = u
		S = 1
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4930(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn679(m, 3, 8528882, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
g:
	e = 0
	g = L
	goto c
v:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	e = aj
	g = d
	goto c
j:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		k = d
		l = 0
		n = d
		o = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
l:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	i = d
	F = ab
	goto o
m:
	k = h
	l = 26
	n = C
	o = 9
	goto d
k:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	E = Z
	goto n
e:
	if B == 2 {
		L = d
		goto g
	}
	j = l0 + 80
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch af - 1 {
	case 0:
		e = 0
		g = d
		goto c
	default:
	case 5:
		goto v
	case 6:
		goto w
	}
	J = 3
	m.StepsLeft = b - 1
	K = Fn689(m, j, J)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if K != 0 {
		e = K
		g = d
		goto c
	}
	k = j
	l = 27
	n = J
	o = 9
	goto d
p:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	I = ad
	goto e
w:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	L = ag
	goto g
f:
	if i != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	U = Fn8753(m, F, r, y, v)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if U == 0 {
		V = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	z = y
	A = 775
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	V = z
y:
	if S == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, V)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 12722464
	v = 1
	S = 0
	goto f
q:
	m.StepsLeft = b - 1
	al = Fn8714(m, g, c+12, c+8, 3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != -1 {
		goto s
	}
	goto b
t:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = c + 8
	P = 0
	p = aq
	f = P
	s = P
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(uint32(s) < uint32(Q)) {
		*(*int32)(unsafe.Add(a, uint32(O))) = Q - f
		as = *(*int32)(unsafe.Add(a, uint32(c)+8))
		u = as
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if ar <= 8 {
		goto A
	}
	if f == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p-f<<2))) = R
	t = f
i:
	p = p + 4
	f = t
	s = s + 1
	goto z
A:
	t = f + 1
	goto i
B:
	t = 0
	goto i
x:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	x = Fn8750(m, i+16, aw, r, w, v)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if x == 0 {
		z = w
		A = 2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ay&64 != 0 {
		goto C
	}
	T = 262
D:
	z = w
	A = T
	goto h
C:
	T = 6
	goto D
}
func Fn8761(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, w, x, S, j, T, U, y, z, V, e, k, A, B, C, W int32
	var l, n, o, p, X, Y, h, i, Z, d, aa, D, ab, c, ac, q int32
	var ad, r, s, t, E, F, G, u, H, v, ae, af, I, ag, ah, ai int32
	var J, aj, ak, al, am, K, f, an, L, ao, ap, N, aq, ar, as, O int32
	var at, au, av, P, aw, ax, ay, Q, az, aA, R int32
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto l
	}
	j = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto m
	}
	y = 1
	m.StepsLeft = b - 1
	z = Fn689(m, j, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto c
	}
	l = 9
	n = j
	o = y
	p = 4
d:
	m.StepsLeft = b - 1
	Fn672(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	i = Fn8721(m, h, 2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	m.StepsLeft = b
	return
p:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	h = Y
	goto b
l:
	x = 1
	m.StepsLeft = b - 1
	Fn671(m, x, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		l = x
		n = g
		o = g
		p = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	if w == 1 {
		h = g
		goto b
	}
	k = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 6 {
		goto p
	}
	if A == 1 {
		h = g
		goto b
	}
	B = 2
	m.StepsLeft = b - 1
	C = Fn689(m, k, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if C != 0 {
		h = C
		goto b
	}
	l = 9
	n = k
	o = B
	p = 5
	goto d
m:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto c
n:
	m.StepsLeft = b - 1
	d = Fn8737(m, e, 0, 1, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = d + 16
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn8757(m, l2, D, ab, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d != c {
		goto q
	}
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	I = af - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ak&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am&64 != 0 {
		goto u
	}
	K = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	f = Fn8737(m, e, 1, -1, i)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	L = 16
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	N = Fn4498(m, c+L, ao, f+L, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ar&64 != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	O = as - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if au&64 != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	P = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ax&64 != 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = ay - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	aA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aA&64 != 0 {
		goto w
	}
	R = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto o
q:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != ad {
		goto g
	}
	r = 0
	if q == r {
		v = r
		goto k
	}
	s = D
	t = c + 16
	E = q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if F == G {
		goto z
	}
	v = F - G
k:
	if v != 0 {
		goto g
	}
	goto r
z:
	u = 1
	H = E - u
	if H != 0 {
		s = s + u
		t = t + u
		E = H
		goto y
	}
	v = r
	goto k
s:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
	goto t
u:
	K = 6
	goto v
w:
	R = 6
	goto x
}
func Fn9470(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, w, x, y, h, z, A, e, f, B, i, C, D, E, F int32
	var G, j, H, I, g, J, K, k, L, N, O, P, l, Q, R, S int32
	var n, T, U, V, W, o, X, Y, Z, aa, ab, p, ac, ad, q, ae int32
	var af, ag, r, ah, ai, aj, ak, s, al, am, t, an, ao, ap, aq, u int32
	var ar, as, at, au, av, v, aw, ax, ay, az, aA int32
	_, _, _, _, _, _, _, _, _, _, _ = C, H, L, Q, T, X, ac, aj, ao, au, ax
	d = m.G0
	c = d + -64
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d + -8
	m.StepsLeft = b - 1
	x = Fn709(m, w, 8513353, d+-16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = h - A
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if E != 1 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+236)))
	if F&128 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[122]))
	j = 0
	m.StepsLeft = b - 1
	H = Fn527(m, G, j, 8494045, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	i = 0
	m.StepsLeft = b - 1
	C = Fn527(m, B, i, 8424986, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if g != 8192 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[122]))
	l = 0
	m.StepsLeft = b - 1
	Q = Fn527(m, P, l, 8516682, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+236)))
	if V&64 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Z = Fn9471(m, f+36)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+237)))
	if ae&1 == 0 {
		s = q
		goto e
	}
	m.StepsLeft = b - 1
	af = Fn9380(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if af != -1 {
		s = r
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	aj = Fn527(m, ai, 0, 8539552, d+-32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, _consts[122]))
	n = 0
	m.StepsLeft = b - 1
	T = Fn527(m, S, n, 8672947, n)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
g:
	if g != 4096 {
		goto j
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[122]))
	k = 0
	m.StepsLeft = b - 1
	L = Fn527(m, K, k, 8516538, k)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	W = *(*int32)(unsafe.Add(a, _consts[122]))
	o = 0
	m.StepsLeft = b - 1
	X = Fn527(m, W, o, 8535149, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	ab = *(*int32)(unsafe.Add(a, _consts[122]))
	if g == 4096 {
		goto k
	}
	p = 8587129
l:
	m.StepsLeft = b - 1
	ac = Fn527(m, ab, 0, p, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	p = 8587313
	goto l
e:
	m.StepsLeft = b - 1
	al = Fn9472(m, s+36, g, d+-4)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(u)+236)))
	as = ar | 2
	*(*uint16)(unsafe.Add(a, uint32(u)+236)) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	au = Fn9547(m, at, d+-4)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	aw = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	ax = Fn527(m, aw, 0, 8461360, d+-48)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	Fn4930(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	an = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	ao = Fn527(m, an, 0, 8461360, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, g, e, k, aG, r, aH, aI, aJ, Q, R, s, t, u, v, aK int32
	var aL, S, T, w, aM, aN, U, aO, x, d, aP, h, aQ, V, W, aR int32
	var aS, n, l, X, Y, i, aT, aU, Z, aV, aa, ab, y, aW, aX, ac int32
	var ad, aY, aZ, a0, a1, ae, z, A, B, a2, f, C, af, D, o, E int32
	var F, ag, ah, G, ai, aj, ak, al, am, an, a3, ao, ap, a4, a5, H int32
	var I, a6, aq, J, ar, p, q, a7, as, a8, a9, at, K, au, L, N int32
	var av, aw, ba, bb, bc, bd, be, ax, bf, bg, ay, bh, bi, bj, bk, az int32
	var aA, j, bl, bm, aB, bn, aC, aD, O, bo, bp, P, c, bq, aE int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	var bH, bI int64
	_ = a4
	aF = m.G0
	g = aF - 160
	m.G0 = g
	e = -1
	m.StepsLeft = b - 1
	k = Fn9521(m, l0, l4, l1, 8477598, l2|2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if k != 0 {
		goto h
	}
	aE = e
i:
	m.G0 = g + 160
	m.StepsLeft = b
	return aE
b:
	m.StepsLeft = b
	return 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r == 0 {
		c = e
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aH == 0 {
		c = e
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aI == 0 {
		c = e
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aJ != 4 {
		c = e
		goto a
	}
	Q = r + 16
	R = 8476768
	if Q == R {
		goto j
	}
	s = Q
	t = R
	u = 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto l
	}
	v = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[4]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[4]))))
	if S == T {
		s = s + v
		t = t + v
		u = u - v
		goto k
	}
	w = S - T
d:
	if w != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn9559(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = 0
	m.StepsLeft = b - 1
	d = Fn9375(m, U+16, aO, x, x, x)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if d == 0 {
		c = e
		goto a
	}
	h = aN + 17
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ == 0 {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aS&8 != 0 {
		c = e
		goto a
	}
	n = d + 36
	m.StepsLeft = b - 1
	l = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	X = Fn4501(m, n, h, l)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aX = Fn4501(m, d+80, h, l)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto o
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if aZ&8 != 0 {
		c = e
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if a0 == 0 {
		c = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+140))
	z = a1 * 24
	A = ae
	B = ae + 20
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		c = e
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if a2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(l) <= uint32(C) {
		goto c
	}
	if C == 0 {
		goto q
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if af == 0 {
		goto r
	}
	D = f + 17
	o = h
	E = C - 1
	F = af
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(E == ag)|(base.B2i32(F != ah)|base.B2i32(ah == ag)) != 0 {
		ak = o
		al = F
		goto t
	}
	G = 1
	ai = o + G
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj != 0 {
		D = D + G
		o = ai
		E = E - G
		F = aj
		goto s
	}
	ak = ai
	al = 0
t:
	am = ak
	an = al
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ao = an - a3
v:
	if ao != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ap == 0 {
		goto w
	}
	H = ap
x:
	I = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(I+(a6|H)<<2)))
	if aq == -1 {
		goto e
	}
	J = aq + I
	ar = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ar == f {
		L = J
		goto f
	}
	p = J
	q = ar
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(a7 != H) != 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if as != a8 {
		goto g
	}
	m.StepsLeft = b - 1
	a9 = Fn10583(m, q+16, f+16, as)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		L = p
		goto f
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if at == -1 {
		goto e
	}
	K = at + I
	au = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if au != f {
		p = K
		q = au
		goto y
	}
	L = K
f:
	N = L
z:
	if N == 0 {
		c = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+84))
	if aw == 0 {
		c = e
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(av)+106)))
	if ba&16 == 0 {
		c = e
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h + bb
	m.StepsLeft = b - 1
	bc = Fn4445(m, g+156, 4096, 8454672, g)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+156))
	ax = 0
	m.StepsLeft = b - 1
	bf = Fn3157(m, be, ax, g+8, ax)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if bf == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn4930(m, ay)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
c:
	P = 24
	z = z - P
	A = A + P
	B = B + P
	goto p
a:
	m.StepsLeft = b - 1
	Fn836(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	aE = c
	goto i
j:
	w = 0
	goto d
l:
	w = 0
	goto d
m:
	V = 0
	base.MemoryFill(m, l3, V, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16895
	br = int64(*(*uint32)(unsafe.Add(a, uint32(d)+172)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = br
	W = d + 172
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = bs
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(W))))
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = bt
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if aR&4 == 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	c = V
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16749
	goto C
n:
	Y = 0
	i = *(*int32)(unsafe.Add(a, uint32(X)))
	base.MemoryFill(m, l3, Y, int32(144))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+106)))
	if aT&8 == 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aa = aV&511 | 16384
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aa
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bw
	ab = aa
	y = i + 4
E:
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = bx
	by = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = by
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if aW&4 == 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	bz = int64(*(*uint16)(unsafe.Add(a, uint32(i)+104)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	c = Y
	goto a
D:
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = bu
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Z = aU&511 | 32768
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = Z
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(i)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bv
	ab = Z
	y = i + 4
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ab & 65389
	goto G
o:
	ac = 0
	base.MemoryFill(m, l3, ac, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16895
	bA = int64(*(*uint32)(unsafe.Add(a, uint32(d)+172)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bA
	ad = d + 172
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = bB
	bC = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = bC
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if aY&4 == 0 {
		goto H
	}
I:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	c = ac
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16749
	goto I
q:
	ao = 0
	goto v
r:
	am = h
	an = 0
	goto u
w:
	m.StepsLeft = b - 1
	a4 = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = a5
	goto x
e:
	N = 0
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn9372(m, d, ay, bc, h, l)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)+156))
	m.StepsLeft = b - 1
	Fn4930(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bh != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn4501(m, n, h, l)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		c = e
		goto a
	}
	aA = 0
	j = *(*int32)(unsafe.Add(a, uint32(az)))
	base.MemoryFill(m, l3, aA, int32(144))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+106)))
	if bl&8 == 0 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aC = bn&511 | 16384
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aC
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bF
	aD = aC
	O = j + 4
K:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = bG
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(O))))
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = bH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if bo&4 == 0 {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	bI = int64(*(*uint16)(unsafe.Add(a, uint32(j)+104)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	c = aA
	goto a
J:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = bD
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = bm&511 | 32768
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aB
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = bE
	aD = aB
	O = j + 4
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aD & 65389
	goto M
}
func Fn9696(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, W, d, X, C, Y, f, Z, aa, D, E, ab, F, ac, l, n int32
	var o, ad, ae, G, H, af, p, q, r, s, ag, c, ah, I, ai, aj int32
	var ak, al, e, t, am, J, an, K, L, ao, ap, g, N, aq, ar, u int32
	var v, as, O, w, P, h, i, at, Q, au, av, R, x, S, y, z int32
	var aw, ax, ay, az, A, T, aA, aB, aC, aD, aE, aF, U, aG, aH, V int32
	var B, aI, j, aJ, aK int32
	_, _, _ = ak, aq, ay
	k = 0
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 2 {
		goto k
	}
	f = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch Z - 6 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	D = 1
	m.StepsLeft = b - 1
	E = Fn689(m, f, D)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if E == 0 {
		goto n
	}
	F = E
o:
	l = F
	n = 0
p:
	o = l0 - -64
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad == 6 {
		goto q
	}
	G = 2
	m.StepsLeft = b - 1
	H = Fn689(m, o, G)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if H != 0 {
		c = H
		goto c
	}
	p = o
	q = 4
	r = G
	s = 9
d:
	m.StepsLeft = b - 1
	Fn672(m, s, r, 0, q, p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	if n != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	I = Fn3210(m, l)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if I != 0 {
		e = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	aj = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	ak = Fn527(m, aj, 0, 8406213, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	C = 2
	m.StepsLeft = b - 1
	Fn671(m, C, C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		p = 0
		q = k
		r = k
		s = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
m:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	l = k
	n = ac
	goto p
n:
	p = f
	q = 34
	r = D
	s = 9
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	F = aa
	goto o
q:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	c = ae
	goto c
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if am&1 == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if J == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[56]))
	K = *(*int32)(unsafe.Add(a, uint32(an+J)))
	if K != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	ao = Fn711(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = ao
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto u
	}
	u = N
v:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v+(as|u)<<2)))
	if O == -1 {
		goto h
	}
	w = O + v
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if P == c {
		y = w
		goto i
	}
	h = w
	i = P
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(at != u) != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != au {
		goto j
	}
	m.StepsLeft = b - 1
	av = Fn10583(m, i+16, c+16, Q)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		y = h
		goto i
	}
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if R == -1 {
		goto h
	}
	x = R + v
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if S != c {
		h = x
		i = S
		goto w
	}
	y = x
i:
	z = y
x:
	if z == 0 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	T = t - 16
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if aA != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(T))) = A
	*(*int32)(unsafe.Add(a, uint32(t-8))) = 7
	aF = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(t-12))) = aF
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = c
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
	V = 262
C:
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = V
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+24))
	j = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = j
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aJ&64 != 0 {
		goto D
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 262
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e = ah
	goto e
f:
	g = e + 132
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 0 {
		g = L
		goto g
	}
	goto t
u:
	m.StepsLeft = b - 1
	aq = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = ar
	goto v
h:
	z = 0
	goto x
y:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	ax = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	ay = Fn527(m, ax, 0, 8405930, d+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4647(m, aB+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4647(m, aD+48)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto A
B:
	V = 6
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 6
	goto b
}
func Fn9900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, K, b, w, f, j, k, x, g, d, L, y, N, z, p, A int32
	var B, O, h, e, P, C, Q, D, q, R, E, S, T, r, F, G int32
	var l, n, i, s, U, V, W, X, Y, Z, H, aa, t, I, u, J int32
	var ab, v, ac, ad, ae, af int32
	var ag int64
	_ = S
	o = 0
	K = m.G0
	b = K - 256
	m.G0 = b
	w = -1
	f = o
	j = o
	k = o
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w != 1 {
		goto c
	}
	l = f
	n = j
	i = k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	s = b + 192
	m.StepsLeft = c - 1
	Fn9901(m, 12724824, 2, b+208, s)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = i
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	m.StepsLeft = c - 1
	W = Fn9902(m, s)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	m.StepsLeft = c - 1
	Fn4647(m, s)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = b + 256
		m.StepsLeft = c
		return W
	}
a:
	Z = int32(m.ExcTag)
	ag = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto e
	}
	m.ExcPending = 1
f:
	m.StepsLeft = c
	return 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x&64 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	d = Fn4978(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = d + 16
	if g != 0 {
		goto h
	}
i:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(g+y))) = uint8(N)
	z = 22
	p = d
	A = d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	if z&64 != 0 {
		goto k
	}
	B = 262
l:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if O&64 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = c - 1
	e = Fn4978(m, h&-8+24)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = e + 16
	if h != 0 {
		goto n
	}
o:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h+C))) = uint8(Q)
	D = e
	q = e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	R = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if R&64 != 0 {
		goto q
	}
	E = 262
r:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = E
	S = 12716144
	T = *(*int32)(unsafe.Add(a, _consts[128]))
	r = b + 16
	*(*int32)(unsafe.Add(a, _consts[128])) = r
	F = b + 12
	G = 0
	if 0|base.B2i32(F == G) == G {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = x
	p = j
	A = l1
	goto j
h:
	base.MemoryCopy(m, y, l1+16, g)
	goto i
k:
	B = 6
	goto l
m:
	D = f
	q = l2
	goto p
n:
	base.MemoryCopy(m, C, l2+16, h)
	goto o
q:
	E = 6
	goto r
t:
	l = D
	n = p
	i = T
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	goto t
e:
	H = int32(ag)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(H+4)))
	t = *(*int32)(unsafe.Add(a, uint32(H)))
	I = b + 12
	u = 0
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if base.B2i32(J == u)|base.B2i32(I == u) == u {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if v != 0 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn10404(m, t, aa)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if ab == I {
		goto x
	}
	v = 0
y:
	goto v
x:
	v = J
	goto y
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+244))
	w = v
	f = ad
	j = ac
	k = ae
	goto b
}
func Fn9915(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, af, c, d, ag, i, ah, x, j, k, l, y, z, A, n, B int32
	var o, ai, aj, C, ak, D, al, E, p, q, F, r, G, H, I, J int32
	var am, s, t, an, ao, ap, aq, K, u, ar, as, at, L, au, N, e int32
	var f, av, aw, ax, O, ay, az, P, aA, aB, g, aC, aD, aE, aF, aG int32
	var v, Q, R, aH, aI, h, aJ, S, T, aK, aL, U, aM, aN, aO, aP int32
	var V, W, X, Y, Z, aQ, aR, aS, aT, aU, aa, ab, ac, ad, ae, aV int32
	var aW, aX, aY, aZ int32
	_, _ = al, aL
	w = 0
	af = m.G0
	c = af - 4320
	m.G0 = c
	base.MemoryFill(m, c+80, w, int32(144))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w <= ag {
		goto j
	}
	if d == 0 {
		goto d
	}
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ai&64 != 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != -1 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(E-257) < 4294967040 {
		goto g
	}
	p = E
	q = l1 + 16
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 0
	if p == F {
		I = F
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = 255
	if base.B2i32(base.B2i32(uint32((r&223-65)&G) < 26)|base.B2i32(uint32((r-48)&G) < 10) == 0)&base.B2i32(r&254 != 44) != 0 {
		goto g
	}
	H = 1
	p = p - H
	q = q + H
	goto m
a:
	m.G0 = c + 4320
	m.StepsLeft = b
	return
j:
	if d == 0 {
		goto d
	}
	if l1 == d {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != ah {
		goto e
	}
	x = 16
	j = 0
	if i == j {
		o = j
		goto i
	}
	k = l1 + x
	l = d + x
	y = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z == A {
		goto o
	}
	o = z - A
i:
	if o != 0 {
		goto e
	}
	goto a
o:
	n = 1
	B = y - n
	if B != 0 {
		k = k + n
		l = l + n
		y = B
		goto n
	}
	o = j
	goto i
b:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	al = Fn10426(m, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	goto l
p:
	if I == -1 {
		goto q
	}
	s = c + 224
	t = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(an) <= uint32(ao) {
		g = t
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn9941(m, l1)
	a = m.M
	b = m.StepsLeft
	if ap == -1 {
		g = t
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aq+(u+ar<<1)-4086) < 4294963199 {
		g = t
		goto c
	}
	if u != 0 {
		goto r
	}
s:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	L = s + at
	au = 47
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(au)
	N = l1 + 16
	e = L + 6
	f = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < av {
		goto u
	}
	O = e - 5
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	*(*uint8)(unsafe.Add(a, uint32(O)+4)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P != 0 {
		goto v
	}
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(e+aA))) = uint8(aB)
	g = s
c:
	if g == 0 {
		goto x
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aD&64 == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aF
	aG = m.G0
	v = aG - 16
	m.G0 = v
	m.StepsLeft = b - 1
	Q = Fn10440(m, c+224, v+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	R = -1
	if Q == R {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	aI = Fn10436(m, Q, aH, 352325632)
	a = m.M
	b = m.StepsLeft
	h = aI
B:
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	if h != -1 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	ab = *(*int32)(unsafe.Add(a, _consts[75]))
	if ab == 0 {
		goto D
	}
	ad = ab
E:
	if uint32(aa) <= 76 {
		goto F
	}
	ae = 0
G:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[76]))))
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	m.StepsLeft = b - 1
	aX = Fn10499(m, aV+11740984, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 224
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8693344, c+16)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto a
h:
	goto p
g:
	I = -1
	goto h
q:
	J = 0
	m.StepsLeft = b - 1
	Fn10345(m, J, 2, 8578236, J)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
r:
	base.MemoryCopy(m, s, K+16, u)
	goto s
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f+N))))
	ax = 47
	*(*uint8)(unsafe.Add(a, uint32(e-4))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(e-5))) = uint8(aw)
	e = e + 2
	f = f + 1
	goto t
v:
	base.MemoryCopy(m, e, N, P)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 4096
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8438674, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[34])) = 44
	h = R
	goto B
C:
	m.StepsLeft = b - 1
	aJ = Fn10416(m, h, c+80)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto H
	}
I:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aL = Fn10426(m, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	U = 0
	m.StepsLeft = b - 1
	Fn10345(m, U, 2, 8575401, U)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
J:
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	m.StepsLeft = b - 1
	aO = Fn10411(m, aN, 2, c+48)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, _consts[34]))
	W = *(*int32)(unsafe.Add(a, _consts[75]))
	if W == 0 {
		goto K
	}
	Y = W
L:
	if uint32(V) <= 76 {
		goto M
	}
	Z = 0
N:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[76]))))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	m.StepsLeft = b - 1
	aS = Fn10499(m, aQ+11740984, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aT
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8693377, c+32)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto a
H:
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	T = base.B2i32(S == 65534)
	if base.B2i32(S == 0)|T|T != 0 {
		goto J
	}
	goto I
K:
	X = 29503808
	*(*int32)(unsafe.Add(a, _consts[75])) = X
	Y = X
	goto L
M:
	Z = V
	goto N
D:
	ac = 29503808
	*(*int32)(unsafe.Add(a, _consts[75])) = ac
	ad = ac
	goto E
F:
	ae = aa
	goto G
}
func Fn9964(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, s, D, E, F, G, H, c, I, t, J, f, k, l, K int32
	var u, n, o, p, v, w, x, q, y, r, L, N, O, P, Q, z int32
	var R, S, T, U, V, g, h, W, X, A, Y, i, j, Z, aa, ab int32
	var ac, ad, ae, e, af, ag, ah, ai, aj, B, ak, al, am, an, ao, ap int32
	var aq int32
	_ = ap
	C = m.G0
	d = C - 32
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[133]))
	if s == 2 {
		goto h
	}
i:
	m.G0 = d + 32
	m.StepsLeft = b
	return base.B2i32(s == 2)
h:
	if l0 == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if D != 10 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[135]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if F != 7 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[136]))
	if G != 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if H&1 != 0 {
		goto e
	}
	i = 12724872
	j = -1
d:
	if j != -1 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if aa == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	e = Fn766(m, i, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	ag = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8694247, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	B = aj - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
a:
	al = *(*int32)(unsafe.Add(a, _consts[136]))
	if al != 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if am&1 == 0 {
		goto k
	}
f:
	an = *(*int32)(unsafe.Add(a, _consts[138]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, 12724756)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
	goto i
e:
	m.StepsLeft = b - 1
	c = Fn9965(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[138]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if J != 1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[140]))
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if base.B2i32(k == 0)|base.B2i32(k == 5692) != 0 {
		goto c
	}
	if c != f {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, _consts[141]))
	N = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	O = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12724756, L, c, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if Q != 0 {
		goto n
	}
	z = 12724872
o:
	g = z
	h = O
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		i = g
		j = h
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	A = X - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		i = g
		j = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		i = g
		j = h
		goto d
	}
b:
	m.StepsLeft = b
	return 0
c:
	R = *(*int32)(unsafe.Add(a, _consts[141]))
	S = *(*int32)(unsafe.Add(a, _consts[142]))
	T = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12724756, R, c, S)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	g = 12724872
	h = U
	goto p
l:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l != K {
		goto c
	}
	u = 16
	n = 0
	if l == n {
		r = n
		goto g
	}
	o = c + u
	p = f + u
	v = l
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if w == x {
		goto r
	}
	r = w - x
g:
	if r != 0 {
		goto c
	}
	goto m
r:
	q = 1
	y = v - q
	if y != 0 {
		o = o + q
		p = p + q
		v = y
		goto q
	}
	r = n
	goto g
n:
	z = 12724952
	goto o
j:
	ab = *(*int32)(unsafe.Add(a, _consts[138]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8693968, d+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9970(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, I, J, K, L, N, s, j, f, g, O, t, P, Q int32
	var u, v, h, R, w, e, S, x, y, z, k, l, n, o, T, U int32
	var A, B, p, V, q, i, r, W, X, C, Y, Z, D, aa, E, ab int32
	var ac, ad, ae, af, ag, ah, ai, d, aj, ak, al, am, an, ao, ap, aq int32
	var F, ar, as int32
	var at, au int64
	_, _ = ah, an
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	I = Fn709(m, H, 8719274, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn9969(m, 8554491, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[138]))
	if s == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	if j == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn10596(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	t = g + 16
	if f != 0 {
		goto i
	}
j:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(f+t))) = uint8(P)
	u = g
	v = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(R)+140))
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == S {
		goto l
	}
	q = h
m:
	i = -128
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	if r != 0 {
		goto p
	}
q:
	i = i + 4
	goto n
d:
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	u = Q
	v = 6
	goto k
i:
	base.MemoryCopy(m, t, j, f)
	goto j
r:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8714491, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
l:
	x = 16
	y = h + x
	z = w + x
	if y == z {
		goto s
	}
	k = y
	l = z
	n = e
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto u
	}
	o = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[4]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[4]))))
	if A == B {
		k = k + o
		l = l + o
		n = n - o
		goto t
	}
	p = A - B
e:
	if p == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = V
	goto m
s:
	p = 0
	goto e
u:
	p = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto e
v:
	if C == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, _consts[136]))
	if ad == 0 {
		goto x
	}
f:
	af = *(*int32)(unsafe.Add(a, _consts[138]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, 12724756)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, _consts[136])) = 0
	m.StepsLeft = b - 1
	d = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ak)
	at = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = at
	au = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = au
	al = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	an = Fn318(m, d, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	F = aq - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
g:
	goto v
o:
	C = 0
	goto g
p:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	X = Fn10585(m, q+16, W)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		C = r
		goto g
	}
	goto q
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8572662, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Z == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aa - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4930(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if ae&1 == 0 {
		goto y
	}
	goto f
	goto f
}
func Fn10281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, f, L, o, N, O, j, P, k, p, Q, R, n, S, T int32
	var U, q, V, r, g, W, h, X, Y, d, Z, aa, s, ab, ac, e int32
	var ad, ae, af, ag, t, ah, ai, aj, ak, u, v, w, x, y, z, l int32
	var A, B, al, am, an, ao, C, D, E, ap, F, aq, G, ar, H, as int32
	var I, at, J, au, c int32
	_, _, _ = Z, ad, ai
	i = 0
	K = m.G0
	f = K - 32
	m.G0 = f
	if l0 == i {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if L == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	j = O
h:
	if j == 0 {
		g = i
		goto c
	}
	if j == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = P
j:
	if k == 0 {
		g = i
		goto c
	}
	p = -1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch Q {
	case 0, 8:
		g = i
		goto c
	default:
		c = p
	case 7:
		goto k
	}
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return c
d:
	c = -1
	goto a
e:
	c = -1
	goto a
f:
	c = -1
	goto a
c:
	W = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	h = m.T0[W].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if h == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	s = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s == 0 {
		goto m
	}
	if l1 != 0 {
		goto n
	}
	t = 13
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ai = Fn5323(m, ah, h)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak != 0 {
		goto p
	}
	E = g
q:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	F = Fn5291(m, ap, 8722370)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if F < 0 {
		goto r
	}
	G = F + E
	if l1 != 0 {
		goto s
	}
	I = G
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	J = Fn5291(m, at, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if J < 0 {
		c = -1
		goto a
	}
	c = J + I
	goto a
g:
	j = 0
	goto h
i:
	k = 0
	goto j
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn5291(m, R, 8614380)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if n < 0 {
		c = p
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T != 0 {
		goto u
	}
	r = n
v:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8
	g = r
	goto c
b:
	m.StepsLeft = b
	return 0
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	q = Fn5291(m, U, 8761975)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if !(q < 0) {
		r = q + n
		goto v
	}
	c = -1
	goto a
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f))) = 8760027
	d = 0
	m.StepsLeft = b - 1
	Z = Fn5494(m, d, d, d, Y, d, 25, 2, 3, d, d, d, d, d, 8461360, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	c = -1
	goto a
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8760027
	e = 0
	m.StepsLeft = b - 1
	ad = Fn5494(m, e, e, e, ac, e, 25, 2, 3, e, e, e, e, e, 8461360, f+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	c = -1
	goto a
n:
	t = 15
	goto o
p:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = v
	x = -1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if z != v {
		w = z
		x = y
		goto x
	}
	l = y
y:
	if l <= 0 {
		goto z
	}
	if l != 1 {
		goto A
	}
	D = 0
B:
	E = g + D
	goto q
w:
	l = -1
	goto y
z:
	c = -1
	goto a
A:
	A = l - 1
	B = A
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	an = Fn5291(m, al, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == -1 {
		c = -1
		goto a
	}
	C = B - 1
	if C != 0 {
		B = C
		goto C
	}
	D = A
	goto B
r:
	c = -1
	goto a
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	H = Fn5291(m, ar, 8724065)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if !(H < 0) {
		I = H + G
		goto t
	}
	c = -1
	goto a
}
func Fn10522(m *base.Module, l0 float64) float64 {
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
	H = *(*float64)(unsafe.Add(a, _consts[159]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[164]))
	O = *(*float64)(unsafe.Add(a, _consts[165]))
	P = *(*float64)(unsafe.Add(a, _consts[166]))
	Q = *(*float64)(unsafe.Add(a, _consts[167]))
	R = *(*float64)(unsafe.Add(a, _consts[168]))
	S = *(*float64)(unsafe.Add(a, _consts[169]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[148]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[149]))
	y = *(*float64)(unsafe.Add(a, _consts[150]))
	z = *(*float64)(unsafe.Add(a, _consts[151]))
	A = *(*float64)(unsafe.Add(a, _consts[152]))
	B = *(*float64)(unsafe.Add(a, _consts[153]))
	C = *(*float64)(unsafe.Add(a, _consts[154]))
	D = *(*float64)(unsafe.Add(a, _consts[155]))
	E = *(*float64)(unsafe.Add(a, _consts[156]))
	F = *(*float64)(unsafe.Add(a, _consts[157]))
	G = *(*float64)(unsafe.Add(a, _consts[158]))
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
