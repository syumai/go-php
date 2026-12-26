package p19

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p18"
	"unsafe"
)

func Fn339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, h, q, R, S, aD, d, aE, aF, z, A, aG, B, aH, r, C int32
	var D, T, E, U, V, aI, aJ, s, F, aK, i, W, l, aL, aM, g int32
	var aN, t, aO, u, aP, X, v, aQ, G, n, Y, Z, aa, ab, H, ac int32
	var ad, ae, I, af, ag, aR, p, o, c, aS, ah, ai, aT, aj, aU, aV int32
	var J, K, aW, ak, L, al, w, x, aX, am, aY, aZ, an, N, ao, O int32
	var P, a0, a1, ap, a2, aq, a3, e, a4, a5, a6, a7, a8, a9, ba, bb int32
	var ar, bc, bd, be, as, bf, at, bg, bh, y, bi, bj, Q, j, au, bk int32
	var bl, av, f, aw, ax, bm, ay, k, bn, bo, bp, bq, br, bs, bt, bu int32
	var az, bv, bw, aA, bx, by, bz, bA, aB, bB, bC int32
	var bD int64
	_, _, _ = aL, aU, a7
	aC = m.G0
	h = aC - 32
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if R == 0 {
		goto i
	}
	S = R + 24
n:
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	d = Fn5201(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5206(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	z = q
	A = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	z = aG
	A = A + 4
	goto o
i:
	S = q + 20
	goto n
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	B = Fn5415(m, A)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = q
	C = B
	D = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto r
	}
	T = q + 84
	E = D
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E < 1 {
		goto t
	}
	U = E + -1
	V = *(*int32)(unsafe.Add(a, uint32(B+U<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(V)+104))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+100))
	s = aJ
	F = aI * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 0 {
		E = U
		goto s
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aK == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if W&16 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if W&2 == 0 {
		e = l
		goto c
	}
	m.StepsLeft = b - 1
	aL = Fn4906(m, l, h+16, h+12, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g&3 == 0 {
		n = g
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aN != 0 {
		goto v
	}
	o = g - g
w:
	m.StepsLeft = b - 1
	c = Fn5415(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ai = c + 16
	if o == ah {
		goto x
	}
	base.MemoryCopy(m, ai, g, o)
x:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+o))) = uint8(aT)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj != 0 {
		J = aj
		goto y
	}
	m.StepsLeft = b - 1
	aU = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = aV
y:
	K = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K+(aW|J)<<2)))
	if ak == -1 {
		goto j
	}
	L = K + ak
	al = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if al == c {
		O = L
		goto k
	}
	w = L
	x = al
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aX != J {
		goto f
	}
	if x == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != aY {
		goto f
	}
	m.StepsLeft = b - 1
	aZ = Fn7207(m, x+16, c+16, am)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		O = w
		goto k
	}
f:
	an = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if an == -1 {
		goto j
	}
	N = K + an
	ao = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if ao != c {
		w = N
		x = ao
		goto z
	}
	O = N
k:
	P = O
A:
	if P == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	if a1&1 == 0 {
		goto l
	}
	e = c
c:
	if l1 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	a4 = Fn3124(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == -1 {
		goto m
	}
B:
	if l2 != 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if a6 == 0 {
		goto D
	}
C:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	m.StepsLeft = b - 1
	a7 = Fn5226(m, d, e, h+16)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
m:
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e == be {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as&64 != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	at = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto b
	}
	if as&128 == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
b:
	s = s + 24
	F = F + -24
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	bC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	r = bC
	C = C + 4
	D = D + 1
	goto q
t:
	m.StepsLeft = b - 1
	Fn5416(m, B)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if l3 == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Q = bi
	j = bj
	au = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto g
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bk&4 == 0 {
		goto G
	}
	av = j + 16
	f = au
H:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aw == 12 {
		goto h
	}
	if aw == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ax + 1
	bD = *(*int64)(unsafe.Add(a, uint32(j)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = ax * 24
	k = bm + ay
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(k))) = bD
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bo&64 != 0 {
		goto I
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp & -17
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bq&64 != 0 {
		goto J
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = br + 1
J:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bs == 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(f)+12))
		m.StepsLeft = b - 1
		bu = Fn5286(m, f+16, bt)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = bu
	}
I:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = az
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = (az | bw) << 2
	bx = *(*int32)(unsafe.Add(a, uint32(bv+aA)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(by+aA))) = ay
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bz + 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if bA == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB + 1
h:
	Q = Q + -1
	j = av
	au = f
	goto F
e:
	o = p - g
	goto w
d:
	Y = n + -5
	Z = n + -4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	H = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = H
		goto K
	}
	ae = ab
	I = H
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aR != 0 {
		ae = ag
		I = I + af
		goto L
	}
	p = ag
	goto e
v:
	t = g + 1
	if t&3 == 0 {
		n = t
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aO == 0 {
		p = t
		goto e
	}
	u = g + 2
	if u&3 == 0 {
		n = u
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aP == 0 {
		p = u
		goto e
	}
	X = 3
	v = g + X
	if v&X == 0 {
		n = v
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ == 0 {
		p = v
		goto e
	}
	G = g + 4
	if G&3 != 0 {
		p = G
		goto e
	}
	n = G
	goto d
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		e = l
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		e = l
		goto c
	}
	if ap&128 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	e = l
	goto c
j:
	P = 0
	goto A
M:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = l
	goto c
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a9)+8)))
	if ba != 0 {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb | 32
N:
	m.StepsLeft = b - 1
	ar = Fn5230(m, d, e)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(ar))) = l0 + bd
	goto m
E:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
g:
	m.G0 = h + 32
	m.StepsLeft = b
	return d
G:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+20))
	av = j + 24
	f = bl
	goto H
}
func Fn371(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, l, b, n, o, p, q, e, r, s, t, u, v, f, w, x int32
	var y, z, A, B, C, g, D, E, F, G, H, I, h, J, K, L int32
	var N, O, i, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, d, ah, ai, aj, j int32
	k = 0
	l = m.G0
	b = l - 368
	m.G0 = b
	base.MemoryFill(m, b+40, k, int32(328))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, 8489295, 11, 1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	m.StepsLeft = c - 1
	e = Fn3530(m, b+40)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = 52
	s = 0
	base.MemoryFill(m, b+40, s, int32(328))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, 8481123, 17, 1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8582688
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	m.StepsLeft = c - 1
	f = Fn3530(m, b+40)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	m.StepsLeft = c - 1
	Fn3528(m, f, 1, b+32)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+248)) = 53
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, b+40, y, int32(328))
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, 8438359, 8, 1)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8582768
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	m.StepsLeft = c - 1
	g = Fn3530(m, b+40)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	m.StepsLeft = c - 1
	Fn3528(m, g, 1, b+16)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 54
	base.MemoryFill(m, b+40, F, int32(328))
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, 8488889, 12, 1)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8583024
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	m.StepsLeft = c - 1
	h = Fn3530(m, b+40)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = 55
	K = 0
	base.MemoryFill(m, b+40, K, int32(328))
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, 8415349, 11, 1)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8583168
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	m.StepsLeft = c - 1
	i = Fn3530(m, b+40)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+248)) = 56
	Q = 0
	base.MemoryFill(m, b+40, Q, int32(328))
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, 8489073, 9, 1)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8583456
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	m.StepsLeft = c - 1
	U = Fn3530(m, b+40)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = U
	W = 0
	base.MemoryFill(m, b+40, W, int32(328))
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, 8490091, 10, 1)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8583536
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	m.StepsLeft = c - 1
	aa = Fn3530(m, b+40)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aa
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, b+40, ac, int32(328))
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = c - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, 8437942, 16, 1)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 8583616
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	m.StepsLeft = c - 1
	d = Fn3526(m, b+40, 0, 536870944)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	m.StepsLeft = c - 1
	Fn3528(m, d, 1, b)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		aj = 0
		*(*int32)(unsafe.Add(a, _consts[8])) = d
		*(*int32)(unsafe.Add(a, uint32(d)+248)) = 57
		j = 11164116
		*(*int32)(unsafe.Add(a, uint32(d)+236)) = j
		base.MemoryCopy(m, j, int32(10147600), int32(104))
		*(*int32)(unsafe.Add(a, _consts[9])) = 58
		*(*int32)(unsafe.Add(a, _consts[10])) = aj
		m.G0 = b + 368
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn397(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, c, aN, U, aO, u, o, aP, aQ, k, v, h, aR, V, w, x int32
	var y, W, X, Y, Z, aa, z, aS, A, aT, ab, B, C, D, ac, ad int32
	var ae, af, ag, E, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ah int32
	var F, ai, d, a5, p, a6, q, a7, aj, r, a8, G, i, ak, al, am int32
	var an, H, ao, ap, aq, I, ar, as, a9, l, s, at, e, J, n, f int32
	var au, g, ba, bb, bc, bd, be, bf, bg, bh, j, bi, av, K, bj, aw int32
	var L, bk, ax, N, bl, ay, O, bm, az, P, bn, aA, aB, bo, Q, aC int32
	var bp, aD, aE, t, bq, R, br, bs, aF, bt, aG, bu, bv, aH, aI, S int32
	var T, aJ, bw, bx, aK, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, aL, bR, bS, bT, bU, bV, bW, bX int32
	aM = m.G0
	c = aM - 224
	m.G0 = c
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	u = aN * 24
	o = aO
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto p
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aP == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	k = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	v = *(*int32)(unsafe.Add(a, uint32(U)+192))
	if k == v {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if h != aR {
		goto q
	}
	V = 16
	w = 0
	if h == w {
		z = w
		goto g
	}
	x = k + V
	y = v + V
	W = h
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if X != Y {
		goto s
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		x = x + Z
		y = y + Z
		W = aa
		goto r
	}
	z = w
g:
	if z == 0 {
		goto d
	}
q:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if aS == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(U)+88))
	if k == A {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if h != aT {
		goto e
	}
	ab = 16
	B = 0
	if h == B {
		E = B
		goto h
	}
	C = k + ab
	D = A + ab
	ac = h
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad != ae {
		goto u
	}
	af = 1
	ag = ac + -1
	if ag != 0 {
		C = C + af
		D = D + af
		ac = ag
		goto t
	}
	E = B
h:
	if E != 0 {
		goto e
	}
d:
	u = u + -24
	o = o + 24
	goto o
v:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8495684, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8476573
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bU + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+32)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8476601
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bS + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+48)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8449301
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bQ + 16
	aL = 64
	m.StepsLeft = b - 1
	Fn5345(m, aL, 8433660, c+aL)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8472942
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bO + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+80)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8406988
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bM + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+96)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8407109
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bK + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+112)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 8407474
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bI + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+128)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 8408094
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bG + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+144)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 8485098
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = bE + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+160)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 8408299
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bC + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+176)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 8408287
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bA + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+192)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = by + 16
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8424142, c+208)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if aU != 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if aV != 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if aW != 0 {
		goto E
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if aX != 0 {
		goto D
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if aY != 0 {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if aZ != 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if a0 != 0 {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if a1 != 0 {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if a2 != 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if a3 != 0 {
		goto x
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if a4 != 0 {
		goto w
	}
	ah = l0 + 40
	F = -16
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = F + 4
	if ai == 0 {
		goto I
	}
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	if d&3 == 0 {
		i = d
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a5 != 0 {
		goto J
	}
	s = d - d
K:
	at = 0
	e = 5381
	J = at
	n = at
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = d + J
	au = s + n
	if uint32(au) < 8 {
		goto M
	}
	g = 33
	ba = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	be = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	bf = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	e = (((((((e*g+ba)*g+bb)*g+bc)*g+bd)*g+be)*g+bf)*g+bg)*g + bh
	J = J + 8
	n = n + -8
	goto L
s:
	z = X - Y
	goto g
u:
	E = ad - ae
	goto h
I:
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aH != 0 {
		goto N
	}
	aK = 0
O:
	if aK != 0 {
		goto v
	}
	m.G0 = c + 224
	m.StepsLeft = b
	return
P:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aG = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bt + aG
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433660, c+aG)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = l - d
	goto K
b:
	ak = i + -5
	al = i + -4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 4
	an = ak + am
	H = al + am
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = H
		goto Q
	}
	aq = an
	I = H
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 1
	as = aq + ar
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a9 != 0 {
		aq = as
		I = I + ar
		goto R
	}
	l = as
	goto c
J:
	p = d + 1
	if p&3 == 0 {
		i = p
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a6 == 0 {
		l = p
		goto c
	}
	q = d + 2
	if q&3 == 0 {
		i = q
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a7 == 0 {
		l = q
		goto c
	}
	aj = 3
	r = d + aj
	if r&aj == 0 {
		i = r
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a8 == 0 {
		l = r
		goto c
	}
	G = d + 4
	if G&3 != 0 {
		l = G
		goto c
	}
	i = G
	goto b
S:
	if aF == 0 {
		F = ai
		goto H
	}
	goto P
M:
	j = d - n
	switch au {
	default:
		Q = e
	case 1:
		goto T
	case 2:
		az = e
		P = j
		goto i
	case 3:
		goto U
	case 4:
		ax = e
		N = j
		goto j
	case 5:
		goto V
	case 6:
		av = e
		K = j
		goto k
	case 7:
		goto W
	}
X:
	aC = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aD = aC + (bp|Q)<<2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != -1 {
		goto Z
	}
	aF = 0
aa:
	goto S
l:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	Q = aA*33 + bo
	goto X
i:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aA = az*33 + bn
	aB = P + 1
	goto l
m:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	az = ay*33 + bm
	P = O + 1
	goto i
j:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ay = ax*33 + bl
	O = N + 1
	goto m
n:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ax = aw*33 + bk
	N = L + 1
	goto j
k:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aw = av*33 + bj
	L = K + 1
	goto n
W:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	av = e*33 + bi
	K = d - n + 1
	goto k
T:
	aA = e
	aB = j
	goto l
U:
	ay = e
	O = j
	goto m
V:
	aw = e
	L = j
	goto n
Z:
	t = aC + aE
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bq != Q|-2147483648 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if R == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if br != s {
		goto f
	}
	m.StepsLeft = b - 1
	bs = Fn7207(m, R+16, d, s)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		aF = t
		goto aa
	}
f:
	aD = t + 12
	goto Y
a:
	m.StepsLeft = b
	return
N:
	aI = aH + 1
	S = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = aI + -1
	aJ = 0
	if T == aJ {
		goto ac
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+S)))
	if bx != bv {
		aI = T
		S = S + 4
		goto ab
	}
ac:
	aK = base.B2i32(T != aJ)
	goto O
}
func Fn465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, g, e, c, N, h, aB, i, aC, O, aD, P, Q, R, aE int32
	var S, j, aF, k, aG, T, aH, U, V, W, aI, X, l, aJ, n, aK int32
	var Y, aL, Z, aa, ab, aM, ac, o, aN, p, aO, ad, aP, ae, af, ag int32
	var aQ, ah, q, aR, r, aS, ai, aT, aj, ak, al, aU, am, s, aV, t int32
	var aW, an, aX, ao, ap, aq, aY, aZ, a0, u, a1, v, a2, w, a3, a4 int32
	var x, ar, a5, a6, y, a7, z, a8, A, a9, ba, B, as, C, bb, D int32
	var bc, E, bd, be, F, at, bf, bg, G, bh, H, bi, I, bj, bk, J int32
	var au, av, K, bl, L, bm, aw, bn, ax, ay, az, bo, d, bp int32
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(aA) <= uint32(f) {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16+f))))
	e = g & 255
	if 31 < uint32(e) {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch e + -9 {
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
	}
	if e == 27 {
		goto l
	}
	if c != 0 {
		goto m
	}
	t = 2
n:
	m.StepsLeft = b - 1
	Fn5447(m, l0, t)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = t
	ap = an
	aq = aX
o:
	aY = 12380
	*(*uint16)(unsafe.Add(a, uint32(ap+aq)+16)) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ao
	a0 = int32(uint32(g&120)>>3) | 48
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto p
	}
	w = 1
q:
	m.StepsLeft = b - 1
	Fn5447(m, l0, w)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = w
	ar = a4
r:
	*(*uint8)(unsafe.Add(a, uint32(ar+x+15))) = uint8(a0)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = x
	a6 = g&7 | 48
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto s
	}
	A = 1
t:
	m.StepsLeft = b - 1
	Fn5447(m, l0, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = A
	as = ba
u:
	*(*uint8)(unsafe.Add(a, uint32(as+B+15))) = uint8(a6)
	d = B
b:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = d
	f = f + 1
	goto d
l:
	if c != 0 {
		goto v
	}
	L = 2
w:
	m.StepsLeft = b - 1
	Fn5447(m, l0, L)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = L
	ay = bn
	az = aw
x:
	bo = 25948
	*(*uint16)(unsafe.Add(a, uint32(az+ay)+16)) = uint16(bo)
	d = ax
	goto b
e:
	m.StepsLeft = b
	return
f:
	if e == l1&255 {
		goto c
	}
	if e == 92 {
		goto c
	}
	if e != 36 {
		goto y
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto z
	}
	E = 1
A:
	m.StepsLeft = b - 1
	Fn5447(m, l0, E)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = E
	at = be
B:
	bf = 92
	*(*uint8)(unsafe.Add(a, uint32(at+F+15))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = F
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto C
	}
	I = 1
D:
	m.StepsLeft = b - 1
	Fn5447(m, l0, I)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = I
	au = bk
E:
	*(*uint8)(unsafe.Add(a, uint32(au+J+15))) = uint8(g)
	d = J
	goto b
i:
	if c != 0 {
		goto F
	}
	r = 2
G:
	m.StepsLeft = b - 1
	Fn5447(m, l0, r)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = r
	ak = aT
	al = ai
H:
	aU = 30300
	*(*uint16)(unsafe.Add(a, uint32(al+ak)+16)) = uint16(aU)
	d = aj
	goto b
j:
	if c != 0 {
		goto I
	}
	p = 2
J:
	m.StepsLeft = b - 1
	Fn5447(m, l0, p)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = p
	af = aP
	ag = ad
K:
	aQ = 26204
	*(*uint16)(unsafe.Add(a, uint32(ag+af)+16)) = uint16(aQ)
	d = ae
	goto b
g:
	if c != 0 {
		goto L
	}
	n = 2
M:
	m.StepsLeft = b - 1
	Fn5447(m, l0, n)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = n
	aa = aL
	ab = Y
N:
	aM = 29788
	*(*uint16)(unsafe.Add(a, uint32(ab+aa)+16)) = uint16(aM)
	d = Z
	goto b
k:
	if c != 0 {
		goto O
	}
	k = 2
P:
	m.StepsLeft = b - 1
	Fn5447(m, l0, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = k
	V = aH
	W = T
Q:
	aI = 29276
	*(*uint16)(unsafe.Add(a, uint32(W+V)+16)) = uint16(aI)
	d = U
	goto b
h:
	if c != 0 {
		goto R
	}
	i = 2
S:
	m.StepsLeft = b - 1
	Fn5447(m, l0, i)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = i
	Q = aD
	R = O
T:
	aE = 28252
	*(*uint16)(unsafe.Add(a, uint32(R+Q)+16)) = uint16(aE)
	d = P
	goto b
R:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = N + 2
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(aB) {
		P = h
		Q = N
		R = c
		goto T
	}
	i = h
	goto S
a:
	m.StepsLeft = b
	return
O:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = S + 2
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(aF) {
		U = j
		V = S
		W = c
		goto Q
	}
	k = j
	goto P
L:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = X + 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(aJ) {
		Z = l
		aa = X
		ab = c
		goto N
	}
	n = l
	goto M
I:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = ac + 2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(aN) {
		ae = o
		af = ac
		ag = c
		goto K
	}
	p = o
	goto J
F:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = ah + 2
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(aR) {
		aj = q
		ak = ah
		al = c
		goto H
	}
	r = q
	goto G
m:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = am + 2
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aV) {
		ao = s
		ap = c
		aq = am
		goto o
	}
	t = s
	goto n
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = a1 + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(a2) {
		x = v
		ar = u
		goto r
	}
	w = v
	goto q
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = a7 + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(a8) {
		B = z
		as = y
		goto u
	}
	A = z
	goto t
z:
	bb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bc) {
		F = D
		at = C
		goto B
	}
	E = D
	goto A
C:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bh + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(H) < uint32(bi) {
		J = H
		au = G
		goto E
	}
	I = H
	goto D
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = av + 2
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(bl) {
		ax = K
		ay = av
		az = c
		goto x
	}
	L = K
	goto w
}
func Fn482(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, b, J int64
	_, _, _, _ = i, j, l, r
	c = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	D = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = D
	E = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = E
	i = 11164580
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	*(*int64)(unsafe.Add(a, _consts[22])) = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = 4
	F = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = F
	G = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = G
	j = 11164616
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	*(*int64)(unsafe.Add(a, _consts[26])) = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = 8
	k = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k
	H = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = H
	I = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = I
	l = 11164596
	n = 0
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(n)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[28])) = b
	*(*int64)(unsafe.Add(a, _consts[29])) = b
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = q
	r = 20
	J = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = base.I64_rotl(J, int64(32))
	s = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = s
	t = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = t
	u = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = u
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = v
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	x = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = x
	y = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = y
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = z
	A = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = A
	B = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = B
	*(*int32)(unsafe.Add(a, _consts[32])) = p
	C = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = C
	return
}
func Fn485(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ar, b6, b7, as, e, c, b8, b9, aS, ca, cb, aT, at, au, aU, aV int32
	var aW, aX, aY, aZ, C, s, a0, a1, cc, D, a2, a3, E, cd, F, a4 int32
	var a5, G, ce, H, a6, a7, a8, I, cf, a9, o, f, g, cg, aa, av int32
	var ch, ba, bb, bc, aw, ax, ab, t, u, ac, bd, ci, be, ay, d, n int32
	var bf, cj, J, bg, bh, K, ck, L, bi, bj, N, cl, O, bk, bl, bm int32
	var P, cm, bn, p, h, i, cn, ad, az, co, bo, bp, bq, aA, aB, ae int32
	var v, w, af, br, cp, bs, x, bt, bu, bv, aC, y, aD, aE, ag, aF int32
	var cq, cr, bw, bx, by, bz, ah, ai, cs, ct, cu, Q, aG, cv, aH, R int32
	var aj, ak, bA, bB, bC, l, bD, bE, bF, bG, q, cw, S, bH, bI, T int32
	var cx, U, bJ, bK, V, cy, W, bL, bM, bN, X, cz, bO, r, j, k int32
	var cA, al, aI, cB, bP, bQ, bR, aJ, aK, am, z, A, an, bS, cC, bT int32
	var Y, cD, cE, ao, ap, Z, bU, bV, cF, aL, bW, bX, bY, bZ, aM, aN int32
	var aO, cG, cH, cI, cJ, cK, aP, B, b0, cL, b1, b2, cM, cN, cO, b3 int32
	var cP, b4, b5, aQ, aR, aq int32
	m.StepsLeft = a - 1
	ar = Fn521(m)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	if l0 != 0 {
		B = l0
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
	if b7 != 1 {
		goto e
	}
	as = 4
	e = *(*int32)(unsafe.Add(b, _consts[34]))
	if uint32(e) < uint32(as) {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, _consts[33]))
	b8 = *(*int32)(unsafe.Add(b, uint32(c)))
	if b8 != -131072 {
		goto E
	}
	C = 10433176
	s = as
j:
	a0 = *(*int32)(unsafe.Add(b, uint32(C)))
	if a0 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, _consts[34])) = e - s
	*(*int32)(unsafe.Add(b, _consts[33])) = c + s
	B = a0
k:
	*(*int64)(unsafe.Add(b, _consts[37])) = 0
	*(*int32)(unsafe.Add(b, _consts[39])) = B
	if ar == 0 {
		goto F
	}
	if B != ar {
		goto G
	}
F:
	m.StepsLeft = a - 1
	b0 = Fn518(m, B)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto d
	}
	if b0 != 0 {
		goto H
	}
	b1 = 88
I:
	if b0 != 0 {
		goto J
	}
	b2 = 89
K:
	aQ = b1
	aR = b2
t:
	*(*int32)(unsafe.Add(b, _consts[38])) = aQ
	*(*int32)(unsafe.Add(b, _consts[37])) = aR
	aq = 0
l:
	m.StepsLeft = a
	return aq
d:
	m.StepsLeft = a
	return 0
e:
	aM = -1
	aN = *(*int32)(unsafe.Add(b, _consts[45]))
	if aN == 0 {
		aq = aM
		goto l
	}
	aO = *(*int32)(unsafe.Add(b, _consts[46]))
	if aO == 0 {
		aq = aM
		goto l
	}
	if uint32(aO) < 2 {
		goto L
	}
	cG = *(*int32)(unsafe.Add(b, _consts[33]))
	cH = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	cI = Fn519(m, cG, cH, aN, aO)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto d
	}
	aP = cI
M:
	if aP == 0 {
		aq = aM
		goto l
	}
	B = aP
	goto k
s:
	a1 = 0
	if c&3 == a1 {
		goto u
	}
	if e == 0 {
		goto u
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cc != 0 {
		goto N
	}
	t = c
	u = e
f:
	ac = t
	bd = u
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if ci != 0 {
		goto P
	}
	ay = ac
Q:
	if ay == 0 {
		goto e
	}
	d = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = ay - d
	if uint32(n) < 18 {
		goto v
	}
	bf = 0
	if d&3 == bf {
		goto w
	}
	if n == 0 {
		goto w
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cj != 95 {
		goto R
	}
	v = d
	w = n
h:
	af = v
	br = w
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if cp != 95 {
		goto T
	}
	x = af
U:
	if x == 0 {
		goto v
	}
	bt = x + 1
	bu = 8525334
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(bt))))
	if bv == 0 {
		bz = bu
		goto V
	}
	aC = x + 2
	y = bu
	aD = 13
	aE = bv
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = aE & 255
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aF == 0 {
		ah = y
		ai = ag
		goto m
	}
	if aD == 0 {
		ah = y
		ai = ag
		goto m
	}
	if aE&255 == aF {
		goto X
	}
	m.StepsLeft = a - 1
	cq = Fn7086(m, ag)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cr = Fn7086(m, aF)
	b = m.M
	a = m.StepsLeft
	if cq != cr {
		ah = y
		ai = ag
		goto m
	}
X:
	bw = 1
	bx = y + bw
	by = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if by != 0 {
		aC = aC + bw
		y = bx
		aD = aD + -1
		aE = by
		goto W
	}
	bz = bx
V:
	ah = bz
	ai = 0
m:
	m.StepsLeft = a - 1
	cs = Fn7086(m, ai)
	b = m.M
	a = m.StepsLeft
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	m.StepsLeft = a - 1
	cu = Fn7086(m, ct)
	b = m.M
	a = m.StepsLeft
	if cs-cu != 0 {
		d = bt
		goto g
	}
	Q = x + 15
	aG = x + 16
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	aH = cv + -9
	if 31 < uint32(aH) {
		d = Q
		goto g
	}
	if int32(1)<<(uint(aH)%32)&8388627 != 0 {
		goto Z
	}
	if aH != 31 {
		d = Q
		goto g
	}
	R = aG
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if uint32(aj+-9) < 2 {
		goto n
	}
	if aj == 13 {
		goto n
	}
	if aj == 32 {
		goto n
	}
	if aj != 41 {
		d = R
		goto g
	}
	ak = R + 1
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	bB = bA + -9
	if 23 < uint32(bB) {
		goto x
	}
	if int32(1)<<(uint(bB)%32)&8388627 == 0 {
		goto x
	}
	ak = ak + 1
	goto ab
E:
	b9 = *(*int32)(unsafe.Add(b, uint32(c)))
	if b9 == 65279 {
		C = 10433180
		s = as
		goto j
	}
	aS = 2
	ca = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if ca == 65534 {
		C = 10433184
		s = aS
		goto j
	}
	cb = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if cb == 65279 {
		C = 10433188
		s = aS
		goto j
	}
	aT = 3
	at = c
	au = 8388618
	aU = aT
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if aV != aW {
		goto ad
	}
	aX = 1
	aY = aU + -1
	if aY != 0 {
		at = at + aX
		au = au + aX
		aU = aY
		goto ac
	}
	aZ = 0
ae:
	if aZ != 0 {
		goto s
	}
	C = 10433192
	s = aT
	goto j
ad:
	aZ = aV - aW
	goto ae
o:
	ay = 0
	goto Q
a:
	if o == 0 {
		goto o
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cg == 0 {
		ax = f
		ab = g
		goto y
	}
	if uint32(g) < 4 {
		ax = f
		ab = g
		goto y
	}
	aa = f
	av = g
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ch = *(*int32)(unsafe.Add(b, uint32(aa)))
	ba = ch ^ 0
	bb = -2139062144
	if (16843008-ba|ba)&bb != bb {
		t = aa
		u = av
		goto f
	}
	bc = aa + 4
	aw = av + -4
	if 3 < uint32(aw) {
		aa = bc
		av = aw
		goto af
	}
	ax = bc
	ab = aw
y:
	if ab == 0 {
		goto o
	}
	t = ax
	u = ab
	goto f
u:
	o = base.B2i32(e != a1)
	f = c
	g = e
	goto a
N:
	D = e + -1
	a2 = 0
	a3 = base.B2i32(D != a2)
	E = c + 1
	if E&3 == a2 {
		o = a3
		f = E
		g = D
		goto a
	}
	if D == 0 {
		o = a3
		f = E
		g = D
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if cd == 0 {
		t = E
		u = D
		goto f
	}
	F = e + -2
	a4 = 0
	a5 = base.B2i32(F != a4)
	G = c + 2
	if G&3 == a4 {
		o = a5
		f = G
		g = F
		goto a
	}
	if F == 0 {
		o = a5
		f = G
		g = F
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ce == 0 {
		t = G
		u = F
		goto f
	}
	H = e + -3
	a6 = 0
	a7 = base.B2i32(H != a6)
	a8 = 3
	I = c + a8
	if I&a8 == a6 {
		o = a7
		f = I
		g = H
		goto a
	}
	if H == 0 {
		o = a7
		f = I
		g = H
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if cf == 0 {
		t = I
		u = H
		goto f
	}
	a9 = e + -4
	o = base.B2i32(a9 != 0)
	f = c + 4
	g = a9
	goto a
P:
	be = bd + -1
	if be != 0 {
		ac = ac + 1
		bd = be
		goto O
	}
	goto o
x:
	if bA != 59 {
		d = ak
		goto g
	}
	goto e
v:
	l = c
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = 2
	bE = 1
	bF = l - c
	if uint32(e) <= uint32(bF) {
		ao = bD
		ap = bE
		goto z
	}
	bG = 0
	q = e + -2 - bF
	if l&3 == bG {
		goto A
	}
	if q == 0 {
		goto A
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if cw != 0 {
		goto ah
	}
	z = l
	A = q
i:
	an = z
	bS = A
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if cC != 0 {
		goto aj
	}
	Y = an
ak:
	if Y == 0 {
		ao = bD
		ap = bE
		goto z
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+1)))
	if cD != 0 {
		goto B
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+2)))
	if cE != 0 {
		goto B
	}
	ao = 4
	ap = 0
z:
	Z = 0
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = 1
	if uint32(e) <= uint32(Z) {
		aL = bU
		goto p
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(ao+c+-1+Z))))
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(c+Z))))
	if cF != 0 {
		goto am
	}
	if bV&255 != 0 {
		aL = bU
		goto p
	}
an:
	Z = Z + ao
	goto al
q:
	x = 0
	goto U
b:
	if p == 0 {
		goto q
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if cn == 95 {
		aB = h
		ae = i
		goto C
	}
	if uint32(i) < 4 {
		aB = h
		ae = i
		goto C
	}
	ad = h
	az = i
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	co = *(*int32)(unsafe.Add(b, uint32(ad)))
	bo = co ^ 1600085855
	bp = -2139062144
	if (16843008-bo|bo)&bp != bp {
		v = ad
		w = az
		goto h
	}
	bq = ad + 4
	aA = az + -4
	if 3 < uint32(aA) {
		ad = bq
		az = aA
		goto ao
	}
	aB = bq
	ae = aA
C:
	if ae == 0 {
		goto q
	}
	v = aB
	w = ae
	goto h
w:
	p = base.B2i32(n != bf)
	h = d
	i = n
	goto b
R:
	J = n + -1
	bg = 0
	bh = base.B2i32(J != bg)
	K = d + 1
	if K&3 == bg {
		p = bh
		h = K
		i = J
		goto b
	}
	if J == 0 {
		p = bh
		h = K
		i = J
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if ck == 95 {
		v = K
		w = J
		goto h
	}
	L = n + -2
	bi = 0
	bj = base.B2i32(L != bi)
	N = d + 2
	if N&3 == bi {
		p = bj
		h = N
		i = L
		goto b
	}
	if L == 0 {
		p = bj
		h = N
		i = L
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cl == 95 {
		v = N
		w = L
		goto h
	}
	O = n + -3
	bk = 0
	bl = base.B2i32(O != bk)
	bm = 3
	P = d + bm
	if P&bm == bk {
		p = bl
		h = P
		i = O
		goto b
	}
	if O == 0 {
		p = bl
		h = P
		i = O
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if cm == 95 {
		v = P
		w = O
		goto h
	}
	bn = n + -4
	p = base.B2i32(bn != 0)
	h = d + 4
	i = bn
	goto b
T:
	bs = br + -1
	if bs != 0 {
		af = af + 1
		br = bs
		goto S
	}
	goto q
Z:
	bC = 1
	Q = Q + bC
	aG = aG + bC
	goto Y
n:
	R = R + 1
	goto aa
B:
	l = Y + 4
	goto ag
r:
	Y = 0
	goto ak
c:
	if r == 0 {
		goto r
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if cA == 0 {
		aK = j
		am = k
		goto D
	}
	if uint32(k) < 4 {
		aK = j
		am = k
		goto D
	}
	al = j
	aI = k
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = *(*int32)(unsafe.Add(b, uint32(al)))
	bP = cB ^ 0
	bQ = -2139062144
	if (16843008-bP|bP)&bQ != bQ {
		z = al
		A = aI
		goto i
	}
	bR = al + 4
	aJ = aI + -4
	if 3 < uint32(aJ) {
		al = bR
		aI = aJ
		goto ap
	}
	aK = bR
	am = aJ
D:
	if am == 0 {
		goto r
	}
	z = aK
	A = am
	goto i
A:
	r = base.B2i32(q != bG)
	j = l
	k = q
	goto c
ah:
	S = q + -1
	bH = 0
	bI = base.B2i32(S != bH)
	T = l + 1
	if T&3 == bH {
		r = bI
		j = T
		k = S
		goto c
	}
	if S == 0 {
		r = bI
		j = T
		k = S
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if cx == 0 {
		z = T
		A = S
		goto i
	}
	U = q + -2
	bJ = 0
	bK = base.B2i32(U != bJ)
	V = l + 2
	if V&3 == bJ {
		r = bK
		j = V
		k = U
		goto c
	}
	if U == 0 {
		r = bK
		j = V
		k = U
		goto c
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if cy == 0 {
		z = V
		A = U
		goto i
	}
	W = q + -3
	bL = 0
	bM = base.B2i32(W != bL)
	bN = 3
	X = l + bN
	if X&bN == bL {
		r = bM
		j = X
		k = W
		goto c
	}
	if W == 0 {
		r = bM
		j = X
		k = W
		goto c
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cz == 0 {
		z = X
		A = W
		goto i
	}
	bO = q + -4
	r = base.B2i32(bO != 0)
	j = l + 4
	k = bO
	goto c
aj:
	bT = bS + -1
	if bT != 0 {
		an = an + 1
		bS = bT
		goto ai
	}
	goto r
p:
	if ap != 0 {
		goto aq
	}
	bW = 10433176
ar:
	if ap != 0 {
		goto as
	}
	bX = 10433180
at:
	if aL != 0 {
		goto au
	}
	bY = bX
av:
	bZ = *(*int32)(unsafe.Add(b, uint32(bY)))
	if bZ != 0 {
		B = bZ
		goto k
	}
	goto e
am:
	if bV&255 != 0 {
		goto an
	}
	aL = 0
	goto p
aq:
	bW = 10433184
	goto ar
as:
	bX = 10433188
	goto at
au:
	bY = bW
	goto av
L:
	cK = *(*int32)(unsafe.Add(b, uint32(aN)))
	aP = cK
	goto M
G:
	m.StepsLeft = a - 1
	cM = Fn518(m, ar)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto d
	}
	if cM == 0 {
		goto aw
	}
	aQ = 0
	aR = 90
	goto t
H:
	b1 = 0
	goto I
J:
	b2 = 0
	goto K
aw:
	cO = *(*int32)(unsafe.Add(b, _consts[39]))
	m.StepsLeft = a - 1
	b3 = Fn518(m, cO)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto d
	}
	if b3 != 0 {
		goto ax
	}
	b4 = 91
ay:
	if b3 != 0 {
		goto az
	}
	b5 = 89
aA:
	aQ = b4
	aR = b5
	goto t
ax:
	b4 = 90
	goto ay
az:
	b5 = 0
	goto aA
}
func Fn814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bZ, f, b0, b1, b2, aC, b3, aD, U, D, aE, V, W, X, E, aF int32
	var F, G, c, b4, aG, aH, g, h, b5, b6, b7, b8, b9, ca, cb, k int32
	var cc, d, cd, ce, p, cf, Y, cg, t, ch, ci, cj, ck, u, cl, cm int32
	var cn, co, aI, aJ, Z, aK, aL, cp, aM, aN, aO, v, aP, aQ, aR, aa int32
	var aS, q, cq, aT, ab, cr, cs, aU, ac, ct, cu, cv, cw, ad, aV, aW int32
	var ae, cx, H, aX, cy, aY, I, aZ, a0, a1, af, cz, J, a2, cA, a3 int32
	var K, cB, cC, e, cD, a4, i, j, cE, cF, cG, cH, cI, cJ, cK, l int32
	var n, cL, cM, cN, r, cO, ag, cP, w, cQ, cR, cS, cT, x, cU, cV int32
	var cW, cX, a5, a6, cY, y, a7, a8, a9, ah, ba, s, cZ, bb, ai, c0 int32
	var c1, bc, aj, o int32
	var bd, be, bf, bg, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, bh, bi, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, bj, bk, dO, dP, L, dQ, dR, dS, dT, ak int64
	var bl, bm, al, dU, bn, dV, bo, bp, z, bq, N, br, am, bs, bt, bu int64
	var an, O, A, dW, dX, dY, dZ, bv, ao, bw, ap, aq, bx, ar, as, P int64
	var d0, d1, d2, d3, by, bz, d4, d5, d6, d7, d8, d9, bA, bB, Q, at int64
	var ea, eb, ec, bC, ed, ee, ef, bD, bE, eg, bF, bG, bH, bI, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, bJ, bK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, au, eV, bL, bM, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, bN, bO, e7, e8, B, bP, R, bQ, av int64
	var bR, bS, bT, aw, S, C, e9, fa, fb, fc, bU, ax, bV, ay, az, bW int64
	var aA, aB, T, fd, fe, ff, fg, bX, bY int64
	var fh, fi, fj, fk float64
	_, _ = cg, cP
	bZ = m.G0
	f = bZ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if b0 != 3 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if b1 != 3 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(b3)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if D == 0 {
		F = U
		G = D
		goto g
	}
	if D != U&255 {
		F = U
		G = D
		goto g
	}
	aE = 1
	V = aC + aE
	W = aD + aE
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if E == 0 {
		F = X
		G = E
		goto g
	}
	aF = 1
	if E == X&255 {
		V = V + aF
		W = W + aF
		goto x
	}
	F = X
	G = E
g:
	if G-F&255 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
	m.StepsLeft = b - 1
	c = Fn647(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	aG = f + 28
	aH = f + 24
	g = *(*int32)(unsafe.Add(a, uint32(aH)))
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+216))
	if b5 != 3 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+216))
	if b6 != 3 {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.StepsLeft = b - 1
	cb = Fn7213(m, b8, ca)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto h
	}
	bd = *(*int64)(unsafe.Add(a, uint32(h)))
	be = *(*int64)(unsafe.Add(a, uint32(g)))
	if be < bd {
		goto b
	}
	if bd != be {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if bg < bf {
		goto b
	}
	if bf != bg {
		goto c
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	c3 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if c3 < c2 {
		goto b
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	c5 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if c4 != c5 {
		goto y
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	c7 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if c7 < c6 {
		goto b
	}
y:
	c8 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	c9 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if c8 != c9 {
		goto o
	}
	da = *(*int64)(unsafe.Add(a, uint32(h)+24))
	db = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if da != db {
		goto o
	}
	dc = *(*int64)(unsafe.Add(a, uint32(h)+32))
	dd = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if dd < dc {
		goto b
	}
o:
	de = *(*int64)(unsafe.Add(a, uint32(h)+16))
	df = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if de != df {
		goto i
	}
	dg = *(*int64)(unsafe.Add(a, uint32(h)+24))
	dh = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if dg != dh {
		goto i
	}
	di = *(*int64)(unsafe.Add(a, uint32(h)+32))
	dj = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if di != dj {
		goto i
	}
	dk = *(*int64)(unsafe.Add(a, uint32(h)+40))
	dl = *(*int64)(unsafe.Add(a, uint32(g)+40))
	if dl < dk {
		goto b
	}
i:
	dm = *(*int64)(unsafe.Add(a, uint32(h)+16))
	dn = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if dm != dn {
		goto c
	}
	do = *(*int64)(unsafe.Add(a, uint32(h)+24))
	dp = *(*int64)(unsafe.Add(a, uint32(g)+24))
	if do != dp {
		goto c
	}
	dq = *(*int64)(unsafe.Add(a, uint32(h)+32))
	dr = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if dq != dr {
		goto c
	}
	ds = *(*int64)(unsafe.Add(a, uint32(h)+40))
	dt = *(*int64)(unsafe.Add(a, uint32(g)+40))
	if ds != dt {
		goto c
	}
	du = *(*int64)(unsafe.Add(a, uint32(h)+48))
	dv = *(*int64)(unsafe.Add(a, uint32(g)+48))
	if dv < du {
		goto b
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(k)+56))
	d = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dy = *(*int64)(unsafe.Add(a, uint32(d)))
	dz = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dy - dz
	dA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dA - dB
	dC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	dD = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dC - dD
	dE = *(*int64)(unsafe.Add(a, uint32(d)+24))
	dF = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dE - dF
	dG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	dH = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dG - dH
	dI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	dJ = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dI - dJ
	dK = *(*int64)(unsafe.Add(a, uint32(d)+48))
	dL = *(*int64)(unsafe.Add(a, uint32(k)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dK - dL
	ce = m.G0
	p = ce - 16
	m.G0 = p
	m.StepsLeft = b - 1
	cf = Fn637(m, k, d)
	a = m.M
	b = m.StepsLeft
	if cf == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Y = Fn645(m, k, d)
	a = m.M
	b = m.StepsLeft
	cg = base.B2i32(Y < 0)
	if Y < 0 {
		goto A
	}
	t = d
B:
	ch = *(*int32)(unsafe.Add(a, uint32(t)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+48))
	m.StepsLeft = b - 1
	Fn655(m, ch, ci, cj, ck, p+8)
	a = m.M
	b = m.StepsLeft
	if Y < 0 {
		goto C
	}
	u = k
D:
	cl = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(u)+40))
	co = *(*int32)(unsafe.Add(a, uint32(u)+48))
	m.StepsLeft = b - 1
	Fn655(m, cl, cm, cn, co, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dM = Fn641(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dN = Fn641(m, d)
	a = m.M
	b = m.StepsLeft
	bj = dM - dN
	bk = bj >> 63
	aI = base.I32_wrap_i64(bj ^ bk - bk)
	fh = *(*float64)(unsafe.Add(a, uint32(p)))
	fi = *(*float64)(unsafe.Add(a, uint32(p)+8))
	aJ = aI - base.F64_lt(fh, fi)&base.B2i32(0 < aI)
E:
	m.G0 = p + 16
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_s(aJ)
	Z = cd - cc
	aK = 3600
	aL = base.I32_div_s(Z, aK)
	cp = base.I32_div_s(base.I32_extend16_s(Z-aL*aK), int32(60))
	L = base.I64_extend_i32_s(Z)
	aM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+176))
	dR = *(*int64)(unsafe.Add(a, uint32(k)+176))
	if dR <= dQ {
		aO = aM
		goto F
	}
	aN = 1 - aM
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aN
	dS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	dT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ak = 60
	bl = dS - L + dT*ak
	bm = bl >> 63
	al = bl ^ bm - bm
	dU = base.I64_rem_s(al, ak)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dU
	bn = base.I64_div_s(al, int64(3600))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bn
	dV = base.I64_div_s(bn*-3600+al, ak)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dV
	aO = aN
F:
	bo = base.I64_extend16_s(base.I64_extend_i32_u(cp))
	bp = base.I64_extend_i32_s(aL)
	if aO != 0 {
		goto G
	}
	v = d
H:
	z = 0
	bq = 1000000
	aP = c + 40
	m.StepsLeft = b - 1
	Fn639(m, z, bq, bq, c+48, aP)
	a = m.M
	b = m.StepsLeft
	N = 60
	aQ = c + 32
	m.StepsLeft = b - 1
	Fn639(m, z, N, N, aP, aQ)
	a = m.M
	b = m.StepsLeft
	aR = c + 24
	m.StepsLeft = b - 1
	Fn639(m, z, N, N, aQ, aR)
	a = m.M
	b = m.StepsLeft
	br = 24
	aa = c + 16
	m.StepsLeft = b - 1
	Fn639(m, z, br, br, aR, aa)
	a = m.M
	b = m.StepsLeft
	am = 12
	aS = 8
	q = c + aS
	m.StepsLeft = b - 1
	Fn639(m, z, am, am, q, c)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	m.StepsLeft = b - 1
	Fn639(m, 1, 13, am, v+aS, v)
	a = m.M
	b = m.StepsLeft
	bs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int64)(unsafe.Add(a, uint32(v)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(v)))
	if cq == 0 {
		goto I
	}
	an = bs
	O = bt
	A = bu
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 < an {
		goto p
	}
	if A&3 != 0 {
		goto K
	}
	dW = base.I64_rem_s(A, int64(400))
	aT = 9004320
	dX = base.I64_rem_s(A, int64(100))
	if dX != 0 {
		ab = aT
		goto q
	}
	if dW == 0 {
		ab = aT
		goto q
	}
K:
	ab = 9004384
q:
	dY = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = dY + -1
	dZ = int64(*(*int32)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(O)<<2))))
	bv = an + dZ
	*(*int64)(unsafe.Add(a, uint32(aa))) = bv
	ao = O + 1
	cr = base.B2i32(12 < ao)
	if 12 < ao {
		goto L
	}
	bw = ao
M:
	an = bv
	O = bw
	A = A + base.I64_extend_i32_u(cr)
	goto J
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return o
f:
	m.StepsLeft = b - 1
	e = Fn647(m)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 0
	a4 = f + 4
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+216))
	if cE != 3 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+216))
	if cF != 3 {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)+64))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.StepsLeft = b - 1
	cK = Fn7213(m, cH, cJ)
	a = m.M
	b = m.StepsLeft
	if cK != 0 {
		goto j
	}
	bF = *(*int64)(unsafe.Add(a, uint32(j)))
	bG = *(*int64)(unsafe.Add(a, uint32(i)))
	if bG < bF {
		goto d
	}
	if bF != bG {
		goto e
	}
	bH = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bI = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if bI < bH {
		goto d
	}
	if bH != bI {
		goto e
	}
	eh = *(*int64)(unsafe.Add(a, uint32(j)+16))
	ei = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ei < eh {
		goto d
	}
	ej = *(*int64)(unsafe.Add(a, uint32(j)+16))
	ek = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ej != ek {
		goto N
	}
	el = *(*int64)(unsafe.Add(a, uint32(j)+24))
	em = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if em < el {
		goto d
	}
N:
	en = *(*int64)(unsafe.Add(a, uint32(j)+16))
	eo = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if en != eo {
		goto r
	}
	ep = *(*int64)(unsafe.Add(a, uint32(j)+24))
	eq = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if ep != eq {
		goto r
	}
	er = *(*int64)(unsafe.Add(a, uint32(j)+32))
	es = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if es < er {
		goto d
	}
r:
	et = *(*int64)(unsafe.Add(a, uint32(j)+16))
	eu = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if et != eu {
		goto k
	}
	ev = *(*int64)(unsafe.Add(a, uint32(j)+24))
	ew = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if ev != ew {
		goto k
	}
	ex = *(*int64)(unsafe.Add(a, uint32(j)+32))
	ey = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if ex != ey {
		goto k
	}
	ez = *(*int64)(unsafe.Add(a, uint32(j)+40))
	eA = *(*int64)(unsafe.Add(a, uint32(i)+40))
	if eA < ez {
		goto d
	}
k:
	eB = *(*int64)(unsafe.Add(a, uint32(j)+16))
	eC = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if eB != eC {
		goto e
	}
	eD = *(*int64)(unsafe.Add(a, uint32(j)+24))
	eE = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if eD != eE {
		goto e
	}
	eF = *(*int64)(unsafe.Add(a, uint32(j)+32))
	eG = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if eF != eG {
		goto e
	}
	eH = *(*int64)(unsafe.Add(a, uint32(j)+40))
	eI = *(*int64)(unsafe.Add(a, uint32(i)+40))
	if eH != eI {
		goto e
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(j)+48))
	eK = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if eK < eJ {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	eN = *(*int64)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eO = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(e))) = eN - eO
	eP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	eQ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eP - eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l)+16))
	eS = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eR - eS
	eT = *(*int64)(unsafe.Add(a, uint32(l)+24))
	eU = *(*int64)(unsafe.Add(a, uint32(n)+24))
	au = eT - eU
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = au
	cL = *(*int32)(unsafe.Add(a, uint32(n)+216))
	if cL == 3 {
		bM = au
		goto O
	}
	eV = int64(*(*int32)(unsafe.Add(a, uint32(n)+68)))
	bL = au + eV
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bL
	bM = bL
O:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+216))
	if cM == 3 {
		goto P
	}
	eW = int64(*(*int32)(unsafe.Add(a, uint32(l)+68)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bM - eW
P:
	eX = *(*int64)(unsafe.Add(a, uint32(l)+32))
	eY = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eX - eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l)+40))
	e0 = *(*int64)(unsafe.Add(a, uint32(n)+40))
	e1 = int64(*(*int32)(unsafe.Add(a, uint32(l)+56)))
	e2 = int64(*(*int32)(unsafe.Add(a, uint32(n)+56)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = eZ - (e0 + e1) + e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l)+48))
	e4 = *(*int64)(unsafe.Add(a, uint32(n)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = e3 - e4
	cN = m.G0
	r = cN - 16
	m.G0 = r
	m.StepsLeft = b - 1
	cO = Fn637(m, n, l)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ag = Fn645(m, n, l)
	a = m.M
	b = m.StepsLeft
	cP = base.B2i32(ag < 0)
	if ag < 0 {
		goto R
	}
	w = l
S:
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(w)+48))
	m.StepsLeft = b - 1
	Fn655(m, cQ, cR, cS, cT, r+8)
	a = m.M
	b = m.StepsLeft
	if ag < 0 {
		goto T
	}
	x = n
U:
	cU = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(x)+40))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+48))
	m.StepsLeft = b - 1
	Fn655(m, cU, cV, cW, cX, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e5 = Fn641(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e6 = Fn641(m, l)
	a = m.M
	b = m.StepsLeft
	bN = e5 - e6
	bO = bN >> 63
	a5 = base.I32_wrap_i64(bN ^ bO - bO)
	fj = *(*float64)(unsafe.Add(a, uint32(r)))
	fk = *(*float64)(unsafe.Add(a, uint32(r)+8))
	a6 = a5 - base.F64_lt(fj, fk)&base.B2i32(0 < a5)
V:
	m.G0 = r + 16
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = base.I64_extend_i32_s(a6)
	cY = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if cY != 0 {
		goto W
	}
	y = l
X:
	B = 0
	bP = 1000000
	a7 = e + 40
	m.StepsLeft = b - 1
	Fn639(m, B, bP, bP, e+48, a7)
	a = m.M
	b = m.StepsLeft
	R = 60
	a8 = e + 32
	m.StepsLeft = b - 1
	Fn639(m, B, R, R, a7, a8)
	a = m.M
	b = m.StepsLeft
	a9 = e + 24
	m.StepsLeft = b - 1
	Fn639(m, B, R, R, a8, a9)
	a = m.M
	b = m.StepsLeft
	bQ = 24
	ah = e + 16
	m.StepsLeft = b - 1
	Fn639(m, B, bQ, bQ, a9, ah)
	a = m.M
	b = m.StepsLeft
	av = 12
	ba = 8
	s = e + ba
	m.StepsLeft = b - 1
	Fn639(m, B, av, av, s, e)
	a = m.M
	b = m.StepsLeft
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+68))
	m.StepsLeft = b - 1
	Fn639(m, 1, 13, av, y+ba, y)
	a = m.M
	b = m.StepsLeft
	bR = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int64)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int64)(unsafe.Add(a, uint32(y)))
	if cZ == 0 {
		goto Y
	}
	aw = bR
	S = bS
	C = bT
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 < aw {
		goto s
	}
	if C&3 != 0 {
		goto aa
	}
	e9 = base.I64_rem_s(C, int64(400))
	bb = 9004320
	fa = base.I64_rem_s(C, int64(100))
	if fa != 0 {
		ai = bb
		goto t
	}
	if e9 == 0 {
		ai = bb
		goto t
	}
aa:
	ai = 9004384
t:
	fb = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = fb + -1
	fc = int64(*(*int32)(unsafe.Add(a, uint32(ai+base.I32_wrap_i64(S)<<2))))
	bU = aw + fc
	*(*int64)(unsafe.Add(a, uint32(ah))) = bU
	ax = S + 1
	c0 = base.B2i32(12 < ax)
	if 12 < ax {
		goto ab
	}
	bV = ax
ac:
	aw = bU
	S = bV
	C = C + base.I64_extend_i32_u(c0)
	goto Z
n:
	m.StepsLeft = b
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(aH))) = h
	*(*int32)(unsafe.Add(a, uint32(aG))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	goto c
h:
	bh = *(*int64)(unsafe.Add(a, uint32(h)+176))
	bi = *(*int64)(unsafe.Add(a, uint32(g)+176))
	if bi < bh {
		goto b
	}
	if bh != bi {
		goto c
	}
	dw = *(*int64)(unsafe.Add(a, uint32(h)+48))
	dx = *(*int64)(unsafe.Add(a, uint32(g)+48))
	if dw <= dx {
		goto c
	}
	goto b
z:
	dO = *(*int64)(unsafe.Add(a, uint32(k)+176))
	dP = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aJ = base.I32_trunc_sat_f64_s(base.F64_abs(base.F64_div(base.F64_convert_i64_s(dO-dP), float64(86400))))
	goto E
A:
	t = k
	goto B
C:
	u = d
	goto D
G:
	v = k
	goto H
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+68))
	switch ct {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
u:
	bC = *(*int64)(unsafe.Add(a, uint32(d)+176))
	ed = *(*int64)(unsafe.Add(a, uint32(k)+176))
	if bC-ed < 86400 {
		o = c
		goto a
	}
	ee = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	a0 = f + 20
	a1 = f + 8
	af = 0
	cz = m.G0
	J = cz - 16
	m.G0 = J
	if aZ == af {
		K = af
		goto l
	}
	m.StepsLeft = b - 1
	a2 = Fn633(m, aZ, bC-ee, J+8)
	a = m.M
	b = m.StepsLeft
	if a2 == 0 {
		K = af
		goto l
	}
	if a0 == 0 {
		goto ag
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cA
ag:
	a3 = 1
	if a1 == 0 {
		K = a3
		goto l
	}
	ef = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(a1))) = ef
	K = a3
l:
	m.G0 = J + 16
	if K == 0 {
		o = c
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(d)+176))
	bE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if bE <= bD {
		o = c
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)+56))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bD < bE-base.I64_extend_i32_s(cB-cC) {
		o = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 24
	eg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eg + -1
	o = c
	goto a
p:
	bz = 12
	m.StepsLeft = b - 1
	Fn639(m, 0, bz, bz, q, c)
	a = m.M
	b = m.StepsLeft
	goto ad
I:
	ap = bs
	aq = bt
	bx = bu
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 < ap {
		goto p
	}
	ar = aq + -1
	cs = base.B2i32(ar < 1)
	if ar < 1 {
		goto ai
	}
	as = ar
aj:
	P = bx - base.I64_extend_i32_u(cs)
	if P&3 != 0 {
		goto ak
	}
	d0 = base.I64_rem_s(P, int64(400))
	aU = 9004320
	d1 = base.I64_rem_s(P, int64(100))
	if d1 != 0 {
		ac = aU
		goto v
	}
	if d0 == 0 {
		ac = aU
		goto v
	}
ak:
	ac = 9004384
v:
	d2 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = d2 + -1
	d3 = int64(*(*int32)(unsafe.Add(a, uint32(ac+base.I32_wrap_i64(as)<<2))))
	by = ap + d3
	*(*int64)(unsafe.Add(a, uint32(aa))) = by
	ap = by
	aq = as
	bx = P
	goto ah
L:
	bw = O + -11
	goto M
ai:
	as = aq + 11
	goto aj
ae:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cw != 1 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if ad == 0 {
		o = c
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(d)+176))
	aV = f + 20
	aW = f + 8
	ae = 0
	cx = m.G0
	H = cx - 16
	m.G0 = H
	if ad == ae {
		I = ae
		goto m
	}
	m.StepsLeft = b - 1
	aX = Fn633(m, ad, d8, H+8)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		I = ae
		goto m
	}
	if aV == 0 {
		goto al
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cy
al:
	aY = 1
	if aW == 0 {
		I = aY
		goto m
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(aW))) = d9
	I = aY
m:
	m.G0 = H + 16
	if I == 0 {
		o = c
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(k)+176))
	bB = bA + 86400
	Q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if bB <= Q {
		goto am
	}
	if bB <= Q+L {
		o = c
		goto a
	}
am:
	at = *(*int64)(unsafe.Add(a, uint32(d)+176))
	if at < Q {
		o = c
		goto a
	}
	ea = base.I64_rem_s(L-bA+at, int64(86400))
	if ea <= at-Q {
		o = c
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eb - bp
	ec = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ec - bo
	o = c
	goto a
af:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cu != 0 {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cv == 0 {
		o = c
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(d)+176))
	d5 = *(*int64)(unsafe.Add(a, uint32(k)+176))
	if 86399 < d4+L-d5 {
		o = c
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d6 - bp
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d7 - bo
	o = c
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(a4))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 1
	goto e
j:
	bJ = *(*int64)(unsafe.Add(a, uint32(j)+176))
	bK = *(*int64)(unsafe.Add(a, uint32(i)+176))
	if bK < bJ {
		goto d
	}
	if bJ != bK {
		goto e
	}
	eL = *(*int64)(unsafe.Add(a, uint32(j)+48))
	eM = *(*int64)(unsafe.Add(a, uint32(i)+48))
	if eL <= eM {
		goto e
	}
	goto d
Q:
	e7 = *(*int64)(unsafe.Add(a, uint32(n)+176))
	e8 = *(*int64)(unsafe.Add(a, uint32(l)+176))
	a6 = base.I32_trunc_sat_f64_s(base.F64_abs(base.F64_div(base.F64_convert_i64_s(e7-e8), float64(86400))))
	goto V
R:
	w = n
	goto S
T:
	x = l
	goto U
W:
	y = n
	goto X
an:
	o = e
	goto a
s:
	bY = 12
	m.StepsLeft = b - 1
	Fn639(m, 0, bY, bY, s, e)
	a = m.M
	b = m.StepsLeft
	goto an
Y:
	ay = bR
	az = bS
	bW = bT
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if -1 < ay {
		goto s
	}
	aA = az + -1
	c1 = base.B2i32(aA < 1)
	if aA < 1 {
		goto ap
	}
	aB = aA
aq:
	T = bW - base.I64_extend_i32_u(c1)
	if T&3 != 0 {
		goto ar
	}
	fd = base.I64_rem_s(T, int64(400))
	bc = 9004320
	fe = base.I64_rem_s(T, int64(100))
	if fe != 0 {
		aj = bc
		goto w
	}
	if fd == 0 {
		aj = bc
		goto w
	}
ar:
	aj = 9004384
w:
	ff = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(s))) = ff + -1
	fg = int64(*(*int32)(unsafe.Add(a, uint32(aj+base.I32_wrap_i64(aB)<<2))))
	bX = ay + fg
	*(*int64)(unsafe.Add(a, uint32(ah))) = bX
	ay = bX
	az = aB
	bW = T
	goto ao
ab:
	bV = S + -11
	goto ac
ap:
	aB = az + 11
	goto aq
}
func Fn827(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bj, bS, bT, bU, bV, aR, bW, bk, aS, bl, aT, bm, aU, bX, bn, bY int64
	var bZ, ai, b0, b1 int64
	var b2, c, b3, b4, b5, K, aV, b6, b7, L, aW, b8, b9, N, aX, ca int32
	var cb, O, aY, cc, aZ, bo, bp, aj, P, ak, cd, Q, a0, ce, cf, R int32
	var a1, cg, ch, S, a2, ci, a3, bq, br, al, T, am, cj, U, a4, ck int32
	var a5, bs, bt, an, V, ao, cl, W, a6, cm, cn, X, a7, co, cp, Y int32
	var a8, cq, cr, Z, a9, cs, ct, aa, ba, cu, ap, bb, cv int32
	var bu, bv, ab, bw, bx, ac, e, cw, aq, ar, cx, cy, cz, cA, u, cB float64
	var as, at, cC, cD, cE, cF, v, f, cG, au, av, cH, cI, cJ, cK, w float64
	var cL, aw, ax, cM, cN, cO, cP, x, g, y, cQ, cR, cS, ad, cT, bc float64
	var h, bd, by, i, cU, ay, az, cV, cW, cX, cY, z, cZ, aA, aB, c0 float64
	var c1, c2, c3, A, bz, bA, bB, bC, j, c4, aC, aD, c5, c6, c7, c8 float64
	var B, be, bD, k, C, c9, da, db, ae, dc, bf, l, bE, bg, dd, aE float64
	var aF, de, df, dg, dh, D, t, af, di, dj, dk, ag, dl, bh, n, bF float64
	var bG, o, dm, aG, aH, dn, do, dp, dq, E, p, dr, aI, aJ, ds, dt float64
	var du, dv, F, dw, aK, aL, dx, dy, dz, dA, G, dB, aM, aN, dC, dD float64
	var dE, dF, H, J, dG, aO, aP, dH, dI, dJ, dK, I, q, bH, s, bI float64
	var r, bJ, bK, bL, d, bi, aQ, bM, bN, ah, bO, bP, bQ, bR float64
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = bj
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = 12
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = bj
	bS = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	m.StepsLeft = a - 1
	Fn642(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto r
	}
	m.StepsLeft = a - 1
	c = Fn643(m)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto r
	}
	bT = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(c))) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = aR
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = bV
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = aR
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = aR
	m.StepsLeft = a - 1
	Fn642(m, c, 0)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto r
	}
	bW = *(*int64)(unsafe.Add(b, uint32(c)+176))
	bu = base.F64_convert_i64_s(bW)
	bv = float64(-360)
	ab = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_div(bu, float64(86400)), float64(2.4405875e+06)), float64(-2.451545e+06)), float64(2)), base.F64_div(l1, bv))
	bw = base.F64_add(base.F64_mul(ab, float64(0.9856002585)), float64(356.047))
	bx = base.F64_add(bw, base.F64_mul(base.F64_floor(base.F64_mul(bw, float64(0.002777777777777778))), bv))
	ac = base.F64_add(base.F64_mul(ab, float64(-1.151e-09)), float64(0.016709))
	e = base.F64_mul(bx, float64(0.017453292519943295))
	b5 = m.G0
	K = b5 - 16
	m.G0 = K
	aV = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < uint32(aV) {
		goto x
	}
	if uint32(aV) < 1045430272 {
		u = e
		goto d
	}
	m.StepsLeft = a - 1
	cw = Fn7108(m, e, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	u = cw
d:
	m.G0 = K + 16
	b7 = m.G0
	L = b7 - 16
	m.G0 = L
	aW = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < uint32(aW) {
		goto y
	}
	if uint32(aW) < 1044816030 {
		v = float64(1)
		goto e
	}
	m.StepsLeft = a - 1
	cB = Fn7105(m, e, float64(0))
	b = m.M
	a = m.StepsLeft
	v = cB
e:
	m.G0 = L + 16
	f = base.F64_mul(base.F64_add(bx, base.F64_mul(base.F64_mul(base.F64_mul(ac, float64(57.29577951308232)), u), base.F64_add(base.F64_mul(ac, v), float64(1)))), float64(0.017453292519943295))
	b9 = m.G0
	N = b9 - 16
	m.G0 = N
	aX = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < uint32(aX) {
		goto z
	}
	if uint32(aX) < 1044816030 {
		w = float64(1)
		goto f
	}
	m.StepsLeft = a - 1
	cG = Fn7105(m, f, float64(0))
	b = m.M
	a = m.StepsLeft
	w = cG
f:
	m.G0 = N + 16
	cb = m.G0
	O = cb - 16
	m.G0 = O
	aY = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < uint32(aY) {
		goto A
	}
	if uint32(aY) < 1045430272 {
		x = f
		goto g
	}
	m.StepsLeft = a - 1
	cL = Fn7108(m, f, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	x = cL
g:
	m.G0 = O + 16
	g = base.F64_mul(base.F64_sqrt(base.F64_sub(float64(1), base.F64_mul(ac, ac))), x)
	y = base.F64_sub(w, ac)
	if base.F64_eq(y, y)&base.F64_eq(g, g) != 0 {
		goto B
	}
	h = base.F64_add(g, y)
a:
	bd = base.F64_add(base.F64_add(base.F64_mul(ab, float64(4.70935e-05)), float64(282.9404)), base.F64_mul(h, float64(57.29577951308232)))
	if base.F64_ge(bd, float64(360)) != 0 {
		goto C
	}
	by = bd
D:
	i = base.F64_mul(by, float64(0.017453292519943295))
	cd = m.G0
	Q = cd - 16
	m.G0 = Q
	a0 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if 1072243195 < uint32(a0) {
		goto E
	}
	if uint32(a0) < 1044816030 {
		z = float64(1)
		goto h
	}
	m.StepsLeft = a - 1
	cU = Fn7105(m, i, float64(0))
	b = m.M
	a = m.StepsLeft
	z = cU
h:
	m.G0 = Q + 16
	cf = m.G0
	R = cf - 16
	m.G0 = R
	a1 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if 1072243195 < uint32(a1) {
		goto F
	}
	if uint32(a1) < 1045430272 {
		A = i
		goto i
	}
	m.StepsLeft = a - 1
	cZ = Fn7108(m, i, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	A = cZ
i:
	m.G0 = R + 16
	bz = base.F64_add(base.F64_mul(ab, float64(0.985647352)), float64(818.9874))
	bA = float64(0.002777777777777778)
	bB = float64(-360)
	bC = base.F64_add(l1, base.F64_add(base.F64_add(bz, base.F64_mul(base.F64_floor(base.F64_mul(bz, bA)), bB)), float64(180)))
	j = base.F64_mul(base.F64_add(base.F64_mul(ab, float64(-3.563e-07)), float64(23.4393)), float64(0.017453292519943295))
	ch = m.G0
	S = ch - 16
	m.G0 = S
	a2 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if 1072243195 < uint32(a2) {
		goto G
	}
	if uint32(a2) < 1044816030 {
		B = float64(1)
		goto j
	}
	m.StepsLeft = a - 1
	c4 = Fn7105(m, j, float64(0))
	b = m.M
	a = m.StepsLeft
	B = c4
j:
	m.G0 = S + 16
	be = base.F64_sqrt(base.F64_add(base.F64_mul(y, y), base.F64_mul(g, g)))
	bD = base.F64_mul(A, be)
	k = base.F64_mul(B, bD)
	C = base.F64_mul(be, z)
	if base.F64_eq(C, C)&base.F64_eq(k, k) != 0 {
		goto H
	}
	l = base.F64_add(k, C)
b:
	bE = base.F64_sub(base.F64_add(bC, base.F64_mul(base.F64_floor(base.F64_mul(bC, bA)), bB)), base.F64_mul(l, float64(57.29577951308232)))
	bg = base.F64_add(base.F64_div(base.F64_add(bE, base.F64_mul(base.F64_floor(base.F64_add(base.F64_mul(bE, float64(0.002777777777777778)), float64(0.5))), float64(-360))), float64(-15)), float64(12))
	cj = m.G0
	U = cj - 16
	m.G0 = U
	a4 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if 1072243195 < uint32(a4) {
		goto I
	}
	if uint32(a4) < 1045430272 {
		D = j
		goto k
	}
	m.StepsLeft = a - 1
	dd = Fn7108(m, j, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	D = dd
k:
	m.G0 = U + 16
	t = base.F64_mul(D, bD)
	af = base.F64_sqrt(base.F64_add(base.F64_mul(C, C), base.F64_mul(k, k)))
	if base.F64_eq(af, af)&base.F64_eq(t, t) != 0 {
		goto J
	}
	n = base.F64_add(t, af)
c:
	if l4 == 0 {
		bF = l3
		goto K
	}
	bF = base.F64_add(l3, base.F64_div(float64(-0.2666), be))
K:
	bG = base.F64_mul(bg, float64(3600))
	*(*int64)(unsafe.Add(b, uint32(l9))) = base.I64_trunc_sat_f64_s(base.F64_add(bG, bu))
	o = base.F64_mul(l2, float64(0.017453292519943295))
	cl = m.G0
	W = cl - 16
	m.G0 = W
	a6 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < uint32(a6) {
		goto L
	}
	if uint32(a6) < 1044816030 {
		E = float64(1)
		goto l
	}
	m.StepsLeft = a - 1
	dm = Fn7105(m, o, float64(0))
	b = m.M
	a = m.StepsLeft
	E = dm
l:
	m.G0 = W + 16
	p = base.F64_mul(base.F64_mul(n, float64(57.29577951308232)), float64(0.017453292519943295))
	cn = m.G0
	X = cn - 16
	m.G0 = X
	a7 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(p))>>32)) & 2147483647
	if 1072243195 < uint32(a7) {
		goto M
	}
	if uint32(a7) < 1044816030 {
		F = float64(1)
		goto m
	}
	m.StepsLeft = a - 1
	dr = Fn7105(m, p, float64(0))
	b = m.M
	a = m.StepsLeft
	F = dr
m:
	m.G0 = X + 16
	cp = m.G0
	Y = cp - 16
	m.G0 = Y
	a8 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < uint32(a8) {
		goto N
	}
	if uint32(a8) < 1045430272 {
		G = o
		goto n
	}
	m.StepsLeft = a - 1
	dw = Fn7108(m, o, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	G = dw
n:
	m.G0 = Y + 16
	cr = m.G0
	Z = cr - 16
	m.G0 = Z
	a9 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(p))>>32)) & 2147483647
	if 1072243195 < uint32(a9) {
		goto O
	}
	if uint32(a9) < 1045430272 {
		H = p
		goto o
	}
	m.StepsLeft = a - 1
	dB = Fn7108(m, p, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	H = dB
o:
	m.G0 = Z + 16
	J = base.F64_mul(bF, float64(0.017453292519943295))
	ct = m.G0
	aa = ct - 16
	m.G0 = aa
	ba = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(J))>>32)) & 2147483647
	if 1072243195 < uint32(ba) {
		goto P
	}
	if uint32(ba) < 1045430272 {
		I = J
		goto p
	}
	m.StepsLeft = a - 1
	dG = Fn7108(m, J, float64(0), 0)
	b = m.M
	a = m.StepsLeft
	I = dG
p:
	m.G0 = aa + 16
	q = base.F64_div(base.F64_sub(I, base.F64_mul(G, H)), base.F64_mul(E, F))
	if base.F64_ge(q, float64(1)) == 0 {
		goto Q
	}
	bX = *(*int64)(unsafe.Add(b, uint32(c)+176))
	bn = base.I64_trunc_sat_f64_s(base.F64_add(bG, base.F64_convert_i64_s(bX)))
	*(*int64)(unsafe.Add(b, uint32(l8))) = bn
	*(*int64)(unsafe.Add(b, uint32(l7))) = bn
	bb = -1
s:
	m.StepsLeft = a - 1
	Fn644(m, c)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv == 0 {
		*(*int64)(unsafe.Add(b, uint32(l0)+176)) = bS
		m.StepsLeft = a
		return bb
	}
r:
	m.StepsLeft = a
	return 0
x:
	if !(uint32(aV) < 2146435072) {
		u = base.F64_sub(e, e)
		goto d
	}
	m.StepsLeft = a - 1
	b6 = Fn7107(m, e, K)
	b = m.M
	a = m.StepsLeft
	aq = *(*float64)(unsafe.Add(b, uint32(K)+8))
	ar = *(*float64)(unsafe.Add(b, uint32(K)))
	switch b6 & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	m.StepsLeft = a - 1
	cx = Fn7108(m, ar, aq, 1)
	b = m.M
	a = m.StepsLeft
	u = cx
	goto d
T:
	m.StepsLeft = a - 1
	cA = Fn7105(m, ar, aq)
	b = m.M
	a = m.StepsLeft
	u = base.F64_neg(cA)
	goto d
S:
	m.StepsLeft = a - 1
	cz = Fn7108(m, ar, aq, 1)
	b = m.M
	a = m.StepsLeft
	u = base.F64_neg(cz)
	goto d
R:
	m.StepsLeft = a - 1
	cy = Fn7105(m, ar, aq)
	b = m.M
	a = m.StepsLeft
	u = cy
	goto d
y:
	if !(uint32(aW) < 2146435072) {
		v = base.F64_sub(e, e)
		goto e
	}
	m.StepsLeft = a - 1
	b8 = Fn7107(m, e, L)
	b = m.M
	a = m.StepsLeft
	as = *(*float64)(unsafe.Add(b, uint32(L)+8))
	at = *(*float64)(unsafe.Add(b, uint32(L)))
	switch b8 & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	m.StepsLeft = a - 1
	cC = Fn7105(m, at, as)
	b = m.M
	a = m.StepsLeft
	v = cC
	goto e
W:
	m.StepsLeft = a - 1
	cF = Fn7108(m, at, as, 1)
	b = m.M
	a = m.StepsLeft
	v = cF
	goto e
V:
	m.StepsLeft = a - 1
	cE = Fn7105(m, at, as)
	b = m.M
	a = m.StepsLeft
	v = base.F64_neg(cE)
	goto e
U:
	m.StepsLeft = a - 1
	cD = Fn7108(m, at, as, 1)
	b = m.M
	a = m.StepsLeft
	v = base.F64_neg(cD)
	goto e
z:
	if !(uint32(aX) < 2146435072) {
		w = base.F64_sub(f, f)
		goto f
	}
	m.StepsLeft = a - 1
	ca = Fn7107(m, f, N)
	b = m.M
	a = m.StepsLeft
	au = *(*float64)(unsafe.Add(b, uint32(N)+8))
	av = *(*float64)(unsafe.Add(b, uint32(N)))
	switch ca & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	m.StepsLeft = a - 1
	cH = Fn7105(m, av, au)
	b = m.M
	a = m.StepsLeft
	w = cH
	goto f
Z:
	m.StepsLeft = a - 1
	cK = Fn7108(m, av, au, 1)
	b = m.M
	a = m.StepsLeft
	w = cK
	goto f
Y:
	m.StepsLeft = a - 1
	cJ = Fn7105(m, av, au)
	b = m.M
	a = m.StepsLeft
	w = base.F64_neg(cJ)
	goto f
X:
	m.StepsLeft = a - 1
	cI = Fn7108(m, av, au, 1)
	b = m.M
	a = m.StepsLeft
	w = base.F64_neg(cI)
	goto f
A:
	if !(uint32(aY) < 2146435072) {
		x = base.F64_sub(f, f)
		goto g
	}
	m.StepsLeft = a - 1
	cc = Fn7107(m, f, O)
	b = m.M
	a = m.StepsLeft
	aw = *(*float64)(unsafe.Add(b, uint32(O)+8))
	ax = *(*float64)(unsafe.Add(b, uint32(O)))
	switch cc & 3 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	}
	m.StepsLeft = a - 1
	cM = Fn7108(m, ax, aw, 1)
	b = m.M
	a = m.StepsLeft
	x = cM
	goto g
ac:
	m.StepsLeft = a - 1
	cP = Fn7105(m, ax, aw)
	b = m.M
	a = m.StepsLeft
	x = base.F64_neg(cP)
	goto g
ab:
	m.StepsLeft = a - 1
	cO = Fn7108(m, ax, aw, 1)
	b = m.M
	a = m.StepsLeft
	x = base.F64_neg(cO)
	goto g
aa:
	m.StepsLeft = a - 1
	cN = Fn7105(m, ax, aw)
	b = m.M
	a = m.StepsLeft
	x = cN
	goto g
B:
	bk = base.I64_reinterpret_f64(y)
	aZ = base.I32_wrap_i64(int64(uint64(bk) >> 32))
	bo = base.I32_wrap_i64(bk)
	if aZ+-1072693248|bo == 0 {
		m.StepsLeft = a - 1
		cQ = Fn7102(m, g)
		b = m.M
		a = m.StepsLeft
		h = cQ
		goto a
	}
	bp = int32(uint32(aZ)>>30) & 2
	aS = base.I64_reinterpret_f64(g)
	aj = bp | base.I32_wrap_i64(int64(uint64(aS)>>63))
	P = base.I32_wrap_i64(int64(uint64(aS)>>32)) & 2147483647
	if P|base.I32_wrap_i64(aS) != 0 {
		goto ad
	}
	switch aj {
	default:
		bc = g
	case 2:
		goto ae
	case 3:
		goto af
	}
t:
	h = bc
	goto a
ad:
	ak = aZ & 2147483647
	if ak|bo != 0 {
		goto ag
	}
	h = base.F64_copysign(float64(1.5707963267948966), g)
	goto a
af:
	h = float64(-3.141592653589793)
	goto a
ae:
	h = float64(3.141592653589793)
	goto a
ag:
	if ak != 2146435072 {
		goto ah
	}
	if P == 2146435072 {
		cR = *(*float64)(unsafe.Add(b, uint32(aj<<3)+uint32(_consts[47])))
		h = cR
		goto a
	}
	cT = *(*float64)(unsafe.Add(b, uint32(aj<<3)+uint32(_consts[48])))
	bc = cT
	goto t
ah:
	if P == 2146435072 {
		goto ai
	}
	if uint32(P) <= uint32(ak+67108864) {
		goto aj
	}
ai:
	h = base.F64_copysign(float64(1.5707963267948966), g)
	goto a
aj:
	if bp == 0 {
		goto ak
	}
	if uint32(P+67108864) < uint32(ak) {
		ad = float64(0)
		goto al
	}
ak:
	m.StepsLeft = a - 1
	cS = Fn7102(m, base.F64_abs(base.F64_div(g, y)))
	b = m.M
	a = m.StepsLeft
	ad = cS
al:
	switch aj {
	default:
		bc = ad
		goto t
	case 1:
		goto am
	case 2:
		goto an
	case 3:
	}
	h = base.F64_add(base.F64_add(ad, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
an:
	h = base.F64_sub(float64(3.141592653589793), base.F64_add(ad, float64(-1.2246467991473532e-16)))
	goto a
am:
	h = base.F64_neg(ad)
	goto a
C:
	by = base.F64_add(bd, float64(-360))
	goto D
E:
	if !(uint32(a0) < 2146435072) {
		z = base.F64_sub(i, i)
		goto h
	}
	m.StepsLeft = a - 1
	ce = Fn7107(m, i, Q)
	b = m.M
	a = m.StepsLeft
	ay = *(*float64)(unsafe.Add(b, uint32(Q)+8))
	az = *(*float64)(unsafe.Add(b, uint32(Q)))
	switch ce & 3 {
	default:
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	}
	m.StepsLeft = a - 1
	cV = Fn7105(m, az, ay)
	b = m.M
	a = m.StepsLeft
	z = cV
	goto h
aq:
	m.StepsLeft = a - 1
	cY = Fn7108(m, az, ay, 1)
	b = m.M
	a = m.StepsLeft
	z = cY
	goto h
ap:
	m.StepsLeft = a - 1
	cX = Fn7105(m, az, ay)
	b = m.M
	a = m.StepsLeft
	z = base.F64_neg(cX)
	goto h
ao:
	m.StepsLeft = a - 1
	cW = Fn7108(m, az, ay, 1)
	b = m.M
	a = m.StepsLeft
	z = base.F64_neg(cW)
	goto h
F:
	if !(uint32(a1) < 2146435072) {
		A = base.F64_sub(i, i)
		goto i
	}
	m.StepsLeft = a - 1
	cg = Fn7107(m, i, R)
	b = m.M
	a = m.StepsLeft
	aA = *(*float64)(unsafe.Add(b, uint32(R)+8))
	aB = *(*float64)(unsafe.Add(b, uint32(R)))
	switch cg & 3 {
	default:
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	}
	m.StepsLeft = a - 1
	c0 = Fn7108(m, aB, aA, 1)
	b = m.M
	a = m.StepsLeft
	A = c0
	goto i
at:
	m.StepsLeft = a - 1
	c3 = Fn7105(m, aB, aA)
	b = m.M
	a = m.StepsLeft
	A = base.F64_neg(c3)
	goto i
as:
	m.StepsLeft = a - 1
	c2 = Fn7108(m, aB, aA, 1)
	b = m.M
	a = m.StepsLeft
	A = base.F64_neg(c2)
	goto i
ar:
	m.StepsLeft = a - 1
	c1 = Fn7105(m, aB, aA)
	b = m.M
	a = m.StepsLeft
	A = c1
	goto i
G:
	if !(uint32(a2) < 2146435072) {
		B = base.F64_sub(j, j)
		goto j
	}
	m.StepsLeft = a - 1
	ci = Fn7107(m, j, S)
	b = m.M
	a = m.StepsLeft
	aC = *(*float64)(unsafe.Add(b, uint32(S)+8))
	aD = *(*float64)(unsafe.Add(b, uint32(S)))
	switch ci & 3 {
	default:
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	}
	m.StepsLeft = a - 1
	c5 = Fn7105(m, aD, aC)
	b = m.M
	a = m.StepsLeft
	B = c5
	goto j
aw:
	m.StepsLeft = a - 1
	c8 = Fn7108(m, aD, aC, 1)
	b = m.M
	a = m.StepsLeft
	B = c8
	goto j
av:
	m.StepsLeft = a - 1
	c7 = Fn7105(m, aD, aC)
	b = m.M
	a = m.StepsLeft
	B = base.F64_neg(c7)
	goto j
au:
	m.StepsLeft = a - 1
	c6 = Fn7108(m, aD, aC, 1)
	b = m.M
	a = m.StepsLeft
	B = base.F64_neg(c6)
	goto j
H:
	bl = base.I64_reinterpret_f64(C)
	a3 = base.I32_wrap_i64(int64(uint64(bl) >> 32))
	bq = base.I32_wrap_i64(bl)
	if a3+-1072693248|bq == 0 {
		m.StepsLeft = a - 1
		c9 = Fn7102(m, k)
		b = m.M
		a = m.StepsLeft
		l = c9
		goto b
	}
	br = int32(uint32(a3)>>30) & 2
	aT = base.I64_reinterpret_f64(k)
	al = br | base.I32_wrap_i64(int64(uint64(aT)>>63))
	T = base.I32_wrap_i64(int64(uint64(aT)>>32)) & 2147483647
	if T|base.I32_wrap_i64(aT) != 0 {
		goto ax
	}
	switch al {
	default:
		bf = k
	case 2:
		goto ay
	case 3:
		goto az
	}
u:
	l = bf
	goto b
ax:
	am = a3 & 2147483647
	if am|bq != 0 {
		goto aA
	}
	l = base.F64_copysign(float64(1.5707963267948966), k)
	goto b
az:
	l = float64(-3.141592653589793)
	goto b
ay:
	l = float64(3.141592653589793)
	goto b
aA:
	if am != 2146435072 {
		goto aB
	}
	if T == 2146435072 {
		da = *(*float64)(unsafe.Add(b, uint32(al<<3)+uint32(_consts[47])))
		l = da
		goto b
	}
	dc = *(*float64)(unsafe.Add(b, uint32(al<<3)+uint32(_consts[48])))
	bf = dc
	goto u
aB:
	if T == 2146435072 {
		goto aC
	}
	if uint32(T) <= uint32(am+67108864) {
		goto aD
	}
aC:
	l = base.F64_copysign(float64(1.5707963267948966), k)
	goto b
aD:
	if br == 0 {
		goto aE
	}
	if uint32(T+67108864) < uint32(am) {
		ae = float64(0)
		goto aF
	}
aE:
	m.StepsLeft = a - 1
	db = Fn7102(m, base.F64_abs(base.F64_div(k, C)))
	b = m.M
	a = m.StepsLeft
	ae = db
aF:
	switch al {
	default:
		bf = ae
		goto u
	case 1:
		goto aG
	case 2:
		goto aH
	case 3:
	}
	l = base.F64_add(base.F64_add(ae, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
aH:
	l = base.F64_sub(float64(3.141592653589793), base.F64_add(ae, float64(-1.2246467991473532e-16)))
	goto b
aG:
	l = base.F64_neg(ae)
	goto b
I:
	if !(uint32(a4) < 2146435072) {
		D = base.F64_sub(j, j)
		goto k
	}
	m.StepsLeft = a - 1
	ck = Fn7107(m, j, U)
	b = m.M
	a = m.StepsLeft
	aE = *(*float64)(unsafe.Add(b, uint32(U)+8))
	aF = *(*float64)(unsafe.Add(b, uint32(U)))
	switch ck & 3 {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	}
	m.StepsLeft = a - 1
	de = Fn7108(m, aF, aE, 1)
	b = m.M
	a = m.StepsLeft
	D = de
	goto k
aK:
	m.StepsLeft = a - 1
	dh = Fn7105(m, aF, aE)
	b = m.M
	a = m.StepsLeft
	D = base.F64_neg(dh)
	goto k
aJ:
	m.StepsLeft = a - 1
	dg = Fn7108(m, aF, aE, 1)
	b = m.M
	a = m.StepsLeft
	D = base.F64_neg(dg)
	goto k
aI:
	m.StepsLeft = a - 1
	df = Fn7105(m, aF, aE)
	b = m.M
	a = m.StepsLeft
	D = df
	goto k
J:
	bm = base.I64_reinterpret_f64(af)
	a5 = base.I32_wrap_i64(int64(uint64(bm) >> 32))
	bs = base.I32_wrap_i64(bm)
	if a5+-1072693248|bs == 0 {
		m.StepsLeft = a - 1
		di = Fn7102(m, t)
		b = m.M
		a = m.StepsLeft
		n = di
		goto c
	}
	bt = int32(uint32(a5)>>30) & 2
	aU = base.I64_reinterpret_f64(t)
	an = bt | base.I32_wrap_i64(int64(uint64(aU)>>63))
	V = base.I32_wrap_i64(int64(uint64(aU)>>32)) & 2147483647
	if V|base.I32_wrap_i64(aU) != 0 {
		goto aL
	}
	switch an {
	default:
		bh = t
	case 2:
		goto aM
	case 3:
		goto aN
	}
v:
	n = bh
	goto c
aL:
	ao = a5 & 2147483647
	if ao|bs != 0 {
		goto aO
	}
	n = base.F64_copysign(float64(1.5707963267948966), t)
	goto c
aN:
	n = float64(-3.141592653589793)
	goto c
aM:
	n = float64(3.141592653589793)
	goto c
aO:
	if ao != 2146435072 {
		goto aP
	}
	if V == 2146435072 {
		dj = *(*float64)(unsafe.Add(b, uint32(an<<3)+uint32(_consts[47])))
		n = dj
		goto c
	}
	dl = *(*float64)(unsafe.Add(b, uint32(an<<3)+uint32(_consts[48])))
	bh = dl
	goto v
aP:
	if V == 2146435072 {
		goto aQ
	}
	if uint32(V) <= uint32(ao+67108864) {
		goto aR
	}
aQ:
	n = base.F64_copysign(float64(1.5707963267948966), t)
	goto c
aR:
	if bt == 0 {
		goto aS
	}
	if uint32(V+67108864) < uint32(ao) {
		ag = float64(0)
		goto aT
	}
aS:
	m.StepsLeft = a - 1
	dk = Fn7102(m, base.F64_abs(base.F64_div(t, af)))
	b = m.M
	a = m.StepsLeft
	ag = dk
aT:
	switch an {
	default:
		bh = ag
		goto v
	case 1:
		goto aU
	case 2:
		goto aV
	case 3:
	}
	n = base.F64_add(base.F64_add(ag, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto c
aV:
	n = base.F64_sub(float64(3.141592653589793), base.F64_add(ag, float64(-1.2246467991473532e-16)))
	goto c
aU:
	n = base.F64_neg(ag)
	goto c
L:
	if !(uint32(a6) < 2146435072) {
		E = base.F64_sub(o, o)
		goto l
	}
	m.StepsLeft = a - 1
	cm = Fn7107(m, o, W)
	b = m.M
	a = m.StepsLeft
	aG = *(*float64)(unsafe.Add(b, uint32(W)+8))
	aH = *(*float64)(unsafe.Add(b, uint32(W)))
	switch cm & 3 {
	default:
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	}
	m.StepsLeft = a - 1
	dn = Fn7105(m, aH, aG)
	b = m.M
	a = m.StepsLeft
	E = dn
	goto l
aY:
	m.StepsLeft = a - 1
	dq = Fn7108(m, aH, aG, 1)
	b = m.M
	a = m.StepsLeft
	E = dq
	goto l
aX:
	m.StepsLeft = a - 1
	dp = Fn7105(m, aH, aG)
	b = m.M
	a = m.StepsLeft
	E = base.F64_neg(dp)
	goto l
aW:
	m.StepsLeft = a - 1
	do = Fn7108(m, aH, aG, 1)
	b = m.M
	a = m.StepsLeft
	E = base.F64_neg(do)
	goto l
M:
	if !(uint32(a7) < 2146435072) {
		F = base.F64_sub(p, p)
		goto m
	}
	m.StepsLeft = a - 1
	co = Fn7107(m, p, X)
	b = m.M
	a = m.StepsLeft
	aI = *(*float64)(unsafe.Add(b, uint32(X)+8))
	aJ = *(*float64)(unsafe.Add(b, uint32(X)))
	switch co & 3 {
	default:
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	}
	m.StepsLeft = a - 1
	ds = Fn7105(m, aJ, aI)
	b = m.M
	a = m.StepsLeft
	F = ds
	goto m
a1:
	m.StepsLeft = a - 1
	dv = Fn7108(m, aJ, aI, 1)
	b = m.M
	a = m.StepsLeft
	F = dv
	goto m
a0:
	m.StepsLeft = a - 1
	du = Fn7105(m, aJ, aI)
	b = m.M
	a = m.StepsLeft
	F = base.F64_neg(du)
	goto m
aZ:
	m.StepsLeft = a - 1
	dt = Fn7108(m, aJ, aI, 1)
	b = m.M
	a = m.StepsLeft
	F = base.F64_neg(dt)
	goto m
N:
	if !(uint32(a8) < 2146435072) {
		G = base.F64_sub(o, o)
		goto n
	}
	m.StepsLeft = a - 1
	cq = Fn7107(m, o, Y)
	b = m.M
	a = m.StepsLeft
	aK = *(*float64)(unsafe.Add(b, uint32(Y)+8))
	aL = *(*float64)(unsafe.Add(b, uint32(Y)))
	switch cq & 3 {
	default:
	case 1:
		goto a2
	case 2:
		goto a3
	case 3:
		goto a4
	}
	m.StepsLeft = a - 1
	dx = Fn7108(m, aL, aK, 1)
	b = m.M
	a = m.StepsLeft
	G = dx
	goto n
a4:
	m.StepsLeft = a - 1
	dA = Fn7105(m, aL, aK)
	b = m.M
	a = m.StepsLeft
	G = base.F64_neg(dA)
	goto n
a3:
	m.StepsLeft = a - 1
	dz = Fn7108(m, aL, aK, 1)
	b = m.M
	a = m.StepsLeft
	G = base.F64_neg(dz)
	goto n
a2:
	m.StepsLeft = a - 1
	dy = Fn7105(m, aL, aK)
	b = m.M
	a = m.StepsLeft
	G = dy
	goto n
O:
	if !(uint32(a9) < 2146435072) {
		H = base.F64_sub(p, p)
		goto o
	}
	m.StepsLeft = a - 1
	cs = Fn7107(m, p, Z)
	b = m.M
	a = m.StepsLeft
	aM = *(*float64)(unsafe.Add(b, uint32(Z)+8))
	aN = *(*float64)(unsafe.Add(b, uint32(Z)))
	switch cs & 3 {
	default:
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	}
	m.StepsLeft = a - 1
	dC = Fn7108(m, aN, aM, 1)
	b = m.M
	a = m.StepsLeft
	H = dC
	goto o
a7:
	m.StepsLeft = a - 1
	dF = Fn7105(m, aN, aM)
	b = m.M
	a = m.StepsLeft
	H = base.F64_neg(dF)
	goto o
a6:
	m.StepsLeft = a - 1
	dE = Fn7108(m, aN, aM, 1)
	b = m.M
	a = m.StepsLeft
	H = base.F64_neg(dE)
	goto o
a5:
	m.StepsLeft = a - 1
	dD = Fn7105(m, aN, aM)
	b = m.M
	a = m.StepsLeft
	H = dD
	goto o
Q:
	if base.F64_le(q, float64(-1)) == 0 {
		goto a8
	}
	bY = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	*(*int64)(unsafe.Add(b, uint32(l7))) = bY + -43200
	bZ = *(*int64)(unsafe.Add(b, uint32(l0)+176))
	*(*int64)(unsafe.Add(b, uint32(l8))) = bZ + 43200
	bb = 1
	goto s
P:
	if !(uint32(ba) < 2146435072) {
		I = base.F64_sub(J, J)
		goto p
	}
	m.StepsLeft = a - 1
	cu = Fn7107(m, J, aa)
	b = m.M
	a = m.StepsLeft
	aO = *(*float64)(unsafe.Add(b, uint32(aa)+8))
	aP = *(*float64)(unsafe.Add(b, uint32(aa)))
	switch cu & 3 {
	default:
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	}
	m.StepsLeft = a - 1
	dH = Fn7108(m, aP, aO, 1)
	b = m.M
	a = m.StepsLeft
	I = dH
	goto p
bb:
	m.StepsLeft = a - 1
	dK = Fn7105(m, aP, aO)
	b = m.M
	a = m.StepsLeft
	I = base.F64_neg(dK)
	goto p
ba:
	m.StepsLeft = a - 1
	dJ = Fn7108(m, aP, aO, 1)
	b = m.M
	a = m.StepsLeft
	I = base.F64_neg(dJ)
	goto p
a9:
	m.StepsLeft = a - 1
	dI = Fn7105(m, aP, aO)
	b = m.M
	a = m.StepsLeft
	I = dI
	goto p
a8:
	ai = base.I64_reinterpret_f64(q)
	ap = base.I32_wrap_i64(int64(uint64(ai)>>32)) & 2147483647
	if uint32(ap) < 1072693248 {
		goto bc
	}
	if ap+-1072693248|base.I32_wrap_i64(ai) != 0 {
		goto bd
	}
	if -1 < ai {
		goto be
	}
	bH = float64(3.141592653589793)
bf:
	ah = bH
q:
	bO = base.F64_div(base.F64_mul(ah, float64(57.29577951308232)), float64(15))
	bP = base.F64_sub(bg, bO)
	bQ = float64(3600)
	b0 = *(*int64)(unsafe.Add(b, uint32(c)+176))
	*(*int64)(unsafe.Add(b, uint32(l7))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bP, bQ), base.F64_convert_i64_s(b0)))
	bR = base.F64_add(bg, bO)
	b1 = *(*int64)(unsafe.Add(b, uint32(c)+176))
	*(*int64)(unsafe.Add(b, uint32(l8))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bR, bQ), base.F64_convert_i64_s(b1)))
	*(*float64)(unsafe.Add(b, uint32(l5))) = bP
	*(*float64)(unsafe.Add(b, uint32(l6))) = bR
	bb = 0
	goto s
bc:
	if 1071644671 < uint32(ap) {
		goto bg
	}
	if uint32(ap) < 1012924417 {
		bN = float64(1.5707963267948966)
		goto w
	}
	s = base.F64_mul(q, q)
	ah = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(q, base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), q), float64(1.5707963267948966))
	goto q
bd:
	ah = base.F64_div(float64(0), base.F64_sub(q, q))
	goto q
be:
	bH = float64(0)
	goto bf
w:
	ah = bN
	goto q
bg:
	if !(-1 < ai) {
		bI = float64(1)
		r = base.F64_mul(base.F64_add(q, bI), float64(0.5))
		bJ = base.F64_sqrt(r)
		bK = base.F64_sub(float64(1.5707963267948966), base.F64_add(bJ, base.F64_add(base.F64_mul(bJ, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bI))), float64(-6.123233995736766e-17))))
		ah = base.F64_add(bK, bK)
		goto q
	}
	bL = float64(1)
	d = base.F64_mul(base.F64_sub(bL, q), float64(0.5))
	bi = base.F64_sqrt(d)
	aQ = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bi) & -4294967296)
	bM = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bL)), bi), base.F64_div(base.F64_sub(d, base.F64_mul(aQ, aQ)), base.F64_add(bi, aQ))), aQ)
	bN = base.F64_add(bM, bM)
	goto w
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, d, e, K, L, aD, x, y, aE, aF, N, aG, aH, f, z, aI int32
	var aJ, O, P, Q, aK, aL, k, A, aM, aN, R, S, T, aO, aP, g int32
	var U, B, aQ, aR, V, W, X, aS, aT, h, Y, Z, C, aU, aV, aa int32
	var ab, ac, aW, aX, l, ad, ae, af, D, aY, aZ, ag, ah, ai, a0, a1 int32
	var n, o, p, q, r, c, a2, aj, a3, s, a4, E, ak, al, a5, a6 int32
	var a7, F, a8, am, a9, t, ba, bb, an, u, ao, ap, aq, bc, v, ar int32
	var as, at, bd, be, au, bf, i, j, G, H, I, J, bg int32
	var bh, bi, w, av, aw, ax, ay, bj, bk, az, bl, bm, bn, bo, bp, aA int64
	var bq, aB int64
	aC = m.G0
	d = aC - 32
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = -7
	if uint32(K) < uint32(e+K) {
		goto l
	}
	L = 1
	m.StepsLeft = b - 1
	Fn3420(m, L, 6)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = 0
	G = L
	H = x
	I = x
	J = x
e:
	m.StepsLeft = b - 1
	Fn3421(m, G, J, 0, H, I)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return
l:
	y = l0 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aE != 4 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aF
n:
	f = 1
	if e == f {
		n = f
		o = f
		p = f
		q = f
		r = f
		goto d
	}
	z = l0 + 64
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aI + -1 {
	case 0:
		O = 0
		P = 1
		goto f
	default:
	case 3:
		goto o
	}
	Q = 2
	m.StepsLeft = b - 1
	aK = Fn3446(m, z, d+24, Q)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		i = z
		j = Q
		goto b
	}
	k = 0
p:
	if 3 <= uint32(e) {
		goto q
	}
	U = 1
r:
	Y = U
	Z = 1
s:
	ad = Y
	ae = Z
	af = 1
t:
	n = 1
	o = ad
	p = ae
	q = af
	r = k
d:
	m.StepsLeft = b - 1
	c = Fn643(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l2 == 0 {
		goto u
	}
	aj = 0
	a3 = m.G0
	s = a3 - 16
	m.G0 = s
	m.StepsLeft = b - 1
	a4 = Fn6931(m, s, aj)
	a = m.M
	b = m.StepsLeft
	if a4 == aj {
		goto v
	}
	m.StepsLeft = b - 1
	bh = Fn6935(m, 0)
	a = m.M
	b = m.StepsLeft
	w = bh
w:
	m.G0 = s + 16
	E = 0
	m.StepsLeft = b - 1
	Fn605(m, w, c, c+8, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	av = 86400
	aw = base.I64_rem_s(w, av)
	ax = aw>>63&av + aw
	ak = base.I32_wrap_i64(ax)
	al = 60
	a5 = base.I32_rem_u_s(ak, al)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(a5)
	a6 = base.I32_div_u_s(ak, int32(3600))
	ay = base.I64_extend_i32_u(a6)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	a7 = base.I32_div_s(base.I32_wrap_i64(ay*4294963696+ax), al)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(a7)
	an = 0
x:
	bl = int64(*(*int32)(unsafe.Add(a, uint32(d)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bl
	if r != 0 {
		goto y
	}
	bm = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bm
y:
	if o != 0 {
		goto z
	}
	bn = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bn
z:
	if p != 0 {
		goto A
	}
	bo = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
A:
	if q != 0 {
		goto B
	}
	bp = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bp
B:
	if n != 0 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 70 <= uint32(u) {
		goto D
	}
	ao = 2000
E:
	ap = u + ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	aq = ap
F:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(aq)
C:
	m.StepsLeft = b - 1
	Fn642(m, c, an)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	v = d + 4
	aA = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if 18446744069414584319 < uint64(aA+-2147483648) {
		goto G
	}
	ar = 0
	if v == ar {
		as = ar
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	at = 0
H:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn644(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto I
	}
	au = 0
	m.StepsLeft = b - 1
	Fn6840(m, au, 2, 8443261, au)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto c
	}
a:
	m.StepsLeft = b
	return
m:
	N = 1
	m.StepsLeft = b - 1
	aG = Fn3446(m, y, d+28, N)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto n
	}
	G = 9
	H = 0
	I = y
	J = N
	goto e
b:
	G = 9
	H = 1
	I = i
	J = j
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	k = P
	goto p
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	O = aJ
	P = 0
	goto f
J:
	D = l0 + 128
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	switch aY + -1 {
	case 0:
		ag = 0
		ah = 1
		goto h
	default:
	case 3:
		goto K
	}
	ai = 6
	m.StepsLeft = b - 1
	a0 = Fn3446(m, D, d+8, ai)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		i = D
		j = ai
		goto b
	}
	n = 0
	o = g
	p = h
	q = l
	r = k
	goto d
L:
	C = l0 + 112
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	switch aU + -1 {
	case 0:
		aa = 0
		ab = 1
		goto i
	default:
	case 3:
		goto M
	}
	ac = 5
	m.StepsLeft = b - 1
	aW = Fn3446(m, C, d+12, ac)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		i = C
		j = ac
		goto b
	}
	l = 0
N:
	if e == 6 {
		goto J
	}
	ad = g
	ae = h
	af = l
	goto t
O:
	B = l0 + 96
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch aQ + -1 {
	case 0:
		V = 1
		W = 0
		goto j
	default:
	case 3:
		goto P
	}
	X = 4
	m.StepsLeft = b - 1
	aS = Fn3446(m, B, d+16, X)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		i = B
		j = X
		goto b
	}
	h = 0
Q:
	if 5 <= uint32(e) {
		goto L
	}
	Y = g
	Z = h
	goto s
q:
	A = l0 + 80
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch aM + -1 {
	case 0:
		R = 1
		S = 0
		goto k
	default:
	case 3:
		goto R
	}
	T = 3
	m.StepsLeft = b - 1
	aO = Fn3446(m, A, d+20, T)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		i = A
		j = T
		goto b
	}
	g = 0
S:
	if e != 3 {
		goto O
	}
	U = g
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	g = R
	goto S
R:
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	R = 0
	S = aN
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	h = V
	goto Q
P:
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	V = 0
	W = aR
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	l = ab
	goto N
M:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = aV
	ab = 0
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	n = ah
	o = g
	p = h
	q = l
	r = k
	goto d
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = aZ
	ah = 0
	goto h
u:
	m.StepsLeft = b - 1
	F = Fn873(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = F
	am = 0
	a9 = m.G0
	t = a9 - 16
	m.G0 = t
	m.StepsLeft = b - 1
	ba = Fn6931(m, t, am)
	a = m.M
	b = m.StepsLeft
	if ba == am {
		goto T
	}
	m.StepsLeft = b - 1
	bj = Fn6935(m, 0)
	a = m.M
	b = m.StepsLeft
	az = bj
U:
	m.G0 = t + 16
	m.StepsLeft = b - 1
	Fn608(m, c, az)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	an = F
	goto x
v:
	bi = *(*int64)(unsafe.Add(a, uint32(s)))
	w = bi
	goto w
T:
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	az = bk
	goto U
D:
	if 100 < uint32(u) {
		aq = u
		goto F
	}
	ao = 1900
	goto E
g:
	at = as
	goto H
G:
	if v == 0 {
		aB = aA
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	bq = *(*int64)(unsafe.Add(a, uint32(c)+176))
	aB = bq
V:
	as = base.I32_wrap_i64(aB)
	goto g
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	goto c
}
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, d, B, C, D, ap, q, r, aq, ar, E, as, at, F, s, au int32
	var av, G, H, I, aw, ax, J, ay, o, az, K, aA, aB, L, N, O int32
	var P, Q, R, S, aC, aD, aE, c, aF, t, T, U, aG, aH, aI, u int32
	var aJ, aK, V, aL, aM, W, v, p, aN, aO, aP, aQ, X, Y, w, aR int32
	var e, j, Z, aa, ab, aS, f, aT, h, aU, aV, k, aW, aX, l, aY int32
	var ac, aZ, ad, a0, a1, x, ae, g, af, a2, a3, a4, a5, n, a6, a7 int32
	var i, a8, ag, ah, ai, a9, ba, y, bb int32
	var bc, bd, aj, z, ak, al, am, an, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, A, bn, bo, bp, bq, br, bs, bt int64
	ao = m.G0
	d = ao - 64
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = -3
	if uint32(C) < uint32(B+C) {
		goto l
	}
	D = 1
	m.StepsLeft = b - 1
	Fn3420(m, D, 2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = 0
	P = D
	Q = q
	R = q
	S = q
m:
	m.StepsLeft = b - 1
	Fn3421(m, P, S, 0, Q, R)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	m.G0 = d + 64
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn643(m)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if l2 == 0 {
		goto n
	}
	z = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	t = 0
	m.StepsLeft = b - 1
	Fn605(m, z, c, c+8, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	ak = 86400
	al = base.I64_rem_s(z, ak)
	am = al>>63&ak + al
	T = base.I32_wrap_i64(am)
	U = 60
	aG = base.I32_rem_u_s(T, U)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(aG)
	aH = base.I32_div_u_s(T, int32(3600))
	an = base.I64_extend_i32_u(aH)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = an
	aI = base.I32_div_s(base.I32_wrap_i64(an*4294963696+am), U)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(aI)
	V = 0
o:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(bf)
	bg = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*uint32)(unsafe.Add(a, uint32(d)+20)) = uint32(bg)
	bh = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(bh)
	bi = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(bi)
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aL + -1
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aM + -1900
	bj = *(*int64)(unsafe.Add(a, uint32(c)))
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	bm = Fn596(m, bj, bk, bl, 0)
	a = m.M
	b = m.StepsLeft
	*(*uint32)(unsafe.Add(a, uint32(d)+32)) = uint32(bm)
	A = *(*int64)(unsafe.Add(a, uint32(c)))
	bn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if A&3 != 0 {
		goto p
	}
	bp = base.I64_rem_s(A, int64(400))
	W = 8643424
	bq = base.I64_rem_s(A, int64(100))
	if bq != 0 {
		v = W
		goto d
	}
	if bp == 0 {
		v = W
		goto d
	}
p:
	v = 8643488
d:
	br = int64(*(*int32)(unsafe.Add(a, uint32(v+base.I32_wrap_i64(bn)<<2))))
	bs = bo + br + -1
	*(*uint32)(unsafe.Add(a, uint32(d)+36)) = uint32(bs)
	if l2 == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	X = 8521336
	Y = 0
r:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	m.StepsLeft = b - 1
	w = Fn5403(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	e = w
	j = 256
	Z = -5
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 16
	ab = e + aa
	aS = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	f = Fn7069(m, ab, j, aS+aa, d+8)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if f&j != f {
		g = e
		af = j
		goto t
	}
	h = j << 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aU&64 != 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn5417(m, e, h|24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aX & -513
	x = k
u:
	ae = Z + 1
	if ae != 0 {
		e = x
		j = h
		Z = ae
		goto s
	}
	g = x
	af = h
t:
	m.StepsLeft = b - 1
	Fn644(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l2 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn652(m, Y)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
v:
	if f == 0 {
		goto f
	}
	if f == af {
		goto f
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a4&64 != 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5 != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn5417(m, g, f&-8+24)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a7 & -513
	y = n
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if aE != 0 {
		goto c
	}
	goto i
l:
	r = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq != 6 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ar
y:
	F = 1
	if B == F {
		I = F
		goto j
	}
	s = l0 + 64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch au + -1 {
	case 0:
		G = 0
		H = 1
		goto k
	default:
	case 3:
		goto z
	}
	K = 2
	m.StepsLeft = b - 1
	aA = Fn3446(m, s, d+56, K)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto w
	}
	L = 1
	N = s
	O = K
A:
	P = 9
	Q = L
	R = N
	S = O
	goto m
a:
	m.StepsLeft = b
	return
x:
	E = 1
	m.StepsLeft = b - 1
	as = Fn3453(m, r, d+60, E)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto y
	}
	L = 4
	N = r
	O = E
	goto A
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if ax == 0 {
		goto i
	}
	if I == 0 {
		goto c
	}
	J = 0
	ay = m.G0
	o = ay - 16
	m.G0 = o
	m.StepsLeft = b - 1
	az = Fn6931(m, o, J)
	a = m.M
	b = m.StepsLeft
	if az == J {
		goto B
	}
	m.StepsLeft = b - 1
	bc = Fn6935(m, 0)
	a = m.M
	b = m.StepsLeft
	aj = bc
C:
	m.G0 = o + 16
	*(*uint32)(unsafe.Add(a, uint32(d)+56)) = uint32(aj)
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = G
	I = H
	goto j
z:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	G = av
	H = 0
	goto k
B:
	bd = *(*int64)(unsafe.Add(a, uint32(o)))
	aj = bd
	goto C
n:
	m.StepsLeft = b - 1
	u = Fn873(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = u
	be = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	m.StepsLeft = b - 1
	Fn608(m, c, be)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = u
	goto o
q:
	bt = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	m.StepsLeft = b - 1
	p = Fn634(m, bt, V)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = aQ
	Y = p
	goto r
e:
	m.StepsLeft = b - 1
	l = Fn5415(m, h|24)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = aZ + 1
	if ad == ac {
		goto D
	}
	base.MemoryCopy(m, l+16, ab, ad)
D:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a0&64 != 0 {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + -1
E:
	x = l
	goto u
f:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	m.StepsLeft = b - 1
	i = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ah = f + 1
	if ah == ag {
		goto F
	}
	ai = 16
	base.MemoryCopy(m, i+ai, g+ai, ah)
F:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a9&64 != 0 {
		y = i
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ba + -1
	y = i
	goto h
}
func Fn1257(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, V, W, z, aK, aL, l, A, e, X, aM, Y, aN, aO, aP int32
	var Z, aa, aQ, B, n, ab, o, aR, aS, aT, C, aU, aV, ac, ad, D int32
	var E, ae, aW, af, aX, aY, ag, F, aZ, ah, ai, a0, aj, a1, ak, al int32
	var a2, a3, a4, G, f, p, a5, H, am, an, ao, ap, a6, I, J, K int32
	var g, aq, q, a7, a8, a9, ar, L, ba, bb, bc, bd, N, r, be, as int32
	var bf, bg, bh, bi, O, h, s, bj, P, at, au, av, Q, bk, aw, ax int32
	var t, R, ay, bl, S, bm, bn, az, T, bo, aA, aB, bp, aC, bq, aD int32
	var br, bs, bt, U, u, bu, aE, bv, v int32
	var aF, aG, i, w, aH, x, bw, bx, aI, j, k, aJ, y, by, bz int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		v = 1
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&4 == 0 {
		goto n
	}
	Z = int32(uint32(z) >> 16)
o:
	aF = base.I64_extend_i32_u(d)
	if Z&255 != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aa == aQ {
		goto f
	}
	aG = 0
	B = 8
	n = aa
	i = aG
	w = aG
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(n)) <= uint64(w) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = ab + B
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aR == 0 {
		ad = n
		aH = i
		goto r
	}
	if w == i {
		ac = n
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	aT = *(*int32)(unsafe.Add(a, uint32(o+-8)))
	C = ab + base.I32_wrap_i64(i)<<4
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = aV
s:
	ad = ac
	aH = i + 1
r:
	B = B + 16
	n = ad
	i = aH
	w = w + 1
	goto q
a:
	m.StepsLeft = b
	return v
n:
	if z&16 != 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = aK + 20
	A = aL
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A < 1 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X&64 != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto c
	}
	if X&128 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
u:
	l = l + 24
	A = A + -1
	goto t
g:
	m.StepsLeft = b - 1
	Fn5211(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	Z = aP
	goto o
v:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	v = 1
	goto a
p:
	al = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[49]))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, _consts[50]))
	G = a2 * 12
	f = a3
	p = a4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 0 {
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a5 != c {
		ao = f
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(H) < uint32(f) {
		goto z
	}
	am = f
A:
	if uint32(H) < uint32(al) {
		goto B
	}
	an = am
C:
	ao = an
y:
	G = G + -12
	f = ao
	p = p + 12
	goto w
f:
	D = d + -1
	E = d<<4 + -8
	x = aF + -1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto h
	}
	ae = 0
	aW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.StepsLeft = b - 1
	af = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, V, ae, D)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	if aY != 0 {
		v = ae
		goto a
	}
	if x == base.I64_extend_i32_s(af) {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = ag + E
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	ah = af << 4
	ai = ag + ah
	bw = *(*int64)(unsafe.Add(a, uint32(ai)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	aj = F + -8
	bx = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = bw
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = a1 + ah
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(ak))) = bx
E:
	D = D + -1
	E = E + -16
	x = x + -1
	goto D
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ap == a6 {
		goto i
	}
	aI = 0
	I = 8
	J = ap
	K = al
	j = aI
	k = aI
	g = f
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(J)) <= uint64(k) {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = aq + I
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a7 == 0 {
		aw = J
		aJ = j
		ax = g
		goto j
	}
	if k == j {
		Q = g
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q+-4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q+-8)))
	ar = base.I32_wrap_i64(j)
	L = aq + ar<<4
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if k != base.I64_extend_i32_s(g) {
		Q = g
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if bb == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, _consts[49]))
	bd = *(*int32)(unsafe.Add(a, _consts[50]))
	N = bc * 12
	r = bd
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if be != c {
		goto l
	}
	as = r + 4
	bf = *(*int32)(unsafe.Add(a, uint32(as)))
	if bf != K {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
l:
	N = N + -12
	r = r + 12
	goto G
z:
	am = H
	goto A
B:
	an = f
	goto C
i:
	t = d + -1
	R = d<<4 + -8
	y = aF + -1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto h
	}
	ay = 0
	bl = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.StepsLeft = b - 1
	S = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, V, ay, t)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, _consts[51]))
	if bn != 0 {
		v = ay
		goto a
	}
	if y == base.I64_extend_i32_s(S) {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = az + R
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	aA = S << 4
	aB = az + aA
	by = *(*int64)(unsafe.Add(a, uint32(aB)))
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = bp
	aC = T + -8
	bz = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = by
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = bq + aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(aD))) = bz
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if br == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, _consts[49]))
	bt = *(*int32)(unsafe.Add(a, _consts[50]))
	U = bs * 12
	u = bt
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if bu != c {
		goto m
	}
	aE = u + 4
	bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bv != S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = t
m:
	U = U + -12
	u = u + 12
	goto I
j:
	I = I + 16
	J = aw
	K = K + 1
	j = aJ
	k = k + 1
	g = ax
	goto F
e:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = bk
	aJ = j + 1
	ax = Q
	goto j
k:
	bg = *(*int32)(unsafe.Add(a, _consts[49]))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, _consts[50]))
	O = bg * 12
	h = bh
	s = bi
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if bj != c {
		av = h
		goto L
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if uint32(P) < uint32(h) {
		goto M
	}
	at = h
N:
	if uint32(P) < uint32(g+1) {
		goto O
	}
	au = at
P:
	av = au
L:
	O = O + -12
	h = av
	s = s + 12
	goto J
K:
	Q = h
	goto e
M:
	at = P
	goto N
O:
	au = h
	goto P
b:
	t = t + -1
	R = R + -16
	y = y + -1
	goto H
	goto b
}
func Fn1280(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, c, B, Y, C, D, Z, o, d, aa, E, ab, F, ac, ad int32
	var ae, p, q, af, ag, G, ah, ai, H, I, s, t, u, v, aj, J int32
	var ak, K, al, am, an, e, ao, L, ap, aq, h, f, k, w, N, ar int32
	var i, as, O, at, au, av, P, aw, r, ax, x, y, ay, Q, az, aA int32
	var aB, aC, aD, aE, l, z, R, aF, g, aG, S, aH, aI, aJ, T, aK int32
	var n, aL, aM, A, aN, U, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var V, aW, W int64
	_, _ = aO, aS
	j = 0
	X = m.G0
	c = X - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B&-2 == 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = 0
	s = C
	t = j
	u = 1
	v = C
e:
	m.StepsLeft = b - 1
	Fn3421(m, u, t, 0, s, v)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = f
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f - aU + aV
	goto f
c:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = W
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aA = Fn5201(m, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	l = aD
	z = aE
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if R == 0 {
		goto b
	}
	if R != 10 {
		g = l
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	g = aF + 8
o:
	if p == 0 {
		goto p
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aG == 0 {
		n = g
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
	n = g
g:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	A = Fn1281(m, g, aL, aM, c+16, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	aO = Fn3496(m, U, A, n)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, n)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, A)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
b:
	l = l + (aC<<1&8 ^ 24)
	z = z + -1
	goto n
r:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	goto c
h:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	K = Fn5201(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	m.StepsLeft = b - 1
	Fn5205(m, K)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = ao + L<<4
	f = L
	k = ap
	w = aq
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if N == 0 {
		x = h
		y = f
		goto i
	}
	if N != 10 {
		i = k
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	i = ar + 8
t:
	if p == 0 {
		goto u
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if as == 0 {
		r = i
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
	r = i
j:
	aW = *(*int64)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(h))) = aW
	x = h + 16
	y = f + 1
i:
	h = x
	f = y
	k = k + (an<<1&8 ^ 24)
	w = w + -1
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto h
l:
	D = 9
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 7 {
		goto w
	}
	s = 6
	t = 1
	u = D
	v = l0 + 48
	goto e
a:
	m.StepsLeft = b
	return
w:
	o = l0 + 64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aa + -1 {
	case 0:
		goto x
	default:
	case 3:
		goto y
	case 5:
		goto z
	}
	F = 2
	m.StepsLeft = b - 1
	ac = Fn3455(m, o, c+60, c+56, F)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto k
	}
	H = F
	I = o
A:
	s = 29
	t = H
	u = D
	v = I
	goto e
d:
	if B == 2 {
		goto h
	}
	q = l0 + 80
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch af + -1 {
	case 0:
		goto v
	default:
	case 3:
		goto B
	case 5:
		goto r
	}
	G = 3
	m.StepsLeft = b - 1
	ah = Fn3455(m, q, c+52, c+48, G)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto c
	}
	H = G
	I = q
	goto A
k:
	p = 0
	goto d
z:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	goto k
x:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	p = 1
	goto d
y:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	p = E
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	goto c
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	av = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	P = Fn1281(m, i, au, av, c+32, c+64)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if P == 0 {
		x = h
		y = f
		goto i
	}
	r = P
	goto j
p:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	T = Fn1281(m, g, aI, aJ, c+32, c+64)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	n = T
	goto g
q:
	m.StepsLeft = b - 1
	aS = Fn5240(m, U, n)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var dJ, c, dK, G, H, aT, aU, dL, aV, aW, aX, aY, aZ, a0, a1, af int32
	var a2, a3, a4, a5, ag, dM, dN, h, i, a6, dO, a7, dP, a8, dQ, a9 int32
	var dR, ba, dS, bb, dT, bc, dU, bd, dV, be, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, bf, I, J, bg, K, bh, d4, L, bi, N, bj, r, bk, d5 int32
	var bl, bm, d6, bn, bo, d7, bp, bq, br, d8, O, bs, d9, bt, ea, bu int32
	var eb, bv, ec, bw, ed, ee, ef, eg, eh, ei, ej, ek, bx, q, j, by int32
	var P, ah, ai, aj, Q, ak, al, bz, bA, bB, bC, el, bD, R, am, an int32
	var ao, ap, aq, ar, bE, bF, bG, bH, em, as, en, s, eo, at, au, av int32
	var aw, bI, bJ, bK, S, ax, bL, T, bM, U, bN, t, bO, ep, bP, bQ int32
	var eq, bR, bS, er, bT, bU, bV, es, bW, et, bX, eu, bY, ev, bZ, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, b0, u, ay, v, C, az, aA int32
	var aB, e, aC, aD, aE, b1, b2, b3, b4, eG, b5, b6, b7, b8, eH, V int32
	var eI, b9, eJ, eK, eL, ca, eM, eN, eO, eP, cb, cc, k, cd, eQ, ce int32
	var cf, eR, cg, ch, eS, ci, cj, eT, ck, eU, cl, eV, cm, eW, cn, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, co, W, cp, cq, cr, D, cs, ct int32
	var cu, e6, cv, e7, e8, e9, cw, cx, cy, cz, cA, cB, cC, aF, cD, cE int32
	var cF, cG, aG, fa, fb, l, n, cH, fc, cI, fd, cJ, fe, cK, ff, cL int32
	var fg, cM, fh, cN, fi, cO, fj, cP, fk, fl, fm, fn, fo, fp, fq, fr int32
	var cQ, X, Y, cR, Z, cS, fs, aa, cT, ab, cU, w, cV, ft, cW, cX int32
	var fu, cY, cZ, fv, c0, c1, c2, fw, ac, c3, fx, c4, fy, c5, fz, c6 int32
	var fA, c7, fB, fC, fD, fE, fF, fG, fH, fI, c8, x, fJ, c9, da, db int32
	var dc, d, y, ad, fK, aH, aI, aJ, aK, dd, de, aL, df, fL, fM, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, dg, dh int32
	var f2, di, z, aM, A, E, aN, aO, aP, f, aQ, aR, aS, dj, dk, dl int32
	var dm, f3, dn, do, dp, dq, f4, ae, f5, dr, f6, f7, f8, ds, f9, ga int32
	var gb, gc, dt, du, o, dv, gd, dw, dx, ge, dy, dz, gf, dA, dB, gg int32
	var dC, gh, dD, gi, dE, gj, dF, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, B, gv, g, gw, gx, gy, F, dG, gz, gA, gB, dH, dI, gC, gD int32
	var gE, gF, p int32
	var gG int64
	_ = f1
	dJ = m.G0
	c = dJ - 16
	m.G0 = c
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dK != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = 1
k:
	G = l0
	H = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(7 < uint32(H)) {
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
		aU = 1
		dL = aT << (uint(aU) % 32)
		*(*uint8)(unsafe.Add(a, uint32(c+H))) = uint8(dL)
		G = G + base.B2i32(aT != 0)
		H = H + aU
		goto l
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aW = 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aY = 16
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	a0 = 24
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	af = aV<<(uint(aW)%32) | aX<<(uint(aY)%32) | aZ<<(uint(a0)%32) | a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	ag = a2<<(uint(aW)%32) | a3<<(uint(aY)%32) | a4<<(uint(a0)%32) | a5
	if af|ag == 0 {
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+268))
	if ag != dM {
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if af == dN {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+272)) = af
	*(*int32)(unsafe.Add(a, uint32(l2)+268)) = ag
	h = 1
	i = 508
	a6 = a3 << (uint(h) % 32) & i
	dO = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[52])))
	a7 = a4 << (uint(h) % 32) & i
	dP = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	a8 = a2 << (uint(h) % 32) & i
	dQ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[54])))
	a9 = a5 << (uint(h) % 32) & i
	dR = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[55])))
	ba = aZ << (uint(h) % 32) & i
	dS = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56])))
	bb = aX << (uint(h) % 32) & i
	dT = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[57])))
	bc = aV << (uint(h) % 32) & i
	dU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[58])))
	bd = a1 << (uint(h) % 32) & i
	dV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59])))
	be = dO | dP | dQ | dR | dS | dT | dU | dV
	dW = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[60])))
	dX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[61])))
	dY = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[62])))
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[63])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[64])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[65])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[66])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[67])))
	bf = dW | dX | dY | dZ | d0 | d1 | d2 | d3
	I = -16
	J = l2 + 76
	bg = 0
	K = l2 + 264
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto d
	}
	bh = -64
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[68]))))
	L = bg + d4
	bi = 28 - L
	N = int32(int64(int32(uint32(bf)>>(uint(bi)%32))) | int64(bf<<(uint(L)%32)))
	bj = 12
	r = 508
	bk = int32(uint32(N)>>(uint(bj)%32)) & r
	d5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[69])))
	bl = 19
	bm = int32(uint32(N)>>(uint(bl)%32)) & r
	d6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[70])))
	bn = 5
	bo = int32(uint32(N)>>(uint(bn)%32)) & r
	d7 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[71])))
	bp = 127
	bq = 2
	br = N & bp << (uint(bq) % 32)
	d8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[72])))
	O = int32(int64(int32(uint32(be)>>(uint(bi)%32))) | int64(be<<(uint(L)%32)))
	bs = int32(uint32(O)>>(uint(bl)%32)) & r
	d9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[73])))
	bt = int32(uint32(O)>>(uint(bj)%32)) & r
	ea = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[74])))
	bu = int32(uint32(O)>>(uint(bn)%32)) & r
	eb = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[75])))
	bv = O & bp << (uint(bq) % 32)
	ec = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[76])))
	bw = d5 | d6 | d7 | d8 | d9 | ea | eb | ec
	*(*int32)(unsafe.Add(a, uint32(J+bh))) = bw
	*(*int32)(unsafe.Add(a, uint32(K+bh))) = bw
	ed = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[77])))
	ee = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[78])))
	ef = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[79])))
	eg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[80])))
	eh = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[81])))
	ei = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[82])))
	ej = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[83])))
	ek = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[84])))
	bx = ed | ee | ef | eg | eh | ei | ej | ek
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	I = I + 1
	J = J + 4
	bg = L
	K = K + -4
	goto m
n:
	q = 0
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if j == q {
		p = q
		goto a
	}
	if j == 10 {
		p = q
		goto a
	}
	if j == 58 {
		p = q
		goto a
	}
	if j != 95 {
		goto o
	}
	by = 0
	ah = by
	aj = l1 + 1
	ak = by
	P = ah
	ai = aj
	Q = ak
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 24 {
		goto q
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if 96 < uint32(al) {
		goto r
	}
	bz = 11
s:
	bA = base.I32_extend8_s(al)
	if 64 < bA {
		goto t
	}
	bB = 18
u:
	bC = (bB + al) & 63
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[85]))))
	if el != bA {
		goto b
	}
	ah = P + 6
	aj = ai + 1
	ak = int32(int64(bC<<(uint(P)%32)) | int64(Q))
	P = ah
	ai = aj
	Q = ak
	goto p
d:
	goto n
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
b:
	p = 0
	goto a
e:
	fK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == fK {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ad
	aH = 8388608
	aI = 24
	aJ = 1
	aK = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI == 0 {
		goto w
	}
	if aJ&ad != 0 {
		goto x
	}
	dd = 0
y:
	de = 1
	aH = int32(uint32(aH) >> (uint(de) % 32))
	aI = aI + -1
	aJ = aJ << (uint(de) % 32)
	aK = dd | aK
	goto v
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if x == 0 {
		p = q
		goto a
	}
	if x == 10 {
		p = q
		goto a
	}
	if x == 58 {
		p = q
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l2)+276)) = uint8(j)
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+277)) = uint8(fJ)
	if 96 < uint32(x) {
		goto z
	}
	c9 = 11
A:
	if 64 < base.I32_extend8_s(x) {
		goto B
	}
	da = 18
C:
	if 96 < uint32(j) {
		goto D
	}
	db = 11
E:
	if 64 < base.I32_extend8_s(j) {
		goto F
	}
	dc = 18
G:
	d = l2 + 278
	y = 25
	ad = (da+x)<<6&4032 | (dc+j)&63
	goto e
q:
	if Q == 0 {
		goto b
	}
	bD = 0
	am = bD
	ao = l1 + 5
	aq = bD
	R = am
	an = ao
	ap = aq
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 24 {
		goto I
	}
	as = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if en == 0 {
		goto K
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	eo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == eo {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s
	at = 8388608
	au = 24
	av = 1
	aw = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		goto M
	}
	if av&s != 0 {
		goto N
	}
	bI = 0
O:
	bJ = 1
	at = int32(uint32(at) >> (uint(bJ) % 32))
	au = au + -1
	av = av << (uint(bJ) % 32)
	aw = bI | aw
	goto L
r:
	bz = 5
	goto s
t:
	bB = bz
	goto u
I:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if 96 < uint32(ar) {
		goto P
	}
	bE = 11
Q:
	bF = base.I32_extend8_s(ar)
	if 64 < bF {
		goto R
	}
	bG = 18
S:
	bH = (bG + ar) & 63
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[85]))))
	if em != bF {
		goto b
	}
	am = R + 6
	ao = an + 1
	aq = int32(int64(bH<<(uint(R)%32)) | int64(ap))
	R = am
	an = ao
	ap = aq
	goto H
P:
	bE = 5
	goto Q
R:
	bG = bE
	goto S
h:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	cx = 8
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	cz = 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	cB = 24
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	aF = cw<<(uint(cx)%32) | cy<<(uint(cz)%32) | cA<<(uint(cB)%32) | cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aG = cD<<(uint(cx)%32) | cE<<(uint(cz)%32) | cF<<(uint(cB)%32) | cG
	if aF|aG == 0 {
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l2)+268))
	if aG != fa {
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	if aF == fb {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+272)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2)+268)) = aG
	l = 1
	n = 508
	cH = cE << (uint(l) % 32) & n
	fc = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[52])))
	cI = cF << (uint(l) % 32) & n
	fd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[53])))
	cJ = cD << (uint(l) % 32) & n
	fe = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[54])))
	cK = cG << (uint(l) % 32) & n
	ff = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[55])))
	cL = cA << (uint(l) % 32) & n
	fg = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[56])))
	cM = cy << (uint(l) % 32) & n
	fh = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[57])))
	cN = cw << (uint(l) % 32) & n
	fi = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[58])))
	cO = cC << (uint(l) % 32) & n
	fj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[59])))
	cP = fc | fd | fe | ff | fg | fh | fi | fj
	fk = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[60])))
	fl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[61])))
	fm = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[62])))
	fn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[63])))
	fo = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[64])))
	fp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[65])))
	fq = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[66])))
	fr = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[67])))
	cQ = fk | fl | fm | fn | fo | fp | fq | fr
	X = -16
	Y = l2 + 76
	cR = 0
	Z = l2 + 264
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		goto j
	}
	cS = -64
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[68]))))
	aa = cR + fs
	cT = 28 - aa
	ab = int32(int64(int32(uint32(cQ)>>(uint(cT)%32))) | int64(cQ<<(uint(aa)%32)))
	cU = 12
	w = 508
	cV = int32(uint32(ab)>>(uint(cU)%32)) & w
	ft = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[69])))
	cW = 19
	cX = int32(uint32(ab)>>(uint(cW)%32)) & w
	fu = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[70])))
	cY = 5
	cZ = int32(uint32(ab)>>(uint(cY)%32)) & w
	fv = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[71])))
	c0 = 127
	c1 = 2
	c2 = ab & c0 << (uint(c1) % 32)
	fw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[72])))
	ac = int32(int64(int32(uint32(cP)>>(uint(cT)%32))) | int64(cP<<(uint(aa)%32)))
	c3 = int32(uint32(ac)>>(uint(cW)%32)) & w
	fx = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[73])))
	c4 = int32(uint32(ac)>>(uint(cU)%32)) & w
	fy = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[74])))
	c5 = int32(uint32(ac)>>(uint(cY)%32)) & w
	fz = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[75])))
	c6 = ac & c0 << (uint(c1) % 32)
	fA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[76])))
	c7 = ft | fu | fv | fw | fx | fy | fz | fA
	*(*int32)(unsafe.Add(a, uint32(Y+cS))) = c7
	*(*int32)(unsafe.Add(a, uint32(Z+cS))) = c7
	fB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[77])))
	fC = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[78])))
	fD = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[79])))
	fE = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[80])))
	fF = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[81])))
	fG = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[82])))
	fH = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[83])))
	fI = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[84])))
	c8 = fB | fC | fD | fE | fF | fG | fH | fI
	*(*int32)(unsafe.Add(a, uint32(Y))) = c8
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8
	X = X + 1
	Y = Y + 4
	cR = aa
	Z = Z + -4
	goto T
K:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l2)+284)) = uint8(e8)
	gG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2)+276)) = gG
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+285)) = uint8(e9)
	d = l2 + 285
	y = Q
	ad = ap
	goto e
U:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	S = 16711935
	ax = 8
	bL = 24
	T = base.I32_rotr(bK&S, ax) | base.I32_rotr(bK, bL)&S
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = base.I32_rotr(bM&S, ax) | base.I32_rotr(bM, bL)&S
	bN = 14
	t = 1020
	bO = int32(uint32(T)>>(uint(bN)%32)) & t
	ep = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[86])))
	bP = 22
	bQ = int32(uint32(T)>>(uint(bP)%32)) & t
	eq = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[87])))
	bR = 6
	bS = int32(uint32(T)>>(uint(bR)%32)) & t
	er = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[88])))
	bT = 255
	bU = 2
	bV = T & bT << (uint(bU) % 32)
	es = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[89])))
	bW = int32(uint32(U)>>(uint(bP)%32)) & t
	et = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[90])))
	bX = int32(uint32(U)>>(uint(bN)%32)) & t
	eu = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[91])))
	bY = int32(uint32(U)>>(uint(bR)%32)) & t
	ev = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[92])))
	bZ = U & bT << (uint(bU) % 32)
	ew = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[93])))
	ex = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94])))
	ey = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[95])))
	ez = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[96])))
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[97])))
	eB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[98])))
	eC = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[99])))
	eD = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[100])))
	eE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[101])))
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b0 = l2
	u = ep | eq | er | es | et | eu | ev | ew
	ay = 1
	v = ex | ey | ez | eA | eB | eC | eD | eE
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay == 0 {
		goto W
	}
	az = 0
	aB = b0
	aC = u
	aE = v
	C = az
	aA = aB
	e = aC
	aD = aE
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != 64 {
		goto Y
	}
	b0 = aA
	u = aD
	ay = ay + -1
	v = aA
	goto V
g:
	goto U
M:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aw
	goto g
N:
	bI = at
	goto O
Z:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = 16711935
	cp = 8
	cq = 24
	*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_rotr(co&W, cp) | base.I32_rotr(co, cq)&W
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_rotr(cr&W, cp) | base.I32_rotr(cr, cq)&W
	D = s
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = as + D
	if 7 < uint32(D) {
		goto h
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if ct == 0 {
		goto h
	}
	cu = c + D
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cv = 1
	e7 = e6 ^ ct<<(uint(cv)%32)
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(e7)
	D = D + cv
	goto aa
W:
	cc = 14
	k = 1020
	cd = int32(uint32(v)>>(uint(cc)%32)) & k
	eQ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[102])))
	ce = 22
	cf = int32(uint32(v)>>(uint(ce)%32)) & k
	eR = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[103])))
	cg = 6
	ch = int32(uint32(v)>>(uint(cg)%32)) & k
	eS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[104])))
	ci = 2
	cj = v << (uint(ci) % 32) & k
	eT = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[105])))
	ck = int32(uint32(u)>>(uint(ce)%32)) & k
	eU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[106])))
	cl = int32(uint32(u)>>(uint(cc)%32)) & k
	eV = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[107])))
	cm = int32(uint32(u)>>(uint(cg)%32)) & k
	eW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[108])))
	cn = u << (uint(ci) % 32) & k
	eX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = eQ | eR | eS | eT | eU | eV | eW | eX
	eY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[110])))
	eZ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[111])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[112])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[113])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[114])))
	e3 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[115])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[116])))
	e5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(c+ax))) = eY | eZ | e0 | e1 | e2 | e3 | e4 | e5
	goto Z
Y:
	b1 = 16515072
	b2 = 258048
	b3 = 4032
	b4 = base.I32_rotl(e, int32(23))&b1 | int32(uint32(e)>>11)&b2 | int32(uint32(e)>>13)&b3 | int32(uint32(e)>>15)&63
	eG = *(*int32)(unsafe.Add(a, uint32(l2+12+C)))
	b5 = e<<5&b2 | int32(uint32(e)>>31) | e<<7&b1 | e<<3&b3 | e<<1&62
	b6 = (b4 ^ b5) & eF
	b7 = b4 ^ eG ^ b6
	b8 = 4095
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b7&b8)+uint32(_consts[118]))))
	V = 2
	eI = *(*int32)(unsafe.Add(a, uint32(eH<<(uint(V)%32))+uint32(_consts[119])))
	b9 = 12
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(b9)%32)))+uint32(_consts[120]))))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ<<(uint(V)%32))+uint32(_consts[121])))
	eL = *(*int32)(unsafe.Add(a, uint32(l2+76+C)))
	ca = b5 ^ eL ^ b6
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(b9)%32)))+uint32(_consts[122]))))
	eN = *(*int32)(unsafe.Add(a, uint32(eM<<(uint(V)%32))+uint32(_consts[123])))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ca&b8)+uint32(_consts[124]))))
	eP = *(*int32)(unsafe.Add(a, uint32(eO<<(uint(V)%32))+uint32(_consts[125])))
	cb = eI | eK | eN | eP ^ aD
	az = C + 4
	aB = cb
	aC = cb
	aE = e
	C = az
	aA = aB
	e = aC
	aD = aE
	goto X
ab:
	as = cs
	goto J
j:
	goto ab
z:
	c9 = 5
	goto A
B:
	da = c9
	goto C
D:
	db = 5
	goto E
F:
	dc = db
	goto G
ac:
	aL = 0
	df = y >> 31
	fL = *(*int32)(unsafe.Add(a, _consts[86]))
	fM = *(*int32)(unsafe.Add(a, _consts[87]))
	fN = *(*int32)(unsafe.Add(a, _consts[88]))
	fO = *(*int32)(unsafe.Add(a, _consts[89]))
	fP = *(*int32)(unsafe.Add(a, _consts[90]))
	fQ = *(*int32)(unsafe.Add(a, _consts[91]))
	fR = *(*int32)(unsafe.Add(a, _consts[92]))
	fS = *(*int32)(unsafe.Add(a, _consts[93]))
	fT = *(*int32)(unsafe.Add(a, _consts[94]))
	fU = *(*int32)(unsafe.Add(a, _consts[95]))
	fV = *(*int32)(unsafe.Add(a, _consts[96]))
	fW = *(*int32)(unsafe.Add(a, _consts[97]))
	fX = *(*int32)(unsafe.Add(a, _consts[98]))
	fY = *(*int32)(unsafe.Add(a, _consts[99]))
	fZ = *(*int32)(unsafe.Add(a, _consts[100]))
	f0 = *(*int32)(unsafe.Add(a, _consts[101]))
	f1 = base.B2i32(aL < y)
	if aL < y {
		goto ad
	}
	dg = 204
ae:
	if aL < y {
		goto af
	}
	dh = 140
ag:
	f2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	di = l2
	z = fL | fM | fN | fO | fP | fQ | fR | fS
	aM = y ^ df - df
	A = fT | fU | fV | fW | fX | fY | fZ | f0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 0 {
		goto ai
	}
	aN = 0
	aP = di
	aQ = z
	aS = A
	E = aN
	aO = aP
	f = aQ
	aR = aS
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != 64 {
		goto ak
	}
	di = aO
	z = aR
	aM = aM + -1
	A = aO
	goto ah
f:
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aK
	goto f
x:
	dd = aH
	goto y
al:
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(gu)
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>26))+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(gv)
	g = 63
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>8)&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(gw)
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>14)&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(gx)
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>20)&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(gy)
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dG = 2
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(F<<(uint(dG)%32)&60)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(gz)
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>4)&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(gA)
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>10)&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(gB)
	dH = 16
	dI = B<<(uint(dH)%32) | int32(uint32(F)>>(uint(dH)%32))
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(dI&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(gC)
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F)>>22)&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(gD)
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(dG)%32))&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(gE)
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dI)>>12)&g)+uint32(_consts[85]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(gF)
	p = l2 + 276
	goto a
ad:
	dg = 76
	goto ae
af:
	dh = 12
	goto ag
ai:
	du = 14
	o = 1020
	dv = int32(uint32(A)>>(uint(du)%32)) & o
	gd = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[102])))
	dw = 22
	dx = int32(uint32(A)>>(uint(dw)%32)) & o
	ge = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[103])))
	dy = 6
	dz = int32(uint32(A)>>(uint(dy)%32)) & o
	gf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[104])))
	dA = 2
	dB = A << (uint(dA) % 32) & o
	gg = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[105])))
	dC = int32(uint32(z)>>(uint(dw)%32)) & o
	gh = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[106])))
	dD = int32(uint32(z)>>(uint(du)%32)) & o
	gi = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[107])))
	dE = int32(uint32(z)>>(uint(dy)%32)) & o
	gj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[108])))
	dF = z << (uint(dA) % 32) & o
	gk = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = gd | ge | gf | gg | gh | gi | gj | gk
	gl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[110])))
	gm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[111])))
	gn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[112])))
	gp = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[113])))
	gq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[114])))
	gr = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[115])))
	gs = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[116])))
	gt = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = gl | gm | gn | gp | gq | gr | gs | gt
	goto al
ak:
	dj = 16515072
	dk = 258048
	dl = 4032
	dm = base.I32_rotl(f, int32(23))&dj | int32(uint32(f)>>11)&dk | int32(uint32(f)>>13)&dl | int32(uint32(f)>>15)&63
	f3 = *(*int32)(unsafe.Add(a, uint32(l2+dh+E)))
	dn = f<<5&dk | int32(uint32(f)>>31) | f<<7&dj | f<<3&dl | f<<1&62
	do = (dm ^ dn) & f2
	dp = dm ^ f3 ^ do
	dq = 4095
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(dp&dq)+uint32(_consts[118]))))
	ae = 2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4<<(uint(ae)%32))+uint32(_consts[119])))
	dr = 12
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dp)>>(uint(dr)%32)))+uint32(_consts[120]))))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6<<(uint(ae)%32))+uint32(_consts[121])))
	f8 = *(*int32)(unsafe.Add(a, uint32(l2+dg+E)))
	ds = dn ^ f8 ^ do
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>(uint(dr)%32)))+uint32(_consts[122]))))
	ga = *(*int32)(unsafe.Add(a, uint32(f9<<(uint(ae)%32))+uint32(_consts[123])))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ds&dq)+uint32(_consts[124]))))
	gc = *(*int32)(unsafe.Add(a, uint32(gb<<(uint(ae)%32))+uint32(_consts[125])))
	dt = f5 | f7 | ga | gc ^ aR
	aN = E + 4
	aP = dt
	aQ = dt
	aS = f
	E = aN
	aO = aP
	f = aQ
	aR = aS
	goto aj
}
func Fn1689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aW, e, d, aX, aY, E, aZ, h, i, F, G, H, I, J, K, j int32
	var k, L, N, O, P, Q, R, l, n, S, T, U, V, W, X, Y int32
	var a0, a1, Z, a2, o, a3, p, q, aa, ab, ac, ad, ae, af, r, s int32
	var ag, ah, ai, aj, ak, al, t, u, am, an, ao, ap, aq, ar, a4, v int32
	var w, as, at, au, av, aw, ax, ay, az, x, y, aA, aB, aC, aD, aE int32
	var aF, a5, a6, aG, a7, a8, a9, aH, ba, bb, bc, bd, be, aI, z, bf int32
	var A, B, aJ, aK, aL, aM, aN, aO, aP, bg, bh, bi, bj, bk, C, bl int32
	var aQ, bm, bn, bo, bp, aR, bq, br, bs, bt, bu, bv, D, f, g, bw int32
	var bx, by, aS, aT, aU, bz, bA, bB, bC, bD, bE, aV, c int32
	var bF int64
	aW = m.G0
	e = aW - 80
	m.G0 = e
	if l2 != 0 {
		goto e
	}
	d = e + 68
f:
	m.StepsLeft = a - 1
	aX = Fn2930(m, l0, d, 3)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if aX == 3 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(e)+64)) = l1
	E = 0
	m.StepsLeft = a - 1
	Fn6840(m, E, 8, 8568123, e+64)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	c = E
a:
	m.G0 = e + 80
	m.StepsLeft = a
	return c
g:
	h = d
	i = 9205064
	F = 3
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if G != H {
		goto i
	}
	I = 1
	J = F + -1
	if J != 0 {
		h = h + I
		i = i + I
		F = J
		goto h
	}
	K = 0
j:
	if K != 0 {
		goto k
	}
	c = 1
	goto a
e:
	d = l2
	goto f
b:
	m.StepsLeft = a
	return 0
k:
	j = d
	k = 9205077
	L = 3
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if N != O {
		goto m
	}
	P = 1
	Q = L + -1
	if Q != 0 {
		j = j + P
		k = k + P
		L = Q
		goto l
	}
	R = 0
n:
	if R != 0 {
		goto o
	}
	c = 2
	goto a
i:
	K = G - H
	goto j
o:
	l = d
	n = 9205080
	S = 3
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if T != U {
		goto q
	}
	V = 1
	W = S + -1
	if W != 0 {
		l = l + V
		n = n + V
		S = W
		goto p
	}
	X = 0
r:
	if X != 0 {
		goto s
	}
	Y = 3
	m.StepsLeft = a - 1
	a0 = Fn2930(m, l0, d+Y, 5)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 == 5 {
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = l1
	Z = 0
	m.StepsLeft = a - 1
	Fn6840(m, Z, 8, 8568123, e)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	c = Z
	goto a
m:
	R = N - O
	goto n
s:
	p = d
	q = 9205071
	aa = 3
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ab != ac {
		goto v
	}
	ad = 1
	ae = aa + -1
	if ae != 0 {
		p = p + ad
		q = q + ad
		aa = ae
		goto u
	}
	af = 0
w:
	if af != 0 {
		goto x
	}
	c = 4
	goto a
q:
	X = T - U
	goto r
t:
	bF = *(*int64)(unsafe.Add(b, uint32(d)))
	if bF == 727905341920923785 {
		c = Y
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn6840(m, o, 2, 8455295, o)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	c = o
	goto a
x:
	r = d
	s = 9205074
	ag = 3
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ah != ai {
		goto z
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		r = r + aj
		s = s + aj
		ag = ak
		goto y
	}
	al = 0
A:
	if al != 0 {
		goto B
	}
	c = 13
	goto a
v:
	af = ab - ac
	goto w
B:
	t = d
	u = 9205067
	am = 3
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if an != ao {
		goto D
	}
	ap = 1
	aq = am + -1
	if aq != 0 {
		t = t + ap
		u = u + ap
		am = aq
		goto C
	}
	ar = 0
E:
	if ar != 0 {
		goto F
	}
	c = 5
	goto a
z:
	al = ah - ai
	goto A
F:
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if a4 != 19778 {
		goto G
	}
	c = 6
	goto a
D:
	ar = an - ao
	goto E
G:
	v = d
	w = 9205088
	as = 3
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if at != au {
		goto I
	}
	av = 1
	aw = as + -1
	if aw != 0 {
		v = v + av
		w = w + av
		as = aw
		goto H
	}
	ax = 0
J:
	if ax == 0 {
		c = 9
		goto a
	}
	ay = 3
	az = d + ay
	x = d
	y = 9205103
	aA = ay
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aB != aC {
		goto L
	}
	aD = 1
	aE = aA + -1
	if aE != 0 {
		x = x + aD
		y = y + aD
		aA = aE
		goto K
	}
	aF = 0
M:
	if aF != 0 {
		goto N
	}
	m.StepsLeft = a - 1
	a5 = Fn2930(m, l0, az, 9)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 9 {
		goto O
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l1
	aG = 0
	m.StepsLeft = a - 1
	Fn6840(m, aG, 8, 8568123, e+16)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	c = aG
	goto a
I:
	ax = at - au
	goto J
O:
	bE = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if bE == 1346520407 {
		goto P
	}
	aV = 0
Q:
	c = aV
	goto a
N:
	m.StepsLeft = a - 1
	a8 = Fn2930(m, l0, az, 1)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 == 1 {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = l1
	aH = 0
	m.StepsLeft = a - 1
	Fn6840(m, aH, 8, 8568123, e+48)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	c = aH
	goto a
L:
	aF = aB - aC
	goto M
R:
	bb = *(*int32)(unsafe.Add(b, uint32(d)))
	if bb == 2771273 {
		c = 7
		goto a
	}
	bc = *(*int32)(unsafe.Add(b, uint32(d)))
	if bc == 704662861 {
		c = 8
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, uint32(d)))
	if bd == 1297239878 {
		c = 14
		goto a
	}
	be = *(*int32)(unsafe.Add(b, uint32(d)))
	if be == 65536 {
		c = 17
		goto a
	}
	aI = d + 4
	m.StepsLeft = a - 1
	z = Fn2930(m, l0, aI, 8)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if z != 8 {
		goto S
	}
	A = d
	B = 9205091
	aJ = 12
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aK != aL {
		goto U
	}
	aM = 1
	aN = aJ + -1
	if aN != 0 {
		A = A + aM
		B = B + aM
		aJ = aN
		goto T
	}
	aO = 0
V:
	if aO == 0 {
		c = 10
		goto a
	}
S:
	aP = 0
	m.StepsLeft = a - 1
	bg = Fn2944(m, l0, aP, aP)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	bi = Fn1683(m, l0)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi == 0 {
		goto c
	}
	c = 19
	goto a
U:
	aO = aK - aL
	goto V
c:
	if z != 8 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(b, uint32(aI)))
	if bk != 1887007846 {
		goto d
	}
	C = 20
	bl = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if bl == 828795245 {
		c = C
		goto a
	}
	aQ = d + 8
	bm = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if bm == 1667851624 {
		c = C
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if bn == 2020173160 {
		c = C
		goto a
	}
d:
	m.StepsLeft = a - 1
	bo = Fn1690(m, l0, 0, 1)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		c = 15
		goto a
	}
	if z == 8 {
		goto W
	}
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = l1
	aR = 0
	m.StepsLeft = a - 1
	Fn6840(m, aR, 8, 8568123, e+32)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	c = aR
	goto a
W:
	m.StepsLeft = a - 1
	br = Fn1691(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if br != 0 {
		c = 16
		goto a
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(b, _consts[126]))
	bv = *(*int32)(unsafe.Add(b, _consts[127]))
	D = bu
	f = bv
	g = bt
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		c = 0
		goto a
	}
	bw = 0
	bx = int32(*(*uint8)(unsafe.Add(b, _consts[128])))
	if bx&4 == bw {
		goto Y
	}
	aS = g
	aT = g + 1
	aU = f + 16
Z:
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if bz == 0 {
		goto aa
	}
	bA = *(*int32)(unsafe.Add(b, uint32(f)))
	bB = *(*int32)(unsafe.Add(b, uint32(bA)+12))
	m.StepsLeft = a - 1
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC == 0 {
		c = aS
		goto a
	}
aa:
	D = D + -1
	f = aU
	g = aT
	goto X
Y:
	by = *(*int32)(unsafe.Add(b, uint32(f)+16))
	aS = by
	aT = g
	aU = f + 24
	goto Z
P:
	aV = 18
	goto Q
}
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, c, q, D, E, r, S, F, G, H, s, T, t, u, U, aC int32
	var V, aD, aE, aF, d, aG, W, aH, I, aI, aJ, aK, v, aL, w, aM int32
	var X, x, aN, J, f, Y, Z, aa, ab, K, ac, ad, ae, L, af, ag int32
	var aO, j, g, k, aP, ah, ai, aj, aQ, y, aR, z, aS, ak, A, aT int32
	var N, h, al, am, an, ao, O, ap, aq, ar, P, as, at, aU, l, i int32
	var n, aV, au, av, aW, o, aX, aY, aZ, e, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, aw, a8, ax, a9, ba, bb, bc, bd, be, bf, bg, bh, p, bi int32
	var bj, ay, bk, B, bl, bm, Q, bn, az, bo, bp, bq, br, aA, bs, C int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, R int32
	var bC, bD int64
	_ = bz
	aB = m.G0
	c = aB - 112
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, _consts[129]))
	if D == 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r == 0 {
		t = E
		u = r
		goto f
	}
	if r != E&255 {
		t = E
		u = r
		goto f
	}
	S = 1
	F = l1 + S
	G = D + S
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if s == 0 {
		t = H
		u = s
		goto f
	}
	T = 1
	if s == H&255 {
		F = F + T
		G = G + T
		goto m
	}
	t = H
	u = s
f:
	if u-t&255 != 0 {
		goto i
	}
	U = 0
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8501937, U)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	R = U
j:
	m.G0 = c + 112
	m.StepsLeft = b
	return R
i:
	*(*int32)(unsafe.Add(a, _consts[129])) = l1
	V = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aD != 0 {
		goto g
	}
	if l3&128 == 0 {
		goto g
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if aE&1 != 0 {
		goto g
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(aF)
g:
	m.StepsLeft = b - 1
	d = Fn5390(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	W = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
	I = d + 8
	m.StepsLeft = b - 1
	Fn1767(m, q, l5, I)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aJ == 0 {
		goto n
	}
	if l1&3 == 0 {
		f = l1
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK != 0 {
		goto o
	}
	g = l1 - l1
p:
	m.StepsLeft = b - 1
	k = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ai = k + 16
	if g == ah {
		goto q
	}
	base.MemoryCopy(m, ai, l1, g)
q:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+g))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if l2&3 == aj {
		h = l2
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aQ != 0 {
		goto r
	}
	i = l2 - l2
s:
	m.StepsLeft = b - 1
	n = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	au = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	av = n + 16
	if i == au {
		goto t
	}
	base.MemoryCopy(m, av, l2, i)
t:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(av+i))) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	m.StepsLeft = b - 1
	o = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149697
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aZ
	bC = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = o
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(a1)
	bD = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bD
	a2 = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	a4 = Fn4820(m, a3, e, c+96, 4, c+32)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a6&64 != 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
k:
	ax = c + 80
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a4 != -1 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 16
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8502003, c)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
v:
	m.StepsLeft = b - 1
	Fn5095(m, ax)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
n:
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
w:
	m.StepsLeft = b - 1
	Fn5095(m, I)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	m.StepsLeft = b - 1
	bz = Fn4841(m, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB == 0 {
		R = 0
		goto j
	}
a:
	m.StepsLeft = b
	return 0
d:
	g = j - l1
	goto p
b:
	Y = f + -5
	Z = f + -4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	K = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = K
		goto x
	}
	ae = ab
	L = K
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aO != 0 {
		ae = ag
		L = L + af
		goto y
	}
	j = ag
	goto d
o:
	v = l1 + 1
	if v&3 == 0 {
		f = v
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aL == 0 {
		j = v
		goto d
	}
	w = l1 + 2
	if w&3 == 0 {
		f = w
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aM == 0 {
		j = w
		goto d
	}
	X = 3
	x = l1 + X
	if x&X == 0 {
		f = x
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aN == 0 {
		j = x
		goto d
	}
	J = l1 + 4
	if J&3 != 0 {
		j = J
		goto d
	}
	f = J
	goto b
e:
	i = l - l2
	goto s
c:
	al = h + -5
	am = h + -4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	O = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = O
		goto z
	}
	ar = ao
	P = O
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aU != 0 {
		ar = at
		P = P + as
		goto A
	}
	l = at
	goto e
r:
	y = l2 + 1
	if y&3 == 0 {
		h = y
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aR == 0 {
		l = y
		goto e
	}
	z = l2 + 2
	if z&3 == 0 {
		h = z
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aS == 0 {
		l = z
		goto e
	}
	ak = 3
	A = l2 + ak
	if A&ak == 0 {
		h = A
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aT == 0 {
		l = A
		goto e
	}
	N = l2 + 4
	if N&3 != 0 {
		l = N
		goto e
	}
	h = N
	goto c
u:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if bf == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bg = Fn5140(m, c+96)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	p = Fn2922(m, 9205580, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if bj != 10 {
		goto h
	}
	if l4 == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+16)))
	if bk&255 != 6 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bl&64 != 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bm + 1
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = B
h:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = az
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bn
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = Q
	if az&65280 == 0 {
		C = p
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
	C = p
l:
	m.StepsLeft = b - 1
	Fn5095(m, c+96)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, ax)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(V)
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	if C != 0 {
		R = C
		goto j
	}
	goto w
B:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br + aA
	m.StepsLeft = b - 1
	Fn2919(m, l0, l3, 8507187, c+aA)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	C = 0
	goto l
}
func Fn1783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, d, y, c, z, o, p, as, at, au, A, q, B, av, h, C int32
	var r, D, aw, E, ax, F, G, ay, f, H, az, s, aA, I, aB, J int32
	var j, aC, aD, k, aE, K, aF, L, aG, aH, aI, aJ, N, aK, aL, O int32
	var aM, aN, P, aO, Q, R, aP, aQ, S, aR, T, U, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, i, V, W, a0, t, u, v, a1, X, a2, a3, a4 int32
	var a5, Y, Z, aa, a6, a7, l, ab, ac, ad, ae, af, ag, w, ah, ai int32
	var a8, a9, aj, ba, bb, g, ak, bc, x, n, bd, be, al, am, an, ao int32
	var e int32
	var bf, bg, bh, bi, ap, bj, aq, bk, bl, bm int64
	ar = m.G0
	d = ar - 64
	m.G0 = d
	y = -2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		e = y
		goto a
	}
	switch l1 + -1 {
	case 0:
		goto k
	default:
		e = y
	case 3:
		goto l
	case 6:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	}
a:
	m.G0 = d + 64
	m.StepsLeft = b
	return e
c:
	e = 0
	goto a
m:
	O = -2
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch aM + O {
	case 0:
		goto p
	default:
		e = O
		goto a
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	}
n:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	m.StepsLeft = b - 1
	Fn3478(m, l3, 8398436, 9, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	m.StepsLeft = b - 1
	Fn3478(m, l3, 8507734, 7, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	N = 3
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	m.StepsLeft = b - 1
	Fn3478(m, l3, 8475152, N, int32(uint32(aK&8)>>(uint(N)%32)))
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto c
l:
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bm
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(L)
	e = L
	goto a
k:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 0
	aC = base.B2i32(l2 != j)
	aD = m.G0
	k = aD - 16
	m.G0 = k
	m.StepsLeft = b - 1
	aE = Fn6924(m, J, 3, j)
	a = m.M
	b = m.StepsLeft
	if l2 != j {
		goto v
	}
	K = 4
w:
	*(*int32)(unsafe.Add(a, uint32(k))) = aE&-5 | K
	m.StepsLeft = b - 1
	aF = Fn6924(m, J, 4, k)
	a = m.M
	b = m.StepsLeft
	m.G0 = k + 16
	if aF == -1 {
		e = -1
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aC)
	e = aB
	goto a
o:
	if l2 != -1 {
		goto x
	}
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if bf != -1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	bg = int64(*(*int32)(unsafe.Add(a, _consts[136])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
e:
	o = -1
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == o {
		e = o
		goto a
	}
	if l2 != 0 {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if as&4 != 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if at != 1 {
		F = p
		goto z
	}
f:
	au = 12801
	A = 16
	q = d + A
	B = 0
	av = m.G0
	h = av - A
	m.G0 = h
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	C = -1
	if q == B {
		r = C
		goto g
	}
	ap = *(*int64)(unsafe.Add(a, uint32(q)))
	if 2147482 < uint64(ap) {
		r = C
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aq = 1000
	bk = base.I64_div_s(bj, aq)
	r = base.I32_wrap_i64(bk + ap*aq)
g:
	m.StepsLeft = b - 1
	D = Fn6925(m, h+8, 1, r)
	a = m.M
	b = m.StepsLeft
	aw = int32(*(*int16)(unsafe.Add(a, uint32(h)+14)))
	m.G0 = h + 16
	if 0 < D {
		goto A
	}
	E = D
B:
	if E < 1 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ax
z:
	G = 1
	ay = m.G0
	f = ay - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 12
	m.StepsLeft = b - 1
	H = Fn6979(m, F, f+8, 1, G, f+4, f+2)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = H
	s = -1
D:
	m.G0 = f + 16
	if s == 0 {
		e = o
		goto a
	}
	if -1 < s {
		goto c
	}
	aA = 0
	I = *(*int32)(unsafe.Add(a, _consts[137]))
	e = aA - base.B2i32(I != 6)&base.B2i32(I != 35)
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_s(l2)
	goto e
y:
	z = c + 8
	bh = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi
	goto e
A:
	E = aw
	goto B
C:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = az
	goto D
v:
	K = j
	goto w
b:
	m.StepsLeft = b
	return 0
u:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(be)>>1)&12)+uint32(_consts[138])))
	if uint32(al+-4) < 4294967293 {
		an = 28
		goto h
	}
	m.StepsLeft = b - 1
	am = Fn6981(m, bd, al)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		an = am
		goto h
	}
	ao = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = ao
	goto c
s:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+40)))
	Y = 3
	Z = 0
	aa = base.B2i32(a5&Y != Z)
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if l&Y == Z {
		goto F
	}
	ab = 52
	ac = l3 + ab
	ad = l & 1
	ae = 48
	af = l3 + ae
	ag = l3 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	*(*int32)(unsafe.Add(a, _consts[137])) = ab
	w = -1
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah == 0 {
		goto G
	}
	ai = 0 - ad
	m.StepsLeft = b - 1
	Fn1798(m, d+16, ah, l<<30>>31&ag, ai&af, ai&ac)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	n = w
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = n
	goto c
t:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if aY == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 52
	u = -1
I:
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = u
	if u != -1 {
		e = 0
		goto a
	}
	v = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	X = Fn1803(m, a1, v, v)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8572855, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, X)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	e = v
	goto a
r:
	S = 0
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	U = S - T&1
	m.StepsLeft = b - 1
	aS = Fn1799(m, aR, T<<30>>31&(l3+56), U&(l3+48), U&(l3+52))
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aS
	e = S
	goto a
q:
	P = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	R = P - Q&1
	m.StepsLeft = b - 1
	aP = Fn1800(m, aO, Q<<30>>31&(l3+56), R&(l3+48), R&(l3+52))
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = aP
	e = P
	goto a
p:
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[137])) = 52
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = -1
	e = aN
	goto a
H:
	aZ = m.G0
	i = aZ - 16
	m.G0 = i
	if aU&1 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 58
	t = -1
i:
	m.G0 = i + 16
	u = t
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aX
	V = 0
	m.StepsLeft = b - 1
	W = Fn6980(m, aV, i+8, 1, V, i+4)
	a = m.M
	b = m.StepsLeft
	if W != V {
		*(*int32)(unsafe.Add(a, _consts[137])) = W
		t = -1
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = a0
	goto i
F:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = m.G0
	g = bb - 16
	m.G0 = g
	if uint32(aa) < 4 {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 58
	x = -1
j:
	m.G0 = g + 16
	n = x
	goto d
G:
	if l&2 == 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a9
L:
	if ad == 0 {
		n = w
		goto d
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aj
	*(*int32)(unsafe.Add(a, uint32(af))) = aj
	n = w
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a7
	m.StepsLeft = b - 1
	ak = Fn6979(m, ba, g+8, 1, aa, g+4, g+2)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		*(*int32)(unsafe.Add(a, _consts[137])) = ak
		x = -1
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = bc
	goto j
h:
	*(*int32)(unsafe.Add(a, _consts[137])) = an
	ao = -1
	goto E
}
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, y, z, A, B, C, h, c, j, p, D, E, d, F, G int32
	var H, q, I, J, K, L, N, r, l, O, P, Q, R, S, T, U int32
	var V, s, W, X, Y, i, Z, n, aa, ab, ac, ad, ae, t, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, u, ap, aq, ar, as, v, at, au int32
	var av, aw, ax, ay, az, o, aA, w, aB, aC, e, x, aD, aE, aF, aG int32
	var f int32
	k = 2
	if l0 == 0 {
		f = k
		goto d
	}
	if l1 == 0 {
		f = k
		goto d
	}
	if l2 == 0 {
		f = k
		goto d
	}
	if l3 != 0 {
		goto j
	}
	c = 10433448
k:
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 0
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = j
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == j {
		goto l
	}
	base.MemoryFill(m, p, int32(0), int32(84))
l:
	if uint32(l2) <= uint32(l1) {
		f = j
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch D + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 62, 93:
		goto m
	default:
	case 4:
		goto n
	case 14:
		goto o
	case 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto p
	}
	m.StepsLeft = a - 1
	aw = Fn1885(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
b:
	if e == 0 {
		goto c
	}
	if e == l2 {
		f = j
		goto d
	}
	if uint32(e) < uint32(l2) {
		goto q
	}
	x = l2
r:
	m.StepsLeft = a - 1
	Fn1889(m, l0, x, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	aG = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	f = aG
d:
	m.StepsLeft = a
	return f
j:
	g = 0
	if l3 == g {
		h = g
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l3)))
	if y == 0 {
		h = g
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if z == 0 {
		h = g
		goto e
	}
	A = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if A == 0 {
		h = g
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	if B == 0 {
		h = g
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l3)+16))
	h = base.B2i32(C != 0)
e:
	if h != 1 {
		f = 10
		goto d
	}
	c = l3
	goto k
c:
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(aF) <= uint32(l2) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = l2
	goto g
f:
	m.StepsLeft = a - 1
	Fn1887(m, l0, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = a - 1
	aB = Fn1885(m, l0, w, l2, c)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	e = aB
	goto b
i:
	aA = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(aA)+4)) = d
	if o == 0 {
		goto c
	}
	w = o
	goto h
s:
	m.StepsLeft = a - 1
	ay = Fn1888(m, l0, d+2, l2, c)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = ay
	goto i
o:
	m.StepsLeft = a - 1
	v = Fn1888(m, l0, l1+1, l2, c)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	au = Fn1885(m, l0, v, l2, c)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	goto b
n:
	m.StepsLeft = a - 1
	u = Fn1880(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(aq))) = l1
	m.StepsLeft = a - 1
	ar = Fn1881(m, l0, u, l2, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = ar
	goto b
m:
	am = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(am))) = l1
	m.StepsLeft = a - 1
	an = Fn1881(m, l0, l1+1, l2, c)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = an
	goto b
p:
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(E))) = l1
	d = l1 + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto u
	}
	m.StepsLeft = a - 1
	F = Fn1879(m, l0, d, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = l2
		goto b
	}
	goto f
v:
	m.StepsLeft = a - 1
	ai = Fn1879(m, l0, d, c)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	ak = Fn1885(m, l0, d, l2, c)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
	goto b
w:
	i = d + 1
	if uint32(l2) <= uint32(i) {
		t = l2
		goto x
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	switch Z + -33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto y
	default:
	case 14:
		goto s
	}
	t = i
x:
	af = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(af)+4)) = d
	w = t
	goto h
z:
	r = d + 1
	m.StepsLeft = a - 1
	l = Fn1882(m, l0, r, l2, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	Q = *(*int32)(unsafe.Add(b, uint32(P)))
	m.StepsLeft = a - 1
	R = Fn1883(m, l0, Q, d, c)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(T))) = 0
	m.StepsLeft = a - 1
	U = Fn1883(m, l0, r, l, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	s = Fn1884(m, l0, l, l2, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	X = Fn1885(m, l0, s, l2, c)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto b
A:
	m.StepsLeft = a - 1
	L = Fn1881(m, l0, d+1, l2, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto b
B:
	m.StepsLeft = a - 1
	q = Fn1880(m, l0, d, l2, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	J = Fn1881(m, l0, q, l2, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = J
	goto b
u:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	switch H + -33 {
	case 0, 3, 5, 6, 7, 8, 9, 11, 26, 28, 31, 62, 93:
		goto A
	default:
		goto v
	case 4:
		goto B
	case 10, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89:
		goto C
	case 14:
		goto z
	case 25:
		goto w
	}
a:
	m.StepsLeft = a
	return 0
C:
	d = d + 1
	goto t
D:
	m.StepsLeft = a - 1
	ag = Fn1884(m, l0, n, l2, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = ag
	goto i
y:
	m.StepsLeft = a - 1
	n = Fn1886(m, l0, i, l2, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if n == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	ab = Fn1883(m, l0, i, n, c)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn1887(m, l0, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
E:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(ae)+4)) = d
	goto c
q:
	x = e
	goto r
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, o, p, Z, f, q, r, s, aa, t, u, ab, ac, ad, ae, v int32
	var af, ag, ah, w, x, y, g, d, c, ai, aj, h, i, z, ak, A int32
	var B, C, al, D, am, an, ao, E, F, G, j, H, I, J, K, ap int32
	var L, N, aq, ar, as, k, at, O, P, Q, au, R, S, av, aw, ax int32
	var l, ay, T, U, V, az, W, X, aA, aB, aC, Y, aD, n int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o == e {
		goto f
	}
	p = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if Z != p {
		goto i
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(f)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == f {
		n = p
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r+s) <= uint32(aa) {
		goto j
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(t)
a:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return n
g:
	y = o
	g = w
	d = x
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch g {
	case 0:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	j = base.I32_extend8_s(G)
	H = G + -65
	if uint32(H) < 190 {
		goto k
	}
	if j < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(J+K) <= uint32(ap) {
		goto m
	}
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(L)
	goto a
i:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ae) < uint32(l2) {
		goto n
	}
	v = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v
	n = v
	goto d
f:
	w = 0
	x = e
	goto g
j:
	u = r << 2
	if u == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ab+s<<2, q, u)
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
	goto f
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ag) <= uint32(af) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 1
	x = ah
	goto g
b:
	m.StepsLeft = b
	return 1
p:
	y = i
	g = 1
	d = E
	goto h
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(c) < uint32(l2) {
		goto q
	}
	m.StepsLeft = b
	return 0
r:
	E = c + 1
	if E != l2 {
		goto p
	}
	F = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	m.StepsLeft = b
	return F
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aj) <= uint32(ai) {
		n = 15
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = base.I32_extend8_s(h)
	if !(i < 0) {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + 1
		ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(ak+z<<2))) = h
		goto e
	}
	if 129 < uint32((i+1)&255) {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(uint32(B+C) <= uint32(al)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		m.StepsLeft = b
		return 15
	}
	D = B << 2
	if D == 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, am+C<<2, A, D)
s:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an + ao
	goto e
c:
	g = 0
	goto h
k:
	k = y&255*190 + H + -24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	if uint32(k) < 23750 {
		goto t
	}
	if j < 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + -1
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(P+Q) <= uint32(au) {
		goto v
	}
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = R
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(R)
	goto a
m:
	N = J << 2
	if N == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aq+K<<2, I, N)
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar + as
	goto c
t:
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 2097151 {
		goto x
	}
	if j < 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay + -1
y:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(U+V) <= uint32(az) {
		goto z
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(W)
	goto a
v:
	S = P << 2
	if S == 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+Q<<2, O, S)
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto c
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aD+Y<<2))) = l
	goto c
z:
	X = U << 2
	if X == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aA+V<<2, T, X)
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + aC
	goto c
}
func Fn2424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var b6, g, d, h, b7, b8, j, k, v, aP, E, b9, ca, ag, cb, ah int32
	var ai, aQ, aR, aS, cc, aT, cd, w, aU, aV, x, ce, y, aW, aX, z int32
	var cf, A, aY, aZ, B, cg, a0, i, e, f, ch, F, aj, ci, a1, a2 int32
	var a3, ak, al, G, l, n, H, a4, cj, a5, I, J, c, a6, a7, ck int32
	var a8, cl, cm, a9, cn, ba, bb, am, o, an, ao, K, ap, co, cp, bc int32
	var bd, be, bf, L, N, cq, cr, cs, bg, bh, ct, cu, bi, cv, cw, cx int32
	var aq, cy, cz, cA, cB, O, cC, P, cD, bj, Q, cE, ar, p, bk, bl int32
	var bm, bn, as, bo, bp, bq, at, br, bs, cF, C, q, bt, bu, cG, cH int32
	var au, bv, cI, cJ, bw, av, aw, bx, cK, cL, cM, by, bz, ax, r, ay int32
	var az, R, aA, cN, cO, bA, bB, bC, bD, S, T, cP, cQ, cR, cS, D int32
	var cT, bE, bF, aB, s, aC, aD, U, aE, cU, cV, bG, bH, bI, bJ, V int32
	var W, cW, cX, cY, cZ, bK, c0, bL, c1, bM, aF, c2, X, c3, bN, bO int32
	var aG, t, aH, aI, Y, aJ, c4, c5, bP, bQ, bR, bS, Z, aa, c6, c7 int32
	var c8, bT, bU, aK, u, aL, aM, ab, aN, c9, da, bV, bW, bX, bY, ac int32
	var ad, db, dc, dd, bZ, b0, de, df, b1, dg, dh, di, aO, dj, dk, b2 int32
	var dl, b3, dm, b4, dn, do, dp, dq, dr, ds, ae, dt, af, b5 int32
	_ = dp
	b6 = m.G0
	g = b6 - 32
	m.G0 = g
	d = l4 + 16
	h = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	if l5 == 0 {
		goto i
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	switch b7 + -10 {
	case 0, 3:
		goto i
	default:
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(l6)))
	j = b8 + l5 + -1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if uint32(j) < uint32(l5) {
		goto A
	}
	switch k + -9 {
	case 0:
		goto g
	case 1, 4:
		goto B
	case 2, 3:
		goto C
	default:
	}
	if k == 32 {
		goto g
	}
C:
	E = j + 1
r:
	b9 = 0
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(b9)
	*(*int32)(unsafe.Add(b, uint32(l6))) = E - l5
	if base.B2i32(k == 32)|base.B2i32(k == 9) == 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(b, uint32(l6)))
	if ca != 0 {
		goto s
	}
	af = l4
j:
	m.G0 = g + 32
	m.StepsLeft = a
	return af
h:
	m.StepsLeft = a - 1
	Fn5416(m, l4)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	af = ae
	goto j
D:
	m.StepsLeft = a - 1
	dr = Fn5301(m, d, h, 8570557, 1, ah, ai)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ae = dr
	goto h
i:
	aT = 0
	if d&3 == aT {
		goto t
	}
	if h == 0 {
		goto t
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cd != 58 {
		goto E
	}
	l = d
	n = h
d:
	H = l
	a4 = n
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if cj != 58 {
		goto G
	}
	I = H
H:
	if I == 0 {
		goto I
	}
	J = l4 + 17
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(J) < uint32(I) {
		goto K
	}
	c = I + 1
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d+h+-1) <= uint32(c) {
		goto u
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a6 == 32 {
		goto M
	}
	if a6 != 9 {
		goto u
	}
M:
	c = c + 1
	goto L
s:
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	if ag == 32 {
		goto N
	}
	if ag != 9 {
		goto i
	}
N:
	cb = *(*int32)(unsafe.Add(b, uint32(l6)))
	ah = l5
	ai = cb
	aQ = ag
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = aQ & 255
	if aR == 32 {
		goto P
	}
	if aR != 9 {
		goto D
	}
P:
	aS = ah + 1
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	ah = aS
	ai = ai + -1
	aQ = cc
	goto O
g:
	v = j + -1
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v) < uint32(l5) {
		goto v
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aP == 32 {
		goto R
	}
	if aP != 9 {
		goto v
	}
R:
	v = v + -1
	goto Q
A:
	if k == 9 {
		goto g
	}
	if k == 32 {
		goto g
	}
	E = j + 1
	goto r
B:
	j = j + -1
	goto z
v:
	E = v + 1
	goto r
u:
	ba = 8550315
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bb == 0 {
		bf = ba
		goto S
	}
	am = l4 + 17
	o = ba
	an = 8
	ao = bb
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = ao & 255
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ap == 0 {
		L = o
		N = K
		goto k
	}
	if an == 0 {
		L = o
		N = K
		goto k
	}
	if ao&255 == ap {
		goto U
	}
	m.StepsLeft = a - 1
	co = Fn7086(m, K)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cp = Fn7086(m, ap)
	b = m.M
	a = m.StepsLeft
	if co != cp {
		L = o
		N = K
		goto k
	}
U:
	bc = 1
	bd = o + bc
	be = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if be != 0 {
		am = am + bc
		o = bd
		an = an + -1
		ao = be
		goto T
	}
	bf = bd
S:
	L = bf
	N = 0
k:
	m.StepsLeft = a - 1
	cq = Fn7086(m, N)
	b = m.M
	a = m.StepsLeft
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	m.StepsLeft = a - 1
	cs = Fn7086(m, cr)
	b = m.M
	a = m.StepsLeft
	if cq-cs != 0 {
		goto V
	}
	if l2 == 0 {
		goto w
	}
	bg = 8446967
	bh = 8454383
	ct = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	cu = Fn7221(m, bg)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bi = Fn5196(m, ct, bg, cu)
	b = m.M
	a = m.StepsLeft
	if bi != 0 {
		goto W
	}
	aq = 0
X:
	if aq == 0 {
		goto w
	}
	m.StepsLeft = a - 1
	cy = Fn5140(m, aq)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(l9)+9)) = uint8(cy)
l:
	if c&3 == 0 {
		p = c
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cB != 0 {
		goto Y
	}
	q = c - c
Z:
	if 8182 < uint32(q) {
		goto aa
	}
	bt = *(*int32)(unsafe.Add(b, uint32(l9)+16))
	if bt != 0 {
		goto ab
	}
	bu = q + 1
	m.StepsLeft = a - 1
	cG = Fn5415(m, bu)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bw = bu
	av = cG
ac:
	*(*int32)(unsafe.Add(b, uint32(l9)+12)) = av
	aw = bw
	bx = av
ad:
	*(*int32)(unsafe.Add(b, uint32(l9)+16)) = q
	if aw == 0 {
		goto b
	}
	base.MemoryCopy(m, bx, c, aw)
b:
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = 262
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = l4
	do = *(*int32)(unsafe.Add(b, uint32(l8)))
	m.StepsLeft = a - 1
	dp = Fn5240(m, do, g+16)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	af = 0
	goto j
I:
	cm = 1
	*(*uint8)(unsafe.Add(b, uint32(l9)+8)) = uint8(cm)
	a9 = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8568984, a9)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	ae = a9
	goto h
m:
	I = 0
	goto H
c:
	if i == 0 {
		goto m
	}
	ch = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ch == 58 {
		al = e
		G = f
		goto x
	}
	if uint32(f) < 4 {
		al = e
		G = f
		goto x
	}
	F = e
	aj = f
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = *(*int32)(unsafe.Add(b, uint32(F)))
	a1 = ci ^ 976894522
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		l = F
		n = aj
		goto d
	}
	a3 = F + 4
	ak = aj + -4
	if 3 < uint32(ak) {
		F = a3
		aj = ak
		goto ae
	}
	al = a3
	G = ak
x:
	if G == 0 {
		goto m
	}
	l = al
	n = G
	goto d
t:
	i = base.B2i32(h != aT)
	e = d
	f = h
	goto c
E:
	w = h + -1
	aU = 0
	aV = base.B2i32(w != aU)
	x = l4 + 17
	if x&3 == aU {
		i = aV
		e = x
		f = w
		goto c
	}
	if w == 0 {
		i = aV
		e = x
		f = w
		goto c
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ce == 58 {
		l = x
		n = w
		goto d
	}
	y = h + -2
	aW = 0
	aX = base.B2i32(y != aW)
	z = l4 + 18
	if z&3 == aW {
		i = aX
		e = z
		f = y
		goto c
	}
	if y == 0 {
		i = aX
		e = z
		f = y
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if cf == 58 {
		l = z
		n = y
		goto d
	}
	A = h + -3
	aY = 0
	aZ = base.B2i32(A != aY)
	B = l4 + 19
	if B&3 == aY {
		i = aZ
		e = B
		f = A
		goto c
	}
	if A == 0 {
		i = aZ
		e = B
		f = A
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if cg == 58 {
		l = B
		n = A
		goto d
	}
	a0 = h + -4
	i = base.B2i32(a0 != 0)
	e = l4 + 20
	f = a0
	goto c
G:
	a5 = a4 + -1
	if a5 != 0 {
		H = H + 1
		a4 = a5
		goto F
	}
	goto m
K:
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if a7 == 32 {
		goto af
	}
	if a7 != 9 {
		goto ag
	}
af:
	ck = 1
	*(*uint8)(unsafe.Add(b, uint32(l9)+8)) = uint8(ck)
	a8 = 0
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8569040, a8)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ae = a8
	goto h
ag:
	J = J + 1
	goto J
a:
	m.StepsLeft = a
	return 0
V:
	by = 8550396
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bz == 0 {
		bD = by
		goto ah
	}
	ax = l4 + 17
	r = by
	ay = 12
	az = bz
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = az & 255
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aA == 0 {
		S = r
		T = R
		goto n
	}
	if ay == 0 {
		S = r
		T = R
		goto n
	}
	if az&255 == aA {
		goto aj
	}
	m.StepsLeft = a - 1
	cN = Fn7086(m, R)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cO = Fn7086(m, aA)
	b = m.M
	a = m.StepsLeft
	if cN != cO {
		S = r
		T = R
		goto n
	}
aj:
	bA = 1
	bB = r + bA
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if bC != 0 {
		ax = ax + bA
		r = bB
		ay = ay + -1
		az = bC
		goto ai
	}
	bD = bB
ah:
	S = bD
	T = 0
n:
	m.StepsLeft = a - 1
	cP = Fn7086(m, T)
	b = m.M
	a = m.StepsLeft
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	cR = Fn7086(m, cQ)
	b = m.M
	a = m.StepsLeft
	if cP-cR != 0 {
		goto ak
	}
	if l2 == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(b, uint32(l2)))
	if cS == 0 {
		goto b
	}
	D = 0
	m.StepsLeft = a - 1
	Fn2929(m, l2, 4, D, c, D, D, D, D)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
w:
	if l7&-4 == 300 {
		goto l
	}
	if uint32(l7+-307) < 2 {
		goto l
	}
	cA = 0
	*(*uint8)(unsafe.Add(b, uint32(l9)+9)) = uint8(cA)
	goto l
W:
	cv = *(*int32)(unsafe.Add(b, uint32(bi)))
	m.StepsLeft = a - 1
	cw = Fn7221(m, bh)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cx = Fn5196(m, cv, bh, cw)
	b = m.M
	a = m.StepsLeft
	aq = cx
	goto X
aa:
	cK = 1
	*(*uint8)(unsafe.Add(b, uint32(l9)+8)) = uint8(cK)
	*(*int32)(unsafe.Add(b, uint32(g))) = 8182
	m.StepsLeft = a - 1
	Fn2919(m, l0, l3, 8422401, g)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, l4)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	af = 0
	goto j
f:
	q = C - c
	goto Z
e:
	bk = p + -5
	bl = p + -4
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = 4
	bn = bk + bm
	as = bl + bm
	bo = *(*int32)(unsafe.Add(b, uint32(as)))
	bp = -2139062144
	if (16843008-bo|bo)&bp == bp {
		bk = bn
		bl = as
		goto al
	}
	bq = bn
	at = as
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = 1
	bs = bq + br
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	if cF != 0 {
		bq = bs
		at = at + br
		goto am
	}
	C = bs
	goto f
Y:
	O = c + 1
	if O&3 == 0 {
		p = O
		goto e
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if cC == 0 {
		C = O
		goto f
	}
	P = c + 2
	if P&3 == 0 {
		p = P
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if cD == 0 {
		C = P
		goto f
	}
	bj = 3
	Q = c + bj
	if Q&bj == 0 {
		p = Q
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if cE == 0 {
		C = Q
		goto f
	}
	ar = c + 4
	if ar&3 != 0 {
		C = ar
		goto f
	}
	p = ar
	goto e
ab:
	au = q + 1
	bv = *(*int32)(unsafe.Add(b, uint32(l9)+12))
	if uint32(q) < uint32(bt) {
		aw = au
		bx = bv
		goto ad
	}
	m.StepsLeft = a - 1
	cI = Fn5417(m, bv, au)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bw = au
	av = cI
	goto ac
ak:
	bE = 8550347
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bF == 0 {
		bJ = bE
		goto an
	}
	aB = l4 + 17
	s = bE
	aC = 14
	aD = bF
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = aD & 255
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aE == 0 {
		V = s
		W = U
		goto o
	}
	if aC == 0 {
		V = s
		W = U
		goto o
	}
	if aD&255 == aE {
		goto ap
	}
	m.StepsLeft = a - 1
	cU = Fn7086(m, U)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cV = Fn7086(m, aE)
	b = m.M
	a = m.StepsLeft
	if cU != cV {
		V = s
		W = U
		goto o
	}
ap:
	bG = 1
	bH = s + bG
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if bI != 0 {
		aB = aB + bG
		s = bH
		aC = aC + -1
		aD = bI
		goto ao
	}
	bJ = bH
an:
	V = bJ
	W = 0
o:
	m.StepsLeft = a - 1
	cW = Fn7086(m, W)
	b = m.M
	a = m.StepsLeft
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	m.StepsLeft = a - 1
	cY = Fn7086(m, cX)
	b = m.M
	a = m.StepsLeft
	if cW-cY != 0 {
		goto aq
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 9 < uint32((cZ+-48)&255) {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = 0
	m.StepsLeft = a - 1
	bK = Fn7203(m, c, g+16, 10)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, uint32(g)+16))
	if bL == 0 {
		goto b
	}
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(bL))))
	if c1 != 0 {
		goto b
	}
	bM = 2147483647
	if uint32(bK) < uint32(bM) {
		goto ar
	}
	aF = bM
as:
	*(*int32)(unsafe.Add(b, uint32(l9)+4)) = aF
	if l2 == 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c2 == 0 {
		goto b
	}
	X = 0
	m.StepsLeft = a - 1
	Fn2929(m, l2, 5, X, d, X, X, aF, X)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto b
aq:
	bN = 8550363
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bO == 0 {
		bS = bN
		goto at
	}
	b5 = 17
	aG = l4 + b5
	t = bN
	aH = b5
	aI = bO
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = aI & 255
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aJ == 0 {
		Z = t
		aa = Y
		goto p
	}
	if aH == 0 {
		Z = t
		aa = Y
		goto p
	}
	if aI&255 == aJ {
		goto av
	}
	m.StepsLeft = a - 1
	c4 = Fn7086(m, Y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c5 = Fn7086(m, aJ)
	b = m.M
	a = m.StepsLeft
	if c4 != c5 {
		Z = t
		aa = Y
		goto p
	}
av:
	bP = 1
	bQ = t + bP
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if bR != 0 {
		aG = aG + bP
		t = bQ
		aH = aH + -1
		aI = bR
		goto au
	}
	bS = bQ
at:
	Z = bS
	aa = 0
p:
	m.StepsLeft = a - 1
	c6 = Fn7086(m, aa)
	b = m.M
	a = m.StepsLeft
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	m.StepsLeft = a - 1
	c8 = Fn7086(m, c7)
	b = m.M
	a = m.StepsLeft
	if c6-c8 != 0 {
		goto b
	}
	bT = 8507726
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bU == 0 {
		bY = bT
		goto aw
	}
	aK = c + 1
	u = bT
	aL = 6
	aM = bU
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = aM & 255
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aN == 0 {
		ac = u
		ad = ab
		goto q
	}
	if aL == 0 {
		ac = u
		ad = ab
		goto q
	}
	if aM&255 == aN {
		goto ay
	}
	m.StepsLeft = a - 1
	c9 = Fn7086(m, ab)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	da = Fn7086(m, aN)
	b = m.M
	a = m.StepsLeft
	if c9 != da {
		ac = u
		ad = ab
		goto q
	}
ay:
	bV = 1
	bW = u + bV
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bX != 0 {
		aK = aK + bV
		u = bW
		aL = aL + -1
		aM = bX
		goto ax
	}
	bY = bW
aw:
	ac = bY
	ad = 0
q:
	m.StepsLeft = a - 1
	db = Fn7086(m, ad)
	b = m.M
	a = m.StepsLeft
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	m.StepsLeft = a - 1
	dd = Fn7086(m, dc)
	b = m.M
	a = m.StepsLeft
	if db-dd|l3&512 != 0 {
		goto b
	}
	if l2 == 0 {
		goto y
	}
	bZ = 8446967
	b0 = 8492307
	de = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	m.StepsLeft = a - 1
	df = Fn7221(m, bZ)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	b1 = Fn5196(m, de, bZ, df)
	b = m.M
	a = m.StepsLeft
	if b1 != 0 {
		goto az
	}
	aO = 0
aA:
	if aO == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	dj = Fn5140(m, aO)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		goto b
	}
y:
	b2 = *(*int32)(unsafe.Add(b, uint32(l9)))
	if b2 == 0 {
		goto aB
	}
	m.StepsLeft = a - 1
	Fn722(m, b2)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
aB:
	b3 = 0
	dm = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+56)))
	m.StepsLeft = a - 1
	b4 = Fn720(m, 8466985, b3, dm&1)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l9))) = b4
	if b4 != 0 {
		ae = b3
		goto h
	}
	goto b
ar:
	aF = bK
	goto as
az:
	dg = *(*int32)(unsafe.Add(b, uint32(b1)))
	m.StepsLeft = a - 1
	dh = Fn7221(m, b0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	di = Fn5196(m, dg, b0, dh)
	b = m.M
	a = m.StepsLeft
	aO = di
	goto aA
}
func Fn2492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, D, ar, as, p, c, at, bx, by, bz, X, bA, bB, bC, q, bD int32
	var E, bE, F, bF, au, G, bG, Y, j, av, aw, ax, ay, Z, az, aA int32
	var aB, aa, aC, aD, bH, r, i, H, aE, bI, s, aF, aG, t, bJ, u int32
	var aH, aI, v, bK, w, aJ, aK, x, bL, aL, g, e, f, bM, I, ab int32
	var bN, aM, aN, aO, ac, ad, J, k, l, K, aP, bO, aQ, L, y, aR int32
	var N, O, aS, bP, aT, bQ, bR, d, aU, aV, aW, aX, ae, n, af, z int32
	var aY, aZ, a0, a1, P, Q, a2, a3, bS, a4, bT, R, bU, S, bV, a5 int32
	var T, bW, ag, o, a6, a7, a8, a9, ah, ba, bb, bc, ai, bd, be, bX int32
	var A, bf, U, bg, bh, bY, B, bZ, b0, bi, b1, aj, C, bj, bk, bl int32
	var ak, al, V, bm, bn, bo, b2, b3, b4, b5, bp, am, an, h, b6, b7 int32
	var b8, ao, bq, ap, b9, br, ca, bs, cb, bt, cc, cd, ce, cf, aq, cg int32
	var ch, bu, ci, cj, ck, cl, W, bv int32
	_ = bA
	bw = 0
	D = -1
	*(*int32)(unsafe.Add(a, _consts[141])) = D
	ar = *(*int32)(unsafe.Add(a, _consts[142]))
	if ar == bw {
		goto m
	}
	if ar == l3 {
		goto m
	}
	as = 0
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(as)
	*(*int32)(unsafe.Add(a, _consts[144])) = as
m:
	*(*int32)(unsafe.Add(a, _consts[142])) = l3
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l0 <= p {
		W = D
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+p<<2)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if bx != 0 {
		goto v
	}
	if at&255 != 45 {
		W = D
		goto h
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if by == 0 {
		W = D
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bz == 45 {
		goto n
	}
	X = 1
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = X
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(X)
	B = X
w:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	if bZ != 58 {
		goto x
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(b0)
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = p + bi
	m.StepsLeft = b - 1
	Fn2493(m, l1, p, B, bi, l5)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto i
	}
	m.StepsLeft = b
	return -2
h:
	m.StepsLeft = b
	return W
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(l2+bp*12)+4))
	if b6 == 0 {
		goto y
	}
	b7 = 0
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+h<<2)))
	ao = b8 + an
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bq == 61 {
		goto z
	}
	if bq != 0 {
		goto A
	}
	ap = h + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	b9 = *(*int32)(unsafe.Add(a, _consts[141]))
	br = *(*int32)(unsafe.Add(a, uint32(l2+b9*12)+4))
	if ap != l0 {
		goto B
	}
	if br != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2493(m, l1, h, am, 3, l5)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto i
	}
	m.StepsLeft = b
	return -2
p:
	bk = 12
	bl = aj
	ak = aj*bk + l2 + bk
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = bl + 1
	*(*int32)(unsafe.Add(a, _consts[141])) = al
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1+V<<2)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bn != 45 {
		goto D
	}
	bo = C + 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+bo))))
	if b2 != 0 {
		goto E
	}
	b3 = 0
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(l4))) = V + 1
F:
	m.StepsLeft = b - 1
	Fn2493(m, l1, V, C, 2, l5)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto i
	}
	m.StepsLeft = b
	return -2
q:
	bY = *(*int32)(unsafe.Add(a, _consts[144]))
	B = bY
	goto w
n:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bC != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = p + 1
	m.StepsLeft = b
	return -1
v:
	if at&255 != 45 {
		goto q
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB != 45 {
		goto q
	}
	goto n
G:
	q = c + 2
	if c&3 == 0 {
		j = c
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bD != 0 {
		goto H
	}
	i = c - c
I:
	H = i + -3
	aE = 0
	if q&3 == aE {
		goto r
	}
	if H == 0 {
		goto r
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bI != 61 {
		goto J
	}
	k = q
	l = H
d:
	K = k
	aP = l
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bO != 61 {
		goto L
	}
	L = K
M:
	if L != 0 {
		goto N
	}
	y = i + -2
O:
	if L != 0 {
		goto P
	}
	aR = 2
Q:
	N = l2
	O = -1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = O + 1
	*(*int32)(unsafe.Add(a, _consts[141])) = aS
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bP != 45 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aT + 1
	bQ = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	Fn2493(m, l1, aT, bQ, 3, l5)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto i
	}
	m.StepsLeft = b
	return -2
e:
	i = r - c
	goto I
c:
	av = j + -5
	aw = j + -4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 4
	ay = av + ax
	Z = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = Z
		goto T
	}
	aB = ay
	aa = Z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB + aC
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bH != 0 {
		aB = aD
		aa = aa + aC
		goto U
	}
	r = aD
	goto e
H:
	E = c + 1
	if E&3 == 0 {
		j = E
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bE == 0 {
		r = E
		goto e
	}
	F = c + 2
	if F&3 == 0 {
		j = F
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bF == 0 {
		r = F
		goto e
	}
	au = 3
	G = c + au
	if G&au == 0 {
		j = G
		goto c
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bG == 0 {
		r = G
		goto e
	}
	Y = c + 4
	if Y&3 != 0 {
		r = Y
		goto e
	}
	j = Y
	goto c
j:
	L = 0
	goto M
a:
	if g == 0 {
		goto j
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bM == 61 {
		ad = e
		J = f
		goto s
	}
	if uint32(f) < 4 {
		ad = e
		J = f
		goto s
	}
	I = e
	ab = f
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(I)))
	aM = bN ^ 1027423549
	aN = -2139062144
	if (16843008-aM|aM)&aN != aN {
		k = I
		l = ab
		goto d
	}
	aO = I + 4
	ac = ab + -4
	if 3 < uint32(ac) {
		I = aO
		ab = ac
		goto V
	}
	ad = aO
	J = ac
s:
	if J == 0 {
		goto j
	}
	k = ad
	l = J
	goto d
r:
	g = base.B2i32(H != aE)
	e = q
	f = H
	goto a
J:
	s = i + -4
	aF = 0
	aG = base.B2i32(s != aF)
	bv = 3
	t = c + bv
	if t&bv == aF {
		g = aG
		e = t
		f = s
		goto a
	}
	if s == 0 {
		g = aG
		e = t
		f = s
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bJ == 61 {
		k = t
		l = s
		goto d
	}
	u = i + -5
	aH = 0
	aI = base.B2i32(u != aH)
	v = c + 4
	if v&3 == aH {
		g = aI
		e = v
		f = u
		goto a
	}
	if u == 0 {
		g = aI
		e = v
		f = u
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bK == 61 {
		k = v
		l = u
		goto d
	}
	w = i + -6
	aJ = 0
	aK = base.B2i32(w != aJ)
	x = c + 5
	if x&3 == aJ {
		g = aK
		e = x
		f = w
		goto a
	}
	if w == 0 {
		g = aK
		e = x
		f = w
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bL == 61 {
		k = x
		l = w
		goto d
	}
	aL = i + -7
	g = base.B2i32(aL != 0)
	e = c + 6
	f = aL
	goto a
L:
	aQ = aP + -1
	if aQ != 0 {
		K = K + 1
		aP = aQ
		goto K
	}
	goto j
N:
	y = L - q
	goto O
P:
	aR = 3
	goto Q
S:
	d = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if d == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	aV = 2
	aW = *(*int32)(unsafe.Add(a, uint32(l1+aU<<(uint(aV)%32))))
	if y != 0 {
		goto W
	}
	a4 = 0
X:
	if a4 != 0 {
		goto k
	}
	if d&3 == 0 {
		o = d
		goto f
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bT != 0 {
		goto Y
	}
	bf = d - d
Z:
	if y != bf {
		goto k
	}
	U = 0
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(U)
	*(*int32)(unsafe.Add(a, _consts[144])) = U
	bg = O + 1
	bh = y + aR
	if O <= -2 {
		aj = bg
		C = U
		bj = bh
		goto p
	}
	bp = bg
	am = U
	an = bh
	h = aU
	goto o
i:
	m.StepsLeft = b
	return 0
k:
	N = N + 12
	O = aS
	goto R
W:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+aV))))
	if aX != 0 {
		goto aa
	}
	a2 = d
	a3 = 0
ab:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a4 = a3 - bS
	goto X
aa:
	ae = aW + 3
	n = d
	af = y + -1
	z = aX
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z&255 != aY {
		P = n
		Q = z
		goto l
	}
	if aY == 0 {
		P = n
		Q = z
		goto l
	}
	if af == 0 {
		P = n
		Q = z
		goto l
	}
	aZ = 1
	a0 = n + aZ
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a1 != 0 {
		ae = ae + aZ
		n = a0
		af = af + -1
		z = a1
		goto ac
	}
	P = a0
	Q = 0
l:
	a2 = P
	a3 = Q & 255
	goto ab
g:
	bf = A - d
	goto Z
f:
	a6 = o + -5
	a7 = o + -4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 4
	a9 = a6 + a8
	ah = a7 + a8
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	bb = -2139062144
	if (16843008-ba|ba)&bb == bb {
		a6 = a9
		a7 = ah
		goto ad
	}
	bc = a9
	ai = ah
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 1
	be = bc + bd
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bX != 0 {
		bc = be
		ai = ai + bd
		goto ae
	}
	A = be
	goto g
Y:
	R = d + 1
	if R&3 == 0 {
		o = R
		goto f
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bU == 0 {
		A = R
		goto g
	}
	S = d + 2
	if S&3 == 0 {
		o = S
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bV == 0 {
		A = S
		goto g
	}
	a5 = 3
	T = d + a5
	if T&a5 == 0 {
		o = T
		goto f
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bW == 0 {
		A = T
		goto g
	}
	ag = d + 4
	if ag&3 != 0 {
		A = ag
		goto g
	}
	o = ag
	goto f
x:
	aj = -1
	C = B
	bj = B + 1
	goto p
af:
	bp = al
	am = C
	an = bj
	h = V
	goto o
D:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+C))))
	if b5 != bn {
		bl = al
		ak = ak + 12
		goto C
	}
	goto af
E:
	*(*int32)(unsafe.Add(a, _consts[144])) = bo
	goto F
y:
	if an < 2 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+h<<2)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cg != 45 {
		goto ag
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if ch == 45 {
		goto t
	}
ag:
	bu = am + 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aq+bu))))
	if ci != 0 {
		goto ah
	}
	cj = 0
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(l4))) = h + 1
u:
	ck = *(*int32)(unsafe.Add(a, _consts[141]))
	cl = int32(*(*int8)(unsafe.Add(a, uint32(l2+ck*12))))
	W = cl
	goto h
b:
	ce = *(*int32)(unsafe.Add(a, _consts[141]))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(l2+ce*12))))
	m.StepsLeft = b
	return cf
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	cd = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cd + 1
	goto b
z:
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + bt
	cc = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = cc + bt
	goto b
B:
	if br != 1 {
		goto b
	}
	bs = 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = h + bs
	cb = *(*int32)(unsafe.Add(a, uint32(l1+ap<<(uint(bs)%32))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cb
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h + 1
	goto u
ah:
	*(*int32)(unsafe.Add(a, _consts[144])) = bu
	goto u
}
func Fn2553(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, G, H, I, ar, J, K, L, N, O, P, Q, R, as, h int32
	var at, au, av, S, j, e, aw, ax, f, T, ay, az, g, aA, d, i int32
	var U, k, l, n, aB, aC, V, W, X, o, aD, aE, Y, p, q, r int32
	var aF, aG, Z, aa, ab, s, aH, t, ac, u, v, w, aI, aJ, ad, ae int32
	var af, x, aK, aL, aM, ag, ah, y, z, A, aN, aO, ai, aj, ak, B int32
	var aP, aQ, al, C, D, E, aR, aS, am, an, ao, F, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, ap int32
	var bm, bn, bo, bp int64
	_, _, _ = bf, bh, bi
	aq = m.G0
	c = aq - 64
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G) < 2 {
		goto o
	}
	H = 1
	I = 0
	m.StepsLeft = b - 1
	Fn3420(m, I, H)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	J = 0
	O = H
	P = J
	Q = I
	R = J
p:
	m.StepsLeft = b - 1
	Fn3421(m, O, R, 0, Q, P)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
q:
	m.G0 = c + 64
	m.StepsLeft = b
	return
b:
	ap = 0
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(ap)
	base.MemoryFill(m, int32(11249136), ap, int32(40))
	goto q
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[146]))
	if aZ != 0 {
		goto r
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[147]))
	m.StepsLeft = b - 1
	Fn5351(m, a1, 8483405, a0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
f:
	aY = 1
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(aY)
	goto e
s:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	at = 1
	*(*uint8)(unsafe.Add(a, _consts[145])) = uint8(at)
	if h == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+20))
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = 0
	j = au
	e = av
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aw&4 == 0 {
		goto u
	}
	f = S
	T = e + 16
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ay == 0 {
		goto d
	}
	if f != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8403850, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
o:
	if G == 0 {
		goto f
	}
	K = l0 + 48
	L = 7
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == L {
		goto s
	}
	if N == 1 {
		goto f
	}
	O = 9
	P = K
	Q = L
	R = 1
	goto p
a:
	m.StepsLeft = b
	return
u:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = ax
	T = e + 24
	goto v
d:
	S = f
	j = j + -1
	e = T
	goto t
w:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn5355(m, 8403891, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
x:
	d = f + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	switch i + -77 {
	case 0:
		goto g
	case 1, 2:
		goto c
	case 3:
		goto h
	default:
	}
	switch i + -109 {
	case 0:
		goto g
	case 1, 2:
		goto c
	case 3:
		goto h
	default:
	}
	if i == 85 {
		goto y
	}
	if i != 117 {
		goto c
	}
y:
	if g != 19 {
		goto c
	}
	U = 8476373
	if d != U {
		goto z
	}
	o = 0
i:
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aD = Fn2554(m, e, 4)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != -1 {
		goto d
	}
	goto b
A:
	m.StepsLeft = b - 1
	aW = Fn2554(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == -1 {
		goto b
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn5355(m, 8403975, c+16)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
h:
	if g != 13 {
		goto c
	}
	al = 8476406
	if d != al {
		goto B
	}
	F = 0
j:
	if F != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aT = Fn2554(m, e, 3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != -1 {
		goto d
	}
	goto b
g:
	if g != 16 {
		t = g
		goto C
	}
	Y = 8425531
	if d != Y {
		goto D
	}
	s = 0
k:
	if s == 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = aH
C:
	if t != 14 {
		ag = t
		goto l
	}
	ac = 8418179
	if d != ac {
		goto E
	}
	x = 0
m:
	if x != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	aK = Fn2554(m, e, 1)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != -1 {
		goto d
	}
	goto b
z:
	k = d
	l = U
	n = 19
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto H
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	V = 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[148]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[148]))))
	if W == X {
		k = k + V
		l = l + V
		n = n + -1
		goto G
	}
	o = W - X
	goto i
H:
	o = 0
	goto i
D:
	p = d
	q = Y
	r = 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto J
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	Z = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[148]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[148]))))
	if aa == ab {
		p = p + Z
		q = q + Z
		r = r + -1
		goto I
	}
	s = aa - ab
	goto k
J:
	s = 0
	goto k
l:
	if ag != 24 {
		goto c
	}
	ah = 8413076
	if d != ah {
		goto K
	}
	B = 0
n:
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aP = Fn2554(m, e, 2)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != -1 {
		goto d
	}
	goto b
F:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = aM
	goto l
E:
	u = d
	v = ac
	w = 14
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto M
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ad = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[148]))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[148]))))
	if ae == af {
		u = u + ad
		v = v + ad
		w = w + -1
		goto L
	}
	x = ae - af
	goto m
M:
	x = 0
	goto m
K:
	y = d
	z = ah
	A = 24
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto O
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ai = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[148]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[148]))))
	if aj == ak {
		y = y + ai
		z = z + ai
		A = A + -1
		goto N
	}
	B = aj - ak
	goto n
O:
	B = 0
	goto n
B:
	C = d
	D = al
	E = 13
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto Q
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	am = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[148]))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[148]))))
	if an == ao {
		C = C + am
		D = D + am
		E = E + -1
		goto P
	}
	F = an - ao
	goto j
Q:
	F = 0
	goto j
r:
	m.StepsLeft = b - 1
	Fn2781(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[149]))
	if a4 != 0 {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[147]))
	m.StepsLeft = b - 1
	Fn5351(m, a6, 8501307, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
R:
	a8 = *(*int32)(unsafe.Add(a, _consts[150]))
	bm = *(*int64)(unsafe.Add(a, _consts[151]))
	bn = *(*int64)(unsafe.Add(a, _consts[152]))
	a9 = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	ba = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = 775
	*(*int32)(unsafe.Add(a, _consts[150])) = ba
	m.StepsLeft = b - 1
	bc = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = 775
	*(*int32)(unsafe.Add(a, _consts[152])) = bc
	m.StepsLeft = b - 1
	Fn2780(m, 11257232)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 288
	bg = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, _consts[153])) = a9
	bh = 280
	bo = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, _consts[152])) = bn
	bi = 200
	bp = *(*int64)(unsafe.Add(a, _consts[150]))
	bj = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, _consts[151])) = bm
	*(*int32)(unsafe.Add(a, _consts[150])) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bg
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bo
	m.StepsLeft = b - 1
	bk = Fn5202(m, c+48, c+32)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	goto b
}
func Fn3008(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, j, U, w, V, f, W, X, x, Y, o, Z, y, aa, ab, ac int32
	var z, p, q, ad, k, ae, af, A, ag, ah, ai, aj, ak, B, al, g int32
	var am, an, d, ao, ap, C, aq, ar, as, r, at, e, au, D, av, E int32
	var aw, ax, ay, az, aA, aB, l, aC, aD, F, aE, h, aF, aG, G, aH int32
	var c, aI, aJ, H, aK, aL, aM, I, aN, J, aO, aP, aQ, aR, aS, K int32
	var s, aT, L, n, t, i, aU, aV, N, aW, aX, aY, O, aZ, P, Q int32
	var u, v, R, S, a0, a1, a2, a3 int32
	var a4 int64
	T = m.G0
	j = T - 16
	m.G0 = j
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if U&4 == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if W&64 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	y = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5408(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ac == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = z
	q = z<<2 + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = *(*int32)(unsafe.Add(a, uint32(ad+q)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ae&64 != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	A = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	if A != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5416(m, k)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
k:
	p = p + -1
	q = q + -4
	goto q
a:
	m.StepsLeft = b
	return
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aj&16 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B+al*28) <= uint32(g) {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+24))))
	if am != 210 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+32)))
	d = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ao&64 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5251(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ar&128 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
c:
	g = g + 28
	goto s
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	Fn5416(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto j
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if r == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+at<<4) <= uint32(e) {
		goto v
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if au == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	E = av + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5094(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
m:
	e = e + 16
	goto u
t:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	Fn5416(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aC&64 != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, l)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto g
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aF&64 != 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	G = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aI&64 != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5251(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&128 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if I == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn5416(m, I)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
x:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if J == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn5416(m, J)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
y:
	aP = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if aQ&2 == aP {
		goto o
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aR&2 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn138(m, 11249468, 1431, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = K + s<<18>>31&-16
	n = L
	t = int32(uint32(s&8192)>>13) + aT + int32(uint32(s)>>14)&1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto A
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == 0 {
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aU&64 != 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	N = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
h:
	a4 = *(*int64)(unsafe.Add(a, uint32(n+4)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a4
	m.StepsLeft = b - 1
	Fn3010(m, j+8, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	n = n + 16
	t = t + -1
	goto z
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	m.StepsLeft = b - 1
	Fn5416(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto l
w:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto d
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if O == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn5253(m, O)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
B:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if P == 0 {
		goto b
	}
	Q = 0
	u = Q
	v = Q
	R = P
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(R) <= uint32(u) {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(S+v)))
	m.StepsLeft = b - 1
	Fn3008(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = u + 1
	v = v + 4
	R = a2
	goto C
A:
	m.StepsLeft = b - 1
	Fn5416(m, L)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto p
D:
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3222(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, c, B, o, C, p, q, d, aj, h, ak, D, al, E, am, F int32
	var an, G, H, ao, I, ap, j, J, aq, t, ar, K, as, L, N, O int32
	var at, au, av, aw, ax, ay, P, az, u, aA, aB, aC, Q, aD, g, aE int32
	var aF, aG, aH, R, r, S, v, w, T, aI, aJ, aK, aL, U, aM, aN int32
	var aO, x, V, aP, aQ, i, y, W, e, aR, X, aS, k, Y, aT, z int32
	var aU, Z, aV, aa, ab, aW, f, ac, aX, ad, l, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, ae, a6, a7, af, a8, a9, ba, bb, bc, n, ag, bd, be int32
	var ah, bf, s, A, bg, bh int32
	var bi, bj, bk, bl int64
	_ = bb
	ai = m.G0
	c = ai - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(B)+192))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if C == 0 {
		goto l
	}
	p = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = l0 + p
	d = q + 32
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q+41))))
	if aj == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	D = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5094(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	I = l1 + 32 + p
	bi = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bj
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ap == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq != 10 {
		goto h
	}
	if J != 1 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if K&65280 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	L = as
	N = t
o:
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
g:
	if o == 0 {
		goto p
	}
	O = q + 44
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = at | 2
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q+40))))
	if au != 10 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+24))
	if aw == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+180))
	P = *(*int32)(unsafe.Add(a, uint32(ay+(d-l0+-32)>>2)))
	if P != 0 {
		u = P
		goto q
	}
	m.StepsLeft = b - 1
	az = Fn3233(m, l0, d)
	a = m.M
	b = m.StepsLeft
	u = az
q:
	aA = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if aA&33554431 == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3630(m, aB+24, u)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	Q = p + 16
	if C<<4 != Q {
		p = Q
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = aD
i:
	if r == 0 {
		goto e
	}
	S = r
r:
	v = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if v == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	T = Fn5201(m, v)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	m.StepsLeft = b - 1
	Fn5206(m, T)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	x = 32
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aM | aO&x
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+16))
	i = aQ
	y = aP * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if W == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aR = *(*int32)(unsafe.Add(a, uint32(i+16)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if W != 12 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + x + (X - (l1 + x))
w:
	if o == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW | 2
x:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ac + 1
	bl = *(*int64)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = ac * 24
	l = aX + ad
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aZ&64 != 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0 & -17
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a1&64 != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a3 == 0 {
		a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		a5 = Fn5286(m, e+16, a4)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ae
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = (ae | a7) << 2
	a8 = *(*int32)(unsafe.Add(a, uint32(a6+af)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(a9+af))) = ad
	ba = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ba + 1
f:
	i = i + 24
	y = y + -24
	goto u
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	if o == 0 {
		goto c
	}
	n = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+192))
	m.StepsLeft = b - 1
	Fn4818(m, bd, l0, ag, n, n, n, n)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+18)))
	if bf&32 == 0 {
		goto c
	}
	s = l0 + 44
	A = n
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if uint32(bg) <= uint32(A) {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bh & -3
	s = s + 16
	A = A + 1
	goto B
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		r = g
		goto i
	}
	if o != 0 {
		r = g
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aE != 10147600 {
		S = g
		goto r
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aF&64 != 0 {
		R = g
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = aH
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R
	goto c
n:
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E != 26 {
		G = h
		H = E
		goto D
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if am&2 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = F
	H = an
D:
	if H&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, G)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	L = J
	N = j
	goto o
s:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	Fn5212(m, w, aK+v, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto t
v:
	bk = *(*int64)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aS == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aT != 10 {
		goto k
	}
	if Y != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if Z&65280 == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = aV
	ab = z
E:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
j:
	goto w
k:
	aa = Y
	ab = k
	goto E
y:
	m.StepsLeft = b - 1
	bb = Fn5239(m, f, aR, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bA, k, v, aI, Q, bB, bC, aJ, e, aK, aL, w, R, x, aM, bD int32
	var bE, bF, bG, S, T, g, bH, U, V, W, aN, aO, aP, aQ, aR, X int32
	var Y, bI, bJ, bK, l, Z, bL, bM, aa, bN, bO, bP, ab, h, bQ, aS int32
	var aT, ac, ad, aU, aV, bR, bS, aW, y, aX, z, aY, aZ, bT, n, A int32
	var bU, bV, ae, bW, bX, bY, B, af, bZ, ag, ah, ai, a0, a1, a2, a3 int32
	var a4, aj, ak, b0, b1, b2, al, b3, b4, b5, o, am, b6, b7, an, b8 int32
	var b9, ca, ao, i, p, cb, a5, a6, ap, aq, a7, a8, cc, cd, a9, C int32
	var ba, D, bb, ce, bc, ar, cf, q, E, cg, ch, as, ci, cj, ck, F int32
	var at, cl, au, av, aw, bd, be, bf, bg, bh, ax, r, ay, cm, cn, az int32
	var co, cp, cq, aA, G, aB, cr, cs, ct, cu, s, H, cv, cw, aC, cx int32
	var cy, cz, I, d, cA, bi, f, cB, t, J, cC, cD, aD, cE, cF, cG int32
	var j, K, cH, bj, bk, aE, aF, bl, bm, cI, cJ, bn, L, bo, N, bp int32
	var cK, bq, br, aG, aH, bs, bt, cL, cM, bu, O, bv, P, bw, cN, bx int32
	var cO, cP, by, cQ, u, bz, c, cR int32
	_ = cO
	bA = m.G0
	k = bA - 16
	m.G0 = k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = v & -8
	Q = aI + 24
	if uint32(Q) < 32769 {
		goto C
	}
	m.StepsLeft = b - 1
	bB = Fn5415(m, Q)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	e = bB
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	aL = 16
	w = e + aL
	R = l0 + aL
	x = aK
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = R + x
	if uint32(R+v) <= uint32(aM) {
		goto F
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[148]))))
	*(*uint8)(unsafe.Add(a, uint32(w+x))) = uint8(bE)
	x = x + 1
	goto E
C:
	aJ = k - (aI+39)&-16
	m.G0 = aJ
	e = aJ
	goto D
b:
	m.StepsLeft = b
	return 0
G:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bG)
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+256))
	if e == T {
		goto H
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if g != bH {
		goto m
	}
	U = 0
	if g == U {
		X = U
		goto n
	}
	V = w
	W = T + 16
	aN = g
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aO != aP {
		goto J
	}
	aQ = 1
	aR = aN + -1
	if aR != 0 {
		V = V + aQ
		W = W + aQ
		aN = aR
		goto I
	}
	X = U
n:
	if X != 0 {
		goto m
	}
H:
	if l1 != 0 {
		goto K
	}
	Y = 0
	if l5 == Y {
		c = Y
		goto a
	}
	m.StepsLeft = b - 1
	bI = Fn5425(m, 8477178)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = bI
	c = Y
a:
	if uint32(Q) < 32769 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
L:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
F:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(w+v))) = uint8(bF)
	goto G
m:
	af = *(*int32)(unsafe.Add(a, uint32(S)+260))
	if e == af {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if g != bZ {
		goto o
	}
	ag = 0
	if g == ag {
		aj = ag
		goto p
	}
	ah = w
	ai = af + 16
	a0 = g
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a1 != a2 {
		goto O
	}
	a3 = 1
	a4 = a0 + -1
	if a4 != 0 {
		ah = ah + a3
		ai = ai + a3
		a0 = a4
		goto N
	}
	aj = ag
p:
	if aj != 0 {
		goto o
	}
M:
	if l1 != 0 {
		goto P
	}
	ak = 0
	if l5 == ak {
		c = ak
		goto a
	}
	m.StepsLeft = b - 1
	b0 = Fn5425(m, 8476976)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b0
	c = ak
	goto a
J:
	X = aO - aP
	goto n
K:
	if l6 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503398, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
Q:
	l = l2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if bL != 8 {
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = bM
r:
	h = ab
T:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	if h == 0 {
		goto U
	}
	if h == l1 {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bQ&1 == 0 {
		goto V
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if aS != 0 {
		goto W
	}
	aY = 0
X:
	if aY != 0 {
		goto s
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l1
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = l1
	aZ = 1
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if bT != 0 {
		c = aZ
		goto a
	}
	n = l2
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if n == A {
		B = A
		goto i
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if bU != 8 {
		goto Z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	B = bV
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = B
	c = aZ
	goto a
q:
	h = 0
	goto T
S:
	if Z != 0 {
		ab = Z
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aa == 0 {
		goto aa
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bN != 1 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bO != 0 {
		ab = 0
		goto r
	}
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(l)+32))
	l = bP
	goto R
e:
	aY = z
	goto X
V:
	aW = h
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = base.B2i32(y == l1)
	if y == l1 {
		z = aX
		goto e
	}
	if y != 0 {
		aW = y
		goto ab
	}
	z = aX
	goto e
W:
	aT = aS + 1
	ac = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = aT + -1
	aU = 0
	aV = base.B2i32(ad != aU)
	if ad == aU {
		z = aV
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)+284))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+ac)))
	if bS != l1 {
		aT = ad
		ac = ac + 4
		goto ac
	}
	z = aV
	goto e
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ae == 0 {
		goto ad
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bW != 1 {
		B = A
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if bX != 0 {
		B = A
		goto i
	}
ad:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+32))
	n = bY
	goto Y
c:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(bz)
	c = bz
	goto a
o:
	at = *(*int32)(unsafe.Add(a, uint32(S)+80))
	if e == at {
		goto ae
	}
	cl = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if g != cl {
		goto t
	}
	au = 0
	if g == au {
		ax = au
		goto u
	}
	av = w
	aw = at + 16
	bd = g
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if be != bf {
		goto ag
	}
	bg = 1
	bh = bd + -1
	if bh != 0 {
		av = av + bg
		aw = aw + bg
		bd = bh
		goto af
	}
	ax = au
u:
	if ax != 0 {
		goto t
	}
ae:
	r = l2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if cm != 8 {
		goto ai
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = cn
w:
	G = aA
aj:
	if G != 0 {
		goto ak
	}
	aB = 0
	if l5 == aB {
		c = aB
		goto a
	}
	m.StepsLeft = b - 1
	cr = Fn5425(m, 8477328)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = cr
	c = aB
	goto a
O:
	aj = a1 - a2
	goto p
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b2 != 0 {
		goto al
	}
	al = 0
	if l5 == al {
		c = al
		goto a
	}
	m.StepsLeft = b - 1
	b3 = Fn5425(m, 8403529)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b3
	c = al
	goto a
al:
	if l6 != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503355, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
am:
	o = l2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if b6 != 8 {
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = b7
y:
	i = ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = i
	if i == 0 {
		goto z
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == p {
		ar = p
		goto A
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if cb&1 == 0 {
		goto aq
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if a5 != 0 {
		goto ar
	}
	bb = 0
as:
	if bb == 0 {
		goto z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = ce
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ar
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cf != 0 {
		goto c
	}
	q = l2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 0
	if q == E {
		F = E
		goto j
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if cg != 8 {
		goto au
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = ch
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = F
	goto c
x:
	i = 0
	goto ap
ao:
	if am != 0 {
		ao = am
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if an == 0 {
		goto av
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if b8 != 1 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if b9 != 0 {
		ao = 0
		goto y
	}
av:
	ca = *(*int32)(unsafe.Add(a, uint32(o)+32))
	o = ca
	goto an
z:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bc
	ar = bc
	goto A
f:
	bb = D
	goto as
aq:
	a9 = i
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ba = base.B2i32(C == p)
	if C == p {
		D = ba
		goto f
	}
	if C != 0 {
		a9 = C
		goto aw
	}
	D = ba
	goto f
ar:
	a6 = a5 + 1
	ap = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = a6 + -1
	a7 = 0
	a8 = base.B2i32(aq != a7)
	if aq == a7 {
		D = a8
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+284))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+ap)))
	if cd != p {
		a6 = aq
		ap = ap + 4
		goto ax
	}
	D = a8
	goto f
au:
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if as == 0 {
		goto ay
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if ci != 1 {
		F = E
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if cj != 0 {
		F = E
		goto j
	}
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(q)+32))
	q = ck
	goto at
t:
	m.StepsLeft = b - 1
	d = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if d == 0 {
		goto az
	}
	if l2 == 0 {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bi != 0 {
		goto aB
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
B:
	by = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if by == 0 {
		u = d
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(by)+16))
	u = cQ
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = u
	goto c
ag:
	ax = be - bf
	goto u
ak:
	if l6 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8503439, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = G
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cu != 0 {
		goto c
	}
	s = l2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0
	if s == H {
		I = H
		goto k
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	if cv != 8 {
		goto aE
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	I = cw
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = I
	goto c
v:
	G = 0
	goto aj
ai:
	if ay != 0 {
		aA = ay
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if az == 0 {
		goto aF
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if co != 1 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if cp != 0 {
		aA = 0
		goto w
	}
aF:
	cq = *(*int32)(unsafe.Add(a, uint32(r)+32))
	r = cq
	goto ah
aE:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aC == 0 {
		goto aG
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cx != 1 {
		I = H
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if cy != 0 {
		I = H
		goto k
	}
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(s)+32))
	s = cz
	goto aD
az:
	if l5 != 0 {
		goto aH
	}
	c = 0
	goto a
aB:
	f = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	if f == 0 {
		goto B
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if cB != 0 {
		goto B
	}
	t = l2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 0
	if t == J {
		j = J
		goto l
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if cC != 8 {
		goto aJ
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t)+16))
	j = cD
l:
	if j == 0 {
		u = d
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if K == f {
		goto aK
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cH&1 == 0 {
		goto aL
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)+268))
	if bj != 0 {
		goto aM
	}
	bp = 0
aN:
	if bp == 0 {
		u = d
		goto d
	}
aK:
	if f == d {
		goto aO
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cK&1 == 0 {
		goto aP
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if bq != 0 {
		goto aQ
	}
	bw = 0
aR:
	if bw == 0 {
		u = d
		goto d
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = j
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = cN
	goto d
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aD == 0 {
		goto aS
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cE != 1 {
		j = J
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if cF != 0 {
		j = J
		goto l
	}
aS:
	cG = *(*int32)(unsafe.Add(a, uint32(t)+32))
	t = cG
	goto aI
g:
	bp = N
	goto aN
aL:
	bn = K
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = base.B2i32(L == f)
	if L == f {
		N = bo
		goto g
	}
	if L != 0 {
		bn = L
		goto aT
	}
	N = bo
	goto g
aM:
	bk = bj + 1
	aE = 0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = bk + -1
	bl = 0
	bm = base.B2i32(aF != bl)
	if aF == bl {
		N = bm
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(K)+284))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+aE)))
	if cJ != f {
		bk = aF
		aE = aE + 4
		goto aU
	}
	N = bm
	goto g
h:
	bw = P
	goto aR
aP:
	bu = f
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = base.B2i32(O == d)
	if O == d {
		P = bv
		goto h
	}
	if O != 0 {
		bu = O
		goto aV
	}
	P = bv
	goto h
aQ:
	br = bq + 1
	aG = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = br + -1
	bs = 0
	bt = base.B2i32(aH != bs)
	if aH == bs {
		P = bt
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+284))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+aG)))
	if cM != d {
		br = aH
		aG = aG + 4
		goto aW
	}
	P = bt
	goto h
aH:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	bx = 0
	m.StepsLeft = b - 1
	cO = Fn5312(m, l5, bx, 8496678, k)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	c = bx
	goto a
}
func Fn3651(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, V, W, k, l, z, r, c, A, s, g, t, d, e, u, B int32
	var X, Y, C, D, Z, n, h, f, v, w, E, F, G, i, H, aa int32
	var I, ab, J, ac, ad, K, ae, j, af, L, ag, ah, ai, aj, ak, al int32
	var o, N, p, am, O, an, ao, ap, q, aq, ar, P, as, Q, R, at int32
	var au, av, aw, S, x, ax, ay, az, T, U int32
	_ = aw
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V)+64))
	k = W + l1*28
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if uint32(l+-68) < 2 {
		goto e
	}
	z = l + -112
	if 16 < uint32(z) {
		goto t
	}
	if int32(1)<<(uint(z)%32)&65603 != 0 {
		goto e
	}
t:
	switch l + -59 {
	case 0, 2:
		goto e
	case 1:
		r = k
		goto k
	default:
	}
	if l != 209 {
		r = k
		goto k
	}
e:
	r = k + -28
k:
	c = y
	A = r
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = A
	g = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 24
	d = s
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	switch e + -106 {
	case 0, 10, 11, 14:
		goto f
	case 1, 2, 3, 4, 5, 8, 9, 15, 16, 17, 18, 19, 20, 21:
		goto b
	case 6, 7, 12, 22:
		goto l
	case 13:
		goto g
	case 23, 24, 25:
		goto h
	default:
	}
	u = e + -50
	if 19 < uint32(u) {
		goto x
	}
	B = int32(1) << (uint(u) % 32)
	if B&229377 != 0 {
		goto f
	}
	if B&788992 != 0 {
		goto l
	}
	if u == 10 {
		goto h
	}
x:
	switch e + -199 {
	case 0:
		goto g
	case 1, 2:
		goto b
	case 3:
		goto h
	default:
	}
	if e == 165 {
		goto g
	}
	if e == 185 {
		goto f
	}
	if e != 209 {
		goto b
	}
l:
	if g != 0 {
		U = -1
		goto m
	}
	C = 0
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Z == 0 {
		E = d
		goto o
	}
	n = t
	h = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = f + -59
	if 10 < uint32(v) {
		goto A
	}
	if int32(1)<<(uint(v)%32)&1541 != 0 {
		goto c
	}
	if v == 1 {
		goto p
	}
A:
	switch f + -128 {
	case 0:
		goto c
	case 1, 2, 3:
		goto p
	default:
	}
	if uint32(f+-112) < 2 {
		goto c
	}
	if f == 118 {
		goto c
	}
	if f == 209 {
		goto c
	}
	if f != 202 {
		w = h
		goto q
	}
p:
	w = h + 1
q:
	n = n + -28
	h = w
	goto z
j:
	m.StepsLeft = b
	return
m:
	s = d + -28
	g = g + U
	goto v
b:
	D = -28
	t = t + D
	d = d + D
	goto w
g:
	if g == 0 {
		goto n
	}
	goto b
f:
	if g != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d+26))))
	if X == 1 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	C = Y
	goto y
h:
	U = 1
	goto m
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if G == 0 {
		goto B
	}
	i = F + 48
	H = G
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if aa == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ab + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
r:
	K = H + -1
	if K != 0 {
		i = i + 16
		H = K
		goto C
	}
B:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if ae&32 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	L = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn3232(m, j)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if aj&8 == 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3653(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
E:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if N&4194304 == 0 {
		goto F
	}
	p = o + -48
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	O = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3232(m, p)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if av&4 == 0 {
		goto H
	}
	aw = 312
	S = *(*int32)(unsafe.Add(a, _consts[156]))
	x = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[157])) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[158])) = ay
	*(*int32)(unsafe.Add(a, _consts[156])) = x
	m.StepsLeft = b - 1
	Fn5416(m, S)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T != 0 {
		c = T
		A = E
		goto u
	}
	goto j
J:
	E = n + -52
	goto o
c:
	if h == 0 {
		goto J
	}
	w = h + -1
	goto q
a:
	m.StepsLeft = b
	return
D:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto i
F:
	if N&262144 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aq&64 != 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	P = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 11253396 {
		goto K
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[159])) = R
	*(*int32)(unsafe.Add(a, _consts[160])) = R
	goto d
G:
	ao = *(*int32)(unsafe.Add(a, uint32(o+-44)))
	if ao&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, p)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
K:
	m.StepsLeft = b - 1
	Fn5416(m, Q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
H:
	*(*int32)(unsafe.Add(a, _consts[157])) = c
	goto I
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, g, ac, r, B, C, ad, l, p, D, E, F, G, c, H, I int32
	var h, ae, J, K, af, L, N, s, O, ag, ah, ai, aj, P, ak, al int32
	var am, an, ao, i, ap, aq, ar, as, at, Q, au, av, aw, t, ax, ay int32
	var R, az, d, j, aA, S, aB, aC, aD, aE, u, aF, e, aG, T, U int32
	var aH, aI, n, aJ, aK, v, aL, aM, aN, aO, aP, V, aQ, w, aR, f int32
	var aS, aT, q, x, aU, W, aV, o, aW, y, aX, aY, z, X, aZ, k int32
	var a0, Y, a1, a2, a3, a4, a5, a6, A, a7, Z, a8, aa, a9, ba, bb int32
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ac
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if B != 12 {
		l = r
		p = B
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	l = C
	p = ad
m:
	D = p & 255
	if D != 7 {
		goto n
	}
	d = l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(aA) {
		goto o
	}
	u = j
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3840(m, u, aF, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aH != 0 {
		n = U
		goto p
	}
	m.StepsLeft = b - 1
	Fn3627(m, T, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	n = 11252440
p:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aJ == 0 {
		f = e
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK != 10 {
		w = e
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aL == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	aO = Fn3635(m, e, n, 8, int32(uint32(aN)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = aO
j:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aY
	X = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if X&65280 == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a7 == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, a9)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return bb + 56
d:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = 1
	goto b
n:
	if D != 10 {
		c = l
		H = p
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		d = F
		goto c
	}
	c = F
	H = G
s:
	I = H & 255
	switch I + -6 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	if 2 < uint32(I) {
		goto v
	}
	if p&255 != 10 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if ak == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	al = Fn3623(m, P)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn3837(m, h, K+L, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	R = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
w:
	m.StepsLeft = b - 1
	Fn3627(m, N, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = 11252440
	goto g
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, ah, l0+ai, l1, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if af == J {
		goto x
	}
	L = 0
y:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if O == 0 {
		goto w
	}
	if O != 10 {
		t = s
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	t = ag + 8
	goto g
x:
	L = 16
	goto y
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aq != 2 {
		d = c
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
o:
	m.StepsLeft = b - 1
	S = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aC&64 != 0 {
		u = S
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + -1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
	goto h
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aS != 10 {
		q = n
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aT + 8
z:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if W&65280 == 0 {
		o = f
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aV + 1
	o = f
	goto j
i:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	f = w
	goto e
q:
	V = v + 8
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aQ == 0 {
		f = V
		goto e
	}
	w = V
	goto i
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a2&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, l, w, x, Z, h, j, y, z, A, B, c, C, D, e, aa int32
	var ab, n, ac, ad, E, ae, af, o, ag, F, ah, G, ai, aj, ak, H int32
	var al, am, an, p, ao, I, ap, J, aq, ar, as, at, K, au, av, aw int32
	var ax, q, ay, L, az, N, aA, aB, aC, aD, f, aE, aF, aG, aH, aI int32
	var O, aJ, aK, d, i, aL, aM, aN, aO, aP, aQ, r, aR, aS, P, aT int32
	var g, aU, aV, aW, k, aX, aY, Q, aZ, a0, R, a1, S, a2, a3, a4 int32
	var s, a5, a6, t, T, a7, a8, u, a9, U, ba, V, bb, bc, bd, be int32
	var bf, v, bg, W, bh, X, bi, bj, bk int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + Y
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if w != 12 {
		h = l
		j = w
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	h = x
	j = Z
m:
	y = j & 255
	if y != 7 {
		goto n
	}
	d = h
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aL) < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	aM = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aO&64 != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + -1
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aR != 10 {
		P = r
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	P = aS + 8
o:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	g = Fn5240(m, aT, P)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if g != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3615(m)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a9 == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
h:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 1
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bg == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn5094(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
i:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bk + 56
n:
	if y != 10 {
		c = h
		C = j
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = z + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if B == 7 {
		d = A
		goto c
	}
	c = A
	C = B
q:
	D = C & 255
	switch D + -6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if 2 < uint32(D) {
		goto t
	}
	if j&255 != 10 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if au == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	av = Fn3623(m, K)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ay == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	N = az + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC&6 == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 0
	goto b
r:
	m.StepsLeft = b - 1
	Fn3850(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ao == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ap + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
k:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto b
s:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ac != 10 {
		E = n
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	E = ad + 8
u:
	m.StepsLeft = b - 1
	Fn3837(m, e, 0, E, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if ag == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ah + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
l:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	H = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
d:
	m.StepsLeft = b - 1
	f = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aF != 2 {
		d = c
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aG + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	O = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto g
p:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aX != 10 {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aY == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
v:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if a0 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	S = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + a6
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if T&65280 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a7 + 1
	goto b
}
func Fn3854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, g, W, q, y, z, X, l, o, A, B, C, D, c, E, F int32
	var h, Y, Z, G, aa, ab, H, ac, ad, ae, I, af, ag, ah, ai, J int32
	var aj, ak, al, K, am, an, ao, ap, i, aq, ar, as, at, au, L, av int32
	var aw, N, ax, ay, d, j, az, O, aA, aB, aC, aD, r, aE, e, aF int32
	var p, aG, aH, s, aI, aJ, aK, aL, aM, P, aN, t, aO, f, u, aP int32
	var Q, aQ, n, aR, v, aS, aT, w, R, aU, k, aV, S, aW, aX, aY int32
	var aZ, a0, a1, x, a2, T, a3, U, a4, a5, a6 int32
	V = m.G0
	g = V - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + W
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if y != 12 {
		l = q
		o = y
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	l = z
	o = X
l:
	A = o & 255
	if A != 7 {
		goto m
	}
	d = l
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(az) {
		goto n
	}
	r = j
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, r, l0+aE, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aG == 0 {
		f = e
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH != 10 {
		t = e
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aI == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.StepsLeft = b - 1
	aL = Fn3635(m, e, p, 1, int32(uint32(aK)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	n = aL
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aT
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if R&65280 == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	S = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if a2 == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a6 + 56
c:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 1
	goto b
m:
	if A != 10 {
		c = l
		E = o
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto d
	}
	c = C
	E = D
q:
	F = E & 255
	switch F + -6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if 2 < uint32(F) {
		goto t
	}
	if o&255 != 10 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if aj == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ak = Fn3623(m, J)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if am != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3627(m, K, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao&6 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 0
	goto b
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+ag, ah, l1, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aa != 0 {
		H = G
		goto v
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = 11252440
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, h, H, ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N)+8)))
	if ax != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, N, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ar != 2 {
		d = c
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	L = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = b - 1
	O = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&64 != 0 {
		r = O
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + -1
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aD
	goto g
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if Q&65280 == 0 {
		n = f
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
	n = f
	goto i
h:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	f = t
	goto e
o:
	P = s + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aN == 0 {
		f = P
		goto e
	}
	t = P
	goto h
p:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aX&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, X, k, n, A, B, C, c, p, g, Y, D, E, Z, F int32
	var aa, ab, ac, q, ad, G, ae, H, af, ag, ah, I, ai, aj, ak, al int32
	var am, r, an, J, ao, K, ap, aq, L, ar, as, at, au, s, av, N int32
	var aw, O, ax, ay, az, aA, h, aB, aC, aD, aE, aF, P, aG, aH, d int32
	var i, aI, Q, aJ, aK, aL, aM, t, aN, e, aO, aP, u, aQ, aR, v int32
	var aS, aT, aU, aV, aW, R, aX, w, aY, l, aZ, o, a0, x, a1, a2 int32
	var y, S, a3, j, a4, T, a5, a6, a7, a8, z, a9, U, ba, V, bb int32
	var bc, bd, be, bf int32
	var bg int64
	W = m.G0
	f = W - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n != 7 {
		goto m
	}
	d = k
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(aI) {
		goto n
	}
	t = i
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3840(m, t, aN, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		l = e
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR != 10 {
		w = e
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3635(m, e, u, 2, int32(uint32(aU)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
p:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a2
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if S&65280 == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a3 + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	T = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bf + 56
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if a9 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
j:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 1
	goto b
m:
	if n != 10 {
		c = k
		p = n
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	p = C
r:
	switch p + -6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if 2 < uint32(p) {
		goto u
	}
	if n != 10 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if ar == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	as = Fn3623(m, L)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if av == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto b
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, aj, l0+ak, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if an == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ao + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if Z == D {
		goto v
	}
	F = 0
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, g, E+F, l0+aa, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ad == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ae + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
l:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	I = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
v:
	F = 16
	goto w
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	h = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aC != 2 {
		d = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	Q = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		t = Q
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + -1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aM
	goto g
e:
	bg = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bg
	o = l
	goto p
h:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	l = w
	goto e
o:
	R = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		l = R
		goto e
	}
	w = R
	goto h
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, f, X, k, n, B, C, D, c, p, g, Y, Z, aa, ab, ac int32
	var q, ad, E, ae, F, af, ag, ah, G, ai, aj, ak, al, am, r, an int32
	var H, ao, I, ap, aq, J, ar, as, at, au, s, av, K, aw, L, ax int32
	var ay, az, aA, h, aB, aC, aD, aE, aF, N, aG, aH, d, i, aI, O int32
	var aJ, aK, aL, aM, t, aN, e, aO, aP, u, aQ, aR, v, aS, aT, aU int32
	var aV, aW, P, aX, w, aY, l, aZ, o, a0, x, a1, a2, y, Q, a3 int32
	var j, a4, R, a5, a6, a7, a8, z, a9, S, ba, T, bb, bc, bd, be int32
	var bf, A, bg, U, bh, V, bi, bj, bk int32
	var bl int64
	W = m.G0
	f = W - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if n != 7 {
		goto n
	}
	d = k
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(aI) {
		goto o
	}
	t = i
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, t, l0+aN, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		l = e
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR != 10 {
		w = e
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3635(m, e, u, 2, int32(uint32(aU)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
q:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + a2
	Q = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Q&65280 == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a3 + 1
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	R = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn5094(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bg == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
j:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bk + 56
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if a9 == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	T = ba + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn5094(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
k:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 1
	goto b
n:
	if n != 10 {
		c = k
		p = n
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	p = D
s:
	switch p + -6 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	if 2 < uint32(p) {
		goto v
	}
	if n != 10 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ar == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	as = Fn3623(m, J)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if av == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn5094(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az&6 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aA)+8)) = 0
	goto b
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+aj, l0+ak, l1, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if an == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ao + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3837(m, g, l0+Z, l0+aa, l1, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ad == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ae + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	G = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	h = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if aC != 2 {
		d = c
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto d
o:
	m.StepsLeft = b - 1
	O = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aK&64 != 0 {
		t = O
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + -1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aM
	goto g
e:
	bl = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
	o = l
	goto q
h:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	l = w
	goto e
p:
	P = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		l = P
		goto e
	}
	w = P
	goto h
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3865(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, g, U, l, p, B, C, D, c, r, h, V, W, E, s, F int32
	var X, Y, Z, aa, G, ab, ac, ad, ae, af, i, ag, ah, ai, aj, ak int32
	var H, al, am, an, t, ao, ap, I, aq, d, j, ar, J, as, at, au int32
	var av, u, aw, e, ax, K, L, ay, az, n, aA, aB, v, aC, aD, aE int32
	var aF, aG, N, aH, w, aI, f, aJ, aK, q, x, aL, O, aM, o, aN int32
	var y, aO, aP, z, P, aQ, k, aR, Q, aS, aT, aU, aV, aW, aX, A int32
	var aY, R, aZ, S, a0, a1, a2 int32
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if p != 7 {
		goto m
	}
	d = l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(ar) {
		goto n
	}
	u = j
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, u, l0+aw, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = l0 + K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ay != 0 {
		n = L
		goto o
	}
	m.StepsLeft = b - 1
	Fn3627(m, K, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 11252440
o:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aA == 0 {
		f = e
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aB != 10 {
		w = e
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aC == 0 {
		goto p
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = Fn3635(m, e, n, 8, int32(uint32(aE)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = aF
j:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aP
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if P&65280 == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if aY == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn5094(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a2 + 56
d:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = 1
	goto b
m:
	if p != 10 {
		c = l
		r = p
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	r = D
r:
	switch r + -6 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	if 2 < uint32(r) {
		goto u
	}
	if p != 10 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if ab == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ac = Fn3623(m, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn3837(m, h, l0+W, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3627(m, E, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 11252440
	goto g
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+Y, l0+Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
t:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if F == 0 {
		goto v
	}
	if F != 10 {
		t = s
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X + 8
	goto g
a:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if ah != 2 {
		d = c
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	H = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	J = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if at&64 != 0 {
		u = J
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = au + -1
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	u = av
	goto h
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aJ != 10 {
		q = n
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aK + 8
w:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if O&65280 == 0 {
		o = f
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	o = f
	goto j
i:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	f = w
	goto e
p:
	N = v + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aH == 0 {
		f = N
		goto e
	}
	w = N
	goto i
q:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3873(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, g, V, l, p, A, B, C, c, r, h, W, X, D, Y, Z int32
	var E, F, s, G, aa, ab, ac, ad, H, ae, af, ag, I, ah, ai, aj int32
	var ak, i, al, am, an, ao, ap, J, aq, ar, K, as, at, au, t, av int32
	var aw, L, ax, d, j, ay, N, az, aA, aB, aC, u, aD, e, aE, O int32
	var P, aF, aG, n, aH, aI, v, aJ, aK, aL, aM, aN, Q, aO, w, aP int32
	var f, aQ, aR, q, x, aS, R, aT, o, aU, y, aV, aW, z, S, aX int32
	var k, aY, T, aZ, a0, a1, a2, a3, a4 int32
	U = m.G0
	g = U - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + V
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if p != 7 {
		goto l
	}
	d = l
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(ay) {
		goto m
	}
	u = j
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3845(m, u, l0+aD, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = l0 + O
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aF != 0 {
		n = P
		goto n
	}
	m.StepsLeft = b - 1
	Fn3627(m, O, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = 11252440
n:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aH == 0 {
		f = e
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI != 10 {
		w = e
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aJ == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	aM = Fn3635(m, e, n, 8, int32(uint32(aL)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = aM
j:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aW
	S = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if S&65280 == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
k:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a4 + 56
c:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a3)+8)) = 1
	goto b
l:
	if p != 10 {
		c = l
		r = p
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto d
	}
	c = B
	r = C
q:
	switch r + -6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	if 2 < uint32(r) {
		goto t
	}
	if p != 10 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ae == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn3623(m, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I)+8)))
	if ah != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn3627(m, I, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
u:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn3837(m, h, E, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
v:
	m.StepsLeft = b - 1
	Fn3627(m, F, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = 11252440
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3838(m, c, l0+ab, l0+ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if Y != 0 {
		E = D
		goto w
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = 11252440
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if G == 0 {
		goto v
	}
	if G != 10 {
		t = s
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa + 8
	goto g
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn3839(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if as != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, K, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	i = Fn5200(m)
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
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	m.StepsLeft = b - 1
	Fn3607(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	J = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn5253(m, i)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	N = Fn5221(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aA&64 != 0 {
		u = N
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aB + -1
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aC
	goto h
e:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aQ != 10 {
		q = n
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aR + 8
x:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if R&65280 == 0 {
		o = f
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	o = f
	goto j
i:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	f = w
	goto e
o:
	Q = v + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aO == 0 {
		f = Q
		goto e
	}
	w = Q
	goto i
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a0&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3888(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, f, c, e, P, ao, ap, p, aq, q, ar, as, i, at, u, au int32
	var av, d, v, aw, ax, ay, az, j, Q, aA, aB, R, S, aC, w, x int32
	var aD, T, U, y, V, r, s, aE, W, aF, aG, X, z, Y, A, B int32
	var Z, aH, aI, aJ, aa, aK, aL, aM, aN, aO, C, aP, aQ, D, ab, aR int32
	var E, aS, ac, aT, aU, F, ad, G, aV, aW, aX, g, aY, aZ, H, a0 int32
	var a1, a2, a3, a4, ae, a5, I, a6, h, J, a7, af, a8, n, a9, K int32
	var ba, bb, L, ag, bc, k, bd, be, bf, bg, bh, bi, bj, bk, N, bl int32
	var o, ah, ai, aj, bm, O, ak, bn, t, bo, al, bp, l, bq, am, br int32
	var bs, bt, bu int32
	var bv int64
	_, _ = ay, aM
	an = m.G0
	f = an - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = ao + ap
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != aq {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q < 16 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	F = ar
	ad = q
o:
	G = e + ad
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aV == 0 {
		k = e
		goto c
	}
	if F == 0 {
		g = G
		goto g
	}
	m.StepsLeft = b - 1
	aW = Fn3876(m, F, G, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	N = aW
p:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto b
	}
	if N == 0 {
		goto b
	}
	o = N
q:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ah&65280 == 0 {
		t = o
		goto h
	}
	if ah&255 != 10 {
		O = o
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = ai + 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if bm == 0 {
		t = aj
		goto h
	}
	O = aj
r:
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn + 1
	t = O
h:
	bv = *(*int64)(unsafe.Add(a, uint32(t)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = l0 + bo
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(al))) = bv
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	am = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
d:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bu + 56
c:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	m.StepsLeft = b - 1
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, be, c, bf+bg)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	N = bj
	goto p
g:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aY == 0 {
		h = g
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aZ != 10 {
		I = g
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a0 == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	a3 = Fn3635(m, g, c, 1, int32(uint32(a2)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = a3
j:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a9 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bb
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ag&65280 == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bc + 1
	goto b
n:
	if -1 < q {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(at) < 1073741824 {
		d = e
		v = P
		goto v
	}
	m.StepsLeft = b - 1
	u = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if u == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = av
v:
	aw = *(*int32)(unsafe.Add(a, uint32(v)+200))
	if aw != 0 {
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if ax&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ay = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(Q) < 2 {
		w = j
		goto y
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aA&64 != 0 {
		R = j
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + -1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = aB
z:
	m.StepsLeft = b - 1
	S = Fn5221(m, R)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	w = S
y:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(x+(aD|T)<<2)))
	if U == -1 {
		goto l
	}
	y = x + U
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == i {
		A = y
		goto m
	}
	r = y
	s = V
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aE != T {
		goto f
	}
	if s == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W != aF {
		goto f
	}
	m.StepsLeft = b - 1
	aG = Fn7207(m, s+16, i+16, W)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		A = r
		goto m
	}
f:
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if X == -1 {
		goto l
	}
	z = x + X
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != i {
		r = z
		s = Y
		goto A
	}
	A = z
m:
	B = A
B:
	if B != 0 {
		g = B
		goto g
	}
x:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)+200))
	if aH != 0 {
		k = d
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aI&128 == 0 {
		k = d
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aJ == 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
C:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aM = Fn5228(m, aL, i, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aQ
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if ab&65280 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
	goto b
w:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	o = 11252440
	goto q
u:
	if q&4 == 0 {
		k = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aS&33554431 != 0 {
		goto D
	}
	ac = 0
E:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ac
	ad = aT
	goto o
a:
	m.StepsLeft = b
	return 0
l:
	B = 0
	goto B
D:
	ac = E
	goto E
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if af&65280 == 0 {
		n = h
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a8 + 1
	n = h
	goto j
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	h = I
	goto e
t:
	ae = H + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a5 == 0 {
		h = ae
		goto e
	}
	I = ae
	goto i
s:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bs&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, f, ao, c, e, P, ap, aq, o, ar, p, as, at, h, au, u int32
	var av, aw, d, v, ax, ay, az, aA, i, Q, aB, aC, R, S, aD, w int32
	var x, aE, T, U, y, V, q, r, aF, W, aG, aH, X, z, Y, A int32
	var B, Z, aI, aJ, aK, aL, aM, aN, C, aO, aP, D, aa, aQ, E, aR int32
	var ab, aS, aT, F, ac, G, aU, aV, aW, g, aX, aY, H, aZ, a0, a1 int32
	var a2, a3, ad, a4, I, a5, l, a6, s, a7, J, a8, a9, K, ae, ba int32
	var j, bb, bc, bd, be, bf, bg, bh, bi, L, bj, n, af, ag, ah, bk int32
	var N, ai, bl, t, bm, aj, bn, bo, O, bp, ak, bq, al, br, bs, k int32
	var bt, am, bu, bv, bw, bx int32
	var by, bz int64
	_, _ = az, aL
	an = m.G0
	f = an - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + ao
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != ar {
		j = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p < 16 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = as
	ac = p
o:
	G = e + ac
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aU == 0 {
		j = e
		goto c
	}
	if F == 0 {
		g = G
		goto h
	}
	m.StepsLeft = b - 1
	aV = Fn3876(m, F, G, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	L = aV
p:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bj == 0 {
		goto e
	}
	if L == 0 {
		goto e
	}
	n = L
q:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if af&65280 == 0 {
		t = n
		goto i
	}
	if af&255 != 10 {
		N = n
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = ag + 8
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if bk == 0 {
		t = ah
		goto i
	}
	N = ah
r:
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
	t = N
i:
	bz = *(*int64)(unsafe.Add(a, uint32(t)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(aj))) = bz
e:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bp == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	if al != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn5094(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	am = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5094(m, k)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
d:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bx + 56
c:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+24))
	m.StepsLeft = b - 1
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bc, c, bd+be)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = bh
	goto p
h:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aX == 0 {
		l = g
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aY != 10 {
		I = g
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if aZ == 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	m.StepsLeft = b - 1
	a2 = Fn3635(m, g, c, 2, int32(uint32(a1)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	s = a2
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a7 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + a9
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if ae&65280 == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ba + 1
	goto b
n:
	if -1 < p {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(au) < 1073741824 {
		d = e
		v = P
		goto w
	}
	m.StepsLeft = b - 1
	u = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if u == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = aw
w:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+200))
	if ax != 0 {
		goto k
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if ay&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	az = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(Q) < 2 {
		w = i
		goto z
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&64 != 0 {
		R = i
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + -1
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = aC
A:
	m.StepsLeft = b - 1
	S = Fn5221(m, R)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	w = S
z:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(x+(aE|T)<<2)))
	if U == -1 {
		goto l
	}
	y = x + U
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == h {
		A = y
		goto m
	}
	q = y
	r = V
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aF != T {
		goto g
	}
	if r == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if W != aG {
		goto g
	}
	m.StepsLeft = b - 1
	aH = Fn7207(m, r+16, h+16, W)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		A = q
		goto m
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X == -1 {
		goto l
	}
	z = x + X
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != h {
		q = z
		r = Y
		goto B
	}
	A = z
m:
	B = A
C:
	if B != 0 {
		g = B
		goto h
	}
y:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+200))
	if aI != 0 {
		j = d
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aJ&128 == 0 {
		j = d
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aL = Fn5228(m, aK, h, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aP
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if aa&65280 == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	goto b
x:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aT == 0 {
		goto e
	}
	n = 11252440
	goto q
v:
	if p&4 == 0 {
		j = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aR&33554431 != 0 {
		goto D
	}
	ab = 0
E:
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ab
	ac = aS
	goto o
a:
	m.StepsLeft = b
	return 0
l:
	B = 0
	goto C
D:
	ab = E
	goto E
f:
	by = *(*int64)(unsafe.Add(a, uint32(c)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(l))) = by
	s = l
	goto u
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	l = I
	goto f
t:
	ad = H + 8
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a4 == 0 {
		l = ad
		goto f
	}
	I = ad
	goto j
s:
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bv&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, f, c, aq, p, ar, P, as, Q, e, R, at, au, q, av, r int32
	var aw, ax, j, ay, v, az, aA, d, w, aB, aC, aD, aE, k, S, aF int32
	var aG, T, U, aH, x, y, aI, V, W, z, X, s, t, aJ, Y, aK int32
	var aL, Z, A, aa, B, C, ab, aM, aN, aO, ac, aP, aQ, aR, aS, aT int32
	var D, aU, aV, E, ad, aW, F, aX, ae, aY, aZ, a0, G, af, H, a1 int32
	var a2, a3, g, a4, a5, I, a6, a7, a8, a9, ba, ag, bb, J, bc, h int32
	var K, bd, ah, be, o, bf, L, bg, bh, N, ai, bi, l, bj, bk, bl int32
	var bm, bn, bo, bp, bq, i, br, aj, ak, al, bs, O, am, bt, u, bu int32
	var an, bv, n, bw, ao, bx, by, bz, bA int32
	var bB int64
	_, _ = aD, aR
	ap = m.G0
	f = ap - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch ar + -8 {
	case 0:
		Q = p
		goto g
	default:
	case 2:
		goto q
	}
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, p, aZ, l1, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
s:
	i = 11252440
h:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if br == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aj&65280 == 0 {
		u = i
		goto i
	}
	if aj&255 != 10 {
		O = i
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = ak + 8
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+17)))
	if bs == 0 {
		u = al
		goto i
	}
	O = al
t:
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
	u = O
i:
	bB = *(*int64)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = l0 + bu
	bv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(an))) = bB
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5094(m, n)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
d:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bA + 56
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	m.StepsLeft = b - 1
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bk, c, bl+bm)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	i = bp
	goto h
j:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a4 == 0 {
		h = g
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a5 != 10 {
		J = g
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if a6 == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.StepsLeft = b - 1
	a9 = Fn3635(m, g, c, 1, int32(uint32(a8)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	o = a9
l:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bf == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + bh
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if ai&65280 == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
	goto b
m:
	H = e + af
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a1 == 0 {
		l = e
		goto c
	}
	if G == 0 {
		g = H
		goto j
	}
	m.StepsLeft = b - 1
	a2 = Fn3876(m, G, H, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	i = a2
	goto h
g:
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = at + au
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if R != av {
		l = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r < 16 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	G = aw
	af = r
	goto m
q:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if as != 8 {
		goto r
	}
	Q = P + 8
	goto g
w:
	if -1 < r {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ay) < 1073741824 {
		d = e
		w = R
		goto y
	}
	m.StepsLeft = b - 1
	v = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if v == 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = aA
y:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+200))
	if aB != 0 {
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aC&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aD = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k == 0 {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(S) < 2 {
		x = k
		goto A
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aF&64 != 0 {
		T = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + -1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = aG
B:
	m.StepsLeft = b - 1
	U = Fn5221(m, T)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	x = U
A:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(y+(aI|V)<<2)))
	if W == -1 {
		goto o
	}
	z = y + W
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X == j {
		B = z
		goto p
	}
	s = z
	t = X
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aJ != V {
		goto f
	}
	if t == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Y != aK {
		goto f
	}
	m.StepsLeft = b - 1
	aL = Fn7207(m, t+16, j+16, Y)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		B = s
		goto p
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == -1 {
		goto o
	}
	A = y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa != j {
		s = A
		t = aa
		goto C
	}
	B = A
p:
	C = B
D:
	if C != 0 {
		g = C
		goto j
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)+200))
	if aM != 0 {
		l = d
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if aN&128 == 0 {
		l = d
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aO == 0 {
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP + 1
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aR = Fn5228(m, aQ, j, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aT == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aV
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ad&65280 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aW + 1
	goto b
x:
	if r&4 == 0 {
		l = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aX&33554431 != 0 {
		goto F
	}
	ae = 0
G:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ae
	af = aY
	goto m
a:
	m.StepsLeft = b
	return 0
o:
	C = 0
	goto D
F:
	ae = F
	goto G
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if ah&65280 == 0 {
		o = h
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = be + 1
	o = h
	goto l
k:
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bc
	h = J
	goto e
v:
	ag = I + 8
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if bb == 0 {
		h = ag
		goto e
	}
	J = ag
	goto k
u:
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if by&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, n)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3901(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, f, aq, ar, o, as, P, at, Q, c, e, R, au, av, p, aw int32
	var q, ax, ay, i, az, v, aA, aB, d, w, aC, aD, aE, aF, j, S int32
	var aG, aH, T, U, aI, x, y, aJ, V, W, z, X, r, s, aK, Y int32
	var aL, aM, Z, A, aa, B, C, ab, aN, aO, aP, aQ, aR, aS, D, aT int32
	var aU, E, ac, aV, F, aW, ad, aX, aY, aZ, G, ae, H, a0, a1, a2 int32
	var g, a3, a4, I, a5, a6, a7, a8, a9, af, ba, J, bb, n, bc, t int32
	var bd, K, be, bf, L, ag, bg, k, bh, bi, bj, bk, bl, bm, bn, bo int32
	var h, bp, ah, ai, aj, bq, N, ak, br, u, bs, al, bt, bu, O, bv int32
	var am, bw, an, bx, by, l, bz, ao, bA, bB, bC, bD int32
	var bE, bF int64
	_, _ = aE, aQ
	ap = m.G0
	f = ap - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	switch as + -8 {
	case 0:
		Q = o
		goto g
	default:
	case 2:
		goto q
	}
r:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, o, aY, l1, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
s:
	h = 11252440
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bp == 0 {
		goto i
	}
	if h == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ah&65280 == 0 {
		u = h
		goto j
	}
	if ah&255 != 10 {
		N = h
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = ai + 8
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if bq == 0 {
		u = aj
		goto j
	}
	N = aj
t:
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = br + 1
	u = N
j:
	bF = *(*int64)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = l0 + bs
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(al))) = bF
i:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bv == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn5094(m, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5094(m, l)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bD + 56
c:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+24))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bi, c, bj+bk)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	h = bn
	goto h
k:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if a3 == 0 {
		n = g
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a4 != 10 {
		J = g
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if a5 == 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	a8 = Fn3635(m, g, c, 2, int32(uint32(a7)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	t = a8
w:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bf
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ag&65280 == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bg + 1
	goto b
m:
	H = e + ae
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a0 == 0 {
		k = e
		goto c
	}
	if G == 0 {
		g = H
		goto k
	}
	m.StepsLeft = b - 1
	a1 = Fn3876(m, G, H, c, f+12, l0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
	goto h
g:
	c = l0 + aq
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = au + av
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if R != aw {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q < 16 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	G = ax
	ae = q
	goto m
q:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if at != 8 {
		goto r
	}
	Q = P + 8
	goto g
x:
	if -1 < q {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(az) < 1073741824 {
		d = e
		w = R
		goto z
	}
	m.StepsLeft = b - 1
	v = Fn118(m, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if v == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = v
	w = aB
z:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+200))
	if aC != 0 {
		goto n
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if aD&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aE = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(S) < 2 {
		x = j
		goto B
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aG&64 != 0 {
		T = j
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + -1
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	T = aH
C:
	m.StepsLeft = b - 1
	U = Fn5221(m, T)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	x = U
B:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(y+(aJ|V)<<2)))
	if W == -1 {
		goto o
	}
	z = y + W
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X == i {
		B = z
		goto p
	}
	r = z
	s = X
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aK != V {
		goto f
	}
	if s == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Y != aL {
		goto f
	}
	m.StepsLeft = b - 1
	aM = Fn7207(m, s+16, i+16, Y)
	a = m.M
	b = m.StepsLeft
	if aM == 0 {
		B = r
		goto p
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Z == -1 {
		goto o
	}
	A = y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa != i {
		r = A
		s = aa
		goto D
	}
	B = A
p:
	C = B
E:
	if C != 0 {
		g = C
		goto k
	}
A:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+200))
	if aN != 0 {
		k = d
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	if aO&128 == 0 {
		k = d
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aQ = Fn5228(m, aP, i, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + aU
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if ac&65280 == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aV + 1
	goto b
y:
	if q&4 == 0 {
		k = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if aW&33554431 != 0 {
		goto F
	}
	ad = 0
G:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ad
	ae = aX
	goto m
a:
	m.StepsLeft = b
	return 0
o:
	C = 0
	goto E
F:
	ad = F
	goto G
e:
	bE = *(*int64)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(n))) = bE
	t = n
	goto w
l:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bb
	n = J
	goto e
v:
	af = I + 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I)+17)))
	if ba == 0 {
		n = af
		goto e
	}
	J = af
	goto l
u:
	bB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bB&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, l)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, af, c, ag, ah, ai, G, aj, H, d, ak, f, al, e, t, i int32
	var am, I, J, an, u, ao, ap, aq, ar, as, v, at, w, au, K, av int32
	var aw, ax, ay, j, L, az, aA, N, O, aB, x, n, y, aC, P, Q int32
	var z, R, o, p, aD, S, aE, aF, T, A, U, B, C, V, aG, aH int32
	var D, aI, aJ, aK, k, aL, aM, q, aN, aO, aP, aQ, aR, W, aS, aT int32
	var l, X, aU, r, aV, aW, aX, aY, aZ, a0, a1, a2, Y, a3, a4, h int32
	var a5, E, a6, a7, F, Z, a8, g, a9, aa, ba, ab, bb, ac, bc, ad int32
	var ae, bd int32
	var be int64
	s = 0
	af = m.G0
	c = af - 32
	m.G0 = c
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ai + -8 {
	case 0:
		H = l0
		goto i
	default:
	case 2:
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn3875(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	l = s
g:
	X = 11252440
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aU + -12 {
	case 0:
		goto s
	default:
	case 3:
		h = X
		goto f
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn5351(m, Y, 8409668, Y)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = X
f:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a5 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = l4 + a7
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if Z&65280 == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	l = e
	goto g
i:
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ag + ah&-2
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak != al {
		goto u
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if t < 16 {
		goto v
	}
	i = d + t
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if am == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if e == 0 {
		l = s
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&7296 == 0 {
		goto b
	}
	if I&128 != 0 {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, _consts[161]))
	if J != 0 {
		u = J
		goto x
	}
	m.StepsLeft = b - 1
	an = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	u = an
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ao != u {
		goto y
	}
	v = 1
k:
	if v != 0 {
		goto b
	}
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if at != 8 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if K&65280 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if aj != 8 {
		goto r
	}
	H = G + 8
	goto i
d:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	m.StepsLeft = b - 1
	D = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, V, 1, f)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if D != 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	m.StepsLeft = b - 1
	k = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, V, 1, f, c+16)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if k != c+16 {
		goto B
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aM != 10 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if aN != 1 {
		goto e
	}
	be = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(k))) = be
	m.StepsLeft = b - 1
	Fn5410(m, q)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = aS
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
v:
	if 0 < t {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(L) < 2 {
		x = j
		goto C
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if az&64 != 0 {
		N = j
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L + -1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	N = aA
D:
	m.StepsLeft = b - 1
	O = Fn5221(m, N)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	x = O
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y+(aC|P)<<2)))
	if Q == -1 {
		goto l
	}
	z = y + Q
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if R == n {
		B = z
		goto m
	}
	o = z
	p = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != P {
		goto h
	}
	if p == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != aE {
		goto h
	}
	m.StepsLeft = b - 1
	aF = Fn7207(m, p+16, n+16, S)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		B = o
		goto m
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if T == -1 {
		goto l
	}
	A = y + T
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U != n {
		o = A
		p = U
		goto E
	}
	B = A
m:
	C = B
F:
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	goto b
y:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if ap&8 == 0 {
		v = 0
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	m.StepsLeft = b - 1
	as = Fn3122(m, ar, u)
	a = m.M
	b = m.StepsLeft
	v = as
	goto k
z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aw&128 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3586(m, e)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
G:
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		goto H
	}
a:
	m.StepsLeft = b
	return
l:
	C = 0
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	goto e
A:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aR != 15 {
		W = D
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto e
B:
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aQ == 0 {
		W = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto e
s:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aV&1 == 0 {
		goto o
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aW == 10 {
		goto o
	}
	m.StepsLeft = b - 1
	aX = Fn3948(m, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	h = aX
	goto f
o:
	if l == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if aZ&33554431 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	a0 = Fn3981(m, l, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	h = a0
	goto f
p:
	m.StepsLeft = b - 1
	Fn3949(m, r, l2, c+12)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = r
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ab != 26 {
		ad = g
		ae = ab
		goto I
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if bb&2 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ac
	ae = bc
I:
	if ae&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, ad)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4029(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, S, e, j, T, U, V, W, s, X, Y, Z, g, aa, ab int32
	var ac, ad, i, ae, t, u, v, af, d, k, l, ag, w, ah, ai, n int32
	var aj, x, ak, y, z, al, h, am, an, ao, A, ap, aq, ar, as, at int32
	var o, f, au, B, av, aw, ax, ay, p, az, aA, aB, aC, C, aD, aE int32
	var aF, aG, aH, aI, q, aJ, aK, aL, aM, D, aN, aO, E, aP, aQ, aR int32
	var aS, F, aT, aU, G, aV, H, aW, I, aX, aY, J, aZ, a0, r, a1 int32
	var K, a2, L, N, a3, a4, a5 int32
	var a6, a7, O, P, Q float64
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + S
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch j + -4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if u != 10 {
		d = e
		k = u
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	d = v + 8
	k = af
m:
	if j != k&255 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if w&65280 == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aj == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ak + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y == 0 {
		N = n
		goto f
	}
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a5 + 28
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn5094(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto c
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if a1 == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	L = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto c
	}
	N = r
	goto f
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z != 6 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aa&64 != 0 {
		i = g
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
	i = g
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ae&64 != 0 {
		goto q
	}
	t = 262
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	goto b
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if X != 5 {
		goto s
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(e)))
	O = a6
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto b
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T != 4 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	s = U
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	goto b
u:
	m.StepsLeft = b - 1
	V = Fn5109(m, e, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		s = V
		goto v
	}
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	a7 = Fn5122(m, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	O = a7
	goto t
p:
	m.StepsLeft = b - 1
	ac = Fn5123(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = ac
	goto g
q:
	t = 6
	goto r
n:
	if j != 7 {
		goto w
	}
	z = k & 255
	switch z + -5 {
	case 0:
		goto x
	case 1, 2:
		goto d
	case 3:
		goto y
	default:
	}
	if z == 1 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
		goto b
	}
d:
	m.StepsLeft = b - 1
	H = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	m.StepsLeft = b - 1
	I = Fn5239(m, H, 0, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if aY == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ + 1
	goto b
w:
	aE = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	aF = Fn3221(m, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aH + -1 {
	case 0:
		goto b
	default:
	case 4:
		goto z
	case 6:
		goto A
	}
h:
	m.StepsLeft = b - 1
	E = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+24)) = E
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	m.StepsLeft = b - 1
	F = Fn5228(m, E, aS, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if aU == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
	goto b
y:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(h)+16))
	an = *(*int32)(unsafe.Add(a, _consts[163]))
	if am == an {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ao != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if ap != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if aq != 86 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ar&-1073741824 == 1073741824 {
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn3114(m, h)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	goto b
x:
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(P, P) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5112(m, 7)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
e:
	o = 1
	m.StepsLeft = b - 1
	f = Fn3173(m, d, o)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f == 0 {
		goto B
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if aw != 0 {
		p = o
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ax != 10147600 {
		p = o
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	p = int32(uint32(ay&32) >> 5)
i:
	m.StepsLeft = b - 1
	az = Fn5284(m, f, p)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aB&64 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5253(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	goto b
z:
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_eq(Q, Q) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5112(m, 8)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto h
A:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	q = Fn5283(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aK&64 == 0 {
		D = q
		goto C
	}
	m.StepsLeft = b - 1
	aL = Fn5221(m, q)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	D = aL
C:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = D
	goto b
}
func Fn4041(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, j, Z, k, aa, ab, e, f, s, ac, t, ad, u, v, ae, w int32
	var af, ag, x, ah, ai, y, aj, ak, z, h, al, A, B, o, am, C int32
	var an, D, ao, ap, E, F, aq, ar, as, l, at, au, c, av, n, aw int32
	var ax, ay, az, d, G, aA, H, aB, I, aC, aD, J, K, aE, L, aF int32
	var N, aG, aH, O, P, i, aI, Q, R, p, aJ, S, aK, aL, aM, T int32
	var aN, aO, U, aP, aQ, aR, V, q, aS, aT, r, aU, W, aV, X, aW int32
	var aX, aY, aZ, g int32
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aa != 6 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ab != 6 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s != 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad&64 != 0 {
		goto l
	}
	u = 262
m:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	g = l1
b:
	m.StepsLeft = b
	return g + 28
f:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	g = l1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if F == 6 {
		goto n
	}
	if F != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	ar = Fn5123(m, k)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
g:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av != 6 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aw&64 != 0 {
		d = n
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
	d = n
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + aA
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aB&64 != 0 {
		goto r
	}
	I = 262
s:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = I
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	J = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		q = c
		goto d
	}
c:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aU == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
i:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aY
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af&64 != 0 {
		x = 6
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
	x = 262
u:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ah&64 != 0 {
		g = l1
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		g = l1
		goto b
	}
	goto f
l:
	u = 6
	goto m
t:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = v + s
	m.StepsLeft = b - 1
	h = Fn5415(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	B = h + 16
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == A {
		goto v
	}
	base.MemoryCopy(m, B, f+16, o)
v:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = am + 1
	if C == 0 {
		goto w
	}
	base.MemoryCopy(m, B+o, e+16, C)
w:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aj&ak&512 | 22
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + an
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 262
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ao&64 != 0 {
		g = l1
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	E = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E == 0 {
		goto f
	}
	g = l1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if at&64 != 0 {
		c = l
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
	c = l
	goto g
p:
	m.StepsLeft = b - 1
	ay = Fn5123(m, j)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = ay
	goto h
d:
	m.StepsLeft = b - 1
	Fn5416(m, q)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
q:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != 0 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + aE
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aF&64 != 0 {
		goto y
	}
	N = 262
z:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = N
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aG&64 != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	O = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		q = d
		goto d
	}
	goto c
r:
	I = 6
	goto s
x:
	P = K + G
	m.StepsLeft = b - 1
	i = Fn5415(m, P&-8+24)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	R = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == Q {
		goto A
	}
	base.MemoryCopy(m, R, c+16, p)
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = aJ + 1
	if S == 0 {
		goto B
	}
	base.MemoryCopy(m, R+p, d+16, S)
B:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	T = l0 + aM
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aL&aK&512 | 22
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&64 != 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
j:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aQ&64 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	V = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto c
	}
	q = d
	goto d
y:
	N = 6
	goto z
}
func Fn4108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, h, ac, o, v, ad, F, ae, e, G, H, af, p, ag, ah, ai int32
	var w, aj, I, ak, J, al, am, j, an, K, ao, ap, x, aq, L, ar int32
	var c, as, f, at, i, y, z, au, s, N, t, av, A, B, O, u int32
	var n, aw, P, Q, ax, R, k, ay, az, aA, aB, q, C, aC, aD, aE int32
	var aF, aG, S, aH, aI, aJ, aK, r, aL, aM, aN, aO, aP, aQ, l, aR int32
	var aS, aT, aU, aV, aW, T, aX, U, aY, aZ, g, V, a0, a1, a2, a3 int32
	var a4, D, a5, W, a6, X, a7, a8, a9, Y int32
	var ba, bb int64
	var d, Z, E, aa float64
	_, _ = aN, a2
	ab = m.G0
	h = ab - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ac
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ad&1 == 0 {
		goto k
	}
	if v&255 != 12 {
		e = o
		G = v
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	e = F
	G = ae
l:
	if G&255 != 10 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aj == 0 {
		c = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ak + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		c = e
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = e
c:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + as
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch at + -1 {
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
	case 9:
		goto w
	}
	m.StepsLeft = b - 1
	Fn4125(m, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aW == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if a5 == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn5094(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = a9 + 28
x:
	m.G0 = h + 32
	m.StepsLeft = b
	return Y
k:
	if v&255 != 10 {
		c = o
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	K = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto y
	}
	bb = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bb
	m.StepsLeft = b - 1
	Fn5410(m, j)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = h + 16
	goto c
m:
	m.StepsLeft = b - 1
	p = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		*(*int64)(unsafe.Add(a, uint32(p))) = 111669149698
		ba = *(*int64)(unsafe.Add(a, uint32(e)))
		ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(p)+16)) = ah
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = ba
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		goto n
	}
a:
	m.StepsLeft = b
	return 0
y:
	x = j + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if aq == 0 {
		c = x
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
	c = x
	goto c
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+a0)))
	m.StepsLeft = b - 1
	a2 = Fn5242(m, a1, V, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	V = g
	goto h
v:
	m.StepsLeft = b - 1
	Fn3616(m, f)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	g = aU
	goto b
r:
	g = 1
	goto b
q:
	g = 0
	goto b
t:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = 0
i:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		g = l
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		g = l
		goto b
	}
	if base.F64_eq(d, base.F64_convert_i32_s(l)) != 0 {
		g = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	g = l
	goto b
e:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	m.StepsLeft = b - 1
	aN = Fn5226(m, aM, r, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
p:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 == 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
A:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	aF = *(*int32)(unsafe.Add(a, _consts[51]))
	if aF == 0 {
		goto B
	}
	if C&65280 == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	S = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = aJ
	goto x
w:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aA + 8
	goto o
s:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	g = az
	goto b
u:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < y {
		r = i
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 47 < y {
		goto C
	}
	if y != 45 {
		r = i
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((au+-58)&255) < 246 {
		r = i
		goto e
	}
C:
	s = i + 16
	N = h + 12
	t = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	A = base.B2i32(av == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(s+A))))
	if uint32(z) < 2 {
		goto D
	}
	if B == 48 {
		k = t
		goto d
	}
D:
	O = z - A
	if 10 < O {
		k = t
		goto d
	}
	if B < 51 {
		goto E
	}
	if O == 10 {
		k = t
		goto d
	}
E:
	u = A + 1
	n = B + -48
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	if z != u {
		goto G
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw != 45 {
		goto H
	}
	P = 0
	if n+-1 < P {
		k = P
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - n
I:
	k = 1
d:
	if k == 0 {
		r = i
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = ay
	goto h
G:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	R = (ax + -48) & 255
	if 9 < uint32(R) {
		k = t
		goto d
	}
	u = u + 1
	n = n*10 + R
	goto F
H:
	Q = 0
	if n < Q {
		k = Q
		goto d
	}
	goto I
B:
	aK = *(*int32)(unsafe.Add(a, _consts[139]))
	r = aK
	goto e
z:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto J
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto K
	}
J:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Z = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Z)), d)
	if base.F64_lt(E, float64(0)) != 0 {
		goto L
	}
	aa = E
M:
	l = base.I32_trunc_sat_f64_u(aa)
	goto i
K:
	l = base.I32_trunc_sat_f64_s(d)
	goto i
L:
	aa = base.F64_add(base.F64_ceil(E), Z)
	goto M
}
func Fn4112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, h, Z, p, v, aa, E, ab, e, F, G, ac, q, ad, ae, af int32
	var w, ag, H, ah, I, ai, aj, j, ak, J, al, am, x, an, K, ao int32
	var c, ap, f, aq, i, y, z, ar, s, L, t, as, A, B, N, u int32
	var n, at, O, P, au, Q, k, av, aw, ax, ay, r, C, az, aA, aB int32
	var aC, aD, R, aE, aF, aG, aH, aI, aJ, l, aK, aL, aM, aN, aO, aP int32
	var o, aQ, aR, aS, aT, aU, aV, S, aW, T, aX, aY, g, U, aZ, a0 int32
	var a1, a2, a3, V int32
	var a4, a5 int64
	var d, W, D, X float64
	_, _ = aS, a1
	Y = m.G0
	h = Y - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + Z
	v = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aa&1 == 0 {
		goto j
	}
	if v&255 != 12 {
		e = p
		F = v
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	e = E
	F = ab
k:
	if F&255 != 10 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
m:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if ag == 0 {
		c = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ah + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		c = e
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = e
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ap
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aq {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	default:
	case 9:
		goto v
	case 10:
		goto w
	}
	m.StepsLeft = b - 1
	Fn4125(m, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aV == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = a3 + 28
x:
	m.G0 = h + 32
	m.StepsLeft = b
	return V
j:
	if v&255 != 10 {
		c = p
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	J = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto y
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a5
	m.StepsLeft = b - 1
	Fn5410(m, j)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = h + 16
	goto c
l:
	m.StepsLeft = b - 1
	q = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		*(*int64)(unsafe.Add(a, uint32(q))) = 111669149698
		a4 = *(*int64)(unsafe.Add(a, uint32(e)))
		ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(q)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(q)+16)) = ae
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = a4
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(e))) = q
		goto m
	}
a:
	m.StepsLeft = b
	return 0
y:
	x = j + 8
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if an == 0 {
		c = x
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
	c = x
	goto c
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	m.StepsLeft = b - 1
	a1 = Fn5242(m, a0, U, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	U = g
	goto g
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	m.StepsLeft = b - 1
	aS = Fn5226(m, aR, o, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto f
o:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[139]))
	o = aP
	goto d
v:
	m.StepsLeft = b - 1
	Fn3616(m, f)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	g = aN
	goto b
r:
	g = 1
	goto b
q:
	g = 0
	goto b
t:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = 0
h:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		g = l
		goto b
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		g = l
		goto b
	}
	if base.F64_eq(d, base.F64_convert_i32_s(l)) != 0 {
		g = l
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	g = l
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
A:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
	if aC == 0 {
		goto B
	}
	if C&65280 == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	R = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = aG
	goto x
w:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ax + 8
	goto n
s:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	g = aw
	goto b
u:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < y {
		o = i
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 47 < y {
		goto C
	}
	if y != 45 {
		o = i
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((ar+-58)&255) < 246 {
		o = i
		goto d
	}
C:
	s = i + 16
	L = h + 12
	t = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	A = base.B2i32(as == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(s+A))))
	if uint32(z) < 2 {
		goto D
	}
	if B == 48 {
		k = t
		goto e
	}
D:
	N = z - A
	if 10 < N {
		k = t
		goto e
	}
	if B < 51 {
		goto E
	}
	if N == 10 {
		k = t
		goto e
	}
E:
	u = A + 1
	n = B + -48
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = n
	if z != u {
		goto G
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if at != 45 {
		goto H
	}
	O = 0
	if n+-1 < O {
		k = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - n
I:
	k = 1
e:
	if k == 0 {
		o = i
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = av
	goto g
G:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s+u))))
	Q = (au + -48) & 255
	if 9 < uint32(Q) {
		k = t
		goto e
	}
	u = u + 1
	n = n*10 + Q
	goto F
H:
	P = 0
	if n < P {
		k = P
		goto e
	}
	goto I
B:
	aH = *(*int32)(unsafe.Add(a, _consts[139]))
	o = aH
	goto d
z:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto J
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto K
	}
J:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	W = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), W)), d)
	if base.F64_lt(D, float64(0)) != 0 {
		goto L
	}
	X = D
M:
	l = base.I32_trunc_sat_f64_u(X)
	goto h
K:
	l = base.I32_trunc_sat_f64_s(d)
	goto h
L:
	X = base.F64_add(base.F64_ceil(D), W)
	goto M
}
func Fn4126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, c, I, J, K, L, N, O, P, Q, R, S, T, g, U int32
	var V, W, X, h, i, Y, Z, j, p, aa, ab, ac, ad, ae, af, q int32
	var ag, ah, ai, r, aj, ak, al, s, t, am, k, an, l, ao, ap, d int32
	var u, v, aq, ar, as, at, w, au, x, av, aw, y, ax, f, ay, z int32
	var e, az, aA, A, B, aB, aC, aD, aE, aF, C, n, aG, aH, aI, aJ int32
	var aK, aL, aM, o, aN, D, E, aO, aP, aQ, F int32
	_ = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn4127(m, G, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[51]))
	if J == 0 {
		goto g
	}
	if 4294967293 < uint32(c+-1) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = aQ
i:
	m.StepsLeft = b
	return F
a:
	m.StepsLeft = b
	return 0
g:
	switch c + 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if T != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if U != 62 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if V != 1 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[164]))
	if W != 1426 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if X == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + Z
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if p&65280 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
e:
	m.StepsLeft = b - 1
	Fn3015(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l1 + 28
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	goto b
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 3
	goto b
c:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae != 0 {
		goto l
	}
	q = 0
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = ai + 3
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak == 1 {
		s = r
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s = al + r
n:
	t = aj & 776
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = s << 4
	an = *(*int32)(unsafe.Add(a, _consts[158]))
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(k) <= uint32(an-l) {
		goto o
	}
	m.StepsLeft = b - 1
	ao = Fn3574(m, k)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
	u = t | 1376256
p:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aq&16 == v {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = ar
r:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = w
	au = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if av == x {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4837(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y != 0 {
		e = y
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	f = Fn5415(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if z == 0 {
		e = f
		goto f
	}
	base.MemoryFill(m, f, int32(0), z)
	e = f
f:
	if e&1 == 0 {
		A = e
		goto t
	}
	az = *(*int32)(unsafe.Add(a, _consts[165]))
	aA = *(*int32)(unsafe.Add(a, uint32(az+e)))
	A = aA
t:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, _consts[166])) = d
	B = *(*int32)(unsafe.Add(a, _consts[164]))
	if B != 1426 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return aB | 1
l:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + af
	goto m
o:
	*(*int32)(unsafe.Add(a, _consts[157])) = l + k
	d = l
	u = t | 1114112
	goto p
q:
	m.StepsLeft = b - 1
	as = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = as
	goto r
u:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aC | 131072
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aE&4 == 0 {
		goto v
	}
	aF = 312
	C = *(*int32)(unsafe.Add(a, _consts[156]))
	n = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[157])) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, _consts[158])) = aH
	*(*int32)(unsafe.Add(a, _consts[156])) = n
	m.StepsLeft = b - 1
	Fn5416(m, C)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
w:
	m.StepsLeft = b - 1
	Fn3015(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[51]))
	if aM == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if aN == 149 {
		E = o
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = o
	D = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	E = D
x:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO&6 == 0 {
		F = E
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+8)) = 0
	goto d
v:
	*(*int32)(unsafe.Add(a, _consts[157])) = d
	goto w
}
func Fn4131(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, J, K, r, L, c, N, O, P, Q, R, S, T, U, V int32
	var W, X, g, Y, Z, aa, ab, h, i, ac, ad, j, s, ae, af, ag int32
	var ah, ai, aj, t, ak, al, am, u, an, ao, ap, v, w, aq, k, ar int32
	var l, as, at, d, x, y, au, av, aw, ax, z, ay, A, az, aA, B int32
	var aB, f, aC, C, e, aD, aE, D, E, aF, aG, aH, aI, aJ, F, n int32
	var aK, aL, aM, aN, aO, aP, aQ, o, aR, G, H, aS, aT, aU, I int32
	_ = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + p
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if J != 0 {
		r = q
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, p, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 11252440
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	c = Fn4127(m, r, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	if O == 0 {
		goto h
	}
	if 4294967293 < uint32(c+-1) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
d:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aU
j:
	m.StepsLeft = b
	return I
a:
	m.StepsLeft = b
	return 0
h:
	switch c + 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if X != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if Y != 62 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if Z != 1 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[164]))
	if aa != 1426 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + ad
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
e:
	m.StepsLeft = b - 1
	Fn3015(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l1 + 28
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 2
	goto b
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 3
	goto b
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai != 0 {
		goto m
	}
	t = 0
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = am + 3
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ao == 1 {
		v = u
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+56))
	v = ap + u
o:
	w = an & 776
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = v << 4
	ar = *(*int32)(unsafe.Add(a, _consts[158]))
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(k) <= uint32(ar-l) {
		goto p
	}
	m.StepsLeft = b - 1
	as = Fn3574(m, k)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = as
	x = w | 1376256
q:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if au&16 == y {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	z = av
s:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	ay = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if az == A {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4837(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B != 0 {
		e = B
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	f = Fn5415(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	C = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if C == 0 {
		e = f
		goto f
	}
	base.MemoryFill(m, f, int32(0), C)
	e = f
f:
	if e&1 == 0 {
		D = e
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, _consts[165]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+e)))
	D = aE
u:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int32)(unsafe.Add(a, _consts[166])) = d
	E = *(*int32)(unsafe.Add(a, _consts[164]))
	if E != 1426 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b
	return aF | 1
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + aj
	goto n
p:
	*(*int32)(unsafe.Add(a, _consts[157])) = l + k
	d = l
	x = w | 1114112
	goto q
r:
	m.StepsLeft = b - 1
	aw = Fn4836(m)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	z = aw
	goto s
v:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aG | 131072
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	if aI&4 == 0 {
		goto w
	}
	aJ = 312
	F = *(*int32)(unsafe.Add(a, _consts[156]))
	n = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, _consts[157])) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, _consts[158])) = aL
	*(*int32)(unsafe.Add(a, _consts[156])) = n
	m.StepsLeft = b - 1
	Fn5416(m, F)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
x:
	m.StepsLeft = b - 1
	Fn3015(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3008(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5412(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aQ == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if aR == 149 {
		H = o
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = o
	G = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	H = G
y:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS&6 == 0 {
		I = H
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
	goto d
w:
	*(*int32)(unsafe.Add(a, _consts[157])) = d
	goto x
}
func Fn4353(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, ae, k, af, z, ag, h, i, ah, A, ai, aj, l, ak int32
	var B, al, C, am, an, ao, n, ap, D, aq, E, ar, as, g, at, F int32
	var au, av, o, aw, G, ax, H, ay, az, aA, p, aB, I, aC, J, aD int32
	var aE, q, aF, K, aG, aH, aI, d, L, aJ, aK, aL, e, aM, aN, aO int32
	var aP, aQ, aR, r, aS, N, aT, O, aU, aV, aW, P, aX, s, aY, aZ int32
	var Q, a0, a1, t, a2, a3, R, a4, a5, u, a6, S, a7, T, a8, a9 int32
	var v, ba, bb, U, bc, bd, be, V, w, j, bf, W, bg, bh, X, Y int32
	var Z, x, bi, y, bj, bk, f, aa, bl, bm, ab int32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch af + -6 {
	case 0:
		h = k
		goto d
	default:
	case 4:
		goto l
	}
m:
	A = 0
	m.StepsLeft = b - 1
	Fn5351(m, A, 8472805, A)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ak == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	C = al + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ap == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
b:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = bm
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return ab
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+60))
	m.StepsLeft = b - 1
	e = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c+12, aJ, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, _consts[51]))
	if aN != 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn3612(m, aO, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
p:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aS == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
f:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
q:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	goto c
r:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	K = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn5410(m, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn4349(m, F, h)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aw == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ax + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aB == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
t:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if at == 8 {
		goto r
	}
	F = g + 8
	goto g
d:
	i = l0 + ad
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch ah + -8 {
	case 0:
		goto q
	default:
		F = i
		goto g
	case 2:
		goto t
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if ag != 6 {
		goto m
	}
	h = z + 8
	goto d
a:
	m.StepsLeft = b
	return 0
s:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + 1
	goto c
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == d {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aY + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3232(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
i:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a1 != 2 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if t&1 == 0 {
		R = t
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[165]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+t)))
	R = a3
u:
	if R != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3646(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if a6 == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, a8)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ba&16 != 0 {
		goto v
	}
	V = v
	w = 2097928
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+44))
	W = j + bf + 3
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bg == 1 {
		Z = W
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(X) < uint32(j) {
		goto y
	}
	Y = j
z:
	Z = bh + W - Y
x:
	x = Z << 4
	bi = *(*int32)(unsafe.Add(a, _consts[158]))
	y = *(*int32)(unsafe.Add(a, _consts[157]))
	if uint32(x) <= uint32(bi-y) {
		goto A
	}
	m.StepsLeft = b - 1
	bj = Fn3574(m, x)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	f = bj
	aa = w | 262144
B:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	ab = l1 + 28
	goto n
v:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	U = bb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		goto C
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn3232(m, bc)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[51]))
	if be != 0 {
		goto b
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	V = L
	w = 0
	goto w
y:
	Y = X
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[157])) = y + x
	f = y
	aa = w
	goto B
}
func Fn4380(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, o, ay, y, q, az, f, k, aA, d, z, A, aB, r, P, s int32
	var aC, B, C, Q, t, l, aD, R, S, aE, T, h, aF, U, p, aG int32
	var aH, aI, V, aJ, W, aK, X, Y, u, aL, aM, D, aN, aO, aP, aQ int32
	var Z, aR, aS, E, F, aT, aa, G, ab, v, w, aU, ac, aV, aW, ad int32
	var H, ae, I, af, i, ag, aX, J, ah, aY, aZ, n, a0, K, a1, ai int32
	var a2, aj, a3, a4, ak, a5, al, am, a6, an, a7, e, a8, a9, ba, ao int32
	var ap, L, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, g, j, br, N, bs, aq, bt, ar, bu, bv, bw, bx, as, by int32
	var at, au, bz, av, bA, x, bB, bC, c int32
	var O, bD, aw float64
	_ = aR
	ax = m.G0
	o = ax - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + ay
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if az != 7 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	k = y
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch aA + -4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	case 6:
		goto w
	}
	m.StepsLeft = b - 1
	aO = Fn4377(m, f, k, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aQ == 0 {
		i = aO
		goto i
	}
	j = 0
f:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if bs == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	bt = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = bt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn5094(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
l:
	bw = *(*int32)(unsafe.Add(a, _consts[51]))
	if bw == 0 {
		goto x
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bx
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	bB = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	c = bB
	goto a
c:
	j = g ^ 1
	goto f
e:
	g = 1
	goto c
s:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bm&1 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bn = Fn4378(m, q, y, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	j = bn
	goto f
i:
	ag = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aX&ag != 0 {
		goto z
	}
	J = 0
	if i == J {
		n = J
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if uint32(ah) < 2 {
		n = J
		goto j
	}
	if ah != 10 {
		n = 1
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+16)))
	n = base.B2i32(aZ != 1)
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if a1 == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn5094(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 18 {
		goto A
	}
	if ak == 34 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto C
	}
	al = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l0+a5)+8)) = al
	c = l1 + 28
	goto a
h:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z != 0 {
		E = Z
		goto E
	}
	m.StepsLeft = b - 1
	aR = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = aS
E:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(F+(aT|E)<<2)))
	if aa == -1 {
		goto n
	}
	G = F + aa
	ab = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ab == d {
		I = G
		goto o
	}
	v = G
	w = ab
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aU != E {
		goto k
	}
	if w == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac != aV {
		goto k
	}
	m.StepsLeft = b - 1
	aW = Fn7207(m, w+16, d+16, ac)
	a = m.M
	b = m.StepsLeft
	if aW == 0 {
		I = v
		goto o
	}
k:
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ad == -1 {
		goto n
	}
	H = F + ad
	ae = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ae != d {
		v = H
		w = ae
		goto F
	}
	I = H
o:
	af = I
G:
	i = af
	goto i
w:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	k = aN + 8
	goto t
p:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aG&4 == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aH) <= uint32(p) {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = aI + p<<4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aJ != 0 {
		D = V
		goto r
	}
q:
	D = 0
r:
	i = D
	goto i
u:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = U
	p = U
	goto p
v:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 47 < z {
		goto I
	}
	if z != 45 {
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aB+-58)&255) < 246 {
		goto h
	}
I:
	r = d + 16
	P = o + 12
	s = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	B = base.B2i32(aC == 45)
	C = int32(*(*int8)(unsafe.Add(a, uint32(r+B))))
	if uint32(A) < 2 {
		goto J
	}
	if C == 48 {
		h = s
		goto d
	}
J:
	Q = A - B
	if 10 < Q {
		h = s
		goto d
	}
	if C < 51 {
		goto K
	}
	if Q == 10 {
		h = s
		goto d
	}
K:
	t = B + 1
	l = C + -48
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	if A != t {
		goto M
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD != 45 {
		goto N
	}
	R = 0
	if l+-1 < R {
		h = R
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - l
O:
	h = 1
d:
	if h == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aF
	goto p
M:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	T = (aE + -48) & 255
	if 9 < uint32(T) {
		h = s
		goto d
	}
	t = t + 1
	l = l*10 + T
	goto L
N:
	S = 0
	if l < S {
		h = S
		goto d
	}
	goto O
H:
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = W + (aK|p)<<2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto q
	}
	u = W + Y
	aL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aL != p {
		goto Q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aM == 0 {
		D = u
		goto r
	}
Q:
	X = u + 12
	goto P
b:
	m.StepsLeft = b
	return 0
n:
	af = 0
	goto G
z:
	if i == 0 {
		j = ag
		goto f
	}
	e = i
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch a8 + -3 {
	case 0:
		goto e
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	default:
	}
Z:
	g = 0
	goto c
B:
	if n != 0 {
		goto aa
	}
	c = l1 + 56
	goto a
A:
	if n == 0 {
		goto ab
	}
	c = l1 + 56
	goto a
C:
	al = 3
	goto D
ab:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if a6 != 1 {
		c = am
		goto a
	}
	x = am
	goto g
aa:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if a7 == 1 {
		x = an
		goto g
	}
	c = an
	goto a
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bl + 8
	goto R
X:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	g = base.B2i32(bk != 0)
	goto c
W:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if bg == 50 {
		goto e
	}
	m.StepsLeft = b - 1
	bh = Fn5141(m, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	g = bh
	goto c
V:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	g = base.B2i32(bd != 0)
	goto c
U:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if 1 < uint32(ap) {
		goto e
	}
	L = 0
	if ap == L {
		g = L
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+16)))
	if bb == 48 {
		g = L
		goto c
	}
	goto e
T:
	O = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(O, O) != 0 {
		aw = O
		goto ac
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bD = *(*float64)(unsafe.Add(a, uint32(e)))
	aw = bD
ac:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto e
	}
	goto Z
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(a9 != 0)
	goto c
y:
	m.StepsLeft = b - 1
	bp = Fn4379(m, q, y, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	j = bp
	goto f
x:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as == 18 {
		goto ad
	}
	if as == 34 {
		goto ae
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto af
	}
	at = 2
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+by)+8)) = at
	c = l1 + 28
	goto a
ae:
	if j != 0 {
		goto ah
	}
	c = l1 + 56
	goto a
ad:
	if j == 0 {
		goto ai
	}
	c = l1 + 56
	goto a
af:
	at = 3
	goto ag
ai:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if bz == 1 {
		x = au
		goto g
	}
	c = au
	goto a
ah:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if bA != 1 {
		c = av
		goto a
	}
	x = av
	goto g
}
func Fn4386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, o, aC, y, aD, q, aE, Q, R, aF, z, aG, aH, aI, aJ, aK int32
	var S, f, k, aL, d, A, B, aM, r, T, s, aN, C, D, U, t int32
	var l, aO, V, W, aP, X, h, aQ, Y, p, aR, aS, aT, Z, aU, aa int32
	var aV, ab, ac, u, aW, aX, E, aY, aZ, a0, a1, ad, a2, a3, F, G int32
	var a4, ae, H, af, v, w, a5, ag, a6, a7, ah, I, ai, J, aj, i int32
	var ak, a8, K, al, a9, ba, n, bb, L, bc, am, bd, an, be, bf, ao int32
	var bg, ap, aq, bh, ar, bi, e, bj, bk, bl, as, at, N, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, g, j, bx, O, by, au, bz, av int32
	var bA, bB, bC, bD, aw, bE, ax, ay, bF, az, bG, x, bH, bI, c int32
	var P, bJ, aA float64
	_ = a2
	aB = m.G0
	o = aB - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aE + -7 {
	case 0:
		S = q
		goto l
	default:
		z = q
	case 3:
		goto t
	}
u:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aG&1 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aH = Fn4378(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	j = aH
f:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if by == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn5094(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
m:
	bC = *(*int32)(unsafe.Add(a, _consts[51]))
	if bC == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bD
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	bH = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	c = bH
	goto a
l:
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	k = y
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch aL + -4 {
	case 0:
		goto y
	default:
	case 2:
		goto z
	case 6:
		goto A
	}
	m.StepsLeft = b - 1
	aZ = Fn4377(m, f, k, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a1 == 0 {
		i = aZ
		goto i
	}
	j = 0
	goto f
t:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = Q + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if aF == 7 {
		S = R
		goto l
	}
	z = R
	goto u
v:
	m.StepsLeft = b - 1
	aJ = Fn4379(m, z, y, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		j = aJ
		goto f
	}
b:
	m.StepsLeft = b
	return 0
i:
	ak = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a8&ak != 0 {
		goto B
	}
	K = 0
	if i == K {
		n = K
		goto j
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if uint32(al) < 2 {
		n = K
		goto j
	}
	if al != 10 {
		n = 1
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+16)))
	n = base.B2i32(ba != 1)
j:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + bb
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if bc == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn5094(m, be)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
n:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 18 {
		goto C
	}
	if ao == 34 {
		goto D
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto E
	}
	ap = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0+bg)+8)) = ap
	c = l1 + 28
	goto a
h:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad != 0 {
		F = ad
		goto G
	}
	m.StepsLeft = b - 1
	a2 = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = a3
G:
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(G+(a4|F)<<2)))
	if ae == -1 {
		goto o
	}
	H = G + ae
	af = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if af == d {
		J = H
		goto p
	}
	v = H
	w = af
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a5 != F {
		goto k
	}
	if w == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != a6 {
		goto k
	}
	m.StepsLeft = b - 1
	a7 = Fn7207(m, w+16, d+16, ag)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		J = v
		goto p
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ah == -1 {
		goto o
	}
	I = G + ah
	ai = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ai != d {
		v = I
		w = ai
		goto H
	}
	J = I
p:
	aj = J
I:
	i = aj
	goto i
A:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	k = aY + 8
	goto x
q:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aR&4 == 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aS) <= uint32(p) {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = aT + p<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if aU != 0 {
		E = Z
		goto s
	}
r:
	E = 0
s:
	i = E
	goto i
y:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Y
	p = Y
	goto q
z:
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < A {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 47 < A {
		goto K
	}
	if A != 45 {
		goto h
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aM+-58)&255) < 246 {
		goto h
	}
K:
	r = d + 16
	T = o + 12
	s = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	C = base.B2i32(aN == 45)
	D = int32(*(*int8)(unsafe.Add(a, uint32(r+C))))
	if uint32(B) < 2 {
		goto L
	}
	if D == 48 {
		h = s
		goto d
	}
L:
	U = B - C
	if 10 < U {
		h = s
		goto d
	}
	if D < 51 {
		goto M
	}
	if U == 10 {
		h = s
		goto d
	}
M:
	t = C + 1
	l = D + -48
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = l
	if B != t {
		goto O
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO != 45 {
		goto P
	}
	V = 0
	if l+-1 < V {
		h = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0 - l
Q:
	h = 1
d:
	if h == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = aQ
	goto q
O:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	X = (aP + -48) & 255
	if 9 < uint32(X) {
		h = s
		goto d
	}
	t = t + 1
	l = l*10 + X
	goto N
P:
	W = 0
	if l < W {
		h = W
		goto d
	}
	goto Q
J:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = aa + (aV|p)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto r
	}
	u = aa + ac
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aW != p {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aX == 0 {
		E = u
		goto s
	}
S:
	ab = u + 12
	goto R
o:
	aj = 0
	goto I
B:
	if i == 0 {
		j = ak
		goto f
	}
	e = i
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch bj + -3 {
	case 0:
		goto e
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	default:
	}
ab:
	g = 0
c:
	j = g ^ 1
	goto f
D:
	if n != 0 {
		goto ac
	}
	c = l1 + 56
	goto a
C:
	if n == 0 {
		goto ad
	}
	c = l1 + 56
	goto a
E:
	ap = 3
	goto F
ad:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if bh != 1 {
		c = aq
		goto a
	}
	x = aq
	goto g
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if bi == 1 {
		x = ar
		goto g
	}
	c = ar
	goto a
e:
	g = 1
	goto c
aa:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bw + 8
	goto T
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	g = base.B2i32(bv != 0)
	goto c
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if br == 50 {
		goto e
	}
	m.StepsLeft = b - 1
	bs = Fn5141(m, e)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	g = bs
	goto c
X:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	g = base.B2i32(bo != 0)
	goto c
W:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if 1 < uint32(at) {
		goto e
	}
	N = 0
	if at == N {
		g = N
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if bm == 48 {
		g = N
		goto c
	}
	goto e
V:
	P = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_eq(P, P) != 0 {
		aA = P
		goto ae
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(e)))
	aA = bJ
ae:
	if base.F64_ne(aA, float64(0)) != 0 {
		goto e
	}
	goto ab
U:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(bk != 0)
	goto c
w:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aw == 18 {
		goto af
	}
	if aw == 34 {
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto ah
	}
	ax = 2
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+bE)+8)) = ax
	c = l1 + 28
	goto a
ag:
	if j != 0 {
		goto aj
	}
	c = l1 + 56
	goto a
af:
	if j == 0 {
		goto ak
	}
	c = l1 + 56
	goto a
ah:
	ax = 3
	goto ai
ak:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if bF == 1 {
		x = ay
		goto g
	}
	c = ay
	goto a
aj:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if bG != 1 {
		c = az
		goto a
	}
	x = az
	goto g
}
func Fn4423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, l, u, v, w, W, X, c, p, x, Y, d, y, z, Z, f int32
	var aa, ab, i, A, B, ac, C, ad, h, ae, D, af, ag, ah, ai, q int32
	var aj, ak, al, r, am, an, ao, ap, aq, ar, as, at, E, au, g, av int32
	var aw, j, F, G, ax, H, ay, s, k, I, az, aA, aB, J, aC, aD int32
	var aE, aF, n, aG, aH, K, aI, aJ, aK, aL, L, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, N, aU, O, P, aV, Q, R, S, aW, aX, aY, aZ, T int32
	var o, a0, a1, a2, a3, U, a4, t, a5, a6, a7, e int32
	var a8, a9, ba, bb int64
	_ = ap
	V = m.G0
	l = V - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w != 0 {
		c = v
		p = w
		goto j
	}
	m.StepsLeft = b - 1
	Fn3627(m, u, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	c = 11252440
	p = X
j:
	if p&255 != 10 {
		d = c
		y = p
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	d = x + 8
	y = Y
k:
	switch y&255 + -7 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O != 10 {
		Q = d
		R = O
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	R = aV
n:
	S = R & 255
	switch S {
	case 0:
		T = 8464064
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
	aZ = Fn3416(m, S)
	a = m.M
	b = m.StepsLeft
	o = aZ
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8457563, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+12)) = -1
	a3 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a3 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if a4 != 1 {
		e = U
		goto b
	}
	t = U
f:
	m.StepsLeft = b - 1
	a5 = Fn3659(m, l0, t)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = a5
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = a7
	goto b
m:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+252))
	if an != 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(ao) < 1073741824 {
		goto g
	}
	m.StepsLeft = b - 1
	ap = Fn118(m, r)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[51]))
	if ar == 0 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto c
l:
	if d == c {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	i = d
	A = z
	B = Z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(C))) = a9
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(ae) {
		goto u
	}
	q = h
h:
	m.StepsLeft = b - 1
	aj = Fn5217(m, q, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+12)) = aj
	e = l1 + 28
	goto b
s:
	m.StepsLeft = b - 1
	f = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	a8 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a8
	i = f + 8
	A = f
	B = 2
	goto t
u:
	m.StepsLeft = b - 1
	D = Fn5221(m, h)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&64 != 0 {
		q = D
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + -1
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	q = ai
	goto h
r:
	m.StepsLeft = b - 1
	aR = Fn4153(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[51]))
	if aT != 0 {
		goto c
	}
	if aR == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if aU == 1 {
		t = N
		goto f
	}
	e = N
	goto b
g:
	if d == c {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	j = d
	F = E
	G = au + 1
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	bb = *(*int64)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(H))) = bb
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if k == 0 {
		n = s
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(I) < 2 {
		n = s
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if az&64 != 0 {
		J = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + -1
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	J = aB
y:
	m.StepsLeft = b - 1
	aC = Fn5221(m, J)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = aC
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aF
i:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+56))
	m.StepsLeft = b - 1
	K = m.T0[aH].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if aJ != 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aK)+12)) = -1
	aL = *(*int32)(unsafe.Add(a, _consts[51]))
	if aL != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if aM == 1 {
		t = L
		goto f
	}
	e = L
	goto b
w:
	m.StepsLeft = b - 1
	g = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	ba = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aw
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ba
	j = g + 8
	F = g
	G = 2
	goto x
z:
	m.StepsLeft = b - 1
	aN = Fn5217(m, K, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aP)+12)) = aN
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aQ + 28
	goto b
v:
	e = l1 + 28
	goto b
e:
	o = T
	goto d
p:
	T = 8477836
	goto e
o:
	o = 8481809
	goto d
q:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	o = aY + 16
	goto d
}
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, w, n, aa, ab, o, ac, k, ad, x, y, ae, p, c, af, z int32
	var d, ag, e, ah, l, ai, j, q, aj, ak, r, A, al, am, f, s int32
	var an, B, ao, ap, aq, t, ar, C, as, D, at, au, E, av, g, aw int32
	var F, ax, G, ay, H, az, I, J, aA, K, aB, aC, h, aD, L, aE int32
	var N, aF, O, aG, P, Q, aH, aI, aJ, aK, u, aL, R, aM, S, aN int32
	var aO, aP, i, aQ, T, aR, U, aS, V, aT, W, X, aU, v, aV, Y int32
	var aW, aX int32
	var aY int64
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if n&1 == 0 {
		o = n
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, _consts[165]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+n)))
	o = ab
i:
	if o != 0 {
		p = o
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+72))
	m.StepsLeft = b - 1
	k = Fn5221(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if y&1 == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(ae+y))) = k
	p = k
h:
	c = l0 + Z
	af = *(*int32)(unsafe.Add(a, uint32(p)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = af + z&-8
	if z&1 == 0 {
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ag == 10 {
		goto l
	}
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if l != 0 {
		goto m
	}
	aY = *(*int64)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aY
e:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if av == E {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	F = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aX + 28
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = k
	p = k
	goto h
k:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aP == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	T = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5094(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if Y&65280 == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aW + 1
	goto b
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aC == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5094(m, h)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aJ&6 == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aL == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
m:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&6 == 0 {
		goto q
	}
	if l != 2 {
		goto r
	}
	f = l0 + j
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	if B&65280 == 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
s:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ap&6 == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ar == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	D = as + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
q:
	if l == 1 {
		f = j
		goto c
	}
	r = l0 + j
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if A == 0 {
		goto t
	}
	if A == 10 {
		goto u
	}
	f = r
	goto c
r:
	q = l0 + j
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aj != 10 {
		f = q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	f = ak + 8
	goto c
u:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	f = am + 8
	goto c
t:
	m.StepsLeft = b - 1
	Fn4129(m, j, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = 11252440
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G != 26 {
		I = g
		J = G
		goto v
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ay&2 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = az
v:
	if J&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5072(m, I)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N != 26 {
		P = h
		Q = N
		goto w
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aF&2 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = O
	Q = aG
w:
	if Q&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5072(m, P)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
o:
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U != 26 {
		W = i
		X = U
		goto x
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if aS&2 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = V
	X = aT
x:
	if X&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, h, aA, d, aB, f, t, g, I, aC, aD, u, v, aE, J, w int32
	var K, k, l, aF, L, aG, aH, N, x, O, y, n, aI, P, aJ, Q int32
	var aK, aL, R, aM, S, T, aN, U, aO, aP, o, aQ, aR, aS, V, aT int32
	var W, aU, X, Y, p, aV, aW, i, Z, aX, aa, ab, aY, ac, aZ, j int32
	var z, a0, ad, ae, A, af, q, r, a1, ag, a2, a3, ah, B, ai, C int32
	var s, aj, a4, ak, al, a5, am, a6, a7, an, D, E, F, a8, ao, a9 int32
	var ap, ba, bb, bc, G, bd, aq, be, ar, bf, bg, bh, as, at, bi, bj int32
	var au, bk, H, bl, av, bm, aw, bn, bo, bp, ax, ay, bq, br, bs, e int32
	var bt, bu, c int32
	_ = aC
	az = m.G0
	h = az - 16
	m.G0 = h
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + aB
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if t != 6 {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I != 0 {
		u = I
		goto s
	}
	m.StepsLeft = b - 1
	aC = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = aD
s:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v+(aE|u)<<2)))
	if J == -1 {
		goto f
	}
	w = v + J
	K = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if K == g {
		y = w
		goto g
	}
	k = w
	l = K
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aF != u {
		goto d
	}
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != aG {
		goto d
	}
	m.StepsLeft = b - 1
	aH = Fn7207(m, l+16, g+16, L)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		y = k
		goto g
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if N == -1 {
		goto f
	}
	x = v + N
	O = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if O != g {
		k = x
		l = O
		goto t
	}
	y = x
g:
	n = y
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aI == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5416(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R == 18 {
		goto v
	}
	if R == 34 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto x
	}
	S = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = S
	c = l1 + 28
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	bt = Fn3659(m, l0, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	c = bt
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aP == 0 {
		goto z
	}
	if t != 4 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ&4 == 0 {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aR) <= uint32(o) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = aS + o<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if aT != 0 {
		i = V
		goto j
	}
i:
	i = 0
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 18 {
		goto C
	}
	if Z == 34 {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto E
	}
	aa = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0+aX)+8)) = aa
	c = l1 + 28
	goto a
f:
	n = 0
	goto u
c:
	m.StepsLeft = b
	return 0
w:
	if n != 0 {
		goto G
	}
	c = l1 + 56
	goto a
v:
	if n == 0 {
		goto H
	}
	c = l1 + 56
	goto a
x:
	S = 3
	goto y
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if aN != 1 {
		c = T
		goto a
	}
	e = T
	goto b
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if aO == 1 {
		e = U
		goto b
	}
	c = U
	goto a
k:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bs
	goto a
l:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = l0 + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if bl == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn5094(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
m:
	bp = *(*int32)(unsafe.Add(a, _consts[51]))
	if bp != 0 {
		goto k
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax == 18 {
		goto I
	}
	if ax != 34 {
		goto J
	}
	c = l1 + 56
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto l
z:
	if 2 < uint32(t) {
		goto K
	}
	j = *(*int32)(unsafe.Add(a, _consts[139]))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(z+(a0|ad)<<2)))
	if ae == -1 {
		goto n
	}
	A = z + ae
	af = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if af == j {
		C = A
		goto o
	}
	q = A
	r = af
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a1 != ad {
		goto e
	}
	if r == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ag != a2 {
		goto e
	}
	m.StepsLeft = b - 1
	a3 = Fn7207(m, r+16, j+16, ag)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		C = q
		goto o
	}
e:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ah == -1 {
		goto n
	}
	B = z + ah
	ai = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ai != j {
		q = B
		r = ai
		goto L
	}
	C = B
o:
	s = C
M:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 18 {
		goto N
	}
	if aj == 34 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto P
	}
	ak = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = ak
	c = l1 + 28
	goto a
B:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = W + (aU|o)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto i
	}
	p = W + Y
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aV != o {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aW == 0 {
		i = p
		goto j
	}
S:
	X = p + 12
	goto R
D:
	if i != 0 {
		goto T
	}
	c = l1 + 56
	goto a
C:
	if i == 0 {
		goto U
	}
	c = l1 + 56
	goto a
E:
	aa = 3
	goto F
U:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if aY == 1 {
		e = ab
		goto b
	}
	c = ab
	goto a
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if aZ == 1 {
		e = ac
		goto b
	}
	c = ac
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = an
	E = a7 * 24
	F = an + 20
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto l
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a8 == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if a9&64 != 0 {
		goto W
	}
	ap = 262
X:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	m.StepsLeft = b - 1
	ba = Fn5157(m, f, h)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if ba != 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = l0 + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bd == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)))
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = be + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	if ar != 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn5094(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
q:
	bh = *(*int32)(unsafe.Add(a, _consts[51]))
	if bh != 0 {
		goto k
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as == 18 {
		goto Y
	}
	if as != 34 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if bi == 1 {
		e = at
		goto b
	}
	c = at
	goto a
n:
	s = 0
	goto M
O:
	if s != 0 {
		goto aa
	}
	c = l1 + 56
	goto a
N:
	if s == 0 {
		goto ab
	}
	c = l1 + 56
	goto a
P:
	ak = 3
	goto Q
ab:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if a5 == 1 {
		e = al
		goto b
	}
	c = al
	goto a
aa:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if a6 == 1 {
		e = am
		goto b
	}
	c = am
	goto a
Y:
	c = l1 + 56
	goto a
p:
	au = 24
	D = D + au
	E = E + -24
	F = F + au
	goto V
W:
	ap = 6
	goto X
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bj)+8)) = 3
	c = l1 + 28
	goto a
J:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+br)+8)) = 2
	c = l1 + 28
	goto a
I:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if bq == 1 {
		e = ay
		goto b
	}
	c = ay
	goto a
}
func Fn4645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, z, f, i, l, V, W, n, A, X, Y, c, g, j, o, Z int32
	var aa, p, B, ab, ac, d, h, k, q, ad, ae, r, C, af, ag, e int32
	var ah, ai, aj, s, ak, D, al, E, am, an, ao, ap, t, aq, F, ar int32
	var G, as, at, au, av, u, aw, H, ax, I, ay, az, aA, aB, aC, J int32
	var K, v, aD, aE, L, aF, N, aG, aH, aI, aJ, aK, aL, aM, aN, w int32
	var aO, O, aP, P, aQ, aR, aS, aT, aU, aV, x, aW, Q, aX, R, aY int32
	var aZ, a0, a1, a2, a3, y, a4, S, a5, T, a6, a7, a8 int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + U
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if i&6 == 0 {
		goto k
	}
	if i != 2 {
		goto l
	}
	c = l0 + f
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if j&6 == 0 {
		goto m
	}
	if j != 2 {
		goto n
	}
	d = l0 + g
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if k&6 == 0 {
		goto o
	}
	if k != 2 {
		goto p
	}
	e = l0 + h
d:
	ah = *(*int32)(unsafe.Add(a, _consts[51]))
	if ah == 0 {
		goto q
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ai&6 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if ak == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = al + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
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
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ao&6 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aq == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if au&6 == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if aw == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ax + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn5094(m, ay)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aA
k:
	if i == 8 {
		goto r
	}
	if i != 1 {
		c = 0
		goto b
	}
	c = f
	goto b
l:
	l = l0 + f
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if V != 10 {
		c = l
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	c = W + 8
	goto b
r:
	n = l0 + f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if A == 0 {
		goto s
	}
	if A != 10 {
		c = n
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	c = X + 8
	goto b
s:
	m.StepsLeft = b - 1
	Fn4129(m, f, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		c = 11252440
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	if j == 8 {
		goto t
	}
	if j != 1 {
		d = 0
		goto c
	}
	d = g
	goto c
n:
	o = l0 + g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if Z != 10 {
		d = o
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	d = aa + 8
	goto c
t:
	p = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 0 {
		goto u
	}
	if B != 10 {
		d = p
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	d = ab + 8
	goto c
u:
	m.StepsLeft = b - 1
	Fn4129(m, g, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = 11252440
	goto c
o:
	if k == 8 {
		goto v
	}
	if k != 1 {
		e = 0
		goto d
	}
	e = h
	goto d
p:
	q = l0 + h
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ad != 10 {
		e = q
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	e = ae + 8
	goto d
v:
	r = l0 + h
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if C == 0 {
		goto w
	}
	if C != 10 {
		e = r
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	e = af + 8
	goto d
w:
	m.StepsLeft = b - 1
	Fn3627(m, h, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 11252440
	goto d
q:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[169]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(aC+J<<2)))
	v = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if v&1 == aB {
		L = v
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, _consts[165]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+v)))
	L = aE
x:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aF == 1 {
		goto y
	}
	N = 11164416
z:
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(L+aG<<2)))
	if aH == 3 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3597(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
B:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aM&6 == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if aO == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn5094(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
h:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if aS&6 == 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
C:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aU&6 == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aW == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn5094(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
i:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a0&6 == 0 {
		goto D
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
D:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if a2&6 == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if a4 == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn5094(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return a8 + 56
A:
	aJ = *(*int32)(unsafe.Add(a, _consts[170]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+J<<2)))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, z, c, d, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto B
y:
	N = 11164420
	goto z
}
func Fn4822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ap, v, aq, ar, G, e, H, as, I, g, at, J, K, L, au int32
	var N, k, O, av, aw, ax, ay, az, c, P, Q, aA, aB, w, x, aC int32
	var R, y, S, l, n, aD, T, aE, aF, U, z, V, A, B, aG, aH int32
	var W, aI, o, C, D, X, Y, aJ, E, aK, aL, Z, aM, aN, aO, aP int32
	var aQ, p, aR, aS, aa, q, aT, aU, aV, ab, aW, ac, h, ad, ae, aX int32
	var F, aY, aZ, af, ag, ah, a0, ai, a1, a2, aj, a3, a4, r, a5, a6 int32
	var ak, a7, a8, i, j, a9, al, am, ba, bb, bc, f, bd, be, bf, s int32
	var bg, bh, bi, bj, an, bk, bl, bm, bn, bo, bp, ao, bq, br, d, t int32
	var bs int32
	var bt int64
	_, _, _, _ = aA, aM, bd, bm
	u = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&32 == u {
		e = u
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, _consts[171]))
	if uint32(aq) <= uint32(int32(uint32(v+-1)>>2)) {
		e = u
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, _consts[165]))
	G = *(*int32)(unsafe.Add(a, uint32(ar+v)))
	if G != 0 {
		d = G
		goto a
	}
	e = v
j:
	if l1 != 0 {
		c = l1
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto k
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if as != 92 {
		goto o
	}
	I = H + -1
	m.StepsLeft = b - 1
	g = Fn5415(m, I&-8+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	J = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	K = g + 16
	L = l0 + 17
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = au + -1
	k = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = L + k
	if uint32(L+N) <= uint32(O) {
		goto q
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[148]))))
	*(*uint8)(unsafe.Add(a, uint32(K+k))) = uint8(aw)
	k = k + 1
	goto p
k:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return o
d:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
a:
	m.StepsLeft = b
	return d
e:
	P = *(*int32)(unsafe.Add(a, _consts[172]))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != 0 {
		w = Q
		goto r
	}
	m.StepsLeft = b - 1
	aA = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aB
r:
	x = *(*int32)(unsafe.Add(a, uint32(P)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(x+(aC|w)<<2)))
	if R == -1 {
		goto l
	}
	y = x + R
	S = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if S == c {
		A = y
		goto m
	}
	l = y
	n = S
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aD != w {
		goto f
	}
	if n == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != aE {
		goto f
	}
	m.StepsLeft = b - 1
	aF = Fn7207(m, n+16, c+16, T)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		A = l
		goto m
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto l
	}
	z = x + U
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V != c {
		l = z
		n = V
		goto s
	}
	A = z
m:
	B = A
t:
	if B == 0 {
		goto u
	}
	if l1 != 0 {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	W = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if C&8 != 0 {
		goto v
	}
	if l2&1024 != 0 {
		goto w
	}
	D = 0
	if l2&2048 == D {
		d = D
		goto a
	}
	if C&1048576 == 0 {
		d = D
		goto a
	}
w:
	X = *(*int32)(unsafe.Add(a, _consts[173]))
	if X != 0 {
		Z = X
		goto x
	}
	m.StepsLeft = b - 1
	Y = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[173])) = Y
	E = 0
	m.StepsLeft = b - 1
	Fn5199(m, Y, E, E, E)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[173]))
	Z = aL
x:
	m.StepsLeft = b - 1
	aM = Fn5235(m, Z, o)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto c
o:
	m.StepsLeft = b - 1
	ay = Fn5184(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az == 0 {
		c = ay
		goto e
	}
b:
	m.StepsLeft = b
	return 0
y:
	c = g
	goto e
q:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(K+N))) = uint8(ax)
	goto y
u:
	if l2&128 != 0 {
		goto z
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if aQ == 0 {
		goto A
	}
z:
	p = 0
	if l1 != 0 {
		d = p
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aR&64 != 0 {
		d = p
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		d = p
		goto a
	}
	t = p
	goto d
l:
	B = 0
	goto t
v:
	if e == 0 {
		goto c
	}
	if C&128 != 0 {
		goto B
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if aO&1 != 0 {
		goto c
	}
B:
	aP = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(aP+e))) = o
	goto c
A:
	q = 0
	aT = *(*int32)(unsafe.Add(a, _consts[175]))
	if aT != 0 {
		goto C
	}
	if l1 != 0 {
		d = q
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aU&64 != 0 {
		d = q
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		t = q
		goto d
	}
	d = q
	goto a
C:
	if l1 != 0 {
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aW&32 != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == h {
		goto E
	}
	ad = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16+h))))
	aX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ae)>>3)&28)+uint32(_consts[176])))
	if int32(uint32(aX)>>(uint(ae)%32))&ad != 0 {
		h = h + ad
		goto D
	}
E:
	if uint32(ac) <= uint32(h) {
		goto h
	}
	F = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aY&64 != 0 {
		d = F
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		t = F
		goto d
	}
	d = F
	goto a
h:
	ag = *(*int32)(unsafe.Add(a, _consts[177]))
	if ag != 0 {
		aj = ag
		goto F
	}
	m.StepsLeft = b - 1
	ah = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[177])) = ah
	ai = 0
	m.StepsLeft = b - 1
	Fn5199(m, ah, 8, ai, ai)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[177]))
	aj = a2
F:
	m.StepsLeft = b - 1
	a3 = Fn5237(m, aj, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if a3 != 0 {
		goto G
	}
	r = 0
	if l1 != 0 {
		d = r
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a5&64 != 0 {
		d = r
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		t = r
		goto d
	}
	d = r
	goto a
G:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a7 != 92 {
		goto H
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = a8 + -1
	m.StepsLeft = b - 1
	j = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	al = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	am = j + 16
	if i == al {
		goto I
	}
	base.MemoryCopy(m, am, l0+17, i)
I:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(am+i))) = uint8(ba)
	f = j
J:
	bd = 1224
	bt = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, _consts[178])) = -4294967296
	m.StepsLeft = b - 1
	Fn3377(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	s = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3378(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[178])) = bt
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bi&64 != 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	an = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
n:
	bl = *(*int32)(unsafe.Add(a, _consts[177]))
	m.StepsLeft = b - 1
	bm = Fn5247(m, bl, c)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if l1 != 0 {
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bo&64 != 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
i:
	if s == 0 {
		goto k
	}
	if e == 0 {
		d = s
		goto a
	}
	br = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(br+e))) = s
	d = s
	goto a
H:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bb&64 != 0 {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc + 1
K:
	f = l0
	goto J
}
func Fn4937(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, ai, aj, s, ak, al, I, h, c, am, J, d, an, B, C int32
	var K, L, ao, t, N, ap, u, O, aq, ar, as, P, Q, at, au, k int32
	var av, aw, ax, v, ay, az, o, aA, aB, R, aC, aD, f, i, D, aE int32
	var aF, aG, aH, w, aI, x, aJ, y, aK, E, l, S, T, U, V, F int32
	var W, X, Y, G, Z, aa, aL, p, ab, q, aM, aN, aO, ac, ad, aP int32
	var aQ, ae, aR, aS, aT, n, af, aU, aV, aW, aX, aY, aZ, z, a0, a1 int32
	var a2, a3, A, a4, a5, a6, r, a7, a8, a9, ba, H, bb, ag, e, ah int32
	_ = aG
	j = *(*int32)(unsafe.Add(a, _consts[179]))
	g = *(*int32)(unsafe.Add(a, _consts[180]))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch ai + -346 {
	default:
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
	case 7:
		goto x
	case 8:
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	e = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	ah = 1
z:
	m.StepsLeft = b
	return ah
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if bb&64 != 0 {
		goto A
	}
	ag = 262
B:
	e = ag
	goto b
j:
	H = c
	goto i
a:
	e = 6
	goto b
g:
	ba = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	goto a
y:
	r = *(*int32)(unsafe.Add(a, _consts[181]))
	if r == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if a7&64 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = a8 + 1
	e = 262
	goto b
u:
	if j == 0 {
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if a3&2 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if a4&64 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a5 + 1
	e = 262
	goto b
t:
	if j == 0 {
		goto D
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aZ&2 != 0 {
		ah = 0
		goto z
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if a0&64 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = a1 + 1
	e = 262
	goto b
v:
	if g == 0 {
		goto l
	}
	if j == 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aS != 0 {
		goto h
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if aT&64 != 0 {
		goto h
	}
	goto g
x:
	ac = *(*int32)(unsafe.Add(a, _consts[182]))
	if ac == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	ad = Fn5018(m, ac)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if aQ&64 != 0 {
		goto F
	}
	ae = 262
G:
	e = ae
	goto b
w:
	if g == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aM&64 != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
	e = 262
	goto b
s:
	I = *(*int32)(unsafe.Add(a, _consts[32]))
	h = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	c = Fn5415(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if h == J {
		goto H
	}
	base.MemoryCopy(m, d, I+16, h)
H:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(an)
	if h != 0 {
		goto I
	}
	k = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 1 {
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if av != 46 {
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aw&64 != 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	v = Fn5417(m, c, 4120)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 17592186044416
	az = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az & -513
	f = v
o:
	i = f + 16
	D = *(*int32)(unsafe.Add(a, _consts[183]))
	if i != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	aE = Fn7217(m, D)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 48
q:
	if i&3 == 0 {
		l = i
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aH != 0 {
		goto K
	}
	ab = i - i
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	H = f
	goto i
r:
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ak&64 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
	e = 262
	goto b
c:
	m.StepsLeft = b
	return 0
I:
	B = d + h
	C = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = B + -1 + C
	if uint32(K) < uint32(d) {
		goto N
	}
	L = C + -1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ao == 47 {
		C = L
		goto M
	}
	t = L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = B + t
	if uint32(N) < uint32(d) {
		goto P
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ap != 47 {
		goto Q
	}
	u = t
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = B + u
	if uint32(O) < uint32(d) {
		goto S
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aq != 47 {
		goto T
	}
	u = u + -1
	goto R
N:
	au = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(au)
	k = 1
	goto f
T:
	P = h + u
	Q = 1
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(P+d+Q))) = uint8(at)
	k = P + Q
	goto f
S:
	as = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(as)
	k = 1
	goto f
P:
	ar = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ar)
	k = 1
	goto f
Q:
	t = t + -1
	goto O
n:
	m.StepsLeft = b - 1
	o = Fn5405(m, 4120)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = aB + 1
	if R == 0 {
		goto U
	}
	base.MemoryCopy(m, o+16, d, R)
U:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 != 0 {
		f = o
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + -1
	f = o
	goto o
p:
	goto q
J:
	m.StepsLeft = b - 1
	aF = Fn7221(m, D)
	a = m.M
	b = m.StepsLeft
	if !(uint32(aF+1) <= 4096) {
		*(*int32)(unsafe.Add(a, _consts[137])) = 68
		goto q
	}
	m.StepsLeft = b - 1
	aG = Fn7215(m, i, D)
	a = m.M
	b = m.StepsLeft
	goto p
e:
	ab = p - i
	goto L
d:
	S = l + -5
	T = l + -4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	F = T + U
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = F
		goto V
	}
	Y = V
	G = F
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aL != 0 {
		Y = aa
		G = G + Z
		goto W
	}
	p = aa
	goto e
K:
	w = f + 17
	if w&3 == 0 {
		l = w
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aI == 0 {
		p = w
		goto e
	}
	x = f + 18
	if x&3 == 0 {
		l = x
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aJ == 0 {
		p = x
		goto e
	}
	y = f + 19
	if y&3 == 0 {
		l = y
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aK == 0 {
		p = y
		goto e
	}
	E = f + 20
	if E&3 != 0 {
		p = E
		goto e
	}
	l = E
	goto d
m:
	aO = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto a
E:
	aR = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR
	goto a
F:
	ae = 6
	goto G
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if af == 0 {
		goto X
	}
	aU = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	aV = Fn4892(m, aU, n)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	e = 262
	goto b
l:
	if g == 0 {
		goto g
	}
	goto h
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aX&64 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aY + 1
	e = 262
	goto b
D:
	a2 = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2
	goto a
k:
	a6 = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	goto a
C:
	a9 = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9
	goto a
A:
	ag = 6
	goto B
}
func Fn4997(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, d, j, g, A, B, ag, C, D, ah, E, F, ai, r, s, aj int32
	var ak, o, G, t, u, al, H, am, e, I, k, an, ao, J, ap, v int32
	var K, aq, ar, l, n, as, L, N, at, au, av, aw, c, ax, ay, O int32
	var az, aA, P, h, aB, aC, aD, w, p, x, aE, aF, f, aG, aH, Q int32
	var i, aI, R, y, S, q, T, aJ, aK, aL, aM, U, aN, aO, V, W int32
	var aP, X, aQ, aR, Y, aS, Z, aT, aU, aV, aW, aa, aX, aY, aZ, a0 int32
	var a1, ab, a2, a3, a4, ac, a5, z, ad, a6, ae, a7, a8 int32
	_ = aC
	af = m.G0
	d = af - 64
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[181]))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	switch g + -1 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	A = *(*int32)(unsafe.Add(a, _consts[184]))
	if A != 0 {
		o = A
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[184])) = B
	r = B
	s = 11252228
f:
	m.StepsLeft = b - 1
	Fn5199(m, r, 8, 2686, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	o = ak
c:
	G = j + 16
	t = l0 + 12
	u = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(al) <= uint32(u) {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	am = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = *(*int32)(unsafe.Add(a, uint32(am)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(I)+8))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if an&64 != 0 {
		c = k
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
	c = k
b:
	if g != 4 {
		goto p
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		f = c
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	f = c
d:
	if j == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = aG + aH + 1
	m.StepsLeft = b - 1
	i = Fn5415(m, Q&-8+24)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	R = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	y = i + 16
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = R
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = G + q
	if uint32(G+S) <= uint32(T) {
		goto s
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[148]))))
	*(*uint8)(unsafe.Add(a, uint32(y+q))) = uint8(aK)
	q = q + 1
	goto r
t:
	ae = 16
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa + ae
	a7 = *(*int32)(unsafe.Add(a, uint32((g+-1)&65535<<2)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8481598, d)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	z = 16
	ad = c + z
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e + z
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8487083, d+z)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = *(*int32)(unsafe.Add(a, _consts[186]))
	if E != 0 {
		o = E
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[186])) = F
	r = F
	s = 11252236
	goto f
j:
	C = *(*int32)(unsafe.Add(a, _consts[187]))
	if C != 0 {
		o = C
		goto c
	}
	m.StepsLeft = b - 1
	D = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		*(*int32)(unsafe.Add(a, _consts[187])) = D
		r = D
		s = 11252232
		goto f
	}
a:
	m.StepsLeft = b
	return
n:
	m.G0 = d + 64
	m.StepsLeft = b
	return
o:
	J = e + 16
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	v = Fn7208(m, J, 92, ap)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto v
	}
	K = v + 1
	*(*int32)(unsafe.Add(a, uint32(d+48))) = K
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d+44))) = J + aq - K
v:
	if base.B2i32(v != 0) == 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+48))
	l = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	n = Fn5415(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	L = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	N = n + 16
	if l == L {
		goto x
	}
	base.MemoryCopy(m, N, ar, l)
x:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(N+l))) = uint8(at)
	c = n
	goto b
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if au&64 != 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
y:
	if j != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8410097, d+32)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = e
	goto b
p:
	m.StepsLeft = b - 1
	O = Fn5184(m, c, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if g != 1 {
		f = O
		goto d
	}
	aA = m.G0
	P = 16
	h = aA - P
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + P
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aB
	m.StepsLeft = b - 1
	aC = Fn4869(m, c, h+12, h+8)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	p = 10169616
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if w != aE {
		goto A
	}
	m.StepsLeft = b - 1
	aF = Fn5150(m, aD, w, x, w)
	a = m.M
	b = m.StepsLeft
	if aF == 0 {
		goto g
	}
A:
	p = p + 8
	goto z
B:
	if x != 0 {
		goto u
	}
	f = O
	goto d
g:
	m.G0 = h + 16
	goto B
e:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aU&64 != 0 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aV + 1
C:
	aW = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	aa = m.T0[aW].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aa
	m.StepsLeft = b - 1
	aY = Fn5225(m, o, f, d+48)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto t
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a0&64 != 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
h:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a3&64 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	t = t + 4
	u = u + 1
	goto m
q:
	m.StepsLeft = b - 1
	Y = Fn5198(m, 11252240, f)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto D
	}
	Z = 0
E:
	if Z == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5023(m, g, e, c, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
F:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	U = y + aM
	aN = 92
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = aO + 1
	if V == 0 {
		goto G
	}
	base.MemoryCopy(m, U+1, f+16, V)
G:
	m.StepsLeft = b - 1
	W = Fn5198(m, 11252240, i)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto H
	}
	X = 0
I:
	if X == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn5023(m, g, e, c, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
J:
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto e
s:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(y+S))) = uint8(aL)
	goto F
H:
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	X = base.B2i32(aP&g != 0)
	goto I
D:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = base.B2i32(aS&g != 0)
	goto E
}
func Fn5256(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, A, k, af, i, g, l, n, o, ag, ah, B, C, D, E int32
	var ai, e, u, aj, ak, F, G, al, am, an, v, p, ao, H, I, J int32
	var ap, aq, ar, as, at, au, j, d, q, r, s, av, K, aw, L, ax int32
	var N, w, O, P, Q, x, R, h, S, ay, T, az, U, aA, aB, aC int32
	var aD, V, W, X, aE, y, f, aF, aG, Y, Z, aH, aI, aJ, z, t int32
	var aK, aa, ab, ac, aL, aM, aN, aO, aP, aQ, aR, aS, aT, ad, aU, aV int32
	ae = m.G0
	c = ae - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if af&4 == 0 {
		goto i
	}
	i = k
	g = A + k<<4
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto h
	}
	l = g + -16
	n = i + -1
	o = g + -8
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag == 0 {
		i = n
		g = l
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah + B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = C + B
	E = 24
	ai = base.I32_div_u_s(n*E, E)
	if D != ai {
		goto c
	}
	e = D
	u = C<<4 + -24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	if e == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+u))))
	if ak == 0 {
		e = e + -1
		u = u + -16
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(F) < uint32(e) {
		goto l
	}
	G = e
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if al == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[49]))
	an = *(*int32)(unsafe.Add(a, _consts[50]))
	v = am * 12
	p = an
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if ao != l0 {
		goto o
	}
	H = p + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I) < uint32(e) {
		goto p
	}
	J = e
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = J
o:
	v = v + -12
	p = p + 12
	goto n
h:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aR&8 != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = aS + aT<<2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aU&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7239(m, ad)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	j = k
	d = A + k*24
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto h
	}
	q = d + -24
	r = j + -1
	s = d + -16
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if av == 0 {
		j = r
		d = q
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = d + -8
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(K+(aw|ax)<<2)))
	w = r * 24
	if N == w {
		x = 0
		goto s
	}
	O = N
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = K + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if Q != w {
		O = Q
		goto t
	}
	x = P
s:
	R = d + -4
	h = *(*int32)(unsafe.Add(a, uint32(R)))
	if h == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S&64 != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	T = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto f
	}
	if S&128 == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn7239(m, h)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
u:
	U = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = U
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD + V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = W + V
	aE = base.I32_div_u_s(w, int32(24))
	if X != aE {
		goto g
	}
	y = W*24 + -40
	f = X
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+y))))
	if aG == 0 {
		y = y + -24
		f = f + -1
		goto y
	}
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(Y) < uint32(f) {
		goto A
	}
	Z = f
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aH == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, _consts[49]))
	aJ = *(*int32)(unsafe.Add(a, _consts[50]))
	z = aI * 12
	t = aJ
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK != l0 {
		goto D
	}
	aa = t + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ab) < uint32(f) {
		goto E
	}
	ac = f
F:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac
D:
	z = z + -12
	t = t + 12
	goto C
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ap == 0 {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[at].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = n
	g = l
	goto b
l:
	G = F
	goto m
p:
	J = I
	goto q
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	i = n
	g = l
	goto b
a:
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn5416(m, h)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(aA+(aB|aC)<<2))) = U
	goto x
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aL == 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+-20)))
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = r
	d = q
	goto e
A:
	Z = Y
	goto B
E:
	ac = ab
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	j = r
	d = q
	goto e
r:
	m.StepsLeft = b - 1
	Fn5416(m, ad)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5434(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cq, c, D, aR, l, E, aS, F, Y, cr, cs, Z, aT, aa, ab, ct int32
	var aU, cu, aV, q, ac, r, G, ad, aW, aX, cv, aY, aZ, a0, a1, ae int32
	var a2, a3, a4, a5, cw, a6, af, a7, H, a8, I, ag, cx, cy, ah, a9 int32
	var ai, aj, cz, ba, cA, bb, s, ak, t, J, al, bc, bd, cB, be, bf int32
	var bg, bh, am, bi, bj, bk, bl, cC, bm, an, bn, bo, ao, f, cD, bp int32
	var cE, K, bq, ap, cF, cG, aq, br, ar, as, cH, cI, bs, g, cJ, L int32
	var bt, N, at, cK, cL, au, bu, av, aw, cM, bv, cN, bw, u, e, cO int32
	var O, cP, P, cQ, bx, Q, cR, ax, n, by, bz, bA, bB, ay, bC, bD int32
	var bE, az, bF, bG, cS, v, aA, R, aB, cT, bH, bI, aC, S, aD, bJ int32
	var cU, bK, d, j, bL, cV, w, bM, bN, x, cW, y, bO, bP, z, cX int32
	var A, bQ, bR, bS, B, cY, bT, k, h, i, cZ, T, aE, c0, bU, bV int32
	var bW, aF, aG, U, o, p, V, bX, c1, bY, C, c2, c3, c4, c5, W int32
	var X, aH, aI, bZ, b0, b1, b2, b3, b4, c6, c7, c8, aJ, aK, b5, b6 int32
	var b7, b8, b9, ca, c9, da, db, aL, aM, cb, cc, cd, ce, cf, cg, ch int32
	var dc, aN, dd, de, df, aO, aP, ci, cj, ck, cl, cm, cn, dg, dh, aQ int32
	var co, di, dj, dk, dl, dm, dn, cp int32
	_, _, _, _ = c4, de, dj, dm
	cq = m.G0
	c = cq - 64
	m.G0 = c
	D = int32(*(*int16)(unsafe.Add(b, _consts[189])))
	if D != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, _consts[137])) = 28
	l = -1
d:
	*(*int32)(unsafe.Add(b, _consts[190])) = l
	E = 8533665
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aS = Fn7212(m, E, 61)
	b = m.M
	a = m.StepsLeft
	if aS != E {
		goto y
	}
	ac = 0
z:
	if ac == 0 {
		goto p
	}
	r = ac
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = r + 1
	ad = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	aW = ad & 255
	if aW == 32 {
		r = G
		goto q
	}
	if 4294967290 < uint32(ad+-14) {
		r = G
		goto q
	}
	switch aW + -43 {
	case 0:
		aX = 1
		goto r
	default:
	case 2:
		goto A
	}
	aY = r + 0
	aZ = ad
	a0 = 1
B:
	a1 = aZ + -48
	if 9 < uint32(a1) {
		af = 0
		goto C
	}
	ae = aY + 1
	a2 = a1
	a3 = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a4 = 10
	a5 = a3*a4 - a2
	cw = int32(*(*int8)(unsafe.Add(b, uint32(ae))))
	a6 = cw + -48
	if uint32(a6) < uint32(a4) {
		ae = ae + 1
		a2 = a6
		a3 = a5
		goto D
	}
	af = a5
C:
	if a0 != 0 {
		goto E
	}
	a7 = af
F:
	if a7 != 0 {
		goto p
	}
	H = 8533680
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	a8 = Fn7212(m, H, 61)
	b = m.M
	a = m.StepsLeft
	if a8 != H {
		goto G
	}
	ak = 0
H:
	if ak == 0 {
		bo = 0
		goto I
	}
	t = ak
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = t + 1
	al = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	bc = al & 255
	if bc == 32 {
		t = J
		goto s
	}
	if 4294967290 < uint32(al+-14) {
		t = J
		goto s
	}
	switch bc + -43 {
	case 0:
		bd = 1
		goto t
	default:
	case 2:
		goto J
	}
	be = t + 0
	bf = al
	bg = 1
K:
	bh = bf + -48
	if 9 < uint32(bh) {
		an = 0
		goto L
	}
	am = be + 1
	bi = bh
	bj = 0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = 10
	bl = bj*bk - bi
	cC = int32(*(*int8)(unsafe.Add(b, uint32(am))))
	bm = cC + -48
	if uint32(bm) < uint32(bk) {
		am = am + 1
		bi = bm
		bj = bl
		goto M
	}
	an = bl
L:
	if bg != 0 {
		goto N
	}
	bn = an
O:
	bo = base.B2i32(bn != 0)
I:
	ao = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(288)))
	m.StepsLeft = a - 1
	f = Fn7236(m, ao)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto m
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(f+-4))))
	if cD&3 == 0 {
		goto m
	}
	if ao == 0 {
		goto m
	}
	base.MemoryFill(m, f, int32(0), ao)
m:
	*(*int32)(unsafe.Add(b, uint32(f)+148)) = 2147483647
	*(*int32)(unsafe.Add(b, uint32(f))) = 1
	*(*int32)(unsafe.Add(b, _consts[191])) = f
	if bo != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(b, uint32(f)+208)) = 2726
	*(*int32)(unsafe.Add(b, uint32(f)+204)) = 2725
	*(*int32)(unsafe.Add(b, uint32(f)+200)) = 2727
b:
	m.G0 = c + 64
	m.StepsLeft = a
	return
x:
	if -2 < D {
		goto Q
	}
	switch D&255 + -1 {
	case 0:
		aR = 200809
		goto R
	case 1:
		goto S
	default:
	case 3:
		goto T
	case 5, 6:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	}
Q:
	aR = D
R:
	l = aR
	goto d
V:
	l = 0
	goto d
U:
	l = 1
	goto d
W:
	l = 2147483647
	goto d
T:
	l = 65536
	goto d
S:
	l = 131072
	goto d
p:
	K = 8522993
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bq = Fn7212(m, K, 61)
	b = m.M
	a = m.StepsLeft
	if bq != K {
		goto X
	}
Y:
	m.StepsLeft = a - 1
	g = Fn5437(m)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[191])) = g
	L = 8529709
	m.StepsLeft = a - 1
	Fn7003(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	bt = Fn7212(m, L, 61)
	b = m.M
	a = m.StepsLeft
	if bt != L {
		goto Z
	}
	e = 0
aa:
	if e == 0 {
		goto b
	}
	if e&3 == 0 {
		n = e
		goto f
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cO != 0 {
		goto ab
	}
	aA = e - e
ac:
	R = e
	aB = aA
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	bH = cT + -9
	if 23 < uint32(bH) {
		goto ae
	}
	if int32(1)<<(uint(bH)%32)&8388611 != 0 {
		goto af
	}
ae:
	bI = e + aA
	aC = aB
	S = 0 - bI
	aD = bI
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aC == 0 {
		goto b
	}
	bJ = aD + -1
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	bK = cU + -9
	if 23 < uint32(bK) {
		goto u
	}
	if int32(1)<<(uint(bK)%32)&8388611 == 0 {
		goto u
	}
	aC = aC + -1
	S = S + 1
	aD = bJ
	goto ag
y:
	F = 0
	Y = aS - E
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[192]))))
	if cr != 0 {
		q = F
		goto i
	}
	cs = 0
	Z = *(*int32)(unsafe.Add(b, _consts[193]))
	if Z == cs {
		q = F
		goto i
	}
	aT = *(*int32)(unsafe.Add(b, uint32(Z)))
	if aT == 0 {
		q = F
		goto i
	}
	aa = aT
	ab = Z + 4
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ct = Fn7223(m, E, aa, Y)
	b = m.M
	a = m.StepsLeft
	if ct != 0 {
		goto ai
	}
	aU = aa + Y
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(aU))))
	if cu == 61 {
		goto aj
	}
ai:
	aV = *(*int32)(unsafe.Add(b, uint32(ab)))
	if aV != 0 {
		aa = aV
		ab = ab + 4
		goto ah
	}
	q = F
i:
	ac = q
	goto z
aj:
	q = aU + 1
	goto i
r:
	cv = int32(*(*int8)(unsafe.Add(b, uint32(G))))
	aY = G
	aZ = cv
	a0 = aX
	goto B
A:
	aX = 0
	goto r
E:
	a7 = 0 - af
	goto F
G:
	I = 0
	ag = a8 - H
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(ag)+uint32(_consts[194]))))
	if cx != 0 {
		s = I
		goto j
	}
	cy = 0
	ah = *(*int32)(unsafe.Add(b, _consts[193]))
	if ah == cy {
		s = I
		goto j
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(ah)))
	if a9 == 0 {
		s = I
		goto j
	}
	ai = a9
	aj = ah + 4
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cz = Fn7223(m, H, ai, ag)
	b = m.M
	a = m.StepsLeft
	if cz != 0 {
		goto al
	}
	ba = ai + ag
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if cA == 61 {
		goto am
	}
al:
	bb = *(*int32)(unsafe.Add(b, uint32(aj)))
	if bb != 0 {
		ai = bb
		aj = aj + 4
		goto ak
	}
	s = I
j:
	ak = s
	goto H
am:
	s = ba + 1
	goto j
t:
	cB = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	be = J
	bf = cB
	bg = bd
	goto K
J:
	bd = 0
	goto t
N:
	bn = 0 - an
	goto O
P:
	*(*int32)(unsafe.Add(b, uint32(f)+208)) = 2728
	*(*int32)(unsafe.Add(b, uint32(f)+204)) = 2729
	*(*int32)(unsafe.Add(b, uint32(f)+200)) = 2724
	m.StepsLeft = a - 1
	bp = Fn7236(m, 44)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+220)) = bp
	m.StepsLeft = a - 1
	Fn5199(m, bp, 1024, 0, 1)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
X:
	ap = bq - K
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(ap)+uint32(_consts[195]))))
	if cF != 0 {
		goto k
	}
	cG = 0
	aq = *(*int32)(unsafe.Add(b, _consts[193]))
	if aq == cG {
		goto k
	}
	br = *(*int32)(unsafe.Add(b, uint32(aq)))
	if br == 0 {
		goto k
	}
	ar = br
	as = aq + 4
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cH = Fn7223(m, K, ar, ap)
	b = m.M
	a = m.StepsLeft
	if cH != 0 {
		goto ao
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(ar+ap))))
	if cI == 61 {
		goto k
	}
ao:
	bs = *(*int32)(unsafe.Add(b, uint32(as)))
	if bs != 0 {
		ar = bs
		as = as + 4
		goto an
	}
k:
	goto Y
Z:
	N = 0
	at = bt - L
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(at)+uint32(_consts[196]))))
	if cK != 0 {
		u = N
		goto l
	}
	cL = 0
	au = *(*int32)(unsafe.Add(b, _consts[193]))
	if au == cL {
		u = N
		goto l
	}
	bu = *(*int32)(unsafe.Add(b, uint32(au)))
	if bu == 0 {
		u = N
		goto l
	}
	av = bu
	aw = au + 4
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cM = Fn7223(m, L, av, at)
	b = m.M
	a = m.StepsLeft
	if cM != 0 {
		goto aq
	}
	bv = av + at
	cN = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if cN == 61 {
		goto ar
	}
aq:
	bw = *(*int32)(unsafe.Add(b, uint32(aw)))
	if bw != 0 {
		av = bw
		aw = aw + 4
		goto ap
	}
	u = N
l:
	e = u
	goto aa
ar:
	u = bv + 1
	goto l
g:
	aA = v - e
	goto ac
f:
	by = n + -5
	bz = n + -4
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = 4
	bB = by + bA
	ay = bz + bA
	bC = *(*int32)(unsafe.Add(b, uint32(ay)))
	bD = -2139062144
	if (16843008-bC|bC)&bD == bD {
		by = bB
		bz = ay
		goto as
	}
	bE = bB
	az = ay
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bF = 1
	bG = bE + bF
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if cS != 0 {
		bE = bG
		az = az + bF
		goto at
	}
	v = bG
	goto g
ab:
	O = e + 1
	if O&3 == 0 {
		n = O
		goto f
	}
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if cP == 0 {
		v = O
		goto g
	}
	P = e + 2
	if P&3 == 0 {
		n = P
		goto f
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if cQ == 0 {
		v = P
		goto g
	}
	bx = 3
	Q = e + bx
	if Q&bx == 0 {
		n = Q
		goto f
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if cR == 0 {
		v = Q
		goto g
	}
	ax = e + 4
	if ax&3 != 0 {
		v = ax
		goto g
	}
	n = ax
	goto f
af:
	R = R + 1
	aB = aB + -1
	goto ad
au:
	d = R
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 0 - S - d
	bL = 0
	if d&3 == bL {
		goto v
	}
	if j == 0 {
		goto v
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cV != 61 {
		goto aw
	}
	o = d
	p = j
h:
	V = o
	bX = p
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if c1 != 61 {
		goto ay
	}
	C = V
az:
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = C
	if C != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	c2 = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = c2 - (d + S)
	c3 = *(*int32)(unsafe.Add(b, _consts[197]))
	m.StepsLeft = a - 1
	c4 = Fn7168(m, c3, 8580776, c)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
u:
	goto au
aB:
	*(*int32)(unsafe.Add(b, uint32(g)+216)) = 2730
	*(*int32)(unsafe.Add(b, uint32(g)+212)) = 2731
	*(*int32)(unsafe.Add(b, uint32(g)+208)) = 2732
	*(*int32)(unsafe.Add(b, uint32(g)+204)) = 2733
	*(*int32)(unsafe.Add(b, uint32(g)+200)) = 2734
	*(*int32)(unsafe.Add(b, uint32(g))) = 1
	goto b
n:
	C = 0
	goto az
c:
	if k == 0 {
		goto n
	}
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if cZ == 61 {
		aG = h
		U = i
		goto w
	}
	if uint32(i) < 4 {
		aG = h
		U = i
		goto w
	}
	T = h
	aE = i
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(T)))
	bU = c0 ^ 1027423549
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		o = T
		p = aE
		goto h
	}
	bW = T + 4
	aF = aE + -4
	if 3 < uint32(aF) {
		T = bW
		aE = aF
		goto aC
	}
	aG = bW
	U = aF
w:
	if U == 0 {
		goto n
	}
	o = aG
	p = U
	goto h
v:
	k = base.B2i32(j != bL)
	h = d
	i = j
	goto c
aw:
	w = j + -1
	bM = 0
	bN = base.B2i32(w != bM)
	x = d + 1
	if x&3 == bM {
		k = bN
		h = x
		i = w
		goto c
	}
	if w == 0 {
		k = bN
		h = x
		i = w
		goto c
	}
	cW = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if cW == 61 {
		o = x
		p = w
		goto h
	}
	y = j + -2
	bO = 0
	bP = base.B2i32(y != bO)
	z = d + 2
	if z&3 == bO {
		k = bP
		h = z
		i = y
		goto c
	}
	if y == 0 {
		k = bP
		h = z
		i = y
		goto c
	}
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if cX == 61 {
		o = z
		p = y
		goto h
	}
	A = j + -3
	bQ = 0
	bR = base.B2i32(A != bQ)
	bS = 3
	B = d + bS
	if B&bS == bQ {
		k = bR
		h = B
		i = A
		goto c
	}
	if A == 0 {
		k = bR
		h = B
		i = A
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if cY == 61 {
		o = B
		p = A
		goto h
	}
	bT = j + -4
	k = base.B2i32(bT != 0)
	h = d + 4
	i = bT
	goto c
ay:
	bY = bX + -1
	if bY != 0 {
		V = V + 1
		bX = bY
		goto ax
	}
	goto n
aA:
	W = C + 1
	X = C - d
	switch X + -7 {
	case 0:
		goto aD
	case 1, 2, 3:
		goto e
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	if X != 27 {
		goto e
	}
	aO = d
	aP = 8449787
	ci = 27
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	ck = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if cj != ck {
		goto aH
	}
	cl = 1
	cm = ci + -1
	if cm != 0 {
		aO = aO + cl
		aP = aP + cl
		ci = cm
		goto aG
	}
	cn = 0
aI:
	if cn != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	dg = Fn7203(m, W, c+60, 0)
	b = m.M
	a = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(g)+225)) = uint8(base.B2i32(dg != 0))
o:
	aQ = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if aD == aQ {
		goto aB
	}
	co = int32(*(*int8)(unsafe.Add(b, uint32(aQ))))
	if co == 44 {
		goto aJ
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = X
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = co
	di = *(*int32)(unsafe.Add(b, _consts[197]))
	m.StepsLeft = a - 1
	dj = Fn7168(m, di, 8580843, c+32)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
aJ:
	cp = aQ + 1
	*(*int32)(unsafe.Add(b, uint32(c)+60)) = cp
	d = cp
	goto av
e:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = X
	dl = *(*int32)(unsafe.Add(b, _consts[197]))
	m.StepsLeft = a - 1
	dm = Fn7168(m, dl, 8580643, c+16)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto b
aD:
	aL = d
	aM = 8474232
	cb = 7
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if cc != cd {
		goto aL
	}
	ce = 1
	cf = cb + -1
	if cf != 0 {
		aL = aL + ce
		aM = aM + ce
		cb = cf
		goto aK
	}
	cg = 0
aM:
	if cg != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	ch = Fn7203(m, W, c+60, 0)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aN = ch & 255
	if (aN+7)&504 != aN {
		goto aN
	}
	*(*uint8)(unsafe.Add(b, uint32(g)+224)) = uint8(ch)
	goto o
aE:
	aJ = d
	aK = 8491480
	b5 = 11
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if b6 != b7 {
		goto aP
	}
	b8 = 1
	b9 = b5 + -1
	if b9 != 0 {
		aJ = aJ + b8
		aK = aK + b8
		b5 = b9
		goto aO
	}
	ca = 0
aQ:
	if ca != 0 {
		goto e
	}
	c9 = 1
	*(*uint8)(unsafe.Add(b, uint32(g)+222)) = uint8(c9)
	m.StepsLeft = a - 1
	da = Fn7203(m, W, c+60, 0)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(g)+223)) = uint8(da)
	goto o
aF:
	aH = d
	aI = 8514210
	bZ = 12
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if b0 != b1 {
		goto aS
	}
	b2 = 1
	b3 = bZ + -1
	if b3 != 0 {
		aH = aH + b2
		aI = aI + b2
		bZ = b3
		goto aR
	}
	b4 = 0
aT:
	if b4 != 0 {
		goto e
	}
	c6 = 1
	*(*uint8)(unsafe.Add(b, uint32(g)+220)) = uint8(c6)
	m.StepsLeft = a - 1
	c7 = Fn7203(m, W, c+60, 0)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(g)+221)) = uint8(c7)
	goto o
aS:
	b4 = b0 - b1
	goto aT
aP:
	ca = b6 - b7
	goto aQ
aL:
	cg = cc - cd
	goto aM
aN:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = aN
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8
	dd = *(*int32)(unsafe.Add(b, _consts[197]))
	m.StepsLeft = a - 1
	de = Fn7168(m, dd, 8572951, c+48)
	b = m.M
	a = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
aH:
	cn = cj - ck
	goto aI
}
func Fn5530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var y, z, S, T, U, c, r, j, d, A, V, o, W, X, B, Y int32
	var Z, s, C, aa, D, ab, E, F, ac, g, k, ad, ae, G, af, l int32
	var H, t, ag, I, q, u, f, h, e, ah, p, ai, aj, J, ak, al int32
	var v, K, am, L, an, N, ao, O, ap, n, i, aq, ar, as, w, P int32
	var Q, R, x, at int32
	y = base.I32_div_s(l0, int32(128))
	z = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y<<(uint(z)%32))+uint32(_consts[198]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+S<<8+(l0-y<<7)<<(uint(z)%32)))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T*12)+uint32(_consts[199]))))
	c = l1
	r = 0
	j = U
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(c) {
		goto c
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = 1
	if l4 == 0 {
		g = d
		k = A
		goto a
	}
	if uint32(d) < 192 {
		g = d
		k = A
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	o = V & 63
	if d&32 != 0 {
		goto g
	}
	g = d<<6&1984 | o
	k = 2
a:
	ad = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[200])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&33554430)+uint32(_consts[198]))))
	G = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+ae<<8+g&127<<(uint(G)%32)))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[199]))))
	if int32(uint32(ad)>>(uint(l)%32))&G == 0 {
		goto c
	}
	if (base.B2i32(j != 13)|base.B2i32(l != 14)|r)&1 == 0 {
		goto c
	}
	if j != 11 {
		goto d
	}
	if l != 11 {
		goto d
	}
	if l4 != 0 {
		goto h
	}
	I = c + -1
i:
	q = I
	u = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(l2) {
		goto f
	}
	if l4 == 0 {
		goto k
	}
	f = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = f + -1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e&192 == 128 {
		f = h
		goto l
	}
	if uint32(e) < 192 {
		n = h
		i = e
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+0))))
	p = ah & 63
	if e&32 != 0 {
		goto m
	}
	n = h
	i = e<<6&1984 | p
b:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&33554430)+uint32(_consts[198]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(10226128+aq<<8+i&127<<1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar*12)+uint32(_consts[199]))))
	if as != 11 {
		goto f
	}
	q = n
	u = u + 1
	goto j
c:
	m.StepsLeft = b
	return c
g:
	if d&16 == 0 {
		W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		g = o<<6 | d<<12&61440 | W&63
		k = 3
		goto a
	}
	if d&8 == 0 {
		X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		B = 63
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		g = o<<12 | d<<18&1835008 | X&B<<6 | Y&B
		k = 4
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = 63
	C = Z & s
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	D = aa & s
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	E = ab & s
	if d&4 == 0 {
		g = o<<18 | d<<24&50331648 | E<<12 | D<<6 | C
		k = 5
		goto a
	}
	F = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	g = o<<24 | d<<30&1073741824 | E<<18 | D<<12 | C<<(uint(F)%32) | ac&63
	k = F
	goto a
d:
	w = 14
	P = base.B2i32(j == w) & base.B2i32(l == 13)
	Q = c + k
	if j != w {
		goto n
	}
	R = w
o:
	if l != 3 {
		goto p
	}
	x = R
q:
	if l5 == 0 {
		c = Q
		r = P
		j = x
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = at + 1
	c = Q
	r = P
	j = x
	goto e
h:
	H = c
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = H + -1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if ag < -64 {
		H = t
		goto r
	}
	I = t
	goto i
f:
	if u&1 != 0 {
		goto c
	}
	goto d
k:
	O = q + -1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	n = O
	i = ap
	goto b
m:
	if e&16 == 0 {
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
		n = h
		i = p<<6 | e<<12&61440 | ai&63
		goto b
	}
	if e&8 == 0 {
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
		J = 63
		ak = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
		n = h
		i = p<<12 | e<<18&1835008 | aj&J<<6 | ak&J
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	v = 63
	K = al & v
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	L = am & v
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	N = an & v
	if e&4 == 0 {
		n = h
		i = p<<18 | e<<24&50331648 | N<<12 | L<<6 | K
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	n = h
	i = p<<24 | e<<30&1073741824 | N<<18 | L<<12 | K<<6 | ao&63
	goto b
n:
	R = l
	goto o
p:
	x = l
	goto q
}
func Fn6372(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, Q, f, R, S, d, T, r, U, l, s, g, n, V, t, W int32
	var h, X, Y, Z, aa, i, ab, ac, ad, ae, c, af, u, ag, ah, v int32
	var o, ai, aj, w, ak, al, am, x, an, ao, y, ap, aq, ar, as, at int32
	var z, au, av, aw, ax, A, ay, B, C, az, aA, p, aB, aC, j, aD int32
	var aE, aF, aG, e, aH, aI, k, aJ, D, aK, E, aL, aM, aN, F, aO int32
	var aP, G, aQ, aR, H, aS, aT, I, J, aU, K, aV, aW, L, aX, N int32
	var aY, O, aZ, a0, P, a1 int32
	q = 0
	Q = m.G0
	f = Q - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R == q {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d+-48)))
	if T != -1 {
		goto j
	}
	r = 0
	m.StepsLeft = b - 1
	Fn5351(m, r, 8507004, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	l = d + -80
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	g = d + -88
	n = d + -40
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if V&1 == 0 {
		goto k
	}
	t = d + -72
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+-64))))
	if W != 6 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if X&64 != 0 {
		c = h
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	c = h
c:
	af = *(*int32)(unsafe.Add(a, _consts[51]))
	if af != 0 {
		goto b
	}
	u = d + -24
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	switch ag {
	case 0, 5:
		goto m
	case 1, 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	}
d:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aX&2 == 0 {
		goto q
	}
	N = 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aY == N {
		goto r
	}
	O = N
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
q:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ&64 != 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	P = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
k:
	switch s + -6 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	m.StepsLeft = b - 1
	ad = Fn5123(m, g)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto c
l:
	m.StepsLeft = b - 1
	Z = Fn5123(m, t)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto c
t:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ab&64 != 0 {
		c = i
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	c = i
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn3564(m, az, aA, 8404983, 11, 1, f+8)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aC != 6 {
		goto v
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aD&64 != 0 {
		e = j
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
	e = j
g:
	aH = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	k = Fn5554(m, aH, c, c+16, aI, e, -1, f+28)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if k != 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&64 != 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto e
	}
	if D&128 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
e:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	F = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	m.StepsLeft = b - 1
	Fn5095(m, g)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+-36)))
	m.StepsLeft = b - 1
	Fn5567(m, av, c, g, -1, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 2
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if uint32(B) < uint32(A) {
		goto y
	}
	C = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	goto d
n:
	m.StepsLeft = b - 1
	Fn5095(m, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	ap = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+-36)))
	m.StepsLeft = b - 1
	Fn5542(m, ap, c, f+8, g, base.B2i32(aq == 2), ar, y)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < at {
		goto A
	}
	z = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto d
m:
	ah = *(*int32)(unsafe.Add(a, uint32(d+-32)))
	v = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	o = Fn5540(m, 0, v)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = 0
	ak = *(*int32)(unsafe.Add(a, _consts[201]))
	m.StepsLeft = b - 1
	al = Fn5531(m, v, c+16, aj, w, w, o, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if -1 < al {
		goto C
	}
	x = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	m.StepsLeft = b - 1
	Fn5541(m, o)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
C:
	x = 3
	goto D
A:
	z = 3
	goto B
y:
	C = A
	goto z
v:
	m.StepsLeft = b - 1
	aF = Fn5118(m, p)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = aF
	goto g
w:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aP&1 == 0 {
		goto E
	}
	G = d + -72
	m.StepsLeft = b - 1
	Fn5095(m, G)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	aR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aR&64 != 0 {
		goto F
	}
	H = 262
G:
	*(*int32)(unsafe.Add(a, uint32(d+-64))) = H
H:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&64 != 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	K = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto f
	}
	if J&128 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
f:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aW != 0 {
		goto J
	}
	L = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto d
x:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
E:
	m.StepsLeft = b - 1
	Fn5095(m, g)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aT&64 != 0 {
		goto L
	}
	I = 262
M:
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	goto H
F:
	H = 6
	goto G
L:
	I = 6
	goto M
I:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
J:
	L = 3
	goto K
r:
	O = 2
	goto s
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, r, s, G, H, I, j, J, K, t, L, N, O, d, P int32
	var Q, R, S, T, u, U, V, W, e, X, Y, Z, aa, ab, v, ac int32
	var ad, ae, f, af, ag, ah, ai, aj, ak, w, al, am, an, k, ao, l int32
	var x, ap, aq, ar, as, at, g, au, av, aw, ax, y, ay, az, aA, h int32
	var aB, aC, aD, aE, aF, z, aG, aH, aI, i, aJ, aK, aL, aM, A, B int32
	var aN, aO, aP, n, aQ, C, D, aR, aS, aT, o, p, q, aU, E, aV int32
	var aW, aX int32
	F = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, _consts[203])) = F
	c = 11253624
	r = *(*int32)(unsafe.Add(a, uint32(l0+-96)))
	if r == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[203]))
	G = *(*int32)(unsafe.Add(a, _consts[204]))
	if s != G {
		j = s
		goto e
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[203]))
	j = I
e:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	J = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = J + 16
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-79))))
	if K == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[203]))
	L = *(*int32)(unsafe.Add(a, _consts[204]))
	if t != L {
		d = t
		goto g
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[203]))
	d = O
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0+-84)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+-88)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+-80)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	S = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = S + 16
f:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-63))))
	if T == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[203]))
	U = *(*int32)(unsafe.Add(a, _consts[204]))
	if u != U {
		e = u
		goto i
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[203]))
	e = W
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0+-68)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+-72)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+-64)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	aa = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = aa + 16
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-111))))
	if ab == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, _consts[203]))
	ac = *(*int32)(unsafe.Add(a, _consts[204]))
	if v != ac {
		f = v
		goto k
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[203]))
	f = ae
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0+-116)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+-120)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+-112)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	ai = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = ai + 16
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+-48)))
	switch aj + -2 {
	case 0, 1:
		goto l
	default:
	case 5:
		goto m
	case 8, 9:
		goto n
	}
b:
	E = *(*int32)(unsafe.Add(a, _consts[202]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	aV = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aV - E) >> 4
	m.StepsLeft = b - 1
	aW = Fn3115(m, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		m.StepsLeft = b
		return aW
	}
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	aU = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = aU + 16
	goto b
n:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+-40)))
	if aM == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+-28)))
	if A == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, _consts[203]))
	aN = *(*int32)(unsafe.Add(a, _consts[204]))
	if B != aN {
		n = B
		goto p
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[203]))
	n = aP
p:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	aQ = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = aQ + 16
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0+-24)))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[203]))
	aR = *(*int32)(unsafe.Add(a, _consts[204]))
	if D != aR {
		o = D
		goto q
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, _consts[203]))
	o = aT
q:
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	p = 776
	q = o
	goto c
l:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-7))))
	if ax == 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, _consts[203]))
	ay = *(*int32)(unsafe.Add(a, _consts[204]))
	if y != ay {
		h = y
		goto s
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[203]))
	h = aA
s:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+-16)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+-8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	aE = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, _consts[203])) = aE + 16
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-23))))
	if aF == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[203]))
	aG = *(*int32)(unsafe.Add(a, _consts[204]))
	if z != aG {
		i = z
		goto t
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[203]))
	i = aI
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+-24)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+-32)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+-28)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	p = aJ
	q = i
	goto c
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+-24)))
	w = *(*int32)(unsafe.Add(a, _consts[203]))
	al = *(*int32)(unsafe.Add(a, _consts[204]))
	if w != al {
		k = w
		goto u
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[203]))
	k = an
u:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	ao = *(*int32)(unsafe.Add(a, _consts[203]))
	l = ao + 16
	*(*int32)(unsafe.Add(a, _consts[203])) = l
	x = l0 + -32
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ap == 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-31))))
	if aq == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[204]))
	if l != ar {
		g = l
		goto v
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[203]))
	g = at
v:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	av = *(*int32)(unsafe.Add(a, uint32(l0+-40)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+-36)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	p = au
	q = g
	goto c
}
func Fn6510(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, L, N, d, u, O, P, Q, v, R, S, r, e, T, h int32
	var U, V, W, X, s, Y, Z, aa, f, ab, ac, l, n, w, i, j int32
	var ad, x, y, ae, g, af, ag, z, ah, ai, A, aj, ak, al, B, C int32
	var D, am, o, an, ao, p, ap, aq, k, ar, as, at, t, au, av, aw int32
	var E, q, ax, ay, F, az, aA, aB, G, aC, H, aD, aE, aF, I, aG int32
	var J, aH, aI int32
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = d + -4168
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(O) < 1073741824 {
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn121(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = P
d:
	m.StepsLeft = b - 1
	e = Fn5221(m, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn6478(m, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if V&64 != 0 {
		s = 6
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	s = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	Y = *(*int32)(unsafe.Add(a, _consts[205]))
	m.StepsLeft = b - 1
	Fn6231(m, Y, 8487669, 8, e, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	if aa == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	f = Fn6458(m, u)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	g = ac
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if af&64 != 0 {
		z = 6
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
	z = 262
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	if f == 0 {
		goto b
	}
o:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ah&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	A = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	ak = *(*int32)(unsafe.Add(a, _consts[205]))
	m.StepsLeft = b - 1
	Fn6231(m, ak, 8487690, 8, e, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	if B != 1 {
		E = B
		goto p
	}
	C = 2
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	if D == 0 {
		p = C
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if am != 9205972 {
		p = C
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if an&64 != 0 {
		p = 6
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
	p = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	ap = *(*int32)(unsafe.Add(a, _consts[210]))
	m.StepsLeft = b - 1
	Fn6231(m, ap, 8515707, 4, e, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ar&64 != 0 {
		t = 6
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
	t = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	au = *(*int32)(unsafe.Add(a, _consts[212]))
	m.StepsLeft = b - 1
	Fn6231(m, au, 8487678, 11, e, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	E = aw
p:
	if E != 2 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if ax&64 != 0 {
		F = 6
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ay + 1
	F = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	az = *(*int32)(unsafe.Add(a, _consts[214]))
	m.StepsLeft = b - 1
	Fn6231(m, az, 8492675, 8, e, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4060))))
	G = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	aC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aC&64 != 0 {
		goto t
	}
	H = 262
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	aD = *(*int32)(unsafe.Add(a, _consts[214]))
	m.StepsLeft = b - 1
	Fn6231(m, aD, 8441197, 9, e, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4059))))
	I = *(*int32)(unsafe.Add(a, uint32(aF<<2)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	aG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if aG&64 != 0 {
		goto v
	}
	J = 262
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	aH = *(*int32)(unsafe.Add(a, _consts[214]))
	m.StepsLeft = b - 1
	Fn6231(m, aH, 8482423, 9, e, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto i
a:
	m.StepsLeft = b
	return
j:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if v != 0 {
		r = v
		goto d
	}
	m.StepsLeft = b - 1
	R = Fn3113(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
	goto d
k:
	X = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	s = 6
	goto e
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		g = l
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(w) <= uint32(n) {
		g = l
		goto f
	}
	i = w + (n ^ -1)
	m.StepsLeft = b - 1
	j = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	x = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	y = j + 16
	if i == x {
		goto x
	}
	base.MemoryCopy(m, y, l+n+17, i)
x:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto o
q:
	at = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	t = 6
	goto g
t:
	H = 6
	goto u
v:
	J = 6
	goto w
}
func Fn6609(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, c, an, aN, aO, aP, aQ, aR, ao, aS, aT, aU, aV, aW, d, r int32
	var aX, s, F, aY, aZ, t, G, a0, a1, u, n, g, H, a2, ap, v int32
	var I, a3, a4, w, J, a5, a6, o, a7, K, a8, a9, aq, L, ar, N int32
	var h, O, ba, as, x, P, bb, bc, y, Q, bd, be, z, at, A, p int32
	var bf, bg, au, bh, bi, bj, B, bk, R, av, bl, bm, bn, S, bo, T int32
	var bp, U, bq, br, V, aw, bs, bt, bu, W, bv, X, bw, Y, bx, by int32
	var Z, ax, bz, bA, ay, i, j, aa, bB, az, C, ab, bC, bD, D, ac int32
	var bE, bF, k, ad, ae, aA, bG, bH, af, ag, aB, bI, bJ, ah, bK, ai int32
	var aC, aj, bL, ak, bM, aD, bN, aE, aF, aG, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, al, bZ, b0, b1, e, f, b2, b3, q, b4, b5 int32
	var l, b6, aH, aI, aJ, aK, b7, b8, am, b9, E, ca, aL int32
	_ = a7
	aM = m.G0
	c = aM - 64
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aN == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	m.G0 = c + 64
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	aP = Fn1562(m)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aP
	m.StepsLeft = b - 1
	Fn5447(m, c+16, 2)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aT = 14968
	*(*uint16)(unsafe.Add(a, uint32(ao+aS)+16)) = uint16(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = 2
	aV = *(*int32)(unsafe.Add(a, uint32(an+-40)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	m.StepsLeft = b - 1
	Fn1554(m, c+16, c+32, c+24)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = an + -64
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aX&4 == 0 {
		goto u
	}
	s = 0
	F = 8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == s {
		u = r
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+F))))
	if aZ == 0 {
		goto w
	}
	u = s
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = u
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if uint32(g) < uint32(n) {
		goto y
	}
	H = g
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = a2 & 4
	if ap != 0 {
		goto A
	}
	v = g
	I = g*24 + 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == v {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+I))))
	if a4 != 0 {
		o = v
		goto h
	}
	v = v + 1
	I = I + 24
	goto B
a:
	m.StepsLeft = b
	return
u:
	t = 0
	G = 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == t {
		u = r
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+G))))
	if a1 == 0 {
		goto D
	}
	u = t
	goto b
w:
	s = s + 1
	F = F + 16
	goto v
D:
	t = t + 1
	G = G + 24
	goto C
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai != 0 {
		goto F
	}
	ak = 2
G:
	m.StepsLeft = b - 1
	Fn5447(m, c+16, ak)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = aD
	aF = ak
	aG = bN
H:
	bO = 14957
	*(*uint16)(unsafe.Add(a, uint32(aE+aG)+16)) = uint16(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aF
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bR = Fn3115(m, bQ)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bT = Fn5221(m, bR)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bT
	m.StepsLeft = b - 1
	Fn1554(m, c+16, c+48, c+24)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1563(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if al == 0 {
		goto I
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(al+bZ)+16)) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(f) < uint32(b1) {
		goto J
	}
	E = e
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	ca = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ca&64 != 0 {
		goto K
	}
	aL = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL
	goto f
j:
	if ar == 3 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if uint32(h) < uint32(N) {
		goto M
	}
	O = h
N:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	as = ba & 4
	if as == 0 {
		goto O
	}
	x = h
	P = h<<4 | 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == x {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+P))))
	if bc != 0 {
		z = x
		goto k
	}
	x = x + 1
	P = P + 16
	goto P
y:
	H = n
	goto z
g:
	ar = 3
	goto j
h:
	a7 = base.B2i32(uint32(n) <= uint32(o))
	if uint32(n) <= uint32(o) {
		goto Q
	}
	K = 2
R:
	if ap != 0 {
		L = K
		goto l
	}
	if uint32(n) <= uint32(o) {
		L = K
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+o*24)+20))
	if a9 != 0 {
		goto S
	}
	aq = 2
T:
	L = aq
l:
	ar = L
	goto j
A:
	w = g
	J = g<<4 | 8
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == w {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+J))))
	if a6 != 0 {
		o = w
		goto h
	}
	w = w + 1
	J = J + 16
	goto U
Q:
	K = 3
	goto R
S:
	aq = 1
	goto T
V:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bk
	R = *(*int32)(unsafe.Add(a, uint32(B)+8))
	av = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	bl = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if av&65280 == 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bm + 1
W:
	m.StepsLeft = b - 1
	Fn1554(m, c+16, c+48, c+24)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S != 0 {
		goto X
	}
	U = 1
Y:
	m.StepsLeft = b - 1
	Fn5447(m, c+16, U)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = U
	aw = br
Z:
	bs = 44
	*(*uint8)(unsafe.Add(a, uint32(aw+V+15))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = V
	m.StepsLeft = b - 1
	Fn1554(m, c+16, c, c+24)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if W != 0 {
		goto aa
	}
	Y = 1
ab:
	m.StepsLeft = b - 1
	Fn5447(m, c+16, Y)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y
	ax = by
ac:
	bz = 59
	*(*uint8)(unsafe.Add(a, uint32(ax+Z+15))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = Z
	ay = c + 28
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(j) < uint32(i) {
		goto ad
	}
	aa = j
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = bB & 4
	if az == 0 {
		goto af
	}
	C = j
	ab = j<<4 | 8
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == C {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+ab))))
	if bD != 0 {
		k = C
		goto m
	}
	C = C + 1
	ab = ab + 16
	goto ag
e:
	if A != 0 {
		goto V
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == 0 {
		goto ah
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bf&64 != 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	au = bg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn5416(m, p)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1563(m, bi)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
M:
	O = N
	goto N
c:
	A = 0
	goto e
k:
	if uint32(N) <= uint32(z) {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if as == 0 {
		goto ai
	}
	A = at + z<<4
	goto e
O:
	y = h
	Q = h*24 + 8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == y {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+Q))))
	if be != 0 {
		z = y
		goto k
	}
	y = y + 1
	Q = Q + 24
	goto aj
ai:
	A = at + z*24
	goto e
X:
	bo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = bo + 1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(T) < uint32(bp) {
		V = T
		aw = S
		goto Z
	}
	U = T
	goto Y
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = bv + 1
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(X) < uint32(bw) {
		Z = X
		ax = W
		goto ac
	}
	Y = X
	goto ab
o:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto x
ad:
	aa = i
	goto ae
d:
	goto o
m:
	if uint32(i) <= uint32(k) {
		goto d
	}
	if az == 0 {
		goto ak
	}
	ad = k
	ae = k<<4 + 24
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i+-1 == ad {
		goto p
	}
	aA = ad + 1
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+ae))))
	if bH == 0 {
		ad = aA
		ae = ae + 16
		goto al
	}
	ah = aA
q:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ah
	goto o
af:
	D = j
	ac = j*24 + 8
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == D {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+ac))))
	if bF != 0 {
		k = D
		goto m
	}
	D = D + 1
	ac = ac + 24
	goto am
p:
	ah = i
	goto q
ak:
	af = k
	ag = k*24 + 32
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i+-1 == af {
		goto p
	}
	aB = af + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+ag))))
	if bJ == 0 {
		af = aB
		ag = ag + 24
		goto an
	}
	ah = aB
	goto q
F:
	aC = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = aC + 2
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aj) < uint32(bL) {
		aE = ai
		aF = aj
		aG = aC
		goto H
	}
	ak = aj
	goto G
I:
	b9 = *(*int32)(unsafe.Add(a, _consts[139]))
	E = b9
	goto i
J:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b2&64 != 0 {
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b3 != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	q = Fn5417(m, e, f&-8+24)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b5 & -513
	am = q
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	E = am
	goto i
r:
	m.StepsLeft = b - 1
	l = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(f) < uint32(aH) {
		goto ao
	}
	aI = aH
ap:
	aJ = aI + 1
	if aJ == 0 {
		goto aq
	}
	aK = 16
	base.MemoryCopy(m, l+aK, e+aK, aJ)
aq:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b7&64 != 0 {
		am = l
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + -1
	am = l
	goto s
ao:
	aI = f
	goto ap
K:
	aL = 6
	goto L
}
func Fn7237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var A, B, r, c, b, p, ac, ad, ae, C, af, ag, ah, q, k, D int32
	var g, s, ai, aj, l, E, F, G, H, I, h, n, t, o, J, K int32
	var d, L, N, ak, al, am, an, u, v, O, ao, e, P, Q, w, R int32
	var S, T, ap, x, U, V, j, y, W, X, Y, aq, z, i, ar, Z int32
	var aa, ab int32
	_, _, _, _ = ad, ag, ai, al
	A = -8
	B = 15
	r = l0 + (A-l0)&B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l2 | 3
	c = l1 + (A-l1)&B
	b = r + l2
	p = c - b
	ac = *(*int32)(unsafe.Add(a, _consts[216]))
	if c != ac {
		goto f
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = b
	ae = *(*int32)(unsafe.Add(a, _consts[217]))
	C = ae + p
	*(*int32)(unsafe.Add(a, _consts[217])) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C | 1
b:
	m.StepsLeft = f
	return r + 8
f:
	af = *(*int32)(unsafe.Add(a, _consts[218]))
	if c == af {
		ag = 0
		*(*int32)(unsafe.Add(a, _consts[218])) = b
		ah = *(*int32)(unsafe.Add(a, _consts[219]))
		q = ah + p
		*(*int32)(unsafe.Add(a, _consts[219])) = q
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = q | 1
		*(*int32)(unsafe.Add(a, uint32(b+q))) = q
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&3 != 1 {
		e = p
		P = k
		Q = c
		goto g
	}
	D = k & -8
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(k) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != s {
		goto i
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = aj & base.I32_rotl(int32(-2), int32(uint32(k)>>3))
a:
	O = c + D
	ao = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e = D + p
	P = ao
	Q = O
g:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	if 255 < uint32(e) {
		goto j
	}
	w = e & 248
	R = w + 28037188
	S = *(*int32)(unsafe.Add(a, _consts[220]))
	T = int32(1) << (uint(int32(uint32(e)>>3)) % 32)
	if S&T != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = int32(int64(S) | int64(T))
	x = R
l:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == c {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	d = g
c:
	if l == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	N = L << 2
	ak = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[222])))
	if c != ak {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[222]))) = d
	if d != 0 {
		goto d
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[223])) = am & base.I32_rotl(int32(-2), L)
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if F == 0 {
		goto o
	}
	H = F
	I = c + 20
p:
	n = H
	o = I
	h = n
	t = o
e:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if J != 0 {
		n = J
		o = h + 20
		h = n
		t = o
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if K != 0 {
		n = K
		o = h + 16
		h = n
		t = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	d = h
	goto c
q:
	d = 0
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G == 0 {
		goto q
	}
	H = G
	I = c + 16
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = d
r:
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = d
	goto a
n:
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != c {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
t:
	if d == 0 {
		goto a
	}
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = d
	goto t
j:
	if 16777215 < uint32(e) {
		j = 31
		goto u
	}
	U = base.I32_clz(int32(uint32(e) >> 8))
	V = 1
	j = int32(uint32(e)>>(uint(38-U)%32))&V | U<<(uint(V)%32) ^ 62
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	y = j << 2
	W = *(*int32)(unsafe.Add(a, _consts[223]))
	X = int32(1) << (uint(j) % 32)
	if W&X != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222]))) = b
	*(*int32)(unsafe.Add(a, _consts[223])) = int32(int64(W) | int64(X))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y + 28037452
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto b
k:
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221])))
	x = ap
	goto l
v:
	if j == 31 {
		goto w
	}
	Y = 25 - int32(uint32(j)>>1)
x:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222])))
	z = e << (uint(Y) % 32)
	i = aq
y:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ar&-8 == e {
		goto z
	}
	Z = i + int32(uint32(z)>>29)&4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if aa != 0 {
		z = z << 1
		i = aa
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto b
w:
	Y = 0
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	goto b
}
func Fn7241(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dX, dY, l, F, G, H, dZ, B, n, ag, aT, aa, d0, j, bF, aK int32
	var y, g, d1, I, aU, d2, d3, ah, bG, bH, bI, bJ, bK, J, ai, aV int32
	var aj, bL, bM, bN, bO, r, bP, bQ, d4, d5, d6, d7, aW, aX, c, o int32
	var ak, d8, d9, ea, bR, eb, bS, bT, ec, ed, aL, al, K, aY, ee, ef int32
	var am, bU, bV, bW, bX, bY, L, an, aZ, ao, bZ, b0, s, b1, b2, eg int32
	var eh, ei, ej, a0, a1, C, a2, b3, b4, b5, ek, a3, b6, b7, ab, a4 int32
	var b8, b9, ca, el, a5, N, em, cb, cc, cd, en, eo, ce, cf, ep, cg int32
	var ch, eq, er, ap, aM, ci, cj, a6, es, ck, cl, et, cm, cn, co, eu int32
	var aN, aq, ar, O, a7, ev, ew, as, cp, cq, cr, cs, ct, P, at, a8 int32
	var au, cu, cv, t, cw, cx, ex, ey, ez, eA, a9, ba, cy, cz, eB, bb int32
	var ac, cA, eC, k, cB, aO, z, h, eD, Q, bc, eE, eF, av, cC, cD int32
	var cE, cF, cG, R, aw, bd, ax, cH, cI, cJ, cK, u, cL, cM, eG, eH int32
	var eI, eJ, be, bf, d, p, ay, eK, eL, eM, cN, eN, cO, cP, eO, eP int32
	var aP, az, S, bg, eQ, eR, aA, cQ, cR, cS, cT, cU, T, aB, bh, aC int32
	var cV, cW, v, cX, cY, eS, eT, eU, eV, bi, bj, D, bk, cZ, c0, c1 int32
	var eW, bl, c2, c3, ad, bm, c4, c5, c6, eX, bn, U, eY, c7, c8, c9 int32
	var bo, da, db, dc, bp, dd, aQ, bq, br, i, aR, f, eZ, A, e0, V int32
	var bs, e1, e2, aD, de, df, dg, dh, di, W, aE, bt, aF, dj, dk, dl int32
	var dm, w, dn, do, e3, e4, e5, e6, bu, bv, q, e, ae, e7, e8, e9 int32
	var dp, fa, dq, dr, fb, fc, aS, aG, X, bw, fd, fe, aH, ds, dt, du int32
	var dv, dw, Y, aI, bx, aJ, dx, dy, x, dz, dA, ff, fg, fh, fi, by int32
	var bz, E, bA, dB, dC, dD, fj, bB, dE, dF, af, bC, dG, dH, dI, fk int32
	var bD, Z, fl, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, fm, fn int32
	var dU, dV, dW, bE int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d2, d5, d9, ec, ee, eh, ep, eu, ev, ey, eE, eH, eL, eO, eQ, eT
	_, _, _, _, _, _, _ = e1, e4, e8, fb, fd, fg, fm
	if l0 == 0 {
		m.StepsLeft = b - 1
		dX = Fn7236(m, l1)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return dX
	}
	if !(uint32(l1) < 4294967232) {
		dY = 0
		*(*int32)(unsafe.Add(a, _consts[137])) = 48
		m.StepsLeft = b
		return dY
	}
	if uint32(l1) < 11 {
		goto N
	}
	l = (l1 + 19) & -16
O:
	F = l0 + -4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = G & -8
	if G&3 != 0 {
		goto P
	}
	if uint32(l) < 256 {
		goto j
	}
	if uint32(H) <= uint32(l) {
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[224]))
	if uint32(H-l) <= uint32(dZ<<1) {
		bE = l0
		goto m
	}
j:
	m.StepsLeft = b - 1
	bo = Fn7236(m, l1)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto Q
	}
	m.StepsLeft = b
	return 0
N:
	l = 16
	goto O
m:
	m.StepsLeft = b
	return bE
P:
	B = l0 + -8
	n = B + H
	if uint32(H) < uint32(l) {
		goto R
	}
	ag = H - l
	if uint32(ag) < 16 {
		bE = l0
		goto m
	}
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&aT | 2
	aa = B + l
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ag | 3
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d0 | aT
	j = aa + ag
	bF = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bF&aT != 0 {
		c = aa
		o = ag
		goto a
	}
	if bF&2 == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = aK + ag
	g = aa - aK
	d1 = *(*int32)(unsafe.Add(a, _consts[218]))
	if g == d1 {
		goto S
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 255 < uint32(aK) {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I != aU {
		goto U
	}
	d2 = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = d3 & base.I32_rotl(int32(-2), int32(uint32(aK)>>3))
	c = g
	o = y
a:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ak&2 != 0 {
		goto V
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[216]))
	if j != d8 {
		goto W
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = c
	ea = *(*int32)(unsafe.Add(a, _consts[217]))
	bR = ea + o
	*(*int32)(unsafe.Add(a, _consts[217])) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR | 1
	eb = *(*int32)(unsafe.Add(a, _consts[218]))
	if c != eb {
		goto n
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[219])) = bS
	*(*int32)(unsafe.Add(a, _consts[218])) = bS
d:
	m.StepsLeft = b
	return l0
R:
	en = *(*int32)(unsafe.Add(a, _consts[216]))
	if n != en {
		goto X
	}
	eo = *(*int32)(unsafe.Add(a, _consts[217]))
	ce = eo + H
	if uint32(ce) <= uint32(l) {
		goto j
	}
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&cf | 2
	ep = 0
	cg = B + l
	*(*int32)(unsafe.Add(a, _consts[216])) = cg
	ch = ce - l
	*(*int32)(unsafe.Add(a, _consts[217])) = ch
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ch | cf
	m.StepsLeft = b
	return l0
n:
	goto d
o:
	if ah == 0 {
		c = g
		o = y
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = bP << 2
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[222])))
	if g != d4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[222]))) = r
	if r != 0 {
		goto v
	}
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[223])) = d6 & base.I32_rotl(int32(-2), bP)
	c = g
	o = y
	goto a
Z:
	r = 0
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = I
	c = g
	o = y
	goto a
S:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bO = 3
	if bN&bO != bO {
		c = g
		o = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bN & -2
	*(*int32)(unsafe.Add(a, _consts[219])) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y | 1
	goto d
T:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if I != g {
		bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(bG)+12)) = I
		*(*int32)(unsafe.Add(a, uint32(I)+8)) = bG
		r = I
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bH == 0 {
		goto aa
	}
	bJ = bH
	bK = g + 20
ab:
	ai = bJ
	aj = bK
	J = ai
	aV = aj
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if bL != 0 {
		ai = bL
		aj = J + 20
		J = ai
		aV = aj
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bM != 0 {
		ai = bM
		aj = J + 16
		J = ai
		aV = aj
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	r = J
	goto o
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bI == 0 {
		goto Z
	}
	bJ = bI
	bK = g + 16
	goto ab
v:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ah
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aW == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+24)) = r
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aX == 0 {
		c = g
		o = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = r
	c = g
	o = y
	goto a
Y:
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if d7 != g {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = r
ae:
	if r == 0 {
		c = g
		o = y
		goto a
	}
	goto v
ad:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = r
	goto ae
x:
	if 255 < uint32(C) {
		goto af
	}
	a2 = C & 248
	b3 = a2 + 28037188
	b4 = *(*int32)(unsafe.Add(a, _consts[220]))
	b5 = int32(1) << (uint(int32(uint32(C)>>3)) % 32)
	if b4&b5 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = int32(int64(b4) | int64(b5))
	a3 = b3
ah:
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[221]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c+al))) = al
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al | 1
	if c != bT {
		C = al
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[219])) = al
	goto d
p:
	if am == 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b2 = b1 << 2
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[222])))
	if j != eg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[222]))) = s
	if s != 0 {
		goto y
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[223])) = ei & base.I32_rotl(int32(-2), b1)
	goto e
aj:
	s = 0
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak & -2
	*(*int32)(unsafe.Add(a, uint32(c+o))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o | 1
	C = o
	goto x
W:
	bT = *(*int32)(unsafe.Add(a, _consts[218]))
	if j == bT {
		ec = 0
		*(*int32)(unsafe.Add(a, _consts[218])) = c
		ed = *(*int32)(unsafe.Add(a, _consts[219]))
		aL = ed + o
		*(*int32)(unsafe.Add(a, _consts[219])) = aL
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL | 1
		*(*int32)(unsafe.Add(a, uint32(c+aL))) = aL
		goto d
	}
	al = ak&-8 + o
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 255 < uint32(ak) {
		goto ak
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if K != aY {
		goto al
	}
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = ef & base.I32_rotl(int32(-2), int32(uint32(ak)>>3))
	goto e
ak:
	am = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if K == j {
		goto am
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bU
	s = K
	goto p
al:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = K
	goto e
am:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if bV == 0 {
		goto an
	}
	bX = bV
	bY = j + 20
ao:
	an = bX
	ao = bY
	L = an
	aZ = ao
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bZ != 0 {
		an = bZ
		ao = L + 20
		L = an
		aZ = ao
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b0 != 0 {
		an = b0
		ao = L + 16
		L = an
		aZ = ao
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	s = L
	goto p
an:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bW == 0 {
		goto aj
	}
	bX = bW
	bY = j + 16
	goto ao
y:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = am
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if a0 == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = s
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if a1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+24)) = s
	goto e
ai:
	ej = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if ej != j {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = s
ar:
	if s == 0 {
		goto e
	}
	goto y
aq:
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = s
	goto ar
af:
	if 16777215 < uint32(C) {
		ab = 31
		goto as
	}
	b6 = base.I32_clz(int32(uint32(C) >> 8))
	b7 = 1
	ab = int32(uint32(C)>>(uint(38-b6)%32))&b7 | b6<<(uint(b7)%32) ^ 62
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	a4 = ab << 2
	b8 = *(*int32)(unsafe.Add(a, _consts[223]))
	b9 = int32(1) << (uint(ab) % 32)
	if b8&b9 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[222]))) = c
	*(*int32)(unsafe.Add(a, _consts[223])) = int32(int64(b8) | int64(b9))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4 + 28037452
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto d
ag:
	ek = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[221])))
	a3 = ek
	goto ah
at:
	if ab == 31 {
		goto au
	}
	ca = 25 - int32(uint32(ab)>>1)
av:
	el = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[222])))
	a5 = C << (uint(ca) % 32)
	N = el
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if em&-8 == C {
		goto ax
	}
	cb = N + int32(uint32(a5)>>29)&4
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if cc != 0 {
		a5 = a5 << 1
		N = cc
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cb+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto d
au:
	ca = 0
	goto av
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	goto n
X:
	eq = *(*int32)(unsafe.Add(a, _consts[218]))
	if n != eq {
		goto ay
	}
	er = *(*int32)(unsafe.Add(a, _consts[219]))
	ap = er + H
	if uint32(ap) < uint32(l) {
		goto j
	}
	aM = ap - l
	if uint32(aM) < 16 {
		goto az
	}
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&ci | 2
	cj = B + l
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aM | ci
	a6 = B + ap
	*(*int32)(unsafe.Add(a, uint32(a6))) = aM
	es = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = es & -2
	cn = aM
	co = cj
aA:
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[218])) = co
	*(*int32)(unsafe.Add(a, _consts[219])) = cn
	m.StepsLeft = b
	return l0
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aN&2 != 0 {
		goto j
	}
	aq = aN&-8 + H
	if uint32(aq) < uint32(l) {
		goto j
	}
	ar = aq - l
	O = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 255 < uint32(aN) {
		goto aB
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if O != a7 {
		goto aC
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = ew & base.I32_rotl(int32(-2), int32(uint32(aN)>>3))
k:
	if 15 < uint32(ar) {
		goto aD
	}
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G&cy | aq | 2
	cz = B + aq
	eB = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = eB | cy
	m.StepsLeft = b
	return l0
az:
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G&ck | ap | 2
	cl = B + ap
	et = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = et | ck
	cm = 0
	cn = cm
	co = cm
	goto aA
aB:
	as = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if O == n {
		goto aE
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cp
	t = O
A:
	if as == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cx = cw << 2
	ex = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[222])))
	if n != ex {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[222]))) = t
	if t != 0 {
		goto B
	}
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[223])) = ez & base.I32_rotl(int32(-2), cw)
	goto k
aC:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = O
	goto k
aE:
	cq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if cq == 0 {
		goto aG
	}
	cs = cq
	ct = n + 20
aH:
	at = cs
	au = ct
	P = at
	a8 = au
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if cu != 0 {
		at = cu
		au = P + 20
		P = at
		a8 = au
		goto C
	}
	cv = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if cv != 0 {
		at = cv
		au = P + 16
		P = at
		a8 = au
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	t = P
	goto A
aI:
	t = 0
	goto A
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cr == 0 {
		goto aI
	}
	cs = cr
	ct = n + 16
	goto aH
B:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = as
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a9 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = t
aJ:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ba == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = t
	goto k
aF:
	eA = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if eA != n {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = t
aL:
	if t == 0 {
		goto k
	}
	goto B
aK:
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = t
	goto aL
aD:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = l | G&bb | 2
	ac = B + l
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ar | 3
	cA = B + aq
	eC = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = eC | bb
	k = ac + ar
	cB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if cB&bb != 0 {
		d = ac
		p = ar
		goto b
	}
	if cB&2 == 0 {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = aO + ar
	h = ac - aO
	eD = *(*int32)(unsafe.Add(a, _consts[218]))
	if h == eD {
		goto aM
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 255 < uint32(aO) {
		goto aN
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Q != bc {
		goto aO
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = eF & base.I32_rotl(int32(-2), int32(uint32(aO)>>3))
	d = h
	p = z
b:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ay&2 != 0 {
		goto aP
	}
	eK = *(*int32)(unsafe.Add(a, _consts[216]))
	if k != eK {
		goto aQ
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = d
	eM = *(*int32)(unsafe.Add(a, _consts[217]))
	cN = eM + p
	*(*int32)(unsafe.Add(a, _consts[217])) = cN
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cN | 1
	eN = *(*int32)(unsafe.Add(a, _consts[218]))
	if d != eN {
		goto q
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[219])) = cO
	*(*int32)(unsafe.Add(a, _consts[218])) = cO
f:
	m.StepsLeft = b
	return l0
q:
	goto f
r:
	if av == 0 {
		d = h
		p = z
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cM = cL << 2
	eG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[222])))
	if h != eG {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[222]))) = u
	if u != 0 {
		goto D
	}
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[223])) = eI & base.I32_rotl(int32(-2), cL)
	d = h
	p = z
	goto b
aS:
	u = 0
	goto r
aO:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = Q
	d = h
	p = z
	goto b
aM:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cK = 3
	if cJ&cK != cK {
		d = h
		p = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cJ & -2
	*(*int32)(unsafe.Add(a, _consts[219])) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z | 1
	goto f
aN:
	av = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if Q != h {
		cC = *(*int32)(unsafe.Add(a, uint32(h)+8))
		*(*int32)(unsafe.Add(a, uint32(cC)+12)) = Q
		*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cC
		u = Q
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cD == 0 {
		goto aT
	}
	cF = cD
	cG = h + 20
aU:
	aw = cF
	ax = cG
	R = aw
	bd = ax
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if cH != 0 {
		aw = cH
		ax = R + 20
		R = aw
		bd = ax
		goto E
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cI != 0 {
		aw = cI
		ax = R + 16
		R = aw
		bd = ax
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	u = R
	goto r
aT:
	cE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cE == 0 {
		goto aS
	}
	cF = cE
	cG = h + 16
	goto aU
D:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = av
	be = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if be == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = u
aV:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bf == 0 {
		d = h
		p = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+24)) = u
	d = h
	p = z
	goto b
aR:
	eJ = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if eJ != h {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = u
aX:
	if u == 0 {
		d = h
		p = z
		goto b
	}
	goto D
aW:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = u
	goto aX
F:
	if 255 < uint32(D) {
		goto aY
	}
	bk = D & 248
	cZ = bk + 28037188
	c0 = *(*int32)(unsafe.Add(a, _consts[220]))
	c1 = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if c0&c1 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = int32(int64(c0) | int64(c1))
	bl = cZ
a0:
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[221]))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d+az))) = az
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = az | 1
	if d != cP {
		D = az
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[219])) = az
	goto f
s:
	if aA == 0 {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cY = cX << 2
	eS = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[222])))
	if k != eS {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[222]))) = v
	if v != 0 {
		goto G
	}
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[223])) = eU & base.I32_rotl(int32(-2), cX)
	goto g
a2:
	v = 0
	goto s
aP:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ay & -2
	*(*int32)(unsafe.Add(a, uint32(d+p))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p | 1
	D = p
	goto F
aQ:
	cP = *(*int32)(unsafe.Add(a, _consts[218]))
	if k == cP {
		eO = 0
		*(*int32)(unsafe.Add(a, _consts[218])) = d
		eP = *(*int32)(unsafe.Add(a, _consts[219]))
		aP = eP + p
		*(*int32)(unsafe.Add(a, _consts[219])) = aP
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP | 1
		*(*int32)(unsafe.Add(a, uint32(d+aP))) = aP
		goto f
	}
	az = ay&-8 + p
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 255 < uint32(ay) {
		goto a3
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if S != bg {
		goto a4
	}
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = eR & base.I32_rotl(int32(-2), int32(uint32(ay)>>3))
	goto g
a3:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if S == k {
		goto a5
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = cQ
	v = S
	goto s
a4:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = S
	goto g
a5:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if cR == 0 {
		goto a6
	}
	cT = cR
	cU = k + 20
a7:
	aB = cT
	aC = cU
	T = aB
	bh = aC
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cV != 0 {
		aB = cV
		aC = T + 20
		T = aB
		bh = aC
		goto H
	}
	cW = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cW != 0 {
		aB = cW
		aC = T + 16
		T = aB
		bh = aC
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	v = T
	goto s
a6:
	cS = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cS == 0 {
		goto a2
	}
	cT = cS
	cU = k + 16
	goto a7
G:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aA
	bi = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bi == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+24)) = v
a8:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bj == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+24)) = v
	goto g
a1:
	eV = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if eV != k {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = v
ba:
	if v == 0 {
		goto g
	}
	goto G
a9:
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = v
	goto ba
aY:
	if 16777215 < uint32(D) {
		ad = 31
		goto bb
	}
	c2 = base.I32_clz(int32(uint32(D) >> 8))
	c3 = 1
	ad = int32(uint32(D)>>(uint(38-c2)%32))&c3 | c2<<(uint(c3)%32) ^ 62
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bm = ad << 2
	c4 = *(*int32)(unsafe.Add(a, _consts[223]))
	c5 = int32(1) << (uint(ad) % 32)
	if c4&c5 != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[222]))) = d
	*(*int32)(unsafe.Add(a, _consts[223])) = int32(int64(c4) | int64(c5))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bm + 28037452
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	goto f
aZ:
	eW = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[221])))
	bl = eW
	goto a0
bc:
	if ad == 31 {
		goto bd
	}
	c6 = 25 - int32(uint32(ad)>>1)
be:
	eX = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[222])))
	bn = D << (uint(c6) % 32)
	U = eX
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if eY&-8 == D {
		goto bg
	}
	c7 = U + int32(uint32(bn)>>29)&4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+16))
	if c8 != 0 {
		bn = bn << 1
		U = c8
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c7+16))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d
	goto f
bd:
	c6 = 0
	goto be
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(c9)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c9
	goto q
Q:
	da = *(*int32)(unsafe.Add(a, uint32(F)))
	if da&3 != 0 {
		goto bh
	}
	db = -8
bi:
	dc = db + da&-8
	if uint32(dc) < uint32(l1) {
		goto bj
	}
	bp = l1
bk:
	if bp == 0 {
		goto bl
	}
	base.MemoryCopy(m, bo, l0, bp)
bl:
	if l0 == 0 {
		goto h
	}
	dd = -8
	aQ = l0 + dd
	bq = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	br = bq & dd
	i = aQ + br
	if bq&1 != 0 {
		q = br
		e = aQ
		goto c
	}
	if bq&2 == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aQ - aR
	eZ = *(*int32)(unsafe.Add(a, _consts[225]))
	if uint32(f) < uint32(eZ) {
		goto h
	}
	A = aR + br
	e0 = *(*int32)(unsafe.Add(a, _consts[218]))
	if f == e0 {
		goto bm
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 255 < uint32(aR) {
		goto bn
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if V != bs {
		goto bo
	}
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = e2 & base.I32_rotl(int32(-2), int32(uint32(aR)>>3))
	q = A
	e = f
c:
	if uint32(i) <= uint32(e) {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ae&1 == 0 {
		goto h
	}
	if ae&2 != 0 {
		goto bp
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[216]))
	if i != e7 {
		goto bq
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = e
	e9 = *(*int32)(unsafe.Add(a, _consts[217]))
	dp = e9 + q
	*(*int32)(unsafe.Add(a, _consts[217])) = dp
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dp | 1
	fa = *(*int32)(unsafe.Add(a, _consts[218]))
	if e != fa {
		goto h
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[219])) = dq
	*(*int32)(unsafe.Add(a, _consts[218])) = dq
l:
	bE = bo
	goto m
bh:
	db = -4
	goto bi
bj:
	bp = dc
	goto bk
h:
	goto l
t:
	if aD == 0 {
		q = A
		e = f
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	do = dn << 2
	e3 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[222])))
	if f != e3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[222]))) = w
	if w != 0 {
		goto I
	}
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[223])) = e5 & base.I32_rotl(int32(-2), dn)
	q = A
	e = f
	goto c
bs:
	w = 0
	goto t
bo:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = V
	q = A
	e = f
	goto c
bm:
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dm = 3
	if dl&dm != dm {
		q = A
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dl & -2
	*(*int32)(unsafe.Add(a, _consts[219])) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | 1
	goto l
bn:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if V != f {
		de = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(de)+12)) = V
		*(*int32)(unsafe.Add(a, uint32(V)+8)) = de
		w = V
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if df == 0 {
		goto bt
	}
	dh = df
	di = f + 20
bu:
	aE = dh
	aF = di
	W = aE
	bt = aF
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if dj != 0 {
		aE = dj
		aF = W + 20
		W = aE
		bt = aF
		goto J
	}
	dk = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if dk != 0 {
		aE = dk
		aF = W + 16
		W = aE
		bt = aF
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	w = W
	goto t
bt:
	dg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if dg == 0 {
		goto bs
	}
	dh = dg
	di = f + 16
	goto bu
I:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = aD
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bu == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+24)) = w
bv:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bv == 0 {
		q = A
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = w
	q = A
	e = f
	goto c
br:
	e6 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if e6 != f {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = w
bx:
	if w == 0 {
		q = A
		e = f
		goto c
	}
	goto I
bw:
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = w
	goto bx
K:
	if 255 < uint32(E) {
		goto by
	}
	bA = E & 248
	dB = bA + 28037188
	dC = *(*int32)(unsafe.Add(a, _consts[220]))
	dD = int32(1) << (uint(int32(uint32(E)>>3)) % 32)
	if dC&dD != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, _consts[220])) = int32(int64(dC) | int64(dD))
	bB = dB
bA:
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[221]))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bB
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(e+aG))) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG | 1
	if e != dr {
		E = aG
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[219])) = aG
	goto l
u:
	if aH == 0 {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dA = dz << 2
	ff = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[222])))
	if i != ff {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[222]))) = x
	if x != 0 {
		goto L
	}
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[223]))
	*(*int32)(unsafe.Add(a, _consts[223])) = fh & base.I32_rotl(int32(-2), dz)
	goto i
bC:
	x = 0
	goto u
bp:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ae & -2
	*(*int32)(unsafe.Add(a, uint32(e+q))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q | 1
	E = q
	goto K
bq:
	dr = *(*int32)(unsafe.Add(a, _consts[218]))
	if i == dr {
		fb = 0
		*(*int32)(unsafe.Add(a, _consts[218])) = e
		fc = *(*int32)(unsafe.Add(a, _consts[219]))
		aS = fc + q
		*(*int32)(unsafe.Add(a, _consts[219])) = aS
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = aS | 1
		*(*int32)(unsafe.Add(a, uint32(e+aS))) = aS
		goto l
	}
	aG = ae&-8 + q
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 255 < uint32(ae) {
		goto bD
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if X != bw {
		goto bE
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[220]))
	*(*int32)(unsafe.Add(a, _consts[220])) = fe & base.I32_rotl(int32(-2), int32(uint32(ae)>>3))
	goto i
bD:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if X == i {
		goto bF
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ds
	x = X
	goto u
bE:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = X
	goto i
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if dt == 0 {
		goto bG
	}
	dv = dt
	dw = i + 20
bH:
	aI = dv
	aJ = dw
	Y = aI
	bx = aJ
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if dx != 0 {
		aI = dx
		aJ = Y + 20
		Y = aI
		bx = aJ
		goto M
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if dy != 0 {
		aI = dy
		aJ = Y + 16
		Y = aI
		bx = aJ
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	x = Y
	goto u
bG:
	du = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if du == 0 {
		goto bC
	}
	dv = du
	dw = i + 16
	goto bH
L:
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = aH
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if by == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = x
bI:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bz == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+24)) = x
	goto i
bB:
	fi = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fi != i {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = x
bK:
	if x == 0 {
		goto i
	}
	goto L
bJ:
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = x
	goto bK
by:
	if 16777215 < uint32(E) {
		af = 31
		goto bL
	}
	dE = base.I32_clz(int32(uint32(E) >> 8))
	dF = 1
	af = int32(uint32(E)>>(uint(38-dE)%32))&dF | dE<<(uint(dF)%32) ^ 62
bL:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	bC = af << 2
	dG = *(*int32)(unsafe.Add(a, _consts[223]))
	dH = int32(1) << (uint(af) % 32)
	if dG&dH != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[222]))) = e
	*(*int32)(unsafe.Add(a, _consts[223])) = int32(int64(dG) | int64(dH))
	dL = 8
	dM = 24
	dN = bC + 28037452
bN:
	dP = dL
	dQ = dM
	dR = e
	dS = e
	dT = dN
bO:
	*(*int32)(unsafe.Add(a, uint32(e+dQ))) = dT
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dS
	*(*int32)(unsafe.Add(a, uint32(e+dP))) = dR
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[226]))
	dU = -1
	dV = fn + dU
	if dV != 0 {
		goto bP
	}
	dW = dU
bQ:
	*(*int32)(unsafe.Add(a, _consts[226])) = dW
	goto h
bz:
	fj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[221])))
	bB = fj
	goto bA
bR:
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(dO)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = e
	dP = 24
	dQ = 8
	dR = 0
	dS = Z
	dT = dO
	goto bO
bM:
	if af == 31 {
		goto bS
	}
	dI = 25 - int32(uint32(af)>>1)
bT:
	fk = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[222])))
	bD = E << (uint(dI) % 32)
	Z = fk
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if fl&-8 == E {
		goto bR
	}
	dJ = Z + int32(uint32(bD)>>29)&4
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	if dK != 0 {
		bD = bD << 1
		Z = dK
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dJ+16))) = e
	dL = 8
	dM = 24
	dN = Z
	goto bN
bS:
	dI = 0
	goto bT
bP:
	dW = dV
	goto bQ
}
