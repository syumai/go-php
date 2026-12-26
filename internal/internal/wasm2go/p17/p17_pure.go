package p17

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p16"
	"unsafe"
)

func Fn114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, am, d, J, an, ao, K, ap, r, g, aq, ar, as, s, L, at int32
	var h, N, au, t, av, aw, ax, ay, az, O, P, aA, aB, l, aC, aD int32
	var aE, Q, aF, R, aG, S, T, n, aH, aI, u, v, aJ, U, V, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, i, W, aT, aU, X, Y, aV, Z int32
	var aW, w, x, y, j, aX, aa, aY, z, aZ, k, a0, ab, a1, a2, a3 int32
	var A, ac, a4, a5, a6, a7, o, a8, ad, a9, p, B, C, D, E, ae int32
	var af, ba, ag, bb, e, F, ah, c, bc, bd, ai, aj, be, G, bf, H int32
	var bg, ak, bh, I, bi, bj, f int32
	var bk, al int64
	_, _ = aB, a4
	q = l4
	am = m.G0
	d = am - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if an != 1 {
		goto e
	}
	if l1 == J {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 16
	K = 0
	m.StepsLeft = b - 1
	Fn5351(m, K, 8465977, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = K
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return f
e:
	r = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if g == 0 {
		goto n
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aq != 1 {
		r = g
		goto f
	}
	if g == J {
		r = g
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as + s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar + s
	L = 0
	m.StepsLeft = b - 1
	Fn5351(m, L, 8429739, d+s)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		f = L
		goto b
	}
a:
	m.StepsLeft = b
	return 0
n:
	if l0 == 0 {
		goto o
	}
	h = l0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if N == 0 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(N)+10)))
	if au == 0 {
		goto g
	}
	t = 0
	m.StepsLeft = b - 1
	Fn5351(m, t, 8454025, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = t
	goto b
h:
	if F == 0 {
		f = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah | -2147483648
	if q&1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah | -1073741824
q:
	m.StepsLeft = b - 1
	c = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bd
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bk
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	ai = 11253396
	if base.I32_wrap_i64(al) != ai {
		goto r
	}
	m.StepsLeft = b - 1
	aj = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.MemoryCopy(m, aj, ai, int32(152))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
r:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H == 0 {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bh
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	if ak&65280 == 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bi + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(q)
	m.StepsLeft = b - 1
	Fn116(m, e, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	f = e
	goto b
i:
	m.StepsLeft = b - 1
	o = Fn3221(m, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	p = a9
	B = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = p<<2 + -4
	D = p
	E = o + 28 + p<<4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D < 1 {
		e = o
		F = B
		goto h
	}
	ae = D + -1
	af = -4
	*(*int64)(unsafe.Add(a, uint32(E+af))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+180))
	ag = *(*int32)(unsafe.Add(a, uint32(ba+C)))
	if ag == 0 {
		C = C + af
		D = ae
		E = E + -16
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(o+32+(bb+-32)&-16)+12)) = 5
	p = ae
	B = B + 1
	goto v
c:
	f = 0
	goto b
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ac&268435539 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	a4 = Fn3473(m, d+32, l1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
y:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(P) < 1073741824 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P & 1073741823
	m.StepsLeft = b - 1
	Fn111(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS & -257
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(W) < 2 {
		Z = i
		goto B
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aT&64 != 0 {
		X = i
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + -1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = aU
C:
	m.StepsLeft = b - 1
	Y = Fn5221(m, X)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = Y
B:
	m.StepsLeft = b - 1
	Fn5259(m, Z, 3)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
A:
	w = 0
	x = w
	y = w
	j = w
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aX <= x {
		e = l0
		F = j
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)+180))
	z = *(*int32)(unsafe.Add(a, uint32(aY+y)))
	if z == 0 {
		A = j
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	k = l0 + 32 + (aZ+-32)&-16
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ab&128 == 0 {
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if a1&2 != 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if (a2|ab)&32 != 0 {
		A = j
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn3217(m, l0, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
E:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 5
	A = j + 1
j:
	x = x + 1
	y = y + 4
	j = A
	goto D
g:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aw&-1073741824 != 1073741824 {
		goto y
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	if ax&64 == 0 {
		O = h
		goto F
	}
	m.StepsLeft = b - 1
	ay = Fn108(m, h)
	a = m.M
	b = m.StepsLeft
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	O = az
F:
	h = O
	goto p
z:
	aB = 11253036
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if aC&4 == 0 {
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(aD) <= uint32(l) {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = aE + l<<4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aF != 0 {
		u = Q
		goto m
	}
l:
	u = 0
m:
	if u == 0 {
		goto H
	}
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8499596, v)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	f = v
	goto b
H:
	if 15 < uint32(q) {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U&256 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aK != 2 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+188))
	if aM == 0 {
		goto d
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U | 256
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ + -1
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	if aR != 0 {
		goto c
	}
	goto d
G:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	S = R + (aG|l)<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == -1 {
		goto l
	}
	n = R + T
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != l {
		goto K
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aI == 0 {
		u = n
		goto m
	}
K:
	S = n + 12
	goto J
x:
	if ac&4096 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	a6 = Fn3467(m, l1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn823(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, e, o, p, q, r, s, c, f, t, g, h, u, v, i int32
	var w, j, k, x, y, z, A, l, B, C int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	q = Fn5417(m, o, p<<4)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(s))) = q
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == c {
		g = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = f - t
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u+v<<4+-12))) = g
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		j = c
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = w
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*uint8)(unsafe.Add(a, uint32(x+y<<4+-8))) = uint8(j)
	m.StepsLeft = b - 1
	z = Fn5425(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		B = *(*int32)(unsafe.Add(a, uint32(l)))
		C = *(*int32)(unsafe.Add(a, uint32(l)+8))
		*(*int32)(unsafe.Add(a, uint32(B+C<<4+-4))) = z
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aJ, c, aK, aL, E, F, G, H, u, d, f, g, v, w, o, e int32
	var V, I, x, J, W, j, aM, K, aN, X, Y, Z, aa, ab, ac, y int32
	var z, p, A, i, k, B, ad, aO, aP, L, ae, aQ, N, q, af, ag int32
	var ah, O, h, r, ai, aj, C, ak, al, P, am, an, ao, aR, aS, ap int32
	var aT, aU, aV, aq, D, ar, as, aW, at, s, au, aX, av, aw, ax, aY int32
	var l, ay, az, aZ, a0, aA, n, aB, aC, a1, t, a2, a3, a4, Q, aD int32
	var R, S, aE, aF, a5, T, aG, U, aH, a6, aI, a7 int32
	_ = aO
	aJ = m.G0
	c = aJ - 144
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = l0
	if 17 <= l1 {
		goto r
	}
	E = 16
	F = c + 64
s:
	G = E
	H = F
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G != 0 {
		goto u
	}
	u = 0
	d = l0
	f = E
	g = F
	v = u
	w = u
	o = u
	e = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if V == 0 {
		goto v
	}
	I = d + 1
	if V != 37 {
		d = I
		goto c
	}
	x = d + 2
	J = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if J == 37 {
		d = x
		goto c
	}
	if J != 42 {
		goto w
	}
	W = d + 3
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = W
	y = x
	z = W
	p = v
	A = w
	i = o
	k = e
	B = 1
g:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if 9 < uint32((ad+-48)&255) {
		N = y
		q = z
		af = ad
		goto x
	}
	m.StepsLeft = a - 1
	aO = Fn7203(m, z+-1, c+140, 10)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+140))
	ae = L + 1
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = ae
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	N = L
	q = ae
	af = aQ
x:
	ag = af & 255
	switch ag + -104 {
	case 0, 4:
		goto h
	case 1, 2, 3:
		O = N
		h = q
		goto i
	default:
	}
	if ag == 76 {
		goto h
	}
	O = N
	h = q
i:
	if base.B2i32(l1 == 0)|B != 0 {
		goto y
	}
	if l1 <= i {
		goto z
	}
y:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	ai = r + -99
	if 21 < uint32(ai) {
		goto j
	}
	if int32(1)<<(uint(ai)%32)&2431071 == 0 {
		goto j
	}
k:
	aA = h
A:
	if B != 0 {
		d = aA
		v = p
		w = A
		o = i
		e = k
		goto c
	}
	if i < f {
		aG = f
		U = g
		goto l
	}
	if k != 0 {
		goto B
	}
	n = f + 16
C:
	if g != c+64 {
		goto D
	}
	aB = 0
	m.StepsLeft = a - 1
	aC = Fn5419(m, n, 4, aB)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	t = aB
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 64 {
		Q = aC
		goto m
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(c+64+t)))
	*(*int32)(unsafe.Add(b, uint32(aC+t))) = a2
	t = t + 4
	goto E
r:
	m.StepsLeft = a - 1
	aK = Fn5419(m, 4, l1, 0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		E = l1
		F = aK
		goto s
	}
a:
	m.StepsLeft = a
	return 0
u:
	*(*int32)(unsafe.Add(b, uint32(H))) = 0
	G = G + -1
	H = H + 4
	goto t
l:
	aH = U + i<<2
	a6 = *(*int32)(unsafe.Add(b, uint32(aH)))
	aI = 1
	*(*int32)(unsafe.Add(b, uint32(aH))) = a6 + aI
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+140))
	d = a7
	f = aG
	g = U
	v = p
	w = A
	o = i + aI
	e = k
	goto c
f:
	m.G0 = c + 144
	m.StepsLeft = a
	return T
n:
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	T = aF
	goto f
b:
	aE = -2
	if g == c+64 {
		T = aE
		goto f
	}
	aF = aE
	goto n
F:
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = l
	aA = l
	goto A
G:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = base.I32_extend8_s(r)
	m.StepsLeft = a - 1
	Fn5355(m, 8566144, c+32)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn5355(m, 8471998, 0)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
o:
	if at&255 == 93 {
		goto H
	}
	aw = s
	ax = au
I:
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	l = aw
	ay = aY
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ay&255 == 93 {
		goto F
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if az == 0 {
		goto K
	}
	l = l + 1
	ay = az
	goto J
L:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	at = aW
	s = D
	au = h
	goto o
j:
	if uint32(r+-68) < 2 {
		goto k
	}
	if r == 88 {
		goto k
	}
	if r != 91 {
		goto G
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aq == 0 {
		goto d
	}
	D = h + 1
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = D
	if aq != 94 {
		goto L
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ar == 0 {
		goto d
	}
	as = h + 2
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = as
	at = ar
	s = as
	au = D
	goto o
p:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8417808
	m.StepsLeft = a - 1
	Fn5355(m, 8435481, c+48)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
M:
	m.StepsLeft = a - 1
	Fn5355(m, 8417855, 0)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8490826
	m.StepsLeft = a - 1
	Fn5355(m, 8435481, c+16)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
z:
	if p == 0 {
		goto M
	}
	goto e
v:
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = d
	if e != 0 {
		goto N
	}
	aj = o
O:
	if l1 != 0 {
		goto P
	}
	C = aj
Q:
	if l2 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = C
R:
	ak = 0
	if ak < C {
		goto S
	}
	al = ak
T:
	P = g
	am = al + 1
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = am + -1
	if an == 0 {
		goto V
	}
	ao = *(*int32)(unsafe.Add(b, uint32(P)))
	if ao < 2 {
		goto W
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8417747
	m.StepsLeft = a - 1
	Fn5355(m, 8435481, c)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = x
	if 9 < uint32(base.I32_extend8_s(J)+-48) {
		goto q
	}
	m.StepsLeft = a - 1
	j = Fn7203(m, I, c+136, 10)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+136))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if aN != 36 {
		goto q
	}
	X = K + 2
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = X
	if w != 0 {
		goto p
	}
	if j < 1 {
		goto e
	}
	if base.B2i32(l1 != 0)&base.B2i32(l1 < j) != 0 {
		goto e
	}
	if l1 != 0 {
		Z = e
		goto X
	}
	if 255 < uint32(j) {
		goto e
	}
	if j < e {
		goto Y
	}
	Y = j
Z:
	Z = Y
X:
	aa = 1
	ab = 0
	y = K + aa
	z = X
	p = aa
	A = ab
	i = j + -1
	k = Z
	B = ab
	goto g
q:
	if v != 0 {
		goto p
	}
	ac = 0
	y = I
	z = x
	p = ac
	A = 1
	i = o
	k = e
	B = ac
	goto g
Y:
	Y = e
	goto Z
h:
	ah = q + 1
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = ah
	O = q
	h = ah
	goto i
N:
	aj = e
	goto O
P:
	C = l1
	goto Q
S:
	al = C
	goto T
V:
	ap = 0
	if g != c+64 {
		aF = ap
		goto n
	}
	T = ap
	goto f
aa:
	m.StepsLeft = a - 1
	Fn5355(m, 8417693, 0)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
W:
	if ao|e != 0 {
		P = P + 4
		am = an
		goto U
	}
	goto aa
H:
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aX == 0 {
		goto d
	}
	av = s + 1
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = av
	aw = av
	ax = s
	goto I
K:
	*(*int32)(unsafe.Add(b, uint32(c)+140)) = l
	goto d
B:
	n = k
	goto C
m:
	if f < n {
		goto ab
	}
	aD = f
ac:
	R = aD - f
	S = Q + f<<2
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R != 0 {
		goto ae
	}
	aG = n
	U = Q
	goto l
D:
	m.StepsLeft = a - 1
	a3 = Fn5417(m, g, n<<2)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Q = a3
	goto m
ab:
	aD = n
	goto ac
ae:
	*(*int32)(unsafe.Add(b, uint32(S))) = 0
	R = R + -1
	S = S + 4
	goto ad
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bF, c, ag, bG, bH, bI, bJ, bK, i, bL, aY, aZ, bM, ah, a0, bN int32
	var ai, C, J, bO, K, aj, bP, bQ, L, ak, bR, bS, N, bT, g, bU int32
	var d, al, am, l, an, bV, a1, O, ao, bW, bX, P, ap, bY, bZ, Q int32
	var a2, n, b0, f, a3, a4, o, p, aq, b1, a5, R, ar, b2, b3, S int32
	var as, b4, b5, q, at, au, a6, b6, b7, av, aw, a7, b8, b9, ax, ca int32
	var r, cb, s, ay, a8, cc, cd, a9, ba, ce, D, cf, cg, ch, bb, bc int32
	var ci, T, cj, ck, bd, be, cl, cm, U, az, cn, bf, co, bg, aA, aB int32
	var cp, t, cq, cr, cs, e, ct, E, cu, cv, aC, u, aD, cw, bh, V int32
	var aE, cx, cy, W, aF, cz, cA, X, cB, bi, F, cC, cD, cE, v, bj int32
	var w, x, aG, cF, bk, Y, aH, cG, cH, Z, aI, cI, cJ, y, aJ, aK int32
	var bl, cK, cL, aL, aM, bm, cM, cN, aN, cO, cP, G, cQ, cR, cS, cT int32
	var cU, z, A, cV, bn, cW, cX, cY, cZ, j, c0, bo, c1, bp, c2, c3 int32
	var c4, bq, c5, c6, c7, c8, br, c9, da, bs, db, bt, dc, dd, de, aa int32
	var df, dg, dh, bu, di, dj, h, dk, bv, k, H, bw, aO, aP, dl, bx int32
	var dm, by, dn, do, dp, ab, bz, dq, bA, dr, B, bB, I, ds, ac, aQ int32
	var dt, du, ad, aR, dv, dw, bC, aS, dx, dy, dz, dA, dB, aT, ae, dC int32
	var aU, dD, dE, aV, aW, bD, dF, dG, dH, dI, af, aX, dJ, bE int32
	var dK, dL, dM int64
	bF = m.G0
	c = bF - 144
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bG == 7 {
		i = ag
		goto L
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+56))
	m.StepsLeft = b - 1
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	i = bJ
L:
	base.MemoryCopy(m, c+24, l0, int32(48))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bL != 0 {
		goto M
	}
	bE = 0
N:
	m.G0 = c + 144
	m.StepsLeft = b
	return bE
a:
	m.StepsLeft = b
	return 0
M:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aY
	if l2 == aY {
		ai = 2
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aZ
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bM
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ah
	a0 = 3
	if aZ&65280 == 0 {
		ai = a0
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN + 1
	ai = a0
n:
	C = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 96
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bO&4 == 0 {
		goto O
	}
	K = 0
	aj = 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == K {
		N = J
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+aj))))
	if bQ == 0 {
		goto Q
	}
	N = K
d:
	*(*int32)(unsafe.Add(a, uint32(c+76))) = N
	bT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	g = Fn5217(m, i, bT)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d = i
	al = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if uint32(l) < uint32(am) {
		goto S
	}
	an = l
T:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a1 = bV & 4
	if a1 == 0 {
		goto U
	}
	O = l
	ao = l<<4 | 8
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == O {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+ao))))
	if bX != 0 {
		Q = O
		goto o
	}
	O = O + 1
	ao = ao + 16
	goto V
O:
	L = 0
	ak = 8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == L {
		N = J
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+ak))))
	if bS == 0 {
		goto X
	}
	N = L
	goto d
Q:
	K = K + 1
	aj = aj + 16
	goto P
X:
	L = L + 1
	ak = ak + 24
	goto W
f:
	if l2 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+128)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
Y:
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	aV = dE + g*12
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 4294967293 < uint32(aW+-1) {
		goto p
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+10)))
	if bD == 255 {
		goto p
	}
	dF = bD + -1
	*(*uint8)(unsafe.Add(a, uint32(aW)+10)) = uint8(dF)
p:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if dG == g {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn5219(m, g)
	a = m.M
	b = m.StepsLeft
Z:
	dH = *(*int32)(unsafe.Add(a, _consts[8]))
	if g != dH+-1 {
		goto q
	}
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	af = g
	aX = g*12 + dI + -12
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dJ != 0 {
		goto r
	}
	af = af + -1
	aX = aX + -12
	goto aa
ab:
	aU = -1
	goto f
g:
	if n == 0 {
		aU = al
		goto f
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if b0 != 12 {
		e = n
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a3 == 10 {
		e = f
		goto b
	}
	if a3 != 0 {
		goto ac
	}
	a4 = c + 76
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(p) < uint32(o) {
		goto ad
	}
	aq = p
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = b1 & 4
	if a5 == 0 {
		goto af
	}
	R = p
	ar = p<<4 | 8
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == R {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+ar))))
	if b3 != 0 {
		q = R
		goto s
	}
	R = R + 1
	ar = ar + 16
	goto ag
S:
	an = am
	goto T
e:
	n = 0
	goto g
o:
	if uint32(am) <= uint32(Q) {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a1 == 0 {
		goto ah
	}
	n = a2 + Q<<4
	goto g
U:
	P = l
	ap = l*24 + 8
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == P {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+ap))))
	if bZ != 0 {
		Q = P
		goto o
	}
	P = P + 1
	ap = ap + 24
	goto ai
ah:
	n = a2 + Q*24
	goto g
i:
	goto ab
j:
	dC = *(*int32)(unsafe.Add(a, _consts[5]))
	if dC == 0 {
		d = aT
		al = ae
		goto R
	}
	aU = ae
	goto f
b:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ct == 10 {
		goto aj
	}
	m.StepsLeft = b - 1
	E = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(E))) = 111669149697
	dL = *(*int64)(unsafe.Add(a, uint32(e)))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = cv
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = E
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if uint32(u) < uint32(aC) {
		goto ak
	}
	aD = u
al:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = cw & 4
	if bh == 0 {
		goto am
	}
	V = u
	aE = u<<4 | 8
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == V {
		v = 1
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+aE))))
	if cy != 0 {
		X = V
		goto t
	}
	V = V + 1
	aE = aE + 16
	goto an
ac:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ca != 8 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	if cb&64 == 0 {
		goto ao
	}
	s = r
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = (f - s + -32) >> 4
	if ay < 0 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if cc <= ay {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a8)+180))
	a9 = *(*int32)(unsafe.Add(a, uint32(cd+ay<<2)))
	if a9 == 0 {
		bc = s
		goto v
	}
	T = a9
k:
	aA = T
aq:
	if aA == 0 {
		e = f
		goto b
	}
	aB = aA
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	if cp&33554431 == 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t))) = 111669149697
	dK = *(*int64)(unsafe.Add(a, uint32(f)))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = cr
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	m.StepsLeft = b - 1
	Fn3630(m, t+24, aB)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e = f
	goto b
w:
	aT = d
	ae = al
	goto j
ad:
	aq = o
	goto ae
h:
	goto w
s:
	if uint32(o) <= uint32(q) {
		goto h
	}
	if a5 == 0 {
		goto as
	}
	at = q
	au = q<<4 + 24
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o+-1 == at {
		goto x
	}
	a6 = at + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+au))))
	if b7 == 0 {
		at = a6
		au = au + 16
		goto at
	}
	ax = a6
y:
	*(*int32)(unsafe.Add(a, uint32(a4))) = ax
	goto w
af:
	S = p
	as = p*24 + 8
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == S {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+as))))
	if b5 != 0 {
		q = S
		goto s
	}
	S = S + 1
	as = as + 24
	goto au
x:
	ax = o
	goto y
as:
	av = q
	aw = q*24 + 32
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o+-1 == av {
		goto x
	}
	a7 = av + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+aw))))
	if b9 == 0 {
		av = a7
		aw = aw + 24
		goto av
	}
	ax = a7
	goto y
ao:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+180))
	bd = *(*int32)(unsafe.Add(a, uint32(ck+(f-r+-32)>>2)))
	if bd != 0 {
		aB = bd
		goto ar
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(be)+104))
	cm = *(*int32)(unsafe.Add(a, uint32(be)+100))
	U = cm
	az = cl * 24
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != 0 {
		goto ax
	}
	bg = 0
ay:
	aA = bg
	goto aq
v:
	m.StepsLeft = b - 1
	ci = Fn3233(m, bc, f)
	a = m.M
	b = m.StepsLeft
	T = ci
	goto k
az:
	cg = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+180))
	bb = *(*int32)(unsafe.Add(a, uint32(ch+(f-D+-32)>>2)))
	if bb != 0 {
		T = bb
		goto k
	}
	bc = D
	goto v
u:
	ba = 0
	ce = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ce < ba {
		T = ba
		goto k
	}
	m.StepsLeft = b - 1
	D = Fn109(m, s)
	a = m.M
	b = m.StepsLeft
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(D)+15)))
	if cf&64 != 0 {
		s = D
		goto ap
	}
	goto az
ax:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	if cn == 0 {
		goto aA
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	co = *(*int32)(unsafe.Add(a, uint32(bf)))
	if co == f-r {
		bg = bf
		goto ay
	}
aA:
	U = U + 24
	az = az + -24
	goto aw
aB:
	bj = c + 76
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(x) < uint32(w) {
		goto aC
	}
	aG = x
aD:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = cF & 4
	if bk == 0 {
		goto aE
	}
	Y = x
	aH = x<<4 | 8
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == Y {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+aH))))
	if cH != 0 {
		y = Y
		goto z
	}
	Y = Y + 1
	aH = aH + 16
	goto aF
ak:
	aD = aC
	goto al
c:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = v
	goto aB
t:
	if uint32(X) < uint32(aC) {
		goto aG
	}
	v = 1
	goto c
am:
	W = u
	aF = u*24 + 8
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD == W {
		v = 1
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aF))))
	if cA != 0 {
		X = W
		goto t
	}
	W = W + 1
	aF = aF + 24
	goto aH
aG:
	if bh == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X
aJ:
	v = 4
	goto c
aI:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = cB + X*24
	F = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if F == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if cC&64 == 0 {
		goto aL
	}
	v = 6
	goto c
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	goto aJ
aL:
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = cD + 1
	v = 262
	goto c
A:
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(cO+g*12)+4)) = cP
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3 == 0 {
		goto B
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if cQ != 7 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cR
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cT != 10 {
		z = e
		goto aM
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	z = cU + 8
aM:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 2 <= uint32(cV) {
		goto aN
	}
	j = A
C:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if c0&32 != 0 {
		goto aO
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = c1 + bp
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c2 | 32
	m.StepsLeft = b - 1
	c3 = Fn1241(m, l0, z, l2, bp)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	if c5 != 7 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if j != c6 {
		goto D
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c7 & -33
D:
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aa = c3
aP:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if df == 0 {
		goto aQ
	}
	m.StepsLeft = b - 1
	Fn5095(m, C)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
aQ:
	if aa == -1 {
		goto i
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch dh + -7 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	m.StepsLeft = b - 1
	Fn5353(m, 8408695, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto i
aC:
	aG = w
	goto aD
l:
	goto A
z:
	if uint32(w) <= uint32(y) {
		goto l
	}
	if bk == 0 {
		goto aT
	}
	aJ = y
	aK = y<<4 + 24
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w+-1 == aJ {
		goto E
	}
	bl = aJ + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+aK))))
	if cL == 0 {
		aJ = bl
		aK = aK + 16
		goto aU
	}
	aN = bl
F:
	*(*int32)(unsafe.Add(a, uint32(bj))) = aN
	goto A
aE:
	Z = x
	aI = x*24 + 8
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == Z {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+aI))))
	if cJ != 0 {
		y = Z
		goto z
	}
	Z = Z + 1
	aI = aI + 24
	goto aV
E:
	aN = w
	goto F
aT:
	aL = y
	aM = y*24 + 32
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w+-1 == aL {
		goto E
	}
	bm = aL + 1
	cM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM+aM))))
	if cN == 0 {
		aL = bm
		aM = aM + 24
		goto aW
	}
	aN = bm
	goto F
B:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = G
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = da
	if bs&65280 == 0 {
		goto aX
	}
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = db + 1
aX:
	m.StepsLeft = b - 1
	bt = Fn4816(m, c+24, l0+48)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bt != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
aY:
	m.StepsLeft = b - 1
	Fn5095(m, c+96)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aa = bt
	goto aP
aN:
	m.StepsLeft = b - 1
	bn = Fn5221(m, A)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cX&64 != 0 {
		j = bn
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cY + -1
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	j = cZ
	goto C
aO:
	br = 0
	m.StepsLeft = b - 1
	Fn5351(m, br, 8502164, br)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto i
aR:
	m.StepsLeft = b - 1
	dz = Fn5220(m, g, l1)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dz
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = dB
	ae = aa
	goto j
aS:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+56))
	m.StepsLeft = b - 1
	h = m.T0[dj].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	k = bv + g*12
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H == h {
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bw == g {
		ab = H
		goto H
	}
	aO = bw
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == g {
		goto a0
	}
	aP = bv + aO*12
	dl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dl != h {
		goto a1
	}
	if 4294967293 < uint32(H+-1) {
		goto I
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(H)+10)))
	if bx == 255 {
		goto I
	}
	dm = bx + -1
	*(*uint8)(unsafe.Add(a, uint32(H)+10)) = uint8(dm)
I:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if by == 255 {
		goto a2
	}
	dn = by + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(dn)
a2:
	dM = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dM
	m.StepsLeft = b - 1
	Fn5219(m, g)
	a = m.M
	b = m.StepsLeft
G:
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dx
	aT = h
	ae = aa
	goto j
H:
	if 4294967293 < uint32(ab+-1) {
		goto J
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+10)))
	if bz == 255 {
		goto J
	}
	dq = bz + -1
	*(*uint8)(unsafe.Add(a, uint32(ab)+10)) = uint8(dq)
J:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if bA == 255 {
		goto a3
	}
	dr = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(dr)
a3:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	B = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(bB) < uint32(B) {
		goto a4
	}
	I = bB
a5:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ds&4 == 0 {
		goto a6
	}
	ac = B
	aQ = B<<4 | 8
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == ac {
		aS = I
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt+aQ))))
	if du != 0 {
		bC = ac
		goto K
	}
	ac = ac + 1
	aQ = aQ + 16
	goto a7
a0:
	m.StepsLeft = b - 1
	Fn5219(m, g)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = dp
	goto H
a1:
	do = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aO = do
	goto aZ
a4:
	I = B
	goto a5
m:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aS
	goto G
K:
	aS = bC
	goto m
a6:
	ad = B
	aR = B*24 + 8
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == ad {
		aS = I
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+aR))))
	if dw != 0 {
		bC = ad
		goto K
	}
	ad = ad + 1
	aR = aR + 24
	goto a8
a9:
	bE = aU
	goto N
q:
	goto a9
r:
	*(*int32)(unsafe.Add(a, _consts[8])) = af
	goto q
}
func Fn1269(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, t, o, aj, y, ak, H, z, u, h, v, al, I, J, am, K int32
	var L, N, an, ao, ap, aq, O, w, ar, as, at, d, P, au, av, p int32
	var e, aw, ax, ay, az, Q, aA, aB, aC, x, A, aD, aE, aF, R, aG int32
	var aH, aI, aJ, aK, aL, S, aM, f, aN, aO, aP, T, aQ, U, aR, B int32
	var q, k, l, V, W, aS, n, C, aT, aU, aV, X, Y, Z, c, aW int32
	var aX, aY, aZ, i, D, aa, ab, a0, j, g, a1, ac, a2, ad, a3, ae int32
	var r, a4, a5, a6, a7, a8, a9, ba, bb, af, bc, bd, ag, be, bf, bg int32
	var bh, bi, ah, bj, bk, s, E, F, G, bl, bm, bn, bo int32
	var bp, bq int64
	_, _ = bh, bm
	ai = m.G0
	t = ai - 16
	m.G0 = t
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aj&8 == 0 {
		goto k
	}
	y = 0
	m.StepsLeft = b - 1
	Fn3421(m, 11, o, y, y, y)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
a:
	m.G0 = t + 16
	m.StepsLeft = b
	return
k:
	if o == 0 {
		goto l
	}
	H = 0
	z = l0 + 48
	u = H
	h = z
	v = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == v {
		goto n
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if al == 7 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 10 {
		K = h
		L = I
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	L = am
p:
	N = L & 255
	switch N {
	case 0:
		O = 8464064
		goto g
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn3416(m, N)
	a = m.M
	b = m.StepsLeft
	w = aq
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	m.StepsLeft = b - 1
	Fn3432(m, v+1, 8457245, t)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if o != 2 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if au != 0 {
		goto t
	}
	p = l0 + 64
	e = P
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aw&4 == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ax != ay {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if Q&65280 == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	u = at + u
	h = h + 16
	v = v + 1
	goto m
g:
	w = O
	goto e
r:
	O = 8477836
	goto g
q:
	w = 8481809
	goto e
s:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	w = ap + 16
	goto e
c:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aH&4 == 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aI != aJ {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aK == 0 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aL&192 != 0 {
		goto d
	}
	S = 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM != S {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = d
	E = S
h:
	F = o + -1
	G = l0 + 64
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	bm = Fn1267(m, s, bl)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	F = F + -1
	G = G + 16
	goto x
t:
	av = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if av != 0 {
		goto c
	}
	p = z
	e = d
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = aB + 20
	A = aC
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto A
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x+-12))))
	if aD == 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE == 0 {
		goto c
	}
B:
	x = x + 24
	A = A + -1
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if R&65280 == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ah
	bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k - bj + bk
	s = f
	E = ah
	goto h
w:
	m.StepsLeft = b - 1
	c = Fn5201(m, u)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn5206(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = aZ
	D = aY * 24
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto E
	}
	s = c
	E = 0
	goto h
d:
	m.StepsLeft = b - 1
	f = Fn5201(m, u)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn5205(m, f)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = aP << (uint(T) % 32)
	q = aQ + U<<(uint(T)%32)
	k = U
	l = aR
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto C
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if V == 10 {
		goto G
	}
	if V != 0 {
		n = l
		goto f
	}
	Y = q
	Z = k
H:
	B = B + -16
	q = Y
	k = Z
	l = l + 16
	goto F
f:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aT == 0 {
		X = C
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	X = aV
I:
	bp = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	Y = q + 16
	Z = k + 1
	goto H
G:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	if aS != 1 {
		n = l
		goto f
	}
	n = W + 8
	goto f
E:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if aa == 0 {
		goto i
	}
	if aa != 10 {
		j = i
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a0 != 1 {
		j = i
		goto j
	}
	j = ab + 8
j:
	g = *(*int32)(unsafe.Add(a, uint32(i+20)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if a1 == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
J:
	if g == 0 {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad + 1
	bq = *(*int64)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = ad * 24
	r = a3 + ae
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(r))) = bq
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a5&64 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6 & -17
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto M
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a8 + 1
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a9 == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
		m.StepsLeft = b - 1
		bb = Fn5286(m, g+16, ba)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = bb
	}
L:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = af
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = (af | bd) << 2
	be = *(*int32)(unsafe.Add(a, uint32(bc+ag)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bf+ag))) = ae
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bg + 1
i:
	i = i + 24
	D = D + -24
	goto D
K:
	m.StepsLeft = b - 1
	bh = Fn5241(m, c, j)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	goto i
y:
	if E == 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bo + 1
	goto a
}
func Fn1270(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, t, o, aj, y, ak, H, z, u, h, v, al, I, J, am, K int32
	var L, N, an, ao, ap, aq, O, w, ar, as, at, d, P, au, av, p int32
	var e, aw, ax, ay, az, Q, aA, aB, aC, x, A, aD, aE, aF, R, aG int32
	var aH, aI, aJ, aK, aL, S, aM, f, aN, aO, aP, T, aQ, U, aR, B int32
	var q, k, l, V, W, aS, n, C, aT, aU, aV, X, Y, Z, c, aW int32
	var aX, aY, aZ, i, D, aa, ab, a0, j, g, a1, ac, a2, ad, a3, ae int32
	var r, a4, a5, a6, a7, a8, a9, ba, bb, af, bc, bd, ag, be, bf, bg int32
	var bh, bi, ah, bj, bk, s, E, F, G, bl, bm, bn, bo int32
	var bp, bq int64
	_, _ = bh, bm
	ai = m.G0
	t = ai - 16
	m.G0 = t
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aj&8 == 0 {
		goto k
	}
	y = 0
	m.StepsLeft = b - 1
	Fn3421(m, 11, o, y, y, y)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
a:
	m.G0 = t + 16
	m.StepsLeft = b
	return
k:
	if o == 0 {
		goto l
	}
	H = 0
	z = l0 + 48
	u = H
	h = z
	v = H
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == v {
		goto n
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if al == 7 {
		goto o
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 10 {
		K = h
		L = I
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	L = am
p:
	N = L & 255
	switch N {
	case 0:
		O = 8464064
		goto g
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	aq = Fn3416(m, N)
	a = m.M
	b = m.StepsLeft
	w = aq
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	m.StepsLeft = b - 1
	Fn3432(m, v+1, 8457245, t)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if o != 2 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if au != 0 {
		goto t
	}
	p = l0 + 64
	e = P
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aw&4 == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ax != ay {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if Q&65280 == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
	goto a
o:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+24))
	u = at + u
	h = h + 16
	v = v + 1
	goto m
g:
	w = O
	goto e
r:
	O = 8477836
	goto g
q:
	w = 8481809
	goto e
s:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	w = ap + 16
	goto e
c:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aH&4 == 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aI != aJ {
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aK == 0 {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aL&192 != 0 {
		goto d
	}
	S = 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM != S {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = d
	E = S
h:
	F = o + -1
	G = l0 + 64
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	bm = Fn1266(m, s, bl)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	F = F + -1
	G = G + 16
	goto x
t:
	av = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if av != 0 {
		goto c
	}
	p = z
	e = d
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = aB + 20
	A = aC
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto A
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x+-12))))
	if aD == 0 {
		goto B
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE == 0 {
		goto c
	}
B:
	x = x + 24
	A = A + -1
	goto z
A:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if R&65280 == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ah
	bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k - bj + bk
	s = f
	E = ah
	goto h
w:
	m.StepsLeft = b - 1
	c = Fn5201(m, u)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn5206(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = aZ
	D = aY * 24
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto E
	}
	s = c
	E = 0
	goto h
d:
	m.StepsLeft = b - 1
	f = Fn5201(m, u)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b - 1
	Fn5205(m, f)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = aP << (uint(T) % 32)
	q = aQ + U<<(uint(T)%32)
	k = U
	l = aR
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto C
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if V == 10 {
		goto G
	}
	if V != 0 {
		n = l
		goto f
	}
	Y = q
	Z = k
H:
	B = B + -16
	q = Y
	k = Z
	l = l + 16
	goto F
f:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aT == 0 {
		X = C
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	X = aV
I:
	bp = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	Y = q + 16
	Z = k + 1
	goto H
G:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	if aS != 1 {
		n = l
		goto f
	}
	n = W + 8
	goto f
E:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if aa == 0 {
		goto i
	}
	if aa != 10 {
		j = i
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a0 != 1 {
		j = i
		goto j
	}
	j = ab + 8
j:
	g = *(*int32)(unsafe.Add(a, uint32(i+20)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if a1 == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a2 + 1
J:
	if g == 0 {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad + 1
	bq = *(*int64)(unsafe.Add(a, uint32(j)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = ad * 24
	r = a3 + ae
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(r))) = bq
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a5&64 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6 & -17
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto M
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a8 + 1
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a9 == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
		m.StepsLeft = b - 1
		bb = Fn5286(m, g+16, ba)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = bb
	}
L:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = g
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = af
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = (af | bd) << 2
	be = *(*int32)(unsafe.Add(a, uint32(bc+ag)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bf+ag))) = ae
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bg + 1
i:
	i = i + 24
	D = D + -24
	goto D
K:
	m.StepsLeft = b - 1
	bh = Fn5241(m, c, j)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	goto i
y:
	if E == 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bo + 1
	goto a
}
func Fn1286(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, d, S, T, U, ax, A, h, V, ay, B, az, aA, W, aB, aC int32
	var C, D, E, F, aD, f, X, aE, Y, aF, s, G, aG, aH, aI, H int32
	var aJ, aK, I, c, t, Z, aL, aM, aN, aa, ab, u, ac, ad, i, aO int32
	var v, aP, aQ, aR, ae, aS, aT, aU, aV, aW, o, aX, af, aY, j, aZ int32
	var ag, a0, ah, a1, a2, a3, a4, g, a5, a6, a7, a8, a9, ai, aj, ak int32
	var ba, al, bb, bc, bd, be, bf, e, J, am, an, bg, ao, w, k, x int32
	var ap, bh, bi, p, aq, ar, l, n, K, bj, y, as, L, bk, bl, q int32
	var r, bm, z, bn, bo, N, O, bp, P, at, Q, au, bq, br, bs, bt int32
	var bu, R, bv, bw, bx, av, by int32
	var bz, bA, bB, bC int64
	_, _, _, _, _ = a1, a3, bp, br, bt
	aw = m.G0
	d = aw - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	T = -3
	if uint32(T) < uint32(S+T) {
		goto n
	}
	U = 1
	m.StepsLeft = b - 1
	Fn3420(m, U, 2)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 0
	C = A
	D = U
	E = A
	F = A
h:
	m.StepsLeft = b - 1
	Fn3421(m, D, E, 0, C, F)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 1 < uint32(X) {
		goto o
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if Y&65280 == 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
	goto c
n:
	h = l0 + 48
	V = 9
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ay == 7 {
		goto p
	}
	C = 6
	D = V
	E = 1
	F = h
	goto h
a:
	m.StepsLeft = b
	return
p:
	if S == 1 {
		goto e
	}
	B = l0 + 64
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if az == 4 {
		aA = *(*int32)(unsafe.Add(a, uint32(B)))
		*(*int32)(unsafe.Add(a, uint32(d)+44)) = aA
		goto e
	}
	W = 2
	m.StepsLeft = b - 1
	aB = Fn3446(m, B, d+44, W)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto e
	}
	C = 0
	D = V
	E = W
	F = B
	goto h
o:
	s = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if s != 2 {
		goto q
	}
	G = 0
	m.StepsLeft = b - 1
	Fn5199(m, d, X, G, G)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(H)+16))
	I = aJ
	c = aK
	t = G
	Z = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto s
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aL&4 == 0 {
		goto t
	}
	aa = c + 16
	ab = t + 1
	u = Z
	ac = t
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad == 6 {
		goto v
	}
	if ad == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn5237(m, d, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if i == 0 {
		o = v
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aQ&64 != 0 {
		o = v
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		o = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	o = v
d:
	if o == 0 {
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aX != 10 {
		j = c
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(af)))
	if aY != 1 {
		j = c
		goto i
	}
	j = af + 8
i:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aZ == 0 {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0 + 1
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	a1 = Fn5228(m, ah, u, j)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
f:
	I = I + -1
	c = aa
	t = ab
	Z = u
	goto r
q:
	switch s&-9 + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 4:
		goto A
	case 5:
		goto B
	}
	g = 370
b:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if a5 == 0 {
		goto g
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a6&192 != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7 != 1 {
		goto g
	}
	ai = f
	aj = 1
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	al = ba<<5 + 32
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if bb&128 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	bc = Fn5420(m, al)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = bc
E:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(J)+20))
	an = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if bg&4 == 0 {
		goto F
	}
	ao = 0
	w = an
	k = ao
	x = ao
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(x) {
		L = k
		goto j
	}
	ap = w + 8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bh == 0 {
		aq = k
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	bz = *(*int64)(unsafe.Add(a, uint32(w)))
	p = e + k<<5
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(p))) = bz
	aq = k + 1
H:
	w = w + 16
	k = aq
	x = x + 1
	goto G
v:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aV = Fn5237(m, d, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto d
s:
	m.StepsLeft = b - 1
	Fn5251(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
t:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = c + 24
	ab = t
	u = aM
	ac = aN
	goto u
x:
	m.StepsLeft = b - 1
	a3 = Fn5239(m, ah, ac, j)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
A:
	g = 368
	goto b
B:
	if s&8 == 0 {
		goto I
	}
	g = 364
	goto b
z:
	if s&8 == 0 {
		goto J
	}
	g = 360
	goto b
y:
	g = 358
	goto b
J:
	g = 362
	goto b
I:
	g = 366
	goto b
g:
	m.StepsLeft = b - 1
	a8 = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ai = a8
	aj = 0
	goto C
D:
	m.StepsLeft = b - 1
	be = Fn5415(m, al)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = be
	goto E
j:
	*(*int32)(unsafe.Add(a, uint32(e+L<<5)+8)) = 0
	m.StepsLeft = b - 1
	Fn130(m, e, L, 32, g, 356)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	if bl != 0 {
		goto k
	}
	q = e + 56
	r = e
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q+-16))))
	if bm == 0 {
		goto k
	}
	z = q + -24
	m.StepsLeft = b - 1
	bn = m.T0[g].(func(*base.Module, int32, int32) int32)(m, r, z)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto L
	}
	R = z
l:
	q = q + 32
	r = R
	goto K
F:
	ar = 0
	l = an
	n = ar
	K = ar
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(am) <= uint32(K) {
		L = n
		goto j
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bj == 0 {
		as = n
		goto N
	}
	y = e + n<<5
	bA = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bC
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	as = n + 1
N:
	l = l + 24
	n = as
	K = K + 1
	goto M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if bw&128 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
m:
	if aj == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = by + 1
	goto c
L:
	N = *(*int32)(unsafe.Add(a, uint32(r)+24))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = base.B2i32(uint32(O) < uint32(N))
	if uint32(O) < uint32(N) {
		goto P
	}
	P = r
Q:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(O) < uint32(N) {
		goto R
	}
	Q = z
S:
	au = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if au != 0 {
		goto T
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	m.StepsLeft = b - 1
	br = Fn5250(m, at, bq)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	R = P
	goto l
P:
	P = z
	goto Q
T:
	m.StepsLeft = b - 1
	bt = Fn5247(m, at, au)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	R = P
	goto l
R:
	Q = r
	goto S
O:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, n, d, e, F, aq, r, s, G, H, ar, as, at, au, av, aw int32
	var y, k, z, t, u, I, ax, ay, az, J, g, K, L, aA, aB, N int32
	var aC, O, aD, P, aE, aF, aG, aH, aI, aJ, A, aK, o, aL, Q, aM int32
	var aN, R, aO, aP, aQ, aR, S, aS, aT, T, aU, aV, aW, v, w, aX int32
	var aY, U, p, aZ, V, B, W, a0, X, a1, a2, Y, Z, aa, ab, a3 int32
	var a4, ac, a5, a6, f, a7, ad, a8, a9, C, q, D, h, i, l, ae int32
	var x, ba, bb, bc, af, ag, j, ah, bd, be, bf, bg, E, ai, aj, ak int32
	var al, am, bh, bi, an, ao, bj, c int32
	ap = m.G0
	n = ap - 16
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if e != 0 {
		goto i
	}
	F = 0
	if l4 != 0 {
		c = F
		goto a
	}
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = F
a:
	m.G0 = n + 16
	m.StepsLeft = b
	return c
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 != 1 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G-int32(uint32(G)>>1)) <= uint32(e) {
		goto c
	}
	H = 0
	ar = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, r, H, e+-1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	if au != 0 {
		c = H
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = 0
	k = aw
	z = av
	t = y
	u = y
	I = y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ax&4 == 0 {
		goto l
	}
	J = u
	g = I
	K = u + 1
	L = k + 16
m:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aA == 0 {
		O = t
		goto d
	}
	if t != as {
		goto n
	}
	if g == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aB&64 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	c = 1
	goto a
b:
	m.StepsLeft = b
	return 0
j:
	if l2 < 1 {
		goto q
	}
	if uint32(l2) <= uint32(e) {
		goto r
	}
q:
	if l4 != 0 {
		c = 0
		goto a
	}
	T = 0
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8558341, T)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	c = T
	goto a
c:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aD&4 != 0 {
		goto e
	}
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 0
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, r, P, aE+-1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if aI != 0 {
		c = P
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = aJ + aG*24
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aK == 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if o == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aL&64 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	c = 1
	goto a
l:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+20))
	az = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = az
	g = ay
	K = u
	L = k + 24
	goto m
d:
	k = L
	z = z + -1
	t = O
	u = K
	I = g
	goto k
n:
	O = t + 1
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	c = 1
	goto a
p:
	N = 1
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aC + N
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
	c = N
	goto a
t:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = aT
	c = 1
	goto a
u:
	S = 1
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aS + S
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
	c = S
	goto a
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 0
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	R = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, r, Q, aM+-1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	if aP != 0 {
		c = Q
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+R<<4)+8)))
	if aR == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	c = 1
	goto a
r:
	m.StepsLeft = b - 1
	aV = Fn5201(m, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = aV
	v = e + 31
	w = int32(uint32(v)>>3) & 536870908
	if uint32(v) < 262176 {
		goto v
	}
	m.StepsLeft = b - 1
	aX = Fn5415(m, w)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	p = aX
w:
	aZ = base.B2i32(uint32(int32(uint32(e)>>1)) < uint32(l2))
	if w == 0 {
		goto x
	}
	base.MemoryFill(m, p, int32(0), w)
x:
	if uint32(int32(uint32(e)>>1)) < uint32(l2) {
		goto y
	}
	V = l2
z:
	B = V
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = -1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	X = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, r, 0, e+-1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a2 != 0 {
		goto f
	}
	Y = p + int32(uint32(X)>>3)&536870908
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = int32(1) << (uint(X) % 32)
	if Z&aa == 0 {
		goto D
	}
	ab = W + 1
	if uint32(ab) < 50 {
		W = ab
		goto B
	}
	if l4 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 50
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn5351(m, a3, 8413147, n)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
f:
	ac = 0
	if 262176 <= uint32(v) {
		ao = ac
		goto g
	}
	c = ac
	goto a
v:
	U = n - (w+15)&1073741808
	m.G0 = U
	p = U
	goto w
y:
	V = e - l2
	goto z
g:
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	c = ao
	goto a
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn5205(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = 0
	q = C
	D = a8
	h = ad
	i = a7 + ad<<4
	l = a9
	ae = C
	x = C
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto F
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ba&4 == 0 {
		goto G
	}
	af = x
	ag = l + 16
	j = ae
	ah = x + 1
H:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bd == 0 {
		ak = q
		al = h
		am = i
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(q)>>3)&536870908)))
	if aZ == int32(uint32(be)>>(uint(q)%32))&1 {
		ai = h
		aj = i
		goto J
	}
	if j == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bf&64 != 0 {
		E = 6
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bg + 1
	E = 262
h:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	ai = h + 1
	aj = i + 16
J:
	ak = q + 1
	al = ai
	am = aj
I:
	q = ak
	D = D + -1
	h = al
	i = am
	l = ag
	ae = j
	x = ah
	goto E
D:
	*(*int32)(unsafe.Add(a, uint32(Y))) = int32(int64(Z) | int64(aa))
	B = B + -1
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h - bh + bi
	an = 1
	if uint32(v) < 262176 {
		c = an
		goto a
	}
	ao = an
	goto g
G:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	af = bc
	ag = l + 24
	j = bb
	ah = x
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	E = 4
	goto h
}
func Fn1459(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aU, d, R, aV, S, t, aW, aX, T, aY, aZ, u, a0, a1, U int32
	var a2, a3, v, a4, a5, V, a6, a7, W, a8, o, h, X, a9, Y, Z int32
	var ba, aa, w, x, ab, ac, bb, bc, p, y, bd, be, ad, bf, c, bg int32
	var k, bh, ae, bi, bj, af, bk, bl, ag, bm, bn, ah, ai, bo, bp, aj int32
	var bq, br, z, ak, A, al, i, f, B, e, bs, C, g, bt, D, am int32
	var an, bu, ao, E, ap, aq, ar, bv, as, bw, at, F, au, av, bx, j int32
	var by, G, H, I, aw, ax, ay, az, aA, J, bz, n, q, r, aB, aC int32
	var aD, aE, aF, l, K, L, N, bA, bB, aG, bC, bD, bE, s, O, P int32
	var bF, bG, aH, bH, bI, bJ, aI, bK, bL, bM, aJ, bN, bO, bP, aK, bQ int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, bR int32
	Q = 0
	aU = m.G0
	d = aU - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R&-2 == 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	S = 0
	aQ = 1
	aR = Q
	aS = S
	aT = S
t:
	m.StepsLeft = b - 1
	Fn3421(m, aQ, aR, 0, aS, aT)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
s:
	t = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aW != 6 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
v:
	u = l0 + 64
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a0 != 6 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
x:
	if R == 2 {
		goto g
	}
	v = l0 + 80
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a4 != 4 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if a8 != 1 {
		goto z
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h < 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(h) <= uint32(X) {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	aQ = 9
	aR = aN
	aS = aO
	aT = aP
	goto t
i:
	aN = aL
	aO = 4
	aP = aM
	goto h
u:
	T = 1
	m.StepsLeft = b - 1
	aY = Fn3453(m, t, d+8, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		aL = T
		aM = t
		goto i
	}
	goto v
w:
	U = 2
	m.StepsLeft = b - 1
	a2 = Fn3453(m, u, d+12, U)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		aL = U
		aM = u
		goto i
	}
	goto x
y:
	V = 3
	m.StepsLeft = b - 1
	a6 = Fn3446(m, v, d+4, V)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto g
	}
	aN = V
	aO = 0
	aP = v
	goto h
z:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn5184(m, bf, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k < 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if uint32(k) <= uint32(ae) {
		goto D
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bi&64 != 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	af = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
k:
	ab = 0
	if ab < h {
		goto E
	}
	ac = ab
F:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(bb)+uint32(_consts[10]))))
	p = w
	y = w + ac - x
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(x) {
		goto H
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[10]))))
	if be != bc {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
A:
	if h == -2147483648 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if uint32(0-h) <= uint32(Z) {
		goto K
	}
J:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
B:
	Y = o + 16
	w = Y + X + -1
	x = Y + h
	goto k
K:
	aa = o + 16
	w = aa + Z + h
	x = aa
	goto k
E:
	ac = h
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	ad = -1
	p = p + ad
	y = y + ad
	goto G
c:
	m.StepsLeft = b - 1
	e = Fn5184(m, B, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	C = e + 16
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch g {
	case 0:
		P = i
		goto d
	case 1:
		goto L
	default:
	}
	E = i - f
	ap = 0
	if ap < E {
		goto M
	}
	aq = ap
N:
	if uint32(aq) < uint32(g) {
		goto e
	}
	if E < 1024 {
		goto O
	}
	if 2 < uint32(g) {
		goto P
	}
O:
	ar = g + -2
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	as = g + -1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C+as))))
	at = i - g
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = at - f + 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != 0 {
		goto S
	}
	j = 0
T:
	if j == 0 {
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(j+as))))
	if bw&255 != by {
		goto U
	}
	G = 0
	if ar == G {
		J = G
		goto l
	}
	H = e + 17
	I = j + 1
	aw = ar
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ax != ay {
		goto W
	}
	az = 1
	aA = aw + -1
	if aA != 0 {
		H = H + az
		I = I + az
		aw = aA
		goto V
	}
	J = G
l:
	if J == 0 {
		P = j
		goto d
	}
U:
	if uint32(f) <= uint32(j) {
		at = j + -1
		goto Q
	}
e:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bL&64 != 0 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
m:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bO&64 != 0 {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	if k == -2147483648 {
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ai = 0 - k
	if uint32(ai) <= uint32(ah) {
		goto Y
	}
X:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bo&64 != 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
D:
	ag = c + 16
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ag + ae
	f = ag + k
	B = bm
	goto c
Y:
	z = c + 16
	ak = z + ah
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(ai) < uint32(al) {
		i = ak
		f = z
		B = A
		goto c
	}
	i = ak + k + al
	f = z
	B = A
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = P - c + -16
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bF&64 != 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
p:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bI&64 != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
q:
	if O == 0 {
		goto e
	}
	P = O
	goto d
L:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	D = i - f
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 0 {
		goto aa
	}
	ao = 0
ab:
	O = ao
	goto q
ac:
	ao = an
	goto ab
aa:
	am = D + -1
	an = am + f
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bu != bt&255 {
		D = am
		goto Z
	}
	goto ac
M:
	aq = E
	goto N
P:
	bz = m.G0
	n = bz - 1024
	m.G0 = n
	if uint32(i-f) <= uint32(g+-1) {
		s = 0
		goto f
	}
	q = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 1024 {
		goto ae
	}
	r = g
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = -1
	aC = r + aB
	if aB < aC {
		goto ag
	}
	aD = i
	aE = g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 0
	l = aD - aE
	if uint32(l) < uint32(f) {
		s = aF
		goto f
	}
	K = l
	L = g
	N = C
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L != 0 {
		goto aj
	}
	s = l
f:
	m.G0 = n + 1024
	O = s
	goto q
ak:
	j = av
	goto T
S:
	au = F + -1
	av = au + f
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bx != bv&255 {
		F = au
		goto R
	}
	goto ak
W:
	J = ax - ay
	goto l
ae:
	*(*int32)(unsafe.Add(a, uint32(n+q))) = g + 1
	q = q + 4
	goto ad
ag:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e+15+r))))
	*(*int32)(unsafe.Add(a, uint32(n+bE<<2))) = r
	r = aC
	goto af
r:
	if l == f {
		s = aF
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1))))
	bD = *(*int32)(unsafe.Add(a, uint32(n+bC<<2)))
	aD = l
	aE = bD
	goto ah
aj:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aG = 1
	if bB == bA {
		K = K + aG
		L = L + -1
		N = N + aG
		goto ai
	}
	goto r
	goto r
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var am, U, cm, bA, a7, bB, I, v, bC, cn, co, d, V, J, w, cp int32
	var et, an, cq, cr, ao, eu, ap, cs, ct, aq, ev, ar, cu, cv, cw, as int32
	var ew, cx, x, f, g, ex, a8, bD, ey, cy, cz, cA, bE, bF, a9, W int32
	var X, ba, cB, ez, cC, cD, cE, eA, h, K, y, cF, eB, at, cG, cH int32
	var au, eC, av, cI, cJ, aw, eD, ax, cK, cL, cM, ay, eE, cN, z, i int32
	var j, eF, bb, bG, eG, cO, cP, cQ, bH, bI, bc, Y, Z, bd, cR, eH int32
	var cS, aa, eI, bJ, bK, bL, cT, cU, cV, cW, cX, bM, eJ, az, be, bN int32
	var bf, eK, cY, L, aA, eL, eM, eN, eO, cZ, bg, c0, bO, c1, bP, eP int32
	var eQ, c2, bQ, eR, c3, bh, eS, N, c4, c, ab, O, A, c5, eT, aB int32
	var c6, c7, aC, eU, aD, c8, c9, aE, eV, aF, da, db, dc, aG, eW, dd int32
	var B, k, l, eX, bi, bR, eY, de, df, dg, bS, bT, bj, ac, ad, bk int32
	var dh, eZ, di, dj, dk, e0, n, P, C, dl, e1, aH, dm, dn, aI, e2 int32
	var aJ, do, dp, aK, e3, aL, dq, dr, ds, aM, e4, dt, D, o, p, e5 int32
	var bl, bU, e6, du, dv, dw, bV, bW, bm, ae, af, bn, dx, e7, dy, ag int32
	var e8, bX, bY, bZ, dz, dA, dB, dC, dD, b0, e9, aN, bo, b1, bp, fa int32
	var dE, Q, aO, fb, fc, fd, fe, dF, bq, b2, b3, dG, ff, b4, dH, fg int32
	var b5, b6, b7, dI, dJ, dK, dL, dM, b8, fh, aP, fi, dN, dO, fj, fk int32
	var fl, fm, aQ, e, R, E, dP, fn, aR, dQ, dR, aS, fo, aT, dS, dT int32
	var aU, fp, aV, dU, dV, dW, aW, fq, dX, F, q, r, fr, br, b9, fs int32
	var dY, dZ, d0, ca, cb, bs, ah, ai, bt, d1, ft, d2, d3, d4, fu, s int32
	var S, G, d5, fv, aX, d6, d7, aY, fw, aZ, d8, d9, a0, fx, a1, ea int32
	var eb, ec, a2, fy, ed, H, t, u, fz, bu, cc, fA, ee, ef, eg, cd int32
	var ce, bv, aj, ak, bw, eh, fB, ei, al, fC, cf, cg, ch, ej, ek, el int32
	var em, en, ci, fD, a3, bx, cj, by, fE, eo, T, a4, fF, fG, fH, fI int32
	var ep, bz, ck, a5, a6, fJ, eq, er, fK, cl, fL, fM, fN, es int32
	am = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(am) <= uint32(l2) {
		goto ab
	}
	U = l2 + -2
	cm = 1
	bA = l1 + cm
	a7 = l2 + -1
	bB = l1 + a7
	I = l0 + 16
	v = I + am
	bC = v - l2
	cn = bC + cm
	if l4 == l2 {
		goto ac
	}
	co = 0
	d = I
	V = co
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bg = d
		goto q
	case 1:
		goto ae
	default:
	}
	cE = v - d
	if uint32(cE) < uint32(l2) {
		goto m
	}
	if uint32(l2) < 9 {
		goto af
	}
	if 1023 < uint32(cE) {
		goto ag
	}
af:
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	h = d
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bC) < uint32(h) {
		goto m
	}
	K = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	y = cn - h
	cF = 0
	if h&3 == cF {
		goto D
	}
	if y == 0 {
		goto D
	}
	eB = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if eB != K&255 {
		goto ai
	}
	Y = h
	Z = y
g:
	bd = Y
	cR = Z
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if eH != K&255 {
		goto ak
	}
	aa = bd
al:
	if aa == 0 {
		goto m
	}
	eI = int32(*(*uint8)(unsafe.Add(b, uint32(aa+a7))))
	if eA&255 != eI {
		goto am
	}
	bJ = 0
	if U == bJ {
		bM = bJ
		goto E
	}
	bK = bA
	bL = aa + 1
	cT = U
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(bK))))
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	if cU != cV {
		goto ao
	}
	cW = 1
	cX = cT + -1
	if cX != 0 {
		bK = bK + cW
		bL = bL + cW
		cT = cX
		goto an
	}
	bM = bJ
E:
	if bM == 0 {
		c0 = aa
		goto F
	}
am:
	h = aa + 1
	goto ah
G:
	m.StepsLeft = a
	return l0
H:
	m.StepsLeft = a
	return es
n:
	fM = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if fM&64 != 0 {
		goto G
	}
	fN = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = fN + 1
	goto G
ac:
	aQ = 0
	e = I
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bz = e
		goto r
	case 1:
		goto aq
	default:
	}
	d4 = v - e
	if uint32(d4) < uint32(l2) {
		goto o
	}
	if uint32(l2) < 9 {
		goto ar
	}
	if 1023 < uint32(d4) {
		goto as
	}
ar:
	fu = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	s = e
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bC) < uint32(s) {
		goto o
	}
	S = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	G = cn - s
	d5 = 0
	if s&3 == d5 {
		goto I
	}
	if G == 0 {
		goto I
	}
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if fv != S&255 {
		goto au
	}
	aj = s
	ak = G
h:
	bw = aj
	eh = ak
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fB = int32(*(*uint8)(unsafe.Add(b, uint32(bw))))
	if fB != S&255 {
		goto aw
	}
	al = bw
ax:
	if al == 0 {
		goto o
	}
	fC = int32(*(*uint8)(unsafe.Add(b, uint32(al+a7))))
	if fu&255 != fC {
		goto ay
	}
	cf = 0
	if U == cf {
		ci = cf
		goto J
	}
	cg = bA
	ch = al + 1
	ej = U
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ek = int32(*(*uint8)(unsafe.Add(b, uint32(cg))))
	el = int32(*(*uint8)(unsafe.Add(b, uint32(ch))))
	if ek != el {
		goto aA
	}
	em = 1
	en = ej + -1
	if en != 0 {
		cg = cg + em
		ch = ch + em
		ej = en
		goto az
	}
	ci = cf
J:
	if ci == 0 {
		ck = al
		goto K
	}
ay:
	s = al + 1
	goto at
ab:
	if uint32(am) < uint32(l2) {
		goto n
	}
	b5 = 0
	if am == b5 {
		b8 = b5
		goto L
	}
	b6 = l0 + 16
	b7 = l1
	dI = am
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(b6))))
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	if dJ != dK {
		goto aC
	}
	dL = 1
	dM = dI + -1
	if dM != 0 {
		b6 = b6 + dL
		b7 = b7 + dL
		dI = dM
		goto aB
	}
	b8 = b5
L:
	if b8 != 0 {
		goto n
	}
	fh = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fh + 1
	if uint32(l4) < 2 {
		goto aD
	}
	m.StepsLeft = a - 1
	aP = Fn5415(m, l4&-8+24)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(aP)+12)) = l4
	dN = 0
	*(*int32)(unsafe.Add(b, uint32(aP)+8)) = dN
	*(*int64)(unsafe.Add(b, uint32(aP))) = 94489280513
	dO = aP + 16
	if l4 == dN {
		goto aE
	}
	base.MemoryCopy(m, dO, l3, l4)
aE:
	fj = 0
	*(*uint8)(unsafe.Add(b, uint32(dO+l4))) = uint8(fj)
	m.StepsLeft = a
	return aP
m:
	if V == 0 {
		goto n
	}
	bO = l4 - l2
	if uint32(l4) <= uint32(l2) {
		goto aF
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	bP = Fn5419(m, V, bO, c1&-8+24)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(bP)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(bP))) = 94489280513
	c3 = c1 + V*bO
	bh = bP
aG:
	*(*int32)(unsafe.Add(b, uint32(bh)+12)) = c3
	eS = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	N = I + eS
	c4 = N + (co - l2)
	c = I
	ab = bh + 16
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch l2 {
	case 0:
		bq = c
		goto t
	case 1:
		goto aI
	default:
	}
	dk = N - c
	if uint32(dk) < uint32(l2) {
		goto p
	}
	if uint32(l2) < 9 {
		goto aJ
	}
	if 1023 < uint32(dk) {
		goto aK
	}
aJ:
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	n = c
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c4) < uint32(n) {
		goto p
	}
	P = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	C = c4 + 1 - n
	dl = 0
	if n&3 == dl {
		goto M
	}
	if C == 0 {
		goto M
	}
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if e1 != P&255 {
		goto aM
	}
	ae = n
	af = C
i:
	bn = ae
	dx = af
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	if e7 != P&255 {
		goto aO
	}
	ag = bn
aP:
	if ag == 0 {
		goto p
	}
	e8 = int32(*(*uint8)(unsafe.Add(b, uint32(ag+a7))))
	if e0&255 != e8 {
		goto aQ
	}
	bX = 0
	if U == bX {
		b0 = bX
		goto N
	}
	bY = bA
	bZ = ag + 1
	dz = U
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dA = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if dA != dB {
		goto aS
	}
	dC = 1
	dD = dz + -1
	if dD != 0 {
		bY = bY + dC
		bZ = bZ + dC
		dz = dD
		goto aR
	}
	b0 = bX
N:
	if b0 == 0 {
		b2 = ag
		goto O
	}
aQ:
	n = ag + 1
	goto aL
F:
	d = c0 + l2
	V = V + 1
	goto ad
q:
	if bg == 0 {
		goto m
	}
	c0 = bg
	goto F
ae:
	J = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	w = v - d
	cp = 0
	if d&3 == cp {
		goto P
	}
	if w == 0 {
		goto P
	}
	et = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if et != J&255 {
		goto aT
	}
	W = d
	X = w
j:
	ba = W
	cB = X
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ez = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if ez != J&255 {
		goto aV
	}
	cD = ba
aW:
	bg = cD
	goto q
u:
	cD = 0
	goto aW
a:
	if x == 0 {
		goto u
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ex == J&255 {
		bF = f
		a9 = g
		goto Q
	}
	if uint32(g) < 4 {
		bF = f
		a9 = g
		goto Q
	}
	a8 = f
	bD = g
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ey = *(*int32)(unsafe.Add(b, uint32(a8)))
	cy = ey ^ J&255*16843009
	cz = -2139062144
	if (16843008-cy|cy)&cz != cz {
		W = a8
		X = bD
		goto j
	}
	cA = a8 + 4
	bE = bD + -4
	if 3 < uint32(bE) {
		a8 = cA
		bD = bE
		goto aX
	}
	bF = cA
	a9 = bE
Q:
	if a9 == 0 {
		goto u
	}
	W = bF
	X = a9
	goto j
P:
	x = base.B2i32(w != cp)
	f = d
	g = w
	goto a
aT:
	an = w + -1
	cq = 0
	cr = base.B2i32(an != cq)
	ao = d + 1
	if ao&3 == cq {
		x = cr
		f = ao
		g = an
		goto a
	}
	if an == 0 {
		x = cr
		f = ao
		g = an
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if eu == J&255 {
		W = ao
		X = an
		goto j
	}
	ap = w + -2
	cs = 0
	ct = base.B2i32(ap != cs)
	aq = d + 2
	if aq&3 == cs {
		x = ct
		f = aq
		g = ap
		goto a
	}
	if ap == 0 {
		x = ct
		f = aq
		g = ap
		goto a
	}
	ev = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if ev == J&255 {
		W = aq
		X = ap
		goto j
	}
	ar = w + -3
	cu = 0
	cv = base.B2i32(ar != cu)
	cw = 3
	as = d + cw
	if as&cw == cu {
		x = cv
		f = as
		g = ar
		goto a
	}
	if ar == 0 {
		x = cv
		f = as
		g = ar
		goto a
	}
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if ew == J&255 {
		W = as
		X = ar
		goto j
	}
	cx = w + -4
	x = base.B2i32(cx != 0)
	f = d + 4
	g = cx
	goto a
aV:
	cC = cB + -1
	if cC != 0 {
		ba = ba + 1
		cB = cC
		goto aU
	}
	goto u
ag:
	eJ = m.G0
	az = eJ - 1024
	m.G0 = az
	if uint32(v-d) <= uint32(l2+-1) {
		goto v
	}
	be = 0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if be != 1024 {
		goto aZ
	}
	bN = l1
	bf = l2
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bf == 0 {
		goto a1
	}
	eK = int32(*(*uint8)(unsafe.Add(b, uint32(bN))))
	*(*int32)(unsafe.Add(b, uint32(az+eK<<2))) = bf
	bN = bN + 1
	bf = bf + -1
	goto a0
w:
	aa = 0
	goto al
b:
	if z == 0 {
		goto w
	}
	eF = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if eF == K&255 {
		bI = i
		bc = j
		goto R
	}
	if uint32(j) < 4 {
		bI = i
		bc = j
		goto R
	}
	bb = i
	bG = j
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = *(*int32)(unsafe.Add(b, uint32(bb)))
	cO = eG ^ K&255*16843009
	cP = -2139062144
	if (16843008-cO|cO)&cP != cP {
		Y = bb
		Z = bG
		goto g
	}
	cQ = bb + 4
	bH = bG + -4
	if 3 < uint32(bH) {
		bb = cQ
		bG = bH
		goto a2
	}
	bI = cQ
	bc = bH
R:
	if bc == 0 {
		goto w
	}
	Y = bI
	Z = bc
	goto g
D:
	z = base.B2i32(y != cF)
	i = h
	j = y
	goto b
ai:
	at = y + -1
	cG = 0
	cH = base.B2i32(at != cG)
	au = h + 1
	if au&3 == cG {
		z = cH
		i = au
		j = at
		goto b
	}
	if at == 0 {
		z = cH
		i = au
		j = at
		goto b
	}
	eC = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if eC == K&255 {
		Y = au
		Z = at
		goto g
	}
	av = y + -2
	cI = 0
	cJ = base.B2i32(av != cI)
	aw = h + 2
	if aw&3 == cI {
		z = cJ
		i = aw
		j = av
		goto b
	}
	if av == 0 {
		z = cJ
		i = aw
		j = av
		goto b
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if eD == K&255 {
		Y = aw
		Z = av
		goto g
	}
	ax = y + -3
	cK = 0
	cL = base.B2i32(ax != cK)
	cM = 3
	ay = h + cM
	if ay&cM == cK {
		z = cL
		i = ay
		j = ax
		goto b
	}
	if ax == 0 {
		z = cL
		i = ay
		j = ax
		goto b
	}
	eE = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if eE == K&255 {
		Y = ay
		Z = ax
		goto g
	}
	cN = y + -4
	z = base.B2i32(cN != 0)
	i = h + 4
	j = cN
	goto b
ak:
	cS = cR + -1
	if cS != 0 {
		bd = bd + 1
		cR = cS
		goto aj
	}
	goto w
ao:
	bM = cU - cV
	goto E
a3:
	bg = cZ
	goto q
S:
	m.G0 = az + 1024
	goto a3
v:
	cZ = 0
	goto S
aZ:
	*(*int32)(unsafe.Add(b, uint32(az+be))) = l2 + 1
	be = be + 4
	goto aY
a1:
	cY = v - l2
	L = d
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(cY) < uint32(L) {
		goto v
	}
	aA = 0
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == aA {
		cZ = L
		goto S
	}
	eL = int32(*(*uint8)(unsafe.Add(b, uint32(l1+aA))))
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(L+aA))))
	if eL == eM {
		aA = aA + 1
		goto a5
	}
	if L == cY {
		goto v
	}
	eN = int32(*(*uint8)(unsafe.Add(b, uint32(L+l2))))
	eO = *(*int32)(unsafe.Add(b, uint32(az+eN<<2)))
	L = L + eO
	goto a4
aF:
	eQ = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c2 = eQ + V*bO
	m.StepsLeft = a - 1
	bQ = Fn5415(m, c2&-8+24)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR == 0 {
		*(*int32)(unsafe.Add(b, uint32(bQ)+8)) = 0
		*(*int64)(unsafe.Add(b, uint32(bQ))) = 94489280513
		c3 = c2
		bh = bQ
		goto aG
	}
s:
	m.StepsLeft = a
	return 0
p:
	if uint32(N) <= uint32(c) {
		dH = ab
		goto a6
	}
	b4 = N - c
	if b4 == 0 {
		goto a7
	}
	base.MemoryCopy(m, ab, c, b4)
a7:
	dH = ab + b4
a6:
	fg = 0
	*(*uint8)(unsafe.Add(b, uint32(dH))) = uint8(fg)
	m.StepsLeft = a
	return bh
O:
	b3 = b2 - c
	if b3 == 0 {
		goto a8
	}
	base.MemoryCopy(m, ab, c, b3)
a8:
	dG = ab + b3
	if l4 == 0 {
		goto a9
	}
	base.MemoryCopy(m, dG, l3, l4)
a9:
	ff = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = ff + 1
	c = b2 + l2
	ab = dG + l4
	goto aH
t:
	if bq == 0 {
		goto p
	}
	b2 = bq
	goto O
aI:
	O = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	A = N - c
	c5 = 0
	if c&3 == c5 {
		goto T
	}
	if A == 0 {
		goto T
	}
	eT = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if eT != O&255 {
		goto ba
	}
	ac = c
	ad = A
k:
	bk = ac
	dh = ad
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if eZ != O&255 {
		goto bc
	}
	dj = bk
bd:
	bq = dj
	goto t
x:
	dj = 0
	goto bd
c:
	if B == 0 {
		goto x
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if eX == O&255 {
		bT = k
		bj = l
		goto U
	}
	if uint32(l) < 4 {
		bT = k
		bj = l
		goto U
	}
	bi = k
	bR = l
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eY = *(*int32)(unsafe.Add(b, uint32(bi)))
	de = eY ^ O&255*16843009
	df = -2139062144
	if (16843008-de|de)&df != df {
		ac = bi
		ad = bR
		goto k
	}
	dg = bi + 4
	bS = bR + -4
	if 3 < uint32(bS) {
		bi = dg
		bR = bS
		goto be
	}
	bT = dg
	bj = bS
U:
	if bj == 0 {
		goto x
	}
	ac = bT
	ad = bj
	goto k
T:
	B = base.B2i32(A != c5)
	k = c
	l = A
	goto c
ba:
	aB = A + -1
	c6 = 0
	c7 = base.B2i32(aB != c6)
	aC = c + 1
	if aC&3 == c6 {
		B = c7
		k = aC
		l = aB
		goto c
	}
	if aB == 0 {
		B = c7
		k = aC
		l = aB
		goto c
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if eU == O&255 {
		ac = aC
		ad = aB
		goto k
	}
	aD = A + -2
	c8 = 0
	c9 = base.B2i32(aD != c8)
	aE = c + 2
	if aE&3 == c8 {
		B = c9
		k = aE
		l = aD
		goto c
	}
	if aD == 0 {
		B = c9
		k = aE
		l = aD
		goto c
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if eV == O&255 {
		ac = aE
		ad = aD
		goto k
	}
	aF = A + -3
	da = 0
	db = base.B2i32(aF != da)
	dc = 3
	aG = c + dc
	if aG&dc == da {
		B = db
		k = aG
		l = aF
		goto c
	}
	if aF == 0 {
		B = db
		k = aG
		l = aF
		goto c
	}
	eW = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if eW == O&255 {
		ac = aG
		ad = aF
		goto k
	}
	dd = A + -4
	B = base.B2i32(dd != 0)
	k = c + 4
	l = dd
	goto c
bc:
	di = dh + -1
	if di != 0 {
		bk = bk + 1
		dh = di
		goto bb
	}
	goto x
aK:
	e9 = m.G0
	aN = e9 - 1024
	m.G0 = aN
	if uint32(N-c) <= uint32(l2+-1) {
		goto y
	}
	bo = 0
bf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bo != 1024 {
		goto bg
	}
	b1 = l1
	bp = l2
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bp == 0 {
		goto bi
	}
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	*(*int32)(unsafe.Add(b, uint32(aN+fa<<2))) = bp
	b1 = b1 + 1
	bp = bp + -1
	goto bh
z:
	ag = 0
	goto aP
d:
	if D == 0 {
		goto z
	}
	e5 = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if e5 == P&255 {
		bW = o
		bm = p
		goto V
	}
	if uint32(p) < 4 {
		bW = o
		bm = p
		goto V
	}
	bl = o
	bU = p
bj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e6 = *(*int32)(unsafe.Add(b, uint32(bl)))
	du = e6 ^ P&255*16843009
	dv = -2139062144
	if (16843008-du|du)&dv != dv {
		ae = bl
		af = bU
		goto i
	}
	dw = bl + 4
	bV = bU + -4
	if 3 < uint32(bV) {
		bl = dw
		bU = bV
		goto bj
	}
	bW = dw
	bm = bV
V:
	if bm == 0 {
		goto z
	}
	ae = bW
	af = bm
	goto i
M:
	D = base.B2i32(C != dl)
	o = n
	p = C
	goto d
aM:
	aH = C + -1
	dm = 0
	dn = base.B2i32(aH != dm)
	aI = n + 1
	if aI&3 == dm {
		D = dn
		o = aI
		p = aH
		goto d
	}
	if aH == 0 {
		D = dn
		o = aI
		p = aH
		goto d
	}
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if e2 == P&255 {
		ae = aI
		af = aH
		goto i
	}
	aJ = C + -2
	do = 0
	dp = base.B2i32(aJ != do)
	aK = n + 2
	if aK&3 == do {
		D = dp
		o = aK
		p = aJ
		goto d
	}
	if aJ == 0 {
		D = dp
		o = aK
		p = aJ
		goto d
	}
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if e3 == P&255 {
		ae = aK
		af = aJ
		goto i
	}
	aL = C + -3
	dq = 0
	dr = base.B2i32(aL != dq)
	ds = 3
	aM = n + ds
	if aM&ds == dq {
		D = dr
		o = aM
		p = aL
		goto d
	}
	if aL == 0 {
		D = dr
		o = aM
		p = aL
		goto d
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if e4 == P&255 {
		ae = aM
		af = aL
		goto i
	}
	dt = C + -4
	D = base.B2i32(dt != 0)
	o = n + 4
	p = dt
	goto d
aO:
	dy = dx + -1
	if dy != 0 {
		bn = bn + 1
		dx = dy
		goto aN
	}
	goto z
aS:
	b0 = dA - dB
	goto N
bk:
	bq = dF
	goto t
W:
	m.G0 = aN + 1024
	goto bk
y:
	dF = 0
	goto W
bg:
	*(*int32)(unsafe.Add(b, uint32(aN+bo))) = l2 + 1
	bo = bo + 4
	goto bf
bi:
	dE = N - l2
	Q = c
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(dE) < uint32(Q) {
		goto y
	}
	aO = 0
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == aO {
		dF = Q
		goto W
	}
	fb = int32(*(*uint8)(unsafe.Add(b, uint32(l1+aO))))
	fc = int32(*(*uint8)(unsafe.Add(b, uint32(Q+aO))))
	if fb == fc {
		aO = aO + 1
		goto bm
	}
	if Q == dE {
		goto y
	}
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(Q+l2))))
	fe = *(*int32)(unsafe.Add(b, uint32(aN+fd<<2)))
	Q = Q + fe
	goto bl
aC:
	b8 = dJ - dK
	goto L
aD:
	if l4 == 0 {
		fk = *(*int32)(unsafe.Add(b, _consts[11]))
		m.StepsLeft = a
		return fk
	}
	fl = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
	fm = *(*int32)(unsafe.Add(b, uint32(fl<<2)+uint32(_consts[12])))
	es = fm
	goto H
o:
	if aQ != 0 {
		es = aQ
		goto H
	}
	goto n
K:
	if aQ != 0 {
		cl = aQ
		goto bn
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	a6 = Fn5415(m, a5&-8+24)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(a6)+12)) = a5
	eq = 0
	*(*int32)(unsafe.Add(b, uint32(a6)+8)) = eq
	*(*int64)(unsafe.Add(b, uint32(a6))) = 94489280513
	er = a6 + 16
	if a5 == eq {
		goto bo
	}
	base.MemoryCopy(m, er, I, a5)
bo:
	fK = 0
	*(*uint8)(unsafe.Add(b, uint32(er+a5))) = uint8(fK)
	cl = a6
bn:
	if l2 == 0 {
		goto bp
	}
	base.MemoryCopy(m, cl+(ck-I)+16, l3, l2)
bp:
	fL = *(*int32)(unsafe.Add(b, uint32(l5)))
	*(*int32)(unsafe.Add(b, uint32(l5))) = fL + 1
	aQ = cl
	e = ck + l2
	goto ap
r:
	if bz == 0 {
		goto o
	}
	ck = bz
	goto K
aq:
	R = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	E = v - e
	dP = 0
	if e&3 == dP {
		goto X
	}
	if E == 0 {
		goto X
	}
	fn = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if fn != R&255 {
		goto bq
	}
	ah = e
	ai = E
l:
	bt = ah
	d1 = ai
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ft = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if ft != R&255 {
		goto bs
	}
	d3 = bt
bt:
	bz = d3
	goto r
A:
	d3 = 0
	goto bt
e:
	if F == 0 {
		goto A
	}
	fr = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if fr == R&255 {
		cb = q
		bs = r
		goto Y
	}
	if uint32(r) < 4 {
		cb = q
		bs = r
		goto Y
	}
	br = q
	b9 = r
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fs = *(*int32)(unsafe.Add(b, uint32(br)))
	dY = fs ^ R&255*16843009
	dZ = -2139062144
	if (16843008-dY|dY)&dZ != dZ {
		ah = br
		ai = b9
		goto l
	}
	d0 = br + 4
	ca = b9 + -4
	if 3 < uint32(ca) {
		br = d0
		b9 = ca
		goto bu
	}
	cb = d0
	bs = ca
Y:
	if bs == 0 {
		goto A
	}
	ah = cb
	ai = bs
	goto l
X:
	F = base.B2i32(E != dP)
	q = e
	r = E
	goto e
bq:
	aR = E + -1
	dQ = 0
	dR = base.B2i32(aR != dQ)
	aS = e + 1
	if aS&3 == dQ {
		F = dR
		q = aS
		r = aR
		goto e
	}
	if aR == 0 {
		F = dR
		q = aS
		r = aR
		goto e
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if fo == R&255 {
		ah = aS
		ai = aR
		goto l
	}
	aT = E + -2
	dS = 0
	dT = base.B2i32(aT != dS)
	aU = e + 2
	if aU&3 == dS {
		F = dT
		q = aU
		r = aT
		goto e
	}
	if aT == 0 {
		F = dT
		q = aU
		r = aT
		goto e
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if fp == R&255 {
		ah = aU
		ai = aT
		goto l
	}
	aV = E + -3
	dU = 0
	dV = base.B2i32(aV != dU)
	dW = 3
	aW = e + dW
	if aW&dW == dU {
		F = dV
		q = aW
		r = aV
		goto e
	}
	if aV == 0 {
		F = dV
		q = aW
		r = aV
		goto e
	}
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if fq == R&255 {
		ah = aW
		ai = aV
		goto l
	}
	dX = E + -4
	F = base.B2i32(dX != 0)
	q = e + 4
	r = dX
	goto e
bs:
	d2 = d1 + -1
	if d2 != 0 {
		bt = bt + 1
		d1 = d2
		goto br
	}
	goto A
as:
	fD = m.G0
	a3 = fD - 1024
	m.G0 = a3
	if uint32(v-e) <= uint32(l2+-1) {
		goto B
	}
	bx = 0
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bx != 1024 {
		goto bw
	}
	cj = l1
	by = l2
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if by == 0 {
		goto by
	}
	fE = int32(*(*uint8)(unsafe.Add(b, uint32(cj))))
	*(*int32)(unsafe.Add(b, uint32(a3+fE<<2))) = by
	cj = cj + 1
	by = by + -1
	goto bx
C:
	al = 0
	goto ax
f:
	if H == 0 {
		goto C
	}
	fz = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if fz == S&255 {
		ce = t
		bv = u
		goto Z
	}
	if uint32(u) < 4 {
		ce = t
		bv = u
		goto Z
	}
	bu = t
	cc = u
bz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fA = *(*int32)(unsafe.Add(b, uint32(bu)))
	ee = fA ^ S&255*16843009
	ef = -2139062144
	if (16843008-ee|ee)&ef != ef {
		aj = bu
		ak = cc
		goto h
	}
	eg = bu + 4
	cd = cc + -4
	if 3 < uint32(cd) {
		bu = eg
		cc = cd
		goto bz
	}
	ce = eg
	bv = cd
Z:
	if bv == 0 {
		goto C
	}
	aj = ce
	ak = bv
	goto h
I:
	H = base.B2i32(G != d5)
	t = s
	u = G
	goto f
au:
	aX = G + -1
	d6 = 0
	d7 = base.B2i32(aX != d6)
	aY = s + 1
	if aY&3 == d6 {
		H = d7
		t = aY
		u = aX
		goto f
	}
	if aX == 0 {
		H = d7
		t = aY
		u = aX
		goto f
	}
	fw = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if fw == S&255 {
		aj = aY
		ak = aX
		goto h
	}
	aZ = G + -2
	d8 = 0
	d9 = base.B2i32(aZ != d8)
	a0 = s + 2
	if a0&3 == d8 {
		H = d9
		t = a0
		u = aZ
		goto f
	}
	if aZ == 0 {
		H = d9
		t = a0
		u = aZ
		goto f
	}
	fx = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if fx == S&255 {
		aj = a0
		ak = aZ
		goto h
	}
	a1 = G + -3
	ea = 0
	eb = base.B2i32(a1 != ea)
	ec = 3
	a2 = s + ec
	if a2&ec == ea {
		H = eb
		t = a2
		u = a1
		goto f
	}
	if a1 == 0 {
		H = eb
		t = a2
		u = a1
		goto f
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(a2))))
	if fy == S&255 {
		aj = a2
		ak = a1
		goto h
	}
	ed = G + -4
	H = base.B2i32(ed != 0)
	t = s + 4
	u = ed
	goto f
aw:
	ei = eh + -1
	if ei != 0 {
		bw = bw + 1
		eh = ei
		goto av
	}
	goto C
aA:
	ci = ek - el
	goto J
bA:
	bz = ep
	goto r
aa:
	m.G0 = a3 + 1024
	goto bA
B:
	ep = 0
	goto aa
bw:
	*(*int32)(unsafe.Add(b, uint32(a3+bx))) = l2 + 1
	bx = bx + 4
	goto bv
by:
	eo = v - l2
	T = e
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eo) < uint32(T) {
		goto B
	}
	a4 = 0
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == a4 {
		ep = T
		goto aa
	}
	fF = int32(*(*uint8)(unsafe.Add(b, uint32(l1+a4))))
	fG = int32(*(*uint8)(unsafe.Add(b, uint32(T+a4))))
	if fF == fG {
		a4 = a4 + 1
		goto bC
	}
	if T == eo {
		goto B
	}
	fH = int32(*(*uint8)(unsafe.Add(b, uint32(T+l2))))
	fI = *(*int32)(unsafe.Add(b, uint32(a3+fH<<2)))
	T = T + fI
	goto bB
}
func Fn1606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var al, ar, as, bb, bc, bd, be, bf, bg, bh, H, I, J, K, L, N int32
	var O, s, t, u, v, w, x, y, k, p, q, r, l, z, A, n int32
	var at, au, bi, bj, P, B, av, bk, bl, bm, aw, ax, ay, az, aA, aB int32
	var Q, R, S, T, U, C, D, aC, d, c, i, g, e, f, h, bn int32
	var bo, bp, bq, j, br, bs, bt, aD, am, bu, bv, bw, aE, aF, V, E int32
	var W, an, bx, aG, by, aH, aI, bz, bA, bB, bC, aJ, ao, bD, bE, bF int32
	var X, F, Y, aK, aL, aM, aN, bG, bH, bI, aO, ap, bJ, bK, bL, G int32
	var o, Z, bM, bN, bO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, aq int32
	al = 0
	if l1 == al {
		aq = al
		goto d
	}
	if l2 == 0 {
		aq = al
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = ar & 1
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)))
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = bb
	I = bc
	J = bd
	K = be
	L = bf
	N = bg
	O = bh
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = H
	t = I
	u = J
	v = K
	w = L
	x = N
	y = O
	k = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = v
	q = t
	r = u
	l = s
	z = w
	A = x
	n = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != 0 {
		Q = s
		R = t
		S = u
		T = v
		U = w
		C = x
		D = y
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if au == 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(at+n))))
	if bi == bj {
		goto s
	}
	d = l
	c = q
	i = r
	g = p
	e = z
	f = A
	h = n
i:
	bn = base.B2i32(uint32(h) <= uint32(f))
	if uint32(h) <= uint32(f) {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(bo+f))))
	j = bp
u:
	if as|k != 0 {
		goto j
	}
	if j == 32 {
		goto v
	}
	if j != 9 {
		goto j
	}
v:
	if 1 < uint32(e) {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if br == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) < uint32(bs+1) {
		aa = d
		ab = c
		ac = e
		goto a
	}
	bt = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bt)
	aD = c + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am == 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, aD, bu, am)
w:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = d + (bv ^ -1)
	I = aD + am
	J = i
	K = g
	L = bw
	N = f
	O = h
	goto e
d:
	m.StepsLeft = b
	return aq
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai
	aq = ad
	goto d
a:
	ad = 2
	ae = g
	af = ab
	ag = i
	ah = aa
	ai = ac
	aj = f
	ak = h
	goto b
x:
	ad = 2
	ae = g
	af = a9
	ag = i
	ah = 0
	ai = ba
	aj = f
	ak = h
	goto b
l:
	goto x
y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	a4 = -1
	a5 = e + a4
	a6 = d + a4
	a7 = c + 1
	if uint32(h) <= uint32(f) {
		goto z
	}
	H = a6
	I = a7
	J = i
	K = g
	L = a5
	N = f + 1
	O = h
	goto e
h:
	if uint32(C) < uint32(D) {
		d = Q
		c = R
		i = S
		g = T
		e = U
		f = C
		h = D
		goto i
	}
	if S != 0 {
		d = Q
		c = R
		i = S
		g = T
		e = U
		f = C
		h = D
		goto i
	}
	aC = 0
	ad = aC
	ae = T
	af = R
	ag = aC
	ah = Q
	ai = U
	aj = C
	ak = D
	goto b
A:
	Q = l
	R = q
	S = r
	T = p
	U = z
	C = A
	D = n
	goto h
g:
	goto A
s:
	P = n + 1
	if uint32(au) <= uint32(P) {
		goto B
	}
	ax = q
	ay = l
	az = z
	aA = A
	aB = P
C:
	p = p + 1
	q = ax
	r = r + -1
	l = ay
	z = az
	A = aA
	n = aB
	goto r
B:
	if !(uint32(P) <= uint32(l)) {
		ad = 2
		ae = p
		af = q
		ag = r
		ah = l
		ai = z
		aj = A
		ak = n
		goto b
	}
	B = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = q + B
	if P != B {
		bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+B))))
		*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bl)
		B = B + 1
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aw = 0
	ax = av
	ay = l + (n ^ -1)
	az = bm
	aA = aw
	aB = aw
	goto C
t:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = bq
	goto u
c:
	goto y
j:
	if ar&2 == 0 {
		goto E
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(bz) <= uint32(e) {
		goto m
	}
E:
	if uint32(j+-33) < 28 {
		goto F
	}
	if 64 < uint32(j+-62) {
		goto m
	}
F:
	if 1 < uint32(e) {
		X = d
		F = c
		Y = e
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bA == 0 {
		X = d
		F = c
		Y = e
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) < uint32(bB+1) {
		aa = d
		ab = c
		ac = e
		goto a
	}
	bC = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bC)
	aJ = c + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ao == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, aJ, bD, ao)
G:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = d + (bE ^ -1)
	F = aJ + ao
	Y = bF
n:
	if X == 0 {
		a9 = F
		ba = Y
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(j)
	aK = -1
	aL = Y + aK
	aM = X + aK
	aN = F + 1
	if uint32(h) <= uint32(f) {
		aV = aM
		aW = aN
		aX = aL
		aY = k
		goto o
	}
	a0 = aM
	a1 = aN
	a2 = aL
	a3 = k
H:
	s = a0
	t = a1
	u = i
	v = g
	w = a2
	x = f + 1
	y = h
	k = a3
	goto f
k:
	if d == 0 {
		a9 = c
		ba = e
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE == 0 {
		goto c
	}
	aF = 0
	V = aF
	E = 1
	W = aF
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i+-1 == V {
		goto J
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+V))))
	bx = int32(*(*int8)(unsafe.Add(a, uint32(aE+W))))
	if an != bx {
		goto K
	}
	aG = W + 1
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aG) < uint32(by) {
		aH = E
		aI = aG
		goto p
	}
J:
	if E != 0 {
		s = d
		t = c
		u = i
		v = g
		w = e
		x = f
		y = h
		k = E
		goto f
	}
	goto c
p:
	V = V + 1
	E = aH
	W = aI
	goto I
K:
	if W != 0 {
		goto c
	}
	if an == 32 {
		goto L
	}
	if an != 9 {
		goto c
	}
L:
	aH = E + 1
	aI = 0
	goto p
o:
	aZ = 0
	s = aV
	t = aW
	u = i + -1
	v = g + 1
	w = aX
	x = aZ
	y = aZ
	k = aY
	goto f
m:
	if 3 < uint32(e) {
		G = d
		o = c
		Z = e
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bG == 0 {
		G = d
		o = c
		Z = e
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(d) < uint32(bH+1) {
		aa = d
		ab = c
		ac = e
		goto a
	}
	bI = 61
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bI)
	aO = c + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ap == 0 {
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, aO, bJ, ap)
M:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = d + (bK ^ -1)
	o = aO + ap
	Z = bL
q:
	if uint32(G) < 3 {
		aa = G
		ab = o
		ac = Z
		goto a
	}
	bM = 61
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>4))+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bO)
	aP = -3
	aQ = Z + aP
	aR = G + aP
	aS = o + 3
	aT = 0
	aU = k - base.B2i32(k != aT)
	if bn == aT {
		a0 = aR
		a1 = aS
		a2 = aQ
		a3 = aU
		goto H
	}
	aV = aR
	aW = aS
	aX = aQ
	aY = aU
	goto o
z:
	a8 = 0
	H = a6
	I = a7
	J = i + -1
	K = g + 1
	L = a5
	N = a8
	O = a8
	goto e
}
func Fn1842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, o, c, e, j, U, g, k, V, u, v, w, W, X, Y, p int32
	var x, l, Z, y, z, aa, ab, ac, ad, ae, af, ag, A, ah, ai, aj int32
	var q, B, C, ak, al, D, am, an, f, d, ao, r, ap, aq, E, n int32
	var F, ar, i, as, G, at, au, av, aw, ax, H, ay, I, az, aA, aB int32
	var aC, J, K, aD, aE, aF, aG, aH, L, aI, N, aJ, aK, aL, aM, aN int32
	var O, P, aO, aP, aQ, aR, aS, aT, aU, Q, R, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, S, a4, T, a5, a6, a7, a8, a9, h, s int32
	t = 1
	if l0 == 0 {
		s = t
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		s = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	c = o
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch e ^ -1 + j {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
w:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = a4
c:
	if h != 0 {
		c = h
		goto s
	}
d:
	s = 1
g:
	m.StepsLeft = b
	return s
h:
	if l2 == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T == a5 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32, int32))(m, l3, T)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	h = f
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	goto w
x:
	if f == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 0
	goto h
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = f
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
B:
	if l2 == 0 {
		N = c
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K == aD {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, l3, K)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L == aI {
		goto E
	}
	N = L
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32))(m, l3, N)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = f
	goto c
F:
	if d == 0 {
		goto x
	}
	goto e
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if am != 46 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if an != 46 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 == 0 {
		goto F
	}
	if d == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao-r != 2 {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ap != 46 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if aq != 46 {
		goto e
	}
	goto b
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U != 46 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != V {
		goto f
	}
	if g == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if u != v {
		goto G
	}
	if l0 != 0 {
		goto H
	}
	x = 0
I:
	if x == 0 {
		goto b
	}
G:
	if l1 == 0 {
		goto j
	}
	l = u
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(l) {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z != 58 {
		l = l + 1
		goto J
	}
	goto b
K:
	if l2 == 0 {
		goto k
	}
	if e == j {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	if k != 0 {
		goto L
	}
	if l0 != 0 {
		goto M
	}
	B = 0
N:
	if B == 0 {
		goto O
	}
	C = 8519962
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y
Q:
	if l2 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == aa {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32, int32))(m, l3, z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
l:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = g
	goto c
f:
	if g == 0 {
		goto K
	}
	goto j
H:
	w = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W != 0 {
		p = w
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X != 0 {
		p = w
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = base.B2i32(Y != 0)
m:
	x = p
	goto I
P:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = y
	goto Q
a:
	m.StepsLeft = b
	return 0
L:
	D = 8519962
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	goto d
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto d
M:
	A = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah != 0 {
		q = A
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai != 0 {
		q = A
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(aj != 0)
n:
	B = q
	goto N
z:
	if f == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = O
	if l2 == O {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P == aO {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32, int32))(m, l3, P)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
o:
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
S:
	if l2 == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R == aV {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32, int32))(m, l3, R)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
p:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = f
	goto c
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	m.StepsLeft = b - 1
	i = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if i != 0 {
		goto T
	}
	if l2 == 0 {
		I = c
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == at {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32))(m, l3, G)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H == ay {
		goto W
	}
	I = H
U:
	az = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32, int32))(m, l3, I)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
W:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
T:
	J = 8519962
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i
	goto B
R:
	if l2 == 0 {
		goto q
	}
	if e == j {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
q:
	Q = 8519962
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	goto S
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if a1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
		goto h
	}
	if l2 == 0 {
		goto r
	}
	if e == j {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32, int32))(m, l3, e)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
r:
	S = 8519962
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto d
}
func Fn1888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, g, I, r, J, K, s, h, L, N, d, O, P, f, Q int32
	var R, S, T, U, V, W, X, t, c, Y, Z, aa, u, ab, v, ac int32
	var ad, ae, af, w, ag, ah, ai, x, aj, ak, al, am, an, ao, y, ap int32
	var aq, ar, as, z, at, au, A, av, aw, ax, i, ay, az, B, j, aA int32
	var o, aB, aC, C, D, e, k, aD, E, F, p, aE, aF, aG, aH, l int32
	var aI, aJ, aK, aL, q, aM, aN, aO, aP, aQ, n, aR, aS int32
	if !(uint32(l1) < uint32(l2)) {
		G = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(G)+72)) = 1
		m.StepsLeft = b
		return l2
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H != 47 {
		goto j
	}
	g = l1 + 1
	if uint32(g) < uint32(l2) {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = r
	e = l2
b:
	k = e
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(l2) {
		goto m
	}
	l = l2
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn1853(m, aI, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return l
c:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn1887(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn1887(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return n
j:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aK)+72)) = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aL + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
		n = l1
		goto d
	}
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch K + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto o
	default:
	case 58:
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = z
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = z
	e = g
	goto b
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = s
	if uint32(l2) <= uint32(h) {
		C = l2
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if az == 58 {
		goto r
	}
	D = h
s:
	e = D
	goto b
e:
	if i == 0 {
		goto c
	}
	e = i
	goto b
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = A
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+40)) = A
	m.StepsLeft = b - 1
	aw = Fn1897(m, l0, c+1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = aw
	goto e
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = g
	d = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(l2) {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1889(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
p:
	s = l1 + 2
	m.StepsLeft = b - 1
	h = Fn1893(m, l0, s, l2, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h != 0 {
		goto q
	}
	goto c
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn1889(m, l0, d, l3)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
x:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = d + 1
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = y
	m.StepsLeft = b - 1
	ap = Fn1898(m, l0, y, l2, l3)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = ap
	goto e
y:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = d + 1
	*(*int32)(unsafe.Add(a, uint32(X)+40)) = t
	c = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(l2) {
		goto A
	}
	m.StepsLeft = b - 1
	Y = Fn1896(m, l0, l2, l3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		e = l2
		goto b
	}
	goto g
B:
	m.StepsLeft = b - 1
	U = Fn1895(m, l0, f, l3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	e = f
	goto b
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch P + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
	default:
		goto w
	case 25:
		goto y
	case 31:
		goto x
	}
	m.StepsLeft = b - 1
	f = Fn1894(m, l0, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if f == 0 {
		n = 0
		goto d
	}
	if uint32(f) < uint32(l2) {
		goto C
	}
	m.StepsLeft = b - 1
	R = Fn1895(m, l0, f, l3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		e = l2
		goto b
	}
	goto h
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch T + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		d = f
		goto u
	default:
	}
	goto B
D:
	m.StepsLeft = b - 1
	al = Fn1896(m, l0, c, l3)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto g
	}
	e = c
	goto b
E:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = w
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag)+40)) = w
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = c + 1
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = x
	m.StepsLeft = b - 1
	aj = Fn1898(m, l0, x, l2, l3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = aj
	goto e
F:
	u = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = u
	m.StepsLeft = b - 1
	v = Fn1880(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if v == 0 {
		n = u
		goto d
	}
	m.StepsLeft = b - 1
	ad = Fn1897(m, l0, v, l2, l3)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = ad
	goto e
A:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aa + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto t
	default:
		goto D
	case 4:
	case 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		goto G
	case 31:
		goto E
	}
	goto F
G:
	c = c + 1
	goto z
i:
	D = C
	goto s
r:
	B = h + 1
	j = B
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(j) {
		o = l2
		goto I
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((aA+-48)&255) <= 9 {
		goto J
	}
	o = j
I:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+40)) = B
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+44)) = o
	C = o
	goto i
J:
	j = j + 1
	goto H
K:
	m.StepsLeft = b - 1
	Fn1887(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	l = E
	goto f
m:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aD != 47 {
		l = k
		goto f
	}
	E = 0
	F = k + 1
	m.StepsLeft = b - 1
	p = Fn1882(m, l0, F, l2, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if p == 0 {
		l = E
		goto f
	}
	m.StepsLeft = b - 1
	aF = Fn1883(m, l0, F, p, l3)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		k = p
		goto l
	}
	goto K
n:
	m.StepsLeft = b - 1
	q = Fn1886(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aN = Fn1883(m, l0, l1, q, l3)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aP = Fn1884(m, l0, q, l2, l3)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = aP
	goto d
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, v, w, am, k, x, y, z, an, A, B, ao, ap, aq, l, ar int32
	var as, h, n, at, au, av, o, p, q, r, g, i, C, j, e, c int32
	var aw, ax, f, D, ay, E, F, G, az, H, aA, aB, aC, I, aD, J int32
	var K, L, aE, s, aF, N, aG, O, P, Q, R, aH, S, T, U, aI int32
	var V, W, aJ, aK, aL, X, Y, Z, aa, ab, aM, ac, ad, aN, aO, aP int32
	var ae, t, af, ag, ah, aQ, ai, aj, aR, aS, aT, ak, aU, al, u int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if v == d {
		goto h
	}
	w = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if am != w {
		goto m
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(k)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == k {
		u = w
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y+z) <= uint32(an) {
		goto n
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(A)
b:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return u
i:
	al = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = al
	u = al
	goto d
e:
	g = v
	i = o
	C = p
	j = q
	e = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch i {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
	R = g&255 + -161
	if 93 < uint32(R) {
		goto p
	}
	if 161 < uint32((j+1)&255) {
		goto q
	}
p:
	if base.I32_extend8_s(j) < 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH + -1
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(T+U) <= uint32(aI) {
		goto s
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(V)
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(l) {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(as) <= uint32(ar) {
		goto b
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if au == h {
		goto t
	}
	o = 1
	p = h
	q = n
	r = n
	goto e
h:
	o = 0
	p = d
	q = d
	r = d
	goto e
n:
	B = y << 2
	if B == 0 {
		goto u
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ao+z<<2, x, B)
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap + aq
	goto h
v:
	o = 2
	p = h
	q = n
	r = d
	goto e
t:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(av)
	goto v
c:
	m.StepsLeft = b
	return 1
a:
	i = 0
	goto f
o:
	J = e + 95
	K = g & 255
	if K != 142 {
		goto j
	}
	if 62 < uint32(J&255) {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aE+L<<2))) = e&255 + 65216
	goto a
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(c) < uint32(l2) {
		goto w
	}
	m.StepsLeft = b
	return 0
x:
	if uint32(c+1) < uint32(l2) {
		goto y
	}
	I = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = I
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(f)
	m.StepsLeft = b
	return I
w:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ax) <= uint32(aw) {
		u = 15
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if !(f < 0) {
		D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D + 1
		ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(ay+D<<2))) = f
		goto g
	}
	if 161 < uint32((f+1)&255) {
		goto k
	}
	if 253 < uint32((f+112)&255) {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(F+G) <= uint32(az) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 15
k:
	goto x
z:
	H = F << 2
	if H == 0 {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA+G<<2, E, H)
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + aC
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	g = f
	i = 1
	e = aD
	goto f
j:
	if K != 143 {
		goto B
	}
	if uint32(J&255) <= 93 {
		goto C
	}
B:
	O = g
	P = 0
	Q = e
D:
	g = O
	i = 2
	C = P
	j = Q
	goto f
C:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(s) < uint32(l2)) {
		aF = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aF)
		*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
		goto i
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + N
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = e
	P = N
	Q = aG
	goto D
q:
	X = R*94 + j&255
	Y = X + -161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	if C == 0 {
		ae = 10732496
		goto l
	}
	if uint32(X) < 7372 {
		ae = 10703648
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa+ab) <= uint32(aM) {
		goto E
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ac)
	goto b
s:
	W = T << 2
	if W == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aJ+U<<2, S, W)
F:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK + aL
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(ae+Y<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t != 2097151 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ag+ah) <= uint32(aQ) {
		goto H
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ai)
	goto b
E:
	ad = aa << 2
	if ad == 0 {
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aN+ab<<2, Z, ad)
I:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO + aP
	goto a
G:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aU+ak<<2))) = t
	goto a
H:
	aj = ag << 2
	if aj == 0 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aR+ah<<2, af, aj)
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS + aT
	goto a
}
func Fn2428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, aB, c, z, T, U, aC, j, aD, A, B, C, V, aE, D, aF int32
	var W, X, Y, aG, E, Z, aH, F, aI, k, aJ, l, aK, aa, n, aL int32
	var G, f, ab, ac, ad, ae, H, af, ag, ah, I, ai, aj, aM, h, ak int32
	var e, aN, aO, J, K, aP, aQ, o, al, am, an, aR, aS, aT, aU, p int32
	var d, aV, aW, aX, ao, aY, aZ, a0, g, a1, ap, a2, a3, L, a4, N int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, O, be, bf, bg, bh, aq, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, ar, as, P, at, bt, bu int32
	var bv, au, q, bw, r, av, bx, by, bz, bA, bB, bC, bD, aw, bE, i int32
	var bF, Q, ax, bG, bH, bI, ay, s, bJ, t, az, bK, bL, bM, aA, bN int32
	var bO, bP, bQ, R, bR, bS, S, bT, bU, u, bV, v, bW, bX, bY, w int32
	var x int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aY, a5, a9, bj, bl, bn, bp, by, bA, bL, bN, bP, bX
	y = 0
	aB = m.G0
	c = aB - 624
	m.G0 = c
	if l3 == y {
		j = y
		goto f
	}
	m.StepsLeft = a - 1
	z = Fn2975(m, l3, 8446972, 8415514)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		j = y
		goto f
	}
	T = 0
	U = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	if U == 1 {
		j = T
		goto f
	}
	if U != 6 {
		A = T
		goto t
	}
	aC = *(*int32)(unsafe.Add(b, uint32(z)))
	j = aC
f:
	m.StepsLeft = a - 1
	aD = Fn2344(m, j)
	b = m.M
	a = m.StepsLeft
	A = aD
t:
	if A != 0 {
		goto u
	}
	B = 0
	C = *(*int32)(unsafe.Add(b, _consts[15]))
	if C == B {
		E = B
		goto j
	}
	V = *(*int32)(unsafe.Add(b, uint32(C)+12))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if aE == 1 {
		Y = V
		goto k
	}
	m.StepsLeft = a - 1
	D = Fn4802(m, C)
	b = m.M
	a = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	switch aF + -1 {
	case 0:
		Y = D
		goto k
	case 1:
		goto v
	default:
		E = B
	}
j:
	Z = E
w:
	*(*int32)(unsafe.Add(b, uint32(c))) = Z
	m.StepsLeft = a - 1
	Fn5355(m, 8451344, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
l:
	x = 0
g:
	m.G0 = c + 624
	m.StepsLeft = a
	return x
h:
	if l5 == 0 {
		x = w
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = e
	x = w
	goto g
c:
	if l6 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(l6))) = o
x:
	if l7 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(b, uint32(l7))) = as
y:
	if l4 == 0 {
		w = d
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = ar
	w = d
	goto h
u:
	F = 0
	if l1&3 == F {
		f = l1
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aI != 0 {
		goto z
	}
	ak = l1 - l1
A:
	m.StepsLeft = a - 1
	e = Fn2347(m, A, l1, ak, 0, 1)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if e == 0 {
		x = F
		goto g
	}
	aO = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if aO == 0 {
		w = F
		goto h
	}
	J = 0
	K = *(*int32)(unsafe.Add(b, uint32(e)))
	if K == J {
		o = J
		goto m
	}
	aP = *(*int32)(unsafe.Add(b, uint32(K)+12))
	if uint32(aP) < 4 {
		o = J
		goto m
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(K)+19)))
	o = base.B2i32(aQ == 115)
m:
	al = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if al != 0 {
		an = al
		goto B
	}
	am = 21
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = am
	an = am
B:
	aR = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = an
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = aR + 16
	m.StepsLeft = a - 1
	aS = Fn5312(m, c+108, 0, 8512707, c+96)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(b, uint32(c)+108))
	p = 0
	m.StepsLeft = a - 1
	d = Fn698(m, aU, aS, 8, 2, p, p, l3, p, p)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn5416(m, aW)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ao = 0
	if d == ao {
		v = ao
		goto n
	}
	m.StepsLeft = a - 1
	aY = Fn2970(m, d, l3)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l3 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l3)))
	if a0 == 0 {
		goto o
	}
	g = 0
	m.StepsLeft = a - 1
	Fn2929(m, l3, 2, g, g, g, g, g, g)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
o:
	m.StepsLeft = a - 1
	ap = Fn2429(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if 4294967195 < uint32(ap+-300) {
		goto C
	}
	if l3 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(l3)))
	if a3 == 0 {
		goto b
	}
	L = 0
	m.StepsLeft = a - 1
	Fn2929(m, l3, 9, 2, c+112, ap, L, L, L)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	v = d
n:
	m.StepsLeft = a - 1
	Fn2348(m, e)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	bX = Fn2924(m, v, 3)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto l
k:
	aG = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	E = aG + 16
	goto j
v:
	W = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if W != 0 {
		goto D
	}
	X = 8456567
E:
	Z = X
	goto w
D:
	X = W + 16
	goto E
a:
	m.StepsLeft = a
	return 0
e:
	ak = h - l1
	goto A
d:
	ab = f + -5
	ac = f + -4
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 4
	ae = ab + ad
	H = ac + ad
	af = *(*int32)(unsafe.Add(b, uint32(H)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = H
		goto F
	}
	ah = ae
	I = H
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 1
	aj = ah + ai
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if aM != 0 {
		ah = aj
		I = I + ai
		goto G
	}
	h = aj
	goto e
z:
	k = l1 + 1
	if k&3 == 0 {
		f = k
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aJ == 0 {
		h = k
		goto e
	}
	l = l1 + 2
	if l&3 == 0 {
		f = l
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aK == 0 {
		h = l
		goto e
	}
	aa = 3
	n = l1 + aa
	if n&aa == 0 {
		f = n
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aL == 0 {
		h = n
		goto e
	}
	G = l1 + 4
	if G&3 != 0 {
		h = G
		goto e
	}
	f = G
	goto d
C:
	N = 0
	if o == N {
		ar = N
		as = N
		goto p
	}
	m.StepsLeft = a - 1
	a5 = Fn2934(m, d, 8581228, 10)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a7 = Fn2429(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 234 {
		O = 0
		goto q
	}
	m.StepsLeft = a - 1
	a9 = Fn2934(m, d, 8581248, 10)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn2429(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 334 {
		O = d
		goto q
	}
	m.StepsLeft = a - 1
	Fn2919(m, l0, l2, 8557958, 0)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
p:
	P = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if P == 0 {
		goto H
	}
	at = P + 16
	bt = *(*int32)(unsafe.Add(b, uint32(P)+12))
	m.StepsLeft = a - 1
	bu = Fn287(m, at, at, bt)
	b = m.M
	a = m.StepsLeft
	bv = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(bv)+12)) = bu
	au = *(*int32)(unsafe.Add(b, uint32(e)+4))
	q = au + 16
	bw = *(*int32)(unsafe.Add(b, uint32(au)+12))
	r = q
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q+bw) <= uint32(r) {
		goto J
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(uint32(av) < 32)|base.B2i32(av == 127) == 0 {
		r = r + 1
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = q
	m.StepsLeft = a - 1
	Fn2919(m, l0, l2, 8431208, c+64)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = a - 1
	be = Fn704(m, d, 57, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be < 0 {
		goto K
	}
	m.StepsLeft = a - 1
	bg = Fn705(m, d, 1)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if -1 < bg {
		goto L
	}
K:
	aq = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l2, 8491947, aq)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bj = Fn2924(m, d, 3)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	v = aq
	goto n
L:
	m.StepsLeft = a - 1
	bl = Fn2934(m, d, 8581301, 8)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bn = Fn2429(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bp = Fn2934(m, d, 8581239, 8)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn2429(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ar = O
	as = base.B2i32(uint32(br+-200) < 100) | base.B2i32(O != 0)
	goto p
r:
	m.StepsLeft = a - 1
	bC = Fn2429(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aw = bC + -300
	if 99 < uint32(aw) {
		goto M
	}
	if l3 == 0 {
		goto s
	}
	bE = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bE == 0 {
		goto s
	}
	i = 0
	m.StepsLeft = a - 1
	Fn2929(m, l3, 3, i, c+112, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
s:
	Q = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if Q == 0 {
		goto N
	}
	ax = Q + 16
	bG = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	m.StepsLeft = a - 1
	bH = Fn287(m, ax, ax, bG)
	b = m.M
	a = m.StepsLeft
	bI = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(bI)+12)) = bH
	ay = *(*int32)(unsafe.Add(b, uint32(e)+8))
	s = ay + 16
	bJ = *(*int32)(unsafe.Add(b, uint32(ay)+12))
	t = s
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s+bJ) <= uint32(t) {
		goto P
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(uint32(az) < 32)|base.B2i32(az == 127) == 0 {
		t = t + 1
		goto O
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = s
	m.StepsLeft = a - 1
	Fn2919(m, l0, l2, 8433640, c+32)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
H:
	m.StepsLeft = a - 1
	bA = Fn2934(m, d, 8580978, 16)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto r
J:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = q
	m.StepsLeft = a - 1
	by = Fn2942(m, d, 8581033, c+80)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto r
M:
	if 4294967196 <= uint32(aw) {
		goto c
	}
	goto b
i:
	m.StepsLeft = a - 1
	R = Fn2429(m, d, c+112)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if 4294967195 < uint32(R+-300) {
		goto Q
	}
	if l3 == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bS == 0 {
		goto b
	}
	S = 0
	m.StepsLeft = a - 1
	Fn2929(m, l3, 10, 2, c+112, R, S, S, S)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
N:
	aA = *(*int32)(unsafe.Add(b, _consts[16]))
	if aA == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aA
	m.StepsLeft = a - 1
	bN = Fn2942(m, d, 8581013, c+16)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto i
P:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = s
	m.StepsLeft = a - 1
	bL = Fn2942(m, d, 8581013, c+48)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto i
R:
	m.StepsLeft = a - 1
	bP = Fn2934(m, d, 8580961, 16)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto i
Q:
	if l3 == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(b, uint32(l3)))
	if bU == 0 {
		goto c
	}
	u = 0
	m.StepsLeft = a - 1
	Fn2929(m, l3, 10, u, c+112, R, u, u, u)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ag, c, g, G, H, ah, I, z, ai, J, K, aj, ak, L, N int32
	var A, O, B, al, am, P, an, ao, h, q, C, ap, Q, aq, ar, r int32
	var s, t, u, as, v, w, at, D, e, f, x, R, au, av, aw, E int32
	var ax, ay, S, az, aA, aB, T, aC, aD, U, V, i, aE, aF, aG, aH int32
	var W, X, aI, aJ, F, aK, j, aL, aM, aN, aO, aP, aQ, d, k, aR int32
	var aS, aT, aU, Y, aV, Z, aa, aW, ab, aX, l, aY, aZ, a0, a1, n int32
	var a2, a3, a4, a5, a6, o, a7, a8, ac, a9, ba, bb, bc int32
	var bd, y float64
	var ad, ae, af int64
	_, _, _, _, _ = au, aN, aS, aZ, a3
	p = 0
	ag = m.G0
	c = ag - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = -6
	if uint32(G) < uint32(g+G) {
		goto m
	}
	H = 1
	m.StepsLeft = b - 1
	Fn3420(m, H, 5)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	I = 0
	r = H
	s = p
	t = I
	u = I
d:
	m.StepsLeft = b - 1
	Fn3421(m, r, s, 0, t, u)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	m.G0 = c + 80
	m.StepsLeft = b
	return
f:
	x = N + 16
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if l2 == 0 {
		E = R
		goto n
	}
	m.StepsLeft = b - 1
	au = Fn2549(m, c+44, 8518791, 12, x, A, R)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	E = aw
n:
	if E < 1 {
		goto o
	}
	m.StepsLeft = b - 1
	ax = Fn2549(m, c+36, 8581403, 0, x, A, E)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = ax
p:
	y = *(*float64)(unsafe.Add(a, uint32(c)+64))
	if base.F64_eq(y, float64(-1)) != 0 {
		goto h
	}
	if base.F64_ge(y, float64(0)) == 0 {
		goto q
	}
	if base.F64_le(y, float64(1.844674407370955e+13)) != 0 {
		goto h
	}
q:
	az = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if az < 1 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn5416(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if T == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
s:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4805559569259818381
	m.StepsLeft = b - 1
	Fn3433(m, 6, 8397404, c+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	at = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_s(at)
	D = l1 + 8
	e = v
	f = w
	goto f
i:
	v = O
	w = 0
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	D = l1 + 8
	e = q
	f = h
	goto f
u:
	bd = *(*float64)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = bd
	D = l1 + 8
	e = q
	f = h
	goto f
m:
	z = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai != 6 {
		goto v
	}
	L = z
w:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	A = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = 0
	if g == 1 {
		goto i
	}
	B = l0 + 64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al != 4 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = am
y:
	if uint32(g) < 3 {
		goto i
	}
	h = l0 + 80
	if g == 3 {
		v = O
		w = h
		goto c
	}
	q = l0 + 96
	if g != 5 {
		v = q
		w = h
		goto c
	}
	C = l0 + 112
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch ap + -1 {
	case 0:
		v = q
		w = h
		goto c
	default:
	case 4:
		goto u
	}
	Q = 5
	m.StepsLeft = b - 1
	aq = Fn3449(m, C, c+64, Q)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto t
	}
	r = 9
	s = Q
	t = 21
	u = C
	goto d
a:
	m.StepsLeft = b
	return
v:
	J = c + 48
	K = 1
	m.StepsLeft = b - 1
	aj = Fn3453(m, z, J, K)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		L = J
		goto w
	}
	r = 9
	s = K
	t = 4
	u = z
	goto d
x:
	P = 2
	m.StepsLeft = b - 1
	an = Fn3446(m, B, c+76, P)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto y
	}
	r = 9
	s = P
	t = 0
	u = B
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	S = A
	goto p
h:
	ad = base.I64_trunc_sat_f64_s(base.F64_mul(y, float64(1e+06)))
	ae = 1000000
	af = base.I64_div_s(ad, ae)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ad - af*ae
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	i = Fn698(m, U, S, 8, 2, V, c+48, 0, c+32, c+40)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aF < 1 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5416(m, U)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
z:
	if i != 0 {
		F = V
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	aH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if W != 0 {
		goto B
	}
	X = 8439109
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8560092, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = aJ
A:
	if F == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn5416(m, F)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
D:
	if i != 0 {
		goto E
	}
	if f == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aL == 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	aN = Fn3545(m, j, aM)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto b
	}
	if e == 0 {
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aR == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	aS = Fn3548(m, k, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	goto e
B:
	X = W + 16
	goto C
E:
	if f == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aY == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aZ = Fn3545(m, l, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
k:
	if e == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if a2 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	a3 = Fn3547(m, n)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto g
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if a7&64 != 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
g:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(i)+56)))
	bc = bb | 16
	*(*uint16)(unsafe.Add(a, uint32(i)+56)) = uint16(bc)
	goto e
F:
	m.StepsLeft = b - 1
	Fn5096(m, j+8)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aQ
	goto j
G:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa&64 != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto b
	}
	if aa&128 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
H:
	m.StepsLeft = b - 1
	Fn5096(m, k+8)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aV&64 != 0 {
		goto L
	}
	Z = 262
M:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Z
	goto b
L:
	Z = 6
	goto M
K:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
I:
	m.StepsLeft = b - 1
	Fn5096(m, l+8)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	goto k
J:
	m.StepsLeft = b - 1
	Fn5096(m, n+8)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 6
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	goto l
}
func Fn2671(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aR, c, ah, F, aS, ai, G, aj, ak, aT, aU, aV, al, aW, am int32
	var an, aX, aY, H, I, J, K, aZ, ao, a0, e, a1, ap, a2, a3, L int32
	var N, a4, aq, O, ar, u, v, a5, as, a6, a7, at, P, au, Q, R int32
	var a8, a9, ba, bb, S, bc, bd, av, be, bf, l, T, bg, aw, d, bh int32
	var bi, bj, bk, bl, n, bm, bn, bo, o, bp, bq, br, bs, p, bt, bu int32
	var bv, bw, bx, by, ax, q, U, V, bz, w, ay, x, bA, W, X, az int32
	var y, i, bB, aA, aB, bC, aC, f, bD, bE, bF, bG, bH, r, bI, bJ int32
	var aD, aE, s, Y, Z, bK, z, aF, A, bL, aa, ab, aG, B, j, bM int32
	var aH, aI, bN, aJ, g, bO, bP, bQ, bR, bS, aK, t, ac, ad, bT, aL int32
	var C, aM, D, bU, ae, af, aN, E, k, bV, aO, aP, bW, aQ, h, bX int32
	var bY, bZ, b0, b1 int32
	_, _, _, _, _, _, _, _ = a1, a2, bE, bG, bP, bR, bY, b0
	ag = 0
	aR = m.G0
	c = aR - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(ah)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F) < 3 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ai = 0
	H = ai
	I = ag
	J = ah
	K = ai
k:
	m.StepsLeft = b - 1
	Fn3421(m, J, I, 0, H, K)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
l:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn174(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e != 0 {
		goto u
	}
	S = 0
v:
	m.StepsLeft = b - 1
	bc = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	av = *(*int32)(unsafe.Add(a, _consts[18]))
	be = *(*int32)(unsafe.Add(a, uint32(av)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(av)+16))
	l = bf
	T = be * 24
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto l
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bg == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l+20)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if S == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bh != S {
		goto b
	}
x:
	if aw == 0 {
		goto y
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if bi == 0 {
		goto b
	}
y:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if bj != 1 {
		goto z
	}
	m.StepsLeft = b - 1
	bk = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == 0 {
		goto A
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bm&64 != 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bn + 1
B:
	m.StepsLeft = b - 1
	Fn3480(m, c+16, 8478031, 12, n)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == 0 {
		goto C
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bt&64 != 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bu + 1
D:
	m.StepsLeft = b - 1
	Fn3480(m, c+16, 8478019, 11, p)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
E:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	m.StepsLeft = b - 1
	Fn3476(m, c+16, 8415342, 6, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	U = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < U {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if 47 < U {
		goto F
	}
	if U != 45 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if uint32((bz+-58)&255) < 246 {
		goto g
	}
F:
	w = q + 16
	ay = c + 44
	x = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	W = base.B2i32(bA == 45)
	X = int32(*(*int8)(unsafe.Add(a, uint32(w+W))))
	if uint32(V) < 2 {
		goto G
	}
	if X == 48 {
		f = x
		goto c
	}
G:
	az = V - W
	if 10 < az {
		f = x
		goto c
	}
	if X < 51 {
		goto H
	}
	if az == 10 {
		f = x
		goto c
	}
H:
	y = W + 1
	i = X + -48
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = i
	if V != y {
		goto J
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bB != 45 {
		goto K
	}
	aA = 0
	if i+-1 < aA {
		f = aA
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0 - i
L:
	f = 1
c:
	if f == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bE = Fn5242(m, ax, bD, c+16)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
b:
	l = l + 24
	T = T + -24
	goto w
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(ao)
	goto f
M:
	ao = 0
	goto n
t:
	if F == 0 {
		goto f
	}
	G = l0 + 48
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aj == 6 {
		goto N
	}
	ak = 1
	if aj == ak {
		al = 0
		goto o
	}
	m.StepsLeft = b - 1
	aT = Fn3453(m, G, c+40, 1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto p
	}
	H = 5
	I = ak
	J = 9
	K = G
	goto k
a:
	m.StepsLeft = b
	return
p:
	if F != 2 {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aW + -2 {
	case 0:
		goto M
	case 1:
		ao = 1
		goto n
	default:
	}
	am = 2
	an = l0 + 64
	m.StepsLeft = b - 1
	aX = Fn3443(m, an, c+39, am)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto f
	}
	H = 2
	I = am
	J = 9
	K = an
	goto k
o:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = al
	goto p
N:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	al = aV
	goto o
u:
	a1 = 11250896
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ap != 0 {
		L = ap
		goto O
	}
	m.StepsLeft = b - 1
	a2 = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = a3
O:
	N = *(*int32)(unsafe.Add(a, _consts[19]))
	a4 = *(*int32)(unsafe.Add(a, _consts[20]))
	aq = *(*int32)(unsafe.Add(a, uint32(N+(a4|L)<<2)))
	if aq == -1 {
		goto q
	}
	O = N + aq
	ar = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ar == e {
		Q = O
		goto r
	}
	u = O
	v = ar
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a5 != L {
		goto j
	}
	if v == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if as != a6 {
		goto j
	}
	m.StepsLeft = b - 1
	a7 = Fn7207(m, v+16, e+16, as)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		Q = u
		goto r
	}
j:
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if at == -1 {
		goto q
	}
	P = N + at
	au = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if au != e {
		u = P
		v = au
		goto P
	}
	Q = P
r:
	R = Q
Q:
	if R != 0 {
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8496971, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto l
R:
	ba = *(*int32)(unsafe.Add(a, uint32(R)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+84))
	S = bb
	goto v
q:
	R = 0
	goto Q
z:
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bI&64 != 0 {
		aD = 6
		goto T
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ + 1
	aD = 262
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if 57 < Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if 47 < Y {
		goto U
	}
	if Y != 45 {
		goto h
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if uint32((bK+-58)&255) < 246 {
		goto h
	}
U:
	z = s + 16
	aF = c + 44
	A = 0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aa = base.B2i32(bL == 45)
	ab = int32(*(*int8)(unsafe.Add(a, uint32(z+aa))))
	if uint32(Z) < 2 {
		goto V
	}
	if ab == 48 {
		g = A
		goto d
	}
V:
	aG = Z - aa
	if 10 < aG {
		g = A
		goto d
	}
	if ab < 51 {
		goto W
	}
	if aG == 10 {
		g = A
		goto d
	}
W:
	B = aa + 1
	j = ab + -48
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = j
	if Z != B {
		goto Y
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bM != 45 {
		goto Z
	}
	aH = 0
	if j+-1 < aH {
		g = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0 - j
aa:
	g = 1
d:
	if g == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	bP = Fn5242(m, aE, bO, c+16)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
A:
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o == 0 {
		goto ab
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bp&64 != 0 {
		goto ac
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bq + 1
ac:
	m.StepsLeft = b - 1
	Fn3480(m, c+16, 8478031, 12, o)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto m
ab:
	m.StepsLeft = b - 1
	Fn3477(m, c+16, 8478031, 12)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto m
C:
	m.StepsLeft = b - 1
	Fn3477(m, c+16, 8478019, 11)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto E
g:
	m.StepsLeft = b - 1
	bG = Fn5226(m, ax, q, c+16)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
J:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w+y))))
	aC = (bC + -48) & 255
	if 9 < uint32(aC) {
		f = x
		goto c
	}
	y = y + 1
	i = i*10 + aC
	goto I
K:
	aB = 0
	if i < aB {
		f = aB
		goto c
	}
	goto L
S:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if 57 < ac {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 47 < ac {
		goto ad
	}
	if ac != 45 {
		goto i
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if uint32((bT+-58)&255) < 246 {
		goto i
	}
ad:
	aL = 16
	C = t + aL
	aM = c + aL
	D = 0
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = base.B2i32(bU == 45)
	af = int32(*(*int8)(unsafe.Add(a, uint32(C+ae))))
	if uint32(ad) < 2 {
		goto ae
	}
	if af == 48 {
		h = D
		goto e
	}
ae:
	aN = ad - ae
	if 10 < aN {
		h = D
		goto e
	}
	if af < 51 {
		goto af
	}
	if aN == 10 {
		h = D
		goto e
	}
af:
	E = ae + 1
	k = af + -48
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = k
	if ad != E {
		goto ah
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bV != 45 {
		goto ai
	}
	aO = 0
	if k+-1 < aO {
		h = aO
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0 - k
s:
	h = 1
e:
	if h == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bY = Fn5242(m, aK, bX, 11252440)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	bR = Fn5226(m, aE, s, c+16)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
Y:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(z+B))))
	aJ = (bN + -48) & 255
	if 9 < uint32(aJ) {
		g = A
		goto d
	}
	B = B + 1
	j = j*10 + aJ
	goto X
Z:
	aI = 0
	if j < aI {
		g = aI
		goto d
	}
	goto aa
i:
	m.StepsLeft = b - 1
	b0 = Fn5226(m, aK, t, 11252440)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
ah:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(C+E))))
	aQ = (bW + -48) & 255
	if 9 < uint32(aQ) {
		h = D
		goto e
	}
	E = E + 1
	k = k*10 + aQ
	goto ag
ai:
	aP = 0
	if k < aP {
		h = aP
		goto e
	}
	goto s
	goto s
}
func Fn2729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, Z, c, aa, l, ab, ac, ad, ae, af, ag, ah, ai, aj, A, n int32
	var o, p, B, q, C, r, s, D, ak, al, am, an, t, E, F, ao int32
	var ap, aq, G, ar, as, at, au, av, aw, ax, f, g, ay, h, H, az int32
	var aA, aB, aC, aD, I, J, aE, aF, aG, K, L, aH, N, aI, aJ, aK int32
	var k, u, O, aL, v, P, Q, aM, aN, e, aO, aP, R, S, aQ, aR int32
	var aS, aT, T, aU, aV, aW, aX, w, U, aY, aZ, x, a0, a1, a2, a3 int32
	var d, i, a4, a5, a6, a7, a8, a9, ba, y, bb, bc, V, bd, be, bf int32
	var bg, bh, W, X, j, Y int32
	_ = ai
	z = 0
	Z = m.G0
	c = Z - 64
	m.G0 = c
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aa&32 != 0 {
		j = z
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ab = Fn2727(m, l)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		j = z
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[21]))
	if ae == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[22]))
	if af == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag | 32768
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah == 0 {
		goto g
	}
	ai = 32
	aj = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aj | 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(p) < uint32(n-o) {
		t = p
		E = A
		F = o
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		goto n
	}
	q = 16384
o:
	C = o - n + p
	if C != 0 {
		goto p
	}
	r = 16384
q:
	if uint32(r) < uint32(q) {
		goto r
	}
	s = r
s:
	m.StepsLeft = b - 1
	D = Fn5421(m, A, 1, n, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = an
	E = D
	F = am
m:
	if t == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, E+F, ao, t)
t:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = ap + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) <= uint32(ar+-1) {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, _consts[22]))
	if as == 0 {
		goto h
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	j = 2
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if au&16 != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = av | 1
u:
	*(*int32)(unsafe.Add(a, _consts[22])) = l0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aw&1 == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	g = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	h = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	H = g + 16
	if f == h {
		goto w
	}
	base.MemoryCopy(m, H, ax, f)
w:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(aB)+36)) = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aA
	Y = 48
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	aE = Fn4816(m, J, J+Y)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		d = h
		i = I
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if aG == 0 {
		d = h
		i = I
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K&32768 == 0 {
		e = 1
		goto e
	}
	L = 8192
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K&-40961 | L
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 16
	N = 0
	m.StepsLeft = b - 1
	Fn6840(m, N, L, 8503533, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[21]))
	if aJ != 0 {
		goto x
	}
	k = 0
y:
	if k == 0 {
		e = N
		goto e
	}
	u = 0
	if u < k {
		goto z
	}
	O = u
A:
	aL = *(*int32)(unsafe.Add(a, _consts[24]))
	v = aL
	P = O + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + -1
	if Q == 0 {
		e = u
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM != l0 {
		v = v + 4
		P = Q
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN & -8193
	e = 1
e:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aO + -2 {
	case 0:
		d = h
		i = e
		goto c
	case 1:
		goto i
	default:
	case 4:
		goto C
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+16)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
C:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if S == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aQ = Fn5426(m, R+16, S)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aQ
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aT
	T = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aU | T
	d = T
	i = e
c:
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+Y)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if i == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7 | 4096
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	switch d {
	default:
	case 1:
		y = d
		goto f
	case 2:
		goto j
	}
E:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc | 8192
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if V == 0 {
		goto k
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bd&1 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, V)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bh | 1
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	X = W
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	j = X
	goto b
n:
	q = (B + 4095) & -4096
	goto o
p:
	r = (C + 4095) & -4096
	goto q
r:
	s = q
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb | 16384
	X = y
	goto F
j:
	m.StepsLeft = b - 1
	Fn2733(m, l1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	y = 2
	goto f
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9 | 4096
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	if a8 != 0 {
		y = 1
		goto f
	}
	goto j
i:
	d = 2
	i = e
	goto c
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w&1 == 0 {
		x = w
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U == 0 {
		x = w
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, U)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = aZ
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = x & -2
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l0+32, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3 | 4096
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	goto E
x:
	m.StepsLeft = b - 1
	aK = Fn99(m, 11248408)
	a = m.M
	b = m.StepsLeft
	k = aK
	goto y
z:
	O = k
	goto A
D:
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	j = d
	goto b
}
func Fn2861(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aG, cY, d, bs, bt, bu, cZ, bv, aH, c0, bw, c1, c2, c3, l, c4 int32
	var p, c5, Y, c6, Z, c7, aa, c8, aI, q, bx, by, bz, bA, aJ, bB int32
	var bC, bD, aK, bE, bF, c9, C, bG, bH, da, bI, aL, bJ, db, dc, aM int32
	var aN, aO, aP, dd, de, bK, bL, df, dg, dh, i, D, n, c, o, bM int32
	var e, j, f, g, h, E, di, bN, aQ, bO, aR, F, aS, aT, aU, dj int32
	var dk, bP, bQ, bR, ab, ac, dl, dm, dn, bS, aV, bT, aW, G, aX, aY int32
	var aZ, do, dp, bU, bV, bW, ad, ae, dq, dr, ds, dt, du, dv, a0, dw int32
	var H, a1, bX, af, bY, bZ, dx, ag, a2, dy, b0, b1, b2, a3, b3, a4 int32
	var b4, b5, ah, b6, dz, b7, b8, dA, a5, dB, dC, dD, dE, dF, dG, I int32
	var ai, b9, a6, J, a7, a8, a9, dH, dI, ca, cb, cc, aj, ak, dJ, dK int32
	var dL, cd, ba, ce, bb, K, bc, bd, be, dM, dN, cf, cg, ch, al, am int32
	var dO, dP, dQ, ci, dR, dS, dT, bf, dU, L, bg, cj, an, ck, cl, dV int32
	var ao, bh, dW, cm, cn, co, bi, cp, bj, cq, cr, ap, cs, dX, ct, cu int32
	var dY, bk, dZ, d0, d1, d2, d3, cv, aq, d4, ar, d5, as, d6, cw, at int32
	var d7, bl, r, cx, cy, cz, cA, bm, cB, cC, cD, bn, cE, cF, d8, N int32
	var cG, O, d9, ea, eb, au, ec, av, ed, cH, aw, ee, bo, s, cI, cJ int32
	var cK, cL, bp, cM, cN, cO, bq, cP, cQ, ef, P, cR, cS, eg, eh, ei int32
	var k, ej, ek, el, em, en, cT, cU, cV, cW, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, Q, R, S, T, U, V, W, X, t, u, v, w, x int32
	var y, z, A, B, cX, eo int32
	var br int64
	_ = em
	aG = 0
	cY = m.G0
	d = cY - 48
	m.G0 = d
	*(*uint8)(unsafe.Add(b, uint32(d)+43)) = uint8(aG)
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = aG
	br = 0
	*(*int64)(unsafe.Add(b, uint32(d)+24)) = br
	*(*int64)(unsafe.Add(b, uint32(d)+16)) = br
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = br
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	bt = -3
	if uint32(bt) < uint32(bs+bt) {
		goto E
	}
	bu = 1
	m.StepsLeft = a - 1
	Fn3420(m, bu, 2)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bv = 0
	aM = aG
	aN = bu
	aO = bv
	aP = bv
r:
	m.StepsLeft = a - 1
	Fn3421(m, aN, aM, 0, aO, aP)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
s:
	m.G0 = d + 48
	m.StepsLeft = a
	return
l:
	de = int32(*(*uint8)(unsafe.Add(b, uint32(d)+43)))
	bK = 0
	m.StepsLeft = a - 1
	bL = Fn2969(m, l+16, 8515694, de|8, bK, bK)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bL
	if bL != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto s
E:
	aH = l0 + 48
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if c0 != 6 {
		goto G
	}
	bw = *(*int32)(unsafe.Add(b, uint32(aH)))
	*(*int32)(unsafe.Add(b, uint32(d)+44)) = bw
	l = bw
H:
	if l == 0 {
		goto t
	}
	c4 = *(*int32)(unsafe.Add(b, uint32(l)+12))
	p = l + 16
	if p&3 == 0 {
		q = p
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if c5 != 0 {
		goto I
	}
	bG = p - p
J:
	if c4 == bG {
		goto t
	}
K:
	aM = 1
	aN = 9
	aO = 16
	aP = aH
	goto r
a:
	m.StepsLeft = a
	return
t:
	bH = 1
	if bs == bH {
		goto l
	}
	da = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch da + -2 {
	case 0:
		goto L
	case 1:
		bI = bH
		goto u
	default:
	}
	aL = 2
	bJ = l0 + 64
	m.StepsLeft = a - 1
	db = Fn3443(m, bJ, d+43, aL)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto l
	}
	aM = aL
	aN = 9
	aO = aL
	aP = bJ
	goto r
G:
	m.StepsLeft = a - 1
	c1 = Fn3453(m, aH, d+44, 1)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto K
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(d)+44))
	l = c3
	goto H
c:
	bG = C - p
	goto J
b:
	bx = q + -5
	by = q + -4
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = 4
	bA = bx + bz
	aJ = by + bz
	bB = *(*int32)(unsafe.Add(b, uint32(aJ)))
	bC = -2139062144
	if (16843008-bB|bB)&bC == bC {
		bx = bA
		by = aJ
		goto M
	}
	bD = bA
	aK = aJ
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = 1
	bF = bD + bE
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if c9 != 0 {
		bD = bF
		aK = aK + bE
		goto N
	}
	C = bF
	goto c
I:
	Y = l + 17
	if Y&3 == 0 {
		q = Y
		goto b
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if c6 == 0 {
		C = Y
		goto c
	}
	Z = l + 18
	if Z&3 == 0 {
		q = Z
		goto b
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if c7 == 0 {
		C = Z
		goto c
	}
	aa = l + 19
	if aa&3 == 0 {
		q = aa
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if c8 == 0 {
		C = aa
		goto c
	}
	aI = l + 20
	if aI&3 != 0 {
		C = aI
		goto c
	}
	q = aI
	goto b
u:
	*(*uint8)(unsafe.Add(b, uint32(d)+43)) = uint8(bI)
	goto l
L:
	bI = 0
	goto u
F:
	m.StepsLeft = a - 1
	dg = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = dg
	i = 0
	D = i
	n = i
	c = i
	o = i
	bM = i
	e = i
	j = i
	f = i
	g = i
	h = i
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bM != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	E = Fn2862(m, d+8)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if E == 6 {
		goto P
	}
	if E == 0 {
		goto v
	}
	if D != 4 {
		goto w
	}
	if E != 7 {
		goto w
	}
	if o != 0 {
		goto Q
	}
w:
	switch E + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		t = n
		u = c
		v = o
		w = 0
		x = e
		y = j
		z = f
		A = g
		B = h
	}
d:
	cX = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if cX == 0 {
		goto T
	}
	m.StepsLeft = a - 1
	Fn5416(m, cX)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = 0
	D = E
	n = t
	c = u
	o = v
	bM = w
	e = x
	j = y
	f = z
	g = A
	h = B
	goto O
e:
	t = Q
	u = R
	v = S
	w = 0
	x = T
	y = U
	z = V
	A = W
	B = X
	goto d
j:
	Q = aD
	R = aE
	S = aF
	T = e
	U = j
	V = f
	W = 1
	X = h
	goto e
k:
	Q = ax
	R = c
	S = 0
	T = ay
	U = az
	V = aA
	W = aB
	X = aC
	goto e
x:
	ax = cW
	ay = e
	az = 0
	aA = f
	aB = g
	aC = h
	goto k
y:
	ax = cT
	ay = cU
	az = cV
	aA = 1
	aB = g
	aC = h
	goto k
v:
	if e == 0 {
		goto U
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
U:
	if c == 0 {
		goto V
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
V:
	el = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	em = Fn2924(m, el, 3)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto s
S:
	if g == 0 {
		goto W
	}
	if c&3 == 0 {
		r = c
		goto f
	}
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if d4 != 0 {
		goto X
	}
	cG = c - c
Y:
	O = c
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c+cG) <= uint32(O) {
		goto aa
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	ea = int32(*(*uint8)(unsafe.Add(b, uint32(d9)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(ea)
	O = O + 1
	goto Z
R:
	cv = 1
	if o == 0 {
		ax = n
		ay = e
		az = j
		aA = f
		aB = g
		aC = cv
		goto k
	}
	aq = 0
	ax = aq
	ay = e
	az = aq
	aA = aq
	aB = aq
	aC = cv
	goto k
Q:
	if n == 0 {
		goto ab
	}
	if c == 0 {
		goto ac
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
ac:
	dS = *(*int32)(unsafe.Add(b, uint32(d)+24))
	dT = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	bf = Fn5426(m, dS, dT)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	L = bf
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = 0
	cj = 1
	if L == bg {
		aD = cj
		aE = bf
		aF = bg
		goto j
	}
	an = int32(*(*int8)(unsafe.Add(b, uint32(L))))
	if an == 0 {
		aD = cj
		aE = bf
		aF = bg
		goto j
	}
	ck = 8570516
	cl = 13
	dV = int32(*(*uint8)(unsafe.Add(b, _consts[25])))
	if dV == an&255 {
		cp = ck
		bj = cl
		goto ae
	}
	ao = ck
	bh = cl
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dW = *(*int32)(unsafe.Add(b, uint32(ao)))
	cm = dW ^ an&255*16843009
	cn = -2139062144
	if (16843008-cm|cm)&cn != cn {
		cq = ao
		cr = bh
		goto ag
	}
	co = ao + 4
	bi = bh + -4
	if 3 < uint32(bi) {
		ao = co
		bh = bi
		goto af
	}
	cp = co
	bj = bi
ae:
	if bj == 0 {
		goto z
	}
	cq = cp
	cr = bj
ag:
	ap = cq
	cs = cr
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dX = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if dX != an&255 {
		goto ai
	}
	cu = ap
aj:
	if cu == 0 {
		goto ak
	}
	dY = 95
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(dY)
ak:
	L = L + 1
	goto ad
P:
	if D != 1 {
		goto al
	}
	bN = *(*int32)(unsafe.Add(b, uint32(d)+24))
	aQ = 0
	bO = int32(*(*uint8)(unsafe.Add(b, _consts[26])))
	if bO == aQ {
		ab = bN
		ac = aQ
		goto m
	}
	aR = 8516212
	F = bN
	aS = bO
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = aS & 255
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aU != 0 {
		goto an
	}
	ab = F
	ac = aT
m:
	m.StepsLeft = a - 1
	dl = Fn7086(m, ac)
	b = m.M
	a = m.StepsLeft
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	m.StepsLeft = a - 1
	dn = Fn7086(m, dm)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = base.B2i32(dl-dn == 0)
	Q = n
	R = c
	S = o
	T = e
	U = j
	V = f
	W = g
	X = h
	goto e
al:
	if D != 3 {
		goto A
	}
	if h == 0 {
		goto A
	}
	bS = *(*int32)(unsafe.Add(b, uint32(d)+24))
	aV = 0
	bT = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	if bT == aV {
		ad = bS
		ae = aV
		goto n
	}
	aW = 8512369
	G = bS
	aX = bT
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = aX & 255
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aZ != 0 {
		goto ap
	}
	ad = G
	ae = aY
n:
	m.StepsLeft = a - 1
	dq = Fn7086(m, ae)
	b = m.M
	a = m.StepsLeft
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	m.StepsLeft = a - 1
	ds = Fn7086(m, dr)
	b = m.M
	a = m.StepsLeft
	t = n
	u = c
	v = o
	w = base.B2i32(dq-ds == 0)
	x = e
	y = j
	z = f
	A = g
	B = 1
	goto d
aq:
	ab = bQ
	ac = aQ
	goto m
an:
	if aS&255 == aU {
		goto ar
	}
	m.StepsLeft = a - 1
	dj = Fn7086(m, aT)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dk = Fn7086(m, aU)
	b = m.M
	a = m.StepsLeft
	if dj != dk {
		ab = F
		ac = aT
		goto m
	}
ar:
	bP = 1
	bQ = F + bP
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	if bR != 0 {
		aR = aR + bP
		F = bQ
		aS = bR
		goto am
	}
	goto aq
A:
	if D != 4 {
		goto B
	}
	if o == 0 {
		goto B
	}
	if n == 0 {
		goto as
	}
	if c == 0 {
		goto at
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
at:
	du = *(*int32)(unsafe.Add(b, uint32(d)+24))
	dv = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	a0 = Fn5426(m, du, dv)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	H = a0
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = 0
	bX = 1
	if H == a1 {
		aD = bX
		aE = a0
		aF = a1
		goto j
	}
	af = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	if af == 0 {
		aD = bX
		aE = a0
		aF = a1
		goto j
	}
	bY = 8570516
	bZ = 13
	dx = int32(*(*uint8)(unsafe.Add(b, _consts[25])))
	if dx == af&255 {
		b3 = bY
		a4 = bZ
		goto av
	}
	ag = bY
	a2 = bZ
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dy = *(*int32)(unsafe.Add(b, uint32(ag)))
	b0 = dy ^ af&255*16843009
	b1 = -2139062144
	if (16843008-b0|b0)&b1 != b1 {
		b4 = ag
		b5 = a2
		goto ax
	}
	b2 = ag + 4
	a3 = a2 + -4
	if 3 < uint32(a3) {
		ag = b2
		a2 = a3
		goto aw
	}
	b3 = b2
	a4 = a3
av:
	if a4 == 0 {
		goto C
	}
	b4 = b3
	b5 = a4
ax:
	ah = b4
	b6 = b5
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if dz != af&255 {
		goto az
	}
	b8 = ah
aA:
	if b8 == 0 {
		goto aB
	}
	dA = 95
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(dA)
aB:
	H = H + 1
	goto au
aC:
	ad = bV
	ae = aV
	goto n
ap:
	if aX&255 == aZ {
		goto aD
	}
	m.StepsLeft = a - 1
	do = Fn7086(m, aY)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dp = Fn7086(m, aZ)
	b = m.M
	a = m.StepsLeft
	if do != dp {
		ad = G
		ae = aY
		goto n
	}
aD:
	bU = 1
	bV = G + bU
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	if bW != 0 {
		aW = aW + bU
		G = bV
		aX = bW
		goto ao
	}
	goto aC
B:
	dG = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if dG == 0 {
		Q = n
		R = c
		S = o
		T = e
		U = j
		V = f
		W = g
		X = h
		goto e
	}
	I = 0
	ai = *(*int32)(unsafe.Add(b, uint32(d)+24))
	b9 = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if b9 == I {
		aj = ai
		ak = I
		goto o
	}
	a6 = 8487577
	J = ai
	a7 = b9
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a8 = a7 & 255
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if a9 != 0 {
		goto aF
	}
	aj = J
	ak = a8
o:
	m.StepsLeft = a - 1
	dJ = Fn7086(m, ak)
	b = m.M
	a = m.StepsLeft
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	m.StepsLeft = a - 1
	dL = Fn7086(m, dK)
	b = m.M
	a = m.StepsLeft
	if dJ-dL != 0 {
		goto aG
	}
	cd = 1
	t = cd
	u = c
	v = cd
	w = I
	x = e
	y = 0
	z = f
	A = g
	B = h
	goto d
as:
	a5 = 0
	if j == a5 {
		cW = a5
		goto x
	}
	if e == 0 {
		goto aH
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
aH:
	dC = *(*int32)(unsafe.Add(b, uint32(d)+24))
	dD = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	dE = Fn5426(m, dC, dD)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	cT = a5
	cU = dE
	cV = 1
	goto y
C:
	b8 = 0
	goto aA
az:
	b7 = b6 + -1
	if b7 != 0 {
		ah = ah + 1
		b6 = b7
		goto ay
	}
	goto C
aG:
	ba = 0
	ce = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if ce == ba {
		al = ai
		am = ba
		goto p
	}
	bb = 8403302
	K = ai
	bc = ce
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = bc & 255
	be = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if be != 0 {
		goto aJ
	}
	al = K
	am = bd
p:
	m.StepsLeft = a - 1
	dO = Fn7086(m, am)
	b = m.M
	a = m.StepsLeft
	dP = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	m.StepsLeft = a - 1
	dQ = Fn7086(m, dP)
	b = m.M
	a = m.StepsLeft
	if dO-dQ != 0 {
		t = n
		u = c
		v = o
		w = I
		x = e
		y = j
		z = f
		A = g
		B = h
		goto d
	}
	ci = 1
	Q = 0
	R = c
	S = ci
	T = e
	U = ci
	V = f
	W = g
	X = h
	goto e
aK:
	aj = cb
	ak = I
	goto o
aF:
	if a7&255 == a9 {
		goto aL
	}
	m.StepsLeft = a - 1
	dH = Fn7086(m, a8)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dI = Fn7086(m, a9)
	b = m.M
	a = m.StepsLeft
	if dH != dI {
		aj = J
		ak = a8
		goto o
	}
aL:
	ca = 1
	cb = J + ca
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	if cc != 0 {
		a6 = a6 + ca
		J = cb
		a7 = cc
		goto aE
	}
	goto aK
aM:
	al = cg
	am = ba
	goto p
aJ:
	if bc&255 == be {
		goto aN
	}
	m.StepsLeft = a - 1
	dM = Fn7086(m, bd)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dN = Fn7086(m, be)
	b = m.M
	a = m.StepsLeft
	if dM != dN {
		al = K
		am = bd
		goto p
	}
aN:
	cf = 1
	cg = K + cf
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(bb))))
	if ch != 0 {
		bb = bb + cf
		K = cg
		bc = ch
		goto aI
	}
	goto aM
ab:
	bk = 0
	if j == bk {
		cW = bk
		goto x
	}
	if e == 0 {
		goto aO
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
aO:
	d0 = *(*int32)(unsafe.Add(b, uint32(d)+24))
	d1 = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	d2 = Fn5426(m, d0, d1)
	b = m.M
	a = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	cT = bk
	cU = d2
	cV = 1
	goto y
z:
	cu = 0
	goto aj
ai:
	ct = cs + -1
	if ct != 0 {
		ap = ap + 1
		cs = ct
		goto ah
	}
	goto z
q:
	k = 0
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = k
	t = k
	u = k
	v = k
	w = k
	x = k
	y = k
	z = k
	A = k
	B = k
	goto d
D:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto q
W:
	if f == 0 {
		goto q
	}
	goto D
g:
	cG = N - c
	goto Y
f:
	cx = r + -5
	cy = r + -4
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cz = 4
	cA = cx + cz
	bm = cy + cz
	cB = *(*int32)(unsafe.Add(b, uint32(bm)))
	cC = -2139062144
	if (16843008-cB|cB)&cC == cC {
		cx = cA
		cy = bm
		goto aP
	}
	cD = cA
	bn = bm
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cE = 1
	cF = cD + cE
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	if d8 != 0 {
		cD = cF
		bn = bn + cE
		goto aQ
	}
	N = cF
	goto g
X:
	ar = c + 1
	if ar&3 == 0 {
		r = ar
		goto f
	}
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if d5 == 0 {
		N = ar
		goto g
	}
	as = c + 2
	if as&3 == 0 {
		r = as
		goto f
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if d6 == 0 {
		N = as
		goto g
	}
	cw = 3
	at = c + cw
	if at&cw == 0 {
		r = at
		goto f
	}
	d7 = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if d7 == 0 {
		N = at
		goto g
	}
	bl = c + 4
	if bl&3 != 0 {
		N = bl
		goto g
	}
	r = bl
	goto f
aa:
	if c&3 == 0 {
		s = c
		goto h
	}
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if eb != 0 {
		goto aR
	}
	cR = c - c
aS:
	if f != 0 {
		goto aT
	}
	cS = 8581403
aU:
	m.StepsLeft = a - 1
	Fn3481(m, l1, c, cR, cS)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if e != 0 {
		goto D
	}
	goto q
i:
	cR = P - c
	goto aS
h:
	cI = s + -5
	cJ = s + -4
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = 4
	cL = cI + cK
	bp = cJ + cK
	cM = *(*int32)(unsafe.Add(b, uint32(bp)))
	cN = -2139062144
	if (16843008-cM|cM)&cN == cN {
		cI = cL
		cJ = bp
		goto aV
	}
	cO = cL
	bq = bp
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cP = 1
	cQ = cO + cP
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if ef != 0 {
		cO = cQ
		bq = bq + cP
		goto aW
	}
	P = cQ
	goto i
aR:
	au = c + 1
	if au&3 == 0 {
		s = au
		goto h
	}
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if ec == 0 {
		P = au
		goto i
	}
	av = c + 2
	if av&3 == 0 {
		s = av
		goto h
	}
	ed = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if ed == 0 {
		P = av
		goto i
	}
	cH = 3
	aw = c + cH
	if aw&cH == 0 {
		s = aw
		goto h
	}
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if ee == 0 {
		P = aw
		goto i
	}
	bo = c + 4
	if bo&3 != 0 {
		P = bo
		goto i
	}
	s = bo
	goto h
aT:
	cS = e
	goto aU
}
func Fn2928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, j, a3, a4, F, ab, o, a5, g, ac, a6, a7, a8, a9, ba, bb int32
	var q, bc, bd, be, bf, ad, k, bg, ae, af, ag, bh, ah, bi, ai, aj int32
	var h, G, ak, H, l, I, al, J, r, bj, bk, am, bl, an, c, n int32
	var s, K, bm, t, ao, bn, bo, bp, ap, aq, ar, as, u, v, L, N int32
	var at, bq, br, bs, bt, bu, au, bv, bw, O, w, bx, by, bz, bA, av int32
	var aw, ax, ay, P, az, x, aA, aB, bB, bC, d, aC, aD, Q, aE, y int32
	var aF, aG, bD, bE, bF, bG, e, aH, aI, R, aJ, z, aK, aL, bH, bI int32
	var f, aM, aN, S, aO, A, aP, aQ, bJ, bK, bL, bM, B, T, C, U int32
	var bN, bO, bP, bQ, V, W, aR, aS, aT, bR, X, aU, bS, bT, bU, bV int32
	var bW, Y, bX, aV, aW, aX, aY, bY, bZ, aZ, b0, b1, Z, b2, p, a0 int32
	var aa, D, E, b3, b4, b5, b6, i int32
	var a1 int64
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a4 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(j))) = a1
	if uint32(l1) < uint32(F) {
		goto r
	}
	ab = F
s:
	m.StepsLeft = b - 1
	o = Fn5415(m, F)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = j + 8
	ac = j
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a6&8 != 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ab <= a7-a8 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	m.StepsLeft = b - 1
	q = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, a9)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if -1 < q {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if bd != be {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
v:
	Z = -1
w:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	if (b2^a3)&8 == 0 {
		i = Z
		goto b
	}
	p = Z
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if a0 == 0 {
		i = p
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if aa == 0 {
		i = p
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	if D == 0 {
		i = p
		goto b
	}
	E = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, aa, 8, E, E, E, b3, b4, E)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	i = p
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return i
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b1 + aZ
	Z = 0
	goto w
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	C = B - T
	if l1 <= C {
		i = 0
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if U == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bO) <= uint32(bN-B) {
		goto e
	}
	if B <= T {
		V = C
		goto z
	}
	if C == 0 {
		goto A
	}
	base.MemoryCopy(m, U, U+T, C)
A:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = bP - bQ
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = V
	W = V
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aS = aR - W
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(aS) < uint32(aT) {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aW = aS
	aX = bR
	aY = W
D:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	m.StepsLeft = b - 1
	aZ = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, l0, aX+aY, aW)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if 0 <= aZ {
		goto y
	}
	goto v
r:
	ab = l1
	goto s
a:
	m.StepsLeft = b
	return 0
E:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	p = -1
	goto x
c:
	m.StepsLeft = b - 1
	Fn5416(m, o)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	i = 0
	goto b
f:
	G = g
	H = l0 + 8
	I = ac
	J = 0
	h = G
	ak = H
	l = I
	al = J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	if r == 0 {
		an = al
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.StepsLeft = b - 1
	am = m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, r, h, l, 0, aj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if am != 2 {
		an = am
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	G = l
	H = r + 24
	I = h
	J = 2
	h = G
	ak = H
	l = I
	al = J
	goto F
d:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bi&8 != 0 {
		goto G
	}
	ai = 1
H:
	aj = ai
	goto f
u:
	if q == 0 {
		goto d
	}
	ad = 0
	m.StepsLeft = b - 1
	k = Fn714(m, l0, o, q, ad, ad)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae == k {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af != 0 {
		goto J
	}
	ag = g
K:
	*(*int32)(unsafe.Add(a, uint32(ag))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
I:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	ah = 2
	aj = int32(uint32(bh)>>(uint(ah)%32)) & ah
	goto f
J:
	ag = af
	goto K
G:
	ai = 2
	goto H
g:
	switch an {
	case 0:
		goto L
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
j:
	if 0 < q {
		g = h
		ac = l
		goto t
	}
	goto c
L:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	bG = bF | 520
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(bG)
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aH == 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	z = aI
l:
	if z != 0 {
		aL = z
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK == 0 {
		goto P
	}
	aL = aK
O:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bH
P:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn717(m, e)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto M
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aC == 0 {
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	y = aD
m:
	if y != 0 {
		aG = y
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF == 0 {
		goto S
	}
	aG = aF
R:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bD
S:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn717(m, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if K == 0 {
		u = n
		v = s
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bm) <= uint32(s-n) {
		u = n
		v = s
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if n <= t {
		ap = n
		aq = s
		ar = t
		goto T
	}
	ao = n - t
	if ao == 0 {
		goto U
	}
	base.MemoryCopy(m, K, K+t, ao)
U:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ap = bo
	aq = bn
	ar = bp
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	as = ap - ar
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = as
	u = as
	v = aq
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(L) <= uint32(v-u) {
		O = u
		w = L
		goto V
	}
	N = L + v
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = N
	at = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bq&1 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	br = Fn5423(m, at, N)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	au = br
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = au
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = bv
	w = bw
V:
	if w != 0 {
		goto Y
	}
	av = O
	aw = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = av + aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ax == 0 {
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	x = ay
o:
	if x != 0 {
		aB = x
		goto ab
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aA == 0 {
		goto ac
	}
	aB = aA
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bB
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn717(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto i
W:
	m.StepsLeft = b - 1
	bt = Fn5417(m, at, N)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	au = bt
	goto X
Y:
	if w == 0 {
		goto ad
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, bx+O, by, w)
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = bz
	aw = bA
	goto Z
aa:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az == 0 {
		x = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	x = P
	goto o
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aE == 0 {
		y = Q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	y = Q
	goto m
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aM == 0 {
		goto ae
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	A = aN
p:
	if A != 0 {
		aQ = A
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aP == 0 {
		goto ag
	}
	aQ = aP
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bJ
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.StepsLeft = b - 1
	Fn717(m, f)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto k
N:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aJ == 0 {
		z = R
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = R
	z = R
	goto l
ae:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aO == 0 {
		A = S
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = S
	A = S
	goto p
e:
	W = B
	goto B
C:
	X = aT + aR
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = X
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bS&1 == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	bT = Fn5423(m, aU, X)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Y = bT
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = Y
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aW = bX - aV
	aX = Y
	aY = aV
	goto D
ah:
	m.StepsLeft = b - 1
	bV = Fn5417(m, aU, X)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Y = bV
	goto ai
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, u, as, g, H, at, au, av, aw, I, d, J, z, A, e, ax int32
	var ay, B, az, aA, aB, aC, K, aD, aE, aF, aG, n, aH, L, aI, aJ int32
	var aK, aL, h, N, O, P, Q, aM, aN, C, R, aO, S, aP, aQ, T int32
	var v, U, V, r, W, aR, aS, aT, aU, X, k, Y, w, s, x, c int32
	var D, aV, t, i, aW, aX, Z, aY, aZ, E, aa, o, a0, a1, ab, a2 int32
	var a3, a4, a5, p, a6, ac, a7, a8, a9, ba, l, ad, ae, af, bb, ag int32
	var ah, bc, bd, F, be, bf, q, bg, ai, bh, bi, bj, bk, j, aj, ak int32
	var al, am, an, bl, bm, y, bn, G, ao, bo, f int32
	var ap, bp, aq int64
	ar = m.G0
	u = ar - 144
	m.G0 = u
	if l1 != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	f = as
b:
	m.G0 = u + 144
	m.StepsLeft = b
	return f
k:
	if l1 != -1 {
		goto l
	}
	g = 0
m:
	if 32766 < uint32(g+-1) {
		goto n
	}
	H = g&32760 + 24
	if l2 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	at = Fn5420(m, H)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = 150
	d = at
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	J = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	z = d + 16
	A = z
	e = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(e) {
		goto c
	}
	m.StepsLeft = b - 1
	ax = Fn2932(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn2930(m, l0, A, g-e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if B < 1 {
		goto d
	}
	A = A + B
	e = B + e
	goto q
n:
	S = 8192
	m.StepsLeft = b - 1
	aP = Fn2937(m, l0, u)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		r = S
		goto e
	}
	ap = *(*int64)(unsafe.Add(a, uint32(u)+48))
	if ap < 1 {
		r = S
		goto e
	}
	bp = int64(*(*int32)(unsafe.Add(a, uint32(l0)+96)))
	aq = ap - bp
	T = 8192
	if 0 < aq {
		goto r
	}
	v = T
s:
	if uint32(g) < uint32(v) {
		goto t
	}
	U = v
u:
	if l1 != -1 {
		goto v
	}
	V = v
w:
	r = V
e:
	W = r&-8 + 24
	if l2 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aR = Fn5420(m, W)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = 150
	k = aR
y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	w = k + 16
	s = Y
	x = r
	c = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	D = Fn2930(m, l0, w, x-s)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if D < 1 {
		i = s
		goto z
	}
	t = D + s
	if uint32(t+2048) < uint32(x) {
		goto A
	}
	if g != t {
		goto B
	}
	i = g
z:
	if i == 0 {
		goto C
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX != 1 {
		goto g
	}
	Z = i&-8 + 24
	if l2 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aY = Fn5423(m, c, Z)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	q = aY
E:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bg & -513
	y = q
h:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(y+i)+16)) = uint8(bn)
	f = y
	goto b
l:
	g = l1
	goto m
o:
	m.StepsLeft = b - 1
	av = Fn5415(m, H)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		I = 22
		d = av
		goto p
	}
a:
	m.StepsLeft = b
	return 0
F:
	C = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R&64 != 0 {
		f = C
		goto b
	}
	if R&128 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	f = C
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(z+e))) = uint8(aA)
	if uint32(e) < uint32(int32(uint32(g)>>1)) {
		goto H
	}
	f = d
	goto b
I:
	if e == 0 {
		goto F
	}
	goto c
d:
	goto I
H:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC != 1 {
		goto i
	}
	K = e&-8 + 24
	if l2 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aD = Fn5423(m, d, K)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = aD
K:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aH & -513
	f = n
	goto b
i:
	L = e&-8 + 24
	if l2 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	aI = Fn5420(m, L)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = aI
	N = 150
M:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	O = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	P = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	Q = e + P
	if Q == O {
		goto N
	}
	base.MemoryCopy(m, h+16, z, Q)
N:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aM&64 != 0 {
		f = h
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + -1
	f = h
	goto b
J:
	m.StepsLeft = b - 1
	aF = Fn5417(m, d, K)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = aF
	goto K
L:
	m.StepsLeft = b - 1
	aK = Fn5415(m, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	h = aK
	N = 22
	goto M
G:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = C
	goto b
r:
	v = base.I32_wrap_i64(aq) + T
	goto s
t:
	U = l1
	goto u
v:
	V = U
	goto w
x:
	m.StepsLeft = b - 1
	aT = Fn5415(m, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	X = 22
	k = aT
	goto y
C:
	G = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao&64 != 0 {
		f = G
		goto b
	}
	if ao&128 == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	f = G
	goto b
g:
	ai = i&-8 + 24
	if l2 == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bh = Fn5420(m, ai)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	j = bh
	aj = 150
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj
	al = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	am = i + al
	if am == ak {
		goto R
	}
	an = 16
	base.MemoryCopy(m, j+an, c+an, am)
R:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bl&64 != 0 {
		y = j
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + -1
	y = j
	goto h
D:
	m.StepsLeft = b - 1
	be = Fn5417(m, c, Z)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	q = be
	goto E
A:
	w = w + D
	s = t
	goto f
B:
	E = x + 8192
	if uint32(g) < uint32(E) {
		goto S
	}
	aa = E
T:
	if l1 != -1 {
		goto U
	}
	o = E
V:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a0&64 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 != 1 {
		goto j
	}
	ab = o&-8 + 24
	if l2 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	a2 = Fn5423(m, c, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = a2
X:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a6 & -513
	F = p
Y:
	w = F + t + 16
	s = t
	x = o
	c = F
	goto f
S:
	aa = l1
	goto T
U:
	o = aa
	goto V
j:
	ac = o&-8 + 24
	if l2 == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	a7 = Fn5420(m, ac)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	l = a7
	ad = 150
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = o
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = bb + af
	if ag == ae {
		goto ab
	}
	ah = 16
	base.MemoryCopy(m, l+ah, c+ah, ag)
ab:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bc&64 != 0 {
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + -1
ac:
	F = l
	goto Y
W:
	m.StepsLeft = b - 1
	a4 = Fn5417(m, c, ab)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	p = a4
	goto X
Z:
	m.StepsLeft = b - 1
	a9 = Fn5415(m, ac)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	l = a9
	ad = 22
	goto aa
P:
	m.StepsLeft = b - 1
	bj = Fn5415(m, ai)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	j = bj
	aj = 22
	goto Q
O:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	f = G
	goto b
}
func Fn3148(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, d, F, c, e, G, aS, aT, aU, aV, af, ag, aW, aX, H, I int32
	var aY, ah, J, ai, x, y, aZ, aj, a0, a1, ak, K, al, L, N, a2 int32
	var a3, am, a4, k, l, an, ao, O, P, Q, a5, R, g, a6, ap, z int32
	var aq, S, a7, a8, q, T, a9, ba, U, ar, as, A, at, B, V, au int32
	var i, W, av, bb, aw, bc, bd, ax, be, C, X, j, f, h, Y, D int32
	var Z, bf, bg, bh, bi, aa, bj, bk, bl, r, s, bm, bn, bo, bp, ay int32
	var bq, ab, br, bs, bt, bu, bv, ac, bw, t, az, aA, bx, by, bz, bA int32
	var ad, bB, aB, aC, bC, aD, bD, aE, bE, bF, bG, aF, bH, aG, u, n int32
	var aH, bI, bJ, aI, aJ, bK, aK, bL, bM, o, bN, v, ae, bO, bP, bQ int32
	var bR, p, aL, bS, aM, aN, bT, aO, bU, bV, bW, bX, aP, bY, w, bZ int32
	var E, b0, aQ, b1, b2 int32
	var b3 int64
	_ = aW
	aR = m.G0
	d = aR - 48
	m.G0 = d
	F = l1 + 16
	c = l0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if l2 == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != aS {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = aT
	f = aU
r:
	if j < 16 {
		goto A
	}
	h = c + j
	Y = 0
	if f == Y {
		t = Y
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D&7296 == 0 {
		t = Y
		goto d
	}
	Z = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bf != 0 {
		r = Z
		s = D
		goto i
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bg&1 != 0 {
		r = Z
		s = D
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+204))
	if bi == 0 {
		r = Z
		s = D
		goto i
	}
	m.StepsLeft = b - 1
	aa = Fn3126(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bk&4 == 0 {
		t = aa
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = aa
	s = bl
i:
	if s&128 == 0 {
		goto j
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bm == 0 {
		goto j
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bn&2 != 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	Fn3149(m, bo, l1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ | 4
	m.StepsLeft = b - 1
	Fn3148(m, w, l1, l2)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b2 & -5
	goto b
k:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+204))
	if bP == 0 {
		aP = v
		goto s
	}
	if v != 0 {
		p = v
		goto C
	}
	m.StepsLeft = b - 1
	bQ = Fn3126(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	p = bQ
C:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if aL&4 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL | 4
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bS&64 != 0 {
		goto E
	}
	aM = 262
F:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(aN)+204))
	aO = 0
	m.StepsLeft = b - 1
	Fn4818(m, bT, c, aN, aO, 1, d+32, aO)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bV & -5
	goto b
c:
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	if bN != 0 {
		goto b
	}
	v = 0
	ae = o
	goto k
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n == 0 {
		o = u
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aH) < 2 {
		aK = n
		goto G
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bI&64 != 0 {
		aI = n
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aH + -1
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = bJ
H:
	m.StepsLeft = b - 1
	aJ = Fn5221(m, aI)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ
	aK = aJ
G:
	m.StepsLeft = b - 1
	bL = Fn5247(m, aK, l1)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != -1 {
		goto b
	}
	v = 0
	ae = 1
	goto k
l:
	aG = -1
	if l2 == 0 {
		u = aG
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	u = aG
	goto e
t:
	aF = 0
	if G != 0 {
		o = aF
		goto c
	}
	m.StepsLeft = b - 1
	Fn3123(m, k, e, l1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	o = aF
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto b
m:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8428382, d)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
q:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if aV == 0 {
		goto I
	}
	af = e + 84
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag != 0 {
		H = ag
		goto J
	}
	m.StepsLeft = b - 1
	aW = Fn5285(m, l1)
	a = m.M
	b = m.StepsLeft
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = aX
J:
	I = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(I+(aY|H)<<2)))
	if ah == -1 {
		goto v
	}
	J = I + ah
	ai = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ai == l1 {
		L = J
		goto w
	}
	x = J
	y = ai
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aZ != H {
		goto n
	}
	if y == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aj != a0 {
		goto n
	}
	m.StepsLeft = b - 1
	a1 = Fn7207(m, y+16, l1+16, aj)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		L = x
		goto w
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ak == -1 {
		goto v
	}
	K = I + ak
	al = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if al != l1 {
		x = K
		y = al
		goto K
	}
	L = K
w:
	N = L
L:
	if N != 0 {
		goto M
	}
I:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a2 != 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a3 == 0 {
		goto l
	}
	am = 0
	if G != 0 {
		o = am
		goto c
	}
	m.StepsLeft = b - 1
	Fn3120(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	o = am
	goto c
M:
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l&14 == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[30]))
	if an != 0 {
		g = an
		goto N
	}
	ao = 11252760
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(ao)))
	if O != 0 {
		goto P
	}
	R = 0
x:
	g = R
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if a6 == g {
		goto g
	}
	if l&8 == 0 {
		goto Q
	}
	if g == 0 {
		goto f
	}
	if g == e {
		goto f
	}
	ap = e
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if z == 0 {
		goto S
	}
	if z != g {
		ap = z
		goto R
	}
S:
	if z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aq = Fn5198(m, g+84, l1)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(aq)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if a7&4 == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if a8 == g {
		q = S
		goto T
	}
f:
	q = 0
T:
	if q == 0 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if l&16 != 0 {
		i = q
		W = T
		goto o
	}
	if T&16 == 0 {
		i = q
		W = T
		goto o
	}
U:
	if l&1 != 0 {
		goto g
	}
Q:
	if l&4 == 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if a9 != e {
		goto l
	}
	goto t
v:
	N = 0
	goto L
a:
	m.StepsLeft = b
	return
o:
	if W&16 == 0 {
		goto W
	}
	av = -1
	if G != 0 {
		u = av
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bb + aw
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8514452, d+aw)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = av
	goto e
g:
	i = k
	W = l
	goto o
P:
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 0 {
		goto X
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if a5 != 1 {
		R = Q
		goto x
	}
	if Q != 0 {
		R = Q
		goto x
	}
X:
	ao = O + 32
	goto O
V:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+32))
	U = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	if g != 0 {
		goto Y
	}
	au = 0
Z:
	if au == 0 {
		goto t
	}
	goto g
Y:
	ar = 1
	if U == g {
		V = ar
		goto y
	}
	as = U
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if A == 0 {
		goto ab
	}
	if A != g {
		as = A
		goto aa
	}
ab:
	if A != 0 {
		V = ar
		goto y
	}
	at = g
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if B == U {
		goto ad
	}
	if B != 0 {
		at = B
		goto ac
	}
ad:
	V = base.B2i32(B != 0)
y:
	au = V
	goto Z
W:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bd == 0 {
		goto ae
	}
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto m
ae:
	ax = 0
	be = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if be&33554431 == ax {
		C = ax
		goto af
	}
	C = i
af:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if l2 == 0 {
		j = X
		f = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	j = X
	f = C
	goto r
A:
	if -1 < j {
		goto ag
	}
	u = j
	goto e
d:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if az == 0 {
		goto ah
	}
	if az != 10 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if bx == 0 {
		goto p
	}
	if f == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3639(m, aA+24, f)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
p:
	b3 = *(*int64)(unsafe.Add(a, uint32(h)))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bz
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = b3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b - 1
	Fn5095(m, d+32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bB | 32
	goto b
j:
	if s&7168 == 0 {
		t = r
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[30]))
	if ay != 0 {
		ab = ay
		goto ai
	}
	m.StepsLeft = b - 1
	bq = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	ab = bq
ai:
	br = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if br != ab {
		goto aj
	}
	ac = 1
z:
	if ac != 0 {
		t = r
		goto d
	}
	m.StepsLeft = b - 1
	Fn3589(m, f, 8407111)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
aj:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if bs&8 == 0 {
		ac = 0
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	m.StepsLeft = b - 1
	bv = Fn3122(m, bu, ab)
	a = m.M
	b = m.StepsLeft
	ac = bv
	goto z
ah:
	aB = 1
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aC&aB == 0 {
		v = t
		ae = aB
		goto k
	}
	if aC&4 == 0 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bC) < 1073741824 {
		goto u
	}
	m.StepsLeft = b - 1
	aD = Fn118(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aD != 0 {
		c = aD
		goto h
	}
	goto b
ag:
	aE = 0
	if j == aE {
		o = aE
		goto c
	}
	goto m
s:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bY) < 1073741824 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn118(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	if aP == 0 {
		c = w
		goto h
	}
	m.StepsLeft = b - 1
	E = Fn3126(m, w, l1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ&4 != 0 {
		c = w
		goto h
	}
	goto B
D:
	if ae != 0 {
		aP = p
		goto s
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3134(m, bW, l1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
E:
	aM = 6
	goto F
}
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bJ, bK, c, d, e, f, Y, Z, aa, ab, ac, ad, g, h, ae, af int32
	var ag, ah, ai, aj, bL, i, j, ak, al, am, an, ao, ap, bM, bN, bO int32
	var k, l, aq, ar, as, at, au, av, bP, bQ, bR, bS, n, o, aw, ax int32
	var ay, az, aA, aB, bT, bU, bV, bW, bX, p, q, aC, aD, aE, aF, aG int32
	var aH, bY, bZ, b0, b1, b2, r, s, aI, aJ, aK, aL, aM, aN, b3, b4 int32
	var b5, b6, b7, t, u, aO, aP, aQ, aR, aS, aT, b8, b9, ca, cb, cc int32
	var v, w, aU, aV, aW, aX, aY, aZ, cd, ce, cf, cg, ch, x, y, a0 int32
	var a1, a2, a3, a4, a5, ci, cj, ck, cl, z, A, a6, a7, a8, a9, ba int32
	var bb, cm, cn, co, cp, B, C, bc, bd, be, bf, bg, bh, cq, cr, cs int32
	var ct, D, E, bi, bj, bk, bl, bm, bn, cu, cv, cw, cx, cy, F, G int32
	var bo, bp, bq, br, bs, bt, cz, cA, cB, cC, cD, H, I, cE, J, K int32
	var L, bu, bv, bw, bx, by, N, cF, cG, O, cH, P, Q, R, bz, bA int32
	var bB, bC, bD, S, cI, cJ, cK, cL, T, cM, U, V, W, bE, bF, bG int32
	var bH, bI, X, cN, cO, cP, cQ, cR, cS int32
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if bJ != 95 {
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if bK != 95 {
		goto c
	}
	c = l2 + 16
	d = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch d + -5 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	}
b:
	H = *(*int32)(unsafe.Add(b, _consts[31]))
	I = *(*int32)(unsafe.Add(b, uint32(H)+96))
	if l2 == I {
		goto q
	}
	cE = *(*int32)(unsafe.Add(b, uint32(I)+12))
	if d != cE {
		goto d
	}
	J = 0
	if d == J {
		N = J
		goto e
	}
	K = c
	L = I + 16
	bu = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bv != bw {
		goto s
	}
	bx = 1
	by = bu + -1
	if by != 0 {
		K = K + bx
		L = L + bx
		bu = by
		goto r
	}
	N = J
e:
	if N != 0 {
		goto d
	}
q:
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3519(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
t:
	F = c
	G = 8480979
	bo = 11
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bp != bq {
		goto v
	}
	br = 1
	bs = bo + -1
	if bs != 0 {
		F = F + br
		G = G + br
		bo = bs
		goto u
	}
	bt = 0
w:
	if bt != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3513(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3518(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 0, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 256)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.StepsLeft = a
	return
p:
	D = c
	E = 8476573
	bi = 13
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bj != bk {
		goto y
	}
	bl = 1
	bm = bi + -1
	if bm != 0 {
		D = D + bl
		E = E + bl
		bi = bm
		goto x
	}
	bn = 0
z:
	if bn != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3513(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 0, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	m.StepsLeft = a
	return
A:
	z = c
	A = 8449049
	a6 = 11
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if a7 != a8 {
		goto C
	}
	a9 = 1
	ba = a6 + -1
	if ba != 0 {
		z = z + a9
		A = A + a9
		a6 = ba
		goto B
	}
	bb = 0
D:
	if bb != 0 {
		goto E
	}
	m.StepsLeft = a - 1
	Fn3513(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 130)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = a
	return
F:
	x = c
	y = 8471418
	a0 = 10
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if a1 != a2 {
		goto H
	}
	a3 = 1
	a4 = a0 + -1
	if a4 != 0 {
		x = x + a3
		y = y + a3
		a0 = a4
		goto G
	}
	a5 = 0
I:
	if a5 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3513(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = a
	return
o:
	v = c
	w = 8514326
	aU = 12
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aV != aW {
		goto K
	}
	aX = 1
	aY = aU + -1
	if aY != 0 {
		v = v + aX
		w = w + aX
		aU = aY
		goto J
	}
	aZ = 0
L:
	if aZ != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3513(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3518(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 1, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	t = c
	u = 8464400
	aO = 6
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aP != aQ {
		goto N
	}
	aR = 1
	aS = aO + -1
	if aS != 0 {
		t = t + aR
		u = u + aR
		aO = aS
		goto M
	}
	aT = 0
O:
	if aT != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3513(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 1, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = a
	return
P:
	p = c
	q = 8407109
	aC = 7
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aD != aE {
		goto R
	}
	aF = 1
	aG = aC + -1
	if aG != 0 {
		p = p + aF
		q = q + aF
		aC = aG
		goto Q
	}
	aH = 0
S:
	if aH != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	Fn3513(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	k = c
	l = 8408094
	aq = 5
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ar != as {
		goto V
	}
	at = 1
	au = aq + -1
	if au != 0 {
		k = k + at
		l = l + at
		aq = au
		goto U
	}
	av = 0
W:
	if av != 0 {
		goto X
	}
	m.StepsLeft = a - 1
	Fn3513(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	i = c
	j = 8485098
	ak = 7
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if al != am {
		goto Z
	}
	an = 1
	ao = ak + -1
	if ao != 0 {
		i = i + an
		j = j + an
		ak = ao
		goto Y
	}
	ap = 0
aa:
	if ap != 0 {
		goto P
	}
	m.StepsLeft = a - 1
	Fn3513(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a
	return
m:
	g = c
	h = 8408299
	ae = 10
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if af != ag {
		goto ac
	}
	ah = 1
	ai = ae + -1
	if ai != 0 {
		g = g + ah
		h = h + ah
		ae = ai
		goto ab
	}
	aj = 0
ad:
	if aj != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn3513(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto f
n:
	e = c
	f = 8408287
	Y = 11
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if Z != aa {
		goto af
	}
	ab = 1
	ac = Y + -1
	if ac != 0 {
		e = e + ab
		f = f + ab
		Y = ac
		goto ae
	}
	ad = 0
ag:
	if ad != 0 {
		goto A
	}
	goto f
af:
	ad = Z - aa
	goto ag
ac:
	aj = af - ag
	goto ad
a:
	m.StepsLeft = a
	return
Z:
	ap = al - am
	goto aa
X:
	n = c
	o = 8407474
	aw = 5
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ax != ay {
		goto ai
	}
	az = 1
	aA = aw + -1
	if aA != 0 {
		n = n + az
		o = o + az
		aw = aA
		goto ah
	}
	aB = 0
aj:
	if aB != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3513(m, 2, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a
	return
V:
	av = ar - as
	goto W
ai:
	aB = ax - ay
	goto aj
T:
	r = c
	s = 8406988
	aI = 7
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aJ != aK {
		goto al
	}
	aL = 1
	aM = aI + -1
	if aM != 0 {
		r = r + aL
		s = s + aL
		aI = aM
		goto ak
	}
	aN = 0
am:
	if aN != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3513(m, 1, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3517(m, 0, l0, l1, l3, 64)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 12)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a
	return
R:
	aH = aD - aE
	goto S
al:
	aN = aJ - aK
	goto am
N:
	aT = aP - aQ
	goto O
K:
	aZ = aV - aW
	goto L
H:
	a5 = a1 - a2
	goto I
E:
	B = c
	C = 8476601
	bc = 11
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bd != be {
		goto ao
	}
	bf = 1
	bg = bc + -1
	if bg != 0 {
		B = B + bf
		C = C + bf
		bc = bg
		goto an
	}
	bh = 0
ap:
	if bh != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn3513(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = a
	return
C:
	bb = a7 - a8
	goto D
ao:
	bh = bd - be
	goto ap
y:
	bn = bj - bk
	goto z
v:
	bt = bp - bq
	goto w
d:
	O = *(*int32)(unsafe.Add(b, uint32(H)+264))
	if l2 == O {
		goto aq
	}
	cH = *(*int32)(unsafe.Add(b, uint32(O)+12))
	if d != cH {
		goto g
	}
	P = 0
	if d == P {
		S = P
		goto h
	}
	Q = c
	R = O + 16
	bz = d
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bA != bB {
		goto as
	}
	bC = 1
	bD = bz + -1
	if bD != 0 {
		Q = Q + bC
		R = R + bC
		bz = bD
		goto ar
	}
	S = P
h:
	if S != 0 {
		goto g
	}
aq:
	m.StepsLeft = a - 1
	Fn3513(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 128)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a
	return
s:
	N = bv - bw
	goto e
g:
	T = *(*int32)(unsafe.Add(b, uint32(H)+268))
	if l2 == T {
		goto at
	}
	cM = *(*int32)(unsafe.Add(b, uint32(T)+12))
	if d != cM {
		goto c
	}
	U = 0
	if d == U {
		X = U
		goto i
	}
	V = c
	W = T + 16
	bE = d
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bF != bG {
		goto av
	}
	bH = 1
	bI = bE + -1
	if bI != 0 {
		V = V + bH
		W = W + bH
		bE = bI
		goto au
	}
	X = U
i:
	if X != 0 {
		goto c
	}
at:
	m.StepsLeft = a - 1
	Fn3513(m, 0, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3514(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3516(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3515(m, l0, l1, l3, 16384)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
as:
	S = bA - bB
	goto h
av:
	X = bF - bG
	goto i
}
func Fn3656(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, d, ag, H, k, w, x, j, e, l, ah, ai, n, aj, f int32
	var y, o, I, ak, al, J, am, K, z, L, an, ao, N, ap, g, aq int32
	var ar, as, at, A, au, O, av, aw, ax, ay, az, aA, aB, p, aC, aD int32
	var aE, P, aF, aG, Q, aH, R, aI, aJ, S, B, T, aK, C, aL, aM int32
	var U, D, q, h, E, r, aN, aO, aP, aQ, V, aR, aS, aT, s, aU int32
	var aV, aW, W, aX, aY, X, aZ, a0, a1, a2, Y, a3, a4, a5, t, a6 int32
	var a7, a8, Z, a9, ba, bb, bc, bd, be, bf, bg, u, bh, bi, bj, aa int32
	var bk, F, bl, bm, ab, bn, bo, i, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, v, bz, bA, bB, ac, bC, ad, ae, G int32
	_, _, _, _, _ = aw, aP, a1, bb, bt
	af = m.G0
	c = af - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ag != 2 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = 0
	w = k
	x = k
	j = k
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == j {
		ae = k
		goto l
	}
	e = l0 + x
	l = e + 56
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+64))
	n = ai + w
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n+24))))
	if aj != 64 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(n+8)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y&255 != 11 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+36))
	I = o & 1
	if I == 0 {
		J = o
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, _consts[32]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	J = al
r:
	if J != 0 {
		z = o
		L = I
		goto s
	}
	m.StepsLeft = b - 1
	Fn3646(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+36))
	z = K
	L = K & 1
s:
	if L == 0 {
		N = z
		goto t
	}
	an = *(*int32)(unsafe.Add(a, _consts[32]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+z)))
	N = ao
t:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = N + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e+48))) = at
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	*(*int32)(unsafe.Add(a, uint32(e+52))) = ar
b:
	w = w + 28
	x = x + 16
	j = j + 1
	goto o
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return G
l:
	G = 0 - ae
	goto d
c:
	ae = base.B2i32(uint32(j) < uint32(H))
	goto l
m:
	G = 0 - ad
	goto d
e:
	ad = base.B2i32(uint32(h) < uint32(U))
	goto m
p:
	bt = 320
	bu = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	*(*int32)(unsafe.Add(a, _consts[15])) = l0
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn3435(m, bx, j+1, 8504539, bw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[15])) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bv
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	if bz == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bB == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+24)))
	if bC == 149 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = ac
	*(*int32)(unsafe.Add(a, uint32(v))) = 11253092
f:
	goto c
n:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aM&4 != 0 {
		G = 0
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = 0
	q = D
	h = D
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == h {
		ad = D
		goto m
	}
	E = l0 + q
	r = E + 56
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aN != 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aO) <= uint32(h) {
		goto w
	}
	aP = 320
	aQ = *(*int32)(unsafe.Add(a, _consts[15]))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	*(*int32)(unsafe.Add(a, _consts[15])) = l0
	aS = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn3435(m, aS, h+1, 8504539, V)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[15])) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
	aU = *(*int32)(unsafe.Add(a, _consts[5]))
	if aU == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if aW == 1 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if aX == 149 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = W
	*(*int32)(unsafe.Add(a, uint32(s))) = 11253092
h:
	goto e
q:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e+48))) = C
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(e+52))) = aK
	if y&65280 == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aL + 1
	goto b
a:
	m.StepsLeft = b
	return 0
u:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if O&65280 == 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = av + 1
x:
	aw = 320
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ax
	*(*int32)(unsafe.Add(a, _consts[15])) = l0
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aA = Fn4814(m, c, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[15])) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	if aC == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE == 1 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if aF == 149 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = P
	*(*int32)(unsafe.Add(a, uint32(p))) = 11253092
i:
	if aA != -1 {
		goto y
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aG == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto c
y:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e+48))) = S
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e+52))) = T
	if B&65280 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	goto b
g:
	q = q + 16
	h = h + 1
	goto v
w:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	X = aY + q
	m.StepsLeft = b - 1
	aZ = Fn3570(m, c, X)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != -1 {
		goto z
	}
	a1 = 320
	a2 = *(*int32)(unsafe.Add(a, _consts[15]))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a2
	*(*int32)(unsafe.Add(a, _consts[15])) = l0
	a4 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	Fn3435(m, a4, h+1, 8449692, Y)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[15])) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a3
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a6 == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if a8 == 1 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+24)))
	if a9 == 149 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = Z
	*(*int32)(unsafe.Add(a, uint32(t))) = 11253092
j:
	goto e
z:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ba != 11 {
		goto A
	}
	bb = 320
	bc = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bc
	*(*int32)(unsafe.Add(a, _consts[15])) = l0
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	bf = Fn4814(m, c, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[15])) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bd
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	if bh == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj == 1 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+24)))
	if bk == 149 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = aa
	*(*int32)(unsafe.Add(a, uint32(u))) = 11253092
k:
	if bf == -1 {
		goto e
	}
A:
	F = E + 48
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = bm
	ab = E + 52
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X+11))))
	if bo&2 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	i = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 778
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bq
	goto g
}
func Fn3842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, h, am, r, E, F, an, n, p, G, H, I, J, d, K, L int32
	var i, ao, N, O, ap, P, aq, s, ar, as, Q, at, au, t, av, R int32
	var aw, S, ax, ay, az, T, aA, aB, aC, aD, aE, u, aF, U, aG, V int32
	var aH, aI, W, aJ, aK, aL, aM, v, aN, X, aO, Y, aP, aQ, aR, aS int32
	var j, aT, aU, aV, aW, aX, Z, aY, aZ, e, k, a0, aa, a1, a2, a3 int32
	var a4, w, a5, f, a6, a7, q, a8, a9, x, ba, bb, bc, bd, be, ab int32
	var bf, y, bg, c, bh, ac, z, o, bi, bj, ad, bk, bl, ae, bm, g int32
	var bn, A, bo, bp, B, af, bq, l, br, ag, bs, bt, bu, bv, C, bw int32
	var ah, bx, ai, by, bz, bA, bB, bC, D, bD, aj, bE, ak, bF, bG, bH int32
	var bI int64
	al = m.G0
	h = al - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + am
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if E != 12 {
		n = r
		p = E
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	n = F
	p = an
o:
	G = p & 255
	if G != 7 {
		goto p
	}
	e = n
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(a0) {
		goto q
	}
	w = k
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3840(m, w, a5, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a8 == 0 {
		c = f
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a9 != 10 {
		y = f
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if ba == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	bd = Fn3635(m, f, q, 4, int32(uint32(bc)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = bd
c:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bp
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if af&65280 == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if bD == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	bE = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn5094(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
k:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bH + 56
e:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bw == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
l:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bA == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bB)+8)) = 1
	goto b
p:
	if G != 10 {
		d = n
		K = p
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = H + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if J == 7 {
		e = I
		goto d
	}
	d = I
	K = J
t:
	L = K & 255
	switch L + -6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if 2 < uint32(L) {
		goto w
	}
	if p&255 != 10 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if aJ == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aK = Fn3623(m, W)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aN == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
m:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR&6 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aS)+8)) = 0
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, d, aB, l0+aC, l1, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aF == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if ap == N {
		goto x
	}
	P = 0
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ar != 10 {
		Q = s
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = as + 8
z:
	m.StepsLeft = b - 1
	Fn3837(m, i, O+P, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if av == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
n:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	T = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
x:
	P = 16
	goto y
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = b - 1
	j = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aU != 2 {
		e = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, j)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
q:
	m.StepsLeft = b - 1
	aa = Fn5221(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		w = aa
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + -1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a4
	goto h
f:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bh != 10 {
		z = q
		o = 0
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	z = ac + 8
	o = ac
A:
	bI = *(*int64)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(c))) = bI
	if o == 0 {
		g = c
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	g = c
	goto c
i:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bg
	c = y
	goto f
r:
	ab = x + 8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if bf == 0 {
		c = ab
		goto f
	}
	y = ab
	goto i
B:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bl == 0 {
		g = c
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
	g = c
	goto c
s:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, h, am, r, F, G, an, n, p, H, I, J, K, d, L, N int32
	var i, ao, ap, aq, s, ar, as, O, at, au, t, av, P, aw, Q, ax int32
	var ay, az, R, aA, aB, aC, aD, aE, u, aF, S, aG, T, aH, aI, U int32
	var aJ, aK, aL, aM, v, aN, V, aO, W, aP, aQ, aR, aS, j, aT, aU int32
	var aV, aW, aX, X, aY, aZ, e, k, a0, Y, a1, a2, a3, a4, w, a5 int32
	var f, a6, a7, q, a8, a9, x, ba, bb, bc, bd, be, Z, bf, y, bg int32
	var c, bh, aa, z, o, bi, bj, ab, bk, bl, ac, bm, g, bn, A, bo int32
	var bp, B, ad, bq, l, br, ae, bs, bt, bu, bv, C, bw, af, bx, ag int32
	var by, bz, bA, bB, bC, D, bD, ah, bE, ai, bF, bG, bH, E, bI, aj int32
	var bJ, ak, bK, bL, bM int32
	var bN int64
	al = m.G0
	h = al - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + am
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if F != 12 {
		n = r
		p = F
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	n = G
	p = an
p:
	H = p & 255
	if H != 7 {
		goto q
	}
	e = n
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(a0) {
		goto r
	}
	w = k
h:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3845(m, w, l0+a5, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + a7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a8 == 0 {
		c = f
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a9 != 10 {
		y = f
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if ba == 0 {
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	bd = Fn3635(m, f, q, 4, int32(uint32(bc)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = bd
c:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bp
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if ad&65280 == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if bD == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn5094(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
k:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = l0 + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if bI == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	m.StepsLeft = b - 1
	Fn5094(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
l:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bM + 56
e:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bw == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, by)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
m:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bA == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bB)+8)) = 1
	goto b
q:
	if H != 10 {
		d = n
		L = p
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	J = I + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if K == 7 {
		e = J
		goto d
	}
	d = J
	L = K
u:
	N = L & 255
	switch N + -6 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	if 2 < uint32(N) {
		goto x
	}
	if p&255 != 10 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if aJ == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aK = Fn3623(m, U)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aN == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
n:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR&6 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aS)+8)) = 0
	goto b
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, d, l0+aB, l0+aC, l1, l0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aF == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
w:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ar != 10 {
		O = s
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	O = as + 8
y:
	m.StepsLeft = b - 1
	Fn3837(m, i, l0+ap, O, l1, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if av == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
o:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	R = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = b - 1
	j = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aU != 2 {
		e = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	X = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		e = d
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, j)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
r:
	m.StepsLeft = b - 1
	Y = Fn5221(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		w = Y
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = a3 + -1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a4
	goto h
f:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bh != 10 {
		z = q
		o = 0
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	z = aa + 8
	o = aa
z:
	bN = *(*int64)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(c))) = bN
	if o == 0 {
		g = c
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	g = c
	goto c
i:
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bg
	c = y
	goto f
s:
	Z = x + 8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if bf == 0 {
		c = Z
		goto f
	}
	y = Z
	goto i
A:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bl == 0 {
		g = c
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bm + 1
	g = c
	goto c
t:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3856(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, h, an, r, E, F, ao, n, p, G, H, I, J, d, K, L int32
	var i, ap, aq, N, ar, as, O, at, s, au, av, P, aw, ax, t, ay int32
	var Q, az, R, aA, aB, aC, S, aD, aE, aF, aG, aH, u, aI, T, aJ int32
	var U, aK, aL, V, aM, aN, aO, W, aP, aQ, aR, v, aS, X, aT, Y int32
	var aU, aV, aW, aX, j, aY, aZ, a0, a1, a2, Z, a3, a4, aa, a5, a6 int32
	var e, k, a7, ab, a8, a9, ba, bb, w, bc, f, bd, be, q, bf, bg int32
	var x, bh, bi, bj, bk, bl, ac, bm, y, bn, c, bo, ad, z, o, bp int32
	var bq, ae, br, bs, af, bt, g, bu, A, bv, bw, B, ag, bx, l, by int32
	var ah, bz, bA, bB, bC, C, bD, ai, bE, aj, bF, bG, bH, bI, bJ, D int32
	var bK, ak, bL, al, bM, bN, bO int32
	var bP int64
	am = m.G0
	h = am - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + an
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if E != 12 {
		n = r
		p = E
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	n = F
	p = ao
o:
	G = p & 255
	if G != 7 {
		goto p
	}
	e = n
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(a7) {
		goto q
	}
	w = k
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	f = Fn3845(m, w, l0+bc, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bf == 0 {
		c = f
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bg != 10 {
		y = f
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	bh = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bh == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	m.StepsLeft = b - 1
	bk = Fn3635(m, f, q, 4, int32(uint32(bj)>>31), h+12)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	g = bk
d:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bu == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bw
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if ag&65280 == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bx + 1
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if l == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if bK == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn5094(m, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
k:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return bO + 56
c:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = l0 + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if bD == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn5094(m, bF)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
l:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bH == 0 {
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bI)+8)) = 1
	goto b
p:
	if G != 10 {
		d = n
		K = p
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	I = H + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if J == 7 {
		e = I
		goto e
	}
	d = I
	K = J
t:
	L = K & 255
	switch L + -6 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if 2 < uint32(L) {
		goto w
	}
	if p&255 != 10 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aM == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aN = Fn3623(m, V)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+W)+8)))
	if aP != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3627(m, W, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
x:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aS == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
m:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW&6 == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aX)+8)) = 0
	goto b
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, d, l0+aE, l0+aF, l1, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aI == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if ar != 0 {
		O = N
		goto y
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	O = 11252440
y:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if au != 10 {
		P = s
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	P = av + 8
z:
	m.StepsLeft = b - 1
	Fn3837(m, i, O, P, l1, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ay == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = az + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
n:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	S = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, i)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aa)+8)))
	if a5 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, aa, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if aZ != 2 {
		e = d
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a0 + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		e = d
		goto e
	}
	m.StepsLeft = b - 1
	Fn5253(m, j)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
q:
	m.StepsLeft = b - 1
	ab = Fn5221(m, k)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a9&64 != 0 {
		w = ab
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + -1
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bb
	goto h
f:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bo != 10 {
		z = q
		o = 0
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	z = ad + 8
	o = ad
A:
	bP = *(*int64)(unsafe.Add(a, uint32(z)))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(c))) = bP
	if o == 0 {
		g = c
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	g = c
	goto d
i:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bn
	c = y
	goto f
r:
	ac = x + 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if bm == 0 {
		c = ac
		goto f
	}
	y = ac
	goto i
B:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if bs == 0 {
		g = c
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bt + 1
	g = c
	goto d
s:
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bA&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, d, aJ, y, X, Y, aK, r, Z, aL, aa, aM, ab, c, g, ac int32
	var aN, aO, s, aP, t, aQ, aR, l, aS, z, aT, aU, f, A, aV, aW int32
	var aX, aY, n, ad, aZ, a0, ae, af, a1, B, C, a2, ag, ah, D, ai int32
	var u, v, a3, aj, a4, a5, ak, E, al, F, G, am, a6, a7, a8, H int32
	var a9, an, w, ba, bb, I, bc, ao, bd, h, be, bf, bg, bh, J, bi int32
	var bj, K, ap, bk, L, bl, aq, bm, bn, bo, N, ar, O, bp, bq, br int32
	var i, bs, bt, P, bu, bv, bw, bx, by, as, bz, Q, bA, e, bB, at int32
	var R, q, bC, bD, au, bE, bF, av, bG, j, bH, S, bI, bJ, T, aw int32
	var bK, o, bL, bM, bN, bO, ax, bP, bQ, bR, bS, bT, bU, k, bV, ay int32
	var az, aA, bW, U, aB, bX, x, bY, aC, bZ, b0, V, b1, aD, b2, aE int32
	var b3, b4, p, b5, aF, b6, b7, b8, b9, W, ca, aG, cb, aH, cc, cd int32
	var ce int32
	var cf, cg, ch int64
	_, _ = aX, bf
	aI = m.G0
	d = aI - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + aJ
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if X != 12 {
		r = y
		Z = X
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	r = Y
	Z = aK
t:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch Z&255 + -8 {
	case 0:
		ab = r
		goto i
	default:
	case 2:
		goto u
	}
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, r, bn, l1, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
w:
	k = 11252440
j:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bV == 0 {
		goto k
	}
	if k == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ay&65280 == 0 {
		x = k
		goto l
	}
	if ay&255 != 10 {
		U = k
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = az + 8
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+17)))
	if bW == 0 {
		x = aA
		goto l
	}
	U = aA
x:
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	bX = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bX + 1
	x = U
l:
	ch = *(*int64)(unsafe.Add(a, uint32(x)))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = l0 + bY
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(aC))) = ch
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if b1 == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	if aE != 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	Fn5094(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5094(m, p)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = l0 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if ca == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	cb = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	if aH != 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	Fn5094(m, cc)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
m:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 32
	m.StepsLeft = b
	return ce + 56
c:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bN != 10 {
		ax = c
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bO + 8
z:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bM, ax, bP+bQ)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	k = bT
	goto j
n:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bs == 0 {
		e = i
		goto f
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bt != 10 {
		Q = i
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if bu == 0 {
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	m.StepsLeft = b - 1
	bx = Fn3635(m, i, c, 4, int32(uint32(bw)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	j = bx
e:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bH == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + bJ
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if aw&65280 == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bK + 1
	goto b
p:
	O = g + ar
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if bp == 0 {
		o = g
		goto c
	}
	if N == 0 {
		i = O
		goto n
	}
	m.StepsLeft = b - 1
	bq = Fn3876(m, N, O, c, d+12, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	k = bq
	goto j
i:
	c = l0 + aL
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = aN + aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac != aP {
		o = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t < 16 {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	N = aQ
	ar = t
	goto p
u:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if aM != 8 {
		goto v
	}
	ab = aa + 8
	goto i
B:
	if -1 < t {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aS) < 1073741824 {
		f = g
		A = ac
		goto D
	}
	m.StepsLeft = b - 1
	z = Fn118(m, g)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if z == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)+16))
	f = z
	A = aU
D:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+200))
	if aV != 0 {
		goto q
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+17)))
	if aW&128 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aX = Fn3113(m, f)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ad) < 2 {
		B = n
		goto F
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aZ&64 != 0 {
		ae = n
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + -1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ae = a0
G:
	m.StepsLeft = b - 1
	af = Fn5221(m, ae)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = af
	B = af
F:
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C+(a2|ag)<<2)))
	if ah == -1 {
		goto r
	}
	D = C + ah
	ai = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ai == l {
		F = D
		goto s
	}
	u = D
	v = ai
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a3 != ag {
		goto g
	}
	if v == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aj != a4 {
		goto g
	}
	m.StepsLeft = b - 1
	a5 = Fn7207(m, v+16, l+16, aj)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		F = u
		goto s
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ak == -1 {
		goto r
	}
	E = C + ak
	al = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if al != l {
		u = E
		v = al
		goto H
	}
	F = E
s:
	G = F
I:
	if G != 0 {
		i = G
		goto n
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+200))
	if a6 != 0 {
		o = f
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	if a7&128 == 0 {
		o = f
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a8 != 10 {
		h = c
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	an = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if an != 0 {
		goto J
	}
	cf = *(*int64)(unsafe.Add(a, uint32(w)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ba
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf
	m.StepsLeft = b - 1
	Fn5410(m, H)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = d + 16
h:
	be = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	bf = Fn5228(m, be, l, h)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bh == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + bj
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if ap&65280 == 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bk + 1
	goto b
C:
	if t&4 == 0 {
		o = g
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if bl&33554431 != 0 {
		goto K
	}
	aq = 0
L:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aq
	ar = bm
	goto p
a:
	m.StepsLeft = b
	return 0
r:
	G = 0
	goto I
J:
	I = w + 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if bc == 0 {
		h = I
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd + 1
	h = I
	goto h
K:
	aq = L
	goto L
f:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bB != 10 {
		R = c
		q = 0
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	R = at + 8
	q = at
M:
	cg = *(*int64)(unsafe.Add(a, uint32(R)))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(e))) = cg
	if q == 0 {
		j = e
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	au = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn5410(m, q)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	j = e
	goto e
o:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bA
	e = Q
	goto f
A:
	as = P + 8
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if bz == 0 {
		e = as
		goto f
	}
	Q = as
	goto o
N:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bF == 0 {
		j = e
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bG + 1
	j = e
	goto e
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b7&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, p)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3879(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, f, aC, x, aD, aE, p, U, V, aF, aG, c, aH, W, aI, X int32
	var e, Y, aJ, aK, r, aL, s, aM, aN, j, aO, y, aP, aQ, d, z int32
	var aR, aS, aT, aU, k, Z, aV, aW, aa, ab, aX, A, B, aY, ac, ad int32
	var C, ae, t, u, aZ, af, a0, a1, ag, D, ah, E, F, ai, a2, a3 int32
	var a4, aj, ak, a5, a6, G, al, a7, l, a8, a9, ba, bb, H, bc, bd int32
	var I, am, be, J, bf, an, bg, bh, bi, K, ao, L, bj, bk, bl, g int32
	var bm, bn, N, bo, bp, bq, br, bs, ap, bt, O, bu, h, bv, bw, v int32
	var P, bx, aq, by, q, bz, Q, bA, bB, R, ar, bC, n, bD, bE, bF int32
	var bG, as, bH, bI, bJ, bK, bL, bM, i, bN, at, au, av, bO, S, aw int32
	var bP, w, bQ, ax, bR, o, bS, ay, bT, bU, bV, bW, T, bX, az, bY int32
	var aA, bZ, b0, b1 int32
	var b2 int64
	_, _ = aT, a9
	aB = m.G0
	f = aB - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aD != 12 {
		p = x
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	p = aE
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	V = l0 + U
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aF != 0 {
		c = V
		goto u
	}
	m.StepsLeft = b - 1
	Fn3627(m, U, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = 11252440
u:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch aH + -8 {
	case 0:
		X = p
		goto g
	default:
	case 2:
		goto v
	}
w:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, p, bh, l1, l0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
x:
	i = 11252440
h:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bN == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if at&65280 == 0 {
		w = i
		goto i
	}
	if at&255 != 10 {
		S = i
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = au + 8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(au)+17)))
	if bO == 0 {
		w = av
		goto i
	}
	S = av
y:
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
	w = S
i:
	b2 = *(*int64)(unsafe.Add(a, uint32(w)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = l0 + bQ
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(ax))) = b2
b:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5094(m, o)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
d:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = l0 + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if bX == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if aA != 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	m.StepsLeft = b - 1
	Fn5094(m, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return b1 + 56
a:
	m.StepsLeft = b
	return 0
c:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bF != 10 {
		as = c
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bG + 8
A:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	m.StepsLeft = b - 1
	bL = m.T0[bK].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bE, as, bH+bI)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	i = bL
	goto h
k:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bm == 0 {
		h = g
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bn != 10 {
		O = g
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	bo = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if bo == 0 {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	m.StepsLeft = b - 1
	br = Fn3635(m, g, c, 8, int32(uint32(bq)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	q = br
m:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bz == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	bA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + bB
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	if ar&65280 == 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC + 1
	goto b
n:
	L = e + ao
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bj == 0 {
		n = e
		goto c
	}
	if K == 0 {
		g = L
		goto k
	}
	m.StepsLeft = b - 1
	bk = Fn3876(m, K, L, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	i = bk
	goto h
g:
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aJ + aK
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y != aL {
		n = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s < 16 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	K = aM
	ao = s
	goto n
v:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if aI != 8 {
		goto w
	}
	X = W + 8
	goto g
C:
	if -1 < s {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(aO) < 1073741824 {
		d = e
		z = Y
		goto E
	}
	m.StepsLeft = b - 1
	y = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if y == 0 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d = y
	z = aQ
E:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if aR != 0 {
		goto o
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aS&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aT = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(Z) < 2 {
		A = k
		goto G
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aV&64 != 0 {
		aa = k
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + -1
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = aW
H:
	m.StepsLeft = b - 1
	ab = Fn5221(m, aa)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	A = ab
G:
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(B+(aY|ac)<<2)))
	if ad == -1 {
		goto p
	}
	C = B + ad
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae == j {
		E = C
		goto q
	}
	t = C
	u = ae
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != ac {
		goto f
	}
	if u == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if af != a0 {
		goto f
	}
	m.StepsLeft = b - 1
	a1 = Fn7207(m, u+16, j+16, af)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		E = t
		goto q
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ag == -1 {
		goto p
	}
	D = B + ag
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != j {
		t = D
		u = ah
		goto I
	}
	E = D
q:
	F = E
J:
	if F != 0 {
		g = F
		goto k
	}
F:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)+200))
	if a2 != 0 {
		n = d
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a3&128 == 0 {
		n = d
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a4 != 10 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = aj + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if a5 != 0 {
		G = ak
		goto r
	}
	l = ak
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	a9 = Fn5228(m, a8, j, l)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + bd
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if am&65280 == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
	goto b
D:
	if s&4 == 0 {
		n = e
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if bf&33554431 != 0 {
		goto L
	}
	an = 0
M:
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	K = an
	ao = bg
	goto n
p:
	F = 0
	goto J
r:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
	l = G
	goto s
K:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if a6 == 0 {
		l = c
		goto s
	}
	G = c
	goto r
L:
	an = J
	goto M
e:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv != 10 {
		v = c
		goto N
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	v = bw + 8
N:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if aq&65280 == 0 {
		q = h
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = by + 1
	q = h
	goto m
l:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bu
	h = O
	goto e
B:
	ap = N + 8
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if bt == 0 {
		h = ap
		goto e
	}
	O = ap
	goto l
z:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bU&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, o)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3890(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, d, aA, c, g, V, aB, aC, r, aD, s, aE, aF, k, aG, x int32
	var aH, aI, f, y, aJ, aK, aL, aM, l, W, aN, aO, X, Y, aP, z int32
	var A, aQ, Z, aa, B, ab, t, u, aR, ac, aS, aT, ad, C, ae, D int32
	var E, af, aU, aV, aW, F, aX, ag, v, aY, aZ, G, a0, ah, a1, h int32
	var a2, a3, a4, a5, H, a6, a7, I, ai, a8, J, a9, aj, ba, bb, K int32
	var ak, L, bc, bd, be, i, bf, bg, N, bh, bi, bj, bk, bl, al, bm int32
	var O, bn, e, bo, am, P, p, bp, bq, an, br, bs, ao, bt, j, bu int32
	var Q, bv, bw, R, ap, bx, n, by, bz, bA, bB, aq, bC, bD, bE, bF int32
	var bG, bH, S, bI, q, ar, as, at, bJ, T, au, bK, w, bL, av, bM int32
	var bN, U, bO, aw, bP, ax, bQ, bR, o, bS, ay, bT, bU, bV, bW int32
	var bX, bY, bZ int64
	_, _ = aL, a3
	az = m.G0
	d = az - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + aA
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = aB + aC
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if V != aD {
		n = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s < 16 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	K = aE
	ak = s
q:
	L = g + ak
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if bc == 0 {
		n = g
		goto c
	}
	if K == 0 {
		i = L
		goto j
	}
	m.StepsLeft = b - 1
	bd = Fn3876(m, K, L, c, d+12, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	S = bd
r:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bI == 0 {
		goto f
	}
	if S == 0 {
		goto f
	}
	q = S
s:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ar&65280 == 0 {
		w = q
		goto k
	}
	if ar&255 != 10 {
		T = q
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	at = as + 8
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bJ == 0 {
		w = at
		goto k
	}
	T = at
t:
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bK + 1
	w = T
k:
	bZ = *(*int64)(unsafe.Add(a, uint32(w)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = l0 + bL
	bM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(av))) = bZ
f:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if bO == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax != 0 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	Fn5094(m, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o == 0 {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5094(m, o)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
d:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 32
	m.StepsLeft = b
	return bW + 56
c:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bA != 10 {
		aq = c
		goto v
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bB + 8
v:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, bz, aq, bC+bD)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	S = bG
	goto r
j:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bf == 0 {
		e = i
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bg != 10 {
		O = i
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if bh == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	m.StepsLeft = b - 1
	bk = Fn3635(m, i, c, 4, int32(uint32(bj)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	j = bk
e:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bu == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + bw
	ap = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	if ap&65280 == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bx + 1
	goto b
p:
	if -1 < s {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aG) < 1073741824 {
		f = g
		y = V
		goto y
	}
	m.StepsLeft = b - 1
	x = Fn118(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if x == 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = x
	y = aI
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+200))
	if aJ != 0 {
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aK&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	aL = Fn3113(m, f)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if l == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(W) < 2 {
		z = l
		goto B
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aN&64 != 0 {
		X = l
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + -1
	aO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	X = aO
C:
	m.StepsLeft = b - 1
	Y = Fn5221(m, X)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	z = Y
B:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(A+(aQ|Z)<<2)))
	if aa == -1 {
		goto n
	}
	B = A + aa
	ab = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ab == k {
		D = B
		goto o
	}
	t = B
	u = ab
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aR != Z {
		goto h
	}
	if u == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ac != aS {
		goto h
	}
	m.StepsLeft = b - 1
	aT = Fn7207(m, u+16, k+16, ac)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		D = t
		goto o
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ad == -1 {
		goto n
	}
	C = A + ad
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae != k {
		t = C
		u = ae
		goto D
	}
	D = C
o:
	E = D
E:
	if E != 0 {
		i = E
		goto j
	}
A:
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(af)+200))
	if aU != 0 {
		n = f
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aV&128 == 0 {
		n = f
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW != 10 {
		h = c
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	ag = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag != 0 {
		goto F
	}
	bX = *(*int64)(unsafe.Add(a, uint32(v)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bX
	m.StepsLeft = b - 1
	Fn5410(m, F)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = d + 16
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	a3 = Fn5228(m, a2, k, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a5 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + a7
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if ai&65280 == 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	goto b
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb == 0 {
		goto f
	}
	q = 11252440
	goto s
x:
	if s&4 == 0 {
		n = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if a9&33554431 != 0 {
		goto G
	}
	aj = 0
H:
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aj
	ak = ba
	goto q
a:
	m.StepsLeft = b
	return 0
n:
	E = 0
	goto E
F:
	G = v + 8
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a0 == 0 {
		h = G
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
	h = G
	goto i
G:
	aj = J
	goto H
g:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bo != 10 {
		P = c
		p = 0
		goto I
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	P = am + 8
	p = am
I:
	bY = *(*int64)(unsafe.Add(a, uint32(P)))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(e))) = bY
	if p == 0 {
		j = e
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	an = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn5410(m, p)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	j = e
	goto e
l:
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn
	e = O
	goto g
w:
	al = N + 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if bm == 0 {
		e = al
		goto g
	}
	O = al
	goto l
J:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bs == 0 {
		j = e
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + 1
	j = e
	goto e
u:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bU&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, o)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, d, aC, aD, r, aE, V, aF, W, c, g, X, aG, aH, s, aI int32
	var t, aJ, aK, l, aL, y, aM, aN, f, z, aO, aP, aQ, aR, n, Y int32
	var aS, aT, Z, aa, aU, A, B, aV, ab, ac, C, ad, u, v, aW, ae int32
	var aX, aY, af, D, ag, E, F, ah, aZ, a0, a1, G, a2, ai, w, a3 int32
	var a4, H, a5, aj, a6, h, a7, a8, a9, ba, I, bb, bc, J, ak, bd int32
	var K, be, al, bf, bg, bh, L, am, N, bi, bj, bk, i, bl, bm, O int32
	var bn, bo, bp, bq, br, an, bs, P, bt, e, bu, ao, Q, q, bv, bw int32
	var ap, bx, by, aq, bz, j, bA, R, bB, bC, S, ar, bD, o, bE, bF int32
	var bG, bH, as, bI, bJ, bK, bL, bM, bN, k, bO, at, au, av, bP, T int32
	var aw, bQ, x, bR, ax, bS, bT, U, bU, ay, bV, az, bW, bX, p, bY int32
	var aA, bZ, b0, b1, b2 int32
	var b3, b4, b5 int64
	_, _ = aQ, a8
	aB = m.G0
	d = aB - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch aE + -8 {
	case 0:
		W = r
		goto i
	default:
	case 2:
		goto s
	}
t:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, r, bg, l1, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
u:
	k = 11252440
j:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bO == 0 {
		goto k
	}
	if k == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if at&65280 == 0 {
		x = k
		goto l
	}
	if at&255 != 10 {
		T = k
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	av = au + 8
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(au)+17)))
	if bP == 0 {
		x = av
		goto l
	}
	T = av
v:
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
	x = T
l:
	b5 = *(*int64)(unsafe.Add(a, uint32(x)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = l0 + bR
	bS = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(ax))) = b5
k:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if bU == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	Fn5094(m, bW)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5094(m, p)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
d:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 32
	m.StepsLeft = b
	return b2 + 56
c:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bG != 10 {
		as = c
		goto x
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bH + 8
x:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	m.StepsLeft = b - 1
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, bF, as, bI+bJ)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	k = bM
	goto j
m:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if bl == 0 {
		e = i
		goto f
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bm != 10 {
		P = i
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	bn = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if bn == 0 {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.StepsLeft = b - 1
	bq = Fn3635(m, i, c, 4, int32(uint32(bp)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	j = bq
e:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bA == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + bC
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if ar&65280 == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bD + 1
	goto b
o:
	N = g + am
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bi == 0 {
		o = g
		goto c
	}
	if L == 0 {
		i = N
		goto m
	}
	m.StepsLeft = b - 1
	bj = Fn3876(m, L, N, c, d+12, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	k = bj
	goto j
i:
	c = l0 + aC
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = aG + aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if X != aI {
		o = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t < 16 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	L = aJ
	am = t
	goto o
s:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aF != 8 {
		goto t
	}
	W = V + 8
	goto i
z:
	if -1 < t {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aL) < 1073741824 {
		f = g
		z = X
		goto B
	}
	m.StepsLeft = b - 1
	y = Fn118(m, g)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if y == 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f = y
	z = aN
B:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+200))
	if aO != 0 {
		goto p
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aP&128 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aQ = Fn3113(m, f)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
p:
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n == 0 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(Y) < 2 {
		A = n
		goto D
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aS&64 != 0 {
		Z = n
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + -1
	aT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Z = aT
E:
	m.StepsLeft = b - 1
	aa = Fn5221(m, Z)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	A = aa
D:
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(B+(aV|ab)<<2)))
	if ac == -1 {
		goto q
	}
	C = B + ac
	ad = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ad == l {
		E = C
		goto r
	}
	u = C
	v = ad
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aW != ab {
		goto g
	}
	if v == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ae != aX {
		goto g
	}
	m.StepsLeft = b - 1
	aY = Fn7207(m, v+16, l+16, ae)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		E = u
		goto r
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if af == -1 {
		goto q
	}
	D = B + af
	ag = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ag != l {
		u = D
		v = ag
		goto F
	}
	E = D
r:
	F = E
G:
	if F != 0 {
		i = F
		goto m
	}
C:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+200))
	if aZ != 0 {
		o = f
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if a0&128 == 0 {
		o = f
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a1 != 10 {
		h = c
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		goto H
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = b3
	m.StepsLeft = b - 1
	Fn5410(m, G)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = d + 16
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	a8 = Fn5228(m, a7, l, h)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + bc
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if ak&65280 == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bd + 1
	goto b
A:
	if t&4 == 0 {
		o = g
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if be&33554431 != 0 {
		goto I
	}
	al = 0
J:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	L = al
	am = bf
	goto o
a:
	m.StepsLeft = b
	return 0
q:
	F = 0
	goto G
H:
	H = w + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if a5 == 0 {
		h = H
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a6 + 1
	h = H
	goto h
I:
	al = K
	goto J
f:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu != 10 {
		Q = c
		q = 0
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = ao + 8
	q = ao
K:
	b4 = *(*int64)(unsafe.Add(a, uint32(Q)))
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(e))) = b4
	if q == 0 {
		j = e
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn5410(m, q)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	j = e
	goto e
n:
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bt
	e = P
	goto f
y:
	an = O + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if bs == 0 {
		e = an
		goto f
	}
	P = an
	goto n
L:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if by == 0 {
		j = e
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz + 1
	j = e
	goto e
w:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if b0&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, p)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, k, ao, l, ap, aq, c, d, p, ar, x, as, y, at, au, z int32
	var r, av, A, aw, B, ax, ay, C, D, az, E, aA, F, h, aB, G int32
	var aC, H, aD, I, J, aE, K, aF, aG, L, N, i, aH, O, P, s int32
	var aI, Q, aJ, R, aK, aL, S, aM, aN, aO, T, q, aP, aQ, n, aR int32
	var aS, aT, aU, e, aV, o, aW, aX, aY, aZ, f, U, a0, V, a1, W int32
	var a2, a3, X, Y, a4, Z, a5, aa, a6, a7, ab, ac, j, a8, ad, ae int32
	var t, a9, af, ba, bb, bc, ag, bd, be, ah, bf, bg, bh, ai, u, bi int32
	var bj, v, bk, aj, bl, ak, bm, bn, bo, w, bp, al, bq, am, br, bs int32
	var bt, g int32
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ap != 6 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aq != 6 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ar
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as&64 != 0 {
		goto o
	}
	y = 262
p:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if at&64 != 0 {
		g = l1
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	z = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		q = d
		goto d
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aQ != 6 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aR&64 != 0 {
		e = n
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aS + 1
	e = n
g:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aV != 6 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aW&64 != 0 {
		f = o
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aX + 1
	f = o
h:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U != 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = l0 + a0
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a1&64 != 0 {
		goto t
	}
	W = 262
u:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = W
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a2&64 != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	X = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X == 0 {
		u = e
		goto e
	}
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bj
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bk == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	bl = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, bm)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
i:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bp == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
j:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bt
	goto b
d:
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	g = l1
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + av
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw&64 != 0 {
		goto w
	}
	B = 262
x:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		g = l1
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		q = c
		goto d
	}
	g = l1
	goto b
o:
	y = 6
	goto p
v:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = D & az & 512
	if D&64 != 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA != 1 {
		goto k
	}
	F = r + p
	m.StepsLeft = b - 1
	h = Fn5417(m, d, F&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = aC & -513
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = aD + 1
	if I == G {
		goto y
	}
	J = 16
	base.MemoryCopy(m, h+p+J, c+J, I)
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H | E
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + aE
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aF&64 != 0 {
		g = l1
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	L = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		q = c
		goto d
	}
	g = l1
	goto b
w:
	B = 6
	goto x
k:
	N = r + p
	m.StepsLeft = b - 1
	i = Fn5415(m, N&-8+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	O = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	P = i + 16
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == O {
		goto z
	}
	base.MemoryCopy(m, P, d+16, s)
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = aI + 1
	if Q == 0 {
		goto A
	}
	base.MemoryCopy(m, P+s, c+16, Q)
A:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E | 22
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aJ
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 262
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aK&64 != 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&64 != 0 {
		g = l1
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		g = l1
		goto b
	}
	q = c
	goto d
a:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	aT = Fn5123(m, l)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = aT
	goto g
r:
	m.StepsLeft = b - 1
	aY = Fn5123(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = aY
	goto h
e:
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
s:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Y != 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = l0 + a4
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a5&64 != 0 {
		goto C
	}
	aa = 262
D:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a6&64 != 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab == 0 {
		u = f
		goto e
	}
	goto c
t:
	W = 6
	goto u
B:
	ac = Y + U
	m.StepsLeft = b - 1
	j = Fn5415(m, ac&-8+24)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ae = j + 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == ad {
		goto E
	}
	base.MemoryCopy(m, ae, e+16, t)
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = a9 + 1
	if af == 0 {
		goto F
	}
	base.MemoryCopy(m, ae+t, f+16, af)
F:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + bc
	*(*int32)(unsafe.Add(a, uint32(ag))) = j
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bb&ba&512 | 22
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bd&64 != 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
m:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bg&64 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto c
	}
	u = f
	goto e
C:
	aa = 6
	goto D
}
func Fn4157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, h, av, l, U, aw, e, V, ax, ay, c, az, q, W, i, r int32
	var X, G, H, aA, Y, aB, Z, aC, aD, aE, x, aa, aF, ab, aG, n int32
	var ac, s, aH, y, I, aI, aJ, z, J, aK, aL, ad, K, ae, aM, A int32
	var f, aN, L, af, ag, aO, aP, aQ, aR, ah, aS, aT, ai, aU, aV, aW int32
	var aj, B, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, N, a9 int32
	var ba, bb, bc, bd, be, O, ak, bf, bg, bh, bi, bj, bk, bl, al, bm int32
	var bn, bo, bp, o, p, bq, br, bs, j, bt, bu, am, bv, bw, P, bx int32
	var by, bz, bA, bB, bC, t, u, bD, an, ao, ap, bE, d, k, bF, g int32
	var bG, bH, bI, Q, bJ, bK, bL, bM, bN, aq, bO, v, bP, bQ, C, w int32
	var R, bR, ar, bS, bT, as, bU, bV, bW, D, bX, bY, E, S, bZ, at int32
	var b0, T, b1, b2, b3, F int32
	var b4 int64
	_, _ = bz, bM
	au = m.G0
	h = au - 16
	m.G0 = h
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = l0 + av
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aw == 8582548 {
		goto s
	}
	e = 0
t:
	if e != 0 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	m.StepsLeft = b - 1
	c = m.T0[ay].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	i = W + q*12
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == c {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X == q {
		x = r
		goto l
	}
	G = X
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == q {
		goto w
	}
	H = W + G*12
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	if aA != c {
		goto x
	}
	if 4294967293 < uint32(r+-1) {
		goto m
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+10)))
	if Y == 255 {
		goto m
	}
	aB = Y + -1
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(aB)
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if Z == 255 {
		goto y
	}
	aC = Z + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aC)
y:
	b4 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(i))) = b4
	m.StepsLeft = b - 1
	Fn5219(m, q)
	a = m.M
	b = m.StepsLeft
k:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = ae
	f = aM + ae*24
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aN) <= uint32(A) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if L == 0 {
		goto e
	}
	if L != 12 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if ag == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	aQ = Fn3124(m, aO, aP, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto e
	}
	o = af
	p = ag
B:
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(bq+br*12)+4)) = A + 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bs == 0 {
		d = o
		k = p
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if j != 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + bu
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(am))) = bt
	d = o
	k = p
d:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bG != 8 {
		goto D
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bH == 0 {
		D = g
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bI != 10 {
		v = g
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if bJ == 0 {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.StepsLeft = b - 1
	bM = Fn3636(m, g, d, 8, int32(uint32(bL)>>31))
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = b3 + 28
g:
	m.G0 = h + 16
	m.StepsLeft = b
	return F
h:
	o = f
	p = L
	goto B
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = bp
	goto g
f:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = l1 + bl
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bm != 1 {
		F = al
		goto g
	}
	m.StepsLeft = b - 1
	bn = Fn3659(m, l0, al)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	F = bn
	goto g
u:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aj = aW + 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aj
	B = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if aj == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	if aZ == 0 {
		goto F
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0&6 == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	goto c
s:
	e = U
	goto t
a:
	m.StepsLeft = b
	return 0
l:
	if 4294967293 < uint32(x+-1) {
		goto q
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+10)))
	if aa == 255 {
		goto q
	}
	aF = aa + -1
	*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(aF)
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ab == 255 {
		goto G
	}
	aG = ab + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aG)
G:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	n = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ac) < uint32(n) {
		goto H
	}
	s = ac
I:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aH&4 == 0 {
		goto J
	}
	y = n
	I = n<<4 | 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == y {
		K = s
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+I))))
	if aJ != 0 {
		ad = y
		goto r
	}
	y = y + 1
	I = I + 16
	goto K
w:
	m.StepsLeft = b - 1
	Fn5219(m, q)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	x = aE
	goto l
x:
	aD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	G = aD
	goto v
H:
	s = n
	goto I
i:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	goto k
r:
	K = ad
	goto i
J:
	z = n
	J = n*24 + 8
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == z {
		K = s
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+J))))
	if aL != 0 {
		ad = z
		goto r
	}
	z = z + 1
	J = J + 24
	goto L
e:
	A = A + 1
	f = f + 24
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if aT == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if ai == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aU = Fn3124(m, ah, ai, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto h
	}
	goto e
p:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	N = m.T0[a8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	if ba == 0 {
		goto M
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bb&6 == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bc)+8)) = 0
	goto c
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != -1 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a5 == 0 {
		goto f
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6&6 == 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a7)+8)) = 0
	goto c
M:
	if N == 0 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + be
	ak = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ak == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32))(m, e, O)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	if bg == 0 {
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bh&6 == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bi)+8)) = 0
	goto c
j:
	bk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	d = N
	k = bk
	goto d
N:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	goto j
C:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if bv == 0 {
		goto O
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + bw
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bx&64 == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 6
	d = o
	k = p
	goto d
O:
	m.StepsLeft = b - 1
	bz = Fn4906(m, j, h+12, h+8, h+4)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	u = Fn5415(m, t&-8+24)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	an = 0
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ao = u + 16
	if t == an {
		goto Q
	}
	base.MemoryCopy(m, ao, bC, t)
Q:
	ap = l0 + bB
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+t))) = uint8(bE)
	d = o
	k = p
	goto d
P:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 262
	d = o
	k = p
	goto d
D:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if k&65280 == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b2 + 1
	goto b
n:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bX != 10 {
		E = d
		goto R
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	E = bY + 8
R:
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	at = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(D))) = S
	if at&65280 == 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
	goto b
o:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bP != 10 {
		C = d
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	C = bQ + 8
S:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	if ar&65280 == 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bS + 1
T:
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	as = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5094(m, w)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
E:
	aq = Q + 8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+17)))
	if bO == 0 {
		D = aq
		goto n
	}
	v = aq
	goto o
U:
	bV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bV&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, w)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, d, aw, c, aa, n, F, G, ax, ay, az, aA, aB, j, w, aC int32
	var aD, aE, aF, h, aG, aH, aI, aJ, ab, H, aK, aL, e, aM, aN, aO int32
	var aP, I, J, aQ, K, aR, aS, x, L, aT, aU, ac, aV, y, aW, aX int32
	var aY, t, aZ, ad, a0, a1, o, a2, a3, a4, a5, a6, ae, a7, a8, a9 int32
	var ba, k, u, bb, bc, bd, be, bf, p, g, af, bg, bh, q, bi, bj int32
	var i, N, O, bk, z, ag, A, bl, P, Q, ah, B, r, bm, ai, aj int32
	var bn, ak, l, bo, bp, bq, br, bs, f, al, bt, bu, R, S, bv, am int32
	var T, an, C, D, bw, ao, bx, by, ap, U, aq, V, W, bz, bA, s int32
	var bB, bC, bD, ar, bE, as, bF, at, au, E, bG, bH, X, bI, Y, bJ int32
	var bK, Z, v int32
	var bL int64
	_, _ = aD, bt
	av = m.G0
	d = av - 48
	m.G0 = d
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c = l4 + aw
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aa + -7 {
	case 0:
		k = l0
		goto l
	default:
		j = l0
		w = aa
	case 3:
		goto u
	}
v:
	switch w + -6 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
	if 2 < uint32(w) {
		goto y
	}
	if w != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3620(m, l4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
z:
	m.StepsLeft = b - 1
	o = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	if a3 != 2 {
		p = j
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a4 + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		p = j
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, o)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l1 == 0 {
		goto m
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a8 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if l1 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	af = Fn5240(m, g, 11252440)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if af != 0 {
		v = af
		goto e
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(bb) < 2 {
		p = k
		goto c
	}
	m.StepsLeft = b - 1
	bc = Fn5221(m, u)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	be = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if be&64 != 0 {
		p = k
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bf + -1
	p = k
	goto c
u:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = n + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if G == 7 {
		k = F
		goto l
	}
	if 2 < uint32(G) {
		j = F
		w = G
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ax == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ay = Fn3623(m, n)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
		goto b
	}
B:
	m.StepsLeft = b - 1
	aA = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = 775
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = aA
		p = F
		goto c
	}
a:
	m.StepsLeft = b
	return
x:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
	if l1 == 0 {
		goto n
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aH != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3619(m, l4)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	H = 11252440
o:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	m.StepsLeft = b - 1
	e = m.T0[aL].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, H, 2, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e != 11252440 {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8409965, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
w:
	if l1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
D:
	m.StepsLeft = b - 1
	aD = Fn4783(m, l1, 2, l4)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3600(m)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto E
n:
	if l2 != 1 {
		H = l1
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aJ == 1 {
		goto F
	}
	ab = 0
G:
	H = l1 + ab
	goto o
F:
	ab = 16
	goto G
C:
	if e == 0 {
		goto p
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I == 10 {
		goto H
	}
	if I == 0 {
		goto p
	}
	if c == e {
		x = e
		L = I
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if K&65280 == 0 {
		x = c
		L = K
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	x = c
	L = aS
q:
	if L&255 == 8 {
		t = x
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU + ac
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8409965, d+ac)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	t = x
h:
	if c == t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto g
H:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if aW != 1 {
		t = e
		goto h
	}
	bL = *(*int64)(unsafe.Add(a, uint32(y)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(e))) = bL
	m.StepsLeft = b - 1
	Fn5410(m, y)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	t = e
	goto h
y:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	goto b
A:
	q = l1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch bi + -4 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	m.StepsLeft = b - 1
	bp = Fn3622(m, g, q, d+32, l4)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	switch bp + -4 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
r:
	if Z != 0 {
		v = Z
		goto e
	}
	goto O
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bB&4 == 0 {
		goto P
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(bC) <= uint32(s) {
		Y = s
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = bD + s<<4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bE == 0 {
		Y = s
		goto j
	}
	v = ar
	goto e
f:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if al != 0 {
		R = al
		goto Q
	}
	m.StepsLeft = b - 1
	bt = Fn5285(m, f)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = bu
Q:
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(S+(bv|R)<<2)))
	if am == -1 {
		goto s
	}
	T = S + am
	an = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if an == f {
		V = T
		goto t
	}
	C = T
	D = an
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bw != R {
		goto k
	}
	if D == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ao != bx {
		goto k
	}
	m.StepsLeft = b - 1
	by = Fn7207(m, D+16, f+16, ao)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		V = C
		goto t
	}
k:
	ap = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ap == -1 {
		goto s
	}
	U = S + ap
	aq = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aq != f {
		C = U
		D = aq
		goto R
	}
	V = U
t:
	W = V
S:
	if W != 0 {
		v = W
		goto e
	}
	m.StepsLeft = b - 1
	bz = Fn3610(m, g, f)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Z = bz
	goto r
L:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	q = bo + 8
	goto I
K:
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	N = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < N {
		f = i
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 47 < N {
		goto T
	}
	if N != 45 {
		f = i
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((bk+-58)&255) < 246 {
		f = i
		goto f
	}
T:
	z = i + 16
	ag = d + 44
	A = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	P = base.B2i32(bl == 45)
	Q = int32(*(*int8)(unsafe.Add(a, uint32(z+P))))
	if uint32(O) < 2 {
		goto U
	}
	if Q == 48 {
		l = A
		goto d
	}
U:
	ah = O - P
	if 10 < ah {
		l = A
		goto d
	}
	if Q < 51 {
		goto V
	}
	if ah == 10 {
		l = A
		goto d
	}
V:
	B = P + 1
	r = Q + -48
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	if O != B {
		goto X
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bm != 45 {
		goto Y
	}
	ai = 0
	if r+-1 < ai {
		l = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0 - r
Z:
	l = 1
d:
	if l != 0 {
		goto i
	}
	f = i
	goto f
J:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bj
	goto i
X:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z+B))))
	ak = (bn + -48) & 255
	if 9 < uint32(ak) {
		l = A
		goto d
	}
	B = B + 1
	r = r*10 + ak
	goto W
Y:
	aj = 0
	if r < aj {
		l = aj
		goto d
	}
	goto Z
M:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bs
	goto i
N:
	br = *(*int32)(unsafe.Add(a, uint32(d)+32))
	f = br
	goto f
s:
	W = 0
	goto S
j:
	m.StepsLeft = b - 1
	bJ = Fn3608(m, g, Y)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Z = bJ
	goto r
P:
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = as + (bF|s)<<2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != -1 {
		goto ab
	}
	X = 0
ac:
	if X != 0 {
		v = X
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Y = bI
	goto j
ab:
	E = as + au
	bG = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bG != s {
		goto ad
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bH == 0 {
		X = E
		goto ac
	}
ad:
	at = E + 12
	goto aa
}
func Fn4422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, l, ap, p, B, C, aq, c, q, D, ar, E, d, F, as, f int32
	var at, au, G, i, H, av, I, aw, h, ax, J, ay, az, aA, aB, r int32
	var aC, aD, aE, aF, s, aG, K, aH, L, aI, aJ, t, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, u, aT, N, aU, O, aV, aW, P, aX, g, aY int32
	var aZ, Q, j, R, a0, S, a1, v, k, T, a2, a3, a4, U, a5, a6 int32
	var a7, a8, n, a9, ba, V, bb, bc, bd, be, w, bf, W, bg, X, bh int32
	var bi, bj, Y, bk, bl, bm, bn, bo, x, bp, Z, bq, aa, br, bs, bt int32
	var bu, bv, bw, y, bx, ab, by, ac, bz, bA, bB, ad, bC, ae, af, bD int32
	var ag, ah, ai, bE, bF, bG, bH, aj, o, bI, bJ, ak, bK, bL, z, bM int32
	var al, bN, am, bO, bP, bQ, an, bR, A, bS, bT, bU, e int32
	var bV, bW, bX, bY int64
	_ = aN
	ao = m.G0
	l = ao - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ap
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B != 12 {
		c = p
		q = B
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	c = C
	q = aq
o:
	if q&255 != 10 {
		E = q
		d = c
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = ar
	d = D + 8
p:
	switch E&255 + -7 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae != 10 {
		ag = d
		ah = ae
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	ag = af + 8
	ah = bD
s:
	ai = ah & 255
	switch ai {
	case 0:
		aj = 8464064
		goto e
	default:
	case 2:
		goto t
	case 3:
		goto u
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	bH = Fn3416(m, ai)
	a = m.M
	b = m.StepsLeft
	o = bH
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, l)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bJ)+8)) = ak
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bK)+12)) = -1
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bM == ak {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	bN = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, bO)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
f:
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	if bQ != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bR != 1 {
		e = an
		goto b
	}
	A = an
g:
	m.StepsLeft = b - 1
	bS = Fn3659(m, l0, A)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = bS
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
c:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bU
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+252))
	if aL != 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if uint32(aM) < 1073741824 {
		goto h
	}
	m.StepsLeft = b - 1
	aN = Fn118(m, t)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	if aP == 0 {
		goto h
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ&6 == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aR)+8)) = 0
x:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aT == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
q:
	if d == c {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	G = F
	i = d
	H = as + 1
z:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	bW = *(*int64)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(I))) = bW
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(ax) {
		goto A
	}
	r = h
i:
	m.StepsLeft = b - 1
	aC = Fn5217(m, r, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+12)) = aC
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aG == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	e = l1 + 28
	goto b
y:
	m.StepsLeft = b - 1
	f = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
		bV = *(*int64)(unsafe.Add(a, uint32(c)))
		au = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = au
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = bV
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(c))) = f
		G = f
		i = f + 8
		H = 2
		goto z
	}
a:
	m.StepsLeft = b
	return 0
A:
	m.StepsLeft = b - 1
	J = Fn5221(m, h)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if az&64 != 0 {
		r = J
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + -1
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	r = aB
	goto i
w:
	m.StepsLeft = b - 1
	bu = Fn4153(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = l0 + bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if bx == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn5094(m, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
k:
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	if bB != 0 {
		goto c
	}
	if bu == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bC == 1 {
		A = ad
		goto g
	}
	e = ad
	goto b
h:
	if d == c {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	j = d
	R = aX + 1
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	bY = *(*int64)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(S))) = bY
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if k == 0 {
		n = v
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(T) < 2 {
		n = v
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a2&64 != 0 {
		U = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + -1
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	U = a4
E:
	m.StepsLeft = b - 1
	a5 = Fn5221(m, U)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = a5
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	n = a8
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	m.StepsLeft = b - 1
	V = m.T0[ba].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if bc != 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bd)+12)) = -1
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if bf == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
m:
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	if bj != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bk == 1 {
		A = Y
		goto g
	}
	e = Y
	goto b
C:
	m.StepsLeft = b - 1
	g = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	bX = *(*int64)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aZ
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	Q = g
	j = g + 8
	R = 2
	goto D
F:
	m.StepsLeft = b - 1
	bl = Fn5217(m, V, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bn)+12)) = bl
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if bp == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
n:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = bt + 28
	goto b
B:
	e = l1 + 28
	goto b
e:
	o = aj
	goto d
u:
	aj = 8477836
	goto e
t:
	o = 8481809
	goto d
v:
	bE = *(*int32)(unsafe.Add(a, uint32(ag)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	o = bG + 16
	goto d
}
func Fn4429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, U, q, i, z, A, V, W, aK, r, aL, j, c, aM, X, Y int32
	var Z, h, aN, B, aO, aP, aa, aQ, l, e, aR, ab, ac, ad, ae, aS int32
	var aT, aU, aV, f, aW, aX, aY, aZ, af, a0, C, a1, a2, ag, a3, a4 int32
	var a5, ah, a6, a7, a8, ai, a9, ba, bb, D, bc, s, bd, be, aj, bf int32
	var E, bg, ak, F, bh, bi, al, bj, am, n, bk, an, ao, ap, bl, aq int32
	var t, ar, bm, bn, bo, bp, bq, d, as, at, br, bs, G, H, bt, au int32
	var I, av, u, v, bu, aw, bv, bw, ax, J, ay, K, L, w, bx, by int32
	var bz, az, bA, bB, bC, aA, bD, o, aB, N, bE, bF, aC, aD, O, aE int32
	var bG, x, P, bH, Q, k, R, bI, aF, bJ, aG, aH, aI, S, bK, p int32
	var T, bL, y, g int32
	_ = br
	aJ = m.G0
	U = 16
	q = aJ - U
	m.G0 = q
	i = l0 + U
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 0 {
		goto q
	}
	r = 0
r:
	if uint32(r) <= uint32(i) {
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r+-1))))
	if aL != 58 {
		goto f
	}
	j = r + (i ^ -1)
	m.StepsLeft = b - 1
	c = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	Y = c + 16
	if j == X {
		goto s
	}
	base.MemoryCopy(m, Y, i, j)
s:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+j))) = uint8(Z)
	m.StepsLeft = b - 1
	h = Fn4835(m, c, Z, 512)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if h != 0 {
		goto t
	}
	B = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aO&64 != 0 {
		g = B
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		g = B
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = B
b:
	m.G0 = q + 16
	m.StepsLeft = b
	return g
c:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aF = l1 + bI + 3
	if Q&255 == 1 {
		aI = aF
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(aG) < uint32(l1) {
		goto v
	}
	aH = l1
w:
	aI = bJ + aF - aH
u:
	S = aI << 4
	bK = *(*int32)(unsafe.Add(a, _consts[36]))
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(S) <= uint32(bK-p) {
		goto x
	}
	m.StepsLeft = b - 1
	T = Fn3574(m, S)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 33816576
	y = T
y:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	g = y
	goto b
d:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Q = bH
	k = x
	R = P
	goto c
g:
	m.StepsLeft = b - 1
	Fn3646(m, O)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	x = O
	P = aE
	goto d
f:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bj != 92 {
		goto z
	}
	am = z + -1
	m.StepsLeft = b - 1
	n = Fn5415(m, am&-8+24)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = am
	an = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ao = n + 16
	ap = l0 + 17
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = bl + -1
	t = an
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = ap + t
	if uint32(ap+aq) <= uint32(ar) {
		goto B
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+t))) = uint8(bn)
	t = t + 1
	goto A
C:
	r = W
	goto r
q:
	V = A + -1
	W = V + i
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aK != 58 {
		A = V
		goto p
	}
	goto C
a:
	m.StepsLeft = b
	return 0
t:
	l = z - j + -2
	m.StepsLeft = b - 1
	e = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ac = e + 16
	if l == ab {
		goto D
	}
	base.MemoryCopy(m, ac, i+j+2, l)
D:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+l))) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(h)+256))
	if ae == ad {
		goto E
	}
	m.StepsLeft = b - 1
	aS = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = aS
F:
	if f != 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	if aW != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn3612(m, h, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aY&64 != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	C = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a1&64 != 0 {
		g = C
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		g = C
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = C
	goto b
E:
	m.StepsLeft = b - 1
	aU = Fn3160(m, h, e, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = aU
	goto F
G:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a4&64 != 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
i:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a7&64 != 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
j:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ba&16 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn3613(m, f)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	D = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if bc&4 == D {
		g = D
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bd&64 != 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	aj = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
k:
	if f != 11253396 {
		goto J
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = E
	*(*int32)(unsafe.Add(a, _consts[38])) = E
	g = E
	goto b
I:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ak != 2 {
		Q = ak
		k = f
		R = h
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if F&1 == 0 {
		al = F
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, _consts[32]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+F)))
	al = bi
K:
	if al == 0 {
		O = f
		aE = h
		goto g
	}
	x = f
	P = h
	goto d
J:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = D
	goto b
l:
	as = *(*int32)(unsafe.Add(a, _consts[39]))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at != 0 {
		G = at
		goto L
	}
	m.StepsLeft = b - 1
	br = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = bs
L:
	H = *(*int32)(unsafe.Add(a, uint32(as)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(H+(bt|G)<<2)))
	if au == -1 {
		goto m
	}
	I = H + au
	av = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if av == d {
		K = I
		goto n
	}
	u = I
	v = av
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != G {
		goto e
	}
	if v == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aw != bv {
		goto e
	}
	m.StepsLeft = b - 1
	bw = Fn7207(m, v+16, d+16, aw)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		K = u
		goto n
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ax == -1 {
		goto m
	}
	J = H + ax
	ay = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ay != d {
		u = J
		v = ay
		goto M
	}
	K = J
n:
	L = K
N:
	if L != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	w = 0
	m.StepsLeft = b - 1
	Fn5351(m, w, 8563291, q)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if by&64 != 0 {
		g = w
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	az = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		g = w
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	g = w
	goto b
z:
	m.StepsLeft = b - 1
	bp = Fn5184(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	d = bp
	goto l
P:
	d = n
	goto l
B:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+aq))) = uint8(bo)
	goto P
O:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bB&64 != 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aB == 2 {
		goto Q
	}
	Q = aB
	k = o
	R = 0
	goto c
m:
	L = 0
	goto N
Q:
	N = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if N&1 == 0 {
		aC = N
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, _consts[32]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+N)))
	aC = bF
R:
	aD = 0
	if aC != 0 {
		x = o
		P = aD
		goto d
	}
	O = o
	aE = aD
	goto g
v:
	aH = aG
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[37])) = p + S
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 33554432
	y = p
	goto y
}
func Fn4440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, f, c, d, aw, ax, s, t, ay, az, E, u, aA, aB, l, F int32
	var aC, aD, G, aE, H, aF, aG, I, J, g, aH, v, n, h, aI, aJ int32
	var K, aK, aL, L, w, N, aM, O, P, i, Q, R, S, T, U, V int32
	var W, X, aN, aO, Y, x, Z, aa, y, aP, aQ, ab, aR, z, aS, o int32
	var aT, aU, ac, aV, ad, aW, ae, aX, aY, aZ, a0, j, A, a1, p, a2 int32
	var a3, af, a4, ag, a5, ah, a6, a7, a8, a9, ba, bb, ai, bc, bd, be int32
	var q, aj, k, ak, bf, al, bg, am, bh, bi, an, B, bj, bk, bl, ao int32
	var C, bm, bn, bo, bp, bq, e, br, ap, bs, aq, bt, ar, bu, as, at int32
	var bv, bw, D, bx, au, r int32
	var by int64
	_ = bl
	av = m.G0
	f = av - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax != 0 {
		goto m
	}
	s = 536870912
n:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (s|2048)&t == 0 {
		goto g
	}
	if t&2048 == 0 {
		E = t
		goto o
	}
	m.StepsLeft = b - 1
	Fn3601(m, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = az
o:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if E&s == 0 {
		l = u
		goto h
	}
	if u != 0 {
		l = u
		goto h
	}
	m.StepsLeft = b - 1
	Fn3603(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	l = aB
h:
	if l == 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F&6 == 0 {
		G = F
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aC)+8)) = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	G = aD
p:
	if G&255 != 0 {
		q = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	q = f
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aj == 0 {
		goto q
	}
	k = c + 48
	ak = aj
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if bf == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	bg = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
j:
	an = ak + -1
	if an != 0 {
		k = k + 16
		ak = an
		goto r
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B&134479872 == 0 {
		goto s
	}
	if B&134217728 == 0 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
t:
	if B&262144 == 0 {
		goto u
	}
	bl = 312
	ao = *(*int32)(unsafe.Add(a, _consts[40]))
	C = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[37])) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, _consts[36])) = bn
	*(*int32)(unsafe.Add(a, _consts[40])) = C
	m.StepsLeft = b - 1
	Fn5416(m, ao)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
k:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bp != 0 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bq == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	if bw == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if bx == 149 {
		r = D
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = D
	au = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	r = au
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return r
g:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aE != 2 {
		goto x
	}
	H = 0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aF == H {
		I = H
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + aG
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	J = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(g) <= uint32(aH) {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if aI&1 != 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + h*28
A:
	K = v << 4
	aK = *(*int32)(unsafe.Add(a, uint32(n)+44))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+56))
	L = aK + aL
	if L != h {
		goto B
	}
	w = c + K + 41
	N = h - v
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aM != 0 {
		goto l
	}
	O = N + 1
	if O != 0 {
		w = w + -16
		N = O
		goto C
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(Y) <= uint32(g) {
		goto D
	}
	x = g<<4 + c + 56
	Z = g - Y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aa = Z + 1
	if aa != 0 {
		x = x + 16
		Z = aa
		goto E
	}
D:
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if y&1 == 0 {
		ab = y
		goto F
	}
	aP = *(*int32)(unsafe.Add(a, _consts[32]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+y)))
	ab = aQ
F:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	*(*int32)(unsafe.Add(a, _consts[15])) = c
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if aS&260 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if o == 0 {
		goto e
	}
	if o&1 == 0 {
		ac = o
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+o)))
	ac = aU
G:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aV == 1 {
		goto H
	}
	ad = 11164416
I:
	aW = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = ac + aW<<2
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aX == 3 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn384(m, c, ae)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	r = aR | 1
	goto d
m:
	s = 0
	goto n
a:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[15])) = c
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ != 0 {
		goto J
	}
	j = f
K:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+6)))
	if a1&260 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if p == 0 {
		goto f
	}
	if p&1 == 0 {
		af = p
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[32]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+p)))
	af = a3
L:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a4 == 1 {
		goto M
	}
	ag = 11164416
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = af + a5<<2
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 == 3 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn384(m, c, ah)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32, int32))(m, c, j)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[41]))
	if c != ba {
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	if bb != 0 {
		goto P
	}
	ai = j
Q:
	m.StepsLeft = b - 1
	Fn389(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
O:
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bd != 1 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, _consts[15])) = l0
	q = j
	goto i
z:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aO&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + g*28
	goto c
l:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aN | 524288
	goto c
B:
	P = h - v
	i = c + K
	Q = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = i + (L-h)<<4
	S = 40
	T = i + S
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(R+S))) = U
	V = 32
	by = *(*int64)(unsafe.Add(a, uint32(i+V)))
	*(*int64)(unsafe.Add(a, uint32(R+V))) = by
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	W = U | Q
	X = P + 1
	if X != 0 {
		P = X
		i = i + -16
		Q = W
		goto S
	}
	if W&65280 == 0 {
		goto c
	}
	goto l
H:
	ad = 11164420
	goto I
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + a0
	goto K
M:
	ag = 11164420
	goto N
P:
	ai = 0
	goto Q
s:
	*(*int32)(unsafe.Add(a, _consts[37])) = c
	goto k
u:
	*(*int32)(unsafe.Add(a, _consts[37])) = c
	goto k
v:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq != 26 {
		as = e
		at = aq
		goto T
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bt&2 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = ar
	at = bu
T:
	if at&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, as)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
w:
	r = l1 + 28
	goto d
}
func Fn4826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ac, b, F, G, q, j, w, r, s, H, n, I, ad, o, ae int32
	var J, K, af, p, t, u, ag, ah, ai, aj, v, ak, al, L, y, z int32
	var A, am, B, an, ao, N, O, x, d, e, f, g, h, P, k, ap int32
	var aq, C, ar, as, at, au, av, aw, ax, ay, az, Q, R, S, l, T int32
	var U, V, W, aA, X, aB, aC, aD, Y, Z, D, aa, ab, aE, E, aF int32
	var aG, aH, aI, aJ, aK, aL int32
	var aM, aN int64
	_, _ = ag, an
	i = 0
	ac = m.G0
	b = ac - 224
	m.G0 = b
	F = -1
	G = i
	q = i
	j = i
	w = i
	r = i
	s = i
	H = i
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F == 1 {
		x = G
		d = q
		e = j
		f = w
		g = r
		h = s
		P = H
		goto d
	}
	n = base.B2i32(l2 == 0)
	if l2 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(n)
	m.StepsLeft = c - 1
	I = Fn5301(m, 8569501, 7, l0, l1, 8550229, 1)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	p = I
	t = r
	u = I
i:
	ag = 96
	ah = *(*int32)(unsafe.Add(a, _consts[42]))
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(n)
	aj = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = c - 1
	v = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, p, l3, 2)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = ah
	if v != 0 {
		goto j
	}
	Q = n
	R = v
	S = j
	l = p
	T = t
	U = u
	V = -1
k:
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if W&64 != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	X = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto b
	}
	if W&128 == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn7239(m, l)
	a = m.M
	c = m.StepsLeft
b:
	m.G0 = b + 224
	m.StepsLeft = c
	return V
a:
	aD = int32(m.ExcTag)
	aN = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aD == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	m.StepsLeft = c
	return 0
d:
	if P != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	k = x & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn3660(m, d, b+184)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = e
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if aq != 0 {
		goto p
	}
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
c:
	aw = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn3015(m, d)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn3008(m, d)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn5412(m, d)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = x
	R = d
	S = e
	l = f
	T = g
	U = h
	V = 0
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(n)
	m.StepsLeft = c - 1
	o = Fn5415(m, l1&-8+24)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l1
	J = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	K = o + 16
	if l1 == J {
		goto q
	}
	base.MemoryCopy(m, K, l0, l1)
q:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(K+l1))) = uint8(af)
	p = o
	t = o
	u = s
	goto i
j:
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(n)
	L = 11252760
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y = *(*int32)(unsafe.Add(a, uint32(L)))
	if y != 0 {
		goto s
	}
	B = 0
e:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = B
	an = 256
	ao = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = b + 16
	N = b + 16
	O = b + 12
	if O == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	x = n
	d = v
	e = ao
	f = p
	g = t
	h = u
	P = 0
	goto d
s:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if am != 1 {
		B = A
		goto e
	}
	if A != 0 {
		B = A
		goto e
	}
u:
	L = y + 32
	goto r
t:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if k != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = au
	aM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	goto c
o:
	*(*int32)(unsafe.Add(a, _consts[44])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	C = x & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(C)
	m.StepsLeft = c - 1
	Fn3008(m, d)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(C)
	m.StepsLeft = c - 1
	Fn5412(m, d)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(C)
	m.StepsLeft = c - 1
	Fn5330(m, 8515433, 1367)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(k)
	m.StepsLeft = c - 1
	Fn5095(m, b+184)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	aB = Q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(aB)
	m.StepsLeft = c - 1
	Fn5416(m, l)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
m:
	Y = int32(aN)
	m.G0 = b
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = b + 12
	ab = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ab == 0 {
		goto f
	}
	if aa == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if aE == aa {
		goto w
	}
	E = 0
x:
	if E != 0 {
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
		aG = *(*int32)(unsafe.Add(a, uint32(b)+216))
		aH = *(*int32)(unsafe.Add(a, uint32(b)+212))
		aI = *(*int32)(unsafe.Add(a, uint32(b)+208))
		aJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
		aK = *(*int32)(unsafe.Add(a, uint32(b)+200))
		F = E
		G = aF
		q = aJ
		j = aK
		w = aI
		r = aH
		s = aG
		H = Z
		goto g
	}
	m.StepsLeft = c - 1
	Fn6904(m, D, Z)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	E = ab
	goto x
}
func Fn4954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, d, k, at, K, l, au, i, L, av, aw, c, ax, h, ay, n int32
	var N, az, t, O, aA, P, aB, Q, R, aC, S, aD, aE, T, aF, aG int32
	var U, aH, V, aI, W, aJ, X, Y, Z, f, aK, aa, u, v, aL, g int32
	var aM, aN, ab, w, x, o, y, aO, z, A, B, ac, ad, ae, af, ag int32
	var C, ah, aP, aQ, aR, aS, ai, aT, aj, aU, aV, aW, aX, aY, D, aZ int32
	var a0, E, ak, a1, a2, p, F, a3, e, a4, a5, al, a6, j, am, an int32
	var ao, a7, a8, q, r, a9, G, ba, bb, H, I, ap, bc, aq, bd, ar int32
	var be, J, bf, bg, bh, bi, bj, bk, bl, s, bm, bn, bo, bp int32
	_ = aR
	as = m.G0
	d = as - 64
	m.G0 = d
	k = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(at) <= uint32(k) {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+12+k<<2)))
	l = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(au) <= uint32(l) {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(K+12+l<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == 0 {
		goto t
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if av == 3 {
		goto u
	}
t:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	c = Fn4940(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn5184(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	N = Fn5198(m, 11159452, h)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto v
	}
	t = 0
w:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O&64 != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto e
	}
	if O&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
e:
	if t == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Q&l3 != 0 {
		goto f
	}
	if Q&l4 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R&64 != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto c
	}
	if R&128 == 0 {
		goto i
	}
y:
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
c:
	l = l + 1
	goto r
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		goto j
	}
	if l3 != 32 {
		goto z
	}
	m.StepsLeft = b - 1
	aZ = Fn217(m, D, 8454297, 23, l2+0)
	a = m.M
	b = m.StepsLeft
	E = aZ
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	p = a2
	F = a1 << 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		goto j
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if a3 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a4 != l2 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	al = Fn5198(m, 11159452, a5)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto C
	}
	j = 0
D:
	if j == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = l3 & am
	if an != 0 {
		goto E
	}
	if E == 0 {
		goto F
	}
E:
	if am&128 != 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	q = a8
	r = a7 << 4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto g
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if a9 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == e {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ba != bb {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H == I {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ap != bc {
		goto d
	}
	aq = 16
	m.StepsLeft = b - 1
	bd = Fn7207(m, H+aq, I+aq, ap)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		goto g
	}
d:
	q = q + 16
	r = r + -16
	goto G
H:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8404057, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8428877, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8400344, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8404013, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	k = k + 1
	goto p
a:
	m.StepsLeft = b
	return
v:
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	t = az
	goto w
x:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
i:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
f:
	aD = *(*int32)(unsafe.Add(a, _consts[46]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	T = int32(uint32(aE)>>30) & 2
	if n == 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	U = Fn222(m, l0, c, aF, T, l2, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V&64 != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	W = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto h
	}
	if V&128 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
h:
	X = U + 32
	Y = 0
	Z = Y
	f = Y
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aK) <= uint32(f) {
		goto c
	}
	aa = n + 12 + f<<2
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if v == 258 {
		goto I
	}
	if v != 549 {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	g = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aM&64 != 0 {
		goto N
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aN + 1
N:
	*(*int32)(unsafe.Add(a, uint32(X+f*24))) = g
	ab = g + 16
	w = f
	x = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		ah = u + 12
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if o == 0 {
		goto n
	}
	if o == g {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != aO {
		goto n
	}
	z = 0
	if y == z {
		C = z
		goto o
	}
	A = o + 16
	B = ab
	ac = y
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ad != ae {
		goto Q
	}
	af = 1
	ag = ac + -1
	if ag != 0 {
		A = A + af
		B = B + af
		ac = ag
		goto P
	}
	C = z
o:
	if C == 0 {
		goto l
	}
n:
	w = w + -1
	x = x + 24
	goto O
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	aR = Fn222(m, l0, c, 0, T, l2, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai&64 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto c
	}
	if ai&128 != 0 {
		goto y
	}
	goto i
K:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto h
m:
	m.StepsLeft = b - 1
	Fn4930(m, U+f*24+40, ah, 1)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Z = base.B2i32(v == 549)
	f = f + 1
	goto L
M:
	if Z&1 != 0 {
		goto H
	}
	ah = aa
	goto m
Q:
	C = ad - ae
	goto o
R:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = J + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8435481, d+48)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bn + 16
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8502763, d+32)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	bg = Fn220(m, l3)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	bj = Fn220(m, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bj + s
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bg + s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bl + s
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8560533, d+s)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = d + 64
	m.StepsLeft = b
	return
z:
	m.StepsLeft = b - 1
	a0 = Fn217(m, D, 8454297, 23, 0)
	a = m.M
	b = m.StepsLeft
	E = a0
	goto A
b:
	p = p + 16
	F = F + -16
	goto B
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	j = a6
	goto D
k:
	if an == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ar == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	J = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, l3, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	if E == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	goto b
T:
	if r != 0 {
		goto S
	}
	goto k
g:
	goto T
}
func Fn5610(m *base.Module, l0 int32, l1 int32) {
	Q := m.StepsLeft
	a := m.M
	var aG, b, R, y, h, aD, z, aH, ak, al, am, an, ao, e, A, S int32
	var B, f, C, T, D, E, ap, aq, ar, as, F, G, H, I, at, au int32
	var av, aw, J, K, L, N, ax, ay, az, O, i, j, c, k, U, l int32
	var g, n, V, o, p, q, r, s, t, u, v, w, x, P, aA, aB int32
	var aE, d, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var aC, aF int32
	aG = m.G0
	b = aG - 64
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	for {
		Q--
		if Q < 0 {
			Q = base.StepsOut(m, Q)
		}
		if z == 64 {
			break
		}
		aH = *(*int32)(unsafe.Add(a, uint32(l1+z)))
		*(*int32)(unsafe.Add(a, uint32(b+z))) = aH
		z = z + 4
		continue
		break
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = 3
	A = base.I32_rotl(an+((R^y)&h^R+aD), e)
	S = 7
	B = base.I32_rotl(al+R+(A&(y^h)^y), S)
	f = 11
	C = base.I32_rotl(am+y+(B&(A^h)^h), f)
	T = 19
	D = base.I32_rotl(ak+h+(C&(B^A)^A), T)
	E = base.I32_rotl(ao+A+(D&(C^B)^B), e)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = base.I32_rotl(B+as+(E&(D^C)^C), S)
	G = base.I32_rotl(C+ar+(F&(E^D)^D), f)
	H = base.I32_rotl(D+aq+(G&(F^E)^E), T)
	I = base.I32_rotl(E+ap+(H&(G^F)^F), e)
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = base.I32_rotl(F+aw+(I&(H^G)^G), S)
	K = base.I32_rotl(G+av+(J&(I^H)^H), f)
	L = base.I32_rotl(H+au+(K&(J^I)^I), T)
	N = base.I32_rotl(I+at+(L&(K^J)^J), e)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	O = base.I32_rotl(J+az+(N&(L^K)^K), S)
	i = base.I32_rotl(K+ay+(O&(N^L)^L), f)
	j = base.I32_rotl(L+ax+(i&(O^N)^N), T)
	c = 1518500249
	k = base.I32_rotl(an+N+(j&(i|O)|i&O)+c, e)
	U = 5
	l = base.I32_rotl(ao+O+(k&(j|i)|j&i)+c, U)
	g = 9
	n = base.I32_rotl(ap+i+(l&(k|j)|k&j)+c, g)
	V = 13
	o = base.I32_rotl(at+j+(n&(l|k)|l&k)+c, V)
	p = base.I32_rotl(al+k+(o&(n|l)|n&l)+c, e)
	q = base.I32_rotl(as+l+(p&(o|n)|o&n)+c, U)
	r = base.I32_rotl(aw+n+(q&(p|o)|p&o)+c, g)
	s = base.I32_rotl(az+o+(r&(q|p)|q&p)+c, V)
	t = base.I32_rotl(am+p+(s&(r|q)|r&q)+c, e)
	u = base.I32_rotl(ar+q+(t&(s|r)|s&r)+c, U)
	v = base.I32_rotl(av+r+(u&(t|s)|t&s)+c, g)
	w = base.I32_rotl(ay+s+(v&(u|t)|u&t)+c, V)
	x = base.I32_rotl(ak+t+(w&(v|u)|v&u)+c, e)
	P = base.I32_rotl(aq+u+(x&(w|v)|w&v)+c, U)
	aA = base.I32_rotl(au+v+(P&(x|w)|x&w)+c, g)
	aB = base.I32_rotl(ax+w+(aA&(P|x)|P&x)+c, V)
	aE = aB ^ aA
	d = 1859775393
	W = base.I32_rotl(an+x+(aE^P)+d, e)
	X = base.I32_rotl(ap+P+(aE^W)+d, g)
	Y = base.I32_rotl(ao+aA+(W^aB^X)+d, f)
	Z = 15
	aa = base.I32_rotl(at+aB+(X^W^Y)+d, Z)
	ab = base.I32_rotl(am+W+(Y^X^aa)+d, e)
	ac = base.I32_rotl(av+X+(aa^Y^ab)+d, g)
	ad = base.I32_rotl(ar+Y+(ab^aa^ac)+d, f)
	ae = base.I32_rotl(ay+aa+(ac^ab^ad)+d, Z)
	af = base.I32_rotl(al+ab+(ad^ac^ae)+d, e)
	ag = base.I32_rotl(aw+ac+(ae^ad^af)+d, g)
	ah = base.I32_rotl(as+ad+(af^ae^ag)+d, f)
	ai = base.I32_rotl(az+ae+(ag^af^ah)+d, Z)
	aj = base.I32_rotl(ak+af+(ah^ag^ai)+d, e)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj + aD
	aC = base.I32_rotl(au+ag+(ai^ah^aj)+d, g)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC + R
	aF = base.I32_rotl(aq+ah+(aj^ai^aC)+d, f)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF + y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(ax+ai+(aC^aj^aF)+d, Z) + h
	m.StepsLeft = Q
	return
}
func Fn5676(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var bV, c, Z, aa, ab, ac, ad, i, bW, o, ae, h, af, ag, ah, p int32
	var ai, q, aj, r, ak, al, am, s, an, t, ao, u, ap, v, aq, w int32
	var ar, d, as, at, au, x, av, aw, ax, j, ay, y, az, z, aA, A int32
	var aB, k, aC, B, aD, C, aE, e, aF, aG, aH, D, aI, E, aJ, F int32
	var aK, aL, aM, G, aN, H, aO, I, aP, J, aQ, l, aR, f, aS, aT int32
	var aU, K, aV, aW, aX, L, aY, N, aZ, n, a0, O, a1, P, a2, Q int32
	var a3, R, a4, g, a5, a6, a7, S, a8, T, a9, U, ba, bb, bc, V int32
	var bd, W, be, X, bf, Y, bg, bX, bh, bY, bl, bZ, bm, bn, bo, b0 int32
	var b1, b2, bp, bq, br, b3, bi, b4, bs, b5, bt, bu, bv, b6, b7, b8 int32
	var bw, bx, by, bz, b9, bj, ca, bA, cb, bB, bC, bD, cc, cd, ce, bE int32
	var bF, bG, cf, bk, cg, bH, ch, bI, bJ, bK, ci, cj, ck, bL, bM, bN int32
	var cl, bO, cm, bP, bQ, bR, cn, co, bS, bT, bU int32
	bV = m.G0
	c = bV - 64
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i == 64 {
			break
		}
		bW = *(*int32)(unsafe.Add(a, uint32(l1+i)))
		*(*int32)(unsafe.Add(a, uint32(c+i))) = bW
		i = i + 4
		continue
		break
	}
	ae = ab
	af = -16
	ah = ad
	ai = ac
	aj = aa
	ak = Z
	am = ad
	an = ac
	ao = ab
	ap = aa
	aq = Z
	o = ae
	h = af
	ag = ah
	p = ai
	q = aj
	r = ak
	al = am
	s = an
	t = ao
	u = ap
	v = aq
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			cl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))))
			bO = 2
			cm = *(*int32)(unsafe.Add(a, uint32(c+cl<<(uint(bO)%32))))
			bP = o ^ p ^ q + ag + cm
			bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))))
			bR = 32
			cn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))))
			co = *(*int32)(unsafe.Add(a, uint32(c+cn<<(uint(bO)%32))))
			bS = al + (t | (u ^ -1) ^ s) + co + 1352829926
			bT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))))
			bU = 10
			ae = p
			af = h + 1
			ah = r
			ai = int32(int64(bP<<(uint(bQ)%32))+int64(r)) + int32(uint32(bP)>>(uint(bR-bQ)%32))
			aj = base.I32_rotl(o, bU)
			ak = q
			am = v
			an = int32(int64(bS<<(uint(bT)%32))+int64(v)) + int32(uint32(bS)>>(uint(bR-bT)%32))
			ao = s
			ap = base.I32_rotl(t, bU)
			aq = u
			o = ae
			h = af
			ag = ah
			p = ai
			q = aj
			r = ak
			al = am
			s = an
			t = ao
			u = ap
			v = aq
			continue
		}
		break
		break
	}
	ar = o
	as = 16
	au = ag
	av = r
	ax = al
	ay = t
	az = v
	aA = u
	aB = s
	aC = q
	aD = p
	w = ar
	d = as
	at = au
	x = av
	aw = ax
	j = ay
	y = az
	z = aA
	A = aB
	k = aC
	B = aD
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 32 {
			cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
			bk = 2
			cg = *(*int32)(unsafe.Add(a, uint32(c+cf<<(uint(bk)%32))))
			bH = int32(uint32(d)>>(uint(bk)%32)) & 1073741820
			ch = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[53])))
			bI = (A^j)&z ^ j + aw + cg + ch
			bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))))
			bK = 32
			ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
			cj = *(*int32)(unsafe.Add(a, uint32(c+ci<<(uint(bk)%32))))
			ck = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[56])))
			bL = (w^k)&B ^ k + at + cj + ck
			bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
			bN = 10
			ar = B
			as = d + 1
			au = x
			av = k
			ax = y
			ay = A
			az = z
			aA = base.I32_rotl(j, bN)
			aB = int32(int64(bI<<(uint(bJ)%32))+int64(y)) + int32(uint32(bI)>>(uint(bK-bJ)%32))
			aC = base.I32_rotl(w, bN)
			aD = int32(int64(bL<<(uint(bM)%32))+int64(x)) + int32(uint32(bL)>>(uint(bK-bM)%32))
			w = ar
			d = as
			at = au
			x = av
			aw = ax
			j = ay
			y = az
			z = aA
			A = aB
			k = aC
			B = aD
			continue
		}
		break
		break
	}
	aE = w
	aF = 32
	aH = at
	aI = k
	aJ = z
	aK = x
	aM = aw
	aN = A
	aO = j
	aP = B
	aQ = y
	C = aE
	e = aF
	aG = aH
	D = aI
	E = aJ
	F = aK
	aL = aM
	G = aN
	H = aO
	I = aP
	J = aQ
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 48 {
			bz = -1
			b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))))
			bj = 2
			ca = *(*int32)(unsafe.Add(a, uint32(c+b9<<(uint(bj)%32))))
			bA = int32(uint32(e)>>(uint(bj)%32)) & 1073741820
			cb = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[53])))
			bB = G | (H ^ bz) ^ E + aL + ca + cb
			bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))))
			bD = 32
			cc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))))
			cd = *(*int32)(unsafe.Add(a, uint32(c+cc<<(uint(bj)%32))))
			ce = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
			bE = I | (C ^ bz) ^ D + aG + cd + ce
			bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))))
			bG = 10
			aE = I
			aF = e + 1
			aH = F
			aI = base.I32_rotl(C, bG)
			aJ = base.I32_rotl(H, bG)
			aK = D
			aM = J
			aN = int32(int64(bB<<(uint(bC)%32))+int64(J)) + int32(uint32(bB)>>(uint(bD-bC)%32))
			aO = G
			aP = int32(int64(bE<<(uint(bF)%32))+int64(F)) + int32(uint32(bE)>>(uint(bD-bF)%32))
			aQ = E
			C = aE
			e = aF
			aG = aH
			D = aI
			E = aJ
			F = aK
			aL = aM
			G = aN
			H = aO
			I = aP
			J = aQ
			continue
		}
		break
		break
	}
	aR = C
	aS = 48
	aU = aG
	aV = F
	aX = aL
	aY = H
	aZ = J
	a0 = E
	a1 = G
	a2 = D
	a3 = I
	l = aR
	f = aS
	aT = aU
	K = aV
	aW = aX
	L = aY
	N = aZ
	n = a0
	O = a1
	P = a2
	Q = a3
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 64 {
			b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))))
			bi = 2
			b4 = *(*int32)(unsafe.Add(a, uint32(c+b3<<(uint(bi)%32))))
			bs = int32(uint32(f)>>(uint(bi)%32)) & 1073741820
			b5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[53])))
			bt = (L^n)&O ^ n + aW + b4 + b5
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
			bv = 32
			b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
			b7 = *(*int32)(unsafe.Add(a, uint32(c+b6<<(uint(bi)%32))))
			b8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[56])))
			bw = (Q^l)&P ^ l + aT + b7 + b8
			bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))))
			by = 10
			aR = Q
			aS = f + 1
			aU = K
			aV = P
			aX = N
			aY = O
			aZ = n
			a0 = base.I32_rotl(L, by)
			a1 = int32(int64(bt<<(uint(bu)%32))+int64(N)) + int32(uint32(bt)>>(uint(bv-bu)%32))
			a2 = base.I32_rotl(l, by)
			a3 = int32(int64(bw<<(uint(bx)%32))+int64(K)) + int32(uint32(bw)>>(uint(bv-bx)%32))
			l = aR
			f = aS
			aT = aU
			K = aV
			aW = aX
			L = aY
			N = aZ
			n = a0
			O = a1
			P = a2
			Q = a3
			continue
		}
		break
		break
	}
	a4 = l
	a5 = 64
	a7 = aT
	a8 = n
	a9 = O
	ba = K
	bc = aW
	bd = P
	be = L
	bf = Q
	bg = N
	R = a4
	g = a5
	a6 = a7
	S = a8
	T = a9
	U = ba
	bb = bc
	V = bd
	W = be
	X = bf
	Y = bg
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g == 80 {
			break
		}
		bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))))
		bh = 2
		bY = *(*int32)(unsafe.Add(a, uint32(c+bX<<(uint(bh)%32))))
		bl = int32(uint32(g)>>(uint(bh)%32)) & 1073741820
		bZ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[53])))
		bm = W ^ T ^ S + bb + bY + bZ
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))))
		bo = 32
		b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))))
		b1 = *(*int32)(unsafe.Add(a, uint32(c+b0<<(uint(bh)%32))))
		b2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[56])))
		bp = R | (V ^ -1) ^ X + a6 + b1 + b2
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))))
		br = 10
		a4 = X
		a5 = g + 1
		a7 = U
		a8 = base.I32_rotl(W, br)
		a9 = int32(int64(bm<<(uint(bn)%32))+int64(Y)) + int32(uint32(bm)>>(uint(bo-bn)%32))
		ba = V
		bc = Y
		bd = base.I32_rotl(R, br)
		be = T
		bf = int32(int64(bp<<(uint(bq)%32))+int64(U)) + int32(uint32(bp)>>(uint(bo-bq)%32))
		bg = S
		R = a4
		g = a5
		a6 = a7
		S = a8
		T = a9
		U = ba
		bb = bc
		V = bd
		W = be
		X = bf
		Y = bg
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X + ad + W
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a6 + Z + T
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U + aa + bb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + ab + Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + ac + S
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c + 64
	m.StepsLeft = b
	return
}
func Fn5992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, bv, c, D, bw, bx, by, E, am, an, bz, F, u, bA, bB, ao int32
	var bC, bD, bE, ap, aq, v, G, ar, as, bF, bG, bH, H, at, au, bI int32
	var I, J, bJ, bK, av, bL, bM, aw, ax, ay, az, bN, bO, o, bP, bQ int32
	var bR, bS, K, w, bT, bU, bV, L, bW, bX, x, aA, aB, N, p, d int32
	var O, P, aC, bY, aD, aE, aF, Q, aG, aH, aI, aJ, aK, aL, aM, bZ int32
	var aN, aO, b0, aP, aQ, aR, R, aS, aT, aU, aV, aW, aX, b1, b2, b3 int32
	var b4, q, f, b5, b6, b7, k, r, b8, aY, aZ, b9, ca, cb, e, S int32
	var T, U, cc, cd, ce, cf, cg, ch, a0, ci, a1, cj, a2, ck, a3, cl int32
	var a4, a5, a6, a7, a8, cm, a9, cn, ba, co, cp, y, l, s, V, W int32
	var X, j, cq, cr, bb, cs, bc, bd, g, Y, t, h, be, i, ct, cu int32
	var cv, cw, cx, cy, cz, cA, n, cB, bf, Z, cC, bg, aa, cD, bh, ab int32
	var cE, bi, ac, cF, bj, ad, cG, bk, bl, cH, ae, bm, cI, bn, bo, z int32
	var cJ, af, cK, cL, ag, cM, A, cN, bp, B, bq, cO, cP, br, bs, cQ int32
	var C, cR, cS, bt, cT, cU, bu, cV, cW, cX, cY, ah, ai, aj, ak, cZ int32
	var c0 int64
	_, _, _ = cg, co, cX
	al = 0
	bv = m.G0
	c = bv - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == al {
		goto z
	}
	if D != 1 {
		E = D
		goto A
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8512066, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = by
A:
	am = -3
	if uint32(am) < uint32(E+am) {
		goto B
	}
	an = 1
	m.StepsLeft = b - 1
	Fn3420(m, an, 2)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	F = 0
	ah = an
	ai = F
	aj = F
	ak = F
h:
	m.StepsLeft = b - 1
	Fn3421(m, ah, aj, 0, ai, ak)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	j = Fn5181(m, W, l)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if l != 8 {
		goto e
	}
	if V == 0 {
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, _consts[58]))
	if s != cr {
		goto e
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(j)))
	if c0 != 7308057374787985247 {
		goto e
	}
	m.StepsLeft = b - 1
	bb = Fn3039(m, V)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if bb != 0 {
		A = bb
		goto j
	}
e:
	bc = s + 40
	bd = 0
	g = 5381
	Y = bd
	t = bd
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = j + Y
	be = l + t
	if uint32(be) < 8 {
		goto D
	}
	i = 33
	ct = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	g = (((((((g*i+ct)*i+cu)*i+cv)*i+cw)*i+cx)*i+cy)*i+cz)*i + cA
	Y = Y + 8
	t = t + -8
	goto C
E:
	cm = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cn = *(*int32)(unsafe.Add(a, _consts[59]))
	if a9 != 0 {
		goto F
	}
	ba = cn
G:
	m.StepsLeft = b - 1
	co = Fn3473(m, l1, ba)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	y = l1
	l = S
	s = U
	V = cm
	W = T
	goto i
k:
	y = l0 + 16
	l = a5
	s = a6
	V = a7
	W = a8
	goto i
l:
	m.StepsLeft = b - 1
	U = Fn4823(m, e)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if U != 0 {
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	if cd != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	cg = Fn3405(m, cf, ce, 8399538, c)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0&64 != 0 {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto b
	}
	if a0&128 == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = bX + 16
	aA = 8550478
	aB = int32(*(*int8)(unsafe.Add(a, _consts[61])))
	N = aB & 255
	if N != 0 {
		goto K
	}
	f = x
c:
	if f != 0 {
		goto L
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	Fn3435(m, b6, 1, 8487553, b5)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
n:
	if K == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bT&64 != 0 {
		L = K
		goto M
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = bV
M:
	bW = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e = w
	S = bW
	T = L + 16
	goto l
N:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = bS
	goto n
o:
	if v == 0 {
		K = o
		goto n
	}
	if o != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8409095, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
p:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = bO
	goto o
z:
	at = 1
	if D == at {
		goto P
	}
	au = 1
	m.StepsLeft = b - 1
	Fn3420(m, au, au)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	I = 0
	aw = I
	ax = I
	ay = at
	az = I
Q:
	m.StepsLeft = b - 1
	Fn3421(m, ay, az, 0, aw, ax)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
B:
	u = l0 + 48
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bA + -6 {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
	ao = 1
	m.StepsLeft = b - 1
	bC = Fn3453(m, u, c+28, ao)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto T
	}
	ah = 9
	ai = 32
	aj = ao
	ak = u
	goto h
q:
	if E == 1 {
		goto p
	}
	G = l0 + 64
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ar == 6 {
		goto U
	}
	if ar == 1 {
		H = 0
		goto r
	}
	as = 2
	m.StepsLeft = b - 1
	bF = Fn3453(m, G, c+24, as)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto p
	}
	ah = 9
	ai = 5
	aj = as
	ak = G
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap
	v = aq
	goto q
S:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = 0
	aq = bE
	goto s
R:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = bB
	aq = 0
	goto s
T:
	v = 0
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	o = H
	goto o
U:
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	H = bH
	goto r
P:
	J = l0 + 48
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bJ == 6 {
		bK = *(*int32)(unsafe.Add(a, uint32(J)))
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = bK
		goto m
	}
	av = 1
	m.StepsLeft = b - 1
	bL = Fn3453(m, J, c+28, av)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto N
	}
	aw = 4
	ax = J
	ay = 9
	az = av
	goto Q
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+16))
	a5 = bQ
	a6 = bR
	a7 = v
	a8 = o + 16
	goto k
L:
	k = f - x
	m.StepsLeft = b - 1
	r = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aZ = r + 16
	if k == aY {
		goto V
	}
	base.MemoryCopy(m, aZ, x, k)
V:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+k))) = uint8(b9)
	ca = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	e = r
	S = cb - k + -2
	T = f + 2
	goto l
K:
	p = 0
	m.StepsLeft = b - 1
	d = Fn7211(m, x, aB)
	a = m.M
	b = m.StepsLeft
	if d == p {
		q = p
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if O != 0 {
		goto W
	}
	f = d
	goto c
d:
	f = q
	goto c
W:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if P == 0 {
		q = p
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if aC != 0 {
		goto X
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aD = 8
	aE = bY<<(uint(aD)%32) | P
	aF = N<<(uint(aD)%32) | O
	if aE != aF {
		goto Y
	}
	f = d
	goto c
X:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aM == 0 {
		q = p
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if bZ != 0 {
		goto Z
	}
	aN = 8
	aO = 16
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aP = 24
	aQ = aM<<(uint(aN)%32) | P<<(uint(aO)%32) | b0<<(uint(aP)%32)
	aR = O<<(uint(aO)%32) | N<<(uint(aP)%32) | aC<<(uint(aN)%32)
	if aQ != aR {
		goto aa
	}
	f = d
	goto c
Y:
	Q = d
	aG = aE
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = Q + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	aJ = aI & 255
	if aJ == 0 {
		goto ac
	}
	aK = aG<<8&65280 | aJ
	if aK != aF {
		Q = aH
		aG = aK
		goto ab
	}
ac:
	if aI&255 != 0 {
		goto ad
	}
	aL = 0
ae:
	f = aL
	goto c
ad:
	aL = aH
	goto ae
Z:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if b1 == 0 {
		q = p
		goto d
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if b2 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	b3 = Fn7231(m, d, aA)
	a = m.M
	b = m.StepsLeft
	f = b3
	goto c
aa:
	R = d
	aS = aQ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = R + 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(R+3))))
	aV = aU & 255
	if aV == 0 {
		goto ah
	}
	aW = (aS | aV) << 8
	if aW != aR {
		R = aT
		aS = aW
		goto ag
	}
ah:
	if aU&255 != 0 {
		goto ai
	}
	aX = 0
aj:
	f = aX
	goto c
ai:
	aX = aT
	goto aj
af:
	m.StepsLeft = b - 1
	b4 = Fn7232(m, d, aA)
	a = m.M
	b = m.StepsLeft
	q = b4
	goto d
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a2&64 != 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto f
	}
	if a2&128 == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
f:
	a4 = 0
	if l2 == a4 {
		goto E
	}
	a5 = S
	a6 = U
	a7 = a4
	a8 = T
	goto k
J:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
ak:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto f
F:
	ba = a9
	goto G
al:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	bu = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cU + bu
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	cX = Fn3405(m, cW, cV, 8399420, c+bu)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+32)) = B
	bq = 6
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cO&64 != 0 {
		br = bq
		goto am
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cP + 1
	br = 262
am:
	*(*int32)(unsafe.Add(a, uint32(bp)+40)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	*(*int32)(unsafe.Add(a, uint32(bs)+48)) = C
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if cR&64 != 0 {
		bt = bq
		goto an
	}
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cS + 1
	bt = 262
an:
	*(*int32)(unsafe.Add(a, uint32(bs)+56)) = bt
	*(*int32)(unsafe.Add(a, uint32(X+-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(X+-16))) = A
	*(*int32)(unsafe.Add(a, uint32(X+-12))) = s
	goto b
ao:
	if ag == 0 {
		goto al
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ag)))
	A = cM
	goto j
D:
	n = j - t
	switch be {
	default:
		ae = g
	case 1:
		goto ap
	case 2:
		bj = g
		ad = n
		goto t
	case 3:
		goto aq
	case 4:
		bh = g
		ab = n
		goto u
	case 5:
		goto ar
	case 6:
		bf = g
		Z = n
		goto v
	case 7:
		goto as
	}
at:
	bm = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bn = bm + (cI|ae)<<2
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if bo != -1 {
		goto av
	}
	ag = 0
aw:
	goto ao
w:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	ae = bk*33 + cH
	goto at
t:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bk = bj*33 + cG
	bl = ad + 1
	goto w
x:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bj = bi*33 + cF
	ad = ac + 1
	goto t
u:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bi = bh*33 + cE
	ac = ab + 1
	goto x
y:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	bh = bg*33 + cD
	ab = aa + 1
	goto u
v:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	bg = bf*33 + cC
	aa = Z + 1
	goto y
as:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bf = g*33 + cB
	Z = j - t + 1
	goto v
ap:
	bk = g
	bl = n
	goto w
aq:
	bi = g
	ac = n
	goto x
ar:
	bg = g
	aa = n
	goto y
av:
	z = bm + bo
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if cJ != ae|-2147483648 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if af == 0 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if cK != l {
		goto g
	}
	m.StepsLeft = b - 1
	cL = Fn7207(m, af+16, j, l)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		ag = z
		goto aw
	}
g:
	bn = z + 12
	goto au
}
func Fn6186(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aL, b, aM, aN, aO, f, K, aP, aQ, L, aR, N, aS, j, aT, O int32
	var P, aU, aV, aW, Q, g, k, aX, aY, R, aZ, S, T, U, V, l int32
	var a0, a1, W, a2, X, Y, a3, t, Z, a4, a5, u, a6, aa, a7, ab int32
	var ac, ad, a8, a9, ba, bb, bc, bd, be, n, o, bf, bg, v, ae, w int32
	var bh, x, bi, af, bj, ag, p, ah, ai, y, bk, bl, aj, bm, ak, al int32
	var bn, bo, am, z, q, A, an, B, bp, C, bq, ao, br, r, ap, aq int32
	var ar, as, D, bs, bt, at, bu, au, av, aw, bv, bw, bx, by, bz, ax int32
	var bA, E, ay, F, bB, G, bC, az, bD, aA, aB, aC, aD, bE, bF, bG int32
	var bH, s, bI, bJ, aE, bK, H, aF, bL, bM, d, e, bN, bO, i, bP int32
	var bQ, h, bR, aG, aH, aI, aJ, bS, bT, I, J, bU, aK int32
	var bV int64
	_, _, _, _ = aU, a8, bv, bE
	aL = m.G0
	b = aL - 32
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aM == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3419(m)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return
e:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(aO+-16)))
	if f != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	if K == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aQ = *(*int32)(unsafe.Add(a, _consts[60]))
	if aP == aQ {
		goto b
	}
g:
	L = 0
	m.StepsLeft = c - 1
	Fn5351(m, L, 8408976, L)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	N = 12
	m.StepsLeft = c - 1
	Fn5447(m, b+24, N)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	O = 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	P = j + aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = aV
	bV = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = bV
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aW)))
	g = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	k = g + O
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(k) < uint32(aX) {
		S = N
		T = j
		goto h
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+24, k)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = aZ
	T = R
h:
	if g == 0 {
		goto i
	}
	U = 16
	base.MemoryCopy(m, T+S+U, Q+U, g)
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = k
	l = g + 14
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(l) < uint32(a0) {
		X = V
		Y = k
		goto j
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+24, l)
	a = m.M
	c = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = W
	Y = a2
j:
	a3 = 23840
	*(*uint16)(unsafe.Add(a, uint32(X+Y)+16)) = uint16(a3)
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if a5 == 0 {
		goto k
	}
	u = g + 17
	if uint32(u) < uint32(Z) {
		ab = l
		ac = t
		goto l
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+24, u)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = a7
	ac = aa
l:
	ad = ac + ab
	a8 = 0
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(ad)+18)) = uint8(a9)
	ba = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(ad)+16)) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = u
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	m.StepsLeft = c - 1
	Fn5450(m, b+24, 8572150, b+16)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	n = 0
	o = 32
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	if uint32(n) < uint32(bg) {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v != 0 {
		goto o
	}
	x = 4
p:
	m.StepsLeft = c - 1
	Fn5447(m, b+24, x)
	a = m.M
	c = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = af
	p = x
	ah = bj
q:
	*(*int32)(unsafe.Add(a, uint32(ag+ah)+16)) = 175972384
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = p
	y = p + 2
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(y) < uint32(bk) {
		ak = p
		al = ai
		goto r
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+24, y)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = bm
	al = aj
r:
	bn = 2685
	*(*uint16)(unsafe.Add(a, uint32(al+ak)+16)) = uint16(bn)
	H = y
s:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+H)+16)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = H
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(bM) {
		goto t
	}
	J = d
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	bU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bU&64 != 0 {
		goto v
	}
	aK = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK
	goto b
k:
	s = g + 15
	if uint32(s) < uint32(Z) {
		aE = t
		goto x
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+24, s)
	a = m.M
	c = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = bJ
x:
	bK = 10
	*(*uint8)(unsafe.Add(a, uint32(aE+s+15))) = uint8(bK)
	H = s
	goto s
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	m.StepsLeft = c - 1
	Fn5450(m, b+24, 8569928, b)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(am+o)))
	if z == 0 {
		ax = am
		goto y
	}
	q = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		C = q
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = an + q
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(B) < uint32(bp) {
		r = B
		ap = A
		aq = an
		goto A
	}
	C = B
z:
	m.StepsLeft = c - 1
	Fn5447(m, b+24, C)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	br = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	r = C
	ap = ao
	aq = br
A:
	if q == 0 {
		goto B
	}
	ar = 16
	base.MemoryCopy(m, ap+aq+ar, z+ar, q)
B:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = r
	D = r + 3
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(D) < uint32(bs) {
		au = as
		av = r
		goto C
	}
	m.StepsLeft = c - 1
	Fn5447(m, b+24, D)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = at
	av = bu
C:
	aw = au + av
	bv = 0
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(aw)+18)) = uint8(bw)
	bx = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(aw)+16)) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = D
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = bz
y:
	m.StepsLeft = c - 1
	Fn5959(m, b+24, ax+o+8)
	a = m.M
	c = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E != 0 {
		goto D
	}
	G = 3
E:
	m.StepsLeft = c - 1
	Fn5447(m, b+24, G)
	a = m.M
	c = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = G
	aB = bD
	aC = az
F:
	aD = aC + aB
	bE = 0
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(aD)+18)) = uint8(bF)
	bG = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(aD)+16)) = uint16(bG)
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = aA
	n = n + 1
	o = o + 24
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = ae + 4
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(w) < uint32(bh) {
		ag = v
		p = w
		ah = ae
		goto q
	}
	x = w
	goto p
D:
	ay = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = ay + 3
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(F) < uint32(bB) {
		aA = F
		aB = ay
		aC = E
		goto F
	}
	G = F
	goto E
t:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bN&64 != 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	i = Fn5417(m, d, e&-8+24)
	a = m.M
	c = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bQ & -513
	I = i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	J = I
	goto u
c:
	m.StepsLeft = c - 1
	h = Fn5415(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(aG) {
		goto G
	}
	aH = aG
H:
	aI = aH + 1
	if aI == 0 {
		goto I
	}
	aJ = 16
	base.MemoryCopy(m, h+aJ, d+aJ, aI)
I:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bS&64 != 0 {
		I = h
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + -1
	I = h
	goto d
G:
	aH = e
	goto H
v:
	aK = 6
	goto w
}
func Fn6232(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, b, w, x, y, z, d, e, A, B, C, D, E, f, g int32
	var F, G, H, I, J, h, K, L, N, O, P, Q, R, i, S, T int32
	var U, V, W, X, Y, j, Z, aa, ab, ac, ad, ae, af, k, ag, ah int32
	var ai, aj, ak, al, am, l, an, ao, ap, aq, ar, as, at, n, o, au int32
	var av, aw, ax, ay, p, az, aA, aB, aC, aD, aE, aF, q, aG, aH, aI int32
	var aJ, aK, aL, aM, r, aN, aO, aP, aQ, aR, aS, aT, s, aU, aV, aW int32
	var aX, aY, aZ, a0, t, a1, a2 int32
	u = 0
	v = m.G0
	b = v - 336
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, _consts[74]))
	base.MemoryFill(m, b+8, u, int32(328))
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, 8452234, 14, 1)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	m.StepsLeft = c - 1
	e = Fn3526(m, b+8, w, d)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = e
	B = 0
	base.MemoryFill(m, b+8, B, int32(328))
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, 8451923, 24, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	m.StepsLeft = c - 1
	g = Fn3526(m, b+8, e, f)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = g
	G = 0
	base.MemoryFill(m, b+8, G, int32(328))
	H = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, 8451948, 22, 1)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	m.StepsLeft = c - 1
	K = Fn3526(m, b+8, g, h)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = K
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	base.MemoryFill(m, b+8, N, int32(328))
	P = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, 8451853, 15, 1)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	m.StepsLeft = c - 1
	S = Fn3526(m, b+8, O, i)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = S
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[76]))
	base.MemoryFill(m, b+8, U, int32(328))
	W = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, 8451703, 24, 1)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	m.StepsLeft = c - 1
	Z = Fn3526(m, b+8, V, j)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = Z
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[76]))
	base.MemoryFill(m, b+8, ab, int32(328))
	ad = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, 8452012, 15, 1)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	m.StepsLeft = c - 1
	ag = Fn3526(m, b+8, ac, k)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = ag
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[76]))
	base.MemoryFill(m, b+8, ai, int32(328))
	ak = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, 8452214, 19, 1)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	m.StepsLeft = c - 1
	an = Fn3526(m, b+8, aj, l)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = an
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[74]))
	base.MemoryFill(m, b+8, ap, int32(328))
	ar = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, 8452197, 16, 1)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	m.StepsLeft = c - 1
	o = Fn3526(m, b+8, aq, n)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = o
	av = 0
	base.MemoryFill(m, b+8, av, int32(328))
	aw = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, 8451728, 20, 1)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	m.StepsLeft = c - 1
	az = Fn3526(m, b+8, o, p)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = az
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[83]))
	base.MemoryFill(m, b+8, aB, int32(328))
	aD = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, 8451666, 17, 1)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	m.StepsLeft = c - 1
	aG = Fn3526(m, b+8, aC, q)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = aG
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[83]))
	base.MemoryFill(m, b+8, aI, int32(328))
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, 8452219, 14, 1)
	a = m.M
	c = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	m.StepsLeft = c - 1
	aN = Fn3526(m, b+8, aJ, r)
	a = m.M
	c = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = aN
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[83]))
	base.MemoryFill(m, b+8, aP, int32(328))
	aR = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, 8451684, 18, 1)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	m.StepsLeft = c - 1
	aU = Fn3526(m, b+8, aQ, s)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = aU
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[83]))
	base.MemoryFill(m, b+8, aW, int32(328))
	aY = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = c - 1
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, 8452129, 24, 1)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	m.StepsLeft = c - 1
	a1 = Fn3526(m, b+8, aX, t)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		*(*int32)(unsafe.Add(a, _consts[88])) = a1
		m.G0 = b + 336
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
}
func Fn6674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, c, D, E, F, G, H, I, J, k, d, K, L, N, e int32
	var O, P, Q, l, R, n, S, T, U, f, V, W, X, o, Y, p int32
	var Z, q, aa, g, ab, ac, ad, r, ae, s, af, ag, ah, h, ai, aj int32
	var ak, t, al, u, am, an, v, ao, ap, aq, ar, i, as, at, au, av int32
	var aw, ax, w, j, ay int32
	var x, y, z, A int64
	_, _, _, _ = P, W, ac, aj
	B = 0
	C = m.G0
	c = C - 480
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, _consts[89]))
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	F = *(*int32)(unsafe.Add(a, _consts[91]))
	G = *(*int32)(unsafe.Add(a, _consts[92]))
	base.MemoryFill(m, c+152, B, int32(328))
	H = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, 8400559, 19, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 10403264
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = I
	k = 0
	m.StepsLeft = b - 1
	d = Fn3526(m, c+152, k, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	m.StepsLeft = b - 1
	Fn3528(m, d, 4, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 2
	N = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	e = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, 8526575, 12, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = x
	m.StepsLeft = b - 1
	P = Fn3553(m, d, e, c+136, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	n = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	if l&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 4
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
	U = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	f = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, 8526588, 12, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = y
	m.StepsLeft = b - 1
	W = Fn3553(m, d, f, c+112, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	p = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto d
	}
	if o&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 4
	q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = q
	aa = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	g = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, 8531086, 14, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = z
	m.StepsLeft = b - 1
	ac = Fn3553(m, d, g, c+88, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	s = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto e
	}
	if r&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	h = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, 8526312, 12, 1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = A
	m.StepsLeft = b - 1
	aj = Fn3553(m, d, h, c+64, 1, 0, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if t&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	u = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto b
	}
	if t&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
b:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[93])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 3589
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 3590
	v = 11256572
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = v
	base.MemoryCopy(m, v, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[94])) = 3591
	*(*int32)(unsafe.Add(a, _consts[95])) = 3592
	*(*int32)(unsafe.Add(a, _consts[96])) = 3593
	*(*int32)(unsafe.Add(a, _consts[97])) = 40
	*(*int32)(unsafe.Add(a, _consts[98])) = 3594
	base.MemoryFill(m, c+152, an, int32(328))
	ao = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, 8479716, 8, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = 10404480
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = ap
	ar = 0
	m.StepsLeft = b - 1
	i = Fn3526(m, c+152, d, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+252)) = 3590
	*(*int32)(unsafe.Add(a, uint32(i)+248)) = 3589
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[93]))
	base.MemoryFill(m, c+152, at, int32(328))
	av = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, 8467416, 8, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+468)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aw
	m.StepsLeft = b - 1
	j = Fn3526(m, c+152, au, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		*(*int32)(unsafe.Add(a, _consts[100])) = j
		*(*int32)(unsafe.Add(a, uint32(j)+252)) = 3590
		*(*int32)(unsafe.Add(a, uint32(j)+248)) = 3589
		m.G0 = c + 480
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
i:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, c, A, B, C, D, E, e, F, G, H, k, I, J, K int32
	var L, i, N, O, P, Q, R, S, T, j, U, V, W, X, Y, Z int32
	var aa, l, d, ab, ac, ad, f, ae, af, ag, n, ah, o, ai, aj, g int32
	var ak, al, am, p, an, q, ao, r, ap, h, aq, ar, as, s, at, t int32
	var au, av, u int32
	var v, w, x int64
	_, _, _ = af, al, ar
	y = 0
	z = m.G0
	c = z - 464
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, _consts[89]))
	B = *(*int32)(unsafe.Add(a, _consts[90]))
	base.MemoryFill(m, c+136, y, int32(328))
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, 8447825, 7, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = 10405424
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = D
	m.StepsLeft = b - 1
	e = Fn3526(m, c+136, 0, 64)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	m.StepsLeft = b - 1
	Fn3528(m, e, 2, c+48)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[101])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 3661
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 3662
	k = 11256800
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = k
	base.MemoryCopy(m, k, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[102])) = 3663
	*(*int32)(unsafe.Add(a, _consts[103])) = 3664
	*(*int32)(unsafe.Add(a, _consts[104])) = 3665
	*(*int32)(unsafe.Add(a, _consts[105])) = 16
	*(*int32)(unsafe.Add(a, _consts[106])) = 3666
	base.MemoryFill(m, c+136, H, int32(328))
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, 8447814, 10, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = 10406144
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = J
	L = 0
	m.StepsLeft = b - 1
	i = Fn3526(m, c+136, e, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+252)) = 3662
	*(*int32)(unsafe.Add(a, uint32(i)+248)) = 3661
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[101]))
	base.MemoryFill(m, c+136, O, int32(328))
	Q = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, 8447803, 10, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = 10406208
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = R
	T = 0
	m.StepsLeft = b - 1
	j = Fn3526(m, c+136, P, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = 3662
	*(*int32)(unsafe.Add(a, uint32(j)+248)) = 3661
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[89]))
	X = *(*int32)(unsafe.Add(a, _consts[90]))
	base.MemoryFill(m, c+136, V, int32(328))
	Y = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, 8479699, 16, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = 10406272
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = Z
	l = 0
	m.StepsLeft = b - 1
	d = Fn3526(m, c+136, l, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	m.StepsLeft = b - 1
	Fn3528(m, d, 2, c+32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 3
	ad = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	f = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, 8529245, 9, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = v
	m.StepsLeft = b - 1
	af = Fn3553(m, d, f, c+120, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	o = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	if n&128 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	aj = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	g = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, 8519318, 13, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = w
	m.StepsLeft = b - 1
	al = Fn3553(m, d, g, c+96, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if p&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	q = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		goto d
	}
	if p&128 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = r
	ap = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	h = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, 8534090, 9, r)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	x = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = x
	m.StepsLeft = b - 1
	ar = Fn3553(m, d, h, c+72, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if s&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	t = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto b
	}
	if s&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
b:
	av = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 3661
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 3667
	u = 11256912
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = u
	base.MemoryCopy(m, u, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[110])) = 3668
	*(*int32)(unsafe.Add(a, _consts[111])) = 3664
	*(*int32)(unsafe.Add(a, _consts[112])) = 3665
	*(*int32)(unsafe.Add(a, _consts[113])) = 16
	*(*int32)(unsafe.Add(a, _consts[114])) = 3666
	m.G0 = c + 464
	m.StepsLeft = b
	return av
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
g:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6796(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, ai, aj, ak, c, al, am, d, an, ao, e, ap, aq, f, ar, as int32
	var g, at, au, h, av, aw, i, ax, ay, j, az, aA, k, aB, aC, l int32
	var aD, aE, n, aF, aG, o, aH, aI, p, aJ, aK, q, aL, aM, r, aN int32
	var aO, s, aP, aQ, t, aR, aS, u, aT, aU, v, aV, aW, w, aX, aY int32
	var x, aZ, a0, y, a1, a2, z, a3, a4, A, a5, a6, B, a7, a8, C int32
	var a9, ba, D, bb, bc, E, bd, be, F, bf, bg, G, bh, bi, H, bj int32
	var bk, I, bl, bm, J, bn, bo, K, bp, bq, L, br, bs, N, bt, bu int32
	var O, bv, bw, P, bx, by, Q, bz, bA, R, bB, bC, S, bD, bE, T int32
	var bF, bG, U, bH, bI, V, bJ, bK, W, bL, bM, X, bN, bO, Y, bP int32
	var bQ, Z, bR, bS, aa, bT, bU, ab, bV, bW, ac, bX, bY, ad, bZ, b0 int32
	var ae, b1, b2, af, b3, b4, ag, b5, b6 int32
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ah == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	aj = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = aj
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	c = 0
	al = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	Fn6230(m, al, l1, c, c, c)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = 0
	an = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	Fn6230(m, an, l1, d, d, d)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = 0
	ap = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a - 1
	Fn6230(m, ap, l1, e, e, e)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = 0
	ar = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	Fn6230(m, ar, l1, f, f, f)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = 0
	at = *(*int32)(unsafe.Add(b, _consts[78]))
	m.StepsLeft = a - 1
	Fn6230(m, at, l1, g, g, g)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = 0
	av = *(*int32)(unsafe.Add(b, _consts[118]))
	m.StepsLeft = a - 1
	Fn6230(m, av, l1, h, h, h)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = 0
	ax = *(*int32)(unsafe.Add(b, _consts[119]))
	m.StepsLeft = a - 1
	Fn6230(m, ax, l1, i, i, i)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = 0
	az = *(*int32)(unsafe.Add(b, _consts[120]))
	m.StepsLeft = a - 1
	Fn6230(m, az, l1, j, j, j)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = 0
	aB = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	Fn6230(m, aB, l1, k, k, k)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = 0
	aD = *(*int32)(unsafe.Add(b, _consts[121]))
	m.StepsLeft = a - 1
	Fn6230(m, aD, l1, l, l, l)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = 0
	aF = *(*int32)(unsafe.Add(b, _consts[122]))
	m.StepsLeft = a - 1
	Fn6230(m, aF, l1, n, n, n)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = 0
	aH = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a - 1
	Fn6230(m, aH, l1, o, o, o)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = 0
	aJ = *(*int32)(unsafe.Add(b, _consts[124]))
	m.StepsLeft = a - 1
	Fn6230(m, aJ, l1, p, p, p)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	q = 0
	aL = *(*int32)(unsafe.Add(b, _consts[125]))
	m.StepsLeft = a - 1
	Fn6230(m, aL, l1, q, q, q)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = 0
	aN = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn6230(m, aN, l1, r, r, r)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	s = 0
	aP = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	Fn6230(m, aP, l1, s, s, s)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	t = 0
	aR = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	Fn6230(m, aR, l1, t, t, t)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	u = 0
	aT = *(*int32)(unsafe.Add(b, _consts[127]))
	m.StepsLeft = a - 1
	Fn6230(m, aT, l1, u, u, u)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	v = 0
	aV = *(*int32)(unsafe.Add(b, _consts[76]))
	m.StepsLeft = a - 1
	Fn6230(m, aV, l1, v, v, v)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	w = 0
	aX = *(*int32)(unsafe.Add(b, _consts[128]))
	m.StepsLeft = a - 1
	Fn6230(m, aX, l1, w, w, w)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	x = 0
	aZ = *(*int32)(unsafe.Add(b, _consts[129]))
	m.StepsLeft = a - 1
	Fn6230(m, aZ, l1, x, x, x)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	y = 0
	a1 = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a - 1
	Fn6230(m, a1, l1, y, y, y)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = 0
	a3 = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	Fn6230(m, a3, l1, z, z, z)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	A = 0
	a5 = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	Fn6230(m, a5, l1, A, A, A)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	B = 0
	a7 = *(*int32)(unsafe.Add(b, _consts[85]))
	m.StepsLeft = a - 1
	Fn6230(m, a7, l1, B, B, B)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	C = 0
	a9 = *(*int32)(unsafe.Add(b, _consts[131]))
	m.StepsLeft = a - 1
	Fn6230(m, a9, l1, C, C, C)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	D = 0
	bb = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	Fn6230(m, bb, l1, D, D, D)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	E = 0
	bd = *(*int32)(unsafe.Add(b, _consts[132]))
	m.StepsLeft = a - 1
	Fn6230(m, bd, l1, E, E, E)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	F = 0
	bf = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	Fn6230(m, bf, l1, F, F, F)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	G = 0
	bh = *(*int32)(unsafe.Add(b, _consts[134]))
	m.StepsLeft = a - 1
	Fn6230(m, bh, l1, G, G, G)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	H = 0
	bj = *(*int32)(unsafe.Add(b, _consts[135]))
	m.StepsLeft = a - 1
	Fn6230(m, bj, l1, H, H, H)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	I = 0
	bl = *(*int32)(unsafe.Add(b, _consts[136]))
	m.StepsLeft = a - 1
	Fn6230(m, bl, l1, I, I, I)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	J = 0
	bn = *(*int32)(unsafe.Add(b, _consts[137]))
	m.StepsLeft = a - 1
	Fn6230(m, bn, l1, J, J, J)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	K = 0
	bp = *(*int32)(unsafe.Add(b, _consts[138]))
	m.StepsLeft = a - 1
	Fn6230(m, bp, l1, K, K, K)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	L = 0
	br = *(*int32)(unsafe.Add(b, _consts[139]))
	m.StepsLeft = a - 1
	Fn6230(m, br, l1, L, L, L)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	N = 0
	bt = *(*int32)(unsafe.Add(b, _consts[140]))
	m.StepsLeft = a - 1
	Fn6230(m, bt, l1, N, N, N)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	O = 0
	bv = *(*int32)(unsafe.Add(b, _consts[141]))
	m.StepsLeft = a - 1
	Fn6230(m, bv, l1, O, O, O)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	P = 0
	bx = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	Fn6230(m, bx, l1, P, P, P)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Q = 0
	bz = *(*int32)(unsafe.Add(b, _consts[142]))
	m.StepsLeft = a - 1
	Fn6230(m, bz, l1, Q, Q, Q)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	R = 0
	bB = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	Fn6230(m, bB, l1, R, R, R)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	S = 0
	bD = *(*int32)(unsafe.Add(b, _consts[143]))
	m.StepsLeft = a - 1
	Fn6230(m, bD, l1, S, S, S)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	T = 0
	bF = *(*int32)(unsafe.Add(b, _consts[144]))
	m.StepsLeft = a - 1
	Fn6230(m, bF, l1, T, T, T)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	U = 0
	bH = *(*int32)(unsafe.Add(b, _consts[145]))
	m.StepsLeft = a - 1
	Fn6230(m, bH, l1, U, U, U)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	V = 0
	bJ = *(*int32)(unsafe.Add(b, _consts[101]))
	m.StepsLeft = a - 1
	Fn6230(m, bJ, l1, V, V, V)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	W = 0
	bL = *(*int32)(unsafe.Add(b, _consts[107]))
	m.StepsLeft = a - 1
	Fn6230(m, bL, l1, W, W, W)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	X = 0
	bN = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a - 1
	Fn6230(m, bN, l1, X, X, X)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Y = 0
	bP = *(*int32)(unsafe.Add(b, _consts[146]))
	m.StepsLeft = a - 1
	Fn6230(m, bP, l1, Y, Y, Y)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Z = 0
	bR = *(*int32)(unsafe.Add(b, _consts[147]))
	m.StepsLeft = a - 1
	Fn6230(m, bR, l1, Z, Z, Z)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aa = 0
	bT = *(*int32)(unsafe.Add(b, _consts[109]))
	m.StepsLeft = a - 1
	Fn6230(m, bT, l1, aa, aa, aa)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ab = 0
	bV = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	Fn6230(m, bV, l1, ab, ab, ab)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ac = 0
	bX = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	Fn6230(m, bX, l1, ac, ac, ac)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ad = 0
	bZ = *(*int32)(unsafe.Add(b, _consts[148]))
	m.StepsLeft = a - 1
	Fn6230(m, bZ, l1, ad, ad, ad)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ae = 0
	b1 = *(*int32)(unsafe.Add(b, _consts[149]))
	m.StepsLeft = a - 1
	Fn6230(m, b1, l1, ae, ae, ae)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	af = 0
	b3 = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	Fn6230(m, b3, l1, af, af, af)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ag = 0
	b5 = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	Fn6230(m, b5, l1, ag, ag, ag)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn6884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, au, i, f, c9, j, k, l, av, aw, ax, ay, az, aA, da, db int32
	var dc, dd, aB, n, o, aC, aD, aE, aF, aG, aH, aI, p, q, aJ, aK int32
	var aL, aM, aN, aO, r, s, aP, aQ, aR, aS, aT, aU, aV, t, u, aW int32
	var aX, aY, aZ, a0, a1, a2, v, w, a3, a4, a5, a6, a7, a8, x, y int32
	var z, a9, ba, bb, bc, bd, be, A, B, C, bf, bg, bh, bi, bj, bk int32
	var bl, D, E, bm, bn, bo, bp, bq, br, F, G, d, h, e, bs, de int32
	var H, df, bt, I, J, K, bu, bv, bw, bx, by, L, bz, dg, N, O int32
	var bA, bB, bC, bD, bE, bF, P, Q, bG, bH, bI, bJ, bK, bL, R, S int32
	var bM, bN, bO, bP, bQ, bR, T, U, bS, bT, bU, bV, bW, bX, V, W int32
	var bY, bZ, b0, b1, b2, b3, X, Y, b4, b5, b6, b7, b8, b9, Z, aa int32
	var ca, cb, cc, cd, ce, cf, ab, ac, cg, ch, ci, cj, ck, cl, ad, ae int32
	var cm, cn, co, cp, cq, cr, af, ag, cs, ct, cu, cv, cw, cx, ah, ai int32
	var cy, cz, cA, cB, cC, cD, aj, ak, cE, cF, cG, cH, cI, cJ, al, am int32
	var cK, cL, cM, cN, cO, cP, an, ao, cQ, cR, cS, cT, cU, cV, ap, aq int32
	var cW, cX, cY, cZ, c0, c1, c2, ar, as, c3, c4, c5, c6, c7, c8, c int32
	var at int32
	var dh, di, dj, dk, dl, dm, dn, do, dp int64
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g != 8 {
		goto v
	}
	au = 32
	dh = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dh == 5211884408034250572 {
		c = au
		goto a
	}
	i = l1 + 16
	di = *(*int64)(unsafe.Add(b, uint32(i)))
	if di == 8751735916204352883 {
		c = au
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(i)))
	if dj == 8532476796144481633 {
		goto d
	}
	dk = *(*int64)(unsafe.Add(b, uint32(i)))
	if dk != 5642819307433316172 {
		goto w
	}
x:
	c = 72
a:
	*(*int32)(unsafe.Add(b, _consts[150])) = c
	at = 0
e:
	m.StepsLeft = a
	return at
f:
	c = 24
	goto a
g:
	c = 88
	goto a
h:
	c = 64
	goto a
i:
	c = 128
	goto a
j:
	c = 136
	goto a
k:
	c = 144
	goto a
l:
	c = 152
	goto a
m:
	c = 160
	goto a
n:
	c = 168
	goto a
o:
	c = 176
	goto a
p:
	c = 40
	goto a
b:
	bs = 8
	de = *(*int32)(unsafe.Add(b, _consts[31]))
	H = *(*int32)(unsafe.Add(b, uint32(de)+136))
	if l1 == H {
		c = bs
		goto a
	}
	df = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if g != df {
		goto y
	}
	bt = 16
	I = 0
	if g == I {
		L = I
		goto q
	}
	J = l1 + bt
	K = H + bt
	bu = g
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bv != bw {
		goto A
	}
	bx = 1
	by = bu + -1
	if by != 0 {
		J = J + bx
		K = K + bx
		bu = by
		goto z
	}
	L = I
q:
	if L == 0 {
		c = bs
		goto a
	}
y:
	bz = 8
	if g != bz {
		goto B
	}
	do = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if do == 5928236110638960460 {
		c = bz
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(l1+16)))
	if dp == 5783560171632938828 {
		goto h
	}
B:
	if h == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if dg == 1885566325 {
		goto h
	}
C:
	if d == 0 {
		goto D
	}
	N = l1 + 16
	O = 8554709
	bA = 10
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bB != bC {
		goto F
	}
	bD = 1
	bE = bA + -1
	if bE != 0 {
		N = N + bD
		O = O + bD
		bA = bE
		goto E
	}
	bF = 0
G:
	if bF == 0 {
		goto i
	}
D:
	if e == 0 {
		goto H
	}
	P = l1 + 16
	Q = 8554665
	bG = 6
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bH != bI {
		goto J
	}
	bJ = 1
	bK = bG + -1
	if bK != 0 {
		P = P + bJ
		Q = Q + bJ
		bG = bK
		goto I
	}
	bL = 0
K:
	if bL == 0 {
		goto i
	}
H:
	if d == 0 {
		goto L
	}
	R = l1 + 16
	S = 8554199
	bM = 10
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bN != bO {
		goto N
	}
	bP = 1
	bQ = bM + -1
	if bQ != 0 {
		R = R + bP
		S = S + bP
		bM = bQ
		goto M
	}
	bR = 0
O:
	if bR == 0 {
		goto j
	}
L:
	if e == 0 {
		goto P
	}
	T = l1 + 16
	U = 8554119
	bS = 6
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if bT != bU {
		goto R
	}
	bV = 1
	bW = bS + -1
	if bW != 0 {
		T = T + bV
		U = U + bV
		bS = bW
		goto Q
	}
	bX = 0
S:
	if bX == 0 {
		goto j
	}
P:
	if d == 0 {
		goto T
	}
	V = l1 + 16
	W = 8553742
	bY = 10
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bZ != b0 {
		goto V
	}
	b1 = 1
	b2 = bY + -1
	if b2 != 0 {
		V = V + b1
		W = W + b1
		bY = b2
		goto U
	}
	b3 = 0
W:
	if b3 == 0 {
		goto k
	}
T:
	if e == 0 {
		goto X
	}
	X = l1 + 16
	Y = 8553585
	b4 = 6
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if b5 != b6 {
		goto Z
	}
	b7 = 1
	b8 = b4 + -1
	if b8 != 0 {
		X = X + b7
		Y = Y + b7
		b4 = b8
		goto Y
	}
	b9 = 0
aa:
	if b9 == 0 {
		goto k
	}
X:
	if d == 0 {
		goto ab
	}
	Z = l1 + 16
	aa = 8553203
	ca = 10
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if cb != cc {
		goto ad
	}
	cd = 1
	ce = ca + -1
	if ce != 0 {
		Z = Z + cd
		aa = aa + cd
		ca = ce
		goto ac
	}
	cf = 0
ae:
	if cf == 0 {
		goto l
	}
ab:
	if e == 0 {
		goto af
	}
	ab = l1 + 16
	ac = 8553125
	cg = 6
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if ch != ci {
		goto ah
	}
	cj = 1
	ck = cg + -1
	if ck != 0 {
		ab = ab + cj
		ac = ac + cj
		cg = ck
		goto ag
	}
	cl = 0
ai:
	if cl == 0 {
		goto l
	}
af:
	if d == 0 {
		goto aj
	}
	ad = l1 + 16
	ae = 8552681
	cm = 10
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	co = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if cn != co {
		goto al
	}
	cp = 1
	cq = cm + -1
	if cq != 0 {
		ad = ad + cp
		ae = ae + cp
		cm = cq
		goto ak
	}
	cr = 0
am:
	if cr == 0 {
		goto m
	}
aj:
	if e == 0 {
		goto an
	}
	af = l1 + 16
	ag = 8552634
	cs = 6
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if ct != cu {
		goto ap
	}
	cv = 1
	cw = cs + -1
	if cw != 0 {
		af = af + cv
		ag = ag + cv
		cs = cw
		goto ao
	}
	cx = 0
aq:
	if cx == 0 {
		goto m
	}
an:
	if d == 0 {
		goto ar
	}
	ah = l1 + 16
	ai = 8552332
	cy = 10
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if cz != cA {
		goto at
	}
	cB = 1
	cC = cy + -1
	if cC != 0 {
		ah = ah + cB
		ai = ai + cB
		cy = cC
		goto as
	}
	cD = 0
au:
	if cD == 0 {
		goto n
	}
ar:
	if e == 0 {
		goto av
	}
	aj = l1 + 16
	ak = 8552290
	cE = 6
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if cF != cG {
		goto ax
	}
	cH = 1
	cI = cE + -1
	if cI != 0 {
		aj = aj + cH
		ak = ak + cH
		cE = cI
		goto aw
	}
	cJ = 0
ay:
	if cJ == 0 {
		goto n
	}
av:
	if d == 0 {
		goto az
	}
	al = l1 + 16
	am = 8551866
	cK = 10
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if cL != cM {
		goto aB
	}
	cN = 1
	cO = cK + -1
	if cO != 0 {
		al = al + cN
		am = am + cN
		cK = cO
		goto aA
	}
	cP = 0
aC:
	if cP == 0 {
		goto o
	}
az:
	if e == 0 {
		goto aD
	}
	an = l1 + 16
	ao = 8551827
	cQ = 6
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cR != cS {
		goto aF
	}
	cT = 1
	cU = cQ + -1
	if cU != 0 {
		an = an + cT
		ao = ao + cT
		cQ = cU
		goto aE
	}
	cV = 0
aG:
	if cV == 0 {
		goto o
	}
aD:
	if d == 0 {
		goto aH
	}
	ap = l1 + 16
	aq = 8551507
	cW = 10
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if cX != cY {
		goto aJ
	}
	cZ = 1
	c0 = cW + -1
	if c0 != 0 {
		ap = ap + cZ
		aq = aq + cZ
		cW = c0
		goto aI
	}
	c1 = 0
aK:
	if c1 == 0 {
		goto aL
	}
aH:
	c2 = -1
	if e == 0 {
		at = c2
		goto e
	}
	ar = l1 + 16
	as = 8551484
	c3 = 6
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if c4 != c5 {
		goto aN
	}
	c6 = 1
	c7 = c3 + -1
	if c7 != 0 {
		ar = ar + c6
		as = as + c6
		c3 = c7
		goto aM
	}
	c8 = 0
aO:
	if c8 != 0 {
		at = c2
		goto e
	}
aL:
	c = 184
	goto a
c:
	d = F
	h = G
	e = 0
	goto b
aP:
	D = aB
	E = 8529823
	bm = 10
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bn != bo {
		goto aR
	}
	bp = 1
	bq = bm + -1
	if bq != 0 {
		D = D + bp
		E = E + bp
		bm = bq
		goto aQ
	}
	br = 0
aS:
	if br == 0 {
		goto p
	}
	F = 1
	G = f
	goto c
r:
	c = 56
	goto a
aT:
	dn = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dn == 6005344831030120268 {
		goto r
	}
	bl = 0
	F = bl
	G = bl
	goto c
s:
	c = 16
	goto a
aU:
	dm = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dm != 5496996620749197132 {
		goto aT
	}
	goto s
t:
	c = 48
	goto a
aV:
	A = 0
	B = aV
	C = 8523932
	bf = 7
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bg != bh {
		goto aX
	}
	bi = 1
	bj = bf + -1
	if bj != 0 {
		B = B + bi
		C = C + bi
		bf = bj
		goto aW
	}
	bk = A
aY:
	if bk != 0 {
		d = A
		h = f
		e = A
		goto b
	}
	goto t
u:
	c = 0
	goto a
w:
	dl = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if dl != 5643649473072025420 {
		goto aU
	}
	goto u
aZ:
	a2 = l1 + 16
	v = a2
	w = 8446972
	a3 = 3
a0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a4 != a5 {
		goto a1
	}
	a6 = 1
	a7 = a3 + -1
	if a7 != 0 {
		v = v + a6
		w = w + a6
		a3 = a7
		goto a0
	}
	a8 = 0
a2:
	if a8 == 0 {
		goto g
	}
	x = 0
	y = a2
	z = 8436223
	a9 = 3
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ba != bb {
		goto a4
	}
	bc = 1
	bd = a9 + -1
	if bd != 0 {
		y = y + bc
		z = z + bc
		a9 = bd
		goto a3
	}
	be = x
a5:
	if be == 0 {
		goto t
	}
	d = x
	h = f
	e = x
	goto b
a6:
	aV = l1 + 16
	t = aV
	u = 8525642
	aW = 7
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aX != aY {
		goto a8
	}
	aZ = 1
	a0 = aW + -1
	if a0 != 0 {
		t = t + aZ
		u = u + aZ
		aW = a0
		goto a7
	}
	a1 = 0
a9:
	if a1 != 0 {
		goto aV
	}
	goto g
ba:
	aI = l1 + 16
	p = aI
	q = 8450918
	aJ = 6
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aK != aL {
		goto bc
	}
	aM = 1
	aN = aJ + -1
	if aN != 0 {
		p = p + aM
		q = q + aM
		aJ = aN
		goto bb
	}
	aO = 0
bd:
	if aO == 0 {
		goto f
	}
	r = aI
	s = 8470652
	aP = 6
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aQ != aR {
		goto bf
	}
	aS = 1
	aT = aP + -1
	if aT != 0 {
		r = r + aS
		s = s + aS
		aP = aT
		goto be
	}
	aU = 0
bg:
	if aU == 0 {
		goto p
	}
	d = 0
	h = f
	e = 1
	goto b
bh:
	aB = l1 + 16
	n = aB
	o = 8526936
	aC = 10
bi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aD != aE {
		goto bj
	}
	aF = 1
	aG = aC + -1
	if aG != 0 {
		n = n + aF
		o = o + aF
		aC = aG
		goto bi
	}
	aH = 0
bk:
	if aH != 0 {
		goto aP
	}
	goto f
bl:
	da = *(*int32)(unsafe.Add(b, uint32(l1+16)))
	if da == 1852797539 {
		goto x
	}
	db = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if db == 1852990827 {
		goto u
	}
	dc = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if dc == 1818845549 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if dd == 1937204590 {
		goto r
	}
	F = 0
	G = 1
	goto c
d:
	c = 80
	goto a
v:
	f = 0
	switch g + -3 {
	case 0:
		goto aZ
	case 1:
		goto bm
	default:
		d = f
		h = f
		e = f
		goto b
	case 3:
		goto ba
	case 4:
		goto a6
	case 7:
		goto bh
	case 9:
	}
	j = 0
	k = l1 + 16
	l = 8520086
	av = 12
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aw != ax {
		goto bo
	}
	ay = 1
	az = av + -1
	if az != 0 {
		k = k + ay
		l = l + ay
		av = az
		goto bn
	}
	aA = j
bp:
	if aA != 0 {
		d = j
		h = f
		e = j
		goto b
	}
	goto d
bm:
	c9 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if c9 != 1752462689 {
		goto bl
	}
	c = 32
	goto a
bo:
	aA = aw - ax
	goto bp
bj:
	aH = aD - aE
	goto bk
bc:
	aO = aK - aL
	goto bd
bf:
	aU = aQ - aR
	goto bg
a8:
	a1 = aX - aY
	goto a9
a1:
	a8 = a4 - a5
	goto a2
a4:
	be = ba - bb
	goto a5
aX:
	bk = bg - bh
	goto aY
aR:
	br = bn - bo
	goto aS
A:
	L = bv - bw
	goto q
F:
	bF = bB - bC
	goto G
J:
	bL = bH - bI
	goto K
N:
	bR = bN - bO
	goto O
R:
	bX = bT - bU
	goto S
V:
	b3 = bZ - b0
	goto W
Z:
	b9 = b5 - b6
	goto aa
ad:
	cf = cb - cc
	goto ae
ah:
	cl = ch - ci
	goto ai
al:
	cr = cn - co
	goto am
ap:
	cx = ct - cu
	goto aq
at:
	cD = cz - cA
	goto au
ax:
	cJ = cF - cG
	goto ay
aB:
	cP = cL - cM
	goto aC
aF:
	cV = cR - cS
	goto aG
aJ:
	c1 = cX - cY
	goto aK
aN:
	c8 = c4 - c5
	goto aO
}
func Fn6928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, c, R, S, e, a2, f, a3, g, a4, d, q, T, U, r, s int32
	var V, W, X, Y, t, Z, aa, ab, u, J, v, ac, ad, ae, af, i int32
	var w, x, y, ag, ah, ai, z, aj, ak, A, K, B, al, am, an, j int32
	var C, D, E, ao, ap, aq, F, ar, as, G, L, H, at, au, av, k int32
	var aw, ax, ay, az, a5, h, aA, aB, a6, aC, aD, aE, o, a7, I, N int32
	var aF, aG, aH, l, aI, O, aJ, a8, aK, a9, aL, ba, aM, bb, aN, bc int32
	var bd, P, aO int32
	var p, n, aP, be, aQ, bf, bg, aR, aS, Q, aT, aU, aV, aW, aX, aY int64
	var aZ, a0 int64
	a1 = m.G0
	c = a1 - 4128
	m.G0 = c
	R = -1
	if R < l0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	aO = R
h:
	m.G0 = c + 4128
	m.StepsLeft = b
	return aO
g:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	if l2 != 0 {
		goto i
	}
	e = c + 28
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 != 0 {
		goto k
	}
	f = c + 28
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if l3 != 0 {
		goto m
	}
	g = c + 28
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	d = c - ((a2+a3+a4)<<3+15)&-16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		i = S
		goto b
	}
	T = 0
	if q == 1 {
		v = T
		ac = T
		goto o
	}
	U = 0
	r = f + 8
	s = U
	V = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(r+-4)))
	if l0 <= W {
		t = s
		goto q
	}
	X = d + s<<3
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	t = s + Y
q:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if l0 <= Z {
		u = t
		goto r
	}
	aa = d + t<<3
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	u = t + ab
r:
	J = V + 2
	if q&-2 != J {
		r = r + 8
		s = u
		V = J
		goto p
	}
	if q&1 == 0 {
		i = u
		goto b
	}
	v = u
	ac = J
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f+4+ac<<2)))
	if l0 <= ad {
		i = v
		goto b
	}
	ae = d + v<<3
	af = 1
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	i = v + af
b:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		j = i
		goto c
	}
	if w == 1 {
		B = i
		al = 0
		goto s
	}
	x = e + 8
	y = i
	ag = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	if l0 <= ah {
		z = y
		goto u
	}
	ai = d + y<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	z = y + 1
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if l0 <= aj {
		A = z
		goto v
	}
	ak = d + z<<3
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	A = z + 1
v:
	K = ag + 2
	if w&-2 != K {
		x = x + 8
		y = A
		ag = K
		goto t
	}
	if w&1 == 0 {
		j = A
		goto c
	}
	B = A
	al = K
s:
	am = *(*int32)(unsafe.Add(a, uint32(e+4+al<<2)))
	if l0 <= am {
		j = B
		goto c
	}
	an = d + B<<3
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	j = B + 1
c:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C == 0 {
		k = j
		goto d
	}
	if C == 1 {
		H = j
		at = 0
		goto w
	}
	D = g + 8
	E = j
	ao = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	if l0 <= ap {
		F = E
		goto y
	}
	aq = d + E<<3
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	F = E + 1
y:
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if l0 <= ar {
		G = F
		goto z
	}
	as = d + F<<3
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	G = F + 1
z:
	L = ao + 2
	if C&-2 != L {
		D = D + 8
		E = G
		ao = L
		goto x
	}
	if C&1 == 0 {
		k = G
		goto d
	}
	H = G
	at = L
w:
	au = *(*int32)(unsafe.Add(a, uint32(g+4+at<<2)))
	if l0 <= au {
		k = H
		goto d
	}
	av = d + H<<3
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(av))) = au
	k = H + 1
d:
	aw = -1
	if l4 == 0 {
		o = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 999999999 < uint32(ax) {
		goto A
	}
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	if 0 <= p {
		goto B
	}
	o = 0
a:
	m.StepsLeft = b - 1
	a7 = Fn6926(m, d, k, o)
	a = m.M
	b = m.StepsLeft
	if a7 < 0 {
		P = aw
		goto e
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if k == I {
		aN = 0
		goto C
	}
	N = c + 32
	if l3 != 0 {
		goto D
	}
	aF = N
E:
	if l2 != 0 {
		goto F
	}
	aG = N
G:
	if l1 != 0 {
		goto H
	}
	aH = N
I:
	l = d
	aI = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l+6))))
	if O&1 == 0 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aH+aJ<<2))) = a8
K:
	if O&2 == 0 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aG+aK<<2))) = a9
L:
	if O&512 == 0 {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aF+aL<<2))) = ba
M:
	aM = aI + -1
	if aM != 0 {
		l = l + 8
		aI = aM
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = bb
C:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	P = bc + bd + aN
e:
	aO = P
	goto h
i:
	e = l2
	goto j
k:
	f = l1
	goto l
m:
	g = l3
	goto n
A:
	*(*int32)(unsafe.Add(a, _consts[151])) = 28
	P = -1
	goto e
B:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	n = 0
	aP = 1000000000
	az = c + 24
	a5 = m.G0
	h = a5 - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if p|int64(-9223372036854775807-1) != n {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
f:
	m.StepsLeft = b - 1
	Fn7264(m, h, aP, n, p, n)
	a = m.M
	b = m.StepsLeft
	bf = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bg
	m.G0 = h + 48
	aB = 2147483647
	aR = 0
	aS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Q = aR - aS&1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.B2i32(Q^aS != aR)|base.B2i32(a6 != 0) != 0 {
		o = aB
		goto a
	}
	if Q < 0 {
		o = aB
		goto a
	}
	aC = 2147483647
	aT = *(*int64)(unsafe.Add(a, uint32(c)))
	aU = aT + base.I64_extend_i32_u(ax)
	aV = base.I64_div_u_s(aU, int64(1000000))
	aW = 2147483647
	if uint64(aV) < uint64(aW) {
		goto P
	}
	aX = aW
Q:
	aY = 0
	aZ = base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(aT))) + Q
	a0 = aY - aZ&1
	if a0 < aY {
		goto R
	}
	aD = base.I32_wrap_i64(aX)
S:
	if a0^aZ != 0 {
		goto T
	}
	aE = aD
U:
	o = aE
	goto a
N:
	if uint64(p) < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn7266(m, h+16, -1, 9223372036854775807, aP, n)
	a = m.M
	b = m.StepsLeft
	be = *(*int64)(unsafe.Add(a, uint32(h)+16))
	aQ = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if n == aQ {
		goto V
	}
	aA = base.B2i32(uint64(aQ) < uint64(n))
W:
	if aA != 0 {
		goto O
	}
	goto f
V:
	aA = base.B2i32(uint64(be) < uint64(p))
	goto W
P:
	aX = aV
	goto Q
R:
	aD = aC
	goto S
T:
	aE = aC
	goto U
D:
	aF = l3 + 4
	goto E
F:
	aG = l2 + 4
	goto G
H:
	aH = l1 + 4
	goto I
}
func Fn7245(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.M
	var ap, aq, i, j, ar, N, as, at, au, av, aw, n, F, o, O, ax int64
	var ay, az, aA, P, Q, bd, be, R, aB, p, q, aC, aD, aE, S, T int64
	var bf, bg, aF, U, V, aG, r, s, aH, W, X, aI, Y, Z, bh, bi int64
	var bj, bk, w, k, aa, G, ab, v, l, aJ, aK, aL, ac, ad, bl, bm int64
	var ae, H, af, e, f, I, aM, ag, ah, aN, ai, aj, bn, bo, bp, bq int64
	var ak, al, aO, g, x, aP, aQ, aR, aS, y, z, aT, aU, c, d int64
	var br, b, aV, aW, aX, aY, aZ, bs, A, a0, a1, a2, a3, bt, am, J int32
	var t, a4, bu, an, K, ao, u, a5, a6, B, a7, a8, bv, a9, C, h int32
	var ba, bb, L, D, bc, E int32
	_, _, _, _ = bs, bt, bu, bv
	ap = 0
	br = m.G0
	b = br - 112
	m.G0 = b
	aq = 9223372036854775807
	i = l4 & aq
	aV = base.B2i32(l1 == ap)
	j = l2 & aq
	ar = -9223090561878065152
	if j == ap {
		goto m
	}
	aW = base.B2i32(uint64(j+ar) < uint64(ar))
n:
	if aW != 0 {
		goto o
	}
	N = -9223090561878065152
	as = i + N
	if as == N {
		goto p
	}
	aX = base.B2i32(uint64(N) < uint64(as))
q:
	if aX != 0 {
		goto d
	}
o:
	at = 9223090561878065152
	if j == at {
		goto r
	}
	aY = base.B2i32(uint64(j) < uint64(at))
s:
	if aY != 0 {
		goto t
	}
	c = l1
	d = l2 | 140737488355328
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 112
	return
d:
	if i == j {
		goto u
	}
	A = base.B2i32(uint64(j) < uint64(i))
v:
	if A != 0 {
		goto w
	}
	n = l1
x:
	if A != 0 {
		goto y
	}
	F = l2
z:
	o = F & 281474976710655
	if A != 0 {
		goto A
	}
	O = l4
B:
	ax = 48
	a0 = 32767
	a1 = base.I32_wrap_i64(int64(uint64(O)>>(uint(ax)%64))) & a0
	a2 = base.I32_wrap_i64(int64(uint64(F)>>(uint(ax)%64))) & a0
	if a2 != 0 {
		R = n
		t = a2
		aB = o
		goto C
	}
	a3 = b + 96
	bt = base.B2i32(o == 0)
	if o == 0 {
		goto D
	}
	ay = o
E:
	if o == 0 {
		goto F
	}
	az = 0
G:
	am = base.I32_wrap_i64(base.I64_clz(ay) + az)
	J = am + -15
	if J&64 == 0 {
		goto H
	}
	P = 0
	Q = n << (uint(base.I64_extend_i32_u(am+-79)) % 64)
e:
	*(*int64)(unsafe.Add(a, uint32(a3))) = P
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = Q
	bd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	be = *(*int64)(unsafe.Add(a, uint32(b)+96))
	R = be
	t = 16 - am
	aB = bd
C:
	if A != 0 {
		goto I
	}
	p = l3
J:
	q = O & 281474976710655
	if a1 != 0 {
		aF = q
		U = p
		ao = a1
		goto K
	}
	a4 = b + 80
	bu = base.B2i32(q == 0)
	if q == 0 {
		goto L
	}
	aC = q
M:
	if q == 0 {
		goto N
	}
	aD = 0
O:
	an = base.I32_wrap_i64(base.I64_clz(aC) + aD)
	K = an + -15
	if K&64 == 0 {
		goto P
	}
	S = 0
	T = p << (uint(base.I64_extend_i32_u(an+-79)) % 64)
f:
	*(*int64)(unsafe.Add(a, uint32(a4))) = S
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = T
	bf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aF = bf
	U = bg
	ao = 16 - an
K:
	V = 3
	aG = 61
	r = aF<<(uint(V)%64) | int64(uint64(U)>>(uint(aG)%64)) | 2251799813685248
	s = U << (uint(V) % 64)
	if t == ao {
		w = r
		k = s
		goto g
	}
	u = t - ao
	if uint32(u) <= 127 {
		goto Q
	}
	w = 0
	k = 1
g:
	aa = aB<<(uint(V)%64) | int64(uint64(R)>>(uint(aG)%64)) | 2251799813685248
	G = R << 3
	if -1 < l4^l2 {
		goto R
	}
	ab = 0
	if G^k|(aa^w) == ab {
		c = ab
		d = ab
		goto a
	}
	v = G - k
	l = aa - w - base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(k)))
	if 2251799813685247 < uint64(l) {
		e = v
		f = l
		h = t
		goto b
	}
	a8 = b + 32
	bv = base.B2i32(l == 0)
	if l == 0 {
		goto S
	}
	aJ = l
T:
	if l == 0 {
		goto U
	}
	aK = 0
V:
	a9 = base.I32_wrap_i64(base.I64_clz(aJ) | aK)
	C = a9 + -12
	if C&64 == 0 {
		goto W
	}
	ac = 0
	ad = v << (uint(base.I64_extend_i32_u(a9+-76)) % 64)
h:
	*(*int64)(unsafe.Add(a, uint32(a8))) = ac
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = ad
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = bm
	f = bl
	h = t - C
b:
	I = F & int64(-9223372036854775807-1)
	if h < 32767 {
		goto X
	}
	c = 0
	d = I | 9223090561878065152
	goto a
m:
	aW = aV
	goto n
p:
	aX = base.B2i32(l3 != 0)
	goto q
t:
	au = 9223090561878065152
	if i == au {
		goto Y
	}
	aZ = base.B2i32(uint64(i) < uint64(au))
Z:
	if aZ != 0 {
		goto aa
	}
	c = l3
	d = l4 | 140737488355328
	goto a
r:
	aY = aV
	goto s
aa:
	if l1|(j^9223090561878065152) != 0 {
		goto ab
	}
	bs = base.B2i32(l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0)
	if l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0 {
		goto ac
	}
	av = l2
ad:
	if l3^l1|(l4^l2^int64(-9223372036854775807-1)) == 0 {
		goto ae
	}
	aw = l1
af:
	c = aw
	d = av
	goto a
Y:
	aZ = base.B2i32(l3 == 0)
	goto Z
ab:
	if l3|(i^9223090561878065152) == 0 {
		c = l3
		d = l4
		goto a
	}
	if l1|j != 0 {
		goto ag
	}
	if l3|i != 0 {
		c = l3
		d = l4
		goto a
	}
	c = l3 & l1
	d = l4 & l2
	goto a
ac:
	av = 9223231299366420480
	goto ad
ae:
	aw = 0
	goto af
ag:
	if base.B2i32(l3|i == 0) == 0 {
		goto d
	}
	c = l1
	d = l2
	goto a
u:
	A = base.B2i32(uint64(l1) < uint64(l3))
	goto v
w:
	n = l3
	goto x
y:
	F = l4
	goto z
A:
	O = l2
	goto B
D:
	ay = n
	goto E
F:
	az = 64
	goto G
H:
	if J == 0 {
		P = n
		Q = o
		goto e
	}
	aA = base.I64_extend_i32_u(J)
	P = n << (uint(aA) % 64)
	Q = int64(uint64(n)>>(uint(base.I64_extend_i32_u(64-J))%64)) | o<<(uint(aA)%64)
	goto e
I:
	p = l1
	goto J
L:
	aC = p
	goto M
N:
	aD = 64
	goto O
P:
	if K == 0 {
		S = p
		T = q
		goto f
	}
	aE = base.I64_extend_i32_u(K)
	S = p << (uint(aE) % 64)
	T = int64(uint64(p)>>(uint(base.I64_extend_i32_u(64-K))%64)) | q<<(uint(aE)%64)
	goto f
Q:
	a5 = 64
	a6 = b + a5
	B = 128 - u
	if B&a5 == 0 {
		goto ah
	}
	W = 0
	X = s << (uint(base.I64_extend_i32_u(B+-64)) % 64)
i:
	*(*int64)(unsafe.Add(a, uint32(a6))) = W
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = X
	a7 = b + 48
	if u&64 == 0 {
		goto ai
	}
	Y = int64(uint64(r) >> (uint(base.I64_extend_i32_u(u+-64)) % 64))
	Z = 0
j:
	*(*int64)(unsafe.Add(a, uint32(a7))) = Y
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = Z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+64))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	w = bk
	k = bh | base.I64_extend_i32_u(base.B2i32(bi|bj != 0))
	goto g
ah:
	if B == 0 {
		W = s
		X = r
		goto i
	}
	aH = base.I64_extend_i32_u(B)
	W = s << (uint(aH) % 64)
	X = int64(uint64(s)>>(uint(base.I64_extend_i32_u(64-B))%64)) | r<<(uint(aH)%64)
	goto i
ai:
	if u == 0 {
		Y = s
		Z = r
		goto j
	}
	aI = base.I64_extend_i32_u(u)
	Y = r<<(uint(base.I64_extend_i32_u(64-u))%64) | int64(uint64(s)>>(uint(aI)%64))
	Z = int64(uint64(r) >> (uint(aI) % 64))
	goto j
R:
	ae = k + G
	H = w + aa + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(k)))
	if H&4503599627370496 == 0 {
		e = ae
		f = H
		h = t
		goto b
	}
	af = 1
	e = int64(uint64(ae)>>(uint(af)%64)) | H<<63 | k&af
	f = int64(uint64(H) >> (uint(af) % 64))
	h = t + 1
	goto b
S:
	aJ = v
	goto T
U:
	aK = 64
	goto V
W:
	if C == 0 {
		ac = v
		ad = l
		goto h
	}
	aL = base.I64_extend_i32_u(C)
	ac = v << (uint(aL) % 64)
	ad = int64(uint64(v)>>(uint(base.I64_extend_i32_u(64-C))%64)) | l<<(uint(aL)%64)
	goto h
X:
	ba = 0
	if h <= ba {
		goto aj
	}
	ak = e
	al = f
	bc = h
ak:
	aO = 3
	g = int64(uint64(ak)>>(uint(aO)%64)) | al<<61
	x = base.I64_extend_i32_u(bc)<<48 | int64(uint64(al)>>(uint(aO)%64))&281474976710655 | I
	E = base.I32_wrap_i64(ak) & 7
	switch int32(0) {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
		y = g
		z = x
	}
c:
	if E == 0 {
		c = y
		d = z
		goto a
	}
	aT = y
	aU = z
ao:
	c = aT
	d = aU
	goto a
aj:
	bb = b + 16
	L = h + 127
	if L&64 == 0 {
		goto ap
	}
	ag = 0
	ah = e << (uint(base.I64_extend_i32_u(h+63)) % 64)
k:
	*(*int64)(unsafe.Add(a, uint32(bb))) = ag
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = ah
	D = 1 - h
	if D&64 == 0 {
		goto aq
	}
	ai = int64(uint64(f) >> (uint(base.I64_extend_i32_u(D+-64)) % 64))
	aj = 0
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ak = bn | base.I64_extend_i32_u(base.B2i32(bo|bp != 0))
	al = bq
	bc = ba
	goto ak
ap:
	if L == 0 {
		ag = e
		ah = f
		goto k
	}
	aM = base.I64_extend_i32_u(L)
	ag = e << (uint(aM) % 64)
	ah = int64(uint64(e)>>(uint(base.I64_extend_i32_u(64-L))%64)) | f<<(uint(aM)%64)
	goto k
aq:
	if D == 0 {
		ai = e
		aj = f
		goto l
	}
	aN = base.I64_extend_i32_u(D)
	ai = f<<(uint(base.I64_extend_i32_u(64-D))%64) | int64(uint64(e)>>(uint(aN)%64))
	aj = int64(uint64(f) >> (uint(aN) % 64))
	goto l
an:
	aS = g + base.I64_extend_i32_u(base.B2i32(I == 0)&base.B2i32(E != 0))
	y = aS
	z = x + base.I64_extend_i32_u(base.B2i32(uint64(aS) < uint64(g)))
	goto c
am:
	aR = g + base.I64_extend_i32_u(base.B2i32(I != 0)&base.B2i32(E != 0))
	y = aR
	z = x + base.I64_extend_i32_u(base.B2i32(uint64(aR) < uint64(g)))
	goto c
al:
	if E != 4 {
		aP = g + base.I64_extend_i32_u(base.B2i32(4 < uint32(E)))
		y = aP
		z = x + base.I64_extend_i32_u(base.B2i32(uint64(aP) < uint64(g)))
		goto c
	}
	aQ = g + g&1
	aT = aQ
	aU = x + base.I64_extend_i32_u(base.B2i32(uint64(aQ) < uint64(g)))
	goto ao
}
