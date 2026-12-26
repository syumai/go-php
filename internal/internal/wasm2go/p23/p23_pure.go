package p23

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p17"
	"unsafe"
)

func Fn154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, J, d, K, o, L, N, c, z, h, O, P, A, Q, R, S int32
	var T, i, B, p, U, j, f, g, k, l, V, W, X, C, Y, Z int32
	var aa, q, D, ab, ac, ad, E, F, r, s, t, ae, af, u, v, G int32
	var H, w, x, ag, ah, ai, aj, ak, I, y, al, am, an, ao int32
	var n, ap int64
	_, _, _ = Q, ab, ak
	e = 0
	J = m.G0
	d = J - 160
	m.G0 = d
	if l4 != 0 {
		goto d
	}
	i = e
e:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn4609(m, B<<4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = 0
	f = e
	g = e
	k = l2 + 32
	l = p
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if uint32(V) <= uint32(j) {
		r = p
		s = f
		t = g
		goto c
	}
	m.StepsLeft = b - 1
	W = Fn143(m, d+8, l2, j, l3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != -1 {
		goto h
	}
	u = p
	v = f
	G = g
	H = -1
i:
	w = u
	x = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4337(m, w)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = w + 16
	x = x - 1
	goto j
d:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(K-o) <= 239 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = o + 240
	c = o
	z = e
m:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = n
	O = 60
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 8
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = P
	Q = 11252760
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	base.MemoryFill(m, A, h, int32(152))
	S = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T<<30&-2147483648 | 262144
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	i = c
	goto e
l:
	m.StepsLeft = b - 1
	L = Fn2920(m, 240)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		c = L
		z = 262144
		goto m
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	ae = Fn2847(m, l0, l1, t, r, s)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = r
	v = s
	G = t
	H = ae
	goto i
f:
	r = 0
	s = e
	t = e
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if C != 0 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = ap
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l+8))) = ad
	E = f
	F = g + 1
o:
	j = j + 1
	f = E
	g = F
	k = k + 24
	l = l + 16
	goto g
n:
	if f == 0 {
		goto p
	}
	q = f
	D = C
q:
	m.StepsLeft = b - 1
	ab = Fn4455(m, q, D, d+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	E = q
	F = g
	goto o
p:
	m.StepsLeft = b - 1
	Y = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	q = Y
	D = aa
	goto q
k:
	m.StepsLeft = b - 1
	Fn4610(m, u)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if v != 0 {
		goto r
	}
s:
	if l4 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+26)))
	if aj&4 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = i
b:
	m.G0 = d + 160
	m.StepsLeft = b
	return H
r:
	m.StepsLeft = b - 1
	Fn4478(m, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto s
t:
	ak = 11252752
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(I)+8))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, _consts[1])) = al
	am = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = am
	*(*int32)(unsafe.Add(a, _consts[3])) = y
	m.StepsLeft = b - 1
	Fn4610(m, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, N, n, x, ar, c, as, d, y, O, P, at, o, au, Q, p int32
	var j, av, R, S, aw, q, ax, ay, az, aA, aB, T, aC, aD, z, U int32
	var V, aE, s, t, A, B, aF, aG, W, g, X, u, Y, aH, aI, aJ int32
	var Z, aK, aa, ab, e, C, r, h, ac, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, i, ad, k, aT, ae, D, aU, af, E, aV, ag, F, aW, ah, G int32
	var aX, ai, H, aY, aj, ak, aZ, I, al, a0, am, an, v, a1, J, a2 int32
	var a3, K, a4, L, a5, a6, a7, a8, a9, ba, bb, w, ao, bc, f, ap int32
	var bd, be, bf, bg, l int32
	aq = m.G0
	N = 16
	n = aq - N
	m.G0 = n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	ar = base.B2i32(x == 92)
	if x == 92 {
		goto p
	}
	c = l0 + N
q:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = as - ar
	y = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto s
	}
	O = y - 1
	P = O + c
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at != 58 {
		y = O
		goto r
	}
	o = P
t:
	if uint32(o) <= uint32(c) {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if au != 58 {
		goto d
	}
	Q = c ^ -1 + o
	p = d - Q - 2
	m.StepsLeft = b - 1
	j = Fn4609(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	R = j + 16
	if p != 0 {
		goto u
	}
v:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(p+R))) = uint8(S)
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	q = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, S)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn178(m, q, j, l1, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aA&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	T = aB - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	l = ay
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return l
d:
	z = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto x
	}
	U = z - 1
	V = U + c
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE != 92 {
		z = U
		goto w
	}
	s = V
y:
	if s != 0 {
		goto z
	}
	if x != 92 {
		goto A
	}
	m.StepsLeft = b - 1
	ba = Fn175(m, c, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	w = ba
f:
	if w != 0 {
		f = w
		goto g
	}
B:
	if l2&256 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	ao = 0
	m.StepsLeft = b - 1
	Fn4551(m, ao, 8565343, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = ao
	goto b
p:
	c = l0 + 17
	goto q
s:
	o = 0
	goto t
a:
	m.StepsLeft = b
	return 0
u:
	base.MemoryCopy(m, R, o+1, p)
	goto v
h:
	l = 0
	goto b
g:
	if l2&256 != 0 {
		l = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ap&20 != 4 {
		l = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap | 16
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn2944(m, f, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bf & -17
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	if bg == 0 {
		l = f
		goto b
	}
	goto h
x:
	s = 0
	goto y
z:
	t = s - c
	A = d - t
	B = d + 1
	if 32769 <= uint32(B) {
		goto C
	}
	W = n - (d+16)&-16
	m.G0 = W
	g = W
D:
	X = s + 1
	u = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = c + u
	if uint32(Y) < uint32(c+t) {
		goto F
	}
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(aJ)
	Z = t + g
	aK = 92
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aK)
	if A != 0 {
		goto G
	}
H:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = 0
	e = 5381
	C = ab
	r = ab
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g + C
	ac = d + r
	if 8 <= uint32(ac) {
		goto J
	}
	k = g - r
	switch ac - 1 {
	case 0:
		goto K
	case 1:
		ai = e
		H = k
		goto i
	case 2:
		goto L
	case 3:
		ag = e
		F = k
		goto j
	case 4:
		goto M
	case 5:
		ae = e
		D = k
		goto k
	case 6:
		goto N
	default:
		I = e
	}
O:
	al = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	am = al + (a0|I)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == -1 {
		goto Q
	}
	v = an + al
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a1 != I|-2147483648 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if a2 != d {
		goto c
	}
	m.StepsLeft = b - 1
	a3 = Fn6131(m, J+16, g, d)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		K = v
		goto l
	}
c:
	am = v + 12
	goto P
C:
	m.StepsLeft = b - 1
	aF = Fn4609(m, B)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = aF
	goto D
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(aI)
	u = u + 1
	goto E
G:
	base.MemoryCopy(m, Z+1, X, A)
	goto H
R:
	if K != 0 {
		goto S
	}
	L = 0
T:
	if 32769 <= uint32(B) {
		goto U
	}
V:
	if L != 0 {
		f = L
		goto g
	}
	if l2&2048 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	a6 = Fn175(m, X, A-1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = a6
	goto f
J:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	i = 33
	ad = 8
	e = aL + (aM+(aN+(aO+(aP+(aQ+(aR+(aS+e*i)*i)*i)*i)*i)*i)*i)*i
	C = C + ad
	r = r - ad
	goto I
m:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	I = aZ + aj*33
	goto O
i:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aj = aY + ai*33
	ak = H + 1
	goto m
n:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ai = aX + ah*33
	H = G + 1
	goto i
j:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ah = aW + ag*33
	G = F + 1
	goto n
o:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ag = aV + af*33
	F = E + 1
	goto j
k:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	af = aU + ae*33
	E = D + 1
	goto o
N:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ae = aT + e*33
	D = g - r + 1
	goto k
K:
	aj = e
	ak = k
	goto m
L:
	ah = e
	G = k
	goto n
M:
	af = e
	E = k
	goto o
l:
	goto R
Q:
	K = 0
	goto l
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a4
	goto T
U:
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto V
A:
	m.StepsLeft = b - 1
	a8 = Fn177(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	w = a8
	goto f
}
func Fn324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, H, I, n, J, t, K, L, N, g, O, P, u, Q, R, S int32
	var v, w, x, h, e, i, o, y, T, U, V, z, A, W, X, Y int32
	var Z, d, aa, p, ab, B, j, ac, ad, ae, af, q, C, D, k, f int32
	var l, r, ag, ah, ai, E, F, aj, ak, al, am, s, an, G, ao int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch c + -64 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if c&128 != 0 {
		goto f
	}
	if c != 3 {
		goto g
	}
	aj = 3
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	s = l1 + 12
a:
	m.StepsLeft = b
	return s
b:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if an&65534 == 64 {
		goto h
	}
	G = 4
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ao
	m.StepsLeft = b
	return l1 + 24
e:
	L = 65
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(L)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(N)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if O&64 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	u = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = u
	goto b
d:
	H = 64
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(I)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	if t&65280 != 0 {
		goto l
	}
m:
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	goto m
j:
	u = 6
	goto k
f:
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(c)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S
	v = 12
	w = l1 + v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = l0 + v
	e = w + x<<2
	i = w
	o = 0
	y = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) <= uint32(o) {
		s = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	z = e
p:
	A = 4
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = h + A
	e = z
	i = i + A
	o = o + 1
	y = W
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	V = Fn324(m, U, e)
	a = m.M
	b = m.StepsLeft
	z = V
	goto p
g:
	if c == 66 {
		goto q
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(c)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = af
	q = 8
	C = l1 + q
	D = int32(uint32(c) >> (uint(q) % 32))
	k = l0 + q
	f = C + D<<2
	l = C
	r = D
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		s = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if ag != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	E = f
t:
	F = 4
	k = k + F
	f = E
	l = l + F
	r = r - 1
	goto r
q:
	X = 66
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aa == 2 {
		goto u
	}
v:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
c:
	m.StepsLeft = b
	return l1 + 12
u:
	p = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if p != 0 {
		goto w
	}
x:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = B
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ab + 1
	goto x
s:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	ai = Fn324(m, ah, f)
	a = m.M
	b = m.StepsLeft
	E = ai
	goto t
h:
	G = 20
	goto i
}
func Fn368(m *base.Module, l0 int32, l1 int32) {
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
	f = Fn4611(m, c, j&-8+24)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = l
	*(*int32)(unsafe.Add(a, _consts[9])) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E + q
	F = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if F == l {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = e
	*(*int32)(unsafe.Add(a, _consts[20])) = g
	m.StepsLeft = b - 1
	G = Fn388(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn360(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	if r != 0 {
		goto f
	}
	n = g
	s = e
g:
	*(*int32)(unsafe.Add(a, _consts[11])) = n
	*(*int32)(unsafe.Add(a, _consts[12])) = n + s
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if Q != 0 {
		goto h
	}
	t = n
i:
	*(*int32)(unsafe.Add(a, _consts[8])) = t
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if R&64 == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[13])) = l1
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(T)
	*(*int32)(unsafe.Add(a, _consts[15])) = 1
	*(*int64)(unsafe.Add(a, _consts[16])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	if h != 0 {
		goto l
	}
m:
	m.G0 = i + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	d = Fn4609(m, j&-8+24)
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
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	Y = Fn384(m, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8474103, i)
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
	*(*int32)(unsafe.Add(a, _consts[11])) = g
	*(*int32)(unsafe.Add(a, _consts[12])) = g + e
	t = g
	goto i
f:
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	L = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11164652, 11164656, J, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	P = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	goto m
}
func Fn393(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, g, b, h int64
	var i, j, c, k, l int32
	if l1 != 0 {
		g = l0
		i = 0
	} else {
		e = 63
		f = l0 >> (uint(e) % 64)
		g = l0 ^ f - f
		i = base.I32_wrap_i64(int64(uint64(l0) >> (uint(e) % 64)))
	}
	*(*uint8)(unsafe.Add(d, uint32(l2))) = uint8(i)
	b = g
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		c = j - 1
		k = c + l3
		h = base.I64_div_u_s(b, int64(10))
		l = base.I32_wrap_i64(h*246+b) + 48
		*(*uint8)(unsafe.Add(d, uint32(k))) = uint8(l)
		if 9 < uint64(b) {
			b = h
			j = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(d, uint32(l4))) = 0 - c
	m.StepsLeft = a
	return k
}
func Fn590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, L, d, k, N, h, O, l, n, P, Q, o, i, R, S, p int32
	var q, T, U, r, V, j, s, t, W, X, Y, u, v, e, Z, f int32
	var aa, ab, ac, w, c, ad, ae, x, af, y, ag, ah, z, ai, aj, A int32
	var ak, al, am, B, an, C, D, E, F, G, H, I, J, K, ao int32
	g = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto l
	}
	h = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 6 {
		goto m
	}
	l = 1
	n = d + 12
	m.StepsLeft = b - 1
	P = Fn2829(m, h, n, l)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		C = h
		D = l
		goto d
	}
	o = n
n:
	i = l0 - -64
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 6 {
		goto o
	}
	p = 2
	q = d + 8
	m.StepsLeft = b - 1
	T = Fn2829(m, i, q, p)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		C = i
		D = p
		goto d
	}
	r = q
p:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if k == 2 {
		goto e
	}
	j = l0 + 80
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s != 6 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	u = Y
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
e:
	v = 16
	m.StepsLeft = b - 1
	e = Fn588(m, R+v, V+v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch aa - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
f:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8438368, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn2807(m, K, J, 0, H, I)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
l:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		H = 0
		I = g
		J = g
		K = 1
		goto g
	}
b:
	m.StepsLeft = b
	return
h:
	H = G
	I = E
	J = F
	K = 9
	goto g
d:
	E = C
	F = D
	G = 4
	goto h
m:
	o = h
	goto n
o:
	r = i
	goto p
q:
	if s == 1 {
		u = 0
		goto r
	}
	t = 3
	m.StepsLeft = b - 1
	W = Fn2829(m, j, d+4, t)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto e
	}
	E = j
	F = t
	G = 5
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
v:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ak == 15649 {
		goto i
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if al == 15932 {
		goto i
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if am != 25966 {
		goto f
	}
i:
	if e != 0 {
		goto w
	}
	B = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto a
c:
	if e != 0 {
		goto y
	}
	A = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto a
A:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag != 15678 {
		goto B
	}
C:
	if e == -1 {
		goto D
	}
	z = 3
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto a
j:
	if e == 1 {
		goto F
	}
	y = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto a
H:
	c = f + 16
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ad != 15676 {
		goto I
	}
J:
	if e == 1 {
		goto K
	}
	x = 3
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto a
k:
	if e == -1 {
		goto M
	}
	w = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto a
u:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if ac != 29804 {
		goto H
	}
	goto k
t:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch ab - 60 {
	case 0:
		goto k
	case 1:
		goto c
	case 2:
		goto j
	default:
		goto f
	}
M:
	w = 3
	goto N
O:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if af != 29799 {
		goto A
	}
	goto j
I:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae != 25964 {
		goto O
	}
	goto J
K:
	x = 2
	goto L
F:
	y = 3
	goto G
P:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ai == 15677 {
		goto c
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aj != 29029 {
		goto v
	}
	goto c
B:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ah != 25959 {
		goto P
	}
	goto C
D:
	z = 2
	goto E
y:
	A = 2
	goto z
w:
	B = 3
	goto x
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = 8401557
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
	ao = Fn4350(m, l2, 0)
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
	ar = Fn2558(m, l0, l1, l2, l3)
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
	E = Fn4350(m, l2, 0)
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
	au = Fn4360(m, l2)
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
	ae = Fn4350(m, l2, 0)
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
	Z = Fn4350(m, l2, 0)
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
	U = Fn4350(m, l2, 0)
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
	P = Fn4350(m, l2, 0)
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
	J = Fn4350(m, l2, 0)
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
	Fn4345(m, c)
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
	Fn4345(m, c)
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
func Fn936(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, Z, c, aa, d, x, y, ab, z, f, ac, A, B, ad, ae, C int32
	var D, E, F, af, ag, ah, ai, aj, ak, g, G, al, h, e, am, l int32
	var i, an, n, o, ao int32
	var H, I, J, K, ap, aq, p, L, N, ar, q, O, P, as, r, Q int64
	var R, at, s, S, T, U, t, V, W, X, Y, j, u, v, w, au int64
	k = 0
	Z = m.G0
	c = Z - 48
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(x) {
		goto f
	}
	if x == 0 {
		goto c
	}
	f = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ac - 1 {
	case 0:
		goto c
	default:
	case 3:
		G = f
		goto d
	case 5:
		goto g
	}
	B = 1
	m.StepsLeft = b - 1
	ad = Fn2831(m, f, c+44, c+40, B)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto h
	}
	C = 9
	D = B
	E = f
	F = 29
i:
	m.StepsLeft = b - 1
	Fn2807(m, C, D, 0, F, E)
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
j:
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if am == 32 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8472878, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
d:
	ap = int64(*(*int32)(unsafe.Add(a, uint32(G))))
	al = m.G0
	h = al - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ap
	e = h + 8
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	p = aq - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	L = (int64(uint64(p)>>30) ^ p) * -4658895280553007687
	N = (int64(uint64(L)>>27) ^ L) * -7723592293110705685
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	q = ar - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = q
	O = (int64(uint64(q)>>30) ^ q) * -4658895280553007687
	P = (int64(uint64(O)>>27) ^ O) * -7723592293110705685
	as = *(*int64)(unsafe.Add(a, uint32(e)))
	r = as - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	Q = (int64(uint64(r)>>30) ^ r) * -4658895280553007687
	R = (int64(uint64(Q)>>27) ^ Q) * -7723592293110705685
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	s = at - 7046029254386353131
	*(*int64)(unsafe.Add(a, uint32(e))) = s
	S = (int64(uint64(s)>>30) ^ s) * -4658895280553007687
	T = (int64(uint64(S)>>27) ^ S) * -7723592293110705685
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(T)>>31) ^ T
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = int64(uint64(R)>>31) ^ R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(P)>>31) ^ P
	*(*int64)(unsafe.Add(a, uint32(d))) = int64(uint64(N)>>31) ^ N
	m.G0 = h + 16
	goto b
e:
	if g != 0 {
		goto j
	}
	G = c + 40
	goto d
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = ak
	goto e
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ag = Fn901(m, c, 32, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto l
	}
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if H|(I|(J|K)) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = J
	goto b
f:
	y = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		z = 0
		C = y
		D = k
		E = z
		F = z
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	g = A
	goto e
l:
	ai = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	Fn2776(m, ai, 8508147, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	l = g + 16
	i = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 4 {
		goto n
	}
	Y = 0
	o = l
	u = Y
	w = Y
	n = o
	j = u
	v = w
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 64 {
		goto p
	}
	au = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	u = j + 8
	w = au<<(uint(j)%64) + v
	n = o
	j = u
	v = w
	goto o
q:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(d))) = W
	goto b
n:
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	t = 0
	V = *(*int64)(unsafe.Add(a, uint32(c)+16))
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	X = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(base.B2i32(U == t) == 0)|base.B2i32(V != t)|base.B2i32(W|X != t) != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8422490, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	*(*int64)(unsafe.Add(a, uint32(c+i<<3))) = v
	l = l + 8
	i = i + 1
	goto m
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, A, b, n, B, C, D, E, F, o, G, f, p, H, I, d int32
	var J, q, K, L, g, r, s, t, h, i, j, k, l, N, u, O int32
	var P, v, Q, w, R, x, S, T, U, V, y, W int32
	var z, X, Y, Z, aa, ab, ac, ad, ae, af int64
	_, _, _ = B, C, D
	e = 0
	z = 0
	A = m.G0
	b = A - 96
	m.G0 = b
	n = 48
	base.MemoryCopy(m, b+n, int32(11247672), n)
	B = 11247720
	X = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, _consts[25])) = z
	C = 11247728
	Y = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, _consts[26])) = z
	D = 11247736
	E = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = e
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if F != 2 {
		goto d
	}
	p = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 10 {
		goto e
	}
	d = p
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 7 {
		goto g
	}
	q = l0 - -64
	m.StepsLeft = c - 1
	K = Fn2832(m, q, 11247672, 11247720, 0, b+8)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto i
	}
	r = 12
j:
	s = 2
	if g != 0 {
		goto k
	}
	t = 9
l:
	h = r
	i = s
	j = q
	k = g
	l = t
b:
	m.StepsLeft = c - 1
	Fn2807(m, l, i, k, h, j)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = 48
	base.MemoryCopy(m, int32(11247672), b+u, u)
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[27])) = O
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[26])) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[25])) = aa
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
h:
	m.StepsLeft = c - 1
	Fn2833(m, 11247720)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if Q == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	x = Fn4449(m, v)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4503(m, x, l2, l3)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	m.StepsLeft = c - 1
	Fn4337(m, b+8)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 48
	base.MemoryCopy(m, int32(11247672), b+y, y)
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[27])) = W
	ae = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[26])) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[25])) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
d:
	o = 2
	m.StepsLeft = c - 1
	Fn2806(m, o, o)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		f = 0
		h = f
		i = f
		j = f
		k = e
		l = 1
		goto b
	}
a:
	m.StepsLeft = c
	return
e:
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	d = I + 8
	goto f
g:
	h = 6
	i = 1
	j = d
	k = e
	l = 9
	goto b
i:
	r = 0
	goto j
k:
	t = s
	goto l
m:
	w = 48
	base.MemoryCopy(m, int32(11247672), b+w, w)
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[27])) = R
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[26])) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[25])) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn1019(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, c, J, o, K, h, L, N, p, O, P, i, Q, q, r int32
	var R, S, T, d, j, s, U, e, t, V, W, X, k, u, v, Y int32
	var Z, aa, w, ab, ac, x, ad, ae, f, l, g, y, af, ag, z, ah int32
	var ai, aj, A, ak, al, am, an, ao, ap, aq, B, ar, as, at, au, C int32
	var D, E, F, G, H, av int32
	var aw int64
	_, _ = ao, as
	n = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 3 {
		goto e
	}
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 4 {
		goto f
	}
	p = 1
	m.StepsLeft = b - 1
	O = Fn2822(m, h, c+12, p)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		C = h
		D = p
		goto c
	}
g:
	i = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto h
	}
	r = 2
	m.StepsLeft = b - 1
	R = Fn2822(m, i, c+8, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		C = i
		D = r
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = T
i:
	if 0 < d {
		goto j
	}
	if d == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	H = 0
	m.StepsLeft = b - 1
	Fn2807(m, G, F, H, H, E)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
e:
	o = 3
	m.StepsLeft = b - 1
	Fn2806(m, o, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		E = n
		F = n
		G = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	E = C
	F = D
	G = 9
	goto d
f:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	d = q
	goto i
l:
	m.StepsLeft = b - 1
	z = Fn4431(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	m.StepsLeft = b - 1
	Fn4435(m, z)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if aj != 0 {
		goto m
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ao = Fn4464(m, am, an, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if B == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	as = Fn4466(m, ar, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au + 1
	goto o
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -2147483648-d < j {
		goto p
	}
	e = l0 + 80
	if uint32(d) <= uint32(j) {
		goto l
	}
	m.StepsLeft = b - 1
	t = Fn4431(m, d+j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	Fn4434(m, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = k + u
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(Z)+36)) = v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if aa != 0 {
		goto q
	}
	x = u
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	f = ae
	l = x
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto t
	}
	g = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y - 1
	if y == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = af
	*(*int64)(unsafe.Add(a, uint32(g))) = aw
	g = g + 16
	goto u
p:
	s = 0
	m.StepsLeft = b - 1
	Fn4551(m, s, 8507751, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + k
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = ac
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	f = f + 16
	l = l - 1
	goto s
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak + al
	goto n
}
func Fn1044(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aD, c, V, aE, W, aF, X, aG, Y, Z, aa, ab, aH, aI, aJ int32
	var C, aK, aL, aM, j, D, E, ac, aN, k, ad, l, r, aO, aP, aQ int32
	var ae, aR, af, aS, ag, ah, s, aT, aU, n, aV, aW, aX, aY, aZ, e int32
	var d, F, G, a0, t, ai, o, a1, H, I, aj, ak, f, u, a2, a3 int32
	var al, g, v, a4, a5, a6, am, a7, an, a8, ao, ap, w, a9, ba, J int32
	var aq, bb, bc, K, L, bd, ar, N, as, x, y, be, at, bf, bg, au int32
	var O, av, P, aw, z, ax, p, Q, R, bh, A, ay, q, bi, S, T int32
	var az, aA, h, B, bj, bk, aB, i, bl, bm, bn, bo, bp, bq, aC, br int32
	_, _, _, _ = aX, bb, bm, bo
	U = 0
	aD = m.G0
	c = aD - 32
	m.G0 = c
	V = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aE != V {
		goto o
	}
	X = l0 + 48
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG == 7 {
		goto p
	}
	Y = 9
	Z = 1
	aa = X
	ab = 6
q:
	m.StepsLeft = b - 1
	Fn2807(m, Y, Z, 0, ab, aa)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	aI = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI
	C = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(C)+20))
	j = aL
	D = aM
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto r
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if E == 0 {
		goto b
	}
	if E == 10 {
		goto t
	}
	k = j
	ad = E
u:
	switch ad&255 - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn5906(m, aC, 2, 8506084, aC)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
b:
	j = j + (aK<<1&8 ^ 24)
	D = D - 1
	goto s
o:
	W = 1
	m.StepsLeft = b - 1
	Fn2806(m, W, W)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		Y = V
		Z = U
		aa = U
		ab = 0
		goto q
	}
a:
	m.StepsLeft = b
	return
w:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < F {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F <= 47 {
		goto x
	}
y:
	t = d + 16
	ai = c + 8
	o = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = base.B2i32(a1 == 45)
	I = int32(*(*int8)(unsafe.Add(a, uint32(t+H))))
	if base.B2i32(I == 48)&base.B2i32(2 <= uint32(G)) != 0 {
		g = o
		goto c
	}
	aj = G - H
	ak = 10
	if base.B2i32(ak < aj)|base.B2i32(aj == ak)&base.B2i32(51 <= I) != 0 {
		g = o
		goto c
	}
	f = I - 48
	u = H + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	if G == u {
		goto A
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	al = (a3 - 48) & 255
	if 9 < uint32(al) {
		g = o
		goto c
	}
	f = f*10 + al
	u = u + 1
	goto z
v:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aO&4 != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = af + (aS|r)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto g
	}
	s = ah + af
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if r == aT {
		goto D
	}
E:
	ag = s + 12
	goto C
t:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	k = ac + 8
	ad = aN
	goto u
F:
	if n == 0 {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
	goto b
h:
	goto F
g:
	n = 0
	goto h
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aP) <= uint32(r) {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = aQ + r<<4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aR != 0 {
		n = ae
		goto h
	}
	goto g
D:
	aU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aU == 0 {
		n = s
		goto h
	}
	goto E
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	aX = Fn4467(m, aV, aW, c+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
k:
	if z == 0 {
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bq + 1
	goto b
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq == 0 {
		goto I
	}
	K = aq
J:
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L+(bd|K)<<2)))
	if ar == -1 {
		goto l
	}
	N = ar + L
	as = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if as == d {
		P = N
		goto m
	}
	x = N
	y = as
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(be != K) != 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if at != bf {
		goto n
	}
	m.StepsLeft = b - 1
	bg = Fn6131(m, y+16, d+16, at)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		P = x
		goto m
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if au == -1 {
		goto l
	}
	O = au + L
	av = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if av != d {
		x = O
		y = av
		goto K
	}
	P = O
m:
	aw = P
L:
	z = aw
	goto k
x:
	if F != 45 {
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((a0-58)&255) < 246 {
		goto e
	}
	goto y
M:
	if g == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a4&4 != 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = an + (a8|v)<<2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto i
	}
	w = ap + an
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if v == a9 {
		goto P
	}
Q:
	ao = w + 12
	goto O
c:
	goto M
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a2 == 45 {
		goto R
	}
	if f < 0 {
		g = o
		goto c
	}
S:
	g = 1
	goto c
R:
	if f-1 < 0 {
		g = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0 - f
	goto S
T:
	z = J
	goto k
j:
	goto T
i:
	J = 0
	goto j
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(a5) <= uint32(v) {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = a6 + v<<4
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if a7 != 0 {
		J = am
		goto j
	}
	goto i
P:
	ba = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ba == 0 {
		J = w
		goto j
	}
	goto Q
I:
	m.StepsLeft = b - 1
	bb = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = bc
	goto J
l:
	aw = 0
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if 57 < Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if Q <= 47 {
		goto U
	}
V:
	A = p + 16
	ay = c + 28
	q = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	S = base.B2i32(bi == 45)
	T = int32(*(*int8)(unsafe.Add(a, uint32(A+S))))
	if base.B2i32(T == 48)&base.B2i32(2 <= uint32(R)) != 0 {
		i = q
		goto d
	}
	az = R - S
	aA = 10
	if base.B2i32(aA < az)|base.B2i32(az == aA)&base.B2i32(51 <= T) != 0 {
		i = q
		goto d
	}
	h = T - 48
	B = S + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = h
	if R == B {
		goto X
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A+B))))
	aB = (bk - 48) & 255
	if 9 < uint32(aB) {
		i = q
		goto d
	}
	h = h*10 + aB
	B = B + 1
	goto W
f:
	m.StepsLeft = b - 1
	bo = Fn4453(m, ax, p, c+8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
U:
	if Q != 45 {
		goto f
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if uint32((bh-58)&255) < 246 {
		goto f
	}
	goto V
Y:
	if i == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bm = Fn4467(m, ax, bl, c+8)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
d:
	goto Y
X:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bj == 45 {
		goto Z
	}
	if h < 0 {
		i = q
		goto d
	}
aa:
	i = 1
	goto d
Z:
	if h-1 < 0 {
		i = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0 - h
	goto aa
}
func Fn1098(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, c, s, F, t, u, G, v, H, I, h, w, x, y, i int32
	var j, k, l, n, J, K, o, L, z, N, f, O, P, Q, R, g int32
	var p, A, S, T, U, V, W, X, B, d, C, Y, Z, q, r, aa int32
	var D, ab int32
	var ac, ad, ae int64
	_ = V
	e = 0
	E = m.G0
	c = E - 112
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	if s&-2 != 2 {
		goto f
	}
	u = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 7 {
		goto g
	}
	v = l0 - -64
	m.StepsLeft = b - 1
	H = Fn2832(m, v, c+32, c+12, 0, c+80)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if h != 0 {
		goto i
	}
	w = 12
j:
	x = 2
	if h != 0 {
		goto k
	}
	y = 9
l:
	i = w
	j = v
	k = x
	l = h
	n = y
d:
	m.StepsLeft = b - 1
	Fn2807(m, n, k, l, i, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn2833(m, c+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if s != 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if O == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 80
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g = Q
	p = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto c
	}
	A = g + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = T
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ad
	m.StepsLeft = b - 1
	V = Fn4109(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+80)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B == 0 {
		goto o
	}
	if B != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C - 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if D&65280 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ab + 1
b:
	g = g + (P<<1&8 ^ 24)
	p = p - 1
	goto n
f:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		t = 0
		i = t
		j = e
		k = t
		l = e
		n = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	i = 6
	j = u
	k = 1
	l = e
	n = 9
	goto d
i:
	w = 0
	goto j
k:
	y = x
	goto l
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if z&65280 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
p:
	ae = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	m.StepsLeft = b - 1
	Fn4605(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1109(m *base.Module, l0 int32, l1 int32) {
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
	J = 9
	K = 6
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 7 {
		goto k
	}
	L = l0 - -64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae == 7 {
		goto l
	}
	u = K
	v = J
	w = L
	x = 2
g:
	m.StepsLeft = b - 1
	Fn2807(m, v, x, 0, u, w)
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
	ai = Fn4431(m, y)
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
	Fn2806(m, I, I)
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
	u = K
	v = J
	w = l0 + 48
	x = 1
	goto g
m:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8414053, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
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
	P = Fn4361(m, d)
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
	as = Fn4467(m, aq, ar, r)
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
	Fn4610(m, e)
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
	aD = Fn4453(m, Q, f, r)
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
	aB = Fn4467(m, Q, aA, r)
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
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, c, s, ah, t, ai, aj, H, ak, al, u, am, an, I, ao int32
	var ap, v, w, aq, ar, J, as, at, x, au, av, K, L, N, aw, ax int32
	var i, O, j, k, P, Q, R, y, z, l, n, S, T, U, o, A int32
	var V, W, e, ay, B, p, C, D, az, f, g, X, aA, aB, q, h int32
	var Y, aC, aD, aE, Z, r, aF, aa, ab, E, F, G, ac, ad, ae, af int32
	var aG int32
	d = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-5) <= 4294967292 {
		goto j
	}
	t = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 6 {
		goto k
	}
	H = 1
	m.StepsLeft = b - 1
	ak = Fn2829(m, t, c+12, H)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		aa = t
		ab = H
		goto e
	}
l:
	u = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if am == 6 {
		goto m
	}
	I = 2
	m.StepsLeft = b - 1
	ao = Fn2829(m, u, c+8, I)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		aa = u
		ab = I
		goto e
	}
n:
	v = 1
	if s == 2 {
		i = v
		goto b
	}
	w = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 4 {
		goto o
	}
	J = 3
	m.StepsLeft = b - 1
	as = Fn2822(m, w, c+4, J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto f
	}
	E = w
	F = J
	G = 0
g:
	ac = E
	ad = F
	ae = G
	af = 9
p:
	m.StepsLeft = b - 1
	Fn2807(m, af, ad, 0, ae, ac)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		ac = d
		ad = d
		ae = d
		af = 1
		goto p
	}
a:
	m.StepsLeft = b
	return
e:
	E = aa
	F = ab
	G = 4
	goto g
k:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	goto l
m:
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	goto n
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k < 0 {
		goto q
	}
	if uint32(k) <= uint32(j) {
		z = k
		goto r
	}
	y = j
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	z = y
r:
	l = j - z
	if i != 0 {
		o = l
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < 0 {
		goto t
	}
	if uint32(n) <= uint32(l) {
		A = n
		goto u
	}
	o = l
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	A = o
u:
	if A == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = 16
	e = V + W
	ay = *(*int32)(unsafe.Add(a, uint32(V)+12))
	B = e + ay
	p = z + O + W
	C = p + A
	if l2 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aF = Fn1186(m, p, e, C, B, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	goto d
f:
	if s != 4 {
		i = v
		goto b
	}
	x = l0 + 96
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch au - 1 {
	case 0:
		K = 0
		L = v
		goto i
	default:
	case 3:
		goto x
	}
	N = 4
	m.StepsLeft = b - 1
	aw = Fn2822(m, x, c, N)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		E = x
		F = N
		G = 1
		goto g
	}
	i = 0
	goto b
o:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ar
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	i = L
	goto b
x:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	K = av
	L = 0
	goto i
q:
	P = k + j
	Q = 0
	if Q < P {
		goto y
	}
	R = Q
z:
	y = R
	goto s
y:
	R = P
	goto z
t:
	S = n + l
	T = 0
	if T < S {
		goto A
	}
	U = T
B:
	o = U
	goto h
A:
	U = S
	goto B
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto d
w:
	D = 1
	az = m.G0
	f = az - 256
	m.G0 = f
	if B-e == D {
		goto C
	}
	base.MemoryFill(m, f, int32(0), int32(256))
	q = e
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) <= uint32(q) {
		goto E
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(f+aE))) = uint8(Z)
	q = q + Z
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto d
c:
	m.G0 = f + 256
	goto F
C:
	g = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = p + g
	if uint32(C) <= uint32(X) {
		r = g
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D == base.B2i32(aA != aB) {
		r = g
		goto c
	}
	g = g + 1
	goto G
E:
	h = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = p + h
	if uint32(C) <= uint32(Y) {
		r = h
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+aC))))
	if aD != D {
		r = h
		goto c
	}
	h = h + 1
	goto H
}
func Fn1164(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, g, O, r, P, Q, R, v, w, x, S, T, U, k, d int32
	var s, l, y, t, n, z, o, A, B, C, D, E, V, e, u, h int32
	var p, F, G, H, q, f, W, X, I, Y, i, Z, J, aa, j, ab int32
	var K, L, ac int32
	N = m.G0
	c = N - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O == 6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	if r&65280 != 0 {
		goto i
	}
	v = r
j:
	if v&255 == 6 {
		goto k
	}
	x = c + 16
	m.StepsLeft = b - 1
	S = Fn2830(m, x, c+12, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = x
	d = U
c:
	s = d + 16
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = s + l
	t = s
	n = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == l {
		goto n
	}
	z = n + s
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 32 < uint32(o) {
		e = z
		goto d
	}
	if o&59 == 9 {
		goto e
	}
	A = 0
	B = o - 10
	if int32(1)<<(uint(B)%32)&4194307 != 0 {
		goto o
	}
	C = A
p:
	if base.B2i32(o == A)|C != 0 {
		goto e
	}
	e = t
d:
	u = y
	h = d + l + 15
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == h+1 {
		goto r
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 32 < uint32(p) {
		q = u
		goto f
	}
	if p&59 == 9 {
		goto g
	}
	F = 0
	G = p - 10
	if int32(1)<<(uint(G)%32)&4194307 != 0 {
		goto s
	}
	H = F
t:
	if base.B2i32(p == F)|H != 0 {
		goto g
	}
	q = h + 1
f:
	f = q - e
	if l != f {
		goto u
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		j = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	j = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ab&64 != 0 {
		goto v
	}
	K = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	if k != c+16 {
		goto x
	}
	L = k
y:
	m.StepsLeft = b - 1
	Fn4337(m, L)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
x:
	m.G0 = c + 32
	m.StepsLeft = b
	return
l:
	E = c + 16
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	L = E
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	k = l1
	d = g
	goto c
i:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	v = R
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	k = c + 16
	d = w
	goto c
a:
	m.StepsLeft = b
	return
n:
	e = y
	goto d
e:
	D = 1
	t = t + D
	n = n + D
	goto m
o:
	C = base.B2i32(uint32(B) <= 22)
	goto p
u:
	if e == q {
		goto z
	}
	m.StepsLeft = b - 1
	i = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	J = i + 16
	if f != 0 {
		goto A
	}
B:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(f+J))) = uint8(aa)
	j = i
	goto b
g:
	I = 1
	u = u - I
	h = h - I
	goto q
r:
	q = e
	goto f
s:
	H = base.B2i32(uint32(G) <= 22)
	goto t
z:
	Y = *(*int32)(unsafe.Add(a, _consts[29]))
	j = Y
	goto b
A:
	base.MemoryCopy(m, J, e, f)
	goto B
v:
	K = 6
	goto w
}
func Fn1178(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, q, N, r, O, s, k, P, t, u, Q, R, v, w, x int32
	var y, S, T, i, U, V, l, z, f, W, n, X, j, e, Y, A int32
	var Z, c, aa, B, ab, ac, ad, o, C, D, g, E, F, G, ae, af int32
	var ag, ah, ai, H, I, J, h, aj, K, ak, p, al, am int32
	L = m.G0
	d = L - 32
	m.G0 = d
	q = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != q {
		goto h
	}
	k = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 6 {
		goto i
	}
	u = 1
	m.StepsLeft = b - 1
	Q = Fn2829(m, k, d+28, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto j
	}
	v = u
	w = k
	x = 9
	y = 4
k:
	m.StepsLeft = b - 1
	Fn2807(m, x, v, 0, y, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U == 0 {
		goto l
	}
	l = i + 16
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = base.B2i32(uint32(l+z) <= uint32(f))
	if uint32(l+z) <= uint32(f) {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32((n-123)&255) < 181)|base.B2i32(uint32(n-58) < 7) != 0 {
		goto d
	}
	if 5 < uint32(n-91) {
		f = f + 1
		goto m
	}
d:
	if W == 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if Y != 48 {
		goto e
	}
	A = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j + A
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8490795, d+A)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
j:
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = T
	goto c
h:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		s = 0
		v = s
		w = 0
		x = q
		y = s
		goto k
	}
a:
	m.StepsLeft = b
	return
i:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	i = t
	goto c
l:
	m.StepsLeft = b - 1
	Fn2813(m, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8417170, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	B = c + 16
	if e != 0 {
		goto o
	}
p:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	o = ad
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = c + o
	D = C + 15
	g = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if g == 48 {
		goto r
	}
	if base.B2i32(g != 97)&base.B2i32(g != 65) != 0 {
		goto s
	}
	E = g + 25
t:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	F = o - 1
	if F != 0 {
		o = F
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != 1 {
		I = G
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 16
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8490795, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
o:
	base.MemoryCopy(m, B, j+16, e)
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
f:
	J = I - 1
	m.StepsLeft = b - 1
	h = Fn4609(m, J&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	K = h + 16
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ak - 1
	if p != 0 {
		goto u
	}
v:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(K+p))) = uint8(al)
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
s:
	ah = g - 1
	*(*uint8)(unsafe.Add(a, uint32(C+15))) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ai != 48 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(H) <= 1 {
		goto g
	}
	I = H
	goto f
r:
	E = 57
	goto t
u:
	base.MemoryCopy(m, K, c+17, p)
	goto v
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bm, c, E, bn, ab, bo, bp, bq, aB, br, aC, aD, F, bs, bt, bu int32
	var ac, w, bv, ad, bw, bx, by, aE, aF, aG, bz, bA, bB, ae, x, aH int32
	var y, o, g, e, d, p, G, bC, H, af, I, bD, J, ag, K, bE int32
	var aI, L, ah, N, bF, aJ, i, j, z, aK, bG, O, ai, bH, aL, aM int32
	var aN, aO, aj, aP, ak, q, r, P, aQ, bI, aR, aS, aT, al, aU, aV int32
	var aW, aX, bJ, f, s, h, Q, bK, aY, R, am, S, bL, aZ, T, an int32
	var U, bM, ao, V, ap, W, bN, a0, a1, k, l, A, a2, bO, X, aq int32
	var bP, a3, a4, a5, a6, ar, a7, as, t, u, Y, a8, bQ, a9, ba, v int32
	var bR, at, au, av, bb, bc, bd, aw, be, ax, bS, B, Z, aa, ay, bT int32
	var bf, bg, n, C, bU, bV, bW, bX, bh, bi, bY, D, bj, az, bk, bl int32
	var bZ, aA, b0 int32
	bm = m.G0
	c = bm - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bn != 6 {
		goto r
	}
	aC = l1
	aD = E
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	ac = aC
t:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bv == 6 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bw
	if ad&65280 != 0 {
		goto v
	}
	aE = ad
w:
	if aE&255 == 6 {
		goto x
	}
	aG = c + 16
	m.StepsLeft = b - 1
	bz = Fn2830(m, aG, c+8, 2)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = aG
	x = bB
i:
	aH = 16
	y = x + aH
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = o + aH
	e = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = *(*int32)(unsafe.Add(a, uint32(x)+12))
	switch d {
	case 0:
		D = g
		goto b
	case 1:
		goto z
	default:
	}
	if uint32(e) < uint32(d) {
		goto g
	}
	al = g + e
	if base.B2i32(1023 < uint32(e))&base.B2i32(9 <= uint32(d)) == 0 {
		goto A
	}
	bS = m.G0
	B = bS - 1024
	m.G0 = B
	if uint32(al-g) <= uint32(d-1) {
		goto h
	}
	Z = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z+B))) = d + 1
	Z = Z + 4
	goto B
j:
	if c+16 == aA {
		goto D
	}
k:
	m.G0 = c + 48
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn4337(m, bk)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aA = bl
	goto j
E:
	F = c + 32
	m.StepsLeft = b - 1
	bs = Fn2830(m, F, c+12, 1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		ac = F
		goto t
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bk = F
	bl = l2
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bo
	if ab&65280 != 0 {
		goto F
	}
	aB = ab
G:
	if aB&255 != 6 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = c + 32
	aD = br
	goto s
F:
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bp + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	aB = bq
	goto G
a:
	m.StepsLeft = b
	return
m:
	if ac != c+32 {
		aA = az
		goto j
	}
	bk = ac
	bl = az
	goto l
b:
	if D != 0 {
		goto H
	}
	bj = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bj
	az = ae
	goto m
g:
	D = 0
	goto b
y:
	bi = c + 16
	m.StepsLeft = b - 1
	Fn2808(m, 2, 4, bi)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	az = bi
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	ae = l2
	x = w
	goto i
v:
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aE = by
	goto w
x:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	ae = c + 16
	x = aF
	goto i
z:
	p = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	G = 0
	if base.B2i32(g&3 == G)|base.B2i32(e == G) == G {
		goto J
	}
	i = g
	j = e
	z = base.B2i32(e != G)
e:
	if z == 0 {
		goto n
	}
	aK = p & 255
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(aK == bG)|base.B2i32(uint32(j) < 4) == 0 {
		goto K
	}
	aP = i
	ak = j
L:
	if ak == 0 {
		goto n
	}
	q = aP
	r = ak
c:
	P = q
	aQ = r
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if p&255 == bI {
		goto N
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		P = P + aR
		aQ = aS
		goto M
	}
n:
	aT = 0
O:
	D = aT
	goto b
J:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bC == p&255 {
		goto P
	}
	H = e - 1
	af = 0
	I = o + 17
	if base.B2i32(I&3 == af)|base.B2i32(H == af) != 0 {
		i = I
		j = H
		z = base.B2i32(H != af)
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bD == p&255 {
		q = I
		r = H
		goto c
	}
	J = e - 2
	ag = 0
	K = o + 18
	if base.B2i32(K&3 == ag)|base.B2i32(J == ag) != 0 {
		i = K
		j = J
		z = base.B2i32(J != ag)
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bE == p&255 {
		q = K
		r = J
		goto c
	}
	aI = 3
	L = e - aI
	ah = 0
	N = o + 19
	if base.B2i32(N&aI == ah)|base.B2i32(L == ah) != 0 {
		i = N
		j = L
		z = base.B2i32(L != ah)
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bF == p&255 {
		q = N
		r = L
		goto c
	}
	aJ = e - 4
	i = o + 20
	j = aJ
	z = base.B2i32(aJ != 0)
	goto e
P:
	q = g
	r = e
	goto c
K:
	O = i
	ai = j
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	aL = bH ^ aK*16843009
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		q = O
		r = ai
		goto c
	}
	aN = 4
	aO = O + aN
	aj = ai - aN
	if 3 < uint32(aj) {
		O = aO
		ai = aj
		goto Q
	}
	aP = aO
	ak = aj
	goto L
N:
	aT = P
	goto O
A:
	aU = d - 2
	aV = al - d
	aW = 1
	aX = d - aW
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+aX))))
	f = g
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aV) < uint32(f) {
		goto g
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	h = aV + aW - f
	Q = 0
	if base.B2i32(f&3 == Q)|base.B2i32(h == Q) == Q {
		goto S
	}
	k = f
	l = h
	A = base.B2i32(h != Q)
f:
	if A == 0 {
		goto o
	}
	a2 = s & 255
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(a2 == bO)|base.B2i32(uint32(l) < 4) == 0 {
		goto T
	}
	a7 = k
	as = l
U:
	if as == 0 {
		goto o
	}
	t = a7
	u = as
d:
	Y = t
	a8 = u
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if s&255 == bQ {
		goto W
	}
	a9 = 1
	ba = a8 - a9
	if ba != 0 {
		Y = Y + a9
		a8 = ba
		goto V
	}
o:
	v = 0
X:
	if v == 0 {
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(v+aX))))
	if bR == bJ {
		goto Y
	}
Z:
	f = v + 1
	goto R
S:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bK == s&255 {
		goto aa
	}
	aY = 1
	R = h - aY
	am = 0
	S = f + aY
	if base.B2i32(S&3 == am)|base.B2i32(R == am) != 0 {
		k = S
		l = R
		A = base.B2i32(R != am)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bL == s&255 {
		t = S
		u = R
		goto d
	}
	aZ = 2
	T = h - aZ
	an = 0
	U = f + aZ
	if base.B2i32(U&3 == an)|base.B2i32(T == an) != 0 {
		k = U
		l = T
		A = base.B2i32(T != an)
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bM == s&255 {
		t = U
		u = T
		goto d
	}
	ao = 3
	V = h - ao
	ap = 0
	W = f + ao
	if base.B2i32(W&ao == ap)|base.B2i32(V == ap) != 0 {
		k = W
		l = V
		A = base.B2i32(V != ap)
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bN == s&255 {
		t = W
		u = V
		goto d
	}
	a0 = 4
	a1 = h - a0
	k = f + a0
	l = a1
	A = base.B2i32(a1 != 0)
	goto f
aa:
	t = f
	u = h
	goto d
T:
	X = k
	aq = l
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(X)))
	a3 = bP ^ a2*16843009
	a4 = -2139062144
	if (16843008-a3|a3)&a4 != a4 {
		t = X
		u = aq
		goto d
	}
	a5 = 4
	a6 = X + a5
	ar = aq - a5
	if 3 < uint32(ar) {
		X = a6
		aq = ar
		goto ab
	}
	a7 = a6
	as = ar
	goto U
W:
	v = Y
	goto X
Y:
	at = 0
	if aU == at {
		ax = at
		goto p
	}
	au = x + 17
	av = v + 1
	bb = aU
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bc == bd {
		goto ad
	}
	ax = bc - bd
p:
	if ax == 0 {
		D = v
		goto b
	}
	goto Z
ad:
	aw = 1
	be = bb - aw
	if be != 0 {
		au = au + aw
		av = av + aw
		bb = be
		goto ac
	}
	ax = at
	goto p
ae:
	D = bh
	goto b
q:
	m.G0 = B + 1024
	goto ae
h:
	bh = 0
	goto q
C:
	aa = d
	ay = y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa != 0 {
		goto ag
	}
	bg = al - d
	n = g
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bg) < uint32(n) {
		goto h
	}
	C = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == C {
		bh = n
		goto q
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(y+C))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
	if bU == bV {
		C = C + 1
		goto ai
	}
	if n == bg {
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	bX = *(*int32)(unsafe.Add(a, uint32(B+bW<<2)))
	n = n + bX
	goto ah
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(B+bT<<2))) = aa
	bf = 1
	aa = aa - bf
	ay = ay + bf
	goto af
H:
	bj = 3
	goto I
D:
	m.StepsLeft = b - 1
	Fn4337(m, aA)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1217(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn4609(m, l1&-8+24)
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
	l = int32(*(*int8)(unsafe.Add(a, _consts[30])))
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
	e = Fn4613(m, v, 11, l1&-8+24)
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
	q = int32(*(*int8)(unsafe.Add(a, _consts[30])))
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
	z = Fn4611(m, e, y&-8+24)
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
	base.MemoryCopy(m, aV, int32(8564914), aW)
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
	t = Fn4609(m, y&-8+24)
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
	u = Fn4609(m, 32)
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
	base.MemoryCopy(m, u+16, int32(8564914), a2)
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
	ar = 9196284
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
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn4609(m, k&-8+24)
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
	f = Fn4609(m, q&-8+24)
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
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, P, l, Q, R, S, x, T, y, z, j, U, V, W int32
	var n, X, o, Y, p, Z, aa, A, e, ab, ac, ad, q, ae, k, af int32
	var r, ag, s, ah, ai, B, f, aj, ak, al, t, am, u, C, an, ao int32
	var D, E, F, G, H, I, J, ap, aq, K, g, h, L, N, O, ar int32
	var v, w, as, at int32
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P != 6 {
		goto h
	}
	y = l1
	z = i
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	n = y
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X == 6 {
		q = l2
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	if o&65280 != 0 {
		goto k
	}
	A = o
l:
	e = d + -32
	if A&255 == 6 {
		q = e
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn2830(m, e, d+-56, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		k = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn2808(m, 2, 4, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = e
	h = l3
b:
	if n != d+-16 {
		v = g
		w = h
		goto m
	}
	L = n
	N = g
	O = h
n:
	m.StepsLeft = b - 1
	Fn4337(m, L)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	v = N
	w = O
m:
	if d+-32 == v {
		goto o
	}
p:
	if d+-48 == w {
		goto q
	}
e:
	m.G0 = c - -64
	m.StepsLeft = b
	return
r:
	j = d + -16
	m.StepsLeft = b - 1
	U = Fn2830(m, j, d+-52, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		n = j
		goto j
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, j)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	L = j
	N = l2
	O = l3
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Q
	if l&65280 != 0 {
		goto s
	}
	x = l
t:
	if x&255 != 6 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	y = d + -16
	z = T
	goto i
s:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	x = S
	goto t
a:
	m.StepsLeft = b
	return
d:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if af == 6 {
		t = l3
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	if r&65280 != 0 {
		goto u
	}
	B = r
v:
	f = d + -48
	if B&255 == 6 {
		t = f
		goto f
	}
	m.StepsLeft = b - 1
	aj = Fn2830(m, f, d+-60, 3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		u = f
		goto g
	}
	m.StepsLeft = b - 1
	Fn2808(m, 3, 4, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	g = k
	h = f
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	k = q
	goto d
k:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	A = aa
	goto l
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if an == 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(D)+12))
	H = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(G) < uint32(H) {
		goto x
	}
	I = H
y:
	m.StepsLeft = b - 1
	J = Fn1220(m, C, D+E, F+E, I)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	aq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aq&64 != 0 {
		goto z
	}
	K = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	g = k
	h = u
	goto b
f:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	u = t
	goto g
u:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	B = ai
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	g = k
	h = u
	goto b
x:
	I = G
	goto y
z:
	K = 6
	goto A
o:
	m.StepsLeft = b - 1
	Fn4337(m, v)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn4337(m, w)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1249(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, I, d, q, r, J, j, K, L, s, N, O, k, P, t, u int32
	var Q, R, v, w, x, y, z, A, B, S, T, l, U, C, V, n int32
	var o, W, D, X, p, Y, Z, E, f, g, c, F, aa, ab, G, ac int32
	var ad, ae, af, ag, e, h, ah, H, ai int32
	i = 0
	I = m.G0
	d = I - 1312
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto h
	}
	j = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto i
	}
	s = 1
	m.StepsLeft = b - 1
	N = Fn2829(m, j, d+1308, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	v = j
	w = s
	x = 4
j:
	y = 9
	z = x
	A = v
	B = w
k:
	m.StepsLeft = b - 1
	Fn2807(m, y, B, 0, z, A)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	m.G0 = d + 1312
	m.StepsLeft = b
	return
e:
	if 5 <= uint32(l) {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+1308))
	base.MemoryFill(m, d+272, int32(0), int32(1024))
	V = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = V
	o = C + 16
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto n
	}
	if l <= 2 {
		goto o
	}
p:
	E = 0
	f = E
	g = d + 272
	c = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if f == 256 {
		goto r
	}
	switch F {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
		e = c
	}
b:
	f = f + 1
	g = g + 4
	c = e
	goto q
f:
	T = *(*int32)(unsafe.Add(a, uint32(d)+268))
	l = T
	goto e
h:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		y = r
		z = 0
		A = i
		B = i
		goto k
	}
a:
	m.StepsLeft = b
	return
d:
	if q == 1 {
		goto f
	}
	k = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto x
	}
	u = 2
	m.StepsLeft = b - 1
	Q = Fn2822(m, k, d+268, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto f
	}
	v = k
	w = u
	x = 0
	goto j
i:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+1308)) = L
	goto d
x:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = t
	l = t
	goto e
l:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8560835, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = d + 272 + W<<2
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = X + p
	n = n - p
	o = o + p
	goto m
o:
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
	goto p
r:
	if 1 < uint32(F-3) {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	H = h + 16
	if c != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(H+c))) = uint8(ai)
	goto c
g:
	*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(f)
	e = c + 1
	goto b
w:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag != 0 {
		e = c
		goto b
	}
	goto g
v:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if af == 0 {
		e = c
		goto b
	}
	goto g
u:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if ad != 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn2857(m, l1, f, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = c
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G == 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn2857(m, l1, f, G)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = c
	goto b
s:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn2857(m, l1, f, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = c
	goto b
y:
	base.MemoryCopy(m, H, d, c)
	goto z
}
func Fn1253(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, c, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, d, aq, ar, as, at, au, av, y, e, aw, l, ax int32
	var n, ay, z, o, az, s, f, A, B, C, D, t, E, F, G, u int32
	var H, I, aA, h, J, i, aB, aC, K, aD, p, aE, q, aF, L, r int32
	var aG, v, g, N, O, P, Q, w, R, S, T, x, U, V, aH, j int32
	var W, k, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	_, _ = a1, a4
	X = m.G0
	c = X - 32
	m.G0 = c
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Y != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	aa = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = aa
	m.StepsLeft = a - 1
	ac = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = ac
	m.StepsLeft = a - 1
	ae = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = ae
	ag = int32(*(*int8)(unsafe.Add(b, _consts[31])))
	ah = int32(*(*int8)(unsafe.Add(b, _consts[32])))
	ai = int32(*(*int8)(unsafe.Add(b, _consts[33])))
	aj = int32(*(*int8)(unsafe.Add(b, _consts[34])))
	ak = int32(*(*int8)(unsafe.Add(b, _consts[35])))
	al = int32(*(*int8)(unsafe.Add(b, _consts[36])))
	am = int32(*(*int8)(unsafe.Add(b, _consts[37])))
	an = int32(*(*int8)(unsafe.Add(b, _consts[38])))
	ao = *(*int32)(unsafe.Add(b, _consts[39]))
	ap = *(*int32)(unsafe.Add(b, _consts[40]))
	d = *(*int32)(unsafe.Add(b, _consts[41]))
	aq = *(*int32)(unsafe.Add(b, _consts[42]))
	ar = *(*int32)(unsafe.Add(b, _consts[43]))
	as = *(*int32)(unsafe.Add(b, _consts[44]))
	at = *(*int32)(unsafe.Add(b, _consts[45]))
	au = *(*int32)(unsafe.Add(b, _consts[46]))
	av = *(*int32)(unsafe.Add(b, _consts[47]))
	y = 0
	e = *(*int32)(unsafe.Add(b, _consts[48]))
	if e&3 == y {
		f = e
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aw == 0 {
		goto g
	}
	l = e + 1
	if l&3 == 0 {
		f = l
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ax == 0 {
		h = l
		goto c
	}
	n = e + 2
	if n&3 == 0 {
		f = n
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ay == 0 {
		h = n
		goto c
	}
	z = 3
	o = e + z
	if o&z == 0 {
		f = o
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if az == 0 {
		h = o
		goto c
	}
	s = e + 4
	if s&3 != 0 {
		h = s
		goto c
	}
	f = s
b:
	A = f - 5
	B = f - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	t = B + C
	E = *(*int32)(unsafe.Add(b, uint32(t)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = t
		goto h
	}
	G = D
	u = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aA != 0 {
		G = I
		u = u + H
		goto i
	}
	h = I
c:
	J = h - e
j:
	i = y
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != J {
		goto l
	}
	K = 0
	if d&3 == K {
		g = d
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aD == 0 {
		goto m
	}
	p = d + 1
	if p&3 == 0 {
		g = p
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aE == 0 {
		j = p
		goto e
	}
	q = d + 2
	if q&3 == 0 {
		g = q
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aF == 0 {
		j = q
		goto e
	}
	L = 3
	r = d + L
	if r&L == 0 {
		g = r
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aG == 0 {
		j = r
		goto e
	}
	v = d + 4
	if v&3 != 0 {
		j = v
		goto e
	}
	g = v
d:
	N = g - 5
	O = g - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	w = O + P
	R = *(*int32)(unsafe.Add(b, uint32(w)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = w
		goto n
	}
	T = Q
	x = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aH != 0 {
		T = V
		x = x + U
		goto o
	}
	j = V
e:
	W = j - d
p:
	k = K
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != W {
		goto r
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8402880, 13, av)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8447562, 13, au)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8463483, 15, at)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8463467, 15, as)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8402876, 17, ar)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8447558, 17, aq)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8456809, 13, ap)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2854(m, l1, 8456823, 13, ao)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8414469, 15, an)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8414473, 11, am)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8424862, 13, al)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8495113, 14, ak)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8424876, 13, aj)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8495128, 14, ai)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8450101, 11, ah)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2849(m, l1, 8450113, 11, ag)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	a1 = Fn4459(m, a0, 8473101, 8, c+16)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	a4 = Fn4459(m, a3, 8473097, 12, c)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
s:
	m.G0 = c + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto s
	}
a:
	m.StepsLeft = a
	return
g:
	J = 0
	goto j
l:
	aB = int32(*(*int8)(unsafe.Add(b, uint32(i+e))))
	m.StepsLeft = a - 1
	Fn2857(m, c+16, i, aB)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = i + 1
	goto k
m:
	W = 0
	goto p
r:
	aI = int32(*(*int8)(unsafe.Add(b, uint32(k+d))))
	m.StepsLeft = a - 1
	Fn2857(m, c, k, aI)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = k + 1
	goto q
}
func Fn1288(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, c, q, r, G, s, H, t, u, v, I, J, n, w, x int32
	var K, L, N, o, O, P, g, Q, R, y, S, h, T, U, V, d int32
	var e, W, X, Y, i, Z, aa, f, ab, z, A, B, C, ac, ad, p int32
	var ae, k, af, D, ag, ah, ai, j, aj, ak, E, al int32
	_ = ah
	l = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto h
	}
	s = 1
	if q == s {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch H - 2 {
	case 0:
		goto i
	case 1:
		t = s
		goto d
	default:
	}
	u = 2
	v = l0 - -64
	m.StepsLeft = b - 1
	I = Fn2819(m, v, c+15, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I != 0 {
		goto c
	}
	n = u
	w = 9
	x = v
j:
	m.StepsLeft = b - 1
	Fn2807(m, w, n, 0, n, x)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	L = Fn1287(m, l0+48, 1, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto k
	}
l:
	if L == -1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if T == 1 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ah = Fn2229(m, h+16, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aj&64 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	E = ak - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
h:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, 2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		n = l
		w = r
		x = l
		goto j
	}
b:
	m.StepsLeft = b
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(t)
	goto c
i:
	t = 0
	goto d
k:
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(o+O)+16)) = uint8(P)
	goto l
m:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Q&64 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	y = R - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
n:
	if h != 0 {
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, _consts[29]))
	k = ae
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if af&64 != 0 {
		goto p
	}
	D = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto a
o:
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h+U)+16)) = uint8(V)
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(W) <= uint32(e) {
		goto r
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn4611(m, d, e&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa & -513
	p = i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	k = p
	goto e
r:
	k = d
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(z) {
		goto s
	}
	A = z
t:
	B = A + 1
	if B != 0 {
		goto u
	}
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		p = f
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad - 1
	p = f
	goto g
s:
	A = e
	goto t
u:
	C = 16
	base.MemoryCopy(m, f+C, d+C, B)
	goto v
p:
	D = 6
	goto q
}
func Fn1341(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ao, i, ap, G, aq, H, I, s, ar, j, f, as, at, k, au int32
	var J, K, t, u, L, N, av, aw, O, l, P, n, Q, ax, v, ay int32
	var R, S, T, w, x, y, z, A, az, aA, aB, d, aC, U, aD, o int32
	var aE, aF, aG, aH, V, aI, g, aJ, W, aK, p, aL, aM, aN, q, aO int32
	var aP, aQ, e, X, Y, B, aR, Z, C, aa, aS, aT, aU, aV, aW, D int32
	var aX, ab, aY, E, ac, ad, c, aZ, ae, af, F, ag, r, ah, ai, a0 int32
	var a1, aj, ak, al, a2, am, an int32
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
	f = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn2807(m, y, w, z, A, x)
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
	aB = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	d = Fn4135(m, aA, 8493056, aB)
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
	o = Fn2913(m, U, aD, 8407604, 6, U, i)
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
	aI = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	g = Fn4136(m, V, 8407593, aI)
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
	p = Fn2913(m, W, aK, 8516785, 4, W, i)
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aM == 10 {
		goto q
	}
	q = p
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if aO == 0 {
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
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if aS == 1 {
		goto x
	}
	m.StepsLeft = b - 1
	aV = Fn4611(m, aa, C)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	D = aV
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	E = ab
	ac = aY
	ad = D
z:
	if E == 0 {
		c = e
		goto f
	}
	base.MemoryCopy(m, ad, ac+16, E)
	c = e
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1 + 1
B:
	if l0 != 0 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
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
	Fn2806(m, G, G)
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
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
	v = ax
	goto k
F:
	J = *(*int32)(unsafe.Add(a, uint32(k)+268))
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
	av = *(*int32)(unsafe.Add(a, uint32(k)+284))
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
	Fn2810(m, 2, 8389385, 0)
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
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aN + 8
	goto r
s:
	m.StepsLeft = b - 1
	aP = Fn533(m, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = aP
	goto t
u:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = X
	ac = Y
	ad = aR
	goto z
v:
	C = Z
	goto w
x:
	m.StepsLeft = b - 1
	aT = Fn4617(m, aa, C)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	D = aT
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = a0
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
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ai, c, aj, D, q, E, F, ak, al, G, am, r, s, H, e int32
	var d, j, I, an, ao, ap, aq, ar, as, at, au, f, J, g, av, K int32
	var t, aw, L, u, ax, N, v, ay, O, w, az, P, x, aA, Q, R int32
	var aB, y, S, aC, T, U, o, aD, z, aE, aF, k, aG, V, aH, h int32
	var aI, aJ, aK, aL, W, aM, A, B, i, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, X, Y, Z, C, l, aX, aa, ab, ac, aY, aZ, a0, a1 int32
	var a2, a3, ad, a4, p, ae, a5, a6, a7, a8, af, a9, ag, ba, bb, bc int32
	var bd, be, bf, bg, ah int32
	n = 0
	ai = m.G0
	c = ai - 96
	m.G0 = c
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if aj == n {
		goto m
	}
	ah = n
n:
	m.G0 = c + 96
	m.StepsLeft = b
	return ah
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = D | 128
	q = 1
	E = l1 + 8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = *(*int32)(unsafe.Add(a, uint32(F)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	m.StepsLeft = b - 1
	G = m.T0[al].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 8462775
	s = 6
	H = 0
	e = 5381
	d = H
	j = H
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = s + j
	if 8 <= uint32(I) {
		goto p
	}
	g = r - j
	switch I - 1 {
	case 0:
		goto q
	case 1:
		P = e
		x = g
		goto e
	case 2:
		goto r
	case 3:
		N = e
		v = g
		goto f
	case 4:
		goto s
	case 5:
		K = e
		t = g
		goto g
	case 6:
		goto t
	default:
		y = e
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	T = S + (aC|y)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == -1 {
		goto w
	}
	o = U + S
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != y|-2147483648 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if z == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aE != s {
		goto b
	}
	m.StepsLeft = b - 1
	aF = Fn6131(m, z+16, r, s)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		k = o
		goto h
	}
b:
	T = o + 12
	goto v
c:
	m.StepsLeft = b - 1
	i = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+22)) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aP
	aQ = int32(*(*uint16)(unsafe.Add(a, _consts[54])))
	*(*uint16)(unsafe.Add(a, uint32(i)+20)) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	aS = Fn4133(m, l2, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	aU = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	aV = Fn4133(m, l3, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 265
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
	if l4 != 0 {
		goto x
	}
	Y = l3
	Z = q
y:
	C = 0
	m.StepsLeft = b - 1
	l = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	aa = 2
	if l5&aa != 0 {
		goto z
	}
	ab = aa
A:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	ac = c + 80
	m.StepsLeft = b - 1
	aY = Fn4108(m, E, ac, c - -64, 4, c)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, ac)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	switch aY + 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
		p = C
	}
d:
	ae = c + 32
	if l4 != 0 {
		goto D
	}
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a9 != 0 {
		goto F
	}
G:
	if A == 0 {
		goto H
	}
i:
	m.StepsLeft = b - 1
	Fn4337(m, c+48)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, ae)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = bg&-129 | D&128
		ah = p
		goto n
	}
a:
	m.StepsLeft = b
	return 0
I:
	if k == 0 {
		A = q
		B = n
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aG == 12 {
		goto J
	}
	h = k
K:
	m.StepsLeft = b - 1
	Fn4337(m, h)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	aL = aK | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(aL)
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
	A = 0
	B = h
	goto c
p:
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))))
	f = 33
	J = 8
	e = an + (ao+(ap+(aq+(ar+(as+(at+(au+e*f)*f)*f)*f)*f)*f)*f)*f
	d = d + J
	j = j - J
	goto o
j:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	y = aB + Q*33
	goto u
e:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Q = aA + P*33
	R = x + 1
	goto j
k:
	az = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	P = az + O*33
	x = w + 1
	goto e
f:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	O = ay + N*33
	w = v + 1
	goto k
l:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	N = ax + L*33
	v = u + 1
	goto f
g:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = aw + K*33
	u = t + 1
	goto l
t:
	av = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))))
	K = av + e*33
	t = r - j + 1
	goto g
q:
	Q = e
	R = g
	goto j
r:
	O = e
	w = g
	goto k
s:
	L = e
	u = g
	goto l
h:
	goto I
w:
	k = 0
	goto h
J:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aH == 0 {
		A = q
		B = n
		goto c
	}
	h = V
	goto K
x:
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X
	Y = X
	Z = 4
	goto y
z:
	ab = 3
	goto A
B:
	ad = 0
	m.StepsLeft = b - 1
	Fn5906(m, ad, 2, 8452594, ad)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	p = C
	goto d
C:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if a1 == 0 {
		p = C
		goto d
	}
	m.StepsLeft = b - 1
	Fn4349(m, c - -64)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p = a3
	goto d
D:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if a5 == 4 {
		goto L
	}
	m.StepsLeft = b - 1
	a7 = Fn4350(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = a7
M:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af
	goto E
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	af = a6
	goto M
F:
	ag = 0
	m.StepsLeft = b - 1
	Fn5906(m, ag, 2, 8493002, ag)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn4352(m, B)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn1357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var T, e, K, L, U, V, W, X, Y, Z, aa, ab, ac, N, l, n int32
	var o, p, q, r, s, t, w, f, O, u, g, x, c, y, v, z int32
	var d, A, h, B, i, C, j, D, E, F, G, H, ad, ae, P, k int32
	var af, ag, I, Q, J, R, S int32
	T = m.G0
	e = T - 256
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = K + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = L
	if uint32(L) < uint32(K) {
		U = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		*(*int32)(unsafe.Add(a, uint32(l2)+36)) = U + 1
	} else {
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = l0
	l = V
	n = W
	o = X
	p = Y
	q = Z
	r = aa
	s = ab
	t = ac
	w = int32(uint32(l1) >> 2)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if w != 0 {
			f = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				O = N + f
				if f == 64 {
					break
				}
				R = *(*int32)(unsafe.Add(a, uint32(O)))
				S = 16711935
				*(*int32)(unsafe.Add(a, uint32(f+e))) = base.I32_rotr(R&S, int32(8)) | base.I32_rotr(R, int32(24))&S
				f = f + 4
				continue
				break
			}
			u = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if u == 192 {
					break
				}
				k = u + e
				af = *(*int32)(unsafe.Add(a, uint32(k)))
				ag = *(*int32)(unsafe.Add(a, uint32(k+36)))
				I = *(*int32)(unsafe.Add(a, uint32(k+56)))
				Q = 4
				J = *(*int32)(unsafe.Add(a, uint32(k+Q)))
				*(*int32)(unsafe.Add(a, uint32(k - -64))) = af + (ag + (base.I32_rotl(I, int32(15)) ^ base.I32_rotl(I, int32(13)) ^ int32(uint32(I)>>10))) + (base.I32_rotl(J, int32(25)) ^ base.I32_rotl(J, int32(14)) ^ int32(uint32(J)>>3))
				u = u + Q
				continue
				break
			}
			x = 0
			y = p
			z = o
			A = t
			B = s
			C = r
			D = n
			F = l
			H = q
			g = x
			c = y
			v = z
			d = A
			h = B
			i = C
			j = D
			E = F
			G = H
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g != 256 {
					ad = *(*int32)(unsafe.Add(a, uint32(g+e)))
					ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
					P = ad + (ae + ((v^j)&c ^ j + E + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7)))))
					x = g + 4
					y = P + G
					z = c
					A = base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (h&i ^ d&(h^i)) + P
					B = d
					C = h
					D = v
					F = j
					H = i
					g = x
					c = y
					v = z
					d = A
					h = B
					i = C
					j = D
					E = F
					G = H
					continue
				}
				break
				break
			}
			N = O
			l = l + E
			n = j + n
			o = v + o
			p = c + p
			q = q + G
			r = i + r
			s = h + s
			t = d + t
			w = w - 16
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	m.G0 = e + 256
	m.StepsLeft = b
	return
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, q, r, s, E, F, t, u, v, k, G, w, x, H, Z int32
	var d, aa, I, ab, y, ac, ad, ae, l, af, n, ag, J, o, ah, z int32
	var f, K, L, N, O, A, P, Q, R, B, S, T, ai, h, g, i int32
	var aj, U, ak, e, al, am, an, ao, ap, aq, ar, as, V, at, au, av int32
	var aw, ax, ay, az, aA, aB, j, aC, C, aD, W, aE, aF, aG, aH, X int32
	var aI, p, aJ, aK, aL, aM, aN, aO, D int32
	var aP int64
	Y = m.G0
	c = Y - 80
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, _consts[64]))
	if r == 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(s == 0)|base.B2i32(s != E) != 0 {
		w = s
		x = E
		goto f
	}
	F = 1
	t = l1 + F
	u = r + F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if k == 0 {
		w = k
		x = v
		goto f
	}
	G = 1
	if k == v {
		t = t + G
		u = u + G
		goto j
	}
	w = k
	x = v
f:
	if w-x != 0 {
		goto e
	}
	H = 0
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8501937, H)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = H
g:
	m.G0 = c + 80
	m.StepsLeft = b
	return D
e:
	*(*int32)(unsafe.Add(a, _consts[64])) = l1
	m.StepsLeft = b - 1
	d = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
	y = d + 8
	m.StepsLeft = b - 1
	Fn1459(m, q, l5, y)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ad == 0 {
		goto d
	}
	if l1&3 == 0 {
		f = l1
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ae == 0 {
		goto k
	}
	l = l1 + 1
	if l&3 == 0 {
		f = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if af == 0 {
		h = l
		goto c
	}
	n = l1 + 2
	if n&3 == 0 {
		f = n
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ag == 0 {
		h = n
		goto c
	}
	J = 3
	o = l1 + J
	if o&J == 0 {
		f = o
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ah == 0 {
		h = o
		goto c
	}
	z = l1 + 4
	if z&3 != 0 {
		h = z
		goto c
	}
	f = z
b:
	K = f - 5
	L = f - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	A = L + N
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = A
		goto l
	}
	R = O
	B = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ai != 0 {
		R = T
		B = B + S
		goto m
	}
	h = T
c:
	g = h - l1
n:
	m.StepsLeft = b - 1
	i = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	U = i + 16
	if g != 0 {
		goto o
	}
p:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(g+U))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(am)
	aP = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aP
	an = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	ap = Fn4113(m, ao, e, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ar&64 != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	V = as - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if ap == -1 {
		goto q
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if az == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aA = Fn4375(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	X = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH + X
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8507157, c+X)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = 0
i:
	m.StepsLeft = b - 1
	Fn4337(m, c - -64)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	if p != 0 {
		D = p
		goto g
	}
s:
	m.StepsLeft = b - 1
	Fn4337(m, y)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	m.StepsLeft = b - 1
	Fn4129(m, aM)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO == 0 {
		D = 0
		goto g
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	goto s
k:
	g = 0
	goto n
o:
	base.MemoryCopy(m, U, l1, g)
	goto p
q:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 16
	m.StepsLeft = b - 1
	Fn2375(m, l0, l3, 8501966, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b - 1
	j = Fn2377(m, 9205616, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = C
	if W&65280 == 0 {
		p = j
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aE + 1
	p = j
	goto i
}
func Fn1592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, f, J, o, r, K, L, s, t, N, O, P, u, v, Q int32
	var w, n, p, R, S, x, T, y, z, A, h, U, V, W, B, X int32
	var C, q, d, e, Y, Z, aa, i, ab, ac, g, ad, D, E, F, G int32
	var ae, af, j, k, l, ag, H, ah int32
	I = m.G0
	c = I - 16
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn1579(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if K == 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = 1
	t = c + 8
	m.StepsLeft = b - 1
	Fn4634(m, t, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = 91
	*(*uint8)(unsafe.Add(a, uint32(O+16))) = uint8(P)
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = Q - w
	p = n + v
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(R) <= uint32(p) {
		goto h
	}
	y = s
	z = u
i:
	if n != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	h = n + 2
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(U) <= uint32(h) {
		goto l
	}
	B = A
m:
	X = 93
	*(*uint8)(unsafe.Add(a, uint32(B+h+15))) = uint8(X)
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = h
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(h+C)+16)) = uint8(q)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == q {
		j = q
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(Y) <= uint32(e) {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn4611(m, d, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac & -513
	j = i
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto e
a:
	m.StepsLeft = b
	return 0
o:
	k = r - o
	m.StepsLeft = b - 1
	l = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	H = l + 16
	if k != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(k+H))) = uint8(ah)
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if L == 0 {
		goto o
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn4634(m, t, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = T
	z = x
	goto i
j:
	base.MemoryCopy(m, y+z+16, w, n)
	goto k
l:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = W
	goto m
n:
	j = d
	goto b
d:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(D) {
		goto r
	}
	E = D
s:
	F = E + 1
	if F != 0 {
		goto t
	}
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		j = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af - 1
	j = g
	goto b
r:
	E = e
	goto s
t:
	G = 16
	base.MemoryCopy(m, g+G, d+G, F)
	goto u
p:
	base.MemoryCopy(m, H, o, k)
	goto q
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, e, N, O, P, v, Q, R, S, o, w, T, U, V, x int32
	var y, f, p, j, q, W, d, g, X, Y, Z, k, aa, ab, h, ac int32
	var z, A, B, C, ad, ae, af, i, ag, D, l, E, r, ah, s, ai int32
	var F, aj, G, t, H, u, I, ak, n, al, am, an, J, ao, K, ap int32
	var aq, ar int32
	L = m.G0
	c = L - 16
	m.G0 = c
	m.StepsLeft = b - 1
	e = Fn1579(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if O != 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if ap != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	ar = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if P != 0 {
		goto d
	}
	if e == 0 {
		goto j
	}
	v = 1
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q != 0 {
		o = v
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if R != 0 {
		o = v
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = base.B2i32(S != 0)
e:
	w = o
k:
	if w != 0 {
		goto d
	}
	y = 0
l:
	f = y
	p = e + 48
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	if j == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	l = ag - D
	if f != 0 {
		goto n
	}
	s = l
o:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, s)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = F
	t = s
	H = aj
p:
	if l != 0 {
		goto q
	}
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	I = j + 8
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ak == 0 {
		f = u
		p = I
		goto f
	}
	n = t + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(al) <= uint32(n) {
		goto s
	}
	J = u
t:
	ao = 47
	*(*uint8)(unsafe.Add(a, uint32(J+n+15))) = uint8(ao)
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = n
	f = K
	p = I
	goto f
d:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = 47
	*(*uint8)(unsafe.Add(a, uint32(U+16))) = uint8(V)
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1
	y = x
	goto l
j:
	w = 0
	goto k
m:
	if f != 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, _consts[29]))
	i = af
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto c
u:
	q = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+W)+16)) = uint8(q)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == q {
		i = q
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) <= uint32(g) {
		goto v
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	k = Fn4611(m, d, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab & -513
	i = k
	goto b
v:
	i = d
	goto b
g:
	m.StepsLeft = b - 1
	h = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(z) {
		goto w
	}
	A = z
x:
	B = A + 1
	if B != 0 {
		goto y
	}
z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		i = h
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae - 1
	i = h
	goto b
w:
	A = g
	goto x
y:
	C = 16
	base.MemoryCopy(m, h+C, d+C, B)
	goto z
n:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = E + l
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r) < uint32(ah) {
		G = f
		t = r
		H = E
		goto p
	}
	s = r
	goto o
q:
	base.MemoryCopy(m, G+H+16, D, l)
	goto r
s:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, n)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = an
	goto t
i:
	aq = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	goto c
}
func Fn1627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var B, d, b, n, o, C, D, E, f, p, F, G, q, H, I, J int32
	var g, h, K, L, r, N, s, t, O, u, P, Q, R, i, e, S int32
	var T, v, U, j, k, V, w, W, X, x, Y, Z, y, aa, l, z int32
	var ab, ac, ad, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = B
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(d) {
		A = 0
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(b) <= 127 {
		goto e
	}
	if uint32(b) <= 2047 {
		goto f
	}
	if uint32(b) <= 65535 {
		goto g
	}
	if uint32(b) <= 1114111 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aa) < uint32(l+z) {
		goto j
	}
	if l != 0 {
		goto k
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
a:
	d = d + 4
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = c
	return A
m:
	A = 15
	goto c
b:
	goto m
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = n + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(C) < uint32(o) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(D+n))) = uint8(b)
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(E) < uint32(f+2) {
		goto b
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + p
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(uint32(b)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(F+f))) = uint8(G)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = b&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(q+H))) = uint8(I)
	goto a
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(J) < uint32(g+3) {
		goto b
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + h
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = int32(uint32(b)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(K+g))) = uint8(L)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + h
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 63
	t = 128
	O = int32(uint32(b)>>6)&s | t
	*(*uint8)(unsafe.Add(a, uint32(r+N))) = uint8(O)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + h
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = b&s | t
	*(*uint8)(unsafe.Add(a, uint32(u+P))) = uint8(Q)
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(R) < uint32(i+4) {
		goto b
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + e
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(S+i))) = uint8(T)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 63
	k = 128
	V = int32(uint32(b)>>12)&j | k
	*(*uint8)(unsafe.Add(a, uint32(v+U))) = uint8(V)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + e
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = int32(uint32(b)>>6)&j | k
	*(*uint8)(unsafe.Add(a, uint32(w+W))) = uint8(X)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = b&j | k
	*(*uint8)(unsafe.Add(a, uint32(x+Y))) = uint8(Z)
	goto a
i:
	m.StepsLeft = c
	return 1
j:
	m.StepsLeft = c
	return 15
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+z, y, l)
	goto l
}
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, i, l, u, v, ab, ac, J, ad, K, ae, af, ag, L, ah, f int32
	var N, O, w, n, x, y, g, P, z, ai, o, A, p, Q, B, C int32
	var aj, R, S, D, q, T, E, ak, U, al, V, d, W, j, h, k int32
	var am, c, r, s, an, X, Y, Z, t, aa, F, G, ao, H, I int32
	e = l0 + 40
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	f = ah
k:
	if 0 <= base.I32_extend8_s(f) {
		goto l
	}
	N = f & 255
	if N == 128 {
		goto m
	}
	if N == 255 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != l2 {
		w = O
		n = f
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	m.StepsLeft = b
	return 3145727
c:
	m.StepsLeft = b
	return I
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = 255
	d = al + (T&V*12600 + D&V*1260 + E*10) - 1687218
	W = 0
	if base.B2i32(uint32(d-39419) < 149581)|base.B2i32(1237575 < uint32(d)) != 0 {
		H = 2097151
		goto e
	}
	if d == 7457 {
		H = 59335
		goto e
	}
	j = 207
	h = W
	k = W
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) <= uint32(k) {
		goto o
	}
	c = int32(uint32(j-k)>>1) + k
	r = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[68])))
	if uint32(r) < uint32(d) {
		goto p
	}
	if uint32(d) < uint32(r) {
		goto q
	}
	X = c
	Y = r
r:
	F = Y
	G = X
f:
	ao = *(*int32)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[69])))
	H = ao + d - F
e:
	I = H
	goto c
b:
	m.StepsLeft = b
	return 2097151
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 245 < uint32((ak-58)&255) {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(D)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(U)
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(S)
	m.StepsLeft = b
	return 3145727
i:
	Q = 1
	B = p + Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((C+Q)&255) <= 129 {
		goto s
	}
	if l2 != B {
		D = o
		q = B
		T = A
		E = C
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(C)
	R = o
	S = A
	goto h
d:
	x = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	g = base.I32_extend8_s(y)
	if uint32((y-58)&255) <= 245 {
		goto t
	}
	if l2 != x {
		o = g
		A = n
		p = x
		goto i
	}
	R = g
	S = n
	goto h
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if u != 0 {
		goto u
	}
	if l != 0 {
		goto v
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(K)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ae == K {
		goto w
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ag)
	f = i
	goto k
u:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(v)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ab != v {
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
		m.StepsLeft = b
		return l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = l
	q = ac
	T = i
	E = u
	goto g
v:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l
	A = i
	p = ad
	goto i
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = af
	n = i
	goto d
l:
	m.StepsLeft = b
	return f & 255
m:
	m.StepsLeft = b
	return 8364
t:
	if base.B2i32(62 < uint32((g+-64)&255))&base.B2i32(-1 <= g) == 0 {
		goto x
	}
y:
	if g < 0 {
		I = 2097151
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai - 1
	m.StepsLeft = b
	return 2097151
x:
	if uint32(g) < 127 {
		goto z
	}
	P = -260
A:
	z = *(*int32)(unsafe.Add(a, uint32(n&255*760+P+y<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	if z != 2097151 {
		I = z
		goto c
	}
	goto y
z:
	P = -256
	goto A
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(o)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aj)
	goto b
q:
	Z = 0
	t = c - 1
	if t == Z {
		j = Z
		h = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[68])))
	if uint32(d) < uint32(aa) {
		j = t
		h = c
		goto a
	}
	F = aa
	G = t
	goto f
o:
	am = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[68])))
	X = h
	Y = am
	goto r
p:
	s = c + 1
	if uint32(j) <= uint32(s) {
		h = c
		k = s
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[68])))
	if uint32(an) <= uint32(d) {
		h = c
		k = s
		goto a
	}
	F = r
	G = c
	goto f
}
func Fn1944(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, at, c, E, au, F, av, aw, G, H, I, J, ax, d, K, ay int32
	var az, aA, aB, aC, aD, L, aE, aF, e, aG, aH, aI, N, aJ, aK, r int32
	var aL, aM, aN, O, aO, P, aP, Q, R, n, aQ, aR, j, aS, aT, aU int32
	var S, aV, aW, s, aX, aY, aZ, T, a0, a1, t, u, U, g, f, k int32
	var V, a2, a3, a4, a5, a6, a7, a8, a9, h, W, i, ba, X, v, bb int32
	var Y, w, bc, Z, x, bd, aa, y, be, ab, z, bf, ac, ad, bg, A int32
	var ae, bh, af, ag, o, bi, B, bj, bk, p, bl, bm, bn, ah, ai, bo int32
	var bp, aj, bq, ak, br, bs, al, bt, bu, bv, am, bw, bx, C, by, bz int32
	var bA, an, bB, ao, bC, ap, aq, q, bD, bE, l, bF, bG, bH, ar, bI int32
	var bJ, bK, bL, bM, bN, as, bO, bP int32
	_, _, _, _, _, _, _, _ = aE, aJ, aV, a0, bo, bw, bI, bO
	D = 0
	at = m.G0
	c = at - 144
	m.G0 = c
	E = 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != E {
		goto p
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw == 7 {
		goto q
	}
	G = 9
	H = l0 + 48
	I = 6
	J = 1
r:
	m.StepsLeft = b - 1
	Fn2807(m, G, J, 0, I, H)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = d - 4
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay != 0 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aG != 2 {
		goto t
	}
	r = 0
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aL&4 != 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = P + (aP|r)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto c
	}
	n = R + P
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if r == aQ {
		goto w
	}
x:
	Q = n + 12
	goto v
p:
	F = 1
	m.StepsLeft = b - 1
	Fn2806(m, F, F)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		G = E
		H = D
		I = D
		J = 0
		goto r
	}
a:
	m.StepsLeft = b
	return
s:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aA + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8429888, c+128)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aD + 16
	L = 0
	m.StepsLeft = b - 1
	aE = Fn2795(m, L, L, 8408612, c+112)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
t:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aI + 16
	N = 0
	m.StepsLeft = b - 1
	aJ = Fn2795(m, N, N, 8408612, c+96)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
y:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aX != 1 {
		goto z
	}
	t = 8467930
	u = 3
	U = 0
	g = 5381
	f = U
	k = U
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = u + k
	if 8 <= uint32(V) {
		goto B
	}
	i = t - k
	switch V - 1 {
	case 0:
		goto C
	case 1:
		ab = g
		z = i
		goto h
	case 2:
		goto D
	case 3:
		Z = g
		x = i
		goto i
	case 4:
		goto E
	case 5:
		X = g
		v = i
		goto j
	case 6:
		goto F
	default:
		A = g
	}
G:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+12))
	af = ae + (bh|A)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == -1 {
		goto I
	}
	o = ag + ae
	bi = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bi != A|-2147483648 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if B == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bj != u {
		goto d
	}
	m.StepsLeft = b - 1
	bk = Fn6131(m, B+16, t, u)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		p = o
		goto k
	}
d:
	af = o + 12
	goto H
J:
	if j != 0 {
		goto K
	}
L:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 16
	S = 0
	m.StepsLeft = b - 1
	aV = Fn2795(m, S, S, 8408612, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
e:
	goto J
c:
	j = 0
	goto e
u:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aM) <= uint32(r) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = aN + 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aO != 0 {
		j = O
		goto e
	}
	goto c
w:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aR == 0 {
		j = n
		goto e
	}
	goto x
K:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aS == 7 {
		goto y
	}
	goto L
z:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aZ + 16
	T = 0
	m.StepsLeft = b - 1
	a0 = Fn2795(m, T, T, 8408612, c+80)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
M:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = 0
	br = *(*int32)(unsafe.Add(a, uint32(d-8)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.StepsLeft = b - 1
	al = m.T0[bs].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aj+16, bq, ak, ak, 1)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	if al == 0 {
		goto N
	}
	C = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if by&4 != 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = ao + (bC|C)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto f
	}
	q = aq + ao
	bD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C == bD {
		goto Q
	}
R:
	ap = q + 12
	goto P
S:
	if p != 0 {
		goto T
	}
U:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ah = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bn + ah
	ai = 0
	m.StepsLeft = b - 1
	bo = Fn2795(m, ai, ai, 8408612, c+ah)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
B:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[73]))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[77]))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))))
	h = 33
	W = 8
	g = a2 + (a3+(a4+(a5+(a6+(a7+(a8+(a9+g*h)*h)*h)*h)*h)*h)*h)*h
	f = f + W
	k = k - W
	goto A
l:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	A = bg + ac*33
	goto G
h:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	ac = bf + ab*33
	ad = z + 1
	goto l
m:
	be = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ab = be + aa*33
	z = y + 1
	goto h
i:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	aa = bd + Z*33
	y = x + 1
	goto m
n:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Z = bc + Y*33
	x = w + 1
	goto i
j:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	Y = bb + X*33
	w = v + 1
	goto n
F:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))))
	X = ba + g*33
	v = t - k + 1
	goto j
C:
	ac = g
	ad = i
	goto l
D:
	aa = g
	y = i
	goto m
E:
	Y = g
	w = i
	goto n
k:
	goto S
I:
	p = 0
	goto k
T:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bl == 6 {
		goto M
	}
	goto U
N:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bv + 16
	am = 0
	m.StepsLeft = b - 1
	bw = Fn2795(m, am, am, 8408612, c+32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
V:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	if bL == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bN + 16
	as = 0
	m.StepsLeft = b - 1
	bO = Fn2795(m, as, as, 8408612, c - -64)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
W:
	if l != 0 {
		goto X
	}
o:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bH + 16
	ar = 0
	m.StepsLeft = b - 1
	bI = Fn2795(m, ar, ar, 8408612, c+48)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
g:
	goto W
f:
	l = 0
	goto g
O:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(bz) <= uint32(C) {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = bA + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if bB != 0 {
		l = an
		goto g
	}
	goto f
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bE == 0 {
		l = q
		goto g
	}
	goto R
X:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bF == 7 {
		goto V
	}
	goto o
	goto o
}
func Fn2067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, O, f, r, d, i, s, l, c, t, e, P, Q, h, R, S int32
	var g, T, U, u, v, V, W, j, n, w, x, y, z, A, B, X int32
	var Y, C, D, E, o, Z, F, G, aa, H, I, p, J, K, ab, ac int32
	var q, ad, L, N int32
	k = l5
	O = m.G0
	f = O - 32
	m.G0 = f
	if uint32(l4) < uint32(l7) {
		goto g
	}
	r = l7
h:
	if l9 != 0 {
		goto i
	}
	d = l7
j:
	if uint32(d) < uint32(l3) {
		goto k
	}
	i = d
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(i) <= uint32(2147483646-s) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8470839, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = p + 1
	if K != 0 {
		goto n
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + p
	if l6 != 0 {
		goto c
	}
	q = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + N
	*(*uint8)(unsafe.Add(a, uint32(ad+L)+16)) = uint8(k)
	q = q - N
	goto p
d:
	if uint32(d) < uint32(l3) {
		goto q
	}
	E = l3
r:
	o = E - l3
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = C
	I = aa
	p = D
	J = -1
	goto b
u:
	C = l2
	D = d
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8470839, f+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = l4
	goto h
i:
	d = r
	goto j
k:
	i = l3
	goto l
m:
	l = i + s + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l) <= uint32(t) {
		goto w
	}
	e = t
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(l) {
		goto y
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn4611(m, c, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S & -513
	j = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	n = j
z:
	if l6 == 0 {
		goto A
	}
	y = 0
	if base.B2i32(l8|base.B2i32(l10 != y) == y)|base.B2i32(k != 48) != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	if l8 != 0 {
		goto B
	}
	A = 43
C:
	*(*uint8)(unsafe.Add(a, uint32(n+z)+16)) = uint8(A)
	B = 1
	C = l2 + B
	D = d - B
	goto d
w:
	n = c
	goto z
y:
	if e < 0 {
		goto v
	}
	e = e << 1
	goto x
e:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = U + 1
	if u != 0 {
		goto D
	}
E:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		j = g
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W - 1
	j = g
	goto f
a:
	m.StepsLeft = b
	return
D:
	v = 16
	base.MemoryCopy(m, g+v, c+v, u)
	goto E
A:
	w = l3 - d
	if uint32(w) <= uint32(l3) {
		goto F
	}
	x = 0
G:
	H = l2
	I = n
	p = d
	J = x
	goto b
F:
	x = w
	goto G
B:
	A = 45
	goto C
q:
	E = d
	goto r
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + G
	*(*uint8)(unsafe.Add(a, uint32(Z+F)+16)) = uint8(k)
	o = o + G
	goto s
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, I+ab+16, H, K)
	goto o
c:
	m.G0 = f + 32
	m.StepsLeft = b
	return
}
func Fn2112(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, c, g, r, K, s, L, N, h, O, P, Q, R, t, u int32
	var v, w, x, d, i, S, T, y, z, A, U, V, B, j, W, X int32
	var C, Y, Z, D, E, F, k, l, n, o, aa, ab, ac, ad, e, G int32
	var f, ae, af, ag, ah, H, ai, aj, ak, p, al, am, I, an int32
	q = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto k
	}
	s = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 9 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if t != 0 {
		goto n
	}
	u = 14
o:
	v = 1
	if t != 0 {
		goto p
	}
	w = 9
q:
	k = w
	l = u
	n = s
	o = v
e:
	m.StepsLeft = b - 1
	Fn2807(m, k, o, 0, l, n)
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
f:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+96))
	G = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(e < G)|base.B2i32(f <= e) == G {
		goto r
	}
	if e <= f {
		goto c
	}
	m.StepsLeft = b - 1
	ag = Fn2397(m, d, f, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = ag
s:
	if H == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8462480, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -2 < ab {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8554492, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto f
d:
	if B == 0 {
		goto t
	}
	goto g
h:
	k = D
	l = 0
	n = E
	o = F
	goto e
k:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		D = r
		E = q
		F = q
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	x = 1
	d = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if g == x {
		goto g
	}
	i = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch S - 1 {
	case 0:
		y = 0
		z = x
		goto j
	default:
	case 3:
		goto u
	}
	A = 2
	m.StepsLeft = b - 1
	U = Fn2822(m, i, c+12, A)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto v
	}
	B = 0
w:
	if g != 3 {
		goto d
	}
	j = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto x
	}
	C = 3
	m.StepsLeft = b - 1
	Y = Fn2822(m, j, c+8, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	D = 9
	E = j
	F = C
	goto h
l:
	N = *(*int32)(unsafe.Add(a, _consts[79]))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N == O {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[80]))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if P == Q {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto m
n:
	u = 0
	goto o
p:
	w = v
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	B = z
	goto w
u:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	y = T
	z = 0
	goto j
v:
	k = 9
	l = 1
	n = i
	o = A
	goto e
x:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	goto d
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	p = Fn2400(m, d, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if p != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	an = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	goto b
r:
	m.StepsLeft = b - 1
	ae = Fn2397(m, d, f-e, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = ae
	goto s
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if am&64 != 0 {
		goto z
	}
	I = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto b
z:
	I = 6
	goto A
}
func Fn2113(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, I, c, i, J, o, K, L, j, N, O, P, Q, p, q, r int32
	var s, t, R, u, S, k, T, U, V, W, v, w, x, X, l, y int32
	var Y, Z, z, A, B, aa, ab, C, n, ac, ad, D, ae, af, E, F int32
	var G, d, e, f, g, ag, H, ah, ai, aj, ak, al, am, an, ao int32
	h = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-5) <= 4294967292 {
		goto k
	}
	o = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 9 {
		goto l
	}
m:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	if q != 0 {
		goto n
	}
	r = 9
o:
	if q != 0 {
		goto p
	}
	s = 14
q:
	d = r
	e = s
	f = p
	g = o
b:
	m.StepsLeft = b - 1
	Fn2807(m, d, f, 0, e, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H <= 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn2397(m, u, H, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= ah {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8462480, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto e
d:
	if C == 0 {
		goto e
	}
	goto g
k:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		d = 1
		e = 0
		f = h
		g = h
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	t = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 9 {
		goto r
	}
s:
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	if v != 0 {
		goto t
	}
	w = 9
u:
	if v != 0 {
		goto v
	}
	x = 14
w:
	d = w
	e = x
	f = 2
	g = t
	goto b
l:
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L == N {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O == P {
		goto h
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
n:
	r = p
	goto o
p:
	s = 0
	goto q
i:
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if i == 2 {
		goto g
	}
	l = l0 + 80
	y = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch Y - y {
	case 0:
		z = 0
		A = y
		goto j
	default:
	case 3:
		goto x
	}
	B = 3
	m.StepsLeft = b - 1
	aa = Fn2822(m, l, c+12, B)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		E = B
		F = l
		G = 1
		goto y
	}
	C = 0
z:
	if i != 4 {
		goto d
	}
	n = l0 + 96
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ac == 4 {
		goto A
	}
	D = 4
	m.StepsLeft = b - 1
	ae = Fn2822(m, n, c+8, D)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	E = D
	F = n
	G = 0
y:
	d = 9
	e = G
	f = E
	g = F
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(j)+16))
	S = *(*int32)(unsafe.Add(a, _consts[79]))
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if S == T {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[80]))
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U == V {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2809(m, 2, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
t:
	w = 1
	goto u
v:
	x = 0
	goto w
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	C = A
	goto z
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	z = Z
	A = 0
	goto j
A:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	goto d
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	am = Fn2401(m, u, X, al, c+4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2186(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Y, d, B, Z, C, aa, k, ab, D, E, ac, ad, ae, g, F int32
	var af, l, ag, n, ah, o, ai, p, aj, s, h, G, H, I, J, t int32
	var K, L, N, u, O, P, ak, i, Q, v, w, x, y, al, am, q int32
	var r, R, an, ao, c, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, e, z, S, aU, T, U, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, V, ba, bb, bc, j, bd, be int32
	var bf, bg, bh, bi, bj, W, bk, X, bl, bm, bn, f, bo, bp, bq, br int32
	var bs, bt int32
	var bu, bv, bw, bx, by, bz, bA int64
	_, _, _, _, _, _, _, _, _ = aA, aP, aW, a1, a8, bb, bg, bp, br
	A = 0
	Y = m.G0
	d = Y - 192
	m.G0 = d
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != B {
		goto i
	}
	k = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 6 {
		goto j
	}
	E = 1
	m.StepsLeft = b - 1
	ac = Fn2829(m, k, d+188, E)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+188))
	g = ae
l:
	if g == 0 {
		goto e
	}
	F = 16
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = g + F
	if l&3 == 0 {
		h = l
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ag == 0 {
		goto m
	}
	n = g + 17
	if n&3 == 0 {
		h = n
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ah == 0 {
		i = n
		goto d
	}
	o = g + 18
	if o&3 == 0 {
		h = o
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ai == 0 {
		i = o
		goto d
	}
	p = g + 19
	if p&3 == 0 {
		h = p
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aj == 0 {
		i = p
		goto d
	}
	s = g + 20
	if s&3 != 0 {
		i = s
		goto d
	}
	h = s
c:
	G = h - 5
	H = h - 4
n:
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
		goto n
	}
	N = J
	u = t
o:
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
		goto o
	}
	i = P
d:
	Q = i - l
p:
	if af == Q {
		goto e
	}
	v = 1
	w = k
	x = 9
	y = F
f:
	m.StepsLeft = b - 1
	Fn2807(m, x, v, 0, y, w)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	m.G0 = d + 192
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2239(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = d + 12
	r = *(*int32)(unsafe.Add(a, uint32(d)+188))
	R = 0
	base.MemoryFill(m, q, R, int32(40))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if an&64 == R {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	c = d + 52
	ap = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	at = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	av = 11164580
	bu = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bv
	m.StepsLeft = b - 1
	Fn59(m, av, 4)
	a = m.M
	b = m.StepsLeft
	bw = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bw
	aw = 11164616
	bx = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bx
	m.StepsLeft = b - 1
	Fn59(m, aw, 8)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ax
	by = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bz
	m.StepsLeft = b - 1
	Fn225(m)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = az
	aA = 11252080
	bA = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(bA, int64(32))
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aF
	aG = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aI
	aJ = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aK
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	aL = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aL
	m.StepsLeft = b - 1
	aM = Fn365(m, q)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == -1 {
		goto s
	}
	aT = m.G0
	e = aT - 16
	m.G0 = e
	z = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	S = Fn370(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = S - 392
	switch T {
	case 0, 1:
		f = z
		goto b
	case 2, 3, 4, 6:
		goto u
	case 5:
		goto v
	case 7:
		goto w
	default:
	}
	if S == 0 {
		goto x
	}
u:
	j = 0
	bd = *(*int32)(unsafe.Add(a, _consts[82]))
	be = *(*int32)(unsafe.Add(a, _consts[81]))
	bf = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, bd, be)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if uint32(T) < 6 {
		f = j
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bi != 6 {
		f = j
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bj == 0 {
		f = j
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bk - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		f = j
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4610(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = j
b:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	z = f
	goto t
i:
	C = 1
	m.StepsLeft = b - 1
	Fn2806(m, C, C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		v = 0
		w = A
		x = B
		y = A
		goto f
	}
a:
	m.StepsLeft = b
	return
j:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = D
	g = D
	goto l
k:
	v = E
	w = k
	x = 9
	y = 16
	goto f
m:
	Q = 0
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
	goto r
s:
	m.StepsLeft = b - 1
	Fn358(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn2235(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn236(m, q)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aS = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	goto g
y:
	m.StepsLeft = b - 1
	Fn358(m, d+52)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bp = Fn2238(m, l1)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	br = Fn2237(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn236(m, d+12)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
x:
	m.StepsLeft = b - 1
	Fn2774(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.G0 = e + 16
	goto y
w:
	aY = *(*int32)(unsafe.Add(a, _consts[82]))
	aZ = *(*int32)(unsafe.Add(a, _consts[81]))
	a0 = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, aY, aZ)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn370(m, e, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 397 {
		goto z
	}
h:
	V = 1
	ba = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	bb = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, 8581385, V)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	f = V
	goto b
v:
	U = 1
	if z != 0 {
		f = U
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, 8570557, 1)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = U
	goto b
z:
	a5 = *(*int32)(unsafe.Add(a, _consts[82]))
	a6 = *(*int32)(unsafe.Add(a, _consts[81]))
	a7 = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2187(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, V, d, A, B, W, X, r, Y, Z, C, aa, ab, ac, ad, ae int32
	var D, E, af, ag, s, t, u, v, ah, ai, aj, h, w, ak, al, am int32
	var an, ao, e, ap, l, aq, g, ar, n, as, o, at, F, p, au, x int32
	var i, G, H, I, J, y, K, L, N, z, O, P, av, k, j, f int32
	var aw, Q, ax, ay, az, R, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, S int32
	var aY, T, aZ, a0, U, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg int64
	_, _, _ = aL, a6, a8
	q = 0
	V = m.G0
	d = V - 32
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(q)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-3) <= 4294967293 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, _consts[97]))
	r = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 6 {
		goto k
	}
	C = 1
	m.StepsLeft = b - 1
	aa = Fn2829(m, r, d+28, C)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto g
	}
	s = 9
	t = r
	u = C
	v = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, s, u, 0, v, t)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[97])) = 1
	h = d + 8
	w = 17
	m.StepsLeft = b - 1
	ak = Fn126(m, 8404242, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ak
	m.StepsLeft = b - 1
	al = Fn126(m, 8405736, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = al
	m.StepsLeft = b - 1
	am = Fn126(m, 8463579, 14)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	m.StepsLeft = b - 1
	an = Fn126(m, 8496088, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = an
	m.StepsLeft = b - 1
	ao = Fn126(m, 8471801, 16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ao
	m.StepsLeft = b - 1
	e = Fn4556(m, 8492559)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = m.G0
	g = aq - 160
	m.G0 = g
	if e&3 == 0 {
		i = e
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar == 0 {
		goto l
	}
	n = e + 1
	if n&3 == 0 {
		i = n
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if as == 0 {
		k = n
		goto d
	}
	o = e + 2
	if o&3 == 0 {
		i = o
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if at == 0 {
		k = o
		goto d
	}
	F = 3
	p = e + F
	if p&F == 0 {
		i = p
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if au == 0 {
		k = p
		goto d
	}
	x = e + 4
	if x&3 != 0 {
		k = x
		goto d
	}
	i = x
c:
	G = i - 5
	H = i - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	y = H + I
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = y
		goto m
	}
	N = J
	z = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	av = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if av != 0 {
		N = P
		z = z + O
		goto n
	}
	k = P
d:
	j = k - e
o:
	m.StepsLeft = b - 1
	f = Fn4609(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	Q = f + 16
	if j != 0 {
		goto p
	}
q:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(j+Q))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ay&64 != 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
	R = 262
s:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	c = g + 24
	aA = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	aG = 11164580
	ba = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bb
	m.StepsLeft = b - 1
	Fn59(m, aG, 4)
	a = m.M
	b = m.StepsLeft
	bc = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bc
	aH = 11164616
	bd = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bd
	m.StepsLeft = b - 1
	Fn59(m, aH, 8)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aI
	be = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bf
	m.StepsLeft = b - 1
	Fn225(m)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aK
	aL = 11252080
	bg = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(bg, int64(32))
	aM = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aM
	aN = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aO
	aP = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aP
	aQ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aV
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	aW = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aW
	m.StepsLeft = b - 1
	Fn368(m, g+8, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&64 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	T = aY - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	if S&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[91])) = 8
	m.StepsLeft = b - 1
	Fn355(m, h)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	if U != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn358(m, g+24)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, g+8)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.G0 = g + 160
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = X
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if a5 == 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto e
i:
	m.StepsLeft = b - 1
	Fn2239(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if ai != 1 {
		goto b
	}
	goto i
j:
	B = 1
	m.StepsLeft = b - 1
	Fn2806(m, B, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		s = B
		t = q
		u = q
		v = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	if A == 1 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ac - 2 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	D = 2
	E = l0 - -64
	m.StepsLeft = b - 1
	af = Fn2819(m, E, d+7, D)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto x
	}
	s = 9
	t = E
	u = D
	v = 2
	goto h
k:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Z
	goto g
y:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ae)
	goto b
z:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ad)
	goto i
l:
	j = 0
	goto o
p:
	base.MemoryCopy(m, Q, e, j)
	goto q
r:
	R = 6
	goto s
t:
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
	goto f
u:
	m.StepsLeft = b - 1
	Fn4610(m, U)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	goto v
w:
	m.StepsLeft = b - 1
	a6 = Fn2238(m, l1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn2237(m)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, bo, c, ap, aq, R, p, S, q, T, ar, bp, bq, U, as, at int32
	var au, V, W, br, bs, bt, av, d, bu, bv, aw, bw, ax, ay, az, aA int32
	var aB, aC, bx, by, bz, bA, X, bB, bC, aD, bD, e, bE, bF, bG, z int32
	var bH, A, bI, aE, B, bJ, Y, j, aF, aG, aH, aI, Z, aJ, aK, aL int32
	var aa, aM, aN, bK, r, f, bL, C, bM, D, bN, E, bO, ab, k, aO int32
	var aP, aQ, aR, ac, aS, aT, aU, ad, aV, aW, bP, s, aX, t, bQ, F int32
	var ae, G, bR, H, af, I, bS, aY, J, ag, K, bT, aZ, h, i, u int32
	var bU, L, ah, bV, a0, a1, a2, a3, ai, a4, aj, l, n, N, a5, bW int32
	var a6, a7, v, a8, ak, a9, bX, ba, bb, bc, bY, bd, w, al, be, am int32
	var an, O, ao, bZ, bf, b0, P, bg, b1, b2, x, bh, bi, bj, bk, bl int32
	var Q, o, b3, b4, b5, b6, bm, b7, b8, bn, b9, g int32
	y = 0
	bo = m.G0
	c = bo - 4528
	m.G0 = c
	ap = 8556296
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aq != 0 {
		goto o
	}
	au = ap
p:
	V = au
	W = 0
j:
	m.StepsLeft = a - 1
	br = Fn6049(m, W)
	b = m.M
	a = m.StepsLeft
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	m.StepsLeft = a - 1
	bt = Fn6049(m, bs)
	b = m.M
	a = m.StepsLeft
	if br-bt != 0 {
		goto q
	}
	av = 7
r:
	d = l1 + av
	if l3&1 == 0 {
		goto s
	}
	X = 0
	m.StepsLeft = a - 1
	bB = Fn2292(m, d, c+432, X, X, X)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB == 0 {
		goto t
	}
	e = c + 432
	m.StepsLeft = a - 1
	bE = Fn2287(m, e)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		g = y
		goto a
	}
	if d&3 == 0 {
		j = d
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bG == 0 {
		goto u
	}
	z = d + 1
	if z&3 == 0 {
		j = z
		goto d
	}
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if bH == 0 {
		r = z
		goto e
	}
	A = d + 2
	if A&3 == 0 {
		j = A
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bI == 0 {
		r = A
		goto e
	}
	aE = 3
	B = d + aE
	if B&aE == 0 {
		j = B
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bJ == 0 {
		r = B
		goto e
	}
	Y = d + 4
	if Y&3 != 0 {
		r = Y
		goto e
	}
	j = Y
d:
	aF = j - 5
	aG = j - 4
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = 4
	aI = aF + aH
	Z = aG + aH
	aJ = *(*int32)(unsafe.Add(b, uint32(Z)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = Z
		goto v
	}
	aL = aI
	aa = Z
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = 1
	aN = aL + aM
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if bK != 0 {
		aL = aN
		aa = aa + aM
		goto w
	}
	r = aN
e:
	f = r - d
x:
	if e&3 == 0 {
		k = e
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bL == 0 {
		goto y
	}
	C = c + 433
	if C&3 == 0 {
		k = C
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bM == 0 {
		s = C
		goto g
	}
	D = c + 434
	if D&3 == 0 {
		k = D
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bN == 0 {
		s = D
		goto g
	}
	E = c + 435
	if E&3 == 0 {
		k = E
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bO == 0 {
		s = E
		goto g
	}
	ab = c + 436
	if ab&3 != 0 {
		s = ab
		goto g
	}
	k = ab
f:
	aO = k - 5
	aP = k - 4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = 4
	aR = aO + aQ
	ac = aP + aQ
	aS = *(*int32)(unsafe.Add(b, uint32(ac)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = ac
		goto z
	}
	aU = aR
	ad = ac
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = 1
	aW = aU + aV
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if bP != 0 {
		aU = aW
		ad = ad + aV
		goto A
	}
	s = aW
g:
	aX = s - e
B:
	t = 0
	if base.B2i32(e&3 == t)|base.B2i32(f == t) == t {
		goto C
	}
	h = e
	i = f
	u = base.B2i32(f != t)
h:
	if u == 0 {
		goto k
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(47 == bU)|base.B2i32(uint32(i) < 4) == 0 {
		goto D
	}
	a4 = h
	aj = i
E:
	if aj == 0 {
		goto k
	}
	l = a4
	n = aj
c:
	N = l
	a5 = n
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if 47 == bW {
		goto G
	}
	a6 = 1
	a7 = a5 - a6
	if a7 != 0 {
		N = N + a6
		a5 = a7
		goto F
	}
k:
	v = 0
H:
	if v != 0 {
		goto I
	}
	a8 = t
J:
	if a8 != 0 {
		x = v
		goto i
	}
	if v != 0 {
		goto K
	}
	ak = 0
L:
	a9 = e + ak
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bX = Fn6144(m, a9)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ba = Fn6132(m, a9, 47, bX+1)
	b = m.M
	a = m.StepsLeft
	if ba == 0 {
		goto N
	}
	w = ba
O:
	al = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(al)
	be = w - (c + 432)
	if uint32(be) <= uint32(w) {
		goto P
	}
	am = al
Q:
	an = w
	O = al
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O != am {
		goto S
	}
	bf = am
T:
	m.StepsLeft = a - 1
	b0 = Fn6251(m, c+432, c+288, 0)
	b = m.M
	a = m.StepsLeft
	if b0 != 0 {
		goto M
	}
	P = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = an + P
	b1 = 47
	*(*uint8)(unsafe.Add(b, uint32(bg))) = uint8(b1)
	if P == bf {
		x = bg
		goto i
	}
	P = P + 1
	goto U
o:
	R = l1 + 1
	p = ap
	S = 6
	q = aq
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ar = 0
	if base.B2i32(T == ar)|base.B2i32(S == ar) != 0 {
		V = p
		W = q
		goto j
	}
	if q != T {
		goto W
	}
X:
	U = 1
	as = p + U
	at = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if at != 0 {
		R = R + U
		p = as
		S = S - U
		q = at
		goto V
	}
	au = as
	goto p
W:
	m.StepsLeft = a - 1
	bp = Fn6049(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bq = Fn6049(m, T)
	b = m.M
	a = m.StepsLeft
	if bp != bq {
		V = p
		W = q
		goto j
	}
	goto X
q:
	av = y
	goto r
a:
	m.G0 = c + 4528
	m.StepsLeft = a
	return g
s:
	m.StepsLeft = a - 1
	bu = Fn2287(m, d)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu != 0 {
		g = y
		goto a
	}
	aw = 0
	m.StepsLeft = a - 1
	bw = Fn6007(m, d)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(l3&8 == aw)|base.B2i32(aw <= bw) != 0 {
		g = 1
		goto a
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(b, _consts[98]))
	az = *(*int32)(unsafe.Add(b, _consts[99]))
	if az == ax {
		goto Y
	}
	aB = az
Z:
	if uint32(ay) <= 76 {
		goto aa
	}
	aC = 0
ab:
	bx = int32(*(*uint16)(unsafe.Add(b, uint32(aC<<1)+uint32(_consts[100]))))
	by = *(*int32)(unsafe.Add(b, uint32(aB)+20))
	m.StepsLeft = a - 1
	bz = Fn6051(m, bx+10414028, by)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = bz
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA == 0 {
		g = ax
		goto a
	}
b:
	m.StepsLeft = a
	return 0
Y:
	aA = 28034768
	*(*int32)(unsafe.Add(b, _consts[99])) = aA
	aB = aA
	goto Z
aa:
	aC = ay
	goto ab
t:
	aD = 0
	m.StepsLeft = a - 1
	Fn5906(m, aD, 2, 8469524, aD)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	g = y
	goto a
u:
	f = 0
	goto x
y:
	aX = 0
	goto B
i:
	bh = c + 432
	if x != 0 {
		goto ac
	}
	bi = bh
ad:
	bj = bi
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	bk = Fn6007(m, c+432)
	b = m.M
	a = m.StepsLeft
	if bk < 0 {
		goto af
	}
ag:
	Q = bj
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = Q + 1
	if o == bh+aX {
		goto ah
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if b3 != 0 {
		Q = o
		goto l
	}
	b4 = 47
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(b4)
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(Q+2))))
	if b5 == 0 {
		Q = o
		goto l
	}
	bj = o
	goto ae
C:
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bQ == 47 {
		goto ai
	}
	F = f - 1
	ae = 0
	G = c + 433
	if base.B2i32(G&3 == ae)|base.B2i32(F == ae) != 0 {
		h = G
		i = F
		u = base.B2i32(F != ae)
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bR == 47 {
		l = G
		n = F
		goto c
	}
	H = f - 2
	af = 0
	I = c + 434
	if base.B2i32(I&3 == af)|base.B2i32(H == af) != 0 {
		h = I
		i = H
		u = base.B2i32(H != af)
		goto h
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bS == 47 {
		l = I
		n = H
		goto c
	}
	aY = 3
	J = f - aY
	ag = 0
	K = c + 435
	if base.B2i32(K&aY == ag)|base.B2i32(J == ag) != 0 {
		h = K
		i = J
		u = base.B2i32(J != ag)
		goto h
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bT == 47 {
		l = K
		n = J
		goto c
	}
	aZ = f - 4
	h = c + 436
	i = aZ
	u = base.B2i32(aZ != 0)
	goto h
ai:
	l = e
	n = f
	goto c
D:
	L = h
	ah = i
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = *(*int32)(unsafe.Add(b, uint32(L)))
	a0 = bV ^ 791621423
	a1 = -2139062144
	if (16843008-a0|a0)&a1 != a1 {
		l = L
		n = ah
		goto c
	}
	a2 = 4
	a3 = L + a2
	ai = ah - a2
	if 3 < uint32(ai) {
		L = a3
		ah = ai
		goto aj
	}
	a4 = a3
	aj = ai
	goto E
G:
	v = N
	goto H
I:
	a8 = base.B2i32(f == 1)
	goto J
K:
	ak = v - c - 431
	goto L
N:
	bb = 0
	if ak == 1 {
		x = bb
		goto i
	}
	bc = c + 432
	m.StepsLeft = a - 1
	bY = Fn6144(m, bc)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bd = Fn6132(m, bc, 47, bY+1)
	b = m.M
	a = m.StepsLeft
	if bd == 0 {
		x = bb
		goto i
	}
	w = bd
	goto O
P:
	am = be
	goto Q
ak:
	b2 = 0
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(b2)
	an = ao
	O = O + 1
	goto R
S:
	ao = an - 1
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if bZ == 47 {
		goto ak
	}
	bf = O
	goto T
ac:
	bi = x
	goto ad
m:
	g = 0
	goto a
n:
	m.StepsLeft = a - 1
	b7 = Fn1487(m, bm, c+32, 256)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = b7
	bn = 0
	m.StepsLeft = a - 1
	Fn5906(m, bn, 2, 8435481, c+16)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	g = bn
	goto a
ah:
	if 0 <= bk {
		goto al
	}
	if l3&8 == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(b, _consts[98]))
	bm = b6
	goto n
am:
	if l3&8 != 0 {
		bm = bl
		goto n
	}
	goto m
af:
	bl = *(*int32)(unsafe.Add(b, _consts[98]))
	if bl != 20 {
		goto am
	}
	goto ag
al:
	g = 1
	goto a
}
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, v, k, T, w, g, x, y, z, U, A, B, h, V, f int32
	var l, W, C, X, D, Y, n, Z, o, aa, E, ab, F, ac, G, ad int32
	var i, H, ae, af, ag, I, j, ah, p, ai, J, q, aj, K, L, ak int32
	var N, r, e, O, al, am, an, P, ao, ap, aq, s, ar, as, t, Q int32
	var R, at, au, d int32
	var u, av, aw, ax, ay, az, aA, aB, aC int64
	S = m.G0
	c = S - 80
	m.G0 = c
	v = 2
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	w = T & 262143
	if base.B2i32(k&16384 == 0)&base.B2i32(w == 1022) != 0 {
		d = v
		goto a
	}
	g = k & (w ^ -1) & 262143
	if g != 0 {
		goto k
	}
	p = k
l:
	if p&524288 != 0 {
		goto m
	}
	if p&4194304 != 0 {
		goto n
	}
	N = l1
	r = l1 + 8
o:
	e = N
	O = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if al&8 != 0 {
		goto p
	}
	az = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
	P = c + 32
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	if ao&1 != 0 {
		goto q
	}
	s = 0
r:
	if s == 0 {
		goto s
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	m.StepsLeft = b - 1
	ar = Fn2484(m, l0, s, l2, c+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	t = ar
t:
	switch t + 1 {
	case 0:
		goto u
	case 1:
		d = t
		goto a
	default:
	}
s:
	Q = e + 8
	if uint32(Q) < uint32(r) {
		e = Q
		goto f
	}
	if O != 0 {
		goto c
	}
v:
	d = 2
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
w:
	d = 0
	goto a
k:
	if g&32768 == 0 {
		j = g
		goto g
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = u
	x = base.I32_wrap_i64(int64(uint64(u) >> 32))
	if x&256 != 0 {
		goto h
	}
	if x&4194304 != 0 {
		goto x
	}
	A = c + 72
	B = c + 80
y:
	h = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	if V&1 == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, _consts[101]))
	C = *(*int32)(unsafe.Add(a, uint32(W)+260))
	X = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if l != X {
		goto d
	}
	D = 16
	m.StepsLeft = b - 1
	Y = Fn4385(m, f+D, l, C+D, l)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if Z&2 != 0 {
		G = n
		goto j
	}
	i = n
e:
	m.StepsLeft = b - 1
	H = Fn2480(m, l0, i)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if H == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	af = Fn2481(m, l0, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto h
	}
i:
	I = h + 8
	if uint32(I) < uint32(B) {
		h = I
		goto z
	}
	j = g
g:
	if j == 131072 {
		d = v
		goto a
	}
	if j != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = ah
	goto l
h:
	j = g & 229375
	goto g
x:
	y = base.I32_wrap_i64(u)
	z = y + 4
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	A = z
	B = z + U<<3
	goto y
j:
	ad = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = ad
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, _consts[101]))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+256))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if o != ab {
		i = f
		goto e
	}
	F = 16
	m.StepsLeft = b - 1
	ac = Fn4385(m, f+F, o, E+F, o)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		i = f
		goto e
	}
	G = l2
	goto j
b:
	m.StepsLeft = b
	return 0
c:
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	m.StepsLeft = b - 1
	Fn2485(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aC
	m.StepsLeft = b - 1
	Fn2485(m, l2, c+8)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	d = -1
	goto a
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aw
	J = int32(uint32(ai)>>18) & 2
	m.StepsLeft = b - 1
	q = Fn2482(m, l0, c - -64, l2, c+56)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if J^q == 2 {
		d = q
		goto a
	}
	if q == -1 {
		goto c
	}
	if J != 0 {
		goto v
	}
	d = 0
	goto a
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = K + 4
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L
	r = L + ak<<3
	goto o
u:
	R = e + 8
	if uint32(R) < uint32(r) {
		e = R
		O = 1
		goto f
	}
	goto c
p:
	ax = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	m.StepsLeft = b - 1
	am = Fn2482(m, l0, c+48, l2, c+40)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	t = am
	goto t
q:
	ap = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	aq = Fn2479(m, l0, ap)
	a = m.M
	b = m.StepsLeft
	s = aq
	goto r
}
func Fn2506(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, G, H, f, k, I, j, s, J, K, L, N, O, g int32
	var t, l, u, v, n, c, P, h, Q, w, R, S, i, o, T, U int32
	var V, W, x, y, X, Y, Z, aa, ab, z, d, p, ac, ad, q, A int32
	var ae, af, ag, ah, ai, aj, r, ak, B, al, C, am, an, D int32
	_ = am
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G
	k = F * 24
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto f
	}
	if H&1 != 0 {
		goto g
	}
	w = 109
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	i = S
	o = R * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto j
	}
	y = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	Fn4441(m, l0+84, X+Y, y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	z = y
	d = ab
	p = aa
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2504(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if ai != 0 {
		goto m
	}
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	D = 24
	f = f + D
	k = k - D
	goto e
c:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ak&1 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	B = Fn4614(m, 40)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.MemoryCopy(m, B, r, int32(40))
	C = B
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	m.StepsLeft = b - 1
	am = Fn4453(m, l0+128, s, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
d:
	r = j
	goto c
f:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if I == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	J = Fn2495(m, l0, j, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if L != 11 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = N&-16781313 | 16777216
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if O&128 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[102]))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 40 <= uint32(t-l) {
		goto q
	}
	u = 56
	v = t - g
	if uint32(v) <= uint32(u) {
		goto r
	}
	n = v
s:
	m.StepsLeft = b - 1
	c = Fn4609(m, n)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[102])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 56
	h = c + 16
t:
	base.MemoryCopy(m, h, j, int32(40))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q | 8
	r = h
	goto c
a:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 40
	h = l
	goto t
r:
	n = u
	goto s
g:
	w = 77
	goto h
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if T != 0 {
		goto u
	}
v:
	x = 24
	i = i + x
	o = o - x
	goto i
u:
	U = *(*int32)(unsafe.Add(a, uint32(i+20)))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn2496(m, U, V, l0, 1, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto v
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	if ac&4 != 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = ad
	A = d + 24
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae != 0 {
		goto y
	}
z:
	z = q
	d = A
	p = p - 1
	goto k
w:
	q = z
	A = d + 16
	goto x
y:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2494(m, af, q, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto z
m:
	m.StepsLeft = b - 1
	Fn2497(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto n
o:
	C = r
	goto p
}
func Fn2578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, j, S, aB, aC, aD, d, T, aE, aF, z, A, aG, U, B, V int32
	var r, s, aH, W, aI, aJ, X, C, Y, D, E, e, aK, Z, F, G int32
	var aa, aL, k, ab, aM, ac, aN, H, t, l, ad, aO, ae, aP, aQ, aR int32
	var I, f, aS, aT, J, aU, aV, aW, g, n, aX, af, ag, K, L, ah int32
	var ai, aY, aZ, aj, u, ak, v, al, a0, am, a1, a2, a3, a4, a5, N int32
	var a6, a7, a8, O, h, a9, ba, P, bb, bc, bd, i, o, be, an, ao int32
	var Q, R, ap, aq, bf, bg, ar, w, as, x, at, bh, au, bi, bj, bk int32
	var bl, bm, c, bn, bo, av, bp, p, bq, br, aw, bs, bt, bu, ax, bv int32
	var bw, bx, y, by, bz, ay, bA, az, bB, q int32
	_ = aE
	aA = m.G0
	j = aA - 16
	m.G0 = j
	S = l0 + 40
	if l2 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aC = Fn4417(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
v:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T == 0 {
		goto w
	}
	z = T
x:
	A = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = *(*int32)(unsafe.Add(a, uint32(A+(aG|z)<<2)))
	if U == -1 {
		goto l
	}
	B = U + A
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V == d {
		D = B
		goto m
	}
	r = B
	s = V
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aH != z) != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != aI {
		goto n
	}
	m.StepsLeft = b - 1
	aJ = Fn6131(m, s+16, d+16, W)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		D = r
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if X == -1 {
		goto l
	}
	C = X + A
	Y = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if Y != d {
		r = C
		s = Y
		goto y
	}
	D = C
m:
	E = D
z:
	if E != 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a7 == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	O = 0
	h = a8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		i = O
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if a9 == 8 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if P != 0 {
		goto D
	}
E:
	bd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = bd
	goto B
b:
	if l2 != 0 {
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bn&64 != 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	av = bo - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
g:
	p = 0
	if c == p {
		q = p
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bq&64 != 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if bs&2 == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bu + ax
	*(*int32)(unsafe.Add(a, uint32(j))) = bt + ax
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8406369, j)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	if bw == 0 {
		goto o
	}
G:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bx&4 == 0 {
		q = p
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if by&64 != 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	ay = bz - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4610(m, y)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
p:
	if c == 11253396 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = p
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return q
h:
	c = e
	goto b
I:
	m.StepsLeft = b - 1
	bl = Fn2571(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = bl
	goto b
q:
	c = 0
	goto b
u:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = aB
	goto v
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	aE = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = aF
	goto x
l:
	E = 0
	goto z
A:
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aK&1 != 0 {
		goto h
	}
	Z = 11252760
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(Z)))
	if F == 0 {
		goto K
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G != 0 {
		goto L
	}
M:
	Z = F + 32
	goto J
N:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == ab {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM&4 == 0 {
		goto O
	}
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aQ == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	I = 0
	f = aR
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		g = I
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if aS == 8 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J != 0 {
		goto S
	}
T:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	f = aW
	goto Q
r:
	goto N
K:
	k = 0
	goto r
L:
	aa = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aa|base.B2i32(aL != 1) != 0 {
		k = aa
		goto r
	}
	goto M
O:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac != 0 {
		goto U
	}
	H = ab
V:
	t = H
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto X
	}
	if k != t {
		goto Y
	}
	ae = 1
Z:
	if ae != 0 {
		goto h
	}
	goto P
U:
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	H = aN
	goto V
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	t = aP
	goto W
X:
	l = k
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 0
	if base.B2i32(l == ad)|base.B2i32(H == l) != 0 {
		ae = base.B2i32(l != ad)
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	l = aO
	goto aa
s:
	m.StepsLeft = b - 1
	Fn2575(m, e, l1, k)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto q
t:
	if N != 0 {
		c = N
		goto b
	}
	goto s
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if a3 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	a4 = Fn2571(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	N = a4
	goto t
ab:
	if g == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l0 != n {
		goto ac
	}
	am = n
ad:
	m.StepsLeft = b - 1
	a1 = Fn2571(m, am, l1, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	N = a1
	goto t
e:
	goto ab
R:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aT
	goto e
S:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != 1 {
		g = I
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aV != 0 {
		g = I
		goto e
	}
	goto T
ac:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aX&1 != 0 {
		goto ae
	}
	aj = n
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(u == l0)
	if u == l0 {
		v = ak
		goto j
	}
	if u != 0 {
		aj = u
		goto af
	}
	v = ak
j:
	al = v
ag:
	if al == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	am = a0
	goto ad
ae:
	af = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if af == 0 {
		goto ah
	}
	ag = af + 1
	K = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = ag - 1
	ah = 0
	ai = base.B2i32(L != ah)
	if L == ah {
		v = ai
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+284))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+K)))
	if aZ != l0 {
		ag = L
		K = K + 4
		goto ai
	}
	v = ai
	goto j
ah:
	al = 0
	goto ag
f:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if bk != 0 {
		goto I
	}
	goto q
aj:
	if i == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if l0 != o {
		goto ak
	}
	au = o
al:
	m.StepsLeft = b - 1
	bi = Fn2571(m, au, l1, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
	goto b
c:
	goto aj
C:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = ba
	goto c
D:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bb != 1 {
		i = O
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bc != 0 {
		i = O
		goto c
	}
	goto E
ak:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if be&1 != 0 {
		goto am
	}
	ar = o
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = base.B2i32(w == l0)
	if w == l0 {
		x = as
		goto k
	}
	if w != 0 {
		ar = w
		goto an
	}
	x = as
k:
	at = x
ao:
	if at == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	au = bh
	goto al
am:
	an = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if an == 0 {
		goto ap
	}
	ao = an + 1
	Q = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = ao - 1
	ap = 0
	aq = base.B2i32(R != ap)
	if R == ap {
		x = aq
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)+284))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+Q)))
	if bg != l0 {
		ao = R
		Q = Q + 4
		goto aq
	}
	x = aq
	goto k
ap:
	at = 0
	goto ao
o:
	q = c
	goto d
F:
	m.StepsLeft = b - 1
	Fn2576(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto G
H:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = az
	*(*int32)(unsafe.Add(a, _consts[104])) = az
	q = p
	goto d
}
func Fn2629(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, c, R, d, S, l, T, t, n, o, u, U, e, v, w, x int32
	var V, p, h, g, y, W, z, X, Y, q, A, B, C, Z, aa, ab int32
	var D, ac, E, F, ad, ae, af, ag, r, s, f, G, ah, H, ai, aj int32
	var i, I, ak, J, K, j, L, al, k, am, N, O, an, ao, P, ap int32
	var aq, ar, as int32
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(R)+188))
	if d == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(S) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&6 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if T != 0 {
		goto g
	}
	if l&4 != 0 {
		goto h
	}
	E = 8502116
i:
	if l&1 != 0 {
		goto j
	}
	F = E
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8505558, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn4547(m, 16, 8451602, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + 1
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if s != 0 {
		goto m
	}
	j = r
	L = r
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	m.StepsLeft = b - 1
	Fn4111(m, d, l0, al, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if j == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N != 0 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	if O != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = j
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = ao - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	if P == 0 {
		goto r
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
g:
	t = 11252760
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	if n == 0 {
		goto t
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o != 0 {
		goto u
	}
v:
	t = n + 32
	goto s
w:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&4 == 0 {
		goto x
	}
	q = w
y:
	if e != 0 {
		goto z
	}
	A = 8484771
A:
	if q&4 != 0 {
		goto B
	}
	B = 8502116
C:
	if q&1 != 0 {
		goto D
	}
	C = B
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if e != 0 {
		goto F
	}
	D = 8581403
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8426825, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
f:
	goto w
t:
	e = 0
	goto f
u:
	u = *(*int32)(unsafe.Add(a, uint32(o)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if u|base.B2i32(U != 1) != 0 {
		e = u
		goto f
	}
	goto v
x:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x != 0 {
		goto H
	}
	p = v
I:
	h = p
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto K
	}
	if e != h {
		goto L
	}
	z = 1
M:
	if z != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = Y
	goto y
H:
	V = *(*int32)(unsafe.Add(a, uint32(x)+12))
	p = V
	goto I
L:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = X
	goto J
K:
	g = e
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 0
	if base.B2i32(g == y)|base.B2i32(p == g) != 0 {
		z = base.B2i32(g != y)
		goto M
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = W
	goto N
z:
	A = 8569694
	goto A
B:
	B = 8480924
	goto C
D:
	C = 8514846
	goto E
F:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = ab + 16
	goto G
b:
	m.StepsLeft = b
	return
h:
	E = 8480924
	goto i
j:
	F = 8514846
	goto k
m:
	if l0 == s {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 0 {
		goto O
	}
	J = s
	K = r
P:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	j = J
	L = K
	goto n
O:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G == 0 {
		i = f
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ah == 1 {
		i = f
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H)+24)))
	if ai == 149 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = H
	*(*int32)(unsafe.Add(a, uint32(f))) = 11253092
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	i = aj
d:
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	J = ak
	K = I
	goto P
o:
	*(*int32)(unsafe.Add(a, uint32(N))) = 11253092
	*(*int32)(unsafe.Add(a, _consts[105])) = L
	goto p
q:
	m.StepsLeft = b - 1
	Fn2766(m, O, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto e
r:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2726(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, av, c, aw, I, ax, n, ay, az, J, aA, aB, K, L, N, O int32
	var aC, e, aD, aE, P, aF, Q, R, aG, S, o, aH, aI, aJ, aK, T int32
	var g, aL, aM, aN, h, U, V, aO, d, aP, W, aQ, aR, p, q, aS int32
	var X, r, Y, i, j, aT, Z, aU, aV, aa, s, ab, t, u, aW, k int32
	var aX, aY, ac, aZ, ad, ae, a0, a1, af, v, ag, a2, a3, a4, f, a5 int32
	var a6, ah, a7, a8, ai, a9, aj, ak, w, x, y, z, ba, bb, al, am int32
	var A, an, B, l, bc, bd, ao, be, ap, bf, bg, aq, bh, ar, as, C int32
	var D, E, F, bi, bj, at, au, G int32
	_ = aQ
	H = 0
	av = m.G0
	c = av - 16
	m.G0 = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw != 2 {
		goto q
	}
	n = l0 - -64
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ay == 6 {
		goto r
	}
	J = 2
	m.StepsLeft = b - 1
	aA = Fn2829(m, n, c+12, J)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto e
	}
	K = 4
	L = n
	N = J
	O = 9
s:
	m.StepsLeft = b - 1
	Fn2807(m, O, N, 0, K, L)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	e = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch aD - 6 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q == 10 {
		goto v
	}
	S = e
	o = Q
w:
	switch o {
	case 0:
		T = 8464064
		goto f
	default:
	case 2:
		goto x
	case 3:
		goto y
	case 8:
		goto z
	}
	m.StepsLeft = b - 1
	aK = Fn2802(m, o)
	a = m.M
	b = m.StepsLeft
	g = aK
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
q:
	I = 2
	m.StepsLeft = b - 1
	Fn2806(m, I, I)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		K = 0
		L = H
		N = H
		O = 1
		goto s
	}
a:
	m.StepsLeft = b
	return
r:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	goto e
g:
	U = 0
	V = h + 40
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn4417(m, aO, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W == 0 {
		goto A
	}
	p = W
B:
	q = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = *(*int32)(unsafe.Add(a, uint32(q+(aS|p)<<2)))
	if X == -1 {
		goto h
	}
	r = X + q
	Y = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if Y == d {
		t = r
		goto i
	}
	i = r
	j = Y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aT != p) != 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != aU {
		goto j
	}
	m.StepsLeft = b - 1
	aV = Fn6131(m, j+16, d+16, Z)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		t = i
		goto i
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aa == -1 {
		goto h
	}
	s = aa + q
	ab = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ab != d {
		i = s
		j = ab
		goto C
	}
	t = s
i:
	u = t
D:
	if u != 0 {
		goto E
	}
	k = U
F:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aX&64 != 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aY - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k != 0 {
		goto G
	}
	if ad == 8 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, _consts[106]))
	if h != bg {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bh != 8 {
		goto c
	}
	ar = aq + 16
	as = 8490361
	if ar == as {
		goto I
	}
	C = ar
	D = as
	E = 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto K
	}
	F = 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[7]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[7]))))
	if at == au {
		C = C + F
		D = D + F
		E = E - F
		goto J
	}
	G = at - au
l:
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
u:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	h = aN
	goto g
t:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	P = Fn4116(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if P != 0 {
		h = P
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	S = R + 8
	o = aG
	goto w
f:
	g = T
	goto d
y:
	T = 8477836
	goto f
x:
	g = 8481809
	goto d
z:
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	g = aJ + 16
	goto d
A:
	m.StepsLeft = b - 1
	aQ = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = aR
	goto B
h:
	u = 0
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	k = aW
	goto F
G:
	ae = 3
	if ad == 8 {
		v = ae
		goto m
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a0&4 == 0 {
		v = ae
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a1 == h {
		goto L
	}
	af = 2
M:
	v = af
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto b
L:
	af = 3
	goto M
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+60))
	m.StepsLeft = b - 1
	f = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, c+8, a2, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if a6&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	ah = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, _consts[106]))
	if a7 != a8 {
		B = ah
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if a9 != 8 {
		B = ah
		goto n
	}
	aj = ai + 16
	ak = 8490361
	if aj == ak {
		goto N
	}
	w = aj
	x = ak
	y = 8
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto P
	}
	z = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[7]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[7]))))
	if al == am {
		w = w + z
		x = x + z
		y = y - z
		goto O
	}
	A = al - am
o:
	if A != 0 {
		goto Q
	}
	an = 3
R:
	B = an
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bc&64 != 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = bd - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
p:
	if f == 11253396 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
N:
	A = 0
	goto o
P:
	A = 0
	goto o
Q:
	an = 2
	goto R
S:
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ap
	*(*int32)(unsafe.Add(a, _consts[104])) = ap
	goto b
I:
	G = 0
	goto l
K:
	G = 0
	goto l
}
func Fn2936(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, j, an, ao, e, ap, z, aq, ar, as, A, B, C, o, at int32
	var p, au, av, c, D, E, F, G, aw, ax, q, f, ay, H, I, J int32
	var az, r, K, aA, k, aB, L, N, O, P, aC, aD, s, g, aE, Q int32
	var R, S, aF, t, T, aG, l, aH, U, V, W, X, aI, aJ, u, h int32
	var aK, Y, Z, aa, aL, v, ab, aM, n, aN, ac, ad, w, aO, aP, ae int32
	var aQ, af, aR, aS, aT, aU, aV, aW, aX, ag, aY, ah, ai, i, aZ, aj int32
	var a0, ak, a1, a2, al, a3, a4, am, x, a5, a6, a7 int32
	var a8, a9, ba int64
	_ = a4
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	j = (y + 52) & 255
	an = *(*int32)(unsafe.Add(a, _consts[107]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = j + ap + 3
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ar != 1 {
		goto l
	}
	C = z
m:
	o = C << 4
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(at-p) < uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = p + o
	c = p
	D = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	switch y - 205 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, _consts[2])) = c
	ad = l0 + aq
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if w&1 != 0 {
		goto r
	}
	ae = w
s:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aQ == 1 {
		goto t
	}
	af = 11164416
u:
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn284(m, c, ae+aR<<2)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+52))
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32))(m, c, ad)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[108]))
	if aV == c {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	if aX == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	if aY == 149 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11253092
d:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ah != 0 {
		goto x
	}
y:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a3&4 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	m.StepsLeft = b
	return
l:
	as = *(*int32)(unsafe.Add(a, uint32(e)+56))
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(A) < uint32(j) {
		goto A
	}
	B = j
B:
	C = as + z - B
	goto m
A:
	B = A
	goto B
n:
	m.StepsLeft = b - 1
	au = Fn2920(m, o)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av == 0 {
		c = au
		D = 262144
		goto o
	}
a:
	m.StepsLeft = b
	return
b:
	V = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	X = d + 4
	if base.I32_popcnt(W) != 1 {
		u = V
		goto e
	}
	switch base.I32_ctz(W) {
	case 0:
		goto C
	case 1, 2, 3:
		goto D
	default:
		u = V
	}
e:
	h = u
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aK == 0 {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Y&65280 == 0 {
		n = h
		goto f
	}
	if Y&255 == 10 {
		goto G
	}
	v = h
H:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	n = v
f:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c+0)+48)) = ba
	ac = aN
I:
	*(*int32)(unsafe.Add(a, uint32(c+0)+56)) = ac
	goto q
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	O = d + 8
	P = 0
	if base.I32_popcnt(N) != 1 {
		s = P
		goto g
	}
	switch base.I32_ctz(N) {
	case 0:
		goto J
	case 1, 2, 3:
		goto K
	default:
		s = P
	}
g:
	g = s
L:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aE == 0 {
		goto M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q&65280 == 0 {
		l = g
		goto h
	}
	if Q&255 == 10 {
		goto N
	}
	t = g
O:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
	l = t
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c+16)+48)) = a9
	U = aH
P:
	*(*int32)(unsafe.Add(a, uint32(c+16)+56)) = U
	goto b
p:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	F = d + 32
	G = 0
	if base.I32_popcnt(E) != 1 {
		q = G
		goto i
	}
	switch base.I32_ctz(E) {
	case 0:
		goto Q
	case 1, 2, 3:
		goto R
	default:
		q = G
	}
i:
	f = q
S:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay == 0 {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H&65280 == 0 {
		k = f
		goto j
	}
	if H&255 == 10 {
		goto U
	}
	r = f
V:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
	k = r
j:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c+32)+48)) = a8
	L = aB
W:
	*(*int32)(unsafe.Add(a, uint32(c+32)+56)) = L
	goto c
R:
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	q = l0 + ax
	goto i
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	f = aw
	goto S
T:
	L = 1
	goto W
U:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = I + 8
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if az == 0 {
		k = J
		goto j
	}
	r = J
	goto V
K:
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	s = l0 + aD
	goto g
J:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	g = aC
	goto L
M:
	U = 1
	goto P
N:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = R + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if aF == 0 {
		l = S
		goto h
	}
	t = S
	goto O
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	u = l0 + aJ
	goto e
C:
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	h = aI
	goto E
F:
	ac = 1
	goto I
G:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = Z + 8
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aL == 0 {
		n = aa
		goto f
	}
	v = aa
	goto H
r:
	aO = *(*int32)(unsafe.Add(a, _consts[109]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+w)))
	ae = aP
	goto s
t:
	af = 11164420
	goto u
v:
	m.StepsLeft = b - 1
	Fn288(m, c, ad)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto w
x:
	ai = ah
	i = c + 48
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if aZ == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
k:
	al = ai - 1
	if al != 0 {
		ai = al
		i = i + 16
		goto X
	}
	goto y
z:
	a4 = 11252752
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, uint32(am)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[1])) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = a6
	*(*int32)(unsafe.Add(a, _consts[3])) = x
	m.StepsLeft = b - 1
	Fn4610(m, am)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	case 5:
		goto n
	case 9:
		goto o
	}
	m.StepsLeft = b - 1
	Fn3443(m, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 1
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 4
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 4
d:
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = T
	m.StepsLeft = b
	return 4
c:
	m.StepsLeft = b - 1
	Fn4478(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if K&64 == 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn2954(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&64 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	switch l {
	case 0:
		goto c
	case 1:
		goto d
	default:
		goto b
	}
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if C&64 == 0 {
		goto r
	}
s:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto u
	}
	d = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(d)) == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	switch j {
	case 0:
		goto c
	case 1:
		goto f
	default:
		goto b
	}
g:
	if h&64 == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&64 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	switch i {
	case 0:
		goto c
	case 1:
		goto h
	default:
		goto b
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = v
	goto g
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&64 == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	Fn2956(m, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&64 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	switch g {
	case 0:
		goto c
	case 1:
		goto i
	default:
		goto b
	}
z:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	goto A
a:
	m.StepsLeft = b
	return 0
i:
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if u == 0 {
		h = f
		goto g
	}
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	goto y
h:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	m.StepsLeft = b
	return 6
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
	goto s
t:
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
u:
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
		goto B
	}
	o = e
C:
	d = base.I32_trunc_sat_f64_u(o)
	goto e
B:
	o = base.F64_add(base.F64_ceil(e), n)
	goto C
v:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto w
f:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	if J != 0 {
		goto D
	}
	k = 4
E:
	m.StepsLeft = b
	return k
D:
	k = 1
	goto E
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	goto q
}
func Fn3031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, i, G, d, c, h, H, n, I, J, o, K, L, p, q int32
	var N, r, O, s, t, e, P, Q, u, R, v, w, S, x, T, y int32
	var g, U, z, j, V, A, W, B, X, Y, C, Z, aa, ab, ac, k int32
	var ad, D, ae, E, af, ag, ah, ai, aj, f int32
	_ = aa
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	aa = Fn4384(m, l0+Z, i, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ad == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ae - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ah
b:
	m.StepsLeft = b
	return f + 28
d:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = l1
	goto b
g:
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8454345, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = q & N & 512
	if q&64 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O != 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(-25-s) < uint32(h) {
		goto g
	}
	t = h + s
	m.StepsLeft = b - 1
	e = Fn4611(m, c, t&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = Q & -513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = R + 1
	if v != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u | r
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + S
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	f = l1
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + H
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
	o = 262
l:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		f = l1
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		f = l1
		goto b
	}
	goto d
k:
	o = 6
	goto l
e:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = T + h
	m.StepsLeft = b - 1
	g = Fn4609(m, y&-8+24)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	z = g + 16
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto m
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = V + 1
	if A != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r | 22
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + W
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 262
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		f = l1
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto d
	}
	f = l1
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	w = 16
	base.MemoryCopy(m, e+h+w, d+w, v)
	goto j
m:
	base.MemoryCopy(m, z, c+16, j)
	goto n
o:
	base.MemoryCopy(m, z+j, d+16, A)
	goto p
}
func Fn3207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, g, p, q, P, e, r, s, Q, t, u, R, h, S, T int32
	var i, U, V, j, W, v, X, w, Y, Z, aa, ab, ac, ad, ae, x int32
	var c, af, ag, y, ah, ai, aj, z, ak, al, A, d, B, C, D, am int32
	var k, E, an, f, ao, F, ap, aq, l, ar, G, as, H, at, au, av int32
	var n, aw, I, ax, J, ay, az, aA, o, aB, K, aC, L, aD, aE, aF int32
	var aG int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p == 12 {
		goto k
	}
	e = g
	r = p
l:
	switch r&255 - 8 {
	case 0:
		t = e
		goto d
	default:
	case 2:
		goto m
	}
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, e, l0+ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto e
	}
	d = 11252440
o:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B&65280 == 0 {
		f = d
		goto f
	}
	if B&255 == 10 {
		goto p
	}
	k = d
q:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = an + 1
	f = k
f:
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(F))) = aG
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ar == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	H = as - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aw == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ax - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aB == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aC - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF + 56
i:
	af = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	m.StepsLeft = b - 1
	y = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, x, l0+N, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ai&64 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	A = 0
	if base.B2i32(al == A)|base.B2i32(y == A) != 0 {
		goto e
	}
	d = y
	goto o
d:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i != 0 {
		x = i
		c = i
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if W == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if Q != 8 {
		goto n
	}
	t = s + 8
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	e = q
	r = P
	goto l
r:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	x = T
	c = 0
	goto i
a:
	m.StepsLeft = b
	return 0
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if am == 0 {
		f = D
		goto f
	}
	k = D
	goto q
}
func Fn3208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, g, q, r, R, e, s, t, S, u, v, T, h, U, V int32
	var i, W, X, j, Y, w, Z, x, aa, ab, ac, ad, ae, af, ag, y int32
	var c, k, ah, ai, z, aj, ak, A, al, am, an, B, ao, ap, C, d int32
	var D, E, F, aq, l, G, ar, f, as, H, at, au, n, av, I, aw int32
	var J, ax, ay, az, o, aA, K, aB, L, aC, aD, aE, p, aF, N, aG int32
	var O, aH, aI, aJ int32
	var aK int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + Q
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q == 12 {
		goto k
	}
	e = g
	s = q
l:
	switch s&255 - 8 {
	case 0:
		u = e
		goto d
	default:
	case 2:
		goto m
	}
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3201(m, e, l0+ae, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 0 {
		goto e
	}
	d = 11252440
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D&65280 == 0 {
		f = d
		goto f
	}
	if D&255 == 10 {
		goto p
	}
	l = d
q:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ar + 1
	f = l
f:
	aK = *(*int64)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(H))) = aK
e:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if av == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aw - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aA == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aB - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aF == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aG - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aJ + 56
i:
	k = l0 + P
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ah == 10 {
		goto r
	}
	z = k
s:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	m.StepsLeft = b - 1
	A = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, y, z, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	B = an - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	C = 0
	if base.B2i32(ap == C)|base.B2i32(A == C) != 0 {
		goto e
	}
	d = A
	goto o
d:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if U == 6 {
		goto t
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if i != 0 {
		y = i
		c = i
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac&6 == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ad)+8)) = 0
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if S != 8 {
		goto n
	}
	u = t + 8
	goto d
k:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	e = r
	s = R
	goto l
t:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	y = V
	c = 0
	goto i
a:
	m.StepsLeft = b
	return 0
r:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	z = ai + 8
	goto s
p:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = E + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if aq == 0 {
		f = F
		goto f
	}
	l = F
	goto q
}
func Fn3211(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, g, o, p, T, e, q, r, U, s, t, u, v, w, V int32
	var W, h, x, X, y, z, Y, Z, A, aa, ab, i, ac, ad, j, ae int32
	var B, af, C, ag, ah, ai, aj, D, c, ak, al, E, am, an, ao, F int32
	var ap, aq, G, d, H, I, J, ar, k, K, as, f, at, L, au, av int32
	var l, aw, N, ax, O, ay, az, aA, n, aB, P, aC, Q, aD, aE, aF int32
	var aG int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + S
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 12 {
		goto j
	}
	e = g
	q = o
k:
	switch q&255 - 8 {
	case 0:
		s = e
		goto d
	default:
	case 2:
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + y
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if Y != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn2963(m, y, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 11252440
o:
	m.StepsLeft = b - 1
	Fn3201(m, e, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto e
	}
	d = 11252440
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H&65280 == 0 {
		f = d
		goto f
	}
	if H&255 == 10 {
		goto q
	}
	k = d
r:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
	f = k
f:
	aG = *(*int64)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + at
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(L))) = aG
e:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aw == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aB == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aC - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aF + 56
h:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+20))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	m.StepsLeft = b - 1
	E = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, D, l0+R, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	G = 0
	if base.B2i32(aq == G)|base.B2i32(E == G) != 0 {
		goto e
	}
	d = E
	goto p
s:
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i != 0 {
		D = i
		c = i
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ae == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	C = af - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn2963(m, u, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	h = 11252440
	x = W
u:
	if x&255 != 6 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	D = X
	c = 0
	goto h
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if U != 8 {
		goto m
	}
	s = r + 8
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = T
	goto k
t:
	h = v
	x = w
	goto u
a:
	m.StepsLeft = b
	return 0
n:
	A = z
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = I + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if ar == 0 {
		f = J
		goto f
	}
	k = J
	goto r
}
func Fn3239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, q, H, I, J, r, K, s, t, u, v, L, N, i, O int32
	var w, P, x, Q, R, S, T, U, d, y, V, h, z, W, j, X int32
	var Y, k, Z, A, aa, B, ab, ac, ad, ae, l, af, ag, ah, ai, aj int32
	var C, ak, n, al, g, am, e, an, o, ao, ap, p, D, aq, f, ar int32
	var E, as, at, au, av, F int32
	var aw int64
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if H != 1 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch I {
	case 0:
		goto j
	case 1:
		goto e
	default:
	}
d:
	u = c + 12
	m.StepsLeft = b - 1
	v = Fn2961(m, u, q, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if v != 0 {
		d = v
		y = u
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	x = P - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 != 0 {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = U
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return F
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + V
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if W&33554431 != 0 {
		goto n
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ad == 0 {
		g = d
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae == 10 {
		goto o
	}
	n = d
p:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	g = n
h:
	aw = *(*int64)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(g))) = aw
	e = g
b:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ap
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if D&65280 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if at&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = av + 56
	goto m
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = K + q
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if t == 0 {
		goto d
	}
	d = t
	y = s + 8
	goto f
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = 1
	if uint32(r) < uint32(J&15-r) {
		goto d
	}
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto l
n:
	m.StepsLeft = b - 1
	j = Fn3202(m, z, d, h, c+8, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Z == 0 {
		e = j
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aa - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		e = j
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = j
	goto b
o:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if af != 0 {
		goto r
	}
	C = l + 8
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if ak == 0 {
		g = C
		goto h
	}
	n = C
	goto p
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.StepsLeft = b - 1
	ai = Fn2966(m, d, h, 2, int32(uint32(ah)>>31), c+8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto b
q:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn2961(m, t, p, 1, l1, l0)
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
	Fn4321(m, h)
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
	Fn2963(m, x, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = 11252440
	goto n
o:
	m.StepsLeft = b - 1
	S = Fn3202(m, w, d, f, c+8, l0)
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
	Z = Fn2966(m, d, f, z, int32(uint32(Y)>>31), c+z)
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
	Fn4336(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3261(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, G, H, e, g, s, j, t, I, J, c, K, u, L, v int32
	var k, w, N, O, l, P, Q, h, R, x, n, y, S, T, U, V int32
	var d, z, W, X, Y, Z, aa, f, ab, o, ac, ad, p, A, ae, af int32
	var ag, ah, ai, q, aj, B, ak, C, al, am, an, r, ao, D, ap, E int32
	var aq, ar, as int32
	_ = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 12 {
		goto i
	}
	e = i
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if j&6 != 0 {
		goto k
	}
	if j != 8 {
		goto l
	}
	t = l0 + g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if I != 0 {
		c = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn2963(m, g, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = 11252440
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch K - 8 {
	case 0:
		v = e
		goto f
	default:
	case 2:
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn3201(m, e, s, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ah&6 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aj == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ak - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ao == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ap - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4336(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return as + 56
i:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	e = H
	goto j
k:
	c = l0 + g
	goto c
l:
	if j != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	l = N + O
	P = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	h = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, w, 2, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3263(m, k, w, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
m:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if L != 8 {
		goto n
	}
	v = u + 8
	goto f
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x != 15 {
		goto p
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto b
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ad
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if A&65280 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[111])))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = d
	goto e
p:
	if x != 10 {
		d = h
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	y = n + 8
	S = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if S == 0 {
		d = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn3243(m, n, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = y
	goto e
q:
	m.StepsLeft = b - 1
	Fn3262(m, z, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = d
	goto e
}
func Fn3267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, F, d, G, j, h, k, v, H, I, c, l, J, K, n, L int32
	var N, O, o, e, P, Q, i, R, w, p, x, S, T, U, V, f int32
	var y, W, X, Y, Z, aa, g, ab, q, ac, ad, r, z, ae, af, ag int32
	var ah, A, ai, aj, ak, s, al, B, am, C, an, ao, ap, t, aq, D int32
	var ar, E, as, at, au int32
	_ = Z
	u = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + G
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto j
	}
	if k != 8 {
		goto k
	}
	v = l0 + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if H != 0 {
		c = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, h, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 11252440
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	n = Fn4358(m, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		o = n
		e = n
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aj&6 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if al == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aq == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ar - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4336(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
h:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return au + 56
j:
	c = l0 + h
	goto d
k:
	if k != 1 {
		c = u
		goto d
	}
	c = h
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	i = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3263(m, l, o, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	o = K
	e = 0
	goto g
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w != 15 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto c
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ad
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if z&65280 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[111])))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = f
	goto f
n:
	if w != 10 {
		f = i
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	x = p + 8
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if S == 0 {
		f = x
		goto i
	}
	m.StepsLeft = b - 1
	Fn3243(m, p, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = x
	goto f
o:
	m.StepsLeft = b - 1
	Fn3262(m, y, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = f
	goto f
}
func Fn3268(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, d, u, v, F, G, h, i, k, w, H, I, c, l, J int32
	var K, n, L, N, O, o, e, P, Q, j, R, x, p, y, S, T int32
	var U, V, f, z, W, X, Y, Z, aa, g, ab, q, ac, ad, r, A int32
	var ae, af, ag, ah, B, ai, aj, ak, s, al, C, am, D, an, ao, ap int32
	_ = Z
	t = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	F = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if F == t {
		goto i
	}
	h = v
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 != 0 {
		goto k
	}
	if k != 8 {
		goto l
	}
	w = l0 + i
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if H != 0 {
		c = w
		goto d
	}
	m.StepsLeft = b - 1
	Fn2963(m, i, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = 11252440
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	n = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		o = n
		e = n
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aj&6 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if al == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	D = am - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4336(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ap + 56
i:
	m.StepsLeft = b - 1
	Fn2963(m, u, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		h = 11252440
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	c = l0 + i
	goto d
l:
	if k != 1 {
		c = 0
		goto d
	}
	c = i
	goto d
g:
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	j = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if j != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3263(m, l, o, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	if e == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	o = K
	e = 0
	goto g
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if x != 15 {
		goto o
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto c
f:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ad
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if A&65280 == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[111])))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = f
	goto f
o:
	if x != 10 {
		f = j
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	y = p + 8
	S = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if S == 0 {
		f = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn3243(m, p, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = y
	goto f
p:
	m.StepsLeft = b - 1
	Fn3262(m, z, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = f
	goto f
}
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, E, c, h, F, G, r, H, f, l, s, I, J, n, K, t int32
	var L, N, g, O, P, i, Q, R, S, T, U, u, o, V, W, v int32
	var X, w, Y, j, Z, aa, ab, ac, ad, ae, af, ag, x, ah, ai, e int32
	var aj, p, ak, al, q, y, am, d, an, z, ao, A, ap, B, aq, C int32
	var D, ar int32
	var as int64
	k = 0
	E = m.G0
	c = E - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	r = Fn4361(m, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = r
	l = r
k:
	s = c + 32
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	n = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l, 1, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if U != 15 {
		u = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if V&64 != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	w = 11252440
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch Y - 12 {
	case 0:
		goto m
	default:
	case 3:
		e = w
		goto c
	}
	x = 0
	m.StepsLeft = b - 1
	Fn4551(m, x, 8409668, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = w
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aj == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = l4 + al
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if y&65280 == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	z = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A == 26 {
		goto o
	}
	C = d
	D = A
p:
	if D&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
	l = G
	goto k
a:
	m.StepsLeft = b
	return
l:
	t = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	g = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, l, 1, s, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == t {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	if T == 0 {
		u = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if P != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != 1 {
		goto b
	}
	as = *(*int64)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if Z&1 == 0 {
		goto h
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aa == 10 {
		goto h
	}
	m.StepsLeft = b - 1
	ab = Fn3274(m, j, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = ab
	goto c
h:
	if o == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ad&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ae = Fn3307(m, o, j, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = ae
	goto c
i:
	m.StepsLeft = b - 1
	Fn3275(m, j, l2, c+12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = j
	goto c
n:
	m.StepsLeft = b - 1
	Fn4336(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ap&2 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = B
	D = aq
	goto p
}
func Fn3349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, c, g, z, A, B, C, j, D, E, F, e, G, H, I int32
	var J, f, K, k, l, h, L, n, N, O, o, P, p, Q, R, q int32
	var S, T, U, V, W, X, i, Y, Z, aa, ab, r, ac, ad, s, ae int32
	var af, ag, ah, t, ai, aj, u, ak, al int32
	var am, an, v, w, x float64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + y
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch g - 4 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == g {
		goto i
	}
	if g == 7 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	U = Fn2630(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch W - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto k
	case 6:
		goto l
	}
c:
	m.StepsLeft = b - 1
	s = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = s
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	m.StepsLeft = b - 1
	t = Fn4455(m, s, ah, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aj == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
b:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return al + 28
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	I = Fn4361(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&64 != 0 {
		goto n
	}
	k = 262
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	goto b
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 5 {
		goto p
	}
	m.StepsLeft = b - 1
	an = Fn4360(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	v = an
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(d))) = v
	goto b
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 4 {
		goto r
	}
	m.StepsLeft = b - 1
	B = Fn4350(m, c, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = A
	goto s
a:
	m.StepsLeft = b
	return 0
p:
	am = *(*float64)(unsafe.Add(a, uint32(c)))
	v = am
	goto q
m:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		f = e
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	f = e
	goto d
n:
	k = 6
	goto o
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if n&65280 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	goto b
j:
	switch l - 1 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	}
e:
	m.StepsLeft = b - 1
	o = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	p = Fn4464(m, o, 0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if R == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 10170688
	goto b
u:
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(w, w) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4353(m, 7)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
k:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(x, x) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4353(m, 8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
l:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i = Fn4507(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&64 != 0 {
		goto v
	}
	r = i
w:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = r
	goto b
v:
	m.StepsLeft = b - 1
	aa = Fn4449(m, i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = aa
	goto w
}
func Fn3384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, f, n, g, d, o, c, h, y, z, p, j, A, B, C, D int32
	var k, E, F, q, r, G, l, s, H, i, I, e, J, K, L, t int32
	var N, O, u, P, Q, R, S, v, T, w, U, V, W, X int32
	var Y, Z, aa int64
	x = m.G0
	f = x - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6|base.B2i32(g == 8) == 0 {
		goto g
	}
	d = l0 + n
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
	c = f
i:
	if g == 8 {
		goto j
	}
	if g&3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if base.B2i32(p&65280 == 0)|base.B2i32(A != 1) != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, _consts[108]))
	if Q == l0 {
		goto l
	}
e:
	if c != f {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if S == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	w = T - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	W = Fn3383(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return W
g:
	if g != 1 {
		d = 0
		goto d
	}
	d = n
	goto d
h:
	c = o
	goto i
k:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J == 10 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aa
	goto a
n:
	if h&65280 == 0 {
		i = d
		goto f
	}
	if h&255 != 10 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if G == 0 {
		i = r
		goto f
	}
	l = r
p:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	i = l
f:
	Y = *(*int64)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Y
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
o:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if C&4097 != 0 {
		l = d
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if E&-1008 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4321(m, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto r
m:
	Z = *(*int64)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Z
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto s
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if O == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	goto a
s:
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
l:
	m.StepsLeft = b - 1
	Fn288(m, l0, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn3395(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn2982(m, p, G, g+12, H+I)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+u<<4)+11)))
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
	e = Fn4588(m)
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
	Fn4336(m, af)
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
	Fn4336(m, O)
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
	Fn4605(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3405(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = Fn2846(m, f, t)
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
	Fn2975(m, c)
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
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ag-q) < uint32(p) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = q + p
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
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(X-d) < uint32(l) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = d + l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10154368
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
	k = Fn4125(m, G, H, 512)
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
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	if V == 0 {
		goto p
	}
	goto c
q:
	m.StepsLeft = b - 1
	g = Fn2920(m, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10154368
	j = g
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, _consts[109]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+n)))
	x = aa
	goto k
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+56))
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
	ah = Fn2920(m, p)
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
func Fn3417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, k, d, J, v, K, L, e, N, f, q, r, O, o, w, l int32
	var P, s, t, x, y, h, p, Q, R, z, i, S, T, U, V, W int32
	var X, A, Y, B, Z, aa, ab, ac, ad, ae, n, af, ag, ah, ai, aj int32
	var ak, j, al, am, an, ao, ap, aq, C, ar, D, as, at, g, E, au int32
	var av, aw, ax, ay, F int32
	var c, G, u, H float64
	_, _ = an, aw
	I = m.G0
	k = I - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if J != 0 {
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch N {
	case 0:
		goto l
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
	case 6:
		goto r
	default:
	case 9:
		goto s
	case 10:
		goto t
	}
	m.StepsLeft = b - 1
	Fn3443(m, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aq == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ay + 28
u:
	m.G0 = k + 16
	m.StepsLeft = b
	return F
i:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
	goto j
f:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	m.StepsLeft = b - 1
	aw = Fn4467(m, av, E, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	E = g
	goto f
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	m.StepsLeft = b - 1
	an = Fn4453(m, am, j, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	j = ak
	goto c
s:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	g = ai
	goto b
o:
	g = 1
	goto b
n:
	g = 0
	goto b
q:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto v
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto w
	}
	n = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = n
	goto b
m:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	if W != 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, _consts[29]))
	j = ac
	goto c
t:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	e = U + 8
	goto k
p:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	g = T
	goto b
r:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < q {
		j = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q <= 47 {
		goto y
	}
z:
	o = f + 16
	w = k + 12
	l = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(P == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = l
		goto d
	}
	x = r - s
	y = 10
	if base.B2i32(y < x)|base.B2i32(x == y)&base.B2i32(51 <= t) != 0 {
		i = l
		goto d
	}
	h = t - 48
	p = s + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	if r == p {
		goto B
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	z = (R - 48) & 255
	if 9 < uint32(z) {
		i = l
		goto d
	}
	h = h*10 + z
	p = p + 1
	goto A
y:
	if q != 45 {
		j = f
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((O-58)&255) < 246 {
		j = f
		goto c
	}
	goto z
C:
	if i == 0 {
		j = f
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = S
	goto f
d:
	goto C
B:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Q == 45 {
		goto D
	}
	if h < 0 {
		i = l
		goto d
	}
E:
	i = 1
	goto d
D:
	if h-1 < 0 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - h
	goto E
a:
	m.StepsLeft = b
	return 0
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if X == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Y - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ab
	goto u
v:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 0
	goto g
w:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	G = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto F
	}
	H = u
G:
	n = base.I32_trunc_sat_f64_u(H)
	goto g
F:
	H = base.F64_add(base.F64_ceil(u), G)
	goto G
}
func Fn3421(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, j, L, N, e, d, O, f, q, r, P, o, w, k, Q, s int32
	var t, x, y, h, p, R, S, z, i, T, U, V, W, X, Y, A int32
	var Z, B, aa, ab, ac, ad, l, ae, af, ag, ah, ai, aj, n, ak, al int32
	var am, an, ao, ap, C, aq, D, ar, as, g, E, at, au, av, aw, ax int32
	var u, ay, F, az, G, aA, aB, aC, H int32
	var c, I, v, J float64
	_, _ = ag, av
	K = m.G0
	j = K - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + N
	d = l0 + L
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch O - 1 {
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
	default:
	case 8:
		goto q
	case 9:
		goto r
	}
	m.StepsLeft = b - 1
	Fn3443(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ap == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aq - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if ay == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	G = az - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4336(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = aC + 28
s:
	m.G0 = j + 16
	m.StepsLeft = b
	return H
g:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	m.StepsLeft = b - 1
	av = Fn4467(m, au, E, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	E = g
	goto g
q:
	m.StepsLeft = b - 1
	Fn2954(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	g = an
	goto b
m:
	g = 1
	goto b
l:
	g = 0
	goto b
o:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(c)
h:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = n
	goto b
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	m.StepsLeft = b - 1
	ag = Fn4453(m, af, l, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
k:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	if X != 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, _consts[29]))
	l = ad
	goto d
r:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	d = V + 8
	goto j
n:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	g = U
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < q {
		l = f
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q <= 47 {
		goto w
	}
x:
	o = f + 16
	w = j + 12
	k = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(Q == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = k
		goto c
	}
	x = r - s
	y = 10
	if base.B2i32(y < x)|base.B2i32(x == y)&base.B2i32(51 <= t) != 0 {
		i = k
		goto c
	}
	h = t - 48
	p = s + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	if r == p {
		goto z
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	z = (S - 48) & 255
	if 9 < uint32(z) {
		i = k
		goto c
	}
	h = h*10 + z
	p = p + 1
	goto y
w:
	if q != 45 {
		l = f
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((P-58)&255) < 246 {
		l = f
		goto d
	}
	goto x
A:
	if i == 0 {
		l = f
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = T
	goto g
c:
	goto A
z:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if R == 45 {
		goto B
	}
	if h < 0 {
		i = k
		goto c
	}
C:
	i = 1
	goto c
B:
	if h-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - h
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Y == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Z - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ac
	goto s
t:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = 0
	goto h
u:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), I)), c)
	if base.F64_lt(v, float64(0)) != 0 {
		goto D
	}
	J = v
E:
	n = base.I32_trunc_sat_f64_u(J)
	goto h
D:
	J = base.F64_add(base.F64_ceil(v), I)
	goto E
}
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, k, I, J, e, d, K, f, q, r, L, o, v, l, N, s int32
	var t, w, x, h, p, O, P, y, i, Q, R, S, T, U, V, z int32
	var W, A, X, Y, Z, aa, ab, ac, n, ad, ae, af, ag, ah, ai, j int32
	var aj, ak, al, am, an, ao, B, ap, C, aq, ar, g, D, as, at, au int32
	var av, aw, E int32
	var c, F, u, G float64
	_, _ = al, au
	H = m.G0
	k = H - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + J
	d = l0 + I
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch K {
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
	case 9:
		goto q
	case 10:
		goto r
	}
	m.StepsLeft = b - 1
	Fn3443(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ao == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = aw + 28
s:
	m.G0 = k + 16
	m.StepsLeft = b
	return E
f:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0+as)))
	m.StepsLeft = b - 1
	au = Fn4467(m, at, D, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	D = g
	goto f
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	m.StepsLeft = b - 1
	al = Fn4453(m, ak, j, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[29]))
	j = ai
	goto c
q:
	m.StepsLeft = b - 1
	Fn2954(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	g = ag
	goto b
m:
	g = 1
	goto b
l:
	g = 0
	goto b
o:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto t
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto u
	}
	n = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) != 0 {
		g = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = n
	goto b
k:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	if U != 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, _consts[29]))
	j = aa
	goto c
r:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	d = S + 8
	goto i
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	g = R
	goto b
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < q {
		j = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q <= 47 {
		goto w
	}
x:
	o = f + 16
	v = k + 12
	l = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	s = base.B2i32(N == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(o+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = l
		goto d
	}
	w = r - s
	x = 10
	if base.B2i32(x < w)|base.B2i32(w == x)&base.B2i32(51 <= t) != 0 {
		i = l
		goto d
	}
	h = t - 48
	p = s + 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	if r == p {
		goto z
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	y = (P - 48) & 255
	if 9 < uint32(y) {
		i = l
		goto d
	}
	h = h*10 + y
	p = p + 1
	goto y
w:
	if q != 45 {
		j = f
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((L-58)&255) < 246 {
		j = f
		goto c
	}
	goto x
A:
	if i == 0 {
		j = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = Q
	goto f
d:
	goto A
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O == 45 {
		goto B
	}
	if h < 0 {
		i = l
		goto d
	}
C:
	i = 1
	goto d
B:
	if h-1 < 0 {
		i = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - h
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if V == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = 0
	goto g
u:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), F)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto D
	}
	G = u
E:
	n = base.I32_trunc_sat_f64_u(G)
	goto g
D:
	G = base.F64_add(base.F64_ceil(u), F)
	goto E
}
func Fn3457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, D, i, o, p, q, r, s, l, E, F, t, j, u, G, v int32
	var H, I, J, w, K, x, L, N, g, f, O, y, P, Q, R, S int32
	var d, T, z, U, V, W, X, Y, Z, aa, ab, k, ac, ad, ae, A int32
	var af, ag, ah, ai, aj, ak, h, al, am, an int32
	var c, B, n, C float64
	_, _ = V, al
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch o - 7 {
	case 0:
		g = i
		goto d
	default:
		s = i
		l = o
	case 3:
		goto i
	}
j:
	if l == 0 {
		goto k
	}
	t = s
	j = l
l:
	switch j - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if 3 <= uint32(j) {
		goto o
	}
	if j != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2945(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return an + 28
d:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(O) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	y = Fn4449(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 != 0 {
		d = y
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R - 1
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	d = S
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch T - 1 {
	case 0:
		goto q
	case 1:
		h = 0
		goto c
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		z = e
		goto f
	default:
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	Fn3454(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r == 7 {
		g = q
		goto d
	}
	s = q
	l = r
	goto j
k:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
		t = 11252440
		j = F
		goto l
	}
a:
	m.StepsLeft = b
	return 0
m:
	w = 0
	m.StepsLeft = b - 1
	Fn4551(m, w, 8414674, w)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 1 {
		goto v
	}
	v = 0
w:
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+52))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, u, e+v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
v:
	v = 16
	goto w
o:
	x = 0
	m.StepsLeft = b - 1
	Fn4551(m, x, 8489875, x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
p:
	d = f
	goto e
c:
	m.StepsLeft = b - 1
	al = Fn4475(m, d, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn2954(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	h = aj
	goto c
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 == 0 {
		goto x
	}
y:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto z
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto A
	}
	k = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(k)) == 0 {
		goto B
	}
C:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4478(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
r:
	h = 1
	goto c
s:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	h = X
	goto c
f:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	V = Fn4472(m, d, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	z = 11253836
	goto f
x:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	goto y
z:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	goto g
A:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	B = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto D
	}
	C = n
E:
	k = base.I32_trunc_sat_f64_u(C)
	goto g
D:
	C = base.F64_add(base.F64_ceil(n), B)
	goto E
B:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto C
h:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	if ag == 0 {
		h = k
		goto c
	}
	goto b
	goto b
}
func Fn3470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, G, c, H, I, J, l, h, K, L, N, O, P, Q, R int32
	var S, f, e, r, T, s, U, V, W, X, Y, i, Z, j, aa, ab int32
	var ac, t, ad, ae, af, ag, ah, ai, aj, n, ak, u, al, v, am, an int32
	var ao, w, ap, x, y, aq, z, o, ar, as, at, au, A, k, av, aw int32
	var B, ax, ay, p, az, C, aA, D, aB, aC, aD, E, aE, q, aF, aG int32
	var aH, d int32
	var aI, aJ int64
	F = m.G0
	g = F - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch H - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x == 10 {
		goto m
	}
	z = c
	o = x
n:
	switch o {
	case 0:
		A = 8464064
		goto e
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	au = Fn2802(m, o)
	a = m.M
	b = m.StepsLeft
	k = au
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8457563, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = B
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+12)) = -1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if az == B {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aA - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	if aD != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if aE != 1 {
		d = E
		goto b
	}
	q = E
g:
	m.StepsLeft = b - 1
	aF = Fn2986(m, l0, q)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aH
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+252))
	if L == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ah = Fn3471(m, c, 0, l1, l0)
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
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	v = al - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	if ao != 0 {
		goto c
	}
	if ah != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	aI = *(*int64)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + J
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l))) = aI
	d = l1 + 28
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn75(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if Q == 0 {
		f = O
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto c
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
j:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(j))) = aJ
	ab = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ab == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ae = Fn4445(m, i, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
		ag = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = ag + 28
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(r) < 2 {
		i = e
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	s = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	i = s
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = r - 1
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if ac != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if ad == 1 {
		q = t
		goto g
	}
	d = t
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if ap == 1 {
		q = w
		goto g
	}
	d = w
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	o = aq
	goto n
e:
	k = A
	goto d
p:
	A = 8477836
	goto e
o:
	k = 8481809
	goto d
q:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = at + 16
	goto d
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, q, l, r, F, G, c, H, I, n, s, t, J, h, K int32
	var L, N, O, P, Q, R, S, f, e, u, T, v, U, V, W, X int32
	var Y, i, Z, j, aa, w, ab, ac, ad, x, ae, af, ag, ah, ai, aj int32
	var ak, y, al, z, A, am, B, o, an, ao, ap, aq, C, k, ar, as int32
	var at, au, D, av, p, aw, ax, ay, d int32
	var az, aA int64
	E = m.G0
	g = E - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if r != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn2963(m, q, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 11252440
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch H - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z == 10 {
		goto m
	}
	B = c
	o = z
n:
	switch o {
	case 0:
		C = 8464064
		goto f
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	aq = Fn2802(m, o)
	a = m.M
	b = m.StepsLeft
	k = aq
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8457563, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+12)) = -1
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	if au != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if av != 1 {
		d = D
		goto b
	}
	p = D
g:
	m.StepsLeft = b - 1
	aw = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
j:
	if r != 10 {
		c = l
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	c = F + 8
	goto e
a:
	m.StepsLeft = b
	return 0
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ay
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+252))
	if L == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ai = Fn3471(m, c, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if ak != 0 {
		goto c
	}
	if ai != 0 {
		goto s
	}
	d = l1 + 28
	goto b
k:
	az = *(*int64)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + I
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(n))) = az
	if s&65280 != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	d = l1 + 28
	goto b
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	goto u
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(N) < 1073741824 {
		f = h
		goto h
	}
	m.StepsLeft = b - 1
	O = Fn75(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	if Q == 0 {
		f = O
		goto h
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto c
h:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e != 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = X
i:
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(j))) = aA
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ac == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	af = Fn4445(m, i, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ah + 28
	goto b
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(u) < 2 {
		i = e
		goto i
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 == 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	v = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	i = v
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = u - 1
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	if ad != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if ae == 1 {
		p = x
		goto g
	}
	d = x
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if al == 1 {
		p = y
		goto g
	}
	d = y
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	o = am
	goto n
f:
	k = C
	goto d
p:
	C = 8477836
	goto f
o:
	k = 8481809
	goto d
q:
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	k = ap + 16
	goto d
}
func Fn3487(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, d, an, J, ao, n, ap, K, L, aq, N, ar, O, e, h, as int32
	var at, f, u, v, au, o, P, l, av, w, x, Q, R, i, p, aw int32
	var ax, S, j, ay, az, aA, aB, aC, c, T, aD, aE, y, z, aF, U int32
	var A, V, q, r, aG, W, aH, aI, X, B, Y, C, D, aJ, k, aK int32
	var aL, aM, Z, aN, aa, aO, ab, ac, s, aP, aQ, E, aR, F, aS, g int32
	var ad, ae, af, aT, G, ag, aU, t, aV, ah, aW, aX, H, aY, ai, aZ int32
	var aj, a0, a1, a2, I, a3, ak, a4, al, a5, a6, a7 int32
	var a8 int64
	_ = aD
	am = m.G0
	d = am - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch ap - 7 {
	case 0:
		O = n
		goto g
	default:
		N = n
	case 3:
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn3486(m, N, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aY == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn4336(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = l0 + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if a3 == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4336(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return a7 + 28
g:
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	h = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch as - 4 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	case 6:
		goto v
	}
	m.StepsLeft = b - 1
	az = Fn2958(m, e, h, d, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	switch az - 4 {
	case 0:
		goto w
	default:
	case 2:
		goto x
	}
j:
	g = 11252440
d:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ad&65280 == 0 {
		t = g
		goto k
	}
	if ad&255 == 10 {
		goto y
	}
	G = g
z:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aU + 1
	t = G
k:
	a8 = *(*int64)(unsafe.Add(a, uint32(t)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + aV
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(ah))) = a8
	goto r
p:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = K + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if aq == 7 {
		O = L
		goto g
	}
	N = L
	goto q
a:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK&4 != 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = aa + (aO|k)<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto C
	}
	s = ac + aa
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if k == aP {
		goto D
	}
E:
	ab = s + 12
	goto B
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T == 0 {
		goto F
	}
	y = T
G:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z+(aF|y)<<2)))
	if U == -1 {
		goto l
	}
	A = U + z
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V == c {
		C = A
		goto m
	}
	q = A
	r = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aG != y) != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aH {
		goto n
	}
	m.StepsLeft = b - 1
	aI = Fn6131(m, r+16, c+16, W)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		C = q
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X == -1 {
		goto l
	}
	B = X + z
	Y = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Y != c {
		q = B
		r = Y
		goto H
	}
	C = B
m:
	D = C
I:
	if D != 0 {
		g = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn2949(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto j
v:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	h = ay + 8
	goto s
u:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto J
	}
K:
	o = f + 16
	P = d + 12
	l = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = base.B2i32(av == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(o+w))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(v)) != 0 {
		j = l
		goto b
	}
	Q = v - w
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= x) != 0 {
		j = l
		goto b
	}
	i = x - 48
	p = w + 1
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if v == p {
		goto M
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	S = (ax - 48) & 255
	if 9 < uint32(S) {
		j = l
		goto b
	}
	i = i*10 + S
	p = p + 1
	goto L
t:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	goto e
J:
	if u != 45 {
		c = f
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((au-58)&255) < 246 {
		c = f
		goto c
	}
	goto K
N:
	if j != 0 {
		goto e
	}
	c = f
	goto c
b:
	goto N
M:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 45 {
		goto O
	}
	if i < 0 {
		j = l
		goto b
	}
P:
	j = 1
	goto b
O:
	if i-1 < 0 {
		j = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - i
	goto P
w:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC
	goto e
x:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	c = aB
	goto c
F:
	m.StepsLeft = b - 1
	aD = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aE
	goto G
l:
	D = 0
	goto I
f:
	m.StepsLeft = b - 1
	Fn2947(m, F)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto j
A:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aL) <= uint32(k) {
		F = k
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Z = aM + k<<4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aN == 0 {
		F = k
		goto f
	}
	g = Z
	goto d
Q:
	if E != 0 {
		g = E
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aR
	goto f
o:
	goto Q
C:
	E = 0
	goto o
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aQ == 0 {
		E = s
		goto o
	}
	goto E
y:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = ae + 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if aT == 0 {
		t = af
		goto k
	}
	G = af
	goto z
}
func Fn3496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, f, K, p, q, r, L, s, N, O, P, t, u, Q, h, R int32
	var S, i, T, U, v, d, w, V, W, X, c, Y, Z, aa, x, ab int32
	var ac, y, z, A, ad, j, B, ae, g, af, C, ag, ah, e, D, ai int32
	var aj, k, l, ak, E, al, am, n, an, F, ao, G, ap, aq, ar, o int32
	var as, H, at, I, au, av, aw int32
	var ax, ay int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch K - 8 {
	case 0:
		t = f
		goto d
	default:
		s = f
	case 2:
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn2800(m, s, l0+N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if as == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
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
	return aw + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if R == 6 {
		goto k
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i != 0 {
		v = i
		d = i
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 8
	r = p + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if L == q {
		t = r
		goto d
	}
	s = r
	goto j
a:
	m.StepsLeft = b
	return 0
g:
	w = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(u)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	m.StepsLeft = b - 1
	c = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, v, w, w, l0+V)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ac != c {
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ah != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if E&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	v = S
	d = 0
	goto g
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y&65280 == 0 {
		g = c
		goto h
	}
	if y&255 == 10 {
		goto n
	}
	j = c
o:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	g = j
h:
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(C))) = ax
	goto b
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = z + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if ad == 0 {
		g = A
		goto h
	}
	j = A
	goto o
m:
	ay = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, f, P, o, p, q, Q, r, s, t, R, S, u, T, U, v int32
	var w, x, y, z, V, W, h, A, X, i, Y, Z, B, d, C, aa int32
	var ab, ac, c, ad, ae, af, D, ag, ah, E, F, G, ai, j, H, aj int32
	var g, ak, I, al, am, e, J, an, ao, k, l, ap, K, aq, ar, n int32
	var as, L, at, N, au, av, aw int32
	var ax, ay int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch P - 8 {
	case 0:
		v = f
		goto d
	default:
		r = f
	case 2:
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if R != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn2963(m, s, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = 11252440
k:
	m.StepsLeft = b - 1
	Fn2800(m, r, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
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
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if z != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2963(m, x, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	h = 11252440
	A = W
m:
	if A&255 == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		B = i
		d = i
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = 8
	q = o + p
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if Q == p {
		v = q
		goto d
	}
	r = q
	goto i
j:
	u = t
	goto k
a:
	m.StepsLeft = b
	return 0
f:
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	c = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, B, C, C, l0+aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	D = af - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ah != c {
		goto o
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if am != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if K&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	goto b
l:
	h = y
	A = z
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	B = X
	d = 0
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E&65280 == 0 {
		g = c
		goto g
	}
	if E&255 == 10 {
		goto q
	}
	j = c
r:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
	g = j
g:
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(I))) = ax
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ai == 0 {
		g = G
		goto g
	}
	j = G
	goto r
p:
	ay = *(*int64)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2963(m, u, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 11252440
l:
	m.StepsLeft = b - 1
	Fn2800(m, t, w)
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
	Fn2963(m, z, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	h = 11252440
	C = V
n:
	if C&255 == 6 {
		goto o
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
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
	Fn2957(m, l0)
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
	Fn4610(m, d)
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
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3518(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, l, G, H, g, u, v, I, J, h, K, L, c, N int32
	var w, O, x, j, P, Q, y, R, e, n, S, T, o, U, V, W int32
	var f, X, Y, k, Z, aa, ab, ac, ad, p, z, q, ae, af, ag, ah int32
	var A, ai, aj, ak, B, al, r, am, C, an, i, ao, s, t, ap, D int32
	var aq, ar, as int32
	var at int64
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if G == 12 {
		goto h
	}
	g = l
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if I == 0 {
		goto j
	}
	h = v
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch N - 8 {
	case 0:
		x = g
		goto d
	default:
	case 2:
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn3201(m, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if al == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	C = am - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	if C != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ao != 12 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if D&65280 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
f:
	m.StepsLeft = b - 1
	Fn4336(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return as + 28
h:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	g = H
	goto i
j:
	m.StepsLeft = b - 1
	Fn2963(m, u, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		h = 11252440
		goto k
	}
b:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	y = Fn4361(m, h)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = y
	n = y
o:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	m.StepsLeft = b - 1
	o = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 1, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if o == 0 {
		goto p
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ad != 15 {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	if e == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if O != 8 {
		goto m
	}
	x = w + 8
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	z = K & 3
	if z == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ae&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2962(m, c, p, q, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	n = Q
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(j)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	f = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 1, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if c == f {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if ac == 0 {
		p = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Y != 10 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Z != 1 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	m.StepsLeft = b - 1
	Fn4605(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, C, d, U, V, o, f, W, p, g, X, e, D, E, Y int32
	var q, Z, aa, ab, ac, ad, r, ae, s, af, F, ag, ah, ai, aj, G int32
	var ak, h, H, al, am, I, J, an, t, j, u, K, ao, L, v, N int32
	var k, l, ap, O, aq, ar, P, w, Q, x, y, R, as, at, z, au int32
	var av, aw, i, ax, ay, n, az, aA, aB, aC, aD, A, S, B, aE, aF int32
	var aG int32
	var aH int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + T
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = V + o&-4
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if U == W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	m.StepsLeft = b - 1
	z = m.T0[at].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 1, f)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aD != 15 {
		A = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aG + 28
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= p {
		goto l
	}
	if 0 < p {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(H) {
		goto m
	}
	t = h
n:
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = *(*int32)(unsafe.Add(a, uint32(u+(K|ao)<<2)))
	if L == -1 {
		goto e
	}
	v = L + u
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == j {
		x = v
		goto f
	}
	k = v
	l = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ap != K) != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != aq {
		goto g
	}
	m.StepsLeft = b - 1
	ar = Fn6131(m, l+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		x = k
		goto f
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P == -1 {
		goto e
	}
	w = P + u
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q != j {
		k = w
		l = Q
		goto o
	}
	x = w
f:
	y = x
p:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
l:
	g = p + d
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if X == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&7296 == 0 {
		goto h
	}
	if D&128 == 0 {
		goto q
	}
r:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae == 8 {
		goto s
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&128 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn2931(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
h:
	G = o & 3
	if G == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2962(m, c, g, e, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
q:
	E = *(*int32)(unsafe.Add(a, _consts[114]))
	if E == 0 {
		goto v
	}
	q = E
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if q == Z {
		goto x
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aa&8 == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	ad = Fn2542(m, ac, q)
	a = m.M
	b = m.StepsLeft
	r = ad
i:
	if r != 0 {
		goto h
	}
	goto r
v:
	m.StepsLeft = b - 1
	Y = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	q = Y
	goto w
x:
	r = 1
	goto i
y:
	r = 0
	goto i
s:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if F&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	goto a
t:
	m.StepsLeft = b - 1
	Fn2929(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto u
	}
b:
	m.StepsLeft = b
	return 0
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if al&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H - 1
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = am
A:
	m.StepsLeft = b - 1
	J = Fn4449(m, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	t = J
	goto n
z:
	I = h
	goto A
e:
	y = 0
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	S = o & 3
	if S == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if aE&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2962(m, c, A, B, S)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	m.StepsLeft = b - 1
	i = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 1, f, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if c == i {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	if aC == 0 {
		A = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ay != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if az != 1 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(i))) = aH
	m.StepsLeft = b - 1
	Fn4605(m, n)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, H, l, t, u, I, h, v, J, K, c, i, w, L, x int32
	var j, N, O, y, P, e, n, Q, R, o, S, T, U, f, V, W int32
	var k, X, Y, Z, aa, ab, z, ac, ad, A, ae, af, ag, p, ah, B int32
	var ai, C, aj, ak, al, D, am, q, an, E, ao, g, ap, r, s, aq int32
	var F, ar, as, at int32
	var au int64
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + H
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t == 12 {
		goto i
	}
	h = l
	v = t
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + K
	i = l0 + J
	switch v&255 - 8 {
	case 0:
		x = h
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3201(m, h, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ah == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if am == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	if E != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ap != 12 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if F&65280 == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
g:
	m.StepsLeft = b - 1
	Fn4336(m, q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return at + 28
i:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	h = u
	v = I
	goto j
d:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if N == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	y = Fn4361(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = y
	n = y
n:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	m.StepsLeft = b - 1
	o = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 2, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 15 {
		z = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto l
	}
	x = w + 8
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	e = 0
	n = O
	goto n
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	f = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 2, d, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == f {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa == 0 {
		z = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if W != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X != 1 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(f))) = au
	m.StepsLeft = b - 1
	Fn4605(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3539(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3201(m, g, h, l1, l0)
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
	Fn4336(m, p)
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
	Fn2963(m, s, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		h = 11252440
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
	w = Fn4361(m, h)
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
	Fn4610(m, e)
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
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, G, p, H, q, r, I, h, J, K, i, L, N, O, s int32
	var d, P, Q, R, c, S, T, U, t, V, W, u, v, w, X, j int32
	var x, Y, f, Z, y, aa, ab, e, z, ac, ad, k, l, ae, A, af int32
	var ag, n, ah, B, ai, C, aj, ak, al, o, am, D, an, E, ao, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch G - 8 {
	case 0:
		q = g
		goto d
	default:
	case 2:
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ah == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, aj)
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
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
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
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, s, 3, 0, l0+P)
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
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+W != c {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ab != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if A&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if i != 0 {
		s = i
		d = i
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if H != 8 {
		goto j
	}
	q = p + 8
	goto d
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	s = K
	d = 0
	goto g
b:
	m.StepsLeft = b
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&65280 == 0 {
		f = c
		goto h
	}
	if u&255 == 10 {
		goto n
	}
	j = c
o:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Y + 1
	f = j
h:
	ar = *(*int64)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(y))) = ar
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v + 8
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if X == 0 {
		f = w
		goto h
	}
	j = w
	goto o
l:
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3564(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, H, o, I, p, q, r, s, t, J, K, h, u, L, N int32
	var O, P, Q, i, R, S, v, d, T, U, V, c, W, X, Y, w int32
	var Z, aa, x, y, z, ab, j, A, ac, f, ad, B, ae, af, e, C int32
	var ag, ah, k, l, ai, D, aj, ak, n, al, E, am, F, an, ao, ap int32
	var aq, ar int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch H - 8 {
	case 0:
		p = g
		goto d
	default:
	case 2:
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N)+8)))
	if O == 0 {
		goto j
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 1
a:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 28
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(q)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	c = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, v, 3, 0, l0+T)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+aa != c {
		goto l
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C == 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C - 1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if D&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
	goto a
n:
	m.StepsLeft = b - 1
	i = Fn4358(m, h)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if i != 0 {
		v = i
		d = i
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if t != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn2963(m, r, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	h = 11252440
	u = K
p:
	if u&255 != 6 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	v = L
	d = 0
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if I != 8 {
		goto i
	}
	p = o + 8
	goto d
o:
	h = s
	u = t
	goto p
b:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		f = c
		goto g
	}
	if x&255 == 10 {
		goto q
	}
	j = c
r:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
	f = j
g:
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(B))) = aq
	goto a
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ab == 0 {
		f = z
		goto g
	}
	j = z
	goto r
m:
	ar = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, H, j, t, u, I, k, v, J, K, c, w, L, x, h int32
	var l, N, O, y, P, e, n, Q, R, o, S, T, U, f, V, W int32
	var i, X, Y, Z, aa, ab, z, ac, ad, A, ae, af, p, ag, B, ah int32
	var C, ai, aj, ak, D, al, q, am, E, an, g, ao, r, s, ap, F int32
	var aq, ar, as int32
	var at int64
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + H
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 12 {
		goto i
	}
	k = j
	v = t
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + K
	switch v&255 - 8 {
	case 0:
		x = k
		goto d
	default:
	case 2:
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ah - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if al == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	E = am - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	if E != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ao != 12 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if F&65280 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
g:
	m.StepsLeft = b - 1
	Fn4336(m, q)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return as + 28
i:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	k = u
	v = I
	goto j
d:
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	l = l0 + J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if N == 6 {
		goto m
	}
	m.StepsLeft = b - 1
	y = Fn4361(m, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = y
	n = y
n:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	m.StepsLeft = b - 1
	o = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, n, 5, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 15 {
		z = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto l
	}
	x = w + 8
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto b
m:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	e = 0
	n = O
	goto n
a:
	m.StepsLeft = b
	return 0
o:
	T = *(*int32)(unsafe.Add(a, uint32(h)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	f = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, n, 5, d, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == f {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa == 0 {
		z = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if W != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X != 1 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	m.StepsLeft = b - 1
	Fn4605(m, i)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var Q, d, v, o, ap, aq, f, ar, as, at, i, j, w, R, k, x int32
	var y, z, au, A, B, C, S, T, U, D, V, E, av, aw, l, F int32
	var ax, e, ay, p, az, q, aA, W, r, aB, G, h, X, Y, Z, aa int32
	var H, ab, ac, ad, I, ae, af, aC, n, s, J, K, L, ag, ah, ai int32
	var N, aj, O, aD, t, aE, ak, c, al, aF, P, aG, g, u, am, aH int32
	var an, aI, ao, aJ, aK, aL, aM int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = v | 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == ar {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w != 2 {
		goto n
	}
o:
	k = 0
	x = v
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == j {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != i {
		goto r
	}
s:
	if w != 2 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if av != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = o
f:
	c = k
a:
	al = c + 1
	if al != 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = aF
w:
	aG = *(*int32)(unsafe.Add(a, uint32(P)+24))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = aG & 2147483647
b:
	m.StepsLeft = b
	return l1 + 28
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(al) <= 12 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(an) <= uint32(c) {
		goto y
	}
	ao = c
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+ao<<4)+11)))
	if aK&6 == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aL | -2147483648
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = as
	goto a
h:
	if t&16384 == 0 {
		P = Q
		goto w
	}
	switch w - 1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		c = j
		goto a
	}
q:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = aD
	goto h
C:
	l = 0
	F = v
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == j {
		t = R
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	if e&3 == 0 {
		h = e
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ay == 0 {
		goto E
	}
	p = e + 1
	if p&3 == 0 {
		h = p
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if az == 0 {
		n = p
		goto d
	}
	q = e + 2
	if q&3 == 0 {
		h = q
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aA == 0 {
		n = q
		goto d
	}
	W = 3
	r = e + W
	if r&W == 0 {
		h = r
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aB == 0 {
		n = r
		goto d
	}
	G = e + 4
	if G&3 != 0 {
		n = G
		goto d
	}
	h = G
c:
	X = h - 5
	Y = h - 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	H = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = H
		goto F
	}
	ad = aa
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aC != 0 {
		ad = af
		I = I + ae
		goto G
	}
	n = af
d:
	s = n - e
H:
	if ax != s {
		goto i
	}
	J = 0
	if s == J {
		O = J
		goto j
	}
	K = i + 16
	L = e
	ag = s
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ah == ai {
		goto J
	}
	O = ah - ai
j:
	if O != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	c = l
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R&67108864 == 0 {
		goto C
	}
	goto o
k:
	k = k + 1
	x = x + 16
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != au {
		goto k
	}
	A = 0
	if z == A {
		E = A
		goto l
	}
	B = i + 16
	C = y + 16
	S = z
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T == U {
		goto L
	}
	E = T - U
l:
	if E != 0 {
		goto k
	}
	goto s
L:
	D = 1
	V = S - D
	if V != 0 {
		B = B + D
		C = C + D
		S = V
		goto K
	}
	E = A
	goto l
t:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aw&64 != 0 {
		goto f
	}
	goto u
i:
	l = l + 1
	F = F + 16
	goto D
E:
	s = 0
	goto H
J:
	N = 1
	aj = ag - N
	if aj != 0 {
		K = K + N
		L = L + N
		ag = aj
		goto I
	}
	O = J
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	c = ak
	goto a
A:
	if t&67108864 != 0 {
		c = j
		goto a
	}
	goto e
B:
	if t&4194304 == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if aE == 0 {
		goto e
	}
	c = j
	goto a
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if int32(uint32(aH)>>(uint(c<<1)%32))&768 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = am & 2147483647
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = am | -2147483648
	goto b
g:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aM & 2147483647
	goto b
y:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if aI&64 == 0 {
		goto g
	}
	ao = an
	goto z
}
func Fn3670(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, e, J, h, K, r, L, i, f, s, N, O, P, c, Q, R int32
	var S, T, U, V, j, W, t, X, u, Y, Z, v, aa, ab, k, ac int32
	var w, ad, x, ae, af, ag, ah, l, ai, aj, y, ak, al, n, am, z int32
	var an, A, ao, ap, aq, ar, B, o, g, as, C, at, au, D, E, F int32
	var p, av, q, aw, ax, d, G, ay, H int32
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch K - 6 {
	case 0:
		i = h
		goto c
	default:
	case 4:
		goto f
	}
g:
	v = 0
	m.StepsLeft = b - 1
	Fn4551(m, v, 8472805, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ac == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ag
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return H
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto j
	}
	y = l
k:
	if y != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2975(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	A = an - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&16 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	B = s
	o = 0
m:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = g + as + 3
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at != 1 {
		goto n
	}
	F = C
o:
	p = F << 4
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(av-q) < uint32(p) {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = q + p
	d = q
	G = o
q:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	H = l1 + 28
	goto h
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+60))
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e+12, N, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == 0 {
		goto r
	}
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if W == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	u = X - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if L != 6 {
		goto g
	}
	i = r + 8
	goto c
a:
	m.StepsLeft = b
	return 0
r:
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn2950(m, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto s
j:
	ai = *(*int32)(unsafe.Add(a, _consts[109]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+l)))
	y = aj
	goto k
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = ar
	o = 776
	goto m
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)+56))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(D) < uint32(g) {
		goto t
	}
	E = g
u:
	F = au + C - E
	goto o
t:
	E = D
	goto u
p:
	m.StepsLeft = b - 1
	aw = Fn2920(m, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
	G = o | 262144
	goto q
}
func Fn3680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, d, X, k, Y, w, Z, l, x, y, aa, ab, z, ac, ad, n int32
	var ae, A, af, B, ag, ah, ai, aj, c, ak, al, am, an, o, ao, C int32
	var ap, D, aq, ar, as, p, at, au, E, av, aw, q, ax, F, ay, G int32
	var az, aA, aB, aC, H, I, f, aD, J, K, r, s, L, N, aE, aF int32
	var O, g, P, h, Q, aG, t, i, j, aH, R, aI, aJ, S, T, U int32
	var u, aK, v, aL, aM, e, V, aN, aO, aP int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch Y - 6 {
	case 0:
		l = k
		goto d
	default:
	case 4:
		goto j
	}
k:
	z = 0
	m.StepsLeft = b - 1
	Fn4551(m, z, 8472805, z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ae == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	B = af - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aP
e:
	if c == 0 {
		goto l
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as != 2 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 != 0 {
		goto m
	}
	E = p
n:
	if E != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2975(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ax == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ay - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, az)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB&16 != 0 {
		t = d
		i = 0
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aC != 8 {
		goto i
	}
	H = 776
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if d == f {
		goto o
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aD&1 != 0 {
		goto p
	}
	O = f
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(g == d)
	if g == d {
		h = P
		goto c
	}
	if g != 0 {
		O = g
		goto q
	}
	h = P
c:
	Q = h
r:
	if Q == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = aG
	i = H
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = j + aH + 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI != 1 {
		goto s
	}
	U = R
t:
	u = U << 4
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aK-v) < uint32(u) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = v + u
	e = v
	V = i
v:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
w:
	m.StepsLeft = b - 1
	ai = Fn2578(m, d, x, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
	goto e
d:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if y == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	aa = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = aa
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if Z != 6 {
		goto k
	}
	l = w + 8
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if ak == 0 {
		goto x
	}
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ao == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ap - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
x:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn2950(m, d, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto y
m:
	at = *(*int32)(unsafe.Add(a, _consts[109]))
	au = *(*int32)(unsafe.Add(a, uint32(at+p)))
	E = au
	goto n
i:
	m.StepsLeft = b - 1
	Fn2951(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
o:
	t = I
	i = H
	goto h
p:
	J = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if J == 0 {
		goto z
	}
	K = J + 1
	r = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = K - 1
	L = 0
	N = base.B2i32(s != L)
	if s == L {
		h = N
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+284))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+r)))
	if aF != d {
		K = s
		r = r + 4
		goto A
	}
	h = N
	goto c
z:
	Q = 0
	goto r
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(S) < uint32(j) {
		goto B
	}
	T = j
C:
	U = aJ + R - T
	goto t
B:
	T = S
	goto C
u:
	m.StepsLeft = b - 1
	aL = Fn2920(m, u)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = aL
	V = i | 262144
	goto v
}
func Fn3689(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, l, Q, R, v, S, f, d, T, U, V, W, X, n, w, Y int32
	var Z, o, p, aa, x, q, y, i, j, ab, z, ac, ad, A, r, B int32
	var s, g, ae, af, C, ag, ah, ai, aj, k, ak, D, al, am, E, c int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, F, G, t, ay, az int32
	var aA, e, h, aB, aC, H, aD, I, J, aE, K, aF, L, N, aG, aH int32
	var u, aI, O float64
	_, _ = V, Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if Q == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	v = Fn4361(m, l)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = v
	d = v
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if T&10 != 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if U&16 == 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = X
o:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w == 0 {
		goto p
	}
	o = w
q:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	x = *(*int32)(unsafe.Add(a, uint32(p+(aa|o)<<2)))
	if x == -1 {
		goto e
	}
	q = x + p
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if y == d {
		s = q
		goto f
	}
	i = q
	j = y
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ab != o) != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != ac {
		goto g
	}
	m.StepsLeft = b - 1
	ad = Fn6131(m, j+16, d+16, z)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		s = i
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if A == -1 {
		goto e
	}
	r = A + p
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if B != d {
		i = r
		j = B
		goto r
	}
	s = r
f:
	g = s
s:
	if f == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ae&64 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	C = af - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
d:
	if g == 0 {
		goto t
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai == 12 {
		goto u
	}
	k = g
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ak&1 == 0 {
		goto w
	}
	c = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch an - 3 {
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
h:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	if aB != 0 {
		goto G
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H != 18 {
		goto H
	}
	if h&1 != 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if aE != 1 {
		L = J
		goto i
	}
	N = J
J:
	m.StepsLeft = b - 1
	aG = Fn2986(m, l0, N)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b
	return aG
j:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	f = 0
	d = R
	goto k
b:
	m.StepsLeft = b
	return 0
l:
	n = 11252608
	goto o
m:
	m.StepsLeft = b - 1
	V = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto n
p:
	m.StepsLeft = b - 1
	Y = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = Z
	goto q
e:
	g = 0
	goto s
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = ah
	goto h
u:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	k = aj
	goto v
w:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if D == 10 {
		goto K
	}
	E = D
L:
	h = base.B2i32(1 < uint32(E&255))
	goto h
K:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	E = am
	goto L
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aA != 0)
	goto a
c:
	e = 1
	goto a
z:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(u, u) != 0 {
		goto M
	}
	O = u
N:
	if base.F64_ne(O, float64(0)) != 0 {
		goto c
	}
	goto F
A:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if 1 < uint32(G) {
		goto c
	}
	t = 0
	if G == t {
		e = t
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if ay == 48 {
		e = t
		goto a
	}
	goto c
B:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	e = base.B2i32(ax != 0)
	goto a
C:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if at == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	au = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	e = au
	goto a
D:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e = base.B2i32(aq != 0)
	goto a
E:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ao + 8
	goto x
M:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aI = *(*float64)(unsafe.Add(a, uint32(c)))
	O = aI
	goto N
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
i:
	m.StepsLeft = b
	return L
O:
	if h&1 == 0 {
		goto P
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if aF == 1 {
		N = K
		goto J
	}
	L = K
	goto i
H:
	if H == 34 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto Q
	}
	I = 2
R:
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = I
	m.StepsLeft = b
	return l1 + 28
Q:
	I = 3
	goto R
I:
	m.StepsLeft = b
	return l1 + 56
P:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, H, u, ap, aq, c, ar, v, as, I, w, J, at, g, au, av int32
	var aw, ax, ay, az, i, aA, aB, K, aC, L, N, aD, O, aE, d, aF int32
	var j, aG, P, Q, x, y, R, S, aH, aI, T, k, U, l, V, n int32
	var aJ, aK, W, aL, X, Y, aM, Z, aN, e, aO, o, aP, aa, ab, z int32
	var A, ac, ad, aQ, aR, ae, p, af, q, ag, B, aS, aT, aU, aV, h int32
	var C, aW, aX, D, aY, aZ, a0, E, f, a1, r, a2, ah, ai, F, G int32
	var aj, ak, a3, a4, al, s, am, t, an, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg int32
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	u = H - 8
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(ap)>>(uint(ar)%32))&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v&29360128 == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as != 8 {
		goto c
	}
	I = H - 12
	if v&4194304 != 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aJ&32 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Z = Fn4122(m, n, 388)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if Z == 0 {
		goto c
	}
	e = Z
j:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if o == e {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aP&1 != 0 {
		goto r
	}
	ae = o
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = base.B2i32(p == e)
	if p == e {
		q = af
		goto e
	}
	if p != 0 {
		ae = p
		goto s
	}
	q = af
e:
	ag = q
t:
	if ag != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if B&4096 != 0 {
		goto u
	}
v:
	if B&32768 == 0 {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aU != 8 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	h = aV
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aW == 8 {
		goto x
	}
	if C != 0 {
		E = C
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D != 0 {
		goto y
	}
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = a0
	goto w
o:
	m.StepsLeft = b
	return l1 + 28
l:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn2935(m, be, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bg
a:
	m.StepsLeft = b
	return l1 + 28
A:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	m.StepsLeft = b - 1
	bc = Fn2934(m, w, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc == 0 {
		goto l
	}
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(I)))
	if v&524288 != 0 {
		goto A
	}
	J = w + 4
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	g = J
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J+at<<3) <= uint32(g) {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if au&8 != 0 {
		goto C
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aA&32 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	O = Fn4122(m, i, 388)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if O == 0 {
		goto g
	}
	d = O
m:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if j == d {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aG&1 != 0 {
		goto E
	}
	T = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = base.B2i32(k == d)
	if k == d {
		l = U
		goto h
	}
	if k != 0 {
		T = k
		goto F
	}
	l = U
h:
	V = l
G:
	if V != 0 {
		goto a
	}
g:
	g = g + 8
	goto B
C:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	m.StepsLeft = b - 1
	ay = Fn2934(m, av, ax)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto g
	}
	goto a
b:
	m.StepsLeft = b
	return 0
D:
	aB = *(*int32)(unsafe.Add(a, _consts[115]))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(int32(uint32(K-1)>>2)) < uint32(aB) {
		goto H
	}
I:
	m.StepsLeft = b - 1
	N = Fn4115(m, i, 0, 128)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if N != 0 {
		d = N
		goto m
	}
	goto g
H:
	aC = *(*int32)(unsafe.Add(a, _consts[109]))
	L = *(*int32)(unsafe.Add(a, uint32(aC+K)))
	if L != 0 {
		d = L
		goto m
	}
	goto I
E:
	P = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if P == 0 {
		goto J
	}
	Q = P + 1
	x = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = Q - 1
	R = 0
	S = base.B2i32(y != R)
	if y == R {
		l = S
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+284))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+x)))
	if aI != d {
		Q = y
		x = x + 4
		goto K
	}
	l = S
	goto h
J:
	V = 0
	goto G
q:
	aK = *(*int32)(unsafe.Add(a, _consts[115]))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(int32(uint32(W-1)>>2)) < uint32(aK) {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Y = Fn4115(m, n, 0, 128)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if Y != 0 {
		e = Y
		goto j
	}
	goto c
L:
	aL = *(*int32)(unsafe.Add(a, _consts[109]))
	X = *(*int32)(unsafe.Add(a, uint32(aL+W)))
	if X != 0 {
		e = X
		goto j
	}
	goto M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if aa == 0 {
		goto N
	}
	ab = aa + 1
	z = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = ab - 1
	ac = 0
	ad = base.B2i32(A != ac)
	if A == ac {
		q = ad
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+284))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+z)))
	if aR != e {
		ab = A
		z = z + 4
		goto O
	}
	q = ad
	goto e
N:
	ag = 0
	goto t
u:
	m.StepsLeft = b - 1
	aS = Fn2892(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 0 {
		goto a
	}
	goto v
d:
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	a8 = Fn2923(m, B, c, int32(uint32(a7)>>31))
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto a
	}
	goto l
n:
	if f == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if r == f {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a2&1 != 0 {
		goto P
	}
	al = r
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(s == f)
	if s == f {
		t = am
		goto i
	}
	if s != 0 {
		al = s
		goto Q
	}
	t = am
i:
	an = t
R:
	if an != 0 {
		goto a
	}
	goto d
k:
	f = 0
	goto n
S:
	f = E
	goto n
f:
	goto S
x:
	aX = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = aX
	goto f
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aY != 1 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aZ != 0 {
		E = 0
		goto f
	}
	goto z
P:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+268))
	if ah == 0 {
		goto T
	}
	ai = ah + 1
	F = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = ai - 1
	aj = 0
	ak = base.B2i32(G != aj)
	if G == aj {
		t = ak
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+284))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+F)))
	if a4 != f {
		ai = G
		F = F + 4
		goto U
	}
	t = ak
	goto i
T:
	an = 0
	goto R
}
func Fn3747(m *base.Module, l0 int32, l1 int32) int32 {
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
	if g&1 != 0 {
		goto i
	}
	o = g
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 1 {
		goto k
	}
	p = 11164416
l:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	q = o + O<<2
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if P == 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn284(m, c, q)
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
	T = *(*int32)(unsafe.Add(a, _consts[108]))
	if T == c {
		goto m
	}
n:
	W = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if W == 1 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if s != 0 {
		goto q
	}
r:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j&134479872 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c
d:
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
	y = ak - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 26 {
		goto u
	}
	B = d
	C = z
v:
	if C&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	if ap != 0 {
		goto w
	}
	n = l1 + 28
e:
	m.G0 = h + 16
	m.StepsLeft = b
	return n
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + I
	goto h
i:
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	L = *(*int32)(unsafe.Add(a, uint32(K+g)))
	o = L
	goto j
k:
	p = 11164420
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	if U != 0 {
		goto x
	}
	r = e
y:
	m.StepsLeft = b - 1
	Fn288(m, c, r)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
x:
	r = 0
	goto y
o:
	m.StepsLeft = b - 1
	Fn2972(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto p
q:
	f = c + 48
	t = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if Y == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	w = t - 1
	if w != 0 {
		f = f + 16
		t = w
		goto z
	}
	goto r
s:
	if j&134217728 != 0 {
		goto A
	}
B:
	if j&262144 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c
	goto d
A:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn2980(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto B
C:
	ae = 11252752
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[1])) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = ag
	*(*int32)(unsafe.Add(a, _consts[3])) = k
	m.StepsLeft = b - 1
	Fn4610(m, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
t:
	m.StepsLeft = b - 1
	Fn4336(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if am&2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = A
	C = an
	goto v
w:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if aq == 149 {
		n = l
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = l
	D = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	n = D
	goto e
}
func Fn3805(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, T, U, f, A, i, B, V, C, D, E, W, p, q, X int32
	var Y, l, Z, F, aa, g, G, H, I, r, j, s, ab, ac, ad, ae int32
	var af, d, h, t, J, K, n, u, v, ag, w, ah, ai, aj, L, ak int32
	var al, x, N, O, o, e, P, Q, k, am, y, an, R, ao, S, ap int32
	var aq, ar, as int32
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[105]))
	if c == z {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(f)+64))
	i = base.I32_div_s(c-A, int32(28))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if base.B2i32(B != 127)&base.B2i32(B != 70) != 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if V&1 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+84))
	D = 0
	if D < C {
		goto j
	}
	E = D
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = E
	q = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+92))
	l = Y + q
	Z = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(i) < uint32(Z) {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if uint32(F) <= uint32(i) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if W == aa&-8 {
		g = F
		G = l
		goto g
	}
f:
	p = p - 1
	q = q + 12
	goto l
i:
	m.StepsLeft = b - 1
	T = Fn3806(m, l0, l1, -1, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = b
		return T
	}
c:
	m.StepsLeft = b
	return 0
a:
	t = 0
	J = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if t < J {
		goto n
	}
	K = t
o:
	n = t
	u = 12
	v = -1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == K {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+96))
	w = ag + u
	ah = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if uint32(d) < uint32(ah) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if uint32(ai) <= uint32(d) {
		goto q
	}
r:
	L = n
s:
	n = n + 1
	u = u + 16
	v = L
	goto p
e:
	d = i
	h = f
	goto a
j:
	E = C
	goto k
t:
	H = g - i
	if uint32(H) <= uint32(g) {
		goto u
	}
	I = 0
v:
	r = I
	j = i*28 + A + 25
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		d = g
		h = f
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if base.B2i32(s == 70)|base.B2i32(s == 127) != 0 {
		goto x
	}
	if s != 62 {
		d = g
		h = f
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab&6 == 0 {
		d = g
		h = f
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j-21)))
	m.StepsLeft = b - 1
	Fn4337(m, l0+ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d = af
	h = ae
	goto a
g:
	goto t
m:
	X = *(*int32)(unsafe.Add(a, 8))
	g = X
	G = 0
	goto g
u:
	I = H
	goto v
x:
	r = r - 1
	j = j + 28
	goto w
n:
	K = J
	goto o
y:
	m.StepsLeft = b - 1
	Fn2978(m, l0, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if al&6 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	N = x - 54
	if int32(1)<<(uint(N)%32)&262147 != 0 {
		goto z
	}
	O = 0
A:
	if O|(base.B2i32(x == 109)|base.B2i32(uint32(x-146) < 2)) != 0 {
		goto b
	}
	o = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if uint32(e-16) < 6 {
		k = o
		goto d
	}
	P = e - 122
	if int32(1)<<(uint(P)%32)&67174403 != 0 {
		goto B
	}
	Q = 0
C:
	if base.B2i32(uint32(e-114) < 2)|Q != 0 {
		k = o
		goto d
	}
	switch e - 194 {
	case 0, 2:
		k = o
		goto d
	case 1:
		goto D
	default:
	}
	if base.B2i32(e == 48)|base.B2i32(e == 154)|(base.B2i32(e == 180)|base.B2i32(e == 189)) != 0 {
		k = o
		goto d
	}
D:
	k = 0
d:
	if k != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if an == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	S = ao - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4336(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
b:
	m.StepsLeft = b - 1
	ar = Fn3806(m, l0, l1, v, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	m.StepsLeft = b
	return ar
h:
	goto y
q:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aj) <= uint32(d) {
		L = v
		goto s
	}
	goto r
z:
	O = base.B2i32(uint32(N) <= 18)
	goto A
B:
	Q = base.B2i32(uint32(P) <= 26)
	goto C
}
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, e, c, i, p, j, k, f, q, G, H, I, J, r, K, s int32
	var L, t, N, O, u, v, w, P, Q, R, S, x, T, U, V, W int32
	var X, y, Y, z, A, Z, h, B, C, aa, ab, ac, l, ad, ae, g int32
	var af, D, ag, ah, ai, aj, ak, d, al, am, an, ao, n, ap, aq, ar int32
	var as, at, o, E, au, av int32
	_ = T
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	e = l2<<4 | 8
	c = F
	i = l2 + 1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[116]))
	if al == -1 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[108]))
	if l0 != am {
		goto c
	}
	m.StepsLeft = b - 1
	Fn288(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn2979(m, l0, l3, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ap&1 != 0 {
		goto i
	}
	if n != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	as = Fn3383(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = as
d:
	m.StepsLeft = b
	return o
e:
	m.StepsLeft = b - 1
	au = Fn2986(m, l0, E)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return au
h:
	p = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+96))
	f = k + e
	q = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if base.B2i32(c == p)|base.B2i32(uint32(q) <= uint32(l3)) == p {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l3) < uint32(s) {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(z) <= uint32(l3) {
		d = c
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(A+z*28)+4))
	h = l0 + Z
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == -1 {
		goto f
	}
	C = A + B*28
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(C)+26)))
	if aa&6 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	Fn4337(m, l0+ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		d = c
		goto b
	}
	if c != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = l
	d = l
b:
	e = e - 16
	c = d
	i = i - 1
	goto g
l:
	m.StepsLeft = b - 1
	Fn2979(m, l0, l3, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+64))
	J = *(*int32)(unsafe.Add(a, uint32(e+k-4)))
	r = I + J*28
	K = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if K != 1 {
		o = r
		goto d
	}
	E = r
	goto e
a:
	m.StepsLeft = b
	return 0
m:
	if c != 0 {
		goto o
	}
	u = f
	v = s
	w = j
p:
	P = *(*int32)(unsafe.Add(a, uint32(w)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q*28)+4))
	m.StepsLeft = b - 1
	Fn2979(m, l0, l3, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = l0 + R
	T = 11253080
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(x))) = U
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = -1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+64))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	y = W + X*28
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if Y == 1 {
		E = y
		goto e
	}
	o = y
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L == 11250240 {
		d = c
		goto b
	}
	t = e + k
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = t
	v = N
	w = O
	goto p
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(ad == 11250240) == 0 {
		goto q
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	D = af - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah&-1008 != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = c
	goto b
t:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn2766(m, c, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = c
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae != 11250568 {
		goto t
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn2636(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = c
	goto b
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[2])) = aq
	m.StepsLeft = b - 1
	Fn2639(m, n, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	goto k
}
func Fn3838(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, A, B, C, D, f, l, E, F, G, d, n, H, I int32
	var h, J, o, K, p, L, N, e, O, P, q, Q, i, R, r, S int32
	var s, T, U, g, j, V, t, W, X, k, Y, u, Z, v, aa, ab int32
	var ac, w, ad, ae, x int32
	var af, ag int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if y&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+72)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + D
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if F&16 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 10 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = w
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	z = Fn3828(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return z
	}
a:
	m.StepsLeft = b
	return 0
e:
	if l == 12 {
		goto i
	}
	d = f
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H == 1 {
		goto k
	}
	if n != 10 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	q = N
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	s = S - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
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
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	d = G
	goto j
l:
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	q = e
	goto n
k:
	if n == 10 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8494328, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	if o&65280 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	if t&65280 != 0 {
		goto o
	}
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Y == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto p
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1
	goto h
}
func Fn3845(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, z, A, B, C, D, o, d, g, E, F, e, G, H, I, J int32
	var f, p, i, j, K, q, L, N, O, r, P, s, Q, R, t, S int32
	var k, T, U, h, l, V, u, W, X, n, Y, v, Z, w, aa, ab int32
	var ac, x, ad, ae, af, y int32
	var ag, ah int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if z&2 != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if F&16 != 0 {
		goto g
	}
	if g == 0 {
		goto h
	}
	f = d
	p = g
i:
	if p&255 == 10 {
		goto j
	}
	ah = *(*int64)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
b:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if T == 10 {
		goto k
	}
	h = k
l:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if u&65280 != 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Y == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = c - 1
	Fn4336(m, aa)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ac != 4 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x <= ad {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
f:
	m.StepsLeft = c - 1
	A = Fn3828(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		m.StepsLeft = c
		return A
	}
a:
	m.StepsLeft = c
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	goto b
q:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = R
	goto e
g:
	if g == 10 {
		goto q
	}
	if g == 0 {
		goto r
	}
s:
	m.StepsLeft = c - 1
	e = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	t = e
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto s
h:
	m.StepsLeft = c - 1
	Fn2963(m, o, l0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	f = 11252440
	p = J
	goto i
j:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if q&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	h = U + 8
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	goto n
o:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1
	goto p
}
func Fn3847(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, B, C, D, E, F, o, d, g, G, H, e, I, J, K, L int32
	var f, p, i, j, N, q, O, P, Q, r, R, s, S, T, t, u int32
	var v, w, U, V, k, x, W, h, l, X, n, Y, Z, y, z, aa int32
	var ab, ac, A int32
	var ad, ae int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if B&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if H&16 != 0 {
		goto f
	}
	if g == 0 {
		goto g
	}
	f = d
	p = g
h:
	if p&255 == 10 {
		goto i
	}
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if Q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w == 0 {
		goto j
	}
	k = v
	x = w
k:
	if x&255 == 10 {
		goto l
	}
	h = k
m:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if n&65280 != 0 {
		goto n
	}
	y = n
o:
	if y&255 != 4 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z <= aa {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	C = Fn3828(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = c
		return C
	}
a:
	m.StepsLeft = c
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T
	goto d
f:
	if g == 10 {
		goto r
	}
	if g == 0 {
		goto s
	}
t:
	m.StepsLeft = c - 1
	e = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	t = e
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto t
g:
	m.StepsLeft = c - 1
	Fn2963(m, o, l0)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	f = 11252440
	p = L
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if q&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	goto b
j:
	m.StepsLeft = c - 1
	Fn2963(m, u, l0)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	k = 11252440
	x = V
	goto k
l:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	h = W + 8
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	y = Z
	goto o
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
	goto q
}
func Fn3884(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, H, p, q, I, J, r, K, L, N, i, O, s, P, t int32
	var Q, R, S, u, T, U, V, j, W, v, X, w, Y, Z, aa, ab int32
	var e, x, f, ac, g, y, ad, ae, af, z, k, ag, ah, ai, l, aj int32
	var A, ak, B, al, am, an, c, h, ao, n, d, ap, aq, ar, as, C int32
	var at, au, av, o, aw, D, ax, E, ay, az, aA, aB int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch F {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	e = ab
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if f&6|base.B2i32(f == 8) == 0 {
		goto i
	}
	g = l0 + x
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if y == 6 {
		goto k
	}
	if base.B2i32(f != 8)|y != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if af == 6 {
		goto m
	}
	z = 11252440
n:
	m.StepsLeft = b - 1
	k = Fn4358(m, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if k != 0 {
		c = k
		h = k
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ah&6 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aj == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ak - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
a:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aB
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	u = Fn4122(m, 0, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if u != 0 {
		e = u
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if U&6 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if W == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if p != 0 {
		e = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	r = Fn4125(m, I, J, 512)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if r != 0 {
		e = r
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if L&6 == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	t = P - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
c:
	ao = m.G0
	n = 16
	d = ao - n
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h + n
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + n
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8428484, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.G0 = d + 16
	if c == 0 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar&64 != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if au&6 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aw == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ax - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA + 28
i:
	if f != 1 {
		g = 0
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	c = 0
	h = ac
	goto c
k:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	h = ad
	goto c
m:
	an = *(*int32)(unsafe.Add(a, _consts[117]))
	c = 0
	h = an
	goto c
l:
	z = g
	goto n
}
func Fn3954(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, r, e, g, i, D, E, j, s, F, G, c, f, h, k, H int32
	var I, l, t, J, K, d, L, N, O, n, P, u, Q, v, R, S int32
	var T, U, o, V, w, W, x, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var p, ag, y, ah, z, ai, aj, ak, al, am, an, q, ao, A, ap, B int32
	var aq, ar, as int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + C
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto h
	}
	if g != 8 {
		goto i
	}
	j = l0 + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if s != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3447(m, e, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 11252440
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if h&6 != 0 {
		goto k
	}
	if h != 8 {
		goto l
	}
	l = l0 + f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3447(m, f, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 11252440
c:
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	if L != 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, _consts[118]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<2)))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4336(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ak&6 != 0 {
		goto o
	}
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if am&6 == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ao == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4336(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return as + 28
h:
	if g == 2 {
		goto q
	}
	i = l0 + e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D != 10 {
		c = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	c = E + 8
	goto b
q:
	c = l0 + e
	goto b
i:
	if g != 1 {
		c = 0
		goto b
	}
	c = e
	goto b
j:
	if s != 10 {
		c = j
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	c = F + 8
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	if h == 2 {
		goto r
	}
	k = l0 + f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H != 10 {
		d = k
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	d = I + 8
	goto c
r:
	d = l0 + f
	goto c
l:
	if h != 1 {
		d = 0
		goto c
	}
	d = f
	goto c
m:
	if t != 10 {
		d = l
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	d = J + 8
	goto c
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if N&6 == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if P == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if T&6 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if V == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	x = W - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4336(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
o:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto p
}
func Fn4246(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, i, s, t, c, f, u, v, w, x, y, z, j, k, A, l int32
	var d, g, n, B, C, D, E, F, e, h, G, H, I, J, K, L int32
	var N, o, O, p, P, Q, q, R, S int32
	_ = R
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch r - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 3:
		goto l
	}
a:
	m.StepsLeft = b
	return
b:
	q = 0
	m.StepsLeft = b - 1
	R = Fn4182(m, q, 70, l0, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	m.StepsLeft = b
	return
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if N == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4336(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	goto a
l:
	j = *(*int32)(unsafe.Add(a, _consts[119]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	A = *(*int32)(unsafe.Add(a, uint32(j)+60))
	l = 28
	d = k + A*l - l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	n = 0
	if base.B2i32(base.B2i32(g == 58)|base.B2i32(g == 137) == n)&base.B2i32(g != 103) == n {
		goto n
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	if B != 4 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C != D {
		goto f
	}
	if g == 184 {
		goto o
	}
	if g&252 == 204 {
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+27))) = uint8(F)
	m.StepsLeft = b
	return
k:
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	s = *(*int32)(unsafe.Add(a, uint32(i)+60))
	t = *(*int32)(unsafe.Add(a, uint32(i)+64))
	c = s*28 + t - 16
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if base.B2i32(f != 137)&base.B2i32(f != 58) == 0 {
		goto r
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	if u != 2 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != w {
		goto d
	}
	switch f - 14 {
	case 0, 38:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 16, 17, 18, 19, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 20, 21, 24, 25:
		goto g
	case 22, 23, 26, 27:
		goto h
	default:
	}
	switch f - 132 {
	case 0, 1:
		goto g
	case 2, 3:
		goto h
	default:
	}
d:
	goto b
r:
	c = c - 28
	goto q
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(z)
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(x)
	y = f - 2
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(y)
	m.StepsLeft = b
	return
n:
	d = d - 28
	goto m
f:
	e = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(k) {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch h - 98 {
	case 0, 3:
		goto t
	case 1, 2:
		goto c
	default:
	}
	if h != 155 {
		goto c
	}
t:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+25))))
	if G != 4 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+4)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != I {
		goto c
	}
	goto b
o:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+24))) = uint8(E)
	goto p
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	if J != 4 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+12)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != L {
		goto i
	}
	if h != 68 {
		goto a
	}
	goto b
i:
	e = e - 28
	goto s
e:
	m.StepsLeft = b
	return
}
func Fn4350(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, c, e, w, x, y, z, A, B, h, C, j, D, E, n int32
	var o, F, G, p, H, I, q, i, J, K, L, N, r, O, P, Q int32
	var R, S, T, U, V, W, X, Y, s, Z, d int32
	var f, t, k, u, g float64
	l = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	e = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch w - 3 {
	case 0:
		goto f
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
	}
	d = l
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
f:
	d = 1
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Z + 8
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, r, c+8, 4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == -1 {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Y != 4 {
		goto p
	}
	s = X
q:
	d = s
	goto a
j:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	d = base.B2i32(N != 0)
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < D {
		d = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = 0
	m.StepsLeft = b - 1
	o = Fn4343(m, j+16, E, c+28, c+8, 1, n, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	switch o {
	case 0:
		d = o
		goto a
	default:
	case 4:
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		goto s
	}
	if base.F64_lt(g, float64(-2.147483648e+09))|base.F64_gt(g, float64(2.147483647e+09)) != 0 {
		goto t
	}
	i = base.I32_trunc_sat_f64_s(g)
c:
	if base.B2i32(l1 == 0)|base.F64_eq(base.F64_convert_i32_s(i), g) != 0 {
		d = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4348(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = i
	goto a
h:
	f = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		goto u
	}
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto v
	}
	h = base.I32_trunc_sat_f64_s(f)
d:
	if base.B2i32(l1 == 0)|base.F64_eq(base.F64_convert_i32_s(h), f) != 0 {
		d = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn4346(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = h
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	d = z
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d = y
	goto a
u:
	m.StepsLeft = b - 1
	Fn4345(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		h = 0
		goto d
	}
b:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn4345(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	t = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), t)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto w
	}
	u = k
x:
	h = base.I32_trunc_sat_f64_u(u)
	goto d
w:
	u = base.F64_add(base.F64_ceil(k), t)
	goto x
r:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = G
	goto a
s:
	m.StepsLeft = b - 1
	Fn4347(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	i = 0
	goto c
t:
	m.StepsLeft = b - 1
	Fn4347(m, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto y
	}
	q = -2147483648
z:
	i = q
	goto c
y:
	q = 2147483647
	goto z
n:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	V = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8430646, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto o
p:
	s = 1
	goto q
}
func Fn4378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, g, c, B, C, D, E, h, F, G, p, q, l, H, I int32
	var i, J, f, r, K, L, N, O, s, P, Q, R, S, t, T, U int32
	var u, v, V, w, n, W, X, Y, Z, x, j, aa, e int32
	var d, y, o, z float64
	k = 0
	A = m.G0
	g = A - 16
	m.G0 = g
	c = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 4:
		goto k
	case 6:
		goto l
	}
d:
	if l0 != c {
		goto m
	}
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 10 {
		goto o
	}
	w = c
	n = u
p:
	switch n {
	case 0:
		x = 8464064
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
	Z = Fn2802(m, n)
	a = m.M
	b = m.StepsLeft
	j = Z
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	m.StepsLeft = b - 1
	Fn4553(m, 8430837, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	e = -1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	t = *(*int32)(unsafe.Add(a, uint32(S)+92))
	if t == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	T = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		e = k
		goto a
	}
	goto d
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	c = Q + 8
	goto g
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if l == 1 {
		goto t
	}
	m.StepsLeft = b - 1
	i = Fn4609(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	f = 16
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(f-16) < uint32(K) {
		goto v
	}
	s = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(P+f))) = uint8(s)
	e = s
	goto a
i:
	d = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto w
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(h)) == 0 {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if G != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h ^ -1
	e = k
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = C ^ -1
	e = k
	goto a
w:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		h = 0
		goto f
	}
b:
	m.StepsLeft = b
	return 0
x:
	m.StepsLeft = b - 1
	Fn4345(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	y = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), y)), d)
	if base.F64_lt(o, float64(0)) != 0 {
		goto B
	}
	z = o
C:
	h = base.I32_trunc_sat_f64_u(z)
	goto f
B:
	z = base.F64_add(base.F64_ceil(o), y)
	goto C
y:
	m.StepsLeft = b - 1
	Fn4346(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto z
A:
	p = -1
	if l0 == c {
		e = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = p
	goto a
t:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	I = *(*int32)(unsafe.Add(a, uint32((H^255)<<2)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	e = 0
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+r))))
	O = N ^ -1
	*(*uint8)(unsafe.Add(a, uint32(L+f))) = uint8(O)
	f = f + 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = V
	goto p
e:
	j = x
	goto c
r:
	x = 8477836
	goto e
q:
	j = 8481809
	goto c
s:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j = Y + 16
	goto c
}
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, E, F, c, G, H, I, e, J, K, L, N, O, P, Q int32
	var g, R, S, n, T, o, U, p, q, h, V, W, X, Y, Z, r int32
	var s, t, f, aa, u, ab, ac, ad, v, w, ae, x, y, z, A, i int32
	var j, B, C, D, af, d, ag, ah, ai int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto i
	}
	if k&8 != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + (U|l1)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != -1 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(X) < uint32(Y) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = r * 24
	f = s + t
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = (aa | l1) << 2
	ab = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ac+u))) = t
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ad <= l1 {
		goto m
	}
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	d = f
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b
	return 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = l1 << 4
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(z) {
		goto f
	}
	A = z << 4
	i = y - A
	j = x + A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	B = 16
	i = i - B
	j = j + B
	goto p
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(l) {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(G) <= uint32(int32(uint32(c)>>1)) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4433(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1<<4)+8)))
	if F == 0 {
		goto d
	}
	goto e
g:
	if uint32(l) < uint32(c) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&128 != 0 {
		goto s
	}
	if e == 8 {
		goto t
	}
	m.StepsLeft = b - 1
	P = Fn4609(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
h:
	R = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = g - S<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
s:
	m.StepsLeft = b - 1
	K = Fn4614(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
	goto h
t:
	m.StepsLeft = b - 1
	N = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto h
l:
	h = q + o
	V = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if l1 == V {
		goto u
	}
v:
	p = h + 12
	goto k
u:
	W = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if W == 0 {
		goto e
	}
	goto v
m:
	v = l1 + 1
	if v < l1 {
		goto w
	}
	w = v
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	goto n
w:
	w = 2147483647
	goto x
f:
	C = 1
	D = l1 + C
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af + C
	d = x + y
	goto o
}
func Fn4468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, G, o, H, c, I, J, K, d, L, N, O, P, Q, R int32
	var S, g, T, U, p, V, q, W, r, s, e, X, Y, Z, aa, ab int32
	var t, u, v, f, ac, w, ad, ae, af, x, y, ag, z, A, B, C int32
	var h, i, D, E, F, ah, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 != 0 {
		goto i
	}
	if l&8 != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (W|l1)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != -1 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Z) < uint32(aa) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	f = u + v
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ac | l1) << 2
	ad = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ae+w))) = v
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if af <= l1 {
		goto m
	}
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	j = f
o:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	k = j
e:
	m.StepsLeft = b
	return k
c:
	z = l1 << 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(B) {
		goto f
	}
	C = B << 4
	h = z - C
	i = C + A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	D = 16
	h = h - D
	i = i + D
	goto p
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(n) {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto c
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(I) <= uint32(int32(uint32(c)>>1)) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4433(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
d:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = G + l1<<4
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if H == 0 {
		goto d
	}
	k = o
	goto e
g:
	if uint32(n) < uint32(c) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(d) {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&128 != 0 {
		goto s
	}
	if d == 8 {
		goto t
	}
	m.StepsLeft = b - 1
	R = Fn4609(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
h:
	T = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = g - U<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p-8))) = -1
	goto c
s:
	m.StepsLeft = b - 1
	N = Fn4614(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto h
t:
	m.StepsLeft = b - 1
	P = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto h
l:
	e = s + q
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l1 == X {
		goto u
	}
v:
	r = e + 12
	goto k
u:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Y == 0 {
		k = e
		goto e
	}
	goto v
m:
	x = l1 + 1
	if x < l1 {
		goto w
	}
	y = x
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	goto n
w:
	y = 2147483647
	goto x
f:
	E = 1
	F = l1 + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah + E
	j = z + A
	goto o
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, t, P, aB, Q, R, e, g, aC, S, aD, u, aE, aF, h, c int32
	var f, v, T, aG, w, U, V, aH, W, X, Y, i, Z, aa, ab, aI int32
	var aJ, aK, ac, j, ad, x, ae, y, l, af, ag, ah, ai, z, A, B int32
	var aj, ak, al, C, am, n, aL, aM, aN, an, aO, ao, aP, ap, aq, o int32
	var aQ, aR, p, ar, aS, aT, D, E, aU, as, F, at, q, r, aV, au int32
	var aW, aX, av, G, aw, H, I, aY, k, s, J, aZ, K, a0, a1, L int32
	var ax, a2, ay, a3, N, az, d, aA int32
	_ = aS
	O = 0
	if l0 == l1 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&32 != 0 {
		goto m
	}
	if t&64 == 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if Q == R {
		goto p
	}
	if uint32(R) < uint32(Q) {
		goto q
	}
	az = -1
r:
	d = az
a:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aA&64 == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return d
l:
	m.StepsLeft = b
	return 0
m:
	P = 0
	m.StepsLeft = b - 1
	Fn4551(m, P, 8534204, P)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
		m.StepsLeft = b
		return 1
	}
u:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t | 32
	goto o
b:
	d = 1
	goto a
p:
	e = O
	g = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aC) <= uint32(g) {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aD&4 != 0 {
		goto x
	}
	u = S + g*24
	aE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	h = u
	c = aE
	f = aF
y:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v == 0 {
		N = e
		goto e
	}
	if l3 != 0 {
		goto z
	}
	if c == 0 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == 0 {
		goto B
	}
	D = ar
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(E+(aU|D)<<2)))
	if as == -1 {
		goto f
	}
	F = as + E
	at = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if at == c {
		H = F
		goto g
	}
	q = F
	r = at
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aV != D) != 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != aW {
		goto h
	}
	m.StepsLeft = b - 1
	aX = Fn6131(m, r+16, c+16, au)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		H = q
		goto g
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if av == -1 {
		goto f
	}
	G = av + E
	aw = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aw != c {
		q = G
		r = aw
		goto D
	}
	H = G
g:
	I = H
E:
	if I == 0 {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	k = I
	s = e
	J = aY
i:
	if J == 12 {
		goto F
	}
	K = h
G:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 12 {
		goto H
	}
	L = k
I:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if a2 == 0 {
		goto J
	}
	if ax == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ay = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto u
	}
	if ay != 0 {
		d = ay
		goto a
	}
	N = s
e:
	e = N
	g = g + 1
	goto v
w:
	d = 0
	goto a
x:
	h = S + g<<4
	c = 0
	f = g
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aG&4 != 0 {
		goto K
	}
	Y = 24
	i = T + e*Y - Y
	Z = e
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = i + 24
	ab = Z + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i+32))))
	if aI == 0 {
		i = aa
		Z = ab
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+44)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+40)))
	ac = aa
	j = aJ
	ad = ab - 1
	x = aK
M:
	if j|c == 0 {
		goto N
	}
	y = 0
	if base.B2i32(c == y)|base.B2i32(j == y) == y {
		goto O
	}
	if c != 0 {
		goto P
	}
	ah = -1
Q:
	d = ah
	goto a
K:
	w = T + e<<4 + 8
	U = e
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	W = w + 16
	if aH == 0 {
		w = W
		U = V
		goto R
	}
	X = V - 1
	ac = W - 24
	j = 0
	ad = X
	x = X
	goto M
j:
	k = ac
	s = ad + 1
	J = v
	goto i
N:
	if x == f {
		goto j
	}
	if uint32(x) < uint32(f) {
		goto S
	}
	ae = -1
T:
	d = ae
	goto a
S:
	ae = 1
	goto T
U:
	ai = 16
	z = 0
	if l == z {
		n = z
		goto k
	}
	A = c + ai
	B = j + ai
	aj = l
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ak == al {
		goto W
	}
	n = ak - al
k:
	if n != 0 {
		d = n
		goto a
	}
	goto j
O:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if l == af {
		goto U
	}
	if uint32(af) < uint32(l) {
		goto X
	}
	ag = -1
Y:
	d = ag
	goto a
X:
	ag = 1
	goto Y
P:
	ah = 1
	goto Q
W:
	C = 1
	am = aj - C
	if am != 0 {
		A = A + C
		B = B + C
		aj = am
		goto V
	}
	n = z
	goto k
A:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aL&4 != 0 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = ao + (aP|f)<<2
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto c
	}
	o = aq + ao
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if f == aQ {
		goto ab
	}
ac:
	ap = o + 12
	goto aa
ad:
	if p != 0 {
		k = p
		s = e
		J = v
		goto i
	}
	goto b
d:
	goto ad
c:
	p = 0
	goto d
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aM) <= uint32(f) {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = aN + f<<4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if aO != 0 {
		p = an
		goto d
	}
	goto c
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aR == 0 {
		p = o
		goto d
	}
	goto ac
B:
	m.StepsLeft = b - 1
	aS = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aT
	goto C
f:
	I = 0
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aZ
	goto G
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	L = a1
	goto I
J:
	if ax == 0 {
		N = s
		goto e
	}
	d = -1
	goto a
q:
	az = 1
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aA & -97
	goto t
}
func Fn4513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, j, c, g, d, H, ag, ah, ai, aj, ak, al, am, an, e, I int32
	var f, ao, k, J, ap, K, l, aq, n, L, ar, N, o, as, p, O int32
	var at, P, Q, au, q, i, R, av, S, T, r, aw, s, ax, t, u int32
	var v, U, V, W, w, X, x, Y, ay, Z, aa, y, az, z, aA, A int32
	var B, C, ab, ac, ad, D, ae, E, h, aB, af, aC, F int32
	G = 0
	j = G
	c = 5381
	g = G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + j
	H = l1 + g
	if 8 <= uint32(H) {
		goto m
	}
	f = l0 - g
	switch H - 1 {
	case 0:
		goto n
	case 1:
		p = f
		O = c
		goto a
	case 2:
		goto o
	case 3:
		n = f
		L = c
		goto b
	case 4:
		goto p
	case 5:
		k = f
		J = c
		goto c
	case 6:
		goto q
	default:
		q = c
	}
r:
	i = q | -2147483648
	R = *(*int32)(unsafe.Add(a, _consts[122]))
	av = *(*int32)(unsafe.Add(a, _consts[123]))
	S = R + (q|av)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != -1 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, _consts[124]))
	ay = *(*int32)(unsafe.Add(a, _consts[125]))
	Z = Y + (ay|i)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != -1 {
		goto v
	}
	m.StepsLeft = b - 1
	h = Fn4609(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	af = h + 16
	if l1 != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+af))) = uint8(aC)
	F = h
d:
	m.StepsLeft = b
	return F
m:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	I = 8
	j = j + I
	c = ag + (ah+(ai+(aj+(ak+(al+(am+(an+c*e)*e)*e)*e)*e)*e)*e)*e
	g = g - I
	goto l
e:
	au = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	q = au + P*33
	goto r
a:
	at = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	P = at + O*33
	Q = p + 1
	goto e
f:
	as = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	O = as + N*33
	goto a
b:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	N = ar + L*33
	o = n + 1
	goto f
g:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	L = aq + K*33
	goto b
c:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	K = ap + J*33
	l = k + 1
	goto g
q:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = l0 - g + 1
	J = ao + c*33
	goto c
n:
	P = c
	Q = f
	goto e
o:
	N = c
	o = f
	goto f
p:
	K = c
	l = f
	goto g
t:
	r = T + R
	aw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aw != i {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ax != l1 {
		goto h
	}
	t = 0
	if l1 == t {
		x = t
		goto i
	}
	u = s + 16
	v = l0
	U = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V == W {
		goto A
	}
	x = V - W
i:
	if x == 0 {
		F = s
		goto d
	}
h:
	S = r + 12
	goto s
A:
	w = 1
	X = U - w
	if X != 0 {
		u = u + w
		v = v + w
		U = X
		goto z
	}
	x = t
	goto i
v:
	y = aa + Y
	az = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if az != i {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aA != l1 {
		goto j
	}
	A = 0
	if l1 == A {
		E = A
		goto k
	}
	B = z + 16
	C = l0
	ab = l1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ac == ad {
		goto C
	}
	E = ac - ad
k:
	if E == 0 {
		F = z
		goto d
	}
j:
	Z = y + 12
	goto u
C:
	D = 1
	ae = ab - D
	if ae != 0 {
		B = B + D
		C = C + D
		ab = ae
		goto B
	}
	E = A
	goto k
w:
	m.StepsLeft = b
	return 0
x:
	base.MemoryCopy(m, af, l0, l1)
	goto y
}
func Fn4537(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, P, c, g, h, x, d, y, Q, R, l, z, A, B, e, S int32
	var f, T, U, C, V, W, X, Y, Z, aa, ab, ac, ad, n, D, E int32
	var F, o, p, q, ae, af, i, r, ag, ah, ai, aj, G, ak, al, am int32
	var an, s, H, I, J, t, j, ao, ap, aq, K, L, u, N, v, O int32
	var ar, w, as, at, au, av, aw int32
	var ax int64
	_, _, _ = Q, ac, ai
	k = 0
	P = m.G0
	c = P - 544
	m.G0 = c
	g = k
	h = k
	x = -1
	d = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch x - 1 {
	case 0:
		J = g
		t = h
		j = d
		goto b
	case 1:
		F = g
		o = h
		p = d
		goto c
	case 2:
		B = g
		e = h
		goto d
	default:
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	Q = 11252696
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	l = c + 368
	*(*int32)(unsafe.Add(a, _consts[126])) = l
	z = c + 12
	A = 0
	if 0|base.B2i32(z == A) == A {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = *(*int32)(unsafe.Add(a, _consts[127]))
	if av != 0 {
		goto i
	}
j:
	m.G0 = c + 544
	m.StepsLeft = b
	return
a:
	aq = int32(m.ExcTag)
	ax = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aq == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	m.StepsLeft = b
	return
b:
	if J == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[126])) = j
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = t
	m.StepsLeft = b - 1
	Fn4480(m, 11252816)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
c:
	if F == 0 {
		goto o
	}
p:
	s = c + 16
	*(*int32)(unsafe.Add(a, _consts[126])) = s
	H = c + 12
	I = 0
	if 0|base.B2i32(H == I) == I {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if B == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[126])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = e
	m.StepsLeft = b - 1
	Fn4091(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 11252696
	ad = *(*int32)(unsafe.Add(a, _consts[126]))
	n = c + 192
	*(*int32)(unsafe.Add(a, _consts[126])) = n
	D = c + 12
	E = 0
	if 0|base.B2i32(D == E) == E {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	B = y
	e = R
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = d
	S = 0
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(S)
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	if f != 0 {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn64(m, 11164580)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn64(m, 11164616)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn227(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn226(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[16])) = 0
	aa = 0
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(aa)
	goto s
v:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	C = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[17])) = 0
	goto w
x:
	F = 0
	o = e
	p = ad
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	goto x
o:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = p
	q = *(*int32)(unsafe.Add(a, _consts[130]))
	if q != 0 {
		goto y
	}
z:
	goto p
y:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+20))
	af = *(*int32)(unsafe.Add(a, uint32(q)+16))
	i = af
	r = ae * 24
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	Fn4476(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	Fn4606(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 0
	goto z
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ag != 0 {
		goto C
	}
D:
	G = 24
	i = i + G
	r = r - G
	goto A
C:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	ai = Fn116(m, ah, 8)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto D
E:
	J = 0
	t = o
	j = p
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = j
	m.StepsLeft = b - 1
	Fn4154(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto n
k:
	K = int32(ax)
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	N = c + 12
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if base.B2i32(O == v)|base.B2i32(N == v) == v {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if w != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn5958(m, u, L)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if ar == N {
		goto I
	}
	w = 0
J:
	goto G
I:
	w = O
	goto J
H:
	as = *(*int32)(unsafe.Add(a, uint32(c)+540))
	at = *(*int32)(unsafe.Add(a, uint32(c)+536))
	g = L
	h = as
	x = w
	d = at
	goto f
i:
	aw = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[115])) = aw
	goto j
}
func Fn4578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, q, d, r, D, s, t, e, g, h, i, u, v, E, j, k int32
	var l, w, F, n, x, G, f, o, H, I, y, J, z, K, L, N int32
	var O, c, A, B, P, Q, R, p, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var ab float64
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = C + l3
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = q
	d = l1 + 352
	if l3 == 1 {
		goto e
	}
	s = l2 & 31
	t = 5
	e = int32(uint32(l2) >> (uint(t) % 32))
	g = l2 + l3
	h = g - 1
	i = int32(uint32(h) >> (uint(t) % 32))
	if e != i {
		goto f
	}
	x = d + e<<2
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	f = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = G & (f<<(uint(s)%32)&int32(uint32(f)>>(uint(h^f)%32)) ^ f)
	o = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1+l2<<2)+416)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o == H {
		goto g
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if base.B2i32(l1 == I)|base.B2i32(q != 511) == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
e:
	r = d + int32(uint32(l2)>>3)&536870908
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D & base.I32_rotl(int32(-2), l2)
	o = l2 + 1
	goto b
f:
	u = e << 2
	v = d + u
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	j = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = E & int32(int64(j<<(uint(s)%32))^int64(j))
	k = e ^ j + i
	l = l1 + u + 356
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		w = d + i<<2
		F = *(*int32)(unsafe.Add(a, uint32(w)))
		n = -1
		*(*int32)(unsafe.Add(a, uint32(w))) = F & (int32(uint32(n)>>(uint(h^n)%32)) ^ n)
		o = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	k = k - 1
	l = l + 4
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	goto h
l:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if J != l1 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if K != l1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	c = O - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	ab = *(*float64)(unsafe.Add(a, uint32(l0)+184))
	if base.F64_lt(base.F64_convert_i32_s(A+c), base.F64_add(ab, float64(0.1))) == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = A + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = l1
	goto j
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = R - 2097152
	p = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if p == 0 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	U = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(T) <= uint32(U) {
		goto r
	}
d:
	m.StepsLeft = b - 1
	Fn4568(m, l0, l1, 2097152)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if c != B {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if P < 4 {
		goto c
	}
	goto o
r:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b - 1
	Fn4568(m, l0, X, 2097152)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto p
q:
	if c == B {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = S + 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, c, q, d, r, e, s, f, t, g int32
	var h, u, v, w, x, y, z, i int32
	if base.B2i32(26 < uint32(l1))|l2 == 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 1346589253 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b&1 == 0 {
		goto f
	}
	switch l1 {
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
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 12:
		goto s
	case 13:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 18:
		goto y
	case 19:
		goto z
	case 20:
		goto A
	case 21:
		goto B
	case 22:
		goto C
	case 23:
		goto D
	case 24:
		goto E
	case 25:
		goto F
	case 26:
		goto G
	default:
		i = -34
	}
H:
	return i
c:
	return 4
d:
	return -51
e:
	return -31
f:
	return -32
b:
	return -55
a:
	i = 0
	goto H
C:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	goto a
A:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 112
	goto a
x:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	goto a
y:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto a
w:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+102)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	goto a
v:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	goto a
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if h == -1 {
		goto b
	}
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>13) & 1
	goto a
r:
	if b&128 != 0 {
		goto I
	}
	g = 0
J:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>7) & 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>10) & 1
	goto a
F:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f == -1 {
		goto b
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>11) & 1
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>22) & 1
	goto a
E:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s<<3 + 88
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = (l0 + 20) & (b << 25 >> 31)
	goto a
l:
	if b&16 != 0 {
		goto K
	}
	e = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto a
m:
	if b&16 != 0 {
		goto M
	}
	d = int32(uint32(b)>>8) & 2
N:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto a
G:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	goto a
B:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c != -1 {
		goto a
	}
	goto b
k:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto a
j:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto a
i:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	goto a
M:
	d = 1
	goto N
K:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = r
	goto L
I:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	g = t
	goto J
}
func Fn4725(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, P, b, g, Q, h, R, S, T, s, t, u, U, V, v, w int32
	var W, X, x, y, z, A, Y, i, Z, aa, ab, B, C, D, ac, ad int32
	var E, p, F, ae, af, ag, ah, q, r, ai, G, H, aj, ak, al, I int32
	var J, j, e, am, an, ao, K, ap, f, aq, ar, as, L, N, k, l int32
	var n, o, at, au int32
	var O int64
	d = 0
	P = m.G0
	b = P - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	base.MemoryFill(m, b+32, d, int32(48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if uint32(g-7) <= 4294967291 {
		goto j
	}
	h = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch R - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	u = 1
	m.StepsLeft = c - 1
	U = Fn2829(m, h, b+92, u)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		L = h
		N = u
		goto e
	}
	v = d
m:
	w = l0 - -64
	m.StepsLeft = c - 1
	W = Fn2832(m, w, b+32, b+8, 0, b+4)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn2833(m, b+8)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch Z - 6 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	D = 3
	m.StepsLeft = c - 1
	ac = Fn2829(m, i, b+88, D)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		L = i
		N = D
		goto e
	}
	E = d
q:
	if g == 3 {
		goto f
	}
	p = l0 + 96
	F = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ae == F {
		goto r
	}
	m.StepsLeft = c - 1
	ag = Fn2822(m, p, b+84, 4)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		I = p
		J = F
		goto g
	}
s:
	if uint32(g) < 5 {
		goto f
	}
	q = l0 + 112
	if g != 6 {
		goto t
	}
	r = l0 + 128
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ai == 4 {
		goto u
	}
	H = 6
	m.StepsLeft = c - 1
	aj = Fn2822(m, r, b+80, H)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		I = r
		J = H
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = al
	e = q
d:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	an = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m.StepsLeft = c - 1
	K = Fn4726(m, l1, am, v, b+32, b+8, an, E, ao, j)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aq != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn4338(m, f+8)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
b:
	m.G0 = b + 96
	m.StepsLeft = c
	return
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.StepsLeft = c - 1
	Fn2807(m, k, n, at, o, l)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = c - 1
	Fn2806(m, 3, 6)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		k = 1
		l = d
		n = d
		o = 0
		goto c
	}
a:
	m.StepsLeft = c
	return
e:
	k = 9
	l = L
	n = N
	o = 26
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	v = s
	goto m
l:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	s = T
	t = 0
	goto h
k:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	s = d
	t = S
	goto h
n:
	x = 2
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 0 {
		goto w
	}
	z = 9
x:
	if y != 0 {
		goto y
	}
	A = 12
z:
	k = z
	l = w
	n = x
	o = A
	goto c
w:
	z = x
	goto x
y:
	A = 0
	goto z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	E = B
	goto q
p:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	B = ab
	C = 0
	goto i
o:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	B = d
	C = aa
	goto i
f:
	j = 0
	e = d
	goto d
g:
	k = 9
	l = I
	n = J
	o = 0
	goto c
r:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	goto s
t:
	j = 0
	e = q
	goto d
u:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	j = G
	e = q
	goto d
v:
	m.StepsLeft = c - 1
	Fn2897(m, f, K)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var A, B, C, e, f, g, D, E, F, G, H, I, J, K, L, N int64
	var r, s, t, u, O, h, i, j, v, P, w, Q, x, R, y int64
	var c, S, k, z, T, l, b, p, n, o, q int32
	if l1 == 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A + base.I64_extend_i32_u(l2)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c+l2) <= 31 {
		goto c
	}
	k = l1 + l2
	if c != 0 {
		goto d
	}
	l = l1
e:
	if uint32(l+32) <= uint32(k) {
		goto f
	}
	n = l
g:
	if uint32(k) <= uint32(n) {
		goto a
	}
	o = k - n
	if o == 0 {
		q = o
		goto b
	}
	base.MemoryCopy(m, l0+40, n, o)
	q = o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q
a:
	m.StepsLeft = d
	return
c:
	if l2 != 0 {
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = S + l2
	goto b
h:
	base.MemoryCopy(m, l0+c+40, l1, l2)
	goto i
d:
	z = 32 - c
	if z != 0 {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	e = -4417276706812531889
	f = 31
	g = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(B+C*e, f) * g
	D = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_rotl(D+E*e, f) * g
	F = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(F+G*e, f) * g
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_rotl(H+I*e, f) * g
	l = l1 - T + 32
	goto e
j:
	base.MemoryCopy(m, l0+40+c, l1, z)
	goto k
f:
	J = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b = l
	r = J
	s = K
	t = L
	u = N
l:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	h = -4417276706812531889
	i = 31
	j = -7046029288634856825
	v = base.I64_rotl(O*h+u, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b+8)))
	w = base.I64_rotl(P*h+t, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b+16)))
	x = base.I64_rotl(Q*h+s, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	R = *(*int64)(unsafe.Add(a, uint32(b+24)))
	y = base.I64_rotl(R*h+r, i) * j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	p = b + 32
	if uint32(p) <= uint32(k-32) {
		b = p
		r = y
		s = x
		t = w
		u = v
		goto l
	}
	n = p
	goto g
}
func Fn5041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, V, c, W, X, Y, z, Z, A, B, aa, ab, ac, ad, d, ae int32
	var af, C, e, ag, ah, ai, h, n, aj, o, ak, p, q, al, r, s int32
	var t, D, E, F, u, G, v, H, am, an, ao, ap, I, J, aq, K int32
	var ar, as, i, w, at, j, au, av, aw, f, ax, ay, az, L, N, x int32
	var y, O, P, aA, aB, Q, k, R, l, S, T, aC, aD, aE, aF, U int32
	var aG int32
	_, _ = ao, aE
	g = 0
	V = m.G0
	c = V - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	m.StepsLeft = b - 1
	X = Fn2837(m, W, 8466401, c+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z&-3 != 0 {
		goto i
	}
	if z == 0 {
		d = g
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A == 0 {
		d = g
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn4116(m, A)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	d = B
f:
	if l2 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ae = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C != 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = as
	w = ar << 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if at == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if au != l3 {
		goto c
	}
	if d == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	f = Fn4115(m, av, aw, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if f == 0 {
		goto n
	}
	if d == f {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if az&1 != 0 {
		goto o
	}
	Q = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(k == d)
	if k == d {
		l = R
		goto e
	}
	if k != 0 {
		Q = k
		goto p
	}
	l = R
e:
	S = l
q:
	if S == 0 {
		goto c
	}
g:
	T = c + 32
	m.StepsLeft = b - 1
	Fn5042(m, T, l2, j, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aE = Fn4465(m, aD, T)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	U = 16
	i = i + U
	w = w - U
	goto m
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8474690, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
j:
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8496753, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
r:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = b - 1
	e = Fn4417(m, C, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = ai
	n = ah << 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&64 != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto b
	}
	if J&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aj == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ak != l3 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if e != p {
		goto u
	}
v:
	H = c + 32
	m.StepsLeft = b - 1
	Fn5042(m, H, l2, o, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ao = Fn4465(m, an, H)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	I = 16
	h = h + I
	n = n - I
	goto s
u:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != al {
		goto d
	}
	r = 0
	if q == r {
		v = r
		goto h
	}
	s = p + 16
	t = e + 16
	D = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E == F {
		goto x
	}
	v = E - F
h:
	if v != 0 {
		goto d
	}
	goto v
x:
	u = 1
	G = D - u
	if G != 0 {
		s = s + u
		t = t + u
		D = G
		goto w
	}
	v = r
	goto h
n:
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	if ay == 0 {
		goto c
	}
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if L == 0 {
		goto y
	}
	N = L + 1
	x = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = N - 1
	O = 0
	P = base.B2i32(y != O)
	if y == O {
		l = P
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+284))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+x)))
	if aB != d {
		N = y
		x = x + 4
		goto z
	}
	l = P
	goto e
y:
	S = 0
	goto q
}
func Fn5133(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, Y, c, Z, z, aa, g, ab, ac, A, ad, ae, af, B, C, n int32
	var o, ag, ah, D, ai, aj, E, F, G, H, I, J, K, ak, al, am int32
	var L, an, ao, ap, aq, ar, e, p, as, N, at, O, P, au, av, h int32
	var d, Q, aw, ax, q, r, ay, R, s, S, i, j, az, T, aA, aB int32
	var U, t, V, u, v, aC, aD, w, aE, aF, aG, x, aH, W, k, aI int32
	var aJ, X, y, aK, l, aL, aM int32
	_, _, _ = aq, aw, aF
	f = 0
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 2 {
		goto k
	}
	g = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ab - 6 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	}
	A = 1
	m.StepsLeft = b - 1
	ad = Fn2829(m, g, c+28, A)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		E = g
		F = A
		G = 32
		goto n
	}
	n = f
o:
	o = l0 - -64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag == 6 {
		goto p
	}
	D = 2
	m.StepsLeft = b - 1
	ai = Fn2829(m, o, c+24, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto c
	}
	E = o
	F = D
	G = 4
n:
	H = E
	I = F
	J = G
	K = 9
q:
	m.StepsLeft = b - 1
	Fn2807(m, K, I, 0, J, H)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	if n != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	L = Fn4116(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if L != 0 {
		e = L
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 16
	ap = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	aq = Fn2795(m, ap, 0, 8399538, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
k:
	z = 2
	m.StepsLeft = b - 1
	Fn2806(m, z, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		H = 0
		I = f
		J = f
		K = 1
		goto q
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	n = B
	goto o
m:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	B = af
	C = 0
	goto e
l:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	B = f
	C = ac
	goto e
p:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if as&1 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if N == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[109]))
	O = *(*int32)(unsafe.Add(a, uint32(at+N)))
	if O != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	au = Fn2839(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = au
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q == 0 {
		goto u
	}
	q = Q
v:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = *(*int32)(unsafe.Add(a, uint32(r+(ay|q)<<2)))
	if R == -1 {
		goto h
	}
	s = R + r
	S = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if S == d {
		u = s
		goto i
	}
	i = s
	j = S
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(az != q) != 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != aA {
		goto j
	}
	m.StepsLeft = b - 1
	aB = Fn6131(m, j+16, d+16, T)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		u = i
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U == -1 {
		goto h
	}
	t = U + r
	V = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if V != d {
		i = t
		j = V
		goto w
	}
	u = t
i:
	v = u
x:
	if v == 0 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(p-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(p-16))) = x
	aH = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(p-12))) = aH
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = k
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aI&64 != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ + 1
	X = 262
A:
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = X
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+24))
	l = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = l
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aL&64 != 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = 262
	goto b
r:
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e = al
	goto d
f:
	h = e + 128
	goto g
s:
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P != 0 {
		h = P
		goto g
	}
	goto t
u:
	m.StepsLeft = b - 1
	aw = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = ax
	goto v
h:
	v = 0
	goto x
y:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD + w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC + w
	aE = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	aF = Fn2795(m, aE, 0, 8399121, c+w)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
z:
	X = 6
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = 6
	goto b
}
func Fn5280(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, H, I, J, f, p, K, L, q, N, O, r, P, s, Q int32
	var t, R, u, S, v, T, i, w, j, U, k, V, x, W, l, y int32
	var z, X, A, Y, d, e, Z, aa, ab, h, ac, ad, g, ae, B, C int32
	var D, E, af, ag, n, o, ah, F int32
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(J-16)))
	if f == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8581403
	r = b + 72
	m.StepsLeft = c - 1
	Fn4637(m, r, 8569390, b - -64)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if s != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if t != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if u != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = w + 2
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(j) < uint32(U) {
		l = j
		y = i
		z = w
		goto p
	}
	k = j
q:
	m.StepsLeft = c - 1
	Fn4634(m, b+72, k)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = k
	y = x
	z = W
p:
	X = 2653
	*(*uint16)(unsafe.Add(a, uint32(y+z)+16)) = uint16(X)
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(A+l)+16)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(Z) <= uint32(e) {
		goto r
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	h = Fn4611(m, d, e&-8+24)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad & -513
	n = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	o = n
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ah&64 != 0 {
		goto t
	}
	F = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn2805(m)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if p != 0 {
		goto v
	}
w:
	q = 0
	m.StepsLeft = c - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
v:
	K = *(*int32)(unsafe.Add(a, uint32(p)+16))
	L = *(*int32)(unsafe.Add(a, _consts[132]))
	if K == L {
		goto b
	}
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	m.StepsLeft = c - 1
	Fn4637(m, r, 8569409, b+48)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	m.StepsLeft = c - 1
	Fn4637(m, b+72, 8569409, b+32)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	m.StepsLeft = c - 1
	Fn4637(m, b+72, 8569383, b+16)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	m.StepsLeft = c - 1
	Fn4637(m, b+72, 8569979, b)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
o:
	k = 2
	goto q
r:
	o = d
	goto s
c:
	m.StepsLeft = c - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(B) {
		goto x
	}
	C = B
y:
	D = C + 1
	if D != 0 {
		goto z
	}
A:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		n = g
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag - 1
	n = g
	goto d
x:
	C = e
	goto y
z:
	E = 16
	base.MemoryCopy(m, g+E, d+E, D)
	goto A
t:
	F = 6
	goto u
}
func Fn5365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, l, s, ac, t, u, J, d, v, i, e, K, ad, ae, af int32
	var ag, ah, ai, aj, ak, f, L, g, al, N, w, am, O, x, an, P int32
	var y, ao, Q, z, ap, R, A, aq, S, T, ar, B, U, as, V, W int32
	var n, at, C, au, av, D, aw, E, j, ax, ay, az, aA, o, aB, X int32
	var aC, F, aD, aE, aF, aG, aH, aI, aJ, p, aK, aL, G, aM, aN, aO int32
	var aP, aQ, aR, Y, aS, q, aT, aU, H, aV, aW, aX, k, r, aY, aZ int32
	var Z, a0, h, a1, aa, a2, a3, a4, a5, I, a6 int32
	var a7 int64
	ab = m.G0
	c = ab - 80
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = Fn5352(m, l+-64)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	J = *(*int32)(unsafe.Add(a, _consts[133]))
	d = 5381
	v = u
	i = u
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l2 + v
	K = l3 + i
	if 8 <= uint32(K) {
		goto o
	}
	g = l2 - i
	switch K - 1 {
	case 0:
		goto p
	case 1:
		R = d
		A = g
		goto d
	case 2:
		goto q
	case 3:
		P = d
		y = g
		goto e
	case 4:
		goto r
	case 5:
		N = d
		w = g
		goto f
	case 6:
		goto s
	default:
		B = d
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(J)+16))
	as = *(*int32)(unsafe.Add(a, uint32(J)+12))
	V = U + (as|B)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == -1 {
		goto v
	}
	n = W + U
	at = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if at != B|-2147483648 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if au != l3 {
		goto c
	}
	m.StepsLeft = b - 1
	av = Fn6131(m, C+16, l2, l3)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		D = n
		goto g
	}
c:
	V = n + 12
	goto u
a:
	m.StepsLeft = b
	return
h:
	m.G0 = c + 80
	m.StepsLeft = b
	return
w:
	if D == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	j = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	switch l4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	aQ = Fn2837(m, aP, 8389030, c+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aS
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a7
	q = l - 36
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aU = aT + 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aU)
	H = 0
	m.StepsLeft = b - 1
	Fn4111(m, E, H, H, l1, 2, c+48, H)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aX = aW - 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aX)
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aY&64 != 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	Z = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4478(m, r)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(a1) < 2 {
		goto A
	}
	m.StepsLeft = b - 1
	aa = Fn4449(m, h)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a3&64 != 0 {
		I = aa
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a4 - 1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = a5
j:
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	m.StepsLeft = b - 1
	Fn4337(m, c+48)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto h
o:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 33
	L = 8
	d = ad + (ae+(af+(ag+(ah+(ai+(aj+(ak+d*f)*f)*f)*f)*f)*f)*f)*f
	v = v + L
	i = i - L
	goto n
k:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	B = ar + S*33
	goto t
d:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	S = aq + R*33
	T = A + 1
	goto k
l:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	R = ap + Q*33
	A = z + 1
	goto d
e:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	Q = ao + P*33
	z = y + 1
	goto l
m:
	an = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	P = an + O*33
	y = x + 1
	goto e
f:
	am = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	O = am + N*33
	x = w + 1
	goto m
s:
	al = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	N = al + d*33
	w = l2 - i + 1
	goto f
p:
	S = d
	T = g
	goto k
q:
	Q = d
	z = g
	goto l
r:
	O = d
	x = g
	goto m
g:
	goto w
v:
	D = 0
	goto g
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8507505, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	aH = Fn2837(m, aG, 8462900, c+32)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	p = l - 36
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aL = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aL)
	G = 0
	m.StepsLeft = b - 1
	Fn4111(m, E, G, G, l1, 2, c+48, G)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aO = aN - 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aO)
	goto b
y:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if az != 0 {
		goto B
	}
	o = l - 36
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	X = 1
	aC = aB + X
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aC)
	F = 0
	m.StepsLeft = b - 1
	Fn4111(m, E, F, F, l1, X, c+48, F)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aF = aE - 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aF)
	goto b
B:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
A:
	I = h
	goto j
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, c, X, Y, as, at, au, av, aw, n, Z, o, ax, B, p, ay int32
	var az, C, q, aA, aB, r, aa, D, d, E, aC, ab, s, F, aD, aE int32
	var t, G, aF, aG, u, ac, v, aH, e, aI, w, ad, aJ, aK, H, I int32
	var aL, ae, aM, af, aN, aO, J, aP, aQ, aR, ag, ah, aS, aT, ai, aU int32
	var aV, aW, aX, aY, aj, k, K, L, aZ, x, ak, l, a0, N, O, al int32
	var am, f, y, a1, a2, an, g, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, h, i, P, be, ao, z, Q, bf, bg, A, R, bh, bi, j int32
	var S, T, ap, bj, bk, U, V, aq, bl, bm, W, bn, bo int32
	_, _, _, _, _ = at, aX, a4, a6, bc
	ar = m.G0
	c = ar - 32
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X <= 0 {
		goto q
	}
	m.StepsLeft = b - 1
	av = Fn4431(m, X)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	n = l0 + 48
	Z = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ax&4 != 0 {
		goto r
	}
	C = 8
	q = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == o {
		r = o
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+C))))
	if aB != 0 {
		goto t
	}
	C = C + 24
	q = q + 1
	goto s
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
q:
	if l1 == 1 {
		goto u
	}
	Y = 8392762
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	as = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	at = Fn2795(m, as, 0, 8437425, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
u:
	Y = 8403488
	goto v
a:
	m.StepsLeft = b
	return
w:
	if l1 == 1 {
		goto x
	}
	aa = 12
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(d) < uint32(D) {
		goto y
	}
	E = d
z:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = aC & 4
	if ab != 0 {
		goto A
	}
	t = d
	G = d*24 + 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == E {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+G))))
	if aG != 0 {
		u = t
		goto k
	}
	t = t + 1
	G = G + 24
	goto B
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	goto w
r:
	B = 8
	p = Z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == o {
		r = o
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+B))))
	if az == 0 {
		B = B + 16
		p = p + 1
		goto C
	}
	r = p
	goto d
t:
	r = q
	goto d
x:
	aa = 8
	goto j
D:
	bn = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	Fn2776(m, bn, 8496375, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
g:
	if v != 0 {
		goto E
	}
	e = 0
F:
	if e == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if aI != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)+240))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	H = c + 8
	I = 0
	m.StepsLeft = b - 1
	Fn4111(m, aK, w, ad, H, I, I, I)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ae == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4337(m, H)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ae != 3 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(af)+240))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+aa)))
	J = 0
	m.StepsLeft = b - 1
	Fn4111(m, aO, w, af, H, J, J, J)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aQ == 0 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = aR
G:
	if ai&2 != 0 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	bc = Fn4465(m, bb, c+8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(i) < uint32(h) {
		goto I
	}
	P = i
J:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = be & 4
	if ao != 0 {
		goto K
	}
	A = i
	R = i*24 + 8
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == P {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+R))))
	if bi != 0 {
		j = A
		goto m
	}
	A = A + 1
	R = R + 24
	goto L
y:
	E = D
	goto z
f:
	v = 0
	goto g
k:
	if uint32(D) <= uint32(u) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab != 0 {
		goto M
	}
	v = ac + u*24
	goto g
A:
	s = d
	F = d<<4 | 8
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == E {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+F))))
	if aE != 0 {
		u = s
		goto k
	}
	s = s + 1
	F = F + 16
	goto N
M:
	v = ac + u<<4
	goto g
E:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	e = aH
	goto F
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ag&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
		ai = ag
		goto G
	}
	ah = *(*int32)(unsafe.Add(a, _consts[134]))
	if l1 == 1 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn2776(m, ah, 8437460, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
O:
	m.StepsLeft = b - 1
	Fn2776(m, ah, 8437501, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
H:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	switch aU - 4 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	Fn2776(m, a9, 8527992, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < K {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K <= 47 {
		goto R
	}
S:
	x = k + 16
	ak = c + 28
	l = 0
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	N = base.B2i32(a0 == 45)
	O = int32(*(*int8)(unsafe.Add(a, uint32(x+N))))
	if base.B2i32(O == 48)&base.B2i32(2 <= uint32(L)) != 0 {
		g = l
		goto c
	}
	al = L - N
	am = 10
	if base.B2i32(am < al)|base.B2i32(al == am)&base.B2i32(51 <= O) != 0 {
		g = l
		goto c
	}
	f = O - 48
	y = N + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f
	if L == y {
		goto U
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x+y))))
	an = (a2 - 48) & 255
	if 9 < uint32(an) {
		g = l
		goto c
	}
	f = f*10 + an
	y = y + 1
	goto T
P:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	aX = Fn4467(m, aV, aW, c+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto h
e:
	m.StepsLeft = b - 1
	a6 = Fn4453(m, aj, k, c+8)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto h
R:
	if K != 45 {
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((aZ-58)&255) < 246 {
		goto e
	}
	goto S
V:
	if g == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	a4 = Fn4467(m, aj, a3, c+8)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto h
c:
	goto V
U:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a1 == 45 {
		goto W
	}
	if f < 0 {
		g = l
		goto c
	}
X:
	g = 1
	goto c
W:
	if f-1 < 0 {
		g = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0 - f
	goto X
n:
	goto j
I:
	P = h
	goto J
i:
	goto n
m:
	if uint32(h) <= uint32(j) {
		goto i
	}
	if ao != 0 {
		goto Y
	}
	U = j
	V = j*24 + 32
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == h-1 {
		goto o
	}
	aq = U + 1
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+V))))
	if bm == 0 {
		U = aq
		V = V + 24
		goto Z
	}
	W = aq
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	goto n
K:
	z = i
	Q = i<<4 | 8
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == P {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+Q))))
	if bg != 0 {
		j = z
		goto m
	}
	z = z + 1
	Q = Q + 16
	goto aa
o:
	W = h
	goto p
Y:
	S = j
	T = j<<4 + 24
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == h-1 {
		goto o
	}
	ap = S + 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+T))))
	if bk == 0 {
		S = ap
		T = T + 16
		goto ab
	}
	W = ap
	goto p
}
func Fn5748(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, r, B, C, D, E, F, G, H, s, I, g, k, J, l int32
	var K, n, L, N, o, t, O, P, e, Q, R, S, u, T, U, V int32
	var p, W, X, d, f, Y, Z, aa, i, ab, ac, h, ad, v, w, x int32
	var y, ae, af, q, ag, j, ah, z, ai int32
	A = m.G0
	c = A - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(r-40)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	F = Fn1297(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	H = *(*int32)(unsafe.Add(a, uint32(r-28)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	m.StepsLeft = b - 1
	Fn1289(m, c+24, c+8, c+s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = E
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto g
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1298(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p != 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[29]))
	j = ag
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah&64 != 0 {
		goto j
	}
	z = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto l
	}
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn1289(m, c+24, g+8, c+4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = e
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(l) < uint32(K) {
		o = l
		t = k
		goto o
	}
	n = l
p:
	m.StepsLeft = b - 1
	Fn4634(m, c+24, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = n
	t = N
o:
	O = 58
	*(*uint8)(unsafe.Add(a, uint32(o+t+15))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q + 1
	m.StepsLeft = b - 1
	Fn1289(m, c+24, g+8, c+4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	if u != 0 {
		g = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
n:
	n = 1
	goto p
i:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(p+W)+16)) = uint8(X)
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(Y) <= uint32(f) {
		goto q
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn4611(m, d, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac & -513
	q = i
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	j = q
	goto c
q:
	j = d
	goto c
d:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(v) {
		goto r
	}
	w = v
s:
	x = w + 1
	if x != 0 {
		goto t
	}
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		q = h
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af - 1
	q = h
	goto e
r:
	w = f
	goto s
t:
	y = 16
	base.MemoryCopy(m, h+y, d+y, x)
	goto u
j:
	z = 6
	goto k
}
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aR, aS, c, aT, p, aU, Z, aa, ab, ac, aV, ad, aW, aX, ae int32
	var A, aY, k, l, af, aZ, B, ag, ah, a0, ai, a1, aj, ak, q, r int32
	var al, C, am, a2, a3, an, ao, g, ap, a4, a5, a6, aq, a7, a8, s int32
	var t, u, D, E, f, d, o, ar, a9, ba, bb, bc, bd, be, bf, bg int32
	var i, as, n, bh, at, F, bi, au, G, bj, av, H, bk, aw, I, bl int32
	var ax, J, bm, ay, az, bn, K, aA, bo, aB, aC, v, bp, L, bq, br int32
	var N, bs, w, bt, aD, bu, j, aE, bv, bw, O, P, bx, aF, Q, aG int32
	var x, y, by, aH, bz, bA, aI, R, aJ, S, T, bB, z, bC, aK, bD int32
	var bE, e, h, bF, bG, aL, bH, aM, aN, bI, U, V, bJ, bK, bL, aO int32
	var bM, W, X, bN, aP, bO int32
	var aQ, bP, bQ, bR int64
	_ = bv
	Y = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4609(m, (aR-int32(uint32(aS^-1)>>30)&Y)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	p = c + 16
	m.StepsLeft = b - 1
	Fn2624(m, p, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == Z {
		goto c
	}
	ab = c + 48
	ac = aa << 4
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aV&2 == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if ad == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, _consts[109]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ad)))
	ae = aX
q:
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aY != 1 {
		goto r
	}
	q = A
	r = ab
	al = ac
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bQ
	C = 16
	am = al - C
	if am != 0 {
		q = q + C
		r = r + C
		al = am
		goto s
	}
c:
	if l1 == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bE
	e = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if l2 == 0 {
		aP = e
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bG
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aL
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bH
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aN
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bI
	U = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = U
	m.StepsLeft = b - 1
	V = Fn4613(m, U, aM, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	bK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = bK * bL
	if aO != 0 {
		goto u
	}
v:
	W = V
	X = aN
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		W = W + U
		X = X - 1
		goto w
	}
a:
	m.StepsLeft = b
	return 0
d:
	ae = l0 + 28
	goto q
r:
	k = A
	l = ab
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(k+af)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = 8
	ah = *(*int32)(unsafe.Add(a, uint32(k+ag)))
	*(*int32)(unsafe.Add(a, uint32(l+ag))) = ah
	*(*int32)(unsafe.Add(a, uint32(l+af))) = aZ
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if ah&65280 != 0 {
		goto z
	}
A:
	ai = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(k+ai)))
	*(*int32)(unsafe.Add(a, uint32(l+ai))) = a1
	aj = 16
	ak = k + aj
	if ak != A+ac {
		k = ak
		l = l + aj
		goto y
	}
	goto c
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
	goto A
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[136]))
	a3 = *(*int32)(unsafe.Add(a, _consts[137]))
	an = *(*int32)(unsafe.Add(a, _consts[138]))
	ao = *(*int32)(unsafe.Add(a, _consts[139]))
	g = l0
	ap = Y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto C
	}
	if ao == g {
		goto D
	}
	a6 = base.B2i32(g == an)
	if base.B2i32(a6|base.B2i32(g == a3) == 0)&base.B2i32(g != a2) != 0 {
		goto E
	}
	if g == an {
		goto F
	}
	aq = 3672
G:
	m.StepsLeft = b - 1
	a7 = Fn5852(m, aq, 3673, 3674, 16)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	s = g
f:
	if ap&1 == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return p
E:
	bD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = bD
	ap = 0
	goto B
C:
	s = 0
	goto f
D:
	m.StepsLeft = b - 1
	a4 = Fn5852(m, 3658, 3669, 3670, 32)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	s = ao
	goto f
F:
	aq = 3671
	goto G
H:
	t = 0
	u = l0 + 40
	D = 8482896
	E = 7
	f = 5381
	d = t
	o = t
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = E + o
	if 8 <= uint32(ar) {
		goto K
	}
	n = D - o
	switch ar - 1 {
	case 0:
		goto L
	case 1:
		ax = f
		J = n
		goto g
	case 2:
		goto M
	case 3:
		av = f
		H = n
		goto h
	case 4:
		goto N
	case 5:
		at = f
		F = n
		goto i
	case 6:
		goto O
	default:
		K = f
	}
P:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aB = aA + (bo|K)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == -1 {
		goto R
	}
	v = aC + aA
	bp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bp != K|-2147483648 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bq != E {
		goto b
	}
	m.StepsLeft = b - 1
	br = Fn6131(m, L+16, D, E)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		N = v
		goto j
	}
b:
	aB = v + 12
	goto Q
S:
	if N != 0 {
		goto T
	}
	w = t
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	bt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bt != s {
		goto V
	}
	aD = 0
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD
	bu = *(*int32)(unsafe.Add(a, _consts[101]))
	j = *(*int32)(unsafe.Add(a, uint32(bu)+300))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aE == 0 {
		goto X
	}
	O = aE
Y:
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(P+(bx|O)<<2)))
	if aF == -1 {
		goto k
	}
	Q = aF + P
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aG == j {
		S = Q
		goto l
	}
	x = Q
	y = aG
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(by != O) != 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aH != bz {
		goto m
	}
	m.StepsLeft = b - 1
	bA = Fn6131(m, y+16, j+16, aH)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		S = x
		goto l
	}
m:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aI == -1 {
		goto k
	}
	R = aI + P
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aJ != j {
		x = R
		y = aJ
		goto Z
	}
	S = R
l:
	T = S
aa:
	if T != 0 {
		goto ab
	}
	z = t
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bC != s {
		goto ad
	}
	aK = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aK
	goto I
K:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
	be = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
	i = 33
	as = 8
	f = a9 + (ba+(bb+(bc+(bd+(be+(bf+(bg+f*i)*i)*i)*i)*i)*i)*i)*i
	d = d + as
	o = o - as
	goto J
n:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	K = bn + ay*33
	goto P
g:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ay = bm + ax*33
	az = J + 1
	goto n
o:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	ax = bl + aw*33
	J = I + 1
	goto g
h:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aw = bk + av*33
	I = H + 1
	goto o
p:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	av = bj + au*33
	H = G + 1
	goto h
i:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	au = bi + at*33
	G = F + 1
	goto p
O:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
	at = bh + f*33
	F = D - o + 1
	goto i
L:
	ay = f
	az = n
	goto n
M:
	aw = f
	I = n
	goto o
N:
	au = f
	G = n
	goto p
j:
	goto S
R:
	N = 0
	goto j
T:
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	w = bs
	goto U
V:
	aD = w
	goto W
X:
	m.StepsLeft = b - 1
	bv = Fn4509(m, j)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = bw
	goto Y
k:
	T = 0
	goto aa
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	z = bB
	goto ac
ad:
	aK = z
	goto ae
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	bO = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bO
	bR = *(*int64)(unsafe.Add(a, uint32(l1-8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bR
	m.StepsLeft = b
	return p
u:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, V, bM, aO)
	goto v
x:
	aP = h
	goto e
}
func Fn6051(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, p, O, b, as, f, e, q, P, h, Q, r, R, i, S, T int32
	var U, s, V, at, j, t, W, u, X, Y, v, w, Z, aa, ab, ac int32
	var x, au, y, ad, ae, z, A, B, k, af, C, D, l, ag, ah, E int32
	var ai, av, n, F, aj, G, ak, aw, al, ax, H, I, am, J, an, K int32
	var ao, o, L, ap, N, g, aq, ar int32
	_, _, _, _ = as, at, av, ax
	if l1 != 0 {
		goto d
	}
	ar = l0
e:
	m.StepsLeft = c
	return ar
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = 16711935
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	as = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto f
	}
	f = base.I32_rotr(p, int32(24))&O | base.I32_rotr(p&O, int32(8))
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(int32(uint32(e)>>2)) <= uint32(f) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = 16711935
	if b == -1794895138 {
		goto h
	}
	h = base.I32_rotr(q, int32(24))&P | base.I32_rotr(q&P, int32(8))
i:
	Q = e - f<<2
	if uint32(Q) <= uint32(h) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = 16711935
	if b == -1794895138 {
		goto j
	}
	i = base.I32_rotr(r, int32(24))&R | base.I32_rotr(r&R, int32(8))
k:
	if base.B2i32(uint32(Q) <= uint32(i))|(h|i)&3 != 0 {
		goto a
	}
	S = d + h&-4
	T = f & -2
	U = S + T<<2
	s = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = 16711935
	at = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto l
	}
	j = base.I32_rotr(s, int32(24))&V | base.I32_rotr(s&V, int32(8))
m:
	if uint32(e) <= uint32(j) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)))
	W = 16711935
	if b == -1794895138 {
		goto n
	}
	u = base.I32_rotr(t, int32(24))&W | base.I32_rotr(t&W, int32(8))
o:
	if uint32(e-j) <= uint32(u) {
		goto a
	}
	X = int32(uint32(f) >> 1)
	Y = j
	v = f
	w = X
	Z = X
	aa = u
	ab = T
	ac = 0
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = Y + d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x+aa))))
	if au != 0 {
		g = 0
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(y == 0)|base.B2i32(y != ad) != 0 {
		C = y
		D = ad
		goto c
	}
	ae = 1
	z = l0 + ae
	A = x + ae
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if k == 0 {
		C = k
		D = B
		goto c
	}
	af = 1
	if k == B {
		z = z + af
		A = A + af
		goto q
	}
	C = k
	D = B
c:
	l = C - D
	if l == 0 {
		goto r
	}
	if v == 1 {
		g = 0
		goto b
	}
	ax = base.B2i32(l < 0)
	if l < 0 {
		goto s
	}
	H = Z
t:
	if l < 0 {
		goto u
	}
	I = v - w
v:
	am = int32(uint32(I) >> 1)
	J = H + am
	an = S + J<<3
	K = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = 16711935
	if b == -1794895138 {
		goto w
	}
	o = base.I32_rotr(K, int32(24))&ao | base.I32_rotr(K&ao, int32(8))
x:
	if uint32(e) <= uint32(o) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 16711935
	if b == -1794895138 {
		goto y
	}
	N = base.I32_rotr(L, int32(24))&ap | base.I32_rotr(L&ap, int32(8))
z:
	if uint32(N) < uint32(e-o) {
		Y = o
		v = I
		w = am
		Z = J
		aa = N
		ab = J << 1
		ac = H
		goto p
	}
a:
	g = 0
b:
	if g != 0 {
		goto A
	}
	aq = l0
B:
	ar = aq
	goto e
f:
	f = p
	goto g
h:
	h = q
	goto i
j:
	i = r
	goto k
l:
	j = s
	goto m
n:
	u = t
	goto o
r:
	ag = 2
	ah = d + int32(uint32(i)>>2)<<(uint(ag)%32) + ab<<(uint(ag)%32)
	E = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = 16711935
	av = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto C
	}
	n = base.I32_rotr(E, int32(24))&ai | base.I32_rotr(E&ai, int32(8))
D:
	if uint32(e) <= uint32(n) {
		g = 0
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = 16711935
	if b == -1794895138 {
		goto E
	}
	G = base.I32_rotr(F, int32(24))&aj | base.I32_rotr(F&aj, int32(8))
F:
	if uint32(e-n) <= uint32(G) {
		goto a
	}
	ak = n + d
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ak+G))))
	if aw != 0 {
		goto G
	}
	al = ak
H:
	g = al
	goto b
C:
	n = E
	goto D
E:
	G = F
	goto F
G:
	al = 0
	goto H
s:
	H = ac
	goto t
u:
	I = w
	goto v
w:
	o = K
	goto x
y:
	N = L
	goto z
A:
	aq = g
	goto B
}
