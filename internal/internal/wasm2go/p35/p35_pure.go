package p35

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p29"
	"math"
	"unsafe"
)

func Fn173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, X, Y, b, Z, z, d, A, aa, ab, o, ac, ad, p, ae, q int32
	var af, ag, f, B, C, ah, ai, D, j, aj, E, ak, g, r, al, am int32
	var s, an, ao, F, t, ap, G, aq, k, h, H, u, I, J, v, e int32
	var ar, K, l, L, as, at, au, N, av, O, w, aw, ax, P, Q, R int32
	var ay, az, aA, aB, n, S, T, x, y, i, U, V, aC int32
	_, _ = X, ap
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	X = Fn718(m, l0, W)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if l4 != 0 {
		goto h
	}
	z = l2
i:
	if l2 != 0 {
		goto j
	}
	d = z
k:
	A = b + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa == 2 {
		goto l
	}
	base.MemoryCopy(m, A, l1, int32(92))
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au | 4194304
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 71 {
		goto m
	}
	O = N
n:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 71
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if aw&64 == 0 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P != 0 {
		goto q
	}
	Q = 0
r:
	if P != 0 {
		goto s
	}
	R = 0
t:
	y = Q
	i = R
u:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = U
	if y == U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V | 1
	if base.B2i32(i == 0)|V&16 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
e:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
h:
	z = Z
	goto i
j:
	d = l2
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = d
	i = l4
	goto u
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if T == 0 {
		x = n
		goto d
	}
	base.MemoryFill(m, n, int32(0), T)
	x = n
	goto d
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = c - 1
	az = Fn4978(m, ay)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = az
	S = aB | 67108864
	goto f
l:
	base.MemoryCopy(m, A, l1, int32(156))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab&-4194433 | 4194304
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ac&64 == 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p != 0 {
		goto x
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if q&1 != 0 {
		goto z
	}
	f = q
A:
	if l5 == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if D == 0 {
		goto C
	}
	if f != 0 {
		g = f
		goto c
	}
	m.StepsLeft = c - 1
	j = Fn4533(m, D)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if E&1 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = j
	g = j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
C:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r&1 != 0 {
		goto E
	}
	s = r
F:
	if s != 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F&4194304 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = base.B2i32(t != d)
	if t != d {
		goto H
	}
	G = 0
I:
	if G != 0 {
		goto b
	}
	if t != d {
		goto J
	}
K:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	k = (aq + 7) & -8
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(k) <= uint32(H-u) {
		goto L
	}
	I = k + 16
	J = H - h
	if uint32(J) < uint32(I) {
		goto M
	}
	v = J
N:
	m.StepsLeft = c - 1
	e = Fn4978(m, v)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, _consts[2])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + v
	K = e + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = K + k
	l = K
O:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if L&1 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = l
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = l
	S = at & -67108865
	goto f
v:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
	goto w
x:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	goto y
z:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+q)))
	f = ag
	goto A
B:
	if f != 0 {
		C = f
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if B != 0 {
		C = B
		goto g
	}
	g = 0
	goto c
g:
	m.StepsLeft = c - 1
	ah = Fn4533(m, C)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = ah
	goto c
D:
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ak+E))) = j
	g = j
	goto c
E:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(al+r)))
	s = am
	goto F
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an != d {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ao&4 == 0 {
		x = s
		goto d
	}
	goto b
H:
	G = F & 128
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = u + k
	l = u
	goto O
M:
	v = I
	goto N
P:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(as+L))) = l
	goto Q
m:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	O = av
	goto n
o:
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	goto p
q:
	Q = d
	goto r
s:
	R = l4
	goto t
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, aQ, aR, V, aS, W, X, Y, Z, i, aa, ab, ac, p, q int32
	var r, s, aT, aU, ad, ae, t, aV, aW, g, u, af, aX, ag, ah, ai int32
	var v, w, x, y, aY, aZ, aj, ak, z, a0, a1, h, al, am, a2, an int32
	var ao, ap, A, B, C, D, a3, a4, aq, ar, E, a5, j, F, a6, a7 int32
	var G, a8, a9, ba, H, I, J, bb, K, bc, L, bd, as, N, be, at int32
	var bf, f, bg, au, bh, av, aw, bi, bj, l, ax, bk, bl, O, P, bm int32
	var ay, Q, az, n, o, bn, aA, bo, bp, aB, R, aC, S, T, aD, bq int32
	var c, aE, br, bs, bt, aF, aG, aH, aI, aJ, aK, bu, bv, aL, bw, U int32
	var aM, bx, by, bz, bA, bB, bC, bD, bE, aN, aO, bF, bG, bH, bI, bJ int32
	var aP, e int32
	_ = bk
	k = m.G0
	d = k + -64
	m.G0 = d
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aQ&32 != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+260))
	i = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if X == i {
		goto r
	}
	g = X
	u = Y
s:
	af = *(*int32)(unsafe.Add(a, uint32(u)+264))
	aX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aX == g {
		goto t
	}
	h = g
	al = u
u:
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if a2 != h {
		goto e
	}
	an = 16
	ao = l0 + an
	ap = am + an
	if ao == ap {
		goto v
	}
	A = ao
	B = ap
	C = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto x
	}
	D = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[4]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[4]))))
	if aq == ar {
		A = A + D
		B = B + D
		C = C - D
		goto w
	}
	E = aq - ar
g:
	if E != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	j = a5
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if a6 == 8 {
		goto z
	}
	if F != 0 {
		H = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if G != 0 {
		goto A
	}
B:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+32))
	j = ba
	goto y
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
c:
	e = 0
	goto b
d:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if bg&1 == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if au == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*int32)(unsafe.Add(a, uint32(bh+au)))
	if av != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	bi = Fn711(m, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	l = bi
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax == 0 {
		goto E
	}
	O = ax
F:
	P = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P+(bm|O)<<2)))
	if ay == -1 {
		goto k
	}
	Q = ay + P
	az = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if az == l1 {
		S = Q
		goto l
	}
	n = Q
	o = az
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(bn != O) != 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aA != bo {
		goto m
	}
	m.StepsLeft = b - 1
	bp = Fn10583(m, o+16, l1+16, aA)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		S = n
		goto l
	}
m:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aB == -1 {
		goto k
	}
	R = aB + P
	aC = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aC != l1 {
		n = R
		o = aC
		goto G
	}
	S = R
l:
	T = S
H:
	if T == 0 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aE&1 != 0 {
		goto J
	}
	if aE&4 != 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bt = Fn4420(m, bs, l2)
	a = m.M
	b = m.StepsLeft
	aF = bt
L:
	aG = aF
M:
	if aG == 0 {
		goto N
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bv&2 != 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = 0
	if base.B2i32(U&2048 == aM)|(U&16|l3&256) == aM {
		goto P
	}
Q:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bE != 11 {
		e = c
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN&128 != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN | 128
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bH = Fn713(m, c, l1, bG)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ & -129
	if bH != 0 {
		goto S
	}
	aP = c
T:
	e = aP
	goto b
e:
	m.StepsLeft = b - 1
	at = Fn3216(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if at == 0 {
		goto c
	}
	f = at
	goto d
q:
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aR) <= uint32(int32(uint32(V-1)>>2)) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(aS+V)))
	if W != 0 {
		f = W
		goto d
	}
	goto e
U:
	if l2 == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 0 {
		f = as
		goto d
	}
	N = 0
	m.StepsLeft = b - 1
	Fn4470(m, N, 8414540, N)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = N
	goto b
W:
	if l2 != 0 {
		f = l2
		goto d
	}
	K = 0
	m.StepsLeft = b - 1
	Fn4470(m, K, 8533642, K)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = K
	goto b
r:
	aa = 16
	ab = l0 + aa
	ac = Z + aa
	if ab == ac {
		goto X
	}
	p = ab
	q = ac
	r = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto Z
	}
	s = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[4]))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[4]))))
	if ad == ae {
		p = p + s
		q = q + s
		r = r - s
		goto Y
	}
	t = ad - ae
n:
	if t == 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	g = aV
	u = aW
	goto s
X:
	t = 0
	goto n
Z:
	t = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto n
t:
	ag = 16
	ah = l0 + ag
	ai = af + ag
	if ah == ai {
		goto aa
	}
	v = ah
	w = ai
	x = g
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto ac
	}
	y = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[4]))))
	if aj == ak {
		v = v + y
		w = w + y
		x = x - y
		goto ab
	}
	z = aj - ak
o:
	if z == 0 {
		goto U
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	h = a0
	al = a1
	goto u
aa:
	z = 0
	goto o
ac:
	z = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto o
v:
	E = 0
	goto g
x:
	E = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto g
p:
	if I != 0 {
		f = I
		goto d
	}
	J = 0
	m.StepsLeft = b - 1
	Fn4470(m, J, 8533794, J)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = J
	goto b
h:
	I = 0
	goto p
ad:
	I = H
	goto p
f:
	goto ad
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = a7
	goto f
A:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a8 != 1 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a9 != 0 {
		H = 0
		goto f
	}
	goto B
a:
	m.StepsLeft = b
	return 0
V:
	L = 0
	m.StepsLeft = b - 1
	Fn4470(m, L, 8533442, L)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = L
	goto b
i:
	l = f + 132
	goto j
C:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw != 0 {
		l = aw
		goto j
	}
	goto D
E:
	m.StepsLeft = b - 1
	bk = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bl
	goto F
k:
	T = 0
	goto H
I:
	if l3&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	aD = 0
	m.StepsLeft = b - 1
	Fn4470(m, aD, 8619709, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	e = aD
	goto b
J:
	aF = 1
	goto L
K:
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = base.B2i32(br == l2)
	goto M
N:
	if l3&256 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH&4 != 0 {
		goto ae
	}
	aI = 8581714
af:
	if aH&1 != 0 {
		goto ag
	}
	aJ = aI
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aJ
	aK = 0
	m.StepsLeft = b - 1
	Fn4470(m, aK, 8619575, k+-16)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = aK
	goto b
ae:
	aI = 8540116
	goto af
ag:
	aJ = 8606182
	goto ah
O:
	if l3&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	aL = 0
	m.StepsLeft = b - 1
	Fn4470(m, aL, 8394230, k+-32)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = aL
	goto b
P:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if by == 2 {
		goto ai
	}
aj:
	m.StepsLeft = b - 1
	Fn3250(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bB == 2 {
		goto ak
	}
al:
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	if bD != 0 {
		goto c
	}
	goto Q
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U | 16
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC & -17
	goto al
R:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aO = 0
	m.StepsLeft = b - 1
	Fn4470(m, aO, 8619659, k+-48)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = aO
	goto b
S:
	aP = 0
	goto T
}
func Fn640(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ap, cf, cg, aq, e, c, ch, ci, a7, cj, ck, a8, ar, as, a9, ba int32
	var bb, at, bc, bd, q, z, be, J, cl, bf, K, au, L, cm, bg, N int32
	var av, O, cn, aw, P, ax, Q, co, bh, bi, i, j, A, bj, cp, R int32
	var ay, cq, bk, bl, bm, bn, az, bo, aA, r, s, S, bp, cr, bq, br int32
	var aB, d, f, T, cs, bs, U, aC, V, ct, bt, W, aD, X, cu, aE int32
	var Y, aF, Z, cv, bu, bv, k, l, B, cw, aa, aG, cx, bw, bx, by int32
	var bz, aH, bA, aI, t, u, ab, bB, cy, bC, bD, v, bE, bF, bG, aJ int32
	var C, aK, D, aL, bH, cz, cA, aM, bI, bJ, bK, aN, aO, cB, cC, cD int32
	var E, aP, cE, aQ, bL, F, ac, ad, bM, bN, ae, aR, aS, bO, g, af int32
	var h, cF, bP, ag, aT, ah, cG, bQ, ai, aU, aj, cH, aV, ak, aW, al int32
	var cI, bR, bS, n, o, G, bT, cJ, am, aX, cK, bU, bV, bW, bX, aY int32
	var bY, aZ, w, x, an, bZ, cL, b0, b1, H, cM, cN, p, I, ao, a0 int32
	var b2, b3, cO, a1, b4, b5, b6, b7, a2, a3, cP, cQ, cR, cS, cT, a4 int32
	var y, b8, b9, cU, ca, cb, cV, cW, cX, cc, cY, cd, ce, a5, a6 int32
	m.StepsLeft = a - 1
	ap = Fn541(m)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if l0 != 0 {
		y = l0
		goto k
	}
	cg = int32(*(*uint8)(unsafe.Add(b, _consts[8])))
	if cg != 1 {
		goto b
	}
	aq = 4
	e = *(*int32)(unsafe.Add(b, _consts[9]))
	if uint32(e) < uint32(aq) {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, _consts[10]))
	ch = *(*int32)(unsafe.Add(b, uint32(c)))
	if ch == -131072 {
		q = aq
		z = 11760220
		goto g
	}
	ci = *(*int32)(unsafe.Add(b, uint32(c)))
	if ci == 65279 {
		q = aq
		z = 11760224
		goto g
	}
	a7 = 2
	cj = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if cj == 65534 {
		q = a7
		z = 11760228
		goto g
	}
	ck = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ck == 65279 {
		q = a7
		z = 11760232
		goto g
	}
	a8 = 3
	ar = c
	as = 8388618
	a9 = a8
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if ba == bb {
		goto y
	}
	bd = ba - bb
z:
	if bd != 0 {
		goto n
	}
	q = a8
	z = 11760236
g:
	be = *(*int32)(unsafe.Add(b, uint32(z)))
	if be == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, _consts[9])) = e - q
	*(*int32)(unsafe.Add(b, _consts[10])) = q + c
	y = be
k:
	*(*int64)(unsafe.Add(b, _consts[11])) = 0
	*(*int32)(unsafe.Add(b, _consts[12])) = y
	if y != ap {
		goto A
	}
	b8 = 0
B:
	if b8 == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	cV = Fn538(m, ap)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto D
	}
	cX = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	cc = Fn538(m, cX)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cc != 0 {
		goto E
	}
	cd = 258
F:
	if cc != 0 {
		goto G
	}
	ce = 256
H:
	a5 = cd
	a6 = ce
o:
	*(*int32)(unsafe.Add(b, _consts[13])) = a5
	*(*int32)(unsafe.Add(b, _consts[11])) = a6
l:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	a2 = *(*int32)(unsafe.Add(b, _consts[14]))
	if a2 == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(b, _consts[15]))
	if a3 == 0 {
		goto l
	}
	if 2 <= uint32(a3) {
		goto I
	}
	cT = *(*int32)(unsafe.Add(b, uint32(a2)))
	a4 = cT
J:
	if a4 == 0 {
		goto l
	}
	y = a4
	goto k
n:
	J = 0
	if base.B2i32(c&3 == J)|base.B2i32(e == J) == J {
		goto K
	}
	i = c
	j = e
	A = base.B2i32(e != J)
h:
	if A == 0 {
		goto p
	}
	bj = 0
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(bj == cp)|base.B2i32(uint32(j) < 4) == bj {
		goto L
	}
	bo = i
	aA = j
M:
	if aA == 0 {
		goto p
	}
	r = bo
	s = aA
c:
	S = r
	bp = s
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if 0 == cr {
		goto O
	}
	bq = 1
	br = bp - bq
	if br != 0 {
		S = S + bq
		bp = br
		goto N
	}
p:
	aB = 0
P:
	if aB == 0 {
		goto b
	}
	d = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = aB - d
	if uint32(f) < 18 {
		goto q
	}
	T = 0
	if base.B2i32(d&3 == T)|base.B2i32(f == T) == T {
		goto Q
	}
	k = d
	l = f
	B = base.B2i32(f != T)
i:
	if B == 0 {
		goto r
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(95 == cw)|base.B2i32(uint32(l) < 4) == 0 {
		goto R
	}
	bA = k
	aI = l
S:
	if aI == 0 {
		goto r
	}
	t = bA
	u = aI
e:
	ab = t
	bB = u
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if 95 == cy {
		goto U
	}
	bC = 1
	bD = bB - bC
	if bD != 0 {
		ab = ab + bC
		bB = bD
		goto T
	}
r:
	v = 0
V:
	if v == 0 {
		goto q
	}
	bE = v + 1
	bF = 8630667
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if bG != 0 {
		goto W
	}
	bK = bF
X:
	aN = bK
	aO = 0
s:
	m.StepsLeft = a - 1
	cB = Fn10497(m, aO)
	b = m.M
	a = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	m.StepsLeft = a - 1
	cD = Fn10497(m, cC)
	b = m.M
	a = m.StepsLeft
	if cB-cD != 0 {
		d = bE
		goto d
	}
	E = v + 15
	aP = v + 16
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	aQ = cE - 9
	if 31 < uint32(aQ) {
		d = E
		goto d
	}
	if int32(1)<<(uint(aQ)%32)&8388627 != 0 {
		goto Z
	}
	if aQ != 31 {
		d = E
		goto d
	}
	F = aP
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if base.B2i32(uint32(ac-9) < 2)|base.B2i32(ac == 13)|base.B2i32(ac == 32) != 0 {
		goto ab
	}
	if ac != 41 {
		d = F
		goto d
	}
	ad = F + 1
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	bN = bM - 9
	if base.B2i32(23 < uint32(bN))|base.B2i32(int32(1)<<(uint(bN)%32)&8388627 == 0) != 0 {
		goto ad
	}
	ad = ad + 1
	goto ac
y:
	at = 1
	bc = a9 - at
	if bc != 0 {
		ar = ar + at
		as = as + at
		a9 = bc
		goto x
	}
	bd = 0
	goto z
K:
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cl == 0 {
		goto ae
	}
	bf = 1
	K = e - bf
	au = 0
	L = c + bf
	if base.B2i32(L&3 == au)|base.B2i32(K == au) != 0 {
		i = L
		j = K
		A = base.B2i32(K != au)
		goto h
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if cm == 0 {
		r = L
		s = K
		goto c
	}
	bg = 2
	N = e - bg
	av = 0
	O = c + bg
	if base.B2i32(O&3 == av)|base.B2i32(N == av) != 0 {
		i = O
		j = N
		A = base.B2i32(N != av)
		goto h
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if cn == 0 {
		r = O
		s = N
		goto c
	}
	aw = 3
	P = e - aw
	ax = 0
	Q = c + aw
	if base.B2i32(Q&aw == ax)|base.B2i32(P == ax) != 0 {
		i = Q
		j = P
		A = base.B2i32(P != ax)
		goto h
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if co == 0 {
		r = Q
		s = P
		goto c
	}
	bh = 4
	bi = e - bh
	i = c + bh
	j = bi
	A = base.B2i32(bi != 0)
	goto h
ae:
	r = c
	s = e
	goto c
L:
	R = i
	ay = j
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = *(*int32)(unsafe.Add(b, uint32(R)))
	bk = cq ^ 0
	bl = -2139062144
	if (16843008-bk|bk)&bl != bl {
		r = R
		s = ay
		goto c
	}
	bm = 4
	bn = R + bm
	az = ay - bm
	if 3 < uint32(az) {
		R = bn
		ay = az
		goto af
	}
	bo = bn
	aA = az
	goto M
O:
	aB = S
	goto P
ad:
	if bM != 59 {
		d = ad
		goto d
	}
	goto b
q:
	ae = 0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = 2
	aS = 1
	if uint32(e) <= uint32(ae) {
		p = aR
		I = aS
		goto m
	}
	bO = e - ae
	if uint32(bO) < 3 {
		p = aR
		I = aS
		goto m
	}
	g = ae + c
	af = 0
	h = bO - 2
	if base.B2i32(g&3 == af)|base.B2i32(h == af) == af {
		goto ah
	}
	n = g
	o = h
	G = base.B2i32(h != af)
j:
	if G == 0 {
		goto t
	}
	bT = 0
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(bT == cJ)|base.B2i32(uint32(o) < 4) == bT {
		goto ai
	}
	bY = n
	aZ = o
aj:
	if aZ == 0 {
		goto t
	}
	w = bY
	x = aZ
f:
	an = w
	bZ = x
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if 0 == cL {
		goto al
	}
	b0 = 1
	b1 = bZ - b0
	if b1 != 0 {
		an = an + b0
		bZ = b1
		goto ak
	}
t:
	H = 0
am:
	if H == 0 {
		p = aR
		I = aS
		goto m
	}
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(H)+1)))
	if cM != 0 {
		goto u
	}
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(H)+2)))
	if cN != 0 {
		goto u
	}
	p = 4
	I = 0
m:
	ao = c
	a0 = e
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = 1
	if uint32(a0) < uint32(p) {
		a1 = b2
		goto v
	}
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(ao+(p-1)))))
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cO == 0 {
		goto ao
	}
	if b3 != 0 {
		goto w
	}
	a1 = 0
v:
	if I != 0 {
		goto ap
	}
	b4 = 11760220
aq:
	if I != 0 {
		goto ar
	}
	b5 = 11760224
as:
	if a1 != 0 {
		goto at
	}
	b6 = b5
au:
	b7 = *(*int32)(unsafe.Add(b, uint32(b6)))
	if b7 != 0 {
		y = b7
		goto k
	}
	goto b
Q:
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cs == 95 {
		goto av
	}
	bs = 1
	U = f - bs
	aC = 0
	V = d + bs
	if base.B2i32(V&3 == aC)|base.B2i32(U == aC) != 0 {
		k = V
		l = U
		B = base.B2i32(U != aC)
		goto i
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if ct == 95 {
		t = V
		u = U
		goto e
	}
	bt = 2
	W = f - bt
	aD = 0
	X = d + bt
	if base.B2i32(X&3 == aD)|base.B2i32(W == aD) != 0 {
		k = X
		l = W
		B = base.B2i32(W != aD)
		goto i
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cu == 95 {
		t = X
		u = W
		goto e
	}
	aE = 3
	Y = f - aE
	aF = 0
	Z = d + aE
	if base.B2i32(Z&aE == aF)|base.B2i32(Y == aF) != 0 {
		k = Z
		l = Y
		B = base.B2i32(Y != aF)
		goto i
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if cv == 95 {
		t = Z
		u = Y
		goto e
	}
	bu = 4
	bv = f - bu
	k = d + bu
	l = bv
	B = base.B2i32(bv != 0)
	goto i
av:
	t = d
	u = f
	goto e
R:
	aa = k
	aG = l
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = *(*int32)(unsafe.Add(b, uint32(aa)))
	bw = cx ^ 1600085855
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		t = aa
		u = aG
		goto e
	}
	by = 4
	bz = aa + by
	aH = aG - by
	if 3 < uint32(aH) {
		aa = bz
		aG = aH
		goto aw
	}
	bA = bz
	aI = aH
	goto S
U:
	v = ab
	goto V
W:
	aJ = v + 2
	C = bF
	aK = 13
	D = bG
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	bH = 0
	if base.B2i32(aL == bH)|base.B2i32(aK == bH) != 0 {
		aN = C
		aO = D
		goto s
	}
	if D != aL {
		goto ay
	}
az:
	aM = 1
	bI = C + aM
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if bJ != 0 {
		aJ = aJ + aM
		C = bI
		aK = aK - aM
		D = bJ
		goto ax
	}
	bK = bI
	goto X
ay:
	m.StepsLeft = a - 1
	cz = Fn10497(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cA = Fn10497(m, aL)
	b = m.M
	a = m.StepsLeft
	if cz != cA {
		aN = C
		aO = D
		goto s
	}
	goto az
Z:
	bL = 1
	E = E + bL
	aP = aP + bL
	goto Y
ab:
	F = F + 1
	goto aa
u:
	ae = H - c + 4
	goto ag
ah:
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cF == 0 {
		goto aA
	}
	bP = 1
	ag = h - bP
	aT = 0
	ah = g + bP
	if base.B2i32(ah&3 == aT)|base.B2i32(ag == aT) != 0 {
		n = ah
		o = ag
		G = base.B2i32(ag != aT)
		goto j
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if cG == 0 {
		w = ah
		x = ag
		goto f
	}
	bQ = 2
	ai = h - bQ
	aU = 0
	aj = g + bQ
	if base.B2i32(aj&3 == aU)|base.B2i32(ai == aU) != 0 {
		n = aj
		o = ai
		G = base.B2i32(ai != aU)
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if cH == 0 {
		w = aj
		x = ai
		goto f
	}
	aV = 3
	ak = h - aV
	aW = 0
	al = g + aV
	if base.B2i32(al&aV == aW)|base.B2i32(ak == aW) != 0 {
		n = al
		o = ak
		G = base.B2i32(ak != aW)
		goto j
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if cI == 0 {
		w = al
		x = ak
		goto f
	}
	bR = 4
	bS = h - bR
	n = g + bR
	o = bS
	G = base.B2i32(bS != 0)
	goto j
aA:
	w = g
	x = h
	goto f
ai:
	am = n
	aX = o
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = *(*int32)(unsafe.Add(b, uint32(am)))
	bU = cK ^ 0
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		w = am
		x = aX
		goto f
	}
	bW = 4
	bX = am + bW
	aY = aX - bW
	if 3 < uint32(aY) {
		am = bX
		aX = aY
		goto aB
	}
	bY = bX
	aZ = aY
	goto aj
al:
	H = an
	goto am
w:
	ao = p + ao
	a0 = a0 - p
	goto an
ao:
	if b3 != 0 {
		a1 = b2
		goto v
	}
	goto w
ap:
	b4 = 11760228
	goto aq
ar:
	b5 = 11760232
	goto as
at:
	b6 = b4
	goto au
I:
	cP = *(*int32)(unsafe.Add(b, _consts[10]))
	cQ = *(*int32)(unsafe.Add(b, _consts[9]))
	m.StepsLeft = a - 1
	cR = Fn539(m, cP, cQ, a2, a3)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	a4 = cR
	goto J
A:
	b8 = ap
	goto B
C:
	m.StepsLeft = a - 1
	b9 = Fn538(m, y)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if b9 != 0 {
		goto aC
	}
	ca = 255
aD:
	if b9 != 0 {
		goto aE
	}
	cb = 256
aF:
	a5 = ca
	a6 = cb
	goto o
aC:
	ca = 0
	goto aD
aE:
	cb = 0
	goto aF
D:
	a5 = 0
	a6 = 257
	goto o
E:
	cd = 257
	goto F
G:
	ce = 0
	goto H
}
func Fn759(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ad, b, J, l, n, o, p, q, r, s, t, z, A, ae, af int32
	var K, ag, L, N, B, g, f, h, O, P, ah, ai, C, Q, R, aj int32
	var ak, al, am, an, S, T, U, D, i, j, e, k, u, V, v, w int32
	var ao, x, ap, aq, ar, E, W, X, as, at, au, av, aw, y, F, Y int32
	var ax, Z, aa, G, ab, H, ac, ay, I, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH int32
	var aI int64
	_, _, _, _ = ah, am, aq, av
	d = 0
	ad = m.G0
	b = ad - 400
	m.G0 = b
	J = -1
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	s = d
	t = d
	z = d
	A = d
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch J - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ae == 1 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[17]))
	L = ag
	N = 0
k:
	B = N
	g = L
	f = p
	h = r
	O = z
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if B == 0 {
		goto l
	}
	if O == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = n
	m.StepsLeft = c - 1
	Fn10413(m, 1)
	a = m.M
	c = m.StepsLeft
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = b + 400
	m.StepsLeft = c
	return
b:
	ax = int32(m.ExcTag)
	aI = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ax == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	m.StepsLeft = c
	return
c:
	goto o
d:
	D = S
	i = l
	j = T
	e = q
	k = s
	u = t
	V = z
	v = U
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if D == 0 {
		goto r
	}
	if V != 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = c - 1
	av = m.T0[as].(func(*base.Module, int32, int32) int32)(m, at, au)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		Y = v
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = k
	y = i
	F = e
f:
	D = 0
	i = y
	j = j - 1
	e = F
	v = y
	goto e
h:
	L = o
	N = 1
	goto k
i:
	S = 1
	T = n
	U = A
	goto d
j:
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	K = *(*int32)(unsafe.Add(a, _consts[20]))
	S = 0
	T = K
	U = af + K*24
	goto d
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == 0 {
		goto c
	}
	ah = 12716144
	ai = *(*int32)(unsafe.Add(a, _consts[18]))
	C = b + 16
	*(*int32)(unsafe.Add(a, _consts[18])) = C
	Q = b + 12
	R = 0
	if 0|base.B2i32(Q == R) == R {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	B = 1
	f = P
	h = ai
	O = 0
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = Q
	goto u
v:
	B = 0
	g = g + 4
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+84))
	al = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.StepsLeft = c - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, aj, ak)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		Y = A
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = h
	goto v
s:
	*(*int32)(unsafe.Add(a, _consts[18])) = k
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = j
	m.StepsLeft = c - 1
	Fn10413(m, 1)
	a = m.M
	c = m.StepsLeft
	goto n
r:
	if j == 0 {
		goto c
	}
	w = v - 24
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v-16))))
	if ao == 0 {
		y = w
		F = e
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if ap == 0 {
		y = w
		F = x
		goto f
	}
	aq = 12716144
	ar = *(*int32)(unsafe.Add(a, _consts[18]))
	E = b + 192
	*(*int32)(unsafe.Add(a, _consts[18])) = E
	W = b + 12
	X = 0
	if 0|base.B2i32(W == X) == X {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	D = 1
	i = w
	e = x
	k = ar
	u = x + 40
	V = 0
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(E))) = W
	goto x
p:
	Z = int32(aI)
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	G = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = b + 12
	H = 0
	ac = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if base.B2i32(ac == H)|base.B2i32(ab == H) == H {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if I != 0 {
		goto A
	}
	m.StepsLeft = c - 1
	Fn10404(m, G, aa)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if ay == ab {
		goto B
	}
	I = 0
C:
	goto z
B:
	I = ac
	goto C
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+396))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+392))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+388))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+376))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+372))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+368))
	J = I
	l = aA
	n = az
	o = aE
	p = aF
	q = aB
	r = aG
	s = aD
	t = aC
	z = aa
	A = Y
	goto g
}
func Fn903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, d, f, at, au, av, z, aw, ax, ay, az, h, aA, aB, aC, A int32
	var aD, aE, B, aF, C, aG, aH, D, aI, aJ, g, E, F, G, H, I int32
	var i, j, k, q, aK, l, aL, J, aM, r, s, K, t, L, N, aN int32
	var n, u, aO, O, P, Q, R, v, S, w, T, U, o, V, aP, W int32
	var X, Y, Z, c, aa, ab, ac, aQ, ad, ae, af, ag, x, p, aR, aS int32
	var ah, aT, aU, aV, ai, aj, aW, aX, aY, ak, al, aZ, a0, am, a1, a2 int32
	var an, a3, a4, ao, a5, a6, a7, a8, ap, a9, aq, ba, ar, bb, y, bc int32
	var bd, e int32
	var be, bf, bg, bh int64
	_, _, _, _ = at, ay, aU, bc
	as = m.G0
	d = as - 48
	m.G0 = d
	f = l1 & 536870911
	if base.B2i32(l2 == 0)|base.B2i32(4294967292 < uint32(f-6)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	at = Fn3137(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if z == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if aw&1 != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	m.StepsLeft = b - 1
	ay = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, ax, 0, d+40)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
e:
	if f == 4 {
		goto j
	}
	if f == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aX == 0 {
		goto l
	}
	switch f - 3 {
	case 0, 2:
		goto f
	default:
	}
m:
	ak = -1
	if l3 == 0 {
		e = ak
		goto b
	}
	al = 0
	m.StepsLeft = b - 1
	Fn3058(m, l0, al, 2, 1, 51, 8506581, al)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = ak
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
j:
	h = -1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aA != 0 {
		e = h
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aB != 0 {
		e = h
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if A == 0 {
		e = h
		goto b
	}
	m.StepsLeft = b - 1
	aD = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l0, 4, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		e = h
		goto b
	}
	e = 0
	goto b
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ap = a7 - a8
	if l1&536870912|base.B2i32(ap <= 0) != 0 {
		goto h
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if a9&96 == 64 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = 0
	m.StepsLeft = b - 1
	Fn3058(m, l0, aq, 2, aq, 53, 8718460, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
h:
	ar = 0
	if f|base.B2i32(l2 == ar) == ar {
		goto n
	}
o:
	y = 0
	if l1&1073741824 == y {
		e = y
		goto b
	}
	m.StepsLeft = b - 1
	bc = Fn3120(m, l0, 7)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = y
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if B != 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 12485836 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	if C == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aG != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aH != 0 {
		goto d
	}
	D = 0
	m.StepsLeft = b - 1
	aI = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, D, l2)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if base.B2i32(l2 == D)|base.B2i32(aI == 0) != 0 {
		goto c
	}
q:
	g = d + 40
	E = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	G = F - 97
	if base.B2i32(22 < uint32(G))|base.B2i32(int32(1)<<(uint(G)%32)&4325377 == E) != 0 {
		goto r
	}
	H = F
s:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
	I = 0
	i = I
	j = I
	k = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 3 {
		goto u
	}
v:
	if j != 0 {
		goto w
	}
	l = 1
x:
	if k != 0 {
		goto y
	}
	J = l
z:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(J+g))) = uint8(aM)
	be = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bf
	K = 8608688
	t = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	L = 4
	N = t & 255
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if base.B2i32(N == aN)|0 == 0 {
		goto A
	}
	S = K
	w = L
B:
	if w == 0 {
		goto C
	}
	T = S
	U = w
D:
	o = T
	V = U
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if t&255 == aP {
		goto F
	}
	W = 1
	X = V - W
	if X != 0 {
		o = o + W
		V = X
		goto E
	}
C:
	Y = 0
G:
	if Y == 0 {
		goto H
	}
	Z = 0
	m.StepsLeft = b - 1
	c = Fn10607(m, 1168)
	a = m.M
	b = m.StepsLeft
	if c == Z {
		p = Z
		goto i
	}
	aa = 0
	base.MemoryFill(m, c, aa, int32(112))
	ab = 43
	m.StepsLeft = b - 1
	ac = Fn10588(m, g, ab)
	a = m.M
	b = m.StepsLeft
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aQ == ab {
		goto I
	}
	ad = aa
J:
	if ad == 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	af = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 6089
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 6090
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 6091
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6092
	ag = d + 16
	bg = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 140
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	if x != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, _consts[25])) = c
	p = c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	if p != 0 {
		goto O
	}
	ai = 0
	aj = 1
	m.StepsLeft = b - 1
	Fn3058(m, l0, ai, aj, aj, 50, 8592787, ai)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = -1
	goto b
p:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	goto c
d:
	if l2 == 0 {
		goto c
	}
	goto q
r:
	H = 119
	goto s
g:
	i = i + 1
	j = r
	k = s
	goto t
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i+(l0+67)))))
	if q != 43 {
		goto P
	}
	r = j
	s = 1
	goto g
Q:
	if q != 0 {
		r = j
		s = k
		goto g
	}
	goto v
P:
	if q != 98 {
		goto Q
	}
	r = 1
	s = k
	goto g
w:
	aK = 98
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aK)
	l = 2
	goto x
y:
	aL = 43
	*(*uint8)(unsafe.Add(a, uint32(l+g))) = uint8(aL)
	J = l + 1
	goto z
A:
	n = K
	u = L
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	O = aO ^ N*16843009
	P = -2139062144
	if (16843008-O|O)&P != P {
		T = n
		U = u
		goto D
	}
	Q = 4
	R = n + Q
	v = u - Q
	if 3 < uint32(v) {
		n = R
		u = v
		goto R
	}
	S = R
	w = v
	goto B
F:
	Y = o
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	p = 0
	goto i
I:
	ad = ac
	goto J
K:
	if t == 114 {
		goto S
	}
	ae = 4
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	goto L
S:
	ae = 8
	goto T
M:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = c
	goto N
O:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aS = aR&65439 | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aS)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ah <= 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	aU = Fn10558(m, aT, ah, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto c
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if am != 0 {
		goto U
	}
V:
	an = -1
	if l3 == 0 {
		e = an
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	ao = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(f<<(uint(ao)%32))+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a4
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, ao, 1, 51, 8457953, d+32)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = an
	goto b
l:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY == 0 {
		goto f
	}
	switch f - 3 {
	case 0, 2:
		goto f
	default:
		goto m
	}
U:
	m.StepsLeft = b - 1
	a1 = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto c
	}
	goto V
n:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bb
	goto o
}
func Fn1267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, cp, bg, f, D, s, cq, X, aI, Y, cr, Z, aJ, aa, cs, bh int32
	var ab, aK, ac, ct, bi, x, y, Q, cu, ad, aL, cv, bj, bk, bl, bm int32
	var aM, bn, aN, E, F, ae, bo, cw, bp, bq, br, cx, cy, cz, cA, cB int32
	var af, R, cC, aO, cD, cE, G, cF, S, cG, bs, aP, cH, ag, bt, bu int32
	var t, h, o, ah, cI, bv, ai, aQ, aj, cJ, bw, ak, aR, al, cK, aS int32
	var am, aT, an, cL, bx, by, z, A, T, cM, ao, aU, cN, bz, bA, bB int32
	var bC, aV, bD, aW, H, I, ap, bE, cO, bF, bG, e, aX, g, aq, bH int32
	var l, bI, cP, cQ, d, ar, bJ, bK, bL, J, aY, cR, bM, bN, u, as int32
	var cS, at, aZ, au, cT, av, a0, aw, cU, bO, ax, a1, ay, cV, bP, B int32
	var C, U, cW, az, a2, cX, bQ, bR, bS, bT, a3, bU, a4, K, L, aA int32
	var bV, cY, bW, bX, N, aB, bY, q, a5, V, v, bZ, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, w, b0, O, c7, b1, a6, c8, b2, a7, c9, b3, a8 int32
	var da, b4, a9, db, b5, ba, dc, b6, b7, dd, b8, de, df, dg, dh, P int32
	var b9, di, dj, dk, dl, ca, dm, dn, do, dp, cb, cc, aC, c, dq, r int32
	var cd, ce, aD, aE, cf, k, p, dr, ds, j, i, dt, du, cg, ch, dv int32
	var dw, dx, bb, bc, dy, dz, dA, dB, ci, aF, n, dC, dD, cj, ck, dE int32
	var dF, dG, bd, be, dH, dI, dJ, dK, cl, aG, cm, dL, bf, aH, dM, cn int32
	var co int32
	W = 0
	cp = m.G0
	bg = 16
	f = cp - bg
	m.G0 = f
	D = l0 + bg
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(D&3 == W)|base.B2i32(s == W) == W {
		goto G
	}
	x = D
	y = s
	Q = base.B2i32(s != W)
h:
	if Q == 0 {
		goto s
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(38 == cu)|base.B2i32(uint32(y) < 4) == 0 {
		goto H
	}
	bn = x
	aN = y
I:
	if aN == 0 {
		goto s
	}
	E = bn
	F = aN
d:
	ae = E
	bo = F
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if 38 == cw {
		goto K
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		ae = ae + bp
		bo = bq
		goto J
	}
s:
	br = 0
L:
	if br == 0 {
		goto M
	}
	if l1 == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	cz = Fn1268(m, l3, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = cB
	R = cz
O:
	cC = base.I32_div_u_s(af, int32(5))
	aO = af + cC + 2
	if uint32(aO) < uint32(af) {
		goto P
	}
	m.StepsLeft = b - 1
	G = Fn4978(m, aO&-8+24)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	S = l2 & 48
	if l1 != 0 {
		goto Q
	}
	if S != 0 {
		goto R
	}
	bs = 9225508
S:
	aP = bs
T:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = D + cH
	bt = 0
	bu = G + 16
	t = bu
	h = D
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ag) <= uint32(h) {
		aH = t
		goto o
	}
	o = ag - h
	ah = 0
	if base.B2i32(h&3 == ah)|base.B2i32(o == ah) == ah {
		goto U
	}
	z = h
	A = o
	T = base.B2i32(o != ah)
i:
	if T == 0 {
		goto t
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if base.B2i32(38 == cM)|base.B2i32(uint32(A) < 4) == 0 {
		goto V
	}
	bD = z
	aW = A
W:
	if aW == 0 {
		goto t
	}
	H = bD
	I = aW
e:
	ap = H
	bE = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 38 == cO {
		goto Y
	}
	bF = 1
	bG = bE - bF
	if bG != 0 {
		ap = ap + bF
		bE = bG
		goto X
	}
t:
	e = 0
Z:
	if e == 0 {
		goto aa
	}
	if h != e {
		goto ab
	}
	g = t
ac:
	aq = ag - e
	if aq <= 3 {
		goto ad
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bH
	l = e + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bI == 35 {
		goto ae
	}
	bM = 32
	bN = ag - l
	if bM <= bN {
		goto af
	}
	u = bN
ag:
	as = 0
	if base.B2i32(l&3 == as)|base.B2i32(u == as) == as {
		goto ah
	}
	B = l
	C = u
	U = base.B2i32(u != as)
j:
	if U == 0 {
		goto u
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(59 == cW)|base.B2i32(uint32(C) < 4) == 0 {
		goto ai
	}
	bU = B
	a4 = C
aj:
	if a4 == 0 {
		goto u
	}
	K = bU
	L = a4
f:
	aA = K
	bV = L
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if 59 == cY {
		goto al
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		aA = aA + bW
		bV = bX
		goto ak
	}
u:
	N = 0
am:
	if base.B2i32(N == 0)|base.B2i32(N == l) != 0 {
		goto c
	}
	aB = N - l
	bY = 0
	q = 5381
	a5 = bY
	V = bY
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l + a5
	bZ = aB + V
	if 8 <= uint32(bZ) {
		goto ao
	}
	O = l - V
	switch bZ - 1 {
	case 0:
		goto ap
	case 1:
		b5 = q
		ba = O
		goto v
	case 2:
		goto aq
	case 3:
		b3 = q
		a8 = O
		goto w
	case 4:
		goto ar
	case 5:
		b1 = q
		a6 = O
		goto x
	case 6:
		goto as
	default:
		b8 = q
	}
at:
	de = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	df = *(*int32)(unsafe.Add(a, uint32(aP)))
	dg = base.I32_rem_u_s(b8|-2147483648, df)
	dh = *(*int32)(unsafe.Add(a, uint32(de+dg<<2)))
	P = dh
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b9 == 0 {
		goto av
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(P+4))))
	if aB != di {
		goto y
	}
	m.StepsLeft = b - 1
	dj = Fn10583(m, l, b9, aB)
	a = m.M
	b = m.StepsLeft
	if dj != 0 {
		goto y
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P+8)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = dl
	ca = 0
aw:
	if ca != -1 {
		goto ax
	}
	if base.B2i32(bI != 97)|base.B2i32(S != 32)|base.B2i32(aB != 4) != 0 {
		goto c
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if dn != 112 {
		goto c
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if do != 111 {
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dp != 115 {
		goto c
	}
	cb = 39
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
	cc = cb
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	aC = N
	c = cc
az:
	if base.B2i32(l2&1 == bt)&base.B2i32(c == 39)|base.B2i32(l2&2 == bt)&base.B2i32(c == 34) != 0 {
		goto p
	}
	if R == 0 {
		goto aA
	}
	r = -1
	switch R - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		aD = 127
		aE = 9313872
		goto k
	case 4:
		goto aE
	case 5:
		goto aF
	case 6:
		goto aG
	case 7:
		goto aH
	case 8, 9, 10:
		goto aI
	case 11, 12:
		goto aJ
	default:
		p = r
	}
b:
	if p == -1 {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dr != 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = ds
	i = 0
aK:
	switch R {
	case 0:
		goto aL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto z
	default:
		ci = 0
	}
aM:
	aF = ci
q:
	n = aF + g
	if i != 0 {
		goto aN
	}
	cm = n
aO:
	t = cm
	h = aC + 1
	goto n
A:
	m.G0 = f + 16
	m.StepsLeft = b
	return cn
l:
	cn = l0
	goto A
G:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cq == 38 {
		goto aP
	}
	X = s - 1
	aI = 0
	Y = l0 + 17
	if base.B2i32(Y&3 == aI)|base.B2i32(X == aI) != 0 {
		x = Y
		y = X
		Q = base.B2i32(X != aI)
		goto h
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cr == 38 {
		E = Y
		F = X
		goto d
	}
	Z = s - 2
	aJ = 0
	aa = l0 + 18
	if base.B2i32(aa&3 == aJ)|base.B2i32(Z == aJ) != 0 {
		x = aa
		y = Z
		Q = base.B2i32(Z != aJ)
		goto h
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cs == 38 {
		E = aa
		F = Z
		goto d
	}
	bh = 3
	ab = s - bh
	aK = 0
	ac = l0 + 19
	if base.B2i32(ac&bh == aK)|base.B2i32(ab == aK) != 0 {
		x = ac
		y = ab
		Q = base.B2i32(ab != aK)
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ct == 38 {
		E = ac
		F = ab
		goto d
	}
	bi = s - 4
	x = l0 + 20
	y = bi
	Q = base.B2i32(bi != 0)
	goto h
aP:
	E = D
	F = s
	goto d
H:
	ad = x
	aL = y
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	bj = cv ^ 640034342
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		E = ad
		F = aL
		goto d
	}
	bl = 4
	bm = ad + bl
	aM = aL - bl
	if 3 < uint32(aM) {
		ad = bm
		aL = aM
		goto aQ
	}
	bn = bm
	aN = aM
	goto I
K:
	br = ae
	goto L
M:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cx&64 != 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cy + 1
	goto l
N:
	af = s
	R = 1
	goto O
m:
	m.StepsLeft = b
	return 0
P:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cD&64 != 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cE + 1
	goto l
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(S)>>2))+uint32(_consts[28])))
	aP = cG
	goto T
R:
	bs = 9225500
	goto S
aR:
	dM = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(dM)
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aH - bu
	cn = G
	goto A
o:
	goto aR
U:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cI == 38 {
		goto aS
	}
	bv = 1
	ai = o - bv
	aQ = 0
	aj = h + bv
	if base.B2i32(aj&3 == aQ)|base.B2i32(ai == aQ) != 0 {
		z = aj
		A = ai
		T = base.B2i32(ai != aQ)
		goto i
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cJ == 38 {
		H = aj
		I = ai
		goto e
	}
	bw = 2
	ak = o - bw
	aR = 0
	al = h + bw
	if base.B2i32(al&3 == aR)|base.B2i32(ak == aR) != 0 {
		z = al
		A = ak
		T = base.B2i32(ak != aR)
		goto i
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cK == 38 {
		H = al
		I = ak
		goto e
	}
	aS = 3
	am = o - aS
	aT = 0
	an = h + aS
	if base.B2i32(an&aS == aT)|base.B2i32(am == aT) != 0 {
		z = an
		A = am
		T = base.B2i32(am != aT)
		goto i
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cL == 38 {
		H = an
		I = am
		goto e
	}
	bx = 4
	by = o - bx
	z = h + bx
	A = by
	T = base.B2i32(by != 0)
	goto i
aS:
	H = h
	I = o
	goto e
V:
	ao = z
	aU = A
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	bz = cN ^ 640034342
	bA = -2139062144
	if (16843008-bz|bz)&bA != bA {
		H = ao
		I = aU
		goto e
	}
	bB = 4
	bC = ao + bB
	aV = aU - bB
	if 3 < uint32(aV) {
		ao = bC
		aU = aV
		goto aT
	}
	bD = bC
	aW = aV
	goto W
Y:
	e = ap
	goto Z
aa:
	if o != 0 {
		goto aU
	}
aV:
	aH = o + t
	goto o
aU:
	base.MemoryCopy(m, t, h, o)
	goto aV
ab:
	aX = e - h
	if aX != 0 {
		goto aW
	}
aX:
	g = aX + t
	goto ac
aW:
	base.MemoryCopy(m, t, h, aX)
	goto aX
ad:
	if aq != 0 {
		goto aY
	}
aZ:
	aH = aq + g
	goto o
aY:
	base.MemoryCopy(m, g, e, aq)
	goto aZ
p:
	bf = aC - e
	if bf != 0 {
		goto a0
	}
a1:
	t = bf + g
	h = aC
	goto n
c:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dL)
	t = g + 1
	h = l
	goto n
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 2
	m.StepsLeft = b - 1
	cP = Fn1270(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto m
	}
	if cP == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(l1 == 0)&(base.B2i32(63 < uint32(d))|base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(d))%64)&-5764608364847824897 != 0)) != 0 {
		goto c
	}
	ar = 1
	switch base.I32_rotl(S, int32(28)) {
	case 0:
		goto a2
	case 1, 2:
		goto a3
	case 3:
		goto a4
	default:
		J = ar
	}
g:
	aY = J
B:
	if base.B2i32(aY == 0)|base.B2i32(S == 48)&base.B2i32(d == 13) != 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = cR
	c = d
	goto az
a3:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto a5
	}
	bL = 0
a6:
	if base.B2i32(uint32(d-32) < 55264)|bL != 0 {
		J = ar
		goto g
	}
	J = base.B2i32(uint32(d-65536) < 4294967294) & base.B2i32(uint32(d-57344) < 1056768)
	goto g
a4:
	if base.B2i32(d != 11)&base.B2i32(uint32(d-9) < 5)|(base.B2i32(uint32(d-32) < 95)|base.B2i32(uint32(d-160) < 55136)) != 0 {
		J = ar
		goto g
	}
	bK = 65534
	if base.B2i32(d&bK == bK)|base.B2i32(uint32(d-1114112) < 4293910528) != 0 {
		J = 0
		goto g
	}
	aY = base.B2i32(uint32(d-65008) < 4294967264)
	goto B
a2:
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto a7
	}
	bJ = 0
a8:
	if base.B2i32(uint32(d-32) < 95)|bJ|base.B2i32(uint32(d-160) < 55136) != 0 {
		J = ar
		goto g
	}
	aY = base.B2i32(uint32(d-57344) < 1056768)
	goto B
a7:
	bJ = base.B2i32(uint32(d) <= 13)
	goto a8
a5:
	bL = base.B2i32(uint32(d) <= 13)
	goto a6
af:
	u = bM
	goto ag
ah:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cS == 59 {
		goto a9
	}
	at = u - 1
	aZ = 0
	au = e + 2
	if base.B2i32(au&3 == aZ)|base.B2i32(at == aZ) != 0 {
		B = au
		C = at
		U = base.B2i32(at != aZ)
		goto j
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if cT == 59 {
		K = au
		L = at
		goto f
	}
	av = u - 2
	a0 = 0
	co = 3
	aw = e + co
	if base.B2i32(aw&co == a0)|base.B2i32(av == a0) != 0 {
		B = aw
		C = av
		U = base.B2i32(av != a0)
		goto j
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cU == 59 {
		K = aw
		L = av
		goto f
	}
	bO = 3
	ax = u - bO
	a1 = 0
	ay = e + 4
	if base.B2i32(ay&bO == a1)|base.B2i32(ax == a1) != 0 {
		B = ay
		C = ax
		U = base.B2i32(ax != a1)
		goto j
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cV == 59 {
		K = ay
		L = ax
		goto f
	}
	bP = u - 4
	B = e + 5
	C = bP
	U = base.B2i32(bP != 0)
	goto j
a9:
	K = l
	L = u
	goto f
ai:
	az = B
	a2 = C
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	bQ = cX ^ 993737531
	bR = -2139062144
	if (16843008-bQ|bQ)&bR != bR {
		K = az
		L = a2
		goto f
	}
	bS = 4
	bT = az + bS
	a3 = a2 - bS
	if 3 < uint32(a3) {
		az = bT
		a2 = a3
		goto ba
	}
	bU = bT
	a4 = a3
	goto aj
al:
	N = aA
	goto am
ao:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(v+7))))
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(v+6))))
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(v+5))))
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(v+4))))
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(v+1))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	w = 33
	b0 = 8
	q = cZ + (c0+(c1+(c2+(c3+(c4+(c5+(c6+q*w)*w)*w)*w)*w)*w)*w)*w
	a5 = a5 + b0
	V = V - b0
	goto an
C:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	b8 = dd + b6*33
	goto at
v:
	dc = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	b6 = dc + b5*33
	b7 = ba + 1
	goto C
D:
	db = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	b5 = db + b4*33
	ba = a9 + 1
	goto v
w:
	da = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	b4 = da + b3*33
	a9 = a8 + 1
	goto D
E:
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	b3 = c9 + b2*33
	a8 = a7 + 1
	goto w
x:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(a6))))
	b2 = c8 + b1*33
	a7 = a6 + 1
	goto E
as:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	b1 = c7 + q*33
	a6 = l - V + 1
	goto x
ap:
	b6 = q
	b7 = O
	goto C
aq:
	b4 = q
	a9 = O
	goto D
ar:
	b2 = q
	a7 = O
	goto E
av:
	ca = -1
	goto aw
y:
	P = P + 16
	goto au
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = dm
	goto ay
aA:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = c
	i = dq
	goto aK
a:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = k
	p = 0
	goto b
aI:
	if 93 < uint32(c-32) {
		p = r
		goto b
	}
	k = c
	goto a
aJ:
	if c == 92 {
		p = r
		goto b
	}
	if 4294967202 <= uint32(c-126) {
		k = c
		goto a
	}
	p = r
	goto b
k:
	if uint32(c) < 128 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	cf = Fn1283(m, aE, c, aD)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		k = cf
		goto a
	}
	p = r
	goto b
aF:
	aD = 128
	aE = 9314896
	goto k
aH:
	aD = 128
	aE = 9314384
	goto k
aG:
	if c == 127 {
		p = r
		goto b
	}
	aD = 128
	aE = 9313360
	goto k
aC:
	if base.B2i32(uint32(c) < 128)|base.B2i32(uint32(c-160) < 96) != 0 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	ce = Fn1283(m, 9313248, c, 27)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		k = ce
		goto a
	}
	p = r
	goto b
aD:
	if base.B2i32(uint32(c) < 164)|base.B2i32(uint32(c-191) < 65) != 0 {
		k = c
		goto a
	}
	m.StepsLeft = b - 1
	cd = Fn1283(m, 9313136, c, 27)
	a = m.M
	b = m.StepsLeft
	if cd != 0 {
		k = cd
		goto a
	}
	p = r
	goto b
aE:
	if base.B2i32(c == 173)|base.B2i32(uint32(c) < 161) != 0 {
		k = c
		goto a
	}
	if c == 8470 {
		goto bb
	}
	if c == 167 {
		goto bc
	}
	if base.B2i32(c == 1037)|base.B2i32(94 < uint32(c-1025))|(base.B2i32(c == 1104)|base.B2i32(c == 1117)) != 0 {
		p = r
		goto b
	}
	k = c - 864
	goto a
aB:
	if uint32(c) <= 255 {
		k = c
		goto a
	}
	p = r
	goto b
bb:
	k = 240
	goto a
bc:
	k = 253
	goto a
z:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	ci = 1
	goto aM
aL:
	if uint32(j) <= 127 {
		goto z
	}
	if uint32(j) <= 2047 {
		goto bd
	}
	if uint32(j) <= 65535 {
		goto be
	}
	bb = 63
	bc = 128
	dy = j&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(dy)
	dz = int32(uint32(j)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dz)
	dA = int32(uint32(j)>>6)&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dA)
	dB = int32(uint32(j)>>12)&bb | bc
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dB)
	aF = 4
	goto q
bd:
	dt = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dt)
	du = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(du)
	aF = 2
	goto q
be:
	cg = 63
	ch = 128
	dv = j&cg | ch
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(dv)
	dw = int32(uint32(j)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dw)
	dx = int32(uint32(j)>>6)&cg | ch
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dx)
	aF = 3
	goto q
aN:
	switch R {
	case 0:
		goto bf
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto F
	default:
		cl = 0
	}
bg:
	aG = cl
r:
	cm = aG + n
	goto aO
F:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(i)
	cl = 1
	goto bg
bf:
	if uint32(i) <= 127 {
		goto F
	}
	if uint32(i) <= 2047 {
		goto bh
	}
	if uint32(i) <= 65535 {
		goto bi
	}
	bd = 63
	be = 128
	dH = i&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(dH)
	dI = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dI)
	dJ = int32(uint32(i)>>6)&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dJ)
	dK = int32(uint32(i)>>12)&bd | be
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dK)
	aG = 4
	goto r
bh:
	dC = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dC)
	dD = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dD)
	aG = 2
	goto r
bi:
	cj = 63
	ck = 128
	dE = i&cj | ck
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(dE)
	dF = int32(uint32(i)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dF)
	dG = int32(uint32(i)>>6)&cj | ck
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(dG)
	aG = 3
	goto r
a0:
	base.MemoryCopy(m, g, e, bf)
	goto a1
}
func Fn1455(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aq, c, ar, as, H, I, at, J, f, q, K, L, g, j, au int32
	var N, O, r, s, P, Q, av, aw, R, k, S, l, T, ax, ay, t int32
	var U, u, V, az, W, X, aA, v, w, x, y, z, aB, aC, e, d int32
	var aD, aE, aF, aG, Y, A, h, i, aH, Z, aI, aa, ab, n, B, aJ int32
	var o, aK, aL, aM, aN, ac, C, aO, ad, ae, af, ag, D, E, aP, aQ int32
	var ah, F, aR, aS, G, aT, ai, aj, aU, ak, al, am, aV, aW, aX, aY int32
	var aZ, an, a0, a1, a2, a3, a4, a5, ao, a6, a7, ap, a8, a9, ba int32
	_, _ = aV, a0
	p = 0
	aq = m.G0
	c = aq - 96
	m.G0 = c
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if ar == 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-3) <= 4294967293 {
		goto q
	}
	if H == 1 {
		goto r
	}
	f = l0 - -64
	q = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 8 {
		goto s
	}
	t = K
t:
	if t == 6 {
		goto u
	}
	if t != 1 {
		goto v
	}
	U = q
w:
	e = U
	d = 0
c:
	m.StepsLeft = b - 1
	aD = Fn4685(m, l0+48)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto x
	}
	if e != 0 {
		goto y
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if Y != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if A == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn10596(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	Z = i + 16
	if h != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, _consts[30])) = 262
	*(*int32)(unsafe.Add(a, _consts[32])) = i
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(h+Z))) = uint8(aI)
B:
	aa = *(*int32)(unsafe.Add(a, _consts[33]))
	if aa == -1 {
		goto C
	}
	ad = aa
D:
	ae = ad
E:
	af = *(*int32)(unsafe.Add(a, _consts[34]))
	if af != 0 {
		goto F
	}
	ag = 12716208
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ag)))
	if D == 0 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E != 0 {
		goto I
	}
J:
	ag = D + 32
	goto G
n:
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	if 0 < as {
		goto p
	}
	goto o
i:
	e = L
	d = 0
	goto c
u:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	e = q
	d = aC
	goto c
d:
	m.StepsLeft = b - 1
	Fn672(m, w, x, v, z, y)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
q:
	I = 1
	m.StepsLeft = b - 1
	Fn671(m, I, 2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		J = 0
		v = J
		w = I
		x = p
		y = p
		z = J
		goto d
	}
a:
	m.StepsLeft = b
	return
r:
	e = 0
	d = p
	goto c
v:
	u = 2
	m.StepsLeft = b - 1
	V = Fn689(m, f, u)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if V != 0 {
		e = q
		d = V
		goto c
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	if X == W {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	v = aA + 16
	w = 6
	x = u
	y = f
	z = 0
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, _consts[36]))
	if g == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if j == g {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if au&1 != 0 {
		goto L
	}
	R = j
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(k == g)
	if k == g {
		l = S
		goto e
	}
	if k != 0 {
		R = k
		goto M
	}
	l = S
e:
	T = l
N:
	if T != 0 {
		goto O
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	t = ay
	goto t
L:
	N = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if N == 0 {
		goto P
	}
	O = N + 1
	r = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = O - 1
	P = 0
	Q = base.B2i32(s != P)
	if s == P {
		l = Q
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)+288))
	aw = *(*int32)(unsafe.Add(a, uint32(av+r)))
	if aw != g {
		O = s
		r = r + 4
		goto Q
	}
	l = Q
	goto e
P:
	T = 0
	goto N
O:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	U = ax
	goto w
K:
	v = W
	w = 9
	x = u
	y = f
	z = 35
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
	m.StepsLeft = b - 1
	Fn500(m, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
j:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if aY == 1 {
		goto R
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if a5 != 1 {
		goto f
	}
	if d != 0 {
		goto S
	}
	ao = 8485084
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8592009, c)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
f:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if a7 == 1 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	if Y == 0 {
		goto j
	}
	goto B
z:
	base.MemoryCopy(m, Z, A, h)
	goto A
C:
	ab = 12716208
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	if n == 0 {
		goto W
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if B != 0 {
		goto X
	}
Y:
	ab = n + 32
	goto V
Z:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	if aL == 0 {
		goto g
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if aM != 149 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aN != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
	if ac != 0 {
		C = ac
		goto k
	}
g:
	C = o
k:
	aO = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ad = aO
	goto D
W:
	ae = 0
	goto E
X:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aJ != 1 {
		goto Z
	}
	goto Y
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(B)+68))
	C = aK
	goto k
l:
	if F == 0 {
		goto ab
	}
	G = F
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	if aT&64 != 0 {
		goto ad
	}
	aj = 262
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aj
	if d == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aU&64 != 0 {
		goto ag
	}
	ak = 262
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ak
	al = ai
ai:
	am = c + 16
	m.StepsLeft = b - 1
	aV = Fn3202(m, 0, 12628616, am, al, c+32)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, am)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto j
F:
	ah = af
aj:
	F = ah
	goto l
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+104))
	ah = aQ
	goto aj
H:
	F = 0
	goto l
I:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aP != 1 {
		goto ak
	}
	goto J
ab:
	aR = *(*int32)(unsafe.Add(a, _consts[3]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	G = aS
	goto ac
ad:
	aj = 6
	goto ae
af:
	al = 3
	goto ai
ag:
	ak = 6
	goto ah
R:
	aZ = *(*int32)(unsafe.Add(a, _consts[41]))
	if d != 0 {
		goto al
	}
	an = 0
am:
	m.StepsLeft = b - 1
	a0 = Fn506(m, aZ, an, 1)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if a2 != 1 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	Fn501(m, a3, 1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto f
al:
	an = d + 16
	goto am
S:
	ao = d + 16
	goto T
U:
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap != 0 {
		goto an
	}
m:
	m.StepsLeft = b - 1
	Fn530(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
an:
	m.StepsLeft = b - 1
	Fn501(m, ap, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a9 != 0 {
		goto b
	}
	goto m
	goto m
}
func Fn1653(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ad, c, H, I, ae, u, af, ag, J, K, ah, k, l, n, ai int32
	var L, N, aj, v, w, x, y, ak, o, al, am, an, z, f, O, ao int32
	var ap, g, aq, ar, d, A, as, B, at, C, au, av, aw, h, P, ax int32
	var Q, D, p, ay, az, aA, R, aB, S, T, U, V, q, aC, aD, aE int32
	var aF, W, aG, aH, X, aI, Y, aJ, E, aK, aL, aM, Z, r, aN, aa int32
	var s, t, i, e, aO, F, ab, aP, aQ, aR, j, aS, aT, ac, aU int32
	_, _, _ = au, az, aD
	G = 0
	ad = m.G0
	c = ad - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-3) <= 4294967293 {
		goto j
	}
	u = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto k
	}
	J = 1
	m.StepsLeft = b - 1
	K = Fn689(m, u, J)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if K != 0 {
		k = K
		goto g
	}
	v = 9
	w = u
	x = J
	y = 4
h:
	m.StepsLeft = b - 1
	Fn672(m, v, x, 0, y, w)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	e = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	F = e + 16
	if i != 0 {
		goto m
	}
n:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(i+F))) = uint8(ab)
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	aQ = Fn1654(m, F, aP, s, t, ab)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aQ
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aS&64 != 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = aT - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto l
e:
	aa = 0
	s = aa
	t = aa
	goto b
f:
	aN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = r + 16
	t = aN
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if Z != 0 {
		r = Z
		goto f
	}
	s = n
	t = n
	goto b
p:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = *(*int32)(unsafe.Add(a, uint32(o)+20))
	z = an
	f = am
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z != 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(E+aK)+16)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = aM
	goto f
j:
	I = 1
	m.StepsLeft = b - 1
	Fn671(m, I, 2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		v = I
		w = G
		x = G
		y = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	if H == 1 {
		goto e
	}
	l = l0 - -64
	n = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ai - 1 {
	case 0:
		s = n
		t = n
		goto b
	default:
	case 5:
		goto o
	case 6:
		goto p
	}
	L = 2
	m.StepsLeft = b - 1
	N = Fn689(m, l, L)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if N != 0 {
		r = N
		goto f
	}
	v = 9
	w = l
	x = L
	y = 27
	goto h
k:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	k = ag
	goto g
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if O != 6 {
		goto s
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aq&64 != 0 {
		d = g
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	d = g
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) < uint32(at) {
		h = B
		P = A
		goto u
	}
	C = B
v:
	m.StepsLeft = b - 1
	au = Fn5011(m, c+8, C, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = C
	P = aw
u:
	ax = 60
	*(*uint8)(unsafe.Add(a, uint32(h+P+15))) = uint8(ax)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = h
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = D + h
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ay) <= uint32(p) {
		goto w
	}
	S = h
	T = Q
x:
	if D != 0 {
		goto y
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = p
	q = p + 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aC) <= uint32(q) {
		goto A
	}
	W = V
B:
	aG = 62
	*(*uint8)(unsafe.Add(a, uint32(W+q+15))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = q
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X&64 != 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto c
	}
	if X&128 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
c:
	z = z - 1
	f = f + (al<<1&8 ^ 24)
	goto q
s:
	if O == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ao = Fn4671(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	goto i
t:
	C = 1
	goto v
w:
	m.StepsLeft = b - 1
	az = Fn5011(m, c+8, p, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = aB
	T = R
	goto x
y:
	U = 16
	base.MemoryCopy(m, S+T+U, d+U, D)
	goto z
A:
	m.StepsLeft = b - 1
	aD = Fn5011(m, c+8, q, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = aF
	goto B
C:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
m:
	base.MemoryCopy(m, F, k+16, i)
	goto n
}
func Fn1673(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ac, e, v, w, ad, o, ae, af, x, y, ag, d, z, p, ah int32
	var A, B, ai, aj, C, D, E, F, G, H, I, ak, al, q, am, r int32
	var s, an, ao, ap, aq, ar, J, as, c, at, K, au, av, aw, ax, L int32
	var ay, az, N, O, g, h, f, l, t, aA, j, aB, P, aC, aD, Q int32
	var aE, R, S, T, U, V, aF, W, i, k, aG, X, aH, aI, Y, aJ int32
	var Z, aa, ab, n, aK, aL int32
	u = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	v = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto g
	}
	o = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 6 {
		goto h
	}
	x = 1
	m.StepsLeft = b - 1
	y = Fn689(m, o, x)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if y != 0 {
		d = y
		goto c
	}
	F = o
	G = 9
	H = x
	I = 4
i:
	m.StepsLeft = b - 1
	Fn672(m, G, H, 0, I, F)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(s) <= uint32(r) {
		goto j
	}
	J = 1
	as = base.I32_div_u_s(s-J, r)
	m.StepsLeft = b - 1
	c = Fn4509(m, as+J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	K = 1
	m.StepsLeft = b - 1
	au = Fn4513(m, c, K, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = base.I32_div_u_s(ax, L)
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = d + 16
	g = L
	h = az + N<<4
	f = O
	l = N
	t = ay
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = O + aF
	if W != f {
		goto o
	}
	n = l
p:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aL + (n - aK)
	goto b
e:
	if 0 < q {
		r = q
		goto d
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = al
	goto e
f:
	F = C
	G = D
	H = E
	I = 0
	goto i
g:
	m.StepsLeft = b - 1
	Fn671(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		C = u
		D = v
		E = u
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	z = 1
	if w == z {
		r = z
		goto d
	}
	p = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto r
	}
	B = 2
	m.StepsLeft = b - 1
	ai = Fn696(m, p, e+12, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto q
	}
	C = p
	D = 9
	E = B
	goto f
h:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	d = af
	goto c
r:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	q = A
	goto e
j:
	if s == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	an = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 == 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn734(m, l1, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
n:
	aA = *(*int32)(unsafe.Add(a, _consts[42]))
	if aA != 0 {
		goto b
	}
	if 2 <= uint32(g) {
		goto v
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Q = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[43])))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if aE&64 != 0 {
		goto w
	}
	R = 262
x:
	S = Q
	T = R
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h+8))) = T
	U = 1
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = V
	h = h + 16
	f = f + V
	l = l + U
	t = t - U
	goto m
v:
	m.StepsLeft = b - 1
	j = Fn4981(m, g, 1, 24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	P = j + 16
	if g != 0 {
		goto z
	}
A:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+P))) = uint8(aC)
	S = j
	T = 262
	goto y
z:
	base.MemoryCopy(m, P, f, g)
	goto A
w:
	R = 6
	goto x
o:
	i = W - f
	if 2 <= uint32(i) {
		goto B
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[43])))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if aJ&64 != 0 {
		goto C
	}
	Z = 262
D:
	aa = Y
	ab = Z
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ab
	n = l + 1
	goto p
B:
	m.StepsLeft = b - 1
	k = Fn4981(m, i, 1, 24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	X = k + 16
	if i != 0 {
		goto F
	}
G:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(i+X))) = uint8(aH)
	aa = k
	ab = 262
	goto E
F:
	base.MemoryCopy(m, X, f, i)
	goto G
C:
	Z = 6
	goto D
}
func Fn1809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, d, aq, ar, u, G, e, as, at, f, H, au, v, I, av, J int32
	var w, K, q, r, aw, L, ax, ay, N, x, O, y, c, az, aA, i int32
	var z, P, Q, aB, R, S, T, U, A, aC, j, s, aD, aE, V, aF int32
	var aG, aH, t, aI, aJ, aK, aL, W, l, aM, aN, X, aO, aP, B, aQ int32
	var aR, aS, Y, aT, k, aU, aV, aW, n, Z, C, aX, aa, aY, ab, ac int32
	var g, aZ, a0, a1, o, ad, D, a2, ae, a3, af, ag, E, p, a4, a5 int32
	var a6, a7, a8, ah, F, a9, ai, ba, bb, bc, h, aj, ak, bd, be, bf int32
	var bg, al, bh, bi, am, bj, bk, bl, bm, bn, an, bo, bp, ao, bq int32
	var br int64
	_ = aJ
	ap = m.G0
	d = ap - 16
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = aq
	G = 0
	e = ar
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto s
	}
	ao = 1
t:
	m.G0 = d + 16
	m.StepsLeft = b
	return ao
c:
	u = u - 1
	G = f
	e = H
	goto r
g:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto c
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as&4 != 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = at
	H = e + 24
v:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au == 0 {
		goto c
	}
	if f != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	g = Fn4551(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a0 == 0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(a1 != 10)|base.B2i32(ad != 1) == 0 {
		goto x
	}
	af = ad
	ag = o
y:
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
h:
	goto c
u:
	f = G
	H = e + 16
	goto v
e:
	ao = 0
	goto t
d:
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ah == 8 {
		goto z
	}
	h = i
	aj = ah
A:
	if aj&255 == 7 {
		goto B
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bi != 0 {
		goto C
	}
D:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bl = Fn4551(m, bk, h)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bn == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bo - 1
	goto d
f:
	if E&255 != 7 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(a4) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	a5 = Fn4533(m, p)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if a7&64 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 - 1
	goto b
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v+(I|av)<<2)))
	if J == -1 {
		goto i
	}
	w = J + v
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if K == f {
		y = w
		goto j
	}
	q = w
	r = K
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aw != I) != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L != ax {
		goto k
	}
	m.StepsLeft = b - 1
	ay = Fn10583(m, r+16, f+16, L)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		y = q
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if N == -1 {
		goto i
	}
	x = N + v
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O != f {
		q = x
		r = O
		goto E
	}
	y = x
j:
	c = y
F:
	if c != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	k = Fn4539(m, l0, f, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aV == 0 {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if base.B2i32(aW != 10)|base.B2i32(Z != 1) == 0 {
		goto H
	}
	ab = Z
	ac = n
I:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
l:
	goto c
i:
	c = 0
	goto F
G:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if az == 10 {
		goto J
	}
	i = e
K:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	P = base.B2i32(z != 10)
	if P == 0 {
		goto L
	}
	R = c
	S = z
M:
	T = 0
	U = 1
	if S != 7 {
		j = T
		s = U
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(R)))
	if A == 0 {
		j = T
		s = U
		goto m
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if aC&32 != 0 {
		goto N
	}
	j = A
	s = 0
m:
	if base.B2i32(e != c)|P != 0 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aE&1 == 0 {
		goto n
	}
N:
	V = 0
	m.StepsLeft = b - 1
	Fn4470(m, V, 8581762, V)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
J:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	i = aA + 8
	goto K
L:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aB
	goto M
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if W != 10 {
		E = W
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int64)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	X = aN - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X == 0 {
		goto P
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&255 == 7 {
		goto Q
	}
	if B&65280 == 0 {
		E = B
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aT + 1
	goto b
n:
	m.StepsLeft = b - 1
	Fn4669(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto o
O:
	if z != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4669(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = m.G0
	t = aH - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aJ = Fn4551(m, aI, t)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		m.G0 = t + 16
		goto o
	}
a:
	m.StepsLeft = b
	return 0
P:
	m.StepsLeft = b - 1
	Fn4974(m, l)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	E = aP
	goto f
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aR = Fn4533(m, aQ)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	goto b
H:
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if aa&65280 == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = aY
	ac = C
	goto I
x:
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if ae&65280 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	af = a3
	ag = D
	goto y
z:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if ai&65280 != 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn4669(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	h = d
	aj = bc
	goto A
R:
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ba + 1
	goto S
B:
	if s != 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak&64 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak | 32
p:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	bf = Fn1809(m, bd, be)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if s != 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if al&64 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al & -97
q:
	if bf != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto e
C:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bj + 1
	goto D
}
func Fn2155(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, S, aD, T, aE, v, aF, U, V, aG, W, w, X, aH, aI, H int32
	var I, J, K, aJ, L, aK, k, l, Y, aL, aM, Z, d, aN, aa, aO int32
	var i, f, c, g, n, h, N, ab, ac, ad, ae, af, ag, aP, ah, O int32
	var ai, aj, ak, al, aQ, aR, p, e, q, am, an, r, ao, ap, P, aq int32
	var x, ar, as, aS, at, y, Q, au, aT, aU, R, z, A, B, C, D int32
	var av, aw, aV, ax, E, F, aW, ay, j, az, aX, aY, aZ, aA, a0, a1 int32
	var a2, a3, s, a4, a5, o, a6, aB, a7, a8, t, G, a9, aC int32
	u = 0
	S = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aD != S {
		goto p
	}
	v = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aF != 6 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != 0 {
		w = W
		goto j
	}
	L = 0
r:
	aK = m.G0
	k = aK - 32
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(Y-3) < uint32(l) {
		goto s
	}
	Z = L + 16
	m.StepsLeft = b - 1
	d = Fn4981(m, 4, l, 24)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aa = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l<<(uint(aa)%32) | aa
	aO = 39
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aO)
	i = d + 16
	f = 0
	c = 1
	g = 0
	n = u
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l) {
		goto u
	}
	if c != g {
		goto v
	}
	F = g
w:
	aW = 39
	*(*uint16)(unsafe.Add(a, uint32(F+i))) = uint16(aW)
	ay = 1
	j = F + ay
	az = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(az+ay) < uint32(j) {
		goto x
	}
	if uint64(base.I64_extend_i32_u(l)<<2|3-base.I64_extend_i32_u(j)) < 4097 {
		goto y
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a2&64 != 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 != 1 {
		goto k
	}
	m.StepsLeft = b - 1
	s = Fn4983(m, d, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a5 & -513
	t = s
d:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	G = t
l:
	m.G0 = k + 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if a9&64 != 0 {
		goto z
	}
	aC = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn672(m, I, H, 0, J, K)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	T = 1
	m.StepsLeft = b - 1
	Fn671(m, T, T)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		H = u
		I = S
		J = u
		K = u
		goto e
	}
a:
	m.StepsLeft = b
	return
j:
	X = 16
	aH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	aI = Fn10596(m, w+X)
	a = m.M
	b = m.StepsLeft
	if aH == aI {
		L = w
		goto r
	}
	H = 1
	I = 9
	J = X
	K = v
	goto e
q:
	U = 1
	m.StepsLeft = b - 1
	V = Fn689(m, v, U)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if V != 0 {
		w = V
		goto j
	}
	H = U
	I = 9
	J = 16
	K = v
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	m.StepsLeft = b - 1
	Fn4474(m, 8447305, k)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
	G = aM
	goto l
u:
	if uint32(f) < uint32(n) {
		P = n
		goto f
	}
	h = f + Z
	N = l - f
	ab = 0
	if h == ab {
		e = ab
		goto m
	}
	if N == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ad = base.I32_extend8_s(ac)
	if 0 <= ad {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	if ae != 0 {
		goto C
	}
	af = 29503808
	*(*int32)(unsafe.Add(a, _consts[46])) = af
	ag = af
D:
	aP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aP == 0 {
		p = 1
		goto c
	}
	ah = ac - 194
	if 50 < uint32(ah) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[47])))
	ai = 6
	if base.B2i32(O<<(uint(N*ai-ai)%32) < 0)&base.B2i32(uint32(N) <= 3) != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ak = int32(uint32(aj) >> 3)
	if 7 < uint32(ak-16|(ak+O>>26)) {
		goto b
	}
	al = aj - 128 | O<<6
	if 0 <= al {
		p = 2
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if 63 < uint32(aQ-128) {
		goto b
	}
	if 0 <= al<<6 {
		p = 3
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if 63 < uint32(aR-128) {
		goto b
	}
	p = 4
c:
	e = p
m:
	if e < 0 {
		goto E
	}
	if uint32(e) < 2 {
		P = n
		goto f
	}
	q = 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == q {
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h+q))))
	if uint32(am) < 48 {
		goto n
	}
	if base.B2i32(uint32(e) < 3)|base.B2i32(base.I32_extend8_s(am) < 58) != 0 {
		q = q + 1
		goto F
	}
n:
	if uint32(q) < uint32(e) {
		goto G
	}
	an = f + e
	r = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != e {
		goto I
	}
J:
	if uint32(r) < uint32(e) {
		P = an
		goto f
	}
	if e != 0 {
		goto K
	}
L:
	ap = e + c
	z = f + e - 1
	A = ap
	B = ap
	C = an
g:
	f = z + 1
	c = A
	g = B
	n = C
	goto t
f:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f+Z))))
	if aq == 39 {
		goto M
	}
	R = c
N:
	*(*uint8)(unsafe.Add(a, uint32(R+i))) = uint8(aq)
	z = f
	A = R + 1
	B = g
	C = P
	goto g
b:
	*(*int32)(unsafe.Add(a, _consts[26])) = 25
	p = -1
	goto c
B:
	e = base.B2i32(ad != 0)
	goto m
C:
	ag = ae
	goto D
E:
	z = f
	A = c
	B = g
	C = n
	goto g
G:
	z = f
	A = c
	B = g
	C = n
	goto g
I:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(h+r))))
	if base.B2i32(ao < 0)|base.B2i32(uint32((ao-48)&255) < 10) != 0 {
		r = r + 1
		goto H
	}
	goto J
K:
	base.MemoryCopy(m, c+i, h, e)
	goto L
M:
	if g != c {
		goto O
	}
	Q = g
P:
	au = Q + i
	aT = 23591
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(aT)
	aU = 39
	*(*uint8)(unsafe.Add(a, uint32(au+2))) = uint8(aU)
	R = Q + 3
	goto N
O:
	if uint32(c) < 2 {
		y = c
		goto h
	}
	x = i + c
	ar = x - 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 9 < uint32((as-48)&255) {
		y = c
		goto h
	}
	aS = int32(*(*int8)(unsafe.Add(a, uint32(x-2))))
	if 0 <= aS {
		y = c
		goto h
	}
	at = 39
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(x+1))) = uint8(as)
	y = c + 2
h:
	Q = y
	goto P
v:
	if uint32(c) < 2 {
		E = c
		goto i
	}
	D = i + c
	av = D - 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if 9 < uint32((aw-48)&255) {
		E = c
		goto i
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(D-2))))
	if 0 <= aV {
		E = c
		goto i
	}
	ax = 39
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(aw)
	E = c + 2
i:
	F = E
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = az
	m.StepsLeft = b - 1
	Fn4474(m, 8447248, k+16)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&64 != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
o:
	a1 = *(*int32)(unsafe.Add(a, _consts[45]))
	G = a1
	goto l
y:
	t = d
	goto d
k:
	m.StepsLeft = b - 1
	o = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aB = F + 2
	if aB != 0 {
		goto Q
	}
R:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a7&64 != 0 {
		t = o
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 - 1
	t = o
	goto d
Q:
	base.MemoryCopy(m, o+16, i, aB)
	goto R
z:
	aC = 6
	goto A
}
func Fn2678(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aC, d, q, aD, H, aE, aF, Y, Z, aG, g, r, I, aH, J int32
	var aI, aJ, aa, aK, aL, t, ab, h, aM, u, aN, ac, ad, K, L, ae int32
	var af, aO, aP, ag, v, ah, w, ai, aQ, aj, ak, al, aR, am, i, j int32
	var k, l, n, aS, f, o, p, aT, aU, aV, aW, aX, aY, e, N, aZ int32
	var a0, x, O, a1, an, y, P, Q, R, a2, ao, ap, aq, ar, z, A int32
	var S, T, a3, a4, a5, as, U, B, C, a6, D, V, at, au, a7, E int32
	var s, a8, av, aw, W, X, ax, ay, a9, ba, az, F, aA, G, aB, bb int32
	var bc, bd, be, bf, bg int32
	c = 0
	aC = m.G0
	d = aC - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 5 <= uint32(q) {
		goto m
	}
	if q == 0 {
		f = c
		o = c
		p = c
		goto b
	}
	H = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE == 6 {
		goto n
	}
	Y = 1
	m.StepsLeft = b - 1
	Z = Fn689(m, H, Y)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if Z != 0 {
		g = Z
		goto j
	}
	i = 0
	j = 4
	k = Y
	l = H
	n = 9
c:
	m.StepsLeft = b - 1
	Fn672(m, n, k, i, j, l)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
b:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	aU = Fn508(m, l0, p, aT, o)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		goto e
	}
	if f == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if N == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x&4 != 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = 0
	A = ar + 20
	S = ar
	T = aq * 24
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		B = aq
		C = x
		goto f
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if a3 != 0 {
		goto s
	}
	as = z
t:
	U = 24
	z = as
	A = A + U
	S = S + U
	T = T - U
	goto r
g:
	f = r
	o = t
	p = g
	goto b
m:
	m.StepsLeft = b - 1
	Fn671(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD == 0 {
		i = 0
		j = c
		k = c
		l = c
		n = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
j:
	if q == 1 {
		goto u
	}
	r = l0 - -64
	I = 9
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aH != 7 {
		goto v
	}
	if uint32(q) < 3 {
		f = r
		o = c
		p = g
		goto b
	}
	J = l0 + 80
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aI == 4 {
		goto w
	}
	aa = 3
	m.StepsLeft = b - 1
	aK = Fn696(m, J, d+28, aa)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto k
	}
	i = 0
	j = c
	k = aa
	l = J
	n = I
	goto c
n:
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	g = aF
	goto j
u:
	f = 0
	o = c
	p = g
	goto b
v:
	i = 0
	j = 6
	k = 2
	l = r
	n = I
	goto c
k:
	if q != 4 {
		f = r
		o = c
		p = g
		goto b
	}
	t = l0 + 96
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab == 8 {
		goto x
	}
	aj = ab
y:
	if aj&255 == 1 {
		f = r
		o = c
		p = g
		goto b
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[36]))
	if al == ak {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = 4
	i = aR + 16
	j = c
	k = am
	l = t
	n = am
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ
	goto k
x:
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	if h == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if u == h {
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aN&1 != 0 {
		goto A
	}
	ag = u
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(v == h)
	if v == h {
		w = ah
		goto h
	}
	if v != 0 {
		ag = v
		goto B
	}
	w = ah
h:
	ai = w
C:
	if ai != 0 {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	aj = aQ
	goto y
A:
	ac = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if ac == 0 {
		goto D
	}
	ad = ac + 1
	K = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = ad - 1
	ae = 0
	af = base.B2i32(L != ae)
	if L == ae {
		w = af
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)+288))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+K)))
	if aP != h {
		ad = L
		K = K + 4
		goto E
	}
	w = af
	goto h
D:
	ai = 0
	goto C
z:
	i = ak
	j = 19
	k = 4
	l = t
	n = I
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10397548
	aW = *(*int32)(unsafe.Add(a, _consts[48]))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn785(m, aW, aX, 8438180, 6, d+8)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
d:
	be = *(*int32)(unsafe.Add(a, _consts[49]))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	m.StepsLeft = b - 1
	Fn679(m, 2, 8623959, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto e
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = a6
	V = B
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, _consts[48]))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn785(m, bb, bc, 8438180, 6, f)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = a0
	C = aZ
	goto f
q:
	O = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if O == N {
		B = N
		C = x
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = 0
	y = an
	P = O << 4
	Q = an
	R = a1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto I
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if a2 != 0 {
		goto J
	}
	ao = y
K:
	ap = 16
	y = ao
	P = P - ap
	Q = Q + 1
	R = R + ap
	goto H
I:
	B = O
	C = x
	goto f
J:
	if y != Q {
		goto d
	}
	ao = y + 1
	goto K
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a4 != 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A-4)))
	if a5 != z {
		goto d
	}
	as = z + 1
	goto t
G:
	at = 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(D+at))))
	if au != at {
		goto L
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	if E == s {
		goto l
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if a8&1 != 0 {
		goto M
	}
	az = E
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(az)+8))
	aA = base.B2i32(F == s)
	if F == s {
		G = aA
		goto i
	}
	if F != 0 {
		az = F
		goto N
	}
	G = aA
i:
	aB = G
O:
	if aB == 0 {
		goto d
	}
l:
	D = C<<1&8 ^ 24 + D
	V = V - 1
	goto F
L:
	if au == 0 {
		goto l
	}
	goto d
M:
	av = *(*int32)(unsafe.Add(a, uint32(E)+272))
	if av == 0 {
		goto P
	}
	aw = av + 1
	W = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aw - 1
	ax = 0
	ay = base.B2i32(X != ax)
	if X == ax {
		G = ay
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+288))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+W)))
	if ba != s {
		aw = X
		W = W + 4
		goto Q
	}
	G = ay
	goto i
P:
	aB = 0
	goto O
}
func Fn2882(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, T, c, j, B, U, x, V, W, C, D, X, y, Y, k, r int32
	var z, E, Z, aa, ab, ac, F, G, H, I, s, t, u, v, ad, g int32
	var e, f, ae, af, ag, ah, ai, J, K, aj, l, n, ak, al, am, L int32
	var o, an, ao, ap, aq, ar, N, w, as, at, h, O, au, p, av, aw int32
	var ax, ay, az, A, i, q, aA, aB, aC, P, aD, Q, aE, aF, R, aG int32
	var aH, aI, S, aJ, aK, aL, aM int32
	d = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-6) <= 4294967290 {
		goto m
	}
	x = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto n
	}
	C = 1
	m.StepsLeft = b - 1
	D = Fn689(m, x, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if D != 0 {
		y = D
		goto g
	}
	s = x
	t = 9
	u = 4
	v = C
d:
	m.StepsLeft = b - 1
	Fn672(m, t, v, 0, u, s)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if g != 0 {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ai&16 != 0 {
		l = 0
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[50]))
	if J != 0 {
		l = J
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = K
	l = K
e:
	if e == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ak != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4648(m, n+8)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
i:
	L = y + 16
	if f == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if an != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4648(m, o+8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 6
	aq = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
j:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = 0
	m.StepsLeft = b - 1
	w = Fn814(m, L, Y, 8, ar|1, N, N, l, c+20, c+28)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3051(m, l)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w == 0 {
		goto r
	}
	if h == 0 {
		goto f
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aH&64 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	S = aI - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+64)))
	aM = aL | 16
	*(*uint16)(unsafe.Add(a, uint32(w)+64)) = uint16(aM)
	goto h
m:
	B = 1
	m.StepsLeft = b - 1
	Fn671(m, B, 5)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		s = d
		t = B
		u = d
		v = d
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if j == 1 {
		g = d
		e = d
		f = d
		goto b
	}
	k = l0 - -64
	if uint32(j) < 3 {
		g = d
		e = k
		f = d
		goto b
	}
	r = l0 + 80
	if j == 3 {
		g = d
		e = k
		f = r
		goto b
	}
	z = l0 + 96
	E = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Z == E {
		goto s
	}
	m.StepsLeft = b - 1
	ab = Fn696(m, z, c+24, 4)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto k
	}
	s = z
	t = 9
	u = d
	v = E
	goto d
n:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W
	goto g
k:
	F = 5
	if j != F {
		g = d
		e = k
		f = r
		goto b
	}
	G = l0 + 112
	H = 9
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if I == H {
		goto t
	}
	if I == 1 {
		g = d
		e = k
		f = r
		goto b
	}
	s = G
	t = H
	u = 15
	v = F
	goto d
s:
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aa
	goto k
t:
	g = G
	e = k
	f = r
	goto b
o:
	af = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	ag = Fn85(m, g, 8403716, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = ag
	goto e
p:
	m.StepsLeft = b - 1
	Fn774(m, n, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
q:
	m.StepsLeft = b - 1
	Fn776(m, o)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if h != 0 {
		goto u
	}
	O = 8465799
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8689517, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if av != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4648(m, p+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 4
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = az
l:
	A = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(f == A)|base.B2i32(i == A) == A {
		goto x
	}
	if i == 0 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aF - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
u:
	O = h + 16
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn774(m, p, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto l
x:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aA != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4648(m, q+8)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = P
	aD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aD&64 != 0 {
		goto z
	}
	Q = 262
A:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Q
	goto c
y:
	m.StepsLeft = b - 1
	Fn777(m, q, i)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
z:
	Q = 6
	goto A
}
func Fn2914(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, aM, i, V, aN, W, aO, aP, C, aQ, aR, aS, aT, X, Y, Z int32
	var aa, D, c, aU, aV, ab, aW, aX, ac, E, aY, aZ, ad, ae, a0, af int32
	var ag, ah, F, G, H, I, a1, J, a2, f, d, ai, a3, a4, e, h int32
	var a5, aj, ak, k, a6, al, K, a7, a8, am, an, L, ao, ap, a9, v int32
	var ba, l, bb, bc, bd, n, N, aq, be, bf, g, o, ar, as, at, bg int32
	var bh, bi, au, av, w, aw, ax, p, x, bj, ay, az, q, bk, aA, O int32
	var bl, bm, aB, aC, P, aD, aE, bn, y, bo, r, bp, bq, br, s, z int32
	var t, aF, bs, bt, bu, bv, aG, Q, R, S, A, bw, bx, aH, T, u int32
	var j, by, aI, aJ, bz, bA, bB, bC, B, bD, aK, aL, bE int32
	U = 0
	aM = m.G0
	i = aM - 16
	m.G0 = i
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V&-2 != 2 {
		goto q
	}
	W = l0 + 48
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aO == 9 {
		goto r
	}
s:
	X = 1
	Y = *(*int32)(unsafe.Add(a, _consts[7]))
	if Y != 0 {
		goto t
	}
	Z = 9
u:
	if Y != 0 {
		goto v
	}
	aa = 14
w:
	F = Z
	G = aa
	H = W
	I = X
e:
	m.StepsLeft = b - 1
	Fn672(m, F, I, 0, G, H)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
f:
	m.G0 = i + 16
	m.StepsLeft = b
	return
g:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ai < 0 {
		goto x
	}
	if ai == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e == 0 {
		goto b
	}
	if d != 0 {
		goto A
	}
	aq = 0
B:
	be = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	g = be - bf
	o = aq
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto C
	}
	if uint32(e) <= uint32(g) {
		t = o
		goto i
	}
	ar = e - g
	as = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(ar) < uint32(as) {
		goto D
	}
	at = as
E:
	m.StepsLeft = b - 1
	bg = Fn3124(m, c, at+g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == -1 {
		goto F
	}
G:
	au = *(*int32)(unsafe.Add(a, uint32(c)+120))
	av = *(*int32)(unsafe.Add(a, uint32(c)+116))
	w = au - av
	if base.B2i32(d == 0)|base.B2i32(w == g) != 0 {
		goto H
	}
	aw = g - (d - 1)
	ax = 0
	if uint32(g) < uint32(aw) {
		goto I
	}
	p = aw
J:
	x = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+116))
	az = bj - ay
	if uint32(az) < uint32(e) {
		goto K
	}
	q = e
L:
	if uint32(q) <= uint32(p) {
		s = x
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aA = bk + ay
	O = aA + p
	if d == 1 {
		goto M
	}
	aB = q - p
	if uint32(aB) < uint32(d) {
		s = x
		goto c
	}
	aC = q + aA
	if base.B2i32(1023 < uint32(aB))&base.B2i32(9 <= uint32(d)) == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	br = Fn4735(m, O, f, d, aC)
	a = m.M
	b = m.StepsLeft
	s = br
c:
	z = s
j:
	if z == 0 {
		g = w
		o = ax
		goto h
	}
	t = z
i:
	if t != 0 {
		goto O
	}
	aF = 0
P:
	if aF == 0 {
		goto Q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+116))
	T = 1
	u = t - (bu + bv)
k:
	m.StepsLeft = b - 1
	j = Fn4990(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aI = j + 16
	m.StepsLeft = b - 1
	aJ = Fn3126(m, c, aI, u)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aJ
	if T != 0 {
		goto R
	}
S:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+aJ))) = uint8(bC)
	B = j
T:
	if B != 0 {
		goto U
	}
	aL = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL
	m.StepsLeft = b - 1
	Fn3053(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto f
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f = J + 16
	d = a2
	goto g
q:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		F = 1
		G = 0
		H = U
		I = U
		goto e
	}
a:
	m.StepsLeft = b
	return
m:
	D = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aU == 4 {
		goto W
	}
	ab = 2
	m.StepsLeft = b - 1
	aW = Fn696(m, D, i+12, ab)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto n
	}
	af = D
	ag = ab
	ah = 0
X:
	F = 9
	G = ah
	H = af
	I = ag
	goto e
r:
	aP = *(*int32)(unsafe.Add(a, _consts[52]))
	C = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aP == aQ {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, _consts[53]))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aR == aS {
		goto m
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto s
t:
	Z = X
	goto u
v:
	aa = 0
	goto w
n:
	if V == 2 {
		goto Y
	}
	E = l0 + 80
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aY == 6 {
		goto Z
	}
	ad = 3
	m.StepsLeft = b - 1
	ae = Fn689(m, E, ad)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ae != 0 {
		J = ae
		goto l
	}
	af = E
	ag = ad
	ah = 4
	goto X
W:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aV
	goto n
Y:
	ac = 0
	f = ac
	d = ac
	goto g
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	J = aZ
	goto l
x:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 8192
	goto z
b:
	B = 0
	goto T
A:
	h = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ak = a5 - aj
	if uint32(ak) < uint32(e) {
		goto aa
	}
	k = e
ab:
	if uint32(k) <= uint32(h) {
		n = h
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	al = a6 + aj
	K = al + h
	if d == 1 {
		goto ac
	}
	am = k - h
	if uint32(am) < uint32(d) {
		n = h
		goto d
	}
	an = k + al
	if base.B2i32(1023 < uint32(am))&base.B2i32(9 <= uint32(d)) == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	bd = Fn4735(m, K, f, d, an)
	a = m.M
	b = m.StepsLeft
	n = bd
d:
	N = n
o:
	aq = N
	goto B
aa:
	k = ak
	goto ab
ac:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	a8 = Fn10582(m, K, a7, k-h)
	a = m.M
	b = m.StepsLeft
	N = a8
	goto o
ad:
	L = 1
	ao = an - d
	ap = d - L
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ap))))
	v = K
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ao) < uint32(v) {
		n = h
		goto d
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	l = Fn10582(m, v, ba, ao+L-v)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		n = h
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l+ap))))
	if a9 != bb {
		goto af
	}
	m.StepsLeft = b - 1
	bc = Fn10583(m, f+L, l+1, d-2)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		N = l
		goto o
	}
af:
	v = l + 1
	goto ae
ag:
	A = R - S
	if base.B2i32(d == 0)&base.B2i32(uint32(e) <= uint32(A)) != 0 {
		T = Q
		u = e
		goto k
	}
	if uint32(A) < uint32(e) {
		goto ah
	}
ai:
	if R == S {
		goto aj
	}
ak:
	if uint32(A) < uint32(e) {
		goto al
	}
	aH = e
am:
	T = Q
	u = aH
	goto k
p:
	goto ag
H:
	aG = 0
	if g != w {
		g = w
		o = aG
		goto h
	}
	Q = aG
	R = au
	S = av
	goto p
C:
	t = o
	goto i
D:
	at = ar
	goto E
F:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if bi&2 != 0 {
		goto b
	}
	goto G
I:
	p = ax
	goto J
K:
	q = az
	goto L
M:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	bm = Fn10582(m, O, bl, q-p)
	a = m.M
	b = m.StepsLeft
	z = bm
	goto j
N:
	P = 1
	aD = aC - d
	aE = d - P
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f+aE))))
	y = O
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(y) {
		s = x
		goto c
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	r = Fn10582(m, y, bo, aD+P-y)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		s = x
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r+aE))))
	if bn != bp {
		goto ao
	}
	m.StepsLeft = b - 1
	bq = Fn10583(m, f+P, r+1, d-2)
	a = m.M
	b = m.StepsLeft
	if bq == 0 {
		z = r
		goto j
	}
ao:
	y = r + 1
	goto an
O:
	aF = d
	goto P
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Q = base.B2i32(t != 0)
	R = bt
	S = bs
	goto p
ah:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if bw&8 == 0 {
		goto b
	}
	goto ai
aj:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if bx&8 != 0 {
		goto b
	}
	goto ak
al:
	aH = A
	goto am
R:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bA + d
	bB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bB + d
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bD&64 != 0 {
		goto ap
	}
	aK = 262
aq:
	aL = aK
	goto V
ap:
	aK = 6
	goto aq
}
func Fn2934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, G, p, H, I, J, K, q, L, N, r, s, t, O, k int32
	var P, Q, l, n, R, S, T, U, f, V, W, u, X, d, v, Y int32
	var w, Z, e, x, aa, y, ab, ac, ad, ae, af, g, ag, ah, z, ai int32
	var h, aj, ak, A, al, am, an, i, ao, ap, B, aq, j, ar, as, C int32
	var at, D, au, av, aw, E, ax, ay, az, aA, aB, aC, F int32
	_, _ = K, N
	c = *(*int32)(unsafe.Add(a, _consts[54]))
	if c != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn4563(m, 12711204)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if J != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn10503(m, 6, 8647525)
	a = m.M
	b = m.StepsLeft
	q = 0
	m.StepsLeft = b - 1
	L = Fn10503(m, q, 8666599)
	a = m.M
	b = m.StepsLeft
	if L == q {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, _consts[46]))
	if r != 0 {
		goto q
	}
	s = 29503808
	*(*int32)(unsafe.Add(a, _consts[46])) = s
	t = s
r:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O != 0 {
		goto s
	}
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(T)
t:
	U = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(U)
f:
	f = *(*int32)(unsafe.Add(a, _consts[58]))
	if f == 0 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if V&64 != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
e:
	d = *(*int32)(unsafe.Add(a, _consts[59]))
	if d != 0 {
		goto u
	}
v:
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	if e != 0 {
		goto w
	}
x:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if ac != 0 {
		goto y
	}
z:
	ae = *(*int32)(unsafe.Add(a, _consts[61]))
	if ae != 0 {
		goto A
	}
B:
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	if g != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	if h != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	am = *(*int32)(unsafe.Add(a, _consts[66]))
	if am != 0 {
		goto G
	}
H:
	i = *(*int32)(unsafe.Add(a, _consts[67]))
	if i != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	if j != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	if D != 0 {
		goto M
	}
N:
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	if E != 0 {
		goto O
	}
P:
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if aA != 0 {
		goto Q
	}
h:
	m.StepsLeft = b - 1
	Fn4647(m, 12711616)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[74])) = -1
	F = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = F
	m.StepsLeft = b
	return F
m:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	goto n
R:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	N = Fn10503(m, 0, 8647525)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	t = r
	goto r
s:
	m.StepsLeft = b - 1
	k = Fn10501(m, 14)
	a = m.M
	b = m.StepsLeft
	P = 1
	*(*uint16)(unsafe.Add(a, _consts[56])) = uint16(P)
	if k == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	l = 10398784
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	R = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	S = Fn4695(m, k, Q, n, R)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		l = l + 4
		goto S
	}
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto c
	}
	if v&128 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	goto v
T:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto d
	}
	if x&128 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	goto x
U:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
y:
	m.StepsLeft = b - 1
	Fn4647(m, 12628616)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = 0
	goto z
A:
	m.StepsLeft = b - 1
	Fn1289(m, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[76])) = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = 0
	goto B
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	goto D
E:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aj&64 != 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	A = ak - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	goto F
G:
	m.StepsLeft = b - 1
	Fn1289(m, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[77])) = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	goto H
I:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ao&64 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	goto J
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ar&64 != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	goto L
M:
	m.StepsLeft = b - 1
	Fn72(m, D)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	Fn4930(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn4563(m, E)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	Fn4930(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1926(m, 12631764, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn2997(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aR, c, w, Q, aS, k, aT, R, S, aU, T, aV, l, U, V int32
	var aW, W, X, n, x, aX, aY, Y, Z, aa, aZ, a0, o, y, ab, a1 int32
	var a2, ac, ad, ae, a3, a4, e, g, af, ag, ah, a5, p, d, ai, q int32
	var a6, aj, z, h, A, i, B, ak, a7, a8, C, al, am, an, D, E int32
	var a9, ba, bb, bc, bd, be, ao, bf, bg, ap, aq, bh, ar, as, bi, bj int32
	var bk, bl, F, at, au, bm, bn, G, av, aw, ax, H, ay, bo, bp, j int32
	var bq, az, br, I, bs, J, K, aA, bt, L, aB, aC, bu, bv, r, aD int32
	var bw, N, O, aE, aF, aG, aH, aI, bx, by, bz, bA, bB, bC, bD, aJ int32
	var aK, aL, aM, aN, bE, bF, bG, bH, P, bI, aO, aP, s, t, u, v int32
	var bJ int32
	var aQ, bK, bL int64
	_, _, _, _ = bj, bq, bw, bB
	f = 0
	aR = m.G0
	c = aR - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-4) <= 4294967292 {
		goto m
	}
	k = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT != 6 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T != 0 {
		l = T
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, 12))
	W = 0
	X = aV
o:
	n = 1
	if w == n {
		e = n
		g = n
		goto d
	}
	x = l0 - -64
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aX - 1 {
	case 0:
		Y = 0
		Z = n
		goto f
	default:
	case 3:
		goto p
	}
	aa = 2
	m.StepsLeft = b - 1
	aZ = Fn696(m, x, c+44, aa)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		aO = aa
		aP = x
		goto g
	}
	o = 0
q:
	if w != 3 {
		goto r
	}
	y = l0 + 80
	ab = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch a1 - ab {
	case 0:
		ac = ab
		ad = 0
		goto h
	default:
	case 3:
		goto s
	}
	ae = 3
	m.StepsLeft = b - 1
	a3 = Fn696(m, y, c+40, ae)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		aO = ae
		aP = y
		goto g
	}
	e = 0
	g = o
d:
	if X == 0 {
		goto t
	}
	af = e & g
	if af != 0 {
		p = 0
		goto i
	}
	ag = 1
	ah = g ^ ag
	if e&ah == ag {
		goto u
	}
	if ah|e == 0 {
		goto v
	}
	bK = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bK
	bL = int64(*(*int32)(unsafe.Add(a, uint32(c)+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bL
	p = c + 24
i:
	d = W + 16
	ai = 0
	m.StepsLeft = b - 1
	q = Fn3155(m, d, ai, ai)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if q == 12485824 {
		goto w
	}
	if q == 0 {
		goto j
	}
x:
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(be)+40))
	if ao == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	bf = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, d, 1, p, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto y
	}
	ap = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn672(m, s, t, 0, v, u)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
m:
	Q = 1
	m.StepsLeft = b - 1
	Fn671(m, Q, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS == 0 {
		s = Q
		t = f
		u = f
		v = f
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	aW = Fn10596(m, l+U)
	a = m.M
	b = m.StepsLeft
	if V == aW {
		W = l
		X = V
		goto o
	}
	s = 9
	t = 1
	u = k
	v = U
	goto c
n:
	R = 1
	m.StepsLeft = b - 1
	S = Fn689(m, k, R)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if S != 0 {
		l = S
		goto e
	}
	s = 9
	t = R
	u = k
	v = 16
	goto c
g:
	s = 9
	t = aO
	u = aP
	v = 1
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Y
	o = Z
	goto q
p:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = aY
	Z = 0
	goto f
r:
	e = 1
	g = o
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	e = ac
	g = o
	goto d
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = 0
	ad = a2
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(c)+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	p = c + 24
	goto i
v:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8472823, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
A:
	bl = m.G0
	F = bl - 16
	m.G0 = F
	m.StepsLeft = b - 1
	at = Fn10440(m, d, F+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	au = -1
	if at == au {
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, _consts[78]))
	bn = m.G0
	G = bn - 96
	m.G0 = G
	m.StepsLeft = b - 1
	av = Fn10432(m, at, 1, bm, G+32)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto C
	}
	aw = 0
D:
	m.G0 = G + 96
	ax = aw
E:
	m.G0 = F + 16
	if ax != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	bD = Fn10451(m, d, p)
	a = m.M
	b = m.StepsLeft
	if bD == -1 {
		goto H
	}
	P = 0
	m.StepsLeft = b - 1
	Fn2994(m, P, P, P)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	if af == 0 {
		goto I
	}
	ar = 0
	m.StepsLeft = b - 1
	as = Fn3160(m, d, 8607180, 8, ar, ar)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if as != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if aj != 0 {
		goto K
	}
	an = d
L:
	D = an
	E = 0
k:
	m.StepsLeft = b - 1
	a9 = Fn10497(m, E)
	a = m.M
	b = m.StepsLeft
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	m.StepsLeft = b - 1
	bb = Fn10497(m, ba)
	a = m.M
	b = m.StepsLeft
	if a9-bb == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bc = Fn1424(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	z = 8682371
	h = d
	A = 6
	i = aj
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ak = 0
	if base.B2i32(B == ak)|base.B2i32(A == ak) != 0 {
		D = h
		E = i
		goto k
	}
	if i != B {
		goto N
	}
O:
	C = 1
	al = h + C
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if am != 0 {
		z = z + C
		h = al
		A = A - C
		i = am
		goto M
	}
	an = al
	goto L
N:
	m.StepsLeft = b - 1
	a7 = Fn10497(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a8 = Fn10497(m, B)
	a = m.M
	b = m.StepsLeft
	if a7 != a8 {
		D = h
		E = i
		goto k
	}
	goto O
y:
	ap = 3
	goto z
I:
	aq = 0
	m.StepsLeft = b - 1
	Fn10345(m, aq, 2, 8507925, aq)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	m.StepsLeft = b - 1
	bj = Fn3120(m, as, 3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[26])) = 44
	ax = au
	goto E
P:
	aw = -1
	goto D
C:
	*(*int32)(unsafe.Add(a, _consts[26])) = av
	goto P
F:
	H = 8400948
	ay = 0
	bo = int32(*(*int8)(unsafe.Add(a, _consts[80])))
	m.StepsLeft = b - 1
	bp = Fn10582(m, 8608688, bo, 4)
	a = m.M
	b = m.StepsLeft
	if bp == ay {
		goto Q
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	bq = base.B2i32(j == 114)
	if j == 114 {
		goto R
	}
	az = 268435456
S:
	m.StepsLeft = b - 1
	br = Fn10587(m, H, 43)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto T
	}
	I = az
U:
	m.StepsLeft = b - 1
	bs = Fn10587(m, H, 120)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		goto V
	}
	J = I
W:
	if j == 114 {
		goto X
	}
	K = J | 4096
Y:
	if j == 119 {
		goto Z
	}
	aA = K
aa:
	bt = m.G0
	L = bt - 16
	m.G0 = L
	m.StepsLeft = b - 1
	aB = Fn10440(m, d, L+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	aC = -1
	if aB == aC {
		goto ab
	}
	bu = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	bv = Fn10436(m, aB, bu, aA|base.B2i32(j == 97))
	a = m.M
	b = m.StepsLeft
	r = bv
ac:
	m.G0 = L + 16
	if r < 0 {
		N = ay
		goto l
	}
	m.StepsLeft = b - 1
	aD = Fn10536(m, r, H)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		N = aD
		goto l
	}
	m.StepsLeft = b - 1
	bw = Fn10426(m, r)
	a = m.M
	b = m.StepsLeft
	N = 0
l:
	O = N
ad:
	if O == 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	bB = Fn10545(m, O)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto G
Q:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	O = 0
	goto ad
R:
	az = 67108864
	goto S
T:
	I = 335544320
	goto U
V:
	J = I | 16384
	goto W
X:
	K = J
	goto Y
Z:
	aA = K | 32768
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[26])) = 44
	r = aC
	goto ac
ae:
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	aF = *(*int32)(unsafe.Add(a, _consts[46]))
	if aF == 0 {
		goto af
	}
	aH = aF
ag:
	if uint32(aE) <= 76 {
		goto ah
	}
	aI = 0
ai:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[81]))))
	by = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	m.StepsLeft = b - 1
	bz = Fn10499(m, bx+11740984, by)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8457437, c+16)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
af:
	aG = 29503808
	*(*int32)(unsafe.Add(a, _consts[46])) = aG
	aH = aG
	goto ag
ah:
	aI = aE
	goto ai
H:
	aJ = *(*int32)(unsafe.Add(a, _consts[26]))
	aK = *(*int32)(unsafe.Add(a, _consts[46]))
	if aK == 0 {
		goto aj
	}
	aM = aK
ak:
	if uint32(aJ) <= 76 {
		goto al
	}
	aN = 0
am:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[81]))))
	bF = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	m.StepsLeft = b - 1
	bG = Fn10499(m, bE+11740984, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8459309, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
aj:
	aL = 29503808
	*(*int32)(unsafe.Add(a, _consts[46])) = aL
	aM = aL
	goto ak
al:
	aN = aJ
	goto am
}
func Fn3071(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, b0, k, ay, a1, b1, U, b2, a2, a3, b3, a4, V, a5, b4, b5 int32
	var a6, W, az, b6, b7, a7, b8, b9, a8, a9, ba, bb, B, C, D, E int32
	var ca, F, X, cb, cc, cd, ce, cf, cg, bc, bd, ch, u, e, ci, cj int32
	var ck, cl, l, cm, Y, cn, G, co, be, cp, cq, H, I, Z, aa, bf int32
	var J, bg, cr, cs, h, ct, bh, f, bi, bj, d, ab, K, bk, aA, aB int32
	var cu, aC, bl, bm, cv, bn, aD, bo, aE, n, i, ac, cw, ad, aF, ae int32
	var cx, af, aG, ag, cy, bp, ah, aH, ai, cz, bq, o, p, L, br, cA int32
	var aj, aI, cB, bs, bt, bu, bv, aJ, bw, aK, v, w, ak, bx, cC, by int32
	var bz, al, bA, bB, bC, bD, aL, aM, aN, aO, aP, aQ, am, N, an, q int32
	var aR, O, x, r, P, Q, aS, R, bE, bF, S, c, aT, bG, cD, bH int32
	var y, j, ao, cE, bI, ap, aU, aq, cF, bJ, ar, aV, as, cG, aW, at int32
	var aX, au, cH, bK, bL, s, t, T, bM, cI, av, aY, cJ, bN, bO, bP int32
	var bQ, aZ, bR, a0, z, A, aw, bS, cK, bT, bU, ax, cL, bV, bW, bX int32
	var bY, cM, cN, cO, cP, bZ int32
	_ = cN
	g = 0
	b0 = m.G0
	k = b0 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = g
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ay-4) <= 4294967292 {
		goto u
	}
	U = l0 + 48
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if b2 != 6 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(U)))
	if a4 != 0 {
		V = a4
		goto l
	}
	a6 = 0
w:
	W = 0
	if ay == 1 {
		F = W
		goto d
	}
	az = l0 - -64
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if b6 == 4 {
		goto x
	}
	a7 = 2
	m.StepsLeft = a - 1
	b8 = Fn696(m, az, k+12, a7)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto m
	}
	B = az
	C = 9
	D = W
	E = a7
e:
	m.StepsLeft = a - 1
	Fn672(m, C, E, 0, D, B)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
i:
	m.G0 = k + 16
	m.StepsLeft = a
	return
d:
	X = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if X&-24 != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if F != 0 {
		goto z
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(k)+12)))
	if cg&16 != 0 {
		u = g
		goto j
	}
	bc = *(*int32)(unsafe.Add(b, _consts[50]))
	if bc != 0 {
		u = bc
		goto j
	}
	m.StepsLeft = a - 1
	bd = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[50])) = bd
	u = bd
j:
	m.StepsLeft = a - 1
	e = Fn3160(m, a6+16, 8608286, X&1|8, 0, u)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if e == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	ck = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ck
	m.StepsLeft = a - 1
	l = Fn3145(m, e, -1)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if l == 0 {
		goto n
	}
	Y = l + 16
	cn = *(*int32)(unsafe.Add(b, uint32(l)+12))
	G = Y + cn
	if l == 0 {
		goto B
	}
	cq = *(*int32)(unsafe.Add(b, uint32(l)+12))
	H = cq
	I = l + 16
C:
	Z = *(*int32)(unsafe.Add(b, uint32(e)+84))
	if Z&4 != 0 {
		goto D
	}
	if Z&8 != 0 {
		goto E
	}
	m.StepsLeft = a - 1
	cs = Fn10582(m, I, 10, H)
	b = m.M
	a = m.StepsLeft
	h = cs
f:
	if h == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(b, uint32(e)+84))
	bh = ct & 8
	if bh != 0 {
		goto G
	}
	f = 10
H:
	bi = 0
	if X&2 != 0 {
		goto I
	}
	aL = h
	aM = g
	aN = bi
	aO = g
	aP = f
	aQ = 0
o:
	N = aL
	q = aQ
	O = Y
	r = aM
	Q = aN
	R = aO
	am = N
	an = q
	aR = O
	x = r
	P = Q
	aS = R
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch an {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	if base.B2i32(x == G)|aS != 0 {
		goto L
	}
	S = x
	c = G
	aT = 0
	bG = 1
M:
	if bG&1 == 0 {
		goto N
	}
	m.StepsLeft = a - 1
	Fn732(m, l1, P, S, c-S)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bH = P + 1
	y = aP & 255
	j = G - c
	ao = 0
	if base.B2i32(c&3 == ao)|base.B2i32(j == ao) == ao {
		goto O
	}
	s = c
	t = j
	T = base.B2i32(j != ao)
g:
	if T == 0 {
		goto p
	}
	bM = y & 255
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if base.B2i32(bM == cI)|base.B2i32(uint32(t) < 4) == 0 {
		goto P
	}
	bR = s
	a0 = t
Q:
	if a0 == 0 {
		goto p
	}
	z = bR
	A = a0
b:
	aw = z
	bS = A
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if y&255 == cK {
		goto S
	}
	bT = 1
	bU = bS - bT
	if bU != 0 {
		aw = aw + bT
		bS = bU
		goto R
	}
p:
	ax = 0
T:
	if ax != 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(b, _consts[42]))
	bV = ax
	bW = c
	bX = bH
	bY = cL
U:
	N = bV
	q = 2
	O = S
	r = bW
	Q = bX
	R = bY
	am = N
	an = q
	aR = O
	x = r
	P = Q
	aS = R
	goto k
u:
	a1 = 1
	m.StepsLeft = a - 1
	Fn671(m, a1, 3)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 == 0 {
		B = g
		C = a1
		D = g
		E = g
		goto e
	}
a:
	m.StepsLeft = a
	return
l:
	a5 = 16
	b4 = *(*int32)(unsafe.Add(b, uint32(V)+12))
	m.StepsLeft = a - 1
	b5 = Fn10596(m, V+a5)
	b = m.M
	a = m.StepsLeft
	if b4 == b5 {
		a6 = V
		goto w
	}
	B = U
	C = 9
	D = a5
	E = 1
	goto e
v:
	a2 = 1
	m.StepsLeft = a - 1
	a3 = Fn689(m, U, a2)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if a3 != 0 {
		V = a3
		goto l
	}
	B = U
	C = 9
	D = 16
	E = a2
	goto e
m:
	a8 = 3
	if ay != a8 {
		F = W
		goto d
	}
	a9 = l0 + 80
	ba = 9
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if bb == ba {
		goto V
	}
	if bb == 1 {
		F = W
		goto d
	}
	B = a9
	C = ba
	D = 15
	E = a8
	goto e
x:
	b7 = *(*int32)(unsafe.Add(b, uint32(az)))
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = b7
	goto m
V:
	F = a9
	goto d
y:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8537089, 0)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto i
z:
	cd = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	ce = Fn85(m, F, 8403716, cd)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	u = ce
	goto j
A:
	m.StepsLeft = a - 1
	Fn3051(m, u)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto i
n:
	m.StepsLeft = a - 1
	cN = Fn3120(m, e, 3)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3051(m, u)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto i
r:
	aL = bA
	aM = bB
	aN = bC
	aO = bD
	aP = f
	aQ = 2
	goto o
F:
	aL = h
	aM = G
	aN = 0
	aO = g
	aP = 10
	aQ = 1
	goto o
B:
	co = *(*int32)(unsafe.Add(b, uint32(e)+120))
	be = *(*int32)(unsafe.Add(b, uint32(e)+116))
	cp = *(*int32)(unsafe.Add(b, uint32(e)+108))
	H = co - be
	I = cp + be
	goto C
D:
	m.StepsLeft = a - 1
	aa = Fn10582(m, I, 13, H)
	b = m.M
	a = m.StepsLeft
	bf = 0
	m.StepsLeft = a - 1
	J = Fn10582(m, I, 10, H)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(aa == bf)|base.B2i32(J == aa+1) == bf {
		goto W
	}
	if J == 0 {
		h = 0
		goto f
	}
X:
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = Z & -5
	h = J
	goto f
W:
	if uint32(J) < uint32(aa) {
		goto Y
	}
	bg = 0
Z:
	if bg != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = Z&-13 | 8
	h = aa
	goto f
Y:
	bg = J
	goto Z
E:
	m.StepsLeft = a - 1
	cr = Fn10582(m, I, 13, H)
	b = m.M
	a = m.StepsLeft
	h = cr
	goto f
G:
	f = 13
	goto H
I:
	bj = *(*int32)(unsafe.Add(b, _consts[42]))
	d = h
	ab = Y
	K = bi
	bk = bj
	aA = bj
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bk != 0 {
		bA = d
		bB = ab
		bC = K
		bD = aA
		goto r
	}
	aB = 0
	if bh != 0 {
		aC = aB
		goto s
	}
	if d == Y {
		aC = 0
		goto s
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(d-1))))
	aC = base.B2i32(cu == 13)
s:
	bl = aC + ab
	if bl == d {
		goto ab
	}
	bm = aB
ac:
	if bm == 0 {
		goto ad
	}
	aD = K
	bo = aB
	aE = aA
ae:
	n = d + 1
	i = G - n
	ac = 0
	if base.B2i32(n&3 == ac)|base.B2i32(i == ac) == ac {
		goto af
	}
	o = n
	p = i
	L = base.B2i32(i != ac)
h:
	if L == 0 {
		goto t
	}
	br = f & 255
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(br == cA)|base.B2i32(uint32(p) < 4) == 0 {
		goto ag
	}
	bw = o
	aK = p
ah:
	if aK == 0 {
		goto t
	}
	v = bw
	w = aK
c:
	ak = v
	bx = w
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if f&255 == cC {
		goto aj
	}
	by = 1
	bz = bx - by
	if bz != 0 {
		ak = ak + by
		bx = bz
		goto ai
	}
t:
	al = 0
ak:
	if al != 0 {
		d = al
		ab = n
		K = aD
		bk = bo
		aA = aE
		goto aa
	}
	bA = al
	bB = n
	bC = aD
	bD = aE
	goto r
ab:
	bm = X & 4
	goto ac
ad:
	m.StepsLeft = a - 1
	Fn732(m, l1, K, ab, d-bl)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, _consts[42]))
	aD = K + 1
	bo = bn
	aE = bn
	goto ae
af:
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if cw == f&255 {
		goto al
	}
	ad = i - 1
	aF = 0
	ae = d + 2
	if base.B2i32(ae&3 == aF)|base.B2i32(ad == aF) != 0 {
		o = ae
		p = ad
		L = base.B2i32(ad != aF)
		goto h
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if cx == f&255 {
		v = ae
		w = ad
		goto c
	}
	af = i - 2
	aG = 0
	bZ = 3
	ag = d + bZ
	if base.B2i32(ag&bZ == aG)|base.B2i32(af == aG) != 0 {
		o = ag
		p = af
		L = base.B2i32(af != aG)
		goto h
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if cy == f&255 {
		v = ag
		w = af
		goto c
	}
	bp = 3
	ah = i - bp
	aH = 0
	ai = d + 4
	if base.B2i32(ai&bp == aH)|base.B2i32(ah == aH) != 0 {
		o = ai
		p = ah
		L = base.B2i32(ah != aH)
		goto h
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if cz == f&255 {
		v = ai
		w = ah
		goto c
	}
	bq = i - 4
	o = d + 5
	p = bq
	L = base.B2i32(bq != 0)
	goto h
al:
	v = n
	w = i
	goto c
ag:
	aj = o
	aI = p
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = *(*int32)(unsafe.Add(b, uint32(aj)))
	bs = cB ^ br*16843009
	bt = -2139062144
	if (16843008-bs|bs)&bt != bt {
		v = aj
		w = aI
		goto c
	}
	bu = 4
	bv = aj + bu
	aJ = aI - bu
	if 3 < uint32(aJ) {
		aj = bv
		aI = aJ
		goto am
	}
	bw = bv
	aK = aJ
	goto ah
aj:
	al = ak
	goto ak
q:
	N = ax
	q = 0
	O = c
	r = c
	Q = bH
	R = aT
	am = N
	an = q
	aR = O
	x = r
	P = Q
	aS = R
	goto k
L:
	m.StepsLeft = a - 1
	Fn4930(m, l)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto n
K:
	bF = *(*int32)(unsafe.Add(b, _consts[42]))
	S = aR
	c = x
	aT = bF
	bG = base.B2i32(bF == 0)
	goto M
J:
	bE = 1
	q = bE
	r = am + bE
	an = q
	x = r
	goto k
N:
	bV = am
	bW = S
	bX = P
	bY = aT
	goto U
O:
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cE == y&255 {
		goto an
	}
	bI = 1
	ap = j - bI
	aU = 0
	aq = c + bI
	if base.B2i32(aq&3 == aU)|base.B2i32(ap == aU) != 0 {
		s = aq
		t = ap
		T = base.B2i32(ap != aU)
		goto g
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if cF == y&255 {
		z = aq
		A = ap
		goto b
	}
	bJ = 2
	ar = j - bJ
	aV = 0
	as = c + bJ
	if base.B2i32(as&3 == aV)|base.B2i32(ar == aV) != 0 {
		s = as
		t = ar
		T = base.B2i32(ar != aV)
		goto g
	}
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if cG == y&255 {
		z = as
		A = ar
		goto b
	}
	aW = 3
	at = j - aW
	aX = 0
	au = c + aW
	if base.B2i32(au&aW == aX)|base.B2i32(at == aX) != 0 {
		s = au
		t = at
		T = base.B2i32(at != aX)
		goto g
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cH == y&255 {
		z = au
		A = at
		goto b
	}
	bK = 4
	bL = j - bK
	s = c + bK
	t = bL
	T = base.B2i32(bL != 0)
	goto g
an:
	z = c
	A = j
	goto b
P:
	av = s
	aY = t
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(av)))
	bN = cJ ^ bM*16843009
	bO = -2139062144
	if (16843008-bN|bN)&bO != bO {
		z = av
		A = aY
		goto b
	}
	bP = 4
	bQ = av + bP
	aZ = aY - bP
	if 3 < uint32(aZ) {
		av = bQ
		aY = aZ
		goto ao
	}
	bR = bQ
	a0 = aZ
	goto Q
S:
	ax = aw
	goto T
	goto q
}
func Fn3457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, q, y, z, W, l, o, A, B, C, D, c, E, F int32
	var h, X, G, H, Y, I, Z, aa, ab, J, ac, ad, ae, af, K, ag int32
	var ah, ai, aj, ak, i, al, am, an, ao, ap, L, aq, ar, d, j, as int32
	var N, at, au, av, aw, r, ax, e, ay, p, az, aA, s, aB, aC, aD int32
	var aE, aF, O, aG, t, aH, f, u, aI, P, aJ, n, aK, v, aL, aM int32
	var w, Q, aN, k, aO, R, aP, aQ, aR, aS, aT, aU, x, aV, S, aW int32
	var T, aX, aY, aZ int32
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + V
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if y == 12 {
		goto k
	}
	l = q
	o = y
l:
	A = o & 255
	if A == 7 {
		goto m
	}
	if A == 10 {
		goto n
	}
	c = l
	E = o
o:
	F = E & 255
	switch F - 6 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	if uint32(F) <= 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 1
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aV == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aW - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aZ + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	l = z
	o = W
	goto l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(as) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	N = Fn4533(m, j)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if au&64 != 0 {
		r = N
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av - 1
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aw
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3461(m, r, ax, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if az == 0 {
		f = e
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aA == 10 {
		goto t
	}
	t = e
u:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	f = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if P&65280 == 0 {
		n = f
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	n = f
i:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aK == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aM
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if Q&65280 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	R = aO - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aQ&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
m:
	d = l
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	E = D
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, ad, ae, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = X + G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if Y == G {
		goto w
	}
	I = 0
x:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, h, H+I, Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	J = ab - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
w:
	I = 16
	goto x
a:
	m.StepsLeft = b
	return 0
r:
	if o&255 != 10 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if ag == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ah = Fn3267(m, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if am != 2 {
		d = c
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	L = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
s:
	r = j
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aB != 0 {
		goto y
	}
	O = s + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aG == 0 {
		f = O
		goto h
	}
	t = O
	goto u
y:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.StepsLeft = b - 1
	aE = Fn3273(m, e, p, 1, int32(uint32(aD)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = aE
	goto i
v:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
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
	var S, k, u, v, T, h, i, w, x, y, z, c, A, B, e, U int32
	var V, W, X, l, Y, C, Z, D, aa, ab, ac, E, ad, ae, af, n int32
	var ag, F, ah, G, ai, aj, ak, al, H, am, an, ao, ap, o, aq, I int32
	var ar, J, as, at, au, av, f, aw, ax, ay, az, aA, K, aB, aC, d int32
	var g, aD, L, aE, aF, aG, aH, p, aI, j, aJ, aK, aL, q, aM, aN int32
	var r, N, aO, aP, s, aQ, O, aR, P, aS, aT, aU, aV, aW, t, aX int32
	var Q, aY, R, aZ, a0, a1 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if u == 12 {
		goto l
	}
	h = k
	i = u
m:
	w = i & 255
	if w == 7 {
		goto n
	}
	if w == 10 {
		goto o
	}
	c = h
	A = i
p:
	B = A & 255
	switch B - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if uint32(B) <= 2 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aQ == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aR - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = 1
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aX == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aY - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a1 + 56
l:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	h = v
	i = T
	goto m
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aD) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	L = Fn4533(m, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aF&64 != 0 {
		p = L
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG - 1
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aH
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	j = Fn4551(m, p, l0+aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + aN
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if N&65280 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
	goto b
n:
	d = h
	goto c
o:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	A = z
	goto p
q:
	m.StepsLeft = b - 1
	Fn3469(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ag == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
i:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak&6 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto b
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, e, 0, l0+V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	D = Z - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	if i&255 != 10 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	am = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if am == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn3267(m, H)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aq == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
k:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+av)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	f = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ax != 2 {
		d = c
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aA - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, f)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
t:
	p = g
	goto h
u:
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, N, l, o, y, z, A, c, q, h, O, P, Q, R, S int32
	var B, T, U, V, W, C, X, Y, Z, aa, ab, i, ac, ad, ae, af int32
	var ag, D, ah, ai, d, j, aj, E, ak, al, am, an, r, ao, e, ap int32
	var p, aq, ar, s, as, at, au, av, aw, F, ax, t, ay, f, u, az int32
	var G, aA, n, aB, v, aC, aD, w, H, aE, k, aF, I, aG, aH, aI int32
	var aJ, aK, aL, x, aM, J, aN, K, aO, aP, aQ int32
	L = m.G0
	g = L - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + N
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto k
	}
	if o == 10 {
		goto l
	}
	c = l
	q = o
m:
	switch q - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(q) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aM == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aN - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aQ + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aj) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn4533(m, j)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if al&64 != 0 {
		r = E
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = am - 1
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	r = an
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, r, l0+ao, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aq == 0 {
		f = e
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ar == 10 {
		goto r
	}
	t = e
s:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	f = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if G&65280 == 0 {
		n = f
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aA + 1
	n = f
i:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aB == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aD
	H = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if H&65280 == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aE + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	I = aF - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aH&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
k:
	d = l
	goto c
l:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = y + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if A == 7 {
		d = z
		goto c
	}
	c = z
	q = A
	goto m
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+U, V, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, h, l0+P, Q, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	B = S - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
p:
	if o != 10 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if X == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn3267(m, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa&6 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = 0
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ad != 2 {
		d = c
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	D = ag - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
q:
	r = j
	goto g
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if as != 0 {
		goto u
	}
	F = s + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ax == 0 {
		f = F
		goto h
	}
	t = F
	goto s
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.StepsLeft = b - 1
	av = Fn3273(m, e, p, 1, int32(uint32(au)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	n = av
	goto i
t:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, g, O, l, o, x, y, z, c, q, h, P, Q, A, R, S int32
	var B, T, U, V, C, W, X, Y, Z, D, aa, ab, ac, E, ad, ae int32
	var af, ag, i, ah, ai, aj, ak, al, F, am, an, G, ao, ap, d, j int32
	var aq, H, ar, as, at, au, r, av, e, aw, p, ax, ay, s, az, aA int32
	var aB, aC, aD, I, aE, t, aF, f, u, aG, J, aH, n, aI, v, aJ int32
	var aK, w, K, aL, k, aM, L, aN, aO, aP, aQ, aR, aS int32
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + O
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if o == 7 {
		goto j
	}
	if o == 10 {
		goto k
	}
	c = l
	q = o
l:
	switch q - 6 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if uint32(q) <= 2 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G)+8)))
	if ao != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, G, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aR)+8)) = 1
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aS + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aq) < 2 {
		goto p
	}
	m.StepsLeft = b - 1
	H = Fn4533(m, j)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		r = H
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at - 1
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	r = au
f:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, r, l0+av, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ax == 0 {
		f = e
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ay == 10 {
		goto q
	}
	t = e
r:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aF
	f = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if J&65280 == 0 {
		n = f
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	n = f
h:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aK
	K = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if K&65280 == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	L = aM - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L == 0 {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aO&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
j:
	d = l
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = x + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if z == 7 {
		d = y
		goto c
	}
	c = y
	q = z
	goto l
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+X, Y, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if R != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = 12715888
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, h, B, T, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
t:
	B = A
	goto u
a:
	m.StepsLeft = b
	return 0
o:
	if o != 10 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if aa == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn3267(m, D)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+E)+8)))
	if ad == 0 {
		goto v
	}
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af&6 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ai != 2 {
		d = c
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	F = al - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
v:
	m.StepsLeft = b - 1
	Fn3270(m, E, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
p:
	r = j
	goto f
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	az = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if az != 0 {
		goto x
	}
	I = s + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aE == 0 {
		f = I
		goto g
	}
	t = I
	goto r
x:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	aC = Fn3273(m, e, p, 1, int32(uint32(aB)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = aC
	goto h
s:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3627(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, d, i, I, J, K, L, p, N, O, P, f, Q, R int32
	var S, T, h, U, q, j, V, W, g, X, Y, Z, r, aa, ab, ac int32
	var ad, ae, k, e, af, s, ag, ah, ai, aj, l, ak, al, am, an, t int32
	var ao, ap, aq, ar, as, at, n, au, av, aw, ax, u, ay, az, v, aA int32
	var aB, aC, aD, w, aE, aF, x, aG, y, aH, z, aI, aJ, A, aK, aL int32
	var o, aM, B, aN, C, aO, aP, aQ int32
	var aR, aS, D, E, F float64
	var aT int64
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + H
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch i - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == i {
		goto l
	}
	if i == 7 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	aq = Fn4362(m, ap)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch as - 1 {
	case 0:
		goto b
	default:
	case 4:
		goto n
	case 6:
		goto o
	}
f:
	m.StepsLeft = b - 1
	v = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = v
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+76))
	m.StepsLeft = b - 1
	w = Fn4539(m, v, aD, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aF == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aM == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aN - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aQ + 28
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 6 {
		goto p
	}
	m.StepsLeft = b - 1
	S = Fn4671(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if U&64 != 0 {
		goto q
	}
	q = 262
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	goto b
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N == 5 {
		goto s
	}
	m.StepsLeft = b - 1
	aS = Fn4670(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	D = aS
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = D
	goto b
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if I == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	K = Fn4660(m, d, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = K
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	goto b
u:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J
	goto v
a:
	m.StepsLeft = b
	return 0
s:
	aR = *(*float64)(unsafe.Add(a, uint32(d)))
	D = aR
	goto t
p:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if Q&64 != 0 {
		h = f
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	h = f
	goto g
q:
	q = 6
	goto r
l:
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	goto e
c:
	m.StepsLeft = b - 1
	y = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	z = Fn4550(m, y, 0, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if aJ == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	goto b
m:
	switch j - 5 {
	case 0:
		goto w
	case 1, 2:
		goto c
	case 3:
		goto x
	default:
	}
	if j != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
	goto b
x:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if X == Y {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if Z != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+100))
	if aa != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if ab != 253 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ac&-1073741824 == 1073741824 {
		goto d
	}
	m.StepsLeft = b - 1
	ad = Fn4384(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	goto b
w:
	E = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(E, E) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4663(m, 7)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
d:
	k = 1
	m.StepsLeft = b - 1
	e = Fn4440(m, d, k)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ah != 0 {
		l = k
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ai != 10388308 {
		l = k
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	l = int32(uint32(aj&32) >> 5)
h:
	m.StepsLeft = b - 1
	ak = Fn4594(m, e, l)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&64 != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	t = an - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4565(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	F = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(F, F) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4663(m, 8)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
o:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	n = Fn4593(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if av&64 != 0 {
		goto y
	}
	u = n
z:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = u
	goto b
y:
	m.StepsLeft = b - 1
	aw = Fn4533(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	u = aw
	goto z
}
func Fn3640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, i, V, j, W, X, e, f, t, Y, n, Z, aa, u, ab, o int32
	var ac, ad, ae, af, v, g, ag, w, p, ah, x, ai, y, q, z, aj int32
	var ak, al, k, am, an, c, A, ao, ap, aq, l, ar, as, d, B, at int32
	var C, au, D, av, aw, E, F, ax, G, ay, H, az, aA, I, J, h int32
	var aB, K, r, aC, L, aD, aE, aF, N, aG, aH, O, aI, aJ, aK, P int32
	var s, aL, aM, Q, R, S, T int32
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if W != 6 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if X != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = u + t
	m.StepsLeft = b - 1
	g = Fn4978(m, v&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	w = g + 16
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p != 0 {
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = ah + 1
	if x != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae&af&512 | 22
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + ai
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	q = y
d:
	R = q
	S = 262
p:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = S
	T = l1
q:
	m.StepsLeft = b
	return T + 28
e:
	R = Q
	S = 6
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if z != 6 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if am&64 != 0 {
		c = k
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
	c = k
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if A != 6 {
		goto s
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ar&64 != 0 {
		d = l
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	d = l
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		goto u
	}
	J = F + B
	m.StepsLeft = b - 1
	h = Fn4978(m, J&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	K = h + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto v
	}
w:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = aC + 1
	if L != 0 {
		goto x
	}
y:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aE&aD&512 | 22
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	O = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aJ&64 != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto b
	}
	s = d
i:
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = aM
	goto q
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + Y
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z&64 != 0 {
		Q = n
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	q = n
	goto d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ac&64 != 0 {
		Q = o
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
	q = o
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	base.MemoryCopy(m, w, f+16, p)
	goto m
n:
	base.MemoryCopy(m, p+w, e+16, x)
	goto o
r:
	if z == 0 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	ak = Fn4671(m, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = ak
	goto f
z:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto A
s:
	if A == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	ap = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = ap
	goto g
B:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto C
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + at
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if au&64 != 0 {
		goto D
	}
	D = 262
E:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = D
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		s = c
		goto i
	}
	goto b
D:
	D = 6
	goto E
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay&64 != 0 {
		goto F
	}
	H = 262
G:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		s = d
		goto i
	}
	goto b
F:
	H = 6
	goto G
v:
	base.MemoryCopy(m, K, c+16, r)
	goto w
x:
	base.MemoryCopy(m, r+K, d+16, L)
	goto y
}
func Fn3713(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, k, D, e, s, W, l, X, Y, Z, aa, E, v, ab, n, ac int32
	var F, ad, G, ae, c, af, g, ag, f, w, x, ah, t, H, o, ai int32
	var y, z, I, J, i, u, aj, ak, K, j, al, am, an, p, A, ao int32
	var ap, aq, ar, as, L, at, au, av, aw, q, ax, ay, az, aA, aB, aC int32
	var r, aD, aE, aF, aG, aH, aI, N, aJ, O, aK, aL, h, P, aM, aN int32
	var aO, aP, aQ, B, aR, Q, aS, R, aT, aU, aV, S int32
	var aW int64
	var d, T, C, U float64
	_, _ = az, aO
	V = m.G0
	k = V - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + D
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if W&1 != 0 {
		goto k
	}
	if s == 0 {
		goto l
	}
	E = s
	v = e
m:
	if E&255 == 10 {
		goto n
	}
	n = v
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ac == 0 {
		c = n
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
	c = n
f:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch ag - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	case 8:
		goto v
	}
	m.StepsLeft = b - 1
	Fn3718(m, g)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aI == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aR == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aS - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4646(m, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aV + 28
w:
	m.G0 = k + 16
	m.StepsLeft = b
	return S
x:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
	c = e
	goto f
k:
	if s == 10 {
		goto x
	}
	if s == 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	l = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aW = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aW
	c = e
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto z
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn3270(m, D, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	E = aa
	v = 12715888
	goto m
n:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	n = ab + 8
	goto o
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	m.StepsLeft = b - 1
	aO = Fn4553(m, aN, P, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	P = h
	goto h
v:
	m.StepsLeft = b - 1
	Fn3261(m, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	h = aG
	goto b
r:
	h = 1
	goto b
q:
	h = 0
	goto b
t:
	d = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto A
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto B
	}
	r = base.I32_trunc_sat_f64_s(d)
i:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(r)) != 0 {
		h = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn4657(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	h = r
	goto b
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	m.StepsLeft = b - 1
	az = Fn4537(m, ay, q, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto e
p:
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	if ar != 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, _consts[45]))
	q = aw
	goto d
s:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	h = am
	goto b
u:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		q = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto F
	}
G:
	t = f + 16
	H = k + 12
	o = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	y = base.B2i32(ai == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(t+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = o
		goto c
	}
	I = x - y
	J = 10
	if base.B2i32(J < I)|base.B2i32(I == J)&base.B2i32(51 <= z) != 0 {
		j = o
		goto c
	}
	i = z - 48
	u = y + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	if x == u {
		goto I
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	K = (ak - 48) & 255
	if 9 < uint32(K) {
		j = o
		goto c
	}
	i = i*10 + K
	u = u + 1
	goto H
F:
	if w != 45 {
		q = f
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ah-58)&255) < 246 {
		q = f
		goto d
	}
	goto G
J:
	if j == 0 {
		q = f
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+12))
	P = al
	goto h
c:
	goto J
I:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aj == 45 {
		goto K
	}
	if i < 0 {
		j = o
		goto c
	}
L:
	j = 1
	goto c
K:
	if i-1 < 0 {
		j = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0 - i
	goto L
C:
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	goto D
E:
	if A&65280 == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	L = as - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = av
	goto w
A:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	r = 0
	goto i
B:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	T = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), T)), d)
	if base.F64_lt(C, float64(0)) != 0 {
		goto M
	}
	U = C
N:
	r = base.I32_trunc_sat_f64_u(U)
	goto i
M:
	U = base.F64_add(base.F64_ceil(C), T)
	goto N
}
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, l, C, e, s, T, n, U, V, W, X, v, D, Y, o, Z int32
	var E, aa, F, ab, c, ac, f, ad, g, w, x, ae, t, G, p, af int32
	var y, z, H, I, i, u, ag, ah, J, j, ai, aj, ak, al, q, A int32
	var am, an, ao, ap, aq, K, ar, as, at, au, av, aw, r, ax, ay, az int32
	var aA, aB, aC, k, aD, aE, aF, aG, aH, aI, L, aJ, N, aK, aL, h int32
	var O, aM, aN, aO, aP, aQ, P int32
	var aR int64
	var d, Q, B, R float64
	_, _ = aF, aO
	S = m.G0
	l = S - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if T&1 != 0 {
		goto j
	}
	if s != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3270(m, C, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	v = 12715888
	D = X
l:
	if D&255 == 10 {
		goto m
	}
	o = v
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if Z == 0 {
		c = o
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
	c = o
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ac
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ad {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	default:
	case 9:
		goto w
	case 10:
		goto x
	}
	m.StepsLeft = b - 1
	Fn3718(m, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aI == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = aQ + 28
y:
	m.G0 = l + 16
	m.StepsLeft = b
	return P
z:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
	c = e
	goto f
j:
	if s == 10 {
		goto z
	}
	if s == 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	n = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aR
	c = e
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto B
a:
	m.StepsLeft = b
	return 0
k:
	v = e
	D = s
	goto l
m:
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	o = Y + 8
	goto n
g:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	m.StepsLeft = b - 1
	aO = Fn4553(m, aN, O, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	O = h
	goto g
c:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	m.StepsLeft = b - 1
	aF = Fn4537(m, aE, k, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
p:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	k = aC
	goto c
w:
	m.StepsLeft = b - 1
	Fn3261(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+8))
	h = aA
	goto b
s:
	h = 1
	goto b
r:
	h = 0
	goto b
u:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto C
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto D
	}
	r = base.I32_trunc_sat_f64_s(d)
h:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(r)) != 0 {
		h = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn4657(m, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = r
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A&65280 != 0 {
		goto E
	}
F:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap != 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, _consts[45]))
	k = au
	goto c
x:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ak + 8
	goto o
t:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	h = aj
	goto b
v:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < w {
		k = g
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w <= 47 {
		goto H
	}
I:
	t = g + 16
	G = l + 12
	p = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	y = base.B2i32(af == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(t+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = p
		goto d
	}
	H = x - y
	I = 10
	if base.B2i32(I < H)|base.B2i32(H == I)&base.B2i32(51 <= z) != 0 {
		j = p
		goto d
	}
	i = z - 48
	u = y + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	if x == u {
		goto K
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	J = (ah - 48) & 255
	if 9 < uint32(J) {
		j = p
		goto d
	}
	i = i*10 + J
	u = u + 1
	goto J
H:
	if w != 45 {
		k = g
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((ae-58)&255) < 246 {
		k = g
		goto c
	}
	goto I
L:
	if j == 0 {
		k = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = ai
	goto g
d:
	goto L
K:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ag == 45 {
		goto M
	}
	if i < 0 {
		j = p
		goto d
	}
N:
	j = 1
	goto d
M:
	if i-1 < 0 {
		j = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 0 - i
	goto N
E:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	goto F
G:
	if A&65280 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = at
	goto y
C:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = 0
	goto h
D:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Q = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Q)), d)
	if base.F64_lt(B, float64(0)) != 0 {
		goto O
	}
	R = B
P:
	r = base.I32_trunc_sat_f64_u(R)
	goto h
O:
	R = base.F64_add(base.F64_ceil(B), Q)
	goto P
}
func Fn3730(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, g, ab, e, ac, u, E, F, ad, v, q, G, H, I, r, J int32
	var K, ae, af, ag, L, ah, N, ai, aj, k, h, ak, O, al, am, an int32
	var ao, d, ap, f, w, x, aq, s, P, l, ar, y, z, Q, R, i int32
	var t, as, at, S, j, au, av, aw, ax, ay, az, n, aA, aB, aC, T int32
	var aD, aE, aF, o, aG, aH, aI, aJ, aK, aL, p, A, aM, aN, aO, B int32
	var aP, U, aQ, V, aR, aS, aT, C, aU, W, aV, X, aW, aX, aY int32
	var c, Y, D, Z float64
	_, _ = aG, aM
	aa = m.G0
	g = aa - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + ac
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if E == 12 {
		goto m
	}
	v = E
	q = u
n:
	switch v - 7 {
	case 0:
		k = q
		goto g
	default:
		r = v
		J = q
	case 3:
		goto o
	}
p:
	switch r - 6 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	if 3 <= uint32(r) {
		goto s
	}
	if r != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = l0 + aO
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if aP == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn4646(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aU == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aV - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4646(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aY + 28
m:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	v = ad
	q = F
	goto n
g:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ak) < 2 {
		goto t
	}
	m.StepsLeft = b - 1
	O = Fn4533(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if am&64 != 0 {
		d = O
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = an - 1
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	d = ao
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ap - 1 {
	case 0:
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
	default:
	case 8:
		goto A
	}
	m.StepsLeft = b - 1
	Fn3729(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = G + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if I == 7 {
		k = H
		goto g
	}
	r = I
	J = H
	goto p
q:
	L = 0
	m.StepsLeft = b - 1
	Fn4470(m, L, 8434307, L)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
r:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32, int32))(m, K, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	N = 0
	m.StepsLeft = b - 1
	Fn4470(m, N, 8558634, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
t:
	d = h
	goto j
f:
	m.StepsLeft = b - 1
	aM = Fn4562(m, d, A)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	A = p
	goto f
A:
	m.StepsLeft = b - 1
	Fn3261(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	p = aK
	goto e
w:
	p = 1
	goto e
v:
	p = 0
	goto e
d:
	m.StepsLeft = b - 1
	aG = Fn4559(m, d, o)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
u:
	aF = *(*int32)(unsafe.Add(a, _consts[45]))
	o = aF
	goto d
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aw&64 == 0 {
		goto B
	}
C:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto D
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto E
	}
	n = base.I32_trunc_sat_f64_s(c)
k:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(n)) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aB&64 != 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aC - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
x:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	p = av
	goto e
z:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < w {
		o = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w <= 47 {
		goto H
	}
I:
	s = f + 16
	P = g + 12
	l = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	y = base.B2i32(ar == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(s+y))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(x)) != 0 {
		j = l
		goto c
	}
	Q = x - y
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= z) != 0 {
		j = l
		goto c
	}
	i = z - 48
	t = y + 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if x == t {
		goto K
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	S = (at - 48) & 255
	if 9 < uint32(S) {
		j = l
		goto c
	}
	i = i*10 + S
	t = t + 1
	goto J
H:
	if w != 45 {
		o = f
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((aq-58)&255) < 246 {
		o = f
		goto d
	}
	goto I
L:
	if j == 0 {
		o = f
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = au
	goto f
c:
	goto L
K:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if as == 45 {
		goto M
	}
	if i < 0 {
		j = l
		goto c
	}
N:
	j = 1
	goto c
M:
	if i-1 < 0 {
		j = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - i
	goto N
B:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + 1
	goto C
D:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = 0
	goto k
E:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Y)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto O
	}
	Z = D
P:
	n = base.I32_trunc_sat_f64_u(Z)
	goto k
O:
	Z = base.F64_add(base.F64_ceil(D), Y)
	goto P
F:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto G
l:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	if aE == 0 {
		A = n
		goto f
	}
	goto b
	goto b
}
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, g, Z, t, aa, u, E, F, ab, q, G, H, I, ac, v, ad int32
	var ae, J, w, K, af, ag, ah, L, ai, N, aj, ak, l, h, al, O int32
	var am, an, ao, ap, d, e, aq, f, x, y, ar, r, P, n, as, z int32
	var A, Q, R, i, s, at, au, S, j, av, aw, ax, ay, az, aA, aB int32
	var o, aC, aD, aE, T, aF, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO int32
	var aP, p, B, aQ, aR, aS, C, aT, U, aU, V, aV, aW, aX int32
	var c, W, D, X float64
	_, _ = aN, aQ
	Y = m.G0
	g = Y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + aa
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if E == 12 {
		goto l
	}
	q = u
	G = E
m:
	switch G - 7 {
	case 0:
		l = q
		goto g
	default:
		v = q
	case 3:
		goto n
	}
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ad == 0 {
		goto p
	}
	J = t
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	switch w - 6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if 3 <= uint32(w) {
		goto t
	}
	if w != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = l0 + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if aT == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aU - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	Fn4646(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return aX + 28
g:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(al) < 2 {
		goto u
	}
	m.StepsLeft = b - 1
	O = Fn4533(m, h)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if an&64 != 0 {
		d = O
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao - 1
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	d = ap
i:
	e = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aq {
	case 0:
		goto w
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
	default:
	case 9:
		goto D
	case 10:
		goto E
	}
	m.StepsLeft = b - 1
	Fn3729(m, e)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = H + 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if ac == 7 {
		l = I
		goto g
	}
	v = I
	goto o
l:
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	q = F
	G = ab
	goto m
p:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		J = 12715888
		goto q
	}
a:
	m.StepsLeft = b
	return 0
r:
	L = 0
	m.StepsLeft = b - 1
	Fn4470(m, L, 8434307, L)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+52))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, K, J)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
t:
	N = 0
	m.StepsLeft = b - 1
	Fn4470(m, N, 8558634, N)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	d = h
	goto i
f:
	m.StepsLeft = b - 1
	aQ = Fn4562(m, d, B)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	B = p
	goto f
c:
	m.StepsLeft = b - 1
	aN = Fn4559(m, d, k)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
	k = aM
	goto c
D:
	m.StepsLeft = b - 1
	Fn3261(m, e)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	p = aK
	goto e
z:
	p = 1
	goto e
y:
	p = 0
	goto e
x:
	aH = *(*int32)(unsafe.Add(a, _consts[45]))
	k = aH
	goto c
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay&64 == 0 {
		goto F
	}
G:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto H
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto I
	}
	o = base.I32_trunc_sat_f64_s(c)
j:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(o)) == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aD&64 != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4565(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ax + 8
	goto v
A:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	p = aw
	goto e
C:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < x {
		k = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x <= 47 {
		goto L
	}
M:
	r = f + 16
	P = g + 12
	n = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	z = base.B2i32(as == 45)
	A = int32(*(*int8)(unsafe.Add(a, uint32(r+z))))
	if base.B2i32(A == 48)&base.B2i32(2 <= uint32(y)) != 0 {
		j = n
		goto d
	}
	Q = y - z
	R = 10
	if base.B2i32(R < Q)|base.B2i32(Q == R)&base.B2i32(51 <= A) != 0 {
		j = n
		goto d
	}
	i = A - 48
	s = z + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if y == s {
		goto O
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r+s))))
	S = (au - 48) & 255
	if 9 < uint32(S) {
		j = n
		goto d
	}
	i = i*10 + S
	s = s + 1
	goto N
L:
	if x != 45 {
		k = f
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ar-58)&255) < 246 {
		k = f
		goto c
	}
	goto M
P:
	if j == 0 {
		k = f
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = av
	goto f
d:
	goto P
O:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if at == 45 {
		goto Q
	}
	if i < 0 {
		j = n
		goto d
	}
R:
	j = 1
	goto d
Q:
	if i-1 < 0 {
		j = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - i
	goto R
F:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	goto G
H:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = 0
	goto j
I:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	W = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), W)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto S
	}
	X = D
T:
	o = base.I32_trunc_sat_f64_u(X)
	goto j
S:
	X = base.F64_add(base.F64_ceil(D), W)
	goto T
J:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto K
k:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	if aG == 0 {
		B = o
		goto f
	}
	goto b
	goto b
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, f, at, j, N, au, av, p, aw, ax, ay, az, c, e, aA, aB int32
	var aC, aD, aE, h, O, aF, aG, q, r, aH, P, s, Q, k, l, aI int32
	var R, aJ, aK, S, t, T, u, i, aL, v, w, aM, U, x, y, z int32
	var V, W, X, A, Y, B, aN, aO, aP, aQ, aR, Z, aS, aa, aT, aU int32
	var aV, g, ab, aW, ac, aX, aY, n, aZ, a0, C, D, a1, ad, E, F int32
	var G, ae, af, ag, H, ah, I, J, a2, ai, a3, a4, d, a5, a6, aj int32
	var a7, ak, al, am, a8, K, an, a9, o, ba, ao, bb, bc, ap, aq, bd int32
	var be, bf, bg, ar, bh, bi, L int32
	var bj int64
	_, _ = aC, aF
	as = m.G0
	f = as - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + at
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if N == 6 {
		goto f
	}
	if N == 0 {
		goto q
	}
r:
	m.StepsLeft = b - 1
	p = Fn4668(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if p != 0 {
		c = p
		e = p
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ax)+8)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = ay
h:
	m.G0 = f + 32
	m.StepsLeft = b
	return L
g:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aA&10 != 0 {
		goto s
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aB&16 == 0 {
		goto t
	}
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = aE
v:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto w
	}
	q = O
x:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = *(*int32)(unsafe.Add(a, uint32(r+(aH|q)<<2)))
	if P == -1 {
		goto i
	}
	s = P + r
	Q = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if Q == c {
		u = s
		goto j
	}
	k = s
	l = Q
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aI != q) != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != aJ {
		goto k
	}
	m.StepsLeft = b - 1
	aK = Fn10583(m, l+16, c+16, R)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		u = k
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if S == -1 {
		goto i
	}
	t = S + r
	T = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if T != c {
		k = t
		l = T
		goto y
	}
	u = t
j:
	i = u
z:
	if i == 0 {
		goto A
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aY != 12 {
		d = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aZ != 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	if c == C {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == a1 {
		goto B
	}
C:
	J = 12715888
	switch l2 - 1 {
	case 0:
		goto D
	default:
	case 2, 4:
		d = J
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	if a2&2 != 0 {
		goto E
	}
	ai = 8762000
F:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8621468, f+16)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if l2 != 2 {
		d = J
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a4 != 0 {
		d = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
l:
	d = n
b:
	if e == 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a5&64 != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
d:
	switch l2 {
	case 0, 3:
		goto G
	default:
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb))) = d
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = bc
	aq = 12
H:
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = bd + 28
	goto h
f:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	c = az
	e = 0
	goto g
q:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av == 6 {
		goto f
	}
	goto r
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4355(m, l2, l1, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bf&64 != 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bg - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
e:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = bi + 28
	goto h
s:
	h = 12716056
	goto v
t:
	m.StepsLeft = b - 1
	aC = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aF = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aG
	goto x
i:
	i = 0
	goto z
A:
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if c == v {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == aM {
		goto I
	}
J:
	switch l2 - 1 {
	case 0:
		goto K
	default:
	case 2, 4:
		d = 12715888
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 == 0 {
		goto L
	}
M:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	if aR&2 != 0 {
		goto N
	}
	Z = 8762000
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8621468, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = 12715888
	if l2 != 2 {
		g = aa
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	if aT != 0 {
		g = aa
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn4537(m, h, c, 12715888)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	g = aU
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&64 != 0 {
		d = g
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = aW - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		d = g
		goto b
	}
	if ab&128 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = g
	goto b
I:
	U = 16
	x = 0
	if w == x {
		B = x
		goto n
	}
	y = c + U
	z = v + U
	V = w
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if W == X {
		goto R
	}
	B = W - X
n:
	if B == 0 {
		goto c
	}
	goto J
R:
	A = 1
	Y = V - A
	if Y != 0 {
		y = y + A
		z = z + A
		V = Y
		goto Q
	}
	B = x
	goto n
K:
	m.StepsLeft = b - 1
	aN = Fn4539(m, h, c, 12715888)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = aN
	goto b
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	goto M
N:
	Z = 8721191
	goto O
P:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	d = g
	goto b
B:
	ad = 16
	E = 0
	if D == E {
		I = E
		goto o
	}
	F = c + ad
	G = C + ad
	ae = D
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if af == ag {
		goto T
	}
	I = af - ag
o:
	if I == 0 {
		goto c
	}
	goto C
T:
	H = 1
	ah = ae - H
	if ah != 0 {
		F = F + H
		G = G + H
		ae = ah
		goto S
	}
	I = E
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	goto l
E:
	ai = 8721191
	goto F
G:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak&65280 == 0 {
		o = d
		goto p
	}
	if ak&255 == 10 {
		goto U
	}
	K = d
V:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
	o = K
p:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0+ao))) = bj
	ap = ao
	aq = ba
	goto H
U:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = al + 8
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if a8 == 0 {
		o = am
		goto p
	}
	K = am
	goto V
}
func Fn3942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, g, Z, w, aa, ab, i, ac, x, ad, y, ae, af, ag int32
	var j, ah, z, ai, A, aj, ak, al, k, am, c, B, an, ao, ap, d int32
	var aq, ar, as, at, au, av, l, aw, C, ax, D, ay, az, aA, E, aB int32
	var aC, aD, n, aE, F, aF, G, aG, aH, aI, o, aJ, H, aK, I, aL int32
	var aM, p, aN, J, aO, K, aP, aQ, q, aR, aS, L, aT, aU, r, aV int32
	var N, aW, O, aX, aY, s, aZ, a0, P, a1, a2, a3, Q, t, h, a4 int32
	var R, a5, a6, S, T, U, u, a7, v, a8, a9, f, V, ba, bb, W int32
	X = m.G0
	e = X - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Z != 6 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if am == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3938(m, k, g)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aE == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aF - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aJ == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aK - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn4646(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = bb
k:
	m.G0 = e + 16
	m.StepsLeft = b
	return W
i:
	w = 0
	m.StepsLeft = b - 1
	Fn4470(m, w, 8526454, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ac == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ad - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ah == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ai - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == c {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN + J
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aO - J
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aQ != 2 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if q&1 != 0 {
		goto m
	}
	L = q
n:
	if L != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3282(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aV == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aW - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aZ&16 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	P = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	Q = B
	t = 0
r:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	R = h + a4 + 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a5 != 1 {
		goto s
	}
	U = R
t:
	u = U << 4
	a7 = *(*int32)(unsafe.Add(a, _consts[84]))
	v = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(a7-v) < uint32(u) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = v + u
	f = v
	V = t
v:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	W = l1 + 28
	goto k
j:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	m.StepsLeft = b - 1
	d = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, e+12, an, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	if ar == 0 {
		goto w
	}
x:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aw == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ax - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
w:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn3257(m, as, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto x
m:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+q)))
	L = aS
	goto n
o:
	Q = s
	t = 2097928
	goto r
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn4369(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a3 != 0 {
		goto b
	}
	goto q
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(S) < uint32(h) {
		goto y
	}
	T = h
z:
	U = a6 + R - T
	goto t
y:
	T = S
	goto z
u:
	m.StepsLeft = b - 1
	a8 = Fn3225(m, u)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = a8
	V = t | 262144
	goto v
}
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, o, ar, y, r, as, f, i, at, d, z, A, au, s, N, p int32
	var av, B, C, O, P, j, t, aw, ax, Q, k, ay, R, az, aA, D int32
	var E, aB, S, F, T, u, v, aC, U, aD, aE, V, G, W, H, X int32
	var Y, q, aF, aG, aH, Z, aI, aa, aJ, ab, ac, w, aK, aL, I, aM int32
	var aN, aO, aP, h, ad, aQ, J, ae, aR, aS, l, af, aT, ag, ah, aU int32
	var ai, aV, e, aW, aX, aY, aj, ak, K, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, g, n, bf, bg, al, bh, am int32
	var an, bi, ao, bj, x, bk, bl, c int32
	var L, bm, ap float64
	_ = az
	aq = m.G0
	o = aq - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + ar
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if as == 7 {
		goto q
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ba&1 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	bd = Fn3968(m, r, y, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	n = bd
h:
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	if bf == 0 {
		goto s
	}
t:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bg
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b - 1
	bk = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	c = bk
	goto a
s:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if al != 18 {
		goto u
	}
	if n != 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bi == 1 {
		x = an
		goto f
	}
	c = an
	goto a
b:
	n = g ^ 1
	goto h
e:
	g = 1
	goto b
q:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	i = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch at - 4 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	case 6:
		goto z
	}
	m.StepsLeft = b - 1
	aN = Fn3966(m, f, i, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	if aP != 0 {
		goto t
	}
	h = aN
l:
	ad = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aQ&ad == 0 {
		goto A
	}
	if h == 0 {
		n = ad
		goto h
	}
	e = h
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch aW - 3 {
	case 0:
		goto e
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
	default:
	}
J:
	g = 0
	goto b
z:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	i = aM + 8
	goto w
m:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aF&4 != 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = aa + (aJ|q)<<2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto i
	}
	w = ac + aa
	aK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if q == aK {
		goto M
	}
N:
	ab = w + 12
	goto L
x:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Y
	q = Y
	goto m
y:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z <= 47 {
		goto O
	}
P:
	s = d + 16
	N = o + 12
	p = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = base.B2i32(av == 45)
	C = int32(*(*int8)(unsafe.Add(a, uint32(s+B))))
	if base.B2i32(C == 48)&base.B2i32(2 <= uint32(A)) != 0 {
		k = p
		goto d
	}
	O = A - B
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= C) != 0 {
		k = p
		goto d
	}
	j = C - 48
	t = B + 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	if A == t {
		goto R
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	Q = (ax - 48) & 255
	if 9 < uint32(Q) {
		k = p
		goto d
	}
	j = j*10 + Q
	t = t + 1
	goto Q
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if R == 0 {
		goto S
	}
	D = R
T:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(E+(aB|D)<<2)))
	if S == -1 {
		goto n
	}
	F = S + E
	T = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if T == d {
		H = F
		goto o
	}
	u = F
	v = T
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(v == 0)|base.B2i32(aC != D) != 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != aD {
		goto p
	}
	m.StepsLeft = b - 1
	aE = Fn10583(m, v+16, d+16, U)
	a = m.M
	b = m.StepsLeft
	if aE == 0 {
		H = u
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if V == -1 {
		goto n
	}
	G = V + E
	W = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if W != d {
		u = G
		v = W
		goto U
	}
	H = G
o:
	X = H
V:
	h = X
	goto l
O:
	if z != 45 {
		goto g
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((au-58)&255) < 246 {
		goto g
	}
	goto P
W:
	if k == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = ay
	goto m
d:
	goto W
R:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw == 45 {
		goto X
	}
	if j < 0 {
		k = p
		goto d
	}
Y:
	k = 1
	goto d
X:
	if j-1 < 0 {
		k = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - j
	goto Y
S:
	m.StepsLeft = b - 1
	az = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aA
	goto T
n:
	X = 0
	goto V
Z:
	h = I
	goto l
j:
	goto Z
i:
	I = 0
	goto j
K:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aG) <= uint32(q) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = aH + q<<4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aI != 0 {
		I = Z
		goto j
	}
	goto i
M:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aL == 0 {
		I = w
		goto j
	}
	goto N
c:
	m.StepsLeft = b
	return 0
A:
	J = 0
	if h == J {
		l = J
		goto k
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(ae) < 2 {
		l = J
		goto k
	}
	if ae != 10 {
		l = 1
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	l = base.B2i32(aS != 1)
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af != 18 {
		goto aa
	}
	if l != 0 {
		goto ab
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aU != 1 {
		c = ah
		goto a
	}
	x = ah
	goto f
ac:
	if l == 0 {
		goto ad
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if aV == 1 {
		x = ai
		goto f
	}
	c = ai
	goto a
aa:
	if af == 34 {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto ae
	}
	ag = 2
af:
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = ag
	c = l1 + 28
	goto a
ae:
	ag = 3
	goto af
ab:
	c = l1 + 56
	goto a
ad:
	c = l1 + 56
	goto a
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	e = a9 + 8
	goto B
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	g = base.B2i32(a8 != 0)
	goto b
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if a4 == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	a5 = Fn4686(m, e)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	g = a5
	goto b
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	g = base.B2i32(a1 != 0)
	goto b
E:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if 1 < uint32(ak) {
		goto e
	}
	K = 0
	if ak == K {
		g = K
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if aZ == 48 {
		g = K
		goto b
	}
	goto e
D:
	L = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(L, L) != 0 {
		goto ag
	}
	ap = L
ah:
	if base.F64_ne(ap, float64(0)) != 0 {
		goto e
	}
	goto J
C:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(aX != 0)
	goto b
ag:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	bm = *(*float64)(unsafe.Add(a, uint32(e)))
	ap = bm
	goto ah
r:
	m.StepsLeft = b - 1
	bb = Fn3967(m, r, y, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	n = bb
	goto h
ai:
	if n == 0 {
		goto aj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if bj != 1 {
		c = ao
		goto a
	}
	x = ao
	goto f
u:
	if al == 34 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto ak
	}
	am = 2
al:
	*(*int32)(unsafe.Add(a, uint32(l0+bh)+8)) = am
	c = l1 + 28
	goto a
ak:
	am = 3
	goto al
v:
	c = l1 + 56
	goto a
aj:
	c = l1 + 56
	goto a
}
func Fn4004(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aF, B, T, U, aG, c, V, W, X, aH, e, o, aI, i, aJ int32
	var Y, aK, aL, C, aM, Z, D, aN, l, p, aO, aP, d, E, F, aQ int32
	var aa, G, ab, aR, j, aS, aT, aU, aV, aW, aX, q, aY, aZ, ac, a0 int32
	var ad, ae, a1, af, a2, f, a3, r, a4, ag, ah, H, I, ai, aj, a5 int32
	var a6, ak, s, al, t, am, u, a7, a8, an, a9, ao, ap, ba, aq, bb int32
	var g, bc, v, bd, ar, as, J, K, at, au, be, bf, av, w, aw, x int32
	var ax, L, n, bg, bh, bi, bj, k, N, bk, bl, O, bm, bn, bo, P int32
	var h, bp, y, bq, ay, az, Q, R, aA, aB, br, bs, aC, z, aD, A int32
	var aE, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG int64
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + aF
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if T == 12 {
		goto r
	}
	c = B
	V = T
s:
	W = *(*int32)(unsafe.Add(a, uint32(S)+28))
	X = V & 255
	if X == 10 {
		goto t
	}
	e = c
u:
	o = W - 12
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if int32(uint32(aI)>>(uint(X)%32))&1 != 0 {
		goto a
	}
	if e == c {
		goto v
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if aJ&16 != 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if Y == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y - 1
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = 0
	if Z&65280 == D {
		l = c
		p = D
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	l = c
	p = D
e:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if int32(uint32(aO)>>(uint(aP)%32))&1 == 0 {
		d = l
		E = p
		goto l
	}
a:
	m.StepsLeft = b
	return l1 + 28
r:
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	c = U
	V = aG
	goto s
t:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	e = aH + 8
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if F&29360128 == 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ != 8 {
		goto c
	}
	aa = W - 16
	if F&4194304 != 0 {
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if a7&32 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aq = Fn3216(m, u, 388)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if aq == 0 {
		goto c
	}
	g = aq
m:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if v == g {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bd&1 != 0 {
		goto A
	}
	av = v
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = base.B2i32(w == g)
	if w == g {
		x = aw
		goto f
	}
	if w != 0 {
		av = w
		goto B
	}
	x = aw
f:
	ax = x
C:
	if ax != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L&4096 != 0 {
		goto D
	}
E:
	if L&32768 == 0 {
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bi != 8 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, _consts[5]))
	k = bj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bk == 8 {
		goto G
	}
	if N != 0 {
		P = N
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != 0 {
		goto H
	}
I:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bo
	goto F
v:
	d = e
	E = 0
	goto l
w:
	l = e
	p = i
	goto e
x:
	bG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(c))) = bG
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		l = c
		p = 0
		goto e
	}
b:
	m.StepsLeft = b
	return 0
h:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3242(m, bD, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bF
J:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	m.StepsLeft = b - 1
	bB = Fn3241(m, G, bA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB == 0 {
		goto h
	}
	goto a
y:
	G = *(*int32)(unsafe.Add(a, uint32(aa)))
	if F&524288 != 0 {
		goto J
	}
	ab = G + 4
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	j = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab+aR<<3) <= uint32(j) {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if aS&8 != 0 {
		goto L
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aY&32 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	af = Fn3216(m, q, 388)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if af == 0 {
		goto i
	}
	f = af
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if r == f {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a4&1 != 0 {
		goto N
	}
	ak = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(s == f)
	if s == f {
		t = al
		goto j
	}
	if s != 0 {
		ak = s
		goto O
	}
	t = al
j:
	am = t
P:
	if am != 0 {
		goto a
	}
i:
	j = j + 8
	goto K
L:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	m.StepsLeft = b - 1
	aW = Fn3241(m, aT, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW == 0 {
		goto i
	}
	goto a
M:
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(int32(uint32(ac-1)>>2)) < uint32(aZ) {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	ae = Fn3209(m, q, 0, 128)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if ae != 0 {
		f = ae
		goto o
	}
	goto i
Q:
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(a0+ac)))
	if ad != 0 {
		f = ad
		goto o
	}
	goto R
N:
	ag = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if ag == 0 {
		goto S
	}
	ah = ag + 1
	H = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ah - 1
	ai = 0
	aj = base.B2i32(I != ai)
	if I == ai {
		t = aj
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+288))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+H)))
	if a6 != f {
		ah = I
		H = H + 4
		goto T
	}
	t = aj
	goto j
S:
	am = 0
	goto P
z:
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(int32(uint32(an-1)>>2)) < uint32(a8) {
		goto U
	}
V:
	m.StepsLeft = b - 1
	ap = Fn3209(m, u, 0, 128)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if ap != 0 {
		g = ap
		goto m
	}
	goto c
U:
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(a9+an)))
	if ao != 0 {
		g = ao
		goto m
	}
	goto V
A:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if ar == 0 {
		goto W
	}
	as = ar + 1
	J = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = as - 1
	at = 0
	au = base.B2i32(K != at)
	if K == at {
		x = au
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+288))
	bf = *(*int32)(unsafe.Add(a, uint32(be+J)))
	if bf != g {
		as = K
		J = J + 4
		goto X
	}
	x = au
	goto f
W:
	ax = 0
	goto C
D:
	n = 0
	m.StepsLeft = b - 1
	bg = Fn769(m, d, n, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto a
	}
	goto E
d:
	if E != 0 {
		goto Y
	}
p:
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	m.StepsLeft = b - 1
	bx = Fn3229(m, L, d, int32(uint32(bw)>>31), 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if bx != 0 {
		goto a
	}
	goto h
q:
	if h == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if y == h {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bq&1 != 0 {
		goto Z
	}
	aC = y
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = base.B2i32(z == h)
	if z == h {
		A = aD
		goto k
	}
	if z != 0 {
		aC = z
		goto aa
	}
	A = aD
k:
	aE = A
ab:
	if aE != 0 {
		goto a
	}
	goto d
n:
	h = 0
	goto q
ac:
	h = P
	goto q
g:
	goto ac
G:
	bl = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = bl
	goto g
H:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bm != 1 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if bn != 0 {
		P = 0
		goto g
	}
	goto I
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if ay == 0 {
		goto ad
	}
	az = ay + 1
	Q = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = az - 1
	aA = 0
	aB = base.B2i32(R != aA)
	if R == aA {
		A = aB
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)+288))
	bs = *(*int32)(unsafe.Add(a, uint32(br+Q)))
	if bs != h {
		az = R
		Q = Q + 4
		goto ae
	}
	A = aB
	goto k
ad:
	aE = 0
	goto ab
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bt != 0 {
		goto h
	}
	goto p
	goto p
}
func Fn4006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, S, T, aD, d, U, aE, e, l, aF, aG, aH, aI, aJ, i, aK int32
	var V, aL, aM, A, aN, W, B, aO, C, D, X, aP, aQ, c, o, E int32
	var aR, Y, F, Z, aS, j, aT, aU, aV, aW, aX, aY, p, aZ, a0, aa int32
	var a1, ab, ac, a2, ad, a3, f, a4, q, a5, ae, af, G, H, ag, ah int32
	var a6, a7, ai, r, aj, s, ak, t, a8, a9, al, ba, am, an, bb, ao int32
	var bc, g, bd, u, be, ap, aq, I, J, ar, as, bf, bg, at, v, au int32
	var w, av, K, n, bh, bi, bj, bk, k, L, bl, bm, N, bn, bo, bp int32
	var O, h, bq, x, br, aw, ax, P, Q, ay, az, bs, bt, aA, y, aB int32
	var z, aC, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH int64
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + aD
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U == 10 {
		goto s
	}
	e = d
t:
	l = T - 12
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if int32(uint32(aF)>>(uint(U)%32))&1 != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aG == 0 {
		goto u
	}
	if d == e {
		c = e
		o = R
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(S)+5)))
	if aK&16 == 0 {
		goto v
	}
	D = e
	X = i
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if int32(uint32(aP)>>(uint(aQ)%32))&1 == 0 {
		c = D
		o = X
		goto e
	}
a:
	m.StepsLeft = b
	return l1 + 28
s:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aE + 8
	goto t
l:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bG
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E&29360128 == 0 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aR != 8 {
		goto c
	}
	Y = T - 16
	if E&4194304 != 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(Y)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a8&32 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	ao = Fn3216(m, t, 388)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if ao == 0 {
		goto c
	}
	g = ao
m:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if u == g {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if be&1 != 0 {
		goto z
	}
	at = u
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(v == g)
	if v == g {
		w = au
		goto f
	}
	if v != 0 {
		at = v
		goto A
	}
	w = au
f:
	av = w
B:
	if av != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if K&4096 != 0 {
		goto C
	}
D:
	if K&32768 == 0 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bj != 8 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	k = bk
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bl == 8 {
		goto F
	}
	if L != 0 {
		O = L
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N != 0 {
		goto G
	}
H:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+32))
	k = bp
	goto E
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	if aI != 0 {
		goto l
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aJ&2 == 0 {
		goto I
	}
	goto a
b:
	m.StepsLeft = b
	return 0
I:
	c = 12715888
	o = R
	goto e
v:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if V == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V - 1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	B = 0
	if W&65280 == B {
		C = B
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
	C = B
o:
	D = d
	X = C
	goto w
J:
	bH = *(*int64)(unsafe.Add(a, uint32(i)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(d))) = bH
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	C = 0
	goto o
h:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3242(m, bE, c)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	goto l
K:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	m.StepsLeft = b - 1
	bC = Fn3241(m, F, bB)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC == 0 {
		goto h
	}
	goto a
x:
	F = *(*int32)(unsafe.Add(a, uint32(Y)))
	if E&524288 != 0 {
		goto K
	}
	Z = F + 4
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	j = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z+aS<<3) <= uint32(j) {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	if aT&8 != 0 {
		goto M
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if aZ&32 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	ad = Fn3216(m, p, 388)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if ad == 0 {
		goto i
	}
	f = ad
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if q == f {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a5&1 != 0 {
		goto O
	}
	ai = q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(r == f)
	if r == f {
		s = aj
		goto j
	}
	if r != 0 {
		ai = r
		goto P
	}
	s = aj
j:
	ak = s
Q:
	if ak != 0 {
		goto a
	}
i:
	j = j + 8
	goto L
M:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	m.StepsLeft = b - 1
	aX = Fn3241(m, aU, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX == 0 {
		goto i
	}
	goto a
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(aa-1)>>2)) < uint32(a0) {
		goto R
	}
S:
	m.StepsLeft = b - 1
	ac = Fn3209(m, p, 0, 128)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if ac != 0 {
		f = ac
		goto p
	}
	goto i
R:
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(a1+aa)))
	if ab != 0 {
		f = ab
		goto p
	}
	goto S
O:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ae == 0 {
		goto T
	}
	af = ae + 1
	G = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = af - 1
	ag = 0
	ah = base.B2i32(H != ag)
	if H == ag {
		s = ah
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+288))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+G)))
	if a7 != f {
		af = H
		G = G + 4
		goto U
	}
	s = ah
	goto j
T:
	ak = 0
	goto Q
y:
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(al-1)>>2)) < uint32(a9) {
		goto V
	}
W:
	m.StepsLeft = b - 1
	an = Fn3209(m, t, 0, 128)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if an != 0 {
		g = an
		goto m
	}
	goto c
V:
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(ba+al)))
	if am != 0 {
		g = am
		goto m
	}
	goto W
z:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if ap == 0 {
		goto X
	}
	aq = ap + 1
	I = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = aq - 1
	ar = 0
	as = base.B2i32(J != ar)
	if J == ar {
		w = as
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)+288))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+I)))
	if bg != g {
		aq = J
		I = I + 4
		goto Y
	}
	w = as
	goto f
X:
	av = 0
	goto B
C:
	n = 0
	m.StepsLeft = b - 1
	bh = Fn769(m, c, n, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		goto a
	}
	goto D
d:
	if o != 0 {
		goto Z
	}
q:
	bv = *(*int32)(unsafe.Add(a, _consts[5]))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m.StepsLeft = b - 1
	by = Fn3229(m, K, c, int32(uint32(bx)>>31), 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by != 0 {
		goto a
	}
	goto h
r:
	if h == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if x == h {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if br&1 != 0 {
		goto aa
	}
	aA = x
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = base.B2i32(y == h)
	if y == h {
		z = aB
		goto k
	}
	if y != 0 {
		aA = y
		goto ab
	}
	z = aB
k:
	aC = z
ac:
	if aC != 0 {
		goto a
	}
	goto d
n:
	h = 0
	goto r
ad:
	h = O
	goto r
g:
	goto ad
F:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = bm
	goto g
G:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bn != 1 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bo != 0 {
		O = 0
		goto g
	}
	goto H
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aw == 0 {
		goto ae
	}
	ax = aw + 1
	P = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = ax - 1
	ay = 0
	az = base.B2i32(Q != ay)
	if Q == ay {
		z = az
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)+288))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+P)))
	if bt != h {
		ax = Q
		P = P + 4
		goto af
	}
	z = az
	goto k
ae:
	aC = 0
	goto ac
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if bu != 0 {
		goto h
	}
	goto q
	goto q
}
func Fn4132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, h, f, p, q, K, L, r, N, s, O, P, Q, d, R, S int32
	var c, i, t, T, U, V, u, W, X, Y, Z, aa, ab, v, ac, g int32
	var w, x, y, j, ad, ae, af, k, z, ag, ah, ai, aj, ak, l, al int32
	var am, n, A, an, B, e, ao, C, D, ap, aq, ar, as, E, at, F int32
	var au, av, aw, G, ax, ay, az, aA, aB, H, aC, aD, aE, aF, aG, aH int32
	var I, aI, aJ, aK, aL, o int32
	var aM int64
	J = m.G0
	h = J - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if K == 0 {
		goto i
	}
	r = q
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if N&2 != 0 {
		goto k
	}
	d = r
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch R - 7 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	case 3:
		goto o
	}
p:
	H = 0
	m.StepsLeft = b - 1
	Fn4470(m, H, 8450502, H)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aD&6 == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = aL
d:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
i:
	m.StepsLeft = b - 1
	Fn3270(m, p, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 12715888
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	s = 0
	m.StepsLeft = b - 1
	Fn4470(m, s, 8465011, s)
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
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = 1
	goto d
m:
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = aG
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = aM
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aH != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	goto c
u:
	m.StepsLeft = b - 1
	Fn203(m, f, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
n:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if t == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[87]))
	if T == i {
		goto v
	}
	B = 0
	m.StepsLeft = b - 1
	e = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, i, d, B)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C != 0 {
		goto w
	}
	D = e
x:
	if D == 0 {
		goto y
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = E
	at = *(*int32)(unsafe.Add(a, uint32(e)+64))
	F = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if F == E {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	if av == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	G = aw - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G == 0 {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	d = S + 8
	goto l
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if V == 0 {
		goto A
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if aa == 0 {
		goto B
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	al = *(*int32)(unsafe.Add(a, uint32(c)+92))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + am
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
g:
	o = l1 + 28
	goto d
A:
	u = 0
	m.StepsLeft = b - 1
	Fn4470(m, u, 8535527, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y&6 == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
B:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ab == 0 {
		k = c
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if v == 0 {
		goto C
	}
	j = v
D:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if ad != 0 {
		k = j
		goto h
	}
	m.StepsLeft = b - 1
	ae = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = ae
h:
	if k != f {
		goto u
	}
	z = 0
	m.StepsLeft = b - 1
	Fn4470(m, z, 8483678, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
C:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+128))
	g = ac
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if w != 0 {
		g = w
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if x != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	j = g
	goto D
F:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = y
	goto G
w:
	D = B
	goto x
y:
	if C == 0 {
		goto H
	}
I:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8464685, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = e
	goto c
z:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
s:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI + 1
	goto t
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+8)) = 1
	goto r
}
func Fn4158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, e, ab, ac, w, x, y, z, ad, ae, o, af, ag, ah, ai, aj int32
	var d, A, B, ak, al, am, f, an, C, ao, D, E, ap, aq, i, p int32
	var F, ar, G, q, H, j, k, as, I, at, au, J, r, K, s, t int32
	var c, av, L, N, aw, ax, ay, O, P, Q, R, S, az, aA, aB, aC int32
	var T, aD, aE, aF, aG, u, U, V, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var v, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, W int32
	var h, l, a3, a4, n, X, Y, Z, a5, a6, a7, a8, a9, ba, bb, bc int32
	var g int32
	aa = m.G0
	e = aa - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = ab + ac
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x != 0 {
		h = x
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y == 0 {
		goto k
	}
	d = y
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B != 6 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if an&1 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if C == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ao+C)))
	if D != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	ap = Fn711(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = ap
f:
	p = *(*int32)(unsafe.Add(a, uint32(i)+16))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(p+(F|ar)<<2)))
	if G == -1 {
		goto g
	}
	q = G + p
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if H == f {
		s = q
		goto h
	}
	j = q
	k = H
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(as != F) != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I != at {
		goto i
	}
	m.StepsLeft = b - 1
	au = Fn10583(m, k+16, f+16, I)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		s = j
		goto h
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if J == -1 {
		goto g
	}
	r = J + p
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if K != f {
		j = r
		k = K
		goto p
	}
	s = r
h:
	t = s
q:
	if t == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N&1 != 0 {
		goto s
	}
	if N&4 != 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ay = Fn4420(m, ax, L)
	a = m.M
	b = m.StepsLeft
	O = ay
u:
	P = O
v:
	if P == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if T&2 != 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = u & 2048
	V = 0
	if base.B2i32(U == V)|u&16 == V {
		goto y
	}
	v = T
z:
	if v&268435456 == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(aP == 0)|v&4096 != 0 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aQ != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aR = Fn714(m, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != -1 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aU
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619709, e)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bc
	goto b
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a7)+8)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a8
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + a4
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if X&65280 == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Y&15 != 8 {
		goto B
	}
	Z = 0
C:
	if Z == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4651(m, n)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
j:
	g = l1 + 28
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	o = Fn3219(m, ad, ae, 512)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if o == 0 {
		goto E
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(ai+aj))) = o
	d = o
	goto l
a:
	m.StepsLeft = b
	return 0
E:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ah
	goto b
m:
	m.StepsLeft = b - 1
	Fn3235(m, B)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = am
	goto b
e:
	i = d + 132
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		i = E
		goto f
	}
	goto o
g:
	t = 0
	goto q
s:
	O = 1
	goto u
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	P = base.B2i32(aw == L)
	goto v
w:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q&4 != 0 {
		goto F
	}
	R = 8581714
G:
	if Q&1 != 0 {
		goto H
	}
	S = R
I:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619575, e+32)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aC
	goto b
F:
	R = 8540116
	goto G
H:
	S = 8606182
	goto I
x:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aD
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8394230, e+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aF)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aG
	goto b
y:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == 2 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn3250(m, c, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL == 2 {
		goto L
	}
M:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	if aN != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = aO
	goto z
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u | 16
	goto K
L:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aM & -17
	goto M
c:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV != 11 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aX = Fn713(m, c, f, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 0
		a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = a0
		goto b
	}
N:
	if U != 0 {
		h = c
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = a1 + a2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	h = c
	goto d
B:
	Z = Y & 128
	goto C
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
	goto j
}
func Fn4162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, X, d, Y, Z, aa, ab, ac, v, ad, ae, w, x, af, ag int32
	var ah, f, ai, y, aj, z, A, ak, al, i, o, B, am, C, p, D int32
	var j, k, an, E, ao, ap, F, q, G, r, s, c, aq, H, I, ar int32
	var as, at, J, K, L, N, O, au, av, aw, ax, P, ay, az, aA, aB int32
	var t, Q, R, aC, aD, aE, aF, aG, aH, aI, aJ, u, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, S, h, l, aY, aZ, n int32
	var T, U, V, a0, a1, a2, a3, a4, a5, a6, a7, g int32
	W = m.G0
	e = W - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	d = Fn3216(m, 0, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = ab + ac
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == ad {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 6 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ai&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if y == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(aj+y)))
	if z != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	ak = Fn711(m, d)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = ak
f:
	o = *(*int32)(unsafe.Add(a, uint32(i)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(B|am)<<2)))
	if C == -1 {
		goto g
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == f {
		r = p
		goto h
	}
	j = p
	k = D
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(an != B) != 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E != ao {
		goto i
	}
	m.StepsLeft = b - 1
	ap = Fn10583(m, k+16, f+16, E)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		r = j
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == -1 {
		goto g
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != f {
		j = q
		k = G
		goto p
	}
	r = q
h:
	s = r
q:
	if s == 0 {
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I&1 != 0 {
		goto s
	}
	if I&4 != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	at = Fn4420(m, as, H)
	a = m.M
	b = m.StepsLeft
	J = at
u:
	K = J
v:
	if K == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P&2 != 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = t & 2048
	R = 0
	if base.B2i32(Q == R)|t&16 == R {
		goto y
	}
	u = P
z:
	if u&268435456 == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if base.B2i32(aK == 0)|u&4096 != 0 {
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aL != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	aM = Fn714(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != -1 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+8)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aP
b:
	m.G0 = e + 48
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aa
	goto b
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619709, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a6)+8)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a7
	goto b
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = a3
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + aZ
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if T&65280 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&15 != 8 {
		goto B
	}
	V = 0
C:
	if V == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn4651(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
j:
	g = l1 + 28
	goto b
l:
	ae = *(*int32)(unsafe.Add(a, uint32(v+4)))
	h = ae
	goto d
m:
	m.StepsLeft = b - 1
	Fn3235(m, x)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ah
	goto b
e:
	i = d + 132
	goto f
n:
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A != 0 {
		i = A
		goto f
	}
	goto o
g:
	s = 0
	goto q
s:
	J = 1
	goto u
t:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = base.B2i32(ar == H)
	goto v
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L&4 != 0 {
		goto E
	}
	N = 8581714
F:
	if L&1 != 0 {
		goto G
	}
	O = N
H:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = O
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8619575, e+32)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ax
	goto b
E:
	N = 8540116
	goto F
G:
	O = 8606182
	goto H
x:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ay
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8394230, e+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aB
	goto b
y:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if aD == 2 {
		goto I
	}
J:
	m.StepsLeft = b - 1
	Fn3250(m, c, f)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 2 {
		goto K
	}
L:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	if aI != 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = aJ
	goto z
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t | 16
	goto J
K:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH & -17
	goto L
c:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aQ != 11 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	aS = Fn713(m, c, f, aR)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aU)+8)) = 0
		aV = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = aV
		goto b
	}
M:
	if Q != 0 {
		h = c
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = aW + aX
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	h = c
	goto d
B:
	V = U & 128
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 + 1
	goto j
}
func Fn4225(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, aO, e, W, A, d, B, X, aP, aQ, aR, aS, Y, aT, Z, aa int32
	var ab, l, C, aU, D, c, E, F, G, ac, aV, i, aW, aX, aY, aZ int32
	var a0, a1, n, a2, a3, ad, a4, ae, af, a5, ag, a6, f, a7, o, a8 int32
	var ah, ai, H, I, aj, ak, a9, ba, al, p, am, q, an, r, bb, bc int32
	var ao, bd, ap, aq, be, ar, bf, g, bg, s, bh, as, at, J, K, au int32
	var av, bi, bj, aw, t, ax, u, ay, L, v, bk, bl, bm, bn, j, N int32
	var bo, bp, O, bq, br, bs, P, h, bt, w, bu, az, aA, Q, R, aB int32
	var aC, bv, bw, aD, x, aE, y, aF, bx, S, by, aG, aH, bz, T, bA int32
	var bB, bC, bD, bE, bF, k, bG, aI, aJ, bH, aK, U, bI, bJ, bK, bL int32
	var aL, z, bM, aM, bN, aN, bO, bP int32
	var bQ int64
	V = 0
	aO = m.G0
	e = aO - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6|base.B2i32(A == 8) == V {
		goto s
	}
	d = l0 + W
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B == X&255 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[88]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ+aS*24)))
	aT = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	Z = int32(uint32(X) >> 16)
	aa = aT + Z*20
	ab = aa - 12
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	if B == 10 {
		goto t
	}
	D = B
	c = d
	E = V
u:
	if int32(uint32(l)>>(uint(D)%32))&1 != 0 {
		goto a
	}
	F = aa - 16
	if base.B2i32(l&29360128 == 0)|base.B2i32(D&255 != 8) != 0 {
		goto c
	}
	if l&4194304 != 0 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bb&32 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	ar = Fn3216(m, r, 388)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ar == 0 {
		goto c
	}
	g = ar
m:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if s == g {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bh&1 != 0 {
		goto x
	}
	aw = s
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ax = base.B2i32(t == g)
	if t == g {
		u = ax
		goto e
	}
	if t != 0 {
		aw = t
		goto y
	}
	u = ax
e:
	ay = u
z:
	if ay != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(ab)))
	if L&4096 != 0 {
		goto A
	}
B:
	if L&32768 == 0 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bm != 8 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	j = bn
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if bo == 8 {
		goto D
	}
	if N != 0 {
		P = N
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if O != 0 {
		goto E
	}
F:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+32))
	j = bs
	goto C
a:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return bP + 28
s:
	if A != 1 {
		d = 0
		goto l
	}
	d = W
	goto l
t:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	D = aU
	c = C + 8
	E = C
	goto u
g:
	bQ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bQ
	m.StepsLeft = b - 1
	k = Fn4765(m, e+8)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aI == 10 {
		goto G
	}
	aK = d
	U = aI
H:
	switch U {
	case 0:
		aL = 8510066
		goto o
	default:
	case 2:
		goto I
	case 3:
		goto J
	case 8:
		goto K
	}
	m.StepsLeft = b - 1
	bL = Fn667(m, U)
	a = m.M
	b = m.StepsLeft
	z = bL
h:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	m.StepsLeft = b - 1
	Fn683(m, Y, Z, 8499493, e)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aM&64 != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = bN - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto a
	}
	if aM&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	goto a
M:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	m.StepsLeft = b - 1
	bE = Fn3241(m, G, bD)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		goto a
	}
	goto g
v:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if l&524288 != 0 {
		goto M
	}
	ac = G + 4
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	i = ac
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ac+aV<<3) <= uint32(i) {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if aW&8 != 0 {
		goto O
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if a2&32 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	ag = Fn3216(m, n, 388)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if ag == 0 {
		goto i
	}
	f = ag
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if o == f {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a8&1 != 0 {
		goto Q
	}
	al = o
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(p == f)
	if p == f {
		q = am
		goto j
	}
	if p != 0 {
		al = p
		goto R
	}
	q = am
j:
	an = q
S:
	if an != 0 {
		goto a
	}
i:
	i = i + 8
	goto N
O:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	m.StepsLeft = b - 1
	a0 = Fn3241(m, aX, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 0 {
		goto i
	}
	goto a
b:
	m.StepsLeft = b
	return 0
P:
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(int32(uint32(ad-1)>>2)) < uint32(a3) {
		goto T
	}
U:
	m.StepsLeft = b - 1
	af = Fn3209(m, n, 0, 128)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if af != 0 {
		f = af
		goto p
	}
	goto i
T:
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(a4+ad)))
	if ae != 0 {
		f = ae
		goto p
	}
	goto U
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if ah == 0 {
		goto V
	}
	ai = ah + 1
	H = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ai - 1
	aj = 0
	ak = base.B2i32(I != aj)
	if I == aj {
		q = ak
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+288))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+H)))
	if ba != f {
		ai = I
		H = H + 4
		goto W
	}
	q = ak
	goto j
V:
	an = 0
	goto S
w:
	bc = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(int32(uint32(ao-1)>>2)) < uint32(bc) {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	aq = Fn3209(m, r, 0, 128)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if aq != 0 {
		g = aq
		goto m
	}
	goto c
X:
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(bd+ao)))
	if ap != 0 {
		g = ap
		goto m
	}
	goto Y
x:
	as = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if as == 0 {
		goto Z
	}
	at = as + 1
	J = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = at - 1
	au = 0
	av = base.B2i32(K != au)
	if K == au {
		u = av
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)+288))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+J)))
	if bj != g {
		at = K
		J = J + 4
		goto aa
	}
	u = av
	goto e
Z:
	ay = 0
	goto z
A:
	v = 0
	m.StepsLeft = b - 1
	bk = Fn769(m, c, v, 2, v, v, v)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto a
	}
	goto B
d:
	if E != 0 {
		goto ab
	}
ac:
	S = 0
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = *(*int32)(unsafe.Add(a, uint32(by)+32))
	if aG == S {
		T = S
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if aH == 0 {
		T = S
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	T = int32(uint32(bz) >> 31)
q:
	m.StepsLeft = b - 1
	bA = Fn3229(m, L, c, T, 1)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA == 0 {
		goto g
	}
	goto a
r:
	if h == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if w == h {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bu&1 != 0 {
		goto ad
	}
	aD = w
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = base.B2i32(x == h)
	if x == h {
		y = aE
		goto k
	}
	if x != 0 {
		aD = x
		goto ae
	}
	y = aE
k:
	aF = y
af:
	if aF != 0 {
		goto a
	}
	goto d
n:
	h = 0
	goto r
ag:
	h = P
	goto r
f:
	goto ag
D:
	bp = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = bp
	goto f
E:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bq != 1 {
		goto n
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if br != 0 {
		P = 0
		goto f
	}
	goto F
ad:
	az = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if az == 0 {
		goto ah
	}
	aA = az + 1
	Q = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = aA - 1
	aB = 0
	aC = base.B2i32(R != aB)
	if R == aB {
		y = aC
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)+288))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+Q)))
	if bw != h {
		aA = R
		Q = Q + 4
		goto ai
	}
	y = aC
	goto k
ah:
	aF = 0
	goto af
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bx != 0 {
		goto g
	}
	goto ac
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	aK = aJ + 8
	U = bH
	goto H
o:
	z = aL
	goto h
J:
	aL = 8535465
	goto o
I:
	z = 8542427
	goto h
K:
	bI = *(*int32)(unsafe.Add(a, uint32(aK)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	z = bK + 16
	goto h
L:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn4364(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, C, D, E, o, q, d, aq, g, ar, F, as, G, at, H int32
	var au, I, J, av, K, aw, ax, j, L, r, ay, N, az, O, P, aA int32
	var aB, aC, aD, aE, Q, aF, s, aG, aH, aI, R, aJ, h, aK, aL, aM int32
	var aN, S, t, T, u, v, U, aO, aP, aQ, aR, V, aS, aT, aU, w int32
	var W, aV, aW, i, x, X, e, aX, Y, aY, aZ, k, Z, y, a0, aa int32
	var a1, ab, ac, f, ad, ae, a2, l, a3, a4, a5, a6, a7, a8, a9, ba int32
	var af, bb, ag, bc, bd, be, bf, bg, bh, ah, ai, aj, bi, p, z, bj int32
	var bk, ak, bl, al, bm, n, bn, am, an, bo, A, B, bp, ao, bq int32
	var br, bs, bt, bu int64
	_ = bg
	ap = m.G0
	c = ap - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+196))
	E = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if E != 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if base.B2i32(h == 0)|D != 0 {
		t = h
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aK != 10388308 {
		T = h
		goto g
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aL&64 != 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = aN
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = S
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if D == 0 {
		goto h
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+18)))
	if bi&32 == ai {
		goto i
	}
	p = l0 + 40
	z = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	if uint32(bj) <= uint32(z) {
		goto i
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bk == 0 {
		goto q
	}
	ak = p + 4
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bl | 2
q:
	p = p + 16
	z = z + 1
	goto p
g:
	u = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	m.StepsLeft = b - 1
	Fn4524(m, v, aQ+u, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	w = 32
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aS | aU&w
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(W)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+16))
	i = aW
	x = aV * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if X == 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aX = *(*int32)(unsafe.Add(a, uint32(i+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if X == 12 {
		goto u
	}
	bt = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aY == 0 {
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if base.B2i32(aZ != 10)|base.B2i32(Z != 1) == 0 {
		goto v
	}
	ab = Z
	ac = k
w:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bg = Fn4550(m, f, aX, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
j:
	ah = 24
	i = i + ah
	x = x - ah
	goto t
f:
	if t == 0 {
		goto c
	}
	T = t
	goto g
m:
	o = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = l0 + o
	d = q + 32
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q+41))))
	if aq == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ar - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F == 0 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == 26 {
		goto A
	}
	I = g
	J = G
B:
	if J&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, I)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	K = o + (l1 + 32)
	br = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bs
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aw == 0 {
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(ax != 10)|base.B2i32(L != 1) == 0 {
		goto C
	}
	O = L
	P = j
D:
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
k:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q+40))))
	if aA != 10 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if aC == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+184))
	Q = *(*int32)(unsafe.Add(a, uint32(aE+(d-l0-32)>>2)))
	if Q != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aF = Fn4370(m, l0, d)
	a = m.M
	b = m.StepsLeft
	s = aF
F:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if aG&33554431 == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3271(m, aH+24, s)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	R = o + 16
	if E<<4 != R {
		o = R
		goto y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = aJ
	goto f
z:
	m.StepsLeft = b - 1
	Fn4646(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if at&2 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = au
	goto B
C:
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if N&65280 == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	O = az
	P = r
	goto D
E:
	s = Q
	goto F
n:
	S = h
	goto o
r:
	m.StepsLeft = b - 1
	U = Fn4508(m, u)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	m.StepsLeft = b - 1
	Fn4516(m, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + w + (Y - (l1 + w))
	goto d
v:
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if aa&65280 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = a1
	ac = y
	goto w
x:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad + 1
	bu = *(*int64)(unsafe.Add(a, uint32(c)))
	ae = ad * 24
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = ae + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l))) = bu
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a4&64 != 0 {
		goto G
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a5 & -17
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a6&64 == 0 {
		goto H
	}
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a8 == 0 {
		a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		ba = Fn4486(m, e+16, a9)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ba
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = af
	bb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = (af | bb) << 2
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(ag+bc)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(be+ag))) = ae
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bf + 1
	goto j
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
	goto I
J:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(al)+196))
	n = 0
	m.StepsLeft = b - 1
	Fn3205(m, bm, l0, al, n, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(an)+18)))
	if bo&32 == am {
		goto l
	}
	A = l0 + 40
	B = am
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if uint32(bp) <= uint32(B) {
		goto l
	}
	ao = A + 4
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bq & -3
	A = A + 16
	B = B + 1
	goto K
i:
	goto J
l:
	goto h
}
func Fn4434(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, S, e, g, T, U, k, r, s, h, V, W, X, Y, Z, aa int32
	var ab, ac, ad, t, u, ae, af, ag, ah, v, ai, c, d, w, aj, ak int32
	var al, am, an, ao, x, y, ap, aq, z, ar, l, n, A, as, at, B int32
	var C, D, E, F, au, G, av, aw, H, ax, ay, az, aA, I, aB, aC int32
	var o, aD, aE, aF, J, aG, aH, p, K, aI, aJ, L, aK, aL, aM, aN int32
	var N, i, O, aO, aP, P, aQ, aR, aS, aT, Q, R, aU, q, aV, aW int32
	var f int32
	_ = U
	j = 0
	S = m.G0
	e = S - 32
	m.G0 = e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g != T {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		f = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if w != aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741823 < uint32(am) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741823 < uint32(an) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if ao == 0 {
		f = j
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&32 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x | 32
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + z
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + z
	l = 0
	n = j
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if as <= n {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+184))
	B = *(*int32)(unsafe.Add(a, uint32(at+l)))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = d + C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	F = c + C
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if au != 0 {
		goto s
	}
	if E != 0 {
		goto h
	}
g:
	l = l + 4
	n = n + 1
	goto q
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
o:
	U = base.B2i32(g == 8)
	if g == 8 {
		goto t
	}
	k = l1
u:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 8 {
		goto v
	}
	s = l0
w:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, r, e+16, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == -1 {
		goto x
	}
y:
	if g == 8 {
		goto z
	}
	m.StepsLeft = b - 1
	ag = Fn4702(m, l0, e+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	v = ag
A:
	m.StepsLeft = b - 1
	Fn4647(m, e+16)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = v
	goto b
t:
	k = l0
	goto u
v:
	s = l1
	goto w
a:
	m.StepsLeft = b
	return 0
x:
	if h&254 == 4 {
		goto B
	}
	if g == 8 {
		goto C
	}
	t = -1
D:
	f = t
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	goto y
E:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4607182418800017408
	u = 5
	goto i
B:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8456687, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h != 4 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	u = 4
	goto i
C:
	t = 1
	goto D
z:
	m.StepsLeft = b - 1
	ae = Fn4702(m, e+16, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = ae
	goto A
f:
	f = 1
	goto b
j:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV&-1008 != 0 {
		f = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = q
	goto b
k:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = R
	goto b
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aO & -33
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aP - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P == 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aR&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		q = i
		goto j
	}
	R = i
	goto k
h:
	i = 1
	goto d
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + H
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax + H
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(ay) {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if I != 0 {
		o = I
		goto l
	}
	m.StepsLeft = b - 1
	aB = Fn4383(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = aB
l:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(aD) {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J != 0 {
		p = J
		goto m
	}
	m.StepsLeft = b - 1
	aG = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	p = aG
m:
	m.StepsLeft = b - 1
	K = Fn4707(m, o, p)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	L = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL&-1008 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
n:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aN - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		R = K
		goto k
	}
	q = K
	goto j
p:
	y = 0
	m.StepsLeft = b - 1
	Fn4470(m, y, 8648270, y)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
r:
	i = 0
	goto d
J:
	m.StepsLeft = b - 1
	G = Fn4702(m, F, D)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G != 0 {
		i = G
		goto d
	}
	goto g
s:
	if E != 0 {
		goto J
	}
	goto h
G:
	m.StepsLeft = b - 1
	az = Fn4381(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = az
	goto l
H:
	m.StepsLeft = b - 1
	aE = Fn4381(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = aE
	goto m
I:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto n
F:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4519(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var x, aD, aE, O, aF, P, Q, aG, R, aH, aI, aJ, o, y, aK, S int32
	var aL, T, U, aM, V, z, aN, p, d, A, e, aO, aP, f, W, i int32
	var X, Y, n, Z, q, B, aa, ab, aQ, aR, ac, aS, aT, aU, ad, aV int32
	var aW, aX, aY, j, r, C, aZ, D, ae, af, ag, ah, g, k, h, ai int32
	var E, s, l, F, aj, ak, a0, a1, al, a2, a3, a4, am, G, a5, a6 int32
	var a7, t, H, a8, an, a9, ao, ba, bb, bc, c, u, I, bd, J, ap int32
	var aq, ar, as, at, be, bf, bg, au, bh, bi, bj, av, K, L, aw, bk int32
	var bl, bm, v, N, bn, ax, bo, ay, w, az, aA, bp, bq, aB, br, bs int32
	var bt, aC, bu int32
	var bv, bw int64
	x = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aD == x {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = aL << 2
	U = 0 - T
	if U != 0 {
		goto g
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z != aN {
		goto i
	}
	w = x
	az = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = w + V
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	aB = (bp | bq) << 2
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(aB+br)))
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bt+aB))) = w
	aC = az + 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aC) < uint32(bu) {
		w = w + 24
		az = aC
		goto j
	}
a:
	m.StepsLeft = b
	return
f:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aE&8 != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = aF << 2
	Q = O - P
	if Q != 0 {
		goto k
	}
l:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = R
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aH == R {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	aJ = *(*int32)(unsafe.Add(a, _consts[91]))
	o = aJ
	y = aI * 12
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == aK {
		goto n
	}
o:
	S = 12
	o = o + S
	y = y - S
	goto m
k:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, aG+P, int32(255), Q)
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 0
	goto o
g:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, aM+T, int32(255), U)
	goto h
i:
	p = x
	d = 0
	A = z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = p + V
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if aO == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	au = (bf | bg) << 2
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(au+bh)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bj+au))) = p
	av = d + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(av) < uint32(K) {
		p = p + 24
		d = av
		A = K
		goto p
	}
	aw = K
r:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bk == 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[90]))
	bm = *(*int32)(unsafe.Add(a, _consts[91]))
	v = bm
	N = bl * 12
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto t
	}
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	aw = L
	goto r
b:
	goto u
q:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aP == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, _consts[90]))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aY = *(*int32)(unsafe.Add(a, _consts[91]))
	j = aX
	r = aY
	C = aW * 12
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 0 {
		goto x
	}
	g = e
	k = e
	h = d
	ai = A
	E = d
	s = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = E + 1
	if uint32(ai) <= uint32(l) {
		L = h
		goto b
	}
	F = k + 24
	aj = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if aj == 0 {
		k = F
		E = l
		goto c
	}
	bw = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g))) = bw
	ak = *(*int32)(unsafe.Add(a, uint32(k+40)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(k+44)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = a1
	al = (ak | a0) << 2
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(al+a2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a4+al))) = h * 24
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(uint32(am) <= uint32(h))|base.B2i32(uint32(l) < uint32(am)) == 0 {
		goto y
	}
z:
	if uint32(s) <= uint32(l) {
		goto A
	}
	at = s
B:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = g + 24
	k = F
	h = h + 1
	ai = be
	E = l
	s = at
	goto c
v:
	f = e
	W = e
	i = d
	X = A
	Y = d
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = W
	Z = Y
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = Z + 1
	if uint32(X) <= uint32(q) {
		L = i
		goto b
	}
	B = n + 24
	aa = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if aa == 0 {
		n = B
		Z = q
		goto D
	}
	bv = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(f))) = bv
	ab = *(*int32)(unsafe.Add(a, uint32(n+40)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(n+44)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aR
	ac = (ab | aQ) << 2
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(ac+aS)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aU+ac))) = i * 24
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(uint32(ad) <= uint32(i))|base.B2i32(uint32(q) < uint32(ad)) == 0 {
		goto E
	}
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = f + 24
	W = B
	i = i + 1
	X = aV
	Y = q
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	goto F
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if l0 == aZ {
		goto G
	}
	ag = j
H:
	ah = 12
	j = ag
	r = r + ah
	C = C - ah
	goto w
G:
	D = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if uint32(D) < uint32(j) {
		goto I
	}
	ae = j
J:
	if uint32(D) < uint32(d+1) {
		goto K
	}
	af = ae
L:
	ag = af
	goto H
I:
	ae = D
	goto J
K:
	af = j
	goto L
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	goto z
A:
	G = s
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a5 != 0 {
		goto N
	}
O:
	ba = *(*int32)(unsafe.Add(a, _consts[90]))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = *(*int32)(unsafe.Add(a, _consts[91]))
	c = bb
	u = bc
	I = ba * 12
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto Q
	}
	if uint32(c) <= uint32(l) {
		G = c
		goto M
	}
	at = c
	goto B
N:
	a6 = *(*int32)(unsafe.Add(a, _consts[90]))
	a7 = *(*int32)(unsafe.Add(a, _consts[91]))
	t = a7
	H = a6 * 12
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 0 {
		goto O
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a8 != l0 {
		goto d
	}
	an = t + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a9 != G {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = h
d:
	ao = 12
	t = t + ao
	H = H - ao
	goto R
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if l0 == bd {
		goto S
	}
	ar = c
T:
	as = 12
	c = ar
	u = u + as
	I = I - as
	goto P
S:
	J = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if uint32(J) < uint32(c) {
		goto U
	}
	ap = c
V:
	if uint32(J) < uint32(G+1) {
		goto W
	}
	aq = ap
X:
	ar = aq
	goto T
U:
	ap = J
	goto V
W:
	aq = c
	goto X
t:
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn != l0 {
		goto e
	}
	ax = v + 4
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bo != z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
e:
	ay = 12
	v = v + ay
	N = N - ay
	goto s
}
func Fn4561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ak, j, n, d, k, e, F, al, am, an, ao, ap, aq, ar, as int32
	var f, G, i, at, o, H, au, I, p, av, q, J, aw, K, r, ax int32
	var s, L, ay, N, O, az, t, P, aA, u, Q, R, v, c, aB, g int32
	var aC, w, x, y, S, T, U, z, V, A, W, aD, X, aE, Y, aF int32
	var aG, aH, aI, Z, aa, ab, aJ, B, h, aK, aL, ac, ad, aM, aN, aO int32
	var l, C, aP, ae, af, ag, ah, aQ, aR, ai, aS, aT, aj, D int32
	var aU int64
	E = 0
	ak = m.G0
	j = ak - 16
	m.G0 = j
	n = E
	d = 5381
	k = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l1 + n
	F = l2 + k
	if 8 <= uint32(F) {
		goto n
	}
	i = l1 - k
	switch F - 1 {
	case 0:
		goto o
	case 1:
		s = i
		L = d
		goto e
	case 2:
		goto p
	case 3:
		q = i
		J = d
		goto f
	case 4:
		goto q
	case 5:
		o = i
		H = d
		goto g
	case 6:
		goto r
	default:
		t = d
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = 0
	Q = P + (t|aA)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = -1
	v = *(*int32)(unsafe.Add(a, uint32(Q)))
	if v == R {
		D = R
		goto b
	}
	c = v + P
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aB != t|-2147483648 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aC != l2 {
		goto a
	}
	w = 0
	if l2 == w {
		A = w
		goto h
	}
	x = g + 16
	y = l1
	S = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if T == U {
		goto v
	}
	A = T - U
h:
	if A != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W&64 != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	X = aD - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto c
	}
	if W&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aF+(aG|aH)<<2))) = Y
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aI - Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = aa - Z
	aJ = base.I32_div_u_s(v, int32(24))
	if ab != aJ {
		goto d
	}
	B = aa*24 - 40
	h = ab
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	if h == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+B))))
	if aL == 0 {
		B = B - 24
		h = h - 1
		goto z
	}
A:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ac) < uint32(h) {
		goto B
	}
	ad = h
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aM == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[90]))
	aO = *(*int32)(unsafe.Add(a, _consts[91]))
	l = aO
	C = aN * 12
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aP {
		goto E
	}
F:
	ah = 12
	l = l + ah
	C = C - ah
	goto D
n:
	al = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 33
	G = 8
	n = n + G
	d = al + (am+(an+(ao+(ap+(aq+(ar+(as+d*f)*f)*f)*f)*f)*f)*f)*f
	k = k - G
	goto m
j:
	az = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	t = az + N*33
	goto s
e:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	N = ay + L*33
	O = s + 1
	goto j
k:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	L = ax + K*33
	goto e
f:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	K = aw + J*33
	r = q + 1
	goto k
l:
	av = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = p + 1
	J = av + I*33
	goto f
g:
	au = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	I = au + H*33
	p = o + 1
	goto l
r:
	at = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	o = l1 - k + 1
	H = at + d*33
	goto g
o:
	N = d
	O = i
	goto j
p:
	K = d
	r = i
	goto k
q:
	I = d
	p = i
	goto l
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return D
G:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	D = aj
	goto b
a:
	u = c
	Q = c + 12
	goto t
v:
	z = 1
	V = S - z
	if V != 0 {
		x = x + z
		y = y + z
		S = V
		goto u
	}
	A = w
	goto h
w:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	m.StepsLeft = b
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Y
	goto y
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aQ == 0 {
		goto G
	}
	aU = *(*int64)(unsafe.Add(a, uint32(c)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(j))) = aU
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto i
	}
	D = ai
	goto b
B:
	ad = ac
	goto C
E:
	ae = l + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(af) < uint32(h) {
		goto H
	}
	ag = h
I:
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag
	goto F
H:
	ag = af
	goto I
}
func Fn4568(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Y, d, Z, i, aa, ab, g, ac, u, ad, ae, v, w, x, y int32
	var af, n, e, ag, ah, z, A, ai, aj, ak, k, o, al, B, C, D int32
	var E, am, an, ao, ap, j, aq, p, ar, c, as, F, at, G, au, av int32
	var H, I, J, K, q, h, L, aw, N, ax, O, ay, az, aA, aB, P int32
	var Q, R, r, f, aC, aD, S, T, aE, aF, aG, l, s, aH, U, V int32
	var W, X, aI, aJ, aK, aL int32
	var aM, aN int64
	t = 0
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Z&4 != 0 {
		goto h
	}
	j = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aq) <= uint32(j) {
		goto b
	}
	p = j * 24
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = p + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as != 0 {
		goto j
	}
k:
	j = j + 1
	goto i
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	i = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aa) <= uint32(i) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = ab + i<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac != 0 {
		goto m
	}
n:
	i = i + 1
	goto l
m:
	m.StepsLeft = b - 1
	u = m.T0[l1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u&1 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae - v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = w - v
	y = 24
	af = base.I32_div_u_s(i*y, y)
	if x != af {
		goto e
	}
	n = w<<4 - 24
	e = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+n))))
	if ah == 0 {
		n = n - 16
		e = e - 1
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(z) < uint32(e) {
		goto q
	}
	A = e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ai == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[90]))
	ak = *(*int32)(unsafe.Add(a, _consts[91]))
	k = ak
	o = aj * 12
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == al {
		goto t
	}
u:
	E = 12
	k = k + E
	o = o - E
	goto s
d:
	if u&2 != 0 {
		goto b
	}
	goto n
a:
	m.StepsLeft = b
	return
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if am != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto d
q:
	A = z
	goto r
t:
	B = k + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) < uint32(e) {
		goto w
	}
	D = e
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto u
w:
	D = C
	goto x
v:
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
j:
	m.StepsLeft = b - 1
	F = m.T0[l1].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if F&1 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G+(au|av)<<2)))
	if p != H {
		goto y
	}
	q = 0
z:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto A
	}
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ay+(az|aA)<<2))) = O
D:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB - P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = Q - P
	if R != j {
		goto f
	}
	r = Q*24 - 40
	f = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+r))))
	if aD == 0 {
		r = r - 24
		f = f - 1
		goto E
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(S) < uint32(f) {
		goto G
	}
	T = f
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aE == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[90]))
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	l = aG
	s = aF * 12
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aH {
		goto J
	}
K:
	X = 12
	l = l + X
	s = s - X
	goto I
c:
	if F&2 != 0 {
		goto b
	}
	goto k
y:
	I = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + G
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K != p {
		I = K
		goto L
	}
	q = J
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L&64 != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto g
	}
	if L&128 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto B
M:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	goto D
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aI != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
G:
	T = S
	goto H
J:
	U = l + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(V) < uint32(f) {
		goto O
	}
	W = f
P:
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	goto K
O:
	W = V
	goto P
N:
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, Y, d, Z, i, aa, ab, g, ac, u, ad, ae, v, w, x, y int32
	var af, n, e, ag, ah, z, A, ai, aj, ak, k, o, al, B, C, D int32
	var E, am, an, ao, ap, j, aq, p, ar, c, as, F, at, G, au, av int32
	var H, I, J, K, q, h, L, aw, N, ax, O, ay, az, aA, aB, P int32
	var Q, R, r, f, aC, aD, S, T, aE, aF, aG, l, s, aH, U, V int32
	var W, X, aI, aJ, aK, aL int32
	var aM, aN int64
	t = 0
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Z&4 != 0 {
		goto h
	}
	j = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aq) <= uint32(j) {
		goto b
	}
	p = j * 24
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = p + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as != 0 {
		goto j
	}
k:
	j = j + 1
	goto i
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	i = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aa) <= uint32(i) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = ab + i<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ac != 0 {
		goto m
	}
n:
	i = i + 1
	goto l
m:
	m.StepsLeft = b - 1
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u&1 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae - v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = w - v
	y = 24
	af = base.I32_div_u_s(i*y, y)
	if x != af {
		goto e
	}
	n = w<<4 - 24
	e = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+n))))
	if ah == 0 {
		n = n - 16
		e = e - 1
		goto o
	}
p:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(z) < uint32(e) {
		goto q
	}
	A = e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ai == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[90]))
	ak = *(*int32)(unsafe.Add(a, _consts[91]))
	k = ak
	o = aj * 12
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == al {
		goto t
	}
u:
	E = 12
	k = k + E
	o = o - E
	goto s
d:
	if u&2 != 0 {
		goto b
	}
	goto n
a:
	m.StepsLeft = b
	return
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if am != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto d
q:
	A = z
	goto r
t:
	B = k + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) < uint32(e) {
		goto w
	}
	D = e
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	goto u
w:
	D = C
	goto x
v:
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
j:
	m.StepsLeft = b - 1
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if F&1 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G+(au|av)<<2)))
	if p != H {
		goto y
	}
	q = 0
z:
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if h != 0 {
		goto A
	}
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		goto C
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ay+(az|aA)<<2))) = O
D:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aB - P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = Q - P
	if R != j {
		goto f
	}
	r = Q*24 - 40
	f = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+r))))
	if aD == 0 {
		r = r - 24
		f = f - 1
		goto E
	}
F:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(S) < uint32(f) {
		goto G
	}
	T = f
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aE == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, _consts[90]))
	aG = *(*int32)(unsafe.Add(a, _consts[91]))
	l = aG
	s = aF * 12
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aH {
		goto J
	}
K:
	X = 12
	l = l + X
	s = s - X
	goto I
c:
	if F&2 != 0 {
		goto b
	}
	goto k
y:
	I = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + G
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K != p {
		I = K
		goto L
	}
	q = J
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if L&64 != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto g
	}
	if L&128 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto B
M:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O
	goto D
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aI != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
G:
	T = S
	goto H
J:
	U = l + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(V) < uint32(f) {
		goto O
	}
	W = f
P:
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	goto K
O:
	W = V
	goto P
N:
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(d))) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aB, f, aC, c, B, C, R, S, T, U, p, D, q, V, aD int32
	var W, aE, X, Y, Z, aa, ab, E, j, v, r, ac, s, t, aF, aG int32
	var ad, ae, aH, af, d, h, e, u, ag, ah, ai, aj, aI, ak, F, k int32
	var l, n, al, aJ, am, o, G, H, I, aK, an, ao, ap, aq, aL, ar int32
	var J, as, K, L, N, w, at, O, P, au, aM, aN, av, aO, aw, ax int32
	var ay, az, x, y, z, A, g int32
	var aA, aP, Q, aQ float64
	i = 0
	aA = float64(0)
	aB = m.G0
	f = aB - 16
	m.G0 = f
	if l1 == i {
		g = i
		goto a
	}
	if l5 != 0 {
		goto j
	}
k:
	if l6 != 0 {
		goto l
	}
m:
	c = l0
	B = l1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = C - 9
	S = 0
	if base.B2i32(23 < uint32(R))|base.B2i32(int32(1)<<(uint(R)%32)&8388639 == S) == S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	switch C - 43 {
	case 0, 2:
		goto p
	default:
	}
	p = c
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((D-48)&255) <= 9 {
		goto r
	}
	if D != 46 {
		g = i
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32((aE-48)&255) {
		g = i
		goto a
	}
	X = p
	Y = 0
	Z = l4
	aa = i
	ab = 1
s:
	E = ab
	j = X
	v = Y
	r = i
	ac = Z
	s = aa
	t = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto t
	}
	if l3 != 0 {
		goto u
	}
	if ac&1 != 0 {
		goto v
	}
	ad = 1
	ae = j + ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aH == 46 {
		goto w
	}
	af = 2
x:
	d = ae
	h = 5
	e = af
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((u-48)&255) <= 9 {
		goto y
	}
	if base.B2i32(u != 46)|e == 0 {
		goto z
	}
	if u != 101 {
		goto A
	}
	if 1 < uint32(e) {
		k = d
		l = h
		n = e
		goto b
	}
B:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch ai - 43 {
	case 0, 2:
		goto C
	default:
		ak = ai
		F = d
	}
D:
	if uint32((ak-48)&255) < 10 {
		x = F
		y = l4
		z = h
		A = e
		goto c
	}
	k = F
	l = h
	n = e
b:
	if r < 11 {
		o = k
		G = l
		Q = aA
		goto d
	}
	al = 1
	if l5 == 0 {
		x = k
		y = al
		z = l
		A = n
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aJ == 45 {
		goto E
	}
	am = 1
F:
	*(*int32)(unsafe.Add(a, uint32(l5))) = am
	x = k
	y = al
	z = l
	A = n
c:
	E = 1
	j = x
	ac = y
	s = z
	t = A
	goto g
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto k
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aC)
	goto m
o:
	T = 1
	c = c + T
	B = B - T
	goto n
p:
	U = c + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	p = U
	goto q
r:
	q = p + 1
	V = D
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 48 {
		W = 0
		X = q - 1
		Y = W
		Z = i
		aa = 4
		ab = W
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	q = q + 1
	V = aD
	goto G
H:
	E = 0
	j = ah
	v = v*10 + u - 48
	r = r + ag
	s = h
	t = e
	goto g
d:
	if o == c+B {
		goto e
	}
	H = l0 + l1
	I = o
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	an = aK - 9
	ao = 0
	if base.B2i32(23 < uint32(an))|base.B2i32(int32(1)<<(uint(an)%32)&8388639 == ao) == ao {
		goto J
	}
	if H == o {
		goto e
	}
	aq = 0
	if l4 == aq {
		g = aq
		goto a
	}
	if l6 == 0 {
		goto e
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aL)
e:
	if G == 4 {
		goto K
	}
	az = 5
	if l3 == 0 {
		g = az
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = Q
	g = az
	goto a
t:
	if base.B2i32(l3 == 0)&(l4^1) != 0 {
		d = j
		h = s
		e = t
		goto h
	}
	if 10 < r {
		k = j
		l = s
		n = t
		goto b
	}
	d = j
	h = s
	e = t
	goto h
u:
	m.StepsLeft = b - 1
	aP = Fn288(m, c, f+12)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
		o = aG
		G = 5
		Q = aP
		goto d
	}
L:
	m.StepsLeft = b
	return 0
v:
	o = j
	G = 5
	Q = aA
	goto d
w:
	af = ad
	goto x
y:
	ag = 1
	ah = d + ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	goto H
z:
	x = d
	y = l4
	z = h
	A = e
	goto c
A:
	if u != 69 {
		k = d
		l = h
		n = e
		goto b
	}
	if uint32(e) < 2 {
		goto B
	}
	k = d
	l = h
	n = e
	goto b
C:
	aj = d + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ak = aI
	F = aj
	goto D
E:
	am = -1
	goto F
J:
	ap = 1
	H = H - ap
	I = I + ap
	goto I
K:
	if r != 10 {
		goto f
	}
	ar = o - 10
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	as = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if base.B2i32(J == 0)|base.B2i32(J != as) != 0 {
		O = J
		P = as
		goto i
	}
	K = ar + 1
	L = 10398797
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if w == 0 {
		O = w
		P = N
		goto i
	}
	at = 1
	if w == N {
		K = K + at
		L = L + at
		goto M
	}
	O = w
	P = N
i:
	au = O - P
	if au < 0 {
		goto f
	}
	if au == 0 {
		goto N
	}
O:
	if l3 != 0 {
		goto P
	}
Q:
	av = 5
	if l5 == 0 {
		g = av
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aO == 45 {
		goto R
	}
	aw = 1
S:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aw
	g = av
	goto a
f:
	ax = 4
	if l2 == 0 {
		g = ax
		goto a
	}
	if C == 45 {
		goto T
	}
	ay = v
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay
	g = ax
	goto a
N:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aM == 45 {
		goto f
	}
	goto O
P:
	m.StepsLeft = b - 1
	aQ = Fn288(m, c, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = aQ
	goto Q
R:
	aw = -1
	goto S
T:
	ay = 0 - v
	goto U
}
func Fn5069(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, V, an, bb, ao, W, X, bc, h, ap, Y, i, bd, g, be int32
	var aq, bf, Z, ar, bg, F, as, at, j, bh, k, au, bi, G, H, aa int32
	var ab, av, bj, aw, l, bk, bl, bm, bn, bo, bp, ax, bq, I, ay, br int32
	var n, az, J, o, bs, p, aA, aB, K, ac, q, L, bt, c, bu, aC int32
	var bv, N, ad, aD, d, bw, O, ae, aE, aF, aG, bx, by, bz, bA, bB int32
	var bC, r, s, aH, aI, bD, P, Q, af, ag, aJ, bE, aK, t, bF, bG int32
	var u, aL, bH, v, aM, f, R, bI, aN, bJ, aO, e, ah, aP, bK, ai int32
	var aQ, aj, aR, aS, aT, bL, bM, bN, aU, bO, bP, w, aV, aW, bQ, aX int32
	var aY, bR, bS, bT, x, y, aZ, S, bU, bV, z, bW, a0, a1, ak, a2 int32
	var bX, a3, bY, a4, bZ, b0, a5, a6, A, B, a7, b1, C, T, D, a8 int32
	var E, a9, b2, U, ba int32
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if am == -1 {
		goto s
	}
	ba = am
t:
	m.StepsLeft = b
	return ba
s:
	V = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if an <= 0 {
		U = V
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ao = bb & 1
	W = al
	X = an
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(a, uint32(bc+W<<2)))
	if h == 0 {
		n = X
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ap < 2 {
		n = X
		goto o
	}
	Y = ap
	i = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+28))
	g = bd + i*20
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be == 0 {
		I = Y
		goto p
	}
	aq = 0
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(i == aq)|base.B2i32(bf < aq) != 0 {
		I = Y
		goto p
	}
	Z = 12
	ar = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = bg + Z
	as = F - 8
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(F-12)))
	if j == 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bh != at {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == j {
		goto d
	}
	if k == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if au != bi {
		goto a
	}
	switch au - 2 {
	case 0:
		goto x
	default:
	case 3:
		goto y
	}
a:
	ax = ar - 1
	if ax != 0 {
		Z = Z + 20
		ar = ax
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	I = bq
p:
	ay = i + 1
	if ay < I {
		Y = I
		i = ay
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = br
o:
	az = W + 1
	if az < n {
		W = az
		X = n
		goto u
	}
	if n <= 0 {
		U = V
		goto n
	}
	J = V
	o = al
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(bs+o<<2)))
	if p == 0 {
		E = J
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aA < 2 {
		E = J
		goto i
	}
	aB = 0
	K = aB
	ac = aA
	q = aB
	L = J
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)+28))
	c = bt + q*20
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu == 0 {
		C = K
		T = ac
		D = L
		goto q
	}
	aC = 0
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(q == aC)|base.B2i32(bv < aC) != 0 {
		C = K
		T = ac
		D = L
		goto q
	}
	N = K
	ad = 16
	aD = q
	d = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)+28))
	O = bw + ad
	ae = O - 12
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aE < 0 {
		A = N
		B = d
		goto j
	}
	aF = O - 16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG != 0 {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(bH+aE<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	R = 1
	if v == 0 {
		S = R
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bI == 2 {
		S = R
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aN <= 0 {
		S = R
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aO = bJ & 1
	e = R
	ah = 16
	aP = aN
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ai = bK + ah
	aQ = ai - 12
	aj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.B2i32(aj < 0)|base.B2i32(o == aj) != 0 {
		y = e
		goto l
	}
	aR = ai - 16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bO = Fn5071(m, aS, f, base.B2i32(aO == 0))
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		y = e
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bP != aM {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(aR)))
	if w == f {
		x = e
		goto e
	}
	aV = 0
	if base.B2i32(f == aV)|base.B2i32(w == aV) != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aW != bQ {
		goto c
	}
	switch aW - 2 {
	case 0:
		goto F
	default:
	case 3:
		goto G
	}
c:
	x = 0
e:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	y = x
l:
	aZ = aP - 1
	if aZ != 0 {
		e = y
		ah = ah + 20
		aP = aZ
		goto D
	}
	S = y
k:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(ae)))
	z = *(*int32)(unsafe.Add(a, uint32(bU+bV<<2)))
	if z == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bW != 2 {
		goto m
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if a1 <= a0 {
		goto m
	}
	ak = 4
	a2 = a1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	a3 = bX + ak
	bY = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	if bY != 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 < 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+a4<<2)))
	m.StepsLeft = b - 1
	Fn5073(m, l0, b0)
	a = m.M
	b = m.StepsLeft
r:
	a5 = a2 - 1
	if a5 != 0 {
		ak = ak + 20
		a2 = a5
		goto H
	}
m:
	if S != 0 {
		A = N
		B = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	a6 = 0
I:
	A = c
	B = a6
j:
	a7 = aD - 1
	if a7 != 0 {
		N = A
		ad = ad + 20
		aD = a7
		d = B
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	C = A
	T = b1
	D = B
q:
	a8 = q + 1
	if a8 < T {
		K = C
		ac = T
		q = a8
		L = D
		goto A
	}
	if C == 0 {
		E = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 2
	E = D
i:
	a9 = o + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if a9 < b2 {
		J = E
		o = a9
		goto z
	}
	U = E
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = U
	ba = U
	goto t
d:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(F-4)))
	if bm != bn {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if bo != bp {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = -1
	goto a
x:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bk != bl {
		goto a
	}
	goto d
y:
	G = *(*int32)(unsafe.Add(a, uint32(j)+20))
	H = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ao != 0 {
		goto J
	}
	if H == G {
		goto K
	}
	if H == 0 {
		goto L
	}
	if G == 0 {
		goto M
	}
	aa = H
	ab = G
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if av != bj {
		goto O
	}
	aw = 1
	if av != 0 {
		aa = aa + aw
		ab = ab + aw
		goto N
	}
	l = 1
f:
	if l != 0 {
		goto d
	}
	goto a
J:
	if G == H {
		goto d
	}
	goto a
K:
	l = 1
	goto f
L:
	l = 0
	goto f
M:
	l = 0
	goto f
O:
	l = 0
	goto f
C:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	by = Fn5071(m, bx, aG, 1)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		A = N
		B = d
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bz != bA {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(O-8)))
	if bB == bC {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(aF)))
	if r == s {
		u = d
		goto g
	}
	aH = 0
	if base.B2i32(r == aH)|base.B2i32(s == aH) != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aI != bD {
		goto b
	}
	switch aI - 2 {
	case 0:
		goto P
	default:
	case 3:
		goto Q
	}
b:
	u = 0
g:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(O))) = aL
	a6 = u
	goto I
P:
	bF = *(*int32)(unsafe.Add(a, uint32(r)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if bF == bG {
		u = d
		goto g
	}
	goto b
Q:
	P = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if ao != 0 {
		goto R
	}
	if Q == P {
		goto S
	}
	if Q == 0 {
		goto T
	}
	if P == 0 {
		goto U
	}
	af = Q
	ag = P
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aJ != bE {
		goto W
	}
	aK = 1
	if aJ != 0 {
		af = af + aK
		ag = ag + aK
		goto V
	}
	t = 1
h:
	if t == 0 {
		goto b
	}
	u = d
	goto g
R:
	if P != Q {
		goto b
	}
	u = d
	goto g
S:
	t = 1
	goto h
T:
	t = 0
	goto h
U:
	t = 0
	goto h
W:
	t = 0
	goto h
E:
	aT = 2
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aT
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+aj<<(uint(aT)%32))))
	m.StepsLeft = b - 1
	bN = Fn5072(m, l0, bM, o, aM, f)
	a = m.M
	b = m.StepsLeft
	if bN != 0 {
		goto X
	}
	aU = 0
Y:
	y = aU
	goto l
X:
	aU = e
	goto Y
F:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bS == bT {
		x = e
		goto e
	}
	goto c
G:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aO != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	bR = Fn5025(m, aY, aX)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto c
	}
	x = e
	goto e
Z:
	if aY != aX {
		goto c
	}
	x = e
	goto e
}
func Fn5227(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, aK, W, aL, aM, aN, o, p, aO, aP, X, Y, q, aQ, aR int32
	var Z, aa, A, B, aS, ab, ac, aT, ad, aU, g, d, r, C, ae, D int32
	var af, E, ag, F, ah, G, ai, H, aj, ak, aV, aW, al, aX, I, am int32
	var J, an, K, ao, L, ap, N, aq, ar, aY, as, aZ, a0, a1, e, f int32
	var j, O, at, au, a2, a3, a4, s, k, P, l, t, a5, a6, a7, av int32
	var a8, aw, ax, u, h, Q, ay, az, aA, R, S, v, a9, aB, ba, bb int32
	var i, T, bc, bd, w, be, U, aC, aD, aE, aF, bf, aG, aH, bg, x int32
	var y, z, V, aI, aJ, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	_ = a6
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = 9
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aK + W
	aL = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aL + W
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	m.StepsLeft = b - 1
	Fn5223(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(aO) <= uint32(p) {
		g = o
		d = p
		r = c
		goto f
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aP == 62 {
		g = o
		d = p
		r = c
		goto f
	}
	X = 0
	if aM&524288 != 0 {
		goto j
	}
	Y = 50000
k:
	m.StepsLeft = b - 1
	q = Fn5226(m, l0, 10425800, X, X, Y)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+363)))
	Z = 0
	if base.B2i32(aR&4 == Z)|base.B2i32(q == Z) != 0 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa == 0 {
		goto g
	}
	A = q
	B = aa
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((B-65)&255) <= 25 {
		goto m
	}
n:
	ab = A + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac != 0 {
		A = ab
		B = ac
		goto l
	}
g:
	m.StepsLeft = b - 1
	Fn5223(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aU = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	g = ad
	d = aU
	r = q
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(C-97) < 26 {
		goto o
	}
	ae = C
p:
	switch ae - 80 {
	case 0:
		goto q
	default:
		e = c
		f = c
	case 3:
		goto r
	}
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+32))
	au = *(*int32)(unsafe.Add(a, uint32(j)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < a2 {
		x = O
		y = at
		z = au
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	s = O
	k = a4 - O
	P = at
	l = au
	t = a3 & 64
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto t
	}
	if 64 < uint32(k) {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = s
	m.StepsLeft = b - 1
	a6 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = a8 - aw
	u = ax
	h = aw
	Q = base.B2i32(k == ax)
h:
	if u == 0 {
		x = h
		y = P
		z = l
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ay != 10 {
		goto v
	}
	aA = 1
	R = l + aA
	S = aA
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+52)))
	if a9&64 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aB-ba < 501 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if 499 < bb-aB {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = bc - bd
	if uint32(w) < 81 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.StepsLeft = b - 1
	U = Fn5127(m, be, w-80)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto x
	}
	aF = w
y:
	bf = *(*int32)(unsafe.Add(a, uint32(T)+16))
	m.StepsLeft = b - 1
	Fn5139(m, bf, i, aF)
	a = m.M
	b = m.StepsLeft
c:
	aG = 1
	aH = h + aG
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bg < 2 {
		s = aH
		k = u - aG
		P = S
		l = R
		t = Q
		goto s
	}
	x = aH
	y = S
	z = R
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aI == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bh != 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32, int32, int32))(m, bi, r, f, e)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
e:
	bk = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
j:
	Y = 10000000
	goto k
m:
	aS = B | 32
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aS)
	goto n
i:
	m.StepsLeft = b - 1
	Fn5223(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a0 = Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	e = a0
	f = as
	goto a
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(I-97) < 26 {
		goto z
	}
	am = I
A:
	if am != 89 {
		e = c
		f = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(J-97) < 26 {
		goto B
	}
	an = J
C:
	if an != 83 {
		e = c
		f = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if uint32(K-97) < 26 {
		goto D
	}
	ao = K
E:
	if ao != 84 {
		e = c
		f = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uint32(L-97) < 26 {
		goto F
	}
	ap = L
G:
	if ap != 69 {
		e = c
		f = c
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if uint32(N-97) < 26 {
		goto H
	}
	aq = N
I:
	if aq != 77 {
		e = c
		f = c
		goto a
	}
	ar = 6
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d + ar
	aY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aY + ar
	as = 0
	goto i
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(D-97) < 26 {
		goto J
	}
	af = D
K:
	if af != 85 {
		e = c
		f = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32(E-97) < 26 {
		goto L
	}
	ag = E
M:
	if ag != 66 {
		e = c
		f = c
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if uint32(F-97) < 26 {
		goto N
	}
	ah = F
O:
	if ah != 76 {
		e = c
		f = c
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uint32(G-97) < 26 {
		goto P
	}
	ai = G
Q:
	if ai != 73 {
		e = c
		f = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if uint32(H-97) < 26 {
		goto R
	}
	aj = H
S:
	if aj != 67 {
		e = c
		f = c
		goto a
	}
	ak = 6
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d + ak
	aV = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aV + ak
	m.StepsLeft = b - 1
	Fn5223(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	al = Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if al != 0 {
		as = al
		goto i
	}
	e = c
	f = c
	goto a
o:
	ae = C & 95
	goto p
J:
	af = D & 95
	goto K
L:
	ag = E & 95
	goto M
N:
	ah = F & 95
	goto O
P:
	ai = G & 95
	goto Q
R:
	aj = H & 95
	goto S
z:
	am = I & 95
	goto A
B:
	an = J & 95
	goto C
D:
	ao = K & 95
	goto E
F:
	ap = L & 95
	goto G
H:
	aq = N & 95
	goto I
t:
	u = k
	h = s
	Q = t
	goto h
u:
	u = k
	h = s
	Q = t
	goto h
v:
	az = P + 1
	if ay != 62 {
		R = l
		S = az
		goto w
	}
	x = h + 1
	y = az
	z = l
	goto d
x:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+36))
	aD = aC + U
	if uint32(aD) < uint32(aC) {
		goto T
	}
	aE = aD
U:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aE
	aF = w - U
	goto y
T:
	aE = -1
	goto U
}
func Fn5550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aa, ab, ac, ad, ae, v, af, w, ag, ah, ai, aj, ak, x, o int32
	var y, z, A, al, B, C, am, q, an, h, D, E, F, G, ao, H int32
	var ap, I, aq, r, s, t, u, J, ar, K, k, as, at, L, p, N int32
	var O, P, au, Q, R, av, g, aw, S, T, U, V, b, c, d, ax int32
	var ay, az, aA int32
	var W, X, Y, Z, l, i, n, j float64
	f = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aa - 2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		b = l1
		c = l2
		d = f
	}
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = e - 1
	Fn5526(m, ax, b)
	a = m.M
	e = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = e - 1
	Fn5526(m, az, c)
	a = m.M
	e = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	m.StepsLeft = e
	return d
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ao - 2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		b = l1
		c = l2
		d = f
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ah - 2 {
	case 0:
		goto k
	case 1:
		h = l2
		goto d
	case 2:
		goto l
	default:
		b = l1
		c = l2
		d = f
		goto a
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ab - 2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
	default:
		b = l1
		c = l2
		d = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if v != 0 {
		goto o
	}
	w = 0
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l1
	c = l2
	d = base.B2i32(w == ag)
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	X = float64(0)
	b = l1
	c = l2
	d = base.B2i32(ae == base.F64_gt(W, X)|base.F64_lt(W, X))
	goto a
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = l1
	c = l2
	d = base.B2i32(ac == ad)
	goto a
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = base.B2i32(af != 0)
	goto p
d:
	l = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	if base.F64_ne(l, l) != 0 {
		b = l1
		c = h
		d = f
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(h)+16))
	if base.F64_ne(i, i) != 0 {
		b = l1
		c = h
		d = f
		goto a
	}
	if base.F64_gt(l, float64(0)) != 0 {
		goto q
	}
	D = -1
r:
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	E = 0
t:
	switch E + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto w
	}
	F = -1
x:
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto y
	}
	G = 0
z:
	switch G + 1 {
	case 0, 2:
		b = l1
		c = h
		d = f
		goto a
	default:
	}
	b = l1
	c = h
	d = base.F64_eq(i, l)
	goto a
l:
	m.StepsLeft = e - 1
	Fn5525(m, l0, l2)
	a = m.M
	e = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn5553(m, l0, 1)
	a = m.M
	e = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x < o {
		goto A
	}
	q = x
B:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if an == 0 {
		h = q
		goto d
	}
	b = l1
	c = q
	d = f
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	Z = float64(0)
	b = l1
	c = l2
	d = base.B2i32(ai == base.F64_gt(Y, Z)|base.F64_lt(Y, Z))
	goto a
b:
	m.StepsLeft = e
	return 0
A:
	y = 1
	z = o - y
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != y {
		goto C
	}
	B = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	C = A + z<<2
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	q = am
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(A+o<<2-8)))
	B = al
	goto D
u:
	b = l1
	c = h
	d = base.F64_eq(i, math.Float64frombits(uint64(0xfff0000000000000)))
	goto a
v:
	b = l1
	c = h
	d = base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
q:
	D = 1
	goto r
s:
	E = D
	goto t
w:
	F = 1
	goto x
y:
	G = F
	goto z
i:
	m.StepsLeft = e - 1
	Fn5525(m, l0, l1)
	a = m.M
	e = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn5553(m, l0, 1)
	a = m.M
	e = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	L = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L < p {
		goto E
	}
	g = L
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw != 0 {
		b = g
		c = l2
		d = f
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(g)+16))
	if base.F64_ne(n, n) != 0 {
		b = g
		c = l2
		d = f
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)+16))
	if base.F64_ne(j, j) != 0 {
		b = g
		c = l2
		d = f
		goto a
	}
	if base.F64_gt(n, float64(0)) != 0 {
		goto G
	}
	S = -1
H:
	if base.F64_eq(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto I
	}
	T = 0
J:
	switch T + 1 {
	case 0:
		goto K
	default:
	case 2:
		goto L
	}
	if base.F64_gt(j, float64(0)) != 0 {
		goto M
	}
	U = -1
N:
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto O
	}
	V = 0
P:
	switch V + 1 {
	case 0, 2:
		b = g
		c = l2
		d = f
		goto a
	default:
	}
	b = g
	c = l2
	d = base.F64_eq(j, n)
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if r == s {
		goto Q
	}
	if r == 0 {
		goto R
	}
	if s == 0 {
		goto S
	}
	t = r
	u = s
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J != ar {
		goto U
	}
	K = 1
	if J != 0 {
		t = t + K
		u = u + K
		goto T
	}
	k = 1
c:
	b = l1
	c = l2
	d = k
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if H != 0 {
		goto V
	}
	I = 0
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b = l1
	c = l2
	d = base.B2i32(I == aq)
	goto a
V:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = base.B2i32(ap != 0)
	goto W
Q:
	k = 1
	goto c
R:
	k = 0
	goto c
S:
	k = 0
	goto c
U:
	k = 0
	goto c
E:
	N = 1
	O = p - N
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != N {
		goto X
	}
	Q = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = P + O<<2
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	g = av
	goto F
X:
	au = *(*int32)(unsafe.Add(a, uint32(P+p<<2-8)))
	Q = au
	goto Y
K:
	b = g
	c = l2
	d = base.F64_eq(j, math.Float64frombits(uint64(0xfff0000000000000)))
	goto a
L:
	b = g
	c = l2
	d = base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
G:
	S = 1
	goto H
I:
	T = S
	goto J
M:
	U = 1
	goto N
O:
	V = U
	goto P
}
func Fn5763(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, c, H, I, J, K, q, L, g, r, d, s, h, t, i int32
	var N, u, v, l, w, x, O, y, P, Q, R, n, S, e, z, j int32
	var A, k, T, B, C, o, D, U, E, V, W, f, F, X, Y, Z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto h
	}
	c = 0
i:
	H = *(*int32)(unsafe.Add(a, _consts[94]))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[95]))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if g != 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto b
	}
	if c != 0 {
		goto m
	}
	E = e
n:
	V = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if 99 < F {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+380))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+380)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+376)) = F + 1
	m.StepsLeft = b
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(p)+296))
	c = G
	goto i
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5764(m, l0, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
l:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == r {
		n = g
		goto e
	}
	if c != 0 {
		goto o
	}
	y = d
p:
	P = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	n = R
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto b
o:
	s = -1
	if d == 0 {
		l = s
		goto f
	}
	h = c
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		l = s
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t != 0 {
		goto r
	}
s:
	v = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if v != 0 {
		h = v
		goto q
	}
	l = 0
f:
	w = l
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if w != 0 {
		n = x
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = O
	goto p
r:
	i = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(i+20) {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(N) < uint32(d)) {
		w = 1
		goto t
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u != 0 {
		i = u
		goto u
	}
	goto s
m:
	z = -1
	if e == 0 {
		o = z
		goto g
	}
	j = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		o = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if A != 0 {
		goto x
	}
y:
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if C != 0 {
		j = C
		goto w
	}
	o = 0
g:
	D = o
z:
	if D != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = U
	goto n
x:
	k = A
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(k+20) {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if !(uint32(T) < uint32(e)) {
		D = 1
		goto z
	}
B:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B != 0 {
		k = B
		goto A
	}
	goto y
d:
	Y = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn5764(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, U, e, V, W, c, f, x, p, X, q, y, Y, Z, aa, ab int32
	var z, A, r, B, ac, d, C, s, D, E, k, F, l, ad, G, H int32
	var t, I, ae, J, af, ag, ah, g, K, ai, aj, h, i, L, n, N int32
	var o, ak, O, P, u, Q, al, R, am, an, ao, v, j, S, ap, aq int32
	var ar, T, as int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto n
	}
	e = 0
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch V - 9 {
	case 0, 4:
		goto p
	default:
	case 9:
		goto q
	}
	c = l1
	f = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch x - 5 {
	case 0, 9:
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if X != c {
		goto c
	}
	c = p
	f = f + 1
	goto b
n:
	U = *(*int32)(unsafe.Add(a, uint32(w)+296))
	e = U
	goto o
d:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn5392(m, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	Fn5402(m, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x == 14 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[94]))
	if Y == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[95]))
	if Z == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(20 < uint32(z))|base.B2i32(int32(1)<<(uint(z)%32)&1572866 == 0) != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if A == 0 {
		goto g
	}
	r = A
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	Fn5763(m, l0, r)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if B != 0 {
		r = B
		goto r
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d == c+44 {
		goto h
	}
	C = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if int32(1)<<(uint(s)%32)&1572898 != 0 {
		goto s
	}
	D = C
t:
	if base.B2i32(d == C)|D != 0 {
		g = s
		goto u
	}
	if e != 0 {
		goto v
	}
	J = d
w:
	af = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = ah
u:
	if base.B2i32(int32(1)<<(uint(g)%32)&1572866 == 0)|base.B2i32(20 < uint32(g)) != 0 {
		h = g
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if K == 0 {
		h = g
		goto i
	}
	m.StepsLeft = b - 1
	Fn5392(m, K)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aj
i:
	switch h - 3 {
	case 0, 5:
		v = h
		goto j
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == 0 {
		v = h
		goto j
	}
	if e != 0 {
		goto x
	}
	R = i
y:
	am = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
z:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = ao
j:
	switch v - 1 {
	case 0, 2:
		goto A
	default:
	}
k:
	aq = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	if y != 0 {
		c = y
		goto b
	}
	T = 0
	if base.B2i32(f == T)|base.B2i32(q == T) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	c = q
	f = f - 1
	goto b
s:
	D = base.B2i32(uint32(s) <= 20)
	goto t
v:
	E = -1
	if d == 0 {
		t = E
		goto l
	}
	k = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		t = E
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if F != 0 {
		goto C
	}
D:
	H = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if H != 0 {
		k = H
		goto B
	}
	t = 0
l:
	I = t
E:
	if I != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	J = ae
	goto w
C:
	l = F
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(l+20) {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(uint32(ad) < uint32(d)) {
		I = 1
		goto E
	}
G:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if G != 0 {
		l = G
		goto F
	}
	goto D
x:
	L = -1
	if i == 0 {
		u = L
		goto m
	}
	n = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		u = L
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if N != 0 {
		goto I
	}
J:
	P = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if P != 0 {
		n = P
		goto H
	}
	u = 0
m:
	Q = u
K:
	if Q != 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = al
	goto y
I:
	o = N
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(o+20) {
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(uint32(ak) < uint32(i)) {
		Q = 1
		goto K
	}
M:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if O != 0 {
		o = O
		goto L
	}
	goto J
A:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+368))
	if 99 < S {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)+372))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+372)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+368)) = S + 1
	goto e
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, f, k, t, Y, Z, u, aa, v, ab, g, ac, w, ad, ae int32
	var af, ag, x, y, ah, ai, z, aj, A, ak, h, al, B, am, an, ao int32
	var j, C, D, l, n, E, F, o, G, H, p, ap, I, aq, ar, J int32
	var as, K, at, i, au, L, av, aw, ax, e, ay, N, az, aA, aB, aC int32
	var aD, aE, O, q, aF, P, Q, R, S, T, aG, r, U, V, W, aH int32
	var aI, aJ, aK, aL, s, aM, d int32
	X = m.G0
	c = X - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if k&4 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+28))
	x = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	switch x - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	e = 0
	if l2 == e {
		d = e
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ay == 0 {
		d = e
		goto b
	}
	if x == 3 {
		goto g
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aA == 0 {
		goto i
	}
	if l3 < 0 {
		goto j
	}
	r = l3
	U = f
	V = k
k:
	W = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if V&2 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aK = Fn5035(m, W, l2, r)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aK
	aM = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = aM | 2
	d = e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
d:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	m.StepsLeft = b - 1
	Fn5832(m, c+4, l0, t)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn5036(m, Z, 8706762)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	m.StepsLeft = b - 1
	v = Fn5036(m, u, 8756649)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	g = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1848, g, g, v, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		goto m
	}
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = af
	goto b
a:
	m.StepsLeft = b
	return 0
m:
	ad = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto n
f:
	if l1 != 3 {
		goto c
	}
	j = 0
	if l2 == j {
		d = j
		goto b
	}
	if 0 <= l3 {
		goto o
	}
	p = l2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch ap {
	case 0:
		d = j
		goto b
	default:
	case 9, 10, 13, 32:
		goto q
	}
c:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	m.StepsLeft = b - 1
	Fn5832(m, c+12, l0, I)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	J = Fn5036(m, ar, 8702613)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	m.StepsLeft = b - 1
	K = Fn5036(m, J, 8756649)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	i = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1843, i, i, K, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 0 {
		goto r
	}
s:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = ax
	goto b
e:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	m.StepsLeft = b - 1
	Fn5832(m, c+8, l0, y)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	z = Fn5036(m, ai, 8389922)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	m.StepsLeft = b - 1
	A = Fn5036(m, z, 8756649)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	h = 0
	m.StepsLeft = b - 1
	Fn5823(m, l0, 2, 1841, h, h, A, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B != 0 {
		goto t
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = ao
	goto b
t:
	am = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto u
o:
	if l3 == 0 {
		d = j
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if C == 0 {
		d = j
		goto b
	}
	D = 1
	l = l2 + D
	n = l3 - D
	E = C
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E&255 - 9
	if base.B2i32(23 < uint32(F))|base.B2i32(int32(1)<<(uint(F)%32)&8388627 == 0) != 0 {
		goto c
	}
	o = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if G == o {
		d = o
		goto b
	}
	H = 1
	if n != 0 {
		l = l + H
		n = n - H
		E = G
		goto v
	}
	d = o
	goto b
q:
	p = p + 1
	goto p
r:
	av = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto s
g:
	N = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if N == 0 {
		d = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(N)+76))
	if az == 0 {
		d = e
		goto b
	}
	goto h
i:
	switch l4 - 2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k & -7
	d = e
	goto b
x:
	if l3 != -1 {
		goto y
	}
	m.StepsLeft = b - 1
	aD = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	O = aD
z:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = O
	aF = *(*int32)(unsafe.Add(a, uint32(q)+32))
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aF | 2
	d = e
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k | 2
	d = e
	goto b
y:
	m.StepsLeft = b - 1
	aB = Fn5021(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = aB
	goto z
j:
	if l2 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	P = Fn10596(m, l2)
	a = m.M
	b = m.StepsLeft
	Q = 0
	if Q < P {
		goto B
	}
	R = Q
C:
	S = R
D:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(T)+32))
	r = S
	U = T
	V = aG
	goto k
A:
	S = 0
	goto D
B:
	R = P
	goto C
l:
	m.StepsLeft = b - 1
	aH = Fn5034(m, W, l2, r)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = aH
	d = e
	goto b
}
func Fn5893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, B, C, ak, al, am, c, D, r, E, an, s, ao, ap, aq, d int32
	var t, F, j, ar, G, k, as, at, u, au, v, av, aw, ax, ay, H int32
	var I, J, az, w, aA, aB, aC, aD, K, L, N, aE, aF, O, x, P int32
	var Q, aG, R, S, aH, T, U, V, y, W, f, aI, aJ, l, aK, n int32
	var aL, z, aM, aN, aO, aP, X, Y, Z, aQ, aa, A, o, p, aR, g int32
	var ab, q, aS, aT, aU, aV, ac, h, i, ad, ae, af, ag, aW, aX, aY int32
	var aZ, a0, a1, ah, a2, a3, a4, e, a5, ai int32
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	B = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.B2i32(C != -1)&base.B2i32(C <= B) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ak = Fn5885(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = 0
	if D == r {
		s = r
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if E == 0 {
		s = r
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)+28))
	s = an
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao | 32
	if 0 < l4 {
		goto i
	}
j:
	if 0 < l6 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	a2 = Fn5887(m, l0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != -1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8454027, 8700153)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = -1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if a5 != 0 {
		goto c
	}
	ai = 111
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8454027, 8700116)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
i:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d = aq
	t = ap
	F = l4
	j = l5
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t < d {
		goto n
	}
	if d <= 0 {
		goto o
	}
	if 268435455 < uint32(d) {
		goto p
	}
	G = 1
	k = int32(uint32(d+G)>>(uint(G)%32)) + d
q:
	as = *(*int32)(unsafe.Add(a, uint32(c)+64))
	at = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	u = m.T0[at].(func(*base.Module, int32, int32) int32)(m, as, k<<3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if u != 0 {
		goto r
	}
	v = 0
	if l0 != 0 {
		goto s
	}
	H = v
	I = v
	J = v
t:
	m.StepsLeft = b - 1
	Fn5484(m, J, I, H, 17, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	Q = P + x<<3
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(j+R)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = x + 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	if aH != 0 {
		goto u
	}
	U = 0
v:
	*(*int32)(unsafe.Add(a, uint32(Q+R))) = U
	V = F - 1
	if V != 0 {
		d = O
		t = T
		F = V
		j = j + 8
		goto m
	}
	goto j
n:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+64))
	O = d
	x = t
	P = ar
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	aF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	O = k
	x = aF
	P = u
	goto f
p:
	w = 0
	if l0 != 0 {
		goto w
	}
	K = w
	L = w
	N = w
x:
	m.StepsLeft = b - 1
	Fn5484(m, N, L, K, 17, 0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
o:
	k = 5
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = ay
	I = ax
	J = aw
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = aD
	L = aC
	N = aB
	goto x
u:
	U = S
	goto v
k:
	y = 0
	W = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l8 + y<<2
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = aI - aJ
	aK = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	n = m.T0[aK].(func(*base.Module, int32) int32)(m, l+1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
	z = 0
	if l0 != 0 {
		goto A
	}
	X = z
	Y = z
	Z = z
B:
	m.StepsLeft = b - 1
	Fn5484(m, Z, Y, X, 17, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
g:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af+n))) = uint8(ag)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	aZ = Fn5886(m, l0, ag, aW, aX, aY, n)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto C
	}
	ah = W + 1
	if ah != l6 {
		y = y + 5
		W = ah
		goto y
	}
	goto l
D:
	aa = 0
	A = aa
	o = aa
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = 1
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = aR + o
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(ab != 38)|base.B2i32(l-4 <= o) != 0 {
		h = p
		i = ab
		goto d
	}
	q = 38
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if aS != 35 {
		h = p
		i = q
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if aT != 51 {
		h = p
		i = q
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aU != 56 {
		h = p
		i = q
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if aV == 59 {
		goto F
	}
	ac = 1
G:
	h = ac
	i = q
d:
	*(*uint8)(unsafe.Add(a, uint32(A+n))) = uint8(i)
	ad = A + 1
	ae = o + h
	if ae < l {
		A = ad
		o = ae
		goto E
	}
	af = ad
	goto g
z:
	if 0 < l {
		goto D
	}
	af = 0
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aM + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = aP
	Y = aO
	Z = aN
	goto B
F:
	ac = 5
	goto G
C:
	m.StepsLeft = b - 1
	Fn5820(m, l0, 8454027, 8700822)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6044(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, o, p, q, ai, r, s, aj, e, c, t, ak, al, u, am int32
	var an, v, w, ao, x, ap, aq, ar, j, f, y, z, A, as, B, C int32
	var at, g, D, au, av, E, aw, ax, F, ay, az, G, aA, aB, H, aC int32
	var aD, I, aE, aF, J, aG, aH, K, aI, aJ, L, aK, aL, k, N, aM int32
	var aN, O, aO, aP, P, aQ, aR, Q, aS, aT, R, aU, S, aV, aW, h int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, T, a5, a6, U, a7, a8, V, a9 int32
	var ba, W, bb, X, bc, Y, l, Z, bd, be, aa, n, ab, bf, bg, ac int32
	var bh, bi, ad, bj, bk, ae, bl, bm, af, bn, bo, ag, bp, bq, ah, br int32
	var bs, bt int32
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	i = 0
	if l0 == i {
		e = i
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d <= 0 {
		e = i
		goto b
	}
	o = 1
	p = d - o
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != o {
		goto h
	}
	r = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	s = q + p<<2
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	e = aj
b:
	if e != 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if D != 0 {
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if E != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F != 0 {
		goto p
	}
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if G != 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H != 0 {
		goto t
	}
u:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if I != 0 {
		goto v
	}
w:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J != 0 {
		goto x
	}
y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if K != 0 {
		goto z
	}
A:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if L != 0 {
		goto B
	}
C:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 0
	if base.B2i32(k == N)|base.B2i32(k == 10465512) == N {
		goto D
	}
E:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if O != 0 {
		goto F
	}
G:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if P != 0 {
		goto H
	}
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if Q != 0 {
		goto J
	}
K:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if R != 0 {
		goto L
	}
M:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if S != 0 {
		goto N
	}
O:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if h != 0 {
		goto P
	}
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	if T != 0 {
		goto R
	}
S:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if U != 0 {
		goto T
	}
U:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if V != 0 {
		goto V
	}
W:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if W != 0 {
		goto X
	}
Y:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if X != 0 {
		goto Z
	}
aa:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if Y != 0 {
		goto ab
	}
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if aa != 0 {
		goto ad
	}
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if ac != 0 {
		goto af
	}
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if ad != 0 {
		goto ah
	}
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if ae != 0 {
		goto aj
	}
ak:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if af != 0 {
		goto al
	}
am:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if ag != 0 {
		goto an
	}
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if ah != 0 {
		goto ap
	}
c:
	bs = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bs].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
h:
	ai = *(*int32)(unsafe.Add(a, uint32(q+d<<2-8)))
	r = ai
	goto i
j:
	c = e
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 0 {
		goto ar
	}
as:
	u = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if u != 0 {
		goto at
	}
au:
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 0 {
		goto av
	}
aw:
	aq = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = 0
	if l0 == j {
		g = j
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f <= 0 {
		g = j
		goto e
	}
	y = 1
	z = f - y
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f != y {
		goto ax
	}
	B = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
	C = A + z<<2
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	g = at
e:
	if g != 0 {
		c = g
		goto aq
	}
	goto k
ar:
	ak = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto as
	}
a:
	m.StepsLeft = b
	return
at:
	am = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5265(m, x)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto aw
ax:
	as = *(*int32)(unsafe.Add(a, uint32(A+f<<2-8)))
	B = as
	goto ay
l:
	au = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto m
n:
	aw = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto o
p:
	ay = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto q
r:
	aA = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto s
t:
	aC = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto u
v:
	aE = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto w
x:
	aG = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aG].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	aI = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto A
B:
	aK = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto C
D:
	aM = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aM].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto E
F:
	aO = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto G
H:
	aQ = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto I
J:
	aS = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5501(m, R)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto M
N:
	aV = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, aX)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto Q
R:
	a5 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto S
T:
	a7 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[a7].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto U
V:
	a9 = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5102(m, W, 2908)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5102(m, X, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto aa
ab:
	l = Y
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bd = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if Z != 0 {
		l = Z
		goto az
	}
	goto ac
ad:
	n = aa
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bf = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bf].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ab != 0 {
		n = ab
		goto aA
	}
	goto ae
af:
	bh = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto ag
ah:
	bj = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ak
al:
	bn = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bn].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto am
an:
	bp = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	m.T0[bp].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5645(m, ah)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, aa, f, ab, ac, ad, ae, af, ag, C, h, ah, ai, r, aj int32
	var ak, al, am, s, D, d, E, i, j, t, k, F, an, ao, ap, aq int32
	var ar, as, G, l, at, au, av, H, I, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, J, c, K, n, o, u, p, L, aF, aG, aH, aI, aJ, aK int32
	var g, N, e, v, aL, aM, q, aN, w, O, P, Q, R, aO, S, aP int32
	var x, T, aQ, aR, aS, aT, aU, aV, U, y, V, z, aW, aX, aY, aZ int32
	var W, A, X, B, a0, a1, a2 int32
	_, _, _, _, _ = aq, aI, aS, aX, a1
	m.StepsLeft = b - 1
	Fn6095(m, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6030(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab != 60 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ac != 63 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if ad != 120 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if ae != 109 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af != 108 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6064(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto n
	}
	r = C
o:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if aj != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ak = Fn5397(m, r, 0, l1, l2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	D = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = D
	j = E
	t = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 32 {
		goto d
	}
	if 2 <= uint32((k-9)&255) {
		goto r
	}
	if k != 10 {
		goto d
	}
	F = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = an + F
s:
	W = i + 1
	if W < i {
		goto t
	}
	A = W
u:
	X = 1
	B = j + X
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a0 != 0 {
		i = A
		j = B
		t = t + X
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	m.StepsLeft = b - 1
	a1 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 == 0 {
		D = A
		goto p
	}
a:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	h = Fn5401(m, 8679787)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+92)) = 64
		r = h
		goto o
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aZ + 1
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	if i < 5 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if ao&64 != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 249 < ap-t {
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < as {
		goto c
	}
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(G)+16))
	at = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if uint32(at) <= uint32(l) {
		goto x
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if H != 37 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn6061(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	J = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = J
	o = K
	u = K
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == 32 {
		goto g
	}
	if 2 <= uint32((p-9)&255) {
		goto B
	}
	if p != 10 {
		goto g
	}
	L = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aF + L
C:
	U = n + 1
	if U < n {
		goto D
	}
	y = U
E:
	V = 1
	z = o + V
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aW != 0 {
		n = y
		o = z
		u = u + V
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	aX = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	J = y
	goto z
r:
	if k != 13 {
		goto v
	}
	goto d
c:
	m.StepsLeft = b
	return
F:
	m.StepsLeft = b - 1
	Fn6086(m, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
x:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s < au {
		goto F
	}
	m.StepsLeft = b - 1
	Fn6021(m, l0, 60)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 60, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aB <= s {
		goto c
	}
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn6086(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s < aD {
		goto G
	}
	goto c
y:
	if H != 60 {
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if I == 63 {
		goto k
	}
	if I != 33 {
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if aw != 91 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6096(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
k:
	m.StepsLeft = b - 1
	Fn6089(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
g:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV + 1
	goto C
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	if n < 5 {
		g = c
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if aG&64 != 0 {
		g = c
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < aH-u {
		g = c
		goto h
	}
	m.StepsLeft = b - 1
	aI = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = aK
h:
	N = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if N&64 != 0 {
		goto I
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = aL - aM
	if uint32(q) < 81 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	w = Fn5127(m, aN, q-80)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto J
	}
	R = q
K:
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	Fn5139(m, aO, e, R)
	a = m.M
	b = m.StepsLeft
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+52))
	x = S
	T = aP
L:
	if T&64 != 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if 249 < aQ-aR {
		goto m
	}
	m.StepsLeft = b - 1
	aS = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
m:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aU < 2 {
		goto w
	}
	goto c
B:
	if p != 13 {
		goto H
	}
	goto g
I:
	x = g
	T = N
	goto L
J:
	O = *(*int32)(unsafe.Add(a, uint32(e)+36))
	P = O + w
	if uint32(P) < uint32(O) {
		goto M
	}
	Q = P
N:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Q
	R = q - w
	goto K
M:
	Q = -1
	goto N
D:
	y = 2147483647
	goto E
t:
	A = 2147483647
	goto u
}
func Fn6483(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, c, F, G, al, d, H, q, g, j, am, I, J, r, s int32
	var K, L, an, ao, N, k, O, l, P, ap, aq, Q, ar, R, as, at int32
	var S, au, e, t, u, av, aw, T, U, V, ax, ay, az, aA, W, X int32
	var aB, Y, v, aC, aD, aE, aF, Z, n, aG, w, x, y, z, aH, A int32
	var aa, aI, aJ, aK, aL, aM, B, aN, ab, aO, ac, ad, aP, aQ, ae, af int32
	var C, aR, aS, aT, ag, aU, aV, aW, o, ah, aX, aY, h, aZ, p, ai int32
	var a0, a1, i, a2, a3, a4, a5, D, a6, a7, a8, E, a9, aj, ba, bb int32
	_ = aU
	f = 0
	ak = m.G0
	c = ak - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-3) <= 4294967293 {
		goto n
	}
	d = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto o
	}
	Q = H
p:
	switch Q&255 - 4 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
	R = 1
	m.StepsLeft = b - 1
	as = Fn703(m, d, c+104, c+100, R)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
t:
	e = 0
b:
	t = 1
	if F == t {
		A = t
		goto c
	}
	u = l0 - -64
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch av - 1 {
	case 0:
		T = t
		U = 0
		goto h
	default:
	case 3:
		goto u
	}
	V = 2
	m.StepsLeft = b - 1
	ax = Fn696(m, u, c+96, V)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto v
	}
	w = 9
	x = 1
	y = u
	z = V
i:
	m.StepsLeft = b - 1
	Fn672(m, w, z, 0, x, y)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return
c:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aa
	aI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aa
	m.StepsLeft = b - 1
	aK = Fn6474(m, c+92, c+108, e, aI, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == -1 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if B < 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if ab < 0 {
		goto y
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if A != 0 {
		goto z
	}
	C = ab
A:
	m.StepsLeft = b - 1
	aR = Fn6425(m, aP, aQ, c+88, c+84, C)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, _consts[98]))
	ag = 0
	m.StepsLeft = b - 1
	aU = Fn527(m, aT, ag, 8481610, ag)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6401(m, c+92)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
v:
	A = 0
	goto c
n:
	G = 1
	m.StepsLeft = b - 1
	Fn671(m, G, 2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		w = G
		x = f
		y = f
		z = f
		goto i
	}
a:
	m.StepsLeft = b
	return
s:
	az = *(*int32)(unsafe.Add(a, _consts[99]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W == 10 {
		goto C
	}
	Y = d
	v = W
D:
	switch v {
	case 0:
		Z = 8510066
		goto j
	default:
	case 2:
		goto E
	case 3:
		goto F
	case 8:
		goto G
	}
	m.StepsLeft = b - 1
	aF = Fn667(m, v)
	a = m.M
	b = m.StepsLeft
	n = aF
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA
	m.StepsLeft = b - 1
	Fn678(m, 1, 8499447, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	w = 1
	x = 0
	y = d
	z = R
	goto i
q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = S
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = au
	e = S
	goto b
r:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ar
	goto t
o:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, _consts[99]))
	if g == 0 {
		e = q
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if j == g {
		e = q
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if am&1 != 0 {
		goto H
	}
	N = j
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(k == g)
	if k == g {
		l = O
		goto g
	}
	if k != 0 {
		N = k
		goto I
	}
	l = O
g:
	P = l
J:
	if P != 0 {
		goto K
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	Q = aq
	goto p
H:
	I = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if I == 0 {
		goto L
	}
	J = I + 1
	r = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = J - 1
	K = 0
	L = base.B2i32(s != K)
	if s == K {
		l = L
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+288))
	ao = *(*int32)(unsafe.Add(a, uint32(an+r)))
	if ao != g {
		J = s
		r = r + 4
		goto M
	}
	l = L
	goto g
L:
	P = 0
	goto J
K:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	e = ap
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = U
	A = T
	goto c
u:
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	T = 0
	U = aw
	goto h
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = X + 8
	v = aB
	goto D
j:
	n = Z
	goto f
F:
	Z = 8535465
	goto j
E:
	n = 8542427
	goto f
G:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	n = aE + 16
	goto f
B:
	o = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ah == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	h = ah - 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+(aX+aY)))))
	if aZ|base.B2i32(h == -1) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	h = h - 1
	goto N
w:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8591459, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 1, 8604362, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 2, 8604362, c+16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
z:
	ae = *(*int32)(unsafe.Add(a, uint32(ad-12)))
	if uint32(B) < uint32(ae) {
		goto O
	}
	af = B
P:
	C = af
	goto A
O:
	af = ae
	goto P
Q:
	p = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ai == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	i = ai - 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+(a0+a1)))))
	if a2|base.B2i32(i == -1) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	i = i - 1
	goto R
k:
	goto Q
S:
	if e == 0 {
		goto T
	}
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	a5 = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	D = Fn6441(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(D-8))) = a4
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a8 = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	E = Fn6441(m, a8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E-12))) = C
	*(*int32)(unsafe.Add(a, uint32(E-8))) = a7
	aj = 776
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	m.StepsLeft = b - 1
	ba = Fn4510(m, c - -64, c+48)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	goto d
l:
	goto S
T:
	m.StepsLeft = b - 1
	Fn6401(m, c+92)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn7317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, f, O, ax, P, ay, Q, l, az, aA, n, aB, R, S, t int32
	var u, T, U, aC, aD, V, o, W, p, X, v, Y, aE, aF, aG, w int32
	var Z, aH, aI, aJ, g, j, aK, aL, c, k, aM, aa, x, ab, q, aN int32
	var aO, aP, aQ, d, y, ac, z, h, r, A, B, s, i, C, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, D, E, F, G, aq int32
	var ar, as, H, at, au, av, aR, I, J, K, L, N, aS int32
	e = 0
	aw = m.G0
	f = aw - 32
	m.G0 = f
	O = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ax != O {
		goto k
	}
	l = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 8 {
		goto l
	}
	if l2 != 0 {
		goto e
	}
	I = 0
	J = l
	K = 1
	L = 9
	N = 18
f:
	m.StepsLeft = b - 1
	Fn672(m, L, K, I, N, J)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return
k:
	P = 1
	m.StepsLeft = b - 1
	Fn671(m, P, P)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		Q = 0
		I = Q
		J = e
		K = e
		L = O
		N = Q
		goto f
	}
b:
	m.StepsLeft = b
	return
e:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = aR + 16
	J = l
	K = 1
	L = 3
	N = 0
	goto f
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(v-16)))
	if Y == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if Z == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g == j {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aK == 2 {
		goto p
	}
	c = j
	k = e
q:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aM != 2 {
		goto r
	}
	aa = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if base.B2i32(k == aa)|base.B2i32(c == aa)|base.B2i32(x != c) != 0 {
		goto g
	}
	ab = x + 44
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	if q == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aN = Fn7318(m, q, k)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aP = Fn7318(m, q, g)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		ab = q + 24
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 36
	goto a
l:
	if l2 == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if n == l2 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aB&1 != 0 {
		goto u
	}
	V = n
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(o == l2)
	if o == l2 {
		p = W
		goto d
	}
	if o != 0 {
		V = o
		goto v
	}
	p = W
d:
	X = p
w:
	if X != 0 {
		goto c
	}
	goto e
u:
	R = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if R == 0 {
		goto x
	}
	S = R + 1
	t = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = S - 1
	T = 0
	U = base.B2i32(u != T)
	if u == T {
		p = U
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)+288))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+t)))
	if aD != l2 {
		S = u
		t = t + 4
		goto y
	}
	p = U
	goto d
x:
	X = 0
	goto w
m:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aI
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, f+16)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
p:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c = aL
	k = j
	goto q
h:
	ac = 0
	if base.B2i32(c == ac)|base.B2i32(d == ac) != 0 {
		goto i
	}
	z = c
	h = e
	r = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if A != 0 {
		goto A
	}
	B = d
	s = 0
	i = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C != 0 {
		goto C
	}
	if z != B {
		goto i
	}
	ad = 0
	if base.B2i32(k == ad)&s == ad {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	goto a
r:
	d = g
	y = e
	goto h
g:
	d = x
	y = g
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 34
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if c == d {
		goto F
	}
	au = base.B2i32(uint32(c) < uint32(d))
G:
	if au != 0 {
		goto H
	}
	av = 37
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	goto a
A:
	z = A
	h = h + 1
	r = base.B2i32(A == d) | r
	goto z
C:
	B = C
	s = base.B2i32(C == c) | s
	i = i + 1
	goto B
J:
	af = 0
	if base.B2i32(k == af)|ae != 0 {
		goto K
	}
	ag = 1
L:
	if ag != 0 {
		goto M
	}
	if s&1 != 0 {
		goto N
	}
	if r&1 != 0 {
		goto O
	}
	if uint32(i) < uint32(h) {
		goto P
	}
	if uint32(i) <= uint32(h) {
		D = c
		E = d
		goto j
	}
	am = d
	an = i
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(am)+20))
	ap = an - 1
	if uint32(h) < uint32(ap) {
		am = ao
		an = ap
		goto Q
	}
	D = c
	E = ao
j:
	F = D
	G = E
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aq != ar {
		F = aq
		G = ar
		goto R
	}
	as = F
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if G == H {
		goto T
	}
	if H != 0 {
		as = H
		goto S
	}
	at = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	goto a
D:
	ae = base.B2i32(c != d)
	if ae|base.B2i32(y == 0) != 0 {
		goto J
	}
	goto E
K:
	ag = r & base.B2i32(y == af)
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
O:
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto a
P:
	ai = c
	aj = h
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	al = aj - 1
	if uint32(i) < uint32(al) {
		ai = ak
		aj = al
		goto U
	}
	D = ak
	E = d
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
F:
	au = base.B2i32(uint32(w) < uint32(v))
	goto G
H:
	av = 35
	goto I
}
func Fn7491(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, P, b, Q, R, S, T, U, V, l, W, X, Y, Z, aa, ab int32
	var n, w, x, d, ac, o, h, ad, ae, af, ag, ah, y, z, p, A int32
	var ai, g, aj, e, B, ak, al, q, am, C, D, an, f, ao, ap, aq int32
	var r, i, E, j, ar, as, at, F, au, av, aw, ax, s, ay, G, t int32
	var az, k, aA, aB, aC, aD, aE, aF, aG, H, aH, aI, aJ, aK, aL, aM int32
	var aN, I, aO, J, aP, aQ, K, aR, u, aS, L, aT, aU, aV, aW, aX int32
	var aY int32
	var N, O int64
	v = 0
	P = m.G0
	b = P - 20704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = v
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 20688
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 20692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 20684
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 20696
	m.StepsLeft = c - 1
	R = Fn709(m, Q, 8718444, b+16)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	m.StepsLeft = c - 1
	U = Fn7492(m, T)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 8390798
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 4294967297
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	X = int32(uint32(W)>>13) & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = l
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = N
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	if Y&32 != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Z = Fn6170(m)
	a = m.M
	c = m.StepsLeft
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[110]))
	ab = *(*int32)(unsafe.Add(a, _consts[111]))
	n = int32(uint32((aa|ab)&2) >> 1)
d:
	if n != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = b + 20648
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = x
	d = b + 40
	ac = m.G0
	o = ac - 16
	m.G0 = o
	m.StepsLeft = c - 1
	h = Fn2584(m, 27)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = h
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	if h != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ae == 0 {
		goto e
	}
o:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 3 <= uint32(af) {
		goto p
	}
q:
	if h == 0 {
		goto e
	}
	base.MemoryFill(m, b+84, int32(0), int32(44))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = b + 4232
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ah == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o + 12
f:
	m.G0 = o + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if y != 0 {
		goto s
	}
	m.StepsLeft = c - 1
	Fn7498(m, b+20616, b+20692, b+40, b+20648)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
t:
	m.StepsLeft = c - 1
	f = Fn6933(m, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	ap = Fn6938(m, f)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+108))
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if i != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	au = Fn7500(m, b+20628, f, r, b+40, b+20624, b+20620)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aw = Fn6939(m, f)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	s = Fn6538(m)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	m.StepsLeft = c - 1
	t = Fn6942(m, f, b+36, int32(uint32(G&65536)>>16), int32(uint32(G^-1)>>31), s)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+43)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+45)))
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = aE
	if t != 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn6936(m, f)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	m.StepsLeft = c - 1
	Fn7502(m, aL, aM, b+20636)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I != 0 {
		goto w
	}
	J = 8666661
x:
	m.StepsLeft = c - 1
	aP = Fn5022(m, J)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = aP
	aR = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = c - 1
	u = Fn7626(m, l1, aR, K, 0)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 10784316
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(L)+24)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))))
	*(*uint8)(unsafe.Add(a, uint32(aU+25))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = s
b:
	m.G0 = b + 20704
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
j:
	n = 0
	goto d
k:
	n = 1
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = 3658
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 3657
	goto m
e:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ag == 0 {
		goto f
	}
	goto r
n:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 136
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 8388622
	goto q
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	p = 0
	if z == p {
		g = p
		goto h
	}
	m.StepsLeft = c - 1
	A = Fn2583(m, 10329312, y, z)
	a = m.M
	c = m.StepsLeft
	if A == 0 {
		g = p
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	g = ai
h:
	if g == 0 {
		goto y
	}
	e = b + 40
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = g
	B = b + 4232
	if g != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ak == 0 {
		goto i
	}
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if al == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 10784332
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	am = base.B2i32(g == q)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	if g == q {
		goto B
	}
	C = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = C
	if g == q {
		goto D
	}
	D = B
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = D
	goto t
y:
	m.StepsLeft = c - 1
	Fn679(m, 3, 8528602, 0)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
z:
	base.MemoryFill(m, b+84, int32(0), int32(44))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	goto A
B:
	C = x
	goto C
D:
	D = 0
	goto E
c:
	m.StepsLeft = c - 1
	Fn6936(m, f)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6548(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
u:
	E = 4096
	if uint32(E) <= uint32(i) {
		goto F
	}
	j = i
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = i - j
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	m.StepsLeft = c - 1
	as = Fn7499(m, b+20628, f, r, b+20616, ar+j, b+40, b+20624, b+20620)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if F == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = j + F
	goto g
F:
	j = E
	goto G
v:
	m.StepsLeft = c - 1
	Fn6541(m, s)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if uint32(t) <= 4 {
		goto H
	}
	H = 8465772
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	m.StepsLeft = c - 1
	Fn6165(m, 0, 8457258, b)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6936(m, f)
	a = m.M
	c = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	aG = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[125])))
	H = aG
	goto I
w:
	aO = *(*int32)(unsafe.Add(a, uint32(I)+20))
	J = aO
	goto x
}
func Fn7744(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, G, H, I, J, K, c, L, i, N, r, s, j, n, O int32
	var P, Q, R, S, T, U, d, e, t, f, V, u, W, v, X, Y int32
	var Z, k, aa, w, g, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, x, az, aA int32
	var y, aB, aC, z, aD, aE, aF, h, A, B, aG, aH, C, aI, aJ, aK int32
	var aL, aM, D, E, l, F, o, aN, aO, aP, aQ int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if G != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn7711(m, q, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = J
e:
	if c == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if L != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	d = -1024
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto h
	}
	k = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa <= k {
		goto c
	}
	w = k << 2
	g = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g < ab {
		goto k
	}
	k = k + 1
	goto i
b:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b - 1
	H = Fn7712(m, q, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = H
		goto e
	}
a:
	m.StepsLeft = b
	return 0
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = ay
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[147])))
	if x != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[148])))
	if y != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[149])))
	if z != 0 {
		goto p
	}
q:
	h = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 1024 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[150])))
	if C <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aI = Fn7704(m, 4, C)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[150])))
	m.StepsLeft = b - 1
	aL = Fn4990(m, aK<<2)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = aL
	D = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = D
	E = 0
	l = E
	F = D
	o = E
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= o {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[151])))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+l)))
	*(*int32)(unsafe.Add(a, uint32(aN+l))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[150])))
	l = l + 4
	F = aQ
	o = o + 1
	goto t
f:
	i = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N <= i {
		goto c
	}
	r = 0
	s = i << 2
	j = r
	n = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(n < O) {
		i = i + 1
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	Q = *(*int32)(unsafe.Add(a, uint32(P+s)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	S = *(*int32)(unsafe.Add(a, uint32(R+s)))
	T = *(*int32)(unsafe.Add(a, uint32(S+j)))
	*(*int32)(unsafe.Add(a, uint32(Q+j))) = T
	j = j + 4
	n = n + 1
	goto v
h:
	e = d + c
	t = 1040
	f = l0 + d
	V = *(*int32)(unsafe.Add(a, uint32(f+t)))
	*(*int32)(unsafe.Add(a, uint32(e+t))) = V
	u = 2064
	W = *(*int32)(unsafe.Add(a, uint32(f+u)))
	*(*int32)(unsafe.Add(a, uint32(e+u))) = W
	v = 3088
	X = *(*int32)(unsafe.Add(a, uint32(f+v)))
	*(*int32)(unsafe.Add(a, uint32(e+v))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = Z
	d = d + 4
	goto g
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+w)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+w)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+g))))
	*(*uint8)(unsafe.Add(a, uint32(ad+g))) = uint8(ag)
	g = g + 1
	goto j
l:
	m.StepsLeft = b - 1
	az = Fn7744(m, x)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = az
	goto m
n:
	m.StepsLeft = b - 1
	aB = Fn7744(m, y)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = aB
	goto o
p:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[152])))
	m.StepsLeft = b - 1
	Fn7745(m, c, z, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = aF
	goto q
s:
	A = h + c
	B = l0 + h
	aG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155]))) = aH
	h = h + 4
	goto r
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ch, z, ci, aC, cj, aD, A, aE, ck, aF, aG, f, cl, c, aH, l int32
	var i, B, aI, aJ, C, aK, D, aL, aM, E, F, aN, aO, aP, G, aQ int32
	var H, aR, aS, I, J, aT, aU, aV, K, L, aW, aX, N, O, aY, aZ int32
	var a0, q, a1, cm, cn, co, cp, P, r, cq, Q, a2, s, a3, R, p int32
	var cr, cs, a4, a5, g, ct, d, a6, n, j, S, a7, a8, T, a9, U int32
	var ba, bb, V, W, bc, bd, be, X, bf, Y, bg, bh, Z, aa, bi, bj int32
	var bk, ab, ac, bl, bm, ad, ae, bn, bo, bp, t, u, af, bq, ag, br int32
	var bs, bt, ah, bu, bv, bw, bx, by, bz, bA, bB, bC, cu, ai, aj, cv int32
	var cw, cx, cy, v, cz, bD, w, bE, bF, cA, cB, bG, bH, h, cC, e int32
	var bI, o, k, ak, bJ, bK, al, bL, am, bM, bN, an, ao, bO, bP, bQ int32
	var ap, bR, aq, bS, bT, ar, as, bU, bV, bW, at, au, bX, bY, av, aw int32
	var bZ, b0, b1, x, y, ax, b2, ay, b3, b4, b5, b6, az, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cD, aA, aB, cE, cF, cG, cH, cI, cJ, cK, cf int32
	var cL, cg, cM, cN int32
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if ch != 1229209940 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l1
	P = l2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = P
	m.StepsLeft = b - 1
	r = Fn6320(m, l0+232, l3)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if a2 != 0 {
		v = a2
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	a3 = 4
	R = s + a3
	p = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if cr&a3 != 0 {
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+776)))
	if cs != 0 {
		goto b
	}
	a4 = -1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if 32767 < uint32(a5) {
		t = a4
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if 32767 < uint32(g) {
		t = a4
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if ct != 0 {
		goto m
	}
	t = (a5 + 1) * g
d:
	u = t
n:
	if 16384 < uint32(u) {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if af&15 != 8 {
		goto b
	}
	bq = af & 240
	if 112 < uint32(bq) {
		goto b
	}
	ag = int32(uint32(af) >> 4)
	br = int32(128) << (uint(ag) % 32)
	if uint32(br) < uint32(u) {
		goto b
	}
	bs = ag << 12
	bt = br
	ah = ag - 1
	bu = bs ^ -2048
	bv = bs | 2048
	bw = bq + 8
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = bw - 16
	by = 4096
	bz = bu + by
	bA = bv - by
	if ah == 0 {
		goto p
	}
	bB = 1
	bC = int32(uint32(bt) >> (uint(bB) % 32))
	if uint32(u) <= uint32(bC) {
		bt = bC
		ah = ah - bB
		bu = bz
		bv = bA
		bw = bx
		goto o
	}
p:
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(bx)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	ai = cu & 224
	aj = 31
	cv = base.I32_div_u_s(ai+bA, aj)
	cw = ai | (ai - cv*aj - bz) ^ aj
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(cw)
b:
	if p != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = R
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = cy | 4
	if l3 == 0 {
		v = p
		goto h
	}
	if r == 0 {
		P = Q
		goto g
	}
	v = p
h:
	if r != 0 {
		goto s
	}
	if Q != 0 {
		P = Q
		goto g
	}
	if l3 != 4 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8569089)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if cK == 0 {
		goto u
	}
v:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn7785(m, l0, cM)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn7785(m, l0, cI)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if z == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	A = aD
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn7779(m, l0, A)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aE != 0 {
		A = aE
		goto y
	}
j:
	aF = -1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if 32767 < uint32(aG) {
		q = aF
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if 32767 < uint32(f) {
		q = aF
		goto e
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if cl != 0 {
		goto z
	}
	q = (aG + 1) * f
e:
	a1 = q
A:
	m.StepsLeft = b - 1
	cm = Fn7825(m, l0, 1229209940, a1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = cp + 4
	goto l
x:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	m.StepsLeft = b - 1
	aC = Fn7781(m, l0, ci+4)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj == 0 {
		*(*int32)(unsafe.Add(a, uint32(aC))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+288)) = aC
		goto j
	}
a:
	m.StepsLeft = b
	return
z:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	aH = 3
	l = int32(uint32(c) >> (uint(aH) % 32))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	B = int32(uint32(i+7) >> (uint(aH) % 32))
	if B != 0 {
		goto B
	}
	C = 0
C:
	aK = 3
	D = int32(uint32(i+aK) >> (uint(aK) % 32))
	if D != 0 {
		goto D
	}
	E = C
E:
	F = int32(uint32(i+3) >> 2)
	if F != 0 {
		goto F
	}
	G = E
G:
	aQ = i + 1
	H = int32(uint32(aQ) >> 2)
	if H != 0 {
		goto H
	}
	I = G
I:
	J = int32(uint32(aQ) >> 1)
	if J != 0 {
		goto J
	}
	K = I
K:
	L = int32(uint32(i) >> 1)
	if L != 0 {
		goto L
	}
	O = K
M:
	if i == 0 {
		q = O
		goto e
	}
	aY = 7
	if uint32(aY) < uint32(c) {
		goto N
	}
	aZ = int32(uint32(i*c+aY) >> 3)
O:
	a0 = 1
	a1 = (aZ+a0)*int32(uint32(f)>>(uint(a0)%32)) + O
	goto A
B:
	aI = 7
	if uint32(aI) < uint32(c) {
		goto P
	}
	aJ = int32(uint32(B*c+aI) >> 3)
Q:
	C = (aJ + 1) * int32(uint32(f+7)>>3)
	goto C
P:
	aJ = B * l
	goto Q
D:
	aL = 7
	if uint32(aL) < uint32(c) {
		goto R
	}
	aM = int32(uint32(c*D+aL) >> 3)
S:
	E = (aM+1)*int32(uint32(f+7)>>3) + C
	goto E
R:
	aM = D * l
	goto S
F:
	aN = 7
	if uint32(aN) < uint32(c) {
		goto T
	}
	aO = int32(uint32(c*F+aN) >> 3)
U:
	aP = 3
	G = (aO+1)*int32(uint32(f+aP)>>(uint(aP)%32)) + E
	goto G
T:
	aO = F * l
	goto U
H:
	aR = 7
	if uint32(aR) < uint32(c) {
		goto V
	}
	aS = int32(uint32(c*H+aR) >> 3)
W:
	I = (aS+1)*int32(uint32(f+3)>>2) + G
	goto I
V:
	aS = H * l
	goto W
J:
	aT = 7
	if uint32(aT) < uint32(c) {
		goto X
	}
	aU = int32(uint32(c*J+aT) >> 3)
Y:
	aV = 1
	K = (aU+aV)*int32(uint32(f+aV)>>2) + I
	goto K
X:
	aU = J * l
	goto Y
L:
	aW = 7
	if uint32(aW) < uint32(c) {
		goto Z
	}
	aX = int32(uint32(c*L+aW) >> 3)
aa:
	N = 1
	O = (aX+N)*int32(uint32(f+N)>>(uint(N)%32)) + K
	goto M
Z:
	aX = L * l
	goto aa
N:
	aZ = i * l
	goto O
i:
	m.StepsLeft = b
	return
s:
	if base.B2i32(l3 != 4)|base.B2i32(r != 1) != 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bE = 4
	bF = w + bE
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if cA&bE != 0 {
		goto c
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+776)))
	if cB != 0 {
		goto c
	}
	bG = -1
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if 32767 < uint32(bH) {
		x = bG
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if 32767 < uint32(h) {
		x = bG
		goto f
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if cC != 0 {
		goto ab
	}
	x = (bH + 1) * h
f:
	y = x
ac:
	if 16384 < uint32(y) {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if ax&15 != 8 {
		goto c
	}
	b2 = ax & 240
	if 112 < uint32(b2) {
		goto c
	}
	ay = int32(uint32(ax) >> 4)
	b3 = int32(128) << (uint(ay) % 32)
	if uint32(b3) < uint32(y) {
		goto c
	}
	b4 = ay << 12
	b5 = b2 + 8
	b6 = b4 | 2048
	az = ay - 1
	b7 = b4 ^ -2048
	b8 = b3
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = b5 - 16
	ca = 4096
	cb = b7 + ca
	cc = b6 - ca
	if az == 0 {
		goto ae
	}
	cd = 1
	ce = int32(uint32(b8) >> (uint(cd) % 32))
	if uint32(y) <= uint32(ce) {
		b5 = b9
		b6 = cc
		az = az - cd
		b7 = cb
		b8 = ce
		goto ad
	}
ae:
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(b9)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	aA = cD & 224
	aB = 31
	cE = base.I32_div_u_s(aA+cc, aB)
	cF = aA | (aA - cE*aB - cb) ^ aB
	*(*uint8)(unsafe.Add(a, uint32(w)+5)) = uint8(cF)
c:
	if v != bD {
		goto af
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = cH | 12
	goto i
m:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	a6 = 3
	n = int32(uint32(d) >> (uint(a6) % 32))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	S = int32(uint32(j+7) >> (uint(a6) % 32))
	if S != 0 {
		goto ah
	}
	T = 0
ai:
	a9 = 3
	U = int32(uint32(j+a9) >> (uint(a9) % 32))
	if U != 0 {
		goto aj
	}
	V = T
ak:
	W = int32(uint32(j+3) >> 2)
	if W != 0 {
		goto al
	}
	X = V
am:
	bf = j + 1
	Y = int32(uint32(bf) >> 2)
	if Y != 0 {
		goto an
	}
	Z = X
ao:
	aa = int32(uint32(bf) >> 1)
	if aa != 0 {
		goto ap
	}
	ab = Z
aq:
	ac = int32(uint32(j) >> 1)
	if ac != 0 {
		goto ar
	}
	ae = ab
as:
	if j == 0 {
		t = ae
		goto d
	}
	bn = 7
	if uint32(bn) < uint32(d) {
		goto at
	}
	bo = int32(uint32(j*d+bn) >> 3)
au:
	bp = 1
	u = (bo+bp)*int32(uint32(g)>>(uint(bp)%32)) + ae
	goto n
ah:
	a7 = 7
	if uint32(a7) < uint32(d) {
		goto av
	}
	a8 = int32(uint32(S*d+a7) >> 3)
aw:
	T = (a8 + 1) * int32(uint32(g+7)>>3)
	goto ai
av:
	a8 = S * n
	goto aw
aj:
	ba = 7
	if uint32(ba) < uint32(d) {
		goto ax
	}
	bb = int32(uint32(d*U+ba) >> 3)
ay:
	V = (bb+1)*int32(uint32(g+7)>>3) + T
	goto ak
ax:
	bb = U * n
	goto ay
al:
	bc = 7
	if uint32(bc) < uint32(d) {
		goto az
	}
	bd = int32(uint32(d*W+bc) >> 3)
aA:
	be = 3
	X = (bd+1)*int32(uint32(g+be)>>(uint(be)%32)) + V
	goto am
az:
	bd = W * n
	goto aA
an:
	bg = 7
	if uint32(bg) < uint32(d) {
		goto aB
	}
	bh = int32(uint32(d*Y+bg) >> 3)
aC:
	Z = (bh+1)*int32(uint32(g+3)>>2) + X
	goto ao
aB:
	bh = Y * n
	goto aC
ap:
	bi = 7
	if uint32(bi) < uint32(d) {
		goto aD
	}
	bj = int32(uint32(d*aa+bi) >> 3)
aE:
	bk = 1
	ab = (bj+bk)*int32(uint32(g+bk)>>2) + Z
	goto aq
aD:
	bj = aa * n
	goto aE
ar:
	bl = 7
	if uint32(bl) < uint32(d) {
		goto aF
	}
	bm = int32(uint32(d*ac+bl) >> 3)
aG:
	ad = 1
	ae = (bm+ad)*int32(uint32(g+ad)>>(uint(ad)%32)) + ab
	goto as
aF:
	bm = ac * n
	goto aG
at:
	bo = j * n
	goto au
q:
	m.StepsLeft = b - 1
	Fn7822(m, l0, 1229209940, R, p)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto r
ab:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	bI = 3
	o = int32(uint32(e) >> (uint(bI) % 32))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	ak = int32(uint32(k+7) >> (uint(bI) % 32))
	if ak != 0 {
		goto aH
	}
	al = 0
aI:
	bL = 3
	am = int32(uint32(k+bL) >> (uint(bL) % 32))
	if am != 0 {
		goto aJ
	}
	an = al
aK:
	ao = int32(uint32(k+3) >> 2)
	if ao != 0 {
		goto aL
	}
	ap = an
aM:
	bR = k + 1
	aq = int32(uint32(bR) >> 2)
	if aq != 0 {
		goto aN
	}
	ar = ap
aO:
	as = int32(uint32(bR) >> 1)
	if as != 0 {
		goto aP
	}
	at = ar
aQ:
	au = int32(uint32(k) >> 1)
	if au != 0 {
		goto aR
	}
	aw = at
aS:
	if k == 0 {
		x = aw
		goto f
	}
	bZ = 7
	if uint32(bZ) < uint32(e) {
		goto aT
	}
	b0 = int32(uint32(k*e+bZ) >> 3)
aU:
	b1 = 1
	y = (b0+b1)*int32(uint32(h)>>(uint(b1)%32)) + aw
	goto ac
aH:
	bJ = 7
	if uint32(bJ) < uint32(e) {
		goto aV
	}
	bK = int32(uint32(ak*e+bJ) >> 3)
aW:
	al = (bK + 1) * int32(uint32(h+7)>>3)
	goto aI
aV:
	bK = ak * o
	goto aW
aJ:
	bM = 7
	if uint32(bM) < uint32(e) {
		goto aX
	}
	bN = int32(uint32(e*am+bM) >> 3)
aY:
	an = (bN+1)*int32(uint32(h+7)>>3) + al
	goto aK
aX:
	bN = am * o
	goto aY
aL:
	bO = 7
	if uint32(bO) < uint32(e) {
		goto aZ
	}
	bP = int32(uint32(e*ao+bO) >> 3)
a0:
	bQ = 3
	ap = (bP+1)*int32(uint32(h+bQ)>>(uint(bQ)%32)) + an
	goto aM
aZ:
	bP = ao * o
	goto a0
aN:
	bS = 7
	if uint32(bS) < uint32(e) {
		goto a1
	}
	bT = int32(uint32(e*aq+bS) >> 3)
a2:
	ar = (bT+1)*int32(uint32(h+3)>>2) + ap
	goto aO
a1:
	bT = aq * o
	goto a2
aP:
	bU = 7
	if uint32(bU) < uint32(e) {
		goto a3
	}
	bV = int32(uint32(e*as+bU) >> 3)
a4:
	bW = 1
	at = (bV+bW)*int32(uint32(h+bW)>>2) + ar
	goto aQ
a3:
	bV = as * o
	goto a4
aR:
	bX = 7
	if uint32(bX) < uint32(e) {
		goto a5
	}
	bY = int32(uint32(e*au+bX) >> 3)
a6:
	av = 1
	aw = (bY+av)*int32(uint32(h+av)>>(uint(av)%32)) + at
	goto aS
a5:
	bY = au * o
	goto a6
aT:
	b0 = k * o
	goto aU
af:
	m.StepsLeft = b - 1
	Fn7822(m, l0, 1229209940, bF, bD-v)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto ag
u:
	cf = r + 7
	if uint32(cf) <= 9 {
		goto a7
	}
	cg = 8564267
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = cg
	goto v
a7:
	cL = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[156])))
	cg = cL
	goto a8
}
func Fn8055(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, V, aA, n, e, aB, aC, o, aD, W, X, D, E, Y, Z int32
	var aE, aF, aa, p, ab, q, ac, ad, F, ae, aG, d, G, aH, H, r int32
	var aI, af, ag, I, J, ah, ai, aJ, aK, aj, s, ak, t, al, aL, aM int32
	var K, aN, am, an, ao, u, v, w, x, y, aO, L, ap, f, aq, aP int32
	var g, aQ, aR, ar, aS, aT, aU, aV, aW, z, aX, N, as, at, i, O int32
	var au, av, P, A, aY, aZ, B, a0, a1, a2, c, a3, aw, a4, Q, a5 int32
	var a6, a7, R, ax, ay, S, h, T, j, k, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, U, C, bh, bi, bj, bk int32
	l = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if az != 2 {
		goto i
	}
	n = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[157]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aB == 8 {
		goto j
	}
	F = e
k:
	ae = 1
	if F == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	u = ae
	v = n
	w = 0
	x = aG + 16
	y = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, y, u, x, w, v)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	ap = 40
	f = *(*int32)(unsafe.Add(a, uint32(L-ap)))
	aq = 0
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	g = *(*int32)(unsafe.Add(a, uint32(aP-ap)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	if aQ == aq {
		C = -1
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	if aR != 0 {
		C = -2
		goto d
	}
	ar = -3
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aS != aT {
		U = ar
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aU != aV {
		U = ar
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aW <= 0 {
		C = -4
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn4990(m, 5120)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	N = 0
	base.MemoryFill(m, z, N, int32(5120))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if N < as {
		goto m
	}
	at = N
n:
	i = aq
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != at {
		goto p
	}
	R = 0
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if R < ax {
		goto q
	}
	ay = R
r:
	S = R
	h = f + 6200
	T = ay
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	U = 0
h:
	C = U
d:
	switch C + 4 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
i:
	V = 2
	m.StepsLeft = b - 1
	Fn671(m, V, V)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA == 0 {
		u = 0
		v = l
		w = l
		x = l
		y = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	G = l0 - -64
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aH == 8 {
		goto y
	}
	K = d
z:
	if K == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	am = 0
	an = aN + 16
	ao = 3
B:
	u = 2
	v = G
	w = am
	x = an
	y = ao
	goto b
j:
	if e == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if o == e {
		d = e
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aD&1 != 0 {
		goto D
	}
	aa = o
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = base.B2i32(p == e)
	if p == e {
		q = ab
		goto f
	}
	if p != 0 {
		aa = p
		goto E
	}
	q = ab
f:
	ac = q
F:
	ad = *(*int32)(unsafe.Add(a, _consts[157]))
	if ac != 0 {
		d = ad
		goto e
	}
	F = ad
	goto k
C:
	d = 0
	goto e
D:
	W = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if W == 0 {
		goto G
	}
	X = W + 1
	D = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = X - 1
	Y = 0
	Z = base.B2i32(E != Y)
	if E == Y {
		q = Z
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+288))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+D)))
	if aF != e {
		X = E
		D = D + 4
		goto H
	}
	q = Z
	goto f
G:
	ac = 0
	goto F
l:
	u = ae
	v = n
	w = 18
	x = l
	y = 9
	goto b
y:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if d == 0 {
		L = H
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if r == d {
		L = H
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aI&1 != 0 {
		goto I
	}
	aj = r
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = base.B2i32(s == d)
	if s == d {
		t = ak
		goto g
	}
	if s != 0 {
		aj = s
		goto J
	}
	t = ak
g:
	al = t
K:
	if al != 0 {
		goto L
	}
	aM = *(*int32)(unsafe.Add(a, _consts[157]))
	K = aM
	goto z
I:
	af = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if af == 0 {
		goto M
	}
	ag = af + 1
	I = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = ag - 1
	ah = 0
	ai = base.B2i32(J != ah)
	if J == ah {
		t = ai
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+288))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+I)))
	if aK != d {
		ag = J
		I = I + 4
		goto N
	}
	t = ai
	goto g
M:
	al = 0
	goto K
L:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	L = aL
	goto c
A:
	am = 18
	an = 0
	ao = 9
	goto B
u:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8467489, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8695934, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b
	return
w:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8539268, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8467532, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	at = as
	goto n
p:
	O = 0
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if O < au {
		goto O
	}
	av = O
P:
	P = av
	A = O
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != 0 {
		goto R
	}
	i = i + 1
	goto o
O:
	av = au
	goto P
R:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+A)))
	B = *(*int32)(unsafe.Add(a, uint32(aZ+i<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+A)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+i))))
	c = z + a2*20
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + aw
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 255
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a4 + int32(uint32(B)>>16)&Q
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5 + int32(uint32(B)>>8)&Q
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 + B&Q
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a7 + int32(uint32(B)>>24)&127
	P = P - aw
	A = A + 4
	goto Q
q:
	ay = ax
	goto r
t:
	j = S + z
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < k {
		goto S
	}
T:
	S = S + 20
	h = h + 4
	T = T - 1
	goto s
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	a9 = base.I32_div_u_s(a8, k)
	*(*int32)(unsafe.Add(a, uint32(h-6184))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j+8)))
	bb = base.I32_div_u_s(ba, k)
	*(*int32)(unsafe.Add(a, uint32(h-5160))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bd = base.I32_div_u_s(bc, k)
	*(*int32)(unsafe.Add(a, uint32(h-4136))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bf = base.I32_div_u_s(be, k)
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	goto T
}
func Fn8057(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aS, c, aT, af, aU, r, l, aV, aW, s, aX, ag, ah, F, G int32
	var ai, aj, aY, aZ, ak, t, al, u, am, a0, H, an, a1, I, a2, a3 int32
	var ao, a4, a5, J, a6, a7, ap, a8, a9, K, aq, ba, bb, bc, bd, L int32
	var be, bf, ar, bg, bh, N, bi, bj, as, bk, bl, g, h, i, j, k int32
	var bm, at, bn, bo, O, au, P, Q, av, d, bp, e, aw, ax, ay, az int32
	var bq, R, aA, aB, aC, aD, aE, br, S, aF, T, U, V, v, w, x int32
	var o, y, aG, aH, aI, aJ, aK, W, z, n, A, X, B, p int32
	var aL, C, aM, Y, aN, Z, aO, q, D, E, aa, ab, aP, aQ, aR, ac int64
	var ad, ae int64
	f = 0
	aS = m.G0
	c = aS - 32
	m.G0 = c
	aT = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aT != 6 {
		goto o
	}
	r = l0 + 48
	l = *(*int32)(unsafe.Add(b, _consts[157]))
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aV == 8 {
		goto p
	}
	H = l
q:
	an = 1
	if H == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(H)+4))
	g = 0
	h = r
	i = an
	j = a1 + 16
	k = 3
a:
	m.StepsLeft = a - 1
	Fn672(m, k, i, j, g, h)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
g:
	at = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if at < 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(b, uint32(r)))
	O = *(*int32)(unsafe.Add(b, uint32(bo-40)))
	au = *(*int32)(unsafe.Add(b, uint32(c)+28))
	P = *(*int32)(unsafe.Add(b, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	av = 1
	d = at >> (uint(av) % 32)
	bp = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = bp >> (uint(av) % 32)
	aw = 0
	if d|e|e < aw {
		goto t
	}
	ax = 0
	ay = base.B2i32(e == ax)
	if ay|(base.B2i32(d == ax)|ay) != 0 {
		R = aw
		goto h
	}
	az = base.I32_div_u_s(int32(2147483647), e)
	if az < d {
		R = 1
		goto h
	}
	bq = base.I32_div_u_s(az, e)
	R = base.B2i32(bq < d)
h:
	aA = R
u:
	if aA != 0 {
		goto c
	}
	aB = 0
	if e|d|d < aB {
		goto v
	}
	aC = 0
	aD = base.B2i32(d == aC)
	if aD|(base.B2i32(e == aC)|aD) != 0 {
		S = aB
		goto i
	}
	aE = base.I32_div_u_s(int32(2147483647), d)
	if aE < e {
		S = 1
		goto i
	}
	br = base.I32_div_u_s(aE, d)
	S = base.B2i32(br < e)
i:
	aF = S
w:
	if aF != 0 {
		goto c
	}
	aL = base.I64_extend_i32_s(e)
	C = base.I64_extend_i32_s(d)
	aM = C + base.I64_extend_i32_s(au)
	T = au - d
	U = T
	Y = base.I64_extend_i32_s(T)
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y <= aM {
		goto y
	}
	aN = aL * aL
	Z = 1
	aO = aN * C
	V = -2
	v = T
	w = P
	x = P
	o = d
	y = base.I32_wrap_i64(aM)
	q = aO
	D = aO << (uint(Z) % 64)
	E = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o <= 0 {
		goto c
	}
	if 0 < q {
		goto z
	}
	aJ = w
	aK = x
	aP = q
	aQ = E
A:
	W = 1
	aR = D - aN<<(uint(Z)%64)
	z = v + W
	n = aJ
	A = aK
	X = o - W
	B = y - W
	ac = aP + aR
	ad = aR
	ae = aQ
B:
	if V == n {
		V = n
		v = z
		w = n
		x = A
		o = X
		y = B
		q = ac
		D = ad
		E = ae
		goto j
	}
	p = z
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B < p {
		goto D
	}
	m.StepsLeft = a - 1
	Fn7725(m, O, p, A, Q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7725(m, O, p, n, Q)
	b = m.M
	a = m.StepsLeft
	p = p + 1
	goto C
o:
	af = 6
	m.StepsLeft = a - 1
	Fn671(m, af, af)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU == 0 {
		g = 0
		h = f
		i = f
		j = f
		k = 1
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	I = l0 - -64
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if a2 == 4 {
		goto E
	}
	ao = 2
	m.StepsLeft = a - 1
	a4 = Fn696(m, I, c+28, ao)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 != 0 {
		goto k
	}
	g = 0
	h = I
	i = ao
	j = f
	k = 9
	goto a
p:
	if l == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(b, uint32(r)))
	s = *(*int32)(unsafe.Add(b, uint32(aW)+16))
	if s == l {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(l)+16)))
	if aX&1 != 0 {
		goto F
	}
	ak = s
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	al = base.B2i32(t == l)
	if t == l {
		u = al
		goto e
	}
	if t != 0 {
		ak = t
		goto G
	}
	u = al
e:
	am = u
H:
	if am != 0 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[157]))
	H = a0
	goto q
F:
	ag = *(*int32)(unsafe.Add(b, uint32(s)+272))
	if ag == 0 {
		goto I
	}
	ah = ag + 1
	F = 0
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = ah - 1
	ai = 0
	aj = base.B2i32(G != ai)
	if G == ai {
		u = aj
		goto e
	}
	aY = *(*int32)(unsafe.Add(b, uint32(s)+288))
	aZ = *(*int32)(unsafe.Add(b, uint32(aY+F)))
	if aZ != l {
		ah = G
		F = F + 4
		goto J
	}
	u = aj
	goto e
I:
	am = 0
	goto H
r:
	g = 18
	h = r
	i = an
	j = f
	k = 9
	goto a
k:
	J = l0 + 80
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if a6 == 4 {
		goto K
	}
	ap = 3
	m.StepsLeft = a - 1
	a8 = Fn696(m, J, c+24, ap)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto l
	}
	g = 0
	h = J
	i = ap
	j = f
	k = 9
	goto a
E:
	a3 = *(*int32)(unsafe.Add(b, uint32(I)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = a3
	goto k
l:
	K = l0 + 96
	aq = 4
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if ba == aq {
		goto L
	}
	m.StepsLeft = a - 1
	bc = Fn696(m, K, c+20, 4)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc != 0 {
		goto m
	}
	g = 0
	h = K
	i = aq
	j = f
	k = 9
	goto a
K:
	a7 = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = a7
	goto l
m:
	L = l0 + 112
	be = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if be == 4 {
		goto M
	}
	ar = 5
	m.StepsLeft = a - 1
	bg = Fn696(m, L, c+16, ar)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto n
	}
	g = 0
	h = L
	i = ar
	j = f
	k = 9
	goto a
L:
	bb = *(*int32)(unsafe.Add(b, uint32(K)))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bb
	goto m
n:
	N = l0 + 128
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if bi == 4 {
		goto N
	}
	as = 6
	m.StepsLeft = a - 1
	bk = Fn696(m, N, c+12, as)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto g
	}
	g = 0
	h = N
	i = as
	j = f
	k = 9
	goto a
M:
	bf = *(*int32)(unsafe.Add(b, uint32(L)))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = bf
	goto n
N:
	bj = *(*int32)(unsafe.Add(b, uint32(N)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = bj
	goto g
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = 2147483647
	m.StepsLeft = a - 1
	Fn679(m, 4, 8604362, c)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	goto f
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto f
t:
	aA = 1
	goto u
v:
	aF = 1
	goto w
y:
	m.StepsLeft = a - 1
	Fn7725(m, O, U, P, Q)
	b = m.M
	a = m.StepsLeft
	U = U + 1
	Y = Y + 1
	goto x
z:
	aG = 1
	aH = w - aG
	aI = x + aG
	aa = E + C*C<<(uint(Z)%64)
	ab = q - aa
	if 0 < ab {
		z = v
		n = aH
		A = aI
		X = o
		B = y
		ac = ab
		ad = D
		ae = aa
		goto B
	}
	aJ = aH
	aK = aI
	aP = ab
	aQ = aa
	goto A
D:
	V = n
	v = z
	w = n
	x = A
	o = X
	y = B
	q = ac
	D = ad
	E = ae
	goto j
}
func Fn8075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, o, B, C, D, E, F, G, H, I, J, p, e, K, L int32
	var q, N, O, r, d, P, s, Q, t, R, S, u, T, U, l, V int32
	var W, g, X, Y, Z, v, aa, w, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, i, ak, al, am, an, x, ao, h, ap, aq, ar, as, f, n, at int32
	var au, av, aw, j, ax, ay, az, aA, aB, y, aC, aD, z, aE, aF, aG int32
	var k, aH, aI, aJ, aK, aL, aM, aN int32
	_, _, _ = aF, aH, aM
	A = m.G0
	c = A - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == 10 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 108
	m.StepsLeft = b - 1
	H = Fn709(m, o, 8480821, c - -64)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+108))
	p = 0
	m.StepsLeft = b - 1
	e = Fn3160(m, J, 8608286, 8, p, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L == 12485836 {
		goto k
	}
	r = 0
	if base.B2i32(l5 == r)&base.B2i32(l2 != 10) == r {
		goto l
	}
	h = 0
	m.StepsLeft = b - 1
	ap = Fn903(m, e, h, h, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	ar = Fn903(m, e, -2147483648, c+84, 8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto d
	}
	f = h
c:
	if f != 0 {
		k = f
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if n == 0 {
		k = f
		goto e
	}
	if l2 == 10 {
		goto m
	}
	m.StepsLeft = b - 1
	aC = m.T0[l4].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = aC
n:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m.StepsLeft = b - 1
	aF = Fn10546(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	k = z
e:
	if k != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8555672, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	aM = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 108
	m.StepsLeft = b - 1
	B = Fn709(m, o, 8510160, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if D <= 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if 0 < F {
		goto i
	}
	m.StepsLeft = b - 1
	Fn679(m, 5, 8677976, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn679(m, 4, 8677976, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	q = 0
	m.StepsLeft = b - 1
	N = Fn903(m, e, q, c+84, 8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != -1 {
		f = q
		goto c
	}
	goto d
l:
	m.StepsLeft = b - 1
	d = Fn3145(m, e, -1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t < 0 {
		goto r
	}
	m.StepsLeft = b - 1
	l = Fn4989(m, d+16, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	g = Fn7906(m, W, l, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if g == 0 {
		goto s
	}
	if l2 == 10 {
		goto t
	}
	m.StepsLeft = b - 1
	ai = m.T0[l5].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = ai
u:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10608(m, l)
	a = m.M
	b = m.StepsLeft
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am&64 != 0 {
		f = i
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	x = an - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = i
	goto c
q:
	s = 0
	m.StepsLeft = b - 1
	Fn10345(m, s, 2, 8610009, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
r:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R&64 != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2147483647
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8447925, c+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
s:
	m.StepsLeft = b - 1
	Fn10608(m, l)
	a = m.M
	b = m.StepsLeft
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	v = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	w = 0
	m.StepsLeft = b - 1
	Fn10345(m, w, 2, 8403517, w)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
t:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+92))
	af = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	ag = Fn7999(m, g, ac, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
	goto u
m:
	at = *(*int32)(unsafe.Add(a, uint32(c)+100))
	au = *(*int32)(unsafe.Add(a, uint32(c)+96))
	av = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	j = Fn7758(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if j == 0 {
		y = 0
		goto v
	}
	m.StepsLeft = b - 1
	ay = Fn7999(m, j, at, au, av, aw)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = ay
v:
	z = y
	goto n
o:
	m.StepsLeft = b - 1
	aH = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8038(m, l1, k)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8217(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, G, H, I, J, l, K, n, L, g, N, o, O, p, P int32
	var q, Q, h, R, S, T, U, V, aL, aG, aM, aN, aO, aP, aQ, i int32
	var W, d, X, r, Y, s, Z, t, aa, u, ab, v, ac, ad, ae, af int32
	var ag, w, ah, e, ai, x, aj, y, ak, j, al, z, am, A, an, ao int32
	var ap, aq, ar, B, as, f, at, C, au, D, av, E, aw, F, ax, k int32
	var ay, az, aA, aB, aC, aD, aH, aR, aS, aT, aU, aV, aW, aX, aY, aE int32
	var aI, aZ, a0, a1, a2, a3, a4, a5, a6, aF, aJ, a7, a8, a9, ba, bb int32
	var bc, bd, be int32
	aK = m.G0
	c = aK + -64
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn10630(m, c, l1, 64)
	a = m.M
	b = m.StepsLeft
	K = G
	L = I
	N = -16
	O = G
	P = H
	Q = I
	R = H
	T = J
	V = J
	l = K
	n = L
	g = N
	o = O
	p = P
	q = Q
	h = R
	S = T
	U = V
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[158]))))
			aG = 2
			aM = *(*int32)(unsafe.Add(a, uint32(c+aL<<(uint(aG)%32))))
			aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))))
			aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))))
			aP = *(*int32)(unsafe.Add(a, uint32(c+aO<<(uint(aG)%32))))
			aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))))
			K = p
			L = base.I32_rotl(aP+(U+((n^h)&o^h))+1352829926, aQ)
			N = g + 1
			O = h
			P = q
			Q = base.I32_rotl(aM+(p^q^l+S), aN)
			R = n
			T = l
			V = o
			l = K
			n = L
			g = N
			o = O
			p = P
			q = Q
			h = R
			S = T
			U = V
			continue
		}
		break
		break
	}
	W = l
	X = 16
	Y = h
	Z = o
	aa = p
	ab = q
	ac = n
	ae = S
	ag = U
	i = W
	d = X
	r = Y
	s = Z
	t = aa
	u = ab
	v = ac
	ad = ae
	af = ag
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == 32 {
			break
		}
		aF = 2
		aJ = int32(uint32(d)>>(uint(aF)%32)) & 1073741820
		a7 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[162])))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))))
		a9 = *(*int32)(unsafe.Add(a, uint32(c+a8<<(uint(aF)%32))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))))
		bb = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[165])))
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[166]))))
		bd = *(*int32)(unsafe.Add(a, uint32(c+bc<<(uint(aF)%32))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[167]))))
		W = t
		X = d + 1
		Y = v
		Z = r
		aa = u
		ab = base.I32_rotl(bb+(bd+((i^t)&u^i+ad)), be)
		ac = base.I32_rotl(a7+(a9+(v|(r^-1)^s+af)), ba)
		ae = i
		ag = s
		i = W
		d = X
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		ad = ae
		af = ag
		continue
		break
	}
	ah = i
	ai = 32
	aj = v
	ak = r
	al = s
	am = u
	an = t
	ap = ad
	ar = af
	w = ah
	e = ai
	x = aj
	y = ak
	j = al
	z = am
	A = an
	ao = ap
	aq = ar
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e == 48 {
			break
		}
		aE = 2
		aI = int32(uint32(e)>>(uint(aE)%32)) & 1073741820
		aZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[162])))
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))))
		a1 = *(*int32)(unsafe.Add(a, uint32(c+a0<<(uint(aE)%32))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))))
		a3 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[165])))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))))
		a5 = *(*int32)(unsafe.Add(a, uint32(c+a4<<(uint(aE)%32))))
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))))
		ah = A
		ai = e + 1
		aj = base.I32_rotl(aZ+(a1+((j^y)&x^j+aq)), a2)
		ak = x
		al = y
		am = base.I32_rotl(a3+(a5+(z|(A^-1)^w+ao)), a6)
		an = z
		ap = w
		ar = j
		w = ah
		e = ai
		x = aj
		y = ak
		j = al
		z = am
		A = an
		ao = ap
		aq = ar
		continue
		break
	}
	as = w
	at = 48
	au = x
	av = j
	aw = y
	ax = z
	ay = A
	aA = ao
	aC = aq
	B = as
	f = at
	C = au
	D = av
	E = aw
	F = ax
	k = ay
	az = aA
	aB = aC
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 64 {
			aD = 2
			aH = int32(uint32(f)>>(uint(aD)%32)) & 1073741820
			aR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[162])))
			aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))))
			aT = *(*int32)(unsafe.Add(a, uint32(c+aS<<(uint(aD)%32))))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[164]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[165])))
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))))
			aX = *(*int32)(unsafe.Add(a, uint32(c+aW<<(uint(aD)%32))))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))))
			as = k
			at = f + 1
			au = base.I32_rotl(aR+(aT+(E^C^D+aB)), aU)
			av = E
			aw = C
			ax = base.I32_rotl(aV+(aX+((k^F)&B^k+az)), aY)
			ay = F
			aA = B
			aC = D
			B = as
			f = at
			C = au
			D = av
			E = aw
			F = ax
			k = ay
			az = aA
			aB = aC
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + J + E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az + G + C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + H + aB
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + I + D
	base.MemoryFill(m, c, int32(0), int32(64))
	m.G0 = c - -64
	m.StepsLeft = b
	return
}
func Fn8376(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, d, T, U, V, W, c, X, Y, Z, aa, ab, ac, o, ad int32
	var B, C, ae, e, af, ag, ah, ai, f, aj, l, D, ak, E, al, am int32
	var j, an, F, ao, ap, aq, p, q, r, ar, as, s, at, au, G, H int32
	var k, av, I, aw, h, ax, ay, t, J, az, K, i, L, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, u, N, aJ, aK, aL, aM, aN, aO, aP, v int32
	var w, x, aQ, aR, y, aS, aT, aU, z, O, A, P, Q, R, aV, aW int32
	var aX, aY, aZ, a0, a1, S int32
	n = 0
	g = m.G0
	d = g + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g+-32))) = g + -16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g + -4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g + -20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g + -12
	m.StepsLeft = b - 1
	U = Fn709(m, T, 8626189, g+-48)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	c = Fn8350(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8506266, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if o < 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto j
	}
	C = B * 255
	if o <= C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	m.StepsLeft = b - 1
	Fn679(m, 3, 8570054, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if Y&1 != 0 {
		goto g
	}
	goto f
h:
	m.StepsLeft = b - 1
	Fn684(m, 2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	e = Fn8360(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	f = Fn4978(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l != 0 {
		goto k
	}
	D = 8762000
l:
	if l != 0 {
		goto m
	}
	E = 0
n:
	m.StepsLeft = b - 1
	Fn8364(m, f, c, e, D, E)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	j = Fn4978(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	Fn8365(m, j, c, e, f, F+16, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = f
	q = f
	r = aq
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn8365(m, j, c, e, f, j, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G != 0 {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	k = Fn4978(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	I = k + 16
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	h = Fn4978(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	t = 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = base.I32_div_u_s(ay-t, J)
	K = az + t
	i = t
	L = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(K) {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if P != 0 {
		goto u
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Q != 0 {
		goto w
	}
x:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if R != 0 {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8361(m, c, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(I+aZ))) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a1&64 != 0 {
		goto A
	}
	S = 262
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	goto c
k:
	D = l + 16
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = ak
	goto n
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	as = ar ^ 106
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(as)
	s = 1
	p = p + s
	q = q + s
	r = r - s
	goto o
q:
	base.MemoryFill(m, f, int32(0), G)
	goto r
t:
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(i)
	m.StepsLeft = b - 1
	Fn8364(m, f, c, e, j, L)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, e, f, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 2 <= uint32(i) {
		goto C
	}
D:
	u = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if u == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if N == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32, int32))(m, e, u+16, N)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32, int32))(m, e, g+-21, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32, int32))(m, h, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = f
	w = f
	x = aP
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto F
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn8365(m, h, c, e, f, h, aS)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	O = z * (i - 1)
	if i == K {
		goto G
	}
	A = z
H:
	if A != 0 {
		goto I
	}
J:
	i = i + 1
	L = z
	goto s
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32, int32))(m, e, h, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto D
F:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aR = aQ ^ 106
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	y = 1
	v = v + y
	w = w + y
	x = x - y
	goto E
G:
	A = aU - O
	goto H
I:
	base.MemoryCopy(m, O+I, h, A)
	goto J
u:
	base.MemoryFill(m, f, int32(0), P)
	goto v
w:
	base.MemoryFill(m, h, int32(0), Q)
	goto x
y:
	base.MemoryFill(m, j, int32(0), R)
	goto z
A:
	S = 6
	goto B
}
func Fn8439(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, ar, as, at, au, av, aw, ax, I, f, o, p, J, K int32
	var L, q, r, s, g, t, N, u, h, O, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, i, v, w, P, x, y, z, j, Q, A, B, R, aH int32
	var aI, aJ, aK, S, aL, aM, aN, C, T, aO, aP, aQ, U, aR, k, V int32
	var W, X, aS, l, D, aT, Y, Z, aa, ab, E, ac, F, ad, ae, n int32
	var af, aU, ag, ah, ai, aj, ak, al, aV, aW, aX, aY, am, an, aZ, G int32
	var ao, a0, a1, a2, ap, a3, aq, a4, H int32
	d = l0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if e == 0 {
		goto m
	}
	if d == 59 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(d)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	V = 10887440
	W = 64
	X = d & 255
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if base.B2i32(X == aS)|0 == 0 {
		goto o
	}
	ac = V
	F = W
p:
	if F == 0 {
		goto q
	}
	ad = ac
	ae = F
r:
	n = ad
	af = ae
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if d&255 == aU {
		goto t
	}
	ag = 1
	ah = af - ag
	if ah != 0 {
		n = n + ag
		af = ah
		goto s
	}
q:
	ai = 0
u:
	aj = 0
	if base.B2i32(ai == aj)|base.B2i32(k == 15) == aj {
		goto v
	}
	if d != 38 {
		goto e
	}
	ak = 1
	al = k - ak
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = al
	am = al
	an = ak
w:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(am+c))) = uint8(aZ)
	G = c
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ao - 1
	if ao == 0 {
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ap = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, a0, a1)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if ap == 0 {
		G = G + 1
		goto x
	}
	H = ap
g:
	m.StepsLeft = b
	return H
d:
	m.StepsLeft = b
	return -1
a:
	H = 0
	goto g
m:
	if d == 38 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if 0 <= au {
		goto a
	}
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	ar = 38
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ar)
	goto a
b:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
e:
	am = k
	an = 0
	goto w
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, u, aV)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX < 0 {
		goto d
	}
	goto h
n:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aw == 35 {
		goto A
	}
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(aG)
	i = 10885312
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v == 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if base.B2i32(w == 0)|base.B2i32(w != P) != 0 {
		A = w
		B = P
		goto j
	}
	x = c + 2
	y = v + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if j == 0 {
		A = j
		B = z
		goto j
	}
	Q = 1
	if j == z {
		x = x + Q
		y = y + Q
		goto C
	}
	A = j
	B = z
j:
	if A-B != 0 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if R == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, R, aH)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
A:
	if e < 3 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ax|32 != 120 {
		goto E
	}
	if e == 3 {
		goto c
	}
	L = 3
	q = 0
	r = e - L
	s = c + L
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		u = q
		goto k
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32((g-48)&255) < 10 {
		t = -48
		goto l
	}
	if uint32((g-65)&255) < 6 {
		t = -55
		goto l
	}
	if 5 < uint32((g-97)&255) {
		goto c
	}
	t = -87
l:
	N = 1
	q = t + g + q<<4
	r = r - N
	s = s + N
	goto F
c:
	h = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ay <= h {
		goto H
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	aB = m.T0[O].(func(*base.Module, int32, int32) int32)(m, az, aA)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if 0 <= aB {
		h = h + 1
		goto G
	}
	goto d
k:
	if uint32(u) < 1114112 {
		goto z
	}
	goto c
E:
	I = 2
	f = 0
	o = e - I
	p = c + I
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		u = f
		goto k
	}
	if 429496729 < uint32(f) {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 9 < uint32((J-48)&255) {
		goto c
	}
	K = 1
	f = f*10 + J - 48
	o = o - K
	p = p + K
	goto I
H:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	aE = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 59, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE < 0 {
		goto d
	}
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = S + 1
	aL = 59
	*(*uint8)(unsafe.Add(a, uint32(S+c))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(c+aM))) = uint8(aN)
	C = c
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = T - 1
	if T == 0 {
		goto K
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	U = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if U == 0 {
		C = C + 1
		goto J
	}
	H = U
	goto g
D:
	i = i + 8
	goto B
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto a
o:
	l = V
	D = W
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = aT ^ X*16843009
	Z = -2139062144
	if (16843008-Y|Y)&Z != Z {
		ad = l
		ae = D
		goto r
	}
	aa = 4
	ab = l + aa
	E = D - aa
	if 3 < uint32(E) {
		l = ab
		D = E
		goto L
	}
	ac = ab
	F = E
	goto p
t:
	ai = n
	goto u
v:
	if base.B2i32(d != 35)|base.B2i32(k <= 2) != 0 {
		goto a
	}
	goto e
f:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aq
	if an == aq {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	a4 = 38
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a4)
	goto a
	goto f
}
func Fn8492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, b, X, Y, Z, aa, o, f, d, C, D, ab, k, E, p, ac int32
	var q, F, G, H, l, n, r, h, s, ad, ae, I, J, K, t, e int32
	var L, af, ag, ah, ai, aj, ak, al, g, am, an, ao, ap, N, u, aq int32
	var ar, v, as, at, w, au, av, aw, x, O, ax, ay, i, P, az, aA int32
	var Q, y, R, aB, aC, aD, z, S, aE, aF, j, T, aG, aH, A, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, U, aR, aS, aT, B, aU, aV, V int32
	var aW, aX int32
	W = m.G0
	b = W - 16
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	m.StepsLeft = c - 1
	Z = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	o = l0
	f = l1 + 3
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != 3 {
		goto l
	}
	if l3 == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch aO {
	case 0:
		goto h
	default:
	case 2:
		goto m
	}
	m.StepsLeft = c - 1
	aS = Fn8421(m, l2, b+12, b+8, 3)
	a = m.M
	c = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = 66
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(aU)
	aV = 10267
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aV)
	V = B + 3
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	o = o + 4
	f = f - 1
	goto k
l:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(d) <= 1119 {
		k = d<<1 + 10919376
		goto f
	}
	if d == 8254 {
		goto o
	}
	C = d << 1
	if uint32(d+-8192) <= 4351 {
		k = C + 10905232
		goto f
	}
	if uint32(d-19968) <= 20991 {
		k = C + 10890384
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	if uint32(d) < uint32(D) {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, _consts[170]))
	if uint32(ab) <= uint32(d) {
		goto i
	}
	k = (d-D)<<1 + 10972304
f:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if E != 0 {
		q = E
		goto j
	}
p:
	switch d - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if d == 0 {
		goto t
	}
	if d == 165 {
		goto u
	}
	if d == 65340 {
		goto v
	}
	if d != 65293 {
		goto w
	}
	e = 8541
b:
	L = 0
	if e|base.B2i32(d == L) == L {
		goto x
	}
	if uint32(e) <= 127 {
		goto y
	}
	if uint32(e-160) <= 63 {
		goto z
	}
	if uint32(e) <= 37502 {
		goto A
	}
	if 65536 <= uint32(e) {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aK
	m.StepsLeft = c - 1
	Fn8668(m, d, 4534, l2)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	goto d
g:
	e = t
	goto b
e:
	n = 11553
	r = 10972768
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if n == 11647 {
		goto D
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if ae != d {
		goto E
	}
	e = n
	goto b
j:
	F = 65535
	G = q & F
	H = 32640
	if uint32(H) < uint32((q+H)&F) {
		t = G
		goto g
	}
	l = G
	goto e
i:
	p = d - 57344
	if 1879 < uint32(p) {
		goto p
	}
	ac = base.I32_div_u_s(p&65535, int32(94))
	q = ac*162 + p + 32545
	goto j
o:
	l = 65662
	goto e
v:
	e = 8512
	goto b
s:
	e = 8780
	goto b
r:
	e = 8562
	goto b
q:
	e = 8561
	goto b
t:
	e = d
	goto b
u:
	l = 65628
	goto e
w:
	if d != 8741 {
		l = 0
		goto e
	}
	e = 8514
	goto b
F:
	I = 65535
	J = 94
	K = base.I32_div_u_s(h&I, J)
	t = (h - K*J + K<<8 + 31009) & I
	goto g
D:
	h = 0
	s = 10973296
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h == 376 {
		t = l
		goto g
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if d == ad {
		goto F
	}
	h = h + 1
	s = s + 2
	goto G
E:
	n = n + 1
	r = r + 2
	goto C
x:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ag
	m.StepsLeft = c - 1
	Fn8668(m, d, 4534, l2)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	goto d
y:
	m.StepsLeft = c - 1
	ak = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch am {
	case 0:
		u = g
		goto H
	default:
	case 2:
		goto I
	}
	ao = 66
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ao)
	ap = 10267
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ap)
	N = g + 3
J:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	u = N
H:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 1
	goto d
I:
	an = 15
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(an)
	N = g + 1
	goto J
z:
	m.StepsLeft = c - 1
	aq = Fn8421(m, l2, b+12, b+8, f-2)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if as != 2 {
		goto K
	}
	w = v
L:
	au = e & 127
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 1
	goto d
K:
	at = 14
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	w = v + 1
	goto L
A:
	m.StepsLeft = c - 1
	av = Fn8421(m, l2, b+12, b+8, f+2)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if O == 2 {
		goto M
	}
	i = x
	P = O
N:
	if P != 3 {
		goto O
	}
	y = i
P:
	R = 8
	aB = e<<(uint(R)%32) | int32(uint32(e&65280)>>(uint(R)%32))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 2
	goto d
M:
	ax = 15
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = x + 1
	P = ay
	goto N
O:
	az = 66
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(az)
	aA = 9243
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aA)
	Q = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Q
	y = i + Q
	goto P
B:
	m.StepsLeft = c - 1
	aC = Fn8421(m, l2, b+12, b+8, f+1)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if S == 2 {
		goto Q
	}
	j = z
	T = S
R:
	if T != 1 {
		goto S
	}
	A = j
T:
	aI = e & 127
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 1
	goto d
Q:
	aE = 15
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = z + 1
	T = aF
	goto R
S:
	aG = 74
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(aG)
	aH = 10267
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	A = j + 3
	goto T
m:
	m.StepsLeft = c - 1
	aP = Fn8421(m, l2, b+12, b+8, 1)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = 15
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aR)
	V = U + 1
	goto n
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var s, A, f, c, b, n, g, h, k, B, o, t, l, i, u, v int32
	var p, w, x, y, e, q, r, z, d int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s + A
	c = s
	b = l2
a:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if base.B2i32(uint32(l2+l3<<2) <= uint32(b))|base.B2i32(uint32(f) <= uint32(c)) == 0 {
		goto i
	}
	p = c
	w = b
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f - p
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.StepsLeft = j
	return (w - l2) >> 2
c:
	c = n
	b = b + 4
	goto a
d:
	if 0 <= i {
		goto k
	}
	if uint32((i+95)&255) <= 62 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto c
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 93 < uint32((x-33)&255) {
		d = -1
		goto b
	}
	y = g*94 + x
	if l == 128 {
		goto n
	}
	if 19 < uint32(u) {
		goto e
	}
	d = y + 54209
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	c = c + 2
	b = b + 4
	goto a
i:
	n = c + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g == 27 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = base.I32_extend8_s(g)
	u = (i - 33) & 255
	if base.B2i32(l != 32)|base.B2i32(62 < uint32(u)) == 0 {
		goto p
	}
	if l != 128 {
		goto q
	}
	if i < 33 {
		goto d
	}
r:
	if n != f {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	v = b + 4
s:
	p = f
	w = v
	goto j
o:
	if f-n <= 1 {
		goto t
	}
	h = c + 3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch B - 36 {
	case 0:
		goto u
	default:
	case 4:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	c = c + 2
	b = b + 4
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	v = b + 4
	goto s
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	c = h
	b = b + 4
	goto a
v:
	if k&247 == 66 {
		goto w
	}
	if k != 73 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 32
	c = h
	goto a
u:
	if k&253 == 64 {
		goto x
	}
	if base.B2i32(k != 40)|base.B2i32(uint32(f) <= uint32(h)) != 0 {
		goto g
	}
	o = c + 4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if t&253 == 64 {
		goto y
	}
	if t == 63 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	c = o
	b = b + 4
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 128
	c = h
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 128
	c = o
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 160
	c = o
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	c = h
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65344
	goto c
q:
	if i < 33 {
		goto d
	}
	if l == 160 {
		goto r
	}
	goto d
e:
	d = -1
	goto b
f:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(r+(q+e<<1)))))
	if z != 0 {
		d = z
		goto b
	}
	goto e
h:
	q = 10889328
	r = -66
	goto f
n:
	e = y - 3102
	if uint32(e) <= 170 {
		goto A
	}
	if uint32(e-1161) < 94 {
		goto B
	}
	if uint32(e) < 7841 {
		goto h
	}
	if 376 <= uint32(e-8305) {
		goto e
	}
	q = 10973296
	r = -16610
	goto f
A:
	switch e + -64 {
	case 0:
		d = 65340
		goto b
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	switch e - 113 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if e == 93 {
		goto G
	}
	if e != 170 {
		goto h
	}
	d = 65506
	goto b
F:
	d = 65505
	goto b
E:
	d = 65504
	goto b
G:
	d = 65293
	goto b
D:
	d = 8741
	goto b
C:
	d = 65374
	goto b
B:
	q = 10972768
	r = -2322
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65216
	goto c
}
func Fn8532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var z, S, j, d, f, A, e, h, k, t, b, B, C, u, D, E int32
	var F, G, n, v, H, o, w, I, x, T, U, J, V, p, K, L int32
	var N, O, P, l, i, W, X, Q, Y, g, R, q, r, s, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = z + S
	d = z
	f = l2
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(uint32(l2+l3<<2) <= uint32(f))|base.B2i32(uint32(j) <= uint32(d)) == 0 {
		goto m
	}
	s = d
	y = f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j - s
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.StepsLeft = c
	return (y - l2) >> 2
m:
	A = d + 1
	e = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = e & 255
	if 0 <= e {
		goto n
	}
	k = -1
	if base.B2i32(h == 128)|base.B2i32(h == 255) != 0 {
		R = k
		goto h
	}
	if A == j {
		goto o
	}
	t = d + 2
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 4294967173 <= uint32(e) {
		goto p
	}
	if uint32(b) < 48 {
		goto i
	}
q:
	if 57 < uint32(b) {
		goto d
	}
	if uint32(j) <= uint32(t) {
		goto r
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	C = d + 3
	if base.B2i32(125 < uint32((B+127)&255))|base.B2i32(uint32(j) <= uint32(C)) == 0 {
		goto s
	}
	q = k
	r = C
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	d = r
	f = f + 4
	goto l
h:
	q = R
	r = A
	goto e
n:
	R = h
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	s = j
	y = f + 4
	goto g
a:
	q = g
	r = t
	goto e
f:
	L = 255
	N = b + -64
	if base.B2i32(b == 127)|base.B2i32(6 < uint32((e+95)&L))|base.B2i32(96 < uint32(N&L)) == 0 {
		goto t
	}
	if base.B2i32(b == 127)|base.B2i32(190 < uint32(N&255)) != 0 {
		g = k
		goto a
	}
	P = h*192 + b
	l = P - 24832
	if uint32(l) < 6443 {
		goto b
	}
	i = P - 24768
	if uint32(l) <= 7870 {
		goto u
	}
	if uint32(l) < 16698 {
		goto b
	}
	if uint32(l) <= 16702 {
		goto v
	}
	if 80 < uint32(i-24080) {
		goto b
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[171]))))
	if Q == 0 {
		goto b
	}
	g = Q
	goto a
j:
	if 4294967287 < uint32(e) {
		goto w
	}
	K = -170
x:
	g = (K+h)*94 + b + 57183
	goto a
y:
	if uint32((b+1)&255) < 162 {
		goto f
	}
	goto j
i:
	if uint32(e) < 4294967288 {
		goto f
	}
	if 162 <= uint32((b+1)&255) {
		goto j
	}
	goto f
d:
	if uint32((e+86)&255) < 6 {
		goto y
	}
	goto i
p:
	if 83 < uint32((e+112)&255) {
		goto d
	}
	if 47 < uint32(b) {
		goto q
	}
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	s = t
	y = f + 4
	goto g
s:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if 9 < uint32((u-48)&255) {
		p = k
		goto c
	}
	D = 10
	E = ((h*D+b)*126 + B) * D
	if uint32((e+112)&255) <= 83 {
		goto z
	}
	n = u + E - 1687218
	if 39419 < uint32(n) {
		p = k
		goto c
	}
	v = 206
	H = 0
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = H
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v <= o {
		goto C
	}
	w = o + (v - 1)
	I = 1
	x = w >> (uint(I) % 32)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(w&2147483646<<(uint(I)%32))+uint32(_consts[172]))))
	if uint32(n) < uint32(T) {
		goto D
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1|2)+uint32(_consts[172]))))
	if uint32(n&65535) <= uint32(U) {
		J = x
		goto k
	}
	o = x + 1
	goto B
c:
	q = p
	r = d + 4
	goto e
z:
	F = u + E
	if 2924793 < uint32(F) {
		goto E
	}
	G = F - 1810682
F:
	p = G
	goto c
E:
	G = -1
	goto F
G:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[173]))))
	p = n + V
	goto c
k:
	goto G
C:
	J = -1
	goto k
D:
	v = x
	H = o
	goto A
w:
	K = -242
	goto x
t:
	if base.I32_extend8_s(b) < 0 {
		goto H
	}
	O = -64
I:
	g = h*96 + b + O + 43110
	goto a
H:
	O = -65
	goto I
b:
	if base.B2i32(base.B2i32(uint32(e) < 4294967210)|base.B2i32(uint32((e+80)&255) < 72) == 0)&base.B2i32(160 < uint32(b)) != 0 {
		g = k
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[174]))))
	g = Y
	goto a
u:
	if base.B2i32(i == 6563)|base.B2i32(i == 7679)|(base.B2i32(l == 7807)|base.B2i32(4294967282 < uint32(i-7830))) != 0 {
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[175]))))
	g = W
	goto a
v:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[176]))))
	g = X
	goto a
}
func Fn8547(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, r, f, e, n, s, i, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, o, J, j, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, d, ab, k, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, p, ao, ap, aq, ar, as int32
	var at, au, av, aw, g, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, q, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var c int32
	h = l0 << 1
	if uint32(l0) <= 1119 {
		f = h + 10919376
		goto e
	}
	if l0 == 8254 {
		n = 126
		goto j
	}
	if uint32(l0+-8192) <= 4351 {
		f = h + 10905232
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		f = h + 10890384
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[169]))
	if l0 < l {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[170]))
	if r <= l0 {
		goto g
	}
	f = (l0-l)<<1 + 10972304
e:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if e != 0 {
		goto k
	}
g:
	switch l0 - 65504 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	if l0 == 0 {
		goto o
	}
	if l0 != 165 {
		goto p
	}
	n = 92
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if s<<8 != 1024 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, n, F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		goto f
	}
d:
	c = 0
b:
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b
	return -1
s:
	m.StepsLeft = b - 1
	aV = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV < 0 {
		goto f
	}
	goto d
t:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aw<<8 != 768 {
		goto u
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 768
	q = -1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, int32(uint32(e)>>8)&127, aN)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP < 0 {
		c = q
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e&127, aR)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 <= aT {
		goto d
	}
	c = q
	goto b
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ab<<8 != 512 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	p = -1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8)&127, ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		c = p
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d&127, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 <= au {
		goto d
	}
	c = p
	goto b
x:
	if 32895 < uint32(e) {
		goto t
	}
	d = e
	goto c
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if J != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, o, X)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 <= Z {
		goto d
	}
	goto f
k:
	if 127 < uint32(e) {
		goto x
	}
	o = e
	goto i
n:
	d = 8780
	goto c
m:
	d = 8562
	goto c
l:
	d = 8561
	goto c
p:
	if l0 == 65340 {
		goto A
	}
	if l0 != 65293 {
		goto B
	}
	d = 8541
	goto c
o:
	o = l0
	goto i
q:
	i = -1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, 27, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v < 0 {
		c = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 40, x)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		c = i
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 74, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		c = i
		goto b
	}
	goto r
a:
	m.StepsLeft = b
	return 0
A:
	d = 8512
	goto c
B:
	if l0 != 8741 {
		goto s
	}
	d = 8514
	goto c
y:
	j = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, 27, K)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		c = j
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, 40, P)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R < 0 {
		c = j
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, 66, T)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 0 {
		c = j
		goto b
	}
	goto z
v:
	k = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, 27, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae < 0 {
		c = k
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, 36, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		c = k
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, 66, ak)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		c = k
		goto b
	}
	goto w
u:
	g = -1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, 27, ax)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 0 {
		c = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, 36, aB)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		c = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, 40, aF)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH < 0 {
		c = g
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, 68, aJ)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL < 0 {
		c = g
		goto b
	}
	goto h
	goto h
}
func Fn8579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c, az, aA, aB, aC, i, k, e, d, f, aD, Z, aa, aE, D int32
	var ab, r, ac, E, ad, F, ae, G, af, s, ag, H, ah, I, ai, J int32
	var aj, t, ak, K, al, L, N, am, l, g, n, O, o, u, an, aF int32
	var aG, aH, ao, p, h, v, ap, aq, ar, P, Q, R, as, aI, aJ, S int32
	var aK, aL, T, w, U, V, x, at, aM, aN, y, au, av, aO, aP, aQ int32
	var z, j, W, aR, aS, q, X, Y, aT, aU, aV, aW, A, B, C, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, aw, ax int32
	ay = m.G0
	c = ay - 16
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	m.StepsLeft = b - 1
	aB = Fn8421(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	i = l0
	k = l1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aY
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	i = ax
	k = aw
	goto q
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a0
	m.StepsLeft = b - 1
	Fn8668(m, d, 4625, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	m.StepsLeft = b - 1
	a4 = Fn8421(m, l2, c+12, c+8, e)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	aw = e
	ax = f
	goto h
r:
	e = k - 1
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	f = i + 4
	if 1114111 < uint32(d) {
		goto s
	}
	if d != 35 {
		goto t
	}
	aa = 35
	if e == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aE != 8419 {
		P = e
		Q = aa
		R = f
		goto e
	}
	l = k - 2
	g = 10596
	n = i + 8
c:
	O = 4
	o = 11557184
	u = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == u {
		goto i
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if an <= g {
		goto w
	}
x:
	o = o + 6
	u = u + 1
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aw = A
	ax = B
	goto h
f:
	m.StepsLeft = b - 1
	aR = Fn8421(m, l2, c+12, c+8, z+4)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = 63
	Y = 128
	aT = j&X | Y
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(aT)
	aU = int32(uint32(j)>>6)&X | Y
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(aU)
	aV = int32(uint32(j)>>12)&X | Y
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(aV)
	aW = int32(uint32(j)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aW)
	A = z
	B = W
	C = q + 4
	goto d
j:
	m.StepsLeft = b - 1
	aM = Fn8421(m, l2, c+12, c+8, V+3)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = 63
	av = 128
	aO = x&au | av
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(aO)
	aP = int32(uint32(x)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aP)
	aQ = int32(uint32(x)>>6)&au | av
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(aQ)
	A = V
	B = at
	C = y + 3
	goto d
k:
	if 65535 < uint32(w) {
		z = T
		j = w
		W = U
		goto f
	}
	V = T
	x = w
	at = U
	goto j
y:
	if 2047 < uint32(h) {
		T = p
		w = h
		U = v
		goto k
	}
	m.StepsLeft = b - 1
	aI = Fn8421(m, l2, c+12, c+8, p+2)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(aK)
	aL = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aL)
	A = p
	B = v
	C = S + 2
	goto d
e:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(Q)
	A = P
	B = R
	C = as + 1
	goto d
l:
	P = ap
	Q = aq
	R = ar
	goto e
m:
	if 127 < uint32(h) {
		goto y
	}
	ap = p
	aq = h
	ar = v
	goto l
z:
	if d == 169 {
		goto A
	}
	if d == 174 {
		goto B
	}
	if uint32(d-8252) <= 4701 {
		goto C
	}
	if uint32(d-127359) <= 1340 {
		goto D
	}
	if 1542 < uint32(d-1042477) {
		p = e
		h = d
		v = f
		goto m
	}
	ai = d - 983040
	J = 37
	aj = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = aj
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J <= t {
		goto G
	}
	ak = t + (J - 1)
	K = int32(uint32(ak) >> 1)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak&-2)+uint32(_consts[177]))))
	if ai < al {
		goto H
	}
	if uint32(ai) <= uint32(al) {
		L = K
		goto n
	}
	t = K + 1
	goto F
t:
	if base.B2i32(e == 0)|base.B2i32(10 <= uint32(d-48)) != 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD != 8419 {
		ap = e
		aq = d
		ar = f
		goto l
	}
	if d == 48 {
		goto I
	}
	Z = d + 10549
J:
	l = k - 2
	g = Z
	n = i + 8
	goto c
I:
	Z = 10607
	goto J
u:
	P = 0
	Q = aa
	R = f
	goto e
A:
	l = e
	g = 10677
	n = f
	goto c
B:
	l = e
	g = 10682
	n = f
	goto c
g:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if am == 0 {
		T = e
		w = d
		U = f
		goto k
	}
	l = e
	g = am
	n = f
	goto c
C:
	D = 63
	ab = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ab
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D <= r {
		goto M
	}
	ac = r + (D - 1)
	E = int32(uint32(ac) >> 1)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac&-2)+uint32(_consts[178]))))
	if d < ad {
		goto N
	}
	if uint32(d) <= uint32(ad) {
		F = E
		goto o
	}
	r = E + 1
	goto L
O:
	if F < 0 {
		V = e
		x = d
		at = f
		goto j
	}
	N = F<<1 + 11557344
	goto g
o:
	goto O
M:
	F = -1
	goto o
N:
	D = E
	ab = r
	goto K
D:
	ae = d - 65536
	G = 169
	af = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = af
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G <= s {
		goto R
	}
	ag = s + (G - 1)
	H = int32(uint32(ag) >> 1)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag&-2)+uint32(_consts[179]))))
	if ae < ah {
		goto S
	}
	if uint32(ae) <= uint32(ah) {
		I = H
		goto p
	}
	s = H + 1
	goto Q
T:
	if I < 0 {
		z = e
		j = d
		W = f
		goto f
	}
	N = I<<1 + 11557824
	goto g
p:
	goto T
R:
	I = -1
	goto p
S:
	G = H
	af = s
	goto P
U:
	if L < 0 {
		z = e
		j = d
		W = f
		goto f
	}
	N = L<<1 + 11558256
	goto g
n:
	goto U
G:
	L = -1
	goto n
H:
	J = K
	aj = t
	goto E
V:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(u) < uint32(O) {
		goto W
	}
	ao = d
X:
	p = l
	h = ao
	v = n
	goto m
i:
	goto V
Y:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	*(*int32)(unsafe.Add(a, uint32(c+O))) = aG + (g - an)
	goto i
w:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if uint32(g) <= uint32(aF) {
		goto Y
	}
	goto x
W:
	ao = aH
	goto X
}
func Fn8600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var bc, g, bd, ah, ai, aj, be, h, ak, c, b, i, Y, Q, p, al int32
	var am, an, A, Z, ao, bf, ap, q, aq, ar, as, B, at, au, r, av int32
	var aw, ax, C, D, s, R, ay, aa, l, az, bg, aA, bh, aB, e, bi int32
	var S, t, aC, aD, aE, E, ab, aF, bj, aG, u, aH, aI, aJ, F, aK int32
	var aL, v, aM, aN, aO, G, H, aP, w, T, aQ, ac, n, aR, bk, aS int32
	var bl, aT, f, bm, I, ad, J, K, U, aU, aV, bn, V, x, aW, aX int32
	var aY, L, ae, aZ, bo, a0, y, a1, a2, a3, N, a4, z, W, a5, af int32
	var o, a6, bp, a7, bq, a8, O, P, ag, a9, br, X, ba, j, k, bb int32
	bc = m.G0
	g = bc - 16
	m.G0 = g
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	aj = 1
	be = int32(uint32(ai) >> (uint(aj) % 32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(be)
	h = bd + ah
	ak = l2 + l3<<2 - 4
	c = l2
	b = ah
	i = ai & aj
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(h) <= uint32(b))|base.B2i32(uint32(ak) <= uint32(c)) != 0 {
		J = b
		K = c
		U = i
		goto p
	}
	if i == 0 {
		goto r
	}
	Y = 1
	if ak-c < 16 {
		J = b
		K = c
		U = Y
		goto p
	}
	Q = b + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	al = p - 65
	if uint32(al&255) < 26 {
		A = al
		goto c
	}
	if uint32((p-97)&255) <= 25 {
		goto s
	}
	am = 255
	if uint32((p-48)&am) <= 9 {
		goto t
	}
	an = p - 43
	if 2 < uint32(an&255) {
		A = am
		goto c
	}
	A = int32(base.Ui32(int32(16531262)) >> (uint(an<<3&248) % 32))
c:
	Z = A & 255
	if 252 <= uint32(Z) {
		goto u
	}
	if Q == h {
		X = c
		goto n
	}
	ap = b + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aq = q - 65
	if uint32(aq&255) < 26 {
		B = aq
		goto d
	}
	if uint32((q-97)&255) <= 25 {
		goto v
	}
	ar = 255
	if uint32((q-48)&ar) <= 9 {
		goto w
	}
	as = q - 43
	if 2 < uint32(as&255) {
		B = ar
		goto d
	}
	B = int32(base.Ui32(int32(16531262)) >> (uint(as<<3&248) % 32))
d:
	at = B & 255
	if base.B2i32(h == ap)|base.B2i32(251 < uint32(at)) != 0 {
		j = c
		k = ap
		goto a
	}
	au = b + 3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	av = r - 65
	if uint32(av&255) < 26 {
		C = av
		goto e
	}
	if uint32((r-97)&255) <= 25 {
		goto x
	}
	aw = 255
	if uint32((r-48)&aw) <= 9 {
		goto y
	}
	ax = r - 43
	if 2 < uint32(ax&255) {
		C = aw
		goto e
	}
	C = int32(base.Ui32(int32(16531262)) >> (uint(ax<<3&248) % 32))
e:
	D = C & 255
	if 252 <= uint32(D) {
		j = c
		k = au
		goto a
	}
	s = at<<4 | Z<<10 | int32(uint32(D)>>2)
	R = g + 14
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	aa = s & 64512
	l = c
	az = base.B2i32(ay == 0)
z:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if az == 0 {
		goto A
	}
	if aa != 56320 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	e = l + 4
f:
	if au == h {
		goto C
	}
	S = b + 4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aC = t - 65
	if uint32(aC&255) < 26 {
		E = aC
		goto g
	}
	if uint32((t-97)&255) <= 25 {
		goto D
	}
	aD = 255
	if uint32((t-48)&aD) <= 9 {
		goto E
	}
	aE = t - 43
	if 2 < uint32(aE&255) {
		E = aD
		goto g
	}
	E = int32(base.Ui32(int32(16531262)) >> (uint(aE<<3&248) % 32))
g:
	ab = E & 255
	if 252 <= uint32(ab) {
		goto F
	}
	if S == h {
		X = e
		goto n
	}
	aG = b + 5
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aH = u - 65
	if uint32(aH&255) < 26 {
		F = aH
		goto h
	}
	if uint32((u-97)&255) <= 25 {
		goto G
	}
	aI = 255
	if uint32((u-48)&aI) <= 9 {
		goto H
	}
	aJ = u - 43
	if 2 < uint32(aJ&255) {
		F = aI
		goto h
	}
	F = int32(base.Ui32(int32(16531262)) >> (uint(aJ<<3&248) % 32))
h:
	aK = F & 255
	if base.B2i32(h == aG)|base.B2i32(251 < uint32(aK)) != 0 {
		j = e
		k = aG
		goto a
	}
	aL = b + 6
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aM = v - 65
	if uint32(aM&255) < 26 {
		G = aM
		goto i
	}
	if uint32((v-97)&255) <= 25 {
		goto I
	}
	aN = 255
	if uint32((v-48)&aN) <= 9 {
		goto J
	}
	aO = v - 43
	if 2 < uint32(aO&255) {
		G = aN
		goto i
	}
	G = int32(base.Ui32(int32(16531262)) >> (uint(aO<<3&248) % 32))
i:
	H = G & 255
	if 252 <= uint32(H) {
		j = e
		k = aL
		goto a
	}
	aP = 14
	w = (ab<<8 | D<<(uint(aP)%32) | aK<<2 | int32(uint32(H)>>4)) & 65535
	T = g + aP
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	ac = w & 64512
	n = e
	aR = base.B2i32(aQ == 0)
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if aR == 0 {
		goto L
	}
	if ac != 56320 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	f = n + 4
j:
	if aL != h {
		goto N
	}
	if H&15 != 0 {
		I = f
		goto o
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bm == 0 {
		ad = f
		goto q
	}
	I = f
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = -1
	ad = I + 4
q:
	J = h
	K = ad
	U = Y
p:
	aU = 0
	if base.B2i32(U == aU)|base.B2i32(J != h) == aU {
		goto O
	}
	aV = K
P:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn<<1 + U
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - J
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = g + 16
	m.StepsLeft = d
	return (aV - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(bb)
	c = j + 4
	b = k
	i = bb
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(X))) = -1
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(ba)
	c = X + 4
	b = h
	i = ba
	goto b
r:
	P = b + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag == 38 {
		goto Q
	}
	if uint32((ag-32)&255) <= 94 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
S:
	c = c + 4
	b = P
	i = 0
	goto b
N:
	V = b + 7
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aW = x - 65
	if uint32(aW&255) < 26 {
		L = aW
		goto k
	}
	if uint32((x-97)&255) <= 25 {
		goto T
	}
	aX = 255
	if uint32((x-48)&aX) <= 9 {
		goto U
	}
	aY = x - 43
	if 2 < uint32(aY&255) {
		L = aX
		goto k
	}
	L = int32(base.Ui32(int32(16531262)) >> (uint(aY<<3&248) % 32))
k:
	ae = L & 255
	if 252 <= uint32(ae) {
		goto V
	}
	if V == h {
		X = f
		goto n
	}
	a0 = b + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	a1 = y - 65
	if uint32(a1&255) < 26 {
		N = a1
		goto l
	}
	if uint32((y-97)&255) <= 25 {
		goto W
	}
	a2 = 255
	if uint32((y-48)&a2) <= 9 {
		goto X
	}
	a3 = y - 43
	if 2 < uint32(a3&255) {
		N = a2
		goto l
	}
	N = int32(base.Ui32(int32(16531262)) >> (uint(a3<<3&248) % 32))
l:
	a4 = N & 255
	if 252 <= uint32(a4) {
		j = f
		k = a0
		goto a
	}
	z = (ae<<6 | H<<12 | a4) & 65535
	W = g + 14
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	af = z & 64512
	o = f
	a6 = base.B2i32(a5 == 0)
Y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if a6 == 0 {
		goto Z
	}
	if af != 56320 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	O = o + 4
m:
	c = O
	b = a0
	i = Y
	goto b
s:
	A = p - 71
	goto c
t:
	A = p + 4
	goto c
u:
	if Z == 255 {
		j = c
		k = Q
		goto a
	}
	ao = 0
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bf == ao {
		b = Q
		i = ao
		goto b
	}
	j = c
	k = Q
	goto a
v:
	B = q - 71
	goto d
w:
	B = q + 4
	goto d
x:
	C = r - 71
	goto e
y:
	C = r + 4
	goto e
A:
	if aa == 56320 {
		aA = 1023
		*(*int32)(unsafe.Add(a, uint32(c))) = s&aA | ay&aA<<10 + 65536
		bh = 0
		*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bh)
		e = c + 4
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bg)
	l = l + 4
	az = 1
	goto z
ab:
	aB = l + 4
	if base.B2i32(s == 38)|base.B2i32(94 < uint32((s-32)&65535)) == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	e = aB
	goto f
B:
	if aa != 55296 {
		goto ab
	}
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(s)
	e = l
	goto f
ac:
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	e = aB
	goto f
C:
	if D&3 != 0 {
		I = e
		goto o
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bi != 0 {
		I = e
		goto o
	}
	ad = e
	goto q
D:
	E = t - 71
	goto g
E:
	E = t + 4
	goto g
F:
	if D&3|base.B2i32(ab == 255) != 0 {
		j = e
		k = S
		goto a
	}
	aF = 0
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bj == aF {
		c = e
		b = S
		i = aF
		goto b
	}
	j = e
	k = S
	goto a
G:
	F = u - 71
	goto h
H:
	F = u + 4
	goto h
I:
	G = v - 71
	goto i
J:
	G = v + 4
	goto i
L:
	if ac == 56320 {
		aS = 1023
		*(*int32)(unsafe.Add(a, uint32(e))) = w&aS | aQ&aS<<10 + 65536
		bl = 0
		*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(bl)
		f = e + 4
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(bk)
	n = n + 4
	aR = 1
	goto K
ad:
	aT = n + 4
	if base.B2i32(w == 38)|base.B2i32(94 < uint32((w-32)&65535)) == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	f = aT
	goto j
M:
	if ac != 55296 {
		goto ad
	}
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(w)
	f = n
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	f = aT
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	aV = K + 4
	goto P
T:
	L = x - 71
	goto k
U:
	L = x + 4
	goto k
V:
	if H&15|base.B2i32(ae == 255) != 0 {
		j = f
		k = V
		goto a
	}
	aZ = 0
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if bo == aZ {
		c = f
		b = V
		i = aZ
		goto b
	}
	j = f
	k = V
	goto a
W:
	N = y - 71
	goto l
X:
	N = y + 4
	goto l
Z:
	if af == 56320 {
		a7 = 1023
		*(*int32)(unsafe.Add(a, uint32(f))) = z&a7 | a5&a7<<10 + 65536
		bq = 0
		*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bq)
		O = f + 4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(bp)
	o = o + 4
	a6 = 1
	goto Y
af:
	a8 = o + 4
	if base.B2i32(z == 38)|base.B2i32(94 < uint32((z-32)&65535)) == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	O = a8
	goto m
aa:
	if af != 55296 {
		goto af
	}
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(z)
	O = o
	goto m
ag:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	O = a8
	goto m
Q:
	a9 = 1
	if uint32(h) <= uint32(P) {
		b = P
		i = a9
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if br != 45 {
		b = P
		i = a9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 38
	c = c + 4
	b = b + 2
	i = 0
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	goto S
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, g, C, D, af, c, E, F, ag, G, ah, ai, aj, H, ak, al int32
	var am, an, ao, I, ap, aq, ar, as, d, t, at, au, i, av, J, aw int32
	var ax, ay, az, u, h, K, f, aA, aB, aC, n, v, L, e, aD, aE int32
	var aF, j, aG, k, w, N, aH, aI, O, P, aJ, o, aK, aL, aM, Q int32
	var R, aN, q, aO, aP, S, T, aQ, aR, r, x, aS, U, aT, V, W int32
	var y, z, aU, aV, aW, l, aX, aY, X, A, Y, Z, aa, ab, aZ, ac int32
	var s, a0, a1, a2, a3, B, a4, a5, ad, p int32
	ae = m.G0
	g = ae - 32
	m.G0 = g
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 10 {
		goto t
	}
	c = l1
	E = C
u:
	switch E & 255 {
	case 0:
		goto b
	default:
	case 6:
		goto v
	case 7:
		goto i
	case 8:
		goto w
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aa == 10 {
		goto x
	}
	ac = c
	s = aa
y:
	if s == 0 {
		goto z
	}
	if s == 8 {
		goto A
	}
	m.StepsLeft = b - 1
	a3 = Fn667(m, s)
	a = m.M
	b = m.StepsLeft
	B = a3
j:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8497877, g)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a5 != 0 {
		goto d
	}
b:
	p = 0
e:
	m.G0 = g + 32
	m.StepsLeft = b
	return p
d:
	p = 1
	goto e
f:
	if d == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad&64 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad & -97
	goto b
g:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = aB
	v = aC
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v != 0 {
		goto C
	}
	if f == d {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&64 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Z & -97
	goto f
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(av) < 2 {
		goto D
	}
	m.StepsLeft = b - 1
	J = Fn4533(m, i)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ax&64 == 0 {
		goto E
	}
	u = J
F:
	if u == 0 {
		goto f
	}
	h = u
G:
	if h == d {
		f = h
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K&96 != 0 {
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K | 32
	f = h
	goto g
l:
	if d != 0 {
		goto H
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if au != 7 {
		goto b
	}
	goto k
I:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = ar
	goto l
i:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	d = ao
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8192, 8598342, g+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	if am != 0 {
		goto d
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch an - 7 {
	case 0:
		goto i
	case 1:
		goto I
	default:
		goto b
	}
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = b - 1
	G = Fn8749(m, F+16, ag, l3, l2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	aj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aj&64 != 0 {
		goto J
	}
	H = 262
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	ak = *(*int32)(unsafe.Add(a, _consts[42]))
	if ak == 0 {
		goto b
	}
	goto d
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	c = D + 8
	E = af
	goto u
a:
	m.StepsLeft = b
	return 0
J:
	H = 6
	goto K
H:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&32 != 0 {
		goto d
	}
	if t&64 == 0 {
		goto L
	}
M:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if at == 7 {
		goto k
	}
	f = d
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t | 32
	goto M
D:
	h = i
	goto G
E:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ay - 1
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	u = az
	goto F
m:
	n = n + (aA<<1&8 ^ 24)
	v = v - 1
	goto B
C:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if L != 12 {
		goto N
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aD != 10 {
		l = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if aF != 6 {
		l = e
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	if aG&64 != 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+184))
	S = *(*int32)(unsafe.Add(a, uint32(aP+(e-j-32)>>2)))
	if S != 0 {
		z = S
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(T)+104))
	r = aR
	x = aQ * 24
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto Q
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if aS != 0 {
		goto R
	}
S:
	V = 24
	r = r + V
	x = x - V
	goto P
c:
	m.StepsLeft = b - 1
	aX = Fn8777(m, l0, l, l2, l3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto m
	}
	if f == d {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X&64 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = X & -97
o:
	A = 1
	if d == 0 {
		p = A
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y&64 != 0 {
		p = A
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -97
	p = A
	goto e
N:
	if L != 0 {
		l = n
		goto c
	}
	goto m
n:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if aU&33554431 == 0 {
		l = e
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn3277(m, aV+24, z)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	l = e
	goto c
p:
	if y == 0 {
		l = e
		goto c
	}
	z = y
	goto n
O:
	k = j
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = (e - k - 32) >> 4
	if w < 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aH <= w {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(N)+184))
	O = *(*int32)(unsafe.Add(a, uint32(aI+w<<2)))
	if O == 0 {
		R = k
		goto r
	}
	q = O
h:
	y = q
	goto p
r:
	m.StepsLeft = b - 1
	aN = Fn4370(m, R, e)
	a = m.M
	b = m.StepsLeft
	q = aN
	goto h
U:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	Q = *(*int32)(unsafe.Add(a, uint32(aM+(e-o-32)>>2)))
	if Q != 0 {
		q = Q
		goto h
	}
	R = o
	goto r
q:
	P = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aJ < P {
		q = P
		goto h
	}
	m.StepsLeft = b - 1
	o = Fn4373(m, k)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	if aK&64 != 0 {
		k = o
		goto T
	}
	goto U
V:
	y = W
	goto p
s:
	goto V
Q:
	W = 0
	goto s
R:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	if aT == e-j {
		W = U
		goto s
	}
	goto S
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	ac = ab + 8
	s = aZ
	goto y
z:
	B = 8510066
	goto j
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	B = a2 + 16
	goto j
}
func Fn9189(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, d, Y, Z, ay, az, aA, aB, aC, o, aa, p, aD, D, q, aE int32
	var aF, E, r, aG, aH, s, ab, F, e, G, aI, ac, t, H, aJ, aK int32
	var u, I, aL, aM, v, ad, w, aN, f, aO, c, aP, J, ae, aQ, aR int32
	var af, aS, aT, K, x, aU, ag, aV, ah, aW, aX, y, aY, aZ, a0, a1 int32
	var ai, a2, a3, a4, a5, a6, a7, a8, aj, a9, ak, ba, bb, bc, bd, al int32
	var be, bf, am, bg, bh, bi, bj, bk, an, l, L, N, bl, z, ao, n int32
	var bm, O, P, ap, aq, g, A, bn, bo, ar, h, bp, bq, br, bs, bt int32
	var bu, bv, as, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, at, bH int32
	var bI, bJ, bK, i, j, Q, bL, au, B, R, bM, bN, C, S, bO, bP int32
	var k, T, U, av, bQ, bR, V, W, aw, bS, bT, X, bU, bV int32
	_, _, _, _, _, _, _, _, _ = az, a7, be, bj, bq, bs, bB, bE, bU
	ax = m.G0
	d = ax - 48
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y <= 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aB = Fn4508(m, Y)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	o = l0 + 48
	aa = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aD&4 != 0 {
		goto w
	}
	E = 8
	r = aa
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == p {
		s = p
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+E))))
	if aH != 0 {
		goto y
	}
	E = E + 24
	r = r + 1
	goto x
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
v:
	if l1 == 1 {
		goto z
	}
	Z = 8396400
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	ay = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	az = Fn527(m, ay, 0, 8463750, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
z:
	Z = 8414415
	goto A
a:
	m.StepsLeft = b
	return
B:
	if l1 == 1 {
		goto C
	}
	ab = 12
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(e) < uint32(F) {
		goto D
	}
	G = e
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = aI & 4
	if ac != 0 {
		goto F
	}
	u = e
	I = e*24 + 8
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == G {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+I))))
	if aM != 0 {
		v = u
		goto k
	}
	u = u + 1
	I = I + 24
	goto G
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	goto B
w:
	D = 8
	q = aa
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == p {
		s = p
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+D))))
	if aF == 0 {
		D = D + 16
		q = q + 1
		goto H
	}
	s = q
	goto d
y:
	s = r
	goto d
C:
	ab = 8
	goto j
I:
	m.StepsLeft = b - 1
	bU = Fn506(m, al, 8463785, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
g:
	if w != 0 {
		goto J
	}
	f = 0
K:
	if f == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	if aO != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if ae&65280 != 0 {
		goto L
	}
M:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(af)+244))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	K = d + 24
	x = 0
	m.StepsLeft = b - 1
	Fn3205(m, aT, c, af, K, x, x, x, x)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if ag == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4647(m, K)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ag != 3 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+244))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+ab)))
	y = 0
	m.StepsLeft = b - 1
	Fn3205(m, aX, c, ah, K, y, y, y, y)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if aZ != 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a3&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn4647(m, d+8)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	a7 = Fn506(m, a6, 8571476, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
D:
	G = F
	goto E
f:
	w = 0
	goto g
k:
	if uint32(F) <= uint32(v) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		goto P
	}
	w = ad + v*24
	goto g
F:
	t = e
	H = e<<4 | 8
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == G {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+H))))
	if aK != 0 {
		v = t
		goto k
	}
	t = t + 1
	H = H + 16
	goto Q
P:
	w = ad + v<<4
	goto g
J:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	f = aN
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
	goto M
n:
	if am&2 != 0 {
		goto R
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	bE = Fn4551(m, bD, d+24)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
h:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	at = bG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		goto S
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bI&-1008 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn4647(m, d+8)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(j) < uint32(i) {
		goto T
	}
	Q = j
U:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = bL & 4
	if au != 0 {
		goto V
	}
	C = j
	S = j*24 + 8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == Q {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+S))))
	if bP != 0 {
		k = C
		goto p
	}
	C = C + 1
	S = S + 24
	goto W
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aj&1 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	am = aj
	goto n
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	am = a0
	goto n
O:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto m
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		goto Y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb&-1008 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn4647(m, d+8)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[180]))
	if l1 != 1 {
		goto I
	}
	m.StepsLeft = b - 1
	be = Fn506(m, al, 8463826, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
Y:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto q
R:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	switch bg - 4 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4647(m, d+24)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bv - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		goto ab
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bx&-1008 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
r:
	m.StepsLeft = b - 1
	Fn4647(m, d+8)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	bB = Fn506(m, bA, 8635671, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
aa:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	if 57 < L {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if L <= 47 {
		goto ac
	}
ad:
	z = l + 16
	ao = d + 44
	n = 0
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	O = base.B2i32(bm == 45)
	P = int32(*(*int8)(unsafe.Add(a, uint32(z+O))))
	if base.B2i32(P == 48)&base.B2i32(2 <= uint32(N)) != 0 {
		h = n
		goto c
	}
	ap = N - O
	aq = 10
	if base.B2i32(aq < ap)|base.B2i32(ap == aq)&base.B2i32(51 <= P) != 0 {
		h = n
		goto c
	}
	g = P - 48
	A = O + 1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = g
	if N == A {
		goto af
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z+A))))
	ar = (bo - 48) & 255
	if 9 < uint32(ar) {
		h = n
		goto c
	}
	g = g*10 + ar
	A = A + 1
	goto ae
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bj = Fn4553(m, bh, bi, d+24)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto h
e:
	m.StepsLeft = b - 1
	bs = Fn4537(m, an, l, d+24)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto h
ac:
	if L != 45 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if uint32((bl-58)&255) < 246 {
		goto e
	}
	goto ad
ag:
	if h == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	bq = Fn4553(m, an, bp, d+24)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto h
c:
	goto ag
af:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bn == 45 {
		goto ah
	}
	if g < 0 {
		h = n
		goto c
	}
ai:
	h = 1
	goto c
ah:
	if g-1 < 0 {
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0 - g
	goto ai
ab:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto r
S:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto o
s:
	goto j
T:
	Q = i
	goto U
i:
	goto s
p:
	if uint32(i) <= uint32(k) {
		goto i
	}
	if au != 0 {
		goto aj
	}
	V = k
	W = k*24 + 32
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == i-1 {
		goto t
	}
	aw = V + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS+W))))
	if bT == 0 {
		V = aw
		W = W + 24
		goto ak
	}
	X = aw
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	goto s
V:
	B = j
	R = j<<4 | 8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == Q {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+R))))
	if bN != 0 {
		k = B
		goto p
	}
	B = B + 1
	R = R + 16
	goto al
t:
	X = i
	goto u
aj:
	T = k
	U = k<<4 + 24
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == i-1 {
		goto t
	}
	av = T + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+U))))
	if bR == 0 {
		T = av
		U = U + 16
		goto am
	}
	X = av
	goto u
}
func Fn9427(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, c, ax, ay, az, N, O, r, s, aA, aB, P, l, h, i, t int32
	var u, Q, R, S, v, T, U, V, f, aC, aD, W, w, x, X, Y int32
	var Z, y, aa, ab, aE, aF, aG, aH, aI, ac, j, k, aJ, ad, aK, ae int32
	var aL, aM, af, aN, ag, aO, d, aP, ah, aQ, aR, z, A, aS, ai, B int32
	var aj, n, o, aT, ak, aU, aV, al, C, am, D, E, aW, aX, aY, an int32
	var aZ, a0, F, G, a1, ao, H, ap, p, q, a2, aq, a3, a4, ar, I int32
	var as, J, K, a5, a6, a7, a8, a9, ba, bb, bc, at, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, e, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, g, by, bz, bA, au, bB, bC, bD, av, L, bE int32
	_, _, _, _, _, _, _, _, _ = aF, aP, aQ, aY, aZ, a9, bg, bk, bw
	aw = m.G0
	c = aw - 112
	m.G0 = c
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 108
	m.StepsLeft = b - 1
	ay = Fn709(m, ax, 8478768, c - -64)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == -1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[34]))
	if N != 0 {
		goto q
	}
	O = 12716208
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	if r == 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto t
	}
u:
	O = r + 32
	goto r
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
c:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	br = Fn9372(m, bm, bn, bo, bp, bq)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto v
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if g == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if by != g+16 {
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bz&64 != 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	au = bA - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
d:
	if e == 0 {
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bC&64 != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	av = bD - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto b
	}
	L = e
	goto f
w:
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bj
	m.StepsLeft = b - 1
	bk = Fn9380(m, c+92)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = 0
	goto c
x:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bi
	e = 0
	goto c
y:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = be
	bf = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	bg = Fn527(m, bf, 0, 8591991, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
g:
	aP = 12724104
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah == 0 {
		goto z
	}
	z = ah
A:
	A = *(*int32)(unsafe.Add(a, _consts[183]))
	aS = *(*int32)(unsafe.Add(a, _consts[184]))
	ai = *(*int32)(unsafe.Add(a, uint32(A+(aS|z)<<2)))
	if ai == -1 {
		goto i
	}
	B = ai + A
	aj = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aj == d {
		D = B
		goto j
	}
	n = B
	o = aj
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aT != z) != 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ak != aU {
		goto k
	}
	m.StepsLeft = b - 1
	aV = Fn10583(m, o+16, d+16, ak)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		D = n
		goto j
	}
k:
	al = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if al == -1 {
		goto i
	}
	C = al + A
	am = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if am != d {
		n = C
		o = am
		goto B
	}
	D = C
j:
	E = D
C:
	if E != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if aX != 1 {
		goto l
	}
	aY = 12724424
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an == 0 {
		goto E
	}
	F = an
F:
	G = *(*int32)(unsafe.Add(a, _consts[186]))
	a1 = *(*int32)(unsafe.Add(a, _consts[187]))
	ao = *(*int32)(unsafe.Add(a, uint32(G+(a1|F)<<2)))
	if ao == -1 {
		goto m
	}
	H = ao + G
	ap = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ap == d {
		J = H
		goto n
	}
	p = H
	q = ap
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(a2 != F) != 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq != a3 {
		goto o
	}
	m.StepsLeft = b - 1
	a4 = Fn10583(m, q+16, d+16, aq)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		J = p
		goto n
	}
o:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ar == -1 {
		goto m
	}
	I = ar + G
	as = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if as != d {
		p = I
		q = as
		goto G
	}
	J = I
n:
	K = J
H:
	if K == 0 {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = a5
	m.StepsLeft = b - 1
	a6 = Fn9380(m, c+92)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		e = d
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	a8 = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	a9 = Fn527(m, a8, 0, 8411277, c+16)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bb&64 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	at = bc - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		L = d
		goto f
	}
	goto b
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	if aJ&8 == 0 {
		goto J
	}
K:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[185])))
	if aK == 1 {
		goto L
	}
M:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	m.StepsLeft = b - 1
	af = Fn9564(m, aL, aM, c+88, 2, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if af == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ag + 16
	aO = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aO
	d = af
	goto g
p:
	if l == 0 {
		goto N
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	i = l + 16
	if uint32(h) < 8 {
		j = i
		k = h
		goto e
	}
	t = i
	u = 8682340
	Q = 7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R == S {
		goto P
	}
	U = R - S
Q:
	if U != 0 {
		j = i
		k = h
		goto e
	}
	V = 0
	m.StepsLeft = b - 1
	f = Fn9564(m, i, h, V, 2, V)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if f == 0 {
		j = i
		k = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(aD) < 8 {
		d = f
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = W
	x = 8682340
	X = 7
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Y == Z {
		goto S
	}
	ab = Y - Z
T:
	if ab != 0 {
		d = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = W
	aE = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	aF = Fn527(m, aE, 0, 8713283, c+48)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aH&64 != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = aI - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto b
	}
	L = f
	goto f
q:
	P = N
U:
	l = P
	goto p
V:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+104))
	P = aB
	goto U
s:
	l = 0
	goto p
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA != 1 {
		goto V
	}
	goto u
N:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	j = 8762000
	k = 0
	goto e
P:
	v = 1
	T = Q - v
	if T != 0 {
		t = t + v
		u = u + v
		Q = T
		goto O
	}
	U = 0
	goto Q
S:
	y = 1
	aa = X - y
	if aa != 0 {
		w = w + y
		x = x + y
		X = aa
		goto R
	}
	ab = 0
	goto T
J:
	m.StepsLeft = b - 1
	ad = Fn4501(m, 12724104, j, k)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto K
L:
	m.StepsLeft = b - 1
	ae = Fn4501(m, 12724424, j, k)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto M
z:
	m.StepsLeft = b - 1
	aQ = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = aR
	goto A
i:
	E = 0
	goto C
D:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aW
	e = d
	goto c
E:
	m.StepsLeft = b - 1
	aZ = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = a0
	goto F
m:
	K = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto l
v:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	bv = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	bw = Fn527(m, bv, 0, 8592806, c+32)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn9555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, a2, c, g, a3, ap, aq, ar, as, a4, a5, a6, at, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, s, t, bh, bi, au, U, bj, av, bk int32
	var bl, bm, V, aw, W, bn, ax, d, e, w, bo, ay, x, X, y, bp int32
	var az, z, Y, A, bq, Z, B, aa, C, br, aA, aB, h, i, u, bs int32
	var D, ab, bt, aC, aD, aE, aF, ac, aG, ad, l, n, E, aH, bu, aI int32
	var aJ, F, bv, bw, o, aK, bx, G, ae, aL, aM, by, bz, bA, af, H int32
	var bB, aN, I, ag, J, bC, aO, K, ah, L, bD, ai, N, aj, O, bE int32
	var aP, aQ, j, k, v, bF, P, ak, bG, aR, aS, aT, aU, al, aV, am int32
	var p, q, Q, aW, bH, aX, aY, R, bI, bJ, r, aZ, bK, S, an, a0 int32
	var a1, bL, bM, bN, ao, bO, bP, f int32
	_, _, _, _, _, _ = ba, bc, bh, bl, bz, bM
	T = 0
	a2 = m.G0
	c = a2 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l5))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T
	g = l0 + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = c + 76
	aq = c + 68
	ar = 1
	as = l2 ^ ar
	m.StepsLeft = b - 1
	a4 = Fn9556(m, g, a3, ap, aq, as, T, ar)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = 1
	m.StepsLeft = b - 1
	a7 = Fn9556(m, g, a6, ap, aq, as, at, at)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != -1 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if a9 == -2 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	m.StepsLeft = b - 1
	bc = Fn4445(m, l5, 0, 8405229, c+48)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	f = -1
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
h:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bf = Fn9557(m, g, be, l1, l2, l3, c - -64, c+72)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ax != 0 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(d) < 4 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+76))
	w = 0
	if base.B2i32(e&3 == w)|base.B2i32(d == w) == w {
		goto r
	}
	h = e
	i = d
	u = base.B2i32(d != w)
e:
	if u == 0 {
		goto i
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(122 == bs)|base.B2i32(uint32(i) < 4) == 0 {
		goto s
	}
	aG = h
	ad = i
t:
	if ad == 0 {
		goto i
	}
	l = aG
	n = ad
c:
	E = l
	aH = n
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 122 == bu {
		goto v
	}
	aI = 1
	aJ = aH - aI
	if aJ != 0 {
		E = E + aI
		aH = aJ
		goto u
	}
i:
	F = 0
w:
	if base.B2i32(F == 0)|base.B2i32(d+e-F < 2) != 0 {
		goto j
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(F)+1)))
	if bv != 28777 {
		goto j
	}
	bw = m.G0
	o = bw - 16
	m.G0 = o
	m.StepsLeft = b - 1
	aK = Fn9558(m, l0, l1, l2, l3, o+12, l5)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aK != -1 {
		goto x
	}
y:
	af = -1
k:
	m.G0 = o + 16
	f = af
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	ba = Fn4445(m, l5, 0, 8450252, c+32)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = -1
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+236)))
	if t&224 == 128 {
		goto z
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	U = 0
	if base.B2i32(au&1 == U)|(base.B2i32(t&96 == U)|t&128) == U {
		goto A
	}
	if au&1 == 0 {
		W = t
		goto l
	}
	V = t
B:
	aw = 0
	if V&128 == aw {
		f = aw
		goto b
	}
	W = V
l:
	bn = W | 4
	*(*uint16)(unsafe.Add(a, uint32(s)+236)) = uint16(bn)
	f = 0
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	m.StepsLeft = b - 1
	bh = Fn4445(m, l5, 0, 8446858, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = -1
	goto b
A:
	m.StepsLeft = b - 1
	bj = Fn4501(m, s+36, 8480220, 14)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	bl = Fn4445(m, l5, 0, 8534536, c+16)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	f = -1
	goto b
C:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(s)+236)))
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[189])))
	if bk != 0 {
		V = av
		goto B
	}
	W = av
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ax
	f = -1
	goto b
g:
	m.StepsLeft = b - 1
	bO = Fn9558(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	f = bO
	goto b
j:
	H = 0
	if base.B2i32(e&3 == H)|base.B2i32(d == H) == H {
		goto D
	}
	j = e
	k = d
	v = base.B2i32(d != H)
f:
	if v == 0 {
		goto m
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(116 == bF)|base.B2i32(uint32(k) < 4) == 0 {
		goto E
	}
	aV = j
	am = k
F:
	if am == 0 {
		goto m
	}
	p = aV
	q = am
d:
	Q = p
	aW = q
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if 116 == bH {
		goto H
	}
	aX = 1
	aY = aW - aX
	if aY != 0 {
		Q = Q + aX
		aW = aY
		goto G
	}
m:
	R = 0
I:
	if base.B2i32(R == 0)|base.B2i32(d+e-R < 2) != 0 {
		goto g
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(R)+1)))
	if bI != 29281 {
		goto g
	}
	bJ = m.G0
	r = bJ - 16
	m.G0 = r
	m.StepsLeft = b - 1
	aZ = Fn9558(m, l0, l1, l2, l3, r+12, l5)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aZ != -1 {
		goto J
	}
K:
	ao = -1
n:
	m.G0 = r + 16
	f = ao
	goto b
r:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bo == 122 {
		goto L
	}
	ay = 1
	x = d - ay
	X = 0
	y = e + ay
	if base.B2i32(y&3 == X)|base.B2i32(x == X) != 0 {
		h = y
		i = x
		u = base.B2i32(x != X)
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bp == 122 {
		l = y
		n = x
		goto c
	}
	az = 2
	z = d - az
	Y = 0
	A = e + az
	if base.B2i32(A&3 == Y)|base.B2i32(z == Y) != 0 {
		h = A
		i = z
		u = base.B2i32(z != Y)
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bq == 122 {
		l = A
		n = z
		goto c
	}
	Z = 3
	B = d - Z
	aa = 0
	C = e + Z
	if base.B2i32(C&Z == aa)|base.B2i32(B == aa) != 0 {
		h = C
		i = B
		u = base.B2i32(B != aa)
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if br == 122 {
		l = C
		n = B
		goto c
	}
	aA = 4
	aB = d - aA
	h = e + aA
	i = aB
	u = base.B2i32(aB != 0)
	goto e
L:
	l = e
	n = d
	goto c
s:
	D = h
	ab = i
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	aC = bt ^ 2054847098
	aD = -2139062144
	if (16843008-aC|aC)&aD != aD {
		l = D
		n = ab
		goto c
	}
	aE = 4
	aF = D + aE
	ac = ab - aE
	if 3 < uint32(ac) {
		D = aF
		ab = ac
		goto M
	}
	aG = aF
	ad = ac
	goto t
v:
	F = E
	goto w
x:
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = G
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(G)+236)))
	if l2 != 0 {
		goto N
	}
	aL = 0
O:
	aM = ae&65407 | aL
	*(*uint16)(unsafe.Add(a, uint32(G)+236)) = uint16(aM)
	if ae&32 != 0 {
		af = aK
		goto k
	}
	if ae&8 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l0 + 16
	m.StepsLeft = b - 1
	bz = Fn4445(m, l5, 4096, 8476600, o)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto y
N:
	aL = 128
	goto O
P:
	by = aM&65439 | 32
	*(*uint16)(unsafe.Add(a, uint32(G)+236)) = uint16(by)
	af = 0
	goto k
D:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bB == 116 {
		goto Q
	}
	aN = 1
	I = d - aN
	ag = 0
	J = e + aN
	if base.B2i32(J&3 == ag)|base.B2i32(I == ag) != 0 {
		j = J
		k = I
		v = base.B2i32(I != ag)
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bC == 116 {
		p = J
		q = I
		goto d
	}
	aO = 2
	K = d - aO
	ah = 0
	L = e + aO
	if base.B2i32(L&3 == ah)|base.B2i32(K == ah) != 0 {
		j = L
		k = K
		v = base.B2i32(K != ah)
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bD == 116 {
		p = L
		q = K
		goto d
	}
	ai = 3
	N = d - ai
	aj = 0
	O = e + ai
	if base.B2i32(O&ai == aj)|base.B2i32(N == aj) != 0 {
		j = O
		k = N
		v = base.B2i32(N != aj)
		goto f
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bE == 116 {
		p = O
		q = N
		goto d
	}
	aP = 4
	aQ = d - aP
	j = e + aP
	k = aQ
	v = base.B2i32(aQ != 0)
	goto f
Q:
	p = e
	q = d
	goto d
E:
	P = j
	ak = k
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	aR = bG ^ 1953789044
	aS = -2139062144
	if (16843008-aR|aR)&aS != aS {
		p = P
		q = ak
		goto d
	}
	aT = 4
	aU = P + aT
	al = ak - aT
	if 3 < uint32(al) {
		P = aU
		ak = al
		goto R
	}
	aV = aU
	am = al
	goto F
H:
	R = Q
	goto I
J:
	S = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = S
	an = int32(*(*uint16)(unsafe.Add(a, uint32(S)+236)))
	if l2 != 0 {
		goto S
	}
	a0 = 0
T:
	a1 = an&65407 | a0
	*(*uint16)(unsafe.Add(a, uint32(S)+236)) = uint16(a1)
	if an&64 != 0 {
		ao = aZ
		goto n
	}
	if an&8 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = l0 + 16
	m.StepsLeft = b - 1
	bM = Fn4445(m, l5, 4096, 8476478, r)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto K
S:
	a0 = 128
	goto T
U:
	bL = a1&65439 | 64
	*(*uint16)(unsafe.Add(a, uint32(S)+236)) = uint16(bL)
	ao = 0
	goto n
}
func Fn9804(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aq, l, B, C, ar, D, E, F, G, H, I, J, as, f, t int32
	var e, K, at, au, L, av, n, aw, ax, ay, g, az, N, O, P, aA int32
	var u, Q, aB, o, aC, aD, R, h, S, T, i, aE, U, V, v, w int32
	var W, X, aF, aG, Y, p, Z, q, aa, ab, aH, ac, ad, aI, ae, j int32
	var aJ, af, ag, ah, aK, x, ai, aL, r, aM, aN, aO, aP, aj, aQ, aR int32
	var aS, c, aT, ak, al, am, aU, y, an, aV, aW, k, ao, aX, aY, z int32
	var A, aZ, ap, a0, d, a1, a2, a3, a4 int32
	var a5, a6, a7, a8 int64
	_, _ = aN, a3
	s = 0
	aq = m.G0
	l = aq - 16
	m.G0 = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(B) {
		goto j
	}
	if B == 0 {
		f = s
		goto d
	}
	E = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 8 {
		goto k
	}
	if F == 1 {
		f = s
		goto d
	}
	G = 9
	H = 19
	I = E
	J = 1
l:
	m.StepsLeft = b - 1
	Fn672(m, G, J, 0, H, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if e == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 0 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aw&16 == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t-12)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	g = Fn795(m, ax, ay, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if N&65280 == 0 {
		o = g
		goto h
	}
	if N&255 == 10 {
		goto n
	}
	u = g
o:
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
	o = u
h:
	a5 = *(*int64)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l1))) = a5
	goto a
j:
	C = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		D = 0
		G = C
		H = s
		I = D
		J = D
		goto l
	}
b:
	m.StepsLeft = b
	return
k:
	f = E
	goto d
m:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if K != 0 {
		goto p
	}
q:
	L = 0
	m.StepsLeft = b - 1
	Fn4470(m, L, 8425164, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto a
p:
	at = *(*int32)(unsafe.Add(a, uint32(K)+16))
	au = *(*int32)(unsafe.Add(a, _consts[190]))
	if at == au {
		goto a
	}
	goto q
g:
	if f == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(R)+16))
	S = t - 12
	if n != 0 {
		goto s
	}
	T = S
t:
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	if h != i {
		goto u
	}
	ac = R
	ad = h
v:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ad != aI {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae < 16 {
		goto e
	}
	j = ae + ac
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aJ == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if af&65280 == 0 {
		r = j
		goto i
	}
	if af&255 == 10 {
		goto w
	}
	x = j
x:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
	r = x
i:
	a6 = *(*int64)(unsafe.Add(a, uint32(r)))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(l1))) = a6
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = O + 8
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(O)+17)))
	if aA == 0 {
		o = P
		goto h
	}
	u = P
	goto o
r:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8450807, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto a
y:
	a2 = *(*int32)(unsafe.Add(a, _consts[190]))
	m.StepsLeft = b - 1
	a3 = Fn506(m, a2, 8496625, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto a
e:
	aN = 12716212
	aO = *(*int32)(unsafe.Add(a, _consts[191]))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, _consts[191])) = aP
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	m.StepsLeft = b - 1
	c = m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aj, aQ, 0, e+8, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[191])) = aO
	if c != l {
		goto z
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aW != 10 {
		d = c
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if ao == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao - 1
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if ap&65280 == 0 {
		d = c
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
	d = c
c:
	a8 = *(*int64)(unsafe.Add(a, uint32(d)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(l1))) = a8
	goto a
s:
	T = n + 20
	goto t
u:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aE&1 != 0 {
		goto B
	}
	Y = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(p == i)
	if p == i {
		q = Z
		goto f
	}
	if p != 0 {
		Y = p
		goto C
	}
	q = Z
f:
	aa = q
D:
	if aa == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ac = ab
	ad = aH
	goto v
B:
	U = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if U == 0 {
		goto E
	}
	V = U + 1
	v = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = V - 1
	W = 0
	X = base.B2i32(w != W)
	if w == W {
		q = X
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+288))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	if aG != i {
		V = w
		v = v + 4
		goto F
	}
	q = X
	goto f
E:
	aa = 0
	goto D
w:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = ag + 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aK == 0 {
		r = ah
		goto i
	}
	x = ah
	goto x
z:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak&65280 == 0 {
		d = c
		goto c
	}
	if ak&255 == 10 {
		goto G
	}
	y = c
H:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
	d = y
	goto c
G:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = al + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if aU == 0 {
		d = am
		goto c
	}
	y = am
	goto H
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	d = c
	goto c
}
func Fn9955(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, d, aJ, aK, L, k, aL, l, x, aM, aN, y, aO, N, n, aP int32
	var O, aQ, P, aR, Q, aS, R, o, S, T, aT, U, V, W, c, X int32
	var aU, aV, z, A, aW, Y, B, Z, p, q, aX, aa, aY, aZ, ab, C int32
	var ac, D, f, ad, ae, a0, af, ag, ah, g, a1, a2, E, F, ai, a3 int32
	var a4, r, aj, ak, a5, al, am, a6, a7, an, a8, s, ao, ap, a9, aq int32
	var ar, ba, bb, as, bc, bd, be, bf, bg, G, bh, at, bi, bj, bk, t int32
	var bl, bm, au, av, e, aw, bn, ax, bo, ay, bp, bq, az, aA, br, bs int32
	var bt, aB, bu, bv, bw, aC, u, H, I, aD, J, h, i, K, bx, by int32
	var aE, aF, aG, v, w, bz, bA, bB, bC, bD, bE, bF, bG, j, bH, bI int32
	var aH, bJ int32
	_, _ = aU, bE
	aI = m.G0
	d = aI - 32
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, _consts[192]))
	switch aJ {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
u:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	aR = P ^ 1
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(aR)
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[195])))
	aS = P | Q
	*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(aS)
	R = *(*int32)(unsafe.Add(a, _consts[197]))
	if R == 0 {
		goto v
	}
	e = R
w:
	aw = e + 16
	m.StepsLeft = b - 1
	bn = Fn10591(m, aw, 8614321)
	a = m.M
	b = m.StepsLeft
	ax = bn + aw
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bo != 0 {
		goto x
	}
	ay = 0
y:
	if ay == 0 {
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bp&64 != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	az = bq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto d
	}
	aA = e
z:
	m.StepsLeft = b - 1
	Fn4930(m, aA)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[197])) = 0
h:
	m.StepsLeft = b - 1
	bs = Fn9959(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != -1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[192])) = 1
	j = *(*int32)(unsafe.Add(a, _consts[197]))
	if j == 0 {
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bH&64 != 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = bI - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, _consts[197])) = 0
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	L = Fn325(m, 8471629, 20)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto C
	}
	k = 0
D:
	aL = *(*int32)(unsafe.Add(a, _consts[198]))
	if aL|base.B2i32(k == 0) != 0 {
		goto k
	}
	l = -128
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto F
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	if x != 0 {
		goto G
	}
H:
	l = l + 4
	goto E
t:
	m.StepsLeft = b - 1
	Fn9956(m, 8, 8580705)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
C:
	k = L + 16
	goto D
k:
	m.StepsLeft = b - 1
	N = Fn325(m, 8471578, 25)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto I
	}
	n = 0
J:
	aP = *(*int32)(unsafe.Add(a, _consts[200]))
	if aP|base.B2i32(n == 0) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	O = Fn10665(m, n, 12618608)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[200])) = O
	if O != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8592019, d+16)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, _consts[198])) = y
	if y != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8592091, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
m:
	goto K
F:
	y = 0
	goto m
G:
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	aN = Fn10585(m, k, aM)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		y = x
		goto m
	}
	goto H
I:
	n = N + 16
	goto J
l:
	*(*int32)(unsafe.Add(a, _consts[192])) = 1
	goto u
v:
	if Q&1 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	o = Fn4501(m, 12716056, 8643854, 7)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if S == 10 {
		goto L
	}
	U = o
	V = S
M:
	if V != 7 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	c = *(*int32)(unsafe.Add(a, _consts[201]))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if X == 0 {
		goto N
	}
	z = X
O:
	A = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(A+(aW|z)<<2)))
	if Y == -1 {
		goto n
	}
	B = Y + A
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z == c {
		D = B
		goto o
	}
	p = B
	q = Z
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aX != z) != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa != aY {
		goto p
	}
	m.StepsLeft = b - 1
	aZ = Fn10583(m, q+16, c+16, aa)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		D = p
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ab == -1 {
		goto n
	}
	C = ab + A
	ac = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ac != c {
		p = C
		q = ac
		goto P
	}
	D = C
o:
	f = D
Q:
	if f == 0 {
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ad == 10 {
		goto R
	}
	af = f
	ag = ad
S:
	if ag != 6 {
		goto T
	}
	ah = 0
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a1&64 != 0 {
		E = g
		F = ah
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
	E = g
	F = ah
q:
	*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(F)
	*(*int32)(unsafe.Add(a, _consts[197])) = E
	ai = 0
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(ai)
	*(*uint8)(unsafe.Add(a, _consts[196])) = uint8(ai)
e:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	if a3 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[197]))
	if a4 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	r = Fn4501(m, 12716056, 8618645, 4)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto f
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aj == 10 {
		goto U
	}
	al = r
	am = aj
V:
	if am&255 != 7 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	a7 = *(*int32)(unsafe.Add(a, _consts[201]))
	m.StepsLeft = b - 1
	an = Fn4503(m, a6, a7)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9957(m, an)
	a = m.M
	b = m.StepsLeft
f:
	a8 = *(*int32)(unsafe.Add(a, _consts[197]))
	if a8 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	s = Fn4501(m, 12716056, 8616612, 5)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto g
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if ao == 10 {
		goto W
	}
	aq = s
	ar = ao
X:
	if ar&255 != 7 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aq)))
	bb = *(*int32)(unsafe.Add(a, _consts[201]))
	m.StepsLeft = b - 1
	as = Fn4503(m, ba, bb)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9957(m, as)
	a = m.M
	b = m.StepsLeft
g:
	bc = *(*int32)(unsafe.Add(a, _consts[197]))
	if bc == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, _consts[202]))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be == 0 {
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[203])))
	if bf == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	G = Fn4501(m, bg, 8630403, 12)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bh != 6 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	bi = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if bi == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, _consts[202]))
	m.StepsLeft = b - 1
	bk = Fn10604(m, at+16, bj)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[197]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bl&64 != 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	au = bm - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au == 0 {
		aA = t
		goto z
	}
	goto d
L:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	U = T + 8
	V = aT
	goto M
N:
	m.StepsLeft = b - 1
	aU = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aV
	goto O
n:
	f = 0
	goto Q
R:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	af = ae + 8
	ag = a0
	goto S
T:
	E = 0
	F = 1
	goto q
c:
	av = *(*int32)(unsafe.Add(a, _consts[197]))
	if av == 0 {
		goto h
	}
	e = av
	goto w
U:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	al = ak + 8
	am = a5
	goto V
W:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = ap + 8
	ar = a9
	goto X
x:
	ay = ax
	goto y
A:
	aB = *(*int32)(unsafe.Add(a, _consts[205]))
	bu = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bu == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, _consts[192]))
	if bv != 2 {
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[206])))
	if bw == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bE = Fn9960(m)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9954(m, 8413685)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto B
Y:
	aC = aB + 16
	u = 11720992
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H == 0 {
		goto b
	}
	I = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aD == I {
		v = aC
		w = I
		goto i
	}
	J = H + 1
	h = aC
	i = aD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 0 {
		goto ab
	}
	if i == K {
		goto r
	}
	m.StepsLeft = b - 1
	bx = Fn10497(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	by = Fn10497(m, K)
	a = m.M
	b = m.StepsLeft
	if bx == by {
		goto r
	}
	v = h
	w = i
i:
	m.StepsLeft = b - 1
	bz = Fn10497(m, w)
	a = m.M
	b = m.StepsLeft
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	m.StepsLeft = b - 1
	bB = Fn10497(m, bA)
	a = m.M
	b = m.StepsLeft
	if bz-bB != 0 {
		goto ac
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u+4)))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
ad:
	v = aF
	w = I
	goto i
ab:
	v = h
	w = i
	goto i
r:
	aE = 1
	aF = h + aE
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aG != 0 {
		J = J + aE
		h = aF
		i = aG
		goto aa
	}
	goto ad
ac:
	u = u + 8
	goto Z
}
func Fn10110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, J, K, q, L, N, O, d, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, k, ao, r, f, ap, aq, ar, as, at, au, av, l, s, aw int32
	var ax, ay, t, az, u, aA, aB, aC, aD, v, e, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, w, n, a3, o, a4, h, g, i, a5, a6, a7, a8 int32
	var a9, ba, bb, x, bc, y, bd, be, z, A, B, p, C, bf, bg, bh int32
	var D, bi, E, bj, bk, bl, bm, bn, F, j, G, bo, bp, H int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	_, _, _, _ = L, aa, aP, bf
	I = m.G0
	c = I - 224
	m.G0 = c
	if l2&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = l1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aC&64 != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD + 1
	v = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = v
	e = c + 72
	aE = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	aF = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aF
	aG = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aI
	aJ = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aJ
	aK = 12622576
	bx = *(*int64)(unsafe.Add(a, _consts[213]))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[214]))
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = by
	m.StepsLeft = b - 1
	Fn414(m, aK, 4)
	a = m.M
	b = m.StepsLeft
	bz = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = bz
	aL = 12622612
	bA = *(*int64)(unsafe.Add(a, _consts[216]))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = bA
	m.StepsLeft = b - 1
	Fn414(m, aL, 8)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aM
	bB = *(*int64)(unsafe.Add(a, _consts[218]))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[219]))
	*(*int64)(unsafe.Add(a, uint32(e)+44)) = bC
	m.StepsLeft = b - 1
	Fn531(m)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aN
	aO = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = aO
	aP = 12715468
	bD = *(*int64)(unsafe.Add(a, _consts[222]))
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = base.I64_rotl(bD, int64(32))
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = aR
	aS = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = aS
	aT = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = aW
	aX = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = aZ
	*(*int32)(unsafe.Add(a, _consts[222])) = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	Fn649(m, c+208, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	w = 8
	*(*int32)(unsafe.Add(a, _consts[220])) = w
	n = 0
	m.StepsLeft = b - 1
	Fn4504(m, c+w, n, n, n)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	h = 1
	g = -1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	i = Fn653(m, c+56, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[209]))
	a7 = *(*int32)(unsafe.Add(a, _consts[207]))
	m.StepsLeft = b - 1
	a8 = Fn10112(m, o, i, a6, a7, h, l3, c+8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if ba != 0 {
		goto k
	}
l:
	if g == -1 {
		goto m
	}
	z = i - 392
	if int32(1)<<(uint(z)%32)&39 != 0 {
		goto n
	}
	A = 0
o:
	if A != 0 {
		j = g
		goto c
	}
	B = g - 1
	if B != 0 {
		j = B
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[210]))
	C = *(*int32)(unsafe.Add(a, _consts[212]))
	if uint32(C) <= uint32(p) {
		goto b
	}
	m.StepsLeft = b - 1
	bf = Fn10112(m, o, 267, p, C-p, h, l3, c+8)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
b:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if bh == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+208))
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	E = bi - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	Fn4930(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn638(m, c+72)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4563(m, c+8)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
d:
	m.G0 = c + 224
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if J&64 == 0 {
		goto p
	}
	q = 6
q:
	L = 12715493
	N = int32(*(*uint8)(unsafe.Add(a, _consts[229])))
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[229])) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	d = c + 72
	P = *(*int32)(unsafe.Add(a, _consts[207]))
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Q = *(*int32)(unsafe.Add(a, _consts[208]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	S = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	T = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	U = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = U
	V = 12622576
	bq = *(*int64)(unsafe.Add(a, _consts[213]))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[214]))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = br
	m.StepsLeft = b - 1
	Fn414(m, V, 4)
	a = m.M
	b = m.StepsLeft
	bs = *(*int64)(unsafe.Add(a, _consts[215]))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = bs
	W = 12622612
	bt = *(*int64)(unsafe.Add(a, _consts[216]))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bt
	m.StepsLeft = b - 1
	Fn414(m, W, 8)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = X
	bu = *(*int64)(unsafe.Add(a, _consts[218]))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[219]))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = bv
	m.StepsLeft = b - 1
	Fn531(m)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[221]))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = Z
	aa = 12715468
	bw = *(*int64)(unsafe.Add(a, _consts[222]))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = base.I64_rotl(bw, int64(32))
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = af
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[225]))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = ai
	aj = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[227]))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = ak
	*(*int32)(unsafe.Add(a, _consts[222])) = 0
	al = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = al
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	Fn649(m, c+8, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[227])) = r
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	m.StepsLeft = b - 1
	f = Fn4970(m, 32768)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[228])) = f
	*(*int32)(unsafe.Add(a, _consts[225])) = 5811
	*(*int32)(unsafe.Add(a, _consts[220])) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 16
	*(*int32)(unsafe.Add(a, _consts[226])) = c + 56
	m.StepsLeft = b - 1
	aq = Fn629(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+208)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
s:
	at = *(*int32)(unsafe.Add(a, _consts[227]))
	m.StepsLeft = b - 1
	Fn602(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[228]))
	l = av
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if s != 0 {
		l = s
		goto t
	}
	m.StepsLeft = b - 1
	Fn638(m, c+72)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[229])) = uint8(N)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if ay == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	u = az - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4930(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	q = 262
	goto q
a:
	m.StepsLeft = b
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto s
i:
	v = 6
	goto j
c:
	G = *(*int32)(unsafe.Add(a, _consts[230]))
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[231])))
	if bo != 1 {
		h = G
		g = j
		goto e
	}
	bp = 0
	*(*uint8)(unsafe.Add(a, _consts[231])) = uint8(bp)
	H = G + 1
	*(*int32)(unsafe.Add(a, _consts[230])) = H
	h = H
	g = j
	goto e
m:
	if i == 335 {
		goto u
	}
	F = -1
v:
	j = F
	goto c
k:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+65)))
	if bb == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	y = bc - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4646(m, bd)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	goto l
n:
	A = base.B2i32(uint32(z) <= 5)
	goto o
u:
	F = 3
	goto v
}
func Fn10575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, au, d, i, s, S, av, f, aw, ax, T, U, ay, V, az, aA int32
	var aB, aC, t, W, E, X, F, j, G, u, Y, Z, aa, ab, e, k int32
	var g, H, l, v, ac, aD, h, aE, aF, aG, ad, aH, aI, aJ, aK, w int32
	var ae, af, ag, I, n, J, K, x, ah, ai, aj, ak, al, o, p, q int32
	var L, N, y, am, z, an, ao, c, ap, A, aL, r, O, aq, ar, P int32
	var Q, B, as, aM, at, C, D, aN int32
	R = 0
	au = m.G0
	d = au - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	i = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	s = *(*int32)(unsafe.Add(b, uint32(l3)))
	if base.B2i32(i == R)&base.B2i32(s == 1) != 0 {
		goto e
	}
	S = l6 + l4<<2
	av = *(*int32)(unsafe.Add(b, uint32(S)))
	f = l0 - av
	m.StepsLeft = a - 1
	aw = Fn10577(m, f, l0, l2)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw <= 0 {
		goto e
	}
	T = 0
	U = T - l1
	if l5|base.B2i32(l4 < 2) == T {
		goto j
	}
k:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = f
	t = base.I32_ctz(s - 1)
	if t != 0 {
		goto l
	}
	W = base.I32_ctz(i)
	if W == 0 {
		goto m
	}
	E = W + 32
n:
	F = E
	j = E - 32
	G = i
	u = R
f:
	Y = l4 + F
	Z = int32(uint32(u) >> (uint(j) % 32))
	aa = 0
	ab = int32(int64(u<<(uint(32-j)%32)) | int64(int32(uint32(G)>>(uint(j)%32))))
	if base.B2i32(Z == aa)&base.B2i32(ab == 1) == aa {
		goto o
	}
	L = Y
	N = f
	y = 2
p:
	am = d + y<<2
	*(*int32)(unsafe.Add(b, uint32(am))) = d + 240
	if l1 == 0 {
		C = L
		D = N
		goto b
	}
	z = l1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(d)))
	ao = 256
	if uint32(ao) <= uint32(z) {
		goto r
	}
	c = z
s:
	ap = 0
	A = base.B2i32(c == ap)
	if A == ap {
		goto t
	}
u:
	r = d
	O = an
	aq = y & -2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = r + 4
	P = *(*int32)(unsafe.Add(b, uint32(ar)))
	if A == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(r))) = O + c
	Q = r + 8
	B = *(*int32)(unsafe.Add(b, uint32(Q)))
	if A == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(b, uint32(ar))) = c + P
	as = aq - 2
	if as != 0 {
		r = Q
		O = B
		aq = as
		goto v
	}
	if y&1 != 0 {
		goto A
	}
B:
	at = z - c
	if at != 0 {
		z = at
		goto q
	}
	C = L
	D = N
b:
	m.StepsLeft = a - 1
	Fn10574(m, D, l1, l2, C, l6)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
C:
	m.G0 = d + 496
	m.StepsLeft = a
	return
m:
	X = 0
	F = X
	j = X
	G = s
	u = i
	goto f
c:
	C = l4
	D = l0
	goto b
e:
	if l5 != 0 {
		goto C
	}
	goto c
a:
	m.StepsLeft = a
	return
j:
	ay = *(*int32)(unsafe.Add(b, uint32(S-8)))
	V = l0 + U
	m.StepsLeft = a - 1
	az = Fn10577(m, V, f, l2)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto c
	}
	m.StepsLeft = a - 1
	aB = Fn10577(m, V-ay, f, l2)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto c
	}
	goto k
l:
	if 31 < uint32(t) {
		E = 32
		goto n
	}
	F = t
	j = t
	G = s
	u = i
	goto f
o:
	e = Y
	k = Z
	g = f
	H = d | 8
	l = 2
	v = ab
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = l6 + e<<2
	aD = *(*int32)(unsafe.Add(b, uint32(ac)))
	h = g - aD
	m.StepsLeft = a - 1
	aE = Fn10577(m, h, l0, l2)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto E
	}
	if e < 2 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(b, uint32(ac-8)))
	ad = g + U
	m.StepsLeft = a - 1
	aH = Fn10577(m, ad, h, l2)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto F
	}
	m.StepsLeft = a - 1
	aJ = Fn10577(m, ad-aG, h, l2)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto g
	}
	o = e
	p = g
	q = l
d:
	if uint32(q) < 2 {
		C = o
		D = p
		goto b
	}
	L = o
	N = p
	y = q
	goto p
E:
	o = e
	p = g
	q = l
	goto d
g:
	*(*int32)(unsafe.Add(b, uint32(H))) = h
	w = base.I32_ctz(v - 1)
	if w == 0 {
		goto G
	}
	ag = 32
	if uint32(ag) <= uint32(w) {
		I = ag
		goto h
	}
	n = w
	J = v
	K = w
	x = k
i:
	ah = 1
	ai = l + ah
	aj = e + K
	ak = int32(int64(x<<(uint(32-n)%32)) | int64(int32(uint32(J)>>(uint(n)%32))))
	al = int32(uint32(x) >> (uint(n) % 32))
	if base.B2i32(ak != ah)|al != 0 {
		e = aj
		k = al
		g = h
		H = H + 4
		l = ai
		v = ak
		goto D
	}
	o = aj
	p = h
	q = ai
	goto d
F:
	o = e
	p = g
	q = l
	goto d
h:
	n = I - 32
	J = k
	K = I
	x = 0
	goto i
G:
	ae = base.I32_ctz(k)
	if ae == 0 {
		af = 0
		n = af
		J = v
		K = af
		x = k
		goto i
	}
	I = ae + 32
	goto h
r:
	c = ao
	goto s
t:
	aL = *(*int32)(unsafe.Add(b, uint32(am)))
	base.MemoryCopy(m, aL, an, c)
	goto u
w:
	base.MemoryCopy(m, O, P, c)
	goto x
y:
	base.MemoryCopy(m, P, B, c)
	goto z
A:
	if A == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(b, uint32(Q))) = B + c
	goto B
H:
	aM = *(*int32)(unsafe.Add(b, uint32(r+12)))
	base.MemoryCopy(m, B, aM, c)
	goto I
}
func Fn10596(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var v, e, w, f, x, k, g, y, h, b, l, n, o, p, i, q int32
	var r, s, j, t, u, z, d int32
	if l0&3 == 0 {
		b = l0
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if v == 0 {
		goto c
	}
	e = l0 + 1
	if e&3 == 0 {
		b = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if w == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		b = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if x == 0 {
		d = f
		goto b
	}
	k = 3
	g = l0 + k
	if g&k == 0 {
		b = g
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if y == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	b = h
a:
	l = b - 5
	n = b - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 4
	p = l + o
	i = n + o
	q = *(*int32)(unsafe.Add(c, uint32(i)))
	r = -2139062144
	if (16843008-q|q)&r == r {
		l = p
		n = i
		goto d
	}
	s = p
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 1
	u = s + t
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if z != 0 {
		s = u
		j = j + t
		goto e
	}
	d = u
b:
	m.StepsLeft = a
	return d - l0
c:
	m.StepsLeft = a
	return 0
}
