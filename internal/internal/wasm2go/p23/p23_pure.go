package p23

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p22"
	"unsafe"
)

func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, L, d, N, o, O, P, c, z, g, Q, R, A, S, T, U int32
	var V, h, B, C, p, W, D, f, i, j, e, k, X, Y, Z, E int32
	var aa, ab, ac, q, F, ad, ae, af, G, H, r, s, t, ag, ah, I int32
	var J, u, v, w, x, ai, aj, ak, al, am, K, y, an, ao, ap, aq int32
	var l, ar int64
	_, _, _ = S, ad, am
	n = 0
	L = m.G0
	d = L - 160
	m.G0 = d
	if l4 == n {
		h = n
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if 239 < uint32(N-o) {
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn3574(m, 240)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	z = 262144
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = l
	Q = 60
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 8
	R = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = R
	S = 320
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	base.MemoryFill(m, A, g, int32(152))
	U = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = V<<30&-2147483648 | 262144
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	h = c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if B != 0 {
		goto f
	}
	C = 0
	r = n
	s = C
	t = C
g:
	m.StepsLeft = b - 1
	ag = Fn3474(m, l0, l1, r, t, s)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	I = r
	J = ag
	u = s
	v = t
h:
	w = I
	x = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, v)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if u == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5253(m, u)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	if l4 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+26)))
	if al&4 == 0 {
		goto l
	}
	am = 312
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(K)+8))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[1])) = an
	ao = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ao
	*(*int32)(unsafe.Add(a, _consts[3])) = y
	m.StepsLeft = b - 1
	Fn5416(m, K)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = d + 160
	m.StepsLeft = b
	return J
d:
	*(*int32)(unsafe.Add(a, _consts[1])) = o + 240
	c = o
	z = 0
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	p = Fn5415(m, B<<4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = 0
	f = 0
	i = D
	j = l2 + 32
	e = D
	k = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(X) <= uint32(i) {
		r = f
		s = e
		t = p
		goto g
	}
	m.StepsLeft = b - 1
	Y = Fn205(m, d+8, l2, i, l3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == -1 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E == 0 {
		goto o
	}
	if e != 0 {
		q = e
		F = E
		goto p
	}
	m.StepsLeft = b - 1
	aa = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	q = aa
	F = ac
p:
	m.StepsLeft = b - 1
	ad = Fn5228(m, q, F, d+8)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = f
	H = q
q:
	f = G
	i = i + 1
	j = j + 24
	e = H
	k = k + 16
	goto m
n:
	I = f
	J = -1
	u = e
	v = p
	goto h
o:
	ar = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ar
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k+8))) = af
	G = f + 1
	H = e
	goto q
j:
	m.StepsLeft = b - 1
	Fn5095(m, x)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = w + -1
	x = x + 16
	goto i
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = h
	goto b
}
func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, ag, n, ah, o, ai, z, p, aj, r, h, A, B, C, D int32
	var s, E, F, G, t, H, I, ak, l, d, J, al, i, K, L, N int32
	var am, q, an, O, P, ao, Q, u, v, R, e, j, S, ap, w, aq int32
	var T, x, ar, as, f, U, V, at, au, g, W, X, y, av, Y, aw int32
	var Z, aa, ax, ay, ab, az, aA, aB, aC, aD, aE, ac, aF, aG, ad, k int32
	var ae int64
	af = m.G0
	c = af - 4112
	m.G0 = c
	if l1&3 == 0 {
		h = l1
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ag != 0 {
		goto i
	}
	d = l1 - l1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	J = -4095
	if uint32(J) < uint32(d+J) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 28
	k = 1
c:
	m.G0 = c + 4112
	m.StepsLeft = b
	return k
d:
	d = l - l1
	goto j
b:
	A = h + -5
	B = h + -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	s = B + C
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = s
		goto l
	}
	G = D
	t = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ak != 0 {
		G = I
		t = t + H
		goto m
	}
	l = I
	goto d
i:
	n = l1 + 1
	if n&3 == 0 {
		h = n
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ah == 0 {
		l = n
		goto d
	}
	o = l1 + 2
	if o&3 == 0 {
		h = o
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		l = o
		goto d
	}
	z = 3
	p = l1 + z
	if p&z == 0 {
		h = p
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aj == 0 {
		l = p
		goto d
	}
	r = l1 + 4
	if r&3 != 0 {
		l = r
		goto d
	}
	h = r
	goto b
k:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if al == 47 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto o
	}
	K = d + 1
	if K == 0 {
		goto p
	}
	base.MemoryCopy(m, c+16, l1, K)
p:
	e = d
	j = 0
e:
	if l3 == 2 {
		w = 0
		goto g
	}
	S = 0
	if e == S {
		w = S
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+e+-1))))
	w = base.B2i32(ap == 47)
g:
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	if aq != 0 {
		goto q
	}
	ae = -1
r:
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	T = 0
	m.StepsLeft = b - 1
	x = Fn268(m, c+16, j, e, c+12, c, l3, T, T)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if x != -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 44
	k = 1
	goto c
n:
	v = 1
	R = d + v
	if R == 0 {
		e = d
		j = v
		goto e
	}
	base.MemoryCopy(m, c+16, l1, R)
	e = d
	j = v
	goto e
o:
	L = 1
	N = i + d
	if 4094 < uint32(N+L) {
		goto t
	}
	if i == 0 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, c+16, am, i)
u:
	q = c + 16 + i
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	if an != 47 {
		goto v
	}
	O = 1
	P = d + O
	if P == 0 {
		goto w
	}
	base.MemoryCopy(m, q, l1, P)
w:
	e = N
	j = O
	goto e
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 37
	k = L
	goto c
v:
	ao = 47
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ao)
	Q = 1
	u = d + Q
	if u == 0 {
		goto x
	}
	base.MemoryCopy(m, q+1, l1, u)
x:
	e = u + i
	j = Q
	goto e
q:
	ae = 0
	goto r
s:
	if j|base.B2i32(x != 0) != 0 {
		f = x
		goto y
	}
	as = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(as)
	f = 1
y:
	if w^1|base.B2i32(f == 0) != 0 {
		g = f
		goto h
	}
	U = -1
	V = c + 16 + f
	at = int32(*(*uint8)(unsafe.Add(a, uint32(V+U))))
	if at == 47 {
		g = f
		goto h
	}
	if 4094 < uint32(f) {
		k = U
		goto c
	}
	au = 47
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(au)
	g = f + 1
h:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c+16+g))) = uint8(W)
	if l2 == W {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	y = Fn5415(m, X+1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = aw + 1
	if Z == 0 {
		goto A
	}
	base.MemoryCopy(m, y, Y, Z)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	m.StepsLeft = b - 1
	aa = Fn5417(m, Y, g+1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = ay + 1
	if ab == 0 {
		goto B
	}
	base.MemoryCopy(m, aa, c+16, ab)
B:
	m.StepsLeft = b - 1
	az = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5416(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
		*(*int32)(unsafe.Add(a, uint32(l0))) = y
		k = 1
		goto c
	}
a:
	m.StepsLeft = b
	return 0
f:
	k = 0
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ac = Fn5417(m, aE, g+1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = aG + 1
	if ad == 0 {
		goto f
	}
	base.MemoryCopy(m, ac, c+16, ad)
	goto f
C:
	m.StepsLeft = b - 1
	Fn5416(m, y)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn300(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, c, au, av, aw, G, v, w, x, y, ax, e, ay, p, az, q int32
	var aA, H, r, aB, z, f, I, J, K, L, A, N, O, P, B, Q int32
	var R, aC, j, g, k, aD, S, T, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var d, U, V, W, aM, l, aN, s, aO, t, aP, X, u, aQ, C, h int32
	var Y, Z, aa, ab, D, ac, ad, ae, E, af, ag, aR, n, ah, i, o int32
	var aS, ai, aj, aT, aU, aV, aW, aX, aY, ak, al, aZ, F, am, an, ao int32
	var a0, ap, a1, a2, a3, a4, a5, a6, a7, a8, a9, aq, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, ar, bm, as, bn, bo int32
	_, _, _, _ = a3, a7, be, bj
	at = m.G0
	c = at - 48
	m.G0 = c
	if l1 != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	if au == 0 {
		goto f
	}
k:
	m.StepsLeft = b - 1
	av = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if G == 0 {
		goto l
	}
	v = 0
	w = v
	x = G
	y = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x <= w {
		F = x
		am = v
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[7]))
	e = *(*int32)(unsafe.Add(a, uint32(ax+y)))
	if e&3 == 0 {
		f = e
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ay != 0 {
		goto n
	}
	g = e - e
o:
	m.StepsLeft = b - 1
	k = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	S = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	T = k + 16
	if g == S {
		goto p
	}
	base.MemoryCopy(m, T, e, g)
p:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(T+g))) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aG = Fn5240(m, aF, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
q:
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	w = w + 1
	x = aK
	y = y + 4
	goto m
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	if l1 == 0 {
		goto i
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if a9 != 7 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ba + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+196))
	m.StepsLeft = b - 1
	be = Fn5226(m, bb, bd, c+32)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+200))
	m.StepsLeft = b - 1
	bj = Fn5226(m, bg, bi, c+16)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if bl == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn5094(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
	ap = 11252608
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+196))
	m.StepsLeft = b - 1
	a3 = Fn5226(m, ap, a2, c+32)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+200))
	m.StepsLeft = b - 1
	a7 = Fn5226(m, ap, a6, c+16)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	goto g
h:
	if F != 0 {
		goto r
	}
	an = am
	goto j
l:
	if l0 == 0 {
		goto s
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aL != 0 {
		goto t
	}
	an = 0
	goto j
c:
	g = j - e
	goto o
b:
	I = f + -5
	J = f + -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	A = J + K
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = A
		goto u
	}
	P = L
	B = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aC != 0 {
		P = R
		B = B + Q
		goto v
	}
	j = R
	goto c
n:
	p = e + 1
	if p&3 == 0 {
		f = p
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if az == 0 {
		j = p
		goto c
	}
	q = e + 2
	if q&3 == 0 {
		f = q
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aA == 0 {
		j = q
		goto c
	}
	H = 3
	r = e + H
	if r&H == 0 {
		f = r
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aB == 0 {
		j = r
		goto c
	}
	z = e + 4
	if z&3 != 0 {
		j = z
		goto c
	}
	f = z
	goto b
t:
	d = l0
	U = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 43
	m.StepsLeft = b - 1
	W = Fn7212(m, d, V)
	a = m.M
	b = m.StepsLeft
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aM == V {
		goto x
	}
	l = 0
y:
	if l == 0 {
		goto z
	}
	i = l - d
A:
	m.StepsLeft = b - 1
	o = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aj = o + 16
	if i == ai {
		goto B
	}
	base.MemoryCopy(m, aj, d, i)
B:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+i))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aV = Fn5240(m, aU, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
C:
	ak = 1
	al = U + ak
	if l != 0 {
		d = l + ak
		U = al
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	F = aZ
	am = al
	goto h
z:
	if d&3 == 0 {
		h = d
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aN != 0 {
		goto D
	}
	ah = d - d
E:
	i = ah
	goto A
x:
	l = W
	goto y
e:
	ah = n - d
	goto E
d:
	Y = h + -5
	Z = h + -4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	D = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = D
		goto F
	}
	ae = ab
	E = D
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aR != 0 {
		ae = ag
		E = E + af
		goto G
	}
	n = ag
	goto e
D:
	s = d + 1
	if s&3 == 0 {
		h = s
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aO == 0 {
		n = s
		goto e
	}
	t = d + 2
	if t&3 == 0 {
		h = t
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aP == 0 {
		n = t
		goto e
	}
	X = 3
	u = d + X
	if u&X == 0 {
		h = u
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aQ == 0 {
		n = u
		goto e
	}
	C = d + 4
	if C&3 != 0 {
		n = C
		goto e
	}
	h = C
	goto d
}
func Fn402(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, c, Z, y, aa, z, ab, ac, ad, A, ae, B, af, C, D int32
	var ag, ah, i, ai, aj, g, q, ak, E, al, F, f, G, am, an, ao int32
	var ap, H, j, h, aq, ar, as, I, at, J, au, K, L, k, av, aw int32
	var l, ax, N, ay, az, aA, e, O, aB, aC, r, s, aD, P, t, Q int32
	var n, o, aE, R, aF, aG, S, u, T, v, w, aH, U, aI, aJ, aK int32
	var aL, x, aM, aN, p, aO, aP, aQ, V, aR, aS, aT, W, aU, aV, aW int32
	var X int32
	_, _, _ = az, aB, aJ
	Y = m.G0
	d = Y - 48
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn5199(m, c, y, 80, y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if z == 0 {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ab != 2 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+z)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = c
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ae&1 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if B == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	C = *(*int32)(unsafe.Add(a, uint32(af+B)))
	if C == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D != 0 {
		i = D
		goto h
	}
o:
	m.StepsLeft = b - 1
	ag = Fn3464(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
h:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	g = aj
	q = ai * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto q
	}
	X = 0
r:
	m.G0 = d + 48
	m.StepsLeft = b
	return X
a:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = c
	goto n
g:
	i = l0 + 128
	goto h
c:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5251(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aS&128 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if W == 0 {
		goto i
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aU != 2 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+W)))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = 0
t:
	X = -1
	goto r
u:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = H + p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A + p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + p
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8433699, d+p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
v:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	x = 16
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H + x
	*(*int32)(unsafe.Add(a, uint32(d))) = A + x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aL + x
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8433699, d)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if ak == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if al&64 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+56)))
	if F == G {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[10])))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	m.StepsLeft = b - 1
	Fn5353(m, 8432157, d+32)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
b:
	g = g + 24
	q = q + -24
	goto p
w:
	H = *(*int32)(unsafe.Add(a, uint32(g+20)))
	j = f + 32
	if F != 4 {
		goto x
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+48))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aq&4 == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(ar) <= uint32(h) {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = as + h<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if at != 0 {
		l = I
		goto k
	}
j:
	l = 0
k:
	if l != 0 {
		goto v
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if ax == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
z:
	m.StepsLeft = b - 1
	az = Fn5239(m, c, h, j)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
x:
	e = *(*int32)(unsafe.Add(a, uint32(f)+48))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O != 0 {
		r = O
		goto A
	}
	m.StepsLeft = b - 1
	aB = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = aC
A:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(s+(aD|r)<<2)))
	if P == -1 {
		goto l
	}
	t = s + P
	Q = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if Q == e {
		v = t
		goto m
	}
	n = t
	o = Q
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aE != r {
		goto e
	}
	if o == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != aF {
		goto e
	}
	m.StepsLeft = b - 1
	aG = Fn7207(m, o+16, e+16, R)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		v = n
		goto m
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S == -1 {
		goto l
	}
	u = s + S
	T = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if T != e {
		n = u
		o = T
		goto B
	}
	v = u
m:
	w = v
C:
	if w != 0 {
		goto u
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if aH == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
D:
	m.StepsLeft = b - 1
	aJ = Fn5228(m, c, e, j)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
y:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = J + (au|h)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto j
	}
	k = J + L
	av = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if av != h {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aw == 0 {
		l = k
		goto k
	}
F:
	K = k + 12
	goto E
l:
	w = 0
	goto C
s:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 0
	goto t
}
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, X, f, G, g, Y, h, Z, H, aa, I, J, K, ab, ac, L int32
	var e, i, ad, j, k, N, l, ae, n, af, O, ag, P, Q, R, ah int32
	var ai, aj, ak, al, o, am, p, an, q, ao, ap, r, S, aq, ar, as int32
	var at, s, au, t, av, u, aw, ax, v, T, ay, az, w, aA, x, aB int32
	var y, aC, aD, z, U, aE, aF, c, aG, A, aH, B, aI, aJ, V, C int32
	var aK, aL, aM, aN, D, aO, E, aP, aQ, W, F, aR, aS int32
	d = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(X) <= uint32(d) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto d
	}
	h = 2
e:
	m.StepsLeft = b - 1
	Fn5447(m, l0, h)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = H
	J = h
	K = aa
f:
	ab = 23331
	*(*uint16)(unsafe.Add(a, uint32(I+K)+16)) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = J
	L = *(*int32)(unsafe.Add(a, uint32(l1+12+d<<2)))
	e = 0
	i = L + 12
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(ad) <= uint32(e) {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if e == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto j
	}
	n = 2
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = O
	Q = n
	R = ag
l:
	ah = 8236
	*(*uint16)(unsafe.Add(a, uint32(P+R)+16)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = Q
i:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	Fn464(m, l0, aj, l2)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if al == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto n
	}
	q = 1
o:
	m.StepsLeft = b - 1
	Fn5447(m, l0, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = q
	S = ap
p:
	aq = 40
	*(*uint8)(unsafe.Add(a, uint32(S+r+15))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = r
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn451(m, l0, as, 0, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s != 0 {
		goto q
	}
	u = 1
r:
	m.StepsLeft = b - 1
	Fn5447(m, l0, u)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = u
	T = ax
s:
	ay = 41
	*(*uint8)(unsafe.Add(a, uint32(T+v+15))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = v
m:
	e = e + 1
	i = i + 4
	goto g
c:
	m.StepsLeft = b
	return
d:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = G + 2
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(Y) {
		I = f
		J = g
		K = G
		goto f
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto t
	}
	y = 1
u:
	m.StepsLeft = b - 1
	Fn5447(m, l0, y)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = y
	U = aD
v:
	aE = 93
	*(*uint8)(unsafe.Add(a, uint32(U+z+15))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = z
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == 0 {
		goto w
	}
	if c != 0 {
		goto x
	}
	B = 1
y:
	m.StepsLeft = b - 1
	Fn5447(m, l0, B)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = aJ
	C = B
z:
	aK = 10
	*(*uint8)(unsafe.Add(a, uint32(V+C+15))) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = C
	m.StepsLeft = b - 1
	Fn456(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
A:
	d = d + 1
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = N + 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(ae) {
		P = k
		Q = l
		R = N
		goto l
	}
	n = l
	goto k
n:
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(an) {
		r = p
		S = o
		goto p
	}
	q = p
	goto o
q:
	au = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(t) < uint32(av) {
		v = t
		T = s
		goto s
	}
	u = t
	goto r
t:
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(aB) {
		z = x
		U = w
		goto v
	}
	y = x
	goto u
w:
	if c != 0 {
		goto B
	}
	E = 1
C:
	m.StepsLeft = b - 1
	Fn5447(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = aQ
	F = E
D:
	aR = 32
	*(*uint8)(unsafe.Add(a, uint32(W+F+15))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = F
	goto A
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aG + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(aH) {
		V = c
		C = A
		goto z
	}
	B = A
	goto y
B:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = aN + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(aO) {
		W = c
		F = D
		goto D
	}
	E = D
	goto C
}
func Fn531(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, v, ao, d, L, w, ap, aq, ar, as, c, N, at, o, au, p int32
	var av, O, q, aw, x, f, P, Q, R, S, y, T, U, V, z, W int32
	var X, ax, j, A, Y, ay, k, az, r, B, aA, Z, aa, C, s, l int32
	var D, ab, g, E, aB, aC, ac, F, ad, aD, h, i, e, G, ae, af int32
	var aE, H, aF, ag, I, ah, aG, aH, ai, t, aj, ak, aI, aJ, J int32
	var K, al, am, u, an int64
	n = l0
	v = l4
	ao = m.G0
	d = ao - 32
	m.G0 = d
	L = 318
	if l3 < L {
		goto g
	}
	w = L
h:
	if n != 70 {
		goto i
	}
	m.StepsLeft = a - 1
	ap = Fn532(m, l1, w, d+28, l5, 1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto j
	}
	c = ap
k:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 25 < uint32(base.I32_extend8_s(N|32)+-97) {
		goto l
	}
	if c&3 == 0 {
		f = c
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if at != 0 {
		goto m
	}
	A = c - c
n:
	*(*int32)(unsafe.Add(b, uint32(l7))) = A
	Y = A + 1
	if Y == 0 {
		goto o
	}
	base.MemoryCopy(m, l6, c, Y)
o:
	ay = 0
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(ay)
p:
	m.StepsLeft = a - 1
	Fn7239(m, c)
	b = m.M
	a = m.StepsLeft
	m.G0 = d + 32
	m.StepsLeft = a
	return l6
g:
	w = l3
	goto h
i:
	m.StepsLeft = a - 1
	ar = Fn532(m, l1, w+1, d+28, l5, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		c = ar
		goto k
	}
j:
	m.StepsLeft = a
	return 0
l:
	if n != 70 {
		goto q
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if 0 < k {
		goto r
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto s
	}
	if l3 < 1 {
		h = l6
		i = c
		goto a
	}
s:
	az = 48
	*(*uint8)(unsafe.Add(b, uint32(l6))) = uint8(az)
	if l3 < 1 {
		goto t
	}
	*(*uint8)(unsafe.Add(b, uint32(l6)+1)) = uint8(v)
	r = l6 + 2
	B = k
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto v
	}
	aA = 48
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(aA)
	Z = 1
	r = r + Z
	B = B + Z
	goto u
c:
	A = j - c
	goto n
b:
	P = f + -5
	Q = f + -4
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 4
	S = P + R
	y = Q + R
	T = *(*int32)(unsafe.Add(b, uint32(y)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = y
		goto w
	}
	V = S
	z = y
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = 1
	X = V + W
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if ax != 0 {
		V = X
		z = z + W
		goto x
	}
	j = X
	goto c
m:
	o = c + 1
	if o&3 == 0 {
		f = o
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if au == 0 {
		j = o
		goto c
	}
	p = c + 2
	if p&3 == 0 {
		f = p
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if av == 0 {
		j = p
		goto c
	}
	O = 3
	q = c + O
	if q&O == 0 {
		f = q
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aw == 0 {
		j = q
		goto c
	}
	x = c + 4
	if x&3 != 0 {
		j = x
		goto c
	}
	f = x
	goto b
a:
	e = h
	G = i
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ae == 0 {
		goto z
	}
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(ae)
	af = 1
	e = e + af
	G = G + af
	goto y
q:
	*(*uint8)(unsafe.Add(b, uint32(l6))) = uint8(N)
	ad = c + 1
	if l2 != 0 {
		goto e
	}
	if 1 <= l3 {
		goto e
	}
	h = l6 + 1
	i = ad
	goto a
d:
	h = F
	i = c
	goto a
v:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = 1
	F = r
	goto d
r:
	aa = k + -319
	if uint32(k) < uint32(aa) {
		goto A
	}
	C = aa
B:
	s = l6
	l = c
	D = k - C
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = D + -1
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = ab
	if 0 < D {
		goto D
	}
	g = s
	E = C
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E < 1 {
		goto F
	}
	aB = 48
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(aB)
	g = g + 1
	E = E + -1
	goto E
t:
	if l2 == 0 {
		F = l6 + 1
		goto d
	}
	*(*uint8)(unsafe.Add(b, uint32(l6)+1)) = uint8(v)
	F = l6 + 2
	goto d
A:
	C = 0
	goto B
D:
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aC)
	ac = 1
	s = s + ac
	l = l + ac
	D = ab
	goto C
F:
	if l2 != 0 {
		goto G
	}
	if l3 < 1 {
		h = g
		i = l
		goto a
	}
G:
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(v)
	h = g + 1
	i = l
	goto a
e:
	aD = 46
	*(*uint8)(unsafe.Add(b, uint32(l6)+1)) = uint8(aD)
	h = l6 + 2
	i = ad
	goto a
z:
	if n != 70 {
		goto H
	}
	J = e
f:
	*(*int32)(unsafe.Add(b, uint32(l7))) = J - l6
	goto p
H:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(n)
	aE = *(*int32)(unsafe.Add(b, uint32(d)+28))
	H = aE + -1
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = H
	if H == 0 {
		goto I
	}
	K = base.I64_extend_i32_s(H)
	al = 63
	am = K >> (uint(al) % 64)
	aF = base.I32_wrap_i64(int64(uint64(K) >> (uint(al) % 64)))
	*(*uint8)(unsafe.Add(b, uint32(d+11))) = uint8(aF)
	ag = 0
	u = K ^ am - am
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = ag + -1
	ah = I + (d + 28)
	an = base.I64_div_u_s(u, int64(10))
	aG = base.I32_wrap_i64(an*246+u) + 48
	*(*uint8)(unsafe.Add(b, uint32(ah))) = uint8(aG)
	if 9 < uint64(u) {
		ag = I
		u = an
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(d+12))) = 0 - I
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(d)+11)))
	if aH != 0 {
		goto K
	}
	ai = 43
L:
	*(*uint8)(unsafe.Add(b, uint32(e)+1)) = uint8(ai)
	t = 2
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = aj + -1
	ak = e + t
	if aj == 0 {
		J = ak
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(ah+t+-2))))
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(aI)
	t = t + 1
	goto M
I:
	aJ = 12331
	*(*uint16)(unsafe.Add(b, uint32(e)+1)) = uint16(aJ)
	J = e + 3
	goto f
K:
	ai = 45
	goto L
}
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, u, c, h, K, o, i, v, w, x, j, y, p, z, q, d int32
	var L, N, O, A, r, k, P, s, e, Q, B, R, S, l, T, U int32
	var n, V, C, t, W, X, Y, D, Z, aa, E int32
	var F, g, f, ab, ac, ad, G, ae, H, I, af int64
	J = m.G0
	u = 48
	c = J - u
	m.G0 = c
	base.MemoryFill(m, c, int32(0), u)
	m.StepsLeft = b - 1
	h = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	o = l0 + l1 + -1
	if l1 == 0 {
		p = l0
		z = o
		goto f
	}
	i = l0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(w&255 == 32)|base.B2i32(uint32(base.I32_extend8_s(w)+-9) < 5) != v {
		goto h
	}
	if uint32(i) < uint32(o) {
		i = i + v
		goto g
	}
h:
	x = i + 0
	j = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(x) {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(y&255 == 32)|base.B2i32(uint32(base.I32_extend8_s(y)+-9) < 5) != 0 {
		j = j + -1
		goto i
	}
j:
	p = x
	z = j + 0
f:
	q = z - p
	if -1 < q {
		goto k
	}
	m.StepsLeft = b - 1
	d = Fn643(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	m.StepsLeft = b - 1
	Fn787(m, c, 518, 8471929)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
m:
	A = -9999999
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = A
	g = -9999999
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+212)) = 0
	E = d
n:
	m.G0 = c + 48
	m.StepsLeft = b
	return E
a:
	m.StepsLeft = b
	return 0
k:
	r = q + 37
	m.StepsLeft = b - 1
	k = Fn5415(m, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	if r == 0 {
		goto o
	}
	base.MemoryFill(m, k, int32(0), r)
o:
	s = q + 1
	if s == 0 {
		goto p
	}
	base.MemoryCopy(m, k, p, s)
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k + s + 36
	m.StepsLeft = b - 1
	e = Fn643(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	f = -9999999
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(e))) = f
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f
	B = -9999999
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(e)+212)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	R = Fn788(m, c, l4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 257 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if T == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l)+24))
	ac = *(*int64)(unsafe.Add(a, uint32(l)+32))
	ad = *(*int64)(unsafe.Add(a, uint32(l)+40))
	G = 60
	if base.B2i32(uint64(ab) < 24)&base.B2i32(uint64(ac) < uint64(G))&base.B2i32(uint64(ad) < uint64(G)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn789(m, c, 258, 8499077)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if V == 0 {
		goto c
	}
	ae = *(*int64)(unsafe.Add(a, uint32(n)))
	H = *(*int64)(unsafe.Add(a, uint32(n)+8))
	I = *(*int64)(unsafe.Add(a, uint32(n)+16))
	C = 0
	if uint64(H+-13) < 18446744073709551604 {
		t = C
		goto d
	}
	if I < 1 {
		t = C
		goto d
	}
	m.StepsLeft = b - 1
	af = Fn599(m, ae, H)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(I <= af)
d:
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn789(m, c, 259, 8499049)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5416(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l2 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
e:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	E = aa
	goto n
l:
	m.StepsLeft = b - 1
	Fn653(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto m
r:
	m.StepsLeft = b - 1
	Fn653(m, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn997(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, r, b, s, t, u, v, w, x, y, i, z, A, B, C, D int32
	var E, F, e, j, h, G, H, I, J, K, L, N, O, P, Q, f int32
	var R, S, T, k, U, V, W, X, Y, Z, g, aa, ab, l, n, ac int32
	var ad, ae, o, p, af, ag, ah, ai, aj, ak, q, al, am, an, ao, ap int32
	var aq, ar, as int32
	_, _ = y, ar
	d = 0
	r = m.G0
	b = r - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b + 96
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 108
	m.StepsLeft = c - 1
	v = Fn3459(m, 2, s, 8462878, b+48)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = 0
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 100
	m.StepsLeft = c - 1
	A = Fn3459(m, 2, x, 8462892, b+16)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 88
	m.StepsLeft = c - 1
	D = Fn3459(m, 2, C, 8462868, b)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5353(m, 8413390, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(e+-24))) = j
	h = e + -32
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == j {
		goto f
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8192, 8511892, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	N = Fn995(m, h, J, K, L, b+96)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	goto b
a:
	m.StepsLeft = c
	return
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m.StepsLeft = c - 1
	ar = Fn996(m, h, ap, aq)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	f = Q + -8
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if R != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = c - 1
	Fn908(m, S)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(U+-8)))
	if V != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = c - 1
	Fn908(m, W)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = c - 1
	g = Fn643(m)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, g, ab, int32(224))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		o = l
		goto h
	}
	m.StepsLeft = c - 1
	ac = Fn5425(m, n)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	o = ae
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)+64))
	if p == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = p
i:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(e+-28))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(Z+-16)))
	m.StepsLeft = c - 1
	aj = Fn649(m, ai)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+-16))) = aj
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(al+-8)))
	m.StepsLeft = c - 1
	an = Fn646(m, am)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+-20))) = an
	goto d
}
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, z, A, s, B, C, o, D, E, F, t, p, d, U, q int32
	var G, H, I, V, u, g, h, W, v, w, X, J, i, K, Y, L int32
	var x, e, f, j, k, N, Z, r, O, l, aa, n, y, ab, ac, ad int32
	var P, ae, af, Q, ag int32
	var R, S int64
	T = m.G0
	c = T - 48
	m.G0 = c
	z = 31
	A = l0 >> (uint(z) % 32)
	s = l0 ^ A - A
	B = int32(uint32(l0) >> (uint(z) % 32))
	if l1 <= -1 {
		goto h
	}
	t = s
	p = B
c:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	m.StepsLeft = b - 1
	d = Fn5314(m, 0, 8397432, c+32)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l4 == 0 {
		H = q
		goto i
	}
	G = base.I32_div_u_s(q+-1, int32(3))
	R = base.I64_extend_i32_u(G)*base.I64_extend_i32_u(l5) + base.I64_extend_i32_u(q)
	if 4294967296 <= uint64(R) {
		goto j
	}
	H = base.I32_wrap_i64(R)
i:
	I = H + p
	V = base.B2i32(l1 < 1)
	if l1 < 1 {
		g = I
		goto d
	}
	u = I + l1
	if l2 == 0 {
		g = u
		goto d
	}
	S = base.I64_extend_i32_u(u) + base.I64_extend_i32_u(l3)
	if 4294967296 <= uint64(S) {
		goto k
	}
	g = base.I32_wrap_i64(S)
d:
	m.StepsLeft = b - 1
	h = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	w = h + g
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V == v {
		goto l
	}
	x = w + 15
e:
	e = x
	f = X + 15
	j = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = e + k
	if f+k < 16 {
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+f+k))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(Z)
	r = k + -1
	if l4 == 0 {
		k = r
		goto m
	}
	O = e + r
	l = j + 1
	aa = base.I32_rem_u_s(l, int32(3))
	n = f + r
	if n == 15 {
		e = O
		f = n
		j = l
		goto b
	}
	if aa != 0 {
		e = O
		f = n
		j = l
		goto b
	}
	y = e + (0 - l5) + r
	if l5 == 0 {
		e = y
		f = n
		j = l
		goto b
	}
	base.MemoryCopy(m, y+1, l4, l5)
	e = y
	f = n
	j = l
	goto b
h:
	C = 0
	if uint32(l1) < 4294967287 {
		t = C
		p = C
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(9193584-l1<<2)))
	D = base.I32_div_u_s(s, o)
	E = (D + base.B2i32(uint32(int32(uint32(o)>>1)) <= uint32(s-D*o))) * o
	if E != 0 {
		goto n
	}
	F = 0
o:
	t = E
	p = F
	goto c
n:
	F = B
	goto o
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = 8471129
	m.StepsLeft = b - 1
	Fn5345(m, Q, 8558695, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8471129
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558695, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = 0
	i = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = w + i
	if J-l1 != i {
		Y = 48
		*(*uint8)(unsafe.Add(a, uint32(K+15))) = uint8(Y)
		i = i + -1
		goto p
	}
	if l2 == 0 {
		x = K + 15
		goto e
	}
	L = h + (g - l3) + i
	if l3 == 0 {
		goto q
	}
	base.MemoryCopy(m, L+16, l2, l3)
q:
	x = L + 15
	goto e
f:
	if p == 0 {
		goto r
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ab)
r:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return h
	goto f
}
func Fn1148(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ao, b, ap, d, z, A, aq, B, h, ar, C, D, as, at, E int32
	var F, G, H, au, av, aw, ax, ay, az, aA, aB, i, I, J, aC, n int32
	var j, K, o, p, aD int32
	var q, aE, e, L, N, r, O, P, Q, R, S, T, U, aF, s, f int64
	var V, W, t, X, Y, Z, aa, ab, ac, ad, aG, u, aH, g, ae, af int64
	var v, ag, ah, ai, aj, ak, al, am, aI, an, k, w, x, y, aJ int64
	_ = az
	l = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(ap+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z) < 2 {
		goto f
	}
	A = 1
	m.StepsLeft = c - 1
	Fn3420(m, 0, A)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	E = A
	F = l
	G = B
	H = B
g:
	m.StepsLeft = c - 1
	Fn3421(m, E, F, 0, H, G)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
h:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aC != 16 {
		goto i
	}
	n = i + 16
	j = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j != 2 {
		goto k
	}
	K = b + 32
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	g = 32
	ae = 1132846948
	af = int64(uint64(u) >> (uint(g) % 64))
	v = 4294967295
	ag = 2681009733
	ah = u & v
	ai = ag * ah
	aj = int64(uint64(ai)>>(uint(g)%64)) + ag*af
	ak = aj&v + ae*ah
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2549297995355413924*u + aH*4865540595714422341 + ae*af + int64(uint64(aj)>>(uint(g)%64)) + int64(uint64(ak)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(K))) = ak<<(uint(g)%64) | ai&v
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	am = al + -6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	aI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aI + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))) + 5220163216168088568
	goto b
c:
	J = b + 16
	s = int64(*(*int32)(unsafe.Add(a, uint32(I))))
	f = 32
	V = 1132846948
	W = int64(uint64(s) >> (uint(f) % 64))
	t = 4294967295
	X = 2681009733
	Y = s & t
	Z = X * Y
	aa = int64(uint64(Z)>>(uint(f)%64)) + X*W
	ab = aa&t + V*Y
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2549297995355413924*s + 0 + V*W + int64(uint64(aa)>>(uint(f)%64)) + int64(uint64(ab)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(J))) = ab<<(uint(f)%64) | Z&t
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ad = ac + -6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	aG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aG + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac))) + 5220163216168088568
	goto b
d:
	if i != 0 {
		goto h
	}
	I = b + 72
	goto c
l:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = aB
	goto d
e:
	m.StepsLeft = c - 1
	av = Fn1122(m, b+48, 16, 1)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto m
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = c - 1
	az = Fn3385(m, ay, 8508147, ax)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
f:
	if z == 0 {
		goto e
	}
	h = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ar + -1 {
	case 0:
		goto e
	default:
	case 3:
		I = h
		goto c
	case 5:
		goto n
	}
	D = 1
	m.StepsLeft = c - 1
	as = Fn3455(m, h, b+76, b+72, D)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto l
	}
	E = 9
	F = D
	G = h
	H = 29
	goto g
a:
	m.StepsLeft = c
	return
n:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	i = C
	goto d
m:
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e = 32
	L = 1132846948
	N = int64(uint64(q) >> (uint(e) % 64))
	r = 4294967295
	O = 2681009733
	P = q & r
	Q = O * P
	R = int64(uint64(Q)>>(uint(e)%64)) + O*N
	S = R&r + L*P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2549297995355413924*q + aE*4865540595714422341 + L*N + int64(uint64(R)>>(uint(e)%64)) + int64(uint64(S)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = S<<(uint(e)%64) | Q&r
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	U = T + -6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF + base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(T))) + 5220163216168088568
	goto b
i:
	m.StepsLeft = c - 1
	Fn3433(m, 1, 8472843, 0)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
k:
	an = 0
	p = n
	w = an
	y = an
	o = p
	k = w
	x = y
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if k == 64 {
		*(*int64)(unsafe.Add(a, uint32(b+48+j<<3))) = x
		n = n + 8
		j = j + 1
		goto j
	}
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	w = k + 8
	y = aJ<<(uint(k)%64) + x
	o = p
	k = w
	x = y
	goto o
}
func Fn1235(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, l, d, A, aq, ar, B, t, as, c, C, D, E, F, at, G int32
	var H, I, au, av, aw, ax, J, n, ay, az, g, aA, K, L, N, aB int32
	var u, O, aC, o, aD, aE, aF, e, h, i, p, aG, v, P, Q, R int32
	var S, T, f, w, j, x, aH, U, V, W, aI, X, Y, Z, aa, ab int32
	var ac, ad, ae, q, y, r, af, aJ, aK, ag, ah, s, z, aL, ai, aM int32
	var aN int64
	var aO, aj, k, ak, al, am, an, ao float64
	ap = m.G0
	l = ap - 16
	m.G0 = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto k
	}
	A = 1
	m.StepsLeft = b - 1
	Fn3420(m, A, -1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = A
l:
	t = 0
	m.StepsLeft = b - 1
	Fn3421(m, B, d, t, t, t)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return
m:
	c = l0 + 48
	C = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d != C {
		goto n
	}
	if D == 7 {
		goto o
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 10 {
		G = c
		H = E
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	G = F + 8
	H = at
p:
	I = H & 255
	switch I {
	case 0:
		J = 8464064
		goto d
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	ax = Fn3416(m, I)
	a = m.M
	b = m.StepsLeft
	n = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8457245, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 == 0 {
		goto m
	}
	B = 11
	goto l
a:
	m.StepsLeft = b
	return
n:
	switch D + -4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	ac = C
	ad = 1
	ae = c
v:
	q = ac
	y = ad
	r = ae
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch y {
	case 0:
		goto w
	default:
	}
	if uint32(d) <= uint32(q) {
		s = r
		goto f
	}
	y = 0
	goto e
o:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn5281(m, az, 355, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K&65280 == 0 {
		o = g
		goto g
	}
	if K&255 != 10 {
		u = g
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = L + 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if aB == 0 {
		o = N
		goto g
	}
	u = N
y:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
	o = u
g:
	aN = *(*int64)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l1))) = aN
	goto b
d:
	n = J
	goto c
r:
	J = 8477836
	goto d
q:
	n = 8481809
	goto c
s:
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	n = aw + 16
	goto c
x:
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8404891, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if ai&65280 == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	goto b
h:
	ac = aa
	ad = 0
	ae = ab
	goto v
i:
	f = R
	w = S
	j = T
	k = aj
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch w {
	case 0:
		goto z
	default:
	}
	U = c + f<<4
	ak = *(*float64)(unsafe.Add(a, uint32(U)))
	V = base.F64_gt(k, ak)
	if V != 0 {
		goto A
	}
	al = k
B:
	if V != 0 {
		goto C
	}
	W = j
D:
	Z = W
	ao = al
E:
	f = f + 1
	w = 0
	j = Z
	k = ao
	goto j
F:
	R = h
	S = 1
	T = p
	aj = base.F64_convert_i32_s(e)
	goto i
u:
	aO = *(*float64)(unsafe.Add(a, uint32(c)))
	R = 1
	S = 0
	T = c
	aj = aO
	goto i
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = aF
	h = 1
	i = l0 + 64
	p = c
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == h {
		goto H
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch aG + -4 {
	case 0:
		goto I
	case 1:
		goto F
	default:
		aa = h
		ab = p
		goto h
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
I:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v < e {
		goto J
	}
	P = p
K:
	if e < v {
		goto L
	}
	Q = v
M:
	e = Q
	h = h + 1
	i = i + 16
	p = P
	goto G
J:
	P = i
	goto K
L:
	Q = e
	goto M
N:
	w = 1
	goto j
O:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	am = base.F64_convert_i32_s(aI)
	X = base.F64_gt(k, am)
	if X != 0 {
		goto P
	}
	an = k
Q:
	if X != 0 {
		goto R
	}
	Y = j
S:
	Z = Y
	ao = an
	goto E
z:
	if uint32(d) <= uint32(f) {
		s = j
		goto f
	}
	x = c + f<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	switch aH + -4 {
	case 0:
		goto O
	case 1:
		goto N
	default:
		aa = f
		ab = j
		goto h
	}
A:
	al = ak
	goto B
C:
	W = U
	goto D
P:
	an = am
	goto Q
R:
	Y = x
	goto S
w:
	af = c + q<<4
	m.StepsLeft = b - 1
	aJ = Fn5157(m, af, r)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto T
	}
	ag = r
U:
	ah = 1
	q = q + ah
	y = ah
	r = ag
	goto e
T:
	ag = af
	goto U
}
func Fn1238(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, l, d, A, aq, ar, B, t, as, c, C, D, E, F, at, G int32
	var H, I, au, av, aw, ax, J, n, ay, az, g, aA, K, L, N, aB int32
	var u, O, aC, o, aD, aE, aF, e, h, i, p, aG, v, P, Q, R int32
	var S, T, f, w, j, x, aH, U, V, W, aI, X, Y, Z, aa, ab int32
	var ac, ad, ae, q, y, r, af, aJ, aK, ag, ah, s, z, aL, ai, aM int32
	var aN int64
	var aO, aj, k, ak, al, am, an, ao float64
	ap = m.G0
	l = ap - 16
	m.G0 = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto k
	}
	A = 1
	m.StepsLeft = b - 1
	Fn3420(m, A, -1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = A
l:
	t = 0
	m.StepsLeft = b - 1
	Fn3421(m, B, d, t, t, t)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return
m:
	c = l0 + 48
	C = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if d != C {
		goto n
	}
	if D == 7 {
		goto o
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 10 {
		G = c
		H = E
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	G = F + 8
	H = at
p:
	I = H & 255
	switch I {
	case 0:
		J = 8464064
		goto d
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	ax = Fn3416(m, I)
	a = m.M
	b = m.StepsLeft
	n = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8457245, l)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
k:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 == 0 {
		goto m
	}
	B = 11
	goto l
a:
	m.StepsLeft = b
	return
n:
	switch D + -4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	ac = C
	ad = 1
	ae = c
v:
	q = ac
	y = ad
	r = ae
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch y {
	case 0:
		goto w
	default:
	}
	if uint32(d) <= uint32(q) {
		s = r
		goto f
	}
	y = 0
	goto e
o:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	g = Fn5281(m, az, 355, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if g == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if K&65280 == 0 {
		o = g
		goto g
	}
	if K&255 != 10 {
		u = g
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = L + 8
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if aB == 0 {
		o = N
		goto g
	}
	u = N
y:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aC + 1
	o = u
g:
	aN = *(*int64)(unsafe.Add(a, uint32(o)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l1))) = aN
	goto b
d:
	n = J
	goto c
r:
	J = 8477836
	goto d
q:
	n = 8481809
	goto c
s:
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	n = aw + 16
	goto c
x:
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8404891, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if ai&65280 == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aM + 1
	goto b
h:
	ac = aa
	ad = 0
	ae = ab
	goto v
i:
	f = R
	w = S
	j = T
	k = aj
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch w {
	case 0:
		goto z
	default:
	}
	U = c + f<<4
	ak = *(*float64)(unsafe.Add(a, uint32(U)))
	V = base.F64_lt(k, ak)
	if V != 0 {
		goto A
	}
	al = k
B:
	if V != 0 {
		goto C
	}
	W = j
D:
	Z = W
	ao = al
E:
	f = f + 1
	w = 0
	j = Z
	k = ao
	goto j
F:
	R = h
	S = 1
	T = p
	aj = base.F64_convert_i32_s(e)
	goto i
u:
	aO = *(*float64)(unsafe.Add(a, uint32(c)))
	R = 1
	S = 0
	T = c
	aj = aO
	goto i
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = aF
	h = 1
	i = l0 + 64
	p = c
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == h {
		goto H
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	switch aG + -4 {
	case 0:
		goto I
	case 1:
		goto F
	default:
		aa = h
		ab = p
		goto h
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
I:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if e < v {
		goto J
	}
	P = p
K:
	if v < e {
		goto L
	}
	Q = v
M:
	e = Q
	h = h + 1
	i = i + 16
	p = P
	goto G
J:
	P = i
	goto K
L:
	Q = e
	goto M
N:
	w = 1
	goto j
O:
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	am = base.F64_convert_i32_s(aI)
	X = base.F64_lt(k, am)
	if X != 0 {
		goto P
	}
	an = k
Q:
	if X != 0 {
		goto R
	}
	Y = j
S:
	Z = Y
	ao = an
	goto E
z:
	if uint32(d) <= uint32(f) {
		s = j
		goto f
	}
	x = c + f<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	switch aH + -4 {
	case 0:
		goto O
	case 1:
		goto N
	default:
		aa = f
		ab = j
		goto h
	}
A:
	al = ak
	goto B
C:
	W = U
	goto D
P:
	an = am
	goto Q
R:
	Y = x
	goto S
w:
	af = c + q<<4
	m.StepsLeft = b - 1
	aJ = Fn5157(m, af, r)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 0 < aJ {
		goto T
	}
	ag = r
U:
	ah = 1
	q = q + ah
	y = ah
	r = ag
	goto e
T:
	ag = af
	goto U
}
func Fn1263(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, u, D, R, v, E, S, T, c, F, G, H, U, f, V int32
	var W, X, Y, Z, aa, i, ab, I, j, k, l, n, ac, ad, ae, af int32
	var g, w, x, ag, ah, e, y, J, ai, aj, o, K, ak, al, am, an int32
	var ao, z, ap, aq, ar, A, p, as, L, at, N, au, av, aw, O, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, h, q, aP, r, B, aQ, aR, s, C, aS, aT, t, aU, aV, aW int32
	var P, aX, aY, aZ int32
	_, _, _ = al, an, aY
	Q = m.G0
	d = Q - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto g
	}
	D = 1
	m.StepsLeft = b - 1
	Fn3420(m, D, -1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = 0
	j = D
	k = v
	l = v
	n = v
b:
	m.StepsLeft = b - 1
	Fn3421(m, j, n, 0, k, l)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	m.G0 = d + 48
	m.StepsLeft = b
	return
i:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	m.StepsLeft = b - 1
	Fn5199(m, d+4, ae+i, 80, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = l0 + 64
	w = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = ah
	y = ag
	J = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto m
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ai&4 == 0 {
		goto n
	}
	o = J
	K = e + 16
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ak == 0 {
		goto d
	}
	if o == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	al = Fn5228(m, d+4, o, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	e = K
	y = y + -1
	J = o
	goto l
g:
	E = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 10 {
		c = E
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	c = T + 8
q:
	F = 1
	G = 6
	H = 9
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U != 7 {
		j = H
		k = G
		l = c
		n = F
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(V) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Y&64 != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + -1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa != 7 {
		j = H
		k = G
		l = c
		n = F
		goto b
	}
e:
	i = u + -1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ab&8 == 0 {
		goto i
	}
	if i != 0 {
		goto r
	}
	I = 1
s:
	j = 11
	k = 0
	l = c
	n = I
	goto b
a:
	m.StepsLeft = b
	return
r:
	I = u
	goto s
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if aW == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
t:
	m.StepsLeft = b - 1
	aY = Fn5241(m, d+4, g)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = g + 16
	w = w + -1
	goto j
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z)+10)))
	if ap == 0 {
		O = z
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = *(*int32)(unsafe.Add(a, _consts[17]))
	A = aq * 12
	p = ar
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if as != z {
		goto w
	}
	L = p + 4
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = at + i
w:
	A = A + -12
	p = p + 12
	goto u
n:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = aj
	K = e + 24
	goto o
p:
	m.StepsLeft = b - 1
	an = Fn5241(m, d+4, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5251(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(aJ)+36)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(aN)+40)) = aO
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aP&4 == 0 {
		goto x
	}
	r = 0
	B = 8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == r {
		t = q
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+B))))
	if aR == 0 {
		goto z
	}
	t = r
c:
	*(*int32)(unsafe.Add(a, uint32(h+32))) = t
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aV
	goto h
v:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(N)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(au)
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+10)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	O = aw
	goto f
x:
	s = 0
	C = 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == s {
		t = q
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+C))))
	if aT == 0 {
		goto B
	}
	t = s
	goto c
z:
	r = r + 1
	B = B + 16
	goto y
B:
	s = s + 1
	C = C + 24
	goto A
}
func Fn1282(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, af, e, B, C, D, ag, E, l, F, ah, G, ai, H, r, I int32
	var aj, ak, s, t, u, v, al, am, an, J, ao, n, K, ap, aq, L int32
	var ar, N, O, c, as, P, Q, o, h, R, w, S, T, x, i, U int32
	var V, at, f, y, au, av, aw, W, X, ax, j, Y, p, ay, az, aA int32
	var g, Z, q, aB, aC, aD, aE, aa, aF, aG, aH, aI, aJ, d, aK, k int32
	var ab, aL, z, aM, ac, aN, ad, ae, aO, aP int32
	var aQ int64
	A = 0
	af = m.G0
	e = af - 16
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = -3
	if uint32(C) < uint32(B+C) {
		goto k
	}
	D = 1
	m.StepsLeft = b - 1
	Fn3420(m, D, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	E = 0
	s = E
	t = A
	u = E
	v = D
d:
	m.StepsLeft = b - 1
	Fn3421(m, v, t, 0, u, s)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	m.StepsLeft = b - 1
	J = Fn5201(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if K&4 == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if ap&1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5205(m, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	O = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = ar + N<<(uint(O)%32)
	o = as + P<<(uint(O)%32)
	h = P
	R = N
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = Q
	S = 0 - R
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	x = S + T
	if x == T {
		goto n
	}
	i = w + -16
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w+-8))))
	if U == 10 {
		goto o
	}
	if U == 0 {
		w = i
		S = x
		goto m
	}
	f = i
g:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if au == 0 {
		W = y
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	W = aw
p:
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	Q = i
	o = o + 16
	h = h + 1
	R = 0 - x
	goto l
k:
	l = l0 + 48
	F = 9
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 7 {
		goto q
	}
	s = l
	t = 1
	u = 6
	v = F
	goto d
a:
	m.StepsLeft = b
	return
q:
	G = 1
	if B == G {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ai + -2 {
	case 0:
		goto r
	case 1:
		H = G
		goto h
	default:
	}
	r = 2
	I = l0 + 64
	m.StepsLeft = b - 1
	aj = Fn3443(m, I, e+15, r)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	s = I
	t = r
	u = r
	v = F
	goto d
h:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(H)
	goto b
r:
	H = 0
	goto h
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h - aO + aP
	goto e
f:
	X = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	j = ax + X*(K<<1&8^24)
	Y = 0
	p = X + -1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == -1 {
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ay&4 == 0 {
		goto t
	}
	g = j + -16
	Z = p
	q = Y
u:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aB == 0 {
		goto c
	}
	if q == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aD = Fn5228(m, aC, q, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
i:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aK == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aL != 10 {
		goto j
	}
	if ab != 1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if ac&65280 == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = aN
	ae = z
w:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
c:
	j = g
	Y = q
	p = p + -1
	goto s
o:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if at != 1 {
		f = i
		goto g
	}
	f = V + 8
	goto g
t:
	az = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	aA = *(*int32)(unsafe.Add(a, uint32(j+-8)))
	g = j + -24
	Z = aA
	q = az
	goto u
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if aF != 1 {
		goto x
	}
	m.StepsLeft = b - 1
	aG = Fn5239(m, aa, Z, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto i
x:
	m.StepsLeft = b - 1
	aI = Fn5241(m, aa, g)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto i
j:
	ad = ab
	ae = k
	goto w
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, am, c, G, H, I, J, q, r, an, ao, ap, aq, s, i, K int32
	var ar, t, L, N, as, O, P, Q, at, au, av, aw, R, j, ax, ay int32
	var az, aA, u, aB, aC, S, T, v, d, k, aD, aE, aF, e, U, V int32
	var g, W, X, aG, Y, f, w, x, aH, aI, Z, y, aJ, aa, ab, z int32
	var ac, l, n, aK, ad, aL, aM, ae, A, af, B, C, aN, aO, D, E int32
	var aP, aQ, h, aR, aS, aT, ag, aU, ah, aV, ai, aj, o, aW, aX, p int32
	var aY, aZ, a0, ak, a1, a2, a3, a4, a5, al, a6, a7, a8, a9 int32
	_, _ = a3, a8
	F = 0
	am = m.G0
	c = am - 48
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	switch l2 {
	case 0:
		goto l
	case 1:
		J = 8476362
		q = 371
		r = F
		goto m
	default:
	}
	H = 0
	I = 1
n:
	J = 8558109
	q = H
	r = I
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11247720
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 11247672
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	an = Fn3462(m, G, J, c+16)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = 0
	i = ap + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == s {
		goto p
	}
	K = s + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ar == 7 {
		s = K
		i = i + 16
		goto o
	}
	t = i + -8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if L != 10 {
		O = t
		P = L
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	P = as
q:
	Q = P & 255
	switch Q {
	case 0:
		R = 8464064
		goto f
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	aw = Fn3416(m, Q)
	a = m.M
	b = m.StepsLeft
	j = aw
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn3432(m, K, 8457245, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
l:
	H = 372
	I = F
	goto n
a:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	ay = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	u = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	S = 0
	T = S
	v = aB
	d = aC
	k = S
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aD&4 == 0 {
		goto v
	}
	e = T
	U = d + 16
	V = k + 1
	g = k
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W == 10 {
		goto x
	}
	if W != 0 {
		f = d
		goto g
	}
b:
	T = e
	v = v + -1
	d = U
	k = V
	goto u
f:
	j = R
	goto c
s:
	R = 8477836
	goto f
r:
	j = 8481809
	goto c
t:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	j = av + 16
	goto c
v:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = aE
	U = d + 24
	V = k
	g = aF
	goto w
g:
	if e == 0 {
		goto y
	}
	w = 1
	x = 16
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aH) <= uint32(w) {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(aI+x)))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(y+(aJ|aa)<<2)))
	if ab == -1 {
		goto h
	}
	z = y + ab
	ac = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ac == e {
		B = z
		goto i
	}
	l = z
	n = ac
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aK != aa {
		goto d
	}
	if n == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad != aL {
		goto d
	}
	m.StepsLeft = b - 1
	aM = Fn7207(m, n+16, e+16, ad)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		B = l
		goto i
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ae == -1 {
		goto h
	}
	A = y + ae
	af = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if af != e {
		l = A
		n = af
		goto B
	}
	B = A
i:
	C = B
C:
	if C == 0 {
		goto b
	}
	if r != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aN = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, C)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto b
	}
D:
	w = w + 1
	x = x + 16
	goto z
x:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if aG == 1 {
		goto E
	}
	Y = d
F:
	f = Y
	goto g
E:
	Y = X + 8
	goto F
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a5 == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a6 + 1
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a8 = Fn5228(m, a7, e, f)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
y:
	D = 1
	E = 16
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aP) <= uint32(D) {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aQ+E)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aR&4 == 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aS) <= uint32(g) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = aT + g<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if aU != 0 {
		p = ag
		goto k
	}
j:
	p = 0
k:
	if p == 0 {
		goto b
	}
	if r != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aY = m.T0[q].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto b
	}
K:
	D = D + 1
	E = E + 16
	goto H
h:
	C = 0
	goto C
I:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a0 == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1 + 1
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a3 = Fn5239(m, a2, g, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
J:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = ah + (aV|g)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == -1 {
		goto j
	}
	o = ah + aj
	aW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aW != g {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aX == 0 {
		p = o
		goto k
	}
N:
	ai = o + 12
	goto M
}
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, q, ak, al, am, an, G, r, s, ao, ap, i, t, H, aq int32
	var u, I, J, ar, K, L, N, as, at, au, av, O, j, aw, ax, ay int32
	var az, v, aA, aB, P, Q, w, d, k, aC, aD, aE, e, R, S, g int32
	var T, U, aF, V, f, x, y, aG, aH, W, z, aI, X, Y, A, Z int32
	var l, n, aJ, aa, aK, aL, ab, B, ac, C, D, aM, aN, E, F, aO int32
	var aP, h, aQ, aR, aS, ad, aT, ae, aU, af, ag, o, aV, aW, p, aX int32
	var aY, aZ, ah, a0, a1, a2, a3, a4, ai, a5, a6, a7, a8 int32
	_, _ = a2, a7
	aj = m.G0
	c = aj - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if l2 != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11247720
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 11247672
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	ak = Fn3462(m, q, 8476362, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto c
	}
	r = 371
	s = 0
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i = ao + 8
	t = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == t {
		goto o
	}
	H = t + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aq == 7 {
		i = i + 16
		t = H
		goto n
	}
	u = i + -8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if I != 10 {
		K = u
		L = I
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	K = J + 8
	L = ar
p:
	N = L & 255
	switch N {
	case 0:
		O = 8464064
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
	av = Fn3416(m, N)
	a = m.M
	b = m.StepsLeft
	j = av
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn3432(m, H, 8457245, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	am = Fn3462(m, q, 8558109, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto c
	}
	if l2 != 0 {
		goto t
	}
	G = 372
u:
	r = G
	s = base.B2i32(l2 != 0)
	goto m
a:
	m.StepsLeft = b
	return
t:
	G = 0
	goto u
o:
	m.StepsLeft = b - 1
	ax = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)+40))
	v = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = 0
	Q = P
	w = aA
	d = aB
	k = P
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aC&4 == 0 {
		goto w
	}
	e = Q
	R = d + 16
	S = k + 1
	g = k
x:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T == 10 {
		goto y
	}
	if T != 0 {
		f = d
		goto g
	}
b:
	Q = e
	w = w + -1
	d = R
	k = S
	goto v
f:
	j = O
	goto d
r:
	O = 8477836
	goto f
q:
	j = 8481809
	goto d
s:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	j = au + 16
	goto d
w:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = aD
	R = d + 24
	S = k
	g = aE
	goto x
g:
	if e == 0 {
		goto z
	}
	x = 16
	y = 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aG) <= uint32(y) {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	W = *(*int32)(unsafe.Add(a, uint32(aH+x)))
	z = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(z+(aI|X)<<2)))
	if Y == -1 {
		goto h
	}
	A = z + Y
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == e {
		C = A
		goto i
	}
	l = A
	n = Z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aJ != X {
		goto e
	}
	if n == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != aK {
		goto e
	}
	m.StepsLeft = b - 1
	aL = Fn7207(m, n+16, e+16, aa)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		C = l
		goto i
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ab == -1 {
		goto h
	}
	B = z + ab
	ac = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ac != e {
		l = B
		n = ac
		goto C
	}
	C = B
i:
	D = C
D:
	if D == 0 {
		goto E
	}
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aM = m.T0[r].(func(*base.Module, int32, int32) int32)(m, f, D)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto b
	}
E:
	x = x + 16
	y = y + 1
	goto A
y:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if aF == 1 {
		goto F
	}
	V = d
G:
	f = V
	goto g
F:
	V = U + 8
	goto G
B:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a4 == 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a7 = Fn5228(m, a6, e, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
z:
	E = 16
	F = 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(aO) <= uint32(F) {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(aP+E)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aQ&4 == 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aR) <= uint32(g) {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ad = aS + g<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if aT != 0 {
		p = ad
		goto k
	}
j:
	p = 0
k:
	if p == 0 {
		goto L
	}
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aX = m.T0[r].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
L:
	E = E + 16
	F = F + 1
	goto I
h:
	D = 0
	goto D
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aZ == 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	a2 = Fn5239(m, a1, g, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
K:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = ae + (aU|g)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == -1 {
		goto j
	}
	o = ae + ag
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != g {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aW == 0 {
		p = o
		goto k
	}
O:
	af = o + 12
	goto N
}
func Fn1344(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, T, c, z, U, A, p, q, V, r, W, X, B, Y, Z, aa int32
	var C, D, E, ab, ac, h, i, j, k, ad, s, ae, af, f, F, ag int32
	var G, ah, ai, l, t, aj, ak, d, n, u, H, v, al, am, an, I int32
	var o, J, K, ao, ap, aq, ar, as, at, L, au, av, aw, ax, ay, az int32
	var aA, e, aB, g, N, aC, w, aD, O, aE, P, Q, R, aF, aG, aH int32
	var aI, S, x, aJ, aK, aL, aM int32
	_, _ = aH, aL
	y = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 0
	h = A
	i = y
	j = 1
	k = A
c:
	m.StepsLeft = b - 1
	Fn3421(m, j, i, 0, h, k)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < s {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	p = l0 + 48
	q = 9
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 7 {
		goto m
	}
	h = 6
	i = 1
	j = q
	k = p
	goto c
a:
	m.StepsLeft = b
	return
m:
	r = l0 + 64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W != 4 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
o:
	if z == 2 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aa + -2 {
	case 0:
		goto p
	case 1:
		C = 1
		goto e
	default:
	}
	D = 3
	E = l0 + 80
	m.StepsLeft = b - 1
	ab = Fn3443(m, E, c+27, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto d
	}
	h = 2
	i = D
	j = q
	k = E
	goto c
n:
	B = 2
	m.StepsLeft = b - 1
	Y = Fn3446(m, r, c+28, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto o
	}
	h = 0
	i = B
	j = q
	k = r
	goto c
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(C)
	goto d
p:
	C = 0
	goto e
l:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if s <= f {
		F = s
		goto f
	}
	if f != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
f:
	ag = base.I32_div_s(f+-1, F)
	m.StepsLeft = b - 1
	G = Fn5201(m, ag+1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	m.StepsLeft = b - 1
	Fn5205(m, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+16))
	d = ak
	n = l
	u = l
	H = l
	v = aj
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto s
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if al&4 == 0 {
		goto t
	}
	I = n + 1
	o = H
	J = d + 16
	K = n
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ao == 0 {
		x = u
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ap != 0 {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ar = Fn5201(m, aq)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if at != 1 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	au = Fn5228(m, L, o, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aB == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aC != 10 {
		goto j
	}
	if N != 1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if O&65280 == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	P = aE
	Q = w
y:
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
i:
	R = u + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if R != aF {
		x = R
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aH = Fn5240(m, aG, c+8)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	x = S
g:
	d = J
	n = I
	u = x
	H = o
	v = v + -1
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	F = f
	goto f
s:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aL = Fn5240(m, aK, c+8)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
t:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = n
	o = am
	J = d + 24
	K = an
	goto u
w:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	az = Fn5240(m, ay, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = az
	goto h
x:
	m.StepsLeft = b - 1
	aw = Fn5239(m, L, K, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
	goto h
j:
	P = N
	Q = g
	goto y
}
func Fn1367(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, s, R, t, u, v, w, j, S, T, x, U, V, k int32
	var W, X, y, Y, Z, z, A, B, C, D, E, F, aa, ab, G, ac int32
	var e, ad, d, ae, l, g, af, ag, ah, ai, aj, ak, H, h, n, al int32
	var am, an, ao, ap, o, f, i, aq, ar, as, at, I, p, J, K, au int32
	var av int32
	var q, L, N, aw, r, O int64
	P = m.G0
	c = P - 32
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 2 {
		goto f
	}
	s = 2
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 0
	z = 1
	A = t
	B = t
g:
	C = z
	D = A
	E = B
	F = 0
h:
	m.StepsLeft = b - 1
	Fn3421(m, C, D, 0, F, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if G != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u+-12)))
	w = *(*int32)(unsafe.Add(a, uint32(u+-16)))
	j = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 6 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
k:
	k = l0 + 64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W != 4 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	goto c
a:
	m.StepsLeft = b
	return
j:
	x = 1
	m.StepsLeft = b - 1
	U = Fn3453(m, j, c+24, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	C = 9
	D = x
	E = j
	F = 4
	goto h
l:
	y = 2
	m.StepsLeft = b - 1
	Y = Fn3446(m, k, c+28, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto c
	}
	z = 9
	A = y
	B = k
	goto g
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < e {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	d = Fn5415(m, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = G + -1
	if uint32(l) < 256 {
		goto n
	}
	g = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == g {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, v, 0, l)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+ag)+16)))
		*(*uint8)(unsafe.Add(a, uint32(d+g+16))) = uint8(ak)
		g = g + 1
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e)+16)) = uint8(au)
	goto b
n:
	q = base.I64_extend_i32_u(l)
	L = int64(uint64(q)>>1) | q
	N = int64(uint64(L)>>2) | L
	H = 0
	h = H
	n = H
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) <= uint32(h) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, c+8, v)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[13]))
	if an != 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ap
	f = h
	i = n
	r = aw & ((int64(uint64(N)>>4) | N) * 72340172838076673)
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		h = f
		n = i
		goto e
	}
	O = r & 255
	if uint64(O) <= uint64(q) {
		goto r
	}
	if 50 <= i {
		goto s
	}
	J = f
	K = i + 1
t:
	o = o + -1
	f = J
	i = K
	r = int64(uint64(r) >> 8)
	goto q
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16+base.I32_wrap_i64(O)))))
	*(*uint8)(unsafe.Add(a, uint32(d+16+f))) = uint8(at)
	I = 0
	p = f + 1
	if uint32(e) <= uint32(p) {
		h = p
		n = I
		goto e
	}
	J = p
	K = I
	goto t
s:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 50
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	Fn5351(m, ar, 8413147, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1419(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, S, c, v, w, x, T, y, q, U, V, z, W, X, r, Y int32
	var A, B, Z, aa, C, D, E, F, G, H, ab, ac, n, d, I, o int32
	var J, ad, g, ae, h, i, s, K, t, L, N, af, j, ag, ah, ai int32
	var O, k, e, l, aj, ak, al, f, am, P, Q, an, p, ao, R int32
	u = 0
	S = m.G0
	c = S - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = -3
	if uint32(w) < uint32(v+w) {
		goto j
	}
	x = 1
	m.StepsLeft = b - 1
	Fn3420(m, x, 2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 0
	E = x
	F = u
	G = y
	H = y
k:
	m.StepsLeft = b - 1
	Fn3421(m, E, F, 0, G, H)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	m.G0 = c + 272
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto m
	}
	I = n + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if J != 1 {
		goto n
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	g = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		O = o
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+15+g))))
	if ae == ad&255 {
		g = g + -1
		goto o
	}
	k = o
	e = g + 16
b:
	l = e + -16
	if k != l {
		goto p
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
q:
	p = d
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ao&64 != 0 {
		goto r
	}
	R = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto l
f:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ac
	goto c
j:
	q = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U != 6 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
u:
	if v == 1 {
		goto f
	}
	r = l0 + 64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y != 6 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	n = A
	goto c
a:
	m.StepsLeft = b
	return
g:
	E = 9
	F = C
	G = 4
	H = D
	goto k
t:
	z = 1
	m.StepsLeft = b - 1
	W = Fn3453(m, q, c+12, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		C = z
		D = q
		goto g
	}
	goto u
v:
	B = 2
	m.StepsLeft = b - 1
	Z = Fn3453(m, r, c+8, B)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
	C = B
	D = r
	goto g
d:
	k = O
	e = 16
	goto b
n:
	m.StepsLeft = b - 1
	Fn1415(m, I, J, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = o
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto x
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+15+j))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+ag))))
	if ah != 0 {
		j = j + -1
		goto w
	}
x:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = ai
	e = j + 16
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = h
	s = h + 16
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		O = h
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+15+i))))
	t = K & 255
	if 32 < uint32(t) {
		goto z
	}
	if K&59 == 9 {
		goto h
	}
	L = t + -10
	if 22 < uint32(L) {
		goto i
	}
	if int32(1)<<(uint(L)%32)&4194307 == 0 {
		goto i
	}
h:
	N = -1
	i = i + N
	s = s + N
	goto y
i:
	if t != 0 {
		k = h
		e = s
		goto b
	}
	goto h
z:
	k = h
	e = i + 16
	goto b
p:
	if e == 16 {
		al = *(*int32)(unsafe.Add(a, _consts[19]))
		p = al
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	P = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	if l == P {
		goto A
	}
	Q = 16
	base.MemoryCopy(m, f+Q, d+Q, l)
A:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e))) = uint8(an)
	p = f
	goto e
r:
	R = 6
	goto s
}
func Fn1420(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ad, c, C, D, E, ae, F, s, af, ag, G, ah, ai, t, aj int32
	var H, I, ak, al, J, K, L, N, O, P, am, an, n, d, Q, R int32
	var u, h, o, S, ao, p, T, ap, aq, v, q, ar, as, w, i, x int32
	var y, r, U, V, z, W, X, Y, at, Z, A, j, e, f, g, au int32
	var av, aw, k, ax, aa, ab, ay, l, az, ac int32
	B = 0
	ad = m.G0
	c = ad - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = -3
	if uint32(D) < uint32(C+D) {
		goto j
	}
	E = 1
	m.StepsLeft = b - 1
	Fn3420(m, E, 2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	F = 0
	L = E
	N = B
	O = F
	P = F
k:
	m.StepsLeft = b - 1
	Fn3421(m, L, N, 0, O, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
l:
	m.G0 = c + 272
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto m
	}
	Q = 16
	R = n + Q
	u = d + Q
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = u + h
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != 1 {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	p = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == p {
		Z = h
		A = o
		goto e
	}
	T = u + p
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ap != ao&255 {
		j = h
		e = T
		f = o
		goto b
	}
	p = p + 1
	goto o
f:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = an
	goto d
j:
	s = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af != 6 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
q:
	if C == 1 {
		goto f
	}
	t = l0 + 64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj != 6 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	n = H
	goto d
a:
	m.StepsLeft = b
	return
g:
	L = 9
	N = J
	O = 4
	P = K
	goto k
p:
	G = 1
	m.StepsLeft = b - 1
	ah = Fn3453(m, s, c+12, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		J = G
		K = s
		goto g
	}
	goto q
r:
	I = 2
	m.StepsLeft = b - 1
	ak = Fn3453(m, t, c+8, I)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto f
	}
	J = I
	K = t
	goto g
b:
	g = f - e
	if j != g {
		goto s
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if au&64 != 0 {
		l = d
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	l = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if az&64 != 0 {
		goto t
	}
	ac = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
	goto l
e:
	j = Z
	e = A
	f = A
	goto b
h:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = at
	e = Y
	f = o
	goto b
m:
	w = d + 16
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = w + i
	y = w
	r = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == r {
		Z = i
		A = x
		goto e
	}
	U = w + r
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	z = V & 255
	if uint32(z) <= 32 {
		goto w
	}
	j = i
	e = y
	f = x
	goto b
n:
	m.StepsLeft = b - 1
	Fn1415(m, R, S, c+16)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = h
	q = u
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		Y = o
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+16+ar))))
	if as == 0 {
		Y = q
		goto h
	}
	v = v + -1
	q = q + 1
	goto x
w:
	if V&59 == 9 {
		goto i
	}
	W = z + -10
	if 22 < uint32(W) {
		goto y
	}
	if int32(1)<<(uint(W)%32)&4194307 != 0 {
		goto i
	}
y:
	if z != 0 {
		j = i
		e = U
		f = x
		goto b
	}
i:
	X = 1
	y = y + X
	r = r + X
	goto v
s:
	if f == e {
		aw = *(*int32)(unsafe.Add(a, _consts[19]))
		l = aw
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ab = k + 16
	if g == aa {
		goto z
	}
	base.MemoryCopy(m, ab, e, g)
z:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+g))) = uint8(ay)
	l = k
	goto c
t:
	ac = 6
	goto u
}
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cL, aR, S, r, s, f, t, d, bk, bl, bm, cM, g, B, u, bn int32
	var cN, T, bo, bp, U, cO, V, bq, br, W, cP, X, bs, bt, bu, Y int32
	var cQ, bv, v, h, i, cR, aA, aS, cS, bw, bx, by, aT, aU, aB, H int32
	var I, aC, bz, cT, bA, J, cU, aV, aW, aX, bB, bC, bD, bE, bF, aY int32
	var cV, Z, aD, aZ, aE, cW, bG, C, aa, cX, cY, cZ, c0, bH, D, bI int32
	var c1, ab, bJ, bK, ac, c2, ad, bL, bM, ae, c3, af, bN, bO, ag, c4 int32
	var bP, w, j, k, c5, aF, a0, c6, bQ, bR, bS, a1, a2, aG, K, L int32
	var aH, bT, c7, bU, bV, a3, a4, bW, c8, bX, aI, a5, ah, a6, bY, c9 int32
	var da, ai, bZ, db, c, e, E, x, b0, dc, aj, b1, b2, ak, dd, al int32
	var b3, b4, am, de, an, b5, b6, b7, ao, df, b8, y, l, n, dg, aJ int32
	var a7, dh, b9, ca, cb, a8, a9, aK, N, O, aL, cc, di, cd, ce, cf int32
	var cg, ch, ci, dj, o, F, z, cj, dk, ap, ck, cl, aq, dl, ar, cm int32
	var cn, as, dm, at, co, cp, cq, au, dn, cr, A, p, q, do, aM, ba int32
	var dp, cs, ct, cu, bb, bc, aN, P, Q, aO, cv, dq, cw, R, dr, bd int32
	var be, bf, cx, cy, cz, cA, cB, bg, ds, av, aP, bh, aQ, dt, cC, G int32
	var aw, du, dv, dw, dx, cD, ax, cE, cF, cG, bi, bj, cH, dy, dz, cI int32
	var ay, az, dA, cJ, cK, dB, dC, dD, dE, dF int32
	_ = dD
	cL = m.G0
	aR = 16
	S = cL - aR
	m.G0 = S
	r = l0 + aR
	s = l1 + aR
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	t = s + f
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch d {
	case 0:
		a4 = s
		goto m
	case 1:
		goto G
	default:
	}
	if uint32(f) < uint32(d) {
		goto e
	}
	if uint32(f) < 1024 {
		goto H
	}
	if 8 < uint32(d) {
		goto I
	}
H:
	bk = d + -2
	bl = t - d
	bm = d + -1
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(r+bm))))
	g = s
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bl) < uint32(g) {
		goto e
	}
	B = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	u = bl + 1 - g
	bn = 0
	if g&3 == bn {
		goto t
	}
	if u == 0 {
		goto t
	}
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cN != B&255 {
		goto K
	}
	H = g
	I = u
f:
	aC = H
	bz = I
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if cT != B&255 {
		goto M
	}
	J = aC
N:
	if J == 0 {
		goto e
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(J+bm))))
	if cM&255 != cU {
		goto O
	}
	aV = 0
	if bk == aV {
		aY = aV
		goto u
	}
	aW = l0 + 17
	aX = J + 1
	bB = bk
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(aX))))
	if bC != bD {
		goto Q
	}
	bE = 1
	bF = bB + -1
	if bF != 0 {
		aW = aW + bE
		aX = aX + bE
		bB = bF
		goto P
	}
	aY = aV
u:
	if aY == 0 {
		a4 = J
		goto m
	}
O:
	g = J + 1
	goto J
e:
	m.G0 = S + 16
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	bW = Fn5402(m)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(bW))) = s
	bX = a4
	aI = l3 + 2
	a5 = bW
	ah = 1
	a6 = 64
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ah) < uint32(a6) {
		ai = a5
		bZ = a6
		goto S
	}
	bY = ah + 64
	m.StepsLeft = a - 1
	c9 = Fn5417(m, a5, bY<<2)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto g
	}
	ai = c9
	bZ = bY
S:
	db = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = bX + db
	*(*int32)(unsafe.Add(b, uint32(ai+ah<<2))) = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	switch e {
	case 0:
		ax = c
		goto k
	case 1:
		goto T
	default:
	}
	cf = t - c
	if uint32(cf) < uint32(e) {
		goto l
	}
	if uint32(e) < 9 {
		goto U
	}
	if 1023 < uint32(cf) {
		goto V
	}
U:
	cg = e + -2
	ch = t - e
	ci = e + -1
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(r+ci))))
	o = c
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ch) < uint32(o) {
		goto l
	}
	F = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	z = ch + 1 - o
	cj = 0
	if o&3 == cj {
		goto v
	}
	if z == 0 {
		goto v
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if dk != F&255 {
		goto X
	}
	P = o
	Q = z
h:
	aO = P
	cv = Q
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dq = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if dq != F&255 {
		goto Z
	}
	R = aO
aa:
	if R == 0 {
		goto l
	}
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(R+ci))))
	if dj&255 != dr {
		goto ab
	}
	bd = 0
	if cg == bd {
		bg = bd
		goto w
	}
	be = l0 + 17
	bf = R + 1
	cx = cg
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(be))))
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	if cy != cz {
		goto ad
	}
	cA = 1
	cB = cx + -1
	if cB != 0 {
		be = be + cA
		bf = bf + cA
		cx = cB
		goto ac
	}
	bg = bd
w:
	if bg == 0 {
		ax = R
		goto k
	}
ab:
	o = R + 1
	goto W
x:
	if a3 == 0 {
		goto e
	}
	a4 = a3
	goto m
G:
	D = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	bI = 0
	if s&3 == bI {
		goto y
	}
	if f == 0 {
		goto y
	}
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if c1 != D&255 {
		goto ae
	}
	K = s
	L = f
i:
	aH = K
	bT = L
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if c7 != D&255 {
		goto ag
	}
	bV = aH
ah:
	a3 = bV
	goto x
I:
	cV = m.G0
	Z = cV - 1024
	m.G0 = Z
	if uint32(t-s) <= uint32(d+-1) {
		goto n
	}
	aD = 0
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD != 1024 {
		goto aj
	}
	aZ = r
	aE = d
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aE == 0 {
		goto al
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	*(*int32)(unsafe.Add(b, uint32(Z+cW<<2))) = aE
	aZ = aZ + 1
	aE = aE + -1
	goto ak
o:
	J = 0
	goto N
a:
	if v == 0 {
		goto o
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if cR == B&255 {
		aU = h
		aB = i
		goto z
	}
	if uint32(i) < 4 {
		aU = h
		aB = i
		goto z
	}
	aA = h
	aS = i
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cS = *(*int32)(unsafe.Add(b, uint32(aA)))
	bw = cS ^ B&255*16843009
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		H = aA
		I = aS
		goto f
	}
	by = aA + 4
	aT = aS + -4
	if 3 < uint32(aT) {
		aA = by
		aS = aT
		goto am
	}
	aU = by
	aB = aT
z:
	if aB == 0 {
		goto o
	}
	H = aU
	I = aB
	goto f
t:
	v = base.B2i32(u != bn)
	h = g
	i = u
	goto a
K:
	T = u + -1
	bo = 0
	bp = base.B2i32(T != bo)
	U = g + 1
	if U&3 == bo {
		v = bp
		h = U
		i = T
		goto a
	}
	if T == 0 {
		v = bp
		h = U
		i = T
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if cO == B&255 {
		H = U
		I = T
		goto f
	}
	V = u + -2
	bq = 0
	br = base.B2i32(V != bq)
	W = g + 2
	if W&3 == bq {
		v = br
		h = W
		i = V
		goto a
	}
	if V == 0 {
		v = br
		h = W
		i = V
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if cP == B&255 {
		H = W
		I = V
		goto f
	}
	X = u + -3
	bs = 0
	bt = base.B2i32(X != bs)
	bu = 3
	Y = g + bu
	if Y&bu == bs {
		v = bt
		h = Y
		i = X
		goto a
	}
	if X == 0 {
		v = bt
		h = Y
		i = X
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if cQ == B&255 {
		H = Y
		I = X
		goto f
	}
	bv = u + -4
	v = base.B2i32(bv != 0)
	h = g + 4
	i = bv
	goto a
M:
	bA = bz + -1
	if bA != 0 {
		aC = aC + 1
		bz = bA
		goto L
	}
	goto o
Q:
	aY = bC - bD
	goto u
an:
	a3 = bH
	goto x
A:
	m.G0 = Z + 1024
	goto an
n:
	bH = 0
	goto A
aj:
	*(*int32)(unsafe.Add(b, uint32(Z+aD))) = d + 1
	aD = aD + 4
	goto ai
al:
	bG = t - d
	C = s
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bG) < uint32(C) {
		goto n
	}
	aa = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == aa {
		bH = C
		goto A
	}
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(r+aa))))
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(C+aa))))
	if cX == cY {
		aa = aa + 1
		goto ap
	}
	if C == bG {
		goto n
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(C+d))))
	c0 = *(*int32)(unsafe.Add(b, uint32(Z+cZ<<2)))
	C = C + c0
	goto ao
p:
	bV = 0
	goto ah
b:
	if w == 0 {
		goto p
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if c5 == D&255 {
		a2 = j
		aG = k
		goto B
	}
	if uint32(k) < 4 {
		a2 = j
		aG = k
		goto B
	}
	aF = j
	a0 = k
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(aF)))
	bQ = c6 ^ D&255*16843009
	bR = -2139062144
	if (16843008-bQ|bQ)&bR != bR {
		K = aF
		L = a0
		goto i
	}
	bS = aF + 4
	a1 = a0 + -4
	if 3 < uint32(a1) {
		aF = bS
		a0 = a1
		goto aq
	}
	a2 = bS
	aG = a1
B:
	if aG == 0 {
		goto p
	}
	K = a2
	L = aG
	goto i
y:
	w = base.B2i32(f != bI)
	j = s
	k = f
	goto b
ae:
	ab = f + -1
	bJ = 0
	bK = base.B2i32(ab != bJ)
	ac = l1 + 17
	if ac&3 == bJ {
		w = bK
		j = ac
		k = ab
		goto b
	}
	if ab == 0 {
		w = bK
		j = ac
		k = ab
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if c2 == D&255 {
		K = ac
		L = ab
		goto i
	}
	ad = f + -2
	bL = 0
	bM = base.B2i32(ad != bL)
	ae = l1 + 18
	if ae&3 == bL {
		w = bM
		j = ae
		k = ad
		goto b
	}
	if ad == 0 {
		w = bM
		j = ae
		k = ad
		goto b
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if c3 == D&255 {
		K = ae
		L = ad
		goto i
	}
	af = f + -3
	bN = 0
	bO = base.B2i32(af != bN)
	ag = l1 + 19
	if ag&3 == bN {
		w = bO
		j = ag
		k = af
		goto b
	}
	if af == 0 {
		w = bO
		j = ag
		k = af
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if c4 == D&255 {
		K = ag
		L = af
		goto i
	}
	bP = f + -4
	w = base.B2i32(bP != 0)
	j = l1 + 20
	k = bP
	goto b
ag:
	bU = bT + -1
	if bU != 0 {
		aH = aH + 1
		bT = bU
		goto af
	}
	goto p
g:
	m.StepsLeft = a
	return
ar:
	cF = 0
	if cF < aI {
		goto as
	}
	cG = cF
at:
	bi = ai
	bj = cG
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bj == 0 {
		goto av
	}
	cH = bi + 4
	dy = *(*int32)(unsafe.Add(b, uint32(cH)))
	dz = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	cI = *(*int32)(unsafe.Add(b, uint32(bi)))
	ay = dy - dz - cI
	m.StepsLeft = a - 1
	az = Fn5415(m, ay&-8+24)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(az)+12)) = ay
	cJ = 0
	*(*int32)(unsafe.Add(b, uint32(az)+8)) = cJ
	*(*int64)(unsafe.Add(b, uint32(az))) = 94489280513
	cK = az + 16
	if ay == cJ {
		goto aw
	}
	base.MemoryCopy(m, cK, cI, ay)
aw:
	dB = 0
	*(*uint8)(unsafe.Add(b, uint32(cK+ay))) = uint8(dB)
	*(*int32)(unsafe.Add(b, uint32(S)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(S))) = az
	dC = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	dD = Fn5241(m, dC, S)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto g
	}
	bi = cH
	bj = bj + -1
	goto au
l:
	goto ar
k:
	cE = 1
	if ax != 0 {
		bX = ax
		aI = aI + cE
		a5 = ai
		ah = ah + cE
		a6 = bZ
		goto R
	}
	goto l
T:
	E = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	x = t - c
	b0 = 0
	if c&3 == b0 {
		goto C
	}
	if x == 0 {
		goto C
	}
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dc != E&255 {
		goto ax
	}
	N = c
	O = x
j:
	aL = N
	cc = O
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	di = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if di != E&255 {
		goto az
	}
	ce = aL
aA:
	ax = ce
	goto k
q:
	ce = 0
	goto aA
c:
	if y == 0 {
		goto q
	}
	dg = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if dg == E&255 {
		a9 = l
		aK = n
		goto D
	}
	if uint32(n) < 4 {
		a9 = l
		aK = n
		goto D
	}
	aJ = l
	a7 = n
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dh = *(*int32)(unsafe.Add(b, uint32(aJ)))
	b9 = dh ^ E&255*16843009
	ca = -2139062144
	if (16843008-b9|b9)&ca != ca {
		N = aJ
		O = a7
		goto j
	}
	cb = aJ + 4
	a8 = a7 + -4
	if 3 < uint32(a8) {
		aJ = cb
		a7 = a8
		goto aB
	}
	a9 = cb
	aK = a8
D:
	if aK == 0 {
		goto q
	}
	N = a9
	O = aK
	goto j
C:
	y = base.B2i32(x != b0)
	l = c
	n = x
	goto c
ax:
	aj = x + -1
	b1 = 0
	b2 = base.B2i32(aj != b1)
	ak = c + 1
	if ak&3 == b1 {
		y = b2
		l = ak
		n = aj
		goto c
	}
	if aj == 0 {
		y = b2
		l = ak
		n = aj
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if dd == E&255 {
		N = ak
		O = aj
		goto j
	}
	al = x + -2
	b3 = 0
	b4 = base.B2i32(al != b3)
	am = c + 2
	if am&3 == b3 {
		y = b4
		l = am
		n = al
		goto c
	}
	if al == 0 {
		y = b4
		l = am
		n = al
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if de == E&255 {
		N = am
		O = al
		goto j
	}
	an = x + -3
	b5 = 0
	b6 = base.B2i32(an != b5)
	b7 = 3
	ao = c + b7
	if ao&b7 == b5 {
		y = b6
		l = ao
		n = an
		goto c
	}
	if an == 0 {
		y = b6
		l = ao
		n = an
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if df == E&255 {
		N = ao
		O = an
		goto j
	}
	b8 = x + -4
	y = base.B2i32(b8 != 0)
	l = c + 4
	n = b8
	goto c
az:
	cd = cc + -1
	if cd != 0 {
		aL = aL + 1
		cc = cd
		goto ay
	}
	goto q
V:
	ds = m.G0
	av = ds - 1024
	m.G0 = av
	if uint32(t-c) <= uint32(e+-1) {
		goto r
	}
	aP = 0
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aP != 1024 {
		goto aD
	}
	bh = r
	aQ = e
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aQ == 0 {
		goto aF
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(bh))))
	*(*int32)(unsafe.Add(b, uint32(av+dt<<2))) = aQ
	bh = bh + 1
	aQ = aQ + -1
	goto aE
s:
	R = 0
	goto aa
d:
	if A == 0 {
		goto s
	}
	do = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if do == F&255 {
		bc = p
		aN = q
		goto E
	}
	if uint32(q) < 4 {
		bc = p
		aN = q
		goto E
	}
	aM = p
	ba = q
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dp = *(*int32)(unsafe.Add(b, uint32(aM)))
	cs = dp ^ F&255*16843009
	ct = -2139062144
	if (16843008-cs|cs)&ct != ct {
		P = aM
		Q = ba
		goto h
	}
	cu = aM + 4
	bb = ba + -4
	if 3 < uint32(bb) {
		aM = cu
		ba = bb
		goto aG
	}
	bc = cu
	aN = bb
E:
	if aN == 0 {
		goto s
	}
	P = bc
	Q = aN
	goto h
v:
	A = base.B2i32(z != cj)
	p = o
	q = z
	goto d
X:
	ap = z + -1
	ck = 0
	cl = base.B2i32(ap != ck)
	aq = o + 1
	if aq&3 == ck {
		A = cl
		p = aq
		q = ap
		goto d
	}
	if ap == 0 {
		A = cl
		p = aq
		q = ap
		goto d
	}
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if dl == F&255 {
		P = aq
		Q = ap
		goto h
	}
	ar = z + -2
	cm = 0
	cn = base.B2i32(ar != cm)
	as = o + 2
	if as&3 == cm {
		A = cn
		p = as
		q = ar
		goto d
	}
	if ar == 0 {
		A = cn
		p = as
		q = ar
		goto d
	}
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if dm == F&255 {
		P = as
		Q = ar
		goto h
	}
	at = z + -3
	co = 0
	cp = base.B2i32(at != co)
	cq = 3
	au = o + cq
	if au&cq == co {
		A = cp
		p = au
		q = at
		goto d
	}
	if at == 0 {
		A = cp
		p = au
		q = at
		goto d
	}
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if dn == F&255 {
		P = au
		Q = at
		goto h
	}
	cr = z + -4
	A = base.B2i32(cr != 0)
	p = o + 4
	q = cr
	goto d
Z:
	cw = cv + -1
	if cw != 0 {
		aO = aO + 1
		cv = cw
		goto Y
	}
	goto s
ad:
	bg = cy - cz
	goto w
aH:
	ax = cD
	goto k
F:
	m.G0 = av + 1024
	goto aH
r:
	cD = 0
	goto F
aD:
	*(*int32)(unsafe.Add(b, uint32(av+aP))) = e + 1
	aP = aP + 4
	goto aC
aF:
	cC = t - e
	G = c
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(cC) < uint32(G) {
		goto r
	}
	aw = 0
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == aw {
		cD = G
		goto F
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint32(r+aw))))
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(G+aw))))
	if du == dv {
		aw = aw + 1
		goto aJ
	}
	if G == cC {
		goto r
	}
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(G+e))))
	dx = *(*int32)(unsafe.Add(b, uint32(av+dw<<2)))
	G = G + dx
	goto aI
as:
	cG = aI
	goto at
av:
	m.StepsLeft = a - 1
	Fn5416(m, ai)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto g
	}
	goto e
	goto e
}
func Fn1458(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, aI, c, O, aJ, P, s, aK, aL, Q, aM, aN, t, aO, aP, R int32
	var aQ, aR, S, aS, u, aT, T, U, aU, aV, aW, g, V, W, aX, l int32
	var X, Y, aY, v, Z, w, n, aa, x, ab, ac, ad, aZ, f, o, e int32
	var d, i, y, a0, z, ae, af, a1, ag, A, ah, ai, aj, a2, ak, a3 int32
	var al, B, am, an, a4, h, a5, C, D, E, ao, ap, aq, ar, as, F int32
	var a6, k, p, q, at, au, av, aw, ax, j, G, H, I, a7, a8, ay int32
	var a9, ba, bb, r, J, bc, K, L, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, bd int32
	N = 0
	aI = m.G0
	c = aI - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = N
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O&-2 == 2 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn3420(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	P = 0
	aE = 1
	aF = N
	aG = P
	aH = P
m:
	m.StepsLeft = a - 1
	Fn3421(m, aE, aH, 0, aF, aG)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
l:
	s = l0 + 48
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aK != 6 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aL
o:
	t = l0 + 64
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aO != 6 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = aP
q:
	if O != 2 {
		goto r
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(b, uint32(S)+12))
	aa = aS
	x = S
	ab = 0
s:
	ac = x + 16
	ad = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	f = ac + aa
	o = x
	e = ac + ab
	d = aZ
	i = ad
f:
	y = i + 16
	switch d {
	case 0:
		K = f
		L = o
		goto c
	case 1:
		goto t
	default:
	}
	A = f - e
	ah = 0
	if ah < A {
		goto u
	}
	ai = ah
v:
	if uint32(ai) < uint32(d) {
		goto d
	}
	if A < 1024 {
		goto w
	}
	if 2 < uint32(d) {
		goto x
	}
w:
	aj = d + -2
	a2 = int32(*(*int8)(unsafe.Add(b, uint32(i)+16)))
	ak = d + -1
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(y+ak))))
	al = f - d
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = al - e + 1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B != 0 {
		goto A
	}
	h = 0
B:
	if h == 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(h+ak))))
	if a3&255 != a5 {
		goto C
	}
	C = 0
	if aj == C {
		F = C
		goto g
	}
	D = i + 17
	E = h + 1
	ao = aj
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ap != aq {
		goto E
	}
	ar = 1
	as = ao + -1
	if as != 0 {
		D = D + ar
		E = E + ar
		ao = as
		goto D
	}
	F = C
g:
	if F == 0 {
		K = h
		L = o
		goto c
	}
C:
	if uint32(e) <= uint32(h) {
		al = h + -1
		goto y
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
a:
	m.StepsLeft = a
	return
h:
	aE = 9
	aF = aB
	aG = aC
	aH = aD
	goto m
i:
	aB = 4
	aC = az
	aD = aA
	goto h
n:
	Q = 1
	m.StepsLeft = a - 1
	aM = Fn3453(m, s, c+8, Q)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		az = s
		aA = Q
		goto i
	}
	goto o
p:
	R = 2
	m.StepsLeft = a - 1
	aQ = Fn3453(m, t, c+12, R)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		az = t
		aA = R
		goto i
	}
	goto q
r:
	u = l0 + 80
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aT != 4 {
		goto F
	}
	T = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = T
	g = T
G:
	if g < 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+8))
	W = *(*int32)(unsafe.Add(b, uint32(V)+12))
	if uint32(g) <= uint32(W) {
		aa = W
		x = V
		ab = g
		goto s
	}
	m.StepsLeft = a - 1
	Fn3433(m, 3, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
F:
	U = 3
	m.StepsLeft = a - 1
	aU = Fn3446(m, u, c+4, U)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		aB = 0
		aC = u
		aD = U
		goto h
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+4))
	g = aW
	goto G
H:
	if g == -2147483648 {
		goto I
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	X = *(*int32)(unsafe.Add(b, uint32(l)+12))
	Y = 0 - g
	if uint32(Y) <= uint32(X) {
		goto J
	}
I:
	m.StepsLeft = a - 1
	Fn3433(m, 3, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
J:
	v = l + 16
	Z = v + X
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	n = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if uint32(Y) < uint32(n) {
		f = Z
		o = l
		e = v
		d = n
		i = w
		goto f
	}
	f = Z + g + n
	o = l
	e = v
	d = n
	i = w
	goto f
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = K - L + -16
	goto b
j:
	if J == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(b, uint32(c)+8))
	K = J
	L = bc
	goto c
t:
	a0 = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	z = f - e
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z != 0 {
		goto L
	}
	ag = 0
M:
	J = ag
	goto j
N:
	ag = af
	goto M
L:
	ae = z + -1
	af = ae + e
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if a1 != a0&255 {
		z = ae
		goto K
	}
	goto N
u:
	ai = A
	goto v
x:
	a6 = m.G0
	k = a6 - 1024
	m.G0 = k
	if uint32(f-e) <= uint32(d+-1) {
		r = 0
		goto e
	}
	p = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p != 1024 {
		goto P
	}
	q = d
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = -1
	au = q + at
	if at < au {
		goto R
	}
	av = f
	aw = d
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = 0
	j = av - aw
	if uint32(j) < uint32(e) {
		r = ax
		goto e
	}
	G = j
	H = d
	I = y
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H != 0 {
		goto U
	}
	r = j
e:
	m.G0 = k + 1024
	J = r
	goto j
V:
	h = an
	goto B
A:
	am = B + -1
	an = am + e
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if a4 != a2&255 {
		B = am
		goto z
	}
	goto V
E:
	F = ap - aq
	goto g
P:
	*(*int32)(unsafe.Add(b, uint32(k+p))) = d + 1
	p = p + 4
	goto O
R:
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(i+15+q))))
	*(*int32)(unsafe.Add(b, uint32(k+bb<<2))) = q
	q = au
	goto Q
k:
	if j == e {
		r = ax
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(j+-1))))
	ba = *(*int32)(unsafe.Add(b, uint32(k+a9<<2)))
	av = j
	aw = ba
	goto S
U:
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	ay = 1
	if a8 == a7 {
		G = G + ay
		H = H + -1
		I = I + ay
		goto T
	}
	goto k
	goto k
}
func Fn1501(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, y, z, A, R, o, p, S, T, B, U, V, C, W, D int32
	var E, F, X, Y, q, r, s, t, Z, g, G, u, H, f, h, aa int32
	var I, ab, J, K, L, ac, ad, ae, v, j, af, N, ag, e, c, O int32
	var ah, ai, aj, ak, k, al, w, x, am, an, ao, i, l, n, P, ap int32
	Q = m.G0
	d = Q - 16
	m.G0 = d
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = -3
	if uint32(A) < uint32(z+A) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3420(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	q = o
	r = y
	s = o
	t = o
e:
	m.StepsLeft = b - 1
	Fn3421(m, r, s, 0, q, t)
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
d:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = g + 16
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = G + u
	f = G
	h = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H) <= uint32(f) {
		goto k
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch aa + -10 {
	case 0:
		goto l
	default:
		K = f
		L = h
	case 3:
		I = 10
		goto f
	}
m:
	f = K + 1
	h = L
	goto j
i:
	p = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 6 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = T
o:
	C = 1
	if z == C {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch W + -2 {
	case 0:
		goto p
	case 1:
		D = C
		goto g
	default:
	}
	E = 2
	F = l0 + 64
	m.StepsLeft = b - 1
	X = Fn3443(m, F, d+11, E)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto d
	}
	q = 2
	r = 9
	s = E
	t = F
	goto e
a:
	m.StepsLeft = b
	return
n:
	B = 1
	m.StepsLeft = b - 1
	U = Fn3453(m, p, d+12, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto o
	}
	q = 4
	r = 9
	s = B
	t = p
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(D)
	goto d
p:
	D = 0
	goto g
k:
	if h != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ac&64 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto c
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ab == I {
		goto s
	}
	J = f
t:
	K = J
	L = h + 1
	goto m
l:
	I = 13
	goto f
s:
	J = f + 1
	goto t
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if ae != 0 {
		goto u
	}
	v = 4
v:
	m.StepsLeft = b - 1
	j = Fn5419(m, h, v, u&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v*h + u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	N = 16
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = j + N
	c = ag + N
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H) <= uint32(c) {
		goto x
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O + -10 {
	case 0, 3:
		goto y
	default:
		i = e
		l = O
		n = c
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(l)
	P = 1
	e = i + P
	c = n + P
	goto w
r:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto c
u:
	v = 6
	goto v
x:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto c
y:
	ah = 114
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ah)
	ai = 25148
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if aj == 1 {
		goto z
	}
	k = e + 3
A:
	al = 62
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(al)
	w = k + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch x + -10 {
	case 0:
		goto B
	default:
		i = w
		l = x
		n = c
		goto b
	case 3:
		goto C
	}
z:
	ak = 12064
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(ak)
	k = e + 5
	goto A
h:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(x)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = k + 2
	l = ao
	n = c + 1
	goto b
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if an == 13 {
		goto h
	}
	i = w
	l = 10
	n = c
	goto b
C:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if am == 10 {
		goto h
	}
	i = w
	l = 13
	n = c
	goto b
}
func Fn1523(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, au, c, p, av, G, q, aw, ax, H, ay, az, r, aA, aB, I int32
	var aC, aD, s, aE, aF, J, aG, aH, t, aI, aJ, K, L, N, aK, aL int32
	var O, aM, P, Q, R, aN, aO, u, aP, v, S, h, w, T, U, x int32
	var g, aQ, aR, V, W, X, d, Y, Z, i, e, j, f, aS, y, aa int32
	var ab, z, ac, ad, ae, af, ag, A, ah, B, C, D, aT, aU, ai, aj int32
	var ak, E, al, am, an, F, ao, ap, k, l, n, aq, ar, as, at, aV int32
	o = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(p+-6) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3420(m, 3, 5)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	G = 0
	aq = 1
	ar = o
	as = G
	at = G
k:
	m.StepsLeft = b - 1
	Fn3421(m, aq, ar, 0, as, at)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	q = l0 + 48
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw != 6 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
m:
	r = l0 + 64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA != 6 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
o:
	s = l0 + 80
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aE != 4 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
q:
	if p != 3 {
		goto r
	}
	v = 0
s:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = *(*int32)(unsafe.Add(a, uint32(S)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if -1 < w {
		g = w
		goto t
	}
	T = h + w
	U = 0
	if U < T {
		goto u
	}
	x = U
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	g = x
t:
	if uint32(g) <= uint32(h) {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8560744, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	aq = 9
	ar = k
	as = l
	at = n
	goto k
e:
	k = ao
	l = 4
	n = ap
	goto c
l:
	H = 1
	m.StepsLeft = b - 1
	ay = Fn3453(m, q, c+28, H)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		ao = H
		ap = q
		goto e
	}
	goto m
n:
	I = 2
	m.StepsLeft = b - 1
	aC = Fn3453(m, r, c+24, I)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		ao = I
		ap = r
		goto e
	}
	goto o
p:
	J = 3
	m.StepsLeft = b - 1
	aG = Fn3446(m, s, c+20, J)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto q
	}
	k = J
	l = 0
	n = s
	goto c
r:
	t = l0 + 96
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aI + -1 {
	case 0:
		K = 0
		L = 1
		goto f
	default:
	case 3:
		goto x
	}
	N = 4
	m.StepsLeft = b - 1
	aK = Fn3446(m, t, c+16, N)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto y
	}
	k = N
	l = 1
	n = t
	goto c
g:
	if p != 5 {
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aM + -2 {
	case 0:
		goto z
	case 1:
		P = 1
		goto h
	default:
	}
	Q = 5
	R = l0 + 112
	m.StepsLeft = b - 1
	aN = Fn3443(m, R, c+15, Q)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto d
	}
	k = Q
	l = 2
	n = R
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	O = L
	goto g
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	K = aJ
	L = 0
	goto f
y:
	O = 0
	goto g
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if O|base.B2i32(0 < u) != 0 {
		v = u
		goto s
	}
	if u != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(P)
	goto d
z:
	P = 0
	goto h
A:
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
u:
	x = T
	goto v
w:
	if v != 0 {
		d = v
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	W = h - g
	if uint32(W) < uint32(V) {
		goto C
	}
	X = W
D:
	d = X
B:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = 16
	i = Y + Z
	e = h - g
	j = S + g + Z
	f = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if aS != 0 {
		goto E
	}
	if j != i {
		goto F
	}
	ag = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto b
C:
	X = V
	goto D
E:
	if j != i {
		goto H
	}
	F = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
F:
	if uint32(e) < uint32(f) {
		goto I
	}
	y = f
J:
	if uint32(d) < uint32(y) {
		goto K
	}
	aa = y
L:
	m.StepsLeft = b - 1
	ab = Fn7207(m, j, i, aa)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		af = ab
		goto M
	}
	if uint32(d) < uint32(f) {
		goto N
	}
	z = f
O:
	if uint32(e) < uint32(z) {
		goto P
	}
	ac = 1
Q:
	if uint32(d) < uint32(e) {
		goto R
	}
	ad = e
S:
	if ad == z {
		goto T
	}
	ae = ac
U:
	af = ae
M:
	ag = af
	goto G
I:
	y = e
	goto J
K:
	aa = d
	goto L
N:
	z = d
	goto O
P:
	ac = -1
	goto Q
R:
	ad = d
	goto S
T:
	ae = 0
	goto U
H:
	if uint32(e) < uint32(f) {
		goto V
	}
	A = f
W:
	if uint32(d) < uint32(A) {
		goto X
	}
	ah = A
Y:
	B = j
	C = i
	D = ah
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto aa
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ai = 1
	m.StepsLeft = b - 1
	aj = Fn7086(m, aT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ak = Fn7086(m, aU)
	a = m.M
	b = m.StepsLeft
	if aj == ak {
		B = B + ai
		C = C + ai
		D = D + -1
		goto Z
	}
	F = aj - ak
	goto i
V:
	A = e
	goto W
X:
	ah = d
	goto Y
aa:
	if uint32(d) < uint32(f) {
		goto ab
	}
	E = f
ac:
	if uint32(e) < uint32(E) {
		goto ad
	}
	al = 1
ae:
	if uint32(d) < uint32(e) {
		goto af
	}
	am = e
ag:
	if am == E {
		goto ah
	}
	an = al
ai:
	F = an
	goto i
ab:
	E = d
	goto ac
ad:
	al = -1
	goto ae
af:
	am = d
	goto ag
ah:
	an = 0
	goto ai
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, ah, B, C, D, E, ai, aj, F, ak, p, q, G, e, d int32
	var j, H, f, al, am, an, ao, ap, aq, ar, as, g, at, I, r, au int32
	var J, s, av, K, t, aw, L, u, ax, N, v, ay, O, P, az, w int32
	var Q, aA, R, S, n, aB, x, aC, aD, k, aE, T, U, aF, h, aG int32
	var aH, aI, aJ, V, aK, y, z, i, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, W, X, Y, Z, l, aV, aa, ab, aW, aX, aY, aZ, a0, a1 int32
	var A, a2, o, ac, a3, a4, a5, a6, ad, a7, ae, a8, a9, ba, bb, bc int32
	var bd, be, af int32
	ag = m.G0
	c = ag - 96
	m.G0 = c
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if ah != 0 {
		af = 0
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = B | 128
	C = 1
	D = l1 + 8
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	m.StepsLeft = b - 1
	F = m.T0[aj].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = 8462775
	q = 6
	G = 0
	e = 5381
	d = G
	j = G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = q + j
	if uint32(H) < 8 {
		goto m
	}
	f = 33
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[22]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	e = (((((((e*f+al)*f+am)*f+an)*f+ao)*f+ap)*f+aq)*f+ar)*f + as
	d = d + 8
	j = j + -8
	goto l
e:
	m.G0 = c + 96
	m.StepsLeft = b
	return af
b:
	m.StepsLeft = b - 1
	i = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+22)) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aN
	aO = int32(*(*uint16)(unsafe.Add(a, _consts[30])))
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	aQ = Fn4845(m, l2, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aS = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	aT = Fn4845(m, l3, aS)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 265
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aT
	if l4 != 0 {
		goto n
	}
	X = l3
	Y = C
o:
	Z = 0
	m.StepsLeft = b - 1
	l = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(l))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aa = 2
	if l5&aa != 0 {
		goto p
	}
	ab = aa
q:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	m.StepsLeft = b - 1
	aW = Fn4815(m, D, c+80, c+64, 4, c, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	switch aW + 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		o = Z
	}
c:
	ac = c + 32
	if l4 == 0 {
		goto t
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if a3 != 4 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = a4
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ad
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a7 == 0 {
		goto w
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn6840(m, ae, 2, 8493002, ae)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
w:
	if y != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn5111(m, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
x:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, ac)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		be = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = be&-129 | B&128
		af = o
		goto e
	}
a:
	m.StepsLeft = b
	return 0
y:
	if k == 0 {
		y = C
		z = 0
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aE != 12 {
		h = k
		goto z
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aF == T {
		y = 1
		z = T
		goto b
	}
	h = U
z:
	m.StepsLeft = b - 1
	Fn5095(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	aJ = aI | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(aJ)
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 1
	y = 0
	z = h
	goto b
m:
	g = p - j
	switch H {
	default:
		w = e
	case 1:
		goto A
	case 2:
		N = e
		v = g
		goto f
	case 3:
		goto B
	case 4:
		K = e
		t = g
		goto g
	case 5:
		goto C
	case 6:
		I = e
		r = g
		goto h
	case 7:
		goto D
	}
E:
	Q = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	R = Q + (aA|w)<<2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != -1 {
		goto G
	}
	k = 0
H:
	goto y
i:
	az = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	w = O*33 + az
	goto E
f:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	O = N*33 + ay
	P = v + 1
	goto i
j:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	N = L*33 + ax
	v = u + 1
	goto f
g:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = K*33 + aw
	u = t + 1
	goto j
k:
	av = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	K = J*33 + av
	t = s + 1
	goto g
h:
	au = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	J = I*33 + au
	s = r + 1
	goto k
D:
	at = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	I = e*33 + at
	r = p - j + 1
	goto h
A:
	O = e
	P = g
	goto i
B:
	L = e
	u = g
	goto j
C:
	J = e
	s = g
	goto k
G:
	n = Q + S
	aB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aB != w|-2147483648 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aC != q {
		goto d
	}
	m.StepsLeft = b - 1
	aD = Fn7207(m, x+16, p, q)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		k = n
		goto H
	}
d:
	R = n + 12
	goto F
n:
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	X = W
	Y = 4
	goto o
p:
	ab = 3
	goto q
r:
	A = 0
	m.StepsLeft = b - 1
	Fn6840(m, A, 2, 8452594, A)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	o = A
	goto c
s:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aZ == 0 {
		o = Z
		goto c
	}
	m.StepsLeft = b - 1
	Fn5108(m, c+64)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	o = a1
	goto c
u:
	m.StepsLeft = b - 1
	a5 = Fn5109(m, ac, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = a5
	goto v
}
func Fn1632(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	a := m.M
	var o, p, q, r, s, t, u, l, v, w, x, y, n, ac, ad, b int32
	var c, z, ae, A, af, B, ag, C, ah, D, ai, E, aj, F, ak, G int32
	var al, H, am, an, ao, ap, aq, ar, as, at, I, f, g, J, h, K int32
	var au, i, L, j, N, d, O, av, P, Q, aw, R, S, ax, T, U int32
	var V, ay, k, W, az, X, aA, Y, aB, Z, aC, aa, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, ab int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	p = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	r = 16
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	t = 24
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	l = o<<(uint(p)%32) | q<<(uint(r)%32) | s<<(uint(t)%32) | u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	n = v<<(uint(p)%32) | w<<(uint(r)%32) | x<<(uint(t)%32) | y
	if l|n == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if n != ac {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if l == ad {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = n
	b = 1
	c = 508
	z = w << (uint(b) % 32) & c
	ae = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	A = x << (uint(b) % 32) & c
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	B = v << (uint(b) % 32) & c
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	C = y << (uint(b) % 32) & c
	ah = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[35])))
	D = s << (uint(b) % 32) & c
	ai = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36])))
	E = q << (uint(b) % 32) & c
	aj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	F = o << (uint(b) % 32) & c
	ak = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	G = u << (uint(b) % 32) & c
	al = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	H = ae | af | ag | ah | ai | aj | ak | al
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[41])))
	ao = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42])))
	ap = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	ar = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	as = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[47])))
	I = am | an | ao | ap | aq | ar | as | at
	f = -16
	g = l1 + 76
	J = 0
	h = l1 + 264
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if f != 0 {
		K = -64
		au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
		i = J + au
		L = 28 - i
		j = int32(int64(int32(uint32(I)>>(uint(L)%32))) | int64(I<<(uint(i)%32)))
		N = 12
		d = 508
		O = int32(uint32(j)>>(uint(N)%32)) & d
		av = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[49])))
		P = 19
		Q = int32(uint32(j)>>(uint(P)%32)) & d
		aw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
		R = 5
		S = int32(uint32(j)>>(uint(R)%32)) & d
		ax = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[51])))
		T = 127
		U = 2
		V = j & T << (uint(U) % 32)
		ay = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
		k = int32(int64(int32(uint32(H)>>(uint(L)%32))) | int64(H<<(uint(i)%32)))
		W = int32(uint32(k)>>(uint(P)%32)) & d
		az = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
		X = int32(uint32(k)>>(uint(N)%32)) & d
		aA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
		Y = int32(uint32(k)>>(uint(R)%32)) & d
		aB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[55])))
		Z = k & T << (uint(U) % 32)
		aC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[56])))
		aa = av | aw | ax | ay | az | aA | aB | aC
		*(*int32)(unsafe.Add(a, uint32(g+K))) = aa
		*(*int32)(unsafe.Add(a, uint32(h+K))) = aa
		aD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
		aE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
		aF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[59])))
		aG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[60])))
		aH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[61])))
		aI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[62])))
		aJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63])))
		aK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
		ab = aD | aE | aF | aG | aH | aI | aJ | aK
		*(*int32)(unsafe.Add(a, uint32(g))) = ab
		*(*int32)(unsafe.Add(a, uint32(h))) = ab
		f = f + 1
		g = g + 4
		J = i
		h = h + -4
		goto c
	}
b:
	m.StepsLeft = e
	return
}
func Fn1718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, f, Q, R, S, T int32
	var U, V, W, X, e, Y, g, Z, aa, ab, ac, d, ad, h, ae, af int32
	var ag, ah, i, ai, j, aj, k, l int32
	var n, o int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p, t, v, x, z, B, D, F, H, J, L, O, Q, S, ab, ag
	p = 0
	q = m.G0
	c = q - 400
	m.G0 = c
	r = 58
	*(*uint16)(unsafe.Add(a, _consts[65])) = uint16(r)
	s = 47
	*(*uint16)(unsafe.Add(a, _consts[66])) = uint16(s)
	m.StepsLeft = b - 1
	t = Fn240(m, 8524079, 19, 11246824, 1, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn240(m, 8524114, 14, 11246826, 1, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn238(m, 8532386, 10, 128, 1, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn238(m, 8523901, 8, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn238(m, 8528763, 9, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn238(m, 8528860, 12, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn238(m, 8531526, 13, 4096, 1, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	H = Fn238(m, 8520579, 11, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn238(m, 8524596, 12, 1073741824, 1, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn238(m, 8522754, 20, 1073746108, 1, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn238(m, 8530150, 22, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 1
	m.StepsLeft = b - 1
	Q = Fn238(m, 8530126, 23, f, f, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn238(m, 8531540, 17, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	base.MemoryFill(m, c+72, U, int32(328))
	V = *(*int32)(unsafe.Add(a, _consts[67]))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, 8390953, 9, 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 9205392
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = W
	m.StepsLeft = b - 1
	e = Fn3526(m, c+72, 0, 536879136)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+152))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	ab = Fn3541(m, e, aa, c+56, 129, g, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	m.StepsLeft = b - 1
	d = Fn5420(m, 24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(h)
	ae = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	o = 4389456576512
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	m.StepsLeft = b - 1
	ag = Fn3541(m, e, d, c+32, 129, h, c+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	j = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	k = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = e
	l = 11246832
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = l
	base.MemoryCopy(m, l, int32(10147600), int32(104))
	*(*int32)(unsafe.Add(a, _consts[71])) = 79
	*(*int32)(unsafe.Add(a, _consts[72])) = 479
	*(*int32)(unsafe.Add(a, _consts[73])) = k
	m.G0 = c + 400
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1744(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, l, n, T, ar, as, d, at, D, t, j, c, k, h, o, p int32
	var e, U, V, E, F, W, au, u, X, Y, v, av, w, Z, aa, x int32
	var aw, y, ab, ac, z, ax, ad, i, f, g, ay, G, K, az, ae, af int32
	var ag, L, N, H, q, r, I, ah, aA, ai, O, aB, aC, aj, aD, aE int32
	var aF, ak, aG, aH, aI, aJ, A, aK, aL, s, aM, al, am, aN, aO, B int32
	var an, aP, C, J, P, Q, R, S, ao int32
	var ap int64
	aq = m.G0
	l = aq - 32
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(n) <= uint32(T+-3) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	m.StepsLeft = b - 1
	Fn5355(m, 8421997, l)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, _consts[19]))
	S = as
h:
	m.G0 = l + 32
	m.StepsLeft = b
	return S
o:
	ap = 1
	m.StepsLeft = b - 1
	d = Fn5419(m, 2, n, 24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n << 1
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	t = d + 16
	j = D
	c = D
	k = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(j) {
		goto q
	}
	h = l0 + 16 + j
	o = n - j
	m.StepsLeft = b - 1
	p = Fn7141(m, 0, h, o)
	a = m.M
	b = m.StepsLeft
	if p < 0 {
		P = j
		Q = c
		R = k
		goto i
	}
	if uint32(p) < 2 {
		goto r
	}
	if p == 0 {
		goto s
	}
	base.MemoryCopy(m, t+c, h, p)
s:
	P = j + p + -1
	Q = p + c
	R = k
i:
	j = P + 1
	c = Q
	k = R
	goto p
c:
	m.StepsLeft = b
	return 0
e:
	*(*uint8)(unsafe.Add(a, uint32(t+C))) = uint8(e)
	P = j
	Q = C + 1
	R = J
	goto i
b:
	aP = 92
	*(*uint8)(unsafe.Add(a, uint32(t+c))) = uint8(aP)
	C = c + 1
	J = k
	goto e
j:
	an = e + -96
	if 30 < uint32(an) {
		goto t
	}
	if int32(1)<<(uint(an)%32)&2013265921 != 0 {
		goto b
	}
t:
	if uint32(e+-91) < 4 {
		goto b
	}
	if e == 10 {
		goto b
	}
	if e != 255 {
		C = c
		J = k
		goto e
	}
	goto b
q:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(t+c))) = uint8(aC)
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	if uint32(c) <= uint32(aj+1) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aj
	m.StepsLeft = b - 1
	Fn5355(m, 8421941, l+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE&64 != 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
k:
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	S = aH
	goto h
r:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	U = e + -34
	if 29 < uint32(U) {
		goto j
	}
	V = int32(1) << (uint(U) % 32)
	if V&905970134 != 0 {
		goto b
	}
	if V&33 == 0 {
		goto j
	}
	if k != 0 {
		goto v
	}
	E = h + 1
	F = o + -1
	W = 0
	if E&3 == W {
		goto l
	}
	if F == 0 {
		goto l
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if au != e&255 {
		goto w
	}
	q = E
	r = F
d:
	I = q
	ah = r
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aA != e&255 {
		goto y
	}
	O = I
z:
	if O == 0 {
		goto b
	}
	C = c
	J = O
	goto e
v:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aB != e {
		goto b
	}
	C = c
	J = 0
	goto e
f:
	O = 0
	goto z
a:
	if i == 0 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ay == e&255 {
		N = f
		H = g
		goto m
	}
	if uint32(g) < 4 {
		N = f
		H = g
		goto m
	}
	G = f
	K = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	ae = az ^ e&255*16843009
	af = -2139062144
	if (16843008-ae|ae)&af != af {
		q = G
		r = K
		goto d
	}
	ag = G + 4
	L = K + -4
	if 3 < uint32(L) {
		G = ag
		K = L
		goto A
	}
	N = ag
	H = L
m:
	if H == 0 {
		goto f
	}
	q = N
	r = H
	goto d
l:
	i = base.B2i32(F != W)
	f = E
	g = F
	goto a
w:
	u = o + -2
	X = 0
	Y = base.B2i32(u != X)
	v = h + 2
	if v&3 == X {
		i = Y
		f = v
		g = u
		goto a
	}
	if u == 0 {
		i = Y
		f = v
		g = u
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av == e&255 {
		q = v
		r = u
		goto d
	}
	w = o + -3
	Z = 0
	aa = base.B2i32(w != Z)
	ao = 3
	x = h + ao
	if x&ao == Z {
		i = aa
		f = x
		g = w
		goto a
	}
	if w == 0 {
		i = aa
		f = x
		g = w
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aw == e&255 {
		q = x
		r = w
		goto d
	}
	y = o + -4
	ab = 0
	ac = base.B2i32(y != ab)
	z = h + 4
	if z&3 == ab {
		i = ac
		f = z
		g = y
		goto a
	}
	if y == 0 {
		i = ac
		f = z
		g = y
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax == e&255 {
		q = z
		r = y
		goto d
	}
	ad = o + -5
	i = base.B2i32(ad != 0)
	f = h + 5
	g = ad
	goto a
y:
	ai = ah + -1
	if ai != 0 {
		I = I + 1
		ah = ai
		goto x
	}
	goto f
u:
	if 4097 <= uint64(base.I64_extend_i32_u(n)<<(uint(ap)%64)|ap-base.I64_extend_i32_u(c)) {
		goto B
	}
	B = d
g:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	S = B
	goto h
B:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aI&64 != 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	A = Fn5417(m, d, c&-8+24)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aL & -513
	B = A
	goto g
n:
	m.StepsLeft = b - 1
	s = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	al = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	am = c + 1
	if am == al {
		goto C
	}
	base.MemoryCopy(m, s+16, t, am)
C:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		B = s
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + -1
	B = s
	goto g
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, n, f, d, w, x, y, z, A, B, C, D, o, E, p int32
	var j, F, G, H, I, J, K, L, q, r, g, N, O, P, Q, R int32
	var s, h, k, S, e, T, l, U, V, W, X, Y, Z, t, aa, ab int32
	var ac, ad, u, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, i, ap int32
	var aq, ar int64
	v = m.G0
	c = v - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = n | 128
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(x)
	aq = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	A = Fn4820(m, z, d, c+64, 1, c+48)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	o = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if p == 0 {
		goto c
	}
	j = -1
	if A != j {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568737, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = j
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ap&-129 | n&128
	m.G0 = c + 80
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	i = -1
	goto b
h:
	switch p + -2 {
	case 0:
		i = j
		goto b
	default:
	case 4:
		goto e
	}
	m.StepsLeft = b - 1
	J = Fn5117(m, c+64)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = j
	goto b
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if g == q {
		k = q
		goto f
	}
	if uint32(l2) < uint32(g) {
		goto i
	}
	s = r
	h = g
j:
	if h == 0 {
		k = h
		goto f
	}
	base.MemoryCopy(m, l1, s+16, h)
	k = h
f:
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(l)
	ar = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ar
	U = int32(*(*uint16)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	W = Fn4820(m, V, e, c+64, l, l)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	t = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	if W != -1 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	u = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad + u
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8530292, c+u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	ag = af | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(ag)
	goto c
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g - l2
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8398612, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+64))
	s = R
	h = l2
	goto j
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ah == 0 {
		ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
		aj = ai | 8
		*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(aj)
		goto c
	}
	m.StepsLeft = b - 1
	ak = Fn5140(m, c+64)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto l
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	an = am | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(an)
l:
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	i = k
	goto b
}
func Fn1893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, d, j, k, l, n, e, o, f, p, q, c, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, h, F, G int32
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch g + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 17, 18, 19, 20, 21, 22, 45, 49, 50, 51, 52, 53, 54:
		goto g
	case 11, 12, 13, 14, 15, 16, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 46, 47, 48:
		goto d
	case 38:
		goto h
	default:
	}
	if g != 118 {
		goto d
	}
h:
	if l2-l1 <= 1 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	switch i + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto i
	default:
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, l1+1, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn1889(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn1889(m, l0, h, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn1889(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	v = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l3, 16)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(y)+28)) = w
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(z)+28))
	if A != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn1887(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(r)+20)) = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(s)+36)) = c
	if uint32(l2) <= uint32(c) {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if t == 93 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, c, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
l:
	c = e + 1
	goto f
i:
	d = l1 + 2
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(d) {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	switch j + -46 {
	case 0:
		goto n
	default:
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto o
	}
	m.StepsLeft = a - 1
	Fn1889(m, l0, d, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
n:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = l1
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(n)+32)) = l1
	e = d + 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(l2) {
		goto q
	}
	h = l2
	goto e
o:
	d = d + 1
	goto m
a:
	m.StepsLeft = a
	return 0
q:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch o + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
	default:
		h = e
		goto e
	}
	f = e + 1
	if !(uint32(f) < uint32(l2)) {
		c = l2
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch p + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		e = f
		goto p
	default:
		goto l
	}
k:
	m.StepsLeft = a
	return c + 1
j:
	m.StepsLeft = a - 1
	C = Fn1892(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return C
}
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, l, y, z, j, S, T, U, V, W, k, c, X, Y, q, Z int32
	var r, aa, s, A, ab, g, e, ac, ad, ae, B, h, C, af, D, ag int32
	var ah, ai, t, E, u, aj, ak, al, am, v, an, ao, ap, aq, F, G int32
	var ar, as, H, at, au, av, aw, ax, I, ay, J, az, w, aA, aB, aC int32
	var i, aD, aE, f, K, n, aF, L, o, aG, N, O, p, aH, P, aI int32
	var aJ, x, aK, Q, aL, d int32
	var aM int64
	R = m.G0
	l = R - 16
	m.G0 = l
	y = 2
	if l0 == 0 {
		d = y
		goto a
	}
	z = 0
	if base.B2i32(l2 == z) == base.B2i32(l3 != z) {
		d = y
		goto a
	}
	if l4 != 0 {
		goto n
	}
	c = 10433448
o:
	if l2 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X == 0 {
		goto q
	}
	d = 14
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return d
n:
	j = 0
	if l4 == j {
		k = j
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if S == 0 {
		k = j
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if T == 0 {
		k = j
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if U == 0 {
		k = j
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if V == 0 {
		k = j
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	k = base.B2i32(W != 0)
g:
	if k == 1 {
		c = l4
		goto o
	}
	d = 10
	goto a
h:
	d = 1
	goto a
d:
	if l0 != 0 {
		goto r
	}
	E = 0
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aj != 1 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if u == ak {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, c, u)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	F = 36
u:
	*(*int32)(unsafe.Add(a, uint32(l0+F))) = 0
v:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if G == 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32))(m, c, G)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
j:
	if l2 != 0 {
		goto x
	}
	if E != 1 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if av == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
y:
	m.StepsLeft = b - 1
	aw = Fn1852(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if aw == 1 {
		goto z
	}
	I = 3
A:
	d = I
	goto a
p:
	switch l1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
		goto d
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Y == 0 {
		goto d
	}
	d = 15
	goto a
C:
	m.StepsLeft = b - 1
	C = Fn1912(m, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if C != 0 {
		d = C
		goto a
	}
	goto d
E:
	g = 0
	if l2 == g {
		h = g
		goto f
	}
	if l3 == 0 {
		h = g
		goto f
	}
	e = l2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(l3) {
		goto G
	}
	h = 1
f:
	if h == 0 {
		goto h
	}
	goto d
D:
	m.StepsLeft = b - 1
	A = Fn1910(m, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if A == 0 {
		goto d
	}
	d = A
	goto a
B:
	q = 0
	Z = m.G0
	r = Z - 16
	m.G0 = r
	if l2 == q {
		s = q
		goto k
	}
	if l3 == 0 {
		s = q
		goto k
	}
	m.StepsLeft = b - 1
	aa = Fn1875(m, r+12, l2, l3)
	a = m.M
	b = m.StepsLeft
	s = base.B2i32(aa == 0)
k:
	m.G0 = r + 16
	if s != 0 {
		goto d
	}
	goto h
c:
	m.StepsLeft = b
	return 0
G:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ac + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		B = e
	default:
		h = g
		goto f
	case 4:
		goto H
	}
I:
	e = B + 1
	goto F
H:
	if l3-e < 3 {
		h = g
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch ad + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		h = g
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	switch ae + -48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		B = e + 2
		goto I
	default:
		h = g
		goto f
	}
r:
	D = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag != 0 {
		t = D
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ah != 0 {
		t = D
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = base.B2i32(ai != 0)
l:
	E = t
	goto s
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if an != 1 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if v == ao {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32, int32))(m, c, v)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	F = 20
	goto u
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32, int32))(m, c, H)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto j
e:
	d = 0
	goto a
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ay != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	J = Fn1866(m, l0, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if J != 0 {
		d = J
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l2
	w = 3
	m.StepsLeft = b - 1
	aA = Fn1841(m, l0+16, l+8, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA == 0 {
		d = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	switch l1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
		goto e
	}
z:
	I = 0
	goto A
M:
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	goto e
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	x = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	if x == 0 {
		d = w
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn1911(m, x, l2, l3, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if Q == 0 {
		goto e
	}
	d = Q
	goto a
K:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, 4)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	if i == 0 {
		d = w
		goto a
	}
	aE = m.G0
	f = aE - 16
	m.G0 = f
	if i == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	if uint32(l3) <= uint32(l2) {
		goto b
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(K)
	m.StepsLeft = b - 1
	n = Fn1876(m, f+12, l2, l3)
	a = m.M
	b = m.StepsLeft
	if n == K {
		goto b
	}
	if uint32(l3) <= uint32(n) {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aF != 46 {
		goto b
	}
	L = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, L, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn1876(m, L, n+1, l3)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto b
	}
	if uint32(l3) <= uint32(o) {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aG != 46 {
		goto b
	}
	N = 1
	O = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, O, i+N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn1876(m, O, o+N, l3)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto b
	}
	if uint32(l3) <= uint32(p) {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aH != 46 {
		goto b
	}
	P = f + 12
	m.StepsLeft = b - 1
	Fn1873(m, P, i+2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aI = Fn1876(m, P, p+1, l3)
	a = m.M
	b = m.StepsLeft
	if aI != l3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1873(m, f+12, i+3)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = f + 16
	goto e
	goto e
}
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, i, R, j, k, l, n, S, T, o, U, V, W, p, X, Y int32
	var Z, q, r, e, d, s, aa, ab, f, t, c, u, v, w, x, ac int32
	var y, z, A, B, ad, C, D, ae, af, ag, E, ah, F, G, H, I int32
	var ai, aj, J, ak, al, am, K, g, L, N, O, P, Q int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if R != i {
		goto b
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == j {
		P = i
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l+n) <= uint32(S) {
		goto j
	}
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(T)
a:
	m.StepsLeft = b
	return 15
d:
	Q = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	m.StepsLeft = b
	return Q
e:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b
	return P
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(X) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Z) <= uint32(Y) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	q = 1
	r = p + -1
l:
	e = q
	d = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch e {
	case 0:
		goto m
	default:
	}
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l1 != 0 {
		goto o
	}
	c = t<<8 + d
p:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == 0 {
		goto q
	}
	v = c + -56320
	if 1023 < uint32(v) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + 1
	x = u<<10 + v + -56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ac+w<<2))) = x
g:
	e = 0
	goto f
j:
	o = l << 2
	if o == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, U+n<<2, k, o)
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + W
	goto b
k:
	q = 0
	r = h
	goto l
h:
	O = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N + 1
	P = O
	goto c
i:
	L = g + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(l3) <= uint32(L) {
		goto h
	}
	e = 1
	d = N
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(uint32(s) < uint32(l3)) {
		m.StepsLeft = b
		return 0
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) <= uint32(aa) {
		goto a
	}
	g = s
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(K) {
		goto d
	}
	g = K
	goto i
q:
	if c&-2048 == 55296 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ah+E<<2))) = c
	goto g
o:
	c = d<<8 | t
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == y {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(A+B) <= uint32(ad)) {
		C = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(C)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + C
		goto a
	}
	D = A << 2
	if D == 0 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ae+B<<2, z, D)
v:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + ag
	goto n
u:
	F = 56320
	if c&F != F {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(H+I) <= uint32(ai)) {
		aj = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aj)
		goto a
	}
	J = H << 2
	if J == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ak+I<<2, G, J)
w:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al + am
	goto g
	goto h
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, p, q, r, k, E, F, G, s, f, b, h, l, H, I, t int32
	var u, J, v, w, K, i, n, L, N, x, O, y, P, c, Q, o int32
	var g, z, R, A, B, S, d, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto h
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if q == p {
		c = j
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(k) < uint32(q) {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(E) < uint32(k) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = G<<6 | k&63
	c = j + -1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = c
	g = Q
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(l2) <= uint32(g) {
		goto j
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if z < -64 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
c:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = D
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(D)
e:
	m.StepsLeft = e
	return 2097151
f:
	m.StepsLeft = e
	return C
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	C = 3145727
	goto f
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	b = f & 255
	if -1 < f {
		C = b
		goto f
	}
	if 4294967263 < uint32(f) {
		goto l
	}
	if uint32(f) < 4294967234 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 31
	c = 1
	goto b
l:
	if 4294967279 < uint32(f) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 15
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != l2 {
		goto n
	}
	l = 2
	if b == 237 {
		goto o
	}
	if b != 224 {
		d = l
		goto a
	}
	H = 49056
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(H)
	d = l
	goto a
d:
	c = 2
	goto b
m:
	if 4294967284 < uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b & 7
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != l2 {
		goto p
	}
	n = 3
	switch b + -240 {
	case 0:
		goto q
	default:
		d = n
		goto a
	case 4:
		goto r
	}
n:
	if b == 237 {
		goto s
	}
	if b != 224 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((t+64)&255) < 224 {
		goto c
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + u
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J<<6 | t&63
	c = u
	goto b
o:
	I = 40832
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(I)
	d = l
	goto a
s:
	v = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -97 < v {
		goto c
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + w
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = K<<6 | v&31
	c = w
	goto b
p:
	switch b + -240 {
	case 0:
		goto t
	default:
		c = 3
		goto b
	case 4:
		goto u
	}
r:
	N = 36736
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(N)
	d = n
	goto a
q:
	L = 49040
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(L)
	d = n
	goto a
u:
	y = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -113 < y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = P<<6 | y&15
	goto d
t:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((x+64)&255) < 208 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O<<6 | x&63
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	d = o
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = e
	return S
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R<<6 | z&63
	A = g + 1
	B = o + -1
	if B != 0 {
		o = B
		g = A
		goto i
	}
	goto g
	goto g
}
func Fn2159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var h, x, y, i, j, b, f, g, k, z, A, l, B, n, o, d int32
	var C, D, E, F, p, G, q, H, r, I, s, J, K, L, N, t int32
	var u, e, O, P, Q, v, w, R, S int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if h != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	j = 0
h:
	b = h
	f = i
	g = j
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch g {
	case 0:
		goto i
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch A {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(v) < uint32(l2) {
		goto q
	}
	m.StepsLeft = c
	return 3145727
g:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(y)
	i = 0
	j = 1
	goto h
b:
	m.StepsLeft = c
	return 2097151
r:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(t)
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(w)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = S
	goto b
i:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	b = z
	g = k
	goto e
d:
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	switch t + -36 {
	case 0:
		goto s
	default:
		goto d
	case 4:
		goto t
	}
o:
	switch b&255 + -36 {
	case 0, 4:
		goto u
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + -1
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	goto b
n:
	r = b & 255
	if r != 27 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto b
m:
	if b&255 != 27 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
l:
	p = b & 255
	if p != 27 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
k:
	d = b & 255
	if d == 27 {
		goto y
	}
	if uint32(d+-14) < 2 {
		goto f
	}
	if d == 92 {
		goto z
	}
	if d != 126 {
		goto A
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(C)
	m.StepsLeft = c
	return 8254
j:
	l = b & 255
	if l == 27 {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
		goto a
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(B)
	if uint32((b+-16)&255) < 254 {
		goto B
	}
	n = 2097151
C:
	if -1 < base.I32_extend8_s(b) {
		goto D
	}
	o = 2097151
E:
	m.StepsLeft = c
	return o
B:
	n = l
	goto C
D:
	o = n
	goto E
f:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(F)
	goto b
A:
	if base.I32_extend8_s(b) < 0 {
		goto f
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(E)
	m.StepsLeft = c
	return d
z:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(D)
	m.StepsLeft = c
	return 165
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
x:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(G)
	if uint32((b+-33)&255) < 63 {
		goto F
	}
	q = 2097151
G:
	m.StepsLeft = c
	return q
F:
	q = p + 65344
	goto G
w:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(H)
	if 93 < uint32((b+-33)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	if 93 < uint32((b+-33)&255) {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	s = r + I*94 + -3135
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	J = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[79])))
	m.StepsLeft = c
	return J
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 6
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if P != 0 {
		goto b
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(Q)
	goto a
H:
	if u != 66 {
		goto d
	}
	e = 0
	goto c
s:
	if b&253 == 64 {
		e = 3
		goto c
	}
	goto d
t:
	u = b & 255
	switch u + -73 {
	case 0:
	case 1:
		goto I
	default:
		goto H
	}
	e = 2
	goto c
I:
	e = 1
	goto c
q:
	f = v
	g = 0
	goto e
}
func Fn2616(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, c, i, W, r, s, X, j, Y, Z, aa, ab, ac, t, u int32
	var v, w, k, ad, x, y, z, ae, af, l, ag, ah, A, B, C, ai int32
	var aj, D, E, F, G, n, ak, al, am, an, ao, ap, H, I, J, d int32
	var e, f, g, aq, K, ar, h, as, L, N, O, P, Q, at, au, R int32
	var av, aw, ax, o, ay, az, S, T, U, aA, aB, aC, p, aD, aE int32
	q = 0
	V = m.G0
	c = V - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(i+-5) {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	d = 1
	e = q
	f = r
	g = r
c:
	m.StepsLeft = b - 1
	Fn3421(m, d, g, 0, e, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	aD = Fn705(m, k, p)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	switch aD + 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	m.StepsLeft = b - 1
	aA = Fn704(m, k, T, U)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA < 0 {
		goto r
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	p = aC
	goto d
s:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	T = S
	U = L
	goto f
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = az
	U = h
	goto f
g:
	N = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if N == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if O == 0 {
		goto h
	}
	P = 8463083
	Q = 8496309
	at = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	au = Fn7221(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn5196(m, at, P, au)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto u
	}
	o = 0
v:
	if o != 0 {
		goto s
	}
h:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8451195, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if as == 0 {
		p = E
		goto d
	}
	if D == 0 {
		goto t
	}
	L = h
	goto g
w:
	K = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ar != 0 {
		L = K
		goto g
	}
	p = K
	goto d
o:
	s = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 9 {
		goto x
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Z = *(*int32)(unsafe.Add(a, _consts[80]))
	if Y == Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, _consts[81]))
	if aa == ab {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
x:
	t = 1
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	if u != 0 {
		goto y
	}
	v = 9
z:
	if u != 0 {
		goto A
	}
	w = 14
B:
	d = v
	e = w
	f = s
	g = t
	goto c
a:
	m.StepsLeft = b
	return
i:
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ad + -2 {
	case 0:
		goto C
	case 1:
		x = 1
		goto j
	default:
	}
	y = 2
	z = l0 + 64
	m.StepsLeft = b - 1
	ae = Fn3443(m, z, c+11, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto k
	}
	d = 9
	e = y
	f = z
	g = 2
	goto c
y:
	v = t
	goto z
A:
	w = 0
	goto B
k:
	if i == 2 {
		goto w
	}
	l = l0 + 80
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ag + -1 {
	case 0:
		A = 0
		B = 1
		goto l
	default:
	case 3:
		goto D
	}
	C = 3
	m.StepsLeft = b - 1
	ai = Fn3446(m, l, c+12, C)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto E
	}
	d = 9
	e = 1
	f = l
	g = C
	goto c
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(x)
	goto k
C:
	x = 0
	goto j
m:
	E = 0
	if i != 4 {
		h = E
		goto e
	}
	F = l0 + 96
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if G == 9 {
		goto F
	}
	if G != 1 {
		goto n
	}
	h = 0
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	D = B
	goto m
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	A = ah
	B = 0
	goto l
E:
	D = 0
	goto m
n:
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	if H != 0 {
		goto G
	}
	I = 9
H:
	if H != 0 {
		goto I
	}
	J = 15
J:
	d = I
	e = J
	f = F
	g = 4
	goto c
F:
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	al = *(*int32)(unsafe.Add(a, _consts[80]))
	if ak == al {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+12))
	an = *(*int32)(unsafe.Add(a, _consts[81]))
	if am != an {
		goto L
	}
K:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	h = ao
	goto e
L:
	m.StepsLeft = b - 1
	Fn3432(m, 4, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto n
G:
	I = 1
	goto H
I:
	J = 0
	goto J
u:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	aw = Fn7221(m, Q)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ax = Fn5196(m, av, Q, aw)
	a = m.M
	b = m.StepsLeft
	o = ax
	goto v
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2899(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, S, c, h, T, u, v, U, k, V, W, X, Y, Z, w, x int32
	var y, z, A, i, aa, ab, B, C, l, ac, D, E, ad, ae, F, n int32
	var G, o, af, H, I, ag, ah, ai, J, K, aj, p, ak, al, L, am int32
	var an, q, N, O, ao, ap, aq, P, ar, as, at, au, av, r, s, t int32
	var Q, aw, ax, R, ay, d, e, f, g, az int32
	j = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967290 < uint32(h+-7) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 6)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 0
	d = u
	e = j
	f = 1
	g = u
b:
	m.StepsLeft = b - 1
	Fn3421(m, f, e, 0, d, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	v = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U != 9 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, _consts[80]))
	if V == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	if X == Y {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	w = 1
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	if x != 0 {
		goto k
	}
	y = 9
l:
	if x != 0 {
		goto m
	}
	z = 14
n:
	d = z
	e = w
	f = y
	g = v
	goto b
a:
	m.StepsLeft = b
	return
e:
	A = l0 + 64
	i = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa == 7 {
		goto o
	}
	d = 6
	e = 2
	f = i
	g = A
	goto b
k:
	y = w
	goto l
m:
	z = 0
	goto n
o:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	B = 34
	C = 0
	if h != 2 {
		goto p
	}
	r = 44
	s = B
	t = C
f:
	m.StepsLeft = b - 1
	Q = Fn2898(m, t, 5)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if Q == -500 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	R = Fn2900(m, ab, A, base.I32_extend8_s(r), base.I32_extend8_s(s), Q, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if -1 < R {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	l = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac != 6 {
		goto r
	}
	F = l
s:
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(h) < 4 {
		goto t
	}
	o = l0 + 96
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if af != 6 {
		goto u
	}
	J = o
v:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if h == 4 {
		goto d
	}
	p = l0 + 112
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ak != 6 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
x:
	if h != 6 {
		goto d
	}
	q = l0 + 128
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if N == 6 {
		goto y
	}
	if N == 1 {
		P = 0
		goto g
	}
	O = 6
	m.StepsLeft = b - 1
	ao = Fn3453(m, q, c+4, O)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto d
	}
	d = 5
	e = O
	f = i
	g = q
	goto b
r:
	D = c + 12
	E = 3
	m.StepsLeft = b - 1
	ad = Fn3453(m, l, D, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		F = D
		goto s
	}
	d = 4
	e = E
	f = i
	g = l
	goto b
z:
	if aj == 1 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3433(m, 4, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8441848, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
t:
	if G != 1 {
		goto h
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	r = ai
	s = B
	t = C
	goto f
u:
	H = c + 12
	I = 4
	m.StepsLeft = b - 1
	ag = Fn3453(m, o, H, I)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		J = H
		goto v
	}
	d = 4
	e = I
	f = i
	g = o
	goto b
d:
	if G == 1 {
		goto z
	}
	goto h
w:
	L = 5
	m.StepsLeft = b - 1
	am = Fn3453(m, p, c+8, L)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto x
	}
	d = 4
	e = L
	f = i
	g = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	goto d
y:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	P = aq
	goto g
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = au
	s = at
	t = av
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto c
}
func Fn3016(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, n, L, u, N, j, O, P, v, g, Q, w, f, c, o, p int32
	var k, R, S, x, y, q, T, U, V, z, W, i, A, B, C, d int32
	var e, X, Y, Z, aa, ab, ac, ad, D, E, r, h, ae, af, F, ag int32
	var ah, ai, aj, G, ak, H, I, l, J, K, al, s int32
	t = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = N << 2
	if uint32(j) < 32769 {
		goto h
	}
	m.StepsLeft = b - 1
	O = Fn5415(m, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = O
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = Q << 2
	if w == 0 {
		goto j
	}
	base.MemoryFill(m, g, int32(255), w)
j:
	f = u + -1
	c = u*28 + L + -24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = f + 1
	if o == 0 {
		goto l
	}
	p = c + 20
	k = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if k == 156 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c+23))))
	if R&6 == 0 {
		goto c
	}
	if k == 55 {
		goto c
	}
	if k == 72 {
		goto c
	}
	if k == 147 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = int32(uint32(S)>>4) - n + -3
	y = g + x<<2
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	if q == -1 {
		goto c
	}
	if o == q {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3017(m, l0, x, f, q, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(y))) = -1
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	if U&6 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	z = g + (int32(uint32(V)>>4)-n)<<2 + -12
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if W != -1 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	A = i + -167
	if 30 < uint32(A) {
		goto f
	}
	if int32(1)<<(uint(A)%32)&1882193921 == 0 {
		goto f
	}
a:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	if aj&6 == 0 {
		goto d
	}
	G = 4
	ak = *(*int32)(unsafe.Add(a, uint32(c+G)))
	H = int32(uint32(ak)>>(uint(G)%32)) - n + -3
	I = g + H<<2
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J == 126 {
		goto n
	}
	if J != 78 {
		goto o
	}
n:
	if l == -1 {
		goto d
	}
	K = -1
	if o == l {
		s = K
		goto g
	}
	m.StepsLeft = b - 1
	Fn3017(m, l0, H, f, l, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	s = K
g:
	*(*int32)(unsafe.Add(a, uint32(I))) = s
d:
	f = f + -1
	c = c + -28
	goto k
h:
	v = t - (j+15)&-16
	m.G0 = v
	g = v
	goto i
b:
	m.StepsLeft = b
	return
f:
	switch i + -98 {
	case 0, 3:
		goto a
	case 1, 2:
		goto p
	default:
	}
	if i == 48 {
		goto a
	}
	if i == 155 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = f - base.B2i32(i == 137)
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if B < 2 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	d = B*12 + C + -12
	e = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(e) {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ab
	d = d + -12
	e = e + 12
	goto q
e:
	if uint32(j) < 32769 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
s:
	m.G0 = t
	m.StepsLeft = b
	return
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = ad*12 + -12
	E = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	r = D
	h = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D+E) <= uint32(h) {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if uint32(ae) <= uint32(af) {
		goto u
	}
	F = 12
	ag = base.I32_div_s(r, F)
	m.StepsLeft = b - 1
	Fn130(m, h, ag+1, F, 1432, 1433)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto e
u:
	r = r + -12
	h = h + 12
	goto t
o:
	if l != -1 {
		goto d
	}
	s = f
	goto g
}
func Fn3017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, c, x, h, i, j, n, o, k, p, q, y, z, N, r int32
	var A, s, O, P, B, Q, R, S, T, t, C, D, u, E, F, G int32
	var U, V, H, W, I, d, v, X, Y, Z, J, aa, ab, ac, ad, ae int32
	var af, K, L, w, ag, ah, ai, f, g, aj int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	e = l + l2*28
	c = int32(*(*uint8)(unsafe.Add(b, uint32(e)+24)))
	switch c + -46 {
	case 0, 1, 6:
		goto a
	case 2, 3, 4, 5, 7, 9, 10:
		r = l2
		goto e
	case 8:
		f = l2
		g = 3
		goto c
	case 11:
		goto l
	default:
	}
	if c == 14 {
		goto a
	}
	x = l + l3*28
	if c == 167 {
		goto m
	}
	if c == 77 {
		goto g
	}
	if c == 109 {
		goto a
	}
	if c == 125 {
		goto g
	}
	if c == 146 {
		goto a
	}
	if c == 162 {
		goto a
	}
	if c != 68 {
		r = l2
		goto e
	}
	h = e
	i = l2
	j = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = h + 28
	if uint32(x) <= uint32(n) {
		q = i
		goto h
	}
	o = i + 1
	k = int32(*(*uint8)(unsafe.Add(b, uint32(h+52))))
	p = k + -59
	if 10 < uint32(p) {
		goto n
	}
	if int32(1)<<(uint(p)%32)&1541 != 0 {
		goto d
	}
	if p == 1 {
		goto i
	}
n:
	switch k + -128 {
	case 0:
		goto d
	case 1, 2, 3:
		goto i
	default:
	}
	if uint32(k+-112) < 2 {
		goto d
	}
	if k == 209 {
		goto d
	}
	if k != 118 {
		h = n
		i = o
		goto f
	}
d:
	h = n
	i = o
	j = j + 1
	goto f
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn3025(m, l0, l1, g, f, l3)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
m:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if l4 == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	R = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto a
	}
o:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(x)+24)))
	if T != 70 {
		goto p
	}
	t = (Q+l1)<<4 + 48
	C = 28
	D = l + l3*C
	u = D + -4
	E = D + C
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = -28
	G = E + F
	U = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if U == 70 {
		u = u + F
		E = G
		goto q
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	H = base.I32_div_s(G-V, int32(28))
	if H == l3 {
		goto r
	}
	m.StepsLeft = a - 1
	Fn3025(m, l0, l1, 0, H, l3)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
r:
	I = l + l3*28
	d = I + -24
	v = I + -28
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d+20))))
	if X != 167 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if Y != t {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	J = 28
	aa = base.I32_div_s(e-Z+J, J)
	m.StepsLeft = a - 1
	Fn3025(m, l0, l1, 0, aa, l3)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = a
	return
l:
	f = l2 + 1
	g = 2
	goto c
g:
	B = 1
	f = l2 + B
	g = B
	goto c
e:
	A = r + 1
	s = 0
	if l4 == s {
		f = A
		g = s
		goto c
	}
	m.StepsLeft = a - 1
	O = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		f = A
		g = s
		goto c
	}
	goto a
h:
	y = 1
	z = q + y
	m.StepsLeft = a - 1
	Fn3025(m, l0, l1, 4, l2+y, z)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if z == l3 {
		goto a
	}
	r = q
	goto e
i:
	if j == 0 {
		q = o
		goto h
	}
	h = n
	i = o
	j = j + -1
	goto f
b:
	m.StepsLeft = a
	return
p:
	f = l2 + 1
	g = 0
	goto c
t:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	w = 28
	ag = base.I32_div_s(e-L+w, w)
	ah = base.I32_div_s(v-L, w)
	m.StepsLeft = a - 1
	Fn3025(m, l0, l1, 0, ag, ah)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	m.StepsLeft = a
	return
j:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(d+21))))
	if ac&6 == 0 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d)))
	if ad == t {
		goto k
	}
u:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(d+22))))
	if ae&6 == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if af == t {
		goto k
	}
v:
	K = -28
	d = d + K
	v = v + K
	goto s
k:
	goto t
}
func Fn3334(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, c, ax, F, ay, n, o, az, aA, G, aB, aC, H, I, J, K int32
	var aD, e, aE, aF, L, aG, N, O, aH, P, Q, R, aI, aJ, aK, aL int32
	var S, g, aM, aN, aO, h, T, U, aP, d, aQ, V, aR, aS, p, q int32
	var aT, W, r, X, i, j, aU, Y, aV, aW, Z, s, aa, t, u, aX int32
	var k, aY, aZ, ab, a0, ac, ad, a1, a2, ae, v, af, a3, a4, a5, f int32
	var a6, a7, ag, a8, a9, ah, ba, ai, aj, w, x, y, bb, bc, ak, al int32
	var am, z, an, A, l, bd, be, ao, bf, ap, bg, bh, aq, bi, ar, as int32
	var B, C, D, bj, bk, at, au, av, E int32
	_ = aR
	aw = m.G0
	c = aw - 16
	m.G0 = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ax == 2 {
		goto q
	}
	F = 2
	m.StepsLeft = b - 1
	Fn3420(m, F, F)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 0
	H = 1
	I = n
	J = n
	K = n
r:
	m.StepsLeft = b - 1
	Fn3421(m, H, K, 0, J, I)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	e = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch aE + -6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N != 10 {
		P = e
		Q = N
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	Q = aH
u:
	R = Q & 255
	switch R {
	case 0:
		S = 8464064
		goto g
	default:
	case 2:
		goto v
	case 3:
		goto w
	case 8:
		goto x
	}
	m.StepsLeft = b - 1
	aL = Fn3416(m, R)
	a = m.M
	b = m.StepsLeft
	g = aL
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
q:
	o = l0 + 64
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if az != 6 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	goto f
a:
	m.StepsLeft = b
	return
y:
	G = 2
	m.StepsLeft = b - 1
	aB = Fn3453(m, o, c+12, G)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto f
	}
	H = 9
	I = o
	J = 4
	K = G
	goto r
h:
	T = 0
	U = h + 40
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn5184(m, aP, T)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if V != 0 {
		p = V
		goto z
	}
	m.StepsLeft = b - 1
	aR = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = aS
z:
	q = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(q+(aT|p)<<2)))
	if W == -1 {
		goto i
	}
	r = q + W
	X = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if X == d {
		t = r
		goto j
	}
	i = r
	j = X
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aU != p {
		goto e
	}
	if j == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Y != aV {
		goto e
	}
	m.StepsLeft = b - 1
	aW = Fn7207(m, j+16, d+16, Y)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		t = i
		goto j
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Z == -1 {
		goto i
	}
	s = q + Z
	aa = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aa != d {
		i = s
		j = aa
		goto A
	}
	t = s
j:
	u = t
B:
	if u == 0 {
		k = T
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	k = aX
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&64 != 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 0 {
		goto D
	}
	ad = 3
	if ac&255 == 8 {
		v = ad
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a1&4 == 0 {
		v = ad
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a2 == h {
		goto E
	}
	ae = 2
F:
	v = ae
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto b
t:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	h = aO
	goto h
s:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	L = Fn4823(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if L != 0 {
		h = L
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	g = S
	goto d
w:
	S = 8477836
	goto g
v:
	g = 8481809
	goto d
x:
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	g = aK + 16
	goto d
i:
	u = 0
	goto B
D:
	if ac&255 != 8 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+60))
	m.StepsLeft = b - 1
	f = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c+8, a3, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if a7&4 == 0 {
		goto H
	}
	ag = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, _consts[82]))
	if a8 != a9 {
		A = ag
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ba != 8 {
		A = ag
		goto m
	}
	ai = ah + 16
	aj = 8490361
	if ai != aj {
		goto I
	}
	z = 0
n:
	if z != 0 {
		goto J
	}
	an = 3
K:
	A = an
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bd&64 != 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
o:
	if f != 11253396 {
		goto L
	}
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ap
	*(*int32)(unsafe.Add(a, _consts[84])) = ap
	goto b
E:
	ae = 3
	goto F
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	bh = *(*int32)(unsafe.Add(a, _consts[82]))
	if h != bh {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bi != 8 {
		goto c
	}
	ar = aq + 16
	as = 8490361
	if ar != as {
		goto M
	}
	E = 0
p:
	if E != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
I:
	w = ai
	x = aj
	y = 8
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto O
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ak = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[85]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[85]))))
	if al == am {
		w = w + ak
		x = x + ak
		y = y + -1
		goto N
	}
	z = al - am
	goto n
O:
	z = 0
	goto n
J:
	an = 2
	goto K
L:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
M:
	B = ar
	C = as
	D = 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto Q
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	at = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[85]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[85]))))
	if au == av {
		B = B + at
		C = C + at
		D = D + -1
		goto P
	}
	E = au - av
	goto p
Q:
	E = 0
	goto p
}
func Fn3364(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, f, Y, Z, aa, g, ab, ac, ad, ae, y, c, l, h, z, af int32
	var ag, ah, A, n, B, C, ai, D, aj, ak, al, am, an, o, p, E int32
	var F, G, H, I, J, ao, ap, aq, ar, K, q, d, i, L, as, at int32
	var au, N, O, P, r, av, s, aw, ax, ay, az, aA, Q, aB, aC, t int32
	var j, aD, R, S, aE, aF, u, aG, aH, aI, aJ, aK, v, e, k, T int32
	var aL, aM, aN, U, V, W, w, aO, x, aP, aQ, aR, aS, aT int32
	_, _, _ = al, az, aS
	X = m.G0
	f = X - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	m.StepsLeft = b - 1
	Z = Fn3462(m, Y, 8568840, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ab = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	ad = *(*int32)(unsafe.Add(a, _consts[86]))
	ae = *(*int32)(unsafe.Add(a, _consts[87]))
	y = 0
	c = ae
	l = ad
	h = y
	z = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if af&4 == 0 {
		goto j
	}
	A = h
	n = z
	B = h + 1
	C = c + 16
k:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ai == 0 {
		goto f
	}
	if n != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	al = Fn5239(m, ak, A, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	c = C
	l = l + -1
	h = B
	z = n
	goto i
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if an != 7 {
		goto g
	}
	o = g + 16
	p = 8449684
	E = 7
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if F != G {
		goto m
	}
	H = 1
	I = E + -1
	if I != 0 {
		o = o + H
		p = p + H
		E = I
		goto l
	}
	J = 0
n:
	if J != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ao = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	aq = *(*int32)(unsafe.Add(a, _consts[86]))
	ar = *(*int32)(unsafe.Add(a, _consts[87]))
	K = 0
	q = aq
	d = ar
	i = K
	L = K
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if as&4 == 0 {
		goto p
	}
	N = d + 16
	O = i
	P = i + 1
	r = L
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if av == 0 {
		goto c
	}
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if 0 < aw {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	az = Fn5239(m, ay, O, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	q = q + -1
	d = N
	i = P
	L = r
	goto o
j:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = ah
	n = ag
	B = h
	C = c + 24
	goto k
g:
	Q = 0
	aB = *(*int32)(unsafe.Add(a, _consts[89]))
	aC = *(*int32)(unsafe.Add(a, _consts[90]))
	t = aB << 4
	j = aC
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		u = Q
		goto s
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if aD == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if S == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aE = Fn7213(m, g+16, S)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(R)+16))
	u = aF
s:
	if 0 < u {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8484079, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
m:
	J = F - G
	goto n
p:
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = d + 24
	O = au
	P = i
	r = at
	goto q
t:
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
	aJ = *(*int32)(unsafe.Add(a, _consts[86]))
	aK = *(*int32)(unsafe.Add(a, _consts[87]))
	v = aJ
	e = aK
	k = Q
	T = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aL&4 == 0 {
		goto v
	}
	U = e + 16
	V = k
	W = k + 1
	w = T
w:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aO == 0 {
		goto e
	}
	if w != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aP != u {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aS = Fn5239(m, aR, V, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	v = v + -1
	e = U
	k = W
	T = w
	goto u
d:
	t = t + -16
	j = j + 16
	goto r
v:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = e + 24
	V = aN
	W = k
	w = aM
	goto w
}
func Fn3502(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ag, ah, y, q, g, e, f, h, ai, r, aj, s, ak, al, am int32
	var S, T, U, V, i, an, j, z, A, B, W, C, X, ao, Y, D int32
	var ap, aq, E, t, k, l, u, n, ar, c, as, F, at, G, au, H int32
	var av, Z, I, J, K, L, aa, aw, ax, v, d, N, ay, ab, az, aA int32
	var O, ac, aB, ad, P, ae, aC, aD, w, o, Q, aE, R, aF, aG, af int32
	var x int32
	p = 0
	ag = *(*int32)(unsafe.Add(a, _consts[91]))
	ah = *(*int32)(unsafe.Add(a, _consts[92]))
	y = ag * 24
	q = ah
	g = p
	e = p
	f = p
	h = p
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if y == 0 {
			break
		}
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
		if ai == 0 {
			S = g
			T = e
			U = f
			V = h
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			aj = *(*int32)(unsafe.Add(a, uint32(r)+80))
			s = 0
			ak = *(*int32)(unsafe.Add(a, uint32(r)+68))
			al = *(*int32)(unsafe.Add(a, uint32(r)+40))
			am = *(*int32)(unsafe.Add(a, uint32(r)+36))
			S = g + base.B2i32(aj != s)
			T = e + base.B2i32(ak != s)
			U = f + base.B2i32(al != s)
			V = h + base.B2i32(am != s)
		}
		y = y + -24
		q = q + 24
		g = S
		e = T
		f = U
		h = V
		continue
		break
	}
	i = 0
	an = *(*int32)(unsafe.Add(a, _consts[93]))
	j = 2
	m.StepsLeft = b - 1
	z = Fn7241(m, an, (e+f+h)<<(uint(j)%32)+12)
	a = m.M
	b = m.StepsLeft
	A = z + h<<(uint(j)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	B = 4
	W = A + B
	C = W + f<<(uint(j)%32)
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, _consts[93])) = z
	*(*int32)(unsafe.Add(a, _consts[94])) = W
	X = C + B
	*(*int32)(unsafe.Add(a, _consts[95])) = X
	*(*int32)(unsafe.Add(a, uint32(X+e<<(uint(j)%32)))) = i
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	Y = g << (uint(j) % 32)
	m.StepsLeft = b - 1
	D = Fn7241(m, ao, Y+B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[96])) = D
	*(*int32)(unsafe.Add(a, uint32(D+Y))) = i
	ap = *(*int32)(unsafe.Add(a, _consts[91]))
	aq = *(*int32)(unsafe.Add(a, _consts[92]))
	E = ap * 24
	t = g
	k = e
	l = f
	u = aq
	n = i
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if E == 0 {
			break
		}
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
		if ar == 0 {
			I = t
			J = k
			K = l
			L = n
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			as = *(*int32)(unsafe.Add(a, uint32(c)+36))
			if as == 0 {
				F = n
			} else {
				*(*int32)(unsafe.Add(a, uint32(z+n<<2))) = c
				F = n + 1
			}
			at = *(*int32)(unsafe.Add(a, uint32(c)+40))
			if at == 0 {
				G = l
			} else {
				*(*int32)(unsafe.Add(a, uint32(A+l<<2))) = c
				G = l + -1
			}
			au = *(*int32)(unsafe.Add(a, uint32(c)+68))
			if au == 0 {
				H = k
			} else {
				*(*int32)(unsafe.Add(a, uint32(C+k<<2))) = c
				H = k + -1
			}
			av = *(*int32)(unsafe.Add(a, uint32(c)+80))
			if av == 0 {
				I = t
				J = H
				K = G
				L = F
			} else {
				Z = t + -1
				*(*int32)(unsafe.Add(a, uint32(D+Z<<2))) = c
				I = Z
				J = H
				K = G
				L = F
			}
		}
		E = E + -24
		t = I
		k = J
		l = K
		u = u + 24
		n = L
		continue
		break
	}
	aa = *(*int32)(unsafe.Add(a, _consts[97]))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	v = ax
	d = 0
	N = aw * 24
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if N == 0 {
			break
		}
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
		if ay == 0 {
			O = d
		} else {
			ab = *(*int32)(unsafe.Add(a, uint32(v)))
			az = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
			if az != 1 {
				O = d
			} else {
				aA = *(*int32)(unsafe.Add(a, uint32(ab)+24))
				O = d + base.B2i32(0 < aA)
			}
		}
		v = v + 24
		d = O
		N = N + -24
		continue
		break
	}
	ac = 0
	aB = *(*int32)(unsafe.Add(a, _consts[98]))
	ad = d << 2
	m.StepsLeft = b - 1
	P = Fn7241(m, aB, ad+4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[98])) = P
	*(*int32)(unsafe.Add(a, uint32(P+ad))) = ac
	if d == ac {
	} else {
		ae = *(*int32)(unsafe.Add(a, _consts[97]))
		aC = *(*int32)(unsafe.Add(a, uint32(ae)+20))
		aD = *(*int32)(unsafe.Add(a, uint32(ae)+16))
		w = aD
		o = d
		Q = aC * 24
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if Q == 0 {
				break
			}
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
			if aE == 0 {
				x = o
			} else {
				R = *(*int32)(unsafe.Add(a, uint32(w)))
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
				if aF != 1 {
					x = o
				} else {
					aG = *(*int32)(unsafe.Add(a, uint32(R)+24))
					if aG < 1 {
						x = o
					} else {
						af = o + -1
						*(*int32)(unsafe.Add(a, uint32(P+af<<2))) = R
						x = af
					}
				}
			}
			w = w + 24
			o = x
			Q = Q + -24
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn3523(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, Y, b, C, k, l, n, o, p, q, r, s, t, Z, aa, D int32
	var ab, ac, E, F, u, h, g, v, G, H, ad, ae, I, J, af, ag int32
	var ah, ai, aj, K, L, N, w, i, f, O, x, y, e, z, ak, j int32
	var al, P, am, an, Q, R, ao, ap, aq, ar, as, S, T, at, U, V int32
	var A, W, X, au, B, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE int64
	_, _, _, _ = ad, ai, am, ar
	d = 0
	Y = m.G0
	b = Y - 400
	m.G0 = b
	C = -1
	k = d
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	s = d
	t = d
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch C + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if Z != 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[92]))
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	K = 0
	L = D
	N = aa + D*24
k:
	w = K
	i = L
	f = N
	O = q
	x = r
	y = s
	e = t
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch w {
	case 0:
		goto l
	default:
	}
	if O != 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = c - 1
	ar = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, ap, aq)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, _consts[100])) = x
	S = f
	T = e
n:
	w = 0
	i = i + -1
	f = S
	e = T
	goto a
o:
	m.G0 = b + 400
	m.StepsLeft = c
	return
c:
	goto o
b:
	at = int32(m.ExcTag)
	aE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if at == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	m.StepsLeft = c
	return
d:
	u = E
	h = F
	g = o
	v = p
	G = q
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch u {
	case 0:
		goto r
	default:
	}
	if G != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+76)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+84))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.StepsLeft = c - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, af, ag)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
s:
	*(*int32)(unsafe.Add(a, _consts[100])) = v
	u = 0
	h = h + 4
	goto e
h:
	E = 1
	F = n
	goto d
i:
	K = 1
	L = k
	N = l
	goto k
j:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[94]))
	E = ab
	F = ac
	goto d
r:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H == 0 {
		goto c
	}
	ad = 256
	ae = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = b + 16
	I = b + 16
	J = b + 12
	if J != 0 {
		*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		u = 1
		g = H
		v = ae
		G = 0
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if i == 0 {
		goto c
	}
	z = f + -24
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+-16))))
	if ak == 0 {
		P = e
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	al = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if al != 0 {
		goto u
	}
	P = j
t:
	S = z
	T = P
	goto n
u:
	am = 256
	an = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, _consts[100])) = b + 192
	Q = b + 192
	R = b + 12
	if R != 0 {
		*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 2
		*(*int32)(unsafe.Add(a, uint32(Q))) = R
		w = 1
		f = z
		O = 0
		x = an
		y = j + 40
		e = j
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	U = int32(aE)
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	A = *(*int32)(unsafe.Add(a, uint32(U)))
	W = b + 12
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if X == 0 {
		goto f
	}
	if W == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == W {
		goto v
	}
	B = 0
w:
	if B != 0 {
		av = *(*int32)(unsafe.Add(a, uint32(b)+396))
		aw = *(*int32)(unsafe.Add(a, uint32(b)+392))
		ax = *(*int32)(unsafe.Add(a, uint32(b)+388))
		ay = *(*int32)(unsafe.Add(a, uint32(b)+384))
		az = *(*int32)(unsafe.Add(a, uint32(b)+380))
		aA = *(*int32)(unsafe.Add(a, uint32(b)+376))
		aB = *(*int32)(unsafe.Add(a, uint32(b)+372))
		aC = *(*int32)(unsafe.Add(a, uint32(b)+368))
		C = B
		k = av
		l = aw
		n = aA
		o = aB
		p = aC
		q = V
		r = az
		s = ay
		t = ax
		goto g
	}
	m.StepsLeft = c - 1
	Fn6904(m, A, V)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	B = X
	goto w
}
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, e, N, v, O, w, P, Q, j, R, h, S, n, T, x int32
	var U, y, V, W, X, i, Y, z, Z, aa, o, ab, A, ac, B, ad int32
	var ae, af, ag, k, ah, p, ai, aj, ak, q, al, am, l, an, C, ao int32
	var ap, aq, D, ar, as, r, s, t, f, E, at, au, F, av, aw, g int32
	var G, H, ax, ay, az, I, aA, aB, u, aC, J, aD, K, aE, aF, aG int32
	var c int32
	L = m.G0
	d = L - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	switch N {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l4+af)))
	k = ag
n:
	if e&255 != 1 {
		r = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	p = ah + l1
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if ai != k {
		q = k
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(p+8)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	c = aj
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
o:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	c = H
	goto a
g:
	c = 0
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if t&6 != 0 {
		goto h
	}
	if t == 8 {
		goto h
	}
	if t != 1 {
		f = 0
		goto i
	}
	f = s
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E == 6 {
		goto j
	}
	if e&255 != 8 {
		goto k
	}
	if E != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3627(m, s, l4)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if au == 6 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	F = Fn5123(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	g = F
	G = F
p:
	m.StepsLeft = b - 1
	H = Fn3162(m, r, G, l2, d+12)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ay&64 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	I = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
d:
	if e&6 == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = l4 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aC == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
e:
	if H != 0 {
		goto o
	}
	goto g
f:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	l = Fn3162(m, q, am, l2, d+12)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	ao = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if ap&2 != 0 {
		c = l
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	D = aq + l1
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ar+l1+8))) = as
	c = l
	goto a
l:
	i = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	z = Fn4831(m, i, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if z != 0 {
		k = z
		goto n
	}
	if e&6 == 0 {
		c = i
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	o = l4 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ab == 0 {
		c = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ac + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		c = i
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	c = i
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e&255 == 1 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	w = *(*int32)(unsafe.Add(a, uint32(O+l1)))
	if w != 0 {
		r = w
		goto c
	}
q:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	j = Fn4835(m, P, Q, 512)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if j != 0 {
		goto r
	}
	h = 0
	if e&6 == h {
		c = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	n = l4 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if T == 0 {
		c = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = U + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		c = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = h
	goto a
r:
	if e&255 == 1 {
		q = j
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	*(*int32)(unsafe.Add(a, uint32(X+l1))) = j
	r = j
	goto c
b:
	m.StepsLeft = b
	return 0
h:
	f = l4 + s
	goto i
j:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	G = aw
	goto p
}
func Fn3914(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, e, s, L, N, O, P, t, u, v, w, Q, R, j, S, x int32
	var T, y, U, V, W, X, Y, z, f, Z, h, A, aa, k, ab, ac int32
	var l, ad, B, ae, C, af, ag, ah, ai, n, aj, ak, al, am, an, D int32
	var ao, o, ap, c, aq, E, p, i, ar, as, F, at, au, G, av, d int32
	var aw, q, ax, ay, r, H, az, g, aA, I, aB, aC, aD, aE, J int32
	var aF int64
	K = m.G0
	e = K - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if L != 1 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch N {
	case 0:
		goto k
	case 1:
		goto f
	default:
	}
d:
	v = e + 12
	m.StepsLeft = b - 1
	w = Fn3625(m, v, s, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		z = v
		f = w
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if S == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	y = T + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W&6 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 0
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = Y
m:
	m.G0 = e + 16
	m.StepsLeft = b
	return J
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + Z
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if aa&33554431 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	k = Fn3876(m, A, f, h, e+8, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ad == 0 {
		d = k
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ae + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		d = k
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = k
b:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aw == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ay
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if H&65280 == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = az + 1
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	I = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aE + 56
	goto m
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = P + s
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if u == 0 {
		goto d
	}
	z = t + 8
	f = u
	goto g
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(O&15+-1) {
		goto d
	}
	goto f
a:
	m.StepsLeft = b
	return 0
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ah == 0 {
		c = f
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ai != 10 {
		o = f
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aj == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.StepsLeft = b - 1
	am = Fn3635(m, f, h, 4, int32(uint32(al)>>31), e+8)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
	goto b
e:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq != 10 {
		p = h
		i = 0
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	p = E + 8
	i = E
q:
	aF = *(*int64)(unsafe.Add(a, uint32(p)))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(c))) = aF
	if i == 0 {
		d = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	F = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = c
	goto b
j:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	c = o
	goto e
p:
	D = n + 8
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if ao == 0 {
		c = D
		goto e
	}
	o = D
	goto j
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if au == 0 {
		d = c
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
	d = c
	goto b
o:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aC&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, l, v, w, L, j, n, x, y, z, d, o, N, O, c, P int32
	var Q, R, S, T, A, U, V, g, e, W, B, X, Y, Z, aa, h int32
	var f, ab, ac, k, p, C, ad, ae, i, af, ag, ah, ai, aj, q, ak int32
	var al, r, D, am, an, ao, s, ap, E, aq, F, ar, as, at, au, t int32
	var av, G, aw, H, ax, ay, az, aA, aB, u, aC, I, aD, J, aE, aF int32
	var aG int32
	_ = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + K
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v != 12 {
		j = l
		n = v
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	j = w
	n = L
j:
	switch n&255 + -7 {
	case 0:
		g = j
		goto g
	default:
		d = j
		o = n
	case 3:
		goto k
	}
l:
	if o&255 != 8 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3924(m, N, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aC == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aG + 56
e:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if at&6 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if av == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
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
f:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 1
	goto b
c:
	m.StepsLeft = b - 1
	f = Fn5240(m, h, 11252440)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(W) {
		goto o
	}
	h = e
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		g = y
		goto g
	}
	d = y
	o = z
	goto l
m:
	if 2 < uint32(o&255) {
		goto p
	}
	m.StepsLeft = b - 1
	c = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Q != 2 {
		h = c
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	A = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn3925(m, d, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	B = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 != 0 {
		h = B
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + -1
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	h = aa
	goto c
n:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 == 0 {
		goto q
	}
	i = l0 + k
d:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[101])))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, f, f, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + al
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if D&65280 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
i:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ap == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
q:
	if p == 8 {
		goto r
	}
	if p != 1 {
		i = 0
		goto d
	}
	i = k
	goto d
r:
	C = l0 + k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ad != 0 {
		i = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = 11252440
	goto d
}
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, v, w, x, y, d, o, L, z, N, A, O, P, Q, c int32
	var R, S, T, U, V, B, W, X, Y, g, e, Z, C, aa, ab, ac int32
	var ad, h, ae, j, af, k, p, D, ag, ah, f, ai, q, E, aj, ak int32
	var l, al, am, an, ao, n, ap, r, aq, ar, s, F, as, at, au, t int32
	var av, G, aw, H, ax, ay, az, aA, u, aB, I, aC, J, aD, aE, aF int32
	var aG, aH int32
	_ = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + K
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch v + -7 {
	case 0:
		g = i
		goto g
	default:
		d = i
		o = v
	case 3:
		goto j
	}
k:
	if o != 8 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if N == 1 {
		goto m
	}
	A = 0
n:
	m.StepsLeft = b - 1
	Fn3924(m, L, z+A, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aH + 56
e:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if az&6 == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aB == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aF == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aG)+8)) = 1
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	j = Fn3926(m, h, ae, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 == 0 {
		goto o
	}
	f = l0 + k
d:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ai != 10 {
		l = j
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	E = q + 8
	aj = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aj == 0 {
		l = E
		goto h
	}
	m.StepsLeft = b - 1
	Fn3917(m, q, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = E
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ar
	F = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if F&65280 == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if at&6 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if av == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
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
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(Z) {
		goto q
	}
	h = e
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if y == 7 {
		g = x
		goto g
	}
	d = x
	o = y
	goto k
l:
	if 2 < uint32(o) {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
s:
	m.StepsLeft = b - 1
	c = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if S != 2 {
		h = c
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	B = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
m:
	A = 16
	goto n
a:
	m.StepsLeft = b
	return 0
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3925(m, d, X, l1, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
q:
	m.StepsLeft = b - 1
	C = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		h = C
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + -1
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ad
	goto c
o:
	if p == 8 {
		goto t
	}
	if p != 1 {
		f = 0
		goto d
	}
	f = k
	goto d
t:
	D = l0 + k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ag != 0 {
		f = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 11252440
	goto d
h:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[101])))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l, l, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = l
	goto p
}
func Fn3944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, J, d, K, L, h, i, n, w, N, O, c, j, x, y, P int32
	var z, o, Q, R, S, T, p, U, V, W, e, q, X, Y, k, Z int32
	var A, r, B, aa, ab, ac, ad, f, C, ae, af, ag, ah, ai, g, aj int32
	var s, ak, al, t, D, am, an, ao, ap, E, aq, ar, as, u, at, F int32
	var au, G, av, aw, ax, v, ay, H, az, I, aA, aB, aC int32
	_ = ah
	l = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 == l {
		goto l
	}
	c = l0 + i
d:
	j = l0 + K
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch x + -8 {
	case 0:
		z = h
		goto g
	case 1:
		goto e
	case 2:
		goto m
	default:
	}
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3875(m, h, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ar&6 == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if at == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	G = au + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if ay == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	I = az + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aC + 56
l:
	if n == 8 {
		goto n
	}
	if n != 1 {
		c = l
		goto d
	}
	c = i
	goto d
n:
	w = l0 + i
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if N != 0 {
		c = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		c = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
i:
	X = *(*int32)(unsafe.Add(a, uint32(o)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+36))
	m.StepsLeft = b - 1
	k = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, q, 2, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A == 15 {
		goto p
	}
	if A != 10 {
		f = k
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	B = r + 8
	aa = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aa == 0 {
		f = B
		goto j
	}
	m.StepsLeft = b - 1
	Fn3917(m, r, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = B
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + al
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if D&65280 == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
c:
	if e == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	p = Fn5118(m, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p != 0 {
		e = p
		q = p
		goto i
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Q != 6 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	e = 0
	q = R
	goto i
m:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if P != 8 {
		goto e
	}
	z = y + 8
	goto g
o:
	m.StepsLeft = b - 1
	Fn3937(m, o, q, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3936(m, C, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = f
	goto k
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 1
	goto c
r:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[101])))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = f
	goto k
}
func Fn3945(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, u, v, J, K, g, i, j, l, w, L, N, c, x int32
	var y, O, z, n, P, Q, R, S, o, T, U, V, e, p, W, X int32
	var k, Y, A, q, B, Z, aa, ab, ac, f, C, ad, ae, af, ag, ah int32
	var h, ai, r, aj, ak, s, D, al, am, an, ao, E, ap, aq, ar, t int32
	var as, F, at, G, au, av, aw int32
	_ = ag
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if J != 0 {
		g = v
		goto k
	}
	m.StepsLeft = b - 1
	Fn3627(m, u, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 11252440
k:
	i = l0 + I
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if l&6 == 0 {
		goto l
	}
	c = l0 + j
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch x + -8 {
	case 0:
		z = i
		goto g
	case 1:
		goto e
	case 2:
		goto m
	default:
	}
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3875(m, i, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aq&6 == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if as == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	G = at + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return aw + 56
a:
	m.StepsLeft = b
	return 0
l:
	if l == 8 {
		goto n
	}
	if l != 1 {
		c = 0
		goto d
	}
	c = j
	goto d
n:
	w = l0 + j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if L != 0 {
		c = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = 11252440
	goto d
h:
	W = *(*int32)(unsafe.Add(a, uint32(n)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+36))
	m.StepsLeft = b - 1
	k = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, 2, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A == 15 {
		goto p
	}
	if A != 10 {
		f = k
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	B = q + 8
	Z = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if Z == 0 {
		f = B
		goto i
	}
	m.StepsLeft = b - 1
	Fn3917(m, q, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = B
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ak
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if D&65280 == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
c:
	if e == 0 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if an&64 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	o = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if o != 0 {
		e = o
		p = o
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if P != 6 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	p = Q
	goto h
m:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if O != 8 {
		goto e
	}
	z = y + 8
	goto g
o:
	m.StepsLeft = b - 1
	Fn3937(m, n, p, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3936(m, C, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = f
	goto j
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 1
	goto c
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae<<2)+uint32(_consts[101])))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = f
	goto j
}
func Fn3961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, F, c, G, s, H, t, i, I, J, u, K, o, g, L, N int32
	var p, O, P, Q, h, R, S, j, T, U, V, W, X, v, k, Y int32
	var Z, w, aa, ab, e, x, ac, l, ad, ae, af, ag, ah, ai, aj, ak int32
	var y, al, am, f, an, q, ao, ap, r, z, aq, d, ar, A, as, B int32
	var at, C, au, D, E, av int32
	var aw int64
	n = 0
	F = m.G0
	c = F - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch G + -8 {
	case 0:
		t = l0
		goto f
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3875(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	e = n
d:
	x = 11252440
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch ac + -12 {
	case 0:
		goto m
	default:
	case 3:
		f = x
		goto e
	}
	y = 0
	m.StepsLeft = b - 1
	Fn5351(m, y, 8409668, y)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = x
e:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if an == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = l4 + ap
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if z&65280 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I != 6 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = J
	g = 0
p:
	L = *(*int32)(unsafe.Add(a, uint32(i)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	m.StepsLeft = b - 1
	p = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, o, 1, c+32)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	h = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, o, 1, c+32, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h != c+16 {
		goto r
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S != 10 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T != 1 {
		goto c
	}
	aw = *(*int64)(unsafe.Add(a, uint32(j)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(h))) = aw
	m.StepsLeft = b - 1
	Fn5410(m, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g == 0 {
		e = k
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 != 0 {
		e = k
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	w = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		e = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = k
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if H != 8 {
		goto l
	}
	t = s + 8
	goto f
o:
	m.StepsLeft = b - 1
	u = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		o = u
		g = u
		goto p
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	goto c
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if X != 15 {
		v = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto c
r:
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if W == 0 {
		v = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto c
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if ad&1 == 0 {
		goto i
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ae == 10 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn3948(m, l, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
	goto e
i:
	if e == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ah&33554431 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ai = Fn3981(m, e, l, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = ai
	goto e
j:
	m.StepsLeft = b - 1
	Fn3949(m, l, l2, c+12)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = l
	goto e
n:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B != 26 {
		D = B
		E = d
		goto s
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if at&2 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = au
	E = C
s:
	if D&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, E)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aA, N, v, O, i, P, w, aB, x, c, y, Q, z, R, aC int32
	var g, aD, aE, aF, aG, aH, aI, j, aJ, S, aK, aL, T, U, aM, V int32
	var aN, d, aO, k, aP, W, X, A, B, Y, Z, aQ, aR, aa, l, ab int32
	var n, ac, o, aS, ad, aT, aU, ae, af, aV, ag, aW, e, aX, p, aY int32
	var ah, ai, C, D, aj, ak, aZ, a0, al, q, am, r, an, E, ao, a1 int32
	var a2, a3, a4, h, F, a5, a6, G, a7, a8, a9, H, f, ba, s, bb int32
	var ap, aq, I, J, ar, as, bc, bd, at, t, au, u, av, be, aw, bf int32
	var ax, ay, az, bg, K, bh, bi, bj, bk, bl, bm, bn, bo int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(L)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = aA + N<<4
	O = v + -8
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if i&33554431 == 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if P != 10 {
		x = 0
		c = l2
		y = P
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w
	c = w + 8
	y = aB
o:
	if int32(uint32(i)>>(uint(y&255)%32))&1 != 0 {
		goto a
	}
	if i&29360128 == 0 {
		goto c
	}
	if y&255 != 8 {
		goto c
	}
	Q = v + -12
	if i&4194304 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if i&524288 != 0 {
		goto q
	}
	R = z + 4
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	g = R
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R+aC<<3) <= uint32(g) {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if aD&8 == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	m.StepsLeft = b - 1
	aH = Fn3592(m, aE, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return l1 + 28
h:
	m.StepsLeft = b - 1
	Fn3576(m, L, v+-16, N, l2)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bo
q:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	m.StepsLeft = b - 1
	bl = Fn3592(m, z, bk)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		goto a
	}
	goto h
c:
	E = *(*int32)(unsafe.Add(a, uint32(O)))
	if E&4096 == 0 {
		goto t
	}
	ao = 0
	m.StepsLeft = b - 1
	a1 = Fn3538(m, c, ao, ao)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 != 0 {
		goto a
	}
t:
	if E&32768 == 0 {
		goto i
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a3 != 8 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	h = a4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if a5 != 8 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = a6
m:
	f = H
w:
	if f == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if s == f {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bb&1 == 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+268))
	if ap != 0 {
		goto y
	}
	av = 0
z:
	if av != 0 {
		goto a
	}
i:
	if x == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if be != 0 {
		goto h
	}
A:
	aw = 0
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	if ax == aw {
		K = aw
		goto n
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if az == ay {
		K = ay
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(az)+4))
	K = int32(uint32(bg) >> 31)
n:
	m.StepsLeft = b - 1
	bh = Fn3578(m, E, c, K, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto a
	}
	goto h
p:
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aS&32 == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(aT) <= uint32(int32(uint32(ad+-1)>>2)) {
		goto C
	}
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, uint32(aU+ad)))
	if ae != 0 {
		e = ae
		goto j
	}
C:
	m.StepsLeft = b - 1
	af = Fn4822(m, o, 0, 128)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if af != 0 {
		e = af
		goto j
	}
	goto c
d:
	g = g + 8
	goto r
s:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aJ&32 == 0 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(aK) <= uint32(int32(uint32(S+-1)>>2)) {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	T = *(*int32)(unsafe.Add(a, uint32(aL+S)))
	if T != 0 {
		d = T
		goto k
	}
E:
	m.StepsLeft = b - 1
	U = Fn4822(m, j, 0, 128)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if U != 0 {
		d = U
		goto k
	}
	goto d
b:
	m.StepsLeft = b
	return 0
k:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if k == d {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aP&1 == 0 {
		goto F
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if W != 0 {
		goto G
	}
	ac = 0
H:
	if ac != 0 {
		goto a
	}
	goto d
D:
	m.StepsLeft = b - 1
	V = Fn4831(m, j, 388)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if V == 0 {
		goto d
	}
	d = V
	goto k
e:
	ac = n
	goto H
F:
	aa = k
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(l == d)
	if l == d {
		n = ab
		goto e
	}
	if l != 0 {
		aa = l
		goto I
	}
	n = ab
	goto e
G:
	X = W + 1
	A = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = X + -1
	Y = 0
	Z = base.B2i32(B != Y)
	if B == Y {
		n = Z
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+284))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+A)))
	if aR != d {
		X = B
		A = A + 4
		goto J
	}
	n = Z
	goto e
j:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if p == e {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aY&1 == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+268))
	if ah != 0 {
		goto L
	}
	an = 0
M:
	if an != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	ag = Fn4831(m, o, 388)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if ag == 0 {
		goto c
	}
	e = ag
	goto j
f:
	an = r
	goto M
K:
	al = p
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(q == e)
	if q == e {
		r = am
		goto f
	}
	if q != 0 {
		al = q
		goto N
	}
	r = am
	goto f
L:
	ai = ah + 1
	C = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = ai + -1
	aj = 0
	ak = base.B2i32(D != aj)
	if D == aj {
		r = ak
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+284))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+C)))
	if a0 != e {
		ai = D
		C = C + 4
		goto O
	}
	r = ak
	goto f
l:
	f = 0
	goto w
v:
	if F != 0 {
		H = F
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == 0 {
		goto P
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a7 != 1 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a8 != 0 {
		H = 0
		goto m
	}
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = a9
	goto u
g:
	av = u
	goto z
x:
	at = s
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(t == f)
	if t == f {
		u = au
		goto g
	}
	if t != 0 {
		at = t
		goto Q
	}
	u = au
	goto g
y:
	aq = ap + 1
	I = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = aq + -1
	ar = 0
	as = base.B2i32(J != ar)
	if J == ar {
		u = as
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)+284))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+I)))
	if bd != f {
		aq = J
		I = I + 4
		goto R
	}
	u = as
	goto g
}
func Fn4118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, l, A, i, B, C, D, E, n, r, F, j, G, s, H int32
	var t, I, c, g, J, K, L, k, o, N, O, P, Q, R, u, S int32
	var T, U, V, W, h, X, Y, Z, aa, ab, ac, v, ad, w, ae, af int32
	var x, ag, ah, ai, aj, ak, f, al, am, an, ao, ap int32
	var aq int64
	var d, y, p, z float64
	_, _ = aj, an
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if A&1 == 0 {
		goto h
	}
	if l == 10 {
		goto i
	}
	if l != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
j:
	m.StepsLeft = b - 1
	i = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aq
	c = e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch J + -1 {
	case 0:
		goto k
	case 1:
		f = 0
		goto b
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		x = g
		goto e
	default:
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	Fn4125(m, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ac == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 28
i:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	c = e
	goto d
h:
	if l != 0 {
		n = e
		r = l
		goto p
	}
	m.StepsLeft = b - 1
	Fn3627(m, q, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	n = 11252440
	r = E
p:
	if r&255 != 10 {
		j = n
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	j = F + 8
q:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if G == 0 {
		c = j
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	c = j
	goto d
a:
	m.StepsLeft = b
	return 0
b:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	m.StepsLeft = b - 1
	an = Fn5242(m, am, f, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	aj = Fn5226(m, ah, ai, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn3616(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	f = aa
	goto b
n:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = 0
f:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		f = h
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		f = h
		goto b
	}
	if base.F64_eq(d, base.F64_convert_i32_s(h)) != 0 {
		f = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = h
	goto b
k:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o&65280 == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
s:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	if Q == 0 {
		x = 11253836
		goto e
	}
	if o&65280 == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	u = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if u != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U
l:
	f = 1
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	f = K
	goto b
r:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto t
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto u
	}
t:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto v
	}
	z = p
w:
	h = base.I32_trunc_sat_f64_u(z)
	goto f
u:
	h = base.I32_trunc_sat_f64_s(d)
	goto f
v:
	z = base.F64_add(base.F64_ceil(p), y)
	goto w
}
func Fn4135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, k, q, r, J, i, l, e, s, t, u, v, n, w, K, x int32
	var L, N, O, y, P, z, A, Q, R, g, f, S, B, T, U, V int32
	var W, d, X, C, Y, Z, aa, ab, ac, ad, ae, af, j, ag, ah, ai int32
	var D, aj, ak, al, am, an, ao, h, ap, aq, ar, o, as, E, at, F int32
	var au, av, aw int32
	var c, G, p, H float64
	_, _ = Z, ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + I
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q != 12 {
		i = k
		l = q
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	i = r
	l = J
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch l&255 + -7 {
	case 0:
		g = i
		goto e
	default:
		v = i
		n = l
	case 3:
		goto l
	}
m:
	switch n&255 + -6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	z = n & 255
	if uint32(z) < 3 {
		goto p
	}
	A = 0
	m.StepsLeft = b - 1
	Fn5351(m, A, 8489875, A)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if as == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 28
e:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(S) {
		goto q
	}
	d = f
g:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch X + -1 {
	case 0:
		goto r
	case 1:
		h = 0
		goto c
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		C = e
		goto h
	default:
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	Fn4136(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = s + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if u == 7 {
		g = t
		goto e
	}
	v = t
	n = u
	goto m
n:
	y = 0
	m.StepsLeft = b - 1
	Fn5351(m, y, 8414674, y)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K == 1 {
		goto w
	}
	x = 0
x:
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, w, e+x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
w:
	x = 16
	goto x
a:
	m.StepsLeft = b
	return 0
p:
	if z != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	B = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if U&64 != 0 {
		d = B
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V + -1
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	d = W
	goto g
c:
	m.StepsLeft = b - 1
	ap = Fn5250(m, d, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h = an
	goto c
u:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
y:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = 0
i:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(c, base.F64_convert_i32_s(j)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&64 != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	h = 1
	goto c
t:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	h = ab
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Z = Fn5247(m, d, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
r:
	C = 11253836
	goto h
z:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto A
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto B
	}
A:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto C
	}
	H = p
D:
	j = base.I32_trunc_sat_f64_u(H)
	goto i
B:
	j = base.I32_trunc_sat_f64_s(c)
	goto i
C:
	H = base.F64_add(base.F64_ceil(p), G)
	goto D
j:
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	if ak == 0 {
		h = j
		goto c
	}
	goto b
	goto b
}
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, l, v, w, K, h, x, L, N, O, c, i, y, P int32
	var z, j, Q, R, A, S, n, e, T, U, o, V, W, X, f, Y int32
	var Z, k, aa, ab, ac, ad, ae, p, B, q, af, ag, ah, ai, C, aj int32
	var ak, al, r, am, D, an, E, ao, ap, aq, F, ar, s, as, G, at int32
	var g, au, t, u, av, H, aw, ax, ay int32
	var az int64
	I = m.G0
	d = I - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + J
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v != 12 {
		h = l
		x = v
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	h = w
	x = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + O
	i = l0 + N
	switch x&255 + -8 {
	case 0:
		z = h
		goto d
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn3875(m, h, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if am == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	E = an + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if ar == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	G = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	if G != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if au != 12 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if H&65280 == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
g:
	m.StepsLeft = b - 1
	Fn5094(m, s)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ay + 28
d:
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Q != 6 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	n = R
	e = 0
m:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	m.StepsLeft = b - 1
	o = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 1, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	m.StepsLeft = b - 1
	f = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 1, d, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f != c {
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa != 1 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(k)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(f))) = az
	m.StepsLeft = b - 1
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if P != 8 {
		goto k
	}
	z = y + 8
	goto d
l:
	m.StepsLeft = b - 1
	A = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		n = A
		e = A
		goto m
	}
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	B = L & 3
	if B == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if af&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3626(m, c, p, q, B)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ae != 15 {
		p = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
o:
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	if ad == 0 {
		p = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, p, X, q, Y, k, Z, E, aa, F, d, ab, f, ac, r int32
	var g, ad, e, G, H, ae, s, af, ag, ah, ai, aj, t, ak, u, al int32
	var I, am, an, ao, ap, J, aq, h, K, ar, as, L, N, at, v, j int32
	var w, au, O, P, x, Q, l, n, av, R, aw, ax, S, y, T, z int32
	var A, U, ay, az, B, aA, aB, aC, i, aD, aE, o, aF, aG, aH, aI int32
	var aJ, C, V, D, aK, aL, aM, aN int32
	var aO int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + W
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch Z + -8 {
	case 0:
		F = k
		goto e
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3875(m, k, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aN + 28
e:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = X + p&-4
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab != ac {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r < 16 {
		goto n
	}
	g = d + r
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ad == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if G&7296 == 0 {
		goto f
	}
	if G&128 != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	if H != 0 {
		s = H
		goto p
	}
	m.StepsLeft = b - 1
	ae = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	s = ae
p:
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if af != s {
		goto q
	}
	t = 1
g:
	if t != 0 {
		goto f
	}
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ak != 8 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if I&65280 == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aa != 8 {
		goto l
	}
	F = E + 8
	goto e
c:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	m.StepsLeft = b - 1
	B = m.T0[az].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, U, 1, f)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if B != 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	m.StepsLeft = b - 1
	i = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, U, 1, f, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if i != c {
		goto t
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aE != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF != 1 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(i))) = aO
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
n:
	if 0 < r {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(K) < 2 {
		v = h
		goto u
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ar&64 != 0 {
		L = h
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + -1
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = as
v:
	m.StepsLeft = b - 1
	N = Fn5221(m, L)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	v = N
u:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	au = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(w+(au|O)<<2)))
	if P == -1 {
		goto h
	}
	x = w + P
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q == j {
		z = x
		goto i
	}
	l = x
	n = Q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if av != O {
		goto d
	}
	if n == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R != aw {
		goto d
	}
	m.StepsLeft = b - 1
	ax = Fn7207(m, n+16, j+16, R)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		z = l
		goto i
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if S == -1 {
		goto h
	}
	y = w + S
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T != j {
		l = y
		n = T
		goto w
	}
	z = y
i:
	A = z
x:
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto a
f:
	J = p & 3
	if J == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3626(m, c, g, e, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ag&8 == 0 {
		t = 0
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aj = Fn3122(m, ai, s)
	a = m.M
	b = m.StepsLeft
	t = aj
	goto g
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if an&128 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
y:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		goto z
	}
b:
	m.StepsLeft = b
	return 0
h:
	A = 0
	goto x
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	V = p & 3
	if V == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aK&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3626(m, c, C, D, V)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
s:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aJ != 15 {
		C = B
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
t:
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	if aI == 0 {
		C = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, s, an, H, ao, I, e, ap, aq, ar, g, as, h, at, au, j int32
	var av, d, J, aw, ax, k, l, ay, az, t, aA, K, u, v, w, L int32
	var N, O, P, Q, x, aB, y, z, aC, R, S, A, T, n, o, aD int32
	var U, aE, aF, V, B, W, C, p, aG, aH, aI, X, Y, aJ, f, Z int32
	var aa, ab, aK, D, ac, aL, q, aM, ad, aN, aO, aP, aQ, aR, aS, c int32
	var aT, aU, ae, af, ag, aV, E, ah, aW, r, aX, ai, aY, aZ, i, aj int32
	var a0, a1, F, G, a2, ak, a3, a4, al int32
	var a5, a6, a7 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch an + -8 {
	case 0:
		I = s
		goto f
	default:
	case 2:
		goto m
	}
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 1
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = a4
o:
	m.StepsLeft = b
	return al + 28
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	c = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, aP, 3, g, l0+aQ)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+aU {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae&65280 == 0 {
		r = c
		goto g
	}
	if ae&255 != 10 {
		E = c
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = af + 8
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aV == 0 {
		r = ag
		goto g
	}
	E = ag
r:
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
	r = E
g:
	a6 = *(*int64)(unsafe.Add(a, uint32(r)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = l0 + aX
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(ai))) = a6
	goto a
c:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if Z&65280 == 0 {
		q = f
		goto h
	}
	if Z&255 != 10 {
		D = f
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = aa + 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aK == 0 {
		q = ab
		goto h
	}
	D = ab
s:
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	aL = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL + 1
	q = D
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(q)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aM
	aN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(ad))) = a5
	al = l1
	goto o
i:
	Y = e + X
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if aJ == 0 {
		goto b
	}
	f = Y
	goto c
f:
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = aq + ar
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap != as {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= h {
		X = h
		goto i
	}
	if h < 1 {
		goto t
	}
	if h&2 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	X = au
	goto i
m:
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ao != 8 {
		goto n
	}
	I = H + 8
	goto f
t:
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if h == -1 {
		y = j
		goto u
	}
	J = -2 - h
	aw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(aw*24) <= uint32(J) {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = ax + J
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == d {
		f = k
		goto c
	}
	if l == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay != az {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t != aA {
		goto d
	}
	K = 16
	u = 0
	if t == u {
		x = u
		goto j
	}
	v = l + K
	w = d + K
	L = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if N != O {
		goto w
	}
	P = 1
	Q = L + -1
	if Q != 0 {
		v = v + P
		w = w + P
		L = Q
		goto v
	}
	x = u
j:
	if x == 0 {
		f = k
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = aB
u:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(z+(aC|R)<<2)))
	if S == -1 {
		goto k
	}
	A = z + S
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T == d {
		C = A
		goto l
	}
	n = A
	o = T
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aD != R {
		goto e
	}
	if o == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != aE {
		goto e
	}
	m.StepsLeft = b - 1
	aF = Fn7207(m, o+16, d+16, U)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		C = n
		goto l
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if V == -1 {
		goto k
	}
	B = z + V
	W = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if W != d {
		n = B
		o = W
		goto x
	}
	C = B
l:
	p = C
y:
	if p == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aH - p + -2
	f = p
	goto c
w:
	x = N - O
	goto j
k:
	p = 0
	goto y
q:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aZ != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj != 1 {
		goto z
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 == 0 {
		goto a
	}
p:
	m.StepsLeft = b
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + -1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if ak&65280 == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	goto a
}
func Fn4362(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, y, z, ae, af, k, ag, ah, l, ai, A, aj, B, ak, al int32
	var am, an, d, ao, n, ap, C, aq, o, D, E, ar, as, F, at, au int32
	var p, av, G, aw, H, ax, ay, az, aA, c, aB, aC, aD, aE, q, aF int32
	var I, aG, J, aH, aI, aJ, r, aK, aL, K, aM, aN, s, aO, L, aP int32
	var N, aQ, aR, aS, aT, O, P, f, aU, Q, R, t, u, S, T, aV int32
	var aW, U, g, V, h, W, aX, v, i, j, aY, X, aZ, a0, Y, Z int32
	var aa, w, a1, x, a2, a3, e, ab, a4, a5, a6 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	if y != 0 {
		d = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	af = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	k = Fn4835(m, ae, af, 512)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if k != 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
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
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a6
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch ap + -6 {
	case 0:
		o = n
		goto e
	default:
	case 4:
		goto l
	}
m:
	F = 0
	m.StepsLeft = b - 1
	Fn5351(m, F, 8472805, F)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if av == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
k:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(am+an))) = k
	d = k
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	if c != 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	if aB != 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn3612(m, d, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aF == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	az = Fn3160(m, d, D, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
	goto f
e:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if E == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ar = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if aq != 6 {
		goto m
	}
	o = C + 8
	goto e
n:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aJ != 2 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r&1 == 0 {
		K = r
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+r)))
	K = aL
q:
	if K != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aO == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aS&16 != 0 {
		v = d
		i = 0
		goto i
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aT != 8 {
		goto j
	}
	O = 776
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if f != d {
		goto r
	}
	v = P
	i = O
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	X = j + aY + 3
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aZ == 1 {
		aa = X
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(Y) < uint32(j) {
		goto t
	}
	Z = j
u:
	aa = a0 + X - Z
s:
	w = aa << 4
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(w) <= uint32(a1-x) {
		goto v
	}
	m.StepsLeft = b - 1
	a2 = Fn3574(m, w)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = a2
	ab = i | 262144
w:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
j:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
r:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aU&1 == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if Q != 0 {
		goto y
	}
	W = 0
z:
	if W == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = aX
	i = O
	goto i
c:
	W = h
	goto z
x:
	U = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(g == d)
	if g == d {
		h = V
		goto c
	}
	if g != 0 {
		U = g
		goto A
	}
	h = V
	goto c
y:
	R = Q + 1
	t = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = R + -1
	S = 0
	T = base.B2i32(u != S)
	if u == S {
		h = T
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+284))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+t)))
	if aW != d {
		R = u
		t = t + 4
		goto B
	}
	h = T
	goto c
t:
	Z = Y
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[1])) = x + w
	e = x
	ab = i
	goto w
}
func Fn4370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, ab, ac, f, ad, x, ae, y, af, ag, ah, z, ai, n, A int32
	var B, aj, ak, C, al, am, o, an, D, ao, E, ap, aq, ar, as, c int32
	var at, au, av, aw, p, ax, F, ay, G, az, aA, aB, q, aC, aD, H int32
	var aE, aF, r, aG, I, aH, J, aI, aJ, aK, aL, K, L, i, aM, N int32
	var O, s, t, P, Q, aN, aO, R, j, S, k, T, aP, aQ, u, aR int32
	var U, aS, aT, h, g, l, aU, V, aV, aW, W, X, Y, v, aX, w int32
	var aY, aZ, e, Z, a0, a1 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn4831(m, 0, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ac
	if d != 0 {
		goto j
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ad == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ae + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a1
a:
	m.StepsLeft = b
	return 0
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ah + -6 {
	case 0:
		n = f
		goto e
	default:
	case 4:
		goto k
	}
l:
	C = 0
	m.StepsLeft = b - 1
	Fn5351(m, C, 8472805, C)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if an == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
f:
	if c != 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, _consts[13]))
	if at != 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn3612(m, d, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ax == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ay + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	ar = Fn3160(m, d, A, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
	goto f
e:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if B == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	aj = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = aj
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if ai != 6 {
		goto l
	}
	n = z + 8
	goto e
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aB != 2 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 == 0 {
		H = q
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+q)))
	H = aD
p:
	if H != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aG == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
h:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aK&16 != 0 {
		goto q
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aL != 8 {
		goto i
	}
	K = 776
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if i != d {
		goto r
	}
	h = L
	g = K
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	V = l + aU + 3
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aV == 1 {
		Y = V
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(W) < uint32(l) {
		goto t
	}
	X = l
u:
	Y = aW + V - X
s:
	v = Y << 4
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v) <= uint32(aX-w) {
		goto v
	}
	m.StepsLeft = b - 1
	aY = Fn3574(m, v)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = aY
	Z = g | 262144
w:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
q:
	u = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1 < uint32(aR&15+-1) {
		h = d
		g = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aS != 8 {
		h = U
		g = u
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(U)+16))
	h = aT
	g = u
	goto c
i:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aM&1 == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if N != 0 {
		goto y
	}
	T = 0
z:
	if T == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = aP
	g = K
	goto c
d:
	T = k
	goto z
x:
	R = i
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(j == d)
	if j == d {
		k = S
		goto d
	}
	if j != 0 {
		R = j
		goto A
	}
	k = S
	goto d
y:
	O = N + 1
	s = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = O + -1
	P = 0
	Q = base.B2i32(t != P)
	if t == P {
		k = Q
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+284))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+s)))
	if aO != d {
		O = t
		s = s + 4
		goto B
	}
	k = Q
	goto d
t:
	X = W
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[1])) = w + v
	e = w
	Z = g
	goto w
}
func Fn4374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, l, T, U, w, V, d, f, W, X, Y, Z, aa, n, x, ab int32
	var ac, o, p, ad, y, q, z, i, j, ae, A, af, ag, B, r, C int32
	var s, g, ah, ai, D, aj, ak, t, al, E, am, F, an, ao, ap, aq int32
	var ar, k, as, G, at, au, H, c, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, I, J, u, aG, aH, aI, e, h, aJ, aK, K, aL, L int32
	var N, aM, O, aN, P, Q, aO, aP int32
	var v, aQ, R float64
	_, _ = Y, ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if T != 6 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	d = U
	f = 0
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if W&10 == 0 {
		goto n
	}
	n = 11252608
o:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		o = x
		goto p
	}
	m.StepsLeft = b - 1
	ab = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = ac
p:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if y == -1 {
		goto f
	}
	q = p + y
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z == d {
		s = q
		goto g
	}
	i = q
	j = z
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ae != o {
		goto d
	}
	if j == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != af {
		goto d
	}
	m.StepsLeft = b - 1
	ag = Fn7207(m, j+16, d+16, A)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto g
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == -1 {
		goto f
	}
	r = p + B
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if C != d {
		i = r
		j = C
		goto q
	}
	s = r
g:
	g = s
r:
	if f == 0 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah&64 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
h:
	if g != 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = ap
i:
	aJ = *(*int32)(unsafe.Add(a, _consts[13]))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aK
l:
	m.StepsLeft = b - 1
	w = Fn5123(m, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		d = w
		f = w
		goto m
	}
b:
	m.StepsLeft = b
	return 0
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if X&16 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Y = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = aa
	goto o
f:
	g = 0
	goto r
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aq != 12 {
		k = g
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	k = ar
v:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as&1 == 0 {
		goto w
	}
	c = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch av + -3 {
	case 0:
		goto c
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	default:
	}
F:
	e = 0
a:
	h = e ^ 1
	goto i
w:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if G != 10 {
		H = G
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	H = au
G:
	h = base.B2i32(1 < uint32(H&255))
	goto i
y:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aI != 0)
	goto a
c:
	e = 1
	goto a
z:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(v, v) != 0 {
		R = v
		goto H
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(c)))
	R = aQ
H:
	if base.F64_ne(R, float64(0)) != 0 {
		goto c
	}
	goto F
A:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if 1 < uint32(J) {
		goto c
	}
	u = 0
	if J == u {
		e = u
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if aG == 48 {
		e = u
		goto a
	}
	goto c
B:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	e = base.B2i32(aF != 0)
	goto a
C:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if aB == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	e = aC
	goto a
D:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	e = base.B2i32(ay != 0)
	goto a
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aw + 8
	goto x
t:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K == 18 {
		goto I
	}
	if K == 34 {
		goto J
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto K
	}
	L = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l0+aL)+8)) = L
	m.StepsLeft = b
	return l1 + 28
j:
	m.StepsLeft = b - 1
	aO = Fn3659(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	m.StepsLeft = b
	return aO
k:
	m.StepsLeft = b
	return P
J:
	if h&1 != 0 {
		goto M
	}
	m.StepsLeft = b
	return l1 + 56
I:
	if h&1 == 0 {
		goto N
	}
	m.StepsLeft = b
	return l1 + 56
K:
	L = 3
	goto L
N:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aM != 1 {
		P = N
		goto k
	}
	Q = N
	goto j
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aN == 1 {
		Q = O
		goto j
	}
	P = O
	goto k
}
func Fn4376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, ab, d, ac, j, s, ad, A, B, t, C, l, n, ae, D int32
	var af, ag, E, u, F, v, G, o, ah, ai, aj, H, ak, I, al, J int32
	var K, p, am, an, w, ao, ap, aq, f, L, ar, x, N, as, at, h int32
	var O, au, P, Q, av, R, aw, c, ax, ay, az, S, T, y, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, U, V, aM, aN, aO, aP int32
	var aQ, e, i, aR, aS, W, aT, X, Y, aU, Z, aV, q, r, aW, aX int32
	var z, aY, aa float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ab != 7 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch ac + -4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	m.StepsLeft = b - 1
	ao = Fn4377(m, d, g, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	if aq != 0 {
		goto i
	}
	f = ao
j:
	L = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ar&L != 0 {
		goto r
	}
	x = 0
	if f == x {
		h = x
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(N) < 2 {
		h = x
		goto g
	}
	if N != 10 {
		h = 1
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	h = base.B2i32(at != 1)
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O == 18 {
		goto s
	}
	if O == 34 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto u
	}
	P = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l0+au)+8)) = P
	m.StepsLeft = b
	return l1 + 28
d:
	m.StepsLeft = b - 1
	aW = Fn3659(m, l0, r)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = b
	return aW
e:
	m.StepsLeft = b
	return q
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 18 {
		goto x
	}
	if W == 34 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto z
	}
	X = 2
A:
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = X
	m.StepsLeft = b
	return l1 + 28
i:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aS
f:
	aR = *(*int32)(unsafe.Add(a, _consts[13]))
	if aR == 0 {
		goto w
	}
	goto i
a:
	i = e ^ 1
	goto f
c:
	e = 1
	goto a
o:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aL == 1 {
		goto B
	}
	U = 0
C:
	V = g + U
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aM&1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aN = Fn4378(m, k, V, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	i = aN
	goto f
p:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ah&4 == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ai) <= uint32(o) {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = aj + o<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if ak != 0 {
		w = H
		goto l
	}
k:
	w = 0
l:
	f = w
	goto j
q:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s+(ad|A)<<2)))
	if B == -1 {
		goto m
	}
	t = s + B
	C = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if C == j {
		v = t
		goto n
	}
	l = t
	n = C
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ae != A {
		goto h
	}
	if n == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D != af {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn7207(m, n+16, j+16, D)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		v = l
		goto n
	}
h:
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if E == -1 {
		goto m
	}
	u = s + E
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F != j {
		l = u
		n = F
		goto F
	}
	v = u
n:
	G = v
G:
	f = G
	goto j
m:
	G = 0
	goto G
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = I + (al|o)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto k
	}
	p = I + K
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if am != o {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if an == 0 {
		w = p
		goto l
	}
I:
	J = p + 12
	goto H
b:
	m.StepsLeft = b
	return 0
r:
	if f == 0 {
		i = L
		goto f
	}
	c = f
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ax + -3 {
	case 0:
		goto c
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	default:
	}
R:
	e = 0
	goto a
t:
	if h != 0 {
		goto S
	}
	m.StepsLeft = b
	return l1 + 56
s:
	if h == 0 {
		goto T
	}
	m.StepsLeft = b
	return l1 + 56
u:
	P = 3
	goto v
T:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if av != 1 {
		q = Q
		goto e
	}
	r = Q
	goto d
S:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aw == 1 {
		r = R
		goto d
	}
	q = R
	goto e
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aK + 8
	goto J
P:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	e = base.B2i32(aJ != 0)
	goto a
O:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if aF == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	aG = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	e = aG
	goto a
N:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	e = base.B2i32(aC != 0)
	goto a
M:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if 1 < uint32(T) {
		goto c
	}
	y = 0
	if T == y {
		e = y
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if aA == 48 {
		e = y
		goto a
	}
	goto c
L:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(z, z) != 0 {
		aa = z
		goto U
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aY = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = aY
U:
	if base.F64_ne(aa, float64(0)) != 0 {
		goto c
	}
	goto R
K:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(ay != 0)
	goto a
B:
	U = 16
	goto C
D:
	m.StepsLeft = b - 1
	aP = Fn4379(m, k, V, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	i = aP
	goto f
y:
	if i != 0 {
		goto V
	}
	m.StepsLeft = b
	return l1 + 56
x:
	if i == 0 {
		goto W
	}
	m.StepsLeft = b
	return l1 + 56
z:
	X = 3
	goto A
W:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aU == 1 {
		r = Y
		goto d
	}
	q = Y
	goto e
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if aV == 1 {
		r = Z
		goto d
	}
	q = Z
	goto e
}
func Fn4382(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ad, j, ae, z, A, af, p, ag, B, C, ah, ai, aj, ak, al int32
	var D, e, am, k, an, ao, ap, E, aq, F, ar, G, H, l, as, at int32
	var q, au, av, aw, i, r, ax, I, J, s, K, n, o, ay, L, az int32
	var aA, N, t, O, u, P, g, Q, aB, v, R, aC, aD, c, aE, aF int32
	var aG, S, T, w, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, f int32
	var d, aS, x, aT, U, aU, V, aV, aW, aX, aY, W, aZ, X, Y, a0 int32
	var Z, a1, aa, ab, a2, a3 int32
	var y, a4, ac float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ae + -7 {
	case 0:
		D = j
		goto g
	default:
		p = j
	case 3:
		goto o
	}
p:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ag == 1 {
		goto q
	}
	B = 0
r:
	C = h + B
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ah&1 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	ai = Fn4378(m, p, C, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	d = ai
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aT == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
h:
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	if aX == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aY
g:
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch am + -4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	m.StepsLeft = b - 1
	au = Fn4377(m, e, h, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
	if aw == 0 {
		g = au
		goto e
	}
	d = 0
	goto a
o:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = z + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if af == 7 {
		D = A
		goto g
	}
	p = A
	goto p
q:
	B = 16
	goto r
s:
	m.StepsLeft = b - 1
	ak = Fn4379(m, p, C, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		d = ak
		goto a
	}
c:
	m.StepsLeft = b
	return 0
e:
	Q = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aB&Q != 0 {
		goto w
	}
	v = 0
	if g == v {
		d = v
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(R) < 2 {
		d = v
		goto a
	}
	if R != 10 {
		d = 1
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	d = base.B2i32(aD != 1)
	goto a
v:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(r+(ax|I)<<2)))
	if J == -1 {
		goto i
	}
	s = r + J
	K = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if K == i {
		u = s
		goto j
	}
	n = s
	o = K
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ay != I {
		goto f
	}
	if o == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L != az {
		goto f
	}
	m.StepsLeft = b - 1
	aA = Fn7207(m, o+16, i+16, L)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		u = n
		goto j
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if N == -1 {
		goto i
	}
	t = r + N
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O != i {
		n = t
		o = O
		goto x
	}
	u = t
j:
	P = u
y:
	g = P
	goto e
u:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if an&4 == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ao) <= uint32(k) {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = ap + k<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if aq != 0 {
		q = E
		goto l
	}
k:
	q = 0
l:
	g = q
	goto e
z:
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = F + (ar|k)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto k
	}
	l = F + H
	as = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if as != k {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if at == 0 {
		q = l
		goto l
	}
B:
	G = l + 12
	goto A
i:
	P = 0
	goto y
w:
	if g == 0 {
		d = Q
		goto a
	}
	c = g
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch aE + -3 {
	case 0:
		goto d
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	default:
	}
K:
	f = 0
b:
	d = f ^ 1
	goto a
d:
	f = 1
	goto b
J:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aR + 8
	goto C
I:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	f = base.B2i32(aQ != 0)
	goto b
H:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if aM == 50 {
		goto d
	}
	m.StepsLeft = b - 1
	aN = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	f = aN
	goto b
G:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	f = base.B2i32(aJ != 0)
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if 1 < uint32(T) {
		goto d
	}
	w = 0
	if T == w {
		f = w
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if aH == 48 {
		f = w
		goto b
	}
	goto d
E:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(y, y) != 0 {
		ac = y
		goto L
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(c)))
	ac = a4
L:
	if base.F64_ne(ac, float64(0)) != 0 {
		goto d
	}
	goto K
D:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.B2i32(aF != 0)
	goto b
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W == 18 {
		goto M
	}
	if W == 34 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto O
	}
	X = 2
P:
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = X
	m.StepsLeft = b
	return l1 + 28
m:
	m.StepsLeft = b - 1
	a2 = Fn3659(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	m.StepsLeft = b
	return a2
n:
	m.StepsLeft = b
	return aa
N:
	if d != 0 {
		goto Q
	}
	m.StepsLeft = b
	return l1 + 56
M:
	if d == 0 {
		goto R
	}
	m.StepsLeft = b
	return l1 + 56
O:
	X = 3
	goto P
R:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if a0 != 1 {
		aa = Y
		goto n
	}
	ab = Y
	goto m
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if a1 == 1 {
		ab = Z
		goto m
	}
	aa = Z
	goto n
}
func Fn4415(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, K, u, v, au, av, w, L, aw, x, ax, ay, c, az, y, aA int32
	var N, z, O, aB, g, aC, aD, aE, aF, aG, aH, i, aI, P, aJ, aK int32
	var Q, R, aL, S, aM, d, aN, j, aO, T, U, A, B, V, W, aP int32
	var aQ, X, k, Y, l, Z, n, aR, aa, aS, aT, ab, ac, aU, ad, aV int32
	var e, aW, o, aX, ae, af, C, D, ag, ah, aY, aZ, ai, p, aj, q int32
	var ak, E, al, a0, a1, a2, a3, h, F, a4, a5, G, a6, a7, a8, H int32
	var f, a9, r, ba, am, an, I, J, ao, ap, bb, bc, aq, s, ar, t int32
	var as, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(at)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + av
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if L&65280 == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
n:
	x = K + -8
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(ax)>>(uint(az)%32))&1 != 0 {
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y&29360128 == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aA != 8 {
		goto c
	}
	N = K + -12
	if y&4194304 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(N)))
	if y&524288 != 0 {
		goto p
	}
	O = z + 4
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	g = O
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O+aB<<3) <= uint32(g) {
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if aC&8 == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	m.StepsLeft = b - 1
	aG = Fn3592(m, aD, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return l1 + 28
k:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3594(m, bm, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bo
p:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	m.StepsLeft = b - 1
	bk = Fn3592(m, z, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto k
	}
	goto b
c:
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if E&4096 == 0 {
		goto s
	}
	al = 0
	m.StepsLeft = b - 1
	a0 = Fn3538(m, c, al, al)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto b
	}
s:
	if E&32768 == 0 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a2 != 8 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	h = a3
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if a4 != 8 {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = a5
m:
	f = H
v:
	if f == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if r == f {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ba&1 == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+268))
	if am != 0 {
		goto x
	}
	as = 0
y:
	if as != 0 {
		goto b
	}
h:
	bd = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.StepsLeft = b - 1
	bg = Fn3578(m, E, c, int32(uint32(bf)>>31), 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	goto k
o:
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aR&32 == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(aS) <= uint32(int32(uint32(aa+-1)>>2)) {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	ab = *(*int32)(unsafe.Add(a, uint32(aT+aa)))
	if ab != 0 {
		e = ab
		goto i
	}
A:
	m.StepsLeft = b - 1
	ac = Fn4822(m, n, 0, 128)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ac != 0 {
		e = ac
		goto i
	}
	goto c
d:
	g = g + 8
	goto q
r:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aI&32 == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, _consts[102]))
	if uint32(aJ) <= uint32(int32(uint32(P+-1)>>2)) {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(aK+P)))
	if Q != 0 {
		d = Q
		goto j
	}
C:
	m.StepsLeft = b - 1
	R = Fn4822(m, i, 0, 128)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if R != 0 {
		d = R
		goto j
	}
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if j == d {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aO&1 == 0 {
		goto D
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if T != 0 {
		goto E
	}
	Z = 0
F:
	if Z != 0 {
		goto b
	}
	goto d
B:
	m.StepsLeft = b - 1
	S = Fn4831(m, i, 388)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	d = S
	goto j
e:
	Z = l
	goto F
D:
	X = j
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = base.B2i32(k == d)
	if k == d {
		l = Y
		goto e
	}
	if k != 0 {
		X = k
		goto G
	}
	l = Y
	goto e
E:
	U = T + 1
	A = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = U + -1
	V = 0
	W = base.B2i32(B != V)
	if B == V {
		l = W
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+284))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+A)))
	if aQ != d {
		U = B
		A = A + 4
		goto H
	}
	l = W
	goto e
i:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if o == e {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aX&1 == 0 {
		goto I
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if ae != 0 {
		goto J
	}
	ak = 0
K:
	if ak != 0 {
		goto b
	}
	goto c
z:
	m.StepsLeft = b - 1
	ad = Fn4831(m, n, 388)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	e = ad
	goto i
f:
	ak = q
	goto K
I:
	ai = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(p == e)
	if p == e {
		q = aj
		goto f
	}
	if p != 0 {
		ai = p
		goto L
	}
	q = aj
	goto f
J:
	af = ae + 1
	C = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = af + -1
	ag = 0
	ah = base.B2i32(D != ag)
	if D == ag {
		q = ah
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+284))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+C)))
	if aZ != e {
		af = D
		C = C + 4
		goto M
	}
	q = ah
	goto f
l:
	f = 0
	goto v
u:
	if F != 0 {
		H = F
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if G == 0 {
		goto N
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a6 != 1 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a7 != 0 {
		H = 0
		goto m
	}
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = a8
	goto t
g:
	as = t
	goto y
w:
	aq = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(s == f)
	if s == f {
		t = ar
		goto g
	}
	if s != 0 {
		aq = s
		goto O
	}
	t = ar
	goto g
x:
	an = am + 1
	I = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = an + -1
	ao = 0
	ap = base.B2i32(J != ao)
	if J == ao {
		t = ap
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)+284))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+I)))
	if bc != f {
		an = J
		I = I + 4
		goto P
	}
	t = ap
	goto g
}
func Fn4434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, h, c, F, G, H, I, e, i, J, g, K, L, o, N, p int32
	var O, q, P, Q, R, S, T, U, r, V, W, X, s, f, t, Y int32
	var u, Z, v, aa, ab, w, j, ac, ad, ae, x, k, af, ag, ah, ai int32
	var aj, d, ak, y, al, z, am, A, an, B, C, ao, ap, l, aq, D int32
	var n int32
	_ = ae
	E = m.G0
	h = E - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H != 0 {
		goto g
	}
	e = h
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	if J&260 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if g == 0 {
		goto c
	}
	if g&1 == 0 {
		o = g
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	L = *(*int32)(unsafe.Add(a, uint32(K+g)))
	o = L
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 1 {
		goto j
	}
	p = 11164416
k:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	q = o + O<<2
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P == 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn384(m, c, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(F)+52))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, c, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[106]))
	if c != T {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, _consts[13]))
	if U != 0 {
		goto m
	}
	r = e
n:
	m.StepsLeft = b - 1
	Fn389(m, c, r)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
l:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if W != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if s == 0 {
		goto p
	}
	f = c + 48
	t = s
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if Y == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	w = t + -1
	if w != 0 {
		f = f + 16
		t = w
		goto q
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j&134479872 == 0 {
		goto r
	}
	if j&134217728 == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
s:
	if j&262144 == 0 {
		goto t
	}
	ae = 312
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	m.StepsLeft = b - 1
	Fn5416(m, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aj == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	if ap == 0 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if aq == 149 {
		n = l
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = l
	D = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	n = D
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return n
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + I
	goto h
j:
	p = 11164420
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	r = 0
	goto n
r:
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	goto e
t:
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 26 {
		B = d
		C = z
		goto w
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if am&2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = A
	C = an
w:
	if C&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
v:
	n = l1 + 28
	goto f
}
func Fn4439(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, T, U, V, W, X, Y, Z, aa, r, e, ab, j, i, f int32
	var ac, ad, s, ae, af, t, k, u, ag, v, w, g, x, y, z, A int32
	var B, C, D, E, ah, ai, F, l, G, H, n, aj, ak, I, al, am int32
	var J, an, ao, ap, aq, K, h, L, ar, N, as, O, at, au, P, o int32
	var av, aw, ax, Q, p, ay, az, aA, aB, q, aC, R, S int32
	var aD int64
	_ = ax
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if U&8 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3601(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if W == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X&6 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K == 0 {
		goto i
	}
	h = c + 48
	L = K
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if ar == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	O = as + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	P = L + -1
	if P != 0 {
		h = h + 16
		L = P
		goto j
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o&134479872 == 0 {
		goto k
	}
	if o&134217728 == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
l:
	if o&262144 == 0 {
		goto m
	}
	ax = 312
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[1])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = az
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
f:
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	if aB == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if aC == 149 {
		S = q
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = q
	R = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	m.StepsLeft = b
	return R
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 2 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(e) <= uint32(ab) {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if ac&1 != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + f*28
q:
	s = j << 4
	ae = *(*int32)(unsafe.Add(a, uint32(i)+44))
	af = *(*int32)(unsafe.Add(a, uint32(i)+56))
	t = ae + af
	if t != f {
		goto r
	}
	k = c + s + 41
	u = f - j
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ag != 0 {
		goto h
	}
	v = u + 1
	if v != 0 {
		k = k + -16
		u = v
		goto s
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(F) <= uint32(e) {
		goto t
	}
	l = e<<4 + c + 56
	G = e - F
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	H = G + 1
	if H != 0 {
		l = l + 16
		G = H
		goto u
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 == 0 {
		I = n
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+n)))
	I = ak
v:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return al | 1
a:
	m.StepsLeft = b
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + am
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32, int32))(m, c, J)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if ap != 1 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3642(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	goto d
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if ai&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + e*28
	goto b
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah | 524288
	goto b
r:
	w = f - j
	g = c + s
	x = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = g + (t-f)<<4
	z = 40
	A = g + z
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(y+z))) = B
	C = 32
	aD = *(*int64)(unsafe.Add(a, uint32(g+C)))
	*(*int64)(unsafe.Add(a, uint32(y+C))) = aD
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	D = B | x
	E = w + 1
	if E != 0 {
		w = E
		g = g + -16
		x = D
		goto x
	}
	if D&65280 == 0 {
		goto b
	}
	goto h
k:
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	goto f
m:
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	goto f
g:
	m.StepsLeft = b
	return S
n:
	S = l1 + 28
	goto g
}
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, C, D, E, F, G, H, f, p, I, J, K, d, q, L, N int32
	var h, O, r, P, s, Q, R, e, S, T, t, U, i, V, u, W int32
	var v, X, Y, g, j, Z, w, aa, ab, k, ac, x, ad, y, ae, af int32
	var l, n, ag, o, ah, ai, z, A, aj, ak, al, B int32
	var am, an int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if C&2 == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	D = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = c
	return D
g:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + H
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if J&16 == 0 {
		goto h
	}
	if p&255 != 12 {
		d = f
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	d = K
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L != 1 {
		goto j
	}
	if q&255 == 10 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if r&65280 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
d:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if V == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	v = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Fn5094(m, X)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if o&65280 == 0 {
		z = o
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	z = ai
k:
	if z&255 != 4 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A <= aj {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
e:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if p&255 != 10 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if w&65280 == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ac == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ad + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	Fn5094(m, ae)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	goto d
p:
	m.StepsLeft = c - 1
	e = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	am = *(*int64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	t = e
	goto f
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = R
	goto f
j:
	if q&255 != 10 {
		goto p
	}
	goto c
n:
	an = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto m
}
func Fn4643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, s, e, g, i, I, J, j, t, K, L, c, f, h, k, N int32
	var O, l, u, P, Q, d, R, S, T, n, U, v, V, w, W, X int32
	var Y, Z, o, aa, x, ab, y, ac, ad, ae, af, ag, z, A, p, ah int32
	var ai, B, aj, C, ak, al, am, an, ao, ap, aq, ar, q, as, D, at int32
	var E, au, av, aw, ax, ay, az, r, aA, F, aB, G, aC, aD, aE int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + H
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 == 0 {
		goto h
	}
	if g != 2 {
		goto i
	}
	c = l0 + e
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if h&6 == 0 {
		goto j
	}
	if h != 2 {
		goto k
	}
	d = l0 + f
b:
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	if R == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if S&6 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if U == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	w = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
d:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if Y&6 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aa == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ae
h:
	if g == 8 {
		goto m
	}
	if g != 1 {
		c = 0
		goto a
	}
	c = e
	goto a
i:
	i = l0 + e
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I != 10 {
		c = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	c = J + 8
	goto a
m:
	j = l0 + e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 0 {
		goto n
	}
	if t != 10 {
		c = j
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	c = K + 8
	goto a
n:
	m.StepsLeft = b - 1
	Fn4129(m, e, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		c = 11252440
		goto a
	}
c:
	m.StepsLeft = b
	return 0
j:
	if h == 8 {
		goto o
	}
	if h != 1 {
		d = 0
		goto b
	}
	d = f
	goto b
k:
	k = l0 + f
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 10 {
		d = k
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	d = O + 8
	goto b
o:
	l = l0 + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if u == 0 {
		goto p
	}
	if u != 10 {
		d = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	d = P + 8
	goto b
p:
	m.StepsLeft = b - 1
	Fn4129(m, f, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	d = 11252440
	goto b
l:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[108]))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(ag+z<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if p&1 == af {
		B = p
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+p)))
	B = ai
q:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aj == 1 {
		goto r
	}
	C = 11164416
s:
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	al = *(*int32)(unsafe.Add(a, uint32(B+ak<<2)))
	if al == 3 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3597(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aq&6 == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if as == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	E = at + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto c
	}
f:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aw&6 == 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 0
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ay&6 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aA == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aE + 28
t:
	an = *(*int32)(unsafe.Add(a, _consts[109]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+z<<2)))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32, int32, int32))(m, s, c, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	goto u
r:
	C = 11164420
	goto s
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, o, p, q, i, r, s, j, D, E, g, F, G, H, I int32
	var t, k, l, h, J, e, K, L, N, n, d, O, P, Q, R, S int32
	var T, u, U, V, v, W, f, X, Y, w, Z, aa, x, ab, ac, y int32
	var z, ad, ae, af, ag, ah, A, ai, aj, ak, al, am, an, ao, ap, B int32
	var aq, ar, as, at int32
	var au, av, aw int64
	_, _ = H, ai
	C = m.G0
	c = C - 48
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	p = l1 + 12
	q = -1
	i = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 0
	s = q + 1
	if o == s {
		g = r
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	if j == 0 {
		q = s
		i = i + 4
		goto i
	}
	D = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	if D != 526 {
		g = r
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(j)+12))
	g = base.B2i32(E != 0)
c:
	if o == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if F != 1 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if G != 6 {
		goto b
	}
	m.StepsLeft = a - 1
	H = Fn4884(m, l2+8)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	t = 0
	k = t
	l = p
	h = t
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(J) <= uint32(h) {
		goto k
	}
	e = *(*int32)(unsafe.Add(b, uint32(l)))
	if e != 0 {
		goto l
	}
	if g == 0 {
		B = k
		goto d
	}
	m.StepsLeft = a - 1
	Fn5342(m, 64, 8404166, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	L = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if L != 258 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn5342(m, 64, 8413835, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
m:
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if g == 0 {
		goto n
	}
	if n != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn5342(m, 64, 8413777, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
o:
	m.StepsLeft = a - 1
	Fn4960(m, c, n)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
p:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if S != 1 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+17)))
	if T == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(u))) = U + 1
e:
	V = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if V != 129 {
		goto q
	}
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	if v == 2 {
		goto r
	}
	if l3 == v {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8562520, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return
s:
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8400322, 0)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8421762, 0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = a - 1
	Fn5345(m, 64, 8510600, 0)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if k&1 == 0 {
		goto s
	}
	if l0 == 0 {
		goto u
	}
	au = *(*int64)(unsafe.Add(b, uint32(l2)+16))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = au
	av = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = aw
g:
	m.G0 = c + 48
	m.StepsLeft = a
	return
d:
	k = B
	l = l + 4
	h = h + 1
	goto j
n:
	if n == 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn5342(m, 64, 8413777, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	R = 1
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(R)
	goto p
f:
	ab = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	if ab != 0 {
		goto w
	}
	z = 98
x:
	m.StepsLeft = a - 1
	ad = Fn4918(m, c+24, z&255, l2, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if af != 1 {
		goto y
	}
	m.StepsLeft = a - 1
	Fn5048(m, ad, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
y:
	ah = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	if ah == 0 {
		goto z
	}
	A = c + 24
	m.StepsLeft = a - 1
	ai = Fn4918(m, A, 140, A, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
z:
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if ak != 129 {
		goto A
	}
	al = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
	m.StepsLeft = a - 1
	Fn4991(m, 0, d, c+24, al)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	B = 1
	goto d
q:
	f = d
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if X&65534 != 512 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(b, uint32(f)+8))
	f = Y
	goto B
D:
	if x == 0 {
		goto t
	}
	goto f
C:
	w = 0
	m.StepsLeft = a - 1
	Z = Fn5033(m, f)
	b = m.M
	a = m.StepsLeft
	if Z == w {
		x = w
		goto E
	}
	m.StepsLeft = a - 1
	aa = Fn4979(m, f)
	b = m.M
	a = m.StepsLeft
	x = aa ^ 1
E:
	goto D
w:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if ac == 8 {
		goto F
	}
	y = -101
G:
	z = y
	goto x
F:
	y = 84
	goto G
A:
	an = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	if an == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	Fn4963(m, d, c+24)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto h
H:
	m.StepsLeft = a - 1
	Fn4992(m, d, c+24)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
u:
	m.StepsLeft = a - 1
	Fn4987(m, l2)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aa, d, ab, ac, e, ad, u, ae, af, ag, v, ah, w, B, ai int32
	var C, aj, j, D, o, p, E, F, ak, al, q, am, G, an, ao, H int32
	var ap, aq, ar, as, at, x, au, I, av, aw, ax, J, ay, r, f, g int32
	var K, az, aA, aB, aC, k, L, N, h, y, z, aD, l, aE, aF, O int32
	var aG, aH, aI, aJ, aK, aL, aM, c, aN, aO, P, Q, R, S, aP, aQ int32
	var aR, T, aS, U, V, W, s, aT, aU, aV, aW, A, X, n, i, Y int32
	var aX, aY, Z, aZ, a0, a1, a2 int32
	var a3, a4, a5 int64
	_, _ = an, ax
	t = 0
	aa = m.G0
	d = aa - 48
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if ad != 256 {
		j = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ae != 64 {
		j = t
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if af != 6 {
		j = t
		goto b
	}
	ag = 0
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(ah)+84))
	if v != w {
		goto j
	}
	D = 1
k:
	if D == 0 {
		goto l
	}
	o = 11252160
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 0
	if o == p {
		q = p
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F&16 != 0 {
		q = p
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ak == 0 {
		goto n
	}
	q = 1
d:
	if q == 0 {
		goto o
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(am)
p:
	H = *(*int32)(unsafe.Add(a, _consts[110]))
	ap = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap | 131072
g:
	m.StepsLeft = b - 1
	Fn4960(m, d, ab)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn5046(m, l0, 82, d+24, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aO != 1 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, _consts[110]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+120))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = Q + R<<4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if aP == 6 {
		U = P
		V = Q
		W = R
		goto r
	}
	m.StepsLeft = b - 1
	Fn5114(m, S)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, _consts[110]))
	aS = *(*int32)(unsafe.Add(a, uint32(T)+120))
	U = T
	V = aS
	W = aR
r:
	s = *(*int32)(unsafe.Add(a, uint32(V+W<<4)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aT != 0 {
		A = U
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	aV = Fn5286(m, s+16, aU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[110]))
	A = aW
s:
	X = *(*int32)(unsafe.Add(a, uint32(A)+52))
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = X + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
q:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if n == 173 {
		goto t
	}
	i = 3
u:
	switch l2 {
	default:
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
	}
	Y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Y)
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
l:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	ar = Fn5049(m, aq)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto A
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	at = as | 32768
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(at)
A:
	m.StepsLeft = b - 1
	x = Fn5028(m, d+24, e, l2, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	switch I + -84 {
	case 0, 3:
		goto h
	case 1, 2:
		goto e
	default:
	}
	switch I + -93 {
	case 0, 3:
		goto h
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn4990(m, d+24, e, l2)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if ac&65535 != 514 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aw != 2 {
		goto i
	}
	ax = 11252352
	J = *(*int32)(unsafe.Add(a, _consts[111]))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	r = *(*int32)(unsafe.Add(a, _consts[112]))
	f = J + r*28 + -24
	g = r
	K = ay
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto C
	}
	k = 0
f:
	L = r - k
	if uint32(r) < uint32(L) {
		goto D
	}
	N = L
E:
	h = J + k*28
	y = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto i
	}
	z = h + 24
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aD == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	l = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l))) = a4
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aF
	O = h + 16
	a5 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a5
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aG)
	aH = 28
	aI = *(*int32)(unsafe.Add(a, _consts[110]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+64))
	aK = base.I32_div_s(l-aJ, aH)
	*(*int32)(unsafe.Add(a, uint32(O))) = aK
G:
	h = h + 28
	y = y + -1
	goto F
b:
	D = j
	goto k
j:
	B = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if B != ai {
		j = ag
		goto b
	}
	C = 16
	m.StepsLeft = b - 1
	aj = Fn7207(m, v+C, w+C, B)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(aj == 0)
	goto b
o:
	G = 0
	m.StepsLeft = b - 1
	an = Fn4918(m, d+24, 184, G, G)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto p
n:
	if F&4194304 == 0 {
		q = p
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	o = al
	goto m
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 3
	goto e
i:
	m.StepsLeft = b - 1
	Fn5052(m, d+24, l2)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto g
H:
	k = g + -1
	goto f
C:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+23))))
	if az != 2 {
		k = g
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aA != K {
		k = g
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f+21))))
	if aB != 2 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + -28
	g = g + -1
	K = aC
	goto B
D:
	N = 0
	goto E
t:
	i = 1
	goto u
z:
	a2 = i*5 + n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a2)
	goto c
y:
	a1 = i<<2 + n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a1)
	goto c
x:
	Z = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	a0 = aZ + i*3
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(a0)
	goto c
w:
	aY = i<<1 + n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aY)
	goto c
v:
	aX = i + n
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aX)
	goto c
}
func Fn5062(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, d, O, P, Q, c, R, s, t, S, T, i, j, U, u, k int32
	var v, g, h, V, w, W, X, x, l, y, n, o, e, Y, Z, aa int32
	var ab, z, p, ac, A, ad, q, B, ae, af, C, ag, ah, D, r, ai int32
	var aj, ak, al, E, am, an, f, ao, ap, aq, F, ar, as, G, H, I int32
	var at, au, J, av, aw, K, L int32
	_ = S
	N = m.G0
	d = N - 48
	m.G0 = d
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if O != 64 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if P != 6 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c = Fn5184(m, Q, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[113]))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		i = t
		goto h
	}
	m.StepsLeft = b - 1
	S = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = T
h:
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	U = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j+(U|i)<<2)))
	if u == -1 {
		goto d
	}
	k = j + u
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == c {
		n = k
		goto e
	}
	g = k
	h = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if V != i {
		goto c
	}
	if h == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != W {
		goto c
	}
	m.StepsLeft = b - 1
	X = Fn7207(m, h+16, c+16, w)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		n = g
		goto e
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto d
	}
	l = j + x
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y != c {
		g = l
		h = y
		goto i
	}
	n = l
e:
	o = n
j:
	if o == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Y == 1 {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if Z&2 == 0 {
		goto f
	}
k:
	aa = *(*int32)(unsafe.Add(a, _consts[110]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+100))
	z = 1
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac != z {
		goto l
	}
	B = int32(uint32(p&8) >> 3)
m:
	if B == 0 {
		goto n
	}
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	C = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4960(m, d+24, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	r = Fn4918(m, D, 118, D, d+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+25)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ak&64 != 0 {
		E = 6
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	E = 262
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	m.StepsLeft = b - 1
	am = Fn4920(m, d+8)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l1
p:
	m.G0 = d + 48
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	f = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	ap = 61
	*(*uint8)(unsafe.Add(a, uint32(f)+24)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	F = l1 + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar == 1 {
		I = F
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+56))
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(G) < uint32(l1) {
		goto r
	}
	H = l1
s:
	I = as + F - H
q:
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+26)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I << 4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if au&64 != 0 {
		goto t
	}
	J = 262
u:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = J
	m.StepsLeft = b - 1
	av = Fn4920(m, d+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
		K = *(*int32)(unsafe.Add(a, _consts[110]))
		L = *(*int32)(unsafe.Add(a, uint32(K)+52))
		*(*int32)(unsafe.Add(a, uint32(K)+52)) = L + 4
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = L
		goto p
	}
a:
	m.StepsLeft = b
	return
d:
	o = 0
	goto j
l:
	if p&512 != 0 {
		q = z
		goto g
	}
	A = 0
	if p&8192 == A {
		q = A
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+100))
	q = base.B2i32(ad != ab)
g:
	B = q
	goto m
r:
	H = G
	goto s
t:
	J = 6
	goto u
}
func Fn5108(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, g, A, f, B, C, D, E, k int32
	var F, G, H, I, l, J, K, L, N, O, P, Q, R, S, T, n int32
	var U, V, o, e, p, W, X, h, i, Y, q, Z int32
	var d, r, j, s float64
	var aa int64
	t = m.G0
	c = t - 32
	m.G0 = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch u + -1 {
	default:
	case 2:
		goto e
	case 3:
		goto b
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p != 1 {
		goto l
	}
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l, c+16, 4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -1 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	R = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430646, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if V == n {
		goto n
	}
	o = 1
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = base.B2i32(H != 0)
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	B = Fn5109(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	k = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
d:
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	Fn5095(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	m.StepsLeft = b
	return
p:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto q
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto r
	}
q:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(j, float64(0)) != 0 {
		goto s
	}
	s = j
t:
	g = base.I32_trunc_sat_f64_u(s)
	goto d
r:
	g = base.I32_trunc_sat_f64_s(d)
	goto d
s:
	s = base.F64_add(base.F64_ceil(j), r)
	goto t
n:
	o = U
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = p + -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if q&65280 == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	goto c
}
func Fn5242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, J, q, K, c, L, N, O, f, P, Q, R, S, T, U int32
	var V, i, W, X, r, Y, s, Z, t, u, g, aa, ab, ac, ad, ae int32
	var v, w, x, d, af, y, ag, ah, ai, z, A, aj, ak, al, am, B int32
	var C, D, E, F, j, k, G, H, an, ao, ap, aq, h, I, ar, as int32
	var at, au, e, l, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o&4 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(p) <= uint32(l1) {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = J + l1<<4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K == 0 {
		goto c
	}
	h = q
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if I == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
l:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	e = h
	l = as
	n = at
e:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	m.StepsLeft = b
	return e
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = l1 << 4
	D = B + C
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(E) {
		goto f
	}
	F = E << 4
	j = C - F
	k = B + F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	j = j + -16
	k = k + 16
	goto m
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = v * 24
	d = w + x
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = (af | l1) << 2
	ag = *(*int32)(unsafe.Add(a, uint32(w+y)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ah+y))) = x
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 < ai {
		goto n
	}
	z = l1 + 1
	if z < l1 {
		goto o
	}
	A = z
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	e = d
	l = ak
	n = al
	goto e
i:
	if o&8 == 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f) <= uint32(l1) {
		goto r
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if P&128 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Q = Fn5420(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = Q
g:
	W = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = i - X<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = -1
	goto d
c:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto d
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(L) <= uint32(int32(uint32(c)>>1)) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5203(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
h:
	if uint32(p) < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto c
a:
	m.StepsLeft = b
	return 0
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s + (Z|l1)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto u
	}
	g = s + u
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aa != l1 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ab == 0 {
		h = g
		goto k
	}
v:
	t = g + 12
	goto t
r:
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
s:
	if f != 8 {
		goto w
	}
	m.StepsLeft = b - 1
	S = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = S
	goto g
w:
	m.StepsLeft = b - 1
	U = Fn5415(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = U
	goto g
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ac) < uint32(ad) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
o:
	A = 2147483647
	goto p
f:
	G = 1
	H = l1 + G
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = an + G
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aq
	e = D
	l = ao
	n = ap
	goto e
}
func Fn5248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, v, U, w, j, x, V, y, k, l, n, c, e, W, o int32
	var X, p, q, r, z, A, B, C, D, s, Y, g, Z, aa, ab, ac int32
	var ad, ae, af, ag, E, ah, F, ai, G, H, aj, ak, al, am, I, J int32
	var K, an, f, t, ao, ap, L, N, aq, ar, as, u, i, at, O, P int32
	var Q, au, av, R, aw, ax, S, h int32
	var ay int64
	T = m.G0
	d = T - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		j = v
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	w = Fn5286(m, l1+16, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	j = w
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = x + (V|j)<<2
	k = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = -1
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	if n == l {
		h = l
		goto a
	}
	c = x + n
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e == l1 {
		goto i
	}
	if e == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W != j {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o != X {
		goto b
	}
	p = 0
	if o == p {
		s = p
		goto f
	}
	q = e + 16
	r = l1 + 16
	z = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if A != B {
		goto k
	}
	C = 1
	D = z + -1
	if D != 0 {
		q = q + C
		r = r + C
		z = D
		goto j
	}
	s = p
f:
	if s != 0 {
		goto b
	}
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y != 12 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Z == 0 {
		h = l
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aa == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto c
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag | 32
	h = 0
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
o:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	h = S
	goto a
b:
	y = c + 12
	k = c
	goto h
k:
	s = A - B
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&64 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	F = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto d
	}
	if E&128 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
d:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
r:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = J + I
	an = base.I32_div_u_s(n, int32(24))
	if K != an {
		goto e
	}
	f = K
	t = J*24 + -40
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+t))))
	if ap == 0 {
		f = f + -1
		t = t + -24
		goto s
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(L) < uint32(f) {
		goto u
	}
	N = f
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aq == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[16]))
	as = *(*int32)(unsafe.Add(a, _consts[17]))
	u = ar * 12
	i = as
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at != l0 {
		goto x
	}
	O = i + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) < uint32(f) {
		goto y
	}
	Q = f
z:
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
x:
	u = u + -12
	i = i + 12
	goto w
m:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto n
c:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto d
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aj+(ak|al)<<2))) = H
	goto r
e:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if au == 0 {
		goto o
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	h = R
	goto a
u:
	N = L
	goto v
y:
	Q = P
	goto z
}
func Fn5250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d, s, t, k, u, h, W, X, v, w, x, Y, e, l, Z int32
	var y, z, aa, ab, n, i, ac, A, B, C, ad, ae, D, af, ag, E int32
	var ah, F, o, G, H, p, c, ai, aj, I, ak, J, K, L, al, q int32
	var f, am, an, N, O, ao, ap, aq, j, r, ar, P, Q, R, as, at int32
	var S, au, av, T, U, g int32
	var aw, ax int64
	V = m.G0
	d = V - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s&4 == 0 {
		goto f
	}
	t = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) <= uint32(l1) {
		g = t
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = u + l1<<4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W == 0 {
		g = t
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X + v
	w = k + v
	x = 24
	Y = base.I32_div_u_s(l1*x, x)
	if w != Y {
		goto b
	}
	e = w
	l = k<<4 + u + -24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Z == 0 {
		e = e + -1
		l = l + -16
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(y) < uint32(e) {
		goto i
	}
	z = e
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	if s&16711680 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = *(*int32)(unsafe.Add(a, _consts[17]))
	n = aa * 12
	i = ab
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac != l0 {
		goto l
	}
	A = i + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(B) < uint32(e) {
		goto m
	}
	C = e
n:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
l:
	n = n + -12
	i = i + 12
	goto k
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
o:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	g = U
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = E + (ah|l1)<<2
	o = 0
	G = F
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = -1
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if p == H {
		g = H
		goto a
	}
	c = E + p
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai != l1 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
r:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak + J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = K + J
	al = base.I32_div_u_s(p, int32(24))
	if L != al {
		goto c
	}
	q = K*24 + -40
	f = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+q))))
	if an == 0 {
		q = q + -24
		f = f + -1
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(N) < uint32(f) {
		goto u
	}
	O = f
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ao == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	aq = *(*int32)(unsafe.Add(a, _consts[17]))
	j = aq
	r = ap * 12
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar != l0 {
		goto x
	}
	P = j + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(Q) < uint32(f) {
		goto y
	}
	R = f
z:
	*(*int32)(unsafe.Add(a, uint32(P))) = R
x:
	j = j + 12
	r = r + -12
	goto w
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ad == 0 {
		goto o
	}
	aw = *(*int64)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(d))) = aw
	D = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	g = D
	goto a
i:
	z = y
	goto j
m:
	C = B
	goto n
e:
	m.StepsLeft = b
	return 0
d:
	o = c
	G = c + 12
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	goto r
c:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if as == 0 {
		goto A
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	g = S
	goto a
u:
	O = N
	goto v
y:
	R = Q
	goto z
A:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	g = T
	goto a
}
func Fn5254(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, d, q, Q, r, i, R, S, T, s, t, l, U, V, u int32
	var v, w, x, j, W, X, Y, y, z, n, Z, aa, A, B, h, ab int32
	var ac, ad, e, C, ae, D, af, E, F, o, f, G, ag, H, ah, I int32
	var k, ai, aj, g, J, ak, K, al, L, N, am, O, P, an int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if q&4 == 0 {
		goto g
	}
	if p == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if c == Q {
		goto h
	}
	r = c << 4
	i = d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(i+8))))
	if R == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	s = r + -16
	if s != 0 {
		r = s
		i = i + 16
		goto i
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	m.StepsLeft = a
	return
g:
	v = q & 16
	if p == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if v == 0 {
		goto l
	}
	if c == w {
		goto m
	}
	x = c * 24
	j = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j+8))))
	if W == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[X].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
o:
	y = x + -24
	if y != 0 {
		x = y
		j = j + 24
		goto n
	}
c:
	N = 0
	am = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	O = am << 2
	P = N - O
	if P == N {
		goto b
	}
	an = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	base.MemoryFill(m, an+O, int32(255), P)
	goto b
h:
	t = c << 4
	l = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = t + -16
	if u != 0 {
		t = u
		l = l + 16
		goto p
	}
	goto b
a:
	m.StepsLeft = a
	return
q:
	k = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(k+20)))
	if g == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if J&64 != 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(b, uint32(g)))
	K = ak + -1
	*(*int32)(unsafe.Add(b, uint32(g))) = K
	if K != 0 {
		goto d
	}
	if J&128 == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn7239(m, g)
	b = m.M
	a = m.StepsLeft
d:
	L = k + 24
	if L != d+c*24 {
		k = L
		goto r
	}
	goto c
k:
	if v != 0 {
		goto c
	}
	F = c * 24
	o = d + 20
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if f == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if G&64 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(b, uint32(f)))
	H = ag + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = H
	if H != 0 {
		goto f
	}
	if G&128 == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn7239(m, f)
	b = m.M
	a = m.StepsLeft
f:
	I = F + -24
	if I != 0 {
		F = I
		o = o + 24
		goto t
	}
	goto c
l:
	if c == w {
		goto q
	}
	B = c * 24
	h = d
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if ab == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(h+20)))
	if e == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if C&64 != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(b, uint32(e)))
	D = ae + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = D
	if D != 0 {
		goto e
	}
	if C&128 == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn7239(m, e)
	b = m.M
	a = m.StepsLeft
e:
	E = B + -24
	if E != 0 {
		B = E
		h = h + 24
		goto v
	}
	goto c
m:
	z = c * 24
	n = d
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	m.T0[Z].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = z + -24
	if A != 0 {
		z = A
		n = n + 24
		goto x
	}
	goto c
w:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
u:
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
s:
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ai, h, c, k, i, d, G, f, aj, ak, al, am, an, ao, ap int32
	var aq, g, ar, H, l, as, I, n, at, J, o, au, K, p, av, L int32
	var q, aw, N, O, ax, r, j, ay, P, az, Q, R, s, aA, t, aB int32
	var u, v, w, S, T, U, V, W, x, X, aC, Y, Z, y, aD, z int32
	var aE, A, B, C, aa, ab, ac, ad, ae, D, af, aF, aG, aH, aI, ag int32
	var e, ah, aJ, aK, aL, E int32
	_, _ = ay, aK
	F = 0
	ai = m.G0
	h = ai - 16
	m.G0 = h
	c = 5381
	k = F
	i = F
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + k
	G = l1 + i
	if !(uint32(G) < 8) {
		f = 33
		aj = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		ak = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
		al = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
		am = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
		an = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
		ao = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
		ap = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
		aq = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
		c = (((((((c*f+aj)*f+ak)*f+al)*f+am)*f+an)*f+ao)*f+ap)*f + aq
		k = k + 8
		i = i + -8
		goto m
	}
	g = l0 - i
	switch G {
	default:
		r = c
	case 1:
		goto n
	case 2:
		L = c
		q = g
		goto b
	case 3:
		goto o
	case 4:
		J = c
		o = g
		goto c
	case 5:
		goto p
	case 6:
		H = c
		l = g
		goto d
	case 7:
		goto q
	}
r:
	j = r | -2147483648
	ay = 0
	P = *(*int32)(unsafe.Add(a, _consts[116]))
	az = *(*int32)(unsafe.Add(a, _consts[117]))
	Q = P + (r|az)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto t
	}
	s = P + R
	aA = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aA != j {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aB != l1 {
		goto e
	}
	u = 0
	if l1 == u {
		x = u
		goto f
	}
	v = t + 16
	w = l0
	S = l1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if T != U {
		goto v
	}
	V = 1
	W = S + -1
	if W != 0 {
		v = v + V
		w = w + V
		S = W
		goto u
	}
	x = u
f:
	if x == 0 {
		E = t
		goto a
	}
e:
	Q = s + 12
	goto s
g:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	r = N*33 + ax
	goto r
b:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	N = L*33 + aw
	O = q + 1
	goto g
h:
	av = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	L = K*33 + av
	q = p + 1
	goto b
c:
	au = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	K = J*33 + au
	p = o + 1
	goto h
i:
	at = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	J = I*33 + at
	o = n + 1
	goto c
d:
	as = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	I = H*33 + as
	n = l + 1
	goto i
q:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	H = c*33 + ar
	l = l0 - i + 1
	goto d
n:
	N = c
	O = g
	goto g
o:
	K = c
	p = g
	goto h
p:
	I = c
	n = g
	goto i
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return E
t:
	X = *(*int32)(unsafe.Add(a, _consts[118]))
	aC = *(*int32)(unsafe.Add(a, _consts[119]))
	Y = X + (aC|j)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		goto x
	}
	y = X + Z
	aD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if aD != j {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aE != l1 {
		goto j
	}
	A = 0
	if l1 == A {
		D = A
		goto k
	}
	B = z + 16
	C = l0
	aa = l1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ab != ac {
		goto z
	}
	ad = 1
	ae = aa + -1
	if ae != 0 {
		B = B + ad
		C = C + ad
		aa = ae
		goto y
	}
	D = A
k:
	if D == 0 {
		E = z
		goto a
	}
j:
	Y = y + 12
	goto w
v:
	x = T - U
	goto f
x:
	af = l1&-8 + 24
	if l2 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	aF = Fn5420(m, af)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto l
	}
	ag = 214
	e = aF
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	ah = e + 16
	if l1 == 0 {
		goto C
	}
	base.MemoryCopy(m, ah, l0, l1)
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+l1))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	m.StepsLeft = b - 1
	aK = Fn5228(m, 11252288, e, h)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto l
	}
	E = e
	goto a
z:
	D = ab - ac
	goto k
A:
	m.StepsLeft = b - 1
	aH = Fn5415(m, af)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI == 0 {
		ag = 86
		e = aH
		goto B
	}
l:
	m.StepsLeft = b
	return 0
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, c, e, i, F, j, ag, k, ah, G, ai, H, I, J, aj, ak int32
	var d, l, K, n, al, o, am, L, an, N, O, P, Q, ao, ap, aq int32
	var R, p, S, f, q, T, U, ar, r, as, at, g, V, s, W, X int32
	var au, t, h, u, Y, v, av, w, aw, Z, ax, aa, ab, ac, ay, x int32
	var az, y, aA, z, aB, aC, A, ad, aD, aE, aF, aG, B, aH, C, aI int32
	var D, aJ, aK, E, ae, aL, aM int32
	var aN float64
	_ = ak
	af = m.G0
	c = af - 32
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch e {
	default:
	case 2, 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto g
	}
	k = 4
h:
	m.StepsLeft = b - 1
	Fn5447(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = G
	I = ai
	J = k
i:
	*(*int32)(unsafe.Add(a, uint32(H+I)+16)) = 1280070990
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = J
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto j
	}
	z = 1
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, z)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = z
	ad = aC
l:
	aD = 39
	*(*uint8)(unsafe.Add(a, uint32(ad+A+15))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = A
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5452(m, l0, aF, l2)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto m
	}
	D = 1
n:
	m.StepsLeft = b - 1
	Fn5447(m, l0, D)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D
	ae = aK
o:
	aL = 39
	*(*uint8)(unsafe.Add(a, uint32(ae+E+15))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = E
	goto b
d:
	R = c + 31
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < p {
		goto p
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(S)
	f = S - p
	q = c + 30
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 10
	U = base.I32_div_u_s(f, T)
	ar = f - U*T | 48
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ar)
	r = q + -1
	if 9 < uint32(f) {
		f = U
		q = r
		goto q
	}
	as = 45
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(as)
	t = r
r:
	h = R - t
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		w = h
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = Y + h
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(av) {
		aa = v
		ab = Y
		ac = u
		goto t
	}
	w = v
s:
	m.StepsLeft = b - 1
	Fn5447(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = w
	ab = ax
	ac = Z
t:
	if h == 0 {
		goto u
	}
	base.MemoryCopy(m, ac+ab+16, t, h)
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = aa
	goto b
e:
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	Fn5449(m, l0, aN, ap, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
c:
	ak = base.B2i32(e == 3)
	if e == 3 {
		goto v
	}
	d = 5
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		o = d
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = K + d
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(al) {
		N = l
		O = n
		P = K
		goto y
	}
	o = n
x:
	m.StepsLeft = b - 1
	Fn5447(m, l0, o)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = L
	O = o
	P = an
y:
	if d == 0 {
		goto z
	}
	if e == 3 {
		goto A
	}
	Q = 8481809
B:
	base.MemoryCopy(m, N+P+16, Q, d)
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = O
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = F + 4
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(ag) {
		H = i
		I = F
		J = j
		goto i
	}
	k = j
	goto h
a:
	m.StepsLeft = b
	return
v:
	d = 4
	goto w
A:
	Q = 8477836
	goto B
p:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(at)
	g = p
	V = R
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = V + -1
	W = 10
	X = base.I32_div_u_s(g, W)
	au = g - X*W | 48
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(au)
	if 9 < uint32(g) {
		g = X
		V = s
		goto C
	}
	t = s
	goto r
j:
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = az + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(aA) {
		A = y
		ad = x
		goto l
	}
	z = y
	goto k
m:
	aH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aH + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(aI) {
		E = C
		ae = B
		goto o
	}
	D = C
	goto n
}
func Fn5484(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var K, e, r, i, s, j, a, d, t, u, v, k, w, n, L, N int32
	var l, x, y, z, O, A, P, Q, R, S, o, B, C, T, p, U int32
	var V, q, g, D, E, W, F, G, X, H, Y, Z, aa, ab, ac, I int32
	var f, ad, h, J, ae int32
	var af int64
	K = m.G0
	e = K - 48
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = 1000
	r = *(*int32)(unsafe.Add(b, uint32(l1)+104))
	i = int32(uint32(r)>>17) & 1
	s = r & 524288
	j = int32(uint32(s) >> 19)
	a = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32(d) <= 170 {
		goto f
	}
	I = -1
g:
	m.G0 = e + 48
	m.StepsLeft = c
	return I
a:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[121]))))
	h = f + ad
	if s == 0 {
		a = h
		goto c
	}
	if 55 < uint32((q+-29)&255) {
		a = h
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h+-1))))
	if uint32(J) < 192 {
		a = h
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(J&63)+uint32(_consts[122]))))
	a = h + ae
	goto c
f:
	if 64 < uint32((d+-33)&255) {
		goto h
	}
	if 97 < uint32(d) {
		v = d
		goto e
	}
	if uint32(d) <= 84 {
		goto i
	}
	k = 85
d:
	w = d - k
	n = (w + 33) & 255
	if 40 < uint32(n) {
		l = 0
		goto j
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = c - 1
	N = Fn5486(m, a, j, i, L, e+16)
	b = m.M
	c = m.StepsLeft
	l = N
j:
	x = n + -33
	if 4 < uint32(x) {
		goto k
	}
	y = 1
	if y<<(uint(x)%32)&21 != 0 {
		z = y
		goto l
	}
k:
	z = base.B2i32(n == 39)
l:
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = z
	if l == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	O = Fn5487(m, l, j, i, l1, e+16, l, e+12)
	b = m.M
	c = m.StepsLeft
	if O == 0 {
		goto b
	}
	A = w + 0
	if 7 < uint32(A&255) {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	Q = P + base.I32_wrap_i64(int64(base.Ui64(int64(361983447302408201))>>(uint(base.I64_extend_i32_u(A<<3)&248)%64)))
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(Q)
b:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	q = V
m:
	g = q & 255
	switch g + -85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto n
	case 6, 7, 8, 12:
		goto o
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33:
		f = a
		goto a
	case 27:
		goto p
	case 34:
		goto q
	default:
	}
	D = g + -154
	if uint32(D) <= 8 {
		goto r
	}
s:
	if g != 0 {
		f = a
		goto a
	}
	I = g
	goto g
h:
	if 2 < uint32((d+-110)&255) {
		q = d
		goto m
	}
	if d != 112 {
		goto t
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	o = a + R<<8 + S
u:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	C = B + -98
	if 7 < uint32(C&255) {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = c - 1
	p = Fn5486(m, a, j, i, T, e+16)
	b = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = (B ^ -1) & 1
	if p == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	U = Fn5487(m, p, j, i, l1, e+16, p, e+12)
	b = m.M
	c = m.StepsLeft
	if U == 0 {
		goto b
	}
	af = int64(base.Ui64(int64(7885077735510076010)) >> (uint(base.I64_extend_i32_u(C)&255<<3) % 64))
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(af)
	goto b
e:
	k = v
	goto d
i:
	if !(uint32(d) <= 71) {
		k = 72
		goto d
	}
	if !(uint32(d) <= 58) {
		k = 59
		goto d
	}
	t = 46
	if uint32(d) < uint32(t) {
		goto v
	}
	u = t
w:
	v = u
	goto e
v:
	u = 33
	goto w
t:
	o = a + 33
	goto u
r:
	if int32(1)<<(uint(D)%32)&341 == 0 {
		goto s
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	f = a + ac
	goto a
p:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	f = a + aa<<8 + ab
	goto a
q:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	f = a + Y<<8 + Z
	goto a
o:
	G = 2
	X = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((X+-15)&255) < uint32(G) {
		goto x
	}
	H = 0
y:
	f = a + H
	goto a
n:
	E = 2
	W = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((W+-15)&255) < uint32(E) {
		goto z
	}
	F = 0
A:
	f = a + F
	goto a
z:
	F = E
	goto A
x:
	H = G
	goto y
}
func Fn5489(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, N, x, e, o, y, z, O, P, p, A, Q, R, B, c, q int32
	var f, g, l, C, b, S, D, T, U, E, V, F, W, X, r, s int32
	var t, i, u, G, H, Y, j, k, I, v, Z, J, w, K, L, h int32
	_ = U
	n = 0
	N = m.G0
	x = 528
	e = N - x
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+524)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	y = o & 524288
	z = int32(uint32(y) >> 19)
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	p = l0 + O*P + 112
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if A&x != 0 {
		v = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = d - 1
	Q = Fn5490(m, l0, p, z, int32(uint32(o)>>17)&1, e)
	a = m.M
	d = m.StepsLeft
	switch Q + -1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	v = R
e:
	if v&8396800 != 0 {
		h = n
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	if 128 < uint32(Z) {
		h = n
		goto b
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	m.StepsLeft = d - 1
	w = Fn5491(m, l0, p, p, z, J, e+524, e)
	a = m.M
	d = m.StepsLeft
	switch w + 3 {
	case 0:
		goto k
	case 1:
		h = 2
		goto b
	case 2:
		goto l
	default:
	}
	K = 65535
	if w < K {
		goto m
	}
	L = K
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+102)) = uint16(L)
l:
	h = 0
b:
	m.G0 = e + 528
	m.StepsLeft = d
	return h
j:
	h = 1
	goto b
i:
	B = -1
	c = 0
	q = l0 + 20
	f = B
	g = B
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if 255 < uint32(c) {
		goto p
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if l == 0 {
		s = f
		t = g
		goto f
	}
	C = l & (l + -1)
	if C != 0 {
		goto c
	}
	if C != 0 {
		b = c
		goto a
	}
	switch base.I32_ctz(l) + -1 {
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
	case 5:
		goto v
	case 6:
		goto w
	default:
	}
	b = c
a:
	if y == 0 {
		goto x
	}
	if 127 < uint32(b) {
		goto c
	}
x:
	if 0 <= f {
		goto y
	}
	s = b
	t = g
f:
	c = c + 8
	q = q + 1
	f = s
	g = t
	goto o
d:
	I = k | j
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = I
	v = I
	goto e
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = 64
	k = Y
	goto d
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = 64
	if f < 0 {
		j = u
		k = i
		goto d
	}
	if i&128 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if G == f {
		j = u
		k = i
		goto d
	}
	if g < 0 {
		goto g
	}
	if G == g {
		j = u
		k = i
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = f
	if -1 < g {
		goto z
	}
	H = 16
A:
	j = H
	k = i
	goto d
w:
	b = c | 7
	goto a
v:
	b = c | 6
	goto a
u:
	b = c | 5
	goto a
t:
	b = c | 4
	goto a
s:
	b = c | 3
	goto a
r:
	b = c | 2
	goto a
q:
	b = c | 1
	goto a
y:
	if -1 < g {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(S+b)+256)))
	if o&655360 == 0 {
		r = D
		goto h
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(base.B2i32(127 < uint32(b))<<1)+uint32(_consts[123]))))
	U = base.B2i32(uint32(b) < 128)
	if uint32(b) < 128 {
		goto B
	}
	E = b + -128
C:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+T<<8+E<<1))))
	F = V * 12
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[124]))))
	if W != 0 {
		goto c
	}
	if uint32(b) < 128 {
		r = D
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[125])))
	r = X + b
h:
	if r != f {
		goto c
	}
	s = f
	t = b
	goto f
B:
	E = b
	goto C
z:
	H = 48
	goto A
k:
	h = 3
	goto b
m:
	L = w
	goto n
}
func Fn5558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, D, E, F, G, d, H, I, o, J, K, p, L int32
	var N, l, O, P, Q, q, n, e, j, r, R, S, T, s, t, k int32
	var u, v, U, V, w, W, h, g, X, Y, Z, aa, ab, f, ac, ad int32
	var x, ae, af, ag, ah, ai, aj, y, ak, al, am, z, an, i, ao, ap int32
	var aq, ar, as, at int32
	_, _, _ = ae, ag, aq
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l1 != 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8459046, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	if l6 == 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	m.StepsLeft = b - 1
	D = Fn5553(m, l2, l6, l6+16, C, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
j:
	if d == 0 {
		goto k
	}
	if l9 == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H == 0 {
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I&64 != 0 {
		goto n
	}
	o = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
e:
	if l8 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l8)))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ao == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	aq = Fn3545(m, i, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	N = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	m.StepsLeft = b - 1
	l = Fn5201(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	P = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	q = 0
	n = P
	e = Q
	j = q
	r = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if R&4 == 0 {
		goto r
	}
	s = e + 16
	t = j + 1
	k = r
	u = j
s:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v != 6 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	h = V
	g = 0
u:
	if l2 == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Y = Fn5553(m, l2, h, h+16, X, l4, l7, c+28)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
w:
	if f == 0 {
		goto b
	}
	if l9 == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(ac) <= uint32(U) {
		goto y
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad&64 != 0 {
		goto z
	}
	x = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	if k == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ae = Fn5228(m, l, k, c+8)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	if g == 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if al&64 != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	z = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	n = n + -1
	e = s
	j = t
	r = k
	goto q
i:
	m.StepsLeft = b - 1
	F = Fn5560(m, l1, l4, l3, l6, l7, c+28)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto e
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	p = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto e
n:
	o = 6
	goto o
r:
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = e + 24
	t = j
	k = S
	u = T
	goto s
t:
	m.StepsLeft = b - 1
	w = Fn5123(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = w
	g = w
	goto u
v:
	m.StepsLeft = b - 1
	aa = Fn5560(m, l1, l4, l3, h, l7, c+28)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = aa
	goto w
y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ai&64 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	y = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
z:
	x = 6
	goto A
B:
	m.StepsLeft = b - 1
	ag = Fn5239(m, l, u, c+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	Fn5096(m, i+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 4
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at
	goto d
}
func Fn5561(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, S, b, g, T, s, h, U, V, W, t, u, v, X, Y, w int32
	var x, y, Z, aa, z, A, B, C, ab, i, ac, ad, ae, D, E, F int32
	var af, ag, G, p, H, ah, ai, aj, ak, q, r, al, I, J, am, an int32
	var ao, K, L, N, j, e, ap, aq, ar, O, as, f, at, au, av, aw int32
	var P, Q, k, l, n, o, ax, ay int32
	var R int64
	_ = au
	d = 0
	S = m.G0
	b = S - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	base.MemoryFill(m, b+32, d, int32(48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if 4294967291 < uint32(g+-7) {
		goto j
	}
	m.StepsLeft = c - 1
	Fn3420(m, 3, 6)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	k = 1
	l = d
	n = s
	o = s
b:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn3421(m, k, l, ax, n, o)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
j:
	h = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch U + -6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	v = 1
	m.StepsLeft = c - 1
	X = Fn3453(m, h, b+92, v)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		P = v
		Q = h
		goto e
	}
	w = 0
m:
	x = l0 + 64
	y = 0
	m.StepsLeft = c - 1
	Z = Fn3457(m, x, y, b+32, b+8, y, b+4)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto n
	}
	z = 2
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A != 0 {
		goto o
	}
	B = 9
p:
	if A != 0 {
		goto q
	}
	C = 12
r:
	k = B
	l = z
	n = C
	o = x
	goto b
a:
	m.StepsLeft = c
	return
e:
	k = 9
	l = P
	n = 26
	o = Q
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	w = u
	goto m
l:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	t = 0
	u = W
	goto f
k:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	t = V
	u = 0
	goto f
n:
	m.StepsLeft = c - 1
	Fn3458(m, b+8)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ac + -6 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	F = 3
	m.StepsLeft = c - 1
	af = Fn3453(m, i, b+88, F)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		P = F
		Q = i
		goto e
	}
	G = 0
u:
	if g == 3 {
		goto g
	}
	p = l0 + 96
	H = 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ah != H {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
w:
	if uint32(g) < 5 {
		goto g
	}
	q = l0 + 112
	if g == 6 {
		goto x
	}
	j = 0
	e = q
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	O = Fn5562(m, l1, ap, w, b+32, b+8, aq, G, ar, j)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if at == 0 {
		goto y
	}
	m.StepsLeft = c - 1
	au = Fn3545(m, f, O)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
o:
	B = z
	goto p
q:
	C = 0
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	G = E
	goto u
t:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	D = 0
	E = ae
	goto h
s:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ad
	E = 0
	goto h
g:
	N = 0
	j = N
	e = N
	goto d
i:
	k = 9
	l = K
	n = 0
	o = L
	goto b
v:
	m.StepsLeft = c - 1
	aj = Fn3446(m, p, b+84, 4)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		K = H
		L = p
		goto i
	}
	goto w
x:
	r = l0 + 128
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if al == 4 {
		I = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
		j = I
		e = q
		goto d
	}
	J = 6
	m.StepsLeft = c - 1
	am = Fn3446(m, r, b+80, J)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		K = J
		L = r
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = ao
	e = q
	goto d
y:
	m.StepsLeft = c - 1
	Fn5096(m, f+8)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	goto c
}
func Fn5568(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, T, c, v, w, x, U, y, n, V, W, z, X, Y, o, A int32
	var B, Z, aa, C, D, E, ab, F, e, g, ac, p, G, ad, q, r int32
	var H, h, I, J, i, k, K, ae, af, j, ag, d, L, s, f, N int32
	var ah, ai, t, l, O, aj, P, Q, R, S, ak int32
	u = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = -3
	if uint32(w) < uint32(v+w) {
		goto h
	}
	x = 1
	m.StepsLeft = b - 1
	Fn3420(m, x, 2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = 0
	P = x
	Q = u
	R = y
	S = y
i:
	m.StepsLeft = b - 1
	Fn3421(m, P, Q, 0, R, S)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	n = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 6 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
k:
	if v == 1 {
		goto d
	}
	o = l0 + 64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 6 {
		goto l
	}
	if A == 1 {
		F = 0
		goto f
	}
	B = 2
	m.StepsLeft = b - 1
	Z = Fn3453(m, o, c+8, B)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto d
	}
	C = B
	D = 5
	E = o
m:
	P = 9
	Q = C
	R = D
	S = E
	goto i
a:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ac = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto d
l:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	F = ab
	goto f
j:
	z = 1
	m.StepsLeft = b - 1
	X = Fn3453(m, n, c+12, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto k
	}
	C = z
	D = 4
	E = n
	goto m
n:
	p = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G == p {
		q = p
		goto o
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(G)+16)))
	q = ad
o:
	r = p
	H = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e+r+16))))
	I = h + -33
	if 30 < uint32(I) {
		goto q
	}
	J = 1
	if J<<(uint(I)%32)&2046834573 != 0 {
		i = J
		goto c
	}
q:
	if uint32(h+-91) < 4 {
		i = 1
		goto c
	}
	if uint32(h+-123) < 3 {
		i = 1
		goto c
	}
	if h != 0 {
		goto r
	}
	i = 3
c:
	k = H + i
	K = r + 1
	if g != K {
		r = K
		H = k
		goto p
	}
	if k != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ae&64 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
r:
	i = base.B2i32(q == base.I32_extend8_s(h))
	goto c
s:
	m.StepsLeft = b - 1
	j = Fn5419(m, 1, g, k&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k + g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	d = j + 16
	L = g
	s = e + 16
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = f + -33
	if 30 < uint32(N) {
		goto v
	}
	if int32(1)<<(uint(N)%32)&2046834573 != 0 {
		goto e
	}
v:
	if uint32(f+-91) < 4 {
		goto e
	}
	if uint32(f+-123) < 3 {
		goto e
	}
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 808464476
	l = d + 4
g:
	O = L + -1
	if O != 0 {
		d = l
		L = O
		s = s + 1
		goto u
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
t:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
w:
	if q != base.I32_extend8_s(f) {
		t = d
		goto x
	}
	ai = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ai)
	t = d + 1
x:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(f)
	l = t + 1
	goto g
e:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(f)
	ah = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	l = d + 2
	goto g
}
func Fn5704(m *base.Module, l0 int32) {
	e := m.StepsLeft
	a := m.M
	var aF, aG, aH, aI, aJ, aK, aL, aM, I, J, K, L, N, O, P, Q int32
	var k, l, n, o, p, q, r, s, h, R, S, T, U, V, W, X int32
	var Y, Z, f, g, t, u, v, w, x, y, z, A, i, B, C, D int32
	var E, F, G, H, j, b, c, aa, ab, ac, ad, ae, d, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE int32
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = aF
	l = aG
	n = aH
	o = aI
	p = aJ
	q = aK
	r = aL
	s = aM
	h = 0
	R = I
	S = J
	T = K
	U = L
	V = N
	W = O
	X = P
	Y = Q
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		if h == 8 {
			break
		}
		Z = h << 11
		f = Z + 10345024
		g = Z + 10344000
		t = k
		u = l
		v = n
		w = o
		x = p
		y = q
		z = r
		A = s
		i = R
		B = S
		C = T
		D = U
		E = V
		F = W
		G = X
		H = Y
		j = -16
		for {
			e--
			if e < 0 {
				e = base.StepsOut(m, e)
			}
			if j == 0 {
				break
			}
			b = 255
			c = 2
			aa = *(*int32)(unsafe.Add(a, uint32(g+i&b<<(uint(c)%32))))
			ab = aa ^ B
			ac = *(*int32)(unsafe.Add(a, uint32(g+ab&b<<(uint(c)%32))))
			ad = ac ^ C
			ae = *(*int32)(unsafe.Add(a, uint32(f+ad&b<<(uint(c)%32))))
			d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
			af = ae ^ D
			ag = *(*int32)(unsafe.Add(a, uint32(f+af&b<<(uint(c)%32))))
			ah = ag ^ E
			ai = *(*int32)(unsafe.Add(a, uint32(g+ah&b<<(uint(c)%32))))
			aj = ai ^ F
			ak = *(*int32)(unsafe.Add(a, uint32(g+aj&b<<(uint(c)%32))))
			al = ak ^ G
			am = *(*int32)(unsafe.Add(a, uint32(f+al&b<<(uint(c)%32))))
			an = am ^ H
			ao = *(*int32)(unsafe.Add(a, uint32(f+an&b<<(uint(c)%32))))
			ap = ao ^ A
			aq = *(*int32)(unsafe.Add(a, uint32(g+ap&b<<(uint(c)%32))))
			ar = aq ^ z
			as = *(*int32)(unsafe.Add(a, uint32(g+ar&b<<(uint(c)%32))))
			at = as ^ y
			au = *(*int32)(unsafe.Add(a, uint32(f+at&b<<(uint(c)%32))))
			av = au ^ x
			aw = *(*int32)(unsafe.Add(a, uint32(f+av&b<<(uint(c)%32))))
			ax = aw ^ w
			ay = *(*int32)(unsafe.Add(a, uint32(g+ax&b<<(uint(c)%32))))
			az = ay ^ v
			aA = *(*int32)(unsafe.Add(a, uint32(g+az&b<<(uint(c)%32))))
			aB = aA ^ u
			aC = *(*int32)(unsafe.Add(a, uint32(f+aB&b<<(uint(c)%32))))
			aD = aa ^ t ^ aC
			aE = *(*int32)(unsafe.Add(a, uint32(f+aD&b<<(uint(c)%32))))
			t = base.I32_rotr(aD, d)
			u = base.I32_rotr(aE^aB, d)
			v = base.I32_rotr(aC^az, d)
			w = base.I32_rotr(aA^ax, d)
			x = base.I32_rotr(ay^av, d)
			y = base.I32_rotr(aw^at, d)
			z = base.I32_rotr(au^ar, d)
			A = base.I32_rotr(as^ap, d)
			i = base.I32_rotr(ac^i^aE, d)
			B = base.I32_rotr(ae^ab, d)
			C = base.I32_rotr(ag^ad, d)
			D = base.I32_rotr(ai^af, d)
			E = base.I32_rotr(ak^ah, d)
			F = base.I32_rotr(am^aj, d)
			G = base.I32_rotr(ao^al, d)
			H = base.I32_rotr(aq^an, d)
			j = j + 4
			continue
			break
		}
		k = t
		l = u
		n = v
		o = w
		p = x
		q = y
		r = z
		s = A
		h = h + 1
		R = i
		S = B
		T = C
		U = D
		V = E
		W = F
		X = G
		Y = H
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s ^ Q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r ^ P
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q ^ O
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p ^ N
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o ^ L
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n ^ K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l ^ J
	*(*int32)(unsafe.Add(a, uint32(l0))) = k ^ I
	m.StepsLeft = e
	return
}
func Fn6234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, v, N, w, O, P, Q, R, S, T, U, x, V, y, e int32
	var W, X, Y, Z, aa, ab, d, z, ac, ad, n, o, ae, A, p, B int32
	var i, j, af, C, ag, ah, D, q, E, r, F, ai, k, aj, ak, al int32
	var G, am, H, an, I, J, l, ao, ap, s, h, aq, ar, as, f, t int32
	var at, au, av, K, u, aw, g int32
	_, _ = P, ac
	L = m.G0
	c = L - 32
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	v = l1 + -20
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if N == 0 {
		goto c
	}
	w = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = Fn349(m, l1, O, v, 8413016, 12, c+16, 1, l2, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn5140(m, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R == 0 {
		g = w
		goto b
	}
	if l3 == 0 {
		g = 1
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+-28)))
	if U == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn6235(m, 1, l1, l2, 0, c+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if x != 0 {
		t = x
		goto f
	}
c:
	y = l1 + -64
	m.StepsLeft = b - 1
	e = Fn6236(m, y)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn6237(m, c+4, y, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.StepsLeft = b - 1
	Fn5352(m, aa, l2, 3)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
m:
	g = 0
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
g:
	if K != c+16 {
		g = u
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = u
	goto b
n:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	K = f
	u = base.B2i32(av != 1)
	goto g
f:
	m.StepsLeft = b - 1
	at = Fn5140(m, t)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		K = t
		u = at
		goto g
	}
a:
	m.StepsLeft = b
	return 0
o:
	if l3 != 2 {
		goto p
	}
	g = 1
	goto b
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != 0 {
		n = z
		goto r
	}
	m.StepsLeft = b - 1
	ac = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ad
r:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(o+(ae|n)<<2)))
	if A == -1 {
		goto h
	}
	p = o + A
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B == d {
		r = p
		goto i
	}
	i = p
	j = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if af != n {
		goto d
	}
	if j == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != ag {
		goto d
	}
	m.StepsLeft = b - 1
	ah = Fn7207(m, j+16, d+16, C)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		r = i
		goto i
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D == -1 {
		goto h
	}
	q = o + D
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E != d {
		i = q
		j = E
		goto s
	}
	r = q
i:
	F = r
t:
	m.StepsLeft = b - 1
	Fn6238(m, c+4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = F
u:
	if h != 0 {
		goto o
	}
	goto m
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj&4 == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ak) <= uint32(k) {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = al + k<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if am != 0 {
		s = G
		goto k
	}
j:
	s = 0
k:
	h = s
	goto u
h:
	F = 0
	goto t
v:
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = H + (an|k)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto j
	}
	l = H + J
	ao = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ao != k {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ap == 0 {
		s = l
		goto k
	}
x:
	I = l + 12
	goto w
p:
	if l0 == 0 {
		f = h
		goto e
	}
	if l3 == 0 {
		f = h
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+-28)))
	if aq == 0 {
		f = h
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn6235(m, 1, l1, l2, 0, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = ar
e:
	if l3 == 0 {
		goto n
	}
	t = f
	goto f
}
func Fn6235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, h, g, l, n, o, p, q, i, r, s, t, u, j, v int32
	var w, c, x, y, e, z, A, B, C, D, E, d int32
	var F int64
	_ = s
	k = m.G0
	f = k - 16
	m.G0 = f
	h = l1 + -64
	if l0 == 0 {
		goto c
	}
	g = l1 + -28
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l != 0 {
		goto f
	}
	if l3 != 3 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1+-20)))
	if n != 0 {
		goto d
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	D = Fn6241(m, h, C, l2, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = D
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	c = Fn6241(m, h, w, l2, l3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if 5 < uint32(l3) {
		d = c
		goto a
	}
	if int32(1)<<(uint(l3)%32)&38 == 0 {
		d = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y == 10 {
		d = c
		goto a
	}
	if c == 11252440 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	d = c
	goto a
e:
	if l2 != 0 {
		i = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	i = f
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = Fn349(m, l1, r, g, 8408165, 9, l4, 1, i, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if u != 0 {
		goto i
	}
	j = 11252440
j:
	d = j
	goto a
d:
	m.StepsLeft = b - 1
	o = Fn6240(m, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto k
	}
	d = 11252440
	goto a
f:
	if l3 != 3 {
		goto e
	}
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q == 0 {
		goto g
	}
	goto e
b:
	m.StepsLeft = b
	return 0
i:
	j = l4
	goto j
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn6234(m, 1, l0, l1, l2)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ci, cj, c, ck, aW, W, cl, aX, aY, cm, aZ, cn, co, a0, a1, a2 int32
	var X, cp, t, u, a3, cq, Y, a4, a5, cr, a6, cs, a7, a8, E, a9 int32
	var F, ba, bb, G, ct, cu, bc, bd, z, cv, be, bf, Z, aa, bg, bh int32
	var cw, cx, bi, H, bj, I, bk, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, d, bl, cL, J, i, ab, ac, j, e, A, bm, o int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, v, cU, bn, ad, cV, bo, ae, cW int32
	var bp, af, cX, bq, ag, cY, br, ah, cZ, bs, bt, c0, ai, bu, c1, bv int32
	var bw, K, c2, aj, c3, c4, ak, c5, L, c6, bx, al, am, by, k, f int32
	var B, bz, p, c7, c8, c9, da, db, dc, dd, de, w, df, bA, an, dg int32
	var bB, ao, dh, bC, ap, di, bD, aq, dj, bE, ar, dk, bF, bG, dl, as int32
	var bH, dm, bI, bJ, N, dn, at, do, dp, au, dq, O, bK, dr, bL, av int32
	var aw, ax, l, g, C, bM, q, ds, dt, du, dv, dw, dx, dy, dz, x int32
	var dA, bN, ay, dB, bO, az, dC, bP, aA, dD, bQ, aB, dE, bR, aC, dF int32
	var bS, bT, dG, aD, bU, dH, bV, bW, P, dI, aE, dJ, dK, aF, dL, Q int32
	var dM, bX, aG, aH, bY, n, h, D, bZ, r, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, y, dV, b0, aI, dW, b1, aJ, dX, b2, aK, dY, b3, aL, dZ int32
	var b4, aM, d0, b5, b6, d1, aN, b7, d2, b8, b9, R, d3, aO, d4, d5 int32
	var aP, d6, S, d7, ca, d8, d9, s, cb, ea, eb, aQ, aR, ec, cc, aS int32
	var cd, T, U, ed, ce, ee, ef, cf, aT, cg, aU, aV, eg, V, eh, ch int32
	var ei, ej int64
	_, _ = cH, ea
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (ci-int32(uint32(cj^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aW = 64
	base.MemoryFill(m, c, int32(0), aW)
	W = c + aW
	m.StepsLeft = b - 1
	Fn3215(m, W, l0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aY == aX {
		goto j
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cm&2 == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aZ == 0 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, _consts[9]))
	co = *(*int32)(unsafe.Add(a, uint32(cn+aZ)))
	a0 = co
Q:
	a1 = c + 96
	a2 = aY << 4
	X = *(*int32)(unsafe.Add(a, uint32(a0)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cp == 1 {
		goto R
	}
	t = X
	u = a1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	cq = *(*int32)(unsafe.Add(a, uint32(t+a3)))
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = 8
	a5 = *(*int32)(unsafe.Add(a, uint32(t+a4)))
	*(*int32)(unsafe.Add(a, uint32(u+a4))) = a5
	*(*int32)(unsafe.Add(a, uint32(u+a3))) = cq
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if a5&65280 == 0 {
		goto T
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
T:
	a6 = 12
	cs = *(*int32)(unsafe.Add(a, uint32(t+a6)))
	*(*int32)(unsafe.Add(a, uint32(u+a6))) = cs
	a7 = 16
	a8 = t + a7
	if a8 != X+a2 {
		t = a8
		u = u + a7
		goto S
	}
j:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	ct = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ct
	if l1 == G {
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1+-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cu
	bc = *(*int32)(unsafe.Add(a, uint32(l1+-40)))
	bd = bc & 16842751
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bd
	if l2 == 0 {
		goto V
	}
	if bc&16777216 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
b:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[128]))
	cJ = *(*int32)(unsafe.Add(a, _consts[129]))
	cK = *(*int32)(unsafe.Add(a, _consts[127]))
	d = l0
	bl = 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto c
	}
	if d == cK {
		goto c
	}
	if d == cJ {
		goto c
	}
	if d == cI {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d = cL
	bl = 0
	goto X
a:
	m.StepsLeft = b
	return 0
k:
	a0 = l0 + 28
	goto Q
R:
	E = X
	a9 = a2
	F = a1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(F))) = ej
	ba = 16
	bb = a9 + -16
	if bb != 0 {
		E = E + ba
		a9 = bb
		F = F + ba
		goto Y
	}
	goto j
U:
	m.StepsLeft = b - 1
	cF = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bd | 33554432
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cE + 1
	goto b
W:
	z = *(*int32)(unsafe.Add(a, _consts[128]))
	if l0 == z {
		goto Z
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if cv&1 == 0 {
		goto aa
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if be != 0 {
		goto ab
	}
	bk = 0
ac:
	if bk == 0 {
		goto ad
	}
Z:
	m.StepsLeft = b - 1
	cy = Fn6236(m, l1+-64)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cA = Fn5221(m, cy)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cC + 1
	cD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cD | 33554432
	goto b
d:
	bk = I
	goto ac
aa:
	bi = l0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bj = base.B2i32(H == z)
	if H == z {
		I = bj
		goto d
	}
	if H != 0 {
		bi = H
		goto ae
	}
	I = bj
	goto d
ab:
	bf = be + 1
	Z = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bf + -1
	bg = 0
	bh = base.B2i32(aa != bg)
	if aa == bg {
		I = bh
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+Z)))
	if cx != z {
		bf = aa
		Z = Z + 4
		goto af
	}
	I = bh
	goto d
c:
	if bl&1 != 0 {
		goto l
	}
	J = 0
	i = l0 + 40
	ab = 8407841
	ac = 9
	j = 5381
	e = J
	A = J
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = ac + A
	if uint32(bm) < 8 {
		goto ah
	}
	o = 33
	cM = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))))
	cN = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))))
	cR = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))))
	cS = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))))
	cT = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))))
	j = (((((((j*o+cM)*o+cN)*o+cO)*o+cP)*o+cQ)*o+cR)*o+cS)*o + cT
	e = e + 8
	A = A + -8
	goto ag
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	m.StepsLeft = b
	return W
m:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if c6 == d {
		goto ai
	}
	bx = L
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bx
	al = 8406978
	am = 9
	by = 0
	k = 5381
	f = by
	B = by
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = am + B
	if uint32(bz) < 8 {
		goto al
	}
	p = 33
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))))
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[140]))))
	da = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))))
	db = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))))
	dc = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))))
	dd = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
	de = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
	k = (((((((k*p+c7)*p+c8)*p+c9)*p+da)*p+db)*p+dc)*p+dd)*p + de
	f = f + 8
	B = B + -8
	goto ak
am:
	if ak == 0 {
		L = J
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	L = c5
	goto m
ah:
	v = ab - A
	switch bm {
	default:
		ai = j
	case 1:
		goto an
	case 2:
		br = j
		ah = v
		goto n
	case 3:
		goto ao
	case 4:
		bp = j
		af = v
		goto o
	case 5:
		goto ap
	case 6:
		bn = j
		ad = v
		goto p
	case 7:
		goto aq
	}
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = bu + (c1|ai)<<2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw != -1 {
		goto at
	}
	ak = 0
au:
	goto am
q:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	ai = bs*33 + c0
	goto ar
n:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bs = br*33 + cZ
	bt = ah + 1
	goto q
r:
	cY = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	br = bq*33 + cY
	ah = ag + 1
	goto n
o:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bq = bp*33 + cX
	ag = af + 1
	goto r
s:
	cW = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bp = bo*33 + cW
	af = ae + 1
	goto o
p:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bo = bn*33 + cV
	ae = ad + 1
	goto s
aq:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))))
	bn = j*33 + cU
	ad = ab - A + 1
	goto p
an:
	bs = j
	bt = v
	goto q
ao:
	bq = j
	ag = v
	goto r
ap:
	bo = j
	ae = v
	goto s
at:
	K = bu + bw
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if c2 != ai|-2147483648 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aj == 0 {
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if c3 != ac {
		goto e
	}
	m.StepsLeft = b - 1
	c4 = Fn7207(m, aj+16, ab, ac)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		ak = K
		goto au
	}
e:
	bv = K + 12
	goto as
ai:
	bx = 0
	goto aj
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	bK = 0
	dr = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if dr == d {
		goto av
	}
	bL = O
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bL
	av = 0
	aw = 8412316
	ax = 12
	l = 5381
	g = av
	C = av
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = ax + C
	if uint32(bM) < 8 {
		goto ay
	}
	q = 33
	ds = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))))
	dt = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))))
	du = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))))
	dv = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[149]))))
	dw = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))))
	dx = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[151]))))
	dy = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[152]))))
	dz = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[153]))))
	l = (((((((l*q+ds)*q+dt)*q+du)*q+dv)*q+dw)*q+dx)*q+dy)*q + dz
	g = g + 8
	C = C + -8
	goto ax
az:
	if au == 0 {
		O = J
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	O = dq
	goto t
al:
	w = al - B
	switch bz {
	default:
		as = k
	case 1:
		goto aA
	case 2:
		bE = k
		ar = w
		goto u
	case 3:
		goto aB
	case 4:
		bC = k
		ap = w
		goto v
	case 5:
		goto aC
	case 6:
		bA = k
		an = w
		goto w
	case 7:
		goto aD
	}
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bI = bH + (dm|as)<<2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ != -1 {
		goto aG
	}
	au = 0
aH:
	goto az
x:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(bG))))
	as = bF*33 + dl
	goto aE
u:
	dk = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bF = bE*33 + dk
	bG = ar + 1
	goto x
y:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bE = bD*33 + dj
	ar = aq + 1
	goto u
v:
	di = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bD = bC*33 + di
	aq = ap + 1
	goto y
z:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bC = bB*33 + dh
	ap = ao + 1
	goto v
w:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	bB = bA*33 + dg
	ao = an + 1
	goto z
aD:
	df = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[138]))))
	bA = k*33 + df
	an = al - B + 1
	goto w
aA:
	bF = k
	bG = w
	goto x
aB:
	bD = k
	aq = w
	goto y
aC:
	bB = k
	ao = w
	goto z
aG:
	N = bH + bJ
	dn = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dn != as|-2147483648 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if at == 0 {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if do != am {
		goto f
	}
	m.StepsLeft = b - 1
	dp = Fn7207(m, at+16, al, am)
	a = m.M
	b = m.StepsLeft
	if dp == 0 {
		au = N
		goto aH
	}
f:
	bI = N + 12
	goto aF
av:
	bL = bK
	goto aw
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if dM == d {
		goto aI
	}
	bX = Q
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bX
	aG = 8407085
	aH = 11
	bY = 0
	n = 5381
	h = bY
	D = bY
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = aH + D
	if uint32(bZ) < 8 {
		goto aL
	}
	r = 33
	dN = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[154]))))
	dO = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[155]))))
	dP = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[156]))))
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))))
	dR = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[158]))))
	dS = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[159]))))
	dT = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[160]))))
	dU = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
	n = (((((((n*r+dN)*r+dO)*r+dP)*r+dQ)*r+dR)*r+dS)*r+dT)*r + dU
	h = h + 8
	D = D + -8
	goto aK
aM:
	if aF == 0 {
		Q = av
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	Q = dL
	goto A
ay:
	x = aw - C
	switch bM {
	default:
		aD = l
	case 1:
		goto aN
	case 2:
		bR = l
		aC = x
		goto B
	case 3:
		goto aO
	case 4:
		bP = l
		aA = x
		goto C
	case 5:
		goto aP
	case 6:
		bN = l
		ay = x
		goto D
	case 7:
		goto aQ
	}
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bV = bU + (dH|aD)<<2
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bW != -1 {
		goto aT
	}
	aF = 0
aU:
	goto aM
E:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	aD = bS*33 + dG
	goto aR
B:
	dF = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	bS = bR*33 + dF
	bT = aC + 1
	goto E
F:
	dE = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bR = bQ*33 + dE
	aC = aB + 1
	goto B
C:
	dD = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bQ = bP*33 + dD
	aB = aA + 1
	goto F
G:
	dC = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	bP = bO*33 + dC
	aA = az + 1
	goto C
D:
	dB = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	bO = bN*33 + dB
	az = ay + 1
	goto G
aQ:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))))
	bN = l*33 + dA
	ay = aw - C + 1
	goto D
aN:
	bS = l
	bT = x
	goto E
aO:
	bQ = l
	aB = x
	goto F
aP:
	bO = l
	az = x
	goto G
aT:
	P = bU + bW
	dI = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if dI != aD|-2147483648 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aE == 0 {
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if dJ != ax {
		goto g
	}
	m.StepsLeft = b - 1
	dK = Fn7207(m, aE+16, aw, ax)
	a = m.M
	b = m.StepsLeft
	if dK == 0 {
		aF = P
		goto aU
	}
g:
	bV = P + 12
	goto aS
aI:
	bX = 0
	goto aJ
H:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if d7 == d {
		goto aV
	}
	ca = S
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(d9)+300))
	cb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cb != 0 {
		aQ = cb
		goto aX
	}
	m.StepsLeft = b - 1
	ea = Fn5285(m, s)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aQ = eb
aX:
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aR+(ec|aQ)<<2)))
	if cc == -1 {
		goto I
	}
	aS = aR + cc
	cd = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if cd == s {
		aU = aS
		goto J
	}
	T = aS
	U = cd
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if ed != aQ {
		goto h
	}
	if U == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ce != ee {
		goto h
	}
	m.StepsLeft = b - 1
	ef = Fn7207(m, U+16, s+16, ce)
	a = m.M
	b = m.StepsLeft
	if ef == 0 {
		aU = T
		goto J
	}
h:
	cf = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cf == -1 {
		goto I
	}
	aT = aR + cf
	cg = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	if cg != s {
		T = aT
		U = cg
		goto aY
	}
	aU = aT
J:
	aV = aU
aZ:
	if aV == 0 {
		V = d8
		goto a0
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aV)))
	V = eg
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	eh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if eh == d {
		goto a1
	}
	ch = V
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ch
	goto l
a3:
	if aP == 0 {
		S = bK
		goto H
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	S = d6
	goto H
aL:
	y = aG - D
	switch bZ {
	default:
		aN = n
	case 1:
		goto a4
	case 2:
		b4 = n
		aM = y
		goto K
	case 3:
		goto a5
	case 4:
		b2 = n
		aK = y
		goto L
	case 5:
		goto a6
	case 6:
		b0 = n
		aI = y
		goto M
	case 7:
		goto a7
	}
a8:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = b7 + (d2|aN)<<2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if b9 != -1 {
		goto ba
	}
	aP = 0
bb:
	goto a3
N:
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(b6))))
	aN = b5*33 + d1
	goto a8
K:
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	b5 = b4*33 + d0
	b6 = aM + 1
	goto N
O:
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	b4 = b3*33 + dZ
	aM = aL + 1
	goto K
L:
	dY = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	b3 = b2*33 + dY
	aL = aK + 1
	goto O
P:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	b2 = b1*33 + dX
	aK = aJ + 1
	goto L
M:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	b1 = b0*33 + dW
	aJ = aI + 1
	goto P
a7:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(h)+uint32(_consts[154]))))
	b0 = n*33 + dV
	aI = aG - D + 1
	goto M
a4:
	b5 = n
	b6 = y
	goto N
a5:
	b3 = n
	aL = y
	goto O
a6:
	b1 = n
	aJ = y
	goto P
ba:
	R = b7 + b9
	d3 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if d3 != aN|-2147483648 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aO == 0 {
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if d4 != aH {
		goto i
	}
	m.StepsLeft = b - 1
	d5 = Fn7207(m, aO+16, aG, aH)
	a = m.M
	b = m.StepsLeft
	if d5 == 0 {
		aP = R
		goto bb
	}
i:
	b8 = R + 12
	goto a9
aV:
	ca = 0
	goto aW
I:
	aV = 0
	goto aZ
a1:
	ch = 0
	goto a2
}
func Fn6272(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, b, f, O, P, Q, R, v, S, w, T, x, U, V, W, X int32
	var y, Y, Z, k, aa, l, ab, n, ac, ad, i, z, ae, A, o, af int32
	var p, B, q, ag, r, ah, C, ai, D, E, F, aj, ak, al, am, an int32
	var G, ao, ap, s, aq, ar, as, t, at, au, av, d, e, aw, ax, h int32
	var ay, az, g, aA, H, I, J, K, aB, aC, u, aD, j, aE, L int32
	N = m.G0
	b = N - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3419(m)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Q = Fn1562(m)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	v = f + -40
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S & 16842751
	w = 2
	m.StepsLeft = c - 1
	Fn5447(m, b, w)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	V = 14968
	*(*uint16)(unsafe.Add(a, uint32(x+U)+16)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 2
	m.StepsLeft = c - 1
	Fn1554(m, b, b+16, b+12)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if Y&y != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1554(m, b, f+-64, b+12)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		n = y
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l) < uint32(ab) {
		i = l
		z = k
		goto j
	}
	n = l
i:
	m.StepsLeft = c - 1
	Fn5447(m, b, n)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	i = n
	z = ad
j:
	ae = 59
	*(*uint8)(unsafe.Add(a, uint32(z+i+15))) = uint8(ae)
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	p = i
	B = A
k:
	q = p + 2
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(q) < uint32(ag) {
		D = p
		E = B
		F = q
		goto l
	}
	r = q
m:
	m.StepsLeft = c - 1
	Fn5447(m, b, r)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = ai
	E = C
	F = r
l:
	aj = 14957
	*(*uint16)(unsafe.Add(a, uint32(E+D)+16)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = F
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(al) < 1073741824 {
		goto n
	}
	m.StepsLeft = c - 1
	am = Fn121(m, f)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = am
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	m.StepsLeft = c - 1
	Fn1554(m, b, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1563(m, ar)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(t+at)+16)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(av) {
		goto p
	}
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aE&64 != 0 {
		goto q
	}
	L = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto g
a:
	m.StepsLeft = c
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		r = w
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = af
	B = o
	goto k
n:
	G = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if G != 0 {
		s = G
		goto b
	}
	m.StepsLeft = c - 1
	ao = Fn3113(m, f)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = ao
	goto b
o:
	aD = *(*int32)(unsafe.Add(a, _consts[19]))
	j = aD
	goto c
p:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 1 {
		goto d
	}
	m.StepsLeft = c - 1
	h = Fn5417(m, d, e&-8+24)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = az & -513
	u = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	j = u
	goto c
d:
	m.StepsLeft = c - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(H) {
		goto s
	}
	I = H
t:
	J = I + 1
	if J == 0 {
		goto u
	}
	K = 16
	base.MemoryCopy(m, g+K, d+K, J)
u:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		u = g
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + -1
	u = g
	goto e
s:
	I = e
	goto t
q:
	L = 6
	goto r
}
func Fn6680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cd, ce, c, cf, aU, W, cg, aV, aW, ch, aX, ci, cj, aY, aZ, a0 int32
	var X, ck, s, t, a1, cl, Y, a2, a3, cm, a4, cn, a5, a6, F, a7 int32
	var G, a8, a9, co, ba, bb, cp, cq, cr, H, cs, ct, cu, cv, bc, cw int32
	var A, cx, cy, bd, cz, I, cA, cB, be, cC, cD, u, bf, bg, cE, v int32
	var J, h, Z, aa, i, d, B, bh, n, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, w, cN, bi, ab, cO, bj, ac, cP, bk, ad, cQ, bl, ae, cR, bm int32
	var af, cS, bn, bo, cT, ag, bp, cU, bq, br, K, cV, ah, cW, cX, ai int32
	var cY, L, cZ, bs, aj, ak, bt, j, e, C, bu, o, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, x, c8, bv, al, c9, bw, am, da, bx, an, db, by int32
	var ao, dc, bz, ap, dd, bA, bB, de, aq, bC, df, bD, bE, N, dg, ar int32
	var dh, di, as, dj, O, bF, dk, bG, at, au, av, k, f, D, bH, p int32
	var dl, dm, dn, do, dp, dq, dr, ds, y, dt, bI, aw, du, bJ, ax, dv int32
	var bK, ay, dw, bL, az, dx, bM, aA, dy, bN, bO, dz, aB, bP, dA, bQ int32
	var bR, P, dB, aC, dC, dD, aD, dE, Q, dF, bS, aE, aF, bT, l, g int32
	var E, bU, q, dG, dH, dI, dJ, dK, dL, dM, dN, z, dO, bV, aG, dP int32
	var bW, aH, dQ, bX, aI, dR, bY, aJ, dS, bZ, aK, dT, b0, b1, dU, aL int32
	var b2, dV, b3, b4, R, dW, aM, dX, dY, aN, dZ, S, d0, b5, d1, d2 int32
	var r, b6, d3, d4, aO, aP, d5, b7, aQ, b8, T, U, d6, b9, d7, d8 int32
	var ca, aR, cb, aS, aT, d9, V, ea, cc, eb int32
	var ec, ed int64
	_ = d3
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (cd-int32(uint32(ce^-1)>>30)&1)<<4+88)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aU = 40
	base.MemoryFill(m, c, int32(0), aU)
	W = c + aU
	m.StepsLeft = b - 1
	Fn3215(m, W, l0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aW == aV {
		goto h
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ch&2 == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aX == 0 {
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, _consts[9]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+aX)))
	aY = cj
P:
	aZ = c + 72
	a0 = aW << 4
	X = *(*int32)(unsafe.Add(a, uint32(aY)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ck == 1 {
		goto Q
	}
	s = X
	t = aZ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 4
	cl = *(*int32)(unsafe.Add(a, uint32(s+a1)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	a2 = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(s+a2)))
	*(*int32)(unsafe.Add(a, uint32(t+a2))) = a3
	*(*int32)(unsafe.Add(a, uint32(t+a1))) = cl
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if a3&65280 == 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm + 1
S:
	a4 = 12
	cn = *(*int32)(unsafe.Add(a, uint32(s+a4)))
	*(*int32)(unsafe.Add(a, uint32(t+a4))) = cn
	a5 = 16
	a6 = s + a5
	if a6 != X+a0 {
		s = a6
		t = t + a5
		goto R
	}
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l1 == 0 {
		goto T
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1+-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = co
	ba = l1 + -40
	if l2 == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bb = Fn6681(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	cq = *(*int32)(unsafe.Add(a, uint32(ba)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	H = cr
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto W
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	Fn6642(m, bb, H+8)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct == 0 {
		H = cs
		goto V
	}
a:
	m.StepsLeft = b
	return 0
i:
	aY = l0 + 28
	goto P
Q:
	F = X
	a7 = a0
	G = aZ
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(G))) = ed
	a8 = 16
	a9 = a7 + -16
	if a9 != 0 {
		F = F + a8
		a7 = a9
		G = G + a8
		goto X
	}
	goto h
b:
	cB = 0
	be = *(*int32)(unsafe.Add(a, _consts[162]))
	cC = *(*int32)(unsafe.Add(a, _consts[163]))
	cD = *(*int32)(unsafe.Add(a, _consts[164]))
	u = l0
	bf = 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		v = cB
		goto Z
	}
	if u != cD {
		goto aa
	}
	bg = 6
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cE | bg
ac:
	if u != be {
		goto ad
	}
	v = be
Z:
	if bf&1 != 0 {
		goto j
	}
	J = 0
	h = l0 + 40
	Z = 8407841
	aa = 9
	i = 5381
	d = J
	B = J
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = aa + B
	if uint32(bh) < 8 {
		goto af
	}
	n = 33
	cF = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))))
	cG = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))))
	cH = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))))
	cI = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))))
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))))
	cK = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))))
	cL = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[136]))))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[137]))))
	i = (((((((i*n+cF)*n+cG)*n+cH)*n+cI)*n+cJ)*n+cK)*n+cL)*n + cM
	d = d + 8
	B = B + -8
	goto ae
T:
	m.StepsLeft = b - 1
	bd = Fn6681(m)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	I = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	if I == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cA + 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	if A == 0 {
		goto ag
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cx + 1
ag:
	cy = *(*int32)(unsafe.Add(a, uint32(l1+-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cy
	goto b
U:
	bc = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	cw = *(*int32)(unsafe.Add(a, uint32(bc)))
	A = cw
	goto k
W:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	A = cv
	goto k
ad:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	u = eb
	bf = 0
	goto Y
aa:
	if u != cC {
		goto ac
	}
	bg = 4
	goto ab
j:
	m.StepsLeft = b
	return W
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	cZ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cZ == v {
		goto ah
	}
	bs = L
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs
	aj = 8406978
	ak = 9
	bt = 0
	j = 5381
	e = bt
	C = bt
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = ak + C
	if uint32(bu) < 8 {
		goto ak
	}
	o = 33
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))))
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))))
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))))
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))))
	j = (((((((j*o+c0)*o+c1)*o+c2)*o+c3)*o+c4)*o+c5)*o+c6)*o + c7
	e = e + 8
	C = C + -8
	goto aj
al:
	if ai == 0 {
		L = J
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	L = cY
	goto l
af:
	w = Z - B
	switch bh {
	default:
		ag = i
	case 1:
		goto am
	case 2:
		bm = i
		af = w
		goto m
	case 3:
		goto an
	case 4:
		bk = i
		ad = w
		goto n
	case 5:
		goto ao
	case 6:
		bi = i
		ab = w
		goto o
	case 7:
		goto ap
	}
aq:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = bp + (cU|ag)<<2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br != -1 {
		goto as
	}
	ai = 0
at:
	goto al
p:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	ag = bn*33 + cT
	goto aq
m:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	bn = bm*33 + cS
	bo = af + 1
	goto p
q:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	bm = bl*33 + cR
	af = ae + 1
	goto m
n:
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	bl = bk*33 + cQ
	ae = ad + 1
	goto q
r:
	cP = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	bk = bj*33 + cP
	ad = ac + 1
	goto n
o:
	cO = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bj = bi*33 + cO
	ac = ab + 1
	goto r
ap:
	cN = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))))
	bi = i*33 + cN
	ab = Z - B + 1
	goto o
am:
	bn = i
	bo = w
	goto p
an:
	bl = i
	ae = w
	goto q
ao:
	bj = i
	ac = w
	goto r
as:
	K = bp + br
	cV = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if cV != ag|-2147483648 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ah == 0 {
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cW != aa {
		goto c
	}
	m.StepsLeft = b - 1
	cX = Fn7207(m, ah+16, Z, aa)
	a = m.M
	b = m.StepsLeft
	if cX == 0 {
		ai = K
		goto at
	}
c:
	bq = K + 12
	goto ar
ah:
	bs = 0
	goto ai
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	bF = 0
	dk = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if dk == v {
		goto au
	}
	bG = O
av:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG
	at = 0
	au = 8412316
	av = 12
	k = 5381
	f = at
	D = at
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = av + D
	if uint32(bH) < 8 {
		goto ax
	}
	p = 33
	dl = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
	dm = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))))
	dn = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))))
	do = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))))
	dp = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))))
	dr = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))))
	ds = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))))
	k = (((((((k*p+dl)*p+dm)*p+dn)*p+do)*p+dp)*p+dq)*p+dr)*p + ds
	f = f + 8
	D = D + -8
	goto aw
ay:
	if as == 0 {
		O = J
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	O = dj
	goto s
ak:
	x = aj - C
	switch bu {
	default:
		aq = j
	case 1:
		goto az
	case 2:
		bz = j
		ap = x
		goto t
	case 3:
		goto aA
	case 4:
		bx = j
		an = x
		goto u
	case 5:
		goto aB
	case 6:
		bv = j
		al = x
		goto v
	case 7:
		goto aC
	}
aD:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = bC + (df|aq)<<2
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE != -1 {
		goto aF
	}
	as = 0
aG:
	goto ay
w:
	de = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	aq = bA*33 + de
	goto aD
t:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bA = bz*33 + dd
	bB = ap + 1
	goto w
x:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bz = by*33 + dc
	ap = ao + 1
	goto t
u:
	db = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	by = bx*33 + db
	ao = an + 1
	goto x
y:
	da = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	bx = bw*33 + da
	an = am + 1
	goto u
v:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	bw = bv*33 + c9
	am = al + 1
	goto y
aC:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))))
	bv = j*33 + c8
	al = aj - C + 1
	goto v
az:
	bA = j
	bB = x
	goto w
aA:
	by = j
	ao = x
	goto x
aB:
	bw = j
	am = x
	goto y
aF:
	N = bC + bE
	dg = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if dg != aq|-2147483648 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ar == 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if dh != ak {
		goto d
	}
	m.StepsLeft = b - 1
	di = Fn7207(m, ar+16, aj, ak)
	a = m.M
	b = m.StepsLeft
	if di == 0 {
		as = N
		goto aG
	}
d:
	bD = N + 12
	goto aE
au:
	bG = bF
	goto av
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	dF = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if dF == v {
		goto aH
	}
	bS = Q
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	aE = 8407085
	aF = 11
	bT = 0
	l = 5381
	g = bT
	E = bT
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = aF + E
	if uint32(bU) < 8 {
		goto aK
	}
	q = 33
	dG = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[154]))))
	dH = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[155]))))
	dI = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[156]))))
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[157]))))
	dK = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
	dL = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))))
	dM = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
	dN = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))))
	l = (((((((l*q+dG)*q+dH)*q+dI)*q+dJ)*q+dK)*q+dL)*q+dM)*q + dN
	g = g + 8
	E = E + -8
	goto aJ
aL:
	if aD == 0 {
		Q = at
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aD)))
	Q = dE
	goto z
ax:
	y = au - D
	switch bH {
	default:
		aB = k
	case 1:
		goto aM
	case 2:
		bM = k
		aA = y
		goto A
	case 3:
		goto aN
	case 4:
		bK = k
		ay = y
		goto B
	case 5:
		goto aO
	case 6:
		bI = k
		aw = y
		goto C
	case 7:
		goto aP
	}
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = bP + (dA|aB)<<2
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if bR != -1 {
		goto aS
	}
	aD = 0
aT:
	goto aL
D:
	dz = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	aB = bN*33 + dz
	goto aQ
A:
	dy = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bN = bM*33 + dy
	bO = aA + 1
	goto D
E:
	dx = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	bM = bL*33 + dx
	aA = az + 1
	goto A
B:
	dw = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	bL = bK*33 + dw
	az = ay + 1
	goto E
F:
	dv = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	bK = bJ*33 + dv
	ay = ax + 1
	goto B
C:
	du = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bJ = bI*33 + du
	ax = aw + 1
	goto F
aP:
	dt = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))))
	bI = k*33 + dt
	aw = au - D + 1
	goto C
aM:
	bN = k
	bO = y
	goto D
aN:
	bL = k
	az = y
	goto E
aO:
	bJ = k
	ax = y
	goto F
aS:
	P = bP + bR
	dB = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if dB != aB|-2147483648 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aC == 0 {
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if dC != av {
		goto e
	}
	m.StepsLeft = b - 1
	dD = Fn7207(m, aC+16, au, av)
	a = m.M
	b = m.StepsLeft
	if dD == 0 {
		aD = P
		goto aT
	}
e:
	bQ = P + 12
	goto aR
aH:
	bS = 0
	goto aI
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	d0 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if d0 == v {
		goto aU
	}
	b5 = S
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b5
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(d2)+300))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b6 != 0 {
		aO = b6
		goto aW
	}
	m.StepsLeft = b - 1
	d3 = Fn5285(m, r)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aO = d4
aW:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aP+(d5|aO)<<2)))
	if b7 == -1 {
		goto H
	}
	aQ = aP + b7
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if b8 == r {
		aS = aQ
		goto I
	}
	T = aQ
	U = b8
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if d6 != aO {
		goto f
	}
	if U == 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if b9 != d7 {
		goto f
	}
	m.StepsLeft = b - 1
	d8 = Fn7207(m, U+16, r+16, b9)
	a = m.M
	b = m.StepsLeft
	if d8 == 0 {
		aS = T
		goto I
	}
f:
	ca = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if ca == -1 {
		goto H
	}
	aR = aP + ca
	cb = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if cb != r {
		T = aR
		U = cb
		goto aX
	}
	aS = aR
I:
	aT = aS
aY:
	if aT == 0 {
		V = d1
		goto aZ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	V = d9
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	ea = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if ea == v {
		goto a0
	}
	cc = V
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cc
	goto j
a2:
	if aN == 0 {
		S = bF
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = dZ
	goto G
aK:
	z = aE - E
	switch bU {
	default:
		aL = l
	case 1:
		goto a3
	case 2:
		bZ = l
		aK = z
		goto J
	case 3:
		goto a4
	case 4:
		bX = l
		aI = z
		goto K
	case 5:
		goto a5
	case 6:
		bV = l
		aG = z
		goto L
	case 7:
		goto a6
	}
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b3 = b2 + (dV|aL)<<2
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if b4 != -1 {
		goto a9
	}
	aN = 0
ba:
	goto a2
M:
	dU = int32(*(*int8)(unsafe.Add(a, uint32(b1))))
	aL = b0*33 + dU
	goto a7
J:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	b0 = bZ*33 + dT
	b1 = aK + 1
	goto M
N:
	dS = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	bZ = bY*33 + dS
	aK = aJ + 1
	goto J
K:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	bY = bX*33 + dR
	aJ = aI + 1
	goto N
O:
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	bX = bW*33 + dQ
	aI = aH + 1
	goto K
L:
	dP = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	bW = bV*33 + dP
	aH = aG + 1
	goto O
a6:
	dO = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[154]))))
	bV = l*33 + dO
	aG = aE - E + 1
	goto L
a3:
	b0 = l
	b1 = z
	goto M
a4:
	bY = l
	aJ = z
	goto N
a5:
	bW = l
	aH = z
	goto O
a9:
	R = b2 + b4
	dW = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dW != aL|-2147483648 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aM == 0 {
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if dX != aF {
		goto g
	}
	m.StepsLeft = b - 1
	dY = Fn7207(m, aM+16, aE, aF)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		aN = R
		goto ba
	}
g:
	b3 = R + 12
	goto a8
aU:
	b5 = 0
	goto aV
H:
	aT = 0
	goto aY
a0:
	cc = 0
	goto a1
}
func Fn7117(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(e) < 1078159482 {
		goto e
	}
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto a
	}
	if 0 <= h {
		goto f
	}
	return float64(-1)
a:
	return l
c:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b != 0 {
		goto g
	}
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
h:
	if uint32(e) < 1016070144 {
		l = l0
		goto a
	}
	a = l0
	b = 0
	j = float64(0)
	goto c
b:
	p = base.F64_sub(f, g)
	a = p
	b = i
	j = base.F64_sub(base.F64_sub(f, p), g)
	goto c
d:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	i = n
	f = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	g = base.F64_mul(o, float64(1.9082149292705877e-10))
	goto b
e:
	if uint32(e) < 1071001155 {
		goto h
	}
	if 1072734897 < uint32(e) {
		goto d
	}
	if h < 0 {
		goto i
	}
	i = 1
	f = base.F64_add(l0, float64(-0.6931471803691238))
	g = float64(1.9082149292705877e-10)
	goto b
f:
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto d
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
i:
	i = -1
	f = base.F64_add(l0, float64(0.6931471803691238))
	g = float64(-1.9082149292705877e-10)
	goto b
g:
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if uint32(b) < 57 {
		goto l
	}
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto m
	}
	w = base.F64_mul(k, v)
n:
	return base.F64_add(w, float64(-1))
k:
	if base.F64_lt(a, float64(-0.25)) == 0 {
		goto o
	}
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
j:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
l:
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-b) << 52)
	if 19 < uint32(b) {
		goto p
	}
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
q:
	l = base.F64_mul(y, v)
	goto a
m:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto n
p:
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
	goto q
}
