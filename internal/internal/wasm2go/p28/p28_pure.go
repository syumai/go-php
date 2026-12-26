package p28

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p27"
	"math"
	"unsafe"
)

func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, k, w, c, x, e, y, z, l, A, B, C, f, D, n, o int32
	var E, F, G, g, H, p, q, I, J, K, h, L, N, r, O, P int32
	var Q, i, R, S, s, T, U, d, V, t, W, X, Y, j, Z, aa int32
	var u, ab int32
	var ac, ad int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = Fn5264(m, 11253036, v)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto b
	}
	c = 0
c:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = x
	e = 11253624
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != A {
		f = l
		goto e
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	f = C
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = D + 16
f:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (ab - u) >> 4
	m.StepsLeft = b
	return 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	c = w
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if o != E {
		g = o
		goto h
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	g = G
h:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = H + 16
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if q != I {
		h = q
		goto j
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	h = K
j:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = L + 16
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if N == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if r != O {
		i = r
		goto l
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Q
l:
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(i))) = ac
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = S + 16
k:
	s = l0 + 32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	d = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s+U<<4) <= uint32(d) {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if V == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	if t != W {
		j = t
		goto o
	}
	m.StepsLeft = b - 1
	Fn5088(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	j = Y
o:
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(j))) = ad
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aa + 16
n:
	d = d + 16
	goto m
a:
	m.StepsLeft = b
	return 0
}
func Fn290(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, e, ac, o, c, E, F, G, ad, d, p, x, f, ae, q, af int32
	var r, ag, s, ah, y, i, H, I, J, K, z, L, N, O, A, P int32
	var Q, ai, k, g, l, aj, R, S, ak, al, am, an, t, u, ao, T int32
	var B, ap, U, v, aq, C, D, V, w, j, ar, W, X, as, Y, h int32
	var at, au, av, aw, ax, n, ay, az, aA, aB, aC, Z, aD, aa int32
	_, _ = au, az
	ab = m.G0
	e = ab - 32
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	o = ac
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = 61
	m.StepsLeft = b - 1
	G = Fn7212(m, c, F)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ad == F {
		goto k
	}
	d = 0
l:
	if d == 0 {
		goto a
	}
	if d == c {
		goto a
	}
	p = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(p) {
		goto n
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x == 32 {
		goto a
	}
	if x == 46 {
		goto a
	}
	if x == 91 {
		goto a
	}
	p = p + 1
	goto m
g:
	m.G0 = e + 32
	m.StepsLeft = b
	return
a:
	o = o + 4
	goto j
k:
	d = G
	goto l
n:
	f = d + 1
	if f&3 == 0 {
		i = f
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ae != 0 {
		goto o
	}
	g = f - f
p:
	if uint32(g) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	l = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	S = l + 16
	if g == R {
		goto r
	}
	base.MemoryCopy(m, S, f, g)
r:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(S+g))) = uint8(ak)
	t = l
h:
	u = d - c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ao&64 != 0 {
		goto s
	}
	T = 262
t:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	B = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < B {
		goto f
	}
	if 47 < B {
		goto u
	}
	if B != 45 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ap+-58)&255) < 246 {
		goto f
	}
u:
	U = e + 12
	v = 0
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = base.B2i32(aq == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(c+C))))
	if uint32(u) < 2 {
		goto v
	}
	if D == 48 {
		h = v
		goto b
	}
v:
	V = u - C
	if 10 < V {
		h = v
		goto b
	}
	if D < 51 {
		goto w
	}
	if V == 10 {
		h = v
		goto b
	}
w:
	w = C + 1
	j = D + -48
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	if u != w {
		goto y
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 45 {
		goto z
	}
	W = 0
	if j+-1 < W {
		h = W
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0 - j
i:
	h = 1
b:
	if h == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	au = Fn5242(m, E, at, e+16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	goto a
q:
	if g != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	t = al
	goto h
e:
	g = k - f
	goto p
c:
	H = i + -5
	I = i + -4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	z = I + J
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = z
		goto B
	}
	O = K
	A = z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ai != 0 {
		O = Q
		A = A + P
		goto C
	}
	k = Q
	goto e
o:
	q = d + 2
	if q&3 == 0 {
		i = q
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if af == 0 {
		k = q
		goto e
	}
	aa = 3
	r = d + aa
	if r&aa == 0 {
		i = r
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ag == 0 {
		k = r
		goto e
	}
	s = d + 4
	if s&3 == 0 {
		i = s
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ah == 0 {
		k = s
		goto e
	}
	y = d + 5
	if y&3 != 0 {
		k = y
		goto e
	}
	i = y
	goto c
d:
	m.StepsLeft = b
	return
A:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[5])))
	t = an
	goto h
s:
	T = 6
	goto t
f:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	n = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, u, aw)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	az = Fn5227(m, E, n, e+16)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aB&64 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, n)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	goto a
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+w))))
	Y = (as + -48) & 255
	if 9 < uint32(Y) {
		h = v
		goto b
	}
	w = w + 1
	j = j*10 + Y
	goto x
z:
	X = 0
	if j < X {
		h = X
		goto b
	}
	goto i
	goto i
}
func Fn297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, h, aT, ac, ad, S, aU, ae, o, c, aV, i, k, af, aW, t int32
	var ag, ah, u, aX, v, ai, aj, w, aY, x, ak, al, am, y, aZ, an int32
	var l, d, e, a0, I, T, a1, ao, ap, aq, U, V, J, p, q, K int32
	var ar, a2, as, L, z, j, at, a3, A, au, av, B, a4, C, aw, ax int32
	var D, a5, E, ay, az, aA, F, a6, aB, n, f, g, a7, N, W, a8 int32
	var aC, aD, aE, X, Y, O, r, s, P, aF, a9, aG, G, ba, aH, aI int32
	var Q, Z, aJ, aK, bb, aa, bc, bd, aL, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, aM, aN, bo, R, aO, aP, ab, H int32
	var aQ, bp, aR int64
	_ = bb
	aS = m.G0
	h = aS - 16
	m.G0 = h
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if aT != 0 {
		goto n
	}
	ac = 11257388
o:
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(ac))))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = ad + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	aU = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = S + aU
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ae
	o = ae
	c = S
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(c) {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = c + aV
	k = o - i
	af = 0
	if i&3 == af {
		goto j
	}
	if k == 0 {
		goto j
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aW != 38 {
		goto q
	}
	p = i
	q = k
c:
	K = p
	ar = q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a2 != 38 {
		goto s
	}
	L = K
t:
	if l2 != 0 {
		goto u
	}
	if L == 0 {
		goto v
	}
u:
	if L != 0 {
		goto w
	}
	z = o
x:
	j = z - c
	at = 0
	if c&3 == at {
		goto k
	}
	if j == 0 {
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a3 != 61 {
		goto y
	}
	r = c
	s = j
d:
	P = r
	aF = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if a9 != 61 {
		goto A
	}
	G = P
B:
	if G != 0 {
		goto C
	}
	Q = 0
	Z = c
	aJ = j
	aK = 8581403
D:
	m.StepsLeft = b - 1
	bb = Fn279(m, Z, Z, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn5426(m, aK, Q)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	if Q == 0 {
		aL = 0
		goto E
	}
	m.StepsLeft = b - 1
	bd = Fn279(m, aa, aa, Q)
	a = m.M
	b = m.StepsLeft
	aL = bd
E:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 0, be, h+12, aL, h+8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	if bg == 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn293(m, bi, bj, bk, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
F:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn5416(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = z + base.B2i32(z != aM)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aR = bp + 1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = aR
	if uint64(aR) <= uint64(aQ) {
		o = aM
		c = aN
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = aQ
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8557015, h)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto e
	}
	H = -1
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return H
n:
	ac = 11249148
	goto o
i:
	R = 0
	if l2 != 0 {
		H = R
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = aO + 16
	if aP == c {
		H = R
		goto f
	}
	ab = o - c
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = ab
	if ab == 0 {
		H = R
		goto f
	}
	base.MemoryCopy(m, aP, c, ab)
	H = R
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = o - c
	goto i
g:
	L = 0
	goto t
a:
	if l == 0 {
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 == 38 {
		V = d
		J = e
		goto l
	}
	if uint32(e) < 4 {
		V = d
		J = e
		goto l
	}
	I = d
	T = e
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	ao = a1 ^ 640034342
	ap = -2139062144
	if (16843008-ao|ao)&ap != ap {
		p = I
		q = T
		goto c
	}
	aq = I + 4
	U = T + -4
	if 3 < uint32(U) {
		I = aq
		T = U
		goto G
	}
	V = aq
	J = U
l:
	if J == 0 {
		goto g
	}
	p = V
	q = J
	goto c
j:
	l = base.B2i32(k != af)
	d = i
	e = k
	goto a
q:
	t = k + -1
	ag = 0
	ah = base.B2i32(t != ag)
	u = i + 1
	if u&3 == ag {
		l = ah
		d = u
		e = t
		goto a
	}
	if t == 0 {
		l = ah
		d = u
		e = t
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aX == 38 {
		p = u
		q = t
		goto c
	}
	v = k + -2
	ai = 0
	aj = base.B2i32(v != ai)
	w = i + 2
	if w&3 == ai {
		l = aj
		d = w
		e = v
		goto a
	}
	if v == 0 {
		l = aj
		d = w
		e = v
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aY == 38 {
		p = w
		q = v
		goto c
	}
	x = k + -3
	ak = 0
	al = base.B2i32(x != ak)
	am = 3
	y = i + am
	if y&am == ak {
		l = al
		d = y
		e = x
		goto a
	}
	if x == 0 {
		l = al
		d = y
		e = x
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aZ == 38 {
		p = y
		q = x
		goto c
	}
	an = k + -4
	l = base.B2i32(an != 0)
	d = i + 4
	e = an
	goto a
s:
	as = ar + -1
	if as != 0 {
		K = K + 1
		ar = as
		goto r
	}
	goto g
C:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ba)
	aH = G + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = z - aH
	Z = aI
	aJ = G - aI
	aK = aH
	goto D
w:
	z = L
	goto x
h:
	G = 0
	goto B
b:
	if n == 0 {
		goto h
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a7 == 61 {
		Y = f
		O = g
		goto m
	}
	if uint32(g) < 4 {
		Y = f
		O = g
		goto m
	}
	N = f
	W = g
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = a8 ^ 1027423549
	aD = -2139062144
	if (16843008-aC|aC)&aD != aD {
		r = N
		s = W
		goto d
	}
	aE = N + 4
	X = W + -4
	if 3 < uint32(X) {
		N = aE
		W = X
		goto H
	}
	Y = aE
	O = X
m:
	if O == 0 {
		goto h
	}
	r = Y
	s = O
	goto d
k:
	n = base.B2i32(j != at)
	f = c
	g = j
	goto b
y:
	A = j + -1
	au = 0
	av = base.B2i32(A != au)
	B = c + 1
	if B&3 == au {
		n = av
		f = B
		g = A
		goto b
	}
	if A == 0 {
		n = av
		f = B
		g = A
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a4 == 61 {
		r = B
		s = A
		goto d
	}
	C = j + -2
	aw = 0
	ax = base.B2i32(C != aw)
	D = c + 2
	if D&3 == aw {
		n = ax
		f = D
		g = C
		goto b
	}
	if C == 0 {
		n = ax
		f = D
		g = C
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a5 == 61 {
		r = D
		s = C
		goto d
	}
	E = j + -3
	ay = 0
	az = base.B2i32(E != ay)
	aA = 3
	F = c + aA
	if F&aA == ay {
		n = az
		f = F
		g = E
		goto b
	}
	if E == 0 {
		n = az
		f = F
		g = E
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a6 == 61 {
		r = F
		s = E
		goto d
	}
	aB = j + -4
	n = base.B2i32(aB != 0)
	f = c + 4
	g = aB
	goto b
A:
	aG = aF + -1
	if aG != 0 {
		P = P + 1
		aF = aG
		goto z
	}
	goto h
e:
	m.StepsLeft = b
	return 0
}
func Fn555(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, B, aL, h, d, aM, n, aN, o, aO, p, aP, C, e, R, S int32
	var T, U, D, V, W, X, E, Y, Z, aQ, i, aa, ab, q, r, ac int32
	var ad, aR, F, ae, s, j, c, G, aS, af, ag, ah, ai, aT, H, aU int32
	var t, aV, u, aW, aj, v, aX, I, f, ak, al, am, an, J, ao, ap int32
	var aq, K, ar, as, aY, k, at, L, aZ, w, a0, x, a1, au, y, a2 int32
	var N, g, av, aw, ax, ay, O, az, aA, aB, P, aC, aD, a3, l, aE int32
	var aF, z, aG, Q, a4, aH, aI, a5, a6, aJ, aK int32
	_ = a4
	A = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + 1
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l0+A))))
	if aL == 32 {
		A = B
		goto l
	}
	if B == 1 {
		goto g
	}
	h = l0 + B
	d = h + -1
	if d&3 == 0 {
		e = d
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aM != 0 {
		goto m
	}
	aa = d - d
n:
	ab = aa + 1
	if ab == 0 {
		goto g
	}
	base.MemoryCopy(m, l0, d, ab)
g:
	q = l0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if r == 32 {
		goto h
	}
	if r == 46 {
		goto h
	}
	if r == 0 {
		goto p
	}
	if r != 91 {
		goto i
	}
p:
	ac = 91
	m.StepsLeft = a - 1
	ad = Fn7212(m, l0, ac)
	b = m.M
	a = m.StepsLeft
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if aR == ac {
		goto q
	}
	F = 0
r:
	if F == 0 {
		goto j
	}
	ae = F + 1
	s = ae
	j = ae
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == 0 {
		goto t
	}
	c = s
	G = s
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	af = aS + -9
	if 23 < uint32(af) {
		goto k
	}
	if int32(1)<<(uint(af)%32)&8388627 == 0 {
		goto k
	}
	ag = 1
	c = c + ag
	G = G + ag
	goto u
b:
	aa = i - d
	goto n
a:
	R = e + -5
	S = e + -4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 4
	U = R + T
	D = S + T
	V = *(*int32)(unsafe.Add(b, uint32(D)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = D
		goto v
	}
	X = U
	E = D
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 1
	Z = X + Y
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if aQ != 0 {
		X = Z
		E = E + Y
		goto w
	}
	i = Z
	goto b
m:
	aJ = 0
	n = h + aJ
	if n&3 == aJ {
		e = n
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aN == 0 {
		i = n
		goto b
	}
	o = h + 1
	if o&3 == 0 {
		e = o
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aO == 0 {
		i = o
		goto b
	}
	p = h + 2
	if p&3 == 0 {
		e = p
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aP == 0 {
		i = p
		goto b
	}
	aK = 3
	C = h + aK
	if C&aK != 0 {
		i = C
		goto b
	}
	e = C
	goto a
i:
	q = q + 1
	goto o
h:
	a6 = 95
	*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(a6)
	goto i
j:
	m.StepsLeft = a
	return
q:
	F = ad
	goto r
t:
	a5 = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(a5)
	goto j
k:
	ah = 93
	m.StepsLeft = a - 1
	ai = Fn7212(m, c, ah)
	b = m.M
	a = m.StepsLeft
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if aT == ah {
		goto x
	}
	H = 0
y:
	if H == 0 {
		goto z
	}
	L = H + 1
A:
	if c == j {
		z = L
		goto B
	}
	if c&3 == 0 {
		g = c
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aZ != 0 {
		goto C
	}
	aE = c - c
D:
	aF = aE + 1
	if aF == 0 {
		goto E
	}
	base.MemoryCopy(m, j, c, aF)
E:
	z = j + L - G
B:
	aG = z + 1
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	a4 = base.B2i32(Q == 91)
	if Q == 91 {
		goto F
	}
	aH = 0
G:
	if Q == 91 {
		goto H
	}
	aI = z
I:
	s = aH
	j = aI
	goto s
z:
	if c&3 == 0 {
		f = c
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aU != 0 {
		goto J
	}
	at = c - c
K:
	L = c + at
	goto A
x:
	H = ai
	goto y
e:
	at = k - c
	goto K
d:
	ak = f + -5
	al = f + -4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 4
	an = ak + am
	J = al + am
	ao = *(*int32)(unsafe.Add(b, uint32(J)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = J
		goto L
	}
	aq = an
	K = J
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 1
	as = aq + ar
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aY != 0 {
		aq = as
		K = K + ar
		goto M
	}
	k = as
	goto e
J:
	t = c + 1
	if t&3 == 0 {
		f = t
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aV == 0 {
		k = t
		goto e
	}
	u = c + 2
	if u&3 == 0 {
		f = u
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aW == 0 {
		k = u
		goto e
	}
	aj = 3
	v = c + aj
	if v&aj == 0 {
		f = v
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aX == 0 {
		k = v
		goto e
	}
	I = c + 4
	if I&3 != 0 {
		k = I
		goto e
	}
	f = I
	goto d
f:
	aE = l - c
	goto D
c:
	av = g + -5
	aw = g + -4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = 4
	ay = av + ax
	O = aw + ax
	az = *(*int32)(unsafe.Add(b, uint32(O)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = O
		goto N
	}
	aB = ay
	P = O
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 1
	aD = aB + aC
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if a3 != 0 {
		aB = aD
		P = P + aC
		goto O
	}
	l = aD
	goto f
C:
	w = c + 1
	if w&3 == 0 {
		g = w
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a0 == 0 {
		l = w
		goto f
	}
	x = c + 2
	if x&3 == 0 {
		g = x
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if a1 == 0 {
		l = x
		goto f
	}
	au = 3
	y = c + au
	if y&au == 0 {
		g = y
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if a2 == 0 {
		l = y
		goto f
	}
	N = c + 4
	if N&3 != 0 {
		l = N
		goto f
	}
	g = N
	goto c
F:
	aH = aG
	goto G
H:
	aI = aG
	goto I
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, z, b, A, o, c, l, B, h, C, D, f, E, p, q, r int32
	var F, G, n, H, I, i, J, K, g, L, s, t, u, v, N, O int32
	var j, w, x, P, y, k int32
	if l1 != 10 {
		goto g
	}
	switch l2 {
	case 0:
		k = l2
		goto b
	case 1:
		goto h
	default:
	}
g:
	k = -2
b:
	m.StepsLeft = d
	return k
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z&1 != 0 {
		k = -1
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = A & 64
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l) < uint32(c) {
		goto i
	}
	if o != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 1 {
		goto c
	}
	m.StepsLeft = d - 1
	h = Fn5417(m, b, c&-8+24)
	a = m.M
	d = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D & -513
	n = h
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(H) <= uint32(c) {
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	m.StepsLeft = d
	return 0
i:
	if o != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 1 {
		goto e
	}
	m.StepsLeft = d - 1
	i = Fn5417(m, b, c&-8+24)
	a = m.M
	d = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	K = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K & -513
	j = i
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	w = c - l
	if w == 0 {
		goto j
	}
	base.MemoryFill(m, j+l+16, int32(0), w)
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(x+P)+16)) = uint8(y)
	m.StepsLeft = d
	return y
c:
	m.StepsLeft = d - 1
	f = Fn5415(m, c&-8+24)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	q = c + 1
	if q == p {
		goto k
	}
	r = 16
	base.MemoryCopy(m, f+r, b+r, q)
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if F&64 != 0 {
		n = f
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G + -1
	n = f
	goto d
a:
	m.StepsLeft = d
	return 0
e:
	m.StepsLeft = d - 1
	g = Fn5415(m, c&-8+24)
	a = m.M
	d = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < uint32(s) {
		goto l
	}
	t = s
m:
	u = t + 1
	if u == 0 {
		goto n
	}
	v = 16
	base.MemoryCopy(m, g+v, b+v, u)
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N&64 != 0 {
		j = g
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = O + -1
	j = g
	goto f
l:
	t = c
	goto m
}
func Fn776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, B, V, W, X, Y, o, Z, aa, ab, ac, ad, p, c, d int32
	var r, s, C, ae, D, E, af, f, ag, F, G, ah, g, ai, aj, H int32
	var I, ak, J, al, K, am, L, h, N, an, ao, ap, t, i, O, aq int32
	var ar, as, u, j, P, at, au, av, v, k, Q, aw, ax, ay, w, l int32
	var R, az, aA, aB, x, n, S, aC, aD, aE, y, q, T, U, aF, aG int32
	var aH, aI, aJ, e, aK, aL int32
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto f
	}
	if z&255 == 0 {
		m.StepsLeft = a
		return 1
	}
	if A != 35 {
		goto g
	}
	m.StepsLeft = a - 1
	V = Fn5425(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = V
h:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if Z != 35 {
		goto i
	}
	m.StepsLeft = a - 1
	aa = Fn5425(m, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	p = aa
j:
	c = p
	d = o
	r = o
	s = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if C == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ae == 0 {
		goto c
	}
	if r == 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	D = 46
	m.StepsLeft = a - 1
	E = Fn7212(m, d, D)
	b = m.M
	a = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if af == D {
		goto l
	}
	f = 0
m:
	if f == 0 {
		goto n
	}
	ag = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(ag)
n:
	F = 46
	m.StepsLeft = a - 1
	G = Fn7212(m, c, F)
	b = m.M
	a = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ah == F {
		goto o
	}
	g = 0
p:
	if g == 0 {
		goto q
	}
	ai = 0
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(ai)
q:
	aj = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	H = -48
	I = aj + H
	ak = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if 9 < uint32(ak+H) {
		goto r
	}
	if 9 < uint32(I) {
		goto s
	}
	m.StepsLeft = a - 1
	J = Fn7204(m, d, 0, 10)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn7204(m, c, 0, 10)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if J == K {
		goto e
	}
	if J < K {
		goto t
	}
	L = 1
u:
	e = L
b:
	m.StepsLeft = a - 1
	Fn5416(m, o)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, p)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
f:
	if z&255 != 0 {
		goto v
	}
	B = 0
w:
	m.StepsLeft = a
	return B
v:
	B = -1
	goto w
g:
	m.StepsLeft = a - 1
	X = Fn775(m, l0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		o = X
		goto h
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	ac = Fn775(m, l1)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = ac
	goto j
c:
	if r == 0 {
		goto x
	}
	if 10 <= uint32(C+-48) {
		goto y
	}
	e = 1
	goto b
l:
	f = E
	goto m
o:
	g = G
	goto p
e:
	if g != 0 {
		goto z
	}
	T = c
A:
	if f != 0 {
		goto B
	}
	U = d
C:
	c = T
	d = U
	r = f
	s = g
	goto k
d:
	if q != 0 {
		e = q
		goto b
	}
	goto e
D:
	l = 9164048
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(l)))
	if R != 0 {
		goto F
	}
	x = -1
G:
	n = 9164048
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(n)))
	if S != 0 {
		goto I
	}
	y = -1
J:
	q = base.B2i32(y < x) - base.B2i32(x < y)
	goto d
s:
	j = 9164048
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(j)))
	if P != 0 {
		goto L
	}
	v = -1
M:
	k = 9164048
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(k)))
	if Q != 0 {
		goto O
	}
	w = -1
P:
	q = base.B2i32(w < v) - base.B2i32(v < w)
	goto d
r:
	if uint32(I) < 10 {
		goto D
	}
	h = 9164048
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(h)))
	if N != 0 {
		goto R
	}
	t = -1
S:
	i = 9164048
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(i)))
	if O != 0 {
		goto U
	}
	u = -1
V:
	q = base.B2i32(u < t) - base.B2i32(t < u)
	goto d
t:
	L = -1
	goto u
W:
	h = h + 12
	goto Q
R:
	an = int32(*(*uint8)(unsafe.Add(b, uint32(h+4))))
	m.StepsLeft = a - 1
	ao = Fn7223(m, d, N, an)
	b = m.M
	a = m.StepsLeft
	if ao != 0 {
		goto W
	}
	ap = *(*int32)(unsafe.Add(b, uint32(h+8)))
	t = ap
	goto S
X:
	i = i + 12
	goto T
U:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(i+4))))
	m.StepsLeft = a - 1
	ar = Fn7223(m, c, O, aq)
	b = m.M
	a = m.StepsLeft
	if ar != 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(b, uint32(i+8)))
	u = as
	goto V
Y:
	j = j + 12
	goto K
L:
	at = int32(*(*uint8)(unsafe.Add(b, uint32(j+4))))
	m.StepsLeft = a - 1
	au = Fn7223(m, 8564969, P, at)
	b = m.M
	a = m.StepsLeft
	if au != 0 {
		goto Y
	}
	av = *(*int32)(unsafe.Add(b, uint32(j+8)))
	v = av
	goto M
Z:
	k = k + 12
	goto N
O:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(k+4))))
	m.StepsLeft = a - 1
	ax = Fn7223(m, c, Q, aw)
	b = m.M
	a = m.StepsLeft
	if ax != 0 {
		goto Z
	}
	ay = *(*int32)(unsafe.Add(b, uint32(k+8)))
	w = ay
	goto P
aa:
	l = l + 12
	goto E
F:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l+4))))
	m.StepsLeft = a - 1
	aA = Fn7223(m, d, R, az)
	b = m.M
	a = m.StepsLeft
	if aA != 0 {
		goto aa
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l+8)))
	x = aB
	goto G
ab:
	n = n + 12
	goto H
I:
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(n+4))))
	m.StepsLeft = a - 1
	aD = Fn7223(m, 8564969, S, aC)
	b = m.M
	a = m.StepsLeft
	if aD != 0 {
		goto ab
	}
	aE = *(*int32)(unsafe.Add(b, uint32(n+8)))
	y = aE
	goto J
z:
	T = g + 1
	goto A
B:
	U = f + 1
	goto C
x:
	if s != 0 {
		goto ac
	}
	e = 0
	goto b
y:
	m.StepsLeft = a - 1
	aF = Fn776(m, d, 8564969)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
	goto b
ac:
	aH = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	if !(10 <= uint32(aH+-48)) {
		e = -1
		goto b
	}
	m.StepsLeft = a - 1
	aI = Fn776(m, 8564969, c)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = aI
	goto b
}
func Fn784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, k, f, g, l, n, o, e, p, y, z, A, q, B, C, D int32
	var E, F, r, h, G, H, I, s, t, J, u, K, L, N, O, v int32
	var i, P, Q, j, w, R, S, T, x, U, V, W, X, Y, Z, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = k
	g = k - c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if l == 58 {
		goto d
	}
	if 9 < uint32(l+-48) {
		goto e
	}
d:
	n = 1
	o = f + n
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	f = o
	g = g + n
	goto c
e:
	e = 0
	switch g + -1 {
	case 0, 1:
		goto f
	case 2, 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
		d = e
	case 7:
		goto j
	}
b:
	m.StepsLeft = a
	return d
j:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if S != 58 {
		d = e
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c)+5)))
	if T != 58 {
		d = e
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a - 1
	U = Fn7204(m, c, x, 10)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn7204(m, c+3, 0, 10)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn7204(m, c+6, 0, 10)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = W*60 + U*3600 + Y
	goto b
i:
	v = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a - 1
	i = Fn7204(m, c, v, 10)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = base.I32_div_s(i, int32(10000))
	j = 100
	w = base.I32_div_s(i, j)
	R = base.I32_rem_s(w, j)
	m.StepsLeft = a
	return Q*3600 + (i - w*j) + R*60
h:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if J != 58 {
		d = e
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	m.StepsLeft = a - 1
	K = Fn7204(m, c, u, 10)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn7204(m, c+3, 0, 10)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return N*60 + K*3600
g:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if A != 58 {
		goto k
	}
	q = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a - 1
	B = Fn7204(m, c, q, 10)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn7204(m, c+2, 0, 10)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return D*60 + B*3600
f:
	p = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a - 1
	y = Fn7204(m, c, p, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = a
		return y * 3600
	}
a:
	m.StepsLeft = a
	return 0
k:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	r = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	m.StepsLeft = a - 1
	h = Fn7204(m, c, r, 10)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 58 {
		goto l
	}
	m.StepsLeft = a - 1
	H = Fn7204(m, c+3, 0, 10)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a
	return H*60 + h*3600
l:
	s = 100
	t = base.I32_div_s(h, s)
	m.StepsLeft = a
	return t*3600 + (h-t*s)*60
}
func Fn983(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, c, o, E, p, F, q, e, G, r, s, H, I, t, u int32
	var v, w, J, K, f, g, d, h, L, N, O, P, Q, R, S, x int32
	var T, i, y, U, V, W, X, Y, Z, aa, ab, z, ac, ad, ae, j int32
	var k, A, B, C, af, ag, ah, ai, aj, ak, l, al int32
	_, _ = R, ad
	n = 0
	D = m.G0
	c = D - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	o = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == o {
		goto g
	}
	p = 1
	m.StepsLeft = b - 1
	Fn3420(m, p, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	t = q
	u = n
	v = o
	w = q
h:
	m.StepsLeft = b - 1
	Fn3421(m, v, u, 0, t, w)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	h = f + 16
	m.StepsLeft = b - 1
	Fn822(m, h, g, c+44, c+40, c+36, c+32, c+28)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	R = Fn3405(m, Q, P, 8559832, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if x == 0 {
		j = d
		k = g
		goto d
	}
	m.StepsLeft = b - 1
	Fn648(m, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = d
	k = g
d:
	B = j
	C = k
j:
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn653(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn5416(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn5416(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(l+-8))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l+-16))) = C
	*(*int32)(unsafe.Add(a, uint32(l+-12))) = 2
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = K
	goto c
g:
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	f = r
	goto c
a:
	m.StepsLeft = b
	return
l:
	s = 1
	m.StepsLeft = b - 1
	H = Fn3453(m, e, c+24, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
	t = 4
	u = s
	v = 9
	w = e
	goto h
e:
	B = 1
	C = A
	goto j
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if i != 0 {
		A = i
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if y == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if U == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn642(m, y, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn642(m, W, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	aa = Fn814(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = aa
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	z = 0
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ad = Fn3405(m, ac, z, 8559917, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = z
	k = i
	goto d
}
func Fn1137(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, ac, c, E, F, G, ad, H, s, ae, af, I, ag, ah, J, ai int32
	var K, L, N, aj, ak, t, u, v, w, al, d, O, x, g, y, P int32
	var Q, am, z, l, R, h, A, S, T, f, an, i, B, n, U, V int32
	var W, X, Y, Z, aa, j, o, p, ao, ap, aq, ar, as, at, e, au int32
	var av, aw, k, ax, q, C, r, ay, az, aA, ab, aB, aC int32
	var aD, aE int64
	D = 0
	ac = m.G0
	c = ac - 128
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+123)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = -3
	if uint32(F) < uint32(E+F) {
		goto f
	}
	G = 1
	m.StepsLeft = b - 1
	Fn3420(m, G, 2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = 0
	t = G
	u = H
	v = D
	w = H
c:
	m.StepsLeft = b - 1
	Fn3421(m, t, v, 0, u, w)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	m.G0 = c + 128
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -1167088121787636991
	d = c + 28
	O = *(*int32)(unsafe.Add(a, uint32(c)+124))
	x = O + 16
	g = *(*int32)(unsafe.Add(a, uint32(O)+12))
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	P = 3
	Q = y + g<<(uint(P)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am + base.B2i32(uint32(Q) < uint32(y)) + int32(uint32(g)>>29)
	z = int32(uint32(y)>>(uint(P)%32)) & 63
	l = 64 - z
	if uint32(l) <= uint32(g) {
		goto g
	}
	A = 0
	S = z
h:
	T = g - A
	if T == 0 {
		goto i
	}
	base.MemoryCopy(m, d+S+28, x+A, T)
i:
	f = c + 28
	an = m.G0
	i = an - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = 16711935
	U = 8
	V = 24
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = base.I32_rotr(B&n, U) | base.I32_rotr(B, V)&n
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = base.I32_rotr(W&n, U) | base.I32_rotr(W, V)&n
	X = 56
	Y = int32(uint32(B)>>3) & 63
	if uint32(Y) < uint32(X) {
		goto j
	}
	Z = 120
k:
	m.StepsLeft = b - 1
	Fn1138(m, f, 9193888, Z-Y)
	a = m.M
	b = m.StepsLeft
	aa = 8
	m.StepsLeft = b - 1
	Fn1138(m, f, i+aa, aa)
	a = m.M
	b = m.StepsLeft
	j = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 20 {
		goto m
	}
	o = c + j
	p = f + j
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = int32(uint32(aq) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(o+2))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*uint8)(unsafe.Add(a, uint32(o+3))) = uint8(as)
	j = j + 4
	goto l
f:
	s = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = af
o:
	J = 1
	if E == J {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ai + -2 {
	case 0:
		goto p
	case 1:
		K = J
		goto e
	default:
	}
	L = 2
	N = l0 + 64
	m.StepsLeft = b - 1
	aj = Fn3443(m, N, c+123, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	t = 9
	u = 2
	v = L
	w = N
	goto c
a:
	m.StepsLeft = b
	return
n:
	I = 1
	m.StepsLeft = b - 1
	ag = Fn3453(m, s, c+124, I)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto o
	}
	t = 9
	u = 4
	v = I
	w = s
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+123)) = uint8(K)
	goto b
p:
	K = 0
	goto e
g:
	R = c + 56
	if l == 0 {
		goto q
	}
	base.MemoryCopy(m, R+z, x, l)
q:
	m.StepsLeft = b - 1
	Fn1141(m, d, R)
	a = m.M
	b = m.StepsLeft
	h = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(h+63) < uint32(g)) {
		A = h
		S = 0
		goto h
	}
	m.StepsLeft = b - 1
	Fn1141(m, d, x+h)
	a = m.M
	b = m.StepsLeft
	h = h + 64
	goto r
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+123)))
	if at != 1 {
		goto t
	}
	m.StepsLeft = b - 1
	e = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aE
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	goto d
j:
	Z = X
	goto k
m:
	m.StepsLeft = b - 1
	Fn7205(m, f, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 16
	goto s
t:
	m.StepsLeft = b - 1
	k = Fn5395(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	q = c
	C = 20
	r = k + 16
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		ay = 0
		*(*uint8)(unsafe.Add(a, uint32(k+56))) = uint8(ay)
		goto d
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az)>>4))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aA)
	ab = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB&15)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(r+ab))) = uint8(aC)
	q = q + ab
	C = C + -1
	r = r + 2
	goto u
}
func Fn1254(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, L, v, N, o, O, w, x, y, z, P, Q, R, S, T int32
	var j, p, U, V, W, g, q, A, X, h, Y, B, Z, aa, ab, ac int32
	var ad, ae, af, C, ag, d, e, D, r, s, ah, k, E, l, ai, t int32
	var u, F, n, f, aj, G, H, ak, I, c, al, am, an, ao, ap, aq int32
	var ar, J, as int32
	_, _, _ = ad, am, ao
	K = m.G0
	i = K - 16
	m.G0 = i
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L == 2 {
		goto f
	}
	v = 2
	m.StepsLeft = b - 1
	Fn3420(m, v, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	w = o
	x = 1
	y = o
	z = o
g:
	m.StepsLeft = b - 1
	Fn3421(m, x, z, 0, w, y)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	m.G0 = i + 16
	m.StepsLeft = b
	return
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	m.StepsLeft = b - 1
	S = Fn5201(m, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	j = l0 + 64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(p)+8))
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	W = *(*int32)(unsafe.Add(a, uint32(p)+20))
	g = V
	q = W
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if A == 0 {
		goto c
	}
	if A != 10 {
		h = g
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	h = X + 8
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if Y == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch aa + -4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	m.StepsLeft = b - 1
	C = Fn5123(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = C
	e = C
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 47 < r {
		goto p
	}
	if r != 45 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((ah+-58)&255) < 246 {
		goto d
	}
p:
	k = d + 16
	E = i + 12
	l = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = base.B2i32(ai == 45)
	u = int32(*(*int8)(unsafe.Add(a, uint32(k+t))))
	if uint32(s) < 2 {
		goto q
	}
	if u == 48 {
		c = l
		goto b
	}
q:
	F = s - t
	if 10 < F {
		c = l
		goto b
	}
	if u < 51 {
		goto r
	}
	if F == 10 {
		c = l
		goto b
	}
r:
	n = t + 1
	f = u + -48
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	if s != n {
		goto t
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aj != 45 {
		goto u
	}
	G = 0
	if f+-1 < G {
		c = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0 - f
e:
	c = 1
b:
	if c == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	am = Fn5242(m, D, al, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
v:
	if e == 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aq&64 != 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	J = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	g = g + (U<<1&8 ^ 24)
	q = q + -1
	goto j
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 7 {
		goto i
	}
	w = 6
	x = 9
	y = l0 + 48
	z = 1
	goto g
a:
	m.StepsLeft = b
	return
n:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	d = af
	e = 0
	goto o
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	ad = Fn5242(m, ab, ac, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b - 1
	ao = Fn5226(m, D, d, j)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto v
t:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k+n))))
	I = (ak + -48) & 255
	if 9 < uint32(I) {
		c = l
		goto b
	}
	n = n + 1
	f = f*10 + I
	goto s
u:
	H = 0
	if f < H {
		c = H
		goto b
	}
	goto e
	goto e
}
func Fn1285(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, L, e, v, w, x, N, y, j, z, O, k, P, Q, A, R int32
	var S, l, n, o, p, T, U, V, W, X, q, Y, Z, B, d, C int32
	var r, i, aa, ab, ac, g, D, E, F, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, f, am, s, an, ao, ap, G, aq, c, ar, h, H, as, t int32
	var at, I, au, J, K int32
	u = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = -3
	if uint32(w) < uint32(v+w) {
		goto g
	}
	x = 1
	m.StepsLeft = b - 1
	Fn3420(m, x, 2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = 0
	l = y
	n = u
	o = x
	p = y
e:
	m.StepsLeft = b - 1
	Fn3421(m, o, n, 0, l, p)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	m.StepsLeft = b - 1
	W = Fn5201(m, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	B = 0
	d = Z
	C = B
	r = Y
	i = B
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aa&4 == 0 {
		goto j
	}
	g = C
	D = i
	E = d + 16
	F = i + 1
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ad == 0 {
		goto c
	}
	if g != 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	af = Fn5242(m, ae, D, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = af
d:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ar == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as != 10 {
		goto f
	}
	if H != 1 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if I&65280 == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	J = au
	K = t
m:
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
c:
	d = E
	C = g
	r = r + -1
	i = F
	goto i
g:
	j = l0 + 48
	z = 9
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 7 {
		goto n
	}
	l = 6
	n = 1
	o = z
	p = j
	goto e
a:
	m.StepsLeft = b
	return
n:
	if v == 1 {
		goto b
	}
	k = l0 + 64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		Q = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
		goto b
	}
	A = 2
	m.StepsLeft = b - 1
	R = Fn3446(m, k, e+12, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	l = 0
	n = A
	o = z
	p = k
	goto e
j:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = ab
	D = ac
	E = d + 24
	F = i
	goto k
l:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ah == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ai = Fn5185(m, g, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = ai
p:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn5226(m, am, f, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ao&64 != 0 {
		c = s
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		c = s
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = s
	goto d
o:
	m.StepsLeft = b - 1
	ak = Fn5184(m, g, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto p
f:
	J = H
	K = h
	goto m
}
func Fn1338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, b, B, C, D, i, j, d, g, n, E, F, G, o, f, p int32
	var q, H, I, r, s, J, K, L, N, O, P, Q, R, t, u, v int32
	var S, k, w, T, h, U, x, y, V, l, z, W, e int32
	var X int64
	_ = N
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B != 0 {
		goto e
	}
	e = 0
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 0
	j = C
	d = D
	g = i
	n = i
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == 0 {
		e = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if E&4 == 0 {
		goto g
	}
	o = g
	f = n
	p = g + 1
	q = d + 16
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 0 {
		goto b
	}
	if f != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	s = 4
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	m.StepsLeft = c - 1
	N = Fn4816(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if P != 0 {
		goto k
	}
	e = -1
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = G
	f = F
	p = g
	q = d + 24
	goto h
b:
	j = j + -1
	d = q
	g = p
	n = f
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if I&64 != 0 {
		goto l
	}
	r = 262
m:
	s = r
	goto j
l:
	r = 6
	goto m
c:
	m.StepsLeft = c
	return 0
k:
	m.StepsLeft = c - 1
	Q = Fn1336(m, b+32)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if l5 == Q {
		goto b
	}
	if l4 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t&65280 != 0 {
		goto o
	}
	h = b
d:
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(l4))) = X
n:
	x = 1
	if l3 == 0 {
		e = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = y
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = V
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	if y&65280 == 0 {
		e = x
		goto a
	}
	z = 1
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W + z
	e = z
	goto a
o:
	if t&255 != 10 {
		k = b
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = u + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if S == 0 {
		h = v
		goto d
	}
	k = v
p:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
	h = k
	goto d
}
func Fn1384(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var co, c, I, cp, ac, cq, r, cr, cs, e, ad, ae, af, bb, ct, ag int32
	var J, bc, s, ah, bd, be, f, ai, aj, ak, bf, cu, al, K, bg, t int32
	var am, bh, bi, g, an, ao, ap, bj, cv, aq, L, bk, u, ar, bl, bm int32
	var h, as, at, au, bn, cw, av, N, bo, v, aw, bp, bq, d, ax, ay int32
	var az, br, cx, aA, O, bs, w, aB, bt, bu, aC, cy, x, cz, cA, i int32
	var aD, aE, aF, bv, cB, aG, P, bw, y, aH, bx, by, bz, aI, cC, Q int32
	var cD, z, bA, bB, bC, bD, aJ, j, cE, R, cF, S, cG, bE, T, cH int32
	var aK, o, bF, bG, bH, bI, aL, bJ, bK, bL, aM, bM, bN, cI, A, p int32
	var aN, bO, bP, cJ, aO, U, bQ, B, aP, bR, bS, cK, cL, k, aQ, aR int32
	var bT, cM, aS, V, bU, C, aT, bV, bW, aU, cN, D, cO, cP, l, aV int32
	var aW, aX, bX, cQ, aY, W, bY, E, aZ, bZ, b0, cR, n, a0, a1, a2 int32
	var b1, cS, a3, X, b2, F, a4, b3, b4, b5, q, cT, G, a5, Y, b6 int32
	var b7, b8, b9, ca, cb, cc, H, Z, aa, cU, cV, cW, cX, cY, cZ, cd int32
	var c0, a6, a7 int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, ab, a8, a9, ba, c1 int64
	_, _, _ = cr, cz, cO
	co = m.G0
	c = co - 192
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+188)) = l0
	I = c + 96
	*(*int32)(unsafe.Add(b, uint32(I)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(I)+16)) = 3285377520
	*(*int64)(unsafe.Add(b, uint32(I)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(I))) = -1167088121787636991
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ac = c + 80
	cq = m.G0
	r = cq - 16
	m.G0 = r
	if ac == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 0
	m.StepsLeft = a - 1
	cr = Fn6949(m, 0, 1000, r+8)
	b = m.M
	a = m.StepsLeft
	ce = *(*int64)(unsafe.Add(b, uint32(r)+8))
	cf = 1000000000
	cg = base.I64_div_u_s(ce, cf)
	*(*int64)(unsafe.Add(b, uint32(ac))) = cg
	cs = base.I32_div_u_s(base.I32_wrap_i64(ce-cg*cf), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(ac)+8)) = base.I64_extend_i32_u(cs)
f:
	m.G0 = r + 16
	e = c + 96
	ad = c + 80
	ae = 16
	af = *(*int32)(unsafe.Add(b, uint32(e)+20))
	bb = af + 128
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = bb
	ct = *(*int32)(unsafe.Add(b, uint32(e)+24))
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = ct + base.B2i32(uint32(bb) < uint32(af)) + 0
	ag = int32(uint32(af)>>3) & 63
	J = 64 - ag
	if uint32(J) <= uint32(ae) {
		goto g
	}
	ah = 0
	bd = ag
h:
	be = ae - ah
	if be == 0 {
		goto i
	}
	base.MemoryCopy(m, e+bd+28, ad+ah, be)
i:
	if cp != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 1
	f = c + 96
	ai = c + 72
	aj = 4
	ak = *(*int32)(unsafe.Add(b, uint32(f)+20))
	bf = ak + 32
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = bf
	cu = *(*int32)(unsafe.Add(b, uint32(f)+24))
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = cu + base.B2i32(uint32(bf) < uint32(ak)) + 0
	al = int32(uint32(ak)>>3) & 63
	K = 64 - al
	if uint32(K) <= uint32(aj) {
		goto k
	}
	am = 0
	bh = al
l:
	bi = aj - am
	if bi == 0 {
		goto m
	}
	base.MemoryCopy(m, f+bh+28, ai+am, bi)
m:
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = 0
	g = c + 96
	an = c + 72
	ao = 4
	ap = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bj = ap + 32
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = bj
	cv = *(*int32)(unsafe.Add(b, uint32(g)+24))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = cv + base.B2i32(uint32(bj) < uint32(ap)) + 0
	aq = int32(uint32(ap)>>3) & 63
	L = 64 - aq
	if uint32(L) <= uint32(ao) {
		goto n
	}
	ar = 0
	bl = aq
o:
	bm = ao - ar
	if bm == 0 {
		goto p
	}
	base.MemoryCopy(m, g+bl+28, an+ar, bm)
p:
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = c + 188
	h = c + 96
	as = c + 76
	at = 4
	au = *(*int32)(unsafe.Add(b, uint32(h)+20))
	bn = au + 32
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bn
	cw = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = cw + base.B2i32(uint32(bn) < uint32(au)) + 0
	av = int32(uint32(au)>>3) & 63
	N = 64 - av
	if uint32(N) <= uint32(at) {
		goto q
	}
	aw = 0
	bp = av
r:
	bq = at - aw
	if bq == 0 {
		goto s
	}
	base.MemoryCopy(m, h+bp+28, as+aw, bq)
s:
	d = c + 96
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = d
	ax = c + 76
	ay = 4
	az = *(*int32)(unsafe.Add(b, uint32(d)+20))
	br = az + 32
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = br
	cx = *(*int32)(unsafe.Add(b, uint32(d)+24))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = cx + base.B2i32(uint32(br) < uint32(az)) + 0
	aA = int32(uint32(az)>>3) & 63
	O = 64 - aA
	if uint32(O) <= uint32(ay) {
		goto t
	}
	aB = 0
	bt = aA
u:
	bu = ay - aB
	if bu == 0 {
		goto v
	}
	base.MemoryCopy(m, d+bt+28, ax+aB, bu)
v:
	aC = c + 80
	cy = m.G0
	x = cy - 16
	m.G0 = x
	if aC == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = 0
	m.StepsLeft = a - 1
	cz = Fn6949(m, 0, 1000, x+8)
	b = m.M
	a = m.StepsLeft
	ch = *(*int64)(unsafe.Add(b, uint32(x)+8))
	ci = 1000000000
	cj = base.I64_div_u_s(ch, ci)
	*(*int64)(unsafe.Add(b, uint32(aC))) = cj
	cA = base.I32_div_u_s(base.I32_wrap_i64(ch-cj*ci), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(aC)+8)) = base.I64_extend_i32_u(cA)
w:
	m.G0 = x + 16
	i = c + 96
	aD = c + 80
	aE = 16
	aF = *(*int32)(unsafe.Add(b, uint32(i)+20))
	bv = aF + 128
	*(*int32)(unsafe.Add(b, uint32(i)+20)) = bv
	cB = *(*int32)(unsafe.Add(b, uint32(i)+24))
	*(*int32)(unsafe.Add(b, uint32(i)+24)) = cB + base.B2i32(uint32(bv) < uint32(aF)) + 0
	aG = int32(uint32(aF)>>3) & 63
	P = 64 - aG
	if uint32(P) <= uint32(aE) {
		goto x
	}
	aH = 0
	bx = aG
y:
	by = aE - aH
	if by == 0 {
		goto z
	}
	base.MemoryCopy(m, i+bx+28, aD+aH, by)
z:
	bz = 0
	base.MemoryFill(m, c, bz, int32(65))
	aI = 64
	cC = m.G0
	Q = cC - 400
	m.G0 = Q
	m.StepsLeft = a - 1
	cD = Fn7048(m, Q+10)
	b = m.M
	a = m.StepsLeft
	if cD == bz {
		goto A
	}
	aJ = -1
c:
	m.G0 = Q + 400
	if aJ != 0 {
		goto d
	}
	j = c + 96
	if c&3 == 0 {
		o = c
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cE != 0 {
		goto B
	}
	p = c - c
C:
	aN = *(*int32)(unsafe.Add(b, uint32(j)+20))
	bO = 3
	bP = aN + p<<(uint(bO)%32)
	*(*int32)(unsafe.Add(b, uint32(j)+20)) = bP
	cJ = *(*int32)(unsafe.Add(b, uint32(j)+24))
	*(*int32)(unsafe.Add(b, uint32(j)+24)) = cJ + base.B2i32(uint32(bP) < uint32(aN)) + int32(uint32(p)>>29)
	aO = int32(uint32(aN)>>(uint(bO)%32)) & 63
	U = 64 - aO
	if uint32(U) <= uint32(p) {
		goto D
	}
	aP = 0
	bR = aO
E:
	bS = p - aP
	if bS == 0 {
		goto d
	}
	base.MemoryCopy(m, j+bR+28, c+aP, bS)
d:
	m.StepsLeft = a - 1
	cK = Fn1382(m, c, 16)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto F
	}
	if cK != 0 {
		goto e
	}
	k = c + 96
	aQ = 16
	aR = *(*int32)(unsafe.Add(b, uint32(k)+20))
	bT = aR + 128
	*(*int32)(unsafe.Add(b, uint32(k)+20)) = bT
	cM = *(*int32)(unsafe.Add(b, uint32(k)+24))
	*(*int32)(unsafe.Add(b, uint32(k)+24)) = cM + base.B2i32(uint32(bT) < uint32(aR)) + 0
	aS = int32(uint32(aR)>>3) & 63
	V = 64 - aS
	if uint32(V) <= uint32(aQ) {
		goto G
	}
	aT = 0
	bV = aS
H:
	bW = aQ - aT
	if bW == 0 {
		goto e
	}
	base.MemoryCopy(m, k+bV+28, c+aT, bW)
e:
	aU = c + 80
	cN = m.G0
	D = cN - 16
	m.G0 = D
	if aU == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(D)+8)) = 0
	m.StepsLeft = a - 1
	cO = Fn6949(m, 0, 1000, D+8)
	b = m.M
	a = m.StepsLeft
	ck = *(*int64)(unsafe.Add(b, uint32(D)+8))
	cl = 1000000000
	cm = base.I64_div_u_s(ck, cl)
	*(*int64)(unsafe.Add(b, uint32(aU))) = cm
	cP = base.I32_div_u_s(base.I32_wrap_i64(ck-cm*cl), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(aU)+8)) = base.I64_extend_i32_u(cP)
I:
	m.G0 = D + 16
	l = c + 96
	aV = c + 80
	aW = 16
	aX = *(*int32)(unsafe.Add(b, uint32(l)+20))
	bX = aX + 128
	*(*int32)(unsafe.Add(b, uint32(l)+20)) = bX
	cQ = *(*int32)(unsafe.Add(b, uint32(l)+24))
	*(*int32)(unsafe.Add(b, uint32(l)+24)) = cQ + base.B2i32(uint32(bX) < uint32(aX)) + 0
	aY = int32(uint32(aX)>>3) & 63
	W = 64 - aY
	if uint32(W) <= uint32(aW) {
		goto J
	}
	aZ = 0
	bZ = aY
K:
	b0 = aW - aZ
	if b0 == 0 {
		goto L
	}
	base.MemoryCopy(m, l+bZ+28, aV+aZ, b0)
L:
	cR = *(*int32)(unsafe.Add(b, uint32(c)+188))
	b5 = cR
M:
	q = c + 96
	cT = m.G0
	G = cT - 16
	m.G0 = G
	a5 = *(*int32)(unsafe.Add(b, uint32(q)+20))
	Y = 16711935
	b6 = 8
	b7 = 24
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = base.I32_rotr(a5&Y, b6) | base.I32_rotr(a5, b7)&Y
	b8 = *(*int32)(unsafe.Add(b, uint32(q)+24))
	*(*int32)(unsafe.Add(b, uint32(G)+8)) = base.I32_rotr(b8&Y, b6) | base.I32_rotr(b8, b7)&Y
	b9 = 56
	ca = int32(uint32(a5)>>3) & 63
	if uint32(ca) < uint32(b9) {
		goto N
	}
	cb = 120
O:
	m.StepsLeft = a - 1
	Fn1138(m, q, 9193888, cb-ca)
	b = m.M
	a = m.StepsLeft
	cc = 8
	m.StepsLeft = a - 1
	Fn1138(m, q, G+cc, cc)
	b = m.M
	a = m.StepsLeft
	H = 0
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == 20 {
		goto Q
	}
	Z = b5 + 1 + H
	aa = q + H
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+3)))
	*(*uint8)(unsafe.Add(b, uint32(Z))) = uint8(cU)
	cV = int32(*(*uint16)(unsafe.Add(b, uint32(aa)+2)))
	*(*uint8)(unsafe.Add(b, uint32(Z+1))) = uint8(cV)
	cW = *(*int32)(unsafe.Add(b, uint32(aa)))
	cX = int32(uint32(cW) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(Z+2))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(b, uint32(aa)))
	*(*uint8)(unsafe.Add(b, uint32(Z+3))) = uint8(cY)
	H = H + 4
	goto P
g:
	bc = c + 124
	if J == 0 {
		goto R
	}
	base.MemoryCopy(m, bc+ag, ad, J)
R:
	m.StepsLeft = a - 1
	Fn1141(m, e, bc)
	b = m.M
	a = m.StepsLeft
	s = J
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(s+63) < uint32(ae)) {
		ah = s
		bd = 0
		goto h
	}
	m.StepsLeft = a - 1
	Fn1141(m, e, ad+s)
	b = m.M
	a = m.StepsLeft
	s = s + 64
	goto S
j:
	n = c + 96
	a0 = l0 + 1
	a1 = 20
	a2 = *(*int32)(unsafe.Add(b, uint32(n)+20))
	b1 = a2 + 160
	*(*int32)(unsafe.Add(b, uint32(n)+20)) = b1
	cS = *(*int32)(unsafe.Add(b, uint32(n)+24))
	*(*int32)(unsafe.Add(b, uint32(n)+24)) = cS + base.B2i32(uint32(b1) < uint32(a2)) + 0
	a3 = int32(uint32(a2)>>3) & 63
	X = 64 - a3
	if uint32(X) <= uint32(a1) {
		goto T
	}
	a4 = 0
	b3 = a3
U:
	b4 = a1 - a4
	if b4 == 0 {
		goto V
	}
	base.MemoryCopy(m, n+b3+28, a0+a4, b4)
V:
	b5 = l0
	goto M
k:
	bg = c + 124
	if K == 0 {
		goto W
	}
	base.MemoryCopy(m, bg+al, ai, K)
W:
	m.StepsLeft = a - 1
	Fn1141(m, f, bg)
	b = m.M
	a = m.StepsLeft
	t = K
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(t+63) < uint32(aj)) {
		am = t
		bh = 0
		goto l
	}
	m.StepsLeft = a - 1
	Fn1141(m, f, ai+t)
	b = m.M
	a = m.StepsLeft
	t = t + 64
	goto X
n:
	bk = c + 124
	if L == 0 {
		goto Y
	}
	base.MemoryCopy(m, bk+aq, an, L)
Y:
	m.StepsLeft = a - 1
	Fn1141(m, g, bk)
	b = m.M
	a = m.StepsLeft
	u = L
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(u+63) < uint32(ao)) {
		ar = u
		bl = 0
		goto o
	}
	m.StepsLeft = a - 1
	Fn1141(m, g, an+u)
	b = m.M
	a = m.StepsLeft
	u = u + 64
	goto Z
q:
	bo = c + 124
	if N == 0 {
		goto aa
	}
	base.MemoryCopy(m, bo+av, as, N)
aa:
	m.StepsLeft = a - 1
	Fn1141(m, h, bo)
	b = m.M
	a = m.StepsLeft
	v = N
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(v+63) < uint32(at)) {
		aw = v
		bp = 0
		goto r
	}
	m.StepsLeft = a - 1
	Fn1141(m, h, as+v)
	b = m.M
	a = m.StepsLeft
	v = v + 64
	goto ab
t:
	bs = c + 124
	if O == 0 {
		goto ac
	}
	base.MemoryCopy(m, bs+aA, ax, O)
ac:
	m.StepsLeft = a - 1
	Fn1141(m, d, bs)
	b = m.M
	a = m.StepsLeft
	w = O
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(w+63) < uint32(ay)) {
		aB = w
		bt = 0
		goto u
	}
	m.StepsLeft = a - 1
	Fn1141(m, d, ax+w)
	b = m.M
	a = m.StepsLeft
	w = w + 64
	goto ad
x:
	bw = c + 124
	if P == 0 {
		goto ae
	}
	base.MemoryCopy(m, bw+aG, aD, P)
ae:
	m.StepsLeft = a - 1
	Fn1141(m, i, bw)
	b = m.M
	a = m.StepsLeft
	y = P
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(y+63) < uint32(aE)) {
		aH = y
		bx = 0
		goto y
	}
	m.StepsLeft = a - 1
	Fn1141(m, i, aD+y)
	b = m.M
	a = m.StepsLeft
	y = y + 64
	goto af
A:
	z = 0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(Q+75+z))))
	*(*uint8)(unsafe.Add(b, uint32(c+z))) = uint8(bA)
	if bA == 0 {
		bC = z
		goto ah
	}
	bB = z + 1
	if aI != bB {
		z = bB
		goto ag
	}
	bC = aI
ah:
	if bC != aI {
		aJ = 0
		goto c
	}
	bD = 0
	*(*uint8)(unsafe.Add(b, uint32(c+63))) = uint8(bD)
	aJ = bD
	goto c
b:
	p = A - c
	goto C
a:
	bF = o + -5
	bG = o + -4
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = 4
	bI = bF + bH
	aL = bG + bH
	bJ = *(*int32)(unsafe.Add(b, uint32(aL)))
	bK = -2139062144
	if (16843008-bJ|bJ)&bK == bK {
		bF = bI
		bG = aL
		goto ai
	}
	bL = bI
	aM = aL
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = 1
	bN = bL + bM
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if cI != 0 {
		bL = bN
		aM = aM + bM
		goto aj
	}
	A = bN
	goto b
B:
	R = c + 1
	if R&3 == 0 {
		o = R
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if cF == 0 {
		A = R
		goto b
	}
	S = c + 2
	if S&3 == 0 {
		o = S
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if cG == 0 {
		A = S
		goto b
	}
	bE = 3
	T = c + bE
	if T&bE == 0 {
		o = T
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if cH == 0 {
		A = T
		goto b
	}
	aK = c + 4
	if aK&3 != 0 {
		A = aK
		goto b
	}
	o = aK
	goto a
D:
	bQ = c + 124
	if U == 0 {
		goto ak
	}
	base.MemoryCopy(m, bQ+aO, c, U)
ak:
	m.StepsLeft = a - 1
	Fn1141(m, j, bQ)
	b = m.M
	a = m.StepsLeft
	B = U
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(B+63) < uint32(p)) {
		aP = B
		bR = 0
		goto E
	}
	m.StepsLeft = a - 1
	Fn1141(m, j, c+B)
	b = m.M
	a = m.StepsLeft
	B = B + 64
	goto al
F:
	m.StepsLeft = a
	return 0
G:
	bU = c + 124
	if V == 0 {
		goto am
	}
	base.MemoryCopy(m, bU+aS, c, V)
am:
	m.StepsLeft = a - 1
	Fn1141(m, k, bU)
	b = m.M
	a = m.StepsLeft
	C = V
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(C+63) < uint32(aQ)) {
		aT = C
		bV = 0
		goto H
	}
	m.StepsLeft = a - 1
	Fn1141(m, k, c+C)
	b = m.M
	a = m.StepsLeft
	C = C + 64
	goto an
J:
	bY = c + 124
	if W == 0 {
		goto ao
	}
	base.MemoryCopy(m, bY+aY, aV, W)
ao:
	m.StepsLeft = a - 1
	Fn1141(m, l, bY)
	b = m.M
	a = m.StepsLeft
	E = W
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(E+63) < uint32(aW)) {
		aZ = E
		bZ = 0
		goto K
	}
	m.StepsLeft = a - 1
	Fn1141(m, l, aV+E)
	b = m.M
	a = m.StepsLeft
	E = E + 64
	goto ap
T:
	b2 = c + 124
	if X == 0 {
		goto aq
	}
	base.MemoryCopy(m, b2+a3, a0, X)
aq:
	m.StepsLeft = a - 1
	Fn1141(m, n, b2)
	b = m.M
	a = m.StepsLeft
	F = X
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(F+63) < uint32(a1)) {
		a4 = F
		b3 = 0
		goto U
	}
	m.StepsLeft = a - 1
	Fn1141(m, n, a0+F)
	b = m.M
	a = m.StepsLeft
	F = F + 64
	goto ar
as:
	cZ = *(*int32)(unsafe.Add(b, uint32(c)+188))
	cd = 1
	*(*uint8)(unsafe.Add(b, uint32(cZ))) = uint8(cd)
	c0 = *(*int32)(unsafe.Add(b, uint32(c)+188))
	cn = 0
	a7 = c0 + cd
	a8 = cn
	ba = cn
	a6 = a7
	ab = a8
	a9 = ba
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ab != 64 {
		goto au
	}
	m.G0 = c + 192
	m.StepsLeft = a
	return a9
N:
	cb = b9
	goto O
Q:
	m.StepsLeft = a - 1
	Fn7205(m, q, 92)
	b = m.M
	a = m.StepsLeft
	m.G0 = G + 16
	goto as
au:
	c1 = int64(*(*uint8)(unsafe.Add(b, uint32(a6))))
	a7 = a6 + 1
	a8 = ab + 8
	ba = c1<<(uint(ab)%64) | a9
	a6 = a7
	ab = a8
	a9 = ba
	goto at
}
func Fn1406(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, n, H, o, I, h, i, J, p, q, K, L, r, s, t int32
	var u, N, O, j, v, w, P, e, c, Q, x, f, g, k, y, z int32
	var A, B, l, C, D, E, R, S, F, T, U int32
	G = m.G0
	d = G - 16
	m.G0 = d
	n = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == n {
		goto e
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = 0
	r = h
	s = n
	t = h
	u = h
f:
	m.StepsLeft = b - 1
	Fn3421(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v&1 == 0 {
		goto g
	}
	w = 0
	m.StepsLeft = b - 1
	Fn6840(m, w, 2, 8469212, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = O
	goto c
e:
	i = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	j = p
	goto c
a:
	m.StepsLeft = b
	return
i:
	q = 1
	m.StepsLeft = b - 1
	K = Fn3453(m, i, d+12, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	r = q
	s = 9
	t = i
	u = 4
	goto f
g:
	e = int32(uint32(v) >> 1)
	m.StepsLeft = b - 1
	c = Fn5415(m, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = x
	g = j + 17
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == f {
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	y = k & 223
	z = y + -65 ^ (y + -71)
	A = 31
	if int32(uint32(z)>>(uint(A)%32))|(k^48+-10)>>(uint(A)%32) == 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	l = B & 223
	C = l + -65 ^ (l + -71)
	D = 31
	if int32(uint32(C)>>(uint(D)%32))|(B^48+-10)>>(uint(D)%32) == 0 {
		goto d
	}
	E = 31
	R = l + C>>(uint(E)%32)&217 + -16 | (z>>(uint(E)%32)&9+k)<<4
	*(*uint8)(unsafe.Add(a, uint32(c+f+16))) = uint8(R)
	f = f + 1
	g = g + 2
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(c+16+e))) = uint8(U)
	goto b
l:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = b - 1
	Fn6840(m, F, 2, 8472120, F)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	goto l
}
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, d, y, f, z, A, B, o, C, p, q, r, D, E, F int32
	var g, G, h, H, i, I, J, s, t, K, L, N, j, O, k, P int32
	var l, Q, R, S, u, T, U, V, W, e, v, w, X, n, Y int32
	x = m.G0
	b = x - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		p = l1
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if f&65280 == 0 {
		o = f
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	o = B
g:
	if o&255 != 6 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = b + 32
	q = C
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = p
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 6 {
		j = l2
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if h&65280 == 0 {
		s = h
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	s = J
j:
	if s&255 == 6 {
		j = b + 16
		goto b
	}
	t = b + 16
	m.StepsLeft = c - 1
	K = Fn3454(m, t, b+8, 2)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		k = t
		goto c
	}
	m.StepsLeft = c - 1
	Fn3429(m, 2, 4, b+16)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = b + 16
d:
	if g != b+32 {
		n = e
		goto k
	}
	v = g
	w = e
l:
	m.StepsLeft = c - 1
	Fn5095(m, v)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = w
k:
	if n != b+16 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn5095(m, n)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	m.G0 = b + 48
	m.StepsLeft = c
	return
h:
	r = b + 32
	m.StepsLeft = c - 1
	D = Fn3454(m, r, b+12, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		g = r
		goto i
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+32)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		v = b + 32
		w = l2
		goto l
	}
a:
	m.StepsLeft = c
	return
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch P + -2 {
	case 0:
		goto n
	case 1:
		l = 1
		goto e
	default:
	}
	m.StepsLeft = c - 1
	Q = Fn3444(m, l3, b+7, 3)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto o
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	u = S
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn1445(m, l0, T, U, u&1)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = k
	goto d
b:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	k = j
	goto c
o:
	m.StepsLeft = c - 1
	Fn3429(m, 3, 2, l3)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = k
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(l)
	u = l
	goto p
n:
	l = 0
	goto e
}
func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, b, e, K, g, L, N, O, s, P, t, u, v, Q, R, S int32
	var h, d, T, i, U, V, W, w, x, X, Y, Z, j, f, y, aa int32
	var k, z, l, n, o, A, B, C, D, E, p, F, G, ab, q, H int32
	var I, ac, r, ad int32
	J = m.G0
	b = J - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		t = l1
		u = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	if g&65280 == 0 {
		s = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	s = O
e:
	if s&255 != 6 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = b + 32
	u = P
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	h = t
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T != 6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = l2
	f = d
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aa) < uint32(k) {
		G = 2
		goto i
	}
	z = 16
	l = 0
	if k == l {
		p = l
		goto c
	}
	n = y + z
	o = f + z
	A = k
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != C {
		goto k
	}
	D = 1
	E = A + -1
	if E != 0 {
		n = n + D
		o = o + D
		A = E
		goto j
	}
	p = l
c:
	if p != 0 {
		goto l
	}
	F = 3
m:
	G = F
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	q = j
n:
	if h != b+32 {
		r = q
		goto o
	}
	H = h
	I = q
p:
	m.StepsLeft = c - 1
	Fn5095(m, H)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = I
o:
	if r != b+16 {
		goto q
	}
	m.StepsLeft = c - 1
	Fn5095(m, r)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
q:
	m.G0 = b + 48
	m.StepsLeft = c
	return
f:
	v = b + 32
	m.StepsLeft = c - 1
	Q = Fn3454(m, v, b+12, 1)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		h = v
		goto g
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+32)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		H = b + 32
		I = l2
		goto p
	}
a:
	m.StepsLeft = c
	return
r:
	m.StepsLeft = c - 1
	Fn3429(m, 2, 4, b+16)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = b + 16
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	if i&65280 == 0 {
		w = i
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	w = W
s:
	if w&255 == 6 {
		x = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
		j = b + 16
		f = x
		goto b
	}
	m.StepsLeft = c - 1
	X = Fn3454(m, b+16, b+8, 2)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = b + 16
	f = Z
	goto b
k:
	p = B - C
	goto c
l:
	F = 2
	goto m
}
func Fn1456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, d, y, f, z, A, B, n, C, o, p, q, D, E, F int32
	var g, G, h, H, i, I, J, r, s, K, L, N, j, O, k, P int32
	var t, Q, R, S, u, T, U, V, W, e, v, w, X, l, Y int32
	x = m.G0
	b = x - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		o = l1
		p = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if f&65280 == 0 {
		n = f
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	n = B
f:
	if n&255 != 6 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = b + 32
	p = C
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = o
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 6 {
		j = l2
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if h&65280 == 0 {
		r = h
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = J
i:
	if r&255 == 6 {
		j = b + 16
		goto b
	}
	s = b + 16
	m.StepsLeft = c - 1
	K = Fn3454(m, s, b+8, 2)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		k = s
		goto c
	}
	m.StepsLeft = c - 1
	Fn3429(m, 2, 4, b+16)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = b + 16
d:
	if g != b+32 {
		l = e
		goto j
	}
	v = g
	w = e
k:
	m.StepsLeft = c - 1
	Fn5095(m, v)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = w
j:
	if l != b+16 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn5095(m, l)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
l:
	m.G0 = b + 48
	m.StepsLeft = c
	return
g:
	q = b + 32
	m.StepsLeft = c - 1
	D = Fn3454(m, q, b+12, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		g = q
		goto h
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+32)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		v = b + 32
		w = l2
		goto k
	}
a:
	m.StepsLeft = c
	return
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if P != 4 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = t
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.StepsLeft = c - 1
	Fn1454(m, l0, T, U, u)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = k
	goto d
b:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	k = j
	goto c
o:
	m.StepsLeft = c - 1
	Fn3429(m, 3, 0, l3)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = k
	goto d
m:
	m.StepsLeft = c - 1
	Q = Fn3447(m, l3, b+4, 3)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = S
	goto n
}
func Fn1472(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, l, n, o, F, h, i, G, H, p, I, J, j, K, q int32
	var L, N, r, s, O, t, u, P, Q, R, v, w, x, y, z, A int32
	var S, T, B, e, d, U, C, k, D, V, W, X, f, Y, g, Z int32
	var aa, ab int32
	E = m.G0
	c = E - 272
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = -3
	if uint32(n) < uint32(l+n) {
		goto e
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	x = o
	y = h
	z = h
	A = h
f:
	m.StepsLeft = b - 1
	Fn3421(m, x, z, 0, y, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 272
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn1415(m, u, t, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+268))
	e = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	d = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if e == C {
		goto h
	}
	base.MemoryCopy(m, k, B+16, e)
h:
	D = k + e
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(X)
	f = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D+-1) <= uint32(f) {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = f + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+Y))))
	if Z == 0 {
		f = g
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ab)
	f = g
	goto c
e:
	i = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = H
j:
	if l != 1 {
		goto k
	}
	t = 6
	u = 8570569
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+268))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if Q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto b
a:
	m.StepsLeft = b
	return
d:
	x = 9
	y = 4
	z = v
	A = w
	goto f
i:
	p = 1
	m.StepsLeft = b - 1
	I = Fn3453(m, i, c+268, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		v = p
		w = i
		goto d
	}
	goto j
k:
	j = l0 + 64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K != 6 {
		goto m
	}
	r = j
n:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = O
	u = s + 16
	goto l
m:
	q = 2
	m.StepsLeft = b - 1
	L = Fn3453(m, j, c, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		v = q
		w = j
		goto d
	}
	r = c
	goto n
}
func Fn1483(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ad, d, u, ae, v, w, af, ag, H, ah, ai, x, aj, I, J, ak int32
	var al, am, y, K, z, A, k, an, ao, ap, aq, L, e, p, f, q int32
	var B, N, O, r, g, h, c, C, l, D, E, s, t, n, i, P int32
	var Q, ar, as, R, S, T, U, at, j, V, W, F, G, o, au, av int32
	var aw, ax, ay, az, aA, aB, X, Y, Z, aa, ab, ac, aC int32
	_, _ = ao, av
	ad = m.G0
	d = ad - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u&-2 == 2 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn3420(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = 0
	Z = v
	aa = 1
	ab = v
	ac = v
j:
	m.StepsLeft = a - 1
	Fn3421(m, aa, ac, 0, Z, ab)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
i:
	w = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if af != 6 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ag
l:
	x = l0 + 64
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aj != 6 {
		goto m
	}
	I = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = I
	y = I
n:
	K = *(*int32)(unsafe.Add(b, uint32(d)+12))
	z = *(*int32)(unsafe.Add(b, uint32(K)+12))
	A = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if z != 0-A {
		goto o
	}
	if uint32(u) < 3 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	an = *(*int32)(unsafe.Add(b, uint32(k)+24))
	if an == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	ao = Fn3546(m, k, float64(0))
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto d
a:
	m.StepsLeft = a
	return
f:
	Z = 4
	aa = 9
	ab = X
	ac = Y
	goto j
k:
	H = 1
	m.StepsLeft = a - 1
	ah = Fn3453(m, w, d+12, H)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		X = w
		Y = H
		goto f
	}
	goto l
m:
	J = 2
	m.StepsLeft = a - 1
	ak = Fn3453(m, x, d+8, J)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		X = x
		Y = J
		goto f
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)+8))
	y = am
	goto n
o:
	L = 16
	e = K + L
	p = z
	f = y + L
	q = A
	B = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = f + q
	O = e + p
	r = 0
	g = r
	h = r
	c = r
	C = r
	l = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(O) <= uint32(l) {
		goto s
	}
	D = g
	E = h
	s = c
	t = C
	n = f
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(N) <= uint32(n) {
		goto u
	}
	i = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = l + i
	if uint32(O) <= uint32(P) {
		goto b
	}
	Q = n + i
	if uint32(N) <= uint32(Q) {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ar != as {
		goto b
	}
	i = i + 1
	goto v
p:
	m.StepsLeft = a - 1
	Fn5096(m, k+8)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = 5
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 0
	goto e
w:
	if uint32(u) < 3 {
		goto g
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	au = *(*int32)(unsafe.Add(b, uint32(o)+24))
	if au == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	av = Fn3546(m, o, base.F64_div(base.F64_mul(base.F64_convert_i32_u(G), float64(200)), base.F64_convert_i32_u(A+z)))
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	goto d
y:
	G = F + B
	goto w
s:
	if c != 0 {
		goto z
	}
	F = 0
h:
	goto y
u:
	g = D
	h = E
	c = s
	C = t
	l = l + 1
	goto r
b:
	if uint32(i) <= uint32(s) {
		R = D
		S = E
		T = s
		U = t
		goto A
	}
	R = l - e
	S = n - f
	T = i
	U = t + 1
A:
	D = R
	E = S
	s = T
	t = U
	n = n + 1
	goto t
z:
	if g == 0 {
		j = c
		goto c
	}
	if h == 0 {
		j = c
		goto c
	}
	if uint32(C) < 2 {
		j = c
		goto c
	}
	m.StepsLeft = a - 1
	at = Fn1484(m, e, g, f, h)
	b = m.M
	a = m.StepsLeft
	j = at + c
c:
	V = c + g
	if uint32(p) <= uint32(V) {
		F = j
		goto h
	}
	W = c + h
	if uint32(q) <= uint32(W) {
		F = j
		goto h
	}
	e = e + g + c
	p = p - V
	f = f + h + c
	q = q - W
	B = j + B
	goto q
x:
	m.StepsLeft = a - 1
	Fn5096(m, o+8)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(d)+8))
	az = *(*int32)(unsafe.Add(b, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(b, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(b, uint32(aA)+12))
	*(*int32)(unsafe.Add(b, uint32(o)+16)) = 5
	*(*float64)(unsafe.Add(b, uint32(o)+8)) = base.F64_div(base.F64_mul(base.F64_convert_i32_u(G), float64(200)), base.F64_convert_i32_u(az+aB))
	goto g
}
func Fn1521(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, l, n, o, I, e, f, J, K, p, L, N, q, g, O int32
	var r, s, P, Q, t, u, v, w, x, y, z, R, S, h, T, i int32
	var U, j, V, W, A, X, Y, Z, aa, ab, ac, B, ad, C, ae, d int32
	var D, k, af, ag, E, F, ah, G, ai, aj int32
	_, _, _ = Y, af, ai
	H = m.G0
	c = H - 16
	m.G0 = c
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = -3
	if uint32(o) < uint32(n+o) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3420(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
	w = e
	x = l
	y = e
	z = e
g:
	m.StepsLeft = b - 1
	Fn3421(m, x, y, 0, w, z)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if uint32(i) < uint32(j) {
		goto h
	}
	if j != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
d:
	if 0 < h {
		i = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = S
	goto d
f:
	f = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
l:
	q = 1
	if n == q {
		i = q
		goto c
	}
	g = l0 + 64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O != 4 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	h = r
	goto d
a:
	m.StepsLeft = b
	return
e:
	w = t
	x = 9
	y = u
	z = v
	goto g
k:
	p = 1
	m.StepsLeft = b - 1
	L = Fn3453(m, f, c+12, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto l
	}
	t = 4
	u = p
	v = f
	goto e
m:
	s = 2
	m.StepsLeft = b - 1
	P = Fn3446(m, g, c+8, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto j
	}
	t = 0
	u = s
	v = g
	goto e
h:
	aa = base.I32_div_u_s(j+-1, i)
	m.StepsLeft = b - 1
	ab = Fn5201(m, aa+1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = base.I32_div_u_s(ad, C)
	d = B + 16
	D = C
	k = ae
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	af = Fn3494(m, l1, d, D)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = d + E
	D = E
	k = k + -1
	goto n
i:
	m.StepsLeft = b - 1
	V = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	Y = Fn3494(m, l1, A+16, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = F + ah + 16
	if d == G {
		goto b
	}
	m.StepsLeft = b - 1
	ai = Fn3494(m, l1, d, G-d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1546(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, aB, aC, aD, aE, aF, v, U, aG, V, aH, aI, n, j, h int32
	var W, aJ, aK, w, x, aL, X, y, Y, o, p, aM, Z, aN, aO, aa int32
	var z, ab, A, B, aP, aQ, aR, ac, C, ad, D, k, E, F, G, aS int32
	var aT, ae, af, ag, q, r, aU, aV, aW, s, H, ah, d, I, l, e int32
	var ai, g, aX, aY, aZ, a0, a1, a2, a3, a4, i, a5, aj, J, a6, ak int32
	var K, a7, al, L, a8, am, N, a9, an, O, ba, ao, ap, bb, P, aq int32
	var bc, ar, as, t, bd, Q, be, bf, R, at, S, bg, bh, au, bi, av int32
	var bj, bk, u, bl, aw, bm, bn, bo, bp, ax, bq, br, T, ay, bs, az int32
	var bt, bu, f int32
	_ = aJ
	aA = m.G0
	c = aA - 32
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aB == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aD = Fn4906(m, aC, c+28, c+24, c+20)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD != -1 {
		goto p
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aF == 0 {
		f = -1
		goto a
	}
	v = -1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aG + v
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		f = v
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	f = v
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
c:
	f = 0
	goto a
p:
	n = l0 + 84
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j != 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W != 0 {
		w = W
		goto r
	}
	m.StepsLeft = b - 1
	aJ = Fn5285(m, h)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	w = aK
r:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x+(aL|w)<<2)))
	if X == -1 {
		goto g
	}
	y = x + X
	Y = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Y == h {
		A = y
		goto h
	}
	o = y
	p = Y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aM != w {
		goto d
	}
	if p == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Z != aN {
		goto d
	}
	m.StepsLeft = b - 1
	aO = Fn7207(m, p+16, h+16, Z)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		A = o
		goto h
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aa == -1 {
		goto g
	}
	z = x + aa
	ab = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ab != h {
		o = z
		p = ab
		goto s
	}
	A = z
h:
	B = A
t:
	if B == 0 {
		goto c
	}
	at = B
u:
	S = *(*int32)(unsafe.Add(a, uint32(at)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if bg&2 != 0 {
		goto v
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if bh == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bl&64 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	f = 1
	goto a
b:
	m.StepsLeft = b
	return 0
q:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aP != 42 {
		goto x
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aQ == 0 {
		goto y
	}
x:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = aR + 16
	C = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ad == C {
		q = ac
		r = C
		goto e
	}
	D = j + 1
	k = ac
	E = ad
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E & 255
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 0 {
		goto A
	}
	q = k
	r = F
e:
	m.StepsLeft = b - 1
	aU = Fn7086(m, r)
	a = m.M
	b = m.StepsLeft
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	m.StepsLeft = b - 1
	aW = Fn7086(m, aV)
	a = m.M
	b = m.StepsLeft
	if aU-aW != 0 {
		goto c
	}
y:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = 0
	d = 5381
	I = ah
	l = ah
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = s + I
	ai = H + l
	if uint32(ai) < 8 {
		goto C
	}
	g = 33
	aX = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	d = (((((((d*g+aX)*g+aY)*g+aZ)*g+a0)*g+a1)*g+a2)*g+a3)*g + a4
	I = I + 8
	l = l + -8
	goto B
g:
	B = 0
	goto t
D:
	q = af
	r = C
	goto e
A:
	if E&255 == G {
		goto E
	}
	m.StepsLeft = b - 1
	aS = Fn7086(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aT = Fn7086(m, G)
	a = m.M
	b = m.StepsLeft
	if aS != aT {
		q = k
		r = F
		goto e
	}
E:
	ae = 1
	af = k + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ag != 0 {
		D = D + ae
		k = af
		E = ag
		goto z
	}
	goto D
F:
	if R == 0 {
		goto c
	}
	at = R
	goto u
C:
	i = s - l
	switch ai {
	default:
		P = d
	case 1:
		goto G
	case 2:
		an = d
		O = i
		goto j
	case 3:
		goto H
	case 4:
		al = d
		L = i
		goto k
	case 5:
		goto I
	case 6:
		aj = d
		J = i
		goto l
	case 7:
		goto J
	}
K:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = aq + (bc|P)<<2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != -1 {
		goto M
	}
	R = 0
N:
	goto F
m:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	P = ao*33 + bb
	goto K
j:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	ao = an*33 + ba
	ap = O + 1
	goto m
n:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	an = am*33 + a9
	O = N + 1
	goto j
k:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	am = al*33 + a8
	N = L + 1
	goto n
o:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	al = ak*33 + a7
	L = K + 1
	goto k
l:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ak = aj*33 + a6
	K = J + 1
	goto o
J:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aj = d*33 + a5
	J = s - l + 1
	goto l
G:
	ao = d
	ap = i
	goto m
H:
	am = d
	N = i
	goto n
I:
	ak = d
	K = i
	goto o
M:
	t = aq + as
	bd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bd != P|-2147483648 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if Q == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if be != H {
		goto f
	}
	m.StepsLeft = b - 1
	bf = Fn7207(m, Q+16, s, H)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		R = t
		goto N
	}
f:
	ar = t + 12
	goto L
v:
	bn = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bp + ax
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + ax
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8428180, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if br != 0 {
		goto O
	}
	f = -1
	goto a
w:
	aw = 1
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bm + aw
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	f = aw
	goto a
O:
	T = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bs + T
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		f = T
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5416(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	f = T
	goto a
}
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, c, aT, aU, aV, aW, aX, Q, R, S, aY, aZ, T, a0, U, o int32
	var p, q, r, V, W, X, Y, Z, aa, s, t, ab, ac, ad, ae, af int32
	var ag, u, ah, v, w, a1, d, h, ai, x, i, y, e, z, j, A int32
	var B, aj, ak, a2, al, am, an, ao, a3, ap, aq, C, ar, a4, a5, D int32
	var as, E, a6, f, k, at, F, l, G, g, H, n, I, J, au, av int32
	var a7, aw, ax, ay, az, a8, aA, aB, K, aC, a9, ba, aD, aE, bb, L int32
	var N, aF, aG, aH, aI, aJ, aK, O, P, aL, aM, aN, aO, aP, aQ, bc int32
	var bd, be, bf, bg, bh, aR int32
	var bi, bj, bk, bl int64
	aS = m.G0
	c = aS - 416
	m.G0 = c
	if l3 < 3 {
		goto b
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aT)
	aU = 12330
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aV != 42 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aW != 48 {
		goto b
	}
	aX = 49
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(aX)
b:
	Q = 0
	m.StepsLeft = b - 1
	R = Fn1651(m, l0, l1, l2, l3, 16)
	a = m.M
	b = m.StepsLeft
	bi = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(c)+342)) = bl
	if R != 0 {
		goto f
	}
	T = 9200552
g:
	a0 = 0
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	o = c + 350
	base.MemoryFill(m, o, int32(85), int32(62))
	*(*uint8)(unsafe.Add(a, uint32(c)+412)) = uint8(a0)
	m.StepsLeft = b - 1
	p = Fn1651(m, 8388608, c+320, o, 61, 1)
	a = m.M
	b = m.StepsLeft
	if p != o {
		u = Q
		goto d
	}
	q = p
	r = c + 320
	V = 29
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W != X {
		goto i
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		q = q + Y
		r = r + Y
		V = Z
		goto h
	}
	aa = 0
j:
	if aa != 0 {
		u = Q
		goto d
	}
	s = p + 29
	t = T
	ab = 34
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != ad {
		goto l
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		s = s + ae
		t = t + ae
		ab = af
		goto k
	}
	ag = 0
m:
	u = base.B2i32(ag == 0)
d:
	ah = 8552408
	v = c + 160
	w = 0
	a1 = m.G0
	d = a1 - 16
	h = w
	ai = ah
	x = w
	i = w
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 18 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	y = 0
	e = ai
	z = x
	j = y
	A = y
	B = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 4 {
		goto q
	}
	aj = 8
	ak = B << (uint(aj) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	al = ak | a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	am = A << (uint(aj) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	an = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ao = am | an
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a3 != 0 {
		goto r
	}
	ap = ah
s:
	if j != 0 {
		goto t
	}
	aq = 0
u:
	e = ap
	z = aq | z
	j = j + 1
	A = ao
	B = al
	goto p
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+322)) = uint8(S)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[17]))))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY&1<<2)+uint32(_consts[18])))
	T = aZ
	goto g
i:
	aa = W - X
	goto j
l:
	ag = ac - ad
	goto m
v:
	as = 8552408
	E = 0
	a6 = m.G0
	f = a6 - 16
	k = E
	at = as
	F = E
	l = E
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 18 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	G = 0
	g = at
	H = F
	n = G
	I = G
	J = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 4 {
		goto z
	}
	au = 8
	av = J << (uint(au) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aw = av | a7
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	ax = I << (uint(au) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ax
	ay = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	az = ax | ay
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a8 != 0 {
		goto A
	}
	aA = as
B:
	if n != 0 {
		goto C
	}
	aB = 0
D:
	g = aA
	H = aB | H
	n = n + 1
	I = az
	J = aw
	goto y
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	D = 65536
	*(*int32)(unsafe.Add(a, uint32(v))) = a5 ^ D&(x<<9)&(D-(i&65535|int32(uint32(i)>>16)))&D
	goto v
q:
	C = h << 2
	ar = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c+240+C))) = ar
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(v+C))) = ar ^ a4
	h = h + 1
	ai = e
	x = z
	i = B ^ A | i
	goto n
r:
	ap = e + 1
	goto s
t:
	aq = an & 128
	goto u
E:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aE ^ 65536
	if u == 0 {
		goto a
	}
	if aE != -610444868 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if bb != 859059456 {
		goto a
	}
	L = c + 240
	N = c + 80
	aF = 72
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aG != aH {
		goto G
	}
	aI = 1
	aJ = aF + -1
	if aJ != 0 {
		L = L + aI
		N = N + aI
		aF = aJ
		goto F
	}
	aK = 0
H:
	if aK != 0 {
		goto a
	}
	O = c + 160
	P = c
	aL = 72
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aM != aN {
		goto J
	}
	aO = 1
	aP = aL + -1
	if aP != 0 {
		O = O + aO
		P = P + aO
		aL = aP
		goto I
	}
	aQ = 0
K:
	*(*int32)(unsafe.Add(a, _consts[16])) = U
	if aQ != 0 {
		goto e
	}
	aR = R
L:
	m.G0 = c + 416
	m.StepsLeft = b
	return aR
x:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = 65536
	*(*int32)(unsafe.Add(a, uint32(c))) = ba ^ 131072&(F<<9)&(aD-(l&65535|int32(uint32(l)>>16)))&aD
	goto E
z:
	K = k << 2
	aC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(c+80+K))) = aC
	a9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c+K))) = aC ^ a9
	k = k + 1
	at = g
	F = H
	l = J ^ I | l
	goto w
A:
	aA = g + 1
	goto B
C:
	aB = ay & 128
	goto D
e:
	if l3 < 3 {
		goto c
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(bc)
	bd = 12330
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(bd)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if be != 42 {
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if bf != 48 {
		goto c
	}
	bg = 49
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(bg)
c:
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = 28
	aR = bh
	goto L
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = U
	goto e
G:
	aK = aG - aH
	goto H
J:
	aQ = aM - aN
	goto K
}
func Fn1657(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, j, D, f, g, E, k, F, G, l, h, H, I, n int32
	var o, J, K, p, q, r, s, t, u, L, v, w, x, y, z, e int32
	var N, i, O, P, Q, d, R, S, T, U, V, W, A int32
	B = m.G0
	c = B - 128
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 2 {
		goto f
	}
	j = 2
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 0
	r = 1
	s = f
	t = f
	u = f
g:
	m.StepsLeft = b - 1
	Fn3421(m, r, t, 0, s, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
c:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+123)) = uint8(w)
	base.MemoryFill(m, c|1, int32(36), int32(122))
	z = 123
	if uint32(y) < uint32(z) {
		goto h
	}
	e = z
i:
	if e == 0 {
		goto j
	}
	base.MemoryCopy(m, c, x+16, e)
j:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+e))) = uint8(N)
	m.StepsLeft = b - 1
	i = Fn1656(m, H+16, c, c, c, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i != 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if Q != 42 {
		goto d
	}
	if P&255 != 48 {
		goto d
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(S)
	T = 12586
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
f:
	g = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 6 {
		goto l
	}
	l = g
m:
	h = l0 + 64
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I != 6 {
		goto n
	}
	v = h
	goto c
a:
	m.StepsLeft = b
	return
e:
	r = 9
	s = 4
	t = p
	u = q
	goto g
l:
	k = 1
	m.StepsLeft = b - 1
	F = Fn3453(m, g, c, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		p = k
		q = g
		goto e
	}
	l = c
	goto m
n:
	n = c + 124
	o = 2
	m.StepsLeft = b - 1
	J = Fn3453(m, h, n, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		v = n
		goto c
	}
	p = o
	q = h
	goto e
h:
	e = y
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if W&64 != 0 {
		goto o
	}
	A = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto b
d:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(U)
	V = 12330
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
o:
	A = 6
	goto p
}
func Fn1732(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, d, A, ap, B, aq, s, t, ar, C, as, at, au, c, av, g int32
	var aw, n, ax, o, ay, p, az, u, h, D, E, F, G, v, H, I int32
	var J, w, K, L, aA, j, N, O, P, Q, R, aB, S, aC, aD, aE int32
	var i, T, U, q, aF, aG, aH, aI, aJ, x, y, r, aK, aL, V, W int32
	var X, Y, aM, Z, aN, aa, ab, z, ac, ad, k, aO, aP, aQ, aR, ae int32
	var aS, aT, aU, l, aV, af, ag, ah, ai, aj, aW, aX, aY, aZ, a0, a1 int32
	var e, a2, ak, a3, al, a4, f, a5, am, a6, an, a7 int32
	_, _ = aR, aV
	ao = m.G0
	d = ao - 16
	m.G0 = d
	A = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap == A {
		goto l
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, B)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 0
	O = s
	P = s
	Q = A
	R = s
m:
	m.StepsLeft = b - 1
	Fn3421(m, Q, O, 0, P, R)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	S = c + 16
	m.StepsLeft = b - 1
	aC = Fn2813(m, S)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
l:
	t = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar != 6 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	c = C
p:
	if c == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = c + 16
	if g&3 == 0 {
		h = g
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aw != 0 {
		goto q
	}
	N = g - g
r:
	if av == N {
		goto h
	}
s:
	O = 1
	P = 16
	Q = 9
	R = t
	goto m
a:
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	as = Fn3453(m, t, d+12, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = au
	goto p
c:
	N = j - g
	goto r
b:
	D = h + -5
	E = h + -4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 4
	G = D + F
	v = E + F
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = v
		goto t
	}
	J = G
	w = v
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aA != 0 {
		J = L
		w = w + K
		goto u
	}
	j = L
	goto c
q:
	n = c + 17
	if n&3 == 0 {
		h = n
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ax == 0 {
		j = n
		goto c
	}
	o = c + 18
	if o&3 == 0 {
		h = o
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ay == 0 {
		j = o
		goto c
	}
	p = c + 19
	if p&3 == 0 {
		h = p
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if az == 0 {
		j = p
		goto c
	}
	u = c + 20
	if u&3 != 0 {
		j = u
		goto c
	}
	h = u
	goto b
n:
	aE = m.G0
	i = aE - 160
	m.G0 = i
	T = -1
	m.StepsLeft = b - 1
	U = Fn7001(m, S, i+156, 28034700, 28034704, 1)
	a = m.M
	b = m.StepsLeft
	if U == T {
		l = T
		goto d
	}
	q = -1
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	aH = Fn6999(m, U, aG, i+8, aF)
	a = m.M
	b = m.StepsLeft
	if aH == q {
		l = q
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if aI&61440 == 16384 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 54
	l = q
d:
	m.G0 = i + 160
	if l == 0 {
		goto w
	}
	aV = 0
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	ag = *(*int32)(unsafe.Add(a, _consts[21]))
	if ag != 0 {
		ai = ag
		goto x
	}
	ah = 28034768
	*(*int32)(unsafe.Add(a, _consts[21])) = ah
	ai = ah
x:
	if 76 < uint32(af) {
		goto y
	}
	aj = af
z:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[22]))))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	m.StepsLeft = b - 1
	aY = Fn7088(m, aW+10414028, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0
	m.StepsLeft = b - 1
	Fn6840(m, aZ, 2, 8561800, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
w:
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	if e == 0 {
		goto i
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a2 == 47 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ak&64 != 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	al = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto g
	}
	if ak&128 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
i:
	f = *(*int32)(unsafe.Add(a, _consts[24]))
	if f == 0 {
		goto j
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a5 == 47 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am&64 != 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	an = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto e
	}
	if am&128 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
v:
	aJ = 0
	x = *(*int32)(unsafe.Add(a, uint32(i)+156))
	m.StepsLeft = b - 1
	y = Fn7221(m, x)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aK != 46 {
		goto k
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if aL != 0 {
		goto k
	}
	V = 1
	W = 0
	X = y + V
	aa = X
	ab = V
	z = W
	ac = X
	ad = W
C:
	m.StepsLeft = b - 1
	k = Fn7235(m, aa+ad+1)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 48
	l = q
	goto d
k:
	Y = y + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Z = base.B2i32(aM != 0)
	m.StepsLeft = b - 1
	aN = Fn7221(m, r)
	a = m.M
	b = m.StepsLeft
	aa = Y + Z
	ab = aJ
	z = Z
	ac = Y
	ad = aN
	goto C
D:
	aO = 47
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aO)
	m.StepsLeft = b - 1
	aP = Fn7215(m, k+1, x)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		goto E
	}
	aQ = 47
	*(*uint8)(unsafe.Add(a, uint32(k+ac))) = uint8(aQ)
E:
	if ab != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aR = Fn7215(m, aP+y+z, r)
	a = m.M
	b = m.StepsLeft
F:
	ae = 0
	aS = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = k
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aT == ae {
		goto G
	}
	m.StepsLeft = b - 1
	Fn7238(m, aS)
	a = m.M
	b = m.StepsLeft
G:
	aU = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(aU)
	l = ae
	goto d
y:
	aj = 0
	goto z
A:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto g
B:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, h, f, r, i, j, s, k, d, t, u, v, w, x, y int32
	var z, A, l, B, n, C, D, E, F, o, G, H, I, J, e, K int32
	var L, N, O, g, P, p int32
	var Q int64
	q = m.G0
	c = q - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn5415(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	if l2 == i {
		goto d
	}
	base.MemoryCopy(m, j, l1, l2)
d:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(j+l2))) = uint8(s)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k | 128
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(u)
	Q = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	x = Fn4820(m, w, d, c+48, 1, c+32)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	n = -1
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if x != -1 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F + o
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568629, c+o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = H&-129 | k&128
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	switch I {
	case 0:
		p = n
		goto f
	default:
	case 2:
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn5108(m, c+48)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e < 1 {
		g = e
		goto b
	}
	if uint32(e) <= uint32(l2) {
		g = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e - l2
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8558558, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = l2
b:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = g
f:
	m.G0 = c + 64
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return 0
}
func Fn1797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gv, w, gw, bh, S, ax, ce, gx, T, cf, cg, U, gy, V, ch, ci int32
	var W, gz, X, cj, ck, Y, gA, cl, z, s, t, gB, ay, bi, gC, cm int32
	var cn, co, bj, bk, az, K, L, aA, cp, gD, cq, Z, gE, cr, gF, aa int32
	var cs, ct, ab, gG, ac, cu, cv, ad, gH, ae, cw, cx, cy, af, gI, cz int32
	var A, u, v, gJ, aB, bl, gK, cA, cB, cC, bm, bn, aC, N, O, aD int32
	var cD, gL, cE, aE, bo, cF, cG, ag, aF, bp, cH, cI, gM, cJ, cK, cL int32
	var cM, bq, cN, cO, cP, cQ, gN, cR, br, aG, e, gO, f, gP, q, j int32
	var cS, bs, cT, gQ, cU, aH, ah, cV, gR, bt, cW, cX, cY, aI, gS, cZ int32
	var c0, bu, c1, gT, c2, aJ, ai, c3, gU, bv, c4, c5, c6, aK, gV, c7 int32
	var c8, bw, c9, gW, da, aL, aj, db, gX, bx, dc, dd, de, aM, gY, df int32
	var dg, by, dh, gZ, di, aN, ak, dj, g0, bz, dk, dl, dm, g1, dn, g2 int32
	var do, o, x, bA, B, dp, dq, dr, bB, ds, dt, du, bC, g3, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, aO, aP, bD, bE int32
	var dJ, bF, dK, dL, dM, D, E, aQ, P, dN, bG, dO, dP, dQ, dR, dS int32
	var dT, g, g4, dU, g5, dV, g6, dW, g7, dX, g8, dY, g9, dZ, ha, d0 int32
	var hb, hc, d1, d2, d3, k, d4, bH, d5, hd, d6, aR, al, d7, he, bI int32
	var d8, d9, ea, aS, hf, eb, ec, bJ, ed, hg, ee, aT, am, ef, hh, bK int32
	var eg, eh, ei, aU, hi, ej, ek, bL, el, hj, em, aV, an, en, hk, bM int32
	var eo, ep, eq, aW, hl, er, es, bN, et, hm, eu, aX, ao, ev, hn, bO int32
	var ew, ex, ey, ho, c, F, hp, ez, eA, eB, hq, h, hr, r, l, eC int32
	var bP, eD, hs, eE, aY, ap, eF, ht, bQ, eG, eH, eI, aZ, hu, eJ, eK int32
	var bR, eL, hv, eM, a0, aq, eN, hw, bS, eO, eP, eQ, a1, hx, eR, eS int32
	var bT, eT, hy, eU, a2, ar, eV, hz, bU, eW, eX, eY, a3, hA, eZ, e0 int32
	var bV, e1, hB, e2, a4, as, e3, hC, bW, e4, e5, e6, hD, e7, hE, e8 int32
	var p, y, bX, C, e9, fa, fb, bY, fc, fd, fe, bZ, hF, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, a5, a6, b0, b1, ft int32
	var b2, fu, fv, fw, G, H, a7, Q, fx, b3, fy, fz, fA, fB, fC, fD int32
	var i, hG, fE, hH, fF, hI, fG, hJ, fH, hK, fI, hL, fJ, hM, fK, hN int32
	var hO, fL, fM, fN, n, fO, b4, fP, hP, fQ, a8, at, fR, hQ, b5, fS int32
	var fT, fU, a9, hR, fV, fW, b6, fX, hS, fY, ba, au, fZ, hT, b7, f0 int32
	var f1, f2, bb, hU, f3, f4, b8, f5, hV, f6, bc, av, f7, hW, b9, f8 int32
	var f9, ga, bd, hX, gb, gc, ca, gd, hY, ge, be, aw, gf, hZ, cb, gg int32
	var gh, gi, h0, d, I, h1, gj, gk, gl, h2, h3, h4, gm, R, h5, h6 int32
	var cc, h7, gn, h8, gp, cd, h9, gq, gr, gs, ia, gt, ib, J, ic, bf int32
	var gu int32
	var bg, id, ie int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gR, gU, gX, g0, he, hh, hk, hn, ht, hw, hz, hC, hQ, hT, hW, hZ
	gv = m.G0
	w = gv - 16
	m.G0 = w
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = bg
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if gw != 91 {
		goto H
	}
	bh = -1
	S = l0 + 1
	ax = l1 + bh
	ce = 0
	if S&3 == ce {
		goto t
	}
	if ax == 0 {
		goto t
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if gx != 93 {
		goto I
	}
	K = S
	L = ax
i:
	aA = K
	cp = L
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if gD != 93 {
		goto K
	}
	Z = aA
L:
	if Z == 0 {
		bf = bh
		goto m
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if gE != 58 {
		bf = bh
		goto m
	}
	bo = S
	cF = Z
	cG = Z + 2
M:
	ag = cG
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = ag + 1
	bp = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	cH = bp & 255
	if cH == 32 {
		ag = aF
		goto u
	}
	if 4294967290 < uint32(bp+-14) {
		ag = aF
		goto u
	}
	switch cH + -43 {
	case 0:
		cI = 1
		goto v
	default:
	case 2:
		goto N
	}
	cJ = ag + 0
	cK = bp
	cL = 1
O:
	cM = cK + -48
	if 9 < uint32(cM) {
		br = 0
		goto P
	}
	bq = cJ + 1
	cN = cM
	cO = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = 10
	cQ = cO*cP - cN
	gN = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	cR = gN + -48
	if uint32(cR) < uint32(cP) {
		bq = bq + 1
		cN = cR
		cO = cQ
		goto Q
	}
	br = cQ
P:
	if cL != 0 {
		goto R
	}
	aG = br
S:
	m.StepsLeft = b - 1
	e = Fn5426(m, bo, cF-bo)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto e
	}
	f = l2 + 8
	gP = m.G0
	q = gP - 16
	switch int32(1) {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	F = -1
f:
	if F < 1 {
		goto V
	}
	hp = 2
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(hp)
	ez = 65535
	eA = aG & ez
	eB = 8
	hq = (eA<<(uint(eB)%32) | int32(uint32(eA)>>(uint(eB)%32))) & ez
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(hq)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 32
	J = 0
g:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto e
	}
	bf = J
m:
	m.G0 = w + 16
	m.StepsLeft = b
	return bf
H:
	cr = 0
	if l0&3 == cr {
		goto w
	}
	if l1 == 0 {
		goto w
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if gF != 58 {
		goto W
	}
	N = l0
	O = l1
j:
	aD = N
	cD = O
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gL != 58 {
		goto Y
	}
	aE = aD
Z:
	if aE != 0 {
		goto aa
	}
	bf = -1
	goto m
n:
	Z = 0
	goto L
c:
	if z == 0 {
		goto n
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if gB == 93 {
		bk = s
		az = t
		goto x
	}
	if uint32(t) < 4 {
		bk = s
		az = t
		goto x
	}
	ay = s
	bi = t
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ay)))
	cm = gC ^ 1566399837
	cn = -2139062144
	if (16843008-cm|cm)&cn != cn {
		K = ay
		L = bi
		goto i
	}
	co = ay + 4
	bj = bi + -4
	if 3 < uint32(bj) {
		ay = co
		bi = bj
		goto ab
	}
	bk = co
	az = bj
x:
	if az == 0 {
		goto n
	}
	K = bk
	L = az
	goto i
t:
	z = base.B2i32(ax != ce)
	s = S
	t = ax
	goto c
I:
	T = l1 + -2
	cf = 0
	cg = base.B2i32(T != cf)
	U = l0 + 2
	if U&3 == cf {
		z = cg
		s = U
		t = T
		goto c
	}
	if T == 0 {
		z = cg
		s = U
		t = T
		goto c
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if gy == 93 {
		K = U
		L = T
		goto i
	}
	V = l1 + -3
	ch = 0
	ci = base.B2i32(V != ch)
	gu = 3
	W = l0 + gu
	if W&gu == ch {
		z = ci
		s = W
		t = V
		goto c
	}
	if V == 0 {
		z = ci
		s = W
		t = V
		goto c
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if gz == 93 {
		K = W
		L = V
		goto i
	}
	X = l1 + -4
	cj = 0
	ck = base.B2i32(X != cj)
	Y = l0 + 4
	if Y&3 == cj {
		z = ck
		s = Y
		t = X
		goto c
	}
	if X == 0 {
		z = ck
		s = Y
		t = X
		goto c
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if gA == 93 {
		K = Y
		L = X
		goto i
	}
	cl = l1 + -5
	z = base.B2i32(cl != 0)
	s = l0 + 5
	t = cl
	goto c
K:
	cq = cp + -1
	if cq != 0 {
		aA = aA + 1
		cp = cq
		goto J
	}
	goto n
aa:
	bo = l0
	cF = aE
	cG = aE + 1
	goto M
o:
	aE = 0
	goto Z
d:
	if A == 0 {
		goto o
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if gJ == 58 {
		bn = u
		aC = v
		goto y
	}
	if uint32(v) < 4 {
		bn = u
		aC = v
		goto y
	}
	aB = u
	bl = v
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aB)))
	cA = gK ^ 976894522
	cB = -2139062144
	if (16843008-cA|cA)&cB != cB {
		N = aB
		O = bl
		goto j
	}
	cC = aB + 4
	bm = bl + -4
	if 3 < uint32(bm) {
		aB = cC
		bl = bm
		goto ac
	}
	bn = cC
	aC = bm
y:
	if aC == 0 {
		goto o
	}
	N = bn
	O = aC
	goto j
w:
	A = base.B2i32(l1 != cr)
	u = l0
	v = l1
	goto d
W:
	aa = l1 + -1
	cs = 0
	ct = base.B2i32(aa != cs)
	ab = l0 + 1
	if ab&3 == cs {
		A = ct
		u = ab
		v = aa
		goto d
	}
	if aa == 0 {
		A = ct
		u = ab
		v = aa
		goto d
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if gG == 58 {
		N = ab
		O = aa
		goto j
	}
	ac = l1 + -2
	cu = 0
	cv = base.B2i32(ac != cu)
	ad = l0 + 2
	if ad&3 == cu {
		A = cv
		u = ad
		v = ac
		goto d
	}
	if ac == 0 {
		A = cv
		u = ad
		v = ac
		goto d
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if gH == 58 {
		N = ad
		O = ac
		goto j
	}
	ae = l1 + -3
	cw = 0
	cx = base.B2i32(ae != cw)
	cy = 3
	af = l0 + cy
	if af&cy == cw {
		A = cx
		u = af
		v = ae
		goto d
	}
	if ae == 0 {
		A = cx
		u = af
		v = ae
		goto d
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if gI == 58 {
		N = af
		O = ae
		goto j
	}
	cz = l1 + -4
	A = base.B2i32(cz != 0)
	u = l0 + 4
	v = cz
	goto d
Y:
	cE = cD + -1
	if cE != 0 {
		aD = aD + 1
		cD = cE
		goto X
	}
	goto o
v:
	gM = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	cJ = aF
	cK = gM
	cL = cI
	goto O
N:
	cI = 0
	goto v
R:
	aG = 0 - br
	goto S
V:
	h = l2 + 4
	hr = m.G0
	r = hr - 16
	switch int32(0) {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	I = -1
h:
	if I < 1 {
		goto af
	}
	h1 = 1
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(h1)
	gj = 65535
	gk = aG & gj
	gl = 8
	h2 = (gk<<(uint(gl)%32) | int32(uint32(gk)>>(uint(gl)%32))) & gj
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(h2)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	J = 0
	goto g
e:
	m.StepsLeft = b
	return 0
a:
	F = c
	goto f
U:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dn != 58 {
		do = e
		goto z
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if g2 == 58 {
		goto ag
	}
	F = 0
	goto f
T:
	j = 0
	cS = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bs = cS + -48
	if 9 < uint32(bs) {
		c = j
		goto a
	}
	cT = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if uint32(cT+-48) <= 9 {
		goto ah
	}
	cX = bs
	cY = 1
ai:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cX)
	aI = e + cY
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if gS != 46 {
		c = j
		goto a
	}
	cZ = aI + 1
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(cZ))))
	bu = c0 + -48
	if 9 < uint32(bu) {
		c = j
		goto a
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(aI)+2)))
	if uint32(c1+-48) <= 9 {
		goto aj
	}
	c5 = 1
	c6 = bu
ak:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(c6)
	aK = cZ + c5
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if gV != 46 {
		c = j
		goto a
	}
	c7 = aK + 1
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	bw = c8 + -48
	if 9 < uint32(bw) {
		c = j
		goto a
	}
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(aK)+2)))
	if uint32(c9+-48) <= 9 {
		goto al
	}
	dd = 1
	de = bw
am:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(de)
	aM = c7 + dd
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if gY != 46 {
		c = j
		goto a
	}
	df = aM + 1
	dg = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	by = dg + -48
	if 9 < uint32(by) {
		c = j
		goto a
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(aM)+2)))
	if 9 < uint32(dh+-48) {
		dl = by
		dm = 1
		goto an
	}
	if dg == 48 {
		c = j
		goto a
	}
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(aM)+3)))
	di = -48
	aN = gZ + di
	ak = 10
	dj = by*ak + dh + di
	g0 = base.B2i32(uint32(aN) < uint32(ak))
	if uint32(aN) < uint32(ak) {
		goto ao
	}
	bz = dj
ap:
	if 255 < uint32(bz) {
		c = j
		goto a
	}
	if uint32(aN) < uint32(ak) {
		goto aq
	}
	dk = 2
ar:
	dl = bz
	dm = dk
an:
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(dl)
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(df+dm))))
	F = base.B2i32(g1 == 0)
	goto f
ah:
	if cS == 48 {
		c = j
		goto a
	}
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	cU = -48
	aH = gQ + cU
	ah = 10
	cV = bs*ah + cT + cU
	gR = base.B2i32(uint32(aH) < uint32(ah))
	if uint32(aH) < uint32(ah) {
		goto as
	}
	bt = cV
at:
	if 255 < uint32(bt) {
		c = j
		goto a
	}
	if uint32(aH) < uint32(ah) {
		goto au
	}
	cW = 2
av:
	cX = bt
	cY = cW
	goto ai
as:
	bt = aH + cV*ah
	goto at
au:
	cW = 3
	goto av
aj:
	if c0 == 48 {
		c = j
		goto a
	}
	gT = int32(*(*int8)(unsafe.Add(a, uint32(aI)+3)))
	c2 = -48
	aJ = gT + c2
	ai = 10
	c3 = bu*ai + c1 + c2
	gU = base.B2i32(uint32(aJ) < uint32(ai))
	if uint32(aJ) < uint32(ai) {
		goto aw
	}
	bv = c3
ax:
	if 255 < uint32(bv) {
		c = j
		goto a
	}
	if uint32(aJ) < uint32(ai) {
		goto ay
	}
	c4 = 2
az:
	c5 = c4
	c6 = bv
	goto ak
aw:
	bv = aJ + c3*ai
	goto ax
ay:
	c4 = 3
	goto az
al:
	if c8 == 48 {
		c = j
		goto a
	}
	gW = int32(*(*int8)(unsafe.Add(a, uint32(aK)+3)))
	da = -48
	aL = gW + da
	aj = 10
	db = bw*aj + c9 + da
	gX = base.B2i32(uint32(aL) < uint32(aj))
	if uint32(aL) < uint32(aj) {
		goto aA
	}
	bx = db
aB:
	if 255 < uint32(bx) {
		c = j
		goto a
	}
	if uint32(aL) < uint32(aj) {
		goto aC
	}
	dc = 2
aD:
	dd = dc
	de = bx
	goto am
aA:
	bx = aL + db*aj
	goto aB
aC:
	dc = 3
	goto aD
ao:
	bz = aN + dj*ak
	goto ap
aq:
	dk = 3
	goto ar
z:
	o = 0
	x = do
	bA = dn
	B = -1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA&255 != 58 {
		goto aF
	}
	if B < 0 {
		goto aG
	}
aF:
	dp = base.I32_extend8_s(bA)
	dq = dp + -48
	if uint32(dq) < 10 {
		bB = dq
		goto aH
	}
	dr = dp | 32
	if 5 < uint32(dr+-97) {
		goto A
	}
	bB = dr + -87
aH:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(x)+1)))
	dt = ds + -48
	if uint32(dt) < 10 {
		dx = dt
		goto B
	}
	du = ds | 32
	if uint32(du+-97) <= 5 {
		goto aI
	}
	aO = bB
	aP = 1
p:
	*(*uint16)(unsafe.Add(a, uint32(q|o&7<<1))) = uint16(aO)
	bD = x + aP
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if bE != 0 {
		goto aJ
	}
	dJ = 1
	if -1 < B {
		D = o
		E = x
		aQ = dJ
		P = B
		goto k
	}
	if o == 7 {
		D = o
		E = x
		aQ = dJ
		P = B
		goto k
	}
	F = 0
	goto f
ag:
	do = e + 1
	goto z
aK:
	k = 0
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	bH = d4 + -48
	if 9 < uint32(bH) {
		c = k
		goto a
	}
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	if uint32(d5+-48) <= 9 {
		goto aL
	}
	d9 = bH
	ea = 1
aM:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(d9)
	aS = E + ea
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if hf != 46 {
		c = k
		goto a
	}
	eb = aS + 1
	ec = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	bJ = ec + -48
	if 9 < uint32(bJ) {
		c = k
		goto a
	}
	ed = int32(*(*int8)(unsafe.Add(a, uint32(aS)+2)))
	if uint32(ed+-48) <= 9 {
		goto aN
	}
	eh = 1
	ei = bJ
aO:
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(ei)
	aU = eb + eh
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if hi != 46 {
		c = k
		goto a
	}
	ej = aU + 1
	ek = int32(*(*int8)(unsafe.Add(a, uint32(ej))))
	bL = ek + -48
	if 9 < uint32(bL) {
		c = k
		goto a
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(aU)+2)))
	if uint32(el+-48) <= 9 {
		goto aP
	}
	ep = 1
	eq = bL
aQ:
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(eq)
	aW = ej + ep
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hl != 46 {
		c = k
		goto a
	}
	er = aW + 1
	es = int32(*(*int8)(unsafe.Add(a, uint32(er))))
	bN = es + -48
	if 9 < uint32(bN) {
		c = k
		goto a
	}
	et = int32(*(*int8)(unsafe.Add(a, uint32(aW)+2)))
	if 9 < uint32(et+-48) {
		ex = bN
		ey = 1
		goto aR
	}
	if es == 48 {
		c = k
		goto a
	}
	hm = int32(*(*int8)(unsafe.Add(a, uint32(aW)+3)))
	eu = -48
	aX = hm + eu
	ao = 10
	ev = bN*ao + et + eu
	hn = base.B2i32(uint32(aX) < uint32(ao))
	if uint32(aX) < uint32(ao) {
		goto aS
	}
	bO = ev
aT:
	if 255 < uint32(bO) {
		c = k
		goto a
	}
	if uint32(aX) < uint32(ao) {
		goto aU
	}
	ew = 2
aV:
	ex = bO
	ey = ew
aR:
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(ex)
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(er+ey))))
	c = base.B2i32(ho == 0)
	goto a
C:
	o = o + 1
	x = d2
	bA = d1
	B = d3
	goto aE
aW:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	d1 = hc
	d2 = bD + 1
	d3 = B
	goto C
k:
	if P < 0 {
		goto q
	}
	dN = 1
	bG = q + P<<(uint(dN)%32)
	dO = (D-P)<<(uint(dN)%32) + 2
	if dO == 0 {
		goto aX
	}
	base.MemoryCopy(m, bG-D<<1+14, bG, dO)
aX:
	if 6 < D {
		goto q
	}
	dP = 7 - D
	dQ = 1
	if dQ < dP {
		goto aY
	}
	dR = dQ
aZ:
	dS = dR << 1
	if dS == 0 {
		goto q
	}
	base.MemoryFill(m, bG, int32(0), dS)
q:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	g = 8
	g4 = dT<<(uint(g)%32) | int32(uint32(dT)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(g4)
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(q)+2)))
	g5 = dU<<(uint(g)%32) | int32(uint32(dU)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(g5)
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	g6 = dV<<(uint(g)%32) | int32(uint32(dV)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(g6)
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(q)+6)))
	g7 = dW<<(uint(g)%32) | int32(uint32(dW)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(g7)
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(q)+8)))
	g8 = dX<<(uint(g)%32) | int32(uint32(dX)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(g8)
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(q)+10)))
	g9 = dY<<(uint(g)%32) | int32(uint32(dY)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(g9)
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(q)+12)))
	ha = dZ<<(uint(g)%32) | int32(uint32(dZ)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(ha)
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+14)))
	hb = d0<<(uint(g)%32) | int32(uint32(d0)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(hb)
	if aQ == 0 {
		goto aK
	}
	F = 1
	goto f
B:
	dy = dx + bB<<4
	dz = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	dA = dz + -48
	if uint32(dA) < 10 {
		dC = dA
		goto a0
	}
	dB = dz | 32
	if 5 < uint32(dB+-97) {
		goto a1
	}
	dC = dB + -87
a0:
	dD = dC + dy<<4
	dE = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	dF = dE + -48
	if uint32(dF) < 10 {
		dH = dF
		goto a2
	}
	dG = dE | 32
	if 5 < uint32(dG+-97) {
		goto a3
	}
	dH = dG + -87
a2:
	dI = 4
	aO = dH + dD<<(uint(dI)%32)
	aP = dI
	goto p
aI:
	dx = du + -87
	goto B
A:
	F = 0
	goto f
aG:
	bC = 1
	g3 = 0
	*(*uint16)(unsafe.Add(a, uint32(q|o&7<<(uint(bC)%32)))) = uint16(g3)
	dv = x + bC
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if dw == 0 {
		D = o
		E = dv
		aQ = bC
		P = o
		goto k
	}
	if o != 7 {
		d1 = dw
		d2 = dv
		d3 = o
		goto C
	}
	goto A
a3:
	aO = dD
	aP = 3
	goto p
a1:
	aO = dy
	aP = 2
	goto p
aJ:
	bF = 0
	if o == 7 {
		c = bF
		goto a
	}
	if bE == 58 {
		goto aW
	}
	if bE != 46 {
		c = bF
		goto a
	}
	if 5 < uint32(o) {
		goto a4
	}
	if B < 0 {
		c = bF
		goto a
	}
a4:
	dK = 0
	dL = 1
	dM = o + dL
	*(*uint16)(unsafe.Add(a, uint32(q|dM&7<<(uint(dL)%32)))) = uint16(dK)
	D = dM
	E = x
	aQ = dK
	P = B
	goto k
aY:
	dR = dP
	goto aZ
aL:
	if d4 == 48 {
		c = k
		goto a
	}
	hd = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	d6 = -48
	aR = hd + d6
	al = 10
	d7 = bH*al + d5 + d6
	he = base.B2i32(uint32(aR) < uint32(al))
	if uint32(aR) < uint32(al) {
		goto a5
	}
	bI = d7
a6:
	if 255 < uint32(bI) {
		c = k
		goto a
	}
	if uint32(aR) < uint32(al) {
		goto a7
	}
	d8 = 2
a8:
	d9 = bI
	ea = d8
	goto aM
a5:
	bI = aR + d7*al
	goto a6
a7:
	d8 = 3
	goto a8
aN:
	if ec == 48 {
		c = k
		goto a
	}
	hg = int32(*(*int8)(unsafe.Add(a, uint32(aS)+3)))
	ee = -48
	aT = hg + ee
	am = 10
	ef = bJ*am + ed + ee
	hh = base.B2i32(uint32(aT) < uint32(am))
	if uint32(aT) < uint32(am) {
		goto a9
	}
	bK = ef
ba:
	if 255 < uint32(bK) {
		c = k
		goto a
	}
	if uint32(aT) < uint32(am) {
		goto bb
	}
	eg = 2
bc:
	eh = eg
	ei = bK
	goto aO
a9:
	bK = aT + ef*am
	goto ba
bb:
	eg = 3
	goto bc
aP:
	if ek == 48 {
		c = k
		goto a
	}
	hj = int32(*(*int8)(unsafe.Add(a, uint32(aU)+3)))
	em = -48
	aV = hj + em
	an = 10
	en = bL*an + el + em
	hk = base.B2i32(uint32(aV) < uint32(an))
	if uint32(aV) < uint32(an) {
		goto bd
	}
	bM = en
be:
	if 255 < uint32(bM) {
		c = k
		goto a
	}
	if uint32(aV) < uint32(an) {
		goto bf
	}
	eo = 2
bg:
	ep = eo
	eq = bM
	goto aQ
bd:
	bM = aV + en*an
	goto be
bf:
	eo = 3
	goto bg
aS:
	bO = aX + ev*ao
	goto aT
aU:
	ew = 3
	goto aV
af:
	m.StepsLeft = b - 1
	h3 = Fn1790(m, e, l2, w+12, w+8)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto e
	}
	if h3 != 0 {
		goto bh
	}
	gm = -1
	R = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if R == 0 {
		J = gm
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = R + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8434922, w)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto e
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if h6&64 != 0 {
		J = gm
		goto g
	}
	cc = -1
	h7 = *(*int32)(unsafe.Add(a, uint32(R)))
	gn = h7 + cc
	*(*int32)(unsafe.Add(a, uint32(R))) = gn
	if gn != 0 {
		J = cc
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, R)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto e
	}
	J = cc
	goto g
b:
	I = d
	goto h
ae:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if e7 != 58 {
		e8 = e
		goto D
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hE == 58 {
		goto bi
	}
	I = 0
	goto h
ad:
	l = 0
	eC = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bP = eC + -48
	if 9 < uint32(bP) {
		d = l
		goto b
	}
	eD = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if uint32(eD+-48) <= 9 {
		goto bj
	}
	eH = bP
	eI = 1
bk:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(eH)
	aZ = e + eI
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if hu != 46 {
		d = l
		goto b
	}
	eJ = aZ + 1
	eK = int32(*(*int8)(unsafe.Add(a, uint32(eJ))))
	bR = eK + -48
	if 9 < uint32(bR) {
		d = l
		goto b
	}
	eL = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+2)))
	if uint32(eL+-48) <= 9 {
		goto bl
	}
	eP = 1
	eQ = bR
bm:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(eQ)
	a1 = eJ + eP
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if hx != 46 {
		d = l
		goto b
	}
	eR = a1 + 1
	eS = int32(*(*int8)(unsafe.Add(a, uint32(eR))))
	bT = eS + -48
	if 9 < uint32(bT) {
		d = l
		goto b
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(a1)+2)))
	if uint32(eT+-48) <= 9 {
		goto bn
	}
	eX = 1
	eY = bT
bo:
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(eY)
	a3 = eR + eX
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if hA != 46 {
		d = l
		goto b
	}
	eZ = a3 + 1
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(eZ))))
	bV = e0 + -48
	if 9 < uint32(bV) {
		d = l
		goto b
	}
	e1 = int32(*(*int8)(unsafe.Add(a, uint32(a3)+2)))
	if 9 < uint32(e1+-48) {
		e5 = bV
		e6 = 1
		goto bp
	}
	if e0 == 48 {
		d = l
		goto b
	}
	hB = int32(*(*int8)(unsafe.Add(a, uint32(a3)+3)))
	e2 = -48
	a4 = hB + e2
	as = 10
	e3 = bV*as + e1 + e2
	hC = base.B2i32(uint32(a4) < uint32(as))
	if uint32(a4) < uint32(as) {
		goto bq
	}
	bW = e3
br:
	if 255 < uint32(bW) {
		d = l
		goto b
	}
	if uint32(a4) < uint32(as) {
		goto bs
	}
	e4 = 2
bt:
	e5 = bW
	e6 = e4
bp:
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(e5)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+e6))))
	I = base.B2i32(hD == 0)
	goto h
bj:
	if eC == 48 {
		d = l
		goto b
	}
	hs = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	eE = -48
	aY = hs + eE
	ap = 10
	eF = bP*ap + eD + eE
	ht = base.B2i32(uint32(aY) < uint32(ap))
	if uint32(aY) < uint32(ap) {
		goto bu
	}
	bQ = eF
bv:
	if 255 < uint32(bQ) {
		d = l
		goto b
	}
	if uint32(aY) < uint32(ap) {
		goto bw
	}
	eG = 2
bx:
	eH = bQ
	eI = eG
	goto bk
bu:
	bQ = aY + eF*ap
	goto bv
bw:
	eG = 3
	goto bx
bl:
	if eK == 48 {
		d = l
		goto b
	}
	hv = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+3)))
	eM = -48
	a0 = hv + eM
	aq = 10
	eN = bR*aq + eL + eM
	hw = base.B2i32(uint32(a0) < uint32(aq))
	if uint32(a0) < uint32(aq) {
		goto by
	}
	bS = eN
bz:
	if 255 < uint32(bS) {
		d = l
		goto b
	}
	if uint32(a0) < uint32(aq) {
		goto bA
	}
	eO = 2
bB:
	eP = eO
	eQ = bS
	goto bm
by:
	bS = a0 + eN*aq
	goto bz
bA:
	eO = 3
	goto bB
bn:
	if eS == 48 {
		d = l
		goto b
	}
	hy = int32(*(*int8)(unsafe.Add(a, uint32(a1)+3)))
	eU = -48
	a2 = hy + eU
	ar = 10
	eV = bT*ar + eT + eU
	hz = base.B2i32(uint32(a2) < uint32(ar))
	if uint32(a2) < uint32(ar) {
		goto bC
	}
	bU = eV
bD:
	if 255 < uint32(bU) {
		d = l
		goto b
	}
	if uint32(a2) < uint32(ar) {
		goto bE
	}
	eW = 2
bF:
	eX = eW
	eY = bU
	goto bo
bC:
	bU = a2 + eV*ar
	goto bD
bE:
	eW = 3
	goto bF
bq:
	bW = a4 + e3*as
	goto br
bs:
	e4 = 3
	goto bt
D:
	p = 0
	y = e8
	bX = e7
	C = -1
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX&255 != 58 {
		goto bH
	}
	if C < 0 {
		goto bI
	}
bH:
	e9 = base.I32_extend8_s(bX)
	fa = e9 + -48
	if uint32(fa) < 10 {
		bY = fa
		goto bJ
	}
	fb = e9 | 32
	if 5 < uint32(fb+-97) {
		goto E
	}
	bY = fb + -87
bJ:
	fc = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	fd = fc + -48
	if uint32(fd) < 10 {
		fh = fd
		goto F
	}
	fe = fc | 32
	if uint32(fe+-97) <= 5 {
		goto bK
	}
	a5 = bY
	a6 = 1
r:
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<1))) = uint16(a5)
	b0 = y + a6
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if b1 != 0 {
		goto bL
	}
	ft = 1
	if -1 < C {
		G = p
		H = y
		a7 = ft
		Q = C
		goto l
	}
	if p == 7 {
		G = p
		H = y
		a7 = ft
		Q = C
		goto l
	}
	I = 0
	goto h
bi:
	e8 = e + 1
	goto D
bM:
	n = 0
	fO = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	b4 = fO + -48
	if 9 < uint32(b4) {
		d = n
		goto b
	}
	fP = int32(*(*int8)(unsafe.Add(a, uint32(H)+1)))
	if uint32(fP+-48) <= 9 {
		goto bN
	}
	fT = b4
	fU = 1
bO:
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(fT)
	a9 = H + fU
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if hR != 46 {
		d = n
		goto b
	}
	fV = a9 + 1
	fW = int32(*(*int8)(unsafe.Add(a, uint32(fV))))
	b6 = fW + -48
	if 9 < uint32(b6) {
		d = n
		goto b
	}
	fX = int32(*(*int8)(unsafe.Add(a, uint32(a9)+2)))
	if uint32(fX+-48) <= 9 {
		goto bP
	}
	f1 = 1
	f2 = b6
bQ:
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(f2)
	bb = fV + f1
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if hU != 46 {
		d = n
		goto b
	}
	f3 = bb + 1
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(f3))))
	b8 = f4 + -48
	if 9 < uint32(b8) {
		d = n
		goto b
	}
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(bb)+2)))
	if uint32(f5+-48) <= 9 {
		goto bR
	}
	f9 = 1
	ga = b8
bS:
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(ga)
	bd = f3 + f9
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if hX != 46 {
		d = n
		goto b
	}
	gb = bd + 1
	gc = int32(*(*int8)(unsafe.Add(a, uint32(gb))))
	ca = gc + -48
	if 9 < uint32(ca) {
		d = n
		goto b
	}
	gd = int32(*(*int8)(unsafe.Add(a, uint32(bd)+2)))
	if 9 < uint32(gd+-48) {
		gh = ca
		gi = 1
		goto bT
	}
	if gc == 48 {
		d = n
		goto b
	}
	hY = int32(*(*int8)(unsafe.Add(a, uint32(bd)+3)))
	ge = -48
	be = hY + ge
	aw = 10
	gf = ca*aw + gd + ge
	hZ = base.B2i32(uint32(be) < uint32(aw))
	if uint32(be) < uint32(aw) {
		goto bU
	}
	cb = gf
bV:
	if 255 < uint32(cb) {
		d = n
		goto b
	}
	if uint32(be) < uint32(aw) {
		goto bW
	}
	gg = 2
bX:
	gh = cb
	gi = gg
bT:
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(gh)
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(gb+gi))))
	d = base.B2i32(h0 == 0)
	goto b
G:
	p = p + 1
	y = fM
	bX = fL
	C = fN
	goto bG
bY:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+1)))
	fL = hO
	fM = b0 + 1
	fN = C
	goto G
l:
	if Q < 0 {
		goto s
	}
	fx = 1
	b3 = r + Q<<(uint(fx)%32)
	fy = (G-Q)<<(uint(fx)%32) + 2
	if fy == 0 {
		goto bZ
	}
	base.MemoryCopy(m, b3-G<<1+14, b3, fy)
bZ:
	if 6 < G {
		goto s
	}
	fz = 7 - G
	fA = 1
	if fA < fz {
		goto b0
	}
	fB = fA
b1:
	fC = fB << 1
	if fC == 0 {
		goto s
	}
	base.MemoryFill(m, b3, int32(0), fC)
s:
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	i = 8
	hG = fD<<(uint(i)%32) | int32(uint32(fD)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(hG)
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	hH = fE<<(uint(i)%32) | int32(uint32(fE)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(hH)
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	hI = fF<<(uint(i)%32) | int32(uint32(fF)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(hI)
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	hJ = fG<<(uint(i)%32) | int32(uint32(fG)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(hJ)
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	hK = fH<<(uint(i)%32) | int32(uint32(fH)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(hK)
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	hL = fI<<(uint(i)%32) | int32(uint32(fI)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(hL)
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	hM = fJ<<(uint(i)%32) | int32(uint32(fJ)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(hM)
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(r)+14)))
	hN = fK<<(uint(i)%32) | int32(uint32(fK)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(hN)
	if a7 == 0 {
		goto bM
	}
	I = 1
	goto h
F:
	fi = fh + bY<<4
	fj = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	fk = fj + -48
	if uint32(fk) < 10 {
		fm = fk
		goto b2
	}
	fl = fj | 32
	if 5 < uint32(fl+-97) {
		goto b3
	}
	fm = fl + -87
b2:
	fn = fm + fi<<4
	fo = int32(*(*int8)(unsafe.Add(a, uint32(y)+3)))
	fp = fo + -48
	if uint32(fp) < 10 {
		fr = fp
		goto b4
	}
	fq = fo | 32
	if 5 < uint32(fq+-97) {
		goto b5
	}
	fr = fq + -87
b4:
	fs = 4
	a5 = fr + fn<<(uint(fs)%32)
	a6 = fs
	goto r
bK:
	fh = fe + -87
	goto F
E:
	I = 0
	goto h
bI:
	bZ = 1
	hF = 0
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<(uint(bZ)%32)))) = uint16(hF)
	ff = y + bZ
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if fg == 0 {
		G = p
		H = ff
		a7 = bZ
		Q = p
		goto l
	}
	if p != 7 {
		fL = fg
		fM = ff
		fN = p
		goto G
	}
	goto E
b5:
	a5 = fn
	a6 = 3
	goto r
b3:
	a5 = fi
	a6 = 2
	goto r
bL:
	b2 = 0
	if p == 7 {
		d = b2
		goto b
	}
	if b1 == 58 {
		goto bY
	}
	if b1 != 46 {
		d = b2
		goto b
	}
	if 5 < uint32(p) {
		goto b6
	}
	if C < 0 {
		d = b2
		goto b
	}
b6:
	fu = 0
	fv = 1
	fw = p + fv
	*(*uint16)(unsafe.Add(a, uint32(r|fw&7<<(uint(fv)%32)))) = uint16(fu)
	G = fw
	H = y
	a7 = fu
	Q = C
	goto l
b0:
	fB = fz
	goto b1
bN:
	if fO == 48 {
		d = n
		goto b
	}
	hP = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	fQ = -48
	a8 = hP + fQ
	at = 10
	fR = b4*at + fP + fQ
	hQ = base.B2i32(uint32(a8) < uint32(at))
	if uint32(a8) < uint32(at) {
		goto b7
	}
	b5 = fR
b8:
	if 255 < uint32(b5) {
		d = n
		goto b
	}
	if uint32(a8) < uint32(at) {
		goto b9
	}
	fS = 2
ca:
	fT = b5
	fU = fS
	goto bO
b7:
	b5 = a8 + fR*at
	goto b8
b9:
	fS = 3
	goto ca
bP:
	if fW == 48 {
		d = n
		goto b
	}
	hS = int32(*(*int8)(unsafe.Add(a, uint32(a9)+3)))
	fY = -48
	ba = hS + fY
	au = 10
	fZ = b6*au + fX + fY
	hT = base.B2i32(uint32(ba) < uint32(au))
	if uint32(ba) < uint32(au) {
		goto cb
	}
	b7 = fZ
cc:
	if 255 < uint32(b7) {
		d = n
		goto b
	}
	if uint32(ba) < uint32(au) {
		goto cd
	}
	f0 = 2
ce:
	f1 = f0
	f2 = b7
	goto bQ
cb:
	b7 = ba + fZ*au
	goto cc
cd:
	f0 = 3
	goto ce
bR:
	if f4 == 48 {
		d = n
		goto b
	}
	hV = int32(*(*int8)(unsafe.Add(a, uint32(bb)+3)))
	f6 = -48
	bc = hV + f6
	av = 10
	f7 = b8*av + f5 + f6
	hW = base.B2i32(uint32(bc) < uint32(av))
	if uint32(bc) < uint32(av) {
		goto cf
	}
	b9 = f7
cg:
	if 255 < uint32(b9) {
		d = n
		goto b
	}
	if uint32(bc) < uint32(av) {
		goto ch
	}
	f8 = 2
ci:
	f9 = f8
	ga = b9
	goto bS
cf:
	b9 = bc + f7*av
	goto cg
ch:
	f8 = 3
	goto ci
bU:
	cb = be + gf*aw
	goto bV
bW:
	gg = 3
	goto bX
bh:
	gp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(gp)))
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if h9 != 1 {
		gt = -1
		goto cj
	}
	id = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ie
	gq = 65535
	gr = aG & gq
	gs = 8
	ia = (gr<<(uint(gs)%32) | int32(uint32(gr)>>(uint(gs)%32))) & gq
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(ia)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	gt = 0
cj:
	m.StepsLeft = b - 1
	Fn1789(m, gp)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto e
	}
	J = gt
	goto g
}
func Fn2011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var A, h, c, i, B, C, j, D, E, F, k, G, H, I, l, J int32
	var q, K, L, r, N, O, b, f, g, P, e, n, s, o, t, Q int32
	var R, S, T, p, U, u, V, v, w, x, W, y, X, Y, Z, z int32
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = A
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(h) < uint32(l2) {
		goto f
	}
	m.StepsLeft = d
	return 0
g:
	m.StepsLeft = d
	return 15
f:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if 127 < uint32(c) {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == B {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(C+i))) = uint8(c)
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = Z + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	h = z
	goto e
a:
	goto g
h:
	if c == 8254 {
		goto i
	}
	if c != 165 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == D {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = 92
	*(*uint8)(unsafe.Add(a, uint32(E+j))) = uint8(F)
	goto b
j:
	if 62 < uint32(c+-65377) {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(J) < uint32(l+2) {
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + q
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = 142
	*(*uint8)(unsafe.Add(a, uint32(K+l))) = uint8(L)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + q
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = c + 64
	*(*uint8)(unsafe.Add(a, uint32(r+N))) = uint8(O)
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == G {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = 126
	*(*uint8)(unsafe.Add(a, uint32(H+k))) = uint8(I)
	goto b
k:
	if c == 8722 {
		goto l
	}
	b = c
m:
	if 65510 < uint32(b) {
		e = 65535
		goto c
	}
	if 13261 < uint32(b) {
		goto n
	}
	if 939 <= uint32(b+-167) {
		goto o
	}
	f = -334
	g = 11100128
d:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(g+b<<1+f))))
	e = P
c:
	n = e & 65535
	if n != 65535 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s != 0 {
		goto q
	}
	m.StepsLeft = d
	return 1
p:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(U) < uint32(p+2) {
		goto a
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + u
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 94
	w = base.I32_div_u_s(n&65535, v)
	x = -95
	W = w + x
	*(*uint8)(unsafe.Add(a, uint32(V+p))) = uint8(W)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + u
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = n - w*v + x
	*(*uint8)(unsafe.Add(a, uint32(y+X))) = uint8(Y)
	goto b
l:
	b = 65293
	goto m
n:
	if uint32(b) < 19968 {
		e = 65535
		goto c
	}
	if 40865 <= uint32(b) {
		goto r
	}
	f = -39936
	g = 11112128
	goto d
o:
	if uint32(b) <= 8207 {
		e = 65535
		goto c
	}
	f = -16416
	g = 11102016
	goto d
r:
	if uint32(b) < 63785 {
		e = 65535
		goto c
	}
	if b == 65510 {
		e = 65535
		goto c
	}
	f = -127570
	g = 11153936
	goto d
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Q) < uint32(o+t) {
		goto a
	}
	if o == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, R+t, s, o)
s:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S + T
	goto b
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, c, e, A, B, f, C, D, E, g, F, G, H, h, I int32
	var J, K, l, n, o, i, p, j, q, L, N, O, P, k, Q, R int32
	var r, s, t, u, S, v, T, w, x, U, V, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = z
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(l2) {
		goto e
	}
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 15
e:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if 128 < uint32(c) {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(B+e))) = uint8(c)
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = V + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	d = y
	goto d
a:
	goto f
g:
	if 62 < uint32(c+-65377) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == C {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = c + 64
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(E)
	goto b
h:
	if c == 8722 {
		goto i
	}
	if c == 8254 {
		goto j
	}
	if c != 165 {
		l = c
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == F {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 92
	*(*uint8)(unsafe.Add(a, uint32(G+g))) = uint8(H)
	goto b
c:
	m.StepsLeft = b - 1
	n = Fn2012(m, l)
	a = m.M
	b = m.StepsLeft
	if 8835 < uint32(n) {
		goto k
	}
	o = n
l:
	i = o & 65535
	if i != 65535 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto n
	}
	m.StepsLeft = b
	return 1
i:
	l = 65293
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = 126
	*(*uint8)(unsafe.Add(a, uint32(J+h))) = uint8(K)
	goto b
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Q) < uint32(k+2) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = i & 65535
	if uint32(r) < 5828 {
		goto o
	}
	s = 193
p:
	t = 188
	u = base.I32_div_u_s(r, t)
	S = s + u
	*(*uint8)(unsafe.Add(a, uint32(R+k))) = uint8(S)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = i - u*t
	if uint32(w&65535) < 63 {
		goto q
	}
	x = 65
r:
	U = x + w
	*(*uint8)(unsafe.Add(a, uint32(v+T))) = uint8(U)
	goto b
k:
	o = -1
	goto l
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(L) < uint32(j+q) {
		goto a
	}
	if j == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+q, p, j)
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P
	goto b
o:
	s = 129
	goto p
q:
	x = 64
	goto r
}
func Fn2154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, n, b, w, x, y, z, h, c, o, p, i, A, q, B int32
	var j, k, d, r, s, t, u, l, v, C, e int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	b = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if g == 0 {
		goto f
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if x == 1 {
		goto g
	}
	h = g
	c = b
h:
	o = c + 95
	p = h & 255
	if p != 142 {
		goto c
	}
	if 62 < uint32(o&255) {
		goto c
	}
	return c&255 + 65216
a:
	return e
b:
	r = j&255 + -161
	if 93 < uint32(r) {
		goto d
	}
	if uint32((d+1)&255) < 162 {
		goto d
	}
	s = r*94 + d&255
	t = s + -161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if k != 0 {
		goto i
	}
	u = 10732496
j:
	l = *(*int32)(unsafe.Add(a, uint32(u+t<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 2097151 {
		e = l
		goto a
	}
k:
	return 2097151
f:
	if 0 <= b {
		e = b
		goto a
	}
	if 161 < uint32((b+1)&255) {
		goto l
	}
	if uint32((b+112)&255) < 254 {
		e = 2097151
		goto a
	}
l:
	if uint32(n) < uint32(l2) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	return 3145727
g:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(y)
	j = g
	k = 1
	d = b
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	h = b
	c = z
	goto h
c:
	if p != 143 {
		goto e
	}
	if 93 < uint32(o&255) {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(i) < uint32(l2) {
		goto n
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c)
	return 3145727
e:
	j = h
	k = 0
	d = c
	goto b
n:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = c
	k = q
	d = B
	goto b
d:
	v = 2097151
	if base.I32_extend8_s(d) < 0 {
		e = v
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + -1
	e = v
	goto a
i:
	if 7371 < uint32(s) {
		goto k
	}
	u = 10703648
	goto j
}
func Fn2355(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, J, t, K, j, p, L, N, u, O, P, k, v, d, Q int32
	var R, l, S, w, x, q, r, y, z, T, U, A, n, B, o, C int32
	var V, s, D, W, X, E, F, G, Y, Z, e, f, g, h, i, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, H, ao, ap int32
	var aq int32
	_ = ag
	I = m.G0
	c = I - 32
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J == 3 {
		goto h
	}
	t = 3
	m.StepsLeft = b - 1
	Fn3420(m, t, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	e = 1
	f = j
	g = j
	h = j
	i = j
b:
	m.StepsLeft = b - 1
	Fn3421(m, e, f, g, h, i)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	ab = *(*int32)(unsafe.Add(a, _consts[29]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn3559(m, ab, ac, 8398061, 7, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	if af != 0 {
		goto d
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[31]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	m.StepsLeft = b - 1
	Fn3555(m, ah, ai, ak, k)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[30]))
	if am != 0 {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if an != 0 {
		goto i
	}
	H = 2
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3556(m, ao, ap, 8482488, 7, c+8)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
h:
	p = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
l:
	k = l0 + 64
	v = 0
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q != 8 {
		s = d
		goto m
	}
	if d == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if l == d {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if S&1 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if w != 0 {
		goto o
	}
	C = 0
p:
	if C != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	s = V
m:
	D = 2
	if s != 0 {
		goto q
	}
	e = 9
	f = D
	g = v
	h = 18
	i = k
	goto b
a:
	m.StepsLeft = b
	return
k:
	u = 1
	m.StepsLeft = b - 1
	O = Fn3453(m, p, c+28, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto l
	}
	e = 9
	f = u
	g = 0
	h = 4
	i = p
	goto b
e:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch X + -2 {
	case 0:
		goto r
	case 1:
		E = 1
		goto g
	default:
	}
	F = 3
	G = l0 + 80
	m.StepsLeft = b - 1
	Y = Fn3443(m, G, c+27, F)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	e = 9
	f = F
	g = v
	h = 2
	i = G
	goto b
c:
	C = o
	goto p
n:
	A = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(n == d)
	if n == d {
		o = B
		goto c
	}
	if n != 0 {
		A = n
		goto s
	}
	o = B
	goto c
o:
	x = w + 1
	q = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = x + -1
	y = 0
	z = base.B2i32(r != y)
	if r == y {
		o = z
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+284))
	U = *(*int32)(unsafe.Add(a, uint32(T+q)))
	if U != d {
		x = r
		q = q + 4
		goto t
	}
	o = z
	goto c
q:
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = 3
	f = D
	g = W + 16
	h = 0
	i = k
	goto b
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(E)
	goto f
r:
	E = 0
	goto g
i:
	H = 3
	goto j
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, al, B, C, p, q, D, E, am, an, F, i, G, j int32
	var H, k, f, ao, I, J, r, s, K, L, ap, aq, N, l, O, n int32
	var P, Q, R, ar, t, u, S, T, U, V, W, X, o, as, at, au int32
	var c, av, aw, ax, ay, az, d, aA, Y, aB, Z, aC, aD, aa, v, aE int32
	var ab, w, x, y, ac, ad, ae, af, ag, z, A, ah, aF, ai, aG, aj int32
	var aH, ak, aI int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	e = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	if h == e {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if al&1 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(h)+268))
	if B != 0 {
		goto l
	}
	H = 0
m:
	if H != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	f = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if k == f {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if ao&1 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(b, uint32(k)+268))
	if I != 0 {
		goto o
	}
	P = 0
p:
	if P == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		m.StepsLeft = a
		return
	}
e:
	Q = g + -8
	if l3 != 0 {
		goto q
	}
	o = 1
h:
	as = *(*int32)(unsafe.Add(b, uint32(g+-4)))
	at = *(*int32)(unsafe.Add(b, uint32(Q)))
	au = *(*int32)(unsafe.Add(b, uint32(at)+12))
	m.StepsLeft = a - 1
	c = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, 2, o)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn2386(m, Q)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	H = j
	goto m
k:
	F = h
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(F)+8))
	G = base.B2i32(i == e)
	if i == e {
		j = G
		goto b
	}
	if i != 0 {
		F = i
		goto s
	}
	j = G
	goto b
l:
	C = B + 1
	p = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = C + -1
	D = 0
	E = base.B2i32(q != D)
	if q == D {
		j = E
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(h)+284))
	an = *(*int32)(unsafe.Add(b, uint32(am+p)))
	if an != e {
		C = q
		p = p + 4
		goto t
	}
	j = E
	goto b
c:
	P = n
	goto p
n:
	N = k
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(N)+8))
	O = base.B2i32(l == f)
	if l == f {
		n = O
		goto c
	}
	if l != 0 {
		N = l
		goto u
	}
	n = O
	goto c
o:
	J = I + 1
	r = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = J + -1
	K = 0
	L = base.B2i32(s != K)
	if s == K {
		n = L
		goto c
	}
	ap = *(*int32)(unsafe.Add(b, uint32(k)+284))
	aq = *(*int32)(unsafe.Add(b, uint32(ap+r)))
	if aq != f {
		J = s
		r = r + 4
		goto v
	}
	n = L
	goto c
q:
	R = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	ar = *(*int32)(unsafe.Add(b, uint32(R)+12))
	if ar != 15 {
		o = 0
		goto h
	}
	t = R + 16
	u = 8404367
	S = 15
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if T != U {
		goto x
	}
	V = 1
	W = S + -1
	if W != 0 {
		t = t + V
		u = u + V
		S = W
		goto w
	}
	X = 0
y:
	o = base.B2i32(X == 0)
	goto h
x:
	X = T - U
	goto y
r:
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	ay = *(*int32)(unsafe.Add(b, uint32(l2)))
	az = *(*int32)(unsafe.Add(b, uint32(ay)+12))
	m.StepsLeft = a - 1
	d = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 2, o)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if d != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if Y&64 != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)))
	Z = aB + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	if Y&128 == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
f:
	m.StepsLeft = a - 1
	Fn2386(m, l2)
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
z:
	if c == d {
		goto B
	}
	aa = 2
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if v != aE {
		A = aa
		goto i
	}
	ab = 16
	w = 0
	if v == w {
		z = w
		goto j
	}
	x = c + ab
	y = d + ab
	ac = v
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if ad != ae {
		goto D
	}
	af = 1
	ag = ac + -1
	if ag != 0 {
		x = x + af
		y = y + af
		ac = ag
		goto C
	}
	z = w
j:
	if z != 0 {
		A = aa
		goto i
	}
B:
	A = 3
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = A
	ah = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if ah&64 != 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)))
	ai = aF + -1
	*(*int32)(unsafe.Add(b, uint32(c))) = ai
	if ai != 0 {
		goto g
	}
	if ah&128 == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
g:
	aj = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if aj&64 != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(b, uint32(d)))
	ak = aH + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = ak
	if ak != 0 {
		goto d
	}
	if aj&128 == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn7239(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
A:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto f
D:
	z = ad - ae
	goto j
E:
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto g
d:
	m.StepsLeft = a
	return
F:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2450(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, ak, B, al, r, s, am, C, an, ao, ap, d, aq, e, ar int32
	var j, as, k, at, l, au, t, f, D, E, F, G, u, H, I, J int32
	var v, K, L, av, h, N, w, aw, ax, O, ay, az, P, Q, R, S int32
	var T, U, V, aA, i, W, n, aB, X, x, g, y, z, o, A, aC int32
	var aD, Y, Z, aa, ab, p, q, aE, aF, aG, aH, aI, aJ, ac, aK, aL int32
	var ad, aM, aN, ae, af, ag, ah, ai, aO, aP, aQ, aR int32
	_ = aN
	aj = m.G0
	c = aj - 16
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ak == 2 {
		goto j
	}
	B = 2
	m.StepsLeft = b - 1
	Fn3420(m, B, B)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = 0
	S = r
	T = r
	U = 1
	V = r
k:
	m.StepsLeft = b - 1
	Fn3421(m, U, S, 0, T, V)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	i = d + 16
	W = 0
	m.StepsLeft = b - 1
	n = Fn2961(m, i, W, W)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if n != 11157616 {
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if X == 0 {
		ab = i
		goto m
	}
	x = 8556297
	g = i
	y = 6
	z = X
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = z & 255
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A == 0 {
		p = g
		q = o
		goto e
	}
	if y == 0 {
		p = g
		q = o
		goto e
	}
	if z&255 == A {
		goto o
	}
	m.StepsLeft = b - 1
	aC = Fn7086(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn7086(m, A)
	a = m.M
	b = m.StepsLeft
	if aC != aD {
		p = g
		q = o
		goto e
	}
o:
	Y = 1
	Z = g + Y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aa != 0 {
		x = x + Y
		g = Z
		y = y + -1
		z = aa
		goto n
	}
	ab = Z
m:
	p = ab
	q = 0
e:
	m.StepsLeft = b - 1
	aE = Fn7086(m, q)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	m.StepsLeft = b - 1
	aG = Fn7086(m, aF)
	a = m.M
	b = m.StepsLeft
	if aE-aG == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aH = Fn2813(m, i)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	s = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am != 6 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	d = C
r:
	if d == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar != 0 {
		goto s
	}
	N = e - e
t:
	if aq == N {
		goto h
	}
u:
	P = 1
	Q = 16
	R = s
v:
	S = P
	T = Q
	U = 9
	V = R
	goto k
a:
	m.StepsLeft = b
	return
h:
	w = l0 + 64
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aw != 4 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	goto f
q:
	m.StepsLeft = b - 1
	an = Fn3453(m, s, c+12, 1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ap
	goto r
d:
	N = h - e
	goto t
c:
	D = f + -5
	E = f + -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 4
	G = D + F
	u = E + F
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = u
		goto x
	}
	J = G
	v = u
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av != 0 {
		J = L
		v = v + K
		goto y
	}
	h = L
	goto d
s:
	j = d + 17
	if j&3 == 0 {
		f = j
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as == 0 {
		h = j
		goto d
	}
	k = d + 18
	if k&3 == 0 {
		f = k
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if at == 0 {
		h = k
		goto d
	}
	l = d + 19
	if l&3 == 0 {
		f = l
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 0 {
		h = l
		goto d
	}
	t = d + 20
	if t&3 != 0 {
		h = t
		goto d
	}
	f = t
	goto c
w:
	O = 2
	m.StepsLeft = b - 1
	ay = Fn3446(m, w, c+8, O)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto f
	}
	P = O
	Q = 0
	R = w
	goto v
p:
	*(*int32)(unsafe.Add(a, _consts[16])) = 52
	aN = 0
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	af = *(*int32)(unsafe.Add(a, _consts[21]))
	if af != 0 {
		ah = af
		goto z
	}
	ag = 28034768
	*(*int32)(unsafe.Add(a, _consts[21])) = ag
	ah = ag
z:
	if 76 < uint32(ae) {
		goto A
	}
	ai = ae
B:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[22]))))
	aP = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aQ = Fn7088(m, aO+10414028, aP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	ad = 0
	m.StepsLeft = b - 1
	Fn6840(m, ad, 2, 8462662, ad)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	if ac == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aK = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, i, 6, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
l:
	if n == 0 {
		goto i
	}
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	ai = 0
	goto B
}
func Fn2528(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fG, e, bM, fH, bN, fI, aU, aV, fJ, bO, fK, fL, fM, u, fN, F int32
	var fO, ag, fP, ah, fQ, ai, fR, aW, G, bP, bQ, bR, bS, aX, bT, bU int32
	var bV, aY, bW, bX, fS, N, bY, bZ, b0, b1, b2, fT, b3, j, f, fU int32
	var r, k, b4, aZ, b5, fV, b6, aj, O, b7, fW, a0, b8, b9, ca, ak int32
	var fX, cb, cc, a1, cd, fY, ce, al, P, cf, fZ, a2, cg, ch, ci, am int32
	var f0, cj, ck, a3, cl, f1, cm, an, Q, cn, f2, a4, co, cp, cq, ao int32
	var f3, cr, cs, a5, ct, f4, cu, ap, R, cv, f5, a6, cw, cx, cy, f6 int32
	var cz, f7, cA, p, v, a7, x, cB, cC, cD, a8, cE, cF, cG, a9, f8 int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aq, ar int32
	var ba, bb, cV, bc, cW, cX, cY, z, A, as, H, cZ, bd, c0, c1, c2 int32
	var c3, c4, c5, g, f9, c6, ga, c7, gb, c8, gc, c9, gd, da, ge, db int32
	var gf, dc, gg, gh, dd, de, df, l, dg, be, dh, gi, di, at, S, dj int32
	var gj, bf, dk, dl, dm, au, gk, dn, do, bg, dp, gl, dq, av, T, dr int32
	var gm, bh, ds, dt, du, aw, gn, dv, dw, bi, dx, gp, dy, ax, U, dz int32
	var gq, bj, dA, dB, dC, ay, gr, dD, dE, bk, dF, gs, dG, az, V, dH int32
	var gt, bl, dI, dJ, dK, gu, c, B, gv, h, gw, s, n, dL, bm, dM int32
	var gx, dN, aA, W, dO, gy, bn, dP, dQ, dR, aB, gz, dS, dT, bo, dU int32
	var gA, dV, aC, X, dW, gB, bp, dX, dY, dZ, aD, gC, d0, d1, bq, d2 int32
	var gD, d3, aE, Y, d4, gE, br, d5, d6, d7, aF, gF, d8, d9, bs, ea int32
	var gG, eb, aG, Z, ec, gH, bt, ed, ee, ef, gI, eg, gJ, eh, q, w int32
	var bu, y, ei, ej, ek, bv, el, em, en, bw, gK, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, aH, aI, bx, by, eC, bz, eD int32
	var eE, eF, C, D, aJ, I, eG, bA, eH, eI, eJ, eK, eL, eM, i, gL int32
	var eN, gM, eO, gN, eP, gO, eQ, gP, eR, gQ, eS, gR, eT, gS, gT, eU int32
	var eV, eW, o, eX, bB, eY, gU, eZ, aK, aa, e0, gV, bC, e1, e2, e3 int32
	var aL, gW, e4, e5, bD, e6, gX, e7, aM, ab, e8, gY, bE, e9, fa, fb int32
	var aN, gZ, fc, fd, bF, fe, g0, ff, aO, ac, fg, g1, bG, fh, fi, fj int32
	var aP, g2, fk, fl, bH, fm, g3, fn, aQ, ad, fo, g4, bI, fp, fq, fr int32
	var g5, d, E, g6, fs, t, g7, aR, g8, aS, g9, ft, aT, ha, bJ, J int32
	var fu, fv, fw, fx, bK, fy, fz, fA, bL, fB, fC, hb, ae, K, af, hc int32
	var fD, fE, hd, fF, he int32
	var L int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fW, fZ, f2, f5, gj, gm, gq, gt, gy, gB, gE, gH, gV, gY, g1, g4
	fG = m.G0
	e = fG - 1088
	m.G0 = e
	bM = 1
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if fH == bM {
		goto z
	}
	bN = 1
	m.StepsLeft = b - 1
	Fn3420(m, bN, bN)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto e
	}
	aU = 0
	bZ = aU
	b0 = aU
	b1 = bM
	b2 = aU
A:
	m.StepsLeft = b - 1
	Fn3421(m, b1, bZ, 0, b0, b2)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto e
	}
p:
	m.G0 = e + 1088
	m.StepsLeft = b
	return
q:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(e)+1072)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+1080)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+1040)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+1048)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+1056)) = L
	*(*int64)(unsafe.Add(a, uint32(e)+1064)) = L
	b3 = 16
	j = u + b3
	f = e + 1040 | 8
	fU = m.G0
	r = fU - b3
	switch int32(1) {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	B = -1
c:
	if B == 0 {
		goto D
	}
	gv = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+1040)) = uint16(gv)
	fs = -4
E:
	if fs != 0 {
		goto F
	}
	t = e
G:
	if t&3 == 0 {
		J = t
		goto f
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if g7 != 0 {
		goto H
	}
	K = t - t
I:
	m.StepsLeft = b - 1
	af = Fn5415(m, K&-8+24)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = K
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = fD
	*(*int64)(unsafe.Add(a, uint32(af))) = 94489280513
	fE = af + 16
	if K == fD {
		goto J
	}
	base.MemoryCopy(m, fE, t, K)
J:
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(fE+K))) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	goto p
z:
	aV = l0 + 48
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if fJ != 6 {
		goto K
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	u = bO
L:
	if u == 0 {
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = u + 16
	if F&3 == 0 {
		G = F
		goto g
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if fO != 0 {
		goto M
	}
	bY = F - F
N:
	if fN == bY {
		goto q
	}
O:
	bZ = 1
	b0 = 16
	b1 = 9
	b2 = aV
	goto A
e:
	m.StepsLeft = b
	return
K:
	m.StepsLeft = b - 1
	fK = Fn3453(m, aV, e, 1)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto e
	}
	if fK == 0 {
		goto O
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	u = fM
	goto L
h:
	bY = N - F
	goto N
g:
	bP = G + -5
	bQ = G + -4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 4
	bS = bP + bR
	aX = bQ + bR
	bT = *(*int32)(unsafe.Add(a, uint32(aX)))
	bU = -2139062144
	if (16843008-bT|bT)&bU == bU {
		bP = bS
		bQ = aX
		goto P
	}
	bV = bS
	aY = aX
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 1
	bX = bV + bW
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fS != 0 {
		bV = bX
		aY = aY + bW
		goto Q
	}
	N = bX
	goto h
M:
	ag = u + 17
	if ag&3 == 0 {
		G = ag
		goto g
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if fP == 0 {
		N = ag
		goto h
	}
	ah = u + 18
	if ah&3 == 0 {
		G = ah
		goto g
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if fQ == 0 {
		N = ah
		goto h
	}
	ai = u + 19
	if ai&3 == 0 {
		G = ai
		goto g
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if fR == 0 {
		N = ai
		goto h
	}
	aW = u + 20
	if aW&3 != 0 {
		N = aW
		goto h
	}
	G = aW
	goto g
R:
	fF = 0
	m.StepsLeft = b - 1
	Fn6840(m, fF, 2, 8415251, fF)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto p
D:
	h = e + 1072 | 4
	gw = m.G0
	s = gw - 16
	switch int32(0) {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	E = -1
d:
	if E == 0 {
		goto R
	}
	g6 = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+1072)) = uint16(g6)
	fs = -4
	goto E
a:
	B = c
	goto c
C:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cz != 58 {
		cA = j
		goto r
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if f7 == 58 {
		goto U
	}
	B = 0
	goto c
B:
	k = 0
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aZ = b4 + -48
	if 9 < uint32(aZ) {
		c = k
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if uint32(b5+-48) <= 9 {
		goto V
	}
	b9 = aZ
	ca = 1
W:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b9)
	ak = j + ca
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if fX != 46 {
		c = k
		goto a
	}
	cb = ak + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	a1 = cc + -48
	if 9 < uint32(a1) {
		c = k
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(ak)+2)))
	if uint32(cd+-48) <= 9 {
		goto X
	}
	ch = 1
	ci = a1
Y:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ci)
	am = cb + ch
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if f0 != 46 {
		c = k
		goto a
	}
	cj = am + 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	a3 = ck + -48
	if 9 < uint32(a3) {
		c = k
		goto a
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(am)+2)))
	if uint32(cl+-48) <= 9 {
		goto Z
	}
	cp = 1
	cq = a3
aa:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cq)
	ao = cj + cp
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if f3 != 46 {
		c = k
		goto a
	}
	cr = ao + 1
	cs = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	a5 = cs + -48
	if 9 < uint32(a5) {
		c = k
		goto a
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(ao)+2)))
	if 9 < uint32(ct+-48) {
		cx = a5
		cy = 1
		goto ab
	}
	if cs == 48 {
		c = k
		goto a
	}
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(ao)+3)))
	cu = -48
	ap = f4 + cu
	R = 10
	cv = a5*R + ct + cu
	f5 = base.B2i32(uint32(ap) < uint32(R))
	if uint32(ap) < uint32(R) {
		goto ac
	}
	a6 = cv
ad:
	if 255 < uint32(a6) {
		c = k
		goto a
	}
	if uint32(ap) < uint32(R) {
		goto ae
	}
	cw = 2
af:
	cx = a6
	cy = cw
ab:
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(cx)
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cr+cy))))
	B = base.B2i32(f6 == 0)
	goto c
V:
	if b4 == 48 {
		c = k
		goto a
	}
	fV = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	b6 = -48
	aj = fV + b6
	O = 10
	b7 = aZ*O + b5 + b6
	fW = base.B2i32(uint32(aj) < uint32(O))
	if uint32(aj) < uint32(O) {
		goto ag
	}
	a0 = b7
ah:
	if 255 < uint32(a0) {
		c = k
		goto a
	}
	if uint32(aj) < uint32(O) {
		goto ai
	}
	b8 = 2
aj:
	b9 = a0
	ca = b8
	goto W
ag:
	a0 = aj + b7*O
	goto ah
ai:
	b8 = 3
	goto aj
X:
	if cc == 48 {
		c = k
		goto a
	}
	fY = int32(*(*int8)(unsafe.Add(a, uint32(ak)+3)))
	ce = -48
	al = fY + ce
	P = 10
	cf = a1*P + cd + ce
	fZ = base.B2i32(uint32(al) < uint32(P))
	if uint32(al) < uint32(P) {
		goto ak
	}
	a2 = cf
al:
	if 255 < uint32(a2) {
		c = k
		goto a
	}
	if uint32(al) < uint32(P) {
		goto am
	}
	cg = 2
an:
	ch = cg
	ci = a2
	goto Y
ak:
	a2 = al + cf*P
	goto al
am:
	cg = 3
	goto an
Z:
	if ck == 48 {
		c = k
		goto a
	}
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(am)+3)))
	cm = -48
	an = f1 + cm
	Q = 10
	cn = a3*Q + cl + cm
	f2 = base.B2i32(uint32(an) < uint32(Q))
	if uint32(an) < uint32(Q) {
		goto ao
	}
	a4 = cn
ap:
	if 255 < uint32(a4) {
		c = k
		goto a
	}
	if uint32(an) < uint32(Q) {
		goto aq
	}
	co = 2
ar:
	cp = co
	cq = a4
	goto aa
ao:
	a4 = an + cn*Q
	goto ap
aq:
	co = 3
	goto ar
ac:
	a6 = ap + cv*R
	goto ad
ae:
	cw = 3
	goto af
r:
	p = 0
	v = cA
	a7 = cz
	x = -1
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7&255 != 58 {
		goto at
	}
	if x < 0 {
		goto au
	}
at:
	cB = base.I32_extend8_s(a7)
	cC = cB + -48
	if uint32(cC) < 10 {
		a8 = cC
		goto av
	}
	cD = cB | 32
	if 5 < uint32(cD+-97) {
		goto s
	}
	a8 = cD + -87
av:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	cF = cE + -48
	if uint32(cF) < 10 {
		cJ = cF
		goto t
	}
	cG = cE | 32
	if uint32(cG+-97) <= 5 {
		goto aw
	}
	aq = a8
	ar = 1
l:
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<1))) = uint16(aq)
	ba = v + ar
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if bb != 0 {
		goto ax
	}
	cV = 1
	if -1 < x {
		z = p
		A = v
		as = cV
		H = x
		goto j
	}
	if p == 7 {
		z = p
		A = v
		as = cV
		H = x
		goto j
	}
	B = 0
	goto c
U:
	cA = u + 17
	goto r
ay:
	l = 0
	dg = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	be = dg + -48
	if 9 < uint32(be) {
		c = l
		goto a
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	if uint32(dh+-48) <= 9 {
		goto az
	}
	dl = be
	dm = 1
aA:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(dl)
	au = A + dm
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if gk != 46 {
		c = l
		goto a
	}
	dn = au + 1
	do = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	bg = do + -48
	if 9 < uint32(bg) {
		c = l
		goto a
	}
	dp = int32(*(*int8)(unsafe.Add(a, uint32(au)+2)))
	if uint32(dp+-48) <= 9 {
		goto aB
	}
	dt = 1
	du = bg
aC:
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(du)
	aw = dn + dt
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if gn != 46 {
		c = l
		goto a
	}
	dv = aw + 1
	dw = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	bi = dw + -48
	if 9 < uint32(bi) {
		c = l
		goto a
	}
	dx = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	if uint32(dx+-48) <= 9 {
		goto aD
	}
	dB = 1
	dC = bi
aE:
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(dC)
	ay = dv + dB
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if gr != 46 {
		c = l
		goto a
	}
	dD = ay + 1
	dE = int32(*(*int8)(unsafe.Add(a, uint32(dD))))
	bk = dE + -48
	if 9 < uint32(bk) {
		c = l
		goto a
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(ay)+2)))
	if 9 < uint32(dF+-48) {
		dJ = bk
		dK = 1
		goto aF
	}
	if dE == 48 {
		c = l
		goto a
	}
	gs = int32(*(*int8)(unsafe.Add(a, uint32(ay)+3)))
	dG = -48
	az = gs + dG
	V = 10
	dH = bk*V + dF + dG
	gt = base.B2i32(uint32(az) < uint32(V))
	if uint32(az) < uint32(V) {
		goto aG
	}
	bl = dH
aH:
	if 255 < uint32(bl) {
		c = l
		goto a
	}
	if uint32(az) < uint32(V) {
		goto aI
	}
	dI = 2
aJ:
	dJ = bl
	dK = dI
aF:
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(dJ)
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dD+dK))))
	c = base.B2i32(gu == 0)
	goto a
u:
	p = p + 1
	v = de
	a7 = dd
	x = df
	goto as
aK:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
	dd = gh
	de = ba + 1
	df = x
	goto u
j:
	if H < 0 {
		goto m
	}
	cZ = 1
	bd = r + H<<(uint(cZ)%32)
	c0 = (z-H)<<(uint(cZ)%32) + 2
	if c0 == 0 {
		goto aL
	}
	base.MemoryCopy(m, bd-z<<1+14, bd, c0)
aL:
	if 6 < z {
		goto m
	}
	c1 = 7 - z
	c2 = 1
	if c2 < c1 {
		goto aM
	}
	c3 = c2
aN:
	c4 = c3 << 1
	if c4 == 0 {
		goto m
	}
	base.MemoryFill(m, bd, int32(0), c4)
m:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	g = 8
	f9 = c5<<(uint(g)%32) | int32(uint32(c5)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(f9)
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	ga = c6<<(uint(g)%32) | int32(uint32(c6)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ga)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	gb = c7<<(uint(g)%32) | int32(uint32(c7)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(gb)
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	gc = c8<<(uint(g)%32) | int32(uint32(c8)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(gc)
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	gd = c9<<(uint(g)%32) | int32(uint32(c9)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(gd)
	da = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	ge = da<<(uint(g)%32) | int32(uint32(da)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(ge)
	db = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	gf = db<<(uint(g)%32) | int32(uint32(db)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(gf)
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(r)+14)))
	gg = dc<<(uint(g)%32) | int32(uint32(dc)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(gg)
	if as == 0 {
		goto ay
	}
	B = 1
	goto c
t:
	cK = cJ + a8<<4
	cL = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	cM = cL + -48
	if uint32(cM) < 10 {
		cO = cM
		goto aO
	}
	cN = cL | 32
	if 5 < uint32(cN+-97) {
		goto aP
	}
	cO = cN + -87
aO:
	cP = cO + cK<<4
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	cR = cQ + -48
	if uint32(cR) < 10 {
		cT = cR
		goto aQ
	}
	cS = cQ | 32
	if 5 < uint32(cS+-97) {
		goto aR
	}
	cT = cS + -87
aQ:
	cU = 4
	aq = cT + cP<<(uint(cU)%32)
	ar = cU
	goto l
aw:
	cJ = cG + -87
	goto t
s:
	B = 0
	goto c
au:
	a9 = 1
	f8 = 0
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<(uint(a9)%32)))) = uint16(f8)
	cH = v + a9
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cI == 0 {
		z = p
		A = cH
		as = a9
		H = p
		goto j
	}
	if p != 7 {
		dd = cI
		de = cH
		df = p
		goto u
	}
	goto s
aR:
	aq = cP
	ar = 3
	goto l
aP:
	aq = cK
	ar = 2
	goto l
ax:
	bc = 0
	if p == 7 {
		c = bc
		goto a
	}
	if bb == 58 {
		goto aK
	}
	if bb != 46 {
		c = bc
		goto a
	}
	if 5 < uint32(p) {
		goto aS
	}
	if x < 0 {
		c = bc
		goto a
	}
aS:
	cW = 0
	cX = 1
	cY = p + cX
	*(*uint16)(unsafe.Add(a, uint32(r|cY&7<<(uint(cX)%32)))) = uint16(cW)
	z = cY
	A = v
	as = cW
	H = x
	goto j
aM:
	c3 = c1
	goto aN
az:
	if dg == 48 {
		c = l
		goto a
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	di = -48
	at = gi + di
	S = 10
	dj = be*S + dh + di
	gj = base.B2i32(uint32(at) < uint32(S))
	if uint32(at) < uint32(S) {
		goto aT
	}
	bf = dj
aU:
	if 255 < uint32(bf) {
		c = l
		goto a
	}
	if uint32(at) < uint32(S) {
		goto aV
	}
	dk = 2
aW:
	dl = bf
	dm = dk
	goto aA
aT:
	bf = at + dj*S
	goto aU
aV:
	dk = 3
	goto aW
aB:
	if do == 48 {
		c = l
		goto a
	}
	gl = int32(*(*int8)(unsafe.Add(a, uint32(au)+3)))
	dq = -48
	av = gl + dq
	T = 10
	dr = bg*T + dp + dq
	gm = base.B2i32(uint32(av) < uint32(T))
	if uint32(av) < uint32(T) {
		goto aX
	}
	bh = dr
aY:
	if 255 < uint32(bh) {
		c = l
		goto a
	}
	if uint32(av) < uint32(T) {
		goto aZ
	}
	ds = 2
a0:
	dt = ds
	du = bh
	goto aC
aX:
	bh = av + dr*T
	goto aY
aZ:
	ds = 3
	goto a0
aD:
	if dw == 48 {
		c = l
		goto a
	}
	gp = int32(*(*int8)(unsafe.Add(a, uint32(aw)+3)))
	dy = -48
	ax = gp + dy
	U = 10
	dz = bi*U + dx + dy
	gq = base.B2i32(uint32(ax) < uint32(U))
	if uint32(ax) < uint32(U) {
		goto a1
	}
	bj = dz
a2:
	if 255 < uint32(bj) {
		c = l
		goto a
	}
	if uint32(ax) < uint32(U) {
		goto a3
	}
	dA = 2
a4:
	dB = dA
	dC = bj
	goto aE
a1:
	bj = ax + dz*U
	goto a2
a3:
	dA = 3
	goto a4
aG:
	bl = az + dH*V
	goto aH
aI:
	dI = 3
	goto aJ
b:
	E = d
	goto d
T:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if eg != 58 {
		eh = j
		goto v
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gJ == 58 {
		goto a5
	}
	E = 0
	goto d
S:
	n = 0
	dL = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	bm = dL + -48
	if 9 < uint32(bm) {
		d = n
		goto b
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if uint32(dM+-48) <= 9 {
		goto a6
	}
	dQ = bm
	dR = 1
a7:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dQ)
	aB = j + dR
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if gz != 46 {
		d = n
		goto b
	}
	dS = aB + 1
	dT = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	bo = dT + -48
	if 9 < uint32(bo) {
		d = n
		goto b
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aB)+2)))
	if uint32(dU+-48) <= 9 {
		goto a8
	}
	dY = 1
	dZ = bo
a9:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(dZ)
	aD = dS + dY
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gC != 46 {
		d = n
		goto b
	}
	d0 = aD + 1
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(d0))))
	bq = d1 + -48
	if 9 < uint32(bq) {
		d = n
		goto b
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(aD)+2)))
	if uint32(d2+-48) <= 9 {
		goto ba
	}
	d6 = 1
	d7 = bq
bb:
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(d7)
	aF = d0 + d6
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if gF != 46 {
		d = n
		goto b
	}
	d8 = aF + 1
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	bs = d9 + -48
	if 9 < uint32(bs) {
		d = n
		goto b
	}
	ea = int32(*(*int8)(unsafe.Add(a, uint32(aF)+2)))
	if 9 < uint32(ea+-48) {
		ee = bs
		ef = 1
		goto bc
	}
	if d9 == 48 {
		d = n
		goto b
	}
	gG = int32(*(*int8)(unsafe.Add(a, uint32(aF)+3)))
	eb = -48
	aG = gG + eb
	Z = 10
	ec = bs*Z + ea + eb
	gH = base.B2i32(uint32(aG) < uint32(Z))
	if uint32(aG) < uint32(Z) {
		goto bd
	}
	bt = ec
be:
	if 255 < uint32(bt) {
		d = n
		goto b
	}
	if uint32(aG) < uint32(Z) {
		goto bf
	}
	ed = 2
bg:
	ee = bt
	ef = ed
bc:
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(ee)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(d8+ef))))
	E = base.B2i32(gI == 0)
	goto d
a6:
	if dL == 48 {
		d = n
		goto b
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	dN = -48
	aA = gx + dN
	W = 10
	dO = bm*W + dM + dN
	gy = base.B2i32(uint32(aA) < uint32(W))
	if uint32(aA) < uint32(W) {
		goto bh
	}
	bn = dO
bi:
	if 255 < uint32(bn) {
		d = n
		goto b
	}
	if uint32(aA) < uint32(W) {
		goto bj
	}
	dP = 2
bk:
	dQ = bn
	dR = dP
	goto a7
bh:
	bn = aA + dO*W
	goto bi
bj:
	dP = 3
	goto bk
a8:
	if dT == 48 {
		d = n
		goto b
	}
	gA = int32(*(*int8)(unsafe.Add(a, uint32(aB)+3)))
	dV = -48
	aC = gA + dV
	X = 10
	dW = bo*X + dU + dV
	gB = base.B2i32(uint32(aC) < uint32(X))
	if uint32(aC) < uint32(X) {
		goto bl
	}
	bp = dW
bm:
	if 255 < uint32(bp) {
		d = n
		goto b
	}
	if uint32(aC) < uint32(X) {
		goto bn
	}
	dX = 2
bo:
	dY = dX
	dZ = bp
	goto a9
bl:
	bp = aC + dW*X
	goto bm
bn:
	dX = 3
	goto bo
ba:
	if d1 == 48 {
		d = n
		goto b
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(aD)+3)))
	d3 = -48
	aE = gD + d3
	Y = 10
	d4 = bq*Y + d2 + d3
	gE = base.B2i32(uint32(aE) < uint32(Y))
	if uint32(aE) < uint32(Y) {
		goto bp
	}
	br = d4
bq:
	if 255 < uint32(br) {
		d = n
		goto b
	}
	if uint32(aE) < uint32(Y) {
		goto br
	}
	d5 = 2
bs:
	d6 = d5
	d7 = br
	goto bb
bp:
	br = aE + d4*Y
	goto bq
br:
	d5 = 3
	goto bs
bd:
	bt = aG + ec*Z
	goto be
bf:
	ed = 3
	goto bg
v:
	q = 0
	w = eh
	bu = eg
	y = -1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu&255 != 58 {
		goto bu
	}
	if y < 0 {
		goto bv
	}
bu:
	ei = base.I32_extend8_s(bu)
	ej = ei + -48
	if uint32(ej) < 10 {
		bv = ej
		goto bw
	}
	ek = ei | 32
	if 5 < uint32(ek+-97) {
		goto w
	}
	bv = ek + -87
bw:
	el = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	em = el + -48
	if uint32(em) < 10 {
		eq = em
		goto x
	}
	en = el | 32
	if uint32(en+-97) <= 5 {
		goto bx
	}
	aH = bv
	aI = 1
n:
	*(*uint16)(unsafe.Add(a, uint32(s|q&7<<1))) = uint16(aH)
	bx = w + aI
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by != 0 {
		goto by
	}
	eC = 1
	if -1 < y {
		C = q
		D = w
		aJ = eC
		I = y
		goto k
	}
	if q == 7 {
		C = q
		D = w
		aJ = eC
		I = y
		goto k
	}
	E = 0
	goto d
a5:
	eh = u + 17
	goto v
bz:
	o = 0
	eX = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bB = eX + -48
	if 9 < uint32(bB) {
		d = o
		goto b
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if uint32(eY+-48) <= 9 {
		goto bA
	}
	e2 = bB
	e3 = 1
bB:
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(e2)
	aL = D + e3
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gW != 46 {
		d = o
		goto b
	}
	e4 = aL + 1
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(e4))))
	bD = e5 + -48
	if 9 < uint32(bD) {
		d = o
		goto b
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(aL)+2)))
	if uint32(e6+-48) <= 9 {
		goto bC
	}
	fa = 1
	fb = bD
bD:
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(fb)
	aN = e4 + fa
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gZ != 46 {
		d = o
		goto b
	}
	fc = aN + 1
	fd = int32(*(*int8)(unsafe.Add(a, uint32(fc))))
	bF = fd + -48
	if 9 < uint32(bF) {
		d = o
		goto b
	}
	fe = int32(*(*int8)(unsafe.Add(a, uint32(aN)+2)))
	if uint32(fe+-48) <= 9 {
		goto bE
	}
	fi = 1
	fj = bF
bF:
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(fj)
	aP = fc + fi
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if g2 != 46 {
		d = o
		goto b
	}
	fk = aP + 1
	fl = int32(*(*int8)(unsafe.Add(a, uint32(fk))))
	bH = fl + -48
	if 9 < uint32(bH) {
		d = o
		goto b
	}
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aP)+2)))
	if 9 < uint32(fm+-48) {
		fq = bH
		fr = 1
		goto bG
	}
	if fl == 48 {
		d = o
		goto b
	}
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(aP)+3)))
	fn = -48
	aQ = g3 + fn
	ad = 10
	fo = bH*ad + fm + fn
	g4 = base.B2i32(uint32(aQ) < uint32(ad))
	if uint32(aQ) < uint32(ad) {
		goto bH
	}
	bI = fo
bI:
	if 255 < uint32(bI) {
		d = o
		goto b
	}
	if uint32(aQ) < uint32(ad) {
		goto bJ
	}
	fp = 2
bK:
	fq = bI
	fr = fp
bG:
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(fq)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(fk+fr))))
	d = base.B2i32(g5 == 0)
	goto b
y:
	q = q + 1
	w = eV
	bu = eU
	y = eW
	goto bt
bL:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+1)))
	eU = gT
	eV = bx + 1
	eW = y
	goto y
k:
	if I < 0 {
		goto o
	}
	eG = 1
	bA = s + I<<(uint(eG)%32)
	eH = (C-I)<<(uint(eG)%32) + 2
	if eH == 0 {
		goto bM
	}
	base.MemoryCopy(m, bA-C<<1+14, bA, eH)
bM:
	if 6 < C {
		goto o
	}
	eI = 7 - C
	eJ = 1
	if eJ < eI {
		goto bN
	}
	eK = eJ
bO:
	eL = eK << 1
	if eL == 0 {
		goto o
	}
	base.MemoryFill(m, bA, int32(0), eL)
o:
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	i = 8
	gL = eM<<(uint(i)%32) | int32(uint32(eM)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(gL)
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	gM = eN<<(uint(i)%32) | int32(uint32(eN)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(gM)
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	gN = eO<<(uint(i)%32) | int32(uint32(eO)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(gN)
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	gO = eP<<(uint(i)%32) | int32(uint32(eP)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(gO)
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	gP = eQ<<(uint(i)%32) | int32(uint32(eQ)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(gP)
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	gQ = eR<<(uint(i)%32) | int32(uint32(eR)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(gQ)
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	gR = eS<<(uint(i)%32) | int32(uint32(eS)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(gR)
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	gS = eT<<(uint(i)%32) | int32(uint32(eT)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(gS)
	if aJ == 0 {
		goto bz
	}
	E = 1
	goto d
x:
	er = eq + bv<<4
	es = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	et = es + -48
	if uint32(et) < 10 {
		ev = et
		goto bP
	}
	eu = es | 32
	if 5 < uint32(eu+-97) {
		goto bQ
	}
	ev = eu + -87
bP:
	ew = ev + er<<4
	ex = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	ey = ex + -48
	if uint32(ey) < 10 {
		eA = ey
		goto bR
	}
	ez = ex | 32
	if 5 < uint32(ez+-97) {
		goto bS
	}
	eA = ez + -87
bR:
	eB = 4
	aH = eA + ew<<(uint(eB)%32)
	aI = eB
	goto n
bx:
	eq = en + -87
	goto x
w:
	E = 0
	goto d
bv:
	bw = 1
	gK = 0
	*(*uint16)(unsafe.Add(a, uint32(s|q&7<<(uint(bw)%32)))) = uint16(gK)
	eo = w + bw
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if ep == 0 {
		C = q
		D = eo
		aJ = bw
		I = q
		goto k
	}
	if q != 7 {
		eU = ep
		eV = eo
		eW = q
		goto y
	}
	goto w
bS:
	aH = ew
	aI = 3
	goto n
bQ:
	aH = er
	aI = 2
	goto n
by:
	bz = 0
	if q == 7 {
		d = bz
		goto b
	}
	if by == 58 {
		goto bL
	}
	if by != 46 {
		d = bz
		goto b
	}
	if 5 < uint32(q) {
		goto bT
	}
	if y < 0 {
		d = bz
		goto b
	}
bT:
	eD = 0
	eE = 1
	eF = q + eE
	*(*uint16)(unsafe.Add(a, uint32(s|eF&7<<(uint(eE)%32)))) = uint16(eD)
	C = eF
	D = w
	aJ = eD
	I = y
	goto k
bN:
	eK = eI
	goto bO
bA:
	if eX == 48 {
		d = o
		goto b
	}
	gU = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	eZ = -48
	aK = gU + eZ
	aa = 10
	e0 = bB*aa + eY + eZ
	gV = base.B2i32(uint32(aK) < uint32(aa))
	if uint32(aK) < uint32(aa) {
		goto bU
	}
	bC = e0
bV:
	if 255 < uint32(bC) {
		d = o
		goto b
	}
	if uint32(aK) < uint32(aa) {
		goto bW
	}
	e1 = 2
bX:
	e2 = bC
	e3 = e1
	goto bB
bU:
	bC = aK + e0*aa
	goto bV
bW:
	e1 = 3
	goto bX
bC:
	if e5 == 48 {
		d = o
		goto b
	}
	gX = int32(*(*int8)(unsafe.Add(a, uint32(aL)+3)))
	e7 = -48
	aM = gX + e7
	ab = 10
	e8 = bD*ab + e6 + e7
	gY = base.B2i32(uint32(aM) < uint32(ab))
	if uint32(aM) < uint32(ab) {
		goto bY
	}
	bE = e8
bZ:
	if 255 < uint32(bE) {
		d = o
		goto b
	}
	if uint32(aM) < uint32(ab) {
		goto b0
	}
	e9 = 2
b1:
	fa = e9
	fb = bE
	goto bD
bY:
	bE = aM + e8*ab
	goto bZ
b0:
	e9 = 3
	goto b1
bE:
	if fd == 48 {
		d = o
		goto b
	}
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(aN)+3)))
	ff = -48
	aO = g0 + ff
	ac = 10
	fg = bF*ac + fe + ff
	g1 = base.B2i32(uint32(aO) < uint32(ac))
	if uint32(aO) < uint32(ac) {
		goto b2
	}
	bG = fg
b3:
	if 255 < uint32(bG) {
		d = o
		goto b
	}
	if uint32(aO) < uint32(ac) {
		goto b4
	}
	fh = 2
b5:
	fi = fh
	fj = bG
	goto bF
b2:
	bG = aO + fg*ac
	goto b3
b4:
	fh = 3
	goto b5
bH:
	bI = aQ + fo*ad
	goto bI
bJ:
	fp = 3
	goto bK
F:
	t = j
	goto G
i:
	K = ae - t
	goto I
f:
	fu = J + -5
	fv = J + -4
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = 4
	fx = fu + fw
	bK = fv + fw
	fy = *(*int32)(unsafe.Add(a, uint32(bK)))
	fz = -2139062144
	if (16843008-fy|fy)&fz == fz {
		fu = fx
		fv = bK
		goto b6
	}
	fA = fx
	bL = bK
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = 1
	fC = fA + fB
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if hb != 0 {
		fA = fC
		bL = bL + fB
		goto b7
	}
	ae = fC
	goto i
H:
	aR = t + 1
	if aR&3 == 0 {
		J = aR
		goto f
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if g8 == 0 {
		ae = aR
		goto i
	}
	aS = t + 2
	if aS&3 == 0 {
		J = aS
		goto f
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if g9 == 0 {
		ae = aS
		goto i
	}
	ft = 3
	aT = t + ft
	if aT&ft == 0 {
		J = aT
		goto f
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if ha == 0 {
		ae = aT
		goto i
	}
	bJ = t + 4
	if bJ&3 != 0 {
		ae = bJ
		goto i
	}
	J = bJ
	goto f
}
func Fn2578(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, d, t, I, u, J, q, r, K, v, w, L, N, x, y, z int32
	var A, O, B, C, P, D, c, l, n, f, E, e, o, Q, s, g int32
	var R, p, h, i, j, S, k, T, F, G, U int32
	H = m.G0
	d = H - 16
	m.G0 = d
	t = 1
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if I == t {
		goto d
	}
	u = 1
	m.StepsLeft = a - 1
	Fn3420(m, u, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	x = q
	y = t
	z = q
	A = q
e:
	m.StepsLeft = a - 1
	Fn3421(m, y, z, 0, x, A)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	P = *(*int32)(unsafe.Add(b, uint32(C)+12))
	D = 0
	c = D
	l = D
	n = -1
	f = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(P) <= uint32(l) {
		goto h
	}
	if uint32(c) < 4 {
		goto i
	}
h:
	*(*uint8)(unsafe.Add(b, uint32(d)+7)) = uint8(f)
	E = 4
	if uint32(E) < uint32(c) {
		goto j
	}
	e = E
k:
	o = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == o {
		goto m
	}
	Q = 48
	*(*uint8)(unsafe.Add(b, uint32(d+7+o))) = uint8(Q)
	o = o + 1
	goto l
d:
	r = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if K != 6 {
		goto n
	}
	B = r
	goto c
a:
	m.StepsLeft = a
	return
n:
	v = d + 12
	w = 1
	m.StepsLeft = a - 1
	L = Fn3453(m, r, v, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		B = v
		goto c
	}
	x = 4
	y = 9
	z = w
	A = r
	goto e
m:
	S = 0
	*(*uint8)(unsafe.Add(b, uint32(d+7+e))) = uint8(S)
	m.StepsLeft = a - 1
	k = Fn5415(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = e
	F = 0
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = F
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	G = k + 16
	if e == F {
		goto o
	}
	base.MemoryCopy(m, G, d+7, e)
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(G+e))) = uint8(U)
	goto f
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(C+16+l))))
	if uint32(s+-97) < 26 {
		goto p
	}
	g = s
q:
	if 25 < uint32(g+-65) {
		h = c
		i = n
		j = f
		goto b
	}
	if c != 0 {
		goto r
	}
	R = int32(*(*int8)(unsafe.Add(b, uint32(g)+uint32(_consts[34]))))
	h = 1
	i = R
	j = g
b:
	c = h
	l = l + 1
	n = i
	f = j
	goto g
j:
	e = c
	goto k
p:
	g = s & 95
	goto q
r:
	p = int32(*(*int8)(unsafe.Add(b, uint32(g)+uint32(_consts[34]))))
	if n == p {
		h = c
		i = n
		j = f
		goto b
	}
	if p == 0 {
		h = c
		i = 0
		j = f
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(d+7+c))) = uint8(p)
	h = c + 1
	i = p
	j = f
	goto b
}
func Fn2587(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, g, w, d, h, x, e, y, z, A, B, C, i, j, k int32
	var l, n, o, p, q, D, c, E, F, G, H, I, J, K, L, N int32
	var O, r, P, Q, s, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, t, ae, u, af int32
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == f {
		goto c
	}
	g = 1
	m.StepsLeft = b - 1
	Fn3420(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	n = d
	o = d
	p = f
	q = d
d:
	m.StepsLeft = b - 1
	Fn3421(m, p, n, 0, o, q)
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
	m.StepsLeft = b - 1
	E = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	m.StepsLeft = b - 1
	G = Fn2933(m, c, 11, 0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8398436, 9, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8507734, 7, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn2932(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8475152, 3, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if O == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
	m.StepsLeft = b - 1
	Fn3484(m, l1, 8516325, 12, c+40)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if s == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8483079, 12, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8483133, 11, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8491970, 4, c+58)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8421822, 12, Y-Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if ac != 0 {
		goto h
	}
	t = 0
i:
	m.StepsLeft = b - 1
	Fn3478(m, l1, 8489739, 8, t)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if u == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3481(m, l1, 8467930, 3, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	m.StepsLeft = b
	return
c:
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x != 9 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, _consts[36]))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
k:
	i = 1
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	if j != 0 {
		goto l
	}
	k = 9
m:
	if j != 0 {
		goto n
	}
	l = 14
o:
	n = i
	o = l
	p = k
	q = h
	goto d
a:
	m.StepsLeft = b
	return
l:
	k = i
	goto m
n:
	l = 0
	goto o
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	t = base.B2i32(ad&1 == 0)
	goto i
}
func Fn2610(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, o, J, d, p, K, e, L, N, O, P, Q, q, r, s int32
	var t, f, R, S, T, u, U, V, v, g, W, w, x, X, Y, y int32
	var z, Z, A, B, h, aa, C, D, E, i, j, k, l, ab, F, G int32
	var n, ac, ad, H int32
	I = m.G0
	c = I - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 == 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 0
	i = 1
	j = d
	k = d
	l = d
c:
	m.StepsLeft = b - 1
	Fn3421(m, i, j, 0, l, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	if h != 0 {
		G = h
		goto h
	}
	F = 8192
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	G = F
h:
	m.StepsLeft = b - 1
	n = Fn2940(m, R, G, B, A)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ad&64 != 0 {
		goto j
	}
	H = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	goto b
f:
	p = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 9 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, _consts[35]))
	if L == N {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, _consts[36]))
	if O == P {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[30]))
	if r != 0 {
		goto m
	}
	s = 9
n:
	if r != 0 {
		goto o
	}
	t = 14
p:
	i = s
	j = q
	k = p
	l = t
	goto c
a:
	m.StepsLeft = b
	return
d:
	f = l0 + 64
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S != 4 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
r:
	if o != 2 {
		goto s
	}
	v = 0
	A = v
	B = v
t:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if -1 < h {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
m:
	s = q
	goto n
o:
	t = 0
	goto p
e:
	i = 9
	j = C
	k = D
	l = E
	goto c
q:
	u = 2
	m.StepsLeft = b - 1
	U = Fn3446(m, f, c+8, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto r
	}
	C = u
	D = f
	E = 0
	goto e
u:
	C = x
	D = g
	E = 4
	goto e
s:
	g = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W != 6 {
		goto v
	}
	y = g
w:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = Z
	B = z + 16
	goto t
v:
	w = c + 12
	x = 3
	m.StepsLeft = b - 1
	X = Fn3453(m, g, w, x)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto u
	}
	y = w
	goto w
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	H = 6
	goto k
}
func Fn2649(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, e, j, x, k, y, h, i, z, l, n, A, B, o, p, q int32
	var r, C, D, s, g, E, F, G, H, I, c, t, d, J, K, L int32
	var N, f, O, u, v, P int32
	w = m.G0
	e = w - 16
	m.G0 = e
	j = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x == j {
		goto d
	}
	k = 1
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = 0
	o = h
	p = h
	q = j
	r = h
e:
	m.StepsLeft = b - 1
	Fn3421(m, q, o, 0, p, r)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	g = Fn5198(m, 11164772, s)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E != 7 {
		goto g
	}
	m.StepsLeft = b - 1
	F = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn2650(m, H, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = D
	goto c
d:
	i = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	s = l
	goto c
b:
	m.StepsLeft = b
	return
i:
	n = 1
	m.StepsLeft = b - 1
	A = Fn3453(m, i, e+12, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto h
	}
	o = n
	p = 4
	q = 9
	r = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch d {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if t&128 != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	L = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto a
l:
	m.StepsLeft = b - 1
	f = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = f + 16
	if d == u {
		goto m
	}
	base.MemoryCopy(m, v, c+16, d)
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(v+d))) = uint8(P)
	goto a
}
func Fn2658(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, P, c, Q, z, R, j, A, B, S, T, k, C, D, U, V int32
	var W, l, n, o, p, q, X, Y, e, r, Z, aa, s, ab, ac, ad int32
	var t, d, f, ae, E, F, u, v, G, H, af, ag, I, h, J, i int32
	var K, ah, ai, L, g, N, aj, ak, w, x, O, al, am, an int32
	var ao, ap int64
	y = 0
	P = m.G0
	c = P - 96
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if Q == 2 {
		goto i
	}
	z = 2
	m.StepsLeft = b - 1
	Fn3420(m, z, z)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	l = 1
	n = j
	o = j
	p = y
	q = j
f:
	m.StepsLeft = b - 1
	Fn3421(m, l, n, p, q, o)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	m.G0 = c + 96
	m.StepsLeft = b
	return
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 80
	e = l0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if Z != 8 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = aa
h:
	d = t
m:
	if d == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto d
	}
	if d == f {
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ae&1 == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if E != 0 {
		goto p
	}
	K = 0
q:
	if K == 0 {
		goto d
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
d:
	m.StepsLeft = b - 1
	ah = Fn4816(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if L == 0 {
		goto c
	}
	if L != 10 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N != 1 {
		goto r
	}
	ao = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ao
	m.StepsLeft = b - 1
	Fn5410(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	an = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an
	ap = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ap
	goto c
i:
	A = l0 + 48
	B = 0
	m.StepsLeft = b - 1
	S = Fn3457(m, A, B, c+32, c+12, B, c+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto s
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto t
	}
	C = 12
u:
	if k != 0 {
		goto v
	}
	D = 9
w:
	l = D
	n = 1
	o = A
	p = k
	q = C
	goto f
a:
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn3458(m, c+12)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 7 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = 9
	n = 2
	o = l0 + 64
	p = W
	q = 6
	goto f
t:
	C = 0
	goto u
v:
	D = 2
	goto w
g:
	d = 0
	goto m
l:
	if r != 0 {
		t = r
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s == 0 {
		goto x
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ab != 1 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ac != 0 {
		t = 0
		goto h
	}
x:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = ad
	goto k
b:
	K = i
	goto q
o:
	I = d
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(h == f)
	if h == f {
		i = J
		goto b
	}
	if h != 0 {
		I = h
		goto y
	}
	i = J
	goto b
p:
	F = E + 1
	u = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = F + -1
	G = 0
	H = base.B2i32(v != G)
	if v == G {
		i = H
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+284))
	ag = *(*int32)(unsafe.Add(a, uint32(af+u)))
	if ag != f {
		F = v
		u = u + 4
		goto z
	}
	i = H
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = N + -1
	w = *(*int32)(unsafe.Add(a, uint32(c)+80))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	O = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = O
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	if O&65280 == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = am + 1
	goto e
}
func Fn2680(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, y, z, A, B, n, C, o, g, D, h, E, p, q, F int32
	var G, e, i, H, I, j, r, k, s, J, K, l, t, L, u, d int32
	var N, v, O, P, w, Q int32
	var f int64
	x = m.G0
	b = x - 112
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	m.StepsLeft = c - 1
	z = Fn3462(m, y, 8558127, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B != 11253396 {
		goto d
	}
	m.StepsLeft = c - 1
	n = Fn5399(m)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryCopy(m, n, o, int32(152))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto c
	}
	q = 0
	m.StepsLeft = c - 1
	F = Fn5419(m, p, 16, q)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	e = 8
	i = q
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(H) <= uint32(i) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = I + e
	r = -8
	k = *(*int32)(unsafe.Add(a, uint32(j+r)))
	s = -4
	J = *(*int32)(unsafe.Add(a, uint32(j+s)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	l = K + e
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l+s))) = J
	*(*int32)(unsafe.Add(a, uint32(l+r))) = k
	if t&65280 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
h:
	e = e + 16
	i = i + 1
	goto g
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	if u != 0 {
		w = u
		goto i
	}
	m.StepsLeft = c - 1
	d = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 850
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = c - 1
	Fn2497(m, 851, 0)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[37]))
	w = P
i:
	m.StepsLeft = c - 1
	Fn132(m, w, b+80)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn2816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, c, y, U, V, W, X, z, A, q, r, Y, Z, B, g, C int32
	var aa, d, D, ab, j, ac, ad, k, ae, l, af, E, n, ag, s, e int32
	var F, G, H, I, t, J, K, L, u, N, O, ah, h, i, v, ai int32
	var w, aj, ak, al, am, o, f, an, P, Q, ao, p, ap, R, aq, ar int32
	var as, S, at, au, av, x int32
	T = m.G0
	c = T - 4128
	m.G0 = c
	if l3 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
j:
	if l0 == 0 {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y == 46 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	if y == 47 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if U != 0 {
		goto k
	}
e:
	m.StepsLeft = a - 1
	V = Fn2817(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = V
g:
	m.G0 = c + 4128
	m.StepsLeft = a
	return x
f:
	x = 0
	goto g
k:
	X = *(*int32)(unsafe.Add(b, _consts[38]))
	if base.B2i32(X != 0) == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[39]))
	if z != 0 {
		B = z
		goto h
	}
	A = 11252760
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(A)))
	if q != 0 {
		goto m
	}
	g = 0
n:
	if g == 0 {
		goto d
	}
	C = g + 16
	aa = *(*int32)(unsafe.Add(b, uint32(g)+12))
	d = aa
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto p
	}
	j = -1
q:
	if j == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if ac&255 == 91 {
		goto d
	}
	if l2&3 == 0 {
		e = l2
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ad != 0 {
		goto r
	}
	i = l2 - l2
s:
	m.StepsLeft = a - 1
	v = Fn5415(m, i+d+1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if i == 0 {
		goto t
	}
	base.MemoryCopy(m, v, l2, i)
t:
	w = v + i
	aj = 58
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(aj)
	if j == 0 {
		goto u
	}
	base.MemoryCopy(m, w+1, C, j)
u:
	ak = 0
	*(*uint8)(unsafe.Add(b, uint32(w+d))) = uint8(ak)
	o = v
v:
	f = o
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto i
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if an == 0 {
		goto i
	}
	P = 58
	m.StepsLeft = a - 1
	Q = Fn7212(m, f, P)
	b = m.M
	a = m.StepsLeft
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ao == P {
		goto x
	}
	p = 0
y:
	if p != 0 {
		goto z
	}
	R = 0
A:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = f
	m.StepsLeft = a - 1
	aq = Fn536(m, c+32, 4096, 8427406, c+16)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 4096 {
		goto B
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 4096
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn6840(m, 0, 8, 8513170, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
B:
	m.StepsLeft = a - 1
	S = Fn2817(m, c+32, l1, l3)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if S == 0 {
		f = R
		goto w
	}
	m.StepsLeft = a - 1
	Fn5416(m, o)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		x = S
		goto g
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	al = Fn5425(m, l2)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = al
	goto v
h:
	g = B
	goto n
C:
	Z = *(*int32)(unsafe.Add(b, uint32(r)+100))
	B = Z
	goto h
m:
	r = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if r == 0 {
		goto D
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if Y != 1 {
		goto C
	}
D:
	A = q + 32
	goto l
E:
	j = D
	goto q
p:
	D = d + -1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(g+15+d))))
	if ab != 47 {
		d = D
		goto o
	}
	goto E
c:
	i = h - l2
	goto s
b:
	F = e + -5
	G = e + -4
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 4
	I = F + H
	t = G + H
	J = *(*int32)(unsafe.Add(b, uint32(t)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = t
		goto F
	}
	L = I
	u = t
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	O = L + N
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ah != 0 {
		L = O
		u = u + N
		goto G
	}
	h = O
	goto c
r:
	k = l2 + 1
	if k&3 == 0 {
		e = k
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ae == 0 {
		h = k
		goto c
	}
	l = l2 + 2
	if l&3 == 0 {
		e = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if af == 0 {
		h = l
		goto c
	}
	E = 3
	n = l2 + E
	if n&E == 0 {
		e = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ag == 0 {
		h = n
		goto c
	}
	s = l2 + 4
	if s&3 != 0 {
		h = s
		goto c
	}
	e = s
	goto b
i:
	m.StepsLeft = a - 1
	Fn5416(m, o)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto f
z:
	ap = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(ap)
	R = p + 1
	goto A
x:
	p = Q
	goto y
}
func Fn2876(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, H, c, p, I, q, r, J, g, K, L, N, O, P, s, t int32
	var u, v, h, Q, R, w, x, S, T, y, z, d, i, U, A, V int32
	var W, B, C, D, j, k, l, n, X, E, Y, e, F, f, G, Z int32
	o = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p&-2 == 2 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	j = 1
	k = o
	l = q
	n = q
d:
	m.StepsLeft = b - 1
	Fn3421(m, j, k, 0, n, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	G = Fn2934(m, Q, z+16, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if -1 < G {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	if f != 0 {
		goto i
	}
	goto e
f:
	if e < 1 {
		goto e
	}
	if uint32(e) < uint32(d) {
		goto k
	}
	F = d
l:
	f = F
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = Y
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	e = E
	goto f
h:
	r = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 9 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, _consts[35]))
	if K == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, _consts[36]))
	if N == O {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
o:
	s = 1
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	if t != 0 {
		goto p
	}
	u = 9
q:
	if t != 0 {
		goto r
	}
	v = 14
s:
	j = u
	k = s
	l = r
	n = v
	goto d
a:
	m.StepsLeft = b
	return
g:
	h = l0 + 64
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R != 6 {
		goto t
	}
	y = h
u:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	d = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if p == 2 {
		f = d
		goto c
	}
	i = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch U + -1 {
	case 0:
		goto v
	default:
	case 3:
		goto n
	}
	A = 3
	m.StepsLeft = b - 1
	V = Fn3446(m, i, c+8, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto m
	}
	B = A
	C = i
	D = 1
w:
	j = 9
	k = B
	l = C
	n = D
	goto d
p:
	u = s
	goto q
r:
	v = 0
	goto s
t:
	w = c + 12
	x = 2
	m.StepsLeft = b - 1
	S = Fn3453(m, h, w, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		y = w
		goto u
	}
	B = x
	C = h
	D = 4
	goto w
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	f = d
	goto c
k:
	F = e
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto b
}
func Fn2883(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, W, c, p, x, y, X, z, q, Y, A, Z, aa, ab, d, ac int32
	var e, ad, h, ae, i, af, j, ag, r, f, B, C, D, E, s, F int32
	var G, H, t, I, J, ah, g, K, L, ai, N, O, P, aj, ak, Q int32
	var R, S, T, k, l, n, o, al, am, an, ao, U, V, ap, u, aq int32
	var v, ar, as, at, au, av int32
	_ = au
	w = 0
	W = m.G0
	c = W - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(w)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = -4
	if uint32(x) < uint32(p+x) {
		goto k
	}
	y = 1
	m.StepsLeft = b - 1
	Fn3420(m, y, 3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = 0
	k = z
	l = w
	n = y
	o = z
d:
	m.StepsLeft = b - 1
	Fn3421(m, n, l, 0, k, o)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	v = Fn2969(m, d+16, 8515694, aq|8, 0, u)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	as = Fn2947(m, v)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn2924(m, v, 3)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto g
f:
	U = *(*int32)(unsafe.Add(a, _consts[40]))
	if U != 0 {
		u = U
		goto e
	}
	m.StepsLeft = b - 1
	V = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = V
	u = V
	goto e
m:
	am = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	an = Fn4848(m, R, 8398149, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	u = an
	goto e
k:
	q = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y != 6 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	d = A
o:
	if d == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 0 {
		goto p
	}
	K = e - e
q:
	if ac == K {
		goto h
	}
r:
	k = 16
	l = 1
	n = 9
	o = q
	goto d
a:
	m.StepsLeft = b
	return
h:
	L = 1
	if p == L {
		goto f
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ai + -2 {
	case 0:
		goto s
	case 1:
		N = L
		goto i
	default:
	}
	O = 2
	P = l0 + 64
	m.StepsLeft = b - 1
	aj = Fn3443(m, P, c+11, O)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto j
	}
	k = 2
	l = O
	n = 9
	o = P
	goto d
n:
	m.StepsLeft = b - 1
	Z = Fn3453(m, q, c+12, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ab
	goto o
c:
	K = g - e
	goto q
b:
	B = f + -5
	C = f + -4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	s = C + D
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = s
		goto t
	}
	H = E
	t = s
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ah != 0 {
		H = J
		t = t + I
		goto u
	}
	g = J
	goto c
p:
	h = d + 17
	if h&3 == 0 {
		f = h
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 0 {
		g = h
		goto c
	}
	i = d + 18
	if i&3 == 0 {
		f = i
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		g = i
		goto c
	}
	j = d + 19
	if j&3 == 0 {
		f = j
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag == 0 {
		g = j
		goto c
	}
	r = d + 20
	if r&3 != 0 {
		g = r
		goto c
	}
	f = r
	goto b
j:
	Q = 3
	if p != Q {
		goto f
	}
	R = l0 + 80
	S = 9
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if T == S {
		goto m
	}
	if T == 1 {
		goto f
	}
	k = 15
	l = Q
	n = S
	o = R
	goto d
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(N)
	goto j
s:
	N = 0
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
}
func Fn2893(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var an, e, I, ao, x, y, ap, J, aq, ar, as, c, at, f, au, l int32
	var av, n, aw, o, ax, z, g, K, L, N, O, A, P, Q, R, B int32
	var S, T, ay, j, U, C, az, V, aA, aB, aC, d, aD, h, aE, p int32
	var aF, q, aG, r, aH, D, i, W, X, Y, Z, E, aa, ab, ac, F int32
	var ad, ae, aI, k, af, ag, ah, ai, s, t, u, v, aJ, w, G, aj int32
	var aK, aL, aM, aN, aO, aP, aQ, ak, al, aR, H, aS, aT, am int32
	an = m.G0
	e = an - 16
	m.G0 = e
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if I&-2 == 2 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn3420(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = 0
	s = x
	t = 1
	u = x
	v = x
f:
	m.StepsLeft = a - 1
	Fn3421(m, t, v, 0, s, u)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	m.G0 = e + 16
	m.StepsLeft = a
	return
g:
	G = c + 16
	aj = 0
	m.StepsLeft = a - 1
	aK = Fn2961(m, G, aj, aj)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 11157616 {
		goto i
	}
	m.StepsLeft = a - 1
	aM = Fn2813(m, G)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto h
n:
	w = 0
	goto g
m:
	y = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ap != 6 {
		goto o
	}
	J = *(*int32)(unsafe.Add(b, uint32(y)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = J
	c = J
p:
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = c + 16
	if f&3 == 0 {
		g = f
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if au != 0 {
		goto q
	}
	U = f - f
r:
	if at == U {
		goto j
	}
s:
	s = 16
	t = 9
	u = y
	v = 1
	goto f
a:
	m.StepsLeft = a
	return
j:
	C = l0 + 64
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if az != 6 {
		goto t
	}
	V = *(*int32)(unsafe.Add(b, uint32(C)))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = V
	d = V
u:
	if d == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = d + 16
	if h&3 == 0 {
		i = h
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aE != 0 {
		goto v
	}
	af = h - h
w:
	if aD == af {
		goto k
	}
x:
	s = 16
	t = 9
	u = C
	v = 2
	goto f
o:
	m.StepsLeft = a - 1
	aq = Fn3453(m, y, e+12, 1)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = as
	goto p
d:
	U = j - f
	goto r
b:
	K = g + -5
	L = g + -4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 4
	O = K + N
	A = L + N
	P = *(*int32)(unsafe.Add(b, uint32(A)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = A
		goto y
	}
	R = O
	B = A
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 1
	T = R + S
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if ay != 0 {
		R = T
		B = B + S
		goto z
	}
	j = T
	goto d
q:
	l = c + 17
	if l&3 == 0 {
		g = l
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if av == 0 {
		j = l
		goto d
	}
	n = c + 18
	if n&3 == 0 {
		g = n
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aw == 0 {
		j = n
		goto d
	}
	o = c + 19
	if o&3 == 0 {
		g = o
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ax == 0 {
		j = o
		goto d
	}
	z = c + 20
	if z&3 != 0 {
		j = z
		goto d
	}
	g = z
	goto b
k:
	if I == 2 {
		w = 0
		goto g
	}
	ag = l0 + 80
	ah = 9
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ai == ah {
		w = ag
		goto g
	}
	if ai == 1 {
		goto n
	}
	s = 15
	t = ah
	u = ag
	v = 3
	goto f
t:
	m.StepsLeft = a - 1
	aA = Fn3453(m, C, e+8, 2)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(b, uint32(e)+8))
	d = aC
	goto u
e:
	af = k - h
	goto w
c:
	W = i + -5
	X = i + -4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 4
	Z = W + Y
	E = X + Y
	aa = *(*int32)(unsafe.Add(b, uint32(E)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = E
		goto A
	}
	ac = Z
	F = E
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 1
	ae = ac + ad
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aI != 0 {
		ac = ae
		F = F + ad
		goto B
	}
	k = ae
	goto e
v:
	p = d + 17
	if p&3 == 0 {
		i = p
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aF == 0 {
		k = p
		goto e
	}
	q = d + 18
	if q&3 == 0 {
		i = q
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aG == 0 {
		k = q
		goto e
	}
	r = d + 19
	if r&3 == 0 {
		i = r
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aH == 0 {
		k = r
		goto e
	}
	D = d + 20
	if D&3 != 0 {
		k = D
		goto e
	}
	i = D
	goto c
i:
	if w == 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	aP = Fn4848(m, w, 8398149, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	H = aP
l:
	m.StepsLeft = a - 1
	aS = Fn2894(m, G, d+16, 0, H)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto D
	}
	am = 3
E:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = am
	goto h
C:
	ak = *(*int32)(unsafe.Add(b, _consts[40]))
	if ak != 0 {
		H = ak
		goto l
	}
	m.StepsLeft = a - 1
	al = Fn2973(m)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[40])) = al
	H = al
	goto l
D:
	am = 2
	goto E
}
func Fn2940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, D, E, f, ah, F, w, ai, aj, G, H, I, J, K, ak int32
	var q, al, g, am, an, ao, h, x, L, ap, aq, i, c, N, O, P int32
	var ar, as, at, Q, R, r, S, T, j, s, au, U, V, k, av, W int32
	var y, aw, ax, X, Y, Z, aa, ab, ay, t, az, l, aA, aB, aC, n int32
	var u, o, aD, aE, aF, aG, ac, z, A, B, v, aH, aI, ad, p, C int32
	var e, aJ, ae, af, aK, aL, aM, aN int32
	if l1 == 0 {
		goto c
	}
	if l3 != 0 {
		goto m
	}
	L = 0
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i = L
	c = ap - aq
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto o
	}
	o = i
f:
	if l3 == 0 {
		goto p
	}
	if o != 0 {
		goto q
	}
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	z = base.B2i32(o != 0)
	A = aE
	B = aD
r:
	v = A - B
	if l3 != 0 {
		goto s
	}
	if uint32(l1) <= uint32(v) {
		p = l1
		C = z
		goto g
	}
s:
	if uint32(l1) <= uint32(v) {
		goto t
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aH&8 == 0 {
		goto c
	}
t:
	if A != B {
		goto u
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI&8 != 0 {
		goto c
	}
u:
	if uint32(v) < uint32(l1) {
		goto v
	}
	ad = l1
w:
	p = ad
	C = z
g:
	m.StepsLeft = b - 1
	e = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ae = e + 16
	m.StepsLeft = b - 1
	af = Fn2930(m, l0, ae, p)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	if C == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aL + l3
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aM + l3
x:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+af))) = uint8(aN)
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return 0
m:
	d = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	E = ag - D
	if uint32(E) < uint32(l1) {
		goto y
	}
	f = l1
z:
	if uint32(f) <= uint32(d) {
		h = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	F = ah + D
	w = F + d
	if l3 != 1 {
		goto A
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	m.StepsLeft = b - 1
	aj = Fn7206(m, w, ai, f-d)
	a = m.M
	b = m.StepsLeft
	x = aj
h:
	L = x
	goto n
a:
	x = h
	goto h
y:
	f = E
	goto z
A:
	G = f - d
	if uint32(G) < uint32(l3) {
		h = d
		goto a
	}
	H = F + f
	if uint32(l3) < 9 {
		goto B
	}
	if 1023 < uint32(G) {
		goto C
	}
B:
	I = 1
	J = H - l3
	K = l3 + -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2+K))))
	q = w
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J) < uint32(q) {
		h = d
		goto a
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	m.StepsLeft = b - 1
	g = Fn7206(m, q, al, J+I-q)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		h = d
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+K))))
	if ak&255 != am {
		goto i
	}
	m.StepsLeft = b - 1
	an = Fn7207(m, l2+I, g+1, l3+-2)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto i
	}
	x = g
	goto h
C:
	m.StepsLeft = b - 1
	ao = Fn5192(m, w, l2, l3, H)
	a = m.M
	b = m.StepsLeft
	h = ao
	goto a
i:
	q = g + 1
	goto D
E:
	z = ac
	A = Q
	B = R
	goto r
j:
	ac = 0
	if r != c {
		i = ac
		c = r
		goto e
	}
	goto E
o:
	if uint32(l1) <= uint32(c) {
		o = i
		goto f
	}
	N = l1 - c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(N) < uint32(O) {
		goto F
	}
	P = O
G:
	m.StepsLeft = b - 1
	ar = Fn2928(m, l0, P+c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	if ar != -1 {
		goto H
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if at&2 != 0 {
		goto c
	}
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	r = Q - R
	if l3 == 0 {
		goto j
	}
	if r == c {
		goto j
	}
	S = c - (l3 + -1)
	T = 0
	if uint32(c) < uint32(S) {
		goto I
	}
	j = S
J:
	s = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = au - U
	if uint32(V) < uint32(l1) {
		goto K
	}
	k = l1
L:
	if uint32(k) <= uint32(j) {
		n = s
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	W = av + U
	y = W + j
	if l3 != 1 {
		goto M
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	m.StepsLeft = b - 1
	ax = Fn7206(m, y, aw, k-j)
	a = m.M
	b = m.StepsLeft
	u = ax
k:
	if u == 0 {
		i = T
		c = r
		goto e
	}
	o = u
	goto f
F:
	P = N
	goto G
d:
	m.StepsLeft = b
	return 0
I:
	j = T
	goto J
b:
	u = n
	goto k
K:
	k = V
	goto L
M:
	X = k - j
	if uint32(X) < uint32(l3) {
		n = s
		goto b
	}
	Y = W + k
	if uint32(l3) < 9 {
		goto N
	}
	if 1023 < uint32(X) {
		goto O
	}
N:
	Z = 1
	aa = Y - l3
	ab = l3 + -1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ab))))
	t = y
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa) < uint32(t) {
		n = s
		goto b
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	m.StepsLeft = b - 1
	l = Fn7206(m, t, az, aa+Z-t)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		n = s
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l+ab))))
	if ay&255 != aA {
		goto l
	}
	m.StepsLeft = b - 1
	aB = Fn7207(m, l2+Z, l+1, l3+-2)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto l
	}
	u = l
	goto k
O:
	m.StepsLeft = b - 1
	aC = Fn5192(m, y, l2, l3, Y)
	a = m.M
	b = m.StepsLeft
	n = aC
	goto b
l:
	t = l + 1
	goto P
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = o - (aF + aG)
	C = 1
	goto g
v:
	ad = v
	goto w
}
func Fn2983(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, af, d, F, G, H, ag, I, s, ah, ai, J, aj, ak, K, al int32
	var L, N, O, am, an, t, u, v, w, ao, g, P, n, f, x, Q int32
	var ap, y, R, S, i, aq, z, j, ar, T, A, e, c, k, U, V int32
	var B, as, W, o, X, Y, at, au, Z, aa, ab, ac, ad, av, aw, ax int32
	var ay, p, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, h, aS, aT, l, aU, C, q, D, r, aV, aW int32
	var aX, ae, aY, aZ int32
	var a0, a1 int64
	_, _, _ = aq, at, aw
	E = 0
	af = m.G0
	d = af - 192
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = -3
	if uint32(G) < uint32(F+G) {
		goto h
	}
	H = 1
	m.StepsLeft = b - 1
	Fn3420(m, H, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	I = 0
	t = H
	u = I
	v = E
	w = I
d:
	m.StepsLeft = b - 1
	Fn3421(m, t, v, 0, u, w)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	m.G0 = d + 192
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	g = d + 36
	P = *(*int32)(unsafe.Add(a, uint32(d)+188))
	n = P + 16
	f = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = (x + f) & 536870911
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap + base.B2i32(uint32(Q) < uint32(x)) + int32(uint32(f)>>29)
	y = x & 63
	if y == 0 {
		z = n
		j = f
		goto f
	}
	R = d + 60
	S = R + y
	i = 64 - y
	if uint32(i) <= uint32(f) {
		goto i
	}
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, S, n, f)
j:
	e = d + 16
	c = d + 36
	k = d + 60
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = 63
	B = U & V
	as = 128
	*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(as)
	W = B + 1
	o = B ^ V
	if uint32(o) <= 7 {
		goto k
	}
	Z = U
	aa = o
	ab = W
l:
	ac = aa + -8
	if ac == 0 {
		goto m
	}
	base.MemoryFill(m, k+ab, int32(0), ac)
m:
	ad = Z << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = av
	m.StepsLeft = b - 1
	aw = Fn2987(m, c, k, 64)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = 8
	az = int32(uint32(ay) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = int32(uint32(aD) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(aE)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = int32(uint32(aI) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(aJ)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = int32(uint32(aN) >> (uint(p) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aQ)
	m.StepsLeft = b - 1
	Fn7205(m, c, 152)
	a = m.M
	b = m.StepsLeft
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if aR != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	h = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+32)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a1
	goto e
h:
	s = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 6 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = ai
p:
	K = 1
	if F == K {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch al + -2 {
	case 0:
		goto q
	case 1:
		L = K
		goto g
	default:
	}
	N = 2
	O = l0 + 64
	m.StepsLeft = b - 1
	am = Fn3443(m, O, d+15, N)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto b
	}
	t = 9
	u = 2
	v = N
	w = O
	goto d
a:
	m.StepsLeft = b
	return
o:
	J = 1
	m.StepsLeft = b - 1
	aj = Fn3453(m, s, d+188, J)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto p
	}
	t = 9
	u = 4
	v = J
	w = s
	goto d
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(L)
	goto b
q:
	L = 0
	goto g
c:
	goto j
f:
	if 64 <= uint32(j) {
		goto r
	}
	T = z
	A = j
s:
	if A == 0 {
		goto c
	}
	base.MemoryCopy(m, d+60, T, A)
	goto c
i:
	if i == 0 {
		goto t
	}
	base.MemoryCopy(m, S, n, i)
t:
	m.StepsLeft = b - 1
	aq = Fn2987(m, g, R, 64)
	a = m.M
	b = m.StepsLeft
	z = n + i
	j = f - i
	goto f
r:
	m.StepsLeft = b - 1
	ar = Fn2987(m, g, z, j&-64)
	a = m.M
	b = m.StepsLeft
	T = ar
	A = j & 63
	goto s
k:
	X = 0
	if o == X {
		goto u
	}
	base.MemoryFill(m, k+W, int32(0), o)
u:
	Y = 64
	m.StepsLeft = b - 1
	at = Fn2987(m, c, k, Y)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = au
	aa = Y
	ab = X
	goto l
n:
	m.StepsLeft = b - 1
	l = Fn5394(m)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	C = 16
	q = d + C
	D = C
	r = l + C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		aV = 0
		*(*uint8)(unsafe.Add(a, uint32(l+48))) = uint8(aV)
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aW)>>4))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aX)
	ae = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY&15)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(r+ae))) = uint8(aZ)
	q = q + ae
	D = D + -1
	r = r + 2
	goto v
}
func Fn3002(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, h, v, I, J, K, L, i, n, j, N, O, P, w, x int32
	var y, Q, z, R, S, k, o, c, T, p, U, q, V, A, W, e int32
	var B, C, X, r, f, Y, D, Z, aa, l, s, d, ab, t, ac, u int32
	var ad, E, ae, g, F int32
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[42]))
	h = H << 2
	if h == G {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[43]))
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	J = *(*int32)(unsafe.Add(a, uint32(v)+16))
	K = *(*int32)(unsafe.Add(a, _consts[44]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	i = J
	n = I * 24
	j = L
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if N == 0 {
		w = j
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+64))
	w = P + j
g:
	i = i + 24
	n = n + -24
	j = w
	goto e
c:
	m.StepsLeft = b
	return
f:
	x = j * h
	m.StepsLeft = b - 1
	y = Fn5420(m, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = x
	*(*int32)(unsafe.Add(a, _consts[46])) = y
	z = *(*int32)(unsafe.Add(a, _consts[44]))
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	S = *(*int32)(unsafe.Add(a, uint32(z)+16))
	k = S
	o = R * 24
	c = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if T == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if U != 1 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if q&1 != 0 {
		goto k
	}
	if q != 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = c
l:
	e = c + h
a:
	k = k + 24
	o = o + -24
	c = e
	goto i
h:
	m.StepsLeft = b
	return
j:
	B = *(*int32)(unsafe.Add(a, _consts[43]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	r = c
	f = C
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == C+X*24 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Y == 0 {
		F = r
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+56))
	l = aa
	s = Z * 24
	d = r
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		F = d
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if ab == 0 {
		g = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac != 1 {
		g = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if u&1 != 0 {
		goto o
	}
	if u != 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = d
p:
	g = d + h
b:
	l = l + 24
	s = s + -24
	d = g
	goto n
k:
	V = *(*int32)(unsafe.Add(a, _consts[47]))
	A = V + q
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if W != 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	goto l
d:
	r = F
	f = f + 24
	goto m
o:
	ad = *(*int32)(unsafe.Add(a, _consts[47]))
	E = ad + u
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if ae != 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	goto p
}
func Fn3036(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, l, f, x, y, n, z, o, A, p, g, B, C, D, q int32
	var E, F, G, H, I, r, J, K, d, h, L, N, O, s, P, Q int32
	var R, S, T, U, V, W, X, t, Y, e, i, Z, aa, j, ab, ac int32
	var ad, k, u, ae, af, ag, ah int32
	var v int64
	_, _, _, _ = H, R, W, ae
	w = m.G0
	c = w - 112
	m.G0 = c
	l = 48
	base.MemoryFill(m, c+64, int32(0), l)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y&16 != 0 {
		goto e
	}
	n = 212
f:
	z = *(*int32)(unsafe.Add(a, uint32(x+n)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if A&64 != 0 {
		goto g
	}
	p = 262
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if B&8 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	m.StepsLeft = b - 1
	q = Fn5201(m, D+g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	m.StepsLeft = b - 1
	Fn5206(m, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	H = Fn3412(m, G, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	K = *(*int32)(unsafe.Add(a, uint32(r)+16))
	d = K
	h = J * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if L == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+20)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if O == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	R = Fn5228(m, Q, N, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	d = d + 24
	h = h + -24
	goto j
e:
	n = 216
	goto f
g:
	p = 6
	goto h
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	Y = *(*int32)(unsafe.Add(a, _consts[38]))
	e = Y
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if Z != 8 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = aa
d:
	u = k
o:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	m.StepsLeft = b - 1
	ae = Fn4816(m, c+64, c+44)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn5095(m, ag+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = c + 112
	m.StepsLeft = b
	return
i:
	if g == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	T = Fn5201(m, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	W = Fn3412(m, V, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10170688
	goto b
c:
	u = 0
	goto o
n:
	if i != 0 {
		k = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		goto q
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab != 1 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ac != 0 {
		k = 0
		goto d
	}
q:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = ad
	goto m
}
func Fn3087(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, i, g, w, e, x, y, z, k, A, l, B int32
	var C, n, D, f, E, j, F, o, h, d, G, H, I, p, J, q int32
	var K, L, N, O, P, Q, r, R, S int32
	_ = P
	s = m.G0
	c = s - 48
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if t&2 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = u * 24
	g = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if w == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if x&16 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+104))
	z = *(*int32)(unsafe.Add(a, uint32(e)+100))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		l = 8581403
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = A + 16
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 16
	m.StepsLeft = b - 1
	Fn5344(m, 64, z, y, 8412932, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	P = Fn4906(m, O, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N + r
	R = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8412467, c+r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == n+D*24 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+7)))
	if F&16 != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if o == 0 {
		goto b
	}
	h = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 8 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(o+h)))
	if d == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if G&16 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+104))
	I = *(*int32)(unsafe.Add(a, uint32(d)+100))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		q = 8581403
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = J + 16
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 16
	m.StepsLeft = b - 1
	Fn5344(m, 64, I, H, 8412932, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = i + -24
	g = g + 24
	goto f
a:
	m.StepsLeft = b
	return
b:
	f = f + 24
	goto j
e:
	h = h + 4
	goto k
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, d, P, Q, R, b, S, t, T, u, U, v, V, j, W, X int32
	var Y, w, x, y, Z, z, aa, ab, ac, A, ad, ae, B, e, af, k int32
	var ag, l, ah, n, ai, o, g, C, D, E, F, p, G, H, I, q int32
	var J, K, aj, h, f, ak, i, al, L, N, am, an, ao, r, O int32
	if l2 != 0 {
		goto d
	}
	s = 212
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	P = *(*int32)(unsafe.Add(a, _consts[48]))
	if P != 0 {
		goto f
	}
	b = 11253396
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = S & 536877120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t | 278529
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	if l2 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t | 278545
h:
	u = 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 11253548
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	V = *(*int32)(unsafe.Add(a, _consts[49]))
	if V == -1 {
		goto i
	}
	j = 3
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if W != 2 {
		y = j
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	w = X + Y
	if uint32(j) < uint32(w) {
		goto l
	}
	x = j
m:
	y = x
k:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z == 2 {
		goto n
	}
	z = 11253836
o:
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ab != 2 {
		A = v
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+104))
	A = ac
p:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad != 2 {
		B = 0
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+108))
	B = ae
q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	e = l1 + 16
	if e&3 == 0 {
		g = e
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 0 {
		goto r
	}
	f = e - e
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f == ak {
		goto t
	}
	m.StepsLeft = c - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	L = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	N = i + 16
	if f == L {
		goto v
	}
	base.MemoryCopy(m, N, e, f)
v:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(N+f))) = uint8(am)
	r = i
c:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 10147552
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c
	return b
d:
	s = 216
	goto e
f:
	m.StepsLeft = c - 1
	Q = Fn5424(m, 1, 152)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		b = Q
		goto g
	}
u:
	m.StepsLeft = c
	return 0
i:
	j = u
	goto j
l:
	x = w
	goto m
n:
	z = d + 100
	goto o
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if an&64 != 0 {
		r = l1
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + 1
	r = l1
	goto c
b:
	f = h - e
	goto s
a:
	C = g + -5
	D = g + -4
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = 4
	F = C + E
	p = D + E
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = p
		goto w
	}
	I = F
	q = p
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	J = 1
	K = I + J
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aj != 0 {
		I = K
		q = q + J
		goto x
	}
	h = K
	goto b
r:
	k = l1 + 17
	if k&3 == 0 {
		g = k
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ag == 0 {
		h = k
		goto b
	}
	l = l1 + 18
	if l&3 == 0 {
		g = l
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah == 0 {
		h = l
		goto b
	}
	n = l1 + 19
	if n&3 == 0 {
		g = n
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai == 0 {
		h = n
		goto b
	}
	o = l1 + 20
	if o&3 != 0 {
		h = o
		goto b
	}
	g = o
	goto a
}
func Fn3161(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, D, p, q, E, F, g, G, H, I, J, K, L, N int32
	var r, c, h, O, P, i, s, Q, R, j, S, T, t, k, U, V int32
	var u, l, W, X, v, n, Y, Z, w, o, aa, ab, x, y, ac, e int32
	var f, z, A, ad, ae int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d&1 == 0 {
		p = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d)))
	p = D
d:
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		g = d
		goto e
	}
	m.StepsLeft = b - 1
	Fn3161(m, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = F
e:
	if g&1 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	I = Fn5415(m, H<<4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G+g))) = I
g:
	r = 0
	c = r
	h = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O <= h {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = P + c
	s = i + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q != 12 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if j&1 == 0 {
		t = j
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	T = *(*int32)(unsafe.Add(a, uint32(S+j)))
	t = T
j:
	k = t + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if U != 12 {
		u = k
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	u = V
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l&1 == 0 {
		v = l
		goto l
	}
	W = *(*int32)(unsafe.Add(a, _consts[47]))
	X = *(*int32)(unsafe.Add(a, uint32(W+l)))
	v = X
l:
	*(*int32)(unsafe.Add(a, uint32(v+c))) = u
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n&1 == 0 {
		w = n
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+n)))
	w = Z
m:
	*(*int32)(unsafe.Add(a, uint32(w+c+8))) = 12
b:
	c = c + 16
	h = h + 1
	goto h
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	L = Fn5415(m, K<<4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 == 0 {
		x = o
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, _consts[47]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+o)))
	x = ab
n:
	y = 4
	ac = *(*int32)(unsafe.Add(a, uint32(i+y)))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	f = x + c
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = z
	*(*int32)(unsafe.Add(a, uint32(f+y))) = ac
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if z&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A&128 == 0 {
		goto o
	}
	if A&15 != 8 {
		goto p
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
	goto b
p:
	m.StepsLeft = b - 1
	Fn5099(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, Z, C, aa, h, g, ab, d, ac, ad, i, ae, D, E, o, p int32
	var F, G, af, ag, H, j, I, k, J, ah, q, K, ai, r, s, t int32
	var u, v, aj, ak, L, al, c, am, an, ao, N, ap, e, O, P, Q int32
	var w, aq, ar, as, x, at, au, av, aw, R, ax, f, S, T, U, y int32
	var ay, az, aA, l, aB, z, V, W, X, aC, A, Y, aD, n, aE, aF int32
	var aG int64
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == B {
		goto i
	}
	C = 1
	m.StepsLeft = b - 1
	Fn3420(m, C, C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = 0
	r = h
	s = h
	t = B
	u = h
	v = h
e:
	m.StepsLeft = b - 1
	Fn3421(m, t, s, u, r, v)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if ak == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3249(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if an == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ao == 0 {
		x = c
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if N != 0 {
		w = N
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = ap
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if O != 0 {
		e = O
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if P == 0 {
		goto n
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P)+140)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = Q
n:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	w = e
l:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if aq != 0 {
		x = w
		goto f
	}
	m.StepsLeft = b - 1
	ar = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	x = ar
f:
	m.StepsLeft = b - 1
	at = Fn3246(m, x, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3245(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aw == 0 {
		l = c
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if R != 0 {
		y = R
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+128))
	f = ax
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if S != 0 {
		f = S
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if T == 0 {
		goto q
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(T)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = U
q:
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = f
	y = f
o:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if ay != 0 {
		l = y
		goto g
	}
	m.StepsLeft = b - 1
	az = Fn3243(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = az
g:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aB == 0 {
		goto b
	}
	z = l + 56
	V = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if V&65280 == 0 {
		n = z
		goto h
	}
	if V&255 != 10 {
		A = z
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	X = W + 8
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(W)+17)))
	if aC == 0 {
		n = X
		goto h
	}
	A = X
r:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	aD = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
	n = A
h:
	aG = *(*int64)(unsafe.Add(a, uint32(n)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l1))) = aG
	m.StepsLeft = b
	return
i:
	g = l0 + 48
	ab = 0
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac != 8 {
		q = d
		goto s
	}
	if d == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if i == d {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae&1 == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if D != 0 {
		goto u
	}
	J = 0
v:
	if J != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[50]))
	q = ah
s:
	K = 1
	if q != 0 {
		goto w
	}
	r = 18
	s = K
	t = 9
	u = ab
	v = g
	goto e
a:
	m.StepsLeft = b
	return
c:
	J = k
	goto v
t:
	H = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(j == d)
	if j == d {
		k = I
		goto c
	}
	if j != 0 {
		H = j
		goto x
	}
	k = I
	goto c
u:
	E = D + 1
	o = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = E + -1
	F = 0
	G = base.B2i32(p != F)
	if p == F {
		k = G
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+284))
	ag = *(*int32)(unsafe.Add(a, uint32(af+o)))
	if ag != d {
		E = p
		o = o + 4
		goto y
	}
	k = G
	goto c
w:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = 0
	s = K
	t = 3
	u = ai + 16
	v = g
	goto e
b:
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn3408(m, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, v, J, w, K, f, k, L, d, N, O, g, P, x, y int32
	var l, n, z, A, Q, R, B, h, C, i, D, S, o, E, T, p int32
	var q, r, s, t, U, V, W, X, Y, Z, e, aa, ab, ac, ad, ae int32
	var af, F, G, ag, ah, ai, u, aj, H, ak, al int32
	var j int64
	I = m.G0
	c = I - 32
	m.G0 = c
	v = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J == v {
		goto f
	}
	w = 1
	m.StepsLeft = b - 1
	Fn3420(m, w, w)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = 0
	p = f
	q = v
	r = f
	s = f
	t = f
d:
	m.StepsLeft = b - 1
	Fn3421(m, q, t, s, p, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	if W == V {
		goto g
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	Fn5351(m, Y, 8397675, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
f:
	k = l0 + 48
	L = 0
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 8 {
		o = d
		goto h
	}
	if d == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if g == d {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if P&1 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if x != 0 {
		goto j
	}
	D = 0
k:
	if D != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[50]))
	o = S
h:
	E = 1
	if o != 0 {
		goto l
	}
	p = 18
	q = 9
	r = k
	s = L
	t = E
	goto d
a:
	m.StepsLeft = b
	return
b:
	D = i
	goto k
i:
	B = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(h == d)
	if h == d {
		i = C
		goto b
	}
	if h != 0 {
		B = h
		goto m
	}
	i = C
	goto b
j:
	y = x + 1
	l = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = y + -1
	z = 0
	A = base.B2i32(n != z)
	if n == z {
		i = A
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+284))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	if R != d {
		y = n
		l = l + 4
		goto n
	}
	i = A
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = 0
	q = 3
	r = k
	s = T + 16
	t = E
	goto d
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if aa != 2 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ab == 0 {
		goto p
	}
o:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	Fn5351(m, ad, 8508503, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
p:
	af = *(*int32)(unsafe.Add(a, uint32(e)+184))
	F = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(af)+32)) = F
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	if G == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G)+180)) = F
q:
	ag = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = ag
	*(*int32)(unsafe.Add(a, _consts[53])) = e
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	if H&65280 == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
r:
	m.StepsLeft = b - 1
	Fn3275(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, Z, c, w, aa, k, l, ab, ac, x, ad, ae, af, ag, y, z int32
	var ah, ai, A, B, C, D, E, F, G, aj, ak, al, H, am, I, an int32
	var ao, J, ap, aq, d, h, K, n, o, ar, L, p, q, r, N, O int32
	var P, Q, R, s, t, e, as, at, au, S, T, u, v, U, V, av int32
	var aw, W, i, X, j, Y, f int32
	g = l2
	Z = m.G0
	c = Z - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(g)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w&-2 == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	D = k
	E = 1
	F = k
	G = k
l:
	m.StepsLeft = b - 1
	Fn3421(m, E, G, 0, D, F)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto h
	}
	K = 3
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n == h {
		f = K
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if o != ar {
		goto h
	}
	L = 16
	p = 0
	if o == p {
		s = p
		goto i
	}
	q = n + L
	r = h + L
	N = o
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if O != P {
		goto o
	}
	Q = 1
	R = N + -1
	if R != 0 {
		q = q + Q
		r = r + Q
		N = R
		goto n
	}
	s = p
i:
	if s == 0 {
		f = K
		goto b
	}
h:
	t = 2
	m.StepsLeft = b - 1
	e = Fn4822(m, h, 0, 128)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		f = t
		goto b
	}
	at = base.B2i32(d == e)
	if g&at != 0 {
		f = t
		goto b
	}
	if d == e {
		goto p
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if au&1 == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if S != 0 {
		goto r
	}
	Y = 0
s:
	if Y == 0 {
		f = t
		goto b
	}
p:
	f = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto d
j:
	if J&255 != 8 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	d = aq
	goto g
e:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	J = ao
	goto j
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		J = H
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	I = Fn4823(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if I != 0 {
		d = I
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if al == 0 {
		goto e
	}
	goto f
u:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ak)
	goto f
v:
	if g != 0 {
		goto f
	}
	goto e
k:
	l = l0 + 64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab != 6 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
x:
	if w == 2 {
		goto v
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch af + -2 {
	case 0:
		goto y
	case 1:
		goto u
	default:
	}
	y = 3
	z = l0 + 80
	m.StepsLeft = b - 1
	ah = Fn3443(m, z, c+11, y)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto t
	}
	A = 2
	B = z
	C = y
z:
	D = A
	E = 9
	F = B
	G = C
	goto l
a:
	m.StepsLeft = b
	return
w:
	x = 2
	m.StepsLeft = b - 1
	ad = Fn3453(m, l, c+12, x)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto x
	}
	A = 4
	B = l
	C = x
	goto z
y:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ag)
	goto e
o:
	s = O - P
	goto i
c:
	Y = j
	goto s
q:
	W = d
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(i == e)
	if i == e {
		j = X
		goto c
	}
	if i != 0 {
		W = i
		goto A
	}
	j = X
	goto c
r:
	T = S + 1
	u = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = T + -1
	U = 0
	V = base.B2i32(v != U)
	if v == U {
		j = V
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+284))
	aw = *(*int32)(unsafe.Add(a, uint32(av+u)))
	if aw != e {
		T = v
		u = u + 4
		goto B
	}
	j = V
	goto c
}
func Fn3330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, p, B, C, q, D, E, F, e, l, G, H, d, r int32
	var s, h, f, t, I, n, J, K, g, L, u, N, O, o, v, P int32
	var Q, i, R, j, w, k, S, x, y, T, U, V, W, X, Y, Z int32
	var aa int32
	_ = Z
	z = m.G0
	c = z - 16
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if A&2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	C = *(*int32)(unsafe.Add(a, uint32(B+p)))
	q = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	e = E
	l = D * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&2 == 0 {
		g = r
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto m
	}
	f = l0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = base.B2i32(f != 0)
	if f == s {
		n = t
		goto b
	}
	if f == 0 {
		n = t
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = I
	goto n
d:
	q = l1 + 28
	goto j
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	e = e + 24
	l = l + -24
	goto k
f:
	if g&4 == 0 {
		goto o
	}
	if g&512 != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == l0 {
		goto g
	}
	goto a
p:
	if n == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = K
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = J
	goto l
b:
	goto p
m:
	if h != l0 {
		goto q
	}
	n = 1
	goto b
g:
	u = g & 16
	if l2 == 0 {
		goto h
	}
	if u == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	o = N + O<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if v != 12 {
		j = o
		w = v
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	i = P
s:
	if i == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	j = i
	w = R
r:
	if w&255 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V != 11 {
		goto u
	}
	m.StepsLeft = b - 1
	W = Fn4814(m, c, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto i
	}
	if W != 0 {
		goto e
	}
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Z = Fn5228(m, Y, H, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto i
	}
	goto a
o:
	if g&512 != 0 {
		goto a
	}
	goto g
h:
	if l2 != 0 {
		goto a
	}
	if u != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = F + (Q+-32)&-16
	goto s
t:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if x&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y&128 == 0 {
		goto v
	}
	if y&15 != 8 {
		goto w
	}
v:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
	goto c
w:
	m.StepsLeft = b - 1
	Fn5099(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto c
	}
i:
	m.StepsLeft = b
	return
}
func Fn3579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, g, c, h, s, t, u, v, d, i, w, j, x, y, e, k int32
	var z, l, A, n, B, C, D, E, F, G, H, I, J, K, o, p int32
	var L, N, O, P, q, f int32
	var Q, R float64
	r = m.G0
	g = 32
	c = r - g
	m.G0 = c
	h = l0 & g
	if l0&16 == 0 {
		goto f
	}
	if h == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s != 6 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	u = Fn5176(m, t, c+28, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	switch u + -4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	m.StepsLeft = b - 1
	G = Fn3448(m, l1, c+16, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	R = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l1))) = R
b:
	f = 1
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
h:
	if l0&64 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	J = Fn3452(m, l1, c+12, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
l:
	o = 0
	p = 12
	if l0&p != p {
		f = o
		goto c
	}
	m.StepsLeft = b - 1
	L = Fn3441(m, l1, c+11, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if P != 0 {
		goto m
	}
	q = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto b
f:
	if h == 0 {
		goto h
	}
	goto k
g:
	n = 0
	m.StepsLeft = b - 1
	B = Fn3445(m, l1, c+28, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	l = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	if k&128 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	Q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l1))) = Q
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto e
	}
	if i&128 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
p:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
o:
	F = *(*int32)(unsafe.Add(a, _consts[30]))
	if F != 0 {
		f = n
		goto c
	}
	goto f
m:
	q = 3
	goto n
}
func Fn3824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, j, B, C, c, d, D, E, k, F, G, H, I, J, p int32
	var K, e, L, q, l, f, g, N, O, r, P, Q, s, R, S, t int32
	var T, U, V, h, W, u, n, i, X, Y, v, Z, aa, w, ab, ac int32
	var o, ad, x, ae, y, af, ag, ah int32
	var ai, aj int64
	_ = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if B != 12 {
		c = j
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	c = C
g:
	d = l0 + z
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if D == 0 {
		h = c
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 10 {
		e = c
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if F == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	I = Fn3636(m, c, d, 4, int32(uint32(H)>>31))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ad == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ah + 28
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W != 10 {
		n = d
		i = 0
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	n = u + 8
	i = u
i:
	aj = *(*int64)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(h))) = aj
	if i == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	v = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L != 10 {
		l = d
		f = 0
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	l = q + 8
	f = q
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(e))) = ai
	if f == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	r = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	t = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
h:
	p = k + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if K == 0 {
		h = p
		goto d
	}
	e = p
	goto e
b:
	m.StepsLeft = b
	return 0
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Q == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
	goto c
m:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aa == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	goto a
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, C, j, D, E, d, i, k, F, G, l, H, I, J int32
	var K, L, s, N, n, O, c, P, t, o, h, Q, R, u, S, T int32
	var v, U, e, p, V, W, q, w, X, g, Y, x, Z, aa, ab, ac int32
	var r, ad, y, ae, z, af, ag, ah int32
	var ai int64
	A = m.G0
	f = A - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 12 {
		d = j
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	d = E
g:
	i = l0 + B
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if F == k {
		c = d
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G != 10 {
		n = d
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	K = Fn3635(m, d, i, 4, int32(uint32(J)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
b:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + W
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if w&65280 == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
i:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ad == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ae + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return ah + 28
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P != 10 {
		o = i
		h = k
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	o = t + 8
	h = t
k:
	ai = *(*int64)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	if h == 0 {
		e = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	u = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = c
	goto b
e:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	c = n
	goto d
h:
	s = l + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if N == 0 {
		c = s
		goto d
	}
	n = s
	goto e
a:
	m.StepsLeft = b
	return 0
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		e = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
	e = c
	goto b
j:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aa&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, r, s, B, C, g, D, j, E, F, c, t, G, H, k int32
	var I, J, K, L, N, u, O, l, P, d, Q, R, i, n, S, v int32
	var T, h, o, U, V, p, w, W, f, X, x, Y, Z, aa, ab, q int32
	var ac, y, ad, z, ae, af, ag int32
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if B != 0 {
		g = s
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, r, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 11252440
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if E != 12 {
		c = j
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	c = F
h:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if G == t {
		d = c
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 10 {
		l = c
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if I == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	L = Fn3635(m, c, g, 8, int32(uint32(K)>>31), e+12)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = L
e:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + V
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if w&65280 == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ac == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ad + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return ag + 28
a:
	m.StepsLeft = b
	return 0
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 10 {
		i = g
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	i = R + 8
l:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 == 0 {
		h = d
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	h = d
	goto e
d:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	d = l
	goto c
i:
	u = k + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if O == 0 {
		d = u
		goto c
	}
	l = u
	goto d
k:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, i, u, v, q, w, j, x, y, z, A, B, k, C, D int32
	var E, f, g, F, l, G, h, r, H, I, J, K, L, N, O, n int32
	var P, Q, R, S, T, U, V, o, W, X, Y, Z, aa, s, ab, p int32
	var ac, d, ad, ae, af, e int32
	var ag int64
	t = m.G0
	c = t - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i&7296 == 0 {
		goto c
	}
	if i&128 == 0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if u&2 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3584(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 11252440
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if D != 10 {
		f = l2
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = E + 8
j:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if l&65280 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = l & 255
	if int32(uint32(h)>>(uint(r)%32))&1 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if h&29360128 == 0 {
		n = h
		goto g
	}
	if r != 8 {
		n = h
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ag
	m.StepsLeft = b - 1
	L = Fn3591(m, K, c+8, J)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = O
g:
	m.StepsLeft = b - 1
	P = Fn3578(m, n, c+16, int32(uint32(I)>>31), 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3581(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = 11252440
	goto b
f:
	if i&7168 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	if q != 0 {
		j = q
		goto l
	}
	m.StepsLeft = b - 1
	w = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	j = w
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x != j {
		goto m
	}
	k = 1
h:
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3589(m, l0, 8392373)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		e = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if y&8 == 0 {
		k = 0
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	m.StepsLeft = b - 1
	B = Fn3122(m, A, j)
	a = m.M
	b = m.StepsLeft
	k = B
	goto h
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = T & -3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if U == 0 {
		d = l1
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if V != 10 {
		p = l1
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if W == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.StepsLeft = b - 1
	Z = Fn3635(m, l1, c+16, 2, int32(uint32(Y)>>31), l3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Z
	goto b
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	e = d
	goto b
i:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
	d = p
	goto e
n:
	s = o + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if ab == 0 {
		d = s
		goto e
	}
	p = s
	goto i
}
func Fn3894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, n, D, f, E, F, g, G, H, h, I, o, J, p, K, L int32
	var N, O, c, q, i, P, Q, r, R, S, d, T, U, V, s, W int32
	var X, t, u, v, Y, j, w, Z, e, aa, x, ab, ac, k, ad, y int32
	var ae, z, af, ag, ah, l, ai, A, aj, B, ak, al, am int32
	var an int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E != 6 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	q = F
i:
	i = l0 + C
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if P != 10 {
		r = i
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = Q + 8
j:
	R = *(*int32)(unsafe.Add(a, uint32(n)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	m.StepsLeft = b - 1
	d = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, q, r, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	s = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t&65280 == 0 {
		e = d
		goto e
	}
	if t&255 != 10 {
		j = d
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = u + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if Y == 0 {
		e = v
		goto e
	}
	j = v
k:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
	e = j
e:
	an = *(*int64)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(x))) = an
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ad == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ae + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return am + 56
h:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g != 0 {
		c = g
		q = g
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if I == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	p = J + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, l, n, F, G, f, H, o, I, p, q, J, h, K, L int32
	var i, N, O, P, Q, R, S, c, r, T, U, s, V, W, t, X int32
	var Y, Z, u, aa, ab, d, v, w, x, ac, j, y, ad, g, ae, z int32
	var A, B, af, k, ag, C, ah, D, ai, aj, ak int32
	var al int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + E
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + l
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if F != 0 {
		f = n
		goto h
	}
	m.StepsLeft = b - 1
	Fn3627(m, l, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 11252440
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H + -8 {
	case 0:
		p = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, e, l0+Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto b
	}
	d = 11252440
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v&65280 == 0 {
		g = d
		goto e
	}
	if v&255 != 10 {
		j = d
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if ac == 0 {
		g = x
		goto e
	}
	j = x
l:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	g = j
e:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = al
	A = ae
	B = z
m:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = A
b:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ag == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ah + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ak + 56
a:
	m.StepsLeft = b
	return 0
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if T != 10 {
		s = f
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	s = U + 8
n:
	V = *(*int32)(unsafe.Add(a, uint32(q)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	t = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, r, s, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	u = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	if t == 0 {
		goto b
	}
	d = t
	goto k
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K != 6 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	r = L
	goto g
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if I != 8 {
		goto j
	}
	p = o + 8
	goto d
o:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i != 0 {
		c = i
		r = i
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O&6 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 0
	B = P
	goto m
}
func Fn3924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, e, f, g, l, v, w, d, x, y, h, z int32
	var A, B, C, D, E, F, G, H, I, J, i, n, K, j, L, N int32
	var O, P, Q, R, S, k, T, o, U, p, V, W, X, q, Y int32
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	if l1 != 0 {
		goto g
	}
	e = 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if g&6 == 0 {
		goto h
	}
	d = l3 + f
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	m.StepsLeft = b - 1
	h = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, 0, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[56])))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, h, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+32))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, l0, e, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	if h != c+16 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if I == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = l3 + J
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if n&65280 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
e:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if R&6 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	k = l3 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if T == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	p = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = X + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t != 0 {
		e = l1
		goto d
	}
	m.StepsLeft = b - 1
	Fn3619(m, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		e = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	if g == 8 {
		goto m
	}
	if g != 1 {
		d = 0
		goto b
	}
	d = f
	goto b
m:
	l = l3 + f
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v != 0 {
		d = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn3627(m, f, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 11252440
	goto b
i:
	m.StepsLeft = b - 1
	Fn4784(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if P == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+Q)+8)) = 1
	goto f
}
func Fn3940(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, h, p, y, z, c, i, q, A, B, j, C, D, g, E int32
	var r, k, s, F, G, H, I, d, t, J, K, L, N, O, e, P int32
	var l, Q, R, n, u, S, T, U, V, o, W, v, X, w, Y, Z int32
	var aa int32
	_ = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if h&6 == 0 {
		goto g
	}
	c = l0 + f
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(x)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = A + B
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	g = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, q, 2, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if r == 15 {
		goto i
	}
	if r != 10 {
		d = g
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	s = k + 8
	F = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if F == 0 {
		d = s
		goto e
	}
	m.StepsLeft = b - 1
	Fn3917(m, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = s
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + R
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if u&65280 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if U&6 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if W == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aa + 56
g:
	if h == 8 {
		goto j
	}
	if h != 1 {
		c = 0
		goto c
	}
	c = f
	goto c
j:
	p = l0 + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if y != 0 {
		c = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, f, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		c = 11252440
		goto c
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn3937(m, i, q, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3936(m, t, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = d
	goto f
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[56])))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = d
	goto f
}
func Fn4014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, k, v, w, l, x, c, y, z, A, n, o, e, B, C int32
	var D, E, F, G, H, I, J, K, L, d, N, f, O, p, P, q int32
	var Q, R, S, r, T, g, U, V, W, s, X, Y, h int32
	var i, Z, t float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + u
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 3 {
		v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 3
		m.StepsLeft = b
		return l1 + 28
	}
	if 3 < uint32(k) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if x == 1 {
		s = l
		goto d
	}
	h = l
e:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b - 1
	X = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	h = X
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -3 {
	case 0:
		goto b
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
p:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	if d == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 3
	g = l1 + 28
r:
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if U == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V
b:
	d = 1
	goto a
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto h
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d = base.B2i32(K != 0)
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if G == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = H
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = base.B2i32(D != 0)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 1 < uint32(o) {
		goto b
	}
	e = 0
	if o == e {
		d = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if B == 48 {
		d = e
		goto a
	}
	goto b
j:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(i, i) != 0 {
		t = i
		goto t
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	t = Z
t:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto p
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(z != 0)
	goto a
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = T
	goto r
s:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if W != 1 {
		h = g
		goto e
	}
	s = g
	goto d
}
func Fn4017(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, k, v, l, w, x, c, y, z, A, n, o, e, B, C int32
	var D, E, F, G, H, I, J, K, L, d, N, f, O, p, P, q int32
	var Q, R, S, r, T, g, U, V, W, s, X, Y, h int32
	var i, Z, t float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + u
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k != 3 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 3
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if w == 1 {
		s = l
		goto d
	}
	h = l
e:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b - 1
	X = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	h = X
	goto e
g:
	if !(3 < uint32(k)) {
		x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 2
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -3 {
	case 0:
		goto b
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
p:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	if d == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 3
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = T
r:
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if U == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V
b:
	d = 1
	goto a
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto h
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d = base.B2i32(K != 0)
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if G == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = H
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = base.B2i32(D != 0)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 1 < uint32(o) {
		goto b
	}
	e = 0
	if o == e {
		d = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if B == 48 {
		d = e
		goto a
	}
	goto b
j:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(i, i) != 0 {
		t = i
		goto t
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	t = Z
t:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto p
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(z != 0)
	goto a
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	g = l1 + 28
	goto r
s:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if W != 1 {
		h = g
		goto e
	}
	s = g
	goto d
}
func Fn4077(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, o, z, A, B, C, d, D, E, F, g, k, G, p, q int32
	var H, r, I, J, K, c, s, e, L, N, t, O, P, u, Q, h int32
	var l, R, S, v, w, T, n, x, U, i, V, j int32
	var W, X int64
	y = m.G0
	f = y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = l0 + 4
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3655(m, o, A, f+12, B+C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if d != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = E
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
f:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 12 < uint32(k) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if int32(uint32(G)>>(uint(k<<1)%32))&192 != 0 {
		goto c
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + Q
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
		S = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = S + 28
		goto a
	}
b:
	m.StepsLeft = b
	return 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + K
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s == 10 {
		goto i
	}
	if s != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
j:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	u = e
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	j = l1 + 28
	goto a
g:
	p = k + -1
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(p) < uint32(q) {
		r = p
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if H&64 == 0 {
		goto d
	}
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(g)+28))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+r<<4)+11)))
	if J&6 == 0 {
		goto d
	}
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	u = P
	goto k
h:
	if l&65280 == 0 {
		i = h
		goto e
	}
	if l&255 != 10 {
		n = h
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = v + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if T == 0 {
		i = w
		goto e
	}
	n = w
m:
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
	i = n
e:
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	j = l1 + 28
	goto a
}
func Fn4090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, i, s, f, t, u, v, w, x, j, y, k, z, A, B int32
	var C, D, g, E, F, G, H, I, J, l, K, n, L, N, o, O int32
	var P, Q, R, S, e, T, U, V, W, X int32
	var c, p, h, q float64
	_, _ = R, V
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch t + -1 {
	case 0:
		goto h
	case 1:
		e = 0
		goto b
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		o = f
		goto d
	default:
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	Fn4125(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if J == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	n = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X + 28
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	m.StepsLeft = b - 1
	V = Fn5242(m, U, e, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
d:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	R = Fn5226(m, P, Q, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	Fn3616(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	e = H
	goto b
k:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
e:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = g
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		e = g
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = g
	goto b
h:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[30]))
	if w == 0 {
		o = 11253836
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if x == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
i:
	e = 1
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	e = u
	goto b
a:
	m.StepsLeft = b
	return 0
m:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto n
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto o
	}
n:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), p)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	q = h
q:
	g = base.I32_trunc_sat_f64_u(q)
	goto e
o:
	g = base.I32_trunc_sat_f64_s(c)
	goto e
p:
	q = base.F64_add(base.F64_ceil(h), p)
	goto q
}
func Fn4153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, f, v, c, w, g, x, h, y, z, A, B, i, C int32
	var j, D, E, F, k, l, n, G, H, I, o, J, K, L, N, O int32
	var p, P, Q, q, R, S, T, U, V, W, X, r, Y, s, Z, e int32
	_ = D
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(f)+252))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[30]))
	if c == 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
f:
	if c == 0 {
		i = g
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, _consts[30]))
	i = B
h:
	if i != 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 16
	j = 0
	m.StepsLeft = b - 1
	D = Fn3405(m, j, j, 8438233, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+F)+8)) = 0
	e = 1
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
g:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n == k {
		o = l
		goto k
	}
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[30]))
	if H != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+64))
	o = I
k:
	J = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[30]))
	if N == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	p = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+X)+8)) = 0
	e = 1
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
m:
	r = -1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	s = l3 + Y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+Z)+12)) = r
	e = base.B2i32(K != 0)
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3232(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+U)+8)) = 0
	e = 1
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, g, B, C, h, D, E, d, o, p, F, G, H, c, I int32
	var J, K, q, L, N, r, s, t, O, i, u, P, f, Q, v, R int32
	var S, e, w, T, U, j, k, V, x, W, X, l, Y, y, Z, z int32
	var aa, ab, ac int32
	var ad, ae int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	o = C
g:
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	c = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, o, p, p, l0+F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	q = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+N {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&65280 == 0 {
		f = c
		goto d
	}
	if r&255 != 10 {
		i = c
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if O == 0 {
		f = t
		goto d
	}
	i = t
i:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	f = i
d:
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(v))) = ad
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Z + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ac + 28
f:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h != 0 {
		d = h
		o = h
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 1 {
		goto j
	}
	ae = *(*int64)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = w + -1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if x&65280 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	goto b
}
func Fn4228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, h, n, o, x, y, g, z, c, p, q, A, r, i int32
	var B, C, D, E, s, F, k, e, G, H, l, I, J, K, f, L int32
	var N, j, O, P, Q, R, S, t, T, U, u, V, W int32
	var X int64
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x != 0 {
		g = o
		goto h
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 11252440
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch p + -8 {
	case 0:
		r = h
		goto e
	case 1:
		goto d
	case 2:
		goto i
	default:
	}
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3875(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return W + 28
a:
	m.StepsLeft = b
	return 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	l = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, k, 2, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, k, 2, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f != c {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O != 1 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = X
	m.StepsLeft = b - 1
	Fn5410(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	u = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	s = Fn5123(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = s
	e = s
	goto f
e:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	k = C
	e = 0
	goto f
i:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if A != 8 {
		goto d
	}
	r = q + 8
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto b
j:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S != 15 {
		t = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
k:
	R = *(*int32)(unsafe.Add(a, _consts[30]))
	if R == 0 {
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4249(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, g, A, B, h, C, D, d, o, E, F, G, c, H, I int32
	var J, p, K, L, q, r, s, N, i, t, O, f, P, u, Q, R int32
	var e, v, S, T, j, k, U, w, V, W, l, X, x, Y, y, Z int32
	var aa, ab int32
	var ac, ad int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 6 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	o = B
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, o, 3, 0, l0+E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+L {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&65280 == 0 {
		f = c
		goto d
	}
	if q&255 != 10 {
		i = c
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if N == 0 {
		f = s
		goto d
	}
	i = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
	f = i
d:
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(u))) = ac
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 28
f:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != 0 {
		d = h
		o = h
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != 1 {
		goto j
	}
	ad = *(*int64)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = v + -1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if w&65280 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	goto b
}
func Fn4307(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, y, z, c, i, o, p, A, q, g, j, B, C, D int32
	var r, E, k, e, F, G, l, H, I, J, f, K, L, h, N, O int32
	var P, Q, R, s, S, T, t, U, V, n, W, u, X, v, Y, Z int32
	var aa int32
	var ab int64
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + z
	i = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch o + -8 {
	case 0:
		q = i
		goto e
	case 1:
		goto d
	case 2:
		goto i
	default:
	}
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if W == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	v = X + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aa + 28
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	m.StepsLeft = b - 1
	l = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, k, 5, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	f = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, k, 5, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f != c {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != 1 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(f))) = ab
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	t = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	r = Fn5123(m, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = r
	e = r
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	j = l0 + y
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if B != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = C
	e = 0
	goto g
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A != 8 {
		goto d
	}
	q = p + 8
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 15 {
		s = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	if Q == 0 {
		s = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, g, A, B, p, C, h, D, j, E, F, G, c, H, I int32
	var J, K, L, N, O, P, Q, R, q, S, k, T, U, r, V, d int32
	var W, X, s, l, i, Y, t, Z, aa, u, v, w, n, ab, o, ac int32
	var ad, f, x, ae, y int32
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = A + B
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != h {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(p+4)))
	d = D
a:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&16 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = X
	l = 776
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	t = i + Y + 3
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z == 1 {
		w = t
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+56))
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(u) < uint32(i) {
		goto h
	}
	v = i
i:
	w = aa + t - v
g:
	n = w << 4
	ab = *(*int32)(unsafe.Add(a, _consts[58]))
	o = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(n) <= uint32(ab-o) {
		goto j
	}
	m.StepsLeft = b - 1
	ac = Fn3574(m, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	f = ac
	x = l | 262144
k:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	y = l1 + 28
l:
	m.G0 = e + 16
	m.StepsLeft = b
	return y
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e+12, E, j+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if c != 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[30]))
	if I != 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn3612(m, J, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = N
	goto l
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if O&12 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != g {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Q + R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = h
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S != 2 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 == 0 {
		r = k
		goto o
	}
	T = *(*int32)(unsafe.Add(a, _consts[47]))
	U = *(*int32)(unsafe.Add(a, uint32(T+k)))
	r = U
o:
	if r != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	s = h
	l = 0
	goto f
h:
	v = u
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[59])) = o + n
	f = o
	x = l
	goto k
}
func Fn4367(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, f, K, d, c, t, L, N, O, P, Q, R, S, T, U, V int32
	var W, n, X, Y, u, Z, aa, ab, v, w, g, ac, x, y, o, p int32
	var z, A, ad, ae, B, h, C, i, D, af, q, j, k, ag, E, ah int32
	var ai, F, G, H, r, aj, s, ak, al, e, I, am, an, ao, l int32
	J = m.G0
	f = J - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if c != 0 {
		goto h
	}
	t = 0
	m.StepsLeft = b - 1
	Fn5351(m, t, 8436915, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = N
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return l
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if O != 8 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == R {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&4 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8562545, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = V
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 == 0 {
		u = n
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[47]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+n)))
	u = Y
i:
	if u != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&16 != 0 {
		q = d
		j = 0
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ab != 8 {
		goto g
	}
	v = 776
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if g != d {
		goto j
	}
	q = w
	j = v
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = k + ag + 3
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah == 1 {
		H = E
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(F) < uint32(k) {
		goto l
	}
	G = k
m:
	H = ai + E - G
k:
	r = H << 4
	aj = *(*int32)(unsafe.Add(a, _consts[58]))
	s = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(r) <= uint32(aj-s) {
		goto n
	}
	m.StepsLeft = b - 1
	ak = Fn3574(m, r)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
	I = j | 262144
o:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	l = l1 + 28
	goto c
g:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ao
	goto c
j:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ac&1 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if x != 0 {
		goto q
	}
	D = 0
r:
	if D == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = af
	j = v
	goto f
b:
	D = i
	goto r
p:
	B = g
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(h == d)
	if h == d {
		i = C
		goto b
	}
	if h != 0 {
		B = h
		goto s
	}
	i = C
	goto b
q:
	y = x + 1
	o = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = y + -1
	z = 0
	A = base.B2i32(p != z)
	if p == z {
		i = A
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+284))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+o)))
	if ae != d {
		y = p
		o = o + 4
		goto t
	}
	i = A
	goto b
l:
	G = F
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[59])) = s + r
	e = s
	I = j
	goto o
}
func Fn4409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, e, A, B, C, D, j, k, l, E, F, G, H, n int32
	var h, I, J, d, K, L, N, O, P, o, p, Q, R, i, S, q int32
	var T, U, V, W, X, Y, r, Z, aa, ab, s, t, ac, u, v, w int32
	var ad, ae, af, ag, x, f, ah, ai, aj, g int32
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch A + -6 {
	case 0:
		goto g
	default:
		h = e
	case 4:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 0 {
		d = h
		goto j
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = 11252440
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L < 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8504084, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + P
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	p = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	if Q == p {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = R
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = k + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if E != 6 {
		h = l
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	g = l1 + 28
	goto c
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	g = l1 + 28
	goto c
a:
	m.StepsLeft = b
	return 0
b:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aj + 28
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[30]))
	if ab != 0 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 10 {
		u = d
		v = s
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	v = ac
m:
	w = v & 255
	switch w {
	case 0:
		x = 8464064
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
	ag = Fn3416(m, w)
	a = m.M
	b = m.StepsLeft
	f = ag
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8458756, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	goto b
k:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if q&65280 == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
q:
	m.StepsLeft = b - 1
	U = Fn3452(m, c+8, c+28, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
f:
	f = x
	goto d
o:
	x = 8477836
	goto f
n:
	f = 8481809
	goto d
p:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f = af + 16
	goto d
}
func Fn4428(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, e, z, d, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, k, l, P, n, g, o, Q, R, S, T, h, p, U, c int32
	var V, i, W, q, X, r, Y, Z, aa, s, ab, f, ac, ad, t, ae int32
	var u, v, af, ag, ah, w, j, ai, aj, ak, al, am, an, x int32
	_ = ah
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch A + -6 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	case 4:
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k != 10 {
		n = d
		g = k
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	g = P
m:
	o = g & 255
	if o != 0 {
		goto n
	}
	h = 8464064
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	p = 0
	m.StepsLeft = b - 1
	Fn5351(m, p, 8489454, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = p
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if W == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	r = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	aa = *(*int32)(unsafe.Add(a, _consts[30]))
	if aa == 0 {
		goto o
	}
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ab&4 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ac&64 != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	t = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 11253396 {
		goto p
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = v
	*(*int32)(unsafe.Add(a, _consts[60])) = v
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ag&4 == 0 {
		goto q
	}
	ah = 312
	w = *(*int32)(unsafe.Add(a, _consts[61]))
	j = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, _consts[59])) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, _consts[58])) = aj
	*(*int32)(unsafe.Add(a, _consts[61])) = j
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = al
r:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
l:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	d = O + 8
	goto h
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	L = Fn4427(m, J, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = L
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	H = Fn4430(m, F, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = Fn4429(m, B, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = D
		goto b
	}
a:
	m.StepsLeft = b
	return 0
n:
	if o == 8 {
		Q = *(*int32)(unsafe.Add(a, uint32(n)))
		R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
		S = *(*int32)(unsafe.Add(a, uint32(R)+4))
		h = S + 16
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn3416(m, g&255)
	a = m.M
	b = m.StepsLeft
	h = T
	goto c
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = an + 28
	goto r
p:
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
q:
	*(*int32)(unsafe.Add(a, _consts[59])) = c
	goto e
}
func Fn4430(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, H, r, I, J, s, i, K, t, L, j, u, v, N, w int32
	var k, O, P, x, Q, R, S, T, d, l, g, y, n, U, V, z int32
	var W, A, X, e, o, Y, B, Z, C, D, E, p, aa, f, q, ab int32
	var h, F int32
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if r == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	I = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+8, b+12, b+4, 0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if K&64 == 0 {
		goto e
	}
	t = i + -48
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 0 {
		goto f
	}
	u = 37748736
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if j != 0 {
		goto h
	}
	w = s
i:
	d = v
	l = w
	g = u | N&8388608
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 2 {
		e = d
		o = y
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 == 0 {
		z = n
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[47]))
	V = *(*int32)(unsafe.Add(a, uint32(U+n)))
	z = V
j:
	if z != 0 {
		e = d
		o = 2
		goto d
	}
	m.StepsLeft = c - 1
	Fn3646(m, d)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	e = A
	o = X
d:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	B = l1 + Y + 3
	if o&255 == 1 {
		E = B
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+56))
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(C) < uint32(l1) {
		goto l
	}
	D = l1
m:
	E = Z + B - D
k:
	p = E << 4
	aa = *(*int32)(unsafe.Add(a, _consts[58]))
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(p) <= uint32(aa-f) {
		goto n
	}
	m.StepsLeft = c - 1
	q = Fn3574(m, p)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = g | 262144
	h = q
o:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	F = h
p:
	m.G0 = b + 16
	m.StepsLeft = c
	return F
q:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = S
	l = T
	g = 35652360
	goto c
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 16
	x = 0
	m.StepsLeft = c - 1
	Fn5351(m, x, 8489420, b)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		F = x
		goto p
	}
a:
	m.StepsLeft = c
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto q
	}
	d = i
	l = s
	g = 33554432
	goto c
f:
	u = 37749512
	goto g
h:
	w = j
	goto i
l:
	D = C
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[59])) = f + p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	h = f
	goto o
}
func Fn4442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, d, u, v, w, i, x, y, z, A, B, j int32
	var k, l, C, f, n, D, e, E, F, G, H, I, J, K, L, N int32
	var O, g, o, P, h, Q, R, S, T, U, V, p, W, X, Y, Z int32
	var aa int32
	_, _, _ = I, K, T
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	d = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	if v == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+B)+8)) = 1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j&65280 == 0 {
		e = d
		goto e
	}
	if j&255 != 10 {
		f = d
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = k + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if C == 0 {
		e = l
		goto e
	}
	f = l
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	e = f
e:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if H&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	I = Fn5175(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = l4 + O
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if o&65280 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = V + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != c+16 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
j:
	m.StepsLeft = b - 1
	K = Fn5177(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, g, o, p, A, e, q, B, f, r, C, s, h, D int32
	var E, i, F, G, H, I, d, j, J, K, k, L, N, O, P, Q int32
	var R, S, T, U, t, V, W, l, X, u, Y, v, Z, aa, ab, n int32
	var ac, w, ad, x, ae, af, ag int32
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o != 12 {
		e = g
		q = o
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = A
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + B
	switch q&255 + -8 {
	case 0:
		s = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn3875(m, e, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Y + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ac == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ag + 28
g:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+36))
	m.StepsLeft = b - 1
	k = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 15 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	t = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D != 6 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = E
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if C != 8 {
		goto j
	}
	s = r + 8
	goto d
m:
	m.StepsLeft = b - 1
	i = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i != 0 {
		d = i
		j = i
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G&6 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn4442(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4003(m, k, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, g, o, p, A, e, q, B, f, r, C, s, h, D int32
	var E, i, F, G, H, d, j, I, J, k, K, L, N, O, P, Q int32
	var R, S, t, T, U, l, V, u, W, v, X, Y, Z, n, aa, w int32
	var ab, x, ac, ad, ae int32
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o != 12 {
		e = g
		q = o
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = A
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + B
	switch q&255 + -8 {
	case 0:
		s = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn3875(m, e, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if V == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aa == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ab + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ae + 28
g:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	k = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L != 15 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	t = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D != 6 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = E
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if C != 8 {
		goto j
	}
	s = r + 8
	goto d
m:
	m.StepsLeft = b - 1
	i = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i != 0 {
		d = i
		j = i
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn4452(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4005(m, k, O, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, f, D, k, E, l, g, F, G, H, I, h, J, d, n int32
	var o, K, p, L, N, O, P, e, Q, R, q, S, c, T, i, U int32
	var r, V, s, W, X, Y, j, Z, t, aa, u, ab, ac, ad, ae, v int32
	var af, w, x, ag, y, ah, z, A, ai, aj int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch D + -8 {
	case 0:
		l = f
		goto c
	default:
	case 2:
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = I & 1
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if U == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	s = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
e:
	ad = *(*int32)(unsafe.Add(a, _consts[30]))
	if ad == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ae
f:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = K & 1
	L = *(*int32)(unsafe.Add(a, uint32(o)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, n, p, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = O ^ p
	if d == 0 {
		c = e
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		c = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	q = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = e
	goto a
k:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if h == 0 {
		c = 0
		goto a
	}
	d = h
	n = h
	goto f
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = H & 1
	goto a
c:
	g = l0 + B
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F != 6 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	n = G
	goto f
i:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if E != 8 {
		goto l
	}
	l = k + 8
	goto c
b:
	m.StepsLeft = b
	return 0
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 18 {
		goto m
	}
	if v == 34 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	w = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = w
	m.StepsLeft = b
	return l1 + 28
g:
	m.StepsLeft = b - 1
	ai = Fn3659(m, l0, A)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = b
	return ai
h:
	m.StepsLeft = b
	return z
n:
	if c != 0 {
		goto q
	}
	m.StepsLeft = b
	return l1 + 56
m:
	if c == 0 {
		goto r
	}
	m.StepsLeft = b
	return l1 + 56
o:
	w = 3
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ag != 1 {
		z = x
		goto h
	}
	A = x
	goto g
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if ah == 1 {
		A = y
		goto g
	}
	z = y
	goto h
}
func Fn4533(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, s, t, u, v, w, j, d, g, x, y, e, z, A, B, C int32
	var f, k, h, i, D, l, E, F, G, n, H, o, I, J, p, K int32
	var q, L, N, r int32
	var O, P int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if s&2 == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	t = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c
	return t
c:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if y&16 == 0 {
		goto d
	}
	if g == 10 {
		goto e
	}
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
f:
	m.StepsLeft = c - 1
	e = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	p = e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J
	goto g
d:
	if g != 0 {
		f = d
		k = g
		goto j
	}
	m.StepsLeft = c - 1
	Fn3627(m, j, l0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	f = 11252440
	k = C
j:
	if k&255 != 10 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if l&65280 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	goto b
k:
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if G == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto i
}
func Fn4536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, f, o, x, y, z, i, d, j, l, A, p, B, C, g int32
	var q, r, s, D, n, t, E, k, F, G, e, H, I, u, J, K int32
	var v, L, N, w, O, P, Q, R int32
	var S, T, U int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if f&6 == 0 {
		goto f
	}
	i = f
	d = l0 + h
c:
	if i&3 == 0 {
		goto g
	}
	j = d
h:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B != 1 {
		goto a
	}
	if p&65280 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
a:
	w = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = *(*int32)(unsafe.Add(a, _consts[63]))
	if w != O {
		goto i
	}
	m.StepsLeft = b - 1
	Fn389(m, w, c+88)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[38])) = Q
	m.StepsLeft = b - 1
	Fn3236(m, c, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G != 10 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int64)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = T
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	u = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q&65280 == 0 {
		k = g
		goto e
	}
	if q&255 != 10 {
		n = g
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = r + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if D == 0 {
		k = s
		goto e
	}
	n = s
m:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	k = n
e:
	S = *(*int64)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = S
	goto a
g:
	if i&255 != 8 {
		goto j
	}
	g = d
	goto d
f:
	if f == 8 {
		goto n
	}
	if f != 1 {
		i = f
		d = 0
		goto c
	}
	j = h
	goto h
n:
	o = l0 + h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x != 0 {
		g = o
		goto d
	}
	m.StepsLeft = b - 1
	Fn4129(m, h, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		i = z
		d = 11252440
		goto c
	}
b:
	m.StepsLeft = b
	return 0
k:
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = U
	goto a
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if K == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
	goto a
}
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, r, s, t, h, i, u, v, e, w, x, y, j, k int32
	var z, A, l, n, f, g, B, C, D, o, E, F, p, G, H int32
	_ = B
	q = m.G0
	c = q - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&33554431 == 0 {
		goto a
	}
	if d&16384 == 0 {
		goto d
	}
	if l0 == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r != 1 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 1 {
		goto f
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	if t != 0 {
		goto g
	}
	h = 8452849
h:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	i = 64
	m.StepsLeft = b - 1
	Fn5345(m, i, 8479308, c+i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8562225, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = *(*int32)(unsafe.Add(a, _consts[64]))
	if F != 0 {
		goto k
	}
	p = 8452849
l:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8450177, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	if D != 0 {
		goto m
	}
	o = 8452849
n:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8562319, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	if d&131072 != 0 {
		goto j
	}
	if l0 != 0 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[64]))
	if v != 0 {
		goto o
	}
	e = 8452849
p:
	if d&2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8479266, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = 8496501
	goto h
b:
	m.StepsLeft = b
	return
c:
	if l0 == 0 {
		goto q
	}
	if d&114687 == 1022 {
		goto a
	}
q:
	if l0 == 0 {
		goto r
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x != 1 {
		goto s
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if int32(uint32(d)>>(uint(y)%32))&1 != 0 {
		goto a
	}
s:
	j = 0
	m.StepsLeft = b - 1
	k = Fn4918(m, j, 124, l0, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 1 {
		goto a
	}
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	f = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	goto a
o:
	e = 8496501
	goto p
r:
	g = 0
	m.StepsLeft = b - 1
	B = Fn4918(m, g, 124, g, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
m:
	o = 8496501
	goto n
k:
	p = 8496501
	goto l
}
func Fn5006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, f, x, R, S, ax, T, ay, az, aA, o, G, U, aB, V, aC int32
	var aD, aE, y, W, X, aF, Y, aG, z, Z, aH, aI, aJ, aK, aL, aM int32
	var p, c, aN, aa, H, aO, A, ab, ac, aP, ad, aQ, aR, aS, q, I int32
	var ae, aT, af, aU, aV, aW, B, ag, ah, aX, ai, aY, C, aZ, a0, a1 int32
	var J, i, g, aj, a2, r, ak, al, s, a3, t, am, an, u, a4, v int32
	var ao, ap, w, a5, aq, h, d, e, a6, D, K, a7, ar, as, at, L int32
	var N, E, j, k, F, au, a8, av, O, P, Q, a9, ba, bb, bc, bd int32
	var l, be, bf, bg, bh, bi, n int32
	aw = m.G0
	f = aw - 48
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, _consts[31]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+256))
	ax = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if x != ax {
		o = x
		G = R
		goto j
	}
	T = 16
	m.StepsLeft = b - 1
	ay = Fn5150(m, l0+T, x, S+T, x)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto r
	}
	z = 1
g:
	if z == 0 {
		goto s
	}
	switch l1 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aJ&64 != 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK + 1
h:
	n = l0
c:
	m.G0 = f + 48
	m.StepsLeft = b
	return n
s:
	switch l1 {
	case 0:
		goto v
	default:
	case 2:
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[66]))
	if J == 0 {
		goto e
	}
	i = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = 0
	if i&3 == aj {
		goto k
	}
	if g == 0 {
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a2 != 92 {
		goto w
	}
	j = i
	k = g
d:
	F = j
	au = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a8 != 92 {
		goto y
	}
	O = F
z:
	if O == 0 {
		goto A
	}
	P = O - i
	m.StepsLeft = b - 1
	Q = Fn5195(m, J, i, P)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bc = Fn4998(m, Q+16, ba, i+P+1, bb+(P^-1))
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	n = bc
	goto c
j:
	U = *(*int32)(unsafe.Add(a, uint32(G)+260))
	aB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if o != aB {
		y = o
		W = G
		goto l
	}
	V = 16
	m.StepsLeft = b - 1
	aC = Fn5150(m, l0+V, o, U+V, o)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto B
	}
	z = 2
	goto g
r:
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = aA
	G = az
	goto j
l:
	X = *(*int32)(unsafe.Add(a, uint32(W)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if y != aF {
		goto m
	}
	Y = 16
	m.StepsLeft = b - 1
	aG = Fn5150(m, l0+Y, y, X+Y, y)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto m
	}
	z = 3
	goto g
B:
	aD = *(*int32)(unsafe.Add(a, _consts[31]))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = aE
	W = aD
	goto l
m:
	z = 0
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l0 + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487159, f+32)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = 16
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l0 + Z
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487199, f+Z)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	bh = Fn4951(m, l0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	n = bh
	goto c
v:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aL != 92 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = aM + -1
	m.StepsLeft = b - 1
	c = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	H = c + 16
	if p == aa {
		goto D
	}
	base.MemoryCopy(m, H, l0+17, p)
D:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(H+p))) = uint8(aO)
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, _consts[31]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+256))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if A != aP {
		q = A
		I = ab
		goto n
	}
	ad = 16
	m.StepsLeft = b - 1
	aQ = Fn5150(m, c+ad, A, ac+ad, A)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto E
	}
	C = 1
i:
	if C == 0 {
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487199, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a0&64 != 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1 + 1
	goto h
n:
	ae = *(*int32)(unsafe.Add(a, uint32(I)+260))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if q != aT {
		B = q
		ag = I
		goto o
	}
	af = 16
	m.StepsLeft = b - 1
	aU = Fn5150(m, c+af, q, ae+af, q)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto F
	}
	C = 2
	goto i
E:
	aR = *(*int32)(unsafe.Add(a, _consts[31]))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = aS
	I = aR
	goto n
o:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if B != aX {
		goto p
	}
	ai = 16
	m.StepsLeft = b - 1
	aY = Fn5150(m, c+ai, B, ah+ai, B)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto p
	}
	C = 3
	goto i
F:
	aV = *(*int32)(unsafe.Add(a, _consts[31]))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = aW
	ag = aV
	goto o
p:
	C = 0
	goto i
A:
	m.StepsLeft = b - 1
	l = Fn5197(m, J, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bf&64 != 0 {
		n = l
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bg + 1
	n = l
	goto c
f:
	O = 0
	goto z
b:
	if h == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 == 92 {
		N = d
		E = e
		goto q
	}
	if uint32(e) < 4 {
		N = d
		E = e
		goto q
	}
	D = d
	K = e
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = a7 ^ 1549556828
	as = -2139062144
	if (16843008-ar|ar)&as != as {
		j = D
		k = K
		goto d
	}
	at = D + 4
	L = K + -4
	if 3 < uint32(L) {
		D = at
		K = L
		goto G
	}
	N = at
	E = L
q:
	if E == 0 {
		goto f
	}
	j = N
	k = E
	goto d
k:
	h = base.B2i32(g != aj)
	d = i
	e = g
	goto b
w:
	r = g + -1
	ak = 0
	al = base.B2i32(r != ak)
	s = l0 + 17
	if s&3 == ak {
		h = al
		d = s
		e = r
		goto b
	}
	if r == 0 {
		h = al
		d = s
		e = r
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a3 == 92 {
		j = s
		k = r
		goto d
	}
	t = g + -2
	am = 0
	an = base.B2i32(t != am)
	u = l0 + 18
	if u&3 == am {
		h = an
		d = u
		e = t
		goto b
	}
	if t == 0 {
		h = an
		d = u
		e = t
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a4 == 92 {
		j = u
		k = t
		goto d
	}
	v = g + -3
	ao = 0
	ap = base.B2i32(v != ao)
	w = l0 + 19
	if w&3 == ao {
		h = ap
		d = w
		e = v
		goto b
	}
	if v == 0 {
		h = ap
		d = w
		e = v
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a5 == 92 {
		j = w
		k = v
		goto d
	}
	aq = g + -4
	h = base.B2i32(aq != 0)
	d = l0 + 20
	e = aq
	goto b
y:
	av = au + -1
	if av != 0 {
		F = F + 1
		au = av
		goto x
	}
	goto f
	goto f
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, h, P, Q, R, i, j, x, k, S, l, T, y, U, e, V int32
	var W, X, Y, c, z, A, Z, f, aa, ab, ac, ad, d, n, ae, B int32
	var o, p, q, C, D, E, F, G, r, s, af, ag, H, ah, ai, aj int32
	var I, ak, t, al, u, am, an, ao, v, ap, w, J, aq, K, ar, g int32
	var L, as, at, N, au, av, aw, ax, ay int32
	_, _ = au, aw
	O = m.G0
	h = O - 32
	m.G0 = h
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if P != 256 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if R != 64 {
		goto b
	}
	i = l2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	x = 1
	if uint32(j+-512) < 4 {
		k = x
		goto e
	}
	if j == 256 {
		k = x
		goto e
	}
	k = 0
e:
	if k == 0 {
		goto n
	}
	if j&65535 == 256 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = S
	goto m
d:
	m.G0 = h + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn4960(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if T != 64 {
		goto b
	}
	y = l + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if U != 6 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if V&64 != 0 {
		c = e
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	c = e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = z + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if Z != 6 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aa&64 != 0 {
		d = f
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
	d = f
h:
	if c != d {
		goto q
	}
	s = 1
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ai&64 != 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
k:
	if s == 0 {
		goto b
	}
	t = 0
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if al != 256 {
		g = t
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if am != 64 {
		g = t
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if an != 6 {
		g = t
		goto c
	}
	ao = 0
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	w = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if v != w {
		goto r
	}
	L = 1
s:
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	as = Fn4962(m, h+8, l1, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != -1 {
		goto t
	}
	N = 0
	m.StepsLeft = b - 1
	au = Fn4969(m, l0, l1, N, N)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
n:
	if j&65535 != 256 {
		goto b
	}
	goto f
o:
	m.StepsLeft = b - 1
	X = Fn5123(m, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		c = X
		goto g
	}
a:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	ac = Fn5123(m, A)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto h
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != ae {
		s = 0
		goto i
	}
	B = 16
	o = 0
	if n == o {
		r = o
		goto l
	}
	p = c + B
	q = d + B
	C = n
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D != E {
		goto v
	}
	F = 1
	G = C + -1
	if G != 0 {
		p = p + F
		q = q + F
		C = G
		goto u
	}
	r = o
l:
	s = base.B2i32(r == 0)
	goto i
v:
	r = D - E
	goto l
c:
	L = g
	goto s
r:
	J = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if J != aq {
		g = ao
		goto c
	}
	K = 16
	m.StepsLeft = b - 1
	ar = Fn7207(m, v+K, w+K, J)
	a = m.M
	b = m.StepsLeft
	g = base.B2i32(ar == 0)
	goto c
t:
	m.StepsLeft = b - 1
	aw = Fn4976(m, l0, 31, h+8, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5073(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, w, x, y, z, A, d, k, l, n, B, e, o, p int32
	var f, C, D, E, g, F, q, G, H, I, h, J, K, r, L, N int32
	var i, O, P, Q, j, R, c, S, s, T, U, V int32
	_, _, _, _, _ = z, J, N, Q, U
	t = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if t != 1 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if u&1 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 100 {
		goto h
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[72]))
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(d) <= uint32(A) {
		e = d
		goto e
	}
	if uint32(d) < 10002 {
		goto c
	}
	k = d + -10000
	l = 10001
	if uint32(l) < uint32(k) {
		goto i
	}
	n = l
j:
	g = n
f:
	*(*int32)(unsafe.Add(a, _consts[75])) = g
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = F + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5094(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
b:
	I = 0
	h = *(*int32)(unsafe.Add(a, _consts[68]))
	if h == I {
		goto l
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[71]))
	r = 2
	L = *(*int32)(unsafe.Add(a, uint32(K+h<<(uint(r)%32))))
	*(*int32)(unsafe.Add(a, _consts[68])) = int32(uint32(L) >> (uint(r) % 32))
	c = h
g:
	S = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(S+c<<2))) = l0
	if uint32(c) < 524288 {
		s = c
		goto m
	}
	s = c&524287 | 524288
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s<<10 | T&1023 + -1073741824
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = V + 1
	goto d
e:
	if 999999999 < uint32(e) {
		goto c
	}
	o = 999990000
	if uint32(e) < uint32(o) {
		goto n
	}
	p = o
o:
	f = p + 10000
	C = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(f) <= uint32(C) {
		g = f
		goto f
	}
	m.StepsLeft = b - 1
	Fn5074(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(E) < uint32(f) {
		goto c
	}
	g = f
	goto f
h:
	B = *(*int32)(unsafe.Add(a, _consts[75]))
	e = B
	goto e
a:
	m.StepsLeft = b
	return
i:
	n = k
	goto j
n:
	p = e
	goto o
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1023 < uint32(H) {
		goto d
	}
	goto b
l:
	N = 0
	i = *(*int32)(unsafe.Add(a, _consts[69]))
	O = *(*int32)(unsafe.Add(a, _consts[70]))
	if i != O {
		*(*int32)(unsafe.Add(a, _consts[69])) = i + 1
		c = i
		goto g
	}
	m.StepsLeft = b - 1
	Fn5074(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	if j == R {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = j + 1
	c = j
	goto g
}
func Fn5136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, d, L, N, b, O, P, e, Q, R, q, r, i, s, S, j int32
	var t, u, T, v, n, o, U, V, W, w, X, Y, Z, aa, ab, x int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, y, f, g, an, ao int32
	var z, A, k, B, ap, l, C, D, aq, E, p, F, ar, as, at, au int32
	var av, h int32
	var G, aw, ax, H, I, ay, az, J float64
	var aA, aB, aC int64
	K = m.G0
	d = K - 48
	m.G0 = d
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L != 10 {
		b = l1
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = N + 8
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O != 10 {
		e = l2
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = P + 8
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	q = Q<<4&240 | R
	switch q + -68 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	switch q + -84 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		n = 2
	}
h:
	o = n
v:
	switch o {
	case 0:
		h = o
		goto d
	case 1:
		goto i
	default:
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U != 8 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	w = *(*int32)(unsafe.Add(a, uint32(W)+92))
	if w == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	X = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, b, e)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto e
	}
k:
	h = 0
d:
	m.G0 = d + 48
	m.StepsLeft = c
	return h
i:
	if l0 == b {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
w:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = c - 1
	Fn5351(m, au, 8448423, at)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = -1
	goto d
f:
	o = 1
	goto v
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	n = 0
	goto h
b:
	v = 5
	goto l
s:
	H = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(H, float64(0)) != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(T), H)
	goto b
t:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 0 {
		goto f
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(ax, base.F64_convert_i32_s(u))
	goto b
u:
	G = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(G, float64(0)) != 0 {
		goto f
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(aw, G)
	goto b
r:
	r = 1
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	switch i + r {
	case 0:
		goto x
	case 1:
		n = r
		goto h
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	j = S
y:
	t = base.I32_div_s(j, i)
	if j-t*i != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	v = 4
	goto l
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != -2147483648 {
		j = s
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto b
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(j), base.F64_convert_i32_s(i))
	goto b
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae&254 != 4 {
		goto A
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA
B:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai&254 != 4 {
		goto C
	}
	aB = *(*int64)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(d))) = aB
D:
	f = d + 32
	g = d + 16
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	z = an<<4&240 | ao
	switch z + -68 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	switch z + -84 {
	case 0:
		goto G
	case 1:
		goto H
	default:
		p = 2
	}
m:
	F = p
I:
	if F != 0 {
		goto i
	}
	if l0 != b {
		goto J
	}
	m.StepsLeft = c - 1
	Fn5095(m, l0)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
J:
	as = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	aC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto k
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z != 8 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	if x == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ac = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 4, l0, b, e)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto k
	}
	goto e
a:
	m.StepsLeft = c
	return 0
n:
	m.StepsLeft = c - 1
	Fn5128(m, 8556314, b, e)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = -1
	if l0 == b {
		h = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = y
	goto d
A:
	m.StepsLeft = c - 1
	ag = Fn5127(m, b, d+16)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto n
	}
	goto B
C:
	m.StepsLeft = c - 1
	ak = Fn5127(m, e, d)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		goto D
	}
	goto n
g:
	F = 1
	goto I
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	p = 0
	goto m
c:
	E = 5
	goto o
F:
	J = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(J, float64(0)) != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(base.F64_convert_i32_s(aq), J)
	goto c
G:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == 0 {
		goto g
	}
	az = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(az, base.F64_convert_i32_s(D))
	goto c
H:
	I = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(I, float64(0)) != 0 {
		goto g
	}
	ay = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(ay, I)
	goto c
E:
	A = 1
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	switch k + A {
	case 0:
		goto K
	case 1:
		p = A
		goto m
	default:
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	l = ap
L:
	C = base.I32_div_s(l, k)
	if l-C*k != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	E = 4
	goto o
K:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B != -2147483648 {
		l = B
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 4746794007248502784
	goto c
M:
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_div(base.F64_convert_i32_s(l), base.F64_convert_i32_s(k))
	goto c
}
func Fn5159(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, H, b, l, I, J, t, f, K, L, u, N, v, n, O, o int32
	var d, P, Q, R, w, x, y, z, g, A, h, S, B, C, D, p int32
	var E, e int32
	var F int64
	var q, T, U, V, i, r, j, k, G float64
	_ = P
	s = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	l = l0 + 16
	I = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < I {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = 0
	m.StepsLeft = c - 1
	f = Fn5102(m, l, J, b+20, b+8, t, b+28, t)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if f == 0 {
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < L {
		goto a
	}
	u = 16
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = 0
	m.StepsLeft = c - 1
	n = Fn5102(m, l1+u, N, b+u, b, v, b+24, v)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto b
	}
	if d != o {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+8))
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(q, T), float64(0)) != 0 {
		goto b
	}
	if d != 1 {
		goto f
	}
	if base.F64_gt(q, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
f:
	if d != -1 {
		goto b
	}
	if base.F64_lt(q, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
b:
	P = base.B2i32(f == 5)
	if f == 5 {
		goto g
	}
	if n != 5 {
		goto h
	}
g:
	if f == 5 {
		goto i
	}
	if o == 0 {
		goto j
	}
	e = 0 - o
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != A {
		goto k
	}
	p = 0
l:
	E = 0
	e = base.B2i32(E < p) - base.B2i32(p < E)
	goto c
e:
	m.StepsLeft = c
	return 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = base.B2i32(z < y) - base.B2i32(y < z)
	goto c
d:
	G = base.F64_sub(j, k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto m
	}
	w = 1
n:
	if base.F64_ne(G, float64(0)) != 0 {
		goto o
	}
	x = 0
p:
	e = x
	goto c
i:
	if n == 5 {
		goto q
	}
	if d != 0 {
		e = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = *(*float64)(unsafe.Add(a, uint32(b)+8))
	j = V
	k = base.F64_convert_i32_s(R)
	goto d
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	j = base.F64_convert_i32_s(Q)
	k = U
	goto d
q:
	i = *(*float64)(unsafe.Add(a, uint32(b)+8))
	r = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(i, r) != 0 {
		j = i
		k = r
		goto d
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		goto a
	}
	j = i
	k = r
	goto d
m:
	w = -1
	goto n
o:
	x = w
	goto p
k:
	S = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto r
	}
	B = h
s:
	m.StepsLeft = c - 1
	C = Fn7207(m, l, A, B)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		D = C
		goto t
	}
	D = base.B2i32(uint32(h) < uint32(g)) - S
t:
	p = D
	goto l
r:
	B = g
	goto s
}
func Fn5220(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, e, g, c, w, p, q, K, x, L, y, N, z, A, O, h int32
	var B, P, Q, C, D, R, i, E, S, T, k, U, V, W, X, F int32
	var Y, Z, aa, ab, G, ac, d, l, H, ad, f, I, j, ae, n, r int32
	var af, ag, o, s, ah, ai, J, t, u, aj int32
	var ak int64
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	e = v + l0*12
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == c {
		u = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w == l0 {
		k = g
		goto c
	}
	p = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == l0 {
		goto h
	}
	q = v + p*12
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if K != c {
		goto i
	}
	if 4294967293 < uint32(g+-1) {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if x == 255 {
		goto d
	}
	L = x + -1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(L)
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if y == 255 {
		goto j
	}
	N = y + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(N)
j:
	ak = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ak
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	A = z + l0*12
	O = *(*int32)(unsafe.Add(a, uint32(A)+8))
	h = O
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == l0 {
		goto l
	}
	B = z + h*12
	P = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	m.StepsLeft = b - 1
	Fn5223(m, h)
	a = m.M
	b = m.StepsLeft
	h = P
	goto k
a:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b
	return aj
c:
	if 4294967293 < uint32(k+-1) {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if U == 255 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k)+10)))
	W = V + -1
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(W)
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(X) {
		goto m
	}
	d = c
	l = e
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if H == 255 {
		goto o
	}
	ad = H + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(ad)
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(I) < uint32(f) {
		goto p
	}
	j = I
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae&4 == 0 {
		goto r
	}
	n = f
	r = f<<4 | 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == n {
		t = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if ag != 0 {
		J = n
		goto f
	}
	n = n + 1
	r = r + 16
	goto s
h:
	C = *(*int32)(unsafe.Add(a, _consts[77]))
	D = C + l0*12
	R = *(*int32)(unsafe.Add(a, uint32(D)+8))
	i = R
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == l0 {
		goto u
	}
	E = C + i*12
	S = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	m.StepsLeft = b - 1
	Fn5223(m, i)
	a = m.M
	b = m.StepsLeft
	i = S
	goto t
i:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	p = Q
	goto g
v:
	u = e
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l0
	goto v
w:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	k = T
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l0
	goto w
m:
	m.StepsLeft = b - 1
	F = Fn5221(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		G = F
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + -1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = ab
y:
	ac = *(*int32)(unsafe.Add(a, _consts[77]))
	d = G
	l = ac + l0*12
	goto n
x:
	m.StepsLeft = b
	return 0
p:
	j = f
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	u = l
	goto a
f:
	t = J
	goto b
r:
	o = f
	s = f*24 + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == o {
		t = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+s))))
	if ai != 0 {
		J = o
		goto f
	}
	o = o + 1
	s = s + 24
	goto z
}
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, e, V, W, X, Y, Z, aa, ab, ac, ad, k, w, ae int32
	var l, x, af, n, y, ag, o, z, ah, p, A, ai, B, C, aj, D int32
	var i, E, ak, F, al, G, H, f, am, q, an, r, s, t, I, J int32
	var K, L, N, u, O, ao, ap, aq, ar, as, at, v, P, au, Q, R int32
	var av, aw, ax, ay, az, aA, g, S, h, T, aB, aC, aD, aE, aF, U int32
	var aG, aH int32
	var aI, aJ int64
	c = l1
	j = l2
	d = 5381
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < 8 {
		goto m
	}
	e = 33
	V = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	c = c + 8
	j = j + -8
	d = (((((((d*e+V)*e+W)*e+X)*e+Y)*e+Z)*e+aa)*e+ab)*e + ac
	goto l
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E&12 == 0 {
		goto o
	}
	if E&8 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + P
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au + P
	Q = 24
	R = l2&-8 + Q
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aw&128 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ax = Fn5420(m, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = ax
	S = 150
r:
	h = av + v*Q
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	T = g + 16
	if l2 == 0 {
		goto s
	}
	base.MemoryCopy(m, T, l1, l2)
s:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(T+l2))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC & -17
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(h))) = aJ
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = (aF | i) << 2
	aG = *(*int32)(unsafe.Add(a, uint32(aE+U)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aH+U))) = v * 24
	m.StepsLeft = b
	return h
m:
	switch j {
	default:
		D = d
	case 1:
		goto t
	case 2:
		p = c
		A = d
		goto d
	case 3:
		goto u
	case 4:
		n = c
		y = d
		goto e
	case 5:
		goto v
	case 6:
		k = c
		w = d
		goto f
	case 7:
		goto w
	}
x:
	i = D | -2147483648
	goto n
g:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	D = C*33 + aj
	goto x
d:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	B = p + 1
	C = A*33 + ai
	goto g
h:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	A = z*33 + ah
	goto d
e:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	z = y*33 + ag
	goto h
i:
	af = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	y = x*33 + af
	goto e
f:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	x = w*33 + ae
	goto i
w:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	w = d*33 + ad
	goto f
t:
	B = c
	C = d
	goto g
u:
	o = c
	z = d
	goto h
v:
	l = c
	x = d
	goto i
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ar) < uint32(as) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto j
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = F + (al|i)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto j
	}
	f = F + H
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if am != i {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if an != l2 {
		goto b
	}
	r = 0
	if l2 == r {
		u = r
		goto k
	}
	s = q + 16
	t = l1
	I = l2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J != K {
		goto A
	}
	L = 1
	N = I + -1
	if N != 0 {
		s = s + L
		t = t + L
		I = N
		goto z
	}
	u = r
k:
	if u == 0 {
		goto B
	}
b:
	G = f + 12
	goto y
a:
	m.StepsLeft = b
	return 0
B:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if O == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
C:
	aI = *(*int64)(unsafe.Add(a, uint32(l3)))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(f))) = aI
	m.StepsLeft = b
	return f
A:
	u = J - K
	goto k
q:
	m.StepsLeft = b - 1
	az = Fn5415(m, R)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = az
	S = 22
	goto r
}
func Fn5244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, U, V, l, f, v, w, n, x, g, h, W, o, X, p int32
	var q, r, y, z, A, B, C, s, D, t, E, i, F, Y, Z, aa int32
	var ab, ac, c, G, ad, H, I, d, ae, J, K, L, af, e, N, ag int32
	var O, ah, P, ai, Q, j, R, S, k int32
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 0 {
		l = u
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	U = Fn5286(m, l2+16, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = V
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(f+(v|l)<<2)))
	if w == -1 {
		goto c
	}
	n = f + w
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == l2 {
		i = n
		goto d
	}
	g = n
	h = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if W != l {
		goto a
	}
	if h == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != X {
		goto a
	}
	p = 0
	if o == p {
		s = p
		goto e
	}
	q = h + 16
	r = l2 + 16
	y = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z != A {
		goto j
	}
	B = 1
	C = y + -1
	if C != 0 {
		q = q + B
		r = r + B
		y = C
		goto i
	}
	s = p
e:
	if s == 0 {
		i = g
		goto d
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto c
	}
	t = f + D
	E = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if E != l2 {
		g = t
		h = E
		goto h
	}
	i = t
d:
	if i == l1 {
		goto k
	}
	F = 0
l:
	m.StepsLeft = b
	return F
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if Y&64 != 0 {
		c = f
		G = v
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa & -17
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = ac
	G = ab
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = c + (G|ad)<<2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	d = l1 - c
	if I != d {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
o:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if N&64 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	O = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto b
	}
	if N&128 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l2
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = c + (P|ai)<<2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	if j == -1 {
		goto f
	}
	if uint32(j) < uint32(d) {
		goto f
	}
	R = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = c + R
	k = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if k == -1 {
		goto r
	}
	if uint32(d) < uint32(k) {
		R = k
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = d
	m.StepsLeft = b
	return l1
j:
	s = z - A
	goto e
k:
	F = i
	goto l
n:
	J = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = c + J
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != d {
		J = L
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = af
	goto o
p:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	m.StepsLeft = b
	return l1
}
func Fn5246(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, g, C, D, l, h, n, o, p, i, d, q, E, r, F int32
	var s, G, H, I, J, t, u, v, K, j, c, L, N, w, x, O int32
	var P, Q, f, k, R, y, z, A, S, T, U, V int32
	var W int64
	B = m.G0
	e = B - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(g+(C|D)<<2)))
	h = l1 - g
	if l == h {
		i = 0
		goto c
	}
	n = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = g + n
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != h {
		n = p
		goto d
	}
	i = o
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&64 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	r = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	if q&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = s
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J + t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = u + t
	K = base.I32_div_u_s(h, int32(24))
	if v != K {
		goto b
	}
	j = u*24 + -40
	c = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+j))))
	if N == 0 {
		j = j + -24
		c = c + -1
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(w) < uint32(c) {
		goto k
	}
	x = c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	f = Q
	k = P * 12
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != l0 {
		goto n
	}
	y = f + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(z) < uint32(c) {
		goto o
	}
	A = c
p:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
n:
	f = f + 12
	k = k + -12
	goto m
f:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto a
	}
q:
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(G+(H|I)<<2))) = s
	goto h
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto q
	}
s:
	m.G0 = e + 16
	m.StepsLeft = b
	return
k:
	x = w
	goto l
o:
	A = z
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto s
}
func Fn5288(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, v, W, X, Y, h, w, Z, x, aa, y, z, i, ab int32
	var e, j, ac, k, l, n, A, B, C, D, E, o, F, ad, G, H int32
	var ae, I, J, p, af, f, q, ag, r, s, t, K, L, N, O, P int32
	var u, Q, ah, R, S, ai, aj, ak, al, d, am, an, ao, T, c int32
	_, _ = Z, an
	U = m.G0
	g = U - 16
	m.G0 = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 == 0 {
		goto i
	}
	c = l0
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != 0 {
		h = v
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	X = Fn5286(m, l0+16, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Y
j:
	w = l0 + 16
	Z = 0
	x = *(*int32)(unsafe.Add(a, _consts[79]))
	aa = *(*int32)(unsafe.Add(a, _consts[80]))
	y = x + (aa|h)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto l
	}
	i = x + z
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ab != h {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != ac {
		goto c
	}
	k = 0
	if j == k {
		o = k
		goto d
	}
	l = e + 16
	n = w
	A = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B != C {
		goto n
	}
	D = 1
	E = A + -1
	if E != 0 {
		l = l + D
		n = n + D
		A = E
		goto m
	}
	o = k
d:
	if o == 0 {
		goto o
	}
c:
	y = i + 12
	goto k
e:
	m.StepsLeft = b - 1
	Fn7239(m, l0)
	a = m.M
	b = m.StepsLeft
	c = T
	goto a
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= uint32(aj) {
		goto q
	}
	d = l0
r:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am | 64
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	m.StepsLeft = b - 1
	an = Fn5228(m, 11252288, d, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = d
	goto a
f:
	m.StepsLeft = b - 1
	Fn5416(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	c = S
	goto a
l:
	H = *(*int32)(unsafe.Add(a, _consts[81]))
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	I = H + (ae|h)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto p
	}
	p = H + J
	af = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if af != h {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)+20))
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != ag {
		goto g
	}
	r = 0
	if q == r {
		u = r
		goto h
	}
	s = f + 16
	t = w
	K = q
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L != N {
		goto u
	}
	O = 1
	P = K + -1
	if P != 0 {
		s = s + O
		t = t + O
		K = P
		goto t
	}
	u = r
h:
	if u == 0 {
		goto v
	}
g:
	I = p + 12
	goto s
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F&64 != 0 {
		c = e
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	if G != 0 {
		c = e
		goto a
	}
	if F&128 == 0 {
		S = e
		goto f
	}
	T = e
	goto e
n:
	o = B - C
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q&64 != 0 {
		c = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	if R != 0 {
		c = f
		goto a
	}
	if Q&128 != 0 {
		T = f
		goto e
	}
	S = f
	goto f
u:
	u = L - N
	goto h
b:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	ak = Fn5295(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = ak
	goto r
}
func Fn5334(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, E, b, p, f, g, d, q, F, G, r, s, t, e, H, I int32
	var J, K, u, v, w, j, k, L, x, y, z, l, h, N, O, P int32
	var A, B, n, C, D, Q, o, R, S, T, U, V int32
	var W int64
	_, _ = F, J
	i = 0
	E = m.G0
	b = E - 544
	m.G0 = b
	p = -1
	f = i
	g = i
	d = i
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch p + -1 {
	case 0:
		z = f
		l = g
		h = d
		goto d
	case 1:
		w = f
		j = g
		k = d
		goto e
	case 2:
		t = f
		e = g
		goto f
	default:
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = q
	F = 256
	G = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = b + 368
	r = b + 368
	s = b + 12
	if s == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = q
	e = G
f:
	if t != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = d
	m.StepsLeft = c - 1
	Fn480(m)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[83])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = e
	m.StepsLeft = c - 1
	Fn4797(m)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 256
	K = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = b + 192
	u = b + 192
	v = b + 12
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = 0
	j = e
	k = K
e:
	if w != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = k
	m.StepsLeft = c - 1
	Fn172(m)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[83])) = b + 16
	x = b + 16
	y = b + 12
	if y == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	z = 0
	l = j
	h = k
d:
	if z != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h
	m.StepsLeft = c - 1
	Fn4878(m)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[83])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = l
	m.StepsLeft = c - 1
	Fn4855(m, 11252816)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[84]))
	if U == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[86])) = V
m:
	m.G0 = b + 544
	m.StepsLeft = c
	return
a:
	P = int32(m.ExcTag)
	W = int64(m.ExcVals[0])
	m.ExcPending = 0
	if P == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	m.StepsLeft = c
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	A = int32(W)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 12
	D = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if D == 0 {
		goto b
	}
	if C == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if Q == C {
		goto p
	}
	o = 0
q:
	if o != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+540))
		S = *(*int32)(unsafe.Add(a, uint32(b)+536))
		p = o
		f = B
		g = R
		d = S
		goto c
	}
	m.StepsLeft = c - 1
	Fn6904(m, n, B)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = D
	goto q
}
func Fn5379(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, d, g, c, z, A, B, C, D, E, F, n, G, H, I int32
	var o, J, h, K, i, p, q, f, j, L, N, r, s, O, P, e int32
	var Q, R, k, S, l, t, u, v, w, T, U, V, W, X, Y int32
	x = 0
	y = m.G0
	d = y - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, _consts[87]))
	c = (l1 + g + -1) & (x - g)
	if uint32(c) < uint32(l1) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(c) <= uint32(z-A) {
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn5369(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(c) <= uint32(D-E) {
		goto b
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if F == 0 {
		goto f
	}
b:
	m.StepsLeft = b - 1
	n = Fn5407(m, l0, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		h = n
		goto g
	}
	m.StepsLeft = b - 1
	H = Fn5369(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn5407(m, l0, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	h = o
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = K + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(i) < uint32(p) {
		goto h
	}
	q = i
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = L ^ N
	s = 16711935
	if j != base.I32_rotr(r&s, int32(8))|base.I32_rotr(r, int32(24))&s {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	e = f
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = e
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	k = R + c
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = k
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = S + c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	t = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(k) < uint32(t) {
		goto n
	}
	u = k
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l) < uint32(v) {
		goto p
	}
	w = l
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	m.G0 = d + 16
	m.StepsLeft = b
	return h
l:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	Fn5374(m, l0, 8559372, W, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	Fn5374(m, l0, 8559299, U, l1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558636, d)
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
h:
	q = p
	goto i
j:
	m.StepsLeft = b - 1
	O = Fn5377(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
	goto m
n:
	u = t
	goto o
p:
	w = v
	goto q
}
func Fn5481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var c, f, b, w, i, x, y, k, z, A, j, l, B, n, C, o int32
	var D, p, E, d, e, q, F, r, s, G, t, u, g, v int32
	if l4 == 0 {
		goto c
	}
	c = l0
d:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	f = c + -1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if b&192 == 128 {
		c = f
		goto d
	}
	if uint32(b) < 192 {
		d = f
		e = b
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+0))))
	i = w & 63
	if b&32 != 0 {
		goto e
	}
	d = f
	e = b<<6&1984 | i
b:
	if l1 != 2 {
		goto f
	}
	q = 1
	switch e + -10 {
	case 0:
		goto g
	default:
		v = 0
	case 3:
		g = q
		goto a
	}
h:
	m.StepsLeft = h
	return v
c:
	p = l0 + -1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	d = p
	e = E
	goto b
e:
	if b&16 == 0 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
		d = f
		e = i<<6 | b<<12&61440 | x&63
		goto b
	}
	if b&8 == 0 {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
		k = 63
		z = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
		d = f
		e = i<<12 | b<<18&1835008 | y&k<<6 | z&k
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	j = 63
	l = A & j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	n = B & j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	o = C & j
	if b&4 == 0 {
		d = f
		e = i<<18 | b<<24&50331648 | o<<12 | n<<6 | l
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	d = f
	e = i<<24 | b<<30&1073741824 | o<<18 | n<<12 | l<<6 | D&63
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	v = 1
	goto h
f:
	s = 1
	switch e + -10 {
	case 0:
		goto i
	case 1, 2, 3:
		g = s
		goto a
	default:
	}
	if uint32(e+-8232) < 2 {
		goto j
	}
	if e == 133 {
		goto k
	}
	m.StepsLeft = h
	return 0
g:
	if uint32(d) <= uint32(l2) {
		g = q
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+-1))))
	if F == 13 {
		goto l
	}
	r = 1
m:
	g = r
	goto a
l:
	r = 2
	goto m
j:
	g = 3
	goto a
k:
	if l4 != 0 {
		goto n
	}
	u = 1
o:
	g = u
	goto a
i:
	if uint32(d) <= uint32(l2) {
		g = s
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+-1))))
	if G == 13 {
		goto p
	}
	t = 1
q:
	g = t
	goto a
p:
	t = 2
	goto q
n:
	u = 2
	goto o
}
func Fn5830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, i, c, Q, R, x, S, j, T, k, U, y, l, V, p, d int32
	var z, A, B, C, q, D, E, F, r, G, H, W, g, I, X, Y int32
	var J, Z, s, e, aa, ab, ac, t, ad, ae, af, ag, ah, ai, aj, ak int32
	var K, f, al, u, am, an, ao, v, ap, h, aq, L, N, n, o, w int32
	var ar, as, O, at, au, av, aw int32
	_ = ag
	P = m.G0
	i = P - 1024
	m.G0 = i
	m.StepsLeft = a - 1
	c = Fn5821(m, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8461743, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = i + 1024
	m.StepsLeft = a
	return
g:
	x = 0
	if l5 == x {
		s = x
		goto e
	}
	if l2&3 == 0 {
		d = l2
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if S != 0 {
		goto h
	}
	I = l2 - l2
i:
	if l3 == I {
		goto j
	}
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8422045, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	e = Fn5831(m, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, e, l6)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if l5 == 0 {
		goto k
	}
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	t = Fn2930(m, s, i, 1024)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if t < 1 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[ae].(func(*base.Module, int32, int32, int32))(m, e, i, t)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
j:
	Y = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	J = Fn2969(m, l2, 8515694, 8, 0, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if J != 0 {
		s = J
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
d:
	I = g - l2
	goto i
c:
	z = d + -5
	A = d + -4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	q = A + B
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = q
		goto n
	}
	F = C
	r = q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	W = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if W != 0 {
		F = H
		r = r + G
		goto o
	}
	g = H
	goto d
h:
	j = l2 + 1
	if j&3 == 0 {
		d = j
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if T == 0 {
		g = j
		goto d
	}
	k = l2 + 2
	if k&3 == 0 {
		d = k
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if U == 0 {
		g = k
		goto d
	}
	y = 3
	l = l2 + y
	if l&y == 0 {
		d = l
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if V == 0 {
		g = l
		goto d
	}
	p = l2 + 4
	if p&3 != 0 {
		g = p
		goto d
	}
	d = p
	goto c
f:
	K = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	f = Fn5415(m, K&-8+24)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	u = f + 16
	am = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, u, e)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if l4 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	ap = 0
	*(*uint8)(unsafe.Add(b, uint32(u+v))) = uint8(ap)
	goto b
k:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[aj].(func(*base.Module, int32, int32, int32))(m, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = a - 1
	ag = Fn2924(m, s, 3)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if -1 < t {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
p:
	m.StepsLeft = a - 1
	h = Fn5419(m, v, 2, 24)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = v << 1
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	L = h + 16
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	n = L
	o = u
	w = N
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w != 0 {
		ar = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
		as = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(ar)>>4))+uint32(_consts[88]))))
		*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(as)
		O = 1
		at = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
		au = int32(*(*uint8)(unsafe.Add(b, uint32(at&15)+uint32(_consts[88]))))
		*(*uint8)(unsafe.Add(b, uint32(n+O))) = uint8(au)
		n = n + 2
		o = o + O
		w = w + -1
		goto q
	}
r:
	av = 0
	*(*uint8)(unsafe.Add(b, uint32(L+N<<1))) = uint8(av)
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	goto b
	goto r
}
func Fn5979(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, i, j, y, z, k, A, B, C, l, D, E int32
	var F, G, H, n, I, o, J, K, e, g, f, L, N, d, O, P int32
	var Q, R, p, q, S, T, r, U, V, W, h, X, s, Y, t, Z int32
	var aa int32
	var ab int64
	_ = E
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(x+-16)))
	if i != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	if j == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = *(*int32)(unsafe.Add(a, _consts[89]))
	if y == z {
		goto b
	}
h:
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8408976, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	B = Fn5977(m, c, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto i
	}
	l = 0
	D = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	E = Fn3405(m, D, l, 8478282, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 11 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if H == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if g == 2 {
		goto k
	}
	if g == 517 {
		goto l
	}
	if g == 65 {
		goto m
	}
	h = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if X == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
c:
	h = 262
	goto e
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, uint32(R)+8))
	q = 16
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	V = Fn5301(m, p+q, S, 8550478, 2, r+q, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto c
k:
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ab = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Q)
	goto c
m:
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 != 0 {
		h = 6
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	goto c
}
func Fn5987(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, s, t, e, i, u, v, j, w, x, y, k, l, n int32
	var z, f, A, B, C, c, D, E, F, G, H, I, J, g, o, p int32
	var h, K, L int32
	var N, O int64
	q = m.G0
	d = q - 32
	m.G0 = d
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = a
	return
e:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(t+-16)))
	if e != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, _consts[30]))
	if i == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(i)+16))
	v = *(*int32)(unsafe.Add(b, _consts[89]))
	if u == v {
		goto b
	}
g:
	j = 0
	m.StepsLeft = a - 1
	Fn5351(m, j, 8408976, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	x = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	k = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if k&4194304 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	n = l + 4
	z = *(*int32)(unsafe.Add(b, uint32(l)))
	f = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(n+z<<3) <= uint32(f) {
		goto c
	}
	N = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = N
	m.StepsLeft = a - 1
	Fn5988(m, l1, d+16)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = f + 8
	goto i
c:
	c = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if c&32768 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn5989(m, l1, 32768)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	if c&4096 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn5989(m, l1, 4096)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
k:
	if c&256 == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn5989(m, l1, 256)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
l:
	if c&128 == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn5989(m, l1, 128)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
m:
	if c&64 == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn5989(m, l1, 64)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
n:
	if c&16 == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn5989(m, l1, 16)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
o:
	if c&32 == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn5989(m, l1, 32)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
p:
	g = 12
	if c&g == g {
		h = g
		goto d
	}
	o = 8
	if c&o != 0 {
		h = o
		goto d
	}
	p = 4
	if c&p == 0 {
		goto q
	}
	h = p
d:
	m.StepsLeft = a - 1
	Fn5989(m, l1, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
q:
	if c&2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5989(m, l1, 2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
h:
	if k&16777216 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 16777216
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = B
	O = *(*int64)(unsafe.Add(b, uint32(d)+24))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = O
	m.StepsLeft = a - 1
	Fn5988(m, l1, d+8)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6024(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, A, i, l, n, B, C, o, D, p, q, E, r, F int32
	var G, j, H, I, J, c, e, K, L, g, N, O, f, P, s, t int32
	var u, v, Q, R, k, S, h, T, w, x, U int32
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(i+-16)))
	if l != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[30]))
	if n == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+16))
	C = *(*int32)(unsafe.Add(a, _consts[89]))
	if B == C {
		goto b
	}
h:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if p == 0 {
		goto i
	}
	q = i + 32
	if p != 10 {
		r = q
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	r = E + 8
j:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn6025(m, d+8, F, l, 8581403)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(j+H)+16)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(J) {
		goto l
	}
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if T&64 != 0 {
		goto m
	}
	w = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
i:
	x = 0
	m.StepsLeft = b - 1
	Fn5351(m, x, 8453499, x)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	h = S
	goto c
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5417(m, c, e&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O & -513
	k = g
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	h = k
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(s) {
		goto o
	}
	t = s
p:
	u = t + 1
	if u == 0 {
		goto q
	}
	v = 16
	base.MemoryCopy(m, f+v, c+v, u)
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		k = f
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R + -1
	k = f
	goto e
o:
	t = e
	goto p
m:
	w = 6
	goto n
}
func Fn6071(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, w, x, y, e, j, z, A, k, B, C, D int32
	var E, l, F, n, o, G, H, g, I, J, f, i, K, p, d, L int32
	var N, O, P, Q, R, h, S, q, r, T, U, V, W, X int32
	_ = W
	s = m.G0
	c = s - 32
	m.G0 = c
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	v = Fn3462(m, u, 8568273, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if x != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(y+-16)))
	if e != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	if j == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	if z == A {
		goto b
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8408976, k)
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
h:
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
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if E&1 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if l == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	n = *(*int32)(unsafe.Add(a, uint32(F+l)))
	if n == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o != 0 {
		g = o
		goto e
	}
j:
	m.StepsLeft = b - 1
	G = Fn3464(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
e:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = J
	i = I * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if K == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+20)))
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L != 11 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	O = Fn3466(m, d, p, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q&R == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if q&65280 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&128 == 0 {
		goto m
	}
	if r&15 != 8 {
		goto n
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	W = Fn5228(m, V, p, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	f = f + 24
	i = i + -24
	goto k
d:
	g = e + 128
	goto e
n:
	m.StepsLeft = b - 1
	Fn5099(m, c+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6105(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, A, ag, B, ah, h, d, C, ai, e, D, i, aj, E, F int32
	var o, p, G, H, ak, al, I, j, J, k, K, am, L, N, q, an int32
	var ao, ap, aq, O, ar, r, s, t, u, v, as, w, P, Q, R, S int32
	var at, x, T, au, av, aw, ax, ay, az, f, aA, g, U, aB, aC, V int32
	var aD, aE, W, X, y, z, Y, Z, aF, aG, aa, l, ab, n, ac, ad int32
	var ae int32
	_ = ay
	af = m.G0
	c = af - 16
	m.G0 = c
	A = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag == A {
		goto k
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, B)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 0
	r = h
	s = A
	t = h
	u = h
	v = h
f:
	m.StepsLeft = b - 1
	Fn3421(m, s, v, r, u, t)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(aA+-16)))
	if g != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[30]))
	if U == 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aC = *(*int32)(unsafe.Add(a, _consts[89]))
	if aB == aC {
		goto b
	}
m:
	V = 0
	m.StepsLeft = b - 1
	Fn5351(m, V, 8408976, V)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	T = Fn4823(m, x)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if T != 0 {
		f = T
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 16
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	ay = Fn3405(m, ax, aw, 8399538, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
h:
	R = *(*int32)(unsafe.Add(a, uint32(Q+-16)))
	if R != 0 {
		f = R
		goto g
	}
	S = 0
	m.StepsLeft = b - 1
	Fn5351(m, S, 8408908, S)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
i:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == w {
		x = w
		goto e
	}
	Q = P
	goto h
k:
	d = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 8 {
		L = C
		goto j
	}
	ai = 0
	e = *(*int32)(unsafe.Add(a, _consts[92]))
	if e == ai {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if i != e {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Q = D
	goto h
a:
	m.StepsLeft = b
	return
j:
	if L&255 != 6 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	x = N
	goto e
n:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aj&1 == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if E != 0 {
		goto q
	}
	K = 0
r:
	if K != 0 {
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	L = am
	goto j
c:
	K = k
	goto r
p:
	I = i
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(j == e)
	if j == e {
		k = J
		goto c
	}
	if j != 0 {
		I = j
		goto s
	}
	k = J
	goto c
q:
	F = E + 1
	o = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = F + -1
	G = 0
	H = base.B2i32(p != G)
	if p == G {
		k = H
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+284))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	if al != e {
		F = p
		o = o + 4
		goto t
	}
	k = H
	goto c
o:
	q = 1
	m.StepsLeft = b - 1
	an = Fn3453(m, d, c+12, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
		x = ap
		goto e
	}
	aq = 0
	O = *(*int32)(unsafe.Add(a, _consts[92]))
	if O == 0 {
		r = aq
		s = 9
		t = d
		u = 32
		v = q
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = ar + 16
	s = 5
	t = d
	u = 0
	v = q
	goto f
l:
	if g != f {
		goto u
	}
	ae = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto b
u:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aE&1 == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if W != 0 {
		goto x
	}
	ac = 0
y:
	if ac != 0 {
		goto z
	}
	ad = 2
A:
	ae = ad
	goto v
d:
	ac = n
	goto y
w:
	aa = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(l == f)
	if l == f {
		n = ab
		goto d
	}
	if l != 0 {
		aa = l
		goto B
	}
	n = ab
	goto d
x:
	X = W + 1
	y = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = X + -1
	Y = 0
	Z = base.B2i32(z != Y)
	if z == Y {
		n = Z
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+284))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+y)))
	if aG != f {
		X = z
		y = y + 4
		goto C
	}
	n = Z
	goto d
z:
	ad = 3
	goto A
}
func Fn6140(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, B, V, W, C, X, Y, D, Z, g, h, p, d, aa, q int32
	var i, ab, E, F, r, s, G, H, ac, ad, I, j, J, k, K, ae int32
	var af, t, L, ag, u, v, w, x, y, ah, z, N, c, ai, aj, ak int32
	var al, O, am, l, P, an, ao, Q, ap, A, n, aq, ar, as, at, f int32
	var R, au, av, S, aw, ax, ay, az, aA, aB, T, aC, U, aD int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(o+-16)))
	if e != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, _consts[30]))
	if B == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)+16))
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	if V == W {
		goto a
	}
k:
	C = 0
	m.StepsLeft = b - 1
	Fn5351(m, C, 8408976, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y == 2 {
		goto l
	}
	D = 2
	m.StepsLeft = b - 1
	Fn3420(m, D, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	g = 0
	u = g
	v = g
	w = g
	x = 1
	y = g
g:
	m.StepsLeft = b - 1
	Fn3421(m, x, v, u, w, y)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	N = o + -32
	c = z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ai&-1073741824 != 1073741824 {
		goto n
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aj&64 == 0 {
		O = c
		goto o
	}
	m.StepsLeft = b - 1
	ak = Fn108(m, c)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	O = al
o:
	c = O
	goto m
l:
	h = l0 + 48
	p = o + -12
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 8 {
		t = d
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		z = q
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i == d {
		z = q
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ab&1 == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if E != 0 {
		goto q
	}
	K = 0
r:
	if K == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	z = ae
	goto e
h:
	L = 1
	if t != 0 {
		goto t
	}
	u = 0
	v = L
	w = 18
	x = 9
	y = h
	goto g
s:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	t = af
	goto h
c:
	K = k
	goto r
p:
	I = i
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(j == d)
	if j == d {
		k = J
		goto c
	}
	if j != 0 {
		I = j
		goto u
	}
	k = J
	goto c
q:
	F = E + 1
	r = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = F + -1
	G = 0
	H = base.B2i32(s != G)
	if s == G {
		k = H
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+284))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+r)))
	if ad != d {
		F = s
		r = r + 4
		goto v
	}
	k = H
	goto c
t:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ag + 16
	v = L
	w = 0
	x = 3
	y = h
	goto g
n:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am == P {
		A = l
		goto f
	}
	if l == 0 {
		goto w
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if an&4 != 0 {
		A = l
		goto f
	}
w:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Q = Fn5198(m, P+84, ao)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto x
	}
	n = 0
y:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	ar = Fn6141(m, n, aq, N, c, 8453660)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == -1 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	f = c + at
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R & -5
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn6139(m, n, au, e+8, N, c, l0+64)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	S = R & 4
	aw = *(*int32)(unsafe.Add(a, _consts[30]))
	if aw == 0 {
		goto i
	}
	if S == 0 {
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ax != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < ay {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az | 4
d:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if aA&4 != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < aB {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn108(m, c)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(T)+44))
	U = aC + -1
	*(*int32)(unsafe.Add(a, uint32(T)+44)) = U
	if base.B2i32(U == 0) == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn120(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
f:
	n = A
	goto y
x:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	A = ap
	goto f
i:
	if S == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6142(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, z, S, T, A, U, B, V, C, W, g, h, D, d, X int32
	var p, i, Y, E, F, q, r, G, H, Z, aa, I, j, J, k, K int32
	var ab, l, ac, ad, ae, af, c, ag, ah, ai, aj, L, ak, s, N, al int32
	var t, u, v, w, x, am, an, O, e, ao, ap, aq, n, y, ar, P int32
	var as, at, au, Q, av, R, aw int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(o+-16)))
	if f != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	if z == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)+16))
	T = *(*int32)(unsafe.Add(a, _consts[89]))
	if S == T {
		goto a
	}
h:
	A = 0
	m.StepsLeft = b - 1
	Fn5351(m, A, 8408976, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	B = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V == B {
		goto i
	}
	C = 1
	m.StepsLeft = b - 1
	Fn3420(m, C, C)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	g = 0
	t = g
	u = g
	v = g
	w = B
	x = g
d:
	m.StepsLeft = b - 1
	Fn3421(m, w, u, t, v, x)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
j:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(an)))
	e = c + O
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if ao&4 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	n = aq + (O+-32)&-16
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if P&65280 == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
k:
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < au {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn108(m, c)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	R = av + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = R
	if base.B2i32(R == 0) == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn120(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
i:
	h = l0 + 48
	D = o + -12
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 8 {
		s = d
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == 0 {
		l = p
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if i == d {
		l = p
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Y&1 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if E != 0 {
		goto m
	}
	K = 0
n:
	if K == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	l = ab
f:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	ae = Fn6141(m, ac, ad, o+-32, l, 8453697)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == -1 {
		goto a
	}
	c = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag&-1073741824 != 1073741824 {
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ah&64 == 0 {
		L = c
		goto q
	}
	m.StepsLeft = b - 1
	ai = Fn108(m, c)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	L = aj
q:
	c = L
	goto p
e:
	N = 1
	if s != 0 {
		goto r
	}
	t = 0
	u = N
	v = 18
	w = 9
	x = h
	goto d
o:
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	s = ak
	goto e
c:
	K = k
	goto n
l:
	I = i
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(j == d)
	if j == d {
		k = J
		goto c
	}
	if j != 0 {
		I = j
		goto s
	}
	k = J
	goto c
m:
	F = E + 1
	q = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = F + -1
	G = 0
	H = base.B2i32(r != G)
	if r == G {
		k = H
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+284))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+q)))
	if aa != d {
		F = r
		q = q + 4
		goto t
	}
	k = H
	goto c
r:
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = al + 16
	u = N
	v = 0
	w = 3
	x = h
	goto d
}
func Fn6144(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, T, r, k, s, t, u, v, w, x, U, d, g, c int32
	var y, V, W, z, X, h, Y, Z, aa, A, ab, ac, B, ad, C, e int32
	var D, f, ae, E, F, l, n, G, H, af, ag, I, i, J, j, K int32
	var L, ah, N, O, ai, P, aj, Q, ak, al, am, R, an, ao, ap, aq int32
	var ar, S, as, at, au, av int32
	_, _ = ak, au
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o) < 2 {
		goto g
	}
	p = 1
	q = 0
	m.StepsLeft = b - 1
	Fn3420(m, q, p)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	u = p
	v = r
	w = q
	x = r
h:
	m.StepsLeft = b - 1
	Fn3421(m, u, x, 0, w, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	if c != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[30]))
	if y == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)+16))
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	if V == W {
		goto d
	}
j:
	z = 0
	m.StepsLeft = b - 1
	Fn5351(m, z, 8408976, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	k = 0
	if o == k {
		d = k
		goto c
	}
	s = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 8 {
		goto k
	}
	d = s
	goto c
a:
	m.StepsLeft = b
	return
k:
	if t == 1 {
		d = k
		goto c
	}
	u = 9
	v = s
	w = 19
	x = 1
	goto h
l:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	au = Fn3385(m, at, 8456638, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Y&16 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	A = Fn3565(m, Z, aa, 1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A == 0 {
		goto m
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ac != 0 {
		goto n
	}
	B = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	m.StepsLeft = b
	return
e:
	if d != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8424176, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
n:
	B = 3
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if h != 0 {
		goto q
	}
	D = g + -32
r:
	f = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if e == f {
		N = C
		O = e
		goto s
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ae&1 == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if E != 0 {
		goto u
	}
	K = 0
v:
	if K == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = L
	O = ah
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P < 16 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(N+P)+8)))
	if aj != 0 {
		goto w
	}
	Q = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	m.StepsLeft = b
	return
q:
	D = h
	goto r
b:
	K = j
	goto v
t:
	I = e
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(i == f)
	if i == f {
		j = J
		goto b
	}
	if i != 0 {
		I = i
		goto y
	}
	j = J
	goto b
u:
	F = E + 1
	l = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = F + -1
	G = 0
	H = base.B2i32(n != G)
	if n == G {
		j = H
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+284))
	ag = *(*int32)(unsafe.Add(a, uint32(af+l)))
	if ag != f {
		F = n
		l = l + 4
		goto z
	}
	j = H
	goto b
f:
	ak = 324
	al = *(*int32)(unsafe.Add(a, _consts[55]))
	am = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	*(*int32)(unsafe.Add(a, _consts[55])) = am
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, R, an, 2, c+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = al
	if aq != 0 {
		goto A
	}
	S = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto d
w:
	Q = 3
	goto x
A:
	S = 3
	goto B
}
func Fn6170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, f, aI, aJ, aK, N, O, aL, aM, P, aN, Q, aO, aP, g, aQ int32
	var aR, R, S, aS, aT, z, T, U, c, aU, p, aV, q, aW, V, r int32
	var aX, A, h, W, X, Y, Z, B, aa, ab, ac, C, ad, ae, aY, k int32
	var af, D, ag, d, aZ, s, a0, t, a1, ah, u, a2, E, i, ai, aj int32
	var ak, al, F, am, an, ao, G, ap, aq, a3, l, ar, v, n, a4, H int32
	var I, as, at, au, av, a5, a6, e, a7, w, a8, x, a9, aw, y, ba int32
	var J, j, ax, ay, az, aA, K, aB, aC, aD, L, aE, aF, bb, o, aG int32
	var bc int32
	_ = a5
	aH = m.G0
	f = aH - 32
	m.G0 = f
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aI == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	m.G0 = f + 32
	m.StepsLeft = b
	return
i:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(aK+-16)))
	if N != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[30]))
	if O == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aM = *(*int32)(unsafe.Add(a, _consts[89]))
	if aL == aM {
		goto h
	}
k:
	P = 0
	m.StepsLeft = b - 1
	Fn5351(m, P, 8408976, P)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
j:
	Q = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if Q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
		goto h
	}
	m.StepsLeft = b - 1
	aO = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO
	g = Q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	R = aR + -1
	if uint32(R&255) <= 2 {
		goto m
	}
	z = 5
	T = 8439661
n:
	U = g + 4
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	if c == 0 {
		D = z
		goto o
	}
	if c&3 == 0 {
		h = c
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aU != 0 {
		goto p
	}
	af = c - c
q:
	D = z + af + 1
o:
	ag = g + 8
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	if d == 0 {
		v = D
		goto r
	}
	if d&3 == 0 {
		i = d
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aZ != 0 {
		goto s
	}
	ar = d - d
t:
	v = D + ar + 1
r:
	m.StepsLeft = b - 1
	n = Fn5415(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	H = *(*int32)(unsafe.Add(a, uint32(U)))
	I = *(*int32)(unsafe.Add(a, uint32(ag)))
	if I != 0 {
		goto u
	}
	as = 8581403
v:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = as
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if I != 0 {
		goto w
	}
	at = 8581403
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = at
	if H != 0 {
		goto y
	}
	au = 8581403
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	if H != 0 {
		goto A
	}
	av = 8581403
B:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	m.StepsLeft = b - 1
	a5 = Fn536(m, n+16, v+1, 8426569, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e&3 == 0 {
		j = e
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a7 != 0 {
		goto C
	}
	aG = e - e
D:
	m.StepsLeft = b - 1
	Fn3480(m, l1, e, aG, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	g = g + 16
	goto l
m:
	S = R << 2 & 1020
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[94])))
	z = aS
	T = aT
	goto n
e:
	af = k - c
	goto q
b:
	W = h + -5
	X = h + -4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	B = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = B
		goto E
	}
	ac = Z
	C = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aY != 0 {
		ac = ae
		C = C + ad
		goto F
	}
	k = ae
	goto e
p:
	p = c + 1
	if p&3 == 0 {
		h = p
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aV == 0 {
		k = p
		goto e
	}
	q = c + 2
	if q&3 == 0 {
		h = q
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aW == 0 {
		k = q
		goto e
	}
	V = 3
	r = c + V
	if r&V == 0 {
		h = r
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aX == 0 {
		k = r
		goto e
	}
	A = c + 4
	if A&3 != 0 {
		k = A
		goto e
	}
	h = A
	goto b
f:
	ar = l - d
	goto t
c:
	ai = i + -5
	aj = i + -4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 4
	al = ai + ak
	F = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = F
		goto G
	}
	ao = al
	G = F
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 1
	aq = ao + ap
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a3 != 0 {
		ao = aq
		G = G + ap
		goto H
	}
	l = aq
	goto f
s:
	s = d + 1
	if s&3 == 0 {
		i = s
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a0 == 0 {
		l = s
		goto f
	}
	t = d + 2
	if t&3 == 0 {
		i = t
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a1 == 0 {
		l = t
		goto f
	}
	ah = 3
	u = d + ah
	if u&ah == 0 {
		i = u
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a2 == 0 {
		l = u
		goto f
	}
	E = d + 4
	if E&3 != 0 {
		l = E
		goto f
	}
	i = E
	goto c
u:
	as = I
	goto v
w:
	at = 8570557
	goto x
y:
	au = H
	goto z
A:
	av = 8570557
	goto B
g:
	aG = o - e
	goto D
d:
	ax = j + -5
	ay = j + -4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 4
	aA = ax + az
	K = ay + az
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = K
		goto I
	}
	aD = aA
	L = K
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 1
	aF = aD + aE
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bb != 0 {
		aD = aF
		L = L + aE
		goto J
	}
	o = aF
	goto g
C:
	w = e + 1
	if w&3 == 0 {
		j = w
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a8 == 0 {
		o = w
		goto g
	}
	x = e + 2
	if x&3 == 0 {
		j = x
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a9 == 0 {
		o = x
		goto g
	}
	aw = 3
	y = e + aw
	if y&aw == 0 {
		j = y
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ba == 0 {
		o = y
		goto g
	}
	J = e + 4
	if J&3 != 0 {
		o = J
		goto g
	}
	j = J
	goto d
}
func Fn6182(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, T, c, U, A, V, B, C, W, h, e, X, D, E, Y, Z int32
	var o, p, q, r, aa, ab, d, ac, F, ad, ae, s, t, af, G, u int32
	var H, i, j, ag, I, ah, ai, J, v, K, w, L, N, g, aj, ak int32
	var al, O, am, P, an, Q, R, k, ao, ap, x, f, aq, ar, as, at int32
	var au, y, av, aw, ax, ay, az, aA, z, aB, l, S, aC int32
	_, _, _ = ad, as, az
	n = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U == 2 {
		goto n
	}
	A = 2
	m.StepsLeft = b - 1
	Fn3420(m, A, A)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	B = 0
	o = B
	p = n
	q = 1
	r = B
d:
	m.StepsLeft = b - 1
	Fn3421(m, q, p, 0, o, r)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	if f != 0 {
		goto o
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	as = Fn3385(m, ar, 8496595, aq)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
f:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj&4 == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ak) <= uint32(g) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = al + g<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if am != 0 {
		x = O
		goto h
	}
g:
	x = 0
h:
	f = x
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	g = N
	goto f
i:
	if d != 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = ac
	goto f
s:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ab
	goto i
n:
	C = 9
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 7 {
		goto t
	}
	o = 6
	p = 1
	q = C
	r = l0 + 48
	goto d
a:
	m.StepsLeft = b
	return
t:
	h = l0 + 64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch X + -4 {
	case 0:
		goto q
	default:
	case 2:
		goto u
	}
	E = 2
	m.StepsLeft = b - 1
	Y = Fn3455(m, h, c+12, c+8, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto s
	}
	o = 28
	p = E
	q = C
	r = h
	goto d
u:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	d = D
	goto i
r:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != 0 {
		s = F
		goto v
	}
	m.StepsLeft = b - 1
	ad = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = ae
v:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(t+(af|s)<<2)))
	if G == -1 {
		goto j
	}
	u = t + G
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if H == d {
		w = u
		goto k
	}
	i = u
	j = H
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != s {
		goto c
	}
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if I != ah {
		goto c
	}
	m.StepsLeft = b - 1
	ai = Fn7207(m, j+16, d+16, I)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		w = i
		goto k
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if J == -1 {
		goto j
	}
	v = t + J
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K != d {
		i = v
		j = K
		goto w
	}
	w = v
k:
	L = w
x:
	f = L
	goto e
j:
	L = 0
	goto x
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = P + (an|g)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto g
	}
	k = P + R
	ao = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ao != g {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ap == 0 {
		x = k
		goto h
	}
z:
	Q = k + 12
	goto y
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if au != 10 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if av != 1 {
		goto m
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aw != 7 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ax == e {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	az = Fn3473(m, l1, ay)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l+-24))) = S
	*(*int32)(unsafe.Add(a, uint32(l+-28))) = aB
	*(*int32)(unsafe.Add(a, uint32(l+-32))) = z
	if S&65280 == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
A:
	*(*int32)(unsafe.Add(a, uint32(l+-8))) = 0
	goto b
}
func Fn6209(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, r, K, s, L, l, t, n, N, u, v, O, P, w, x int32
	var y, z, Q, R, e, S, T, A, f, d, U, B, g, o, C, D int32
	var V, p, E, W, q, h, F, X, Y, Z, i, G, H, aa, ab, ac int32
	var I, ad, ae, af, ag, ah, ai, j, aj, k, ak, al int32
	_ = ah
	J = m.G0
	c = J - 16
	m.G0 = c
	r = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == r {
		goto f
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	w = l
	x = r
	y = l
	z = l
g:
	m.StepsLeft = b - 1
	Fn3421(m, x, y, 0, w, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	A = base.B2i32(T == 92)
	f = S - A
	m.StepsLeft = b - 1
	d = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = e + 16 + A
	o = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto i
	}
	p = 0
j:
	if p == 0 {
		i = B
		goto d
	}
	E = d + 16
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = p - W + -16
	h = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = g + h
	if uint32(g+q) <= uint32(F) {
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(a, uint32(E+h))) = uint8(Y)
	h = h + 1
	goto k
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = R
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 6 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	e = u
	goto c
a:
	m.StepsLeft = b
	return
n:
	v = 1
	m.StepsLeft = b - 1
	O = Fn3453(m, n, c+12, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto m
	}
	w = 4
	x = 9
	y = v
	z = n
	goto g
d:
	G = f - i
	if G == 0 {
		goto o
	}
	base.MemoryCopy(m, d+i+16, g+i, G)
o:
	m.StepsLeft = b - 1
	H = Fn249(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ab&64 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	I = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	if H != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 16
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	ah = Fn3405(m, ag, af, 8399509, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
q:
	p = D
	goto j
i:
	C = o + -1
	D = C + g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if V != 92 {
		o = C
		goto h
	}
	goto q
r:
	i = q
	goto d
l:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(E+q))) = uint8(Z)
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(t+-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+-16))) = H
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn5095(m, j+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ak&64 != 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+40)) = 6
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 262
	goto b
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, G, H, I, h, i, p, q, J, j, u, k, K, r int32
	var s, v, l, f, L, w, x, N, y, e, z, O, P, n, Q, R int32
	var S, T, U, V, o, A, W, X, B, Y, Z, aa, ab, g int32
	var c, C, t, D float64
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(E)
	d = l2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F + -1 {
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
	default:
	case 8:
		goto n
	case 9:
		goto o
	}
	g = -1
c:
	m.StepsLeft = b
	return g
a:
	o = l1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if A&33554432 == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	o = W + -64
	goto p
n:
	m.StepsLeft = b - 1
	Fn3616(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	goto a
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	d = S + 8
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	n = z
f:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto a
m:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = 0
	p = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < p {
		g = i
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 47 < p {
		goto s
	}
	if p != 45 {
		g = i
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((J+-58)&255) < 246 {
		g = i
		goto c
	}
s:
	j = h + 16
	u = l0 + 4
	k = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = base.B2i32(K == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(j+r))))
	if uint32(q) < 2 {
		goto t
	}
	if s == 48 {
		e = k
		goto b
	}
t:
	v = q - r
	if 10 < v {
		e = k
		goto b
	}
	if s < 51 {
		goto u
	}
	if v == 10 {
		e = k
		goto b
	}
u:
	l = r + 1
	f = s + -48
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	if q != l {
		goto w
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L != 45 {
		goto x
	}
	w = 0
	if f+-1 < w {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0 - f
y:
	e = 1
b:
	if e == 0 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, uint32(l0))) = I
		m.StepsLeft = b
		return H
	}
d:
	m.StepsLeft = b
	return 0
w:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j+l))))
	y = (N + -48) & 255
	if 9 < uint32(y) {
		e = k
		goto b
	}
	l = l + 1
	f = f*10 + y
	goto v
x:
	x = 0
	if f < x {
		e = x
		goto b
	}
	goto y
r:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto z
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto A
	}
z:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	C = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), C)), c)
	if base.F64_lt(t, float64(0)) != 0 {
		goto B
	}
	D = t
C:
	n = base.I32_trunc_sat_f64_u(D)
	goto f
A:
	n = base.I32_trunc_sat_f64_s(c)
	goto f
B:
	D = base.F64_add(base.F64_ceil(t), C)
	goto C
D:
	if B == 0 {
		g = 0
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Z = Fn5115(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	m.StepsLeft = b
	return 0
q:
	if A&16777216 != 0 {
		B = 1
		goto E
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	B = base.B2i32(X == 8)
E:
	goto D
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, d, F, aa, ab, G, ac, ad, ae, H, af, i, ag, ah, ai, aj int32
	var ak, c, al, I, am, an, r, e, J, ao, ap, s, t, aq, K, u int32
	var L, k, l, ar, N, as, at, O, v, P, w, n, au, j, av, aw int32
	var ax, ay, az, Q, R, aA, aB, S, aC, T, f, g, x, aD, U, o int32
	var y, aE, aF, p, z, aG, aH, h, A, B, V, aI, aJ, C, D, W int32
	var aK, aL, E, q, X, aM, aN, Y, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY int32
	_, _, _, _, _ = ac, ao, aO, aS, aW
	Z = m.G0
	d = Z - 32
	m.G0 = d
	if l0 == 0 {
		goto f
	}
	F = l1 + -16
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if aa == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = 0
	m.StepsLeft = b - 1
	ac = Fn349(m, l1, ab, F, 8407117, 11, G, 1, l2, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-36))))
	if ae == 0 {
		goto o
	}
	H = 0
	m.StepsLeft = b - 1
	Fn5351(m, H, 8502040, H)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
o:
	i = l1 + -64
	m.StepsLeft = b - 1
	ag = Fn6237(m, d+20, i, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != -1 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	Fn5352(m, aj, l2, 5)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	c = Fn6236(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = l1 + -35
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am != 1 {
		r = 0
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	r = an
q:
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if e == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J != 0 {
		s = J
		goto s
	}
	m.StepsLeft = b - 1
	ao = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = ap
s:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(t+(aq|s)<<2)))
	if K == -1 {
		goto g
	}
	u = t + K
	L = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if L == e {
		w = u
		goto h
	}
	k = u
	l = L
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ar != s {
		goto d
	}
	if l == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if N != as {
		goto d
	}
	m.StepsLeft = b - 1
	at = Fn7207(m, l+16, e+16, N)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		w = k
		goto h
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O == -1 {
		goto g
	}
	v = t + O
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if P != e {
		k = v
		l = P
		goto t
	}
	w = v
h:
	n = w
u:
	if n == 0 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if au != 12 {
		goto v
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az | 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	Q = l1 + -44
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != -1 {
		S = R
		goto w
	}
	m.StepsLeft = b - 1
	Fn6250(m, c, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = aB
w:
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	T = aC + S*12 + 4
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(g) < uint32(f) {
		goto x
	}
	x = g
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = aD & 4
	if U == 0 {
		goto z
	}
	o = g
	y = g<<4 | 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == o {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+y))))
	if aF != 0 {
		h = o
		goto i
	}
	o = o + 1
	y = y + 16
	goto A
j:
	if r == 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aY != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	goto b
r:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aW = Fn5250(m, c, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto j
c:
	m.StepsLeft = b - 1
	Fn6238(m, d+20)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto j
g:
	n = 0
	goto u
v:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	aS = Fn5247(m, c, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
k:
	q = i
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if X&33554432 == 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	q = aM + -64
	goto B
x:
	x = f
	goto y
e:
	goto k
i:
	if uint32(f) <= uint32(h) {
		goto e
	}
	if U == 0 {
		goto D
	}
	A = h
	B = h<<4 + 24
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f+-1 == A {
		goto l
	}
	V = A + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+B))))
	if aJ == 0 {
		A = V
		B = B + 16
		goto E
	}
	E = V
m:
	*(*int32)(unsafe.Add(a, uint32(T))) = E
	goto k
z:
	p = g
	z = g*24 + 8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == p {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+z))))
	if aH != 0 {
		h = p
		goto i
	}
	p = p + 1
	z = z + 24
	goto F
l:
	E = f
	goto m
D:
	C = h
	D = h*24 + 32
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f+-1 == C {
		goto l
	}
	W = C + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+D))))
	if aL == 0 {
		C = W
		D = D + 24
		goto G
	}
	E = W
	goto m
n:
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
H:
	if Y == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aO = Fn6251(m, i, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto n
C:
	if X&16777216 != 0 {
		Y = 1
		goto I
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	Y = base.B2i32(aN == 8)
I:
	goto H
}
func Fn6345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, i, g, l, n, B, C, D, o, E, F, f, G, p, q int32
	var r, H, j, s, I, h, J, d, K, e, L, c, N, O, k, P int32
	var Q, R, S, T, t, U, u, V, v, W, w, X, x, Y, y, Z int32
	var aa int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = i + -88
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto g
	}
	n = 0
	m.StepsLeft = b - 1
	Fn5351(m, n, 8507004, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i+-76))))
	if C&4 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(i+-84)))
	o = *(*int32)(unsafe.Add(a, uint32(l+D*40)))
	E = *(*int32)(unsafe.Add(a, uint32(o)+64))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	f = m.T0[F].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p&65280 == 0 {
		h = f
		goto e
	}
	if p&255 != 10 {
		j = f
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = q + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if H == 0 {
		h = r
		goto e
	}
	j = r
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = j
e:
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l1))) = aa
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	d = Fn6342(m, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	e = Fn6339(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+80))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
l:
	k = 16
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn5301(m, e+k, P, d+k, Q, c+k, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	u = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto c
	}
	if t&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
c:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	w = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto d
	}
	if v&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	if x&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
o:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6371(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, c, w, k, x, l, y, n, z, A, B, C, D int32
	var E, o, p, F, f, G, H, g, I, J, h, K, L, N, q, e int32
	var r, O, P, i, j, Q, s, R int32
	var S, T, U int64
	t = m.G0
	d = t - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c+-48)))
	if w != -1 {
		goto e
	}
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8507004, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	l = c + -80
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y == 0 {
		goto f
	}
	n = c + -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z != 0 {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(c+-84)))
	B = *(*int32)(unsafe.Add(a, uint32(c+-88)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	S = *(*int64)(unsafe.Add(a, uint32(c+-72)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S
	E = *(*int32)(unsafe.Add(a, uint32(c+-120)))
	T = *(*int64)(unsafe.Add(a, uint32(c+-116)))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = E
	o = c + -40
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if F&4 == 0 {
		h = p
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, f, H, int32(152))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if I&64 != 0 {
		h = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	h = f
c:
	K = *(*int32)(unsafe.Add(a, uint32(c+-28)))
	L = *(*int32)(unsafe.Add(a, uint32(c+-32)))
	m.StepsLeft = b - 1
	Fn4818(m, h, K, L, l1, 3, d, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 10 {
		goto h
	}
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r != 1 {
		goto i
	}
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = r + -1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if s&65280 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	goto a
}
func Fn6385(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, e, A, B, C, D, k, E, F, G, H, I, f, d int32
	var J, q, r, l, n, s, t, K, L, u, g, v, h, w, N, O int32
	var P, o, Q, R, S, x, T, p, U, V, W, X, Y, Z, aa, ab int32
	var i, ac, ad, ae, af, ag, ah, j, ai, aj, ak, al, am, an, ao int32
	_, _, _, _, _ = C, G, Q, Y, am
	y = m.G0
	c = y - 48
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6355(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e <= l1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	C = Fn3405(m, B, A, 8512990, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1-e < k {
		goto e
	}
	if k == -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	G = Fn3405(m, F, E, 8512844, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 == I {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, _consts[98]))
	if f == d {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if J&1 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if q != 0 {
		goto i
	}
	w = 0
j:
	if w == 0 {
		goto k
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn6355(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = 0
	m.StepsLeft = b - 1
	Q = Fn349(m, O, P, o, 8467248, 4, o, 1, c+32, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if x == -1 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x <= l1-T {
		goto b
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+64))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Y = Fn6354(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 <= ac {
		j = i
		goto m
	}
	if i == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = ah
m:
	if j == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	am = Fn6354(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aa <= l1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6353(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
d:
	w = h
	goto j
h:
	u = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == d)
	if g == d {
		h = v
		goto d
	}
	if g != 0 {
		u = g
		goto o
	}
	h = v
	goto d
i:
	r = q + 1
	l = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = r + -1
	s = 0
	t = base.B2i32(n != s)
	if n == s {
		h = t
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+284))
	L = *(*int32)(unsafe.Add(a, uint32(K+l)))
	if L != d {
		r = n
		l = l + 4
		goto p
	}
	h = t
	goto d
n:
	m.StepsLeft = b - 1
	Fn6360(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6487(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, z, q, A, j, r, B, k, l, C, c, f, D, s, t int32
	var E, F, G, n, u, g, H, o, e, v, I, w, J, h, i, K int32
	var x, y, L int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	q = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	if p&128 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(j) < 2 {
		goto d
	}
	r = l1 + 16
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r+j+-1))))
	if B != 47 {
		goto d
	}
	k = j
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = k + -1
	if 2 <= uint32(l) {
		goto g
	}
	c = 1
h:
	m.StepsLeft = b - 1
	f = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	s = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if c == s {
		goto i
	}
	base.MemoryCopy(m, t, r, c)
i:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(t+c))) = uint8(E)
	n = c
	u = f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	g = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < 2 {
		o = base.B2i32(n != 0)
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15+g))))
	if H != 47 {
		goto m
	}
	o = g
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	w = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	if v&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
a:
	h = o - base.B2i32(o != 0)
	m.StepsLeft = b - 1
	i = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	y = i + 16
	if h == x {
		goto o
	}
	base.MemoryCopy(m, y, l1+16, h)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(y+h))) = uint8(L)
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if F&64 != 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + 1
p:
	n = j
	u = l1
	goto j
q:
	c = l
	goto h
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14+k))))
	if C == 47 {
		k = l
		goto f
	}
	goto q
m:
	g = g + -1
	goto k
n:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn6523(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, L, c, e, N, O, P, Q, R, x, S, l, T, U, V, W int32
	var X, Y, r, Z, aa, ab, ac, ad, y, ae, af, ag, d, ah, n, ai int32
	var o, aj, z, p, ak, s, f, A, B, C, D, t, E, F, G, u int32
	var H, I, al, g, h, am, v, i, an, w, j, k, ao, J, K, ap int32
	q = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	N = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(q)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 35
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	m.StepsLeft = b - 1
	P = Fn3462(m, O, 8568152, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == -1 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	if R == 0 {
		goto e
	}
	x = 0
	m.StepsLeft = b - 1
	Fn5351(m, x, 8494735, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if T&64 != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
f:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = l
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[104]))
	r = c + 24
	if r == X {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aa
g:
	*(*int32)(unsafe.Add(a, _consts[106])) = Y
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	m.StepsLeft = b - 1
	ac = Fn6484(m, e+-4168, ab)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	y = c + 24
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[105])) = ae
	af = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[106])) = af
	if ac == -1 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	d = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if d&3 == 0 {
		f = d
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ah != 0 {
		goto h
	}
	h = d - d
i:
	if uint32(h) < 2 {
		v = h
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+h+-1))))
	v = h - base.B2i32(am == 47)
j:
	i = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 2 {
		w = base.B2i32(v != 0)
		goto l
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+i+-1))))
	if an != 47 {
		goto m
	}
	w = i
l:
	j = w - base.B2i32(w != 0)
	m.StepsLeft = b - 1
	k = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	J = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	K = k + 16
	if j == J {
		goto n
	}
	base.MemoryCopy(m, K, d, j)
n:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(K+j))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = k
	goto d
b:
	h = g - d
	goto i
a:
	A = f + -5
	B = f + -4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	t = B + C
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = t
		goto o
	}
	G = D
	u = t
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if al != 0 {
		G = I
		u = u + H
		goto p
	}
	g = I
	goto b
h:
	n = d + 1
	if n&3 == 0 {
		f = n
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ai == 0 {
		g = n
		goto b
	}
	o = d + 2
	if o&3 == 0 {
		f = o
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj == 0 {
		g = o
		goto b
	}
	z = 3
	p = d + z
	if p&z == 0 {
		f = p
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ak == 0 {
		g = p
		goto b
	}
	s = d + 4
	if s&3 != 0 {
		g = s
		goto b
	}
	f = s
	goto a
m:
	i = i + -1
	goto k
}
func Fn6524(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, r, s, t, u, j, v, k, e, w, x, y, z, A int32
	var B, f, C, D, E, d, h, F, l, G, H, i, I, J, K, L int32
	var N, n, O, o, P, p, Q, R int32
	var S, T int64
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2097152
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	s = Fn3462(m, r, 8462900, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	if u == 0 {
		goto e
	}
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8494735, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if -1 < k {
		goto f
	}
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(x)
	S = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	y = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	d = e
d:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102]))) = d
	m.StepsLeft = b - 1
	h = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(l)
	G = 25207
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))) = h
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	i = c + 20
	if i == l {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	J = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
g:
	*(*int32)(unsafe.Add(a, _consts[106])) = H
	*(*int32)(unsafe.Add(a, _consts[105])) = 1
	m.StepsLeft = b - 1
	K = Fn6484(m, g+-4168, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))) = N
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	o = O + -1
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
	p = c + 20
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[105])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, _consts[106])) = R
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	A = Fn5314(m, 0, 8512672, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto d
j:
	m.StepsLeft = b - 1
	f = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+26)) = uint8(D)
	T = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = T
	E = int32(*(*uint16)(unsafe.Add(a, _consts[111])))
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(E)
	d = f
	goto d
i:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6767(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, n, K, o, L, k, p, N, q, r, s, t, O, e, d int32
	var P, Q, R, u, S, T, h, U, V, W, v, X, w, Y, x, y int32
	var i, Z, aa, f, ab, ac, ad, z, ae, af, ag, ah, ai, aj, ak, A int32
	var al, am, l, an, ao, ap, B, aq, C, ar, D, E, j, as, at, g int32
	var au, av, aw, F, G, ax, ay, az, H, aA, aB, aC, aD, I, aE, aF int32
	var aG, aH, aI int32
	_, _, _, _, _, _ = S, ae, al, ax, aE, aH
	J = m.G0
	c = J - 80
	m.G0 = c
	n = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == n {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	q = k
	r = n
	s = k
	t = k
h:
	m.StepsLeft = b - 1
	Fn3421(m, r, q, 0, t, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if P == 2 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R + 16
	u = 0
	m.StepsLeft = b - 1
	S = Fn3405(m, u, u, 8408612, c+64)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
g:
	p = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 7 {
		goto i
	}
	q = 1
	r = 9
	s = p
	t = 6
	goto h
a:
	m.StepsLeft = b
	return
j:
	h = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U&4 == h {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(V) <= uint32(h) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = W + 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if X != 0 {
		f = v
		goto d
	}
c:
	f = 0
d:
	if f == 0 {
		goto l
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 7 {
		goto m
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 16
	z = 0
	m.StepsLeft = b - 1
	ae = Fn3405(m, z, z, 8408612, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3471(m, e, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[30]))
	if ai == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ak + 16
	A = 0
	m.StepsLeft = b - 1
	al = Fn3405(m, A, A, 8408612, c+48)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = w + (Y|h)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto c
	}
	i = w + y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Z != h {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		f = i
		goto d
	}
p:
	x = i + 12
	goto o
n:
	l = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if an&4 == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ao) <= uint32(l) {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ap + 16
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aq != 0 {
		g = B
		goto f
	}
e:
	g = 0
f:
	if g == 0 {
		goto r
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if au == 7 {
		goto s
	}
r:
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	F = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + F
	G = 0
	m.StepsLeft = b - 1
	ax = Fn3405(m, G, G, 8408612, c+F)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
s:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	H = e + -16
	m.StepsLeft = b - 1
	aA = Fn6768(m, az, H, l0+16, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD + 16
	I = 0
	m.StepsLeft = b - 1
	aE = Fn3405(m, I, I, 8408612, c+32)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
q:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (ar|l)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto e
	}
	j = C + E
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if as != l {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if at == 0 {
		g = j
		goto f
	}
v:
	D = j + 12
	goto u
t:
	aG = *(*int32)(unsafe.Add(a, _consts[30]))
	if aG != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn6733(m, H, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6770(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, o, K, p, L, k, q, N, r, s, t, u, O, d, e int32
	var l, P, Q, R, S, T, v, U, V, h, W, X, Y, w, Z, x int32
	var aa, y, z, i, ab, ac, f, ad, ae, af, A, ag, ah, ai, aj, ak int32
	var al, am, B, an, ao, n, ap, aq, ar, C, as, D, at, E, F, j int32
	var au, av, g, aw, ax, ay, G, H, az, aA, aB, aC, aD, aE, aF, I int32
	var aG, aH, aI, aJ int32
	_, _, _, _, _, _ = U, ag, an, az, aG, aI
	J = m.G0
	c = J - 80
	m.G0 = c
	o = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == o {
		goto g
	}
	p = 1
	m.StepsLeft = b - 1
	Fn3420(m, p, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	r = k
	s = o
	t = k
	u = k
h:
	m.StepsLeft = b - 1
	Fn3421(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = e + -16
	m.StepsLeft = b - 1
	P = Fn6733(m, l, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if R == 2 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T + 16
	v = 0
	m.StepsLeft = b - 1
	U = Fn3405(m, v, v, 8408612, c+64)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	q = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 7 {
		goto i
	}
	r = 1
	s = 9
	t = q
	u = 6
	goto h
a:
	m.StepsLeft = b
	return
j:
	h = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W&4 == h {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(X) <= uint32(h) {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = Y + 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if Z != 0 {
		f = w
		goto d
	}
c:
	f = 0
d:
	if f == 0 {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 7 {
		goto m
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 16
	A = 0
	m.StepsLeft = b - 1
	ag = Fn3405(m, A, A, 8408612, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3471(m, e, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[30]))
	if ak == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = am + 16
	B = 0
	m.StepsLeft = b - 1
	an = Fn3405(m, B, B, 8408612, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = x + (aa|h)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto c
	}
	i = x + z
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ab != h {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ac == 0 {
		f = i
		goto d
	}
p:
	y = i + 12
	goto o
n:
	n = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ap&4 == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aq) <= uint32(n) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ar + 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if as != 0 {
		g = C
		goto f
	}
e:
	g = 0
f:
	if g == 0 {
		goto r
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aw == 7 {
		goto s
	}
r:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	G = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ay + G
	H = 0
	m.StepsLeft = b - 1
	az = Fn3405(m, H, H, 8408612, c+G)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
s:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	aC = Fn6768(m, aB, l, l0+16, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF + 16
	I = 0
	m.StepsLeft = b - 1
	aG = Fn3405(m, I, I, 8408612, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = D + (at|n)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto e
	}
	j = D + F
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if au != n {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if av == 0 {
		g = j
		goto f
	}
v:
	E = j + 12
	goto u
t:
	m.StepsLeft = b - 1
	aI = Fn6733(m, l, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6823(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, n, f, D, o, d, g, E, F, p, G, H, h, I, J int32
	var q, K, L, i, N, O, r, P, Q, j, R, S, s, T, U, k int32
	var l, t, u, v, w, x, y, z, V, W, X, e, Y, Z, A, B int32
	var aa, ab int32
	C = m.G0
	c = C - 16
	m.G0 = c
	n = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(f+-5) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	t = 1
	u = o
	v = o
e:
	w = t
	x = u
	y = v
	z = 0
f:
	m.StepsLeft = b - 1
	Fn3421(m, w, x, 0, z, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 4
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = W
	m.StepsLeft = b - 1
	Fn5095(m, d+48)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 != 0 {
		A = 6
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
	A = 262
h:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = A
	B = 4
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = B
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = B
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ab
	goto g
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E != 4 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
j:
	h = l0 + 64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I != 6 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
l:
	if f == 2 {
		goto b
	}
	i = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N != 4 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
n:
	if f != 4 {
		goto b
	}
	j = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R != 4 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto b
a:
	m.StepsLeft = b
	return
c:
	t = 9
	u = k
	v = l
	goto e
i:
	p = 1
	m.StepsLeft = b - 1
	G = Fn3446(m, g, c+12, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		k = p
		l = g
		goto c
	}
	goto j
k:
	q = 2
	m.StepsLeft = b - 1
	K = Fn3453(m, h, c+8, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	w = 9
	x = q
	y = h
	z = 4
	goto f
m:
	r = 3
	m.StepsLeft = b - 1
	P = Fn3446(m, i, c+4, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		k = r
		l = i
		goto c
	}
	goto n
o:
	s = 4
	m.StepsLeft = b - 1
	T = Fn3446(m, j, c, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	k = s
	l = j
	goto c
}
func Fn6993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, b, s, g, x, y, z, ab, e, A, ac, k, t, h, B, C int32
	var ad, f, D, ae, p, E, d, F int32
	var G, u, l, i, H, af, I, ag, ah, J, K, v, L, N, O, P int64
	var Q, n, o, j, R, ai, S, aj, ak, T, U, w, V, W, X, Y int64
	var Z, q, r int64
	aa = m.G0
	b = aa - 64
	m.G0 = b
	if l2 != 0 {
		goto f
	}
	G = 0
	p = 10
	q = G
	r = G
b:
	m.StepsLeft = c - 1
	E = Fn6967(m, l0, (l3^-1)&1, l1, q, r, p)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		d = E
		goto a
	}
	F = 0
g:
	m.G0 = b + 64
	m.StepsLeft = c
	return F
a:
	*(*int32)(unsafe.Add(a, _consts[16])) = d
	F = -1
	goto g
f:
	u = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch s + 2 {
	case 0:
		k = 0
		n = u
		goto c
	case 1:
		goto h
	default:
	}
	g = 28
	if 999999999 < uint32(s) {
		d = g
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	if l < 0 {
		d = g
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = b + 32
	i = 0
	H = 1000000000
	z = b + 60
	ab = m.G0
	e = ab - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	if l|int64(-9223372036854775807-1) != i {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
d:
	m.StepsLeft = c - 1
	Fn7264(m, e, H, i, l, i)
	a = m.M
	c = m.StepsLeft
	ag = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(y))) = ah
	m.G0 = e + 48
	J = 0
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	v = J - K&1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if base.B2i32(v^K != J)|base.B2i32(ac != 0) != 0 {
		d = g
		goto a
	}
	if v < 0 {
		d = g
		goto a
	}
	L = 0
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	O = N + base.I64_extend_i32_u(s)
	P = base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(N))) + v
	Q = L - P&1
	if Q^P != L {
		d = g
		goto a
	}
	if Q < 0 {
		d = g
		goto a
	}
	k = 1
	n = O
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	switch t + 2 {
	case 0:
		p = k
		q = n
		r = u
		goto b
	case 1:
		goto k
	default:
	}
	h = 28
	if 999999999 < uint32(t) {
		d = h
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if o < 0 {
		d = h
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	j = 0
	R = 1000000000
	C = b + 28
	ad = m.G0
	f = ad - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if o|int64(-9223372036854775807-1) != j {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
e:
	m.StepsLeft = c - 1
	Fn7264(m, f, R, j, o, j)
	a = m.M
	c = m.StepsLeft
	aj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	m.G0 = f + 48
	T = 0
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = T - U&1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(w^U != T)|base.B2i32(ae != 0) != 0 {
		d = h
		goto a
	}
	if w < 0 {
		d = h
		goto a
	}
	V = 0
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	X = W + base.I64_extend_i32_u(t)
	Y = base.I64_extend_i32_u(base.B2i32(uint64(X) < uint64(W))) + w
	Z = V - Y&1
	if Z^Y != V {
		d = h
		goto a
	}
	if Z < 0 {
		d = h
		goto a
	}
	p = k | 4
	q = n
	r = X
	goto b
h:
	k = 2
	n = 0
	goto c
i:
	if uint64(l) < 2 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn7266(m, e+16, -1, 9223372036854775807, H, i)
	a = m.M
	c = m.StepsLeft
	af = *(*int64)(unsafe.Add(a, uint32(e)+16))
	I = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if i == I {
		goto n
	}
	A = base.B2i32(uint64(I) < uint64(i))
o:
	if A != 0 {
		goto j
	}
	goto d
n:
	A = base.B2i32(uint64(af) < uint64(l))
	goto o
k:
	p = k | 8
	q = n
	r = u
	goto b
l:
	if uint64(o) < 2 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn7266(m, f+16, -1, 9223372036854775807, R, j)
	a = m.M
	c = m.StepsLeft
	ai = *(*int64)(unsafe.Add(a, uint32(f)+16))
	S = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if j == S {
		goto p
	}
	D = base.B2i32(uint64(S) < uint64(j))
q:
	if D != 0 {
		goto m
	}
	goto e
p:
	D = base.B2i32(uint64(ai) < uint64(o))
	goto q
}
func Fn7001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a2, l, Z, aa, a3, ab, ac, c, a4, ad, d, a5, w, a6, x, a7 int32
	var ae, y, a8, H, f, af, ag, ah, ai, I, aj, ak, al, J, am, an int32
	var a9, n, o, ba, z, bb, A, bc, ao, B, bd, K, g, ap, aq, ar int32
	var as, L, at, au, av, N, aw, ax, be, p, ay, az, aA, O, bf, P int32
	var bg, bh, q, aB, bi, bj, bk, Q, aC, h, bl, aD, aE, bm, r, R int32
	var s, aF, C, i, aG, bn, D, bo, aH, aI, bp, aJ, aK, bq, t, j int32
	var aL, aM, S, aN, aO, T, br, e, bs, E, bt, F, bu, aP, G, bv int32
	var U, k, aQ, aR, aS, aT, V, aU, aV, aW, W, aX, aY, bw, u, aZ int32
	var X, bx, by, Y, bz, a0, a1, bA, v int32
	_, _, _, _ = bg, bi, bk, bA
	a2 = m.G0
	l = a2 - 16
	m.G0 = l
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch Z + -46 {
	case 0:
		goto m
	case 1:
		Q = l0
		goto h
	default:
	}
	if Z != 0 {
		c = l0
		goto j
	}
k:
	ac = *(*int32)(unsafe.Add(b, _consts[25]))
	if ac != 0 {
		Q = ac
		goto h
	}
n:
	*(*int32)(unsafe.Add(b, _consts[16])) = 48
	v = -1
g:
	m.G0 = l + 16
	m.StepsLeft = a
	return v
o:
	br = *(*int32)(unsafe.Add(b, uint32(l3)))
	e = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if e&3 == 0 {
		k = e
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bs != 0 {
		goto p
	}
	aZ = e - e
q:
	X = aZ + 1
	if uint32(br) < uint32(X) {
		goto r
	}
	bx = *(*int32)(unsafe.Add(b, uint32(l2)))
	a0 = e
	a1 = bx
s:
	m.StepsLeft = a - 1
	bA = Fn7214(m, a1, a0)
	b = m.M
	a = m.StepsLeft
	v = T
	goto g
h:
	m.StepsLeft = a - 1
	Fn7026(m)
	b = m.M
	a = m.StepsLeft
	aC = Q + -1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = aC + 1
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if bl == 47 {
		aC = h
		goto t
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(b, _consts[112]))
	if aE == aD {
		goto u
	}
	bm = *(*int32)(unsafe.Add(b, _consts[113]))
	r = aD
	R = aE
	s = -1
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = bm + R<<3
	C = *(*int32)(unsafe.Add(b, uint32(aF+-8)))
	m.StepsLeft = a - 1
	i = Fn7221(m, C)
	b = m.M
	a = m.StepsLeft
	if s == -1 {
		goto w
	}
	if uint32(i) <= uint32(r) {
		t = r
		j = s
		goto i
	}
w:
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if i != 0 {
		goto x
	}
	if aG&255 != 47 {
		goto l
	}
x:
	m.StepsLeft = a - 1
	bn = Fn7207(m, h, C, i)
	b = m.M
	a = m.StepsLeft
	if bn != 0 {
		t = r
		j = s
		goto i
	}
	if i == 0 {
		aJ = aG
		goto y
	}
	D = i
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(C+-1+D))))
	if bo != 47 {
		aI = D
		goto A
	}
	aH = D + -1
	if aH != 0 {
		D = aH
		goto z
	}
	aI = 0
A:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(h+aI))))
	aJ = bp
y:
	aK = aJ & 255
	if aK == 47 {
		goto l
	}
	if aK != 0 {
		t = r
		j = s
		goto i
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1))) = C
	bq = *(*int32)(unsafe.Add(b, uint32(aF+-4)))
	t = i
	j = bq
i:
	aL = R + -1
	if aL != 0 {
		r = t
		R = aL
		s = j
		goto v
	}
	if j != -1 {
		goto B
	}
u:
	*(*int32)(unsafe.Add(b, _consts[16])) = 44
	T = -1
C:
	if T != -1 {
		goto o
	}
	v = -1
	goto g
j:
	a4 = 0
	ad = *(*int32)(unsafe.Add(b, _consts[114]))
	d = *(*int32)(unsafe.Add(b, _consts[25]))
	if d&3 == a4 {
		f = d
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if a5 != 0 {
		goto D
	}
	o = d - d
E:
	if c&3 == 0 {
		g = c
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ba != 0 {
		goto F
	}
	ay = c - c
G:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(d+o+-1))))
	aA = base.B2i32(az != 47)
	O = o + ay + aA + 1
	bf = *(*int32)(unsafe.Add(b, _consts[115]))
	if uint32(O) <= uint32(bf) {
		q = ad
		aB = d
		goto H
	}
	m.StepsLeft = a - 1
	P = Fn7241(m, ad, O)
	b = m.M
	a = m.StepsLeft
	if P == 0 {
		goto n
	}
	bg = 0
	*(*int32)(unsafe.Add(b, _consts[115])) = O
	*(*int32)(unsafe.Add(b, _consts[114])) = P
	bh = *(*int32)(unsafe.Add(b, _consts[25]))
	q = P
	aB = bh
H:
	m.StepsLeft = a - 1
	bi = Fn7214(m, q, aB)
	b = m.M
	a = m.StepsLeft
	if az == 47 {
		goto I
	}
	bj = 47
	*(*uint16)(unsafe.Add(b, uint32(q+o))) = uint16(bj)
I:
	m.StepsLeft = a - 1
	bk = Fn7214(m, q+o+aA, c)
	b = m.M
	a = m.StepsLeft
	Q = q
	goto h
m:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if aa == 0 {
		goto k
	}
	if aa == 47 {
		goto J
	}
	ab = 0
K:
	c = l0 + ab
	goto j
J:
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if a3 == 0 {
		goto k
	}
	ab = 2
	goto K
d:
	o = n - d
	goto E
b:
	af = f + -5
	ag = f + -4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = 4
	ai = af + ah
	I = ag + ah
	aj = *(*int32)(unsafe.Add(b, uint32(I)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = I
		goto L
	}
	al = ai
	J = I
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 1
	an = al + am
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if a9 != 0 {
		al = an
		J = J + am
		goto M
	}
	n = an
	goto d
D:
	w = d + 1
	if w&3 == 0 {
		f = w
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a6 == 0 {
		n = w
		goto d
	}
	x = d + 2
	if x&3 == 0 {
		f = x
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if a7 == 0 {
		n = x
		goto d
	}
	ae = 3
	y = d + ae
	if y&ae == 0 {
		f = y
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if a8 == 0 {
		n = y
		goto d
	}
	H = d + 4
	if H&3 != 0 {
		n = H
		goto d
	}
	f = H
	goto b
e:
	ay = p - c
	goto G
c:
	ap = g + -5
	aq = g + -4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 4
	as = ap + ar
	L = aq + ar
	at = *(*int32)(unsafe.Add(b, uint32(L)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = L
		goto N
	}
	av = as
	N = L
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = 1
	ax = av + aw
	be = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if be != 0 {
		av = ax
		N = N + aw
		goto O
	}
	p = ax
	goto e
F:
	z = c + 1
	if z&3 == 0 {
		g = z
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bb == 0 {
		p = z
		goto e
	}
	A = c + 2
	if A&3 == 0 {
		g = A
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bc == 0 {
		p = A
		goto e
	}
	ao = 3
	B = c + ao
	if B&ao == 0 {
		g = B
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bd == 0 {
		p = B
		goto e
	}
	K = c + 4
	if K&3 != 0 {
		p = K
		goto e
	}
	g = K
	goto c
B:
	aM = h + t + -1
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = aM + 1
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if aN == 47 {
		aM = S
		goto P
	}
	if aN != 0 {
		goto Q
	}
	aO = 8558067
R:
	*(*int32)(unsafe.Add(b, uint32(l+12))) = aO
	T = j
	goto C
Q:
	aO = S
	goto R
r:
	if l4 != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(b, _consts[16])) = 68
	v = -1
	goto g
f:
	aZ = u - e
	goto q
a:
	aQ = k + -5
	aR = k + -4
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = 4
	aT = aQ + aS
	V = aR + aS
	aU = *(*int32)(unsafe.Add(b, uint32(V)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = V
		goto T
	}
	aW = aT
	W = V
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = 1
	aY = aW + aX
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bw != 0 {
		aW = aY
		W = W + aX
		goto U
	}
	u = aY
	goto f
p:
	E = e + 1
	if E&3 == 0 {
		k = E
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bt == 0 {
		u = E
		goto f
	}
	F = e + 2
	if F&3 == 0 {
		k = F
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bu == 0 {
		u = F
		goto f
	}
	aP = 3
	G = e + aP
	if G&aP == 0 {
		k = G
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bv == 0 {
		u = G
		goto f
	}
	U = e + 4
	if U&3 != 0 {
		u = U
		goto f
	}
	k = U
	goto a
S:
	by = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Y = Fn7241(m, by, X)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		*(*int32)(unsafe.Add(b, _consts[16])) = 48
		v = -1
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = X
	*(*int32)(unsafe.Add(b, uint32(l2))) = Y
	bz = *(*int32)(unsafe.Add(b, uint32(l)+12))
	a0 = bz
	a1 = Y
	goto s
}
func Fn7057(m *base.Module, l0 int64, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, u, d, v, U, e, j, w, V, f, k, x, W, g, y, b int32
	var l, z, A, B, n, C, h, D, X, o, E, F, G, H, i, Y int32
	var I, J, Z, K, p int32
	var L, N, O, q, P, r, Q, R, s, S, T int64
	t = -1
	if uint64(l0+-67908586878892801) < 18310926899920143615 {
		p = t
	} else {
		L = l0 + -951868800
		N = 86400
		O = base.I64_div_s(L, N)
		q = L - O*N
		P = 63
		r = q>>(uint(P)%64) + O
		Q = 146097
		R = base.I64_div_s(r, Q)
		s = r - R*Q
		u = base.I32_wrap_i64(s)
		if s < 0 {
			d = u + 146097
		} else {
			d = u
		}
		v = 36524
		U = base.I32_div_u_s(d, v)
		if uint32(d+-146096) < uint32(v) {
			e = 3
		} else {
			e = U
		}
		j = e*-36524 + d
		w = 1461
		V = base.I32_div_s(j, w)
		if uint32(j+-36525) < uint32(w) {
			f = 24
		} else {
			f = V
		}
		k = f*-1461 + j
		x = 365
		W = base.I32_div_s(k, x)
		if uint32(k+-1460) < uint32(x) {
			g = 3
		} else {
			g = W
		}
		y = 31
		S = base.I64_rem_s(r+3, int64(7))
		b = g*-365 + k
		if b < y {
			h = 0
			D = b
		} else {
			l = 0
			z = y
			A = b
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				B = l + 1
				n = A - z
				C = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[116]))))
				if C <= n {
					l = B
					z = C
					A = n
					continue
				}
				break
				break
			}
			h = B
			D = n
		}
		X = base.B2i32(9 < uint32(h))
		T = (s>>(uint(P)%64)+R)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(X)
		if uint64(T+-2147483548) < 18446744069414584320 {
			p = t
		} else {
			o = 0
			if b < 306 {
				E = b + base.B2i32(g == o)&(base.B2i32(e == o)|base.B2i32(f != o)) + 59
			} else {
				E = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = E
			F = base.I32_wrap_i64(S)
			if S < 0 {
				G = F + 7
			} else {
				G = F
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = G
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = D + 1
			H = base.I32_wrap_i64(q)
			if q < 0 {
				i = H + 86400
			} else {
				i = H
			}
			Y = base.I32_div_u_s(i, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(T) + 100
			I = 60
			J = base.I32_div_u_s(i, I)
			Z = base.I32_rem_u_s(J, I)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z
			if 9 < uint32(h) {
				K = -10
			} else {
				K = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = K + h
			*(*int32)(unsafe.Add(a, uint32(l1))) = i - J*60
			p = 0
		}
	}
	m.StepsLeft = c
	return p
}
func Fn7102(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(d) < 1141899264 {
		goto c
	}
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
b:
	return g
c:
	if 1071382527 < uint32(d) {
		goto d
	}
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if 1071382527 < uint32(d) {
		goto e
	}
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
d:
	c = base.F64_abs(l0)
	if 1072889855 < uint32(d) {
		goto f
	}
	if 1072037887 < uint32(d) {
		goto g
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	if 1073971199 < uint32(d) {
		goto h
	}
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
	e = 1
	goto a
h:
	a = base.F64_div(float64(-1), c)
	e = 3
	goto a
e:
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[117])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[118])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto i
	}
	n = l
j:
	g = n
	goto b
i:
	n = base.F64_neg(l)
	goto j
}
func Fn7118(m *base.Module, l0 float64, l1 float64) float64 {
	a := m.StepsLeft
	var c, h, b, v, w, x, y, i, z, A, B, j, k, l, C, D int64
	var n, o, d, p, E, q, F int64
	var G, r, H, I, J, K, s, e, L, M, N, t, f, O, P, u int32
	var Q, R, g int32
	var S, T float64
	c = base.I64_reinterpret_f64(l1)
	h = c << 1
	if h == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	b = base.I64_reinterpret_f64(l0)
	G = 2047
	r = base.I32_wrap_i64(int64(uint64(b)>>52)) & G
	if r != G {
		goto e
	}
a:
	S = base.F64_mul(l0, l1)
	m.StepsLeft = a
	return base.F64_div(S, S)
e:
	v = b << 1
	if uint64(h) < uint64(v) {
		goto f
	}
	if v == h {
		goto g
	}
	T = l0
h:
	m.StepsLeft = a
	return T
f:
	H = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if r != 0 {
		goto i
	}
	I = 0
	w = b << 12
	if w < 0 {
		s = I
		goto j
	}
	x = w
	J = I
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = J + -1
	y = x << 1
	if -1 < y {
		x = y
		J = K
		goto k
	}
	s = K
j:
	i = b << (uint(base.I64_extend_i32_u(1-s)) % 64)
	e = s
l:
	if H != 0 {
		goto m
	}
	L = 0
	z = c << 12
	if z < 0 {
		t = L
		goto n
	}
	A = z
	M = L
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = M + -1
	B = A << 1
	if -1 < B {
		A = B
		M = N
		goto o
	}
	t = N
n:
	j = c << (uint(base.I64_extend_i32_u(1-t)) % 64)
	f = t
p:
	if e <= f {
		n = i
		u = e
		goto b
	}
	k = i
	O = e
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = k - j
	if l < 0 {
		C = k
		goto c
	}
	if l != 0 {
		C = l
		goto c
	}
	m.StepsLeft = a
	return base.F64_mul(l0, float64(0))
g:
	T = base.F64_mul(l0, float64(0))
	goto h
i:
	i = b&4503599627370495 | 4503599627370496
	e = r
	goto l
m:
	j = c&4503599627370495 | 4503599627370496
	f = H
	goto p
b:
	o = n - j
	if o < 0 {
		d = n
		goto d
	}
	if o != 0 {
		d = o
		goto d
	}
	m.StepsLeft = a
	return base.F64_mul(l0, float64(0))
r:
	n = D
	u = f
	goto b
c:
	D = C << 1
	P = O + -1
	if f < P {
		k = D
		O = P
		goto q
	}
	goto r
d:
	if 4503599627370495 < uint64(d) {
		q = d
		g = u
		goto s
	}
	p = d
	Q = u
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = Q + -1
	E = p << 1
	if uint64(p) < 2251799813685248 {
		p = E
		Q = R
		goto t
	}
	q = E
	g = R
s:
	if g < 1 {
		goto u
	}
	F = q + -4503599627370496 | base.I64_extend_i32_u(g)<<52
v:
	m.StepsLeft = a
	return base.F64_reinterpret_i64(F | b&int64(-9223372036854775807-1))
u:
	F = int64(uint64(q) >> (uint(base.I64_extend_i32_u(1-g)) % 64))
	goto v
}
func Fn7125(m *base.Module, l0 float64) float64 {
	var a, k, l, d int64
	var n, e, f, o int32
	var p, q, b, g, h, r, s, t, i, j, c, u, v float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370495 < a {
		goto c
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto d
	}
	return base.F64_div(float64(-1), base.F64_mul(l0, l0))
b:
	return v
a:
	o = f + 614242
	p = base.F64_convert_i32_s(e + int32(uint32(o)>>20))
	q = base.F64_mul(p, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(o&1048575+1072079006)<<32|d&4294967295), float64(-1))
	g = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, g)) & -4294967296)
	r = float64(0.4342944818781689)
	s = base.F64_mul(h, r)
	t = base.F64_add(q, s)
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(b, h), g))
	v = base.F64_add(t, base.F64_add(base.F64_add(s, base.F64_sub(q, t)), base.F64_add(base.F64_mul(u, r), base.F64_add(base.F64_mul(p, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(u, h), float64(2.5082946711645275e-11))))))
	goto b
e:
	l = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	d = l
	e = -1077
	f = base.I32_wrap_i64(int64(uint64(l) >> 32))
	goto a
c:
	if 9218868437227405311 < uint64(a) {
		v = l0
		goto b
	}
	n = -1023
	k = int64(uint64(a) >> 32)
	if k == 1072693248 {
		goto f
	}
	d = a
	e = n
	f = base.I32_wrap_i64(k)
	goto a
d:
	if -1 < a {
		goto e
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
f:
	if base.I32_wrap_i64(a) != 0 {
		d = a
		e = n
		f = 1072693248
		goto a
	}
	return float64(0)
}
func Fn7126(m *base.Module, l0 float64) float64 {
	var c, h int64
	var d, i, j, k, a, l, n, f, o, g, b, p float64
	var e int32
	c = base.I64_reinterpret_f64(l0)
	if 4601133429810003967 < c {
		goto d
	}
	if uint64(c) < 13830554455654793216 {
		goto e
	}
	if base.F64_eq(l0, float64(-1)) != 0 {
		p = math.Float64frombits(uint64(0xfff0000000000000))
		goto a
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
a:
	return p
b:
	f = base.F64_div(a, base.F64_add(a, float64(2)))
	o = base.F64_mul(a, base.F64_mul(a, float64(0.5)))
	g = base.F64_mul(f, f)
	b = base.F64_mul(g, g)
	p = base.F64_add(base.F64_mul(l, float64(0.6931471803691238)), base.F64_add(a, base.F64_sub(base.F64_add(base.F64_mul(f, base.F64_add(o, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), n), o)))
	goto a
c:
	d = base.F64_add(l0, float64(1))
	h = base.I64_reinterpret_f64(d)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) + 614242
	if 1129316351 < uint32(e) {
		j = float64(0)
		goto f
	}
	if 1074790399 < uint32(e) {
		goto g
	}
	i = base.F64_sub(l0, base.F64_add(d, float64(-1)))
h:
	j = base.F64_div(i, d)
f:
	k = base.F64_convert_i32_s(int32(uint32(e)>>20) + -1023)
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(e&1048575+1072079006)<<32|h&4294967295), float64(-1))
	l = k
	n = base.F64_add(base.F64_mul(k, float64(1.9082149292705877e-10)), j)
	goto b
d:
	if uint64(c) <= 9218868437227405311 {
		goto c
	}
	return l0
e:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(c)>>31)))) {
		return l0
	}
	if 13822319959671308288 <= uint64(c) {
		goto c
	}
	a = l0
	l = float64(0)
	n = float64(0)
	goto b
g:
	i = base.F64_add(base.F64_sub(l0, d), float64(1))
	goto h
}
func Fn7224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var F, G, H, r, i, I, s, J, K, t, j, L, u, N, v, w int32
	var k, O, x, P, Q, R, e, b, c, h, ad, l, y, n, z, S int32
	var T, U, V, A, B, o, p, W, X, Y, C, D, q, Z, aa, ab int32
	var ac, E, f, g int32
	if (l1^l0)&3 == 0 {
		goto i
	}
	B = l1
	o = l2
	p = l0
d:
	if o == 0 {
		E = p
		goto c
	}
	W = B
	X = o
	Y = p
j:
	C = W
	D = X
	q = Y
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(Z)
	if Z != 0 {
		goto l
	}
	f = q
	g = D
a:
	if g == 0 {
		goto m
	}
	base.MemoryFill(m, f, int32(0), g)
m:
	m.StepsLeft = d
	return f
c:
	f = E
	g = 0
	goto a
i:
	F = base.B2i32(l2 != 0)
	if l1&3 != 0 {
		goto n
	}
	e = l1
	b = l2
	c = l0
	h = F
b:
	if h == 0 {
		E = c
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 0 {
		goto o
	}
	f = c
	g = b
	goto a
n:
	if l2 == 0 {
		e = l1
		b = l2
		c = l0
		h = F
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	if G == 0 {
		f = l0
		g = l2
		goto a
	}
	H = 1
	r = l0 + H
	i = l2 + -1
	I = 0
	s = l1 + H
	if s&3 == I {
		goto e
	}
	if i == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(J)
	if J == 0 {
		f = r
		g = i
		goto a
	}
	K = 2
	t = l0 + K
	j = l2 + -2
	L = 0
	u = l1 + K
	if u&3 == L {
		goto f
	}
	if j == 0 {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(N)
	if N == 0 {
		f = t
		g = j
		goto a
	}
	v = 3
	w = l0 + v
	k = l2 + -3
	O = 0
	x = l1 + v
	if x&v == O {
		goto g
	}
	if k == 0 {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(P)
	if P == 0 {
		f = w
		g = k
		goto a
	}
	Q = 4
	R = l2 + -4
	e = l1 + Q
	b = R
	c = l0 + Q
	h = base.B2i32(R != 0)
	goto b
e:
	e = s
	b = i
	c = r
	h = base.B2i32(i != I)
	goto b
f:
	e = u
	b = j
	c = t
	h = base.B2i32(j != L)
	goto b
g:
	e = x
	b = k
	c = w
	h = base.B2i32(k != O)
	goto b
o:
	if uint32(b) < 4 {
		B = e
		o = b
		p = c
		goto d
	}
	l = e
	y = b
	n = c
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	S = -2139062144
	if (16843008-z|z)&S != S {
		W = l
		X = y
		Y = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	T = 4
	U = n + T
	V = l + T
	A = y + -4
	if 3 < uint32(A) {
		l = V
		y = A
		n = U
		goto p
	}
	B = V
	o = A
	p = U
	goto d
h:
	E = ab
	goto c
l:
	aa = 1
	ab = q + aa
	ac = D + -1
	if ac != 0 {
		C = C + aa
		D = ac
		q = ab
		goto k
	}
	goto h
	goto h
}
func Fn7259(m *base.Module, l0 int64, l1 int64) float32 {
	b := m.M
	var K, a, g, n, w, e, L, x, y, N, p, c, z, A, h, B int32
	var o, C, f, O, D, i, j int32
	var k, l, q, E, d, F, r, s, P, Q, G, t, u, H, R, I int64
	var v, J int64
	_, _ = L, N
	K = m.G0
	a = K - 32
	m.G0 = a
	k = l1 & 281474976710655
	l = int64(uint64(l1)>>48) & 32767
	g = base.I32_wrap_i64(l)
	if 253 < uint32(g+-16257) {
		goto g
	}
	n = base.I32_wrap_i64(int64(uint64(k) >> 25))
	q = l1 & 33554431
	E = 16777216
	if q == E {
		goto h
	}
	w = base.B2i32(uint64(q) < uint64(E))
i:
	if w != 0 {
		goto j
	}
	e = n + 1
b:
	L = base.B2i32(8388607 < uint32(e))
	if 8388607 < uint32(e) {
		goto k
	}
	x = e
l:
	if 8388607 < uint32(e) {
		goto m
	}
	y = -16256
n:
	i = y + g
	j = x
a:
	m.G0 = a + 32
	return base.F32_reinterpret_i32(i<<23 | base.I32_wrap_i64(int64(uint64(l1)>>32))&-2147483648 | j)
g:
	if l0|k == 0 {
		goto c
	}
	if l != 32767 {
		goto c
	}
	i = 255
	j = base.I32_wrap_i64(int64(uint64(k)>>25)) | 4194304
	goto a
j:
	if l0|(q^16777216) != 0 {
		e = n
		goto b
	}
	e = n&1 + n
	goto b
h:
	w = base.B2i32(l0 == 0)
	goto i
k:
	x = 0
	goto l
m:
	y = -16255
	goto n
c:
	if !(uint32(g) <= 16510) {
		i = 255
		j = 0
		goto a
	}
	N = base.B2i32(l == 0)
	if l == 0 {
		goto o
	}
	p = 16257
p:
	c = p - g
	if !(c <= 112) {
		z = 0
		i = z
		j = z
		goto a
	}
	if l == 0 {
		goto q
	}
	d = k | 281474976710656
r:
	if p == g {
		B = 0
		goto s
	}
	A = a + 16
	h = 128 - c
	if h&64 == 0 {
		goto t
	}
	r = 0
	s = l0 << (uint(base.I64_extend_i32_u(h+-64)) % 64)
d:
	*(*int64)(unsafe.Add(b, uint32(A))) = r
	*(*int64)(unsafe.Add(b, uint32(A)+8)) = s
	P = *(*int64)(unsafe.Add(b, uint32(a)+16))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+24))
	B = base.B2i32(P|Q != 0)
s:
	if c&64 == 0 {
		goto u
	}
	t = int64(uint64(d) >> (uint(base.I64_extend_i32_u(c+-64)) % 64))
	u = 0
e:
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	H = *(*int64)(unsafe.Add(b, uint32(a)+8))
	o = base.I32_wrap_i64(int64(uint64(H) >> 25))
	R = *(*int64)(unsafe.Add(b, uint32(a)))
	I = R | base.I64_extend_i32_u(B)
	v = H & 33554431
	J = 16777216
	if v == J {
		goto v
	}
	C = base.B2i32(uint64(v) < uint64(J))
w:
	if C != 0 {
		goto x
	}
	f = o + 1
f:
	O = base.B2i32(8388607 < uint32(f))
	if 8388607 < uint32(f) {
		goto y
	}
	D = f
z:
	i = O
	j = D
	goto a
o:
	p = 16256
	goto p
q:
	d = k
	goto r
t:
	if h == 0 {
		r = l0
		s = d
		goto d
	}
	F = base.I64_extend_i32_u(h)
	r = l0 << (uint(F) % 64)
	s = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(64-h))%64)) | d<<(uint(F)%64)
	goto d
u:
	if c == 0 {
		t = l0
		u = d
		goto e
	}
	G = base.I64_extend_i32_u(c)
	t = d<<(uint(base.I64_extend_i32_u(64-c))%64) | int64(uint64(l0)>>(uint(G)%64))
	u = int64(uint64(d) >> (uint(G) % 64))
	goto e
x:
	if I|(v^16777216) != 0 {
		f = o
		goto f
	}
	f = o&1 + o
	goto f
v:
	C = base.B2i32(I == 0)
	goto w
y:
	D = f ^ 8388608
	goto z
}
