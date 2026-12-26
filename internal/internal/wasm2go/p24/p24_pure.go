package p24

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p23"
	"unsafe"
)

func Fn126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var q, J, K, L, r, s, M, t, h, u, N, v, i, w, x, j int32
	var k, l, c, y, z, n, b, o, O, P, d, Q, R, A, S, T int32
	var B, C, U, V, D, p, e, E, W, X, Y, f, F, Z, aa, G int32
	var g, H, ab, I, ac int32
	switch l1 {
	case 0, 1:
		goto b
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
	v = 0
	i = v - l2
	w = l0 + l2*6
	x = l0 + l2
	j = l0 - l2
	k = l0
	l = v
	c = x
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(w) {
		goto l
	}
	y = 0
	z = l2 << 2
	n = y
	b = w
	o = l0 + l2*5
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l0+l2*l1) <= uint32(b) {
		goto b
	}
	m.StepsLeft = a - 1
	O = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b+i, b)
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 1 {
		goto c
	}
	d = n
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Q = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0+l2*3+d, b)
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < Q {
		goto o
	}
	A = l0 + z + d
	m.StepsLeft = a - 1
	S = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, A, b)
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto p
	}
	B = l2
q:
	p = A + B
d:
	e = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = b + e
	if uint32(E) <= uint32(p) {
		goto c
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, E, o+e)
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = e - l2
	goto r
b:
	m.StepsLeft = a
	return
h:
	I = l0 + l2
	m.StepsLeft = a - 1
	Fn129(m, l0, I, I+l2, l3, l4)
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
j:
	t = l0 + l2
	h = l2 << 1
	u = l0 + h
	m.StepsLeft = a - 1
	Fn128(m, l0, t, u, t+h, u+h, l3, l4)
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	r = l0 + l2
	s = l2 << 1
	m.StepsLeft = a - 1
	Fn127(m, l0, r, l0+s, r+s, l3, l4)
	a = m.StepsLeft
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	q = l0 + l2
	m.StepsLeft = a - 1
	J = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, l0, q)
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J < 1 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, l0, q)
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	X = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, c+i, c)
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 1 {
		goto e
	}
	f = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != f {
		goto t
	}
	G = l0
u:
	g = k
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = g + l2
	if uint32(H) <= uint32(G) {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, H, g)
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = g + i
	goto v
c:
	n = n + l2
	b = b + l2
	o = o + l2
	goto m
w:
	m.StepsLeft = a - 1
	U = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if 0 < U {
		goto x
	}
	D = l0
y:
	p = D
	goto d
o:
	if l2*-3 != d {
		goto z
	}
	p = l0
	goto d
p:
	B = 0
	goto q
z:
	C = d - l2<<1
	if y-z != C {
		d = C
		goto n
	}
	goto w
x:
	D = x
	goto y
e:
	j = j + l2
	k = k + l2
	l = l - l2
	c = c + l2
	goto k
f:
	G = c + F
	goto u
t:
	F = f - l2
	m.StepsLeft = a - 1
	Z = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, j+f, c)
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 < Z {
		f = F
		goto s
	}
	goto f
	goto f
}
func Fn252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, N, n, x, ar, c, as, d, y, O, P, at, o, au, Q, p int32
	var j, av, R, S, T, aw, q, ax, ay, az, aA, aB, U, aC, aD, z int32
	var V, W, aE, s, t, A, B, aF, aG, X, g, Y, u, Z, aH, aI int32
	var aJ, aa, aK, ab, ac, e, C, r, h, ad, i, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, k, aT, ae, D, aU, af, E, aV, ag, F, aW, ah, G int32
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
		goto q
	}
	c = l0 + N
r:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = as - ar
	y = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y != 0 {
		goto t
	}
	o = 0
u:
	if uint32(o) <= uint32(c) {
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	if au != 58 {
		goto e
	}
	Q = c ^ -1 + o
	p = d - Q + -2
	m.StepsLeft = b - 1
	j = Fn5415(m, p&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	R = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	S = j + 16
	if p == R {
		goto v
	}
	base.MemoryCopy(m, S, o+1, p)
v:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(S+p))) = uint8(T)
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	q = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, T)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ay = Fn251(m, q, j, l1, l2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aA&64 != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	U = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn5416(m, j)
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
e:
	z = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto x
	}
	s = 0
y:
	if s == 0 {
		goto z
	}
	t = s - c
	A = d - t
	B = d + 1
	if uint32(B) < 32769 {
		goto A
	}
	m.StepsLeft = b - 1
	aF = Fn5415(m, B)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = aF
B:
	Y = s + 1
	u = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = c + u
	if uint32(c+t) <= uint32(Z) {
		goto D
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(aI)
	u = u + 1
	goto C
q:
	c = l0 + 17
	goto r
E:
	o = P
	goto u
t:
	O = y + -1
	P = O + c
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at != 58 {
		y = O
		goto s
	}
	goto E
a:
	m.StepsLeft = b
	return 0
g:
	l = 0
	goto b
h:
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
	Fn3605(m, f, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bf & -17
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	if bg == 0 {
		l = f
		goto b
	}
	goto g
i:
	if l2&256 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	ao = 0
	m.StepsLeft = b - 1
	Fn5351(m, ao, 8565343, n)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = ao
	goto b
c:
	if w != 0 {
		f = w
		goto h
	}
	goto i
z:
	if x == 92 {
		goto F
	}
	m.StepsLeft = b - 1
	a8 = Fn249(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	w = a8
	goto c
G:
	s = W
	goto y
x:
	V = z + -1
	W = V + c
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aE != 92 {
		z = V
		goto w
	}
	goto G
A:
	X = n - (d+16)&-16
	m.G0 = X
	g = X
	goto B
H:
	aa = g + t
	aK = 92
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aK)
	if A == 0 {
		goto I
	}
	base.MemoryCopy(m, aa+1, Y, A)
I:
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = 0
	e = 5381
	C = ac
	r = ac
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = g + C
	ad = d + r
	if uint32(ad) < 8 {
		goto K
	}
	i = 33
	aL = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	aM = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	aS = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	e = (((((((e*i+aL)*i+aM)*i+aN)*i+aO)*i+aP)*i+aQ)*i+aR)*i + aS
	C = C + 8
	r = r + -8
	goto J
D:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(g+t))) = uint8(aJ)
	goto H
j:
	if uint32(B) < 32769 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
L:
	if L != 0 {
		f = L
		goto h
	}
	if l2&2048 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	a6 = Fn247(m, Y, A+-1)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = a6
	goto c
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a4
	goto j
N:
	if K != 0 {
		goto M
	}
	L = 0
	goto j
K:
	k = g - r
	switch ad {
	default:
		I = e
	case 1:
		goto O
	case 2:
		ai = e
		H = k
		goto k
	case 3:
		goto P
	case 4:
		ag = e
		F = k
		goto l
	case 5:
		goto Q
	case 6:
		ae = e
		D = k
		goto m
	case 7:
		goto R
	}
S:
	al = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	am = al + (a0|I)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != -1 {
		goto U
	}
	K = 0
V:
	goto N
n:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	I = aj*33 + aZ
	goto S
k:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	aj = ai*33 + aY
	ak = H + 1
	goto n
o:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ai = ah*33 + aX
	H = G + 1
	goto k
l:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ah = ag*33 + aW
	G = F + 1
	goto o
p:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ag = af*33 + aV
	F = E + 1
	goto l
m:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	af = ae*33 + aU
	E = D + 1
	goto p
R:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ae = e*33 + aT
	D = g - r + 1
	goto m
O:
	aj = e
	ak = k
	goto n
P:
	ah = e
	G = k
	goto o
Q:
	af = e
	E = k
	goto p
U:
	v = al + an
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a1 != I|-2147483648 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if a2 != d {
		goto d
	}
	m.StepsLeft = b - 1
	a3 = Fn7207(m, J+16, g, d)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		K = v
		goto V
	}
d:
	am = v + 12
	goto T
F:
	m.StepsLeft = b - 1
	ba = Fn247(m, c, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	w = ba
	goto c
}
func Fn270(m *base.Module, l0 int32) {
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
	j = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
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
	k = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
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
	l = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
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
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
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
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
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
	p = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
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
	q = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn5416(m, l0)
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
func Fn446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, I, J, n, K, t, L, N, u, O, P, Q, g, R, S, v int32
	var T, w, U, V, W, X, x, y, z, h, o, i, e, A, Y, Z int32
	var aa, B, C, ab, ac, ad, ae, d, af, p, ag, D, j, ah, ai, aj int32
	var ak, q, E, F, k, r, l, f, al, am, an, G, H, ao, ap, aq int32
	var ar, s int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch c + -64 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if c&128 == 0 {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(c)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = X
	x = 12
	y = l1 + x
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = l0 + x
	o = 0
	i = y
	e = y + z<<2
	A = z
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A) <= uint32(o) {
		s = e
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	aa = Fn446(m, Z, e)
	a = m.M
	b = m.StepsLeft
	B = aa
h:
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = h + C
	o = o + 1
	i = i + C
	e = B
	A = ab
	goto f
d:
	P = 65
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(P)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(Q)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if R&64 != 0 {
		v = 6
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	v = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = v
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if T&65534 == 64 {
		goto j
	}
	w = 4
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = U
	m.StepsLeft = b
	return l1 + 24
c:
	I = 64
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(J)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	if t&65280 == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if N&65534 == 64 {
		goto m
	}
	u = 4
n:
	O = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = O
	m.StepsLeft = b
	return l1 + 24
m:
	u = 20
	goto n
j:
	w = 20
	goto k
a:
	m.StepsLeft = b
	return s
e:
	if c == 3 {
		goto o
	}
	if c != 66 {
		goto p
	}
	ac = 66
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(ac)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ae
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if af != 2 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if p == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
r:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = D
q:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ah&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
b:
	m.StepsLeft = b
	return l1 + 12
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	B = e
	goto h
o:
	ao = 3
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ar
	s = l1 + 12
	goto a
p:
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(c)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	q = 8
	E = l1 + q
	F = int32(uint32(c) >> (uint(q) % 32))
	k = l0 + q
	r = F
	l = E
	f = E + F<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		s = f
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	an = Fn446(m, am, f)
	a = m.M
	b = m.StepsLeft
	G = an
u:
	H = 4
	k = k + H
	r = r + -1
	l = l + H
	f = G
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	G = f
	goto u
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, d, ah, e, ai, y, aj, z, A, B, C, ak, al, am, f int32
	var D, g, an, h, ao, E, ap, F, G, H, I, aq, ar, i, J, j int32
	var as, k, at, K, au, L, N, O, l, av, n, P, o, aw, p, ax int32
	var Q, ay, R, S, T, U, az, q, V, r, aA, s, aB, W, aC, X int32
	var Y, Z, aa, aD, t, ab, u, aE, v, aF, ac, aG, ad, ae, af, ag int32
	var aH, aI, w, aJ int32
	var aK, aL, aM, aN, aO, aP int64
	_, _, _, _, _ = ak, aq, az, aD, aH
	if l1&1 == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto f
	}
	e = 7
g:
	m.StepsLeft = b - 1
	Fn5447(m, l0, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = y
	A = e
	B = aj
h:
	C = z + B
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(C)+19)) = al
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = am
	l = A
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = l
i:
	if uint32(l2+-1) < 2 {
		goto c
	}
	if l1&4096 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto k
	}
	p = 13
l:
	m.StepsLeft = b - 1
	Fn5447(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = p
	S = Q
	T = ay
m:
	U = S + T
	az = 0
	aL = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(U)+21)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = aM
	w = R
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = w
c:
	m.StepsLeft = b
	return
e:
	if l1&2 == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto o
	}
	h = 10
p:
	m.StepsLeft = b - 1
	Fn5447(m, l0, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = E
	G = h
	H = ap
q:
	I = F + H
	aq = 0
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(I)+24)) = uint16(ar)
	aK = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aK
	l = G
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x + 7
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(ah) {
		z = c
		A = d
		B = x
		goto h
	}
	e = d
	goto g
a:
	m.StepsLeft = b
	return
n:
	if l1&4 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto r
	}
	k = 8
s:
	m.StepsLeft = b - 1
	Fn5447(m, l0, k)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = K
	N = k
	O = au
t:
	*(*int64)(unsafe.Add(a, uint32(L+O)+16)) = 2334399943808742000
	l = N
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = D + 10
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(an) {
		F = f
		G = g
		H = D
		goto q
	}
	h = g
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = J + 8
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(as) {
		L = i
		N = j
		O = J
		goto t
	}
	k = j
	goto s
j:
	if l1&2048 == 0 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto v
	}
	s = 15
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, s)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = s
	Y = W
	Z = aC
x:
	aa = Y + Z
	aD = 0
	aN = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(aa)+23)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = aO
	w = X
	goto d
k:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = P + 13
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(aw) {
		R = o
		S = n
		T = P
		goto m
	}
	p = o
	goto l
u:
	if l1&1024 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto y
	}
	v = 12
z:
	m.StepsLeft = b - 1
	Fn5447(m, l0, v)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = v
	ae = ac
	af = aG
A:
	ag = ae + af
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = aI
	aP = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = aP
	w = ad
	goto d
v:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = V + 15
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(aA) {
		X = r
		Y = q
		Z = V
		goto x
	}
	s = r
	goto w
y:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = ab + 12
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(aE) {
		ad = u
		ae = t
		af = ab
		goto A
	}
	v = u
	goto z
}
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ai, f, F, G, H, aj, ak, g, I, J, K, o, L, h, p, d int32
	var al, am, q, c, e, N, O, an, r, ao, s, ap, P, t, aq, w int32
	var i, Q, R, S, T, x, U, V, W, y, X, Y, ar, l, Z, aa int32
	var j, z, ab, ac, as, at, au, av, ad, aw, ae, af, ax, u, v, k int32
	var A, ag, ay, B, az, aA, aB, aC, ah, C, D, E, n int32
	ai = m.G0
	f = ai - 32
	m.G0 = f
	F = 8439040
	G = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if G != -2 {
		goto j
	}
	c = F
	e = 0
a:
	N = 0
	if N < e {
		goto k
	}
	O = N
l:
	if c&3 == 0 {
		i = c
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if an != 0 {
		goto m
	}
	Z = c - c
n:
	aa = 1
	j = Z - e<<(uint(aa)%32) + aa
	z = f
	ab = O + 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = ab + -1
	if ac == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(b, uint32(z)))
	at = *(*int32)(unsafe.Add(b, uint32(as<<2)+uint32(_consts[14])))
	m.StepsLeft = a - 1
	au = Fn473(m, 0, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	ad = au + j
	if base.B2i32(ad < j) == 0 {
		j = ad
		z = z + 4
		ab = ac
		goto o
	}
	n = -2
d:
	m.G0 = f + 32
	m.StepsLeft = a
	return n
j:
	*(*int32)(unsafe.Add(b, uint32(f))) = G
	H = 1
	aj = *(*int32)(unsafe.Add(b, uint32(l2)))
	ak = int32(*(*int16)(unsafe.Add(b, uint32(aj))))
	g = int32(*(*int16)(unsafe.Add(b, uint32(ak<<(uint(H)%32))+uint32(_consts[15]))))
	if g == -1077 {
		goto h
	}
	I = 11224 - g
	J = 185
	if I < J {
		goto q
	}
	K = J
r:
	o = 0
	if o < g {
		goto s
	}
	L = o
t:
	h = g >> 31 & (o - g)
	p = L << 1
	d = o
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K <= h {
		goto v
	}
	if h == 1 {
		q = d
		goto e
	}
	al = int32(*(*int16)(unsafe.Add(b, uint32(p)+uint32(_consts[16]))))
	if h != al {
		q = d
		goto e
	}
	am = int32(*(*uint16)(unsafe.Add(b, uint32(p)+uint32(_consts[17]))))
	if am == 64929 {
		q = d
		goto e
	}
	if d != 4 {
		goto w
	}
	c = 8433746
	e = 1
	goto a
x:
	switch d + 3 {
	case 0:
		n = -2
		goto d
	default:
		c = F
		e = d + 1
		goto a
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	}
h:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = -2
	c = 8433746
	e = H
	goto a
q:
	K = I
	goto r
s:
	L = g
	goto t
v:
	switch d + 2 {
	case 0:
		n = d
		goto d
	default:
		goto x
	case 2:
		goto h
	}
e:
	h = h + 1
	p = p + 2
	d = q
	goto u
w:
	*(*int32)(unsafe.Add(b, uint32(f|4+d<<2))) = h
	q = d + 1
	goto e
B:
	c = 8430330
	e = 5
	goto a
A:
	c = 8430390
	e = 4
	goto a
z:
	c = 8430505
	e = 3
	goto a
y:
	c = 8431698
	e = 2
	goto a
k:
	O = e
	goto l
c:
	Z = l - c
	goto n
b:
	Q = i + -5
	R = i + -4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = 4
	T = Q + S
	x = R + S
	U = *(*int32)(unsafe.Add(b, uint32(x)))
	V = -2139062144
	if (16843008-U|U)&V == V {
		Q = T
		R = x
		goto C
	}
	W = T
	y = x
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = 1
	Y = W + X
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if ar != 0 {
		W = Y
		y = y + X
		goto D
	}
	l = Y
	goto c
m:
	r = c + 1
	if r&3 == 0 {
		i = r
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ao == 0 {
		l = r
		goto c
	}
	s = c + 2
	if s&3 == 0 {
		i = s
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ap == 0 {
		l = s
		goto c
	}
	P = 3
	t = c + P
	if t&P == 0 {
		i = t
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aq == 0 {
		l = t
		goto c
	}
	w = c + 4
	if w&3 != 0 {
		l = w
		goto c
	}
	i = w
	goto b
p:
	aw = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j <= aw {
		goto E
	}
	ae = j << 1
	if ae < j {
		goto F
	}
	af = ae
G:
	*(*int32)(unsafe.Add(b, uint32(l0))) = af
	n = -1
	goto d
g:
	m.StepsLeft = a
	return 0
E:
	ax = *(*int32)(unsafe.Add(b, uint32(l1)))
	u = ax
	v = c
	k = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(A)
	if A == 37 {
		goto I
	}
	ag = 1
	if A != 0 {
		C = k
		D = ag
		E = ag
		goto f
	}
	n = 0
	goto d
F:
	af = 2147483647
	goto G
f:
	u = u + E
	v = v + D
	k = C
	goto H
I:
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(v)+1)))
	if ay != 115 {
		goto i
	}
	if e <= k {
		goto i
	}
	B = 2
	az = *(*int32)(unsafe.Add(b, uint32(f+k<<(uint(B)%32))))
	aA = *(*int32)(unsafe.Add(b, uint32(az<<(uint(B)%32))+uint32(_consts[14])))
	m.StepsLeft = a - 1
	aB = Fn473(m, u, aA)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	C = k + 1
	D = B
	E = aB
	goto f
i:
	ah = 1
	C = k
	D = ah
	E = ah
	goto f
}
func Fn490(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, B, k, C, i, D, l, E, F, G, n, H int32
	var o, I, J, K, L, N, p, q, r, e, O, s, g, P, j, Q int32
	var h, R, d, S, T, U, V, t, W, f, X, Y, u, Z, v, w int32
	var aa, ab, ac, ad, ae int32
	_ = F
	x = m.G0
	c = x - 16
	m.G0 = c
	m.StepsLeft = b - 1
	y = Fn321(m, l0, c+12, c+8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn132(m, 11252112, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(B)
	k = -1
	if y == k {
		w = k
		goto f
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = C
	*(*int32)(unsafe.Add(a, _consts[19])) = l0
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == -1 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if D != 1 {
		o = i
		goto h
	}
	l = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = l
	*(*int32)(unsafe.Add(a, _consts[22])) = i
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[23])) = E
	m.StepsLeft = b - 1
	F = Fn485(m, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[24]))
	if n != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = H
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = o
	e = I
j:
	*(*int32)(unsafe.Add(a, _consts[25])) = e
	*(*int32)(unsafe.Add(a, _consts[18])) = e
	*(*int32)(unsafe.Add(a, _consts[26])) = e + r
	if e != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
k:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if O != 0 {
		goto l
	}
	s = 8
m:
	*(*int32)(unsafe.Add(a, _consts[28])) = s
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto n
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if P&64 == 0 {
		h = g
		goto b
	}
	d = g
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
o:
	*(*int32)(unsafe.Add(a, _consts[29])) = d
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if U&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	t = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, _consts[30])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[31]))
	if f == 0 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if X&64 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
p:
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(v)
	*(*int32)(unsafe.Add(a, _consts[33])) = 1
	w = v
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8507418, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aa = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ab = Fn517(m, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8474103, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	K = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	L = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11164652, 11164656, J, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	r = q
	e = p
	goto j
l:
	s = 7
	goto m
b:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	d = h
	goto c
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if Q&64 != 0 {
		d = j
		goto c
	}
	h = j
	goto b
}
func Fn494(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, i, c, e, j, y, z, f, A, B, d, C, o, D, p, q int32
	var E, F, k, r, n, G, g, H, I, J, K, L, s, N, O, P int32
	var Q, R, S, t, l, T, u, U, V, v, h, W, X, w, Y, Z int32
	var aa, ab, ac int32
	_ = K
	x = m.G0
	i = x - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = e + 32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn5417(m, c, j&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B & -513
	k = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	r = 16
	n = 0
	base.MemoryFill(m, k+e+r, n, int32(33))
	*(*int32)(unsafe.Add(a, _consts[18])) = n
	*(*int32)(unsafe.Add(a, _consts[19])) = n
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = G + r
	H = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if H != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = g
	*(*int32)(unsafe.Add(a, _consts[26])) = g + e
	u = g
f:
	*(*int32)(unsafe.Add(a, _consts[18])) = u
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if U&64 != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + 1
h:
	*(*int32)(unsafe.Add(a, _consts[29])) = l1
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(v)
	*(*int32)(unsafe.Add(a, _consts[33])) = 1
	*(*int64)(unsafe.Add(a, _consts[30])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[31]))
	if h == v {
		goto i
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	w = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[31])) = 0
i:
	m.G0 = i + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	d = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	o = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = D + 1
	if p == o {
		goto j
	}
	q = 16
	base.MemoryCopy(m, d+q, c+q, p)
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		k = d
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + -1
	k = d
	goto c
a:
	m.StepsLeft = b
	return
k:
	Z = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aa = Fn517(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8474103, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = e
	*(*int32)(unsafe.Add(a, _consts[23])) = g
	m.StepsLeft = b - 1
	I = Fn521(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn485(m, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[24]))
	if s == 0 {
		t = e
		l = g
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	O = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	P = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, 11164652, 11164656, N, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[35]))
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	t = R
	l = S
l:
	*(*int32)(unsafe.Add(a, _consts[25])) = l
	*(*int32)(unsafe.Add(a, _consts[26])) = l + t
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	if T != 0 {
		goto g
	}
	u = l
	goto f
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, d, f, P, Q, R, t, S, T, U, V, u, W, v, X, Y int32
	var Z, aa, g, w, x, y, n, o, h, i, j, p, ab, k, ac, z int32
	var ad, q, r, ae, A, B, C, af, ag, c, ah, D, E, ai, l, aj int32
	var ak, F, al, am, an, G, ao, ap, aq, H, I, ar, as, J, at, au int32
	var K, av, aw, L, ax, ay, az, aA, N, aB, aC, aD, s, aE, aF, e int32
	var aG, aH, aI, aJ int64
	_, _, _, _, _ = P, U, ae, am, aE
	O = m.G0
	d = O - 48
	m.G0 = d
	f = l1 & 536870911
	if l2 == 0 {
		goto d
	}
	if f == 3 {
		goto d
	}
	m.StepsLeft = b - 1
	P = Fn2925(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if t == 0 {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if S&1 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	U = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, T, 0, d+40)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = 0
d:
	if f != 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto m
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
b:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	N = az - aA
	if N < 1 {
		goto f
	}
	if l1&536870912 != 0 {
		goto f
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	if aB&96 == 64 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568163, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	if f != 0 {
		goto g
	}
	if l2 == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aD
g:
	s = 0
	if l1&1073741824 == s {
		e = s
		goto c
	}
	m.StepsLeft = b - 1
	aE = Fn2924(m, l0, 7)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = s
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
l:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aq == 0 {
		goto o
	}
n:
	H = -1
	if l3 == 0 {
		e = H
		goto c
	}
	I = 0
	m.StepsLeft = b - 1
	Fn6840(m, I, 2, 8461829, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = H
	goto c
m:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W != 11157628 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	if v == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Z = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, l2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if Z == 0 {
		goto b
	}
p:
	g = d + 40
	w = 119
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+58)))
	y = x + -97
	if 22 < uint32(y) {
		n = w
		goto h
	}
	if int32(1)<<(uint(y)%32)&4325377 == 0 {
		n = w
		goto h
	}
	n = x
h:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n)
	o = 0
	h = o
	i = o
	j = o
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 3 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+59+h))))
	if p == 43 {
		goto r
	}
	if p != 98 {
		goto s
	}
	q = i
	r = 1
j:
	h = h + 1
	i = q
	j = r
	goto q
e:
	if l2 == 0 {
		goto b
	}
	goto p
t:
	ae = 0
	aG = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aH
	A = d + 40
	B = d + 16
	C = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	m.StepsLeft = b - 1
	af = Fn7206(m, 8515888, C, 4)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto u
	}
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 28
	l = ag
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	if l == 0 {
		goto v
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	ak = aj&65439 | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(ak)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if F < 1 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	am = Fn7173(m, al, F, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
i:
	if j != 0 {
		goto w
	}
	k = 1
x:
	if i == 0 {
		z = k
		goto y
	}
	ac = 43
	*(*uint8)(unsafe.Add(a, uint32(g+k))) = uint8(ac)
	z = k + 1
y:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(g+z))) = uint8(ad)
	goto t
s:
	if p != 0 {
		q = i
		r = j
		goto j
	}
	goto i
r:
	q = 1
	r = j
	goto j
w:
	ab = 98
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ab)
	k = 2
	goto x
u:
	m.StepsLeft = b - 1
	c = Fn7235(m, 1168)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		l = 0
		goto k
	}
	base.MemoryFill(m, c, int32(0), int32(112))
	m.StepsLeft = b - 1
	ah = Fn7211(m, A, 43)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto z
	}
	if C == 114 {
		goto A
	}
	D = 4
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
z:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	E = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3804
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3805
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3806
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3807
	aI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 140
	m.StepsLeft = b - 1
	ai = Fn7180(m, c)
	a = m.M
	b = m.StepsLeft
	l = ai
	goto k
A:
	D = 8
	goto B
v:
	G = 0
	m.StepsLeft = b - 1
	Fn6840(m, G, 1, 8507327, G)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = -1
	goto c
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if J == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	at = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
C:
	K = -1
	if l3 == 0 {
		e = K
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	L = 2
	ax = *(*int32)(unsafe.Add(a, uint32(f<<(uint(L)%32))+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw
	m.StepsLeft = b - 1
	Fn6840(m, 0, L, 8433984, d+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = K
	goto c
}
func Fn675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, V, aW, W, q, X, aX, aY, aZ, a0, a1, e, Y, Z, aa, a2 int32
	var ab, a3, a4, c, a5, a6, x, a7, y, a8, ac, z, a9, H, j, ad int32
	var ae, af, ag, I, ah, ai, aj, J, ak, al, ba, r, k, am, bb, bc int32
	var bd, be, bf, f, an, ao, ap, bg, bh, bi, s, aq, A, K, bj, bk int32
	var L, ar, N, O, bl, as, bm, at, t, d, bn, B, bo, C, bp, au int32
	var D, bq, P, l, av, aw, ax, ay, Q, az, aA, aB, R, aC, aD, br int32
	var u, n, aE, bs, bt, bu, bv, bw, g, aF, aG, aH, bx, v, h, by int32
	var E, bz, F, bA, G, bB, S, o, aI, aJ, aK, aL, T, aM, aN, aO int32
	var U, aP, aQ, bC, w, p, aR, bD, bE, bF, bG, bH, i, aS, aT, aU int32
	var bI, bJ int32
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	V = Fn5336(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if V == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	q = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = q&-8 + 24
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if aX != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	aY = Fn5420(m, X)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = aY
	Y = 150
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	aa = e + 16
	if q == Z {
		goto l
	}
	base.MemoryCopy(m, aa, W+16, q)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+q))) = uint8(a2)
	m.StepsLeft = b
	return
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	a4 = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	c = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, ab+16, a3)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	if c&3 == 0 {
		j = c
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a6 != 0 {
		goto n
	}
	k = c - c
o:
	am = k&-8 + 24
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if bb != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	bc = Fn5420(m, am)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	f = bc
	an = 150
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	ap = f + 16
	if k == ao {
		goto r
	}
	base.MemoryCopy(m, ap, c, k)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+k))) = uint8(bg)
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	a0 = Fn5415(m, X)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = a0
	Y = 22
	goto k
m:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = bi + 16
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aq = Fn7212(m, s, 61)
	a = m.M
	b = m.StepsLeft
	if aq != s {
		goto s
	}
	d = 0
t:
	if d == 0 {
		goto u
	}
	if d&3 == 0 {
		l = d
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bn != 0 {
		goto v
	}
	n = d - d
w:
	aE = n&-8 + 24
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if bs != 1 {
		goto x
	}
	m.StepsLeft = b - 1
	bt = Fn5420(m, aE)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = bt
	aF = 150
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	aH = g + 16
	if n == aG {
		goto z
	}
	base.MemoryCopy(m, aH, d, n)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+n))) = uint8(bx)
	m.StepsLeft = b
	return
d:
	k = r - c
	goto o
b:
	ad = j + -5
	ae = j + -4
A:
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
		goto A
	}
	aj = ag
	J = I
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = aj + ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ba != 0 {
		aj = al
		J = J + ak
		goto B
	}
	r = al
	goto d
n:
	x = c + 1
	if x&3 == 0 {
		j = x
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a7 == 0 {
		r = x
		goto d
	}
	y = c + 2
	if y&3 == 0 {
		j = y
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a8 == 0 {
		r = y
		goto d
	}
	ac = 3
	z = c + ac
	if z&ac == 0 {
		j = z
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a9 == 0 {
		r = z
		goto d
	}
	H = c + 4
	if H&3 != 0 {
		r = H
		goto d
	}
	j = H
	goto b
p:
	m.StepsLeft = b - 1
	be = Fn5415(m, am)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = be
	an = 22
	goto q
u:
	if l2 == 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = v + 16
	if h&3 == 0 {
		o = h
		goto e
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if by != 0 {
		goto D
	}
	p = h - h
E:
	aR = p&-8 + 24
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if bD != 1 {
		goto F
	}
	m.StepsLeft = b - 1
	bE = Fn5420(m, aR)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	i = bE
	aS = 150
G:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	aU = i + 16
	if p == aT {
		goto H
	}
	base.MemoryCopy(m, aU, h, p)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+p))) = uint8(bI)
	m.StepsLeft = b
	return
s:
	A = 0
	K = aq - s
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(s+K))))
	if bj != 0 {
		t = A
		goto h
	}
	bk = 0
	L = *(*int32)(unsafe.Add(a, _consts[43]))
	if L == bk {
		t = A
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if ar == 0 {
		t = A
		goto h
	}
	N = ar
	O = L + 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bl = Fn7223(m, s, N, K)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto J
	}
	as = N + K
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bm == 61 {
		goto K
	}
J:
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if at != 0 {
		N = at
		O = O + 4
		goto I
	}
	t = A
h:
	d = t
	goto t
K:
	t = as + 1
	goto h
f:
	n = u - d
	goto w
c:
	av = l + -5
	aw = l + -4
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 4
	ay = av + ax
	Q = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = Q
		goto L
	}
	aB = ay
	R = Q
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB + aC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if br != 0 {
		aB = aD
		R = R + aC
		goto M
	}
	u = aD
	goto f
v:
	B = d + 1
	if B&3 == 0 {
		l = B
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bo == 0 {
		u = B
		goto f
	}
	C = d + 2
	if C&3 == 0 {
		l = C
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bp == 0 {
		u = C
		goto f
	}
	au = 3
	D = d + au
	if D&au == 0 {
		l = D
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bq == 0 {
		u = D
		goto f
	}
	P = d + 4
	if P&3 != 0 {
		u = P
		goto f
	}
	l = P
	goto c
x:
	m.StepsLeft = b - 1
	bv = Fn5415(m, aE)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	g = bv
	aF = 22
	goto y
C:
	m.StepsLeft = b - 1
	Fn672(m, l0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	p = w - h
	goto E
e:
	aI = o + -5
	aJ = o + -4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 4
	aL = aI + aK
	T = aJ + aK
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	aN = -2139062144
	if (16843008-aM|aM)&aN == aN {
		aI = aL
		aJ = T
		goto N
	}
	aO = aL
	U = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 1
	aQ = aO + aP
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bC != 0 {
		aO = aQ
		U = U + aP
		goto O
	}
	w = aQ
	goto g
D:
	E = v + 17
	if E&3 == 0 {
		o = E
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bz == 0 {
		w = E
		goto g
	}
	F = v + 18
	if F&3 == 0 {
		o = F
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bA == 0 {
		w = F
		goto g
	}
	G = v + 19
	if G&3 == 0 {
		o = G
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bB == 0 {
		w = G
		goto g
	}
	S = v + 20
	if S&3 != 0 {
		w = S
		goto g
	}
	o = S
	goto e
F:
	m.StepsLeft = b - 1
	bG = Fn5415(m, aR)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	i = bG
	aS = 22
	goto G
}
func Fn676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var au, g, S, T, av, aw, k, U, V, W, B, X, t, d, u, ax int32
	var C, c, e, Y, Z, ay, v, az, w, aA, aa, x, aB, D, h, ab int32
	var ac, ad, ae, E, af, ag, ah, F, ai, aj, aC, l, ak, al, G, H int32
	var n, aD, I, aE, J, o, y, aF, am, aG, K, aH, an, ao, aI, f int32
	var z, i, L, ap, aJ, N, aK, A, aL, j, p, q, aM, aq, aN, r int32
	var ar, aO, as, O, at, P, Q, R, s int32
	au = m.G0
	g = au - 32
	m.G0 = g
	S = 8439040
	T = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if T != -2 {
		goto o
	}
	c = S
	e = 0
a:
	Y = 0
	if Y < e {
		goto p
	}
	Z = Y
q:
	if c&3 == 0 {
		h = c
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ay != 0 {
		goto r
	}
	ak = c - c
s:
	al = 1
	G = Z
	H = g
	n = ak - e<<(uint(al)%32) + al
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(b, uint32(H)))
	I = *(*int32)(unsafe.Add(b, uint32(aD<<2)+uint32(_consts[44])))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if aE != 34 {
		goto e
	}
	J = 0
	o = I
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(o)+1)))
	if y == 92 {
		goto w
	}
	if y == 34 {
		goto x
	}
	if y == 39 {
		goto e
	}
	if y == 44 {
		goto e
	}
	am = o + 1
y:
	J = J + 1
	o = am
	goto v
c:
	m.G0 = g + 32
	m.StepsLeft = a
	return s
o:
	*(*int32)(unsafe.Add(b, uint32(g))) = T
	av = *(*int32)(unsafe.Add(b, uint32(l2)))
	aw = int32(*(*int8)(unsafe.Add(b, uint32(av))))
	k = int32(*(*int8)(unsafe.Add(b, uint32(aw)+uint32(_consts[45]))))
	if k == -46 {
		goto i
	}
	U = 144 - k
	V = 45
	if uint32(U) < uint32(V) {
		goto z
	}
	W = V
A:
	B = 0
	if B < k {
		goto B
	}
	X = B
C:
	t = X
	d = B
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 0 - k + t
	if W <= u {
		goto E
	}
	if u+-1 == 0 {
		C = d
		goto j
	}
	ax = int32(*(*int8)(unsafe.Add(b, uint32(t)+uint32(_consts[46]))))
	if u != ax {
		C = d
		goto j
	}
	if d == 4 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(g|4+d<<2))) = u
	C = d + 1
j:
	t = t + 1
	d = C
	goto D
k:
	c = 8433746
	e = 1
	goto a
F:
	switch d + 3 {
	case 0:
		s = -2
		goto c
	default:
		c = S
		e = d + 1
		goto a
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	}
i:
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = -2
	goto k
z:
	W = U
	goto A
B:
	X = k
	goto C
E:
	switch d + 2 {
	case 0:
		s = d
		goto c
	default:
		goto F
	case 2:
		goto i
	}
J:
	c = 8430330
	e = 5
	goto a
I:
	c = 8430390
	e = 4
	goto a
H:
	c = 8430505
	e = 3
	goto a
G:
	c = 8431698
	e = 2
	goto a
p:
	Z = e
	goto q
d:
	ak = l - c
	goto s
b:
	ab = h + -5
	ac = h + -4
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 4
	ae = ab + ad
	E = ac + ad
	af = *(*int32)(unsafe.Add(b, uint32(E)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = E
		goto K
	}
	ah = ae
	F = E
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 1
	aj = ah + ai
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if aC != 0 {
		ah = aj
		F = F + ai
		goto L
	}
	l = aj
	goto d
r:
	v = c + 1
	if v&3 == 0 {
		h = v
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if az == 0 {
		l = v
		goto d
	}
	w = c + 2
	if w&3 == 0 {
		h = w
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aA == 0 {
		l = w
		goto d
	}
	aa = 3
	x = c + aa
	if x&aa == 0 {
		h = x
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aB == 0 {
		l = x
		goto d
	}
	D = c + 4
	if D&3 != 0 {
		l = D
		goto d
	}
	h = D
	goto b
u:
	aH = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n <= aH {
		goto M
	}
	an = n << 1
	if an < n {
		goto N
	}
	ao = an
O:
	*(*int32)(unsafe.Add(b, uint32(l0))) = ao
	s = -1
	goto c
P:
	G = G + -1
	H = H + 4
	n = K + n
	goto t
Q:
	if 0 <= K {
		goto P
	}
	s = -2
	goto c
l:
	goto Q
e:
	m.StepsLeft = a - 1
	aG = Fn7221(m, I)
	b = m.M
	a = m.StepsLeft
	K = aG
	goto l
x:
	K = J
	goto l
w:
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(o)+2)))
	if aF != 92 {
		goto e
	}
	am = o + 2
	goto y
M:
	aI = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = aI
	z = c
	i = 0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(L)
	if L == 37 {
		goto S
	}
	ap = 1
	if L != 0 {
		P = ap
		Q = ap
		R = i
		goto g
	}
	s = 0
	goto c
N:
	ao = 2147483647
	goto O
g:
	f = f + Q
	z = z + P
	i = R
	goto R
S:
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(z)+1)))
	if aJ != 115 {
		goto m
	}
	if e <= i {
		goto m
	}
	N = 2
	aK = *(*int32)(unsafe.Add(b, uint32(g+i<<(uint(N)%32))))
	A = *(*int32)(unsafe.Add(b, uint32(aK<<(uint(N)%32))+uint32(_consts[44])))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aL != 34 {
		goto f
	}
	j = 0
	p = A
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p)+1)))
	if q == 92 {
		goto U
	}
	if q == 34 {
		goto V
	}
	if q == 39 {
		goto f
	}
	if q == 44 {
		goto f
	}
	aq = p + 1
W:
	if f == 0 {
		goto X
	}
	*(*uint8)(unsafe.Add(b, uint32(f+j))) = uint8(q)
X:
	j = j + 1
	p = aq
	goto T
m:
	at = 1
	P = at
	Q = at
	R = i
	goto g
h:
	P = N
	Q = O
	R = i + 1
	goto g
n:
	O = as
	goto h
f:
	if f == 0 {
		goto Y
	}
	r = 0
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(A+r))))
	*(*uint8)(unsafe.Add(b, uint32(f+r))) = uint8(ar)
	if ar != 0 {
		r = r + 1
		goto Z
	}
	O = r + 0
	goto h
V:
	if f == 0 {
		as = j
		goto n
	}
	aN = 0
	*(*uint8)(unsafe.Add(b, uint32(f+j))) = uint8(aN)
	O = j
	goto h
U:
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(p)+2)))
	if aM != 92 {
		goto f
	}
	aq = p + 2
	goto W
Y:
	m.StepsLeft = a - 1
	aO = Fn7221(m, A)
	b = m.M
	a = m.StepsLeft
	as = aO
	goto n
}
func Fn778(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, N, d, k, O, l, g, P, n, o, Q, R, p, h, S, T int32
	var q, r, U, V, s, W, i, t, u, X, Y, Z, v, w, e, aa int32
	var f, ab, ac, ad, x, c, ae, af, y, ag, z, ah, ai, A, aj, ak int32
	var B, al, am, an, C, ao, D, E, F, G, H, I, J, K, L, ap int32
	j = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	l = 0
	I = 1
	J = l
	K = j
	L = l
l:
	m.StepsLeft = b - 1
	Fn3421(m, I, K, 0, J, L)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	g = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 6 {
		goto m
	}
	p = g
n:
	h = l0 + 64
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T != 6 {
		goto o
	}
	s = h
p:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if k == 2 {
		goto c
	}
	i = l0 + 80
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if t == 6 {
		goto q
	}
	if t == 1 {
		v = 0
		goto e
	}
	u = 3
	m.StepsLeft = b - 1
	X = Fn3453(m, i, d+4, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto c
	}
	F = 5
	G = u
	H = i
r:
	I = 9
	J = F
	K = G
	L = H
	goto l
b:
	m.StepsLeft = b
	return
f:
	F = 4
	G = D
	H = E
	goto r
m:
	n = d + 12
	o = 1
	m.StepsLeft = b - 1
	Q = Fn3453(m, g, n, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		D = o
		E = g
		goto f
	}
	p = n
	goto n
o:
	q = d + 8
	r = 2
	m.StepsLeft = b - 1
	U = Fn3453(m, h, q, r)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		D = r
		E = h
		goto f
	}
	s = q
	goto p
c:
	w = 16
	m.StepsLeft = b - 1
	e = Fn776(m, S+w, W+w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	goto c
q:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	v = Z
	goto e
s:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch ab + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8438368, 0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
v:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if al == 15649 {
		goto h
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if am == 15932 {
		goto h
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if an != 25966 {
		goto g
	}
h:
	if e != 0 {
		goto w
	}
	C = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	goto a
d:
	if e != 0 {
		goto y
	}
	B = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto a
A:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ah == 15678 {
		goto B
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ai != 25959 {
		goto C
	}
B:
	if e == -1 {
		goto D
	}
	A = 3
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto a
i:
	if e == 1 {
		goto F
	}
	z = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto a
H:
	c = f + 16
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae == 15676 {
		goto I
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if af != 25964 {
		goto J
	}
I:
	if e == 1 {
		goto K
	}
	y = 3
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto a
j:
	if e == -1 {
		goto M
	}
	x = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto a
u:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if ad != 29804 {
		goto H
	}
	goto j
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch ac + -60 {
	case 0:
		goto j
	case 1:
		goto d
	case 2:
		goto i
	default:
		goto g
	}
M:
	x = 3
	goto N
J:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ag != 29799 {
		goto A
	}
	goto i
K:
	y = 2
	goto L
F:
	z = 3
	goto G
C:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aj == 15677 {
		goto d
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ak != 29029 {
		goto v
	}
	goto d
D:
	A = 2
	goto E
y:
	B = 2
	goto z
w:
	C = 3
	goto x
}
func Fn783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ah, u, ai, v, d, j, G, H, aj, ak, k, al, am, w, I int32
	var an, ao, J, ap, aq, K, e, L, l, N, O, c, ar, P, Q, n int32
	var R, as, at, S, o, f, h, T, au, U, V, W, g, av, aw, i int32
	var p, X, ax, ay, Y, Z, x, q, y, z, A, r, aa, s, t, B int32
	var C, ab, az, ac, ad, ae, aA, D, E, af, aB int32
	var ag, aC, aD, aE float32
	F = 0
	ah = m.G0
	u = ah - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = F
	d = ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = j + -9
	if 31 < uint32(G) {
		goto l
	}
	if int32(1)<<(uint(G)%32)&-2139095039 != 0 {
		H = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0))) = H
		v = v + base.B2i32(j == 40)
		d = H
		goto k
	}
l:
	if j != 71 {
		w = d
		I = j
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aj != 77 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ak != 84 {
		goto d
	}
	k = d + 3
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch al + -43 {
	case 0, 2:
		goto m
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+212)) = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = K + e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32((l+-48)&255) < 10 {
		goto c
	}
	if uint32((l&223+-65)&255) < 26 {
		goto c
	}
	N = l + -43
	if 4 < uint32(N) {
		goto o
	}
	if int32(1)<<(uint(N)%32)&21 != 0 {
		goto c
	}
o:
	if l == 95 {
		goto c
	}
	O = 1
	m.StepsLeft = b - 1
	c = Fn5424(m, O, e+O)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	base.MemoryCopy(m, c, K, e)
p:
	if e <= 5 {
		goto q
	}
	P = 0
	B = P
	C = P
g:
	m.StepsLeft = b - 1
	ab = m.T0[l5].(func(*base.Module, int32, int32, int32) int32)(m, c, l4, u+12)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ab == 0 {
		ac = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = ab
	ac = 1
r:
	ad = base.B2i32(ac == 0)
	ae = C
s:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	D = ae
h:
	E = v
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aB != 41 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af + 1
	E = E + -1
	goto t
f:
	switch I&255 + -43 {
	case 0:
		goto u
	default:
		goto d
	case 2:
		goto v
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = k
	I = am
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = J
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	ap = Fn784(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = J - ap
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+212)) = 4294967297
	m.StepsLeft = b - 1
	an = Fn784(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		D = an
		goto h
	}
a:
	m.StepsLeft = b
	return 0
q:
	n = 0
	R = 9184304
	m.StepsLeft = b - 1
	as = Fn657(m, 8513777, c)
	a = m.M
	b = m.StepsLeft
	if as == n {
		i = R
		goto b
	}
	m.StepsLeft = b - 1
	at = Fn657(m, 8405533, c)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		i = R
		goto b
	}
	ag = base.F32_convert_i32_s(int32(-1))
	S = 0
	o = S
	f = 9164224
	h = S
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	au = Fn657(m, c, T)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		V = o
		W = h
		goto j
	}
	if h != 0 {
		goto y
	}
z:
	p = f
A:
	if p == 0 {
		B = n
		C = n
		goto g
	}
	aE = *(*float32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(l2)+216)) = 2
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = ax
	m.StepsLeft = b - 1
	Fn650(m, l2, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Y = X*-3600 + base.I32_trunc_sat_f32_s(aE)
	Z = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if q == Z {
		s = x
		t = q
		goto e
	}
	if q != x&255 {
		s = x
		t = q
		goto e
	}
	y = 8533577
	z = c + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if r == 0 {
		s = A
		t = r
		goto e
	}
	aa = 1
	if r == A&255 {
		y = y + aa
		z = z + aa
		goto B
	}
	s = A
	t = r
e:
	if t-s&255 != 0 {
		ad = Z
		ae = Y
		goto s
	}
	B = 1
	C = Y
	goto g
c:
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + Q
	e = e + Q
	goto n
b:
	p = i
	goto A
x:
	if h != 0 {
		i = o
		goto b
	}
	g = 9184320
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av != 0 {
		goto D
	}
	i = 0
	goto b
j:
	o = V
	f = f + 16
	h = W
	goto w
y:
	aC = *(*float32)(unsafe.Add(a, uint32(f+8)))
	if base.F32_eq(aC, ag) != 0 {
		goto z
	}
	if h != 0 {
		goto E
	}
	U = f
F:
	V = U
	W = 1
	goto j
E:
	U = o
	goto F
D:
	aD = *(*float32)(unsafe.Add(a, uint32(g+8)))
	if base.F32_ne(aD, ag) != 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw == n {
		i = g
		goto b
	}
G:
	g = g + 16
	goto C
i:
	m.G0 = u + 16
	m.StepsLeft = b
	return D
}
func Fn935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, f, o, d, K, L, N, p, q, c, O, P, i, Q, j int32
	var r, R, S, s, t, T, U, V, u, W, X, Y, Z, aa, ab, ac int32
	var v, w, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, e, ao, g int32
	var x, y, ap, k, aq, ar, z, as, A, at, l int32
	var B, C, D, E, F, G, H, I, au, av, aw, ax, ay, az, aA, h int64
	var aB, aC int64
	_ = ar
	n = 0
	J = m.G0
	f = J - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = o + -8
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	Fn908(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	l = n
d:
	m.G0 = f + 32
	m.StepsLeft = b
	return l
g:
	p = *(*int32)(unsafe.Add(a, _consts[48]))
	if p != 0 {
		q = p
		goto h
	}
	q = 9004296
h:
	m.StepsLeft = b - 1
	c = Fn786(m, l1, l2, f+28, q, 178)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn898(m, f+28)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if i == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	if r != 0 {
		goto i
	}
	s = 32
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.I32_extend8_s(s)
	t = 0
	m.StepsLeft = b - 1
	Fn6840(m, t, 2, 8434820, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn644(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		l = t
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 72
	base.MemoryCopy(m, V+u, c+u, int32(104))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(W)+196)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Y)+204)) = 0
	B = *(*int64)(unsafe.Add(a, uint32(c)))
	if B == -9999999 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = B
k:
	C = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if C == -9999999 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = C
l:
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if D == -9999999 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = D
m:
	E = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if E == -9999999 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = E
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if F == -9999999 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = F
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if G == -9999999 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = G
c:
	I = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if I == -9999999 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ae)+48)) = I
p:
	au = *(*int64)(unsafe.Add(a, uint32(c)))
	if au != 1970 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if av != 1 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if aw != 1 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if ax != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if ay != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if az != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if aA != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if af == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if ag != 1 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn609(m, aj, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
a:
	m.StepsLeft = b - 1
	Fn644(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn642(m, am, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = m.G0
	g = ao - 16
	m.G0 = g
	h = *(*int64)(unsafe.Add(a, uint32(e)+176))
	x = *(*int32)(unsafe.Add(a, uint32(e)+68))
	y = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+216))
	switch ap + -1 {
	case 0, 1:
		goto q
	case 2:
		goto r
	default:
	}
	m.StepsLeft = b - 1
	Fn606(m, e, h)
	a = m.M
	b = m.StepsLeft
f:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = y
	m.G0 = g + 16
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(as)+196)) = A
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryFill(m, at+72, A, int32(104))
	l = 1
	goto d
i:
	s = r
	goto j
n:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = H
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ad)+40)) = H
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = 0
	goto c
r:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	aq = *(*int32)(unsafe.Add(a, uint32(e)+64))
	m.StepsLeft = b - 1
	ar = Fn635(m, h, aq, g+12, k, k)
	a = m.M
	b = m.StepsLeft
	aB = *(*int64)(unsafe.Add(a, uint32(e)+176))
	aC = int64(*(*int32)(unsafe.Add(a, uint32(g)+12)))
	m.StepsLeft = b - 1
	Fn606(m, e, aB+aC)
	a = m.M
	b = m.StepsLeft
	goto f
q:
	m.StepsLeft = b - 1
	Fn606(m, e, h+base.I64_extend_i32_s(y)+base.I64_extend_i32_s(x*3600))
	a = m.M
	b = m.StepsLeft
	goto f
}
func Fn1219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, C, b, n, D, E, F, G, H, o, I, f, p, J, K, d int32
	var L, q, r, s, N, O, g, t, u, v, h, i, j, k, l, P int32
	var w, Q, R, x, S, y, T, z, U, V, W, X, A, Y int32
	var B, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	_, _, _ = D, E, F
	e = 0
	B = 0
	C = m.G0
	b = C - 96
	m.G0 = b
	n = 48
	base.MemoryCopy(m, b+n, int32(11247672), n)
	D = 376
	Z = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[49])) = B
	E = 384
	aa = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, _consts[50])) = B
	F = 392
	G = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = e
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if H == 2 {
		goto d
	}
	o = 2
	m.StepsLeft = c - 1
	Fn3420(m, o, o)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = 0
	h = 1
	i = f
	j = f
	k = f
	l = e
b:
	m.StepsLeft = c - 1
	Fn3421(m, h, j, l, i, k)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = 48
	base.MemoryCopy(m, int32(11247672), b+w, w)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[51])) = Q
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[50])) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[49])) = ac
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn3458(m, s)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if S != 0 {
		goto f
	}
	y = 48
	base.MemoryCopy(m, int32(11247672), b+y, y)
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[51])) = T
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[50])) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[49])) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
d:
	p = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 10 {
		d = p
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	d = K + 8
g:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L == 7 {
		goto h
	}
	h = 9
	i = 6
	j = 1
	k = d
	l = 0
	goto b
a:
	m.StepsLeft = c
	return
h:
	q = l0 + 64
	r = 0
	s = 11247720
	m.StepsLeft = c - 1
	N = Fn3457(m, q, r, 11247672, s, r, b+8)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto i
	}
	t = 12
j:
	u = 2
	if g != 0 {
		goto k
	}
	v = 9
l:
	h = v
	i = t
	j = u
	k = q
	l = g
	goto b
i:
	t = 0
	goto j
k:
	v = u
	goto l
f:
	m.StepsLeft = c - 1
	z = Fn5221(m, x)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5279(m, z, 5, l2, l3)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	m.StepsLeft = c - 1
	Fn5095(m, b+8)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 48
	base.MemoryCopy(m, int32(11247672), b+A, A)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[51])) = Y
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[50])) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[49])) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn1253(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, J, n, K, o, h, L, N, p, O, P, i, Q, q, r int32
	var R, S, T, d, j, s, U, e, t, V, W, X, k, u, v, Y int32
	var Z, aa, w, ab, ac, x, ad, ae, f, l, g, y, af, ag, z, ah int32
	var ai, aj, A, ak, al, am, an, ao, ap, aq, B, ar, as, at, au, C int32
	var D, E, F, G, H, av int32
	var aw int64
	_, _ = ao, as
	I = m.G0
	c = I - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J == 3 {
		goto d
	}
	n = 3
	m.StepsLeft = b - 1
	Fn3420(m, n, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	E = 1
	F = o
	G = o
e:
	H = 0
	m.StepsLeft = b - 1
	Fn3421(m, E, G, H, H, F)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	h = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 4 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
g:
	i = l0 + 64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q != 4 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	d = q
i:
	if d <= 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j <= -2147483648-d {
		goto k
	}
	s = 0
	m.StepsLeft = b - 1
	Fn5351(m, s, 8507751, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	E = 9
	F = C
	G = D
	goto e
f:
	p = 1
	m.StepsLeft = b - 1
	O = Fn3446(m, h, c+12, p)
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
	goto g
h:
	r = 2
	m.StepsLeft = b - 1
	R = Fn3446(m, i, c+8, r)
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
	goto i
l:
	m.StepsLeft = b - 1
	z = Fn5201(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	m.StepsLeft = b - 1
	Fn5206(m, z)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if aj == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak + al
m:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ao = Fn5239(m, am, an, e)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if B == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	as = Fn5241(m, ar, e)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au + 1
	goto n
j:
	if d != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
k:
	e = l0 + 80
	if uint32(d) <= uint32(j) {
		goto l
	}
	m.StepsLeft = b - 1
	t = Fn5201(m, j+d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	Fn5205(m, t)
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
	if aa == 0 {
		x = u
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + k
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = ac
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	f = ae
	l = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto r
	}
	g = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + -1
	if y == 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = af
	*(*int64)(unsafe.Add(a, uint32(g))) = aw
	g = g + 16
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 0
	f = f + 16
	l = l + -1
	goto q
o:
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1261(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ab, F, ac, p, G, ad, ae, c, H, I, J, af, e, ag, K int32
	var ah, ai, aj, ak, al, d, am, h, an, q, r, s, L, N, ao, O int32
	var P, Q, ap, t, aq, ar, R, as, u, S, T, U, V, at, i, W int32
	var X, au, j, av, Y, aw, ax, v, ay, f, k, az, l, w, aA, aB int32
	var n, x, aC, aD, o, aE, g, Z, aF, aG, y, z, aH, aa, aI, A int32
	var B, C, D, aJ int32
	var aK, aL, aM int64
	E = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ab == E {
		goto f
	}
	F = 1
	m.StepsLeft = b - 1
	Fn3420(m, F, F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	p = 0
	A = p
	B = E
	C = p
	D = p
d:
	m.StepsLeft = b - 1
	Fn3421(m, B, D, 0, A, C)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	m.StepsLeft = b
	return
f:
	G = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad != 10 {
		c = G
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	c = ae + 8
g:
	H = 1
	I = 6
	J = 9
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af != 7 {
		A = I
		B = J
		C = c
		D = H
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(ag) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	K = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		d = K
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + -1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak != 7 {
		A = I
		B = J
		C = c
		D = H
		goto d
	}
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	d = al
i:
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if am == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if an&4 == 0 {
		goto j
	}
	q = h
	r = h<<4 + -8
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto a
	}
	s = q + -1
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = r + -16
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(L+r))))
	if ao == 0 {
		q = s
		r = N
		goto k
	}
	O = L + N
	P = O + 8
	aK = *(*int64)(unsafe.Add(a, uint32(P)))
	Q = O + 16
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l1))) = aK
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if aq+-1 != s {
		R = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = s
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	R = ar
l:
	m.StepsLeft = b - 1
	Fn5245(m, R, P)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az&4 == 0 {
		goto n
	}
	l = 0
	w = 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == l {
		o = k
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+w))))
	if aB == 0 {
		goto p
	}
	o = l
c:
	*(*int32)(unsafe.Add(a, uint32(f+32))) = o
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aE != 10 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if Z != 1 {
		goto q
	}
	aM = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l1))) = aM
	m.StepsLeft = b - 1
	Fn5410(m, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	u = h*24 + -16
	S = h + 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = S + -1
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = u + -24
	at = int32(*(*uint8)(unsafe.Add(a, uint32(U+u))))
	if at == 0 {
		u = V
		S = T
		goto r
	}
	i = U + V
	W = i + 16
	aL = *(*int64)(unsafe.Add(a, uint32(W)))
	X = i + 24
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(l1))) = aL
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(i+36)))
	if av != 0 {
		v = j
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if Y != aw+-1 {
		v = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = Y
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	v = ax
e:
	m.StepsLeft = b - 1
	Fn5246(m, v, W)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto m
n:
	n = 0
	x = 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == n {
		o = k
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+x))))
	if aD == 0 {
		goto t
	}
	o = n
	goto c
p:
	l = l + 1
	w = w + 16
	goto o
t:
	n = n + 1
	x = x + 24
	goto s
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + -1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	if aa&65280 == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aI + 1
	goto a
}
func Fn1408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, c, k, Z, y, l, aa, ab, z, ac, ad, n, ae, af, A int32
	var ag, ah, B, o, ai, aj, C, ak, al, p, am, an, D, E, F, ao int32
	var ap, d, G, e, f, H, I, J, q, r, g, h, K, L, N, i int32
	var s, O, P, t, aq, Q, u, R, ar, as, S, T, v, w, x, U int32
	var V, W, X, at int32
	j = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(k+-5) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = 0
	U = 1
	V = j
	W = y
	X = y
i:
	m.StepsLeft = b - 1
	Fn3421(m, U, V, 0, X, W)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	l = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
k:
	n = l0 + 64
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ae != 6 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
m:
	B = 1
	if k == 2 {
		d = B
		goto b
	}
	o = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai != 4 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
o:
	if k != 4 {
		d = B
		goto b
	}
	p = l0 + 96
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch am + -1 {
	case 0:
		D = 0
		E = 1
		goto d
	default:
	case 3:
		goto p
	}
	F = 4
	m.StepsLeft = b - 1
	ao = Fn3446(m, p, c, F)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto q
	}
	v = F
	w = p
	x = 1
e:
	U = 9
	V = v
	W = w
	X = x
	goto i
a:
	m.StepsLeft = b
	return
f:
	v = S
	w = T
	x = 4
	goto e
j:
	z = 1
	m.StepsLeft = b - 1
	ac = Fn3453(m, l, c+12, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		S = z
		T = l
		goto f
	}
	goto k
l:
	A = 2
	m.StepsLeft = b - 1
	ag = Fn3453(m, n, c+8, A)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		S = A
		T = n
		goto f
	}
	goto m
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if -1 < f {
		goto r
	}
	H = f + e
	I = 0
	if I < H {
		goto s
	}
	J = I
t:
	q = J
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	r = q
v:
	g = e - r
	if d != 0 {
		i = g
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < h {
		goto w
	}
	K = h + g
	L = 0
	if L < K {
		goto x
	}
	N = L
y:
	i = N
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	s = i
z:
	if s != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto c
n:
	C = 3
	m.StepsLeft = b - 1
	ak = Fn3446(m, o, c+4, C)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto o
	}
	v = C
	w = o
	x = 0
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	d = E
	goto b
p:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	D = an
	E = 0
	goto d
q:
	d = 0
	goto b
r:
	if uint32(f) <= uint32(e) {
		r = f
		goto v
	}
	q = e
	goto u
s:
	J = H
	goto t
w:
	if uint32(h) <= uint32(g) {
		s = h
		goto z
	}
	i = g
	goto g
x:
	N = K
	goto y
A:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = 16
	t = O + P
	aq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = t + aq
	u = G + r + P
	R = u + s
	if l2 != 0 {
		m.StepsLeft = b - 1
		ar = Fn1442(m, u, t, R, Q, 1)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = ar
		goto c
	}
	m.StepsLeft = b - 1
	as = Fn1442(m, u, t, R, Q, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto c
}
func Fn1414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var O, n, e, h, f, E, F, G, v, q, P, Q, w, r, R, S int32
	var o, x, H, y, I, g, i, s, J, z, K, j, A, B, T, U int32
	var k, C, D, V, t, c, d, W, l, X, Y, Z, p, aa, L, N int32
	var ab, u int32
	O = m.G0
	n = O - 256
	m.G0 = n
	e = l0 + 16
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = e + h
	if l1 == 0 {
		goto j
	}
	E = 1
	F = l3 & E
	if l2 != E {
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if F == 0 {
		k = e
		goto g
	}
	v = h
	q = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v != 0 {
		goto m
	}
	k = f
g:
	if l3&2 == 0 {
		c = k
		d = f
		goto a
	}
	C = h + l0 + 17
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = C + -1
	if D == k {
		t = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(C+-2))))
	if V == G&255 {
		C = D
		goto n
	}
	c = k
	d = D
a:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	l = d - c
	if W != l {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if X&64 != 0 {
		u = l0
		goto c
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = Y + 1
	u = l0
c:
	m.G0 = n + 256
	m.StepsLeft = a
	return u
b:
	c = t
	d = t
	goto a
d:
	if l3&2 == 0 {
		c = j
		d = f
		goto a
	}
	A = h + l0 + 17
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = A + -1
	if B == j {
		t = j
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(A+-2))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n+T))))
	if U != 0 {
		A = B
		goto p
	}
	c = j
	d = B
	goto a
j:
	if l3&1 == 0 {
		g = e
		goto e
	}
	o = e
	x = h
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto r
	}
	g = f
e:
	if l3&2 == 0 {
		c = g
		d = f
		goto a
	}
	i = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == g {
		t = g
		goto b
	}
	s = i + -1
	J = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	z = J & 255
	if 32 < uint32(z) {
		goto s
	}
	if J&59 == 9 {
		i = s
		goto f
	}
	K = z + -10
	if 22 < uint32(K) {
		goto t
	}
	if int32(1)<<(uint(K)%32)&4194307 != 0 {
		i = s
		goto f
	}
t:
	if z == 0 {
		i = s
		goto f
	}
s:
	c = g
	d = i
	goto a
k:
	m.StepsLeft = a - 1
	Fn1415(m, l1, l2, n)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	if F == 0 {
		j = e
		goto d
	}
	w = h
	r = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w != 0 {
		goto v
	}
	j = f
	goto d
m:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if P != G&255 {
		k = q
		goto g
	}
	v = v + -1
	q = q + 1
	goto l
h:
	m.StepsLeft = a
	return 0
v:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(n+R))))
	if S == 0 {
		j = r
		goto d
	}
	w = w + -1
	r = r + 1
	goto u
r:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	y = H & 255
	if 32 < uint32(y) {
		g = o
		goto e
	}
	if H&59 == 9 {
		goto i
	}
	I = y + -10
	if 22 < uint32(I) {
		goto w
	}
	if int32(1)<<(uint(I)%32)&4194307 != 0 {
		goto i
	}
w:
	if y != 0 {
		g = o
		goto e
	}
i:
	o = o + 1
	x = x + -1
	goto q
o:
	if d == c {
		Z = *(*int32)(unsafe.Add(b, _consts[53]))
		u = Z
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn5415(m, l&-8+24)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = l
	L = 0
	*(*int32)(unsafe.Add(b, uint32(p)+8)) = L
	*(*int64)(unsafe.Add(b, uint32(p))) = 94489280513
	N = p + 16
	if l == L {
		goto x
	}
	base.MemoryCopy(m, N, c, l)
x:
	ab = 0
	*(*uint8)(unsafe.Add(b, uint32(N+l))) = uint8(ab)
	u = p
	goto c
}
func Fn1417(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, g, K, p, L, N, O, v, w, P, Q, R, k, d, q int32
	var l, x, n, r, y, z, s, A, B, S, e, h, t, C, u, D int32
	var o, f, T, U, E, V, i, W, F, G, X, j, Y, H, I, Z int32
	J = m.G0
	c = J - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K != 6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	k = l1
	d = g
d:
	q = d + 16
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = q + l
	n = 0
	r = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != n {
		goto j
	}
	e = x
e:
	h = l + d + 15
	t = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h+1 != e {
		goto l
	}
	o = e
f:
	f = o - e
	if l != f {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		j = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
	j = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Y&64 != 0 {
		goto n
	}
	H = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	if k != c+16 {
		goto p
	}
	I = k
q:
	m.StepsLeft = b - 1
	Fn5095(m, I)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
p:
	m.G0 = c + 32
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn3429(m, 1, 4, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	I = c + 16
	goto q
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	if p&65280 == 0 {
		v = p
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	v = O
s:
	if v&255 == 6 {
		w = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
		k = c + 16
		d = w
		goto d
	}
	m.StepsLeft = b - 1
	P = Fn3454(m, c+16, c+12, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = c + 16
	d = R
	goto d
a:
	m.StepsLeft = b
	return
j:
	y = q + n
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	s = z & 255
	if 32 < uint32(s) {
		e = y
		goto e
	}
	if z&59 == 9 {
		goto g
	}
	A = s + -10
	if 22 < uint32(A) {
		goto t
	}
	if int32(1)<<(uint(A)%32)&4194307 != 0 {
		goto g
	}
t:
	if s != 0 {
		e = r
		goto e
	}
g:
	B = 1
	n = n + B
	r = r + B
	goto i
m:
	if o != e {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, _consts[53]))
	j = V
	goto b
c:
	E = -1
	h = h + E
	t = t + E
	goto k
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = C & 255
	if 32 < uint32(u) {
		o = t
		goto f
	}
	if C&59 == 9 {
		goto c
	}
	D = u + -10
	if 22 < uint32(D) {
		goto v
	}
	if int32(1)<<(uint(D)%32)&4194307 != 0 {
		goto c
	}
v:
	if u == 0 {
		goto c
	}
	o = h + 1
	goto f
u:
	m.StepsLeft = b - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	F = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	G = i + 16
	if f == F {
		goto w
	}
	base.MemoryCopy(m, G, e, f)
w:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(X)
	j = i
	goto b
n:
	H = 6
	goto o
}
func Fn1433(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, d, r, Q, s, R, l, n, S, t, u, T, U, v, w, x int32
	var y, V, W, i, X, Y, j, o, e, Z, z, A, aa, k, f, ab int32
	var B, ac, c, ad, C, D, ae, af, ag, p, E, F, g, G, H, I int32
	var ah, ai, aj, ak, al, J, K, L, h, am, N, O, an, q, ao, ap int32
	_ = Z
	P = m.G0
	d = P - 32
	m.G0 = d
	r = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == r {
		goto h
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
	v = l
	w = l
	x = r
	y = l
i:
	m.StepsLeft = b - 1
	Fn3421(m, x, v, 0, w, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if X != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = W
	goto d
h:
	n = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S != 6 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	i = t
	goto d
a:
	m.StepsLeft = b
	return
l:
	u = 1
	m.StepsLeft = b - 1
	T = Fn3453(m, n, d+28, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	v = u
	w = 4
	x = 9
	y = n
	goto i
j:
	j = i + 16
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = base.B2i32(uint32(j+o) <= uint32(e))
	if uint32(j+o) <= uint32(e) {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((z+-123)&255) < 181 {
		goto c
	}
	A = z & 255
	if uint32(A+-58) < 7 {
		goto c
	}
	if 5 < uint32(A+-91) {
		e = e + 1
		goto m
	}
c:
	if uint32(j+o) <= uint32(e) {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8417170, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f == 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if ab != 48 {
		goto e
	}
	B = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k + B
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8490795, d+B)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	c = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	D = c + 16
	if f == C {
		goto o
	}
	base.MemoryCopy(m, D, k+16, f)
o:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	p = ag
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = c + p
	F = E + 15
	g = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if g != 48 {
		goto q
	}
	G = 57
r:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	H = p + -1
	if H != 0 {
		p = H
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != 1 {
		K = I
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 16
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8490795, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
f:
	L = K + -1
	m.StepsLeft = b - 1
	h = Fn5415(m, L&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	O = h + 16
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = an + -1
	if q == N {
		goto s
	}
	base.MemoryCopy(m, O, c+17, q)
s:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(q+O))) = uint8(ao)
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
t:
	ak = g + -1
	*(*uint8)(unsafe.Add(a, uint32(E+15))) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if al != 48 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(J) <= 1 {
		goto g
	}
	K = J
	goto f
q:
	if g == 97 {
		goto u
	}
	if g != 65 {
		goto t
	}
u:
	G = g + 25
	goto r
}
func Fn1449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, c, R, bf, aa, bg, bh, bi, as, bj, at, au, av, bk, bl, bm int32
	var ab, y, bn, ac, bo, bp, bq, aw, ax, br, bs, bt, ad, z, ay, A int32
	var s, k, e, d, p, az, bu, B, aA, aB, C, bv, D, aC, aD, E int32
	var bw, F, aE, aF, G, bx, aG, l, f, g, by, S, ae, bz, aH, aI int32
	var aJ, af, ag, T, t, u, U, aK, bA, aL, aM, ah, aN, aO, aP, bB int32
	var h, q, n, aQ, bC, H, aR, aS, I, bD, J, aT, aU, K, bE, L int32
	var aV, aW, aX, N, bF, aY, o, i, j, bG, V, ai, bH, aZ, a0, a1 int32
	var aj, ak, W, v, w, X, a2, bI, a3, x, bJ, al, am, an, a4, a5 int32
	var a6, a7, a8, ao, bK, O, Y, ap, Z, bL, a9, r, P, bM, bN, bO int32
	var bP, ba, bQ, Q, bb, aq, bc, bd, bR, ar, bS int32
	be = m.G0
	c = be - 48
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bf == 6 {
		at = l1
		au = R
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bg
	if aa&65280 == 0 {
		as = aa
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bh + 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	as = bi
v:
	if as&255 != 6 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = c + 32
	au = bj
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	ab = at
x:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if bn != 6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	ad = l2
	z = y
k:
	ay = 16
	A = z + ay
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = s + ay
	e = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d = *(*int32)(unsafe.Add(a, uint32(z)+12))
	switch d {
	case 0:
		Q = k
		goto c
	case 1:
		goto z
	default:
	}
	if uint32(e) < uint32(d) {
		goto g
	}
	ah = k + e
	if uint32(d) < 9 {
		goto A
	}
	if 1023 < uint32(e) {
		goto B
	}
A:
	aN = d + -2
	aO = ah - d
	aP = d + -1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(A+aP))))
	h = k
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aO) < uint32(h) {
		goto g
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	n = aO + 1 - h
	aQ = 0
	if h&3 == aQ {
		goto l
	}
	if n == 0 {
		goto l
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bC != q&255 {
		goto D
	}
	v = h
	w = n
d:
	X = v
	a2 = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bI != q&255 {
		goto F
	}
	x = X
G:
	if x == 0 {
		goto g
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+aP))))
	if bB&255 != bJ {
		goto H
	}
	al = 0
	if aN == al {
		ao = al
		goto m
	}
	am = z + 17
	an = x + 1
	a4 = aN
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if a5 != a6 {
		goto J
	}
	a7 = 1
	a8 = a4 + -1
	if a8 != 0 {
		am = am + a7
		an = an + a7
		a4 = a8
		goto I
	}
	ao = al
m:
	if ao == 0 {
		Q = x
		goto c
	}
H:
	h = x + 1
	goto C
n:
	if ar != c+16 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn5095(m, ar)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto e
	}
K:
	m.G0 = c + 48
	m.StepsLeft = b
	return
o:
	m.StepsLeft = b - 1
	Fn5095(m, bc)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto e
	}
	ar = bd
	goto n
w:
	av = c + 32
	m.StepsLeft = b - 1
	bk = Fn3454(m, av, c+12, 1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	if bk != 0 {
		ab = av
		goto x
	}
	m.StepsLeft = b - 1
	Fn3429(m, 1, 4, c+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm == 0 {
		bc = c + 32
		bd = l2
		goto o
	}
e:
	m.StepsLeft = b
	return
p:
	if ab != c+32 {
		ar = aq
		goto n
	}
	bc = ab
	bd = aq
	goto o
c:
	if Q != 0 {
		goto L
	}
	bb = 2
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	aq = ad
	goto p
g:
	Q = 0
	goto c
N:
	m.StepsLeft = b - 1
	Fn3429(m, 2, 4, c+16)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto e
	}
	aq = c + 16
	goto p
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo
	if ac&65280 == 0 {
		aw = ac
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bp + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	aw = bq
O:
	if aw&255 == 6 {
		ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
		ad = c + 16
		z = ax
		goto k
	}
	m.StepsLeft = b - 1
	br = Fn3454(m, c+16, c+8, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto e
	}
	if br == 0 {
		goto N
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = c + 16
	z = bt
	goto k
z:
	p = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	az = 0
	if k&3 == az {
		goto q
	}
	if e == 0 {
		goto q
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bu != p&255 {
		goto P
	}
	t = k
	u = e
f:
	U = t
	aK = u
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bA != p&255 {
		goto R
	}
	aM = U
S:
	Q = aM
	goto c
h:
	aM = 0
	goto S
a:
	if l == 0 {
		goto h
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if by == p&255 {
		ag = f
		T = g
		goto r
	}
	if uint32(g) < 4 {
		ag = f
		T = g
		goto r
	}
	S = f
	ae = g
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	aH = bz ^ p&255*16843009
	aI = -2139062144
	if (16843008-aH|aH)&aI != aI {
		t = S
		u = ae
		goto f
	}
	aJ = S + 4
	af = ae + -4
	if 3 < uint32(af) {
		S = aJ
		ae = af
		goto T
	}
	ag = aJ
	T = af
r:
	if T == 0 {
		goto h
	}
	t = ag
	u = T
	goto f
q:
	l = base.B2i32(e != az)
	f = k
	g = e
	goto a
P:
	B = e + -1
	aA = 0
	aB = base.B2i32(B != aA)
	C = s + 17
	if C&3 == aA {
		l = aB
		f = C
		g = B
		goto a
	}
	if B == 0 {
		l = aB
		f = C
		g = B
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bv == p&255 {
		t = C
		u = B
		goto f
	}
	D = e + -2
	aC = 0
	aD = base.B2i32(D != aC)
	E = s + 18
	if E&3 == aC {
		l = aD
		f = E
		g = D
		goto a
	}
	if D == 0 {
		l = aD
		f = E
		g = D
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bw == p&255 {
		t = E
		u = D
		goto f
	}
	F = e + -3
	aE = 0
	aF = base.B2i32(F != aE)
	G = s + 19
	if G&3 == aE {
		l = aF
		f = G
		g = F
		goto a
	}
	if F == 0 {
		l = aF
		f = G
		g = F
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bx == p&255 {
		t = G
		u = F
		goto f
	}
	aG = e + -4
	l = base.B2i32(aG != 0)
	f = s + 20
	g = aG
	goto a
R:
	aL = aK + -1
	if aL != 0 {
		U = U + 1
		aK = aL
		goto Q
	}
	goto h
B:
	bK = m.G0
	O = bK - 1024
	m.G0 = O
	if uint32(ah-k) <= uint32(d+-1) {
		goto i
	}
	Y = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y != 1024 {
		goto V
	}
	ap = A
	Z = d
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto X
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*int32)(unsafe.Add(a, uint32(O+bL<<2))) = Z
	ap = ap + 1
	Z = Z + -1
	goto W
j:
	x = 0
	goto G
b:
	if o == 0 {
		goto j
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bG == q&255 {
		ak = i
		W = j
		goto s
	}
	if uint32(j) < 4 {
		ak = i
		W = j
		goto s
	}
	V = i
	ai = j
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = bH ^ q&255*16843009
	a0 = -2139062144
	if (16843008-aZ|aZ)&a0 != a0 {
		v = V
		w = ai
		goto d
	}
	a1 = V + 4
	aj = ai + -4
	if 3 < uint32(aj) {
		V = a1
		ai = aj
		goto Y
	}
	ak = a1
	W = aj
s:
	if W == 0 {
		goto j
	}
	v = ak
	w = W
	goto d
l:
	o = base.B2i32(n != aQ)
	i = h
	j = n
	goto b
D:
	H = n + -1
	aR = 0
	aS = base.B2i32(H != aR)
	I = h + 1
	if I&3 == aR {
		o = aS
		i = I
		j = H
		goto b
	}
	if H == 0 {
		o = aS
		i = I
		j = H
		goto b
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bD == q&255 {
		v = I
		w = H
		goto d
	}
	J = n + -2
	aT = 0
	aU = base.B2i32(J != aT)
	K = h + 2
	if K&3 == aT {
		o = aU
		i = K
		j = J
		goto b
	}
	if J == 0 {
		o = aU
		i = K
		j = J
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bE == q&255 {
		v = K
		w = J
		goto d
	}
	L = n + -3
	aV = 0
	aW = base.B2i32(L != aV)
	aX = 3
	N = h + aX
	if N&aX == aV {
		o = aW
		i = N
		j = L
		goto b
	}
	if L == 0 {
		o = aW
		i = N
		j = L
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bF == q&255 {
		v = N
		w = L
		goto d
	}
	aY = n + -4
	o = base.B2i32(aY != 0)
	i = h + 4
	j = aY
	goto b
F:
	a3 = a2 + -1
	if a3 != 0 {
		X = X + 1
		a2 = a3
		goto E
	}
	goto j
J:
	ao = a5 - a6
	goto m
Z:
	Q = ba
	goto c
t:
	m.G0 = O + 1024
	goto Z
i:
	ba = 0
	goto t
V:
	*(*int32)(unsafe.Add(a, uint32(O+Y))) = d + 1
	Y = Y + 4
	goto U
X:
	a9 = ah - d
	r = k
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a9) < uint32(r) {
		goto i
	}
	P = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == P {
		ba = r
		goto t
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A+P))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(r+P))))
	if bM == bN {
		P = P + 1
		goto ab
	}
	if r == a9 {
		goto i
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r+d))))
	bP = *(*int32)(unsafe.Add(a, uint32(O+bO<<2)))
	r = r + bP
	goto aa
L:
	bb = 3
	goto M
}
func Fn1481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, b, f, P, h, Q, R, S, t, T, u, v, w, U, V, W int32
	var i, X, j, Y, k, Z, aa, x, y, ab, ac, ad, l, ae, g, af int32
	var n, ag, o, ah, ai, z, A, aj, ak, al, p, am, q, B, an, ao int32
	var C, D, E, F, G, H, I, ap, aq, J, d, e, K, L, N, ar int32
	var r, s, as, at int32
	O = m.G0
	b = O - 64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P == 6 {
		u = l1
		v = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	if h&65280 == 0 {
		t = h
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	t = S
h:
	if t&255 != 6 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	u = b + 48
	v = T
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	i = u
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X == 6 {
		l = l2
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if j&65280 == 0 {
		x = j
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	x = aa
k:
	if x&255 == 6 {
		l = b + 32
		goto c
	}
	y = b + 32
	m.StepsLeft = c - 1
	ab = Fn3454(m, y, b+8, 2)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		g = y
		goto d
	}
	m.StepsLeft = c - 1
	Fn3429(m, 2, 4, b+32)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = b + 32
	e = l3
b:
	if i != b+48 {
		r = d
		s = e
		goto l
	}
	K = i
	L = d
	N = e
m:
	m.StepsLeft = c - 1
	Fn5095(m, K)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = L
	s = N
l:
	if r != b+32 {
		goto n
	}
	m.StepsLeft = c - 1
	Fn5095(m, r)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
n:
	if s != b+16 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn5095(m, s)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
o:
	m.G0 = b + 64
	m.StepsLeft = c
	return
i:
	w = b + 48
	m.StepsLeft = c - 1
	U = Fn3454(m, w, b+12, 1)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		i = w
		goto j
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+48)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		K = b + 48
		L = l2
		N = l3
		goto m
	}
a:
	m.StepsLeft = c
	return
d:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if af == 6 {
		p = l3
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if n&65280 == 0 {
		z = n
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	z = ai
p:
	if z&255 == 6 {
		p = b + 16
		goto e
	}
	A = b + 16
	m.StepsLeft = c - 1
	aj = Fn3454(m, A, b+4, 3)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		q = A
		goto f
	}
	m.StepsLeft = c - 1
	Fn3429(m, 3, 4, b+16)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = g
	e = b + 16
	goto b
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	g = l
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if an != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	d = g
	e = q
	goto b
e:
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	q = p
	goto f
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = 16
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(C)+12))
	G = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(F) < uint32(G) {
		goto r
	}
	H = G
s:
	m.StepsLeft = c - 1
	I = Fn1477(m, B, C+D, E+D, H)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	aq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aq&64 != 0 {
		goto t
	}
	J = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	d = g
	e = q
	goto b
r:
	H = F
	goto s
t:
	J = 6
	goto u
}
func Fn1509(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, L, d, p, q, r, N, s, i, O, P, t, Q, R, j, S int32
	var u, v, T, U, w, x, y, z, A, B, C, V, W, k, X, D int32
	var Y, l, n, Z, E, aa, F, ab, ac, G, f, c, g, H, ad, ae int32
	var I, af, ag, ah, ai, aj, e, h, ak, J, K, al int32
	o = 0
	L = m.G0
	d = L - 1312
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = -3
	if uint32(q) < uint32(p+q) {
		goto h
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, 2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	z = r
	A = o
	B = s
	C = s
i:
	m.StepsLeft = b - 1
	Fn3421(m, z, A, 0, B, C)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.G0 = d + 1312
	m.StepsLeft = b
	return
d:
	if uint32(k) < 5 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8560835, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)+268))
	k = W
	goto d
h:
	i = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 6 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+1308)) = P
l:
	if p == 1 {
		goto e
	}
	j = l0 + 64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S != 4 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = u
	k = u
	goto d
a:
	m.StepsLeft = b
	return
f:
	z = 9
	A = w
	B = x
	C = y
	goto i
k:
	t = 1
	m.StepsLeft = b - 1
	Q = Fn3453(m, i, d+1308, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto l
	}
	w = t
	x = 4
	y = i
	goto f
m:
	v = 2
	m.StepsLeft = b - 1
	T = Fn3446(m, j, d+268, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto e
	}
	w = v
	x = 0
	y = j
	goto f
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)+1308))
	base.MemoryFill(m, d+272, int32(0), int32(1024))
	Y = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = Y
	n = D + 16
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		E = d + 272 + Z<<2
		aa = *(*int32)(unsafe.Add(a, uint32(E)))
		F = 1
		*(*int32)(unsafe.Add(a, uint32(E))) = aa + F
		l = l + -1
		n = n + F
		goto n
	}
	if 2 < k {
		goto o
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
o:
	G = 0
	f = G
	c = G
	g = d + 272
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if f == 256 {
		goto q
	}
	switch H {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	default:
		e = c
	}
b:
	f = f + 1
	c = e
	g = g + 4
	goto p
q:
	if 1 < uint32(H+-3) {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn5415(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	J = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	K = h + 16
	if c == J {
		goto w
	}
	base.MemoryCopy(m, K, d, c)
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(K+c))) = uint8(al)
	goto c
g:
	e = c + 1
	goto b
v:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj != 0 {
		e = c
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(f)
	goto g
u:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai == 0 {
		e = c
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(f)
	goto g
t:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag != 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, l1, f, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = c
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == 0 {
		e = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3485(m, l1, f, I)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = c
	goto b
r:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn3485(m, l1, f, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = c
	goto b
}
func Fn1513(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, e, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, c, ar, as, at, au, av, aw, y, d, ax, l int32
	var ay, n, az, z, o, aA, s, f, A, B, C, D, t, E, F, G int32
	var u, H, I, aB, h, J, i, aC, aD, K, aE, p, aF, q, aG, L int32
	var r, aH, v, g, N, O, P, Q, w, R, S, T, x, U, V, aI int32
	var j, W, k, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	_, _, _ = ag, a2, a5
	X = m.G0
	e = X - 32
	m.G0 = e
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Y == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn3419(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	m.G0 = e + 32
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	aa = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = aa
	m.StepsLeft = a - 1
	ac = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = 775
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = ac
	m.StepsLeft = a - 1
	ae = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(e))) = ae
	ag = 10416756
	ah = int32(*(*int8)(unsafe.Add(b, _consts[54])))
	ai = int32(*(*int8)(unsafe.Add(b, _consts[55])))
	aj = int32(*(*int8)(unsafe.Add(b, _consts[56])))
	ak = int32(*(*int8)(unsafe.Add(b, _consts[57])))
	al = int32(*(*int8)(unsafe.Add(b, _consts[58])))
	am = int32(*(*int8)(unsafe.Add(b, _consts[59])))
	an = int32(*(*int8)(unsafe.Add(b, _consts[60])))
	ao = int32(*(*int8)(unsafe.Add(b, _consts[61])))
	ap = *(*int32)(unsafe.Add(b, _consts[62]))
	aq = *(*int32)(unsafe.Add(b, _consts[63]))
	c = *(*int32)(unsafe.Add(b, _consts[64]))
	ar = *(*int32)(unsafe.Add(b, _consts[65]))
	as = *(*int32)(unsafe.Add(b, _consts[66]))
	at = *(*int32)(unsafe.Add(b, _consts[67]))
	au = *(*int32)(unsafe.Add(b, _consts[68]))
	av = *(*int32)(unsafe.Add(b, _consts[69]))
	aw = *(*int32)(unsafe.Add(b, _consts[70]))
	y = 0
	d = *(*int32)(unsafe.Add(b, _consts[71]))
	if d&3 == y {
		f = d
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ax != 0 {
		goto h
	}
	J = d - d
i:
	i = y
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J == i {
		goto k
	}
	aC = int32(*(*int8)(unsafe.Add(b, uint32(d+i))))
	m.StepsLeft = a - 1
	Fn3485(m, e+16, i, aC)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		i = i + 1
		goto j
	}
a:
	m.StepsLeft = a
	return
c:
	J = h - d
	goto i
b:
	A = f + -5
	B = f + -4
l:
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
		goto l
	}
	G = D
	u = t
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aB != 0 {
		G = I
		u = u + H
		goto m
	}
	h = I
	goto c
h:
	l = d + 1
	if l&3 == 0 {
		f = l
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ay == 0 {
		h = l
		goto c
	}
	n = d + 2
	if n&3 == 0 {
		f = n
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if az == 0 {
		h = n
		goto c
	}
	z = 3
	o = d + z
	if o&z == 0 {
		f = o
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aA == 0 {
		h = o
		goto c
	}
	s = d + 4
	if s&3 != 0 {
		h = s
		goto c
	}
	f = s
	goto b
k:
	K = 0
	if c&3 == K {
		g = c
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aE != 0 {
		goto n
	}
	W = c - c
o:
	k = K
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == k {
		goto q
	}
	aJ = int32(*(*int8)(unsafe.Add(b, uint32(c+k))))
	m.StepsLeft = a - 1
	Fn3485(m, e, k, aJ)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	k = k + 1
	goto p
e:
	W = j - c
	goto o
d:
	N = g + -5
	O = g + -4
r:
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
		goto r
	}
	T = Q
	x = w
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aI != 0 {
		T = V
		x = x + U
		goto s
	}
	j = V
	goto e
n:
	p = c + 1
	if p&3 == 0 {
		g = p
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aF == 0 {
		j = p
		goto e
	}
	q = c + 2
	if q&3 == 0 {
		g = q
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aG == 0 {
		j = q
		goto e
	}
	L = 3
	r = c + L
	if r&L == 0 {
		g = r
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aH == 0 {
		j = r
		goto e
	}
	v = c + 4
	if v&3 != 0 {
		j = v
		goto e
	}
	g = v
	goto d
q:
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8402880, 13, aw)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8447562, 13, av)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8463483, 15, au)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8463467, 15, at)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8402876, 17, as)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8447558, 17, ar)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8456809, 13, aq)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8456823, 13, ap)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8414469, 15, ao)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8414473, 11, an)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8424862, 13, am)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8495113, 14, al)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8424876, 13, ak)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8495128, 14, aj)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8450101, 11, ai)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8450113, 11, ah)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	a2 = Fn5232(m, a1, 8473101, 8, e+16)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	a5 = Fn5232(m, a4, 8473097, 12, e)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1621(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, h, ao, G, ap, i, H, s, aq, j, ar, f, as, at, k, au int32
	var I, J, t, u, K, L, av, aw, N, l, O, n, P, ax, v, ay int32
	var Q, R, S, w, x, y, z, A, az, aA, aB, d, aC, T, aD, o int32
	var aE, aF, aG, aH, U, aI, g, aJ, V, aK, p, aL, aM, aN, q, aO int32
	var aP, aQ, e, W, X, B, aR, Y, C, Z, aS, aT, aU, aV, aW, D int32
	var aX, aa, aY, ab, E, ac, c, aZ, ad, ae, F, af, r, ag, ah, a0 int32
	var a1, ai, aj, ak, a2, al, am int32
	an = m.G0
	h = an - 16
	m.G0 = h
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ao == 2 {
		goto h
	}
	G = 2
	m.StepsLeft = b - 1
	Fn3420(m, G, G)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = 0
	w = i
	x = 1
	y = i
	z = i
	A = i
e:
	m.StepsLeft = b - 1
	Fn3421(m, x, w, A, z, y)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return
d:
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	aB = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	d = Fn4847(m, aA, 8493056, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	T = 0
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	o = Fn3564(m, T, aD, 8407604, 6, T, h)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8389385, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
h:
	H = l1 + 48
	s = 9
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aq == s {
		goto j
	}
	w = 1
	x = s
	y = H
	z = 14
	A = 0
	goto e
a:
	m.StepsLeft = b
	return
j:
	j = l1 + 64
	ar = 0
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if as != 8 {
		v = f
		goto k
	}
	if f == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if k == f {
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if au&1 == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if I != 0 {
		goto m
	}
	P = 0
n:
	if P != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[73]))
	v = ax
k:
	if v != 0 {
		goto o
	}
	Q = s
	R = 18
	S = ar
p:
	w = 2
	x = Q
	y = j
	z = R
	A = S
	goto e
c:
	P = n
	goto n
l:
	N = k
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(l == f)
	if l == f {
		n = O
		goto c
	}
	if l != 0 {
		N = l
		goto q
	}
	n = O
	goto c
m:
	J = I + 1
	t = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = J + -1
	K = 0
	L = base.B2i32(u != K)
	if u == K {
		n = L
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+284))
	aw = *(*int32)(unsafe.Add(a, uint32(av+t)))
	if aw != f {
		J = u
		t = t + 4
		goto r
	}
	n = L
	goto c
o:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Q = 3
	R = 0
	S = ay + 16
	goto p
i:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aG != 10 {
		U = o
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	U = aH + 8
s:
	aI = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	g = Fn4848(m, U, 8407593, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	V = 0
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	p = Fn3564(m, V, aK, 8516785, 4, V, h)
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
	if aM != 10 {
		q = p
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aN + 8
t:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if aO != 0 {
		e = g
		goto u
	}
	m.StepsLeft = b - 1
	aP = Fn715(m, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = aP
u:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if W != B {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = X
	E = W
	ac = aR
w:
	if E == 0 {
		c = e
		goto f
	}
	base.MemoryCopy(m, ac, ab+16, E)
	c = e
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad == 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	r = ae
g:
	if r != 0 {
		ah = r
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		goto A
	}
	ah = ag
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a0
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
B:
	if l0 == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai == c {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aj != 0 {
		goto E
	}
	ak = d
F:
	*(*int32)(unsafe.Add(a, uint32(ak))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
D:
	goto b
v:
	Y = 1
	if uint32(Y) < uint32(B) {
		goto G
	}
	C = Y
H:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if aS != 1 {
		goto I
	}
	m.StepsLeft = b - 1
	aT = Fn5423(m, Z, C)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	D = aT
J:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = aY
	E = aa
	ac = D
	goto w
G:
	C = B
	goto H
I:
	m.StepsLeft = b - 1
	aV = Fn5417(m, Z, C)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	D = aV
	goto J
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1 + 1
	goto B
y:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if af == 0 {
		r = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	r = F
	goto g
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al != 0 {
		goto K
	}
	am = d
L:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	goto b
E:
	ak = aj
	goto F
K:
	am = al
	goto L
}
func Fn1627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, d, I, bf, al, bg, y, bh, z, bi, am, A, bj, J, l, an int32
	var ao, ap, aq, K, ar, as, at, L, au, av, bk, s, n, aw, e, N int32
	var t, h, ax, j, bl, bm, bn, bo, bp, bq, br, bs, o, bt, ay, O int32
	var bu, az, P, bv, aA, Q, bw, aB, R, bx, aC, S, by, aD, aE, bz int32
	var T, aF, bA, aG, aH, B, bB, U, bC, bD, V, bE, bF, aI, c, bG int32
	var aJ, u, W, bH, aK, bI, C, bJ, D, bK, aL, E, bL, X, p, aM int32
	var aN, aO, aP, Y, aQ, aR, aS, Z, aT, aU, bM, v, F, aV, f, aa int32
	var w, i, aW, k, bN, bO, bP, bQ, bR, bS, bT, bU, q, bV, aX, ab int32
	var bW, aY, ac, bX, aZ, ad, bY, a0, ae, bZ, a1, af, b0, a2, a3, b1 int32
	var ag, a4, b2, a5, a6, G, b3, ah, b4, b5, ai, b6, a7, b7, b8, b9 int32
	var r, a8, ca, aj, cb, cc, a9, cd, ba, ce, cf, bb, x, cg, ch, ci int32
	var cj, g, ck, ak, cl, cm, cn, bc, co, bd, cp, cq, cr, cs, ct, cu int32
	var cv, H int32
	_ = cm
	be = m.G0
	d = be - 48
	m.G0 = d
	if l2 == 0 {
		goto z
	}
	I = 0
	m.StepsLeft = b - 1
	Fn6840(m, I, 2, 8462254, I)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	H = I
f:
	m.G0 = d + 48
	m.StepsLeft = b
	return H
z:
	al = *(*int32)(unsafe.Add(a, _consts[75]))
	if l0&3 == 0 {
		l = l0
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bg != 0 {
		goto A
	}
	n = l0 - l0
B:
	aw = 0
	e = 5381
	N = aw
	t = aw
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l0 + N
	ax = n + t
	if uint32(ax) < 8 {
		goto D
	}
	j = 33
	bl = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(h+1))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(h+2))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(h+3))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(h+4))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(h+5))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(h+6))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(h+7))))
	e = (((((((e*j+bl)*j+bm)*j+bn)*j+bo)*j+bp)*j+bq)*j+br)*j + bs
	N = N + 8
	t = t + -8
	goto C
a:
	m.StepsLeft = b
	return 0
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a8 != 0 {
		ba = a8
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	aj = Fn4823(m, ca)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		ba = aj
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cc + 16
	a9 = 0
	m.StepsLeft = b - 1
	Fn6840(m, a9, 2, 8506632, d)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	H = a9
	goto f
E:
	m.StepsLeft = b - 1
	bF = Fn7221(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aI = Fn7208(m, l0, 46, bF+1)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto F
	}
	r = 0
	goto g
c:
	n = s - l0
	goto B
b:
	an = l + -5
	ao = l + -4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = 4
	aq = an + ap
	K = ao + ap
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	as = -2139062144
	if (16843008-ar|ar)&as == as {
		an = aq
		ao = K
		goto G
	}
	at = aq
	L = K
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 1
	av = at + au
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bk != 0 {
		at = av
		L = L + au
		goto H
	}
	s = av
	goto c
A:
	y = l0 + 1
	if y&3 == 0 {
		l = y
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bh == 0 {
		s = y
		goto c
	}
	z = l0 + 2
	if z&3 == 0 {
		l = z
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bi == 0 {
		s = z
		goto c
	}
	am = 3
	A = l0 + am
	if A&am == 0 {
		l = A
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bj == 0 {
		s = A
		goto c
	}
	J = l0 + 4
	if J&3 != 0 {
		s = J
		goto c
	}
	l = J
	goto b
I:
	if V == 0 {
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	r = bE
	goto g
D:
	o = l0 - t
	switch ax {
	default:
		T = e
	case 1:
		goto J
	case 2:
		aC = e
		S = o
		goto m
	case 3:
		goto K
	case 4:
		aA = e
		Q = o
		goto n
	case 5:
		goto L
	case 6:
		ay = e
		O = o
		goto o
	case 7:
		goto M
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aG = aF + (bA|T)<<2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH != -1 {
		goto P
	}
	V = 0
Q:
	goto I
p:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	T = aD*33 + bz
	goto N
m:
	by = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aD = aC*33 + by
	aE = S + 1
	goto p
q:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aC = aB*33 + bx
	S = R + 1
	goto m
n:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aB = aA*33 + bw
	R = Q + 1
	goto q
r:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aA = az*33 + bv
	Q = P + 1
	goto n
o:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	az = ay*33 + bu
	P = O + 1
	goto r
M:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ay = e*33 + bt
	O = l0 - t + 1
	goto o
J:
	aD = e
	aE = o
	goto p
K:
	aB = e
	R = o
	goto q
L:
	az = e
	P = o
	goto r
P:
	B = aF + aH
	bB = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bB != T|-2147483648 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if U == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bC != n {
		goto h
	}
	m.StepsLeft = b - 1
	bD = Fn7207(m, U+16, l0, n)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		V = B
		goto Q
	}
h:
	aG = B + 12
	goto O
F:
	m.StepsLeft = b - 1
	c = Fn5419(m, n, 1, 3)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aJ = n + 1
	if aJ == 0 {
		goto R
	}
	base.MemoryCopy(m, c, l0, aJ)
R:
	u = c + (aI - l0)
	W = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto S
	}
	bH = 42
	*(*uint16)(unsafe.Add(a, uint32(u)+1)) = uint16(bH)
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	if c&3 == 0 {
		p = c
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bI != 0 {
		goto T
	}
	F = c - c
U:
	aV = 0
	f = 5381
	aa = aV
	w = aV
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = c + aa
	aW = F + w
	if uint32(aW) < 8 {
		goto W
	}
	k = 33
	bN = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(i+1))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(i+2))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(i+3))))
	bR = int32(*(*int8)(unsafe.Add(a, uint32(i+4))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(i+5))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(i+6))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(i+7))))
	f = (((((((f*k+bN)*k+bO)*k+bP)*k+bQ)*k+bR)*k+bS)*k+bT)*k + bU
	aa = aa + 8
	w = w + -8
	goto V
S:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	r = W
	goto g
X:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a7)
	m.StepsLeft = b - 1
	b7 = Fn7221(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b8 = Fn7208(m, c, 46, b7+1)
	a = m.M
	b = m.StepsLeft
	u = b8
	W = a7
	goto s
e:
	F = v - c
	goto U
d:
	aM = p + -5
	aN = p + -4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 4
	aP = aM + aO
	Y = aN + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	aR = -2139062144
	if (16843008-aQ|aQ)&aR == aR {
		aM = aP
		aN = Y
		goto Y
	}
	aS = aP
	Z = Y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = 1
	aU = aS + aT
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bM != 0 {
		aS = aU
		Z = Z + aT
		goto Z
	}
	v = aU
	goto e
T:
	C = c + 1
	if C&3 == 0 {
		p = C
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bJ == 0 {
		v = C
		goto e
	}
	D = c + 2
	if D&3 == 0 {
		p = D
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bK == 0 {
		v = D
		goto e
	}
	aL = 3
	E = c + aL
	if E&aL == 0 {
		p = E
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bL == 0 {
		v = E
		goto e
	}
	X = c + 4
	if X&3 != 0 {
		v = X
		goto e
	}
	p = X
	goto d
aa:
	if ai == 0 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = 0
	W = b6
	goto s
W:
	q = c - w
	switch aW {
	default:
		ag = f
	case 1:
		goto ab
	case 2:
		a1 = f
		af = q
		goto t
	case 3:
		goto ac
	case 4:
		aZ = f
		ad = q
		goto u
	case 5:
		goto ad
	case 6:
		aX = f
		ab = q
		goto v
	case 7:
		goto ae
	}
af:
	a4 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	a5 = a4 + (b2|ag)<<2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != -1 {
		goto ah
	}
	ai = 0
ai:
	goto aa
w:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	ag = a2*33 + b1
	goto af
t:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	a2 = a1*33 + b0
	a3 = af + 1
	goto w
x:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a1 = a0*33 + bZ
	af = ae + 1
	goto t
u:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	a0 = aZ*33 + bY
	ae = ad + 1
	goto x
y:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	aZ = aY*33 + bX
	ad = ac + 1
	goto u
v:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	aY = aX*33 + bW
	ac = ab + 1
	goto y
ae:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	aX = f*33 + bV
	ab = c - w + 1
	goto v
ab:
	a2 = f
	a3 = q
	goto w
ac:
	a0 = f
	ae = q
	goto x
ad:
	aY = f
	ac = q
	goto y
ah:
	G = a4 + a6
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b3 != ag|-2147483648 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ah == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if b4 != F {
		goto i
	}
	m.StepsLeft = b - 1
	b5 = Fn7207(m, ah+16, c, F)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		ai = G
		goto ai
	}
i:
	a5 = G + 12
	goto ag
l:
	m.StepsLeft = b - 1
	ce = Fn3473(m, d+32, ba)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == -1 {
		goto j
	}
	bb = 0
	m.StepsLeft = b - 1
	x = Fn721(m, 9198256, bb, bb)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3500(m, d+32, 8486430, 10, l0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if l1 == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn3497(m, d+32, 8420149, 6, l1)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
ak:
	m.StepsLeft = b - 1
	g = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 7310575183467867759
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	cl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	cm = Fn4820(m, cl, g, d+16, ak, ak)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bc&64 != 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto k
	}
	if bc&128 == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
k:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch cq {
	case 0:
		goto am
	default:
	case 2:
		goto an
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+16)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
am:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 776
	cv = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cv
	H = x
	goto f
j:
	H = 0
	goto f
aj:
	m.StepsLeft = b - 1
	Fn3498(m, d+32, 8420149, 6)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto k
an:
	m.StepsLeft = b - 1
	Fn5095(m, d+16)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	m.StepsLeft = b - 1
	Fn722(m, x)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+32)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var Z, f, L, x, g, N, n, h, y, i, O int32
	var P, Q, aa, ab, ac, ad, ae, af, ag, ah, ai, o, p, q, r, s int64
	var t, u, v, d, z, e, A, B, C, j, D, w, E, F, G, k int64
	var H, l, I, aj, ak, R, J, al, am, K, c, S, T, U, V, W int64
	var X, Y int64
	Z = m.G0
	f = Z - 640
	m.G0 = f
	P = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	Q = P + base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = Q
	if uint64(P) <= uint64(Q) {
	} else {
		aa = *(*int64)(unsafe.Add(a, uint32(l2)+72))
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = aa + 1
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	L = l0
	x = int32(uint32(l1) >> 3)
	o = ab
	p = ac
	q = ad
	r = ae
	s = af
	t = ag
	u = ah
	v = ai
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if x == 0 {
			break
		}
		g = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			N = L + g
			if g != 128 {
				c = *(*int64)(unsafe.Add(a, uint32(N)))
				S = 56
				T = 65280
				U = 40
				V = 16711680
				W = 24
				X = 4278190080
				Y = 8
				*(*int64)(unsafe.Add(a, uint32(f+g))) = c<<(uint(S)%64) | c&T<<(uint(U)%64) | (c&V<<(uint(W)%64) | c&X<<(uint(Y)%64)) | (int64(uint64(c)>>(uint(Y)%64))&X | int64(uint64(c)>>(uint(W)%64))&V | (int64(uint64(c)>>(uint(U)%64))&T | int64(uint64(c)>>(uint(S)%64))))
				g = g + 8
				continue
			}
			break
			break
		}
		n = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if n != 512 {
				i = f + n
				J = *(*int64)(unsafe.Add(a, uint32(i+112)))
				al = *(*int64)(unsafe.Add(a, uint32(i+72)))
				am = *(*int64)(unsafe.Add(a, uint32(i)))
				O = 8
				K = *(*int64)(unsafe.Add(a, uint32(i+O)))
				*(*int64)(unsafe.Add(a, uint32(i+128))) = base.I64_rotl(J, int64(45)) ^ base.I64_rotl(J, int64(3)) ^ int64(uint64(J)>>6) + al + am + (base.I64_rotl(K, int64(63)) ^ base.I64_rotl(K, int64(56)) ^ int64(uint64(K)>>7))
				n = n + O
				continue
			}
			break
			break
		}
		y = 0
		z = r
		A = v
		C = o
		D = p
		E = q
		G = s
		H = t
		I = u
		h = y
		d = z
		e = A
		B = C
		j = D
		w = E
		F = G
		k = H
		l = I
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h == 640 {
				break
			}
			aj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
			ak = *(*int64)(unsafe.Add(a, uint32(f+h)))
			R = (w^j)&d ^ j + B + (base.I64_rotl(d, int64(50)) ^ base.I64_rotl(d, int64(46)) ^ base.I64_rotl(d, int64(23))) + aj + ak
			y = h + 8
			z = R + F
			A = base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (l&k ^ e&(l^k)) + R
			C = j
			D = w
			E = d
			G = k
			H = l
			I = e
			h = y
			d = z
			e = A
			B = C
			j = D
			w = E
			F = G
			k = H
			l = I
			continue
			break
		}
		L = N
		x = x + -16
		o = B + o
		p = j + p
		q = w + q
		r = d + r
		s = F + s
		t = k + t
		u = l + u
		v = e + v
		continue
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	m.G0 = f + 640
	m.StepsLeft = b
	return
}
func Fn1770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, t, u, v, k, F, w, x, y, l, G, n, o, H, aa int32
	var d, ab, I, ac, z, ad, ae, af, p, ag, q, ah, J, r, ai, A int32
	var f, K, L, N, O, B, P, Q, R, C, S, T, aj, h, g, i int32
	var ak, U, V, al, e, am, an, ao, ap, aq, ar, as, at, W, au, av int32
	var aw, ax, ay, az, aA, aB, aC, j, aD, D, aE, X, aF, aG, aH, aI int32
	var Y, aJ, s, aK, aL, aM, aN, aO, aP, aQ, E int32
	var aR int64
	_ = aO
	Z = m.G0
	c = Z - 80
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, _consts[77]))
	if u == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k == 0 {
		n = v
		o = k
		goto d
	}
	if k != v&255 {
		n = v
		o = k
		goto d
	}
	F = 1
	w = l1 + F
	x = u + F
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if l == 0 {
		n = y
		o = l
		goto d
	}
	G = 1
	if l == y&255 {
		w = w + G
		x = x + G
		goto j
	}
	n = y
	o = l
d:
	if o-n&255 != 0 {
		goto e
	}
	H = 0
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8501937, H)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	E = H
f:
	m.G0 = c + 80
	m.StepsLeft = b
	return E
e:
	*(*int32)(unsafe.Add(a, _consts[77])) = l1
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	z = d + 8
	m.StepsLeft = b - 1
	Fn1767(m, t, l5, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae == 0 {
		goto g
	}
	if l1&3 == 0 {
		f = l1
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if af != 0 {
		goto k
	}
	g = l1 - l1
l:
	m.StepsLeft = b - 1
	i = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	U = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	V = i + 16
	if g == U {
		goto m
	}
	base.MemoryCopy(m, V, l1, g)
m:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(V+g))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(an)
	aR = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aR
	ao = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	aq = Fn4820(m, ap, e, c+64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if as&64 != 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	W = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if aq != -1 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 16
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8501966, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
o:
	m.StepsLeft = b - 1
	Fn5095(m, z)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	m.StepsLeft = b - 1
	aO = Fn4841(m, aN)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		E = 0
		goto f
	}
a:
	m.StepsLeft = b
	return 0
c:
	g = h - l1
	goto l
b:
	K = f + -5
	L = f + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	B = L + N
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = B
		goto p
	}
	R = O
	C = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aj != 0 {
		R = T
		C = C + S
		goto q
	}
	h = T
	goto c
k:
	p = l1 + 1
	if p&3 == 0 {
		f = p
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ag == 0 {
		h = p
		goto c
	}
	q = l1 + 2
	if q&3 == 0 {
		f = q
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ah == 0 {
		h = q
		goto c
	}
	J = 3
	r = l1 + J
	if r&J == 0 {
		f = r
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ai == 0 {
		h = r
		goto c
	}
	A = l1 + 4
	if A&3 != 0 {
		h = A
		goto c
	}
	f = A
	goto b
n:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aA == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn5140(m, c+64)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	j = Fn2922(m, 9205616, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aE
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = D
	if X&65280 == 0 {
		s = j
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
	s = j
i:
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	if s != 0 {
		E = s
		goto f
	}
	goto o
r:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Y = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI + Y
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8507157, c+Y)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = 0
	goto i
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, c, B, C, aj, ak, D, al, am, an, ao, ap, n, aq, o, ar int32
	var E, p, as, t, e, F, G, H, I, u, J, K, L, v, N, O int32
	var at, i, f, j, au, P, Q, av, R, aw, ax, ay, az, aA, aB, q int32
	var aC, r, aD, S, s, aE, w, g, T, U, V, W, x, X, Y, Z int32
	var y, aa, ab, aF, k, h, l, aG, ac, ad, aH, d, aI, aJ, aK, aL int32
	var aM, aN, aO, ae, aP, aQ, aR, aS, aT, aU, af, ag, aV, ah, z, aW int32
	var A int32
	var aX, aY int64
	ai = m.G0
	c = ai - 112
	m.G0 = c
	if 6 < uint32(l2) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(1) << (uint(l2) % 32)
	if C&104 != 0 {
		goto k
	}
	if C&20 != 0 {
		goto l
	}
	if l2 != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	aj = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aj
	if l3 == 0 {
		goto f
	}
	D = c + 80
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	Fn3485(m, D, 0, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn3485(m, D, 1, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn1767(m, B, l4, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if az != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	A = 0
h:
	m.G0 = c + 112
	m.StepsLeft = b
	return A
k:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ax
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	R = 0
	m.StepsLeft = b - 1
	Fn6840(m, R, 2, 8516287, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = R
	goto h
l:
	if l3&3 == 0 {
		e = l3
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ap != 0 {
		goto n
	}
	f = l3 - l3
o:
	m.StepsLeft = b - 1
	j = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	P = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	Q = j + 16
	if f == P {
		goto p
	}
	base.MemoryCopy(m, Q, l3, f)
p:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+f))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	goto f
a:
	m.StepsLeft = b
	return 0
c:
	f = i - l3
	goto o
b:
	F = e + -5
	G = e + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto q
	}
	L = I
	v = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	O = L + N
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if at != 0 {
		L = O
		v = v + N
		goto r
	}
	i = O
	goto c
n:
	n = l3 + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aq == 0 {
		i = n
		goto c
	}
	o = l3 + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ar == 0 {
		i = o
		goto c
	}
	E = 3
	p = l3 + E
	if p&E == 0 {
		e = p
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if as == 0 {
		i = p
		goto c
	}
	t = l3 + 4
	if t&3 != 0 {
		i = t
		goto c
	}
	e = t
	goto b
m:
	if l1&3 == 0 {
		g = l1
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aB != 0 {
		goto s
	}
	h = l1 - l1
t:
	m.StepsLeft = b - 1
	l = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ad = l + 16
	if h == ac {
		goto u
	}
	base.MemoryCopy(m, ad, l1, h)
u:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+h))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	d = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(aJ)
	aX = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(d)+23)) = aY
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aL = Fn4820(m, aK, d, c+96, 3, c+48)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aL != -1 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	af = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU + af
	ag = 0
	m.StepsLeft = b - 1
	Fn6840(m, ag, 2, 8568773, c+af)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	z = ag
j:
	m.StepsLeft = b - 1
	Fn5095(m, c+96)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	A = z
	goto h
e:
	h = k - l1
	goto t
d:
	T = g + -5
	U = g + -4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	x = U + V
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = x
		goto w
	}
	Z = W
	y = x
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aF != 0 {
		Z = ab
		y = y + aa
		goto x
	}
	k = ab
	goto e
s:
	q = l1 + 1
	if q&3 == 0 {
		g = q
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aC == 0 {
		k = q
		goto e
	}
	r = l1 + 2
	if r&3 == 0 {
		g = r
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD == 0 {
		k = r
		goto e
	}
	S = 3
	s = l1 + S
	if s&S == 0 {
		g = s
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aE == 0 {
		k = s
		goto e
	}
	w = l1 + 4
	if w&3 != 0 {
		k = w
		goto e
	}
	g = w
	goto d
v:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if ah&254 != 2 {
		z = 0
		goto j
	}
	z = base.B2i32(ah == 3)
	goto j
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, A, B, C, D, E, f, c, F, G, r, H, I, J, s int32
	var K, L, N, O, P, k, Q, R, S, T, U, V, i, W, X, t int32
	var Y, u, Z, aa, ab, v, ac, ad, ae, w, j, g, l, af, d, ag int32
	var ah, n, ai, aj, ak, o, x, al, am, y, an, ao, ap, p, aq, ar int32
	var h int32
	var as, at, au, z int64
	q = 2
	if l0 == 0 {
		h = q
		goto b
	}
	if l1 == 0 {
		h = q
		goto b
	}
	if l2 != 0 {
		goto e
	}
	c = 10433448
f:
	if l0 == 0 {
		goto g
	}
	base.MemoryFill(m, l0, int32(0), int32(84))
g:
	m.StepsLeft = b - 1
	F = Fn1841(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		h = 3
		goto b
	}
	r = 8
	m.StepsLeft = b - 1
	H = Fn1841(m, l0+r, l1+r, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1926(m, l0, 1, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
b:
	m.StepsLeft = b
	return h
e:
	e = 0
	if l2 == e {
		f = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if A == 0 {
		f = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B == 0 {
		f = e
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		f = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if D == 0 {
		f = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = base.B2i32(E != 0)
c:
	if f != 1 {
		h = 10
		goto b
	}
	c = l2
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	s = 16
	m.StepsLeft = b - 1
	K = Fn1841(m, l0+s, l1+s, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1926(m, l0, 3, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if O != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if U != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Y == 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
o:
	v = 40
	m.StepsLeft = b - 1
	ac = Fn1841(m, l0+v, l1+v, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1926(m, l0, 7, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	k = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, 4)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	if k != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1926(m, l0, 7, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
q:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, 16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	if i != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1926(m, l0, 7, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	as = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(i))) = at
	goto m
n:
	u = 32
	m.StepsLeft = b - 1
	Z = Fn1841(m, l0+u, l1+u, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1926(m, l0, 7, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if w != 0 {
		goto s
	}
	o = 71
t:
	x = 56
	m.StepsLeft = b - 1
	al = Fn1841(m, l0+x, l1+x, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		p = o
		goto d
	}
	y = 64
	m.StepsLeft = b - 1
	an = Fn1841(m, l0+y, l1+y, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1926(m, l0, o|16, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ar
	h = 0
	goto b
d:
	m.StepsLeft = b - 1
	Fn1926(m, l0, p, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b
	return 3
s:
	j = w
	g = 71
	l = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		o = g
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	d = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, 16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d == 0 {
		p = g
		goto d
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = z
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ah != 0 {
		n = g
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	n = g | 8
w:
	m.StepsLeft = b - 1
	ai = Fn1841(m, d, j, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		p = n
		goto d
	}
	if l == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
x:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	j = ak
	g = n
	l = d
	goto v
}
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var ai, b, t, H, I, aj, j, k, l, J, ak, K, al, u, L, N int32
	var e, n, v, o, p, f, g, q, w, x, O, r, P, Q, R, S int32
	var h, y, am, s, T, z, U, V, W, X, A, Y, an, B, ao, i int32
	var C, ap, aq, D, ar, Z, as, at, aa, ab, ac, E, ad, F, ae, af int32
	var ag, au, av, d, ah, aw, ax, G int32
	_ = aw
	ai = m.G0
	b = ai - 16400
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[82]))) = b + 16384
	*(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[83]))) = b
	t = l1 << 2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 0 {
		goto f
	}
	j = l0
g:
	k = b
	l = l0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j) <= uint32(l) {
		goto i
	}
	J = *(*int32)(unsafe.Add(c, uint32(l)))
	if uint32(J) <= 127 {
		goto j
	}
	d = 12
a:
	ah = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[83])))
	if b == ah {
		G = d
		goto c
	}
	m.StepsLeft = a - 1
	aw = Fn1961(m, ah)
	c = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	G = d
c:
	m.G0 = b + 16400
	m.StepsLeft = a
	return G
k:
	j = I
	goto g
f:
	H = t + -4
	I = H + l0
	aj = *(*int32)(unsafe.Add(c, uint32(I)))
	if aj != 45 {
		t = H
		goto e
	}
	goto k
d:
	G = 2
	goto c
i:
	if j == l0 {
		goto l
	}
	N = j + 4
m:
	e = k
	n = (N - l0) >> 2
	v = 128
	o = 72
	p = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(n) {
		goto o
	}
	f = 36
	g = 1
	q = n
	w = l0 + n<<2
	x = p
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 12
	if l1 == q {
		d = O
		goto a
	}
	r = *(*int32)(unsafe.Add(c, uint32(w)))
	if 9 < uint32(r+-48) {
		goto q
	}
	h = r + -22
r:
	if 35 < uint32(h) {
		d = O
		goto a
	}
	y = 13
	am = base.I32_div_u_s(x^-1, g)
	if uint32(am) < uint32(h) {
		d = y
		goto a
	}
	s = h*g + x
	if uint32(f) < uint32(o+26) {
		goto s
	}
	T = 26
t:
	if uint32(o) < uint32(f) {
		goto u
	}
	z = 1
v:
	if uint32(h) < uint32(z) {
		goto w
	}
	U = 36 - z
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(U)*base.I64_extend_i32_u(g))>>32)) != 0 {
		d = y
		goto a
	}
	f = f + 36
	g = U * g
	q = q + 1
	w = w + 4
	x = s
	goto p
j:
	ak = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[82])))
	if uint32(k) < uint32(ak) {
		u = k
		goto x
	}
	m.StepsLeft = a - 1
	K = Fn2224(m, b+16396, b+16392, b)
	c = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if K == 0 {
		goto d
	}
	u = K
x:
	L = 4
	*(*int32)(unsafe.Add(c, uint32(u))) = J
	k = u + L
	l = l + L
	goto h
b:
	m.StepsLeft = a
	return 0
l:
	N = l0
	goto m
o:
	ag = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[83])))
	m.StepsLeft = a - 1
	au = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, ag, (e-ag)>>2, l3)
	c = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	d = au
	goto a
w:
	V = s - p
	W = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[83])))
	X = (e - W) >> 2
	A = X + 1
	Y = 0
	if base.B2i32(p == Y) == Y {
		goto y
	}
	an = base.I32_div_u_s(V, int32(700))
	B = an
z:
	ao = base.I32_div_u_s(B, A)
	i = ao + B
	C = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) < 456 {
		goto B
	}
	ap = base.I32_div_u_s(i, int32(35))
	i = ap
	C = C + 36
	goto A
q:
	P = r + -65
	if uint32(P) < 26 {
		S = P
		goto C
	}
	Q = r + -97
	if uint32(Q) < 26 {
		goto D
	}
	R = 36
E:
	S = R
C:
	h = S
	goto r
D:
	R = Q
	goto E
s:
	T = 0 - o + f
	goto t
u:
	z = T
	goto v
F:
	D = base.I32_div_u_s(s, A)
	if uint32(v^-1) < uint32(D) {
		d = y
		goto a
	}
	ar = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[82])))
	if uint32(e) < uint32(ar) {
		aa = e
		ab = W
		goto G
	}
	m.StepsLeft = a - 1
	Z = Fn2224(m, b+16396, b+16392, b)
	c = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if Z == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(c, uint32(b)+uint32(_consts[83])))
	aa = Z
	ab = at
G:
	ac = D + v
	E = s - D*A
	ad = 2
	F = ab + E<<(uint(ad)%32)
	ae = (X - E) << (uint(ad) % 32)
	if ae == 0 {
		goto H
	}
	base.MemoryCopy(m, F+4, F, ae)
H:
	af = 1
	*(*int32)(unsafe.Add(c, uint32(F))) = ac
	e = aa + 4
	n = q + af
	v = ac
	o = C + aq
	p = E + af
	goto n
y:
	B = int32(uint32(V) >> 1)
	goto z
B:
	aq = base.I32_div_u_s(i*36&65532, (i+38)&65535)
	goto F
}
func Fn2392(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, c, E, at, F, au, s, av, G, H, I, J, aw, d, K, ax int32
	var ay, az, aA, aB, aC, L, aD, aE, e, aF, aG, aH, N, aI, aJ, n int32
	var aK, aL, aM, O, aN, P, aO, Q, R, o, aP, aQ, j, aR, aS, aT int32
	var S, aU, aV, t, aW, aX, aY, T, aZ, a0, u, v, U, g, f, k int32
	var V, h, a1, a2, a3, a4, a5, a6, a7, a8, i, a9, W, w, ba, X int32
	var x, bb, Y, y, bc, Z, z, bd, aa, A, be, ab, ac, bf, B, ad int32
	var bg, ae, af, p, bh, C, bi, bj, q, bk, bl, bm, ag, ah, bn, bo int32
	var ai, bp, aj, bq, br, ak, bs, bt, bu, al, bv, bw, D, bx, by, bz int32
	var am, bA, an, bB, ao, ap, r, bC, bD, l, bE, bF, bG, aq, bH, bI int32
	var bJ, bK, bL, bM, ar, bN, bO int32
	_, _, _, _, _, _, _, _ = aD, aI, aU, aZ, bn, bv, bH, bN
	as = m.G0
	c = as - 144
	m.G0 = c
	E = 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at == E {
		goto o
	}
	F = 1
	m.StepsLeft = b - 1
	Fn3420(m, F, F)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = 0
	G = s
	H = E
	I = s
	J = s
p:
	m.StepsLeft = b - 1
	Fn3421(m, H, G, 0, J, I)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return
q:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = d + -4
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = az + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8429888, c+128)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aC + 16
	L = 0
	m.StepsLeft = b - 1
	aD = Fn3405(m, L, L, 8408612, c+112)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if av == 7 {
		goto q
	}
	G = 1
	H = 9
	I = l0 + 48
	J = 6
	goto p
a:
	m.StepsLeft = b
	return
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aF == 2 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aH + 16
	N = 0
	m.StepsLeft = b - 1
	aI = Fn3405(m, N, N, 8408612, c+96)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
s:
	n = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK&4 == n {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aL) <= uint32(n) {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = aM + 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aN != 0 {
		j = O
		goto e
	}
d:
	j = 0
e:
	if j == 0 {
		goto u
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aR == 7 {
		goto v
	}
u:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 16
	S = 0
	m.StepsLeft = b - 1
	aU = Fn3405(m, S, S, 8408612, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
v:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aW == 1 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aY + 16
	T = 0
	m.StepsLeft = b - 1
	aZ = Fn3405(m, T, T, 8408612, c+80)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
t:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = P + (aO|n)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto d
	}
	o = P + R
	aP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aP != n {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aQ == 0 {
		j = o
		goto e
	}
y:
	Q = o + 12
	goto x
w:
	u = 8467930
	v = 3
	U = 0
	g = 5381
	f = U
	k = U
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = v + k
	if uint32(V) < 8 {
		goto A
	}
	h = 33
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))))
	g = (((((((g*h+a1)*h+a2)*h+a3)*h+a4)*h+a5)*h+a6)*h+a7)*h + a8
	f = f + 8
	k = k + -8
	goto z
B:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = 0
	bq = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	m.StepsLeft = b - 1
	ak = m.T0[br].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ai+16, bp, aj, aj, 1)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	if ak != 0 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bu + 16
	al = 0
	m.StepsLeft = b - 1
	bv = Fn3405(m, al, al, 8408612, c+32)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
f:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ag = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm + ag
	ah = 0
	m.StepsLeft = b - 1
	bn = Fn3405(m, ah, ah, 8408612, c+ag)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
D:
	if q == 0 {
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bk == 6 {
		goto B
	}
	goto f
A:
	i = u - k
	switch V {
	default:
		B = g
	case 1:
		goto E
	case 2:
		aa = g
		A = i
		goto g
	case 3:
		goto F
	case 4:
		Y = g
		y = i
		goto h
	case 5:
		goto G
	case 6:
		W = g
		w = i
		goto i
	case 7:
		goto H
	}
I:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ae = ad + (bg|B)<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af != -1 {
		goto K
	}
	q = 0
L:
	goto D
j:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	B = ab*33 + bf
	goto I
g:
	be = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ab = aa*33 + be
	ac = A + 1
	goto j
k:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	aa = Z*33 + bd
	A = z + 1
	goto g
h:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	Z = Y*33 + bc
	z = y + 1
	goto k
l:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Y = X*33 + bb
	y = x + 1
	goto h
i:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	X = W*33 + ba
	x = w + 1
	goto l
H:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	W = g*33 + a9
	w = u - k + 1
	goto i
E:
	ab = g
	ac = i
	goto j
F:
	Z = g
	z = i
	goto k
G:
	X = g
	x = i
	goto l
K:
	p = ad + af
	bh = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bh != B|-2147483648 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bi != v {
		goto c
	}
	m.StepsLeft = b - 1
	bj = Fn7207(m, C+16, u, v)
	a = m.M
	b = m.StepsLeft
	if bj == 0 {
		q = p
		goto L
	}
c:
	ae = p + 12
	goto J
C:
	D = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bx&4 == 0 {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(by) <= uint32(D) {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = bz + 16
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bA != 0 {
		l = am
		goto n
	}
m:
	l = 0
n:
	if l == 0 {
		goto N
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bE == 7 {
		goto O
	}
N:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bG + 16
	aq = 0
	m.StepsLeft = b - 1
	bH = Fn3405(m, aq, aq, 8408612, c+48)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+24))
	if bK == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bM + 16
	ar = 0
	m.StepsLeft = b - 1
	bN = Fn3405(m, ar, ar, 8408612, c+64)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
M:
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = an + (bB|D)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto m
	}
	r = an + ap
	bC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bC != D {
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bD == 0 {
		l = r
		goto n
	}
Q:
	ao = r + 12
	goto P
}
func Fn2436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, aT, c, C, ab, ac, aU, p, aV, q, D, E, ad, aW, F, aX int32
	var ae, af, ag, aY, G, ah, aZ, ai, a0, r, a1, s, a2, aj, t, a3 int32
	var H, i, ak, al, am, an, I, ao, ap, aq, J, ar, as, a4, l, at int32
	var f, a5, e, a6, u, a7, v, a8, au, w, a9, K, j, av, aw, ax int32
	var ay, L, az, aA, aB, N, aC, aD, ba, n, aE, g, bb, x, y, O int32
	var bc, aF, P, Q, R, aG, aH, aI, aJ, aK, S, z, A, T, bd, aL int32
	var U, V, W, aM, aN, aO, aP, aQ, X, Y, Z, be, bf, k, h, bg int32
	var bh, aR, aS, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, d, bz, bA, aa, bB, bC, o int32
	_, _, _, _ = bk, bq, bx, bB
	B = 0
	aT = m.G0
	c = aT - 608
	m.G0 = c
	if l4 == B {
		p = B
		goto h
	}
	m.StepsLeft = a - 1
	C = Fn2975(m, l4, 8446972, 8415514)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		p = B
		goto h
	}
	ab = 0
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(C)+8)))
	if ac == 1 {
		p = ab
		goto h
	}
	if ac != 6 {
		q = ab
		goto o
	}
	aU = *(*int32)(unsafe.Add(b, uint32(C)))
	p = aU
h:
	m.StepsLeft = a - 1
	aV = Fn2344(m, p)
	b = m.M
	a = m.StepsLeft
	q = aV
o:
	if q != 0 {
		goto p
	}
	D = 0
	E = *(*int32)(unsafe.Add(b, _consts[92]))
	if E == D {
		G = D
		goto j
	}
	ad = *(*int32)(unsafe.Add(b, uint32(E)+12))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if aW == 1 {
		ag = ad
		goto k
	}
	m.StepsLeft = a - 1
	F = Fn4802(m, E)
	b = m.M
	a = m.StepsLeft
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	switch aX + -1 {
	case 0:
		ag = F
		goto k
	case 1:
		goto q
	default:
		G = D
	}
j:
	ah = G
r:
	*(*int32)(unsafe.Add(b, uint32(c))) = ah
	m.StepsLeft = a - 1
	Fn5355(m, 8451344, c)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	o = 0
g:
	m.G0 = c + 608
	m.StepsLeft = a
	return o
p:
	ai = 0
	if l1&3 == ai {
		i = l1
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if a0 != 0 {
		goto s
	}
	at = l1 - l1
t:
	m.StepsLeft = a - 1
	f = Fn2347(m, q, l1, at, 0, 1)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if f == 0 {
		o = ai
		goto g
	}
	e = 0
	if l2&3 == e {
		j = l2
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if a6 != 0 {
		goto u
	}
	aE = l2 - l2
v:
	m.StepsLeft = a - 1
	g = Fn2347(m, q, l2, aE, 0, 1)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if x == 0 {
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)))
	if y == 0 {
		d = e
		goto b
	}
	if x == y {
		goto w
	}
	O = *(*int32)(unsafe.Add(b, uint32(x)+12))
	bc = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if O != bc {
		d = e
		goto b
	}
	aF = 16
	P = 0
	if O == P {
		S = P
		goto l
	}
	Q = x + aF
	R = y + aF
	aG = O
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aH != aI {
		goto y
	}
	aJ = 1
	aK = aG + -1
	if aK != 0 {
		Q = Q + aJ
		R = R + aJ
		aG = aK
		goto x
	}
	S = P
l:
	if S != 0 {
		d = e
		goto b
	}
w:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if z == 0 {
		d = e
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if A == 0 {
		d = e
		goto b
	}
	if z == A {
		goto z
	}
	T = *(*int32)(unsafe.Add(b, uint32(z)+12))
	bd = *(*int32)(unsafe.Add(b, uint32(A)+12))
	if T != bd {
		d = e
		goto b
	}
	aL = 16
	U = 0
	if T == U {
		X = U
		goto m
	}
	V = z + aL
	W = A + aL
	aM = T
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aN != aO {
		goto B
	}
	aP = 1
	aQ = aM + -1
	if aQ != 0 {
		V = V + aP
		W = W + aP
		aM = aQ
		goto A
	}
	X = U
m:
	if X != 0 {
		d = e
		goto b
	}
z:
	Y = *(*int32)(unsafe.Add(b, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if Y == Z {
		goto n
	}
	if Z*Y == 0 {
		goto n
	}
	if Z+Y != 21 {
		d = e
		goto b
	}
n:
	be = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if be == 0 {
		d = e
		goto b
	}
	bf = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if bf == 0 {
		d = e
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	h = Fn2428(m, l0, l1, k, l4, k, k, k, k)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if h != 0 {
		goto C
	}
	if l3&8 == 0 {
		d = k
		goto b
	}
	bh = *(*int32)(unsafe.Add(b, uint32(f)+12))
	aR = 16
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = bh + aR
	aS = 0
	m.StepsLeft = a - 1
	Fn6840(m, aS, 2, 8430553, c+aR)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = aS
b:
	m.StepsLeft = a - 1
	Fn2348(m, f)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if g == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn2348(m, g)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
D:
	aa = 0
	if d == aa {
		o = aa
		goto g
	}
	m.StepsLeft = a - 1
	bB = Fn2924(m, d, 3)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	o = aa
	goto g
k:
	aY = *(*int32)(unsafe.Add(b, uint32(ag)+8))
	G = aY + 16
	goto j
q:
	ae = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if ae != 0 {
		goto E
	}
	af = 8456567
F:
	ah = af
	goto r
E:
	af = ae + 16
	goto F
a:
	m.StepsLeft = a
	return 0
e:
	at = l - l1
	goto t
c:
	ak = i + -5
	al = i + -4
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 4
	an = ak + am
	I = al + am
	ao = *(*int32)(unsafe.Add(b, uint32(I)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = I
		goto G
	}
	aq = an
	J = I
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 1
	as = aq + ar
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if a4 != 0 {
		aq = as
		J = J + ar
		goto H
	}
	l = as
	goto e
s:
	r = l1 + 1
	if r&3 == 0 {
		i = r
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if a1 == 0 {
		l = r
		goto e
	}
	s = l1 + 2
	if s&3 == 0 {
		i = s
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if a2 == 0 {
		l = s
		goto e
	}
	aj = 3
	t = l1 + aj
	if t&aj == 0 {
		i = t
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if a3 == 0 {
		l = t
		goto e
	}
	H = l1 + 4
	if H&3 != 0 {
		l = H
		goto e
	}
	i = H
	goto c
f:
	aE = n - l2
	goto v
d:
	av = j + -5
	aw = j + -4
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = 4
	ay = av + ax
	L = aw + ax
	az = *(*int32)(unsafe.Add(b, uint32(L)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = L
		goto I
	}
	aB = ay
	N = L
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 1
	aD = aB + aC
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ba != 0 {
		aB = aD
		N = N + aC
		goto J
	}
	n = aD
	goto f
u:
	u = l2 + 1
	if u&3 == 0 {
		j = u
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if a7 == 0 {
		n = u
		goto f
	}
	v = l2 + 2
	if v&3 == 0 {
		j = v
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if a8 == 0 {
		n = v
		goto f
	}
	au = 3
	w = l2 + au
	if w&au == 0 {
		j = w
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a9 == 0 {
		n = w
		goto f
	}
	K = l2 + 4
	if K&3 != 0 {
		n = K
		goto f
	}
	j = K
	goto d
y:
	S = aH - aI
	goto l
B:
	X = aN - aO
	goto m
C:
	bj = *(*int32)(unsafe.Add(b, uint32(f)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = bj + 16
	m.StepsLeft = a - 1
	bk = Fn2942(m, h, 8581023, c+80)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bm = Fn2429(m, h, c+96)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if 4294967195 < uint32(bm+-400) {
		goto K
	}
	if l3&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = c + 96
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8434347, c+32)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
i:
	d = h
	goto b
K:
	bp = *(*int32)(unsafe.Add(b, uint32(g)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = bp + 16
	m.StepsLeft = a - 1
	bq = Fn2942(m, h, 8581043, c+64)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bs = Fn2429(m, h, c+96)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if 4294967195 < uint32(bs+-300) {
		goto L
	}
	if l3&8 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = c + 96
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8434347, c+48)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto i
L:
	m.StepsLeft = a - 1
	Fn2348(m, f)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2348(m, g)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bx = Fn2924(m, h, 3)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	o = 1
	goto g
}
func Fn2574(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, F, s, d, G, t, o, g, i, c, f, u, p, h, H, I int32
	var J, v, e, K, w, L, N, x, y, O, P, q, z, Q, j, R int32
	var S, k, T, U, l, V, A, B, W, X, n, C, Y, Z, aa, D int32
	var E int32
	r = 3
	F = base.I32_div_u_s(l1*r, int32(66))
	s = l1 + F + 1
	m.StepsLeft = b - 1
	d = Fn5419(m, r, s, 24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s * 3
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	g = l0
	i = l1
	c = o
	f = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto k
	}
	u = i + -1
	p = g + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if h != 13 {
		goto c
	}
	if u == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H&255 != 10 {
		goto c
	}
	I = 13
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(J)
	v = 2
	g = g + v
	i = i + -2
	c = c + v
	f = 0
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	g = p
	i = u
	c = D
	f = E
	goto e
g:
	Y = 61
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(aa)
	D = n + 3
	E = C
	goto f
h:
	n = c
	C = w
	goto g
k:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Q)
	j = c - o
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R&64 != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S != 1 {
		goto i
	}
	m.StepsLeft = b - 1
	k = Fn5417(m, d, j&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U & -513
	m.StepsLeft = b
	return k
c:
	e = base.I32_extend8_s(h)
	if e == 127 {
		goto a
	}
	if base.B2i32(uint32(h) < 32)|base.B2i32(h == 127) != 0 {
		goto a
	}
	if e < 0 {
		goto a
	}
	if e == 61 {
		goto a
	}
	if e != 32 {
		goto j
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != 13 {
		goto j
	}
a:
	w = f + 3
	if uint32(w) < 76 {
		goto l
	}
	if -1 < e {
		goto d
	}
l:
	if 4294967219 < uint32(f+-70) {
		goto m
	}
	if e < -32 {
		goto d
	}
m:
	if 4294967219 < uint32(f+-67) {
		goto n
	}
	if e&240 == 224 {
		goto d
	}
n:
	if 4294967219 < uint32(f+-64) {
		goto h
	}
	if 4 < uint32((e+16)&255) {
		goto h
	}
d:
	L = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(L)
	N = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(N)
	x = 3
	n = c + x
	C = x
	goto g
j:
	y = f + 1
	if uint32(y) < 76 {
		q = c
		z = y
		goto o
	}
	O = 10
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(O)
	P = 3389
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(P)
	q = c + 3
	z = 1
o:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(e)
	D = q + 1
	E = z
	goto f
i:
	m.StepsLeft = b - 1
	l = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	B = j + 1
	if B == A {
		goto p
	}
	base.MemoryCopy(m, l+16, o, B)
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + -1
q:
	m.StepsLeft = b
	return l
}
func Fn2584(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, N, c, j, O, v, w, P, k, Q, R, S, T, U, x, y int32
	var z, A, l, V, W, X, B, Y, Z, C, n, aa, ab, D, ac, ad int32
	var E, F, h, ae, af, ag, ah, e, i, o, ai, d, aj, p, G, ak int32
	var al, q, am, H, f, an, ao, ap, aq, I, ar, J, as, at, K, L int32
	var r, s, t, u, au int32
	_, _ = af, ao
	g = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(j+-5) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	r = 1
	s = g
	t = v
	u = v
e:
	m.StepsLeft = b - 1
	Fn3421(m, r, u, 0, s, t)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	w = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 9 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	R = *(*int32)(unsafe.Add(a, _consts[94]))
	if Q == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = *(*int32)(unsafe.Add(a, _consts[95]))
	if S == T {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if x != 0 {
		goto j
	}
	y = 14
k:
	z = 1
	if x != 0 {
		goto l
	}
	A = 9
m:
	r = A
	s = y
	t = w
	u = z
	goto e
a:
	m.StepsLeft = b
	return
f:
	l = l0 + 64
	V = *(*int32)(unsafe.Add(a, uint32(k)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W != 4 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
o:
	C = 0
	if j == 2 {
		e = C
		i = C
		goto c
	}
	n = l0 + 80
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aa != 4 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
q:
	E = 0
	if j != 4 {
		e = E
		i = E
		goto c
	}
	F = l0 + 96
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ae == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	af = Fn3544(m, h)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = F
	i = c + 12
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < o {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
j:
	y = 0
	goto k
l:
	A = z
	goto m
g:
	r = 9
	s = 0
	t = K
	u = L
	goto e
n:
	B = 2
	m.StepsLeft = b - 1
	Y = Fn3446(m, l, c+8, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		K = l
		L = B
		goto g
	}
	goto o
p:
	D = 3
	m.StepsLeft = b - 1
	ac = Fn3446(m, n, c+4, D)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		K = n
		L = D
		goto g
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn5096(m, h+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	e = F
	i = c + 12
	goto c
s:
	m.StepsLeft = b - 1
	d = Fn5415(m, o&2147483640+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	G = d + 16
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	q = Fn706(m, V, G, ak, al, p, p, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if q < 0 {
		goto t
	}
	if e == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if an == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	ao = Fn3548(m, f, H)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(G+q))) = uint8(as)
	goto b
t:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	m.StepsLeft = b - 1
	Fn5096(m, f+8)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	ar = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ar&64 != 0 {
		goto v
	}
	J = 262
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	goto d
v:
	J = 6
	goto w
}
func Fn2706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, c, d, ac, ad, G, ae, H, af, ag, I, ah, ai, aj, ak int32
	var J, e, al, am, K, an, ao, L, ap, aq, N, ar, j, O, P, Q int32
	var n, f, o, p, q, as, at, R, S, T, k, l, au, av, aw, r int32
	var s, ax, t, ay, u, az, aA, v, U, aB, g, aC, aD, aE, w, h int32
	var x, V, y, aF, z, aG, W, aH, X, Y, Z, aa, aI, A, B, aJ int32
	var C, aK, D, aL, aM, E, ab, aN int32
	_ = ag
	F = l4
	i = l0 + 16
	c = l2 - (l3<<1 + l1)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
g:
	H = l1 + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	m.StepsLeft = b - 1
	Fn5447(m, i, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = base.B2i32(c == 0)
	if c == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(I)+12))
	base.MemoryCopy(m, I+ah+16, H, c)
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aj != 1 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ak != 1 {
		goto e
	}
	J = l0 + 72
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e == 0 {
		goto i
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	K = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	m.StepsLeft = b - 1
	Fn5447(m, J, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	base.MemoryCopy(m, L+ap+16, H, c)
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = c
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(N)+12))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(N+ar)+16)) = uint8(j)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if Q == j {
		k = P
		l = j
		goto b
	}
	n = O + 17
	f = P
	o = Q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o & 255
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if q != 0 {
		goto l
	}
	k = f
	l = p
b:
	m.StepsLeft = b - 1
	au = Fn7086(m, l)
	a = m.M
	b = m.StepsLeft
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	aw = Fn7086(m, av)
	a = m.M
	b = m.StepsLeft
	if l3 == 0 {
		goto m
	}
	r = l0 + 32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s != 0 {
		goto n
	}
	u = 1
o:
	m.StepsLeft = b - 1
	Fn5447(m, r, u)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	v = u
	U = aA
p:
	*(*uint8)(unsafe.Add(a, uint32(U+v+15))) = uint8(F)
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = v
m:
	g = l0 + 32
	if au-aw != 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, _consts[96]))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn2692(m, i, g, l0+48, aC, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	if l3 == 0 {
		goto r
	}
	A = l0 + 32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B != 0 {
		goto s
	}
	D = 1
t:
	m.StepsLeft = b - 1
	Fn5447(m, A, D)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	E = D
	ab = aM
u:
	*(*uint8)(unsafe.Add(a, uint32(ab+E+15))) = uint8(F)
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = E
r:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
v:
	k = S
	l = j
	goto b
l:
	if o&255 == q {
		goto w
	}
	m.StepsLeft = b - 1
	as = Fn7086(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn7086(m, q)
	a = m.M
	b = m.StepsLeft
	if as != at {
		k = f
		l = p
		goto b
	}
w:
	R = 1
	S = f + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if T != 0 {
		n = n + R
		f = S
		o = T
		goto k
	}
	goto v
n:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(t) < uint32(ay) {
		v = t
		U = s
		goto p
	}
	u = t
	goto o
q:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if h == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 0 {
		z = h
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = V + h
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(y) < uint32(aF) {
		X = y
		Y = x
		Z = V
		goto y
	}
	z = y
x:
	m.StepsLeft = b - 1
	Fn5447(m, g, z)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = z
	Y = W
	Z = aH
y:
	if h == 0 {
		goto z
	}
	aa = 16
	base.MemoryCopy(m, Y+Z+aa, w+aa, h)
z:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = X
	goto c
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = aJ + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(C) < uint32(aK) {
		E = C
		ab = B
		goto u
	}
	D = C
	goto t
}
func Fn2849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ar, bz, c, as, at, T, j, U, V, C, W, bA, bB, au, av, aw int32
	var ax, D, E, bC, bD, bE, ay, d, bF, bG, az, bH, X, aA, aB, bI int32
	var bJ, aC, bK, aD, aE, aF, aG, aH, bL, bM, bN, bO, Y, bP, bQ, Z int32
	var bR, bS, bT, bU, F, bV, G, bW, aI, H, bX, aa, k, aJ, aK, aL int32
	var aM, ab, aN, aO, aP, ac, aQ, aR, bY, r, g, l, bZ, I, b0, J int32
	var b1, K, b2, ad, n, aS, aT, aU, aV, ae, aW, aX, aY, af, aZ, a0 int32
	var b3, s, a1, L, a2, b4, t, a3, a4, u, b5, v, a5, a6, w, b6 int32
	var x, a7, a8, y, b7, a9, i, e, f, b8, N, ag, b9, ba, bb, bc int32
	var ah, ai, O, o, p, P, bd, ca, be, z, bf, aj, bg, cb, bh, bi int32
	var bj, cc, bk, A, ak, bl, al, Q, am, an, cd, bm, ce, ao, bn, bo int32
	var cf, cg, ch, bp, R, bq, ci, cj, B, br, bs, bt, ck, ap, bu, bv int32
	var cl, cm, aq, bw, S, q, cn, co, cp, cq, bx, cr, cs, by, ct, h int32
	ar = 0
	bz = m.G0
	c = bz - 4528
	m.G0 = c
	as = 8556296
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if at == 0 {
		ax = as
		goto q
	}
	T = l1 + 1
	j = as
	U = 6
	V = at
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = V & 255
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		D = j
		E = C
		goto j
	}
	if U == 0 {
		D = j
		E = C
		goto j
	}
	if V&255 == W {
		goto s
	}
	m.StepsLeft = a - 1
	bA = Fn7086(m, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bB = Fn7086(m, W)
	b = m.M
	a = m.StepsLeft
	if bA != bB {
		D = j
		E = C
		goto j
	}
s:
	au = 1
	av = j + au
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aw != 0 {
		T = T + au
		j = av
		U = U + -1
		V = aw
		goto r
	}
	ax = av
q:
	D = ax
	E = 0
j:
	m.StepsLeft = a - 1
	bC = Fn7086(m, E)
	b = m.M
	a = m.StepsLeft
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	m.StepsLeft = a - 1
	bE = Fn7086(m, bD)
	b = m.M
	a = m.StepsLeft
	if bC-bE != 0 {
		goto t
	}
	ay = 7
u:
	d = l1 + ay
	if l3&1 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	bF = Fn2813(m, d)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	if bF != 0 {
		h = ar
		goto a
	}
	az = 1
	bH = m.G0
	X = bH - 16
	m.G0 = X
	m.StepsLeft = a - 1
	aA = Fn7001(m, d, X+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	aB = -1
	if aA != aB {
		goto w
	}
	*(*int32)(unsafe.Add(b, _consts[39])) = 44
	aC = aB
x:
	m.G0 = X + 16
	if l3&8 == 0 {
		h = az
		goto a
	}
	if -1 < aC {
		h = az
		goto a
	}
	bK = 0
	aD = *(*int32)(unsafe.Add(b, _consts[39]))
	aE = *(*int32)(unsafe.Add(b, _consts[97]))
	if aE != 0 {
		aG = aE
		goto y
	}
	aF = 28034768
	*(*int32)(unsafe.Add(b, _consts[97])) = aF
	aG = aF
y:
	if 76 < uint32(aD) {
		goto z
	}
	aH = aD
A:
	bL = int32(*(*uint16)(unsafe.Add(b, uint32(aH<<1)+uint32(_consts[98]))))
	bM = *(*int32)(unsafe.Add(b, uint32(aG)+20))
	m.StepsLeft = a - 1
	bN = Fn7088(m, bL+10414028, bM)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = bN
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	h = bK
a:
	m.G0 = c + 4528
	m.StepsLeft = a
	return h
t:
	ay = ar
	goto u
v:
	Y = 0
	m.StepsLeft = a - 1
	bP = Fn2818(m, d, c+432, Y, Y, Y)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	if bP != 0 {
		goto B
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn6840(m, Z, 2, 8469524, Z)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR == 0 {
		h = Z
		goto a
	}
c:
	m.StepsLeft = a
	return 0
w:
	bI = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	bJ = Fn6987(m, aA, bI)
	b = m.M
	a = m.StepsLeft
	aC = bJ
	goto x
z:
	aH = 0
	goto A
B:
	m.StepsLeft = a - 1
	bS = Fn2813(m, c+432)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	if bS != 0 {
		h = 0
		goto a
	}
	if d&3 == 0 {
		k = d
		goto d
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bU != 0 {
		goto C
	}
	g = d - d
D:
	l = c + 432
	if l&3 == 0 {
		n = l
		goto e
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if bZ != 0 {
		goto E
	}
	a1 = l - l
F:
	L = c + 432
	a2 = 0
	if L&3 == a2 {
		goto l
	}
	if g == 0 {
		goto l
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if b4 != 47 {
		goto G
	}
	o = L
	p = g
f:
	P = o
	bd = p
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ca != 47 {
		goto I
	}
	z = P
J:
	if g != 1 {
		goto K
	}
	if z != 0 {
		B = z
		goto i
	}
K:
	bf = c + 432
	if z != 0 {
		goto L
	}
	aj = 0
M:
	bg = bf + aj
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cb = Fn7221(m, bg)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bh = Fn7208(m, bg, 47, cb+1)
	b = m.M
	a = m.StepsLeft
	if bh != 0 {
		A = bh
		goto O
	}
	bi = 0
	if aj == 1 {
		B = bi
		goto i
	}
	bj = c + 432
	m.StepsLeft = a - 1
	cc = Fn7221(m, bj)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bk = Fn7208(m, bj, 47, cc+1)
	b = m.M
	a = m.StepsLeft
	if bk == 0 {
		B = bi
		goto i
	}
	A = bk
O:
	ak = 0
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(ak)
	bl = A - (c + 432)
	if uint32(A) < uint32(bl) {
		goto P
	}
	al = bl
Q:
	Q = ak
	am = A
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if al == Q {
		bm = al
		goto S
	}
	an = am + -1
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if cd == 47 {
		goto T
	}
	bm = Q
S:
	ce = m.G0
	ao = ce - 16
	m.G0 = ao
	m.StepsLeft = a - 1
	bn = Fn7001(m, c+432, ao+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	bo = -1
	if bn != bo {
		goto U
	}
	*(*int32)(unsafe.Add(b, _consts[39])) = 44
	bp = bo
V:
	m.G0 = ao + 16
	if bp != 0 {
		goto N
	}
	R = 0
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = am + R
	ci = 47
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(ci)
	if bm == R {
		B = bq
		goto i
	}
	R = R + 1
	goto W
g:
	g = r - d
	goto D
d:
	aJ = k + -5
	aK = k + -4
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = 4
	aM = aJ + aL
	ab = aK + aL
	aN = *(*int32)(unsafe.Add(b, uint32(ab)))
	aO = -2139062144
	if (16843008-aN|aN)&aO == aO {
		aJ = aM
		aK = ab
		goto X
	}
	aP = aM
	ac = ab
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = 1
	aR = aP + aQ
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bY != 0 {
		aP = aR
		ac = ac + aQ
		goto Y
	}
	r = aR
	goto g
C:
	F = d + 1
	if F&3 == 0 {
		k = F
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bV == 0 {
		r = F
		goto g
	}
	G = d + 2
	if G&3 == 0 {
		k = G
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bW == 0 {
		r = G
		goto g
	}
	aI = 3
	H = d + aI
	if H&aI == 0 {
		k = H
		goto d
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bX == 0 {
		r = H
		goto g
	}
	aa = d + 4
	if aa&3 != 0 {
		r = aa
		goto g
	}
	k = aa
	goto d
h:
	a1 = s - l
	goto F
e:
	aS = n + -5
	aT = n + -4
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = 4
	aV = aS + aU
	ae = aT + aU
	aW = *(*int32)(unsafe.Add(b, uint32(ae)))
	aX = -2139062144
	if (16843008-aW|aW)&aX == aX {
		aS = aV
		aT = ae
		goto Z
	}
	aY = aV
	af = ae
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aZ = 1
	a0 = aY + aZ
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if b3 != 0 {
		aY = a0
		af = af + aZ
		goto aa
	}
	s = a0
	goto h
E:
	I = c + 433
	if I&3 == 0 {
		n = I
		goto e
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if b0 == 0 {
		s = I
		goto h
	}
	J = c + 434
	if J&3 == 0 {
		n = J
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if b1 == 0 {
		s = J
		goto h
	}
	K = c + 435
	if K&3 == 0 {
		n = K
		goto e
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if b2 == 0 {
		s = K
		goto h
	}
	ad = c + 436
	if ad&3 != 0 {
		s = ad
		goto h
	}
	n = ad
	goto e
k:
	z = 0
	goto J
b:
	if i == 0 {
		goto k
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if b8 == 47 {
		ai = e
		O = f
		goto m
	}
	if uint32(f) < 4 {
		ai = e
		O = f
		goto m
	}
	N = e
	ag = f
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(N)))
	ba = b9 ^ 791621423
	bb = -2139062144
	if (16843008-ba|ba)&bb != bb {
		o = N
		p = ag
		goto f
	}
	bc = N + 4
	ah = ag + -4
	if 3 < uint32(ah) {
		N = bc
		ag = ah
		goto ab
	}
	ai = bc
	O = ah
m:
	if O == 0 {
		goto k
	}
	o = ai
	p = O
	goto f
l:
	i = base.B2i32(g != a2)
	e = L
	f = g
	goto b
G:
	t = g + -1
	a3 = 0
	a4 = base.B2i32(t != a3)
	u = c + 433
	if u&3 == a3 {
		i = a4
		e = u
		f = t
		goto b
	}
	if t == 0 {
		i = a4
		e = u
		f = t
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if b5 == 47 {
		o = u
		p = t
		goto f
	}
	v = g + -2
	a5 = 0
	a6 = base.B2i32(v != a5)
	w = c + 434
	if w&3 == a5 {
		i = a6
		e = w
		f = v
		goto b
	}
	if v == 0 {
		i = a6
		e = w
		f = v
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if b6 == 47 {
		o = w
		p = v
		goto f
	}
	x = g + -3
	a7 = 0
	a8 = base.B2i32(x != a7)
	y = c + 435
	if y&3 == a7 {
		i = a8
		e = y
		f = x
		goto b
	}
	if x == 0 {
		i = a8
		e = y
		f = x
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if b7 == 47 {
		o = y
		p = x
		goto f
	}
	a9 = g + -4
	i = base.B2i32(a9 != 0)
	e = c + 436
	f = a9
	goto b
I:
	be = bd + -1
	if be != 0 {
		P = P + 1
		bd = be
		goto H
	}
	goto k
i:
	br = c + 432
	if B != 0 {
		goto ac
	}
	bs = br
ad:
	bt = bs
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ck = m.G0
	ap = ck - 16
	m.G0 = ap
	m.StepsLeft = a - 1
	bu = Fn7001(m, c+432, ap+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	bv = -1
	if bu != bv {
		goto af
	}
	*(*int32)(unsafe.Add(b, _consts[39])) = 44
	aq = bv
ag:
	m.G0 = ap + 16
	if -1 < aq {
		goto ah
	}
	bw = *(*int32)(unsafe.Add(b, _consts[39]))
	if bw != 20 {
		goto ai
	}
ah:
	S = bt
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = S + 1
	if q == br+a1 {
		goto aj
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if cn != 0 {
		S = q
		goto n
	}
	co = 47
	*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(S+2))))
	if cp != 0 {
		bt = q
		goto ae
	}
	S = q
	goto n
L:
	aj = z - bf + 1
	goto M
P:
	al = ak
	goto Q
T:
	cj = 0
	*(*uint8)(unsafe.Add(b, uint32(an))) = uint8(cj)
	Q = Q + 1
	am = an
	goto R
U:
	cf = 0
	cg = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	ch = Fn6992(m, bn, cg, c+288, cf)
	b = m.M
	a = m.StepsLeft
	bp = ch
	goto V
ac:
	bs = B
	goto ad
o:
	h = 0
	goto a
p:
	m.StepsLeft = a - 1
	cr = Fn1803(m, bx, c+32, 256)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = cr
	by = 0
	m.StepsLeft = a - 1
	Fn6840(m, by, 2, 8435481, c+16)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	h = by
	goto a
aj:
	if aq <= -1 {
		goto ak
	}
	h = 1
	goto a
ai:
	if l3&8 != 0 {
		bx = bw
		goto p
	}
	goto o
af:
	cl = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	cm = Fn6987(m, bu, cl)
	b = m.M
	a = m.StepsLeft
	aq = cm
	goto ag
ak:
	if l3&8 == 0 {
		goto o
	}
	cq = *(*int32)(unsafe.Add(b, _consts[39]))
	bx = cq
	goto p
}
func Fn2862(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, f, J, o, p, s, K, L, N, O, t, P, u, Q, R int32
	var S, T, U, c, q, v, V, W, X, Y, g, Z, w, x, i, r int32
	var aa, ab, y, ac, ad, z, A, ae, af, ag, ah, e, ai, aj, ak, al int32
	var am, an, ao, ap, aq, j, k, l, B, ar, C, D, E, F, h, as int32
	var G, at, au, H, d int32
	n = 0
	I = m.G0
	f = I - 8208
	m.G0 = f
	base.MemoryFill(m, f, n, int32(8193))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = base.B2i32(J == n)
	p = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o&1 == 0 {
		u = p
		goto k
	}
	s = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	L = Fn2932(m, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		d = s
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	t = Fn2936(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if t == 0 {
		d = s
		goto a
	}
	u = t
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	R = Fn2932(m, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto l
	}
	d = 0
a:
	m.G0 = f + 8208
	m.StepsLeft = b
	return d
m:
	switch c + -60 {
	case 0:
		d = q
		goto a
	case 1:
		goto n
	case 2:
		goto o
	default:
	}
	switch c + -32 {
	case 0:
		goto p
	case 1:
		goto g
	case 2:
		goto q
	default:
	}
	if c == 47 {
		goto r
	}
	if c != 39 {
		goto g
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	v = c
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	W = Fn2932(m, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		i = v
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn2936(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	if g == c {
		i = g
		goto c
	}
	if g&-3 == 60 {
		i = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(f+w))) = uint8(g)
	x = w + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
	if x != 8192 {
		v = g
		goto s
	}
	i = g
c:
	if i&-3 != 60 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
h:
	r = 7
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa == 0 {
		d = r
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	y = Fn5415(m, ab+1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = ad + 1
	if z == 0 {
		d = r
		goto a
	}
	base.MemoryCopy(m, y, f, z)
	d = r
	goto a
b:
	m.StepsLeft = b
	return 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == 0 {
		c = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = U
t:
	q = 1
	if uint32(c+-9) < 2 {
		o = q
		p = c
		goto f
	}
	if c == 13 {
		o = q
		p = c
		goto f
	}
	goto m
p:
	d = 5
	goto a
r:
	d = 3
	goto a
n:
	d = 4
	goto a
o:
	d = 2
	goto a
g:
	if base.B2i32(uint32(c+-48) < 10)|base.B2i32(uint32(c|32+-97) < 26) == 0 {
		d = 8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c)
	A = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	af = Fn2932(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		h = A
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn2936(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if e != 0 {
		goto v
	}
	h = 0
d:
	if h == 45 {
		goto i
	}
	if 4294967269 < uint32(h|32+-123) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
i:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	G = Fn5415(m, as+1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = au + 1
	if H == 0 {
		goto w
	}
	base.MemoryCopy(m, G, f, H)
w:
	d = 6
	goto a
x:
	h = e
	goto d
v:
	if base.B2i32(uint32(e+-48) < 10)|base.B2i32(uint32(e|32+-97) < 26) != 0 {
		goto y
	}
	aj = 8550481
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if ak != e&255 {
		goto z
	}
	j = aj
	k = 5
e:
	l = j
	B = k
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ar != e&255 {
		goto B
	}
	D = l
C:
	if D == 0 {
		h = e
		goto d
	}
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(e)
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	if F != 8192 {
		A = e
		goto u
	}
	goto x
j:
	D = 0
	goto C
D:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if aq != e&255 {
	}
	j = ap
	k = 2
	goto e
z:
	al = 8550482
	am = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if am == e&255 {
		j = al
		k = 4
		goto e
	}
	an = 8550483
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if ao == e&255 {
		j = an
		k = 3
		goto e
	}
	ap = 8550484
	goto D
B:
	C = B + -1
	if C != 0 {
		l = l + 1
		B = C
		goto A
	}
	goto j
	goto j
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, U, v, w, k, g, x, y, z, V, A, B, h, W, f int32
	var l, X, C, Y, D, Z, n, aa, o, ab, E, ac, F, ad, G, ae int32
	var i, H, af, ag, ah, I, j, ai, p, aj, J, q, ak, K, L, al int32
	var N, r, e, O, am, an, ao, P, Q, ap, aq, ar, s, as, at, t int32
	var R, S, au, av, d int32
	var u, aw, ax, ay, az, aA, aB, aC, aD int64
	T = m.G0
	c = T - 80
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	v = U & 262143
	w = 2
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&16384 != 0 {
		goto l
	}
	if v == 1022 {
		d = w
		goto a
	}
l:
	g = k & (v ^ -1) & 262143
	if g == 0 {
		p = k
		goto m
	}
	if g&32768 == 0 {
		j = g
		goto f
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = u
	x = base.I32_wrap_i64(int64(uint64(u) >> 32))
	if x&256 != 0 {
		goto g
	}
	if x&4194304 == 0 {
		goto n
	}
	y = base.I32_wrap_i64(u)
	z = y + 4
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	A = z
	B = z + V<<3
o:
	h = A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	if W&1 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, _consts[104]))
	C = *(*int32)(unsafe.Add(a, uint32(X)+260))
	Y = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if l != Y {
		goto c
	}
	D = 16
	m.StepsLeft = b - 1
	Z = Fn5150(m, f+D, l, C+D, l)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if aa&2 != 0 {
		G = n
		goto i
	}
	i = n
d:
	m.StepsLeft = b - 1
	H = Fn3058(m, l0, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if H == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	ag = Fn3059(m, l0, H)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		goto g
	}
h:
	I = h + 8
	if uint32(I) < uint32(B) {
		h = I
		goto p
	}
	j = g
f:
	if j == 131072 {
		d = w
		goto a
	}
	if j != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = ai
m:
	if p&524288 == 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ax
	J = int32(uint32(aj)>>18) & 2
	m.StepsLeft = b - 1
	q = Fn3060(m, l0, c+64, l2, c+56)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if J^q == 2 {
		d = q
		goto a
	}
	if q == -1 {
		goto e
	}
	if J != 0 {
		goto j
	}
	d = 0
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
j:
	d = 2
	goto a
q:
	d = 0
	goto a
g:
	j = g & 229375
	goto f
n:
	A = c + 72
	B = c + 80
	goto o
i:
	ae = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = ae
	goto d
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = *(*int32)(unsafe.Add(a, _consts[104]))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+256))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if o != ac {
		i = f
		goto d
	}
	F = 16
	m.StepsLeft = b - 1
	ad = Fn5150(m, f+F, o, E+F, o)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		i = f
		goto d
	}
	G = l2
	goto i
b:
	m.StepsLeft = b
	return 0
e:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	m.StepsLeft = b - 1
	Fn3063(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	m.StepsLeft = b - 1
	Fn3063(m, l2, c+8)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	d = -1
	goto a
r:
	if p&4194304 == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = K + 4
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	N = L
	r = L + al<<3
t:
	e = N
	O = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if am&8 == 0 {
		goto u
	}
	ay = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = az
	m.StepsLeft = b - 1
	an = Fn3060(m, l0, c+48, l2, c+40)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	t = an
v:
	switch t + 1 {
	case 0:
		goto w
	case 1:
		d = t
		goto a
	default:
	}
x:
	R = e + 8
	if uint32(R) < uint32(r) {
		e = R
		goto k
	}
	if O&1 != 0 {
		goto e
	}
	goto j
s:
	N = l1
	r = l1 + 8
	goto t
w:
	S = e + 8
	if uint32(S) < uint32(r) {
		e = S
		O = 1
		goto k
	}
	goto e
u:
	aA = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aA
	P = c + 32
	Q = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P)+7)))
	if ap&1 == Q {
		s = Q
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	m.StepsLeft = b - 1
	ar = Fn3057(m, l0, aq)
	a = m.M
	b = m.StepsLeft
	s = ar
y:
	if s == 0 {
		goto x
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	m.StepsLeft = b - 1
	as = Fn3062(m, l0, s, l2, c+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	t = as
	goto v
}
func Fn3111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, r, F, W, X, s, t, Y, G, u, H, l, n, Z, I int32
	var aa, ab, J, v, K, w, x, f, ac, ad, ae, y, af, ag, ah, z int32
	var j, ai, L, N, aj, O, ak, al, am, an, e, A, k, P, ao, Q int32
	var R, B, g, ap, o, aq, S, T, C, h, ar, p, as, D, d, at int32
	var E, au, U, q, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, i int32
	var aG int32
	_, _ = W, ak
	V = m.G0
	c = V - 48
	m.G0 = c
	r = l0 + 40
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F != 0 {
		s = F
		goto i
	}
	m.StepsLeft = b - 1
	W = Fn5285(m, l2)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = X
i:
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	G = *(*int32)(unsafe.Add(a, uint32(t+(Y|s)<<2)))
	if G == -1 {
		goto e
	}
	u = t + G
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if H == l2 {
		w = u
		goto f
	}
	l = u
	n = H
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if Z != s {
		goto b
	}
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if I != aa {
		goto b
	}
	m.StepsLeft = b - 1
	ab = Fn7207(m, n+16, l2+16, I)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		w = l
		goto f
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J == -1 {
		goto e
	}
	v = t + J
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K != l2 {
		l = v
		n = K
		goto j
	}
	w = v
f:
	x = w
k:
	if x == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if ac == ad {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z = ae
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if z&64 == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ai&2 != 0 {
		goto n
	}
	L = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if aj&2 != 0 {
		goto p
	}
	O = N
q:
	m.StepsLeft = b - 1
	ak = Fn3077(m, f, L, l3, O, l0, 0, 68)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = b
	return
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aF + i
	*(*int32)(unsafe.Add(a, uint32(c+i))) = aE + i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 + i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD + i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + i
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + i
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8427274, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = *(*int32)(unsafe.Add(a, _consts[105]))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	P = A - k
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ao != 1 {
		goto s
	}
	if uint32(P) < 88 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 88
	o = k
u:
	base.MemoryCopy(m, o, l3, int32(88))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = aq | 33554432
	d = o
v:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D | 1048576
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at != 2 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if E == 0 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
x:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if av&64 != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aw + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	ax = Fn5226(m, r, l2, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.StepsLeft = b - 1
	Fn3510(m, l0, az, l2)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	x = 0
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if (y^af)&7 != 0 {
		z = y
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if ah&2 != 0 {
		goto d
	}
	z = y
	goto g
m:
	if j == l0 {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if am&2 == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if an&64 == 0 {
		goto r
	}
	goto c
n:
	L = l0
	goto o
p:
	O = l0
	goto q
a:
	m.StepsLeft = b
	return
s:
	if uint32(P) < 152 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 152
	p = k
z:
	base.MemoryCopy(m, p, l3, int32(152))
	as = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = as & -129
	d = p
	goto v
t:
	Q = A - e
	R = 104
	if uint32(R) < uint32(Q) {
		goto A
	}
	B = R
B:
	m.StepsLeft = b - 1
	g = Fn5415(m, B)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[105])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + B
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 104
	o = g + 16
	goto u
A:
	B = Q
	goto B
y:
	S = A - e
	T = 168
	if uint32(T) < uint32(S) {
		goto C
	}
	C = T
D:
	m.StepsLeft = b - 1
	h = Fn5415(m, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[105])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + C
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 168
	p = h + 16
	goto z
C:
	C = S
	goto D
}
func Fn3160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, k, aB, aC, aD, d, V, W, aE, aF, B, C, aG, X, D, Y int32
	var q, r, aH, Z, aI, aJ, aa, E, ab, F, G, e, aK, ac, H, I int32
	var J, aL, f, ad, aM, ae, aN, K, s, l, af, aO, L, aP, aQ, aR int32
	var g, t, aS, aT, N, aU, aV, aW, h, n, aX, ag, ah, O, P, ai int32
	var aj, aY, aZ, ak, u, al, v, am, a0, an, a1, a2, a3, a4, a5, Q int32
	var a6, a7, a8, i, w, a9, ba, R, bb, bc, bd, j, o, be, ao, ap int32
	var S, T, aq, ar, bf, bg, as, x, at, y, au, bh, av, bi, bj, bk int32
	var bl, bm, c, bn, bo, aw, bp, z, bq, br, ax, bs, bt, bu, ay, bv int32
	var bw, bx, A, by, bz, az, bA, U, bB, p int32
	_ = aE
	aA = m.G0
	k = aA - 16
	m.G0 = k
	if l2 == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = aB
v:
	V = l0 + 40
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		B = W
		goto w
	}
	m.StepsLeft = b - 1
	aE = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = aF
w:
	C = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = *(*int32)(unsafe.Add(a, uint32(C+(aG|B)<<2)))
	if X == -1 {
		goto n
	}
	D = C + X
	Y = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Y == d {
		F = D
		goto o
	}
	q = D
	r = Y
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aH != B {
		goto f
	}
	if r == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != aI {
		goto f
	}
	m.StepsLeft = b - 1
	aJ = Fn7207(m, r+16, d+16, Z)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		F = q
		goto o
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aa == -1 {
		goto n
	}
	E = C + aa
	ab = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ab != d {
		q = E
		r = ab
		goto x
	}
	F = E
o:
	G = F
y:
	if G == 0 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aK&1 != 0 {
		goto g
	}
	ac = 11252760
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(ac)))
	if H != 0 {
		goto B
	}
	f = 0
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == ad {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aM&4 != 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ae == 0 {
		K = ad
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	K = aN
C:
	s = K
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto E
	}
	l = f
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = base.B2i32(l != 0)
	if l == K {
		L = af
		goto h
	}
	if l == 0 {
		L = af
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	l = aO
	goto F
u:
	m.StepsLeft = b - 1
	aC = Fn5184(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		d = aC
		goto v
	}
a:
	m.StepsLeft = b
	return 0
b:
	if l2 != 0 {
		goto i
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bn&64 != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
i:
	z = 0
	if c == z {
		p = z
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bq&64 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3157(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
H:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bx&4 == 0 {
		p = z
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if by&64 != 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	az = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	if az != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5416(m, A)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
r:
	if c != 11253396 {
		goto I
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = U
	*(*int32)(unsafe.Add(a, _consts[107])) = U
	p = U
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return p
g:
	c = e
	goto b
J:
	m.StepsLeft = b - 1
	bl = Fn3152(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = bl
	goto b
s:
	c = 0
	goto b
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if a7 == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[92]))
	i = a8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 0
	if i == w {
		j = w
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if a9 != 8 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = ba
k:
	if j == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if o == l0 {
		av = o
		goto M
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if be&1 == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if ao != 0 {
		goto O
	}
	au = 0
P:
	if au == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	av = bh
M:
	m.StepsLeft = b - 1
	bi = Fn3152(m, av, l1, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
	goto b
n:
	G = 0
	goto y
B:
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto Q
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aL != 1 {
		f = J
		goto p
	}
	if J != 0 {
		f = J
		goto p
	}
Q:
	ac = H + 32
	goto A
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aQ == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, _consts[92]))
	g = aR
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	if g == t {
		h = t
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aS != 8 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = aT
m:
	if h == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if n == l0 {
		an = n
		goto T
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aX&1 == 0 {
		goto U
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if ag != 0 {
		goto V
	}
	am = 0
W:
	if am == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = a0
T:
	m.StepsLeft = b - 1
	a1 = Fn3152(m, an, l1, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = a1
X:
	if Q != 0 {
		c = Q
		goto b
	}
Y:
	m.StepsLeft = b - 1
	Fn3156(m, e, l1, f)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto s
Z:
	if L != 0 {
		goto g
	}
	goto q
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	s = aP
	goto D
h:
	goto Z
E:
	if s != f {
		goto aa
	}
	L = 1
	goto h
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if a3 == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	a4 = Fn3152(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Q = a4
	goto X
S:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N == 0 {
		goto ab
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aU != 1 {
		h = t
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aV != 0 {
		h = t
		goto m
	}
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	g = aW
	goto R
d:
	am = v
	goto W
U:
	ak = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(u == l0)
	if u == l0 {
		v = al
		goto d
	}
	if u != 0 {
		ak = u
		goto ac
	}
	v = al
	goto d
V:
	ah = ag + 1
	O = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = ah + -1
	ai = 0
	aj = base.B2i32(P != ai)
	if P == ai {
		v = aj
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)+284))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+O)))
	if aZ != l0 {
		ah = P
		O = O + 4
		goto ad
	}
	v = aj
	goto d
j:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if bk != 0 {
		goto J
	}
	goto s
L:
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == 0 {
		goto ae
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bb != 1 {
		j = w
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bc != 0 {
		j = w
		goto k
	}
ae:
	bd = *(*int32)(unsafe.Add(a, uint32(i)+32))
	i = bd
	goto K
e:
	au = y
	goto P
N:
	as = o
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = base.B2i32(x == l0)
	if x == l0 {
		y = at
		goto e
	}
	if x != 0 {
		as = x
		goto af
	}
	y = at
	goto e
O:
	ap = ao + 1
	S = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = ap + -1
	aq = 0
	ar = base.B2i32(T != aq)
	if T == aq {
		y = ar
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)+284))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+S)))
	if bg != l0 {
		ap = T
		S = S + 4
		goto ag
	}
	y = ar
	goto e
t:
	p = c
	goto c
G:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if bs&2 == 0 {
		goto t
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bu + ay
	*(*int32)(unsafe.Add(a, uint32(k))) = bt + ay
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8406369, k)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	if bw == 0 {
		goto t
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	p = z
	goto c
}
func Fn3220(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, S, e, T, l, U, v, n, o, p, V, d, w, x, y int32
	var W, q, h, g, z, X, r, Y, Z, s, A, B, C, aa, ab, ac int32
	var D, ad, E, F, ae, af, ag, ah, t, u, G, f, H, ai, I, aj int32
	var ak, i, J, al, K, L, j, N, am, k, an, O, P, ao, ap, Q int32
	var aq, ar, as, at int32
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(S)+188))
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 1073741823 < uint32(T) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l&6 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[92]))
	if U == 0 {
		goto i
	}
	v = 11252760
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	if n != 0 {
		goto k
	}
	d = 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&4 != 0 {
		s = x
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if y == 0 {
		q = w
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(y)+12))
	q = W
l:
	h = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto n
	}
	g = d
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = base.B2i32(g != 0)
	if g == q {
		r = z
		goto d
	}
	if g == 0 {
		r = z
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = X
	goto o
p:
	m.StepsLeft = b - 1
	Fn5345(m, 16, 8451602, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah + 1
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == t {
		j = t
		N = t
		goto q
	}
	if u == l0 {
		goto p
	}
	G = 0
	f = *(*int32)(unsafe.Add(a, _consts[92]))
	if f == G {
		K = u
		L = G
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H == 0 {
		i = f
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ai == 1 {
		i = f
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+24)))
	if aj == 149 {
		i = f
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = 11253092
	ak = *(*int32)(unsafe.Add(a, _consts[92]))
	i = ak
e:
	J = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	K = al
	L = J
r:
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	j = K
	N = L
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	m.StepsLeft = b - 1
	Fn4818(m, e, l0, am, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[92]))
	if O == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 11253092
	*(*int32)(unsafe.Add(a, _consts[108])) = N
s:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if P == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3374(m, P, j)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	if Q != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
i:
	if l&4 != 0 {
		goto v
	}
	E = 8502116
w:
	if l&1 != 0 {
		goto x
	}
	F = E
y:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8505558, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o == 0 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if V != 1 {
		d = p
		goto f
	}
	if p != 0 {
		d = p
		goto f
	}
z:
	v = n + 32
	goto j
g:
	if d != 0 {
		goto A
	}
	A = 8484771
B:
	if s&4 != 0 {
		goto C
	}
	B = 8502116
D:
	if s&1 != 0 {
		goto E
	}
	C = B
F:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if d != 0 {
		goto G
	}
	D = 8581403
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab + 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8426825, c+16)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
I:
	if r != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = Z
	goto g
J:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = Y
	goto m
d:
	goto I
n:
	if h != d {
		goto J
	}
	r = 1
	goto d
A:
	A = 8569694
	goto B
C:
	B = 8480924
	goto D
E:
	C = 8514846
	goto F
G:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = ac + 16
	goto H
b:
	m.StepsLeft = b
	return
v:
	E = 8480924
	goto w
x:
	F = 8514846
	goto y
t:
	*(*int32)(unsafe.Add(a, _consts[2])) = j
	goto h
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3597(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, j, an, ao, e, ap, z, aq, ar, A, B, C, as, o, at int32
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
	an = *(*int32)(unsafe.Add(a, _consts[109]))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = j + ap + 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq == 1 {
		C = z
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+56))
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(A) < uint32(j) {
		goto m
	}
	B = j
n:
	C = ar + z - B
l:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = C << 4
	at = *(*int32)(unsafe.Add(a, _consts[110]))
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(o) <= uint32(at-p) {
		goto o
	}
	m.StepsLeft = b - 1
	au = Fn3574(m, o)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = au
	D = 262144
p:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	switch y + -205 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto q
	default:
	}
r:
	ad = l0 + as
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if w&1 == 0 {
		ae = w
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, _consts[112]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+w)))
	ae = aP
s:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aQ == 1 {
		goto t
	}
	af = 11164416
u:
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	Fn384(m, c, ae+aR<<2)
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
	aV = *(*int32)(unsafe.Add(a, _consts[113]))
	if c != aV {
		goto v
	}
	m.StepsLeft = b - 1
	Fn389(m, c, ad)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, _consts[92])) = l0
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	if aX == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	if aY == 149 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11253092
d:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ah == 0 {
		goto w
	}
	ai = ah
	i = c + 48
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if aZ == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
e:
	al = ai + -1
	if al != 0 {
		ai = al
		i = i + 16
		goto x
	}
w:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a3&4 == 0 {
		goto y
	}
	a4 = 312
	am = *(*int32)(unsafe.Add(a, _consts[114]))
	x = *(*int32)(unsafe.Add(a, uint32(am)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[111])) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[110])) = a6
	*(*int32)(unsafe.Add(a, _consts[114])) = x
	m.StepsLeft = b - 1
	Fn5416(m, am)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	B = A
	goto n
o:
	*(*int32)(unsafe.Add(a, _consts[111])) = p + o
	c = p
	D = 0
	goto p
a:
	m.StepsLeft = b
	return
b:
	V = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	X = d + 4
	if base.I32_popcnt(W) != 1 {
		u = V
		goto f
	}
	switch base.I32_ctz(W) {
	case 0:
		goto z
	case 1, 2, 3:
		goto A
	default:
		u = V
	}
f:
	h = u
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aK != 0 {
		goto C
	}
	ac = 1
D:
	*(*int32)(unsafe.Add(a, uint32(c+0)+56)) = ac
	goto r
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
		goto E
	case 1, 2, 3:
		goto F
	default:
		s = P
	}
g:
	g = s
G:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aE != 0 {
		goto H
	}
	U = 1
I:
	*(*int32)(unsafe.Add(a, uint32(c+16)+56)) = U
	goto b
q:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+53)))
	F = d + 32
	G = 0
	if base.I32_popcnt(E) != 1 {
		q = G
		goto h
	}
	switch base.I32_ctz(E) {
	case 0:
		goto J
	case 1, 2, 3:
		goto K
	default:
		q = G
	}
h:
	f = q
L:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ay != 0 {
		goto M
	}
	L = 1
N:
	*(*int32)(unsafe.Add(a, uint32(c+32)+56)) = L
	goto c
K:
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	q = l0 + ax
	goto h
J:
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	f = aw
	goto L
M:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if H&65280 == 0 {
		k = f
		goto i
	}
	if H&255 != 10 {
		r = f
		goto O
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	J = I + 8
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if az == 0 {
		k = J
		goto i
	}
	r = J
O:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
	k = r
i:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c+32)+48)) = a8
	L = aB
	goto N
F:
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	s = l0 + aD
	goto g
E:
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	g = aC
	goto G
H:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Q&65280 == 0 {
		l = g
		goto j
	}
	if Q&255 != 10 {
		t = g
		goto P
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = R + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(R)+17)))
	if aF == 0 {
		l = S
		goto j
	}
	t = S
P:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aG + 1
	l = t
j:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c+16)+48)) = a9
	U = aH
	goto I
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	u = l0 + aJ
	goto f
z:
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	h = aI
	goto B
C:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Y&65280 == 0 {
		n = h
		goto k
	}
	if Y&255 != 10 {
		v = h
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = Z + 8
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aL == 0 {
		n = aa
		goto k
	}
	v = aa
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
	n = v
k:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c+0)+48)) = ba
	ac = aN
	goto D
t:
	af = 11164420
	goto u
y:
	*(*int32)(unsafe.Add(a, _consts[111])) = c
	m.StepsLeft = b
	return
}
func Fn3707(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, i, L, k, N, O, d, c, h, P, o, Q, R, p, S, T int32
	var q, j, U, r, V, s, t, W, u, X, v, f, Y, w, Z, x int32
	var aa, y, z, ab, A, B, g, ac, C, D, l, ad, E, ae, F, af int32
	var ag, G, ah, ai, H, aj, ak, al, am, n, an, I, ao, J, ap, aq int32
	var ar, as, at, e int32
	_ = ak
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if N != 6 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if O != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + P
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		p = 6
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
	p = 262
g:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		e = l1
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	q = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		e = l1
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	e = l1
a:
	m.StepsLeft = b
	return e + 28
i:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8454345, 0)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ah != 0 {
		H = i
		goto j
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	H = 11252440
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ak = Fn5149(m, l0+aj, k, H)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ao + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ar
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + U
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V&64 != 0 {
		goto l
	}
	s = 262
m:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	e = l1
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = t & W & 512
	if t&64 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X != 1 {
		goto e
	}
	if uint32(-25-j) < uint32(h) {
		goto i
	}
	v = j + h
	m.StepsLeft = b - 1
	f = Fn5417(m, c, v&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = Z & -513
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = aa + 1
	if y == w {
		goto n
	}
	z = 16
	base.MemoryCopy(m, f+h+z, d+z, y)
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x | u
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	e = l1
	goto a
l:
	s = 6
	goto m
e:
	B = j + h
	m.StepsLeft = b - 1
	g = Fn5415(m, B&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	D = g + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == C {
		goto o
	}
	base.MemoryCopy(m, D, c+16, l)
o:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = ad + 1
	if E == 0 {
		goto p
	}
	base.MemoryCopy(m, D+l, d+16, E)
p:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u | 22
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		e = l1
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G == 0 {
		goto h
	}
	e = l1
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn3849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, k, q, r, H, i, j, s, t, u, v, c, w, x, e, I int32
	var J, K, L, y, N, O, P, Q, z, R, S, T, U, V, f, W int32
	var X, Y, Z, aa, A, ab, ac, d, g, ad, B, ae, af, ag, ah, l int32
	var ai, h, aj, ak, al, C, am, an, n, ao, ap, o, D, aq, ar, as int32
	var at, p, au, E, av, F, aw, ax, ay int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + G
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q != 12 {
		i = k
		j = q
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	i = r
	j = H
h:
	s = j & 255
	if s != 7 {
		goto i
	}
	d = i
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(ad) {
		goto j
	}
	l = g
e:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	h = Fn5240(m, l, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 1
b:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if au == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	F = av + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ay + 56
i:
	if s != 10 {
		c = i
		w = j
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		d = u
		goto c
	}
	c = u
	w = v
l:
	x = w & 255
	switch x + -6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if 2 < uint32(x) {
		goto o
	}
	if j&255 != 10 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if R == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	S = Fn3623(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U&6 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 0
	goto b
m:
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P&6 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto b
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, e, 0, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	y = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
d:
	m.StepsLeft = b - 1
	f = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if X != 2 {
		d = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	A = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
j:
	m.StepsLeft = b - 1
	B = Fn5221(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		l = B
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + -1
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	l = ah
	goto e
k:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if al == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
p:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ap
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if D&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aq + 1
	goto b
}
func Fn3886(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, g, p, q, T, e, r, U, s, V, t, u, v, w, x, W int32
	var X, h, y, Y, z, A, Z, aa, B, ab, ac, i, ad, ae, j, af int32
	var C, ag, D, ah, ai, aj, ak, c, E, k, al, am, F, an, ao, G int32
	var ap, aq, ar, H, as, at, d, I, J, K, au, l, L, av, f, aw int32
	var N, ax, ay, n, az, O, aA, P, aB, aC, aD, o, aE, Q, aF, R int32
	var aG, aH, aI int32
	var aJ int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + S
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p != 12 {
		e = g
		r = p
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	e = q
	r = T
j:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch r&255 + -8 {
	case 0:
		t = e
		goto e
	default:
	case 2:
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + z
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if Z != 0 {
		B = A
		goto m
	}
	m.StepsLeft = b - 1
	Fn3627(m, z, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = 11252440
m:
	m.StepsLeft = b - 1
	Fn3875(m, e, B, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ac == 0 {
		goto c
	}
	d = 11252440
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I&65280 == 0 {
		f = d
		goto f
	}
	if I&255 != 10 {
		l = d
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = J + 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if au == 0 {
		f = K
		goto f
	}
	l = K
o:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
	f = l
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + aw
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(N))) = aJ
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if az == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aE == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aI + 56
h:
	k = l0 + U
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if al != 10 {
		F = k
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	F = am + 8
p:
	an = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	m.StepsLeft = b - 1
	G = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, E, F, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
d:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at == 0 {
		goto c
	}
	if G == 0 {
		goto c
	}
	d = G
	goto n
q:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		c = i
		E = i
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if af == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = l0 + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 0 {
		h = w
		y = x
		goto r
	}
	m.StepsLeft = b - 1
	Fn3627(m, v, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	h = 11252440
	y = X
r:
	if y&255 != 6 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	E = Y
	goto h
k:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if V != 8 {
		goto l
	}
	t = s + 8
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3933(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, j, s, t, u, v, d, l, F, G, H, I, c, J, K, L int32
	var N, O, w, P, Q, g, e, R, x, S, T, U, V, h, f, W int32
	var X, k, n, y, Y, Z, i, aa, ab, ac, ad, ae, o, af, ag, p int32
	var z, ah, ai, aj, q, ak, A, al, B, am, an, ao, ap, r, aq, C int32
	var ar, D, as, at, au, av, aw int32
	_ = ac
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + E
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch s + -7 {
	case 0:
		g = j
		goto g
	default:
		d = j
		l = s
	case 3:
		goto i
	}
j:
	if l != 8 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3924(m, F, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 56
e:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ao&6 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aq == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ar + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 1
	goto b
c:
	m.StepsLeft = b - 1
	f = Fn5240(m, h, 11252440)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(R) {
		goto m
	}
	h = e
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		g = u
		goto g
	}
	d = u
	l = v
	goto j
k:
	if 2 < uint32(l) {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	c = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if K != 2 {
		h = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	w = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		h = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn3925(m, d, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
m:
	m.StepsLeft = b - 1
	x = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		h = x
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + -1
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	h = V
	goto c
l:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if n&6 == 0 {
		goto p
	}
	i = l0 + k
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[116])))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, f, f, i)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ag
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if z&65280 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ak == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	B = al + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	if n == 8 {
		goto q
	}
	if n != 1 {
		i = 0
		goto d
	}
	i = k
	goto d
q:
	y = l0 + k
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if Y != 0 {
		i = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 11252440
	goto d
}
func Fn3941(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, F, d, G, k, h, l, v, H, I, c, n, J, K, o, L int32
	var N, O, e, p, P, Q, i, R, w, q, x, S, T, U, V, f int32
	var y, W, X, Y, Z, aa, g, ab, r, ac, ad, s, z, ae, af, ag int32
	var ah, A, ai, aj, ak, t, al, B, am, C, an, ao, ap, u, aq, D int32
	var ar, E, as, at, au int32
	_ = Z
	j = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + G
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if l&6 == j {
		goto i
	}
	c = l0 + h
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if J != 6 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	e = 0
	p = K
k:
	P = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	i = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, p, 2, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w == 15 {
		goto m
	}
	if w != 10 {
		f = i
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	x = q + 8
	S = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if S == 0 {
		f = x
		goto f
	}
	m.StepsLeft = b - 1
	Fn3917(m, q, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = x
g:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + ad
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if z&65280 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
b:
	if e == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aj&6 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if al == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	C = am + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aq == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, as)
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
i:
	if l == 8 {
		goto n
	}
	if l != 1 {
		c = j
		goto d
	}
	c = h
	goto d
n:
	v = l0 + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if H != 0 {
		c = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, h, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = 11252440
		goto d
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	o = Fn5118(m, k)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o != 0 {
		e = o
		p = o
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto c
l:
	m.StepsLeft = b - 1
	Fn3937(m, n, p, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3936(m, y, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = f
	goto g
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto b
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[116])))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = f
	goto g
}
func Fn3942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, t, u, E, F, h, i, k, v, G, H, c, l, I, J int32
	var n, K, L, N, e, o, O, P, j, Q, w, p, x, R, S, T int32
	var U, f, y, V, W, X, Y, Z, g, aa, q, ab, ac, r, z, ad int32
	var ae, af, ag, A, ah, ai, aj, s, ak, B, al, C, am, an, ao int32
	_ = Y
	D = m.G0
	d = D - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if E != 0 {
		h = u
		goto h
	}
	m.StepsLeft = b - 1
	Fn3627(m, t, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 11252440
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 == 0 {
		goto i
	}
	c = l0 + i
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if I != 6 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 0
	o = J
k:
	O = *(*int32)(unsafe.Add(a, uint32(l)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	m.StepsLeft = b - 1
	j = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto l
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if w == 15 {
		goto m
	}
	if w != 10 {
		f = j
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	x = p + 8
	R = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if R == 0 {
		f = x
		goto f
	}
	m.StepsLeft = b - 1
	Fn3917(m, p, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = x
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + ac
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if z&65280 == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
b:
	if e == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ai&6 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ak == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	C = al + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ao + 56
a:
	m.StepsLeft = b
	return 0
i:
	if k == 8 {
		goto n
	}
	if k != 1 {
		c = 0
		goto d
	}
	c = i
	goto d
n:
	v = l0 + i
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if G != 0 {
		c = v
		goto d
	}
	m.StepsLeft = b - 1
	Fn3627(m, i, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = 11252440
	goto d
j:
	m.StepsLeft = b - 1
	n = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n != 0 {
		e = n
		o = n
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto c
l:
	m.StepsLeft = b - 1
	Fn3937(m, l, o, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3936(m, y, f, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = f
	goto g
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[116])))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, f, f, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = f
	goto g
}
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, C, c, h, D, E, r, F, f, l, G, H, n, I, J, K int32
	var g, L, N, i, O, P, Q, R, S, s, o, T, U, t, V, u int32
	var W, j, X, Y, Z, aa, ab, ac, ad, ae, v, af, ag, e, ah, p int32
	var ai, aj, q, w, ak, d, al, x, am, y, an, z, ao, A, B, ap int32
	var aq int64
	k = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D != 6 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
	l = E
k:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	n = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, l, 1, c+32)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	g = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, l, 1, c+32, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g != c+16 {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if N != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 1 {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(g))) = aq
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f == 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	t = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	u = 11252440
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch W + -12 {
	case 0:
		goto n
	default:
	case 3:
		e = u
		goto d
	}
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8409668, v)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = u
d:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ah == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = l4 + aj
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if w&65280 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	x = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	r = Fn5123(m, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		f = r
		l = r
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	goto b
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if S != 15 {
		s = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
m:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R == 0 {
		s = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if X&1 == 0 {
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 10 {
		goto h
	}
	m.StepsLeft = b - 1
	Z = Fn3948(m, j, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Z
	goto d
h:
	if o == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ab&33554431 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ac = Fn3981(m, o, j, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = ac
	goto d
i:
	m.StepsLeft = b - 1
	Fn3949(m, j, l2, c+12)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = j
	goto d
o:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y != 26 {
		A = d
		B = y
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if an&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = z
	B = ao
p:
	if B&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, A)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4024(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, g, h, D, E, F, G, b, H, I, k, J, r, K, s, L int32
	var N, O, P, i, l, Q, t, R, n, S, T, U, V, W, j, u int32
	var X, v, Y, Z, aa, o, ab, ac, ad, p, w, ae, x, af, y, ag int32
	var e, ah, ai, z, aj, ak, al, q, d, am, an, ao, A, ap, aq, B int32
	var ar, f int32
	var as, at, au, av, aw int64
	C = m.G0
	g = C - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = l0 + 4
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = c - 1
	b = Fn3655(m, h, E, g+12, F+G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if J == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	s = K + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = c - 1
	Fn5094(m, L)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = O
b:
	m.G0 = g + 16
	m.StepsLeft = c
	return f
g:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 12 < uint32(l) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	t = l << 1
	if int32(uint32(Q)>>(uint(t)%32))&192 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + R
	as = *(*int64)(unsafe.Add(a, uint32(n)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if T == 10 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if int32(uint32(W)>>(uint(t)%32))&128 == 0 {
		goto d
	}
i:
	f = l1 + 28
	goto b
a:
	m.StepsLeft = c
	return 0
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + al
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if am != 10 {
		goto j
	}
	av = *(*int64)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	A = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn5410(m, d)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	f = l1 + 28
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	e = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494179, z)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ak + 28
	goto b
h:
	j = l + -1
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(j) < uint32(u) {
		v = j
		goto l
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if X&64 == 0 {
		goto c
	}
	v = u
l:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+v<<4)+11)))
	if Z&6 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aa
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ac == 10 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(j) < uint32(w) {
		x = j
		goto n
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if ae&64 == 0 {
		goto d
	}
	x = w
n:
	af = *(*int32)(unsafe.Add(a, uint32(p)+28))
	y = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+x<<(uint(y)%32))+11)))
	if ag&y == 0 {
		goto d
	}
m:
	f = l1 + 28
	goto b
j:
	aw = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	goto e
k:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aq == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
	goto e
}
func Fn4036(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, K, h, L, d, j, p, N, l, O, P, Q, R, S, q, f int32
	var T, r, s, n, U, t, V, u, v, w, x, e, y, W, X, Y int32
	var i, Z, aa, c, z, ab, ac, ad, A, ae, B, af, ag, C, ah, D int32
	var g, ai, E, F, o, aj, G, ak, al, am, H, an, ao, I, ap, aq int32
	var J int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if L != 6 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + N
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		w = 6
		x = l
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	v = l
h:
	w = 262
	x = v
g:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	J = l1
i:
	m.StepsLeft = b
	return J + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y == 6 {
		goto j
	}
	if y != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	X = Fn5123(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto l
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ab == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae&64 != 0 {
		goto n
	}
	B = 262
o:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto d
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aq
	goto i
f:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = S + p
	m.StepsLeft = b - 1
	f = Fn5415(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	s = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == r {
		goto p
	}
	base.MemoryCopy(m, s, d+16, n)
p:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t = U + 1
	if t == 0 {
		goto q
	}
	base.MemoryCopy(m, s+n, j+16, t)
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R&Q&512 | 22
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + V
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	v = u
	goto h
a:
	m.StepsLeft = b
	return 0
j:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&64 != 0 {
		c = i
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	c = i
	goto c
d:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = ah + z
	m.StepsLeft = b - 1
	g = Fn5415(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	F = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == E {
		goto r
	}
	base.MemoryCopy(m, F, e+16, o)
r:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = aj + 1
	if G == 0 {
		goto s
	}
	base.MemoryCopy(m, F+o, c+16, G)
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + am
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al&ak&512 | 22
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto b
	}
	goto d
n:
	B = 6
	goto o
}
func Fn4040(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, K, h, L, d, j, p, N, l, O, P, Q, R, S, q, f int32
	var T, r, s, n, U, t, V, u, v, w, x, y, W, X, Y, i int32
	var Z, aa, c, e, z, ab, ac, ad, A, ae, B, af, ag, C, ah, D int32
	var g, ai, E, F, o, aj, G, ak, al, am, H, an, ao, I, ap, aq int32
	var J int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if L != 6 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if p != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + N
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		w = 6
		x = l
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	v = l
h:
	w = 262
	x = v
g:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	J = l1
i:
	m.StepsLeft = b
	return J + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y == 6 {
		goto j
	}
	if y != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	X = Fn5123(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto l
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ab == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae&64 != 0 {
		goto n
	}
	B = 262
o:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = B
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&64 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		goto d
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aq
	goto i
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = S + p
	m.StepsLeft = b - 1
	f = Fn5415(m, q&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	s = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n == r {
		goto p
	}
	base.MemoryCopy(m, s, j+16, n)
p:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = U + 1
	if t == 0 {
		goto q
	}
	base.MemoryCopy(m, s+n, d+16, t)
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R&Q&512 | 22
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + V
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	v = u
	goto h
a:
	m.StepsLeft = b
	return 0
j:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&64 != 0 {
		c = i
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	c = i
	goto c
d:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
l:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = ah + z
	m.StepsLeft = b - 1
	g = Fn5415(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	E = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	F = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == E {
		goto r
	}
	base.MemoryCopy(m, F, c+16, o)
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = aj + 1
	if G == 0 {
		goto s
	}
	base.MemoryCopy(m, F+o, e+16, G)
s:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + am
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = al&ak&512 | 22
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if an&64 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto b
	}
	goto d
n:
	B = 6
	goto o
}
func Fn4092(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, k, d, O, w, P, Q, e, R, g, q, r, S, n, x, o int32
	var T, s, t, y, p, j, U, z, A, V, B, h, W, X, Y, Z int32
	var aa, ab, C, ac, D, ad, ae, af, ag, l, ah, ai, aj, ak, al, am int32
	var i, an, ao, ap, aq, ar, as, E, at, F, au, av, f, G, aw, ax int32
	var ay, az, aA, u, aB, H, aC, I, aD, aE, aF, J int32
	var c, K, v, L float64
	_, _ = aj, ay
	N = m.G0
	k = N - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if O == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + Q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch R + -1 {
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
	default:
	case 8:
		goto r
	case 9:
		goto s
	}
	m.StepsLeft = b - 1
	Fn4125(m, e)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if as == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	F = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aB == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aF + 28
t:
	m.G0 = k + 16
	m.StepsLeft = b
	return J
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+aw)))
	m.StepsLeft = b - 1
	ay = Fn5242(m, ax, G, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	G = f
	goto g
r:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f = aq
	goto b
n:
	f = 1
	goto b
m:
	f = 0
	goto b
p:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = 0
h:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		f = i
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		f = i
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = i
	goto b
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	m.StepsLeft = b - 1
	aj = Fn5226(m, ai, l, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if aa == 0 {
		goto v
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ab == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ac + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = af
	goto t
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Y + 8
	goto k
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	f = X
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < q {
		l = g
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 47 < q {
		goto w
	}
	if q != 45 {
		l = g
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((S+-58)&255) < 246 {
		l = g
		goto d
	}
w:
	n = g + 16
	x = k + 12
	o = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(T == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(n+s))))
	if uint32(r) < 2 {
		goto x
	}
	if t == 48 {
		h = o
		goto c
	}
x:
	y = r - s
	if 10 < y {
		h = o
		goto c
	}
	if t < 51 {
		goto y
	}
	if y == 10 {
		h = o
		goto c
	}
y:
	p = s + 1
	j = t + -48
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if r != p {
		goto A
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if U != 45 {
		goto B
	}
	z = 0
	if j+-1 < z {
		h = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0 - j
C:
	h = 1
c:
	if h == 0 {
		l = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	G = W
	goto g
A:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	B = (V + -48) & 255
	if 9 < uint32(B) {
		h = o
		goto c
	}
	p = p + 1
	j = j*10 + B
	goto z
B:
	A = 0
	if j < A {
		h = A
		goto c
	}
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	l = ag
	goto d
u:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto D
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto E
	}
D:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	K = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), K)), c)
	if base.F64_lt(v, float64(0)) != 0 {
		goto F
	}
	L = v
G:
	i = base.I32_trunc_sat_f64_u(L)
	goto h
E:
	i = base.I32_trunc_sat_f64_s(c)
	goto h
F:
	L = base.F64_add(base.F64_ceil(v), K)
	goto G
}
func Fn4096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, l, d, K, v, L, N, e, O, g, q, r, P, n, w, o int32
	var Q, s, t, x, p, j, R, y, z, S, A, h, T, U, V, W int32
	var X, Y, B, Z, C, aa, ab, ac, ad, ae, af, i, ag, ah, ai, aj int32
	var ak, al, k, am, an, ao, ap, aq, ar, D, as, E, at, au, f, F int32
	var av, aw, ax, ay, az, G int32
	var c, H, u, I float64
	_, _ = ao, ax
	J = m.G0
	l = J - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if K == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch O {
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
	case 9:
		goto r
	case 10:
		goto s
	}
	m.StepsLeft = b - 1
	Fn4125(m, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ar == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	E = as + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = az + 28
t:
	m.G0 = l + 16
	m.StepsLeft = b
	return G
f:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+av)))
	m.StepsLeft = b - 1
	ax = Fn5242(m, aw, F, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	F = f
	goto f
c:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0+am)))
	m.StepsLeft = b - 1
	ao = Fn5226(m, an, k, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
k:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[53]))
	k = al
	goto c
r:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	f = aj
	goto b
n:
	f = 1
	goto b
m:
	f = 0
	goto b
p:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = 0
g:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		f = i
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		f = i
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = i
	goto b
l:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if X == 0 {
		goto v
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Y == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	C = Z + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = ac
	goto t
s:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	e = V + 8
	goto j
o:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	f = U
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < q {
		k = g
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 47 < q {
		goto w
	}
	if q != 45 {
		k = g
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((P+-58)&255) < 246 {
		k = g
		goto c
	}
w:
	n = g + 16
	w = l + 12
	o = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(Q == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(n+s))))
	if uint32(r) < 2 {
		goto x
	}
	if t == 48 {
		h = o
		goto d
	}
x:
	x = r - s
	if 10 < x {
		h = o
		goto d
	}
	if t < 51 {
		goto y
	}
	if x == 10 {
		h = o
		goto d
	}
y:
	p = s + 1
	j = t + -48
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	if r != p {
		goto A
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if R != 45 {
		goto B
	}
	y = 0
	if j+-1 < y {
		h = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - j
C:
	h = 1
d:
	if h == 0 {
		k = g
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	F = T
	goto f
A:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	A = (S + -48) & 255
	if 9 < uint32(A) {
		h = o
		goto d
	}
	p = p + 1
	j = j*10 + A
	goto z
B:
	z = 0
	if j < z {
		h = z
		goto d
	}
	goto C
a:
	m.StepsLeft = b
	return 0
v:
	ad = *(*int32)(unsafe.Add(a, _consts[53]))
	k = ad
	goto c
u:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto D
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto E
	}
D:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), H)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto F
	}
	I = u
G:
	i = base.I32_trunc_sat_f64_u(I)
	goto g
E:
	i = base.I32_trunc_sat_f64_s(c)
	goto g
F:
	I = base.F64_add(base.F64_ceil(u), H)
	goto G
}
func Fn4100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, k, N, O, f, d, P, g, q, r, Q, n, w, o, R, s int32
	var t, x, p, j, S, y, z, T, A, h, U, V, W, X, Y, Z int32
	var B, aa, C, ab, ac, ad, ae, l, af, ag, ah, ai, aj, ak, i, al int32
	var am, an, ao, ap, aq, D, ar, E, as, at, e, F, au, av, aw, ax int32
	var ay, u, az, G, aA, H, aB, aC, aD, I int32
	var c, J, v, K float64
	_, _ = ah, aw
	L = m.G0
	k = L - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + O
	d = l0 + N
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch P + -1 {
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
	Fn4125(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aq == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if az == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aD + 28
s:
	m.G0 = k + 16
	m.StepsLeft = b
	return I
g:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	m.StepsLeft = b - 1
	aw = Fn5242(m, av, F, f)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	F = e
	goto g
q:
	m.StepsLeft = b - 1
	Fn3616(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	e = ao
	goto b
m:
	e = 1
	goto b
l:
	e = 0
	goto b
o:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = 0
h:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = i
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		e = i
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = i
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	m.StepsLeft = b - 1
	ah = Fn5226(m, ag, l, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
k:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y == 0 {
		goto u
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if Z == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aa + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = ad
	goto s
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	d = W + 8
	goto j
n:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	e = V
	goto b
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < q {
		l = g
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 47 < q {
		goto v
	}
	if q != 45 {
		l = g
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((Q+-58)&255) < 246 {
		l = g
		goto d
	}
v:
	n = g + 16
	w = k + 12
	o = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(R == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(n+s))))
	if uint32(r) < 2 {
		goto w
	}
	if t == 48 {
		h = o
		goto c
	}
w:
	x = r - s
	if 10 < x {
		h = o
		goto c
	}
	if t < 51 {
		goto x
	}
	if x == 10 {
		h = o
		goto c
	}
x:
	p = s + 1
	j = t + -48
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	if r != p {
		goto z
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if S != 45 {
		goto A
	}
	y = 0
	if j+-1 < y {
		h = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - j
B:
	h = 1
c:
	if h == 0 {
		l = g
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = U
	goto g
z:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	A = (T + -48) & 255
	if 9 < uint32(A) {
		h = o
		goto c
	}
	p = p + 1
	j = j*10 + A
	goto y
A:
	z = 0
	if j < z {
		h = z
		goto c
	}
	goto B
a:
	m.StepsLeft = b
	return 0
u:
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	l = ae
	goto d
t:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto C
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto D
	}
C:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	J = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), J)), c)
	if base.F64_lt(v, float64(0)) != 0 {
		goto E
	}
	K = v
F:
	i = base.I32_trunc_sat_f64_u(K)
	goto h
D:
	i = base.I32_trunc_sat_f64_s(c)
	goto h
E:
	K = base.F64_add(base.F64_ceil(v), J)
	goto F
}
func Fn4127(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, g, aG, aH, z, aI, c, j, N, aJ, e, aK, aL, O, aM, aN int32
	var A, B, aO, P, C, Q, r, s, aP, R, aQ, aR, S, D, T, E int32
	var U, aS, F, aT, V, aU, aV, h, aW, t, aX, u, aY, v, aZ, G int32
	var k, W, X, Y, Z, H, aa, ab, ac, I, ad, ae, a0, o, af, ag int32
	var a1, a2, a3, d, ah, a4, a5, a6, a7, ai, a8, a9, aj, ba, bb, ak int32
	var al, bc, bd, be, am, bf, an, bg, l, bh, bi, bj, ao, ap, aq, bk int32
	var bl, i, bm, w, bn, x, bo, y, bp, J, n, ar, as, at, au, K int32
	var av, aw, ax, L, ay, az, bq, p, aA, aB, aC, br, bs, bt, aD, bu int32
	var bv, bw, bx, by, f, bz, bA, aE, bB, q int32
	_, _ = aL, aM
	aF = m.G0
	g = aF - 48
	m.G0 = g
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aG != 6 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = aH
	j = 0
o:
	switch base.I32_ctz(l1) {
	default:
	case 1, 3:
		goto p
	case 2, 4:
		goto q
	}
	m.StepsLeft = b - 1
	aD = Fn5357(m, 8492576)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, 2)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, aD)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	f = bw
b:
	if j == 0 {
		q = f
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bz&64 != 0 {
		q = f
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		q = f
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = f
g:
	m.G0 = g + 48
	m.StepsLeft = b
	return q
n:
	m.StepsLeft = b - 1
	z = Fn5118(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if z == 0 {
		q = 0
		goto g
	}
	c = z
	j = z
	goto o
a:
	m.StepsLeft = b
	return 0
p:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = c + 16
	if i&3 == 0 {
		n = i
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bm != 0 {
		goto r
	}
	aA = i - i
s:
	if bl == aA {
		goto t
	}
	aB = 2
	if l1 == aB {
		goto u
	}
	aC = aB
v:
	m.StepsLeft = b - 1
	Fn5335(m, aC, i)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = 0
	goto b
q:
	N = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	e = m.T0[aJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if e == 0 {
		goto w
	}
	aL = 11252652
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O != 0 {
		A = O
		goto x
	}
	m.StepsLeft = b - 1
	aM = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = aN
x:
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	aO = *(*int32)(unsafe.Add(a, _consts[120]))
	P = *(*int32)(unsafe.Add(a, uint32(B+(aO|A)<<2)))
	if P == -1 {
		goto k
	}
	C = B + P
	Q = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if Q == e {
		E = C
		goto l
	}
	r = C
	s = Q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aP != A {
		goto h
	}
	if s == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != aQ {
		goto h
	}
	m.StepsLeft = b - 1
	aR = Fn7207(m, s+16, e+16, R)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		E = r
		goto l
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if S == -1 {
		goto k
	}
	D = B + S
	T = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if T != e {
		r = D
		s = T
		goto y
	}
	E = D
l:
	U = E
z:
	if U == 0 {
		d = e
		goto i
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aS&64 != 0 {
		f = -1
		goto b
	}
	F = -1
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aT + F
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V == 0 {
		ap = F
		aq = e
		goto m
	}
	f = F
	goto b
m:
	m.StepsLeft = b - 1
	Fn5416(m, aq)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = ap
	goto b
i:
	ah = g + 8
	base.MemoryFill(m, ah, int32(0), int32(40))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a4&64 != 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 1
A:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = d
	m.StepsLeft = b - 1
	a6 = Fn320(m, g+8)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if ai != 0 {
		aj = ai
		goto C
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a8&64 != 0 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 + 1
D:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	aj = d
C:
	m.StepsLeft = b - 1
	ba = Fn5237(m, 11252652, aj)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto E
	}
	l = -1
j:
	m.StepsLeft = b - 1
	Fn326(m, g+8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bi&64 != 0 {
		f = l
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		f = l
		goto b
	}
	ap = l
	aq = d
	goto m
w:
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU != 0 {
		f = N
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = c + 16
	if h&3 == 0 {
		k = h
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aW != 0 {
		goto F
	}
	af = h - h
G:
	if aV == af {
		goto H
	}
	if l1 == 4 {
		goto I
	}
	ag = 2
J:
	m.StepsLeft = b - 1
	Fn5335(m, ag, h)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = N
	goto b
k:
	U = 0
	goto z
H:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a2&64 != 0 {
		d = c
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
	d = c
	goto i
e:
	af = o - h
	goto G
d:
	W = k + -5
	X = k + -4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	H = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = H
		goto K
	}
	ac = Z
	I = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a0 != 0 {
		ac = ae
		I = I + ad
		goto L
	}
	o = ae
	goto e
F:
	t = c + 17
	if t&3 == 0 {
		k = t
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aX == 0 {
		o = t
		goto e
	}
	u = c + 18
	if u&3 == 0 {
		k = u
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aY == 0 {
		o = u
		goto e
	}
	v = c + 19
	if v&3 == 0 {
		k = v
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aZ == 0 {
		o = v
		goto e
	}
	G = c + 20
	if G&3 != 0 {
		o = G
		goto e
	}
	k = G
	goto d
I:
	ag = 1
	goto J
B:
	am = 0
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	if bf != 0 {
		l = am
		goto j
	}
	if l1 == 4 {
		goto M
	}
	an = 2
N:
	m.StepsLeft = b - 1
	Fn5335(m, an, c+16)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	l = am
	goto j
E:
	ak = 8
	if l1 == 4 {
		goto O
	}
	al = ak
P:
	bc = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, g+ak, al)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = bd
	goto j
O:
	al = 2
	goto P
M:
	an = 1
	goto N
t:
	m.StepsLeft = b - 1
	bs = Fn495(m, l1, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = bs
	goto b
f:
	aA = p - i
	goto s
c:
	ar = n + -5
	as = n + -4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	au = ar + at
	K = as + at
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	aw = -2139062144
	if (16843008-av|av)&aw == aw {
		ar = au
		as = K
		goto Q
	}
	ax = au
	L = K
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	az = ax + ay
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bq != 0 {
		ax = az
		L = L + ay
		goto R
	}
	p = az
	goto f
r:
	w = c + 17
	if w&3 == 0 {
		n = w
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bn == 0 {
		p = w
		goto f
	}
	x = c + 18
	if x&3 == 0 {
		n = x
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bo == 0 {
		p = x
		goto f
	}
	y = c + 19
	if y&3 == 0 {
		n = y
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bp == 0 {
		p = y
		goto f
	}
	J = c + 20
	if J&3 != 0 {
		p = J
		goto f
	}
	n = J
	goto c
u:
	aC = 1
	goto v
}
func Fn4139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, i, o, p, q, r, s, k, F, G, t, l, u, v, H int32
	var w, I, J, K, x, L, y, N, O, g, f, P, z, Q, R, S int32
	var T, d, U, A, V, W, X, Y, Z, aa, ab, ac, j, ad, ae, af int32
	var B, ag, ah, ai, aj, ak, al, h, am, an, ao int32
	var c, C, n, D float64
	_, _ = W, am
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + E
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch o + -7 {
	case 0:
		g = i
		goto e
	default:
		s = i
		k = o
	case 3:
		goto j
	}
k:
	if k != 0 {
		t = s
		l = k
		goto l
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	t = 11252440
	l = G
l:
	u = l & 255
	switch u + -6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(u) < 3 {
		goto o
	}
	y = 0
	m.StepsLeft = b - 1
	Fn5351(m, y, 8489875, y)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ao + 28
e:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(P) {
		goto p
	}
	d = f
f:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch U + -1 {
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
		A = e
		goto g
	default:
	case 8:
		goto u
	}
	m.StepsLeft = b - 1
	Fn4136(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = p + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if r == 7 {
		g = q
		goto e
	}
	s = q
	k = r
	goto k
a:
	m.StepsLeft = b
	return 0
m:
	x = 0
	m.StepsLeft = b - 1
	Fn5351(m, x, 8414674, x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == 1 {
		goto v
	}
	w = 0
w:
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+52))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, v, e+w)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
v:
	w = 16
	goto w
o:
	if l&255 != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	z = Fn5221(m, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if R&64 != 0 {
		d = z
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + -1
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	d = T
	goto f
c:
	m.StepsLeft = b - 1
	am = Fn5250(m, d, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	Fn3616(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	h = ak
	goto c
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
x:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = 0
h:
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
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5253(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
r:
	h = 1
	goto c
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = Y
	goto c
g:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	W = Fn5247(m, d, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
q:
	A = 11253836
	goto g
y:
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
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), C)), c)
	if base.F64_lt(n, float64(0)) != 0 {
		goto B
	}
	D = n
C:
	j = base.I32_trunc_sat_f64_u(D)
	goto h
A:
	j = base.I32_trunc_sat_f64_s(c)
	goto h
B:
	D = base.F64_add(base.F64_ceil(n), C)
	goto C
i:
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if ah == 0 {
		h = j
		goto c
	}
	goto b
	goto b
}
func Fn4152(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, H, c, I, J, K, l, h, L, N, O, P, Q, R, S int32
	var T, f, e, q, U, r, V, W, X, Y, Z, i, aa, j, ab, ac int32
	var ad, s, ae, af, ag, ah, ai, aj, ak, n, al, t, am, u, an, ao int32
	var ap, v, aq, w, x, ar, y, z, A, as, at, au, av, B, k, aw int32
	var ax, C, ay, az, o, aA, D, aB, E, aC, aD, aE, F, aF, p, aG int32
	var aH, aI, d int32
	var aJ, aK int64
	G = m.G0
	g = G - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I + -7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 10 {
		y = c
		z = w
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	y = x + 8
	z = ar
m:
	A = z & 255
	switch A {
	case 0:
		B = 8464064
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
	av = Fn3416(m, A)
	a = m.M
	b = m.StepsLeft
	k = av
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, g)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = C
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ay)+12)) = -1
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aA == C {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
f:
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aF != 1 {
		d = F
		goto b
	}
	p = F
g:
	m.StepsLeft = b - 1
	aG = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aI
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+252))
	if N != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(O) < 1073741824 {
		f = h
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn118(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R == 0 {
		f = P
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto c
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + K
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l))) = aJ
	d = l1 + 28
	goto b
q:
	m.StepsLeft = b - 1
	ai = Fn4153(m, c, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	u = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	if ap != 0 {
		goto c
	}
	if ai == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aq == 1 {
		p = v
		goto g
	}
	d = v
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(q) < 2 {
		i = e
		goto j
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + -1
t:
	m.StepsLeft = b - 1
	r = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	i = r
j:
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(j))) = aK
	ac = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ac != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if ad != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ae == 1 {
		p = s
		goto g
	}
	d = s
	goto b
a:
	m.StepsLeft = b
	return 0
s:
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+56))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = Y
	goto j
u:
	m.StepsLeft = b - 1
	af = Fn5217(m, i, 0)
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
r:
	d = l1 + 28
	goto b
e:
	k = B
	goto d
o:
	B = 8477836
	goto e
n:
	k = 8481809
	goto d
p:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	k = au + 16
	goto d
}
func Fn4155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, g, p, l, q, G, H, c, I, J, n, r, s, K, h, L int32
	var N, O, P, Q, R, S, T, f, e, t, U, u, V, W, X, Y int32
	var Z, i, aa, j, ab, v, ac, ad, ae, w, af, ag, ah, ai, aj, ak int32
	var al, x, am, y, z, an, A, B, C, ao, ap, aq, ar, D, k, as int32
	var at, au, av, E, aw, o, ax, ay, az, d int32
	var aA, aB int64
	F = m.G0
	g = F - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if q == 0 {
		goto j
	}
	if q != 10 {
		c = l
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	c = G + 8
e:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I + -7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y != 10 {
		A = c
		B = y
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	B = an
m:
	C = B & 255
	switch C {
	case 0:
		D = 8464064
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
	ar = Fn3416(m, C)
	a = m.M
	b = m.StepsLeft
	k = ar
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+au)+12)) = -1
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	if av != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aw != 1 {
		d = E
		goto b
	}
	o = E
g:
	m.StepsLeft = b - 1
	ax = Fn3659(m, l0, o)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = ax
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
j:
	m.StepsLeft = b - 1
	Fn3627(m, p, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		c = 11252440
		goto e
	}
a:
	m.StepsLeft = b
	return 0
c:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = az
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+252))
	if N != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(O) < 1073741824 {
		f = h
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn118(m, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R == 0 {
		f = P
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 0
	goto c
k:
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + J
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(n))) = aA
	if r&65280 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
r:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	d = l1 + 28
	goto b
q:
	m.StepsLeft = b - 1
	aj = Fn4153(m, c, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if al != 0 {
		goto c
	}
	if aj == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if am == 1 {
		o = x
		goto g
	}
	d = x
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if e == 0 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(t) < 2 {
		i = e
		goto i
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + -1
u:
	m.StepsLeft = b - 1
	u = Fn5221(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	i = u
i:
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(j))) = aB
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ac + 1
	ad = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ad != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if ae != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if af == 1 {
		o = w
		goto g
	}
	d = w
	goto b
t:
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+56))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = Y
	goto i
v:
	m.StepsLeft = b - 1
	ag = Fn5217(m, i, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ai + 28
	goto b
s:
	d = l1 + 28
	goto b
f:
	k = D
	goto d
o:
	D = 8477836
	goto f
n:
	k = 8481809
	goto d
p:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	k = aq + 16
	goto d
}
func Fn4159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, e, ah, c, ai, aj, ak, al, am, g, n, an, G, H, o, I int32
	var j, k, ao, J, ap, aq, K, p, L, q, h, ar, r, s, as, N int32
	var t, u, v, O, P, Q, R, S, w, x, at, T, au, av, aw, ax int32
	var ay, f, az, aA, y, z, aB, U, A, B, C, V, W, X, Y, Z int32
	var D, E, aC, aa, aD, aE, aF, aG, d, ab, ac, ad, aH, F, ae, aI int32
	var l, aJ, af, aK, i, aL, aM, aN, aO int32
	var aP int64
	_ = ak
	ag = m.G0
	e = ag - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ai&10 == 0 {
		goto l
	}
	g = 11252608
m:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(n+(an|G)<<2)))
	if H == -1 {
		goto f
	}
	o = n + H
	I = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if I == c {
		q = o
		goto g
	}
	j = o
	k = I
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ao != G {
		goto e
	}
	if k == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != ap {
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn7207(m, k+16, c+16, J)
	a = m.M
	b = m.StepsLeft
	if aq == 0 {
		q = j
		goto g
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if K == -1 {
		goto f
	}
	p = n + K
	L = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if L != c {
		j = p
		k = L
		goto n
	}
	q = p
g:
	h = q
o:
	if h != 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, _consts[104]))
	r = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if c == r {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != as {
		goto q
	}
	N = 16
	t = 0
	if s == t {
		w = t
		goto h
	}
	u = c + N
	v = r + N
	O = s
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P != Q {
		goto s
	}
	R = 1
	S = O + -1
	if S != 0 {
		u = u + R
		v = v + R
		O = S
		goto r
	}
	w = t
h:
	if w == 0 {
		goto c
	}
q:
	x = 11252440
	switch l2 + -1 {
	case 0:
		goto t
	default:
	case 2, 4:
		d = x
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	if at&2 != 0 {
		goto u
	}
	T = 8581403
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	m.StepsLeft = b - 1
	Fn5343(m, 2, 8523541, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if l2 != 2 {
		d = x
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	if av != 0 {
		d = x
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn5226(m, g, c, 11252440)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	i = aw
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aL))) = i
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 12
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 32
	m.StepsLeft = b
	return aO + 28
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aj&16 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ak = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
w:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = am
	goto m
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4788(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto i
a:
	switch l2 {
	case 0, 3:
		goto x
	default:
		i = d
		goto d
	}
t:
	m.StepsLeft = b - 1
	aF = Fn5228(m, g, c, 11252440)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	i = aF
	goto d
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ay != 12 {
		d = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if az == 0 {
		goto y
	}
	d = f
	goto a
f:
	h = 0
	goto o
s:
	w = P - Q
	goto h
u:
	T = 8569557
	goto v
y:
	aA = *(*int32)(unsafe.Add(a, _consts[104]))
	y = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if c == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != aB {
		goto z
	}
	U = 16
	A = 0
	if z == A {
		D = A
		goto j
	}
	B = c + U
	C = y + U
	V = z
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if W != X {
		goto B
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		B = B + Y
		C = C + Y
		V = Z
		goto A
	}
	D = A
j:
	if D == 0 {
		goto c
	}
z:
	E = 11252440
	switch l2 + -1 {
	case 0:
		goto C
	default:
	case 2, 4:
		d = E
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	if aC&2 != 0 {
		goto D
	}
	aa = 8581403
E:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	m.StepsLeft = b - 1
	Fn5343(m, 2, 8523541, e+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if l2 != 2 {
		d = E
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE != 0 {
		d = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	i = f
	goto d
B:
	D = W - X
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	i = f
	goto d
D:
	aa = 8569557
	goto E
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ab&65280 == 0 {
		l = d
		goto k
	}
	if ab&255 != 10 {
		F = d
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = ac + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aH == 0 {
		l = ad
		goto k
	}
	F = ad
F:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aI + 1
	l = F
k:
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = l0 + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(af))) = aP
	goto i
}
func Fn4201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, l, G, H, g, u, v, I, J, h, K, L, c, N int32
	var w, O, x, j, P, Q, y, R, n, e, S, T, o, U, V, W int32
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
	if G != 12 {
		g = l
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	g = H
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if I != 0 {
		h = v
		goto i
	}
	m.StepsLeft = b - 1
	Fn3627(m, u, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 11252440
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch N + -8 {
	case 0:
		x = g
		goto d
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn3875(m, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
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
	C = am + -1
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
	Fn5094(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return as + 28
a:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P != 6 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	n = Q
	e = 0
m:
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	m.StepsLeft = b - 1
	o = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 1, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+20))
	m.StepsLeft = b - 1
	f = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 1, d, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f != c {
		goto o
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Y != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if Z != 1 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	m.StepsLeft = b - 1
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ag&64 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if O != 8 {
		goto k
	}
	x = w + 8
	goto d
l:
	m.StepsLeft = b - 1
	y = Fn5123(m, h)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = y
	e = y
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	z = K & 3
	if z == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ae&33554431 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3626(m, c, p, q, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ad != 15 {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
o:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac == 0 {
		p = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, C, d, U, V, o, f, W, p, g, X, e, D, E, Y int32
	var q, Z, aa, ab, ac, ad, r, ae, s, af, F, ag, ah, ai, aj, G int32
	var ak, h, H, al, am, I, J, an, t, j, u, ao, K, L, v, N int32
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
	if U != W {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p < 16 {
		goto k
	}
	g = d + p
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
		goto e
	}
	if D&128 != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	if E != 0 {
		q = E
		goto m
	}
	m.StepsLeft = b - 1
	Y = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	q = Y
m:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Z != q {
		goto n
	}
	r = 1
f:
	if r != 0 {
		goto e
	}
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae != 8 {
		goto o
	}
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
a:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aG + 28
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
	if z != 0 {
		goto p
	}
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
	if i != c {
		goto q
	}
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
	Fn5410(m, n)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
k:
	if 0 < p {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(H) < 2 {
		t = h
		goto r
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if al&64 != 0 {
		I = h
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + -1
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = am
s:
	m.StepsLeft = b - 1
	J = Fn5221(m, I)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	t = J
r:
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(u+(ao|K)<<2)))
	if L == -1 {
		goto g
	}
	v = u + L
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == j {
		x = v
		goto h
	}
	k = v
	l = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ap != K {
		goto d
	}
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != aq {
		goto d
	}
	m.StepsLeft = b - 1
	ar = Fn7207(m, l+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		x = k
		goto h
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P == -1 {
		goto g
	}
	w = u + P
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q != j {
		k = w
		l = Q
		goto t
	}
	x = w
h:
	y = x
u:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
e:
	G = o & 3
	if G == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3626(m, c, g, e, G)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aa&8 == 0 {
		r = 0
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	ad = Fn3122(m, ac, q)
	a = m.M
	b = m.StepsLeft
	r = ad
	goto f
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&128 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
v:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		goto w
	}
b:
	m.StepsLeft = b
	return 0
g:
	y = 0
	goto u
i:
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
	Fn3626(m, c, A, B, S)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
p:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aD != 15 {
		A = z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
q:
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if aC == 0 {
		A = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, H, l, t, u, I, h, v, J, K, c, i, w, L, x int32
	var j, N, O, y, P, n, e, Q, R, o, S, T, U, f, V, W int32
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
	if t != 12 {
		h = l
		v = t
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	h = u
	v = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + K
	i = l0 + J
	switch v&255 + -8 {
	case 0:
		x = h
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
	C = ai + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aj)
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
	E = an + -1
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
	Fn5094(m, q)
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
d:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if N != 6 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	n = O
	e = 0
m:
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
	if o != 0 {
		goto n
	}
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
	if f != c {
		goto o
	}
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
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto k
	}
	x = w + 8
	goto d
l:
	m.StepsLeft = b - 1
	y = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		n = y
		e = y
		goto m
	}
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto b
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 15 {
		z = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
o:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if aa == 0 {
		z = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, c, p, W, k, B, C, X, D, d, Y, f, Z, q int32
	var g, aa, e, E, F, ab, r, ac, ad, ae, af, ag, s, ah, t, ai int32
	var G, aj, ak, al, am, an, ao, h, H, ap, aq, I, J, ar, u, j int32
	var v, as, K, L, w, N, l, n, at, O, au, av, P, x, Q, y int32
	var z, R, aw, ax, A, ay, az, aA, i, aB, aC, o, aD, aE, aF, aG int32
	var aH, S, aI int32
	var aJ int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + V
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + W
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch B + -8 {
	case 0:
		D = k
		goto f
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	Fn3875(m, k, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
a:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aI + 28
c:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	m.StepsLeft = b - 1
	A = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 2, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if A != 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	m.StepsLeft = b - 1
	i = m.T0[aA].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 2, f, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if i != c {
		goto m
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aC != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD != 1 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(i))) = aJ
	m.StepsLeft = b - 1
	Fn5410(m, o)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
o:
	if 0 < q {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(H) < 2 {
		u = h
		goto p
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		I = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + -1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = aq
q:
	m.StepsLeft = b - 1
	J = Fn5221(m, I)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	u = J
p:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(v+(as|K)<<2)))
	if L == -1 {
		goto g
	}
	w = v + L
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N == j {
		y = w
		goto h
	}
	l = w
	n = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if at != K {
		goto e
	}
	if n == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != au {
		goto e
	}
	m.StepsLeft = b - 1
	av = Fn7207(m, n+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		y = l
		goto h
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if P == -1 {
		goto g
	}
	x = v + P
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q != j {
		l = x
		n = Q
		goto r
	}
	y = x
h:
	z = y
s:
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto a
t:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&128 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = T + U
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y != Z {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q < 16 {
		goto o
	}
	g = d + q
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&7296 == 0 {
		goto a
	}
	if E&128 != 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, _consts[123]))
	if F != 0 {
		r = F
		goto x
	}
	m.StepsLeft = b - 1
	ab = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	r = ab
x:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ac != r {
		goto y
	}
	s = 1
i:
	if s != 0 {
		goto a
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 8 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if G&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if X != 8 {
		goto d
	}
	D = C + 8
	goto f
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ad&8 == 0 {
		s = 0
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	ag = Fn3122(m, af, r)
	a = m.M
	b = m.StepsLeft
	s = ag
	goto i
b:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto v
g:
	z = 0
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto a
l:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if aH != 15 {
		S = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
m:
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if aG == 0 {
		S = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4245(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, r, ai, G, aj, H, f, ak, al, am, g, an, h, ao, ap, j int32
	var aq, d, I, ar, as, k, l, at, au, s, av, J, t, u, v, K int32
	var L, N, O, P, w, aw, x, y, ax, Q, R, z, S, n, o, ay int32
	var T, az, aA, U, A, V, B, p, aB, aC, aD, W, X, aE, aF, aG int32
	var aH, aI, aJ, c, aK, aL, aM, i, Y, aN, aO, e, Z, aa, ab, aP int32
	var C, ac, aQ, q, aR, ad, aS, D, E, aT, ae, aU, aV, F, aW, af int32
	var aX, ag, aY, aZ, a0 int32
	var a1, a2 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch ai + -8 {
	case 0:
		H = r
		goto g
	default:
	case 2:
		goto n
	}
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if aW == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = aX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn5094(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a0 + 28
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + -1
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if ae&65280 == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aU + 1
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z&65280 == 0 {
		q = e
		goto i
	}
	if Z&255 != 10 {
		C = e
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aa + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+17)))
	if aP == 0 {
		q = ab
		goto i
	}
	C = ab
q:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
	q = C
i:
	a2 = *(*int64)(unsafe.Add(a, uint32(q)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = l0 + aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(ad))) = a2
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	c = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, aG, 3, g, l0+aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+aL {
		e = c
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aM != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y != 1 {
		goto p
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(c))) = a1
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	goto a
j:
	X = f + W
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if aE != 0 {
		e = X
		goto b
	}
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = al + am
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak != an {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= h {
		W = h
		goto j
	}
	if h < 1 {
		goto r
	}
	if h&2 == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	W = ap
	goto j
n:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if aj != 8 {
		goto o
	}
	H = G + 8
	goto g
r:
	j = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if j == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if h == -1 {
		x = j
		goto s
	}
	I = -2 - h
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(ar*24) <= uint32(I) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = as + I
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == d {
		e = k
		goto b
	}
	if l == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at != au {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != av {
		goto d
	}
	J = 16
	t = 0
	if s == t {
		w = t
		goto k
	}
	u = l + J
	v = d + J
	K = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if L != N {
		goto u
	}
	O = 1
	P = K + -1
	if P != 0 {
		u = u + O
		v = v + O
		K = P
		goto t
	}
	w = t
k:
	if w == 0 {
		e = k
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	x = aw
s:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y+(ax|Q)<<2)))
	if R == -1 {
		goto l
	}
	z = y + R
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if S == d {
		B = z
		goto m
	}
	n = z
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ay != Q {
		goto f
	}
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != az {
		goto f
	}
	m.StepsLeft = b - 1
	aA = Fn7207(m, o+16, d+16, T)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		B = n
		goto m
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto l
	}
	A = y + U
	V = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if V != d {
		n = A
		o = V
		goto v
	}
	B = A
m:
	p = B
w:
	if p == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC - p + -2
	e = p
	goto b
u:
	w = L - N
	goto k
l:
	p = 0
	goto w
e:
	m.StepsLeft = b
	return 0
}
func Fn4248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aj, ak, al, g, am, h, an, ao, j, ap, d, G, aq, ar, k int32
	var l, as, at, s, au, H, t, u, v, I, J, K, L, N, w, av int32
	var x, y, aw, O, P, z, Q, n, o, ax, R, ay, az, S, A, T int32
	var B, p, aA, aB, U, V, aC, f, W, X, Y, aD, C, Z, aE, q int32
	var aF, aa, aG, aH, aI, aJ, aK, aL, c, aM, aN, ab, ac, ad, aO, D int32
	var ae, aP, r, aQ, af, aR, aS, i, ag, aT, aU, E, F, aV, ah, aW int32
	var aX, ai int32
	var aY, aZ, a0 int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = ak + al
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj != am {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= h {
		U = h
		goto k
	}
	if h < 1 {
		goto l
	}
	if h&2 == 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	U = ao
k:
	V = e + U
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aC == 0 {
		goto a
	}
	f = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if W&65280 == 0 {
		q = f
		goto f
	}
	if W&255 != 10 {
		C = f
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = X + 8
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if aD == 0 {
		q = Y
		goto f
	}
	C = Y
m:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
	q = C
f:
	aY = *(*int64)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = l0 + aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(aa))) = aY
	ai = l1
n:
	m.StepsLeft = b
	return ai + 28
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	m.StepsLeft = b - 1
	c = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e, aI, 3, g, l0+aJ)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+aN {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab&65280 == 0 {
		r = c
		goto g
	}
	if ab&255 != 10 {
		D = c
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ac + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+17)))
	if aO == 0 {
		r = ad
		goto g
	}
	D = ad
q:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aP + 1
	r = D
g:
	aZ = *(*int64)(unsafe.Add(a, uint32(r)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = l0 + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(af))) = aZ
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = aX
	goto n
l:
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if h == -1 {
		x = j
		goto r
	}
	G = -2 - h
	aq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(aq*24) <= uint32(G) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = ar + G
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l == d {
		f = k
		goto d
	}
	if l == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as != at {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != au {
		goto c
	}
	H = 16
	t = 0
	if s == t {
		w = t
		goto h
	}
	u = l + H
	v = d + H
	I = s
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J != K {
		goto t
	}
	L = 1
	N = I + -1
	if N != 0 {
		u = u + L
		v = v + L
		I = N
		goto s
	}
	w = t
h:
	if w == 0 {
		f = k
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	x = av
r:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y+(aw|O)<<2)))
	if P == -1 {
		goto i
	}
	z = y + P
	Q = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Q == d {
		B = z
		goto j
	}
	n = z
	o = Q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ax != O {
		goto e
	}
	if o == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R != ay {
		goto e
	}
	m.StepsLeft = b - 1
	az = Fn7207(m, o+16, d+16, R)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		B = n
		goto j
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S == -1 {
		goto i
	}
	A = y + S
	T = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if T != d {
		n = A
		o = T
		goto u
	}
	B = A
j:
	p = B
v:
	if p == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aB - p + -2
	f = p
	goto d
t:
	w = J - K
	goto h
i:
	p = 0
	goto v
p:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aS != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag != 1 {
		goto w
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU == 0 {
		goto b
	}
o:
	m.StepsLeft = b
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + -1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if ah&65280 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aW + 1
	goto b
}
func Fn4306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, U, V, c, A, W, o, B, C, X, D, d, Y, f, Z, p int32
	var g, aa, e, E, F, ab, q, ac, ad, ae, af, ag, r, ah, s, ai int32
	var G, aj, ak, al, am, an, h, H, ao, ap, I, J, aq, t, j, u int32
	var ar, K, L, v, N, k, l, as, O, at, au, P, w, Q, x, y int32
	var R, av, aw, z, ax, ay, az, i, aA, aB, n, aC, aD, aE, aF, aG int32
	var S, aH int32
	var aI int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + V
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + W
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch B + -8 {
	case 0:
		D = o
		goto f
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aH + 28
c:
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+36))
	m.StepsLeft = b - 1
	z = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, R, 5, f)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if z != 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	m.StepsLeft = b - 1
	i = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, R, 5, f, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if i != c {
		goto m
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aB != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if aC != 1 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(i))) = aI
	m.StepsLeft = b - 1
	Fn5410(m, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
o:
	if 0 < p {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(H) < 2 {
		t = h
		goto p
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ao&64 != 0 {
		I = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + -1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = ap
q:
	m.StepsLeft = b - 1
	J = Fn5221(m, I)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	t = J
p:
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	L = *(*int32)(unsafe.Add(a, uint32(u+(ar|K)<<2)))
	if L == -1 {
		goto g
	}
	v = u + L
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == j {
		x = v
		goto h
	}
	k = v
	l = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if as != K {
		goto e
	}
	if l == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != at {
		goto e
	}
	m.StepsLeft = b - 1
	au = Fn7207(m, l+16, j+16, O)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		x = k
		goto h
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if P == -1 {
		goto g
	}
	w = u + P
	Q = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if Q != j {
		k = w
		l = Q
		goto r
	}
	x = w
h:
	y = x
s:
	if y == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	goto a
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&128 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = T + U
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y != Z {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p < 16 {
		goto o
	}
	g = d + p
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aa == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&7296 == 0 {
		goto a
	}
	if E&128 != 0 {
		goto w
	}
	F = *(*int32)(unsafe.Add(a, _consts[123]))
	if F != 0 {
		q = F
		goto x
	}
	m.StepsLeft = b - 1
	ab = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	q = ab
x:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ac != q {
		goto y
	}
	r = 1
i:
	if r != 0 {
		goto a
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 8 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if G&65280 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if X != 8 {
		goto d
	}
	D = C + 8
	goto f
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ad&8 == 0 {
		r = 0
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	m.StepsLeft = b - 1
	ag = Fn3122(m, af, q)
	a = m.M
	b = m.StepsLeft
	r = ag
	goto i
b:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto v
g:
	y = 0
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	goto a
l:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aG != 15 {
		S = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
m:
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	if aF == 0 {
		S = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
}
func Fn4366(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch Y + -6 {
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
	Fn5351(m, z, 8472805, z)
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
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ag)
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
	if c != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn3612(m, d, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ao == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ap + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	ai = Fn3160(m, d, x, 0)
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
		goto n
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as != 2 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 == 0 {
		E = p
		goto o
	}
	at = *(*int32)(unsafe.Add(a, _consts[112]))
	au = *(*int32)(unsafe.Add(a, uint32(at+p)))
	E = au
o:
	if E != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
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
	G = ay + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, az)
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
	if f != d {
		goto p
	}
	t = I
	i = H
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = j + aH + 3
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI == 1 {
		U = R
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(S) < uint32(j) {
		goto r
	}
	T = j
s:
	U = aJ + R - T
q:
	u = U << 4
	aK = *(*int32)(unsafe.Add(a, _consts[110]))
	v = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(u) <= uint32(aK-v) {
		goto t
	}
	m.StepsLeft = b - 1
	aL = Fn3574(m, u)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = aL
	V = i | 262144
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	m.StepsLeft = b
	return l1 + 28
i:
	m.StepsLeft = b - 1
	Fn3613(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
p:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aD&1 == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if J != 0 {
		goto w
	}
	Q = 0
x:
	if Q == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = aG
	i = H
	goto h
c:
	Q = h
	goto x
v:
	O = f
y:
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
		goto y
	}
	h = P
	goto c
w:
	K = J + 1
	r = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = K + -1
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
		goto z
	}
	h = N
	goto c
r:
	T = S
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[111])) = v + u
	e = v
	V = i
	goto u
}
func Fn4375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, l, Q, R, v, S, d, f, T, U, V, W, X, n, w, Y int32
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
	if Q != 6 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	d = R
	f = 0
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if T&10 == 0 {
		goto m
	}
	n = 11252608
n:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w != 0 {
		o = w
		goto o
	}
	m.StepsLeft = b - 1
	Y = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = Z
o:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	x = *(*int32)(unsafe.Add(a, uint32(p+(aa|o)<<2)))
	if x == -1 {
		goto f
	}
	q = p + x
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if y == d {
		s = q
		goto g
	}
	i = q
	j = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ab != o {
		goto d
	}
	if j == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != ac {
		goto d
	}
	m.StepsLeft = b - 1
	ad = Fn7207(m, j+16, d+16, z)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		s = i
		goto g
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if A == -1 {
		goto f
	}
	r = p + A
	B = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if B != d {
		i = r
		j = B
		goto p
	}
	s = r
g:
	g = s
q:
	if f == 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ae&64 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	C = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
e:
	if g != 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = ah
h:
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aC
k:
	m.StepsLeft = b - 1
	v = Fn5123(m, l)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		d = v
		f = v
		goto l
	}
b:
	m.StepsLeft = b
	return 0
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if U&16 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	V = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
t:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = X
	goto n
f:
	g = 0
	goto q
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai != 12 {
		k = g
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	k = aj
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ak&1 == 0 {
		goto v
	}
	c = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch an + -3 {
	case 0:
		goto c
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	default:
	}
E:
	e = 0
a:
	h = e ^ 1
	goto h
v:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if D != 10 {
		E = D
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	E = am
F:
	h = base.B2i32(1 < uint32(E&255))
	goto h
x:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.B2i32(aA != 0)
	goto a
c:
	e = 1
	goto a
y:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(u, u) != 0 {
		O = u
		goto G
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aI = *(*float64)(unsafe.Add(a, uint32(c)))
	O = aI
G:
	if base.F64_ne(O, float64(0)) != 0 {
		goto c
	}
	goto E
z:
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
A:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	e = base.B2i32(ax != 0)
	goto a
B:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if at == 50 {
		goto c
	}
	m.StepsLeft = b - 1
	au = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	e = au
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e = base.B2i32(aq != 0)
	goto a
D:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	c = ao + 8
	goto w
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 18 {
		goto H
	}
	if H == 34 {
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h&1 != 0 {
		goto J
	}
	I = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = I
	m.StepsLeft = b
	return l1 + 28
i:
	m.StepsLeft = b - 1
	aG = Fn3659(m, l0, N)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	m.StepsLeft = b
	return aG
j:
	m.StepsLeft = b
	return L
I:
	if h&1 != 0 {
		goto L
	}
	m.StepsLeft = b
	return l1 + 56
H:
	if h&1 == 0 {
		goto M
	}
	m.StepsLeft = b
	return l1 + 56
J:
	I = 3
	goto K
M:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aE != 1 {
		L = J
		goto j
	}
	N = J
	goto i
L:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aF == 1 {
		N = K
		goto i
	}
	L = K
	goto j
}
func Fn4493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, i, c, j, k, f, p, F, G, H, I, q, J, r, K int32
	var s, L, N, t, u, v, O, P, Q, R, w, S, T, U, V, W int32
	var x, X, y, z, Y, h, A, B, Z, aa, ab, l, ac, ad, g, ae int32
	var C, af, ag, ah, ai, aj, d, ak, al, am, an, n, ao, ap, aq, ar int32
	var as, o, D, at, au int32
	_ = S
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	e = l2<<4 | 8
	i = l2 + 1
	c = E
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)+96))
	f = k + e
	p = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	if uint32(p) <= uint32(l3) {
		goto d
	}
	if c == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3652(m, l0, l3, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+64))
	I = *(*int32)(unsafe.Add(a, uint32(k+e+-4)))
	q = H + I*28
	J = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if J != 1 {
		o = q
		goto c
	}
	D = q
i:
	m.StepsLeft = b - 1
	at = Fn3659(m, l0, D)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return at
c:
	m.StepsLeft = b
	return o
h:
	ak = *(*int32)(unsafe.Add(a, _consts[124]))
	if ak == -1 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[113]))
	if l0 != al {
		goto e
	}
	m.StepsLeft = b - 1
	Fn389(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn3652(m, l0, l3, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ao&1 == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[92])) = ap
	m.StepsLeft = b - 1
	Fn3236(m, n, 1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(r) <= uint32(l3) {
		goto k
	}
	if c == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if K == 11250240 {
		d = c
		goto b
	}
	s = k + e
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s
	u = N
	v = L
m:
	O = *(*int32)(unsafe.Add(a, uint32(u)+64))
	P = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+P*28)+4))
	m.StepsLeft = b - 1
	Fn3652(m, l0, l3, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = l0 + Q
	S = 640
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int32)(unsafe.Add(a, _consts[2])) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = -1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)+64))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	x = V + W*28
	X = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if X == 1 {
		D = x
		goto i
	}
	o = x
	goto c
a:
	m.StepsLeft = b
	return 0
b:
	e = e + -16
	i = i + -1
	c = d
	goto g
k:
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(y) <= uint32(l3) {
		d = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+64))
	Y = *(*int32)(unsafe.Add(a, uint32(z+y*28)+4))
	h = l0 + Y
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A == -1 {
		goto f
	}
	B = z + A*28
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+26)))
	if Z&6 == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	Fn5095(m, l0+aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l == 0 {
		d = c
		goto b
	}
	if c == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ac == 11250240 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(ad == 11250568) == 0 {
		goto p
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	C = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = c
	goto b
l:
	t = f
	u = j
	v = r
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	d = l
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn3374(m, c, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = c
	goto b
q:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag&-1008 != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = c
	goto b
j:
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
r:
	m.StepsLeft = b - 1
	ar = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = ar
	goto c
}
func Fn4563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ab, c, ac, i, z, n, d, ad, ae, A, af, B, C, ag, o int32
	var D, p, q, r, j, k, E, s, F, G, ah, t, f, H, ai, aj int32
	var I, ak, al, J, K, am, L, an, N, O, P, Q, R, u, S, T int32
	var U, g, l, v, w, x, V, W, ao, h, y, X, ap, aq, Y, ar int32
	var as, Z, at, aa int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(e) <= uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	z = e - c
	if uint32(e) < uint32(z) {
		goto d
	}
	n = z
e:
	m.StepsLeft = b - 1
	d = Fn5201(m, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	m.StepsLeft = b - 1
	Fn5205(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = 4
	C = l0 + c<<(uint(B)%32)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = ag + o<<(uint(B)%32)
	if uint32(i) < uint32(e) {
		goto f
	}
	P = c
	Q = o
	R = D
	u = C + 48
g:
	S = 0
	T = e - P
	if uint32(e) < uint32(T) {
		goto h
	}
	U = T
i:
	g = S
	l = Q
	v = U
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto k
	}
	w = R + g
	x = *(*int32)(unsafe.Add(a, uint32(u+g+8)))
	if x != 0 {
		goto l
	}
	Z = 1
m:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = Z
	g = g + 16
	l = l + 1
	v = v + -1
	goto j
b:
	m.StepsLeft = b
	return l1 + 28
c:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = l0 + at
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(aa))) = 10170688
	goto b
d:
	n = 0
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	if uint32(c) < uint32(i) {
		goto n
	}
	p = c
o:
	q = o
	r = p - c
	j = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = D + j
	if r == 0 {
		goto q
	}
	E = C + j
	s = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if s != 0 {
		goto r
	}
	J = 1
s:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = J
	q = q + 1
	r = r + -1
	j = j + 16
	goto p
n:
	p = i
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)+56))
	L = 4
	an = *(*int32)(unsafe.Add(a, uint32(K)+44))
	N = c - i
	if uint32(c) < uint32(N) {
		goto t
	}
	O = N
u:
	P = p
	Q = q
	R = k
	u = l0 + am<<(uint(L)%32) + an<<(uint(L)%32) + O<<4 + 48
	goto g
r:
	F = E + 48
	if s&255 != 10 {
		t = s
		f = F
		goto v
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+16))
	t = ah
	f = G + 8
v:
	if t&65280 == 0 {
		I = t
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = aj
w:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	*(*int32)(unsafe.Add(a, uint32(k+4))) = ak
	J = I
	goto s
t:
	O = 0
	goto u
h:
	U = S
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	goto b
l:
	V = u + g
	if x&255 != 10 {
		h = V
		y = x
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	ao = *(*int32)(unsafe.Add(a, uint32(W)+16))
	h = W + 8
	y = ao
x:
	if y&65280 == 0 {
		Y = y
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = aq
y:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ar
	Z = Y
	goto m
}
func Fn4642(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	if L == 0 {
		goto l
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if N&6 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if P == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Q + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if T&6 == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if V == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	x = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D != 10 {
		c = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	c = E + 8
	goto a
m:
	j = l0 + e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if s == 0 {
		goto n
	}
	if s != 10 {
		c = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	c = F + 8
	goto a
n:
	m.StepsLeft = b - 1
	Fn4129(m, e, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if H != 10 {
		d = k
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	d = I + 8
	goto b
o:
	l = l0 + f
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t == 0 {
		goto p
	}
	if t != 10 {
		d = l
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	d = J + 8
	goto b
p:
	m.StepsLeft = b - 1
	Fn4129(m, f, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	d = 11252440
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, _consts[125]))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+ab<<2)))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, r, c, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ae&6 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ah + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
f:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ak&6 == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if am&6 == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ao == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return as + 28
}
func Fn4775(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, l, e, u, A, v, B, L, n, g, N, C, O, P, Q, D int32
	var d, o, R, E, S, T, U, h, i, V, W, X, c, p, q, Y int32
	var f, Z, aa, w, ab, ac, ad, ae, af, F, ag, j, ah, ai, r, k int32
	var x, aj, G, ak, al, H, am, an, ao, s, ap, aq, t, y, ar, I int32
	var as, at, z, J, au, av int32
	_ = ae
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = l0 + K
	e = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(A) < uint32(e) {
		goto g
	}
	v = A
h:
	B = *(*int32)(unsafe.Add(a, uint32(u)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if L&4 == 0 {
		goto i
	}
	n = B + e<<4
	g = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != g {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if O != 1 {
		z = C
		goto d
	}
	J = C
l:
	m.StepsLeft = b - 1
	au = Fn3659(m, l0, J)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	m.StepsLeft = b
	return au
g:
	v = e
	goto h
d:
	m.StepsLeft = b
	return z
c:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if Z == 0 {
		s = f
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa != 10 {
		j = f
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if ab == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	ae = Fn3636(m, f, c, 8, int32(uint32(ad)>>31))
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = at + 28
	goto d
i:
	d = B + e*24
	o = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != o {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = l1 + R
	S = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if S == 1 {
		J = E
		goto l
	}
	z = E
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	c = n
	p = D
	q = 4
	goto c
k:
	P = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if P != 0 {
		goto p
	}
	n = n + 16
	g = g + 1
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = o + 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + U
	i = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if i != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	c = d
	p = h
	q = 4
	goto c
o:
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if T != 0 {
		goto q
	}
	d = d + 24
	o = o + 1
	goto n
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if W&64 != 0 {
		c = d
		p = h
		q = 6
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	c = d
	p = h
	q = 262
	goto c
e:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap != 10 {
		t = c
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aq + 8
s:
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	if I&65280 == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = as + 1
	goto a
f:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ah != 10 {
		r = c
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	r = ai + 8
t:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if G&65280 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
u:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	H = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto a
m:
	F = w + 8
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if ag == 0 {
		s = F
		goto e
	}
	j = F
	goto f
b:
	m.StepsLeft = b
	return 0
v:
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if an&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, l, E, d, o, F, g, G, H, I, J, K, L, N, n int32
	var p, q, O, r, s, h, i, P, e, Q, t, u, R, S, v, w int32
	var T, U, V, W, X, j, x, Y, y, Z, aa, ab, ac, k, z, ad int32
	var A, B, ae, af, ag, ah, ai, aj, ak, al, am, an, C, f int32
	var ao int64
	_, _, _, _ = H, J, U, Z
	D = m.G0
	c = D - 64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != 0 {
		goto f
	}
	d = c + 40
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if o&65280 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
h:
	g = l0 + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if G&1 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	H = Fn5175(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if L != 5 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 4 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto b
	}
	if n&1 == 0 {
		goto k
	}
	p = n & -2
	q = p + 8
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	r = q
	s = q + O<<2
l:
	h = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(h) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if P&32 != 0 {
		h = h + 4
		goto m
	}
	ao = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ao
	m.StepsLeft = b - 1
	e = Fn4904(m, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 16
	u = e + t
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	v = S + t
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if T&1 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	U = Fn4906(m, w, c+60, c+56, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	W = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	m.StepsLeft = b - 1
	Fn5353(m, 8478747, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	j = 2147483647
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		f = j
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		f = j
		goto c
	}
	if x&128 == 0 {
		B = j
		goto e
	}
	C = j
o:
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	f = C
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
f:
	d = l1
	goto g
i:
	m.StepsLeft = b - 1
	J = Fn5177(m, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	ah = Fn3634(m, l0, g, int32(uint32(ag)>>31))
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5095(m, g)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto b
k:
	r = l0 + 24
	s = l0 + 28
	goto l
e:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = B
	goto c
n:
	m.StepsLeft = b - 1
	Z = Fn4906(m, w, c+60, c+56, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	ab = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	m.StepsLeft = b - 1
	Fn5353(m, 8478903, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = -2147483648
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z&64 != 0 {
		f = k
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		f = k
		goto c
	}
	if z&128 != 0 {
		C = k
		goto o
	}
	B = k
	goto e
p:
	if d != c+40 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+40)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5064(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, c, l, aP, aQ, y, aR, aS, g, i, q, R, S, aT, T int32
	var aU, aV, aW, n, z, U, aX, V, aY, aZ, a0, r, W, X, a1, Y int32
	var a2, s, a3, a4, a5, a6, Z, a7, aa, ab, A, B, C, a8, a9, ac int32
	var ad, ae, D, af, ba, ag, ah, E, F, G, bb, bc, ai, aj, ak, H int32
	var bd, al, be, am, an, bf, o, bg, bh, bi, bj, h, j, bk, ao, ap int32
	var bl, bm, aq, bn, t, ar, bo, bp, bq, d, br, u, bs, v, bt, as int32
	var w, bu, I, k, at, au, av, aw, J, ax, ay, az, K, aA, aB, bv int32
	var p, x, aC, L, N, O, aD, aE, aF, aG, aH, P, aI, Q, bw, bx int32
	var by, bz, bA, aJ, bB, bC, bD, e, bE, bF, aK, bG, aL, bH, aM, aN int32
	var bI int32
	_, _ = bo, bC
	f = 0
	aO = m.G0
	c = aO - 64
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aP != 515 {
		e = f
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if aQ&1 != 0 {
		e = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aR != 64 {
		e = f
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if aS != 6 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(y)+8))
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = *(*int32)(unsafe.Add(a, _consts[104]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+256))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if q != aT {
		n = q
		z = R
		goto g
	}
	T = 16
	m.StepsLeft = b - 1
	aU = Fn5150(m, i+T, q, S+T, q)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto p
	}
	s = 1
e:
	if s != 2 {
		e = f
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if a4 != 64 {
		e = f
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if a5 != 64 {
		e = f
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if a6 != 6 {
		e = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if a7 != 3 {
		e = f
		goto a
	}
	aa = Z + 16
	ab = 8408102
	if aa != ab {
		goto q
	}
	D = 0
h:
	if D == 0 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ba != 3 {
		e = f
		goto a
	}
	ag = af + 16
	ah = 8407513
	if ag != ah {
		goto s
	}
	H = 0
i:
	if H != 0 {
		e = f
		goto a
	}
r:
	bd = *(*int32)(unsafe.Add(a, _consts[126]))
	if bd == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if be == 3 {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	an = am + 8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if bf != 6 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(an)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bg&64 != 0 {
		h = o
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bh + 1
	h = o
j:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bk != 3 {
		goto f
	}
	ao = j + 16
	ap = 3
	m.StepsLeft = b - 1
	bl = Fn5150(m, ao, ap, 8408102, ap)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto w
	}
	t = 0
k:
	ar = *(*int32)(unsafe.Add(a, _consts[127]))
	if ar == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bo = Fn4906(m, ar, c+60, c+56, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d&3 == 0 {
		k = d
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if br != 0 {
		goto y
	}
	x = d - d
z:
	if bq != x {
		goto l
	}
	aC = h + 16
	L = 0
	if x == L {
		P = L
		goto m
	}
	N = aC
	O = d
	aD = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aE != aF {
		goto B
	}
	aG = 1
	aH = aD + -1
	if aH != 0 {
		N = N + aG
		O = O + aG
		aD = aH
		goto A
	}
	P = L
m:
	if P != 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, _consts[128]))
	if t != aI {
		goto C
	}
	m.StepsLeft = b - 1
	Q = Fn4919(m)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	bx = 465
	*(*uint16)(unsafe.Add(a, uint32(Q)+24)) = uint16(bx)
	m.StepsLeft = b - 1
	by = Fn4957(m, c+52)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = by
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bA&65534 == 64 {
		goto D
	}
	aJ = 4
E:
	bB = *(*int32)(unsafe.Add(a, uint32(g+aJ)))
	m.StepsLeft = b - 1
	bC = Fn5036(m, l0, al, 0, bB)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	e = 1
a:
	m.G0 = c + 64
	m.StepsLeft = b
	return e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC
	if aI != 0 {
		goto F
	}
	aM = 8408102
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	aN = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j + aN
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8559947, c+aN)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j + aL
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h + aL
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8560274, c+32)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j + aK
	*(*int32)(unsafe.Add(a, uint32(c))) = h + aK
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8466835, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8464435, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8477082, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(z)+260))
	aX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if n != aX {
		r = n
		W = z
		goto n
	}
	V = 16
	m.StepsLeft = b - 1
	aY = Fn5150(m, i+V, n, U+V, n)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto H
	}
	s = 2
	goto e
p:
	aV = *(*int32)(unsafe.Add(a, _consts[104]))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = aW
	z = aV
	goto g
n:
	X = *(*int32)(unsafe.Add(a, uint32(W)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if r != a1 {
		goto o
	}
	Y = 16
	m.StepsLeft = b - 1
	a2 = Fn5150(m, i+Y, r, X+Y, r)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto o
	}
	s = 3
	goto e
H:
	aZ = *(*int32)(unsafe.Add(a, _consts[104]))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = a0
	W = aZ
	goto n
o:
	s = 0
	goto e
q:
	A = aa
	B = ab
	C = 3
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto J
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[1]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[1]))))
	if ad == ae {
		A = A + ac
		B = B + ac
		C = C + -1
		goto I
	}
	D = ad - ae
	goto h
J:
	D = 0
	goto h
s:
	E = ag
	F = ah
	G = 3
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto L
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ai = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[1]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[1]))))
	if aj == ak {
		E = E + ai
		F = F + ai
		G = G + -1
		goto K
	}
	H = aj - ak
	goto i
L:
	H = 0
	goto i
v:
	m.StepsLeft = b - 1
	bi = Fn5123(m, an)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj == 0 {
		h = bi
		goto j
	}
b:
	m.StepsLeft = b
	return 0
f:
	t = -1
	goto k
w:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bm != 3 {
		goto f
	}
	aq = 3
	m.StepsLeft = b - 1
	bn = Fn5150(m, ao, aq, 8407513, aq)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto f
	}
	t = 1
	goto k
d:
	x = p - d
	goto z
c:
	at = k + -5
	au = k + -4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	J = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = J
		goto M
	}
	az = aw
	K = J
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bv != 0 {
		az = aB
		K = K + aA
		goto N
	}
	p = aB
	goto d
y:
	u = d + 1
	if u&3 == 0 {
		k = u
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bs == 0 {
		p = u
		goto d
	}
	v = d + 2
	if v&3 == 0 {
		k = v
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bt == 0 {
		p = v
		goto d
	}
	as = 3
	w = d + as
	if w&as == 0 {
		k = w
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bu == 0 {
		p = w
		goto d
	}
	I = d + 4
	if I&3 != 0 {
		p = I
		goto d
	}
	k = I
	goto c
B:
	P = aE - aF
	goto m
D:
	aJ = 20
	goto E
F:
	aM = 8407513
	goto G
}
func Fn5109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, e, v, w, x, y, z, A, g, B, j, C, D, l, n int32
	var E, F, o, G, H, p, h, I, J, K, L, q, N, O, P, Q int32
	var R, S, T, U, V, W, X, r, Y, c int32
	var f, s, k, t, i float64
	u = m.G0
	d = u - 32
	m.G0 = d
	e = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch v {
	default:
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
	case 9:
		goto l
	case 10:
		goto m
	}
	c = 0
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
f:
	c = 1
	goto a
m:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Y + 8
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(q)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+72))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, q, d+8, 4)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != -1 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8430646, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
n:
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if X == 4 {
		goto o
	}
	r = 1
p:
	c = r
	goto a
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	c = base.B2i32(L != 0)
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < C {
		c = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = 0
	m.StepsLeft = b - 1
	n = Fn5102(m, j+16, D, d+28, d+8, 1, l, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	switch n {
	case 0:
		c = n
		goto a
	default:
	case 4:
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.I64_reinterpret_f64(i)&9223372036854775807 < 9218868437227405312 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5106(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	h = 0
c:
	if l1 == 0 {
		c = h
		goto a
	}
	if base.F64_eq(i, base.F64_convert_i32_s(h)) != 0 {
		c = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5107(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = h
	goto a
h:
	f = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I64_reinterpret_f64(f)&9223372036854775807 < 9218868437227405312 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5104(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	g = 0
d:
	if l1 == 0 {
		c = g
		goto a
	}
	if base.F64_eq(f, base.F64_convert_i32_s(g)) != 0 {
		c = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn5105(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = g
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	c = y
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = x
	goto a
s:
	if base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto t
	}
	if base.F64_lt(f, float64(-2.147483648e+09)) == 0 {
		goto u
	}
t:
	m.StepsLeft = b - 1
	Fn5104(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), s)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto v
	}
	t = k
w:
	g = base.I32_trunc_sat_f64_u(t)
	goto d
b:
	m.StepsLeft = b
	return 0
u:
	g = base.I32_trunc_sat_f64_s(f)
	goto d
v:
	t = base.F64_add(base.F64_ceil(k), s)
	goto w
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = F
	goto a
r:
	if base.F64_gt(i, float64(2.147483647e+09)) != 0 {
		goto x
	}
	if base.F64_lt(i, float64(-2.147483648e+09)) == 0 {
		goto y
	}
x:
	m.StepsLeft = b - 1
	Fn5106(m, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto z
	}
	p = -2147483648
A:
	h = p
	goto c
y:
	h = base.I32_trunc_sat_f64_s(i)
	goto c
z:
	p = 2147483647
	goto A
o:
	r = W
	goto p
}
func Fn5143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g, c, C, D, E, F, h, G, H, n, o, k, I, J, i int32
	var K, f, p, L, N, O, P, q, Q, R, S, T, r, s, U, V int32
	var t, u, W, v, w, x, X, Y, Z, aa, y, j, ab, e int32
	var d, z, l, A float64
	B = m.G0
	g = B - 16
	m.G0 = g
	c = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	case 4:
		goto l
	case 6:
		goto m
	}
e:
	if l0 == c {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 10 {
		v = c
		w = t
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	w = W
o:
	x = w & 255
	switch x {
	case 0:
		y = 8464064
		goto f
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	aa = Fn3416(m, x)
	a = m.M
	b = m.StepsLeft
	j = aa
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	m.StepsLeft = b - 1
	Fn5353(m, 8430837, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = -1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	r = *(*int32)(unsafe.Add(a, uint32(T)+92))
	if r == 0 {
		goto e
	}
	s = 0
	m.StepsLeft = b - 1
	U = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 13, l0, c, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		e = s
		goto a
	}
	goto e
m:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	c = R + 8
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if k != 1 {
		goto s
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	J = *(*int32)(unsafe.Add(a, uint32((I^255)<<2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	e = 0
	goto a
j:
	d = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	h = 0
g:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(d, base.F64_convert_i32_s(h)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	if H == 0 {
		goto u
	}
	n = -1
	if l0 == c {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = n
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = D ^ -1
	e = 0
	goto a
t:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto v
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto w
	}
v:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	z = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(l, float64(0)) != 0 {
		goto x
	}
	A = l
y:
	h = base.I32_trunc_sat_f64_u(A)
	goto g
b:
	m.StepsLeft = b
	return 0
w:
	h = base.I32_trunc_sat_f64_s(d)
	goto g
x:
	A = base.F64_add(base.F64_ceil(l), z)
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h ^ -1
	e = 0
	goto a
s:
	m.StepsLeft = b - 1
	i = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	f = 16
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if !(uint32(L) <= uint32(f+-16)) {
		N = *(*int32)(unsafe.Add(a, uint32(l0)))
		O = int32(*(*uint8)(unsafe.Add(a, uint32(p+f))))
		P = O ^ -1
		*(*uint8)(unsafe.Add(a, uint32(N+f))) = uint8(P)
		f = f + 1
		goto z
	}
	q = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(Q+f))) = uint8(q)
	e = q
	goto a
f:
	j = y
	goto c
q:
	y = 8477836
	goto f
p:
	j = 8481809
	goto c
r:
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j = Z + 16
	goto c
}
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, G, H, c, I, J, K, e, L, N, O, P, Q, R, S int32
	var g, T, U, n, V, o, W, p, q, h, X, Y, Z, aa, ab, r int32
	var s, t, d, ac, u, ad, ae, af, v, w, ag, ah, ai, aj, x, y int32
	var z, A, B, i, j, C, D, ak, al, am, an, E, F, f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) <= uint32(l1) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+l1<<4)+8)))
	if H == 0 {
		goto c
	}
k:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	m.StepsLeft = b
	return f
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = l1 << 4
	z = x + y
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(A) {
		goto f
	}
	B = A << 4
	i = y - B
	j = x + B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	i = i + -16
	j = j + 16
	goto l
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = r * 24
	d = s + t
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = (ac | l1) << 2
	ad = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ae+u))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 < af {
		goto m
	}
	v = l1 + 1
	if v < l1 {
		goto n
	}
	w = v
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	E = ah
	F = ai
	f = d
	goto e
i:
	if k&8 == 0 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e) <= uint32(l1) {
		goto q
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if L&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	N = Fn5420(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
g:
	T = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = g - U<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n+-8))) = -1
	goto d
c:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(I) <= uint32(int32(uint32(c)>>1)) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5203(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
h:
	if uint32(l) < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto c
a:
	m.StepsLeft = b
	return 0
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o + (W|l1)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == -1 {
		goto t
	}
	h = o + q
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if X != l1 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Y == 0 {
		goto k
	}
u:
	p = h + 12
	goto s
q:
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	if e != 8 {
		goto v
	}
	m.StepsLeft = b - 1
	P = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto g
v:
	m.StepsLeft = b - 1
	R = Fn5415(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
	goto g
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Z) < uint32(aa) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
n:
	w = 2147483647
	goto o
f:
	C = 1
	D = l1 + C
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ak + C
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	E = al
	F = am
	f = z
	goto e
}
func Fn5240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, I, J, d, K, L, N, f, O, P, Q, R, S int32
	var T, U, h, V, W, p, X, q, Y, r, s, i, Z, aa, ab, ac int32
	var ad, t, u, v, e, ae, w, af, ag, ah, x, y, ai, aj, ak, al int32
	var z, A, B, C, D, j, k, E, F, am, an, ao, ap, G, H, g int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == -2147483648 {
		goto i
	}
	c = l
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n&4 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(o) <= uint32(c) {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+c<<4)+8)))
	if J == 0 {
		goto c
	}
m:
	m.StepsLeft = b
	return 0
i:
	c = 0
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	m.StepsLeft = b
	return g
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = c << 4
	B = z + A
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(c) <= uint32(C) {
		goto f
	}
	D = C << 4
	j = A - D
	k = z + D
n:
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
	goto n
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	e = u + v
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ae | c) << 2
	af = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ag+w))) = v
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c < ah {
		goto o
	}
	x = c + 1
	if x < c {
		goto p
	}
	y = x
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	G = aj
	H = ak
	g = e
	goto e
k:
	if n&8 == 0 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f) <= uint32(c) {
		goto s
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&128 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	P = Fn5420(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = P
g:
	V = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = h - W<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p+-8))) = -1
	goto d
c:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) < uint32(d) {
		goto d
	}
	if uint32(d) <= uint32(int32(uint32(c)>>1)) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(K) <= uint32(int32(uint32(d)>>1)) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5203(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
h:
	if uint32(o) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d << 1
	goto c
a:
	m.StepsLeft = b
	return 0
r:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (Y|c)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto v
	}
	i = q + s
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Z != c {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		goto m
	}
w:
	r = i + 12
	goto u
s:
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
t:
	if f != 8 {
		goto x
	}
	m.StepsLeft = b - 1
	R = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = R
	goto g
x:
	m.StepsLeft = b - 1
	T = Fn5415(m, f<<4|8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto g
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab) < uint32(ac) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
p:
	y = 2147483647
	goto q
f:
	E = 1
	F = c + E
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am + E
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	G = an
	H = ao
	g = B
	goto e
}
func Fn5255(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, Q, k, n, R, c, S, o, T, p, U, q, V, r, s int32
	var W, t, X, f, u, Y, Z, d, aa, v, ab, w, ac, x, ad, y int32
	var z, ae, g, A, af, B, ag, C, j, D, ah, e, ai, E, aj, F int32
	var ak, G, al, H, I, am, h, J, an, K, ao, L, N, ap, O, P int32
	var aq int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Q&16 == 0 {
		goto i
	}
	k = l
	n = i * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if R == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	o = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	t = n + -24
	if t != 0 {
		k = k + 24
		n = t
		goto j
	}
h:
	N = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = ap << 2
	P = N - O
	if P == N {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, aq+O, int32(255), P)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	m.StepsLeft = b
	return
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == X {
		goto l
	}
	f = l
	u = i * 24
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if Y == 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if Z == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5094(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if A&64 != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	if A&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
b:
	C = u + -24
	if C != 0 {
		f = f + 24
		u = C
		goto m
	}
	goto h
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 26 {
		r = c
		s = p
		goto p
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if U&2 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	s = V
p:
	if s&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, r)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
l:
	j = l
	D = i * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if ah == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5094(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if h == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	K = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto c
	}
	if J&128 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
c:
	L = D + -24
	if L != 0 {
		j = j + 24
		D = L
		goto q
	}
	goto h
n:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 26 {
		y = d
		z = w
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ac&2 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = x
	z = ad
t:
	if z&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5072(m, y)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
o:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F != 26 {
		H = e
		I = F
		goto u
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if ak&2 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = G
	I = al
u:
	if I&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5072(m, H)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
s:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, ax, P, Q, R, e, g, ay, S, az, v, aA, aB, h, c int32
	var f, w, T, aC, x, l, aD, U, V, y, i, W, aE, aF, aG, X int32
	var Y, j, z, Z, n, aa, ab, ac, ad, A, B, C, ae, af, ag, ah int32
	var ai, o, aH, aI, aJ, aj, aK, ak, aL, al, am, p, aM, aN, q, an int32
	var aO, aP, D, E, aQ, ao, F, ap, r, s, aR, aq, aS, aT, ar, G int32
	var as, H, I, aU, t, k, J, aV, K, aW, aX, L, at, aY, au, aZ int32
	var N, av, d, aw int32
	_ = aO
	if l0 == l1 {
		m.StepsLeft = b
		return 0
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u&32 == 0 {
		goto n
	}
	O = 0
	m.StepsLeft = b - 1
	Fn5351(m, O, 8534204, O)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto f
	}
	m.StepsLeft = b
	return 1
n:
	if u&64 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u | 32
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if P != Q {
		goto p
	}
	R = 0
	e = R
	g = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ay) {
		goto r
	}
	d = 0
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw&64 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw & -97
s:
	m.StepsLeft = b
	return d
f:
	m.StepsLeft = b
	return 0
b:
	d = 1
	goto a
p:
	if uint32(Q) < uint32(P) {
		goto t
	}
	av = -1
u:
	d = av
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if az&4 == 0 {
		goto v
	}
	h = S + g<<4
	c = 0
	f = g
w:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if w == 0 {
		N = e
		goto c
	}
	if l3 == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aC&4 == 0 {
		goto y
	}
	x = e
	l = T + e<<4 + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aD == 0 {
		x = x + 1
		l = l + 16
		goto z
	}
	U = 0
	V = x + U
	X = V
	Y = l + -8
	j = U
	z = V
A:
	if c|j != 0 {
		goto B
	}
	if f == z {
		goto g
	}
	if uint32(z) < uint32(f) {
		goto C
	}
	Z = -1
D:
	d = Z
	goto a
v:
	v = S + g*24
	aA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	h = v
	c = aA
	f = aB
	goto w
c:
	e = N
	g = g + 1
	goto q
d:
	if J&255 != 12 {
		K = h
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aV
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aW != 12 {
		L = k
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	L = aX
F:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if aY != 0 {
		goto G
	}
	if at&255 == 0 {
		N = t
		goto c
	}
	d = -1
	goto a
x:
	if c != 0 {
		goto H
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aH&4 == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(aI) <= uint32(f) {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = aJ + f<<4
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if aK != 0 {
		q = aj
		goto i
	}
h:
	q = 0
i:
	if q != 0 {
		t = e
		k = q
		J = w
		goto d
	}
	goto b
y:
	y = e
	i = T + e*24 + -24
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = i + 24
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i+32))))
	if aE == 0 {
		y = y + 1
		i = W
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i+44)))
	aG = *(*int32)(unsafe.Add(a, uint32(i+40)))
	X = y + 0
	Y = W
	j = aF
	z = aG
	goto A
g:
	t = X + 1
	k = Y
	J = w
	goto d
B:
	if c == 0 {
		goto j
	}
	if j == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if n == aa {
		goto K
	}
	if uint32(aa) < uint32(n) {
		goto L
	}
	ab = -1
M:
	d = ab
	goto a
C:
	Z = 1
	goto D
K:
	ad = 16
	A = 0
	if n == A {
		o = A
		goto k
	}
	B = c + ad
	C = j + ad
	ae = n
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if af != ag {
		goto O
	}
	ah = 1
	ai = ae + -1
	if ai != 0 {
		B = B + ah
		C = C + ah
		ae = ai
		goto N
	}
	o = A
k:
	if o != 0 {
		d = o
		goto a
	}
	goto g
j:
	if c != 0 {
		goto P
	}
	ac = -1
Q:
	d = ac
	goto a
L:
	ab = 1
	goto M
P:
	ac = 1
	goto Q
O:
	o = af - ag
	goto k
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an != 0 {
		D = an
		goto R
	}
	m.StepsLeft = b - 1
	aO = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aP
R:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(E+(aQ|D)<<2)))
	if ao == -1 {
		goto l
	}
	F = E + ao
	ap = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ap == c {
		H = F
		goto m
	}
	r = F
	s = ap
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != D {
		goto e
	}
	if s == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq != aS {
		goto e
	}
	m.StepsLeft = b - 1
	aT = Fn7207(m, s+16, c+16, aq)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		H = r
		goto m
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ar == -1 {
		goto l
	}
	G = E + ar
	as = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if as != c {
		r = G
		s = as
		goto S
	}
	H = G
m:
	I = H
T:
	if I == 0 {
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	t = e
	k = I
	J = aU
	goto d
I:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = ak + (aL|f)<<2
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == -1 {
		goto h
	}
	p = ak + am
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aM != f {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aN == 0 {
		q = p
		goto i
	}
V:
	al = p + 12
	goto U
l:
	I = 0
	goto T
G:
	if at&255 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	au = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto f
	}
	if au != 0 {
		d = au
		goto a
	}
	N = t
	goto c
t:
	av = 1
	goto u
}
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, S, T, U, k, c, h, l, q, V, r, W, s, e, t int32
	var j, X, Y, Z, u, v, aa, n, w, ab, x, ac, y, z, A, B int32
	var f, ad, C, ae, af, ag, D, ah, ai, aj, E, ak, al, am, F, an int32
	var G, H, ao, ap, aq, o, d, i, I, ar, J, as, g, K, at, L int32
	var au, av, aw, N, ax, ay, az, O, aA, P, p int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if Q&64 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = R + 1
k:
	if l2 == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = U
	c = l3
	h = T
	l = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		p = c
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q == 6 {
		goto n
	}
	if q != 0 {
		goto o
	}
	G = c
	H = l
p:
	k = k + -1
	c = G
	h = h + (S<<1&8 ^ 24)
	l = H
	goto m
b:
	m.StepsLeft = b
	return p
f:
	p = 0
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = aq
	d = l3
	i = ap
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		p = d
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if I == 6 {
		goto r
	}
	if I != 0 {
		goto s
	}
	P = d
t:
	o = o + -1
	d = P
	i = i + (ao<<1&8 ^ 24)
	goto q
g:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = l
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != j {
		goto v
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[53]))
	A = Y
	B = t
	f = X
w:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	C = Fn5553(m, s, c, c+16, ad, A, l4, l5)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	if e == 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	F = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	if C == 0 {
		goto f
	}
	G = C
	H = B
	goto p
o:
	m.StepsLeft = b - 1
	r = Fn5123(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = r
	e = r
	goto g
n:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	s = V
	e = 0
	goto g
a:
	m.StepsLeft = b
	return 0
x:
	if w != 6 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	y = ab
	z = 0
z:
	A = y
	B = v
	f = z
	goto w
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = 1
	v = j + u
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = (Z<<(uint(u)%32)&8^24)*j + aa
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w == 0 {
		j = v
		goto u
	}
	goto x
y:
	m.StepsLeft = b - 1
	x = Fn5123(m, n)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = x
	z = x
	goto z
i:
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	L = Fn5553(m, K, d, d+16, at, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if av&64 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
e:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 != 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	O = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
j:
	if L == 0 {
		goto f
	}
	P = L
	goto t
s:
	m.StepsLeft = b - 1
	J = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = J
	K = J
	goto i
r:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	g = 0
	K = ar
	goto i
}
func Fn5628(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var W, c, g, h, o, i, q, j, D, E int32
	var F, G, H, I, J, K, L, N, k, r, s, t, e, u, p, v int64
	var l, w, x, y, n, z, f, A, X, Y, O, B, Z, aa, C, ab int64
	var d, P, Q, R, S, T, U, V int64
	W = m.G0
	c = W - 768
	m.G0 = c
	F = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	H = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = -128
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			E = 128
			d = *(*int64)(unsafe.Add(a, uint32(l1+g+E)))
			P = 56
			Q = 65280
			R = 40
			S = 16711680
			T = 24
			U = 4278190080
			V = 8
			*(*int64)(unsafe.Add(a, uint32(c+640+g+E))) = d<<(uint(P)%64) | d&Q<<(uint(R)%64) | (d&S<<(uint(T)%64) | d&U<<(uint(V)%64)) | (int64(uint64(d)>>(uint(V)%64))&U | int64(uint64(d)>>(uint(T)%64))&S | (int64(uint64(d)>>(uint(R)%64))&Q | int64(uint64(d)>>(uint(P)%64))))
			g = g + 8
			continue
		}
		break
		break
	}
	h = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 128 {
			ab = *(*int64)(unsafe.Add(a, uint32(c+640+h)))
			*(*int64)(unsafe.Add(a, uint32(c+h))) = ab
			h = h + 8
			continue
		}
		break
		break
	}
	o = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if o != 512 {
			j = c + o
			B = *(*int64)(unsafe.Add(a, uint32(j+112)))
			Z = *(*int64)(unsafe.Add(a, uint32(j+72)))
			aa = *(*int64)(unsafe.Add(a, uint32(j)))
			D = 8
			C = *(*int64)(unsafe.Add(a, uint32(j+D)))
			*(*int64)(unsafe.Add(a, uint32(j+128))) = base.I64_rotl(B, int64(45)) ^ base.I64_rotl(B, int64(3)) ^ int64(uint64(B)>>6) + Z + aa + (base.I64_rotl(C, int64(63)) ^ base.I64_rotl(C, int64(56)) ^ int64(uint64(C)>>7))
			o = o + D
			continue
		}
		break
		break
	}
	q = 0
	r = K
	t = J
	u = I
	v = H
	w = G
	y = F
	z = L
	A = N
	i = q
	k = r
	s = t
	e = u
	p = v
	l = w
	x = y
	n = z
	f = A
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if i == 640 {
			break
		}
		X = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
		Y = *(*int64)(unsafe.Add(a, uint32(c+i)))
		O = x + (base.I64_rotl(e, int64(50)) ^ base.I64_rotl(e, int64(46)) ^ base.I64_rotl(e, int64(23))) + ((p^l)&e ^ l) + X + Y
		q = i + 8
		r = n
		t = k
		u = O + s
		v = e
		w = p
		y = l
		z = f
		A = base.I64_rotl(f, int64(36)) ^ base.I64_rotl(f, int64(30)) ^ base.I64_rotl(f, int64(25)) + (n&k ^ f&(n^k)) + O
		i = q
		k = r
		s = t
		e = u
		p = v
		l = w
		x = y
		n = z
		f = A
		continue
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = x + F
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l + G
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = p + H
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e + I
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s + J
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k + K
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n + L
	*(*int64)(unsafe.Add(a, uint32(l0))) = f + N
	base.MemoryFill(m, c+640, int32(0), int32(128))
	m.G0 = c + 768
	m.StepsLeft = b
	return
}
func Fn5929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, S, c, T, U, V, z, W, l, A, B, X, Y, Z, aa, d int32
	var ab, ac, C, e, ad, ae, af, g, n, ag, o, ah, p, q, ai, r int32
	var s, t, D, E, F, G, H, u, aj, ak, al, am, I, an, J, ao int32
	var ap, h, v, aq, i, ar, as, at, f, au, av, aw, K, L, w, x int32
	var N, O, ax, ay, P, j, Q, k, R, az, aA, aB, aC, aD int32
	_, _ = al, aB
	y = 0
	S = m.G0
	c = S - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	m.StepsLeft = b - 1
	U = Fn3462(m, T, 8466401, c+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z&-3 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8474690, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	l = 0
	if z == l {
		d = l
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A == 0 {
		d = l
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn4823(m, A)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8496753, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
f:
	if l2 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	d = B
	goto f
k:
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
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if C == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	e = Fn5184(m, C, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = af
	n = ae << 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if ag == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ah != l3 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == e {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q != ai {
		goto d
	}
	r = 0
	if q == r {
		u = r
		goto h
	}
	s = p + 16
	t = e + 16
	D = q
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if E != F {
		goto q
	}
	G = 1
	H = D + -1
	if H != 0 {
		s = s + G
		t = t + G
		D = H
		goto p
	}
	u = r
h:
	if u != 0 {
		goto d
	}
o:
	m.StepsLeft = b - 1
	Fn5930(m, c+32, l2, o, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	al = Fn5240(m, ak, c+32)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	g = g + 16
	n = n + -16
	goto m
r:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = ap
	v = ao << 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aq == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ar != l3 {
		goto c
	}
	if d == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	f = Fn4822(m, as, at, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f != 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	if av == 0 {
		goto c
	}
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&64 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	J = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto b
	}
	if I&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	u = E - F
	goto h
c:
	h = h + 16
	v = v + -16
	goto s
g:
	m.StepsLeft = b - 1
	Fn5930(m, c+32, l2, i, l4, l5, l6)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aB = Fn5240(m, aA, c+32)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
t:
	if f == d {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aw&1 == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if K != 0 {
		goto v
	}
	R = 0
w:
	if R == 0 {
		goto c
	}
	goto g
e:
	R = k
	goto w
u:
	P = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(j == d)
	if j == d {
		k = Q
		goto e
	}
	if j != 0 {
		P = j
		goto x
	}
	k = Q
	goto e
v:
	L = K + 1
	w = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = L + -1
	N = 0
	O = base.B2i32(x != N)
	if x == N {
		k = O
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+284))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+w)))
	if ay != d {
		L = x
		w = w + 4
		goto y
	}
	k = O
	goto e
}
func Fn6023(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, z, aa, l, f, ab, ac, A, ad, ae, af, B, C, n int32
	var o, ag, ah, D, ai, aj, E, F, G, H, I, J, K, ak, al, am int32
	var L, an, ao, ap, aq, ar, as, e, p, at, N, au, O, P, av, aw int32
	var g, d, Q, ax, ay, q, r, az, R, s, S, h, i, aA, T, aB int32
	var aC, U, t, V, u, v, aD, aE, w, aF, aG, aH, aI, x, aJ, W int32
	var j, aK, aL, X, y, aM, k, aN, aO int32
	_, _, _ = ar, ax, aH
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == 2 {
		goto k
	}
	z = 2
	m.StepsLeft = b - 1
	Fn3420(m, z, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = 0
	H = 1
	I = l
	J = l
	K = l
l:
	m.StepsLeft = b - 1
	Fn3421(m, H, I, 0, K, J)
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
d:
	if n == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e = al
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if at&1 == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if N == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[112]))
	O = *(*int32)(unsafe.Add(a, uint32(au+N)))
	if O == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P != 0 {
		g = P
		goto f
	}
o:
	m.StepsLeft = b - 1
	av = Fn3464(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = av
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != 0 {
		q = Q
		goto p
	}
	m.StepsLeft = b - 1
	ax = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = ay
p:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(r+(az|q)<<2)))
	if R == -1 {
		goto g
	}
	s = r + R
	S = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if S == d {
		u = s
		goto h
	}
	h = s
	i = S
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aA != q {
		goto c
	}
	if i == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T != aB {
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn7207(m, i+16, d+16, T)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		u = h
		goto h
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U == -1 {
		goto g
	}
	t = r + U
	V = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if V != d {
		h = t
		i = V
		goto q
	}
	u = t
h:
	v = u
r:
	if v != 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE + w
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD + w
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	aH = Fn3405(m, aG, aF, 8399121, c+w)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
k:
	f = l0 + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch ab + -6 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	A = 1
	m.StepsLeft = b - 1
	ad = Fn3453(m, f, c+28, A)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto v
	}
	E = A
	F = f
	G = 32
w:
	H = 9
	I = E
	J = F
	K = G
	goto l
a:
	m.StepsLeft = b
	return
i:
	o = l0 + 64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag != 6 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ah
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	n = C
	goto i
u:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	B = 0
	C = af
	goto j
t:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	B = ac
	C = 0
	goto j
v:
	n = 0
	goto i
x:
	D = 2
	m.StepsLeft = b - 1
	ai = Fn3453(m, o, c+24, D)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto d
	}
	E = D
	F = o
	G = 4
	goto w
m:
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	L = Fn4823(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if L != 0 {
		e = L
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 16
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	ar = Fn3405(m, aq, ap, 8399538, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
e:
	g = e + 128
	goto f
s:
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(p+-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(p+-16))) = x
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(p+-12))) = aJ
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = j
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aK&64 != 0 {
		X = 6
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
	X = 262
y:
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = X
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+24))
	k = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = k
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aN&64 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = 6
	goto b
g:
	v = 0
	goto r
z:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = 262
	goto b
}
func Fn6135(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, g, f, i, y, z, j, A, k, B, C, D, E, F, G int32
	var H, I, l, d, J, K, n, L, o, N, O, e, P, Q, p, R int32
	var q, S, T, U, V, W, X, Y, Z, r, aa, h, ab, s, t, u int32
	var v, ac, ad, ae, w, af, ag, ah, ai, aj, ak int32
	_, _, _ = X, ad, aj
	x = m.G0
	c = x - 64
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(g+-16)))
	if f != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	z = *(*int32)(unsafe.Add(a, _consts[132]))
	if y == z {
		goto b
	}
h:
	j = 0
	m.StepsLeft = b - 1
	Fn5351(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if B&16 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 60
	m.StepsLeft = b - 1
	D = Fn3459(m, 2, C, 8389030, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 56
	m.StepsLeft = b - 1
	G = Fn3462(m, F, 8388922, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if l == 1 {
		goto c
	}
	if l == 8 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503044, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	o = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	if n&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
d:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if O == 0 {
		goto c
	}
	goto b
a:
	m.StepsLeft = b
	return
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == 2 {
		goto k
	}
	r = 2
	m.StepsLeft = b - 1
	Fn3420(m, r, r)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = 0
	s = 1
	t = h
	u = h
	v = h
l:
	m.StepsLeft = b - 1
	Fn3421(m, s, v, 0, u, t)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
c:
	U = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	X = Fn3562(m, U, V, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	e = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8502994, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	q = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	if p&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
e:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	if T != 0 {
		goto b
	}
	goto c
j:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
n:
	ad = 324
	ae = *(*int32)(unsafe.Add(a, _consts[123]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	af = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	*(*int32)(unsafe.Add(a, _consts[123])) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, ag, l0+64, f+8)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = ae
	goto b
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 8 {
		goto n
	}
	s = 9
	t = l0 + 48
	u = 18
	v = 1
	goto l
}
func Fn6175(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, b, G, H, I, f, p, J, K, q, L, N, O, r, P, s int32
	var Q, t, R, u, S, i, v, j, T, k, U, w, V, l, x, y int32
	var W, z, X, Y, d, e, Z, aa, h, ab, ac, g, ad, A, B, C int32
	var D, ae, af, n, o, ag, E int32
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3419(m)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(I+-16)))
	if f != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)+16))
	K = *(*int32)(unsafe.Add(a, _consts[132]))
	if J == K {
		goto b
	}
g:
	q = 0
	m.StepsLeft = c - 1
	Fn5351(m, q, 8408976, q)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
f:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8581403
	m.StepsLeft = c - 1
	Fn5450(m, b+72, 8569390, b+64)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	m.StepsLeft = c - 1
	Fn5450(m, b+72, 8569409, b+48)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	m.StepsLeft = c - 1
	Fn5450(m, b+72, 8569409, b+32)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	m.StepsLeft = c - 1
	Fn5450(m, b+72, 8569383, b+16)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	m.StepsLeft = c - 1
	Fn5450(m, b+72, 8569979, b)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i != 0 {
		goto l
	}
	k = 2
m:
	m.StepsLeft = c - 1
	Fn5447(m, b+72, k)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = k
	x = w
	y = V
n:
	W = 2653
	*(*uint16)(unsafe.Add(a, uint32(x+y)+16)) = uint16(W)
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(z+l)+16)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(Y) {
		goto o
	}
	o = d
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ag&64 != 0 {
		goto q
	}
	E = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = v + 2
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(j) < uint32(T) {
		l = j
		x = i
		y = v
		goto n
	}
	k = j
	goto m
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	h = Fn5417(m, d, e&-8+24)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac & -513
	n = h
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	o = n
	goto p
c:
	m.StepsLeft = c - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(A) {
		goto s
	}
	B = A
t:
	C = B + 1
	if C == 0 {
		goto u
	}
	D = 16
	base.MemoryCopy(m, g+D, d+D, C)
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		n = g
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + -1
	n = g
	goto d
s:
	B = e
	goto t
q:
	E = 6
	goto r
}
func Fn6266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, l, s, ab, t, u, J, d, v, i, e, K, f, ac, ad int32
	var ae, af, ag, ah, ai, aj, g, ak, L, w, al, N, x, am, O, y int32
	var an, P, z, ao, Q, A, ap, R, S, aq, B, T, ar, U, V, n int32
	var as, C, at, au, D, av, E, j, aw, ax, ay, az, o, aA, W, aB int32
	var F, aC, aD, aE, aF, aG, aH, aI, p, aJ, aK, G, aL, aM, aN, aO int32
	var aP, aQ, X, aR, q, aS, aT, H, aU, aV, aW, k, r, aX, aY, Y int32
	var aZ, h, a0, Z, a1, a2, a3, a4, I, a5 int32
	var a6 int64
	aa = m.G0
	c = aa - 80
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	s = Fn6253(m, l+-64)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	J = *(*int32)(unsafe.Add(a, _consts[133]))
	d = 5381
	v = u
	i = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l2 + v
	K = l3 + i
	if uint32(K) < 8 {
		goto n
	}
	f = 33
	ac = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	d = (((((((d*f+ac)*f+ad)*f+ae)*f+af)*f+ag)*f+ah)*f+ai)*f + aj
	v = v + 8
	i = i + -8
	goto m
a:
	m.StepsLeft = b
	return
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return
o:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	j = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ax + 1
	switch l4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	aP = Fn3462(m, aO, 8389030, c+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a6 = *(*int64)(unsafe.Add(a, uint32(X)))
	aR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a6
	q = l + -36
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aT = aS + 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aT)
	H = 0
	m.StepsLeft = b - 1
	Fn4818(m, E, H, H, l1, 2, c+48, H)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aW = aV + -1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aW)
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aX&64 != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5253(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(a0) {
		goto r
	}
	I = h
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
s:
	if D != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8507505, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
n:
	g = l2 - i
	switch K {
	default:
		B = d
	case 1:
		goto t
	case 2:
		Q = d
		A = g
		goto g
	case 3:
		goto u
	case 4:
		O = d
		y = g
		goto h
	case 5:
		goto v
	case 6:
		L = d
		w = g
		goto i
	case 7:
		goto w
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+12))
	U = T + (ar|B)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != -1 {
		goto z
	}
	D = 0
A:
	goto s
j:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	B = R*33 + aq
	goto x
g:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	R = Q*33 + ap
	S = A + 1
	goto j
k:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	Q = P*33 + ao
	A = z + 1
	goto g
h:
	an = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	P = O*33 + an
	z = y + 1
	goto k
l:
	am = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	O = N*33 + am
	y = x + 1
	goto h
i:
	al = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	N = L*33 + al
	x = w + 1
	goto l
w:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	L = d*33 + ak
	w = l2 - i + 1
	goto i
t:
	R = d
	S = g
	goto j
u:
	P = d
	z = g
	goto k
v:
	N = d
	x = g
	goto l
z:
	n = T + V
	as = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if as != B|-2147483648 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if at != l3 {
		goto c
	}
	m.StepsLeft = b - 1
	au = Fn7207(m, C+16, l2, l3)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		D = n
		goto A
	}
c:
	U = n + 12
	goto y
q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	aG = Fn3462(m, aF, 8462900, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aI
	p = l + -36
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aK = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aK)
	G = 0
	m.StepsLeft = b - 1
	Fn4818(m, E, G, G, l1, 2, c+48, G)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aN = aM + -1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aN)
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
B:
	o = l + -36
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	W = 1
	aB = aA + W
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aB)
	F = 0
	m.StepsLeft = b - 1
	Fn4818(m, E, F, F, l1, W, c+48, F)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aE = aD + -1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aE)
	goto b
r:
	m.StepsLeft = b - 1
	Z = Fn5221(m, h)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Z
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a2&64 != 0 {
		I = Z
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + -1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	I = a4
	goto f
}
func Fn6625(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, W, X, ar, as, at, au, av, aw, l, n, ax, o, B, ay int32
	var az, p, C, aA, aB, q, Y, D, e, E, aC, Z, r, F, aD, aE int32
	var s, G, aF, aG, t, aa, u, aH, f, aI, v, ab, aJ, aK, H, aL int32
	var ac, aM, ad, aN, aO, I, aP, aQ, aR, ae, af, aS, aT, aU, aV, ag int32
	var aW, aX, aY, aZ, a0, ah, k, J, K, a1, w, ai, x, a2, L, N int32
	var aj, y, g, a3, ak, al, a4, am, d, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, h, i, O, bi, an, z, P, bj, bk, A int32
	var Q, bl, bm, j, R, S, ao, bn, bo, T, U, ap, bp, bq, V, br int32
	var bs, bt, bu int32
	_, _, _, _, _, _, _, _, _ = at, aS, aU, aZ, a6, a8, bd, bg, bt
	aq = m.G0
	c = aq - 32
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 0 < W {
		goto r
	}
	if l1 == 1 {
		goto s
	}
	X = 8392762
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	at = Fn3405(m, as, ar, 8437425, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	av = Fn5201(m, W)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	l = l0 + 48
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ax&4 == 0 {
		goto u
	}
	o = 0
	B = 8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == o {
		q = n
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+B))))
	if az == 0 {
		goto w
	}
	q = o
f:
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	if l1 == 1 {
		goto x
	}
	Y = 12
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(e) < uint32(D) {
		goto y
	}
	E = e
z:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = aC & 4
	if Z == 0 {
		goto A
	}
	r = e
	F = e<<4 | 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == r {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD+F))))
	if aE != 0 {
		t = r
		goto k
	}
	r = r + 1
	F = F + 16
	goto B
s:
	X = 8403488
	goto t
a:
	m.StepsLeft = b
	return
u:
	p = 0
	C = 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == p {
		q = n
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+C))))
	if aB == 0 {
		goto D
	}
	q = p
	goto f
w:
	o = o + 1
	B = B + 16
	goto v
D:
	p = p + 1
	C = C + 24
	goto C
x:
	Y = 8
	goto j
E:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[134]))
	m.StepsLeft = b - 1
	bt = Fn3385(m, bs, 8496375, br)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
l:
	if f == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if aI != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)+240))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	H = 0
	m.StepsLeft = b - 1
	Fn4818(m, aK, v, ab, c+8, H, H, H)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ac != 3 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+240))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+Y)))
	I = 0
	m.StepsLeft = b - 1
	Fn4818(m, aO, v, ad, c+8, I, I, I)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aQ == 0 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ag = aR
F:
	if ag&2 == 0 {
		goto G
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch aW + -4 {
	case 0:
		goto H
	default:
	case 2:
		goto I
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	bd = Fn3385(m, bc, 8527992, bb)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
J:
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	f = aH
	goto l
h:
	if u != 0 {
		goto J
	}
	f = 0
	goto l
y:
	E = D
	goto z
g:
	u = 0
	goto h
k:
	if uint32(D) <= uint32(t) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto K
	}
	u = aa + t<<4
	goto h
A:
	s = e
	G = e*24 + 8
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == s {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+G))))
	if aG != 0 {
		t = s
		goto k
	}
	s = s + 1
	G = G + 24
	goto L
K:
	u = aa + t*24
	goto h
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ae&1 == 0 {
		goto M
	}
	af = *(*int32)(unsafe.Add(a, _consts[134]))
	if l1 != 1 {
		goto N
	}
	m.StepsLeft = b - 1
	aS = Fn3385(m, af, 8437501, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	ag = ae
	goto F
N:
	m.StepsLeft = b - 1
	aU = Fn3385(m, af, 8437460, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(i) < uint32(h) {
		goto O
	}
	O = i
P:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = bi & 4
	if an == 0 {
		goto Q
	}
	z = i
	P = i<<4 | 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == z {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+P))))
	if bk != 0 {
		j = z
		goto n
	}
	z = z + 1
	P = P + 16
	goto R
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	bg = Fn5240(m, bf, c+8)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto d
I:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 47 < J {
		goto S
	}
	if J != 45 {
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((a1+-58)&255) < 246 {
		goto e
	}
S:
	w = k + 16
	ai = c + 28
	x = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	L = base.B2i32(a2 == 45)
	N = int32(*(*int8)(unsafe.Add(a, uint32(w+L))))
	if uint32(K) < 2 {
		goto T
	}
	if N == 48 {
		d = x
		goto c
	}
T:
	aj = K - L
	if 10 < aj {
		d = x
		goto c
	}
	if N < 51 {
		goto U
	}
	if aj == 10 {
		d = x
		goto c
	}
U:
	y = L + 1
	g = N + -48
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = g
	if K != y {
		goto W
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a3 != 45 {
		goto X
	}
	ak = 0
	if g+-1 < ak {
		d = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0 - g
Y:
	d = 1
c:
	if d == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	a6 = Fn5242(m, ah, a5, c+8)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	aZ = Fn5242(m, aX, aY, c+8)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	a8 = Fn5226(m, ah, k, c+8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto d
W:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+y))))
	am = (a4 + -48) & 255
	if 9 < uint32(am) {
		d = x
		goto c
	}
	y = y + 1
	g = g*10 + am
	goto V
X:
	al = 0
	if g < al {
		d = al
		goto c
	}
	goto Y
o:
	goto j
O:
	O = h
	goto P
i:
	goto o
n:
	if uint32(h) <= uint32(j) {
		goto i
	}
	if an == 0 {
		goto Z
	}
	R = j
	S = j<<4 + 24
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h+-1 == R {
		goto p
	}
	ao = R + 1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+S))))
	if bo == 0 {
		R = ao
		S = S + 16
		goto aa
	}
	V = ao
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	goto o
Q:
	A = i
	Q = i*24 + 8
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == A {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+Q))))
	if bm != 0 {
		j = A
		goto n
	}
	A = A + 1
	Q = Q + 24
	goto ab
p:
	V = h
	goto q
Z:
	T = j
	U = j*24 + 32
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h+-1 == T {
		goto p
	}
	ap = T + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+U))))
	if bq == 0 {
		T = ap
		U = U + 24
		goto ac
	}
	V = ap
	goto q
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aQ, aR, c, aS, p, aT, Z, aa, aU, ab, aV, aW, ac, ad, ae int32
	var A, aX, k, l, af, aY, B, ag, ah, aZ, ai, a0, aj, ak, q, al int32
	var r, am, an, a1, a2, a3, C, ao, f, ap, a4, a5, a6, aq, a7, a8 int32
	var s, t, u, D, E, g, d, o, ar, i, a9, ba, bb, bc, bd, be int32
	var bf, bg, n, bh, as, F, bi, at, G, bj, au, H, bk, av, I, bl int32
	var aw, J, bm, ax, ay, bn, K, az, bo, aA, aB, v, bp, L, bq, br int32
	var N, bs, w, bt, aC, bu, j, aD, bv, bw, O, P, bx, aE, Q, aF int32
	var x, y, by, aG, bz, bA, aH, R, aI, S, T, bB, z, bC, aJ, bD int32
	var bE, e, h, bF, bG, aK, bH, aL, aM, bI, U, V, bJ, bK, bL, aN int32
	var bM, W, X, bN, aO, bO int32
	var aP, bP, bQ, bR int64
	_, _, _ = a1, a6, bv
	Y = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5415(m, (aQ-int32(uint32(aR^-1)>>30)&Y)<<4+64)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	p = c + 16
	m.StepsLeft = b - 1
	Fn3215(m, p, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == Z {
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aU&2 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if ab == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[112]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+ab)))
	ac = aW
r:
	ad = c + 48
	ae = aa << 4
	A = *(*int32)(unsafe.Add(a, uint32(ac)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aX == 1 {
		goto s
	}
	k = A
	l = ad
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	aY = *(*int32)(unsafe.Add(a, uint32(k+af)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = 8
	ah = *(*int32)(unsafe.Add(a, uint32(k+ag)))
	*(*int32)(unsafe.Add(a, uint32(l+ag))) = ah
	*(*int32)(unsafe.Add(a, uint32(l+af))) = aY
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if ah&65280 == 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ + 1
u:
	ai = 12
	a0 = *(*int32)(unsafe.Add(a, uint32(k+ai)))
	*(*int32)(unsafe.Add(a, uint32(l+ai))) = a0
	aj = 16
	ak = k + aj
	if ak != A+ae {
		k = ak
		l = l + aj
		goto t
	}
d:
	if l1 != 0 {
		goto v
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[136]))
	a3 = *(*int32)(unsafe.Add(a, _consts[137]))
	C = *(*int32)(unsafe.Add(a, _consts[138]))
	ao = *(*int32)(unsafe.Add(a, _consts[139]))
	f = l0
	ap = Y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto x
	}
	s = 0
f:
	if ap&1 != 0 {
		goto g
	}
	t = 0
	u = l0 + 40
	D = 8482896
	E = 7
	g = 5381
	d = t
	o = t
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = E + o
	if uint32(ar) < 8 {
		goto z
	}
	i = 33
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))))
	be = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[145]))))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))))
	g = (((((((g*i+a9)*i+ba)*i+bb)*i+bc)*i+bd)*i+be)*i+bf)*i + bg
	d = d + 8
	o = o + -8
	goto y
a:
	m.StepsLeft = b
	return 0
e:
	ac = l0 + 28
	goto r
s:
	q = A
	al = ae
	r = ad
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(r))) = bQ
	am = 16
	an = al + -16
	if an != 0 {
		q = q + am
		al = an
		r = r + am
		goto A
	}
	goto d
v:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bE
	e = *(*int32)(unsafe.Add(a, uint32(l1+-16)))
	if l2 == 0 {
		aO = e
		goto B
	}
	m.StepsLeft = b - 1
	h = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bG
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aK
	bH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bH
	aL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aM
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bI
	U = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = U
	m.StepsLeft = b - 1
	V = Fn5419(m, U, aL, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	bK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aN = bK * bL
	if aN == 0 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, V, bM, aN)
C:
	W = V
	X = aM
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X != 0 {
		goto E
	}
	aO = h
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	bO = *(*int32)(unsafe.Add(a, uint32(l1+-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bO
	bR = *(*int64)(unsafe.Add(a, uint32(l1+-8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bR
	m.StepsLeft = b
	return p
F:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = bD
	ap = 0
	goto w
x:
	if f != ao {
		goto G
	}
	m.StepsLeft = b - 1
	a4 = Fn6782(m, 3658, 3669, 3670, 32)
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
G:
	a6 = base.B2i32(f == C)
	if f == C {
		goto h
	}
	if f == a3 {
		goto h
	}
	if f != a2 {
		goto F
	}
h:
	if f == C {
		goto H
	}
	aq = 3672
I:
	m.StepsLeft = b - 1
	a7 = Fn6782(m, aq, 3673, 3674, 16)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	s = f
	goto f
H:
	aq = 3671
	goto I
g:
	m.StepsLeft = b
	return p
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	bt = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bt == s {
		goto J
	}
	aC = w
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aC
	bu = *(*int32)(unsafe.Add(a, _consts[104]))
	j = *(*int32)(unsafe.Add(a, uint32(bu)+300))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aD != 0 {
		O = aD
		goto L
	}
	m.StepsLeft = b - 1
	bv = Fn5285(m, j)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = bw
L:
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(P+(bx|O)<<2)))
	if aE == -1 {
		goto j
	}
	Q = P + aE
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aF == j {
		S = Q
		goto k
	}
	x = Q
	y = aF
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if by != O {
		goto b
	}
	if y == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aG != bz {
		goto b
	}
	m.StepsLeft = b - 1
	bA = Fn7207(m, y+16, j+16, aG)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		S = x
		goto k
	}
b:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aH == -1 {
		goto j
	}
	R = P + aH
	aI = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aI != j {
		x = R
		y = aI
		goto M
	}
	S = R
k:
	T = S
N:
	if T == 0 {
		z = t
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	z = bB
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bC == s {
		goto P
	}
	aJ = z
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	goto g
R:
	if N == 0 {
		w = t
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	w = bs
	goto i
z:
	n = D - o
	switch ar {
	default:
		K = g
	case 1:
		goto S
	case 2:
		aw = g
		J = n
		goto l
	case 3:
		goto T
	case 4:
		au = g
		H = n
		goto m
	case 5:
		goto U
	case 6:
		as = g
		F = n
		goto n
	case 7:
		goto V
	}
W:
	az = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aA = az + (bo|K)<<2
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB != -1 {
		goto Y
	}
	N = 0
Z:
	goto R
o:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	K = ax*33 + bn
	goto W
l:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ax = aw*33 + bm
	ay = J + 1
	goto o
p:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	aw = av*33 + bl
	J = I + 1
	goto l
m:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	av = au*33 + bk
	I = H + 1
	goto p
q:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	au = at*33 + bj
	H = G + 1
	goto m
n:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	at = as*33 + bi
	G = F + 1
	goto q
V:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))))
	as = g*33 + bh
	F = D - o + 1
	goto n
S:
	ax = g
	ay = n
	goto o
T:
	av = g
	I = n
	goto p
U:
	at = g
	G = n
	goto q
Y:
	v = az + aB
	bp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bp != K|-2147483648 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bq != E {
		goto c
	}
	m.StepsLeft = b - 1
	br = Fn7207(m, L+16, D, E)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		N = v
		goto Z
	}
c:
	aA = v + 12
	goto X
J:
	aC = 0
	goto K
j:
	T = 0
	goto N
P:
	aJ = 0
	goto Q
E:
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	W = W + U
	X = X + -1
	goto D
}
func Fn6922(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, j, P, C, Q, R, D, f, c, k, E, l, F, G, q, S int32
	var at, r, T, U, s, au, t, V, W, u, av, v, X, Y, w, aw int32
	var Z, g, d, e, ax, z, H, ay, aa, ab, ac, I, J, A, n, o int32
	var B, ad, az, ae, af, ag, ah, x, aA, K, aB, ai, aC, y, L, aj int32
	var aD, ak, aE, aF, h, p, aG, aH, aI, aJ, al, am, aK, aL, aM, an int32
	var aN, aO, aP, ao, aQ, ap, N, aR, i, aq int32
	var ar, aS, aT, aU, O int64
	as = m.G0
	j = as - 144
	m.G0 = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = P - C
	if 23 < uint32(Q) {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(R) <= uint32(P) {
		goto o
	}
	i = 0
b:
	m.G0 = j + 144
	m.StepsLeft = b
	return i
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(G)
	p = h + 9
	if c == 0 {
		goto p
	}
	base.MemoryCopy(m, p, q, c)
p:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(aG)
	if ar != 0 {
		N = G
		O = ar
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aH != 46 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
	if aI != 46 {
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+11)))
	if aJ != 0 {
		goto d
	}
	N = G
	O = 0
j:
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(h))) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aR + k
	i = h
	goto b
q:
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 48
	i = aF
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	aj = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ak = Fn6960(m, aD, L, y, aT, l0+28)
	a = m.M
	b = m.StepsLeft
	if ak == aj {
		aq = aj
		goto h
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = ak
	i = aE
	goto b
o:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = R
	L = aC
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = D + C
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = c + 24
	if c == 0 {
		goto k
	}
	if uint32(k) <= uint32(Q) {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(E) < uint32(k) {
		goto s
	}
	y = E
	L = D
	goto e
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = c + 10
	if uint32(ah) <= uint32(ag) {
		goto u
	}
	x = ag
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(ah) {
		x = x << 1
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	K = Fn7241(m, aA, x)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	h = K
	goto i
k:
	aq = k + C
	goto h
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	ar = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int64)(unsafe.Add(a, uint32(f)))
	q = f + 24
	S = 0
	if q&3 == S {
		goto l
	}
	if c == 0 {
		goto l
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if at != 0 {
		goto x
	}
	n = q
	o = c
c:
	B = n
	ad = o
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if az != 0 {
		goto z
	}
	af = B
A:
	if af == 0 {
		goto t
	}
	goto k
s:
	l = E
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < uint32(k) {
		l = l << 1
		goto B
	}
	m.StepsLeft = b - 1
	F = Fn7241(m, D, l)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	y = l
	L = F
	goto e
f:
	af = 0
	goto A
a:
	if g == 0 {
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ax == 0 {
		J = d
		A = e
		goto m
	}
	if uint32(e) < 4 {
		J = d
		A = e
		goto m
	}
	z = d
	H = e
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = ay ^ 0
	ab = -2139062144
	if (16843008-aa|aa)&ab != ab {
		n = z
		o = H
		goto c
	}
	ac = z + 4
	I = H + -4
	if 3 < uint32(I) {
		z = ac
		H = I
		goto C
	}
	J = ac
	A = I
m:
	if A == 0 {
		goto f
	}
	n = J
	o = A
	goto c
l:
	g = base.B2i32(c != S)
	d = q
	e = c
	goto a
x:
	r = c + -1
	T = 0
	U = base.B2i32(r != T)
	s = f + 25
	if s&3 == T {
		g = U
		d = s
		e = r
		goto a
	}
	if r == 0 {
		g = U
		d = s
		e = r
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if au == 0 {
		n = s
		o = r
		goto c
	}
	t = c + -2
	V = 0
	W = base.B2i32(t != V)
	u = f + 26
	if u&3 == V {
		g = W
		d = u
		e = t
		goto a
	}
	if t == 0 {
		g = W
		d = u
		e = t
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if av == 0 {
		n = u
		o = t
		goto c
	}
	v = c + -3
	X = 0
	Y = base.B2i32(v != X)
	w = f + 27
	if w&3 == X {
		g = Y
		d = w
		e = v
		goto a
	}
	if v == 0 {
		g = Y
		d = w
		e = v
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aw == 0 {
		n = w
		o = v
		goto c
	}
	Z = c + -4
	g = base.B2i32(Z != 0)
	d = f + 28
	e = Z
	goto a
z:
	ae = ad + -1
	if ae != 0 {
		B = B + 1
		ad = ae
		goto y
	}
	goto f
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ai != 0 {
		h = ai
		goto i
	}
	i = 0
	goto b
w:
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 48
	i = aB
	goto b
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = 1
	if al == -2 {
		goto D
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aK != 47 {
		goto E
	}
D:
	m.StepsLeft = b - 1
	aL = Fn7025(m, p, j, am)
	a = m.M
	b = m.StepsLeft
	an = aL
F:
	if an == 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, _consts[39]))
	if aN == 44 {
		goto H
	}
	i = 0
	goto b
G:
	aU = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ao = base.I32_rotl(aP&61440+-4096, int32(20))
	if 11 < uint32(ao) {
		ap = 0
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ao<<2)+uint32(_consts[148])))
	ap = aQ
I:
	N = ap
	O = aU
	goto j
E:
	m.StepsLeft = b - 1
	aM = Fn6992(m, al, p, j, am)
	a = m.M
	b = m.StepsLeft
	an = aM
	goto F
H:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aO + k
	goto g
}
func Fn7098(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if uint32(e) < 1072693248 {
		goto b
	}
	if e+-1072693248|base.I32_wrap_i64(d) != 0 {
		goto c
	}
	if -1 < d {
		goto d
	}
	h = float64(3.141592653589793)
e:
	return h
b:
	if 1071644671 < uint32(e) {
		goto f
	}
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto a
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
d:
	h = float64(0)
	goto e
a:
	return o
f:
	if !(-1 < d) {
		i = float64(1)
		b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
		j = base.F64_sqrt(b)
		k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
		return base.F64_add(k, k)
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
	goto a
}
