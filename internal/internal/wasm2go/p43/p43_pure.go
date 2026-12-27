package p43

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p37"
	"unsafe"
)

func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, d, af, E, ag, ah, ai, l, aj, w, x, ak, al, F, k, n int32
	var G, f, b, H, h, am, y, an, I, j, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, s, o, p, J, K, L, ay, az, aA, aB, N, i int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, O, P, aK, aL, aM, z, A, aN int32
	var aO, aP, aQ, Q, R, S, T, B, C, aR, aS, aT, aU, aV, aW, D int32
	var U, V, aX, t, W, aY, aZ, a0, a1, e, g, a2, a3, a4, a5, a6 int32
	var X, u, Y, Z, aa, ab, ac, a7, a8, a9, ba, bb, q, r, bc, ad int32
	var bd, be, bf, v int32
	_, _, _, _, _ = ag, az, aF, a4, a8
	ae = m.G0
	d = ae - 16
	m.G0 = d
	if uint32(l2) <= 1 {
		goto o
	}
	m.StepsLeft = c - 1
	l = Fn5014(m, l2&-8+24)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	w = l + 16
	if l2 != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	x = l2 + w
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	F = l2
	k = w
	n = al
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch G - 10 {
	case 0:
		goto h
	case 1, 2:
		u = n
		goto c
	case 3:
		goto s
	default:
	}
	if G != 92 {
		u = n
		goto c
	}
	f = k
	b = k
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) < uint32(x) {
		goto u
	}
	y = b
v:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(an)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = y - I - 16
d:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if aa == 0 {
		goto w
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	m.StepsLeft = c - 1
	a8 = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+8, d+12, ac+16, a7)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4682(m, l0)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	r = Fn5014(m, q&-8+24)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	ad = r + 16
	if q != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ad))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	Fn4966(m, be)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	v = ab
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return v
o:
	if l2 == 0 {
		goto z
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch E - 10 {
	case 0, 3:
		goto A
	default:
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	goto d
A:
	ag = 13688864
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = ah + 1
	goto B
b:
	m.StepsLeft = c
	return 0
p:
	base.MemoryCopy(m, w, l1, l2)
	goto q
c:
	Y = 1
	Z = F - Y
	if Z != 0 {
		F = Z
		k = k + Y
		n = u
		goto r
	}
	goto d
h:
	X = n + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = X
	u = X
	goto c
s:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if a6 == 10 {
		u = n
		goto c
	}
	goto h
a:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch a2 - 10 {
	case 0:
		goto i
	default:
	case 3:
		goto C
	}
j:
	f = e + 1
	b = g
	goto t
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	U = 0
	if base.B2i32(base.B2i32(uint32((D-48)&255) < 10)|base.B2i32(uint32(D-97) < 6) == U)&base.B2i32(5 < uint32(D-65)) == U {
		goto D
	}
	a0 = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a1)
	e = h
	g = b + 2
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	e = f
	g = b + 1
	goto a
F:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch j - 101 {
	case 0:
		goto G
	case 1:
		goto H
	case 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 14, 18:
		goto f
	case 9:
		goto I
	case 13:
		goto J
	case 15:
		goto K
	case 16:
		goto L
	case 17:
		goto M
	case 19:
		goto k
	default:
	}
	switch j - 34 {
	case 0:
		goto l
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	switch j - 92 {
	case 0:
		goto g
	case 1, 2, 3:
		goto f
	case 4:
		goto l
	default:
	}
	if j == 88 {
		goto k
	}
f:
	if j&248 == 48 {
		goto N
	}
	aV = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aW)
	e = h
	g = b + 2
	goto a
u:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H != 92 {
		goto E
	}
	h = f + 1
	if uint32(h) < uint32(x) {
		goto F
	}
	am = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(am)
	y = b + 1
	goto v
L:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aw != 123 {
		goto O
	}
	s = 3
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = s + f
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = base.B2i32(p == 125)
	K = 0
	if J|base.B2i32(base.B2i32(uint32((p-48)&255) < 10)|base.B2i32(uint32(p-97) < 6) == K)&base.B2i32(5 < uint32(p-65)) == K {
		goto Q
	}
	L = 2
	if base.B2i32(p == 125)&base.B2i32(uint32(L) < uint32(s+J-L)) == 0 {
		goto R
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = N
	m.StepsLeft = c - 1
	i = Fn18568(m, f+3, N, 16)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if uint32(i) <= 1114111 {
		goto S
	}
T:
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = c - 1
	aF = Fn507(m, aE, 8683283, 0)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4682(m, l0)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = -1
	goto e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	e = h
	g = b + 1
	goto a
l:
	if j == l3&255 {
		goto g
	}
	au = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(av)
	e = h
	g = b + 2
	goto a
G:
	at = 27
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	e = h
	g = b + 1
	goto a
M:
	as = 11
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	e = h
	g = b + 1
	goto a
H:
	ar = 12
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ar)
	e = h
	g = b + 1
	goto a
K:
	aq = 9
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aq)
	e = h
	g = b + 1
	goto a
J:
	ap = 13
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ap)
	e = h
	g = b + 1
	goto a
I:
	ao = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ao)
	e = h
	g = b + 1
	goto a
O:
	ax = 30044
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ax)
	e = h
	g = b + 2
	goto a
Q:
	s = s + 1
	goto P
R:
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = c - 1
	az = Fn507(m, ay, 8702590, 0)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4682(m, l0)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = -1
	goto e
U:
	if uint32(i) <= 127 {
		goto V
	}
	if uint32(i) <= 2047 {
		goto W
	}
	if uint32(i) <= 65535 {
		goto X
	}
	z = 63
	A = 128
	aN = i&z | A
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aN)
	aO = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aO)
	aP = int32(uint32(i)>>6)&z | A
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aP)
	aQ = int32(uint32(i)>>12)&z | A
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aQ)
	e = o
	g = b + 4
	goto a
S:
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	if aD == 0 {
		goto U
	}
	goto T
V:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	e = o
	g = b + 1
	goto a
W:
	aI = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aI)
	aJ = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aJ)
	e = o
	g = b + 2
	goto a
X:
	O = 63
	P = 128
	aK = i&O | P
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aK)
	aL = int32(uint32(i)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aL)
	aM = int32(uint32(i)>>6)&O | P
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aM)
	e = o
	g = b + 3
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(Q)
	R = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if S&248 != 48 {
		B = R
		C = h
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if T&248 != 48 {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(T)
	B = 0
	C = f + 3
m:
	if B|base.B2i32(Q < 52) != 0 {
		goto n
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if aR&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	Fn4499(m, 128, 8859065, d)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
n:
	m.StepsLeft = c - 1
	aT = Fn18569(m, d+12, 0, 8)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aT)
	e = C
	g = b + 1
	goto a
Y:
	B = R
	C = f + 2
	goto m
D:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(V)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aX)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if base.B2i32(uint32((t-48)&255) < 10)|(base.B2i32(uint32(t-97) < 6)|base.B2i32(uint32(t-65) <= 5)) != 0 {
		goto Z
	}
	W = f + 2
aa:
	m.StepsLeft = c - 1
	aY = Fn18569(m, d+12, 0, 16)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
	e = W
	g = b + 1
	goto a
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(t)
	W = f + 3
	goto aa
i:
	a4 = 13688864
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = a5 + 1
	goto j
C:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a3 == 10 {
		goto j
	}
	goto i
w:
	v = 0
	goto e
x:
	base.MemoryCopy(m, ad, bb, q)
	goto y
}
func Fn715(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, n, bk, K, an, bl, bm, g, h, ao, bn, bo, ap, bp, bq, u int32
	var br, bs, i, L, bt, N, bu, e, j, bv, aq, bw, ar, as, bx, by int32
	var v, at, bz, bA, O, P, bB, au, Q, av, w, x, bC, aw, bD, bE int32
	var ax, R, ay, S, T, bF, o, bG, bH, az, aA, bI, bJ, aB, bK, U int32
	var bL, bM, V, bN, W, bO, bP, y, bQ, aC, aD, bR, z, p, aE, X int32
	var aF, aG, Y, k, bS, aH, q, bT, bU, A, B, Z, aI, bV, r, aJ int32
	var aK, bW, aL, bX, aM, aa, aN, ab, ac, bY, bZ, ad, b0, aO, b1, b2 int32
	var b3, b4, b5, b6, C, ae, b7, af, b8, b9, aP, ca, cb, cc, aQ, cd int32
	var ce, cf, cg, d, c, ch, aR, ci, aS, cj, ck, cl, aT, cm, aU, cn int32
	var aV, aW, co, cp, D, cq, cr, s, ag, aX, cs, aY, ct, aZ, l, a0 int32
	var cu, cv, cw, cx, a1, E, t, cy, cz, cA, a2, cB, a3, cC, a4, a5 int32
	var F, cD, cE, G, cF, a6, cG, cH, cI, f, a7, cJ, cK, ah, ai, cL int32
	var a8, aj, a9, H, I, cM, ba, cN, cO, bb, ak, bc, al, am, cP, bd int32
	var cQ, cR, cS, be, cT, cU, cV, cW, cX, cY, bf, cZ, c0, c1, bg, c2 int32
	var c3, c4, bh, bi, bj int32
	_, _, _, _ = bz, cH, cJ, cR
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J&4096 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if n == 0 {
		g = 0
		h = J
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	K = *(*int32)(unsafe.Add(a, uint32(bk+n)))
	if K != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bl = Fn713(m, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = bl
	h = J
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao != 0 {
		goto H
	}
I:
	if h&16777216 == 0 {
		goto o
	}
	if n != 0 {
		goto J
	}
	u = l0 + 132
p:
	br = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	i = bs
	L = br * 24
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto o
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if bt == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bu != 11 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(i+20)))
	j = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if l0 != j {
		goto L
	}
	az = j
	aA = N
M:
	m.StepsLeft = b - 1
	bI = Fn714(m, aA, e, az)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto c
	}
e:
	aB = 24
	i = i + aB
	L = L - aB
	goto K
c:
	m.StepsLeft = b
	return -1
q:
	m.StepsLeft = b
	return bj
b:
	bj = 0
	goto q
G:
	an = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if an&4096 == 0 {
		g = K
		h = an
		goto n
	}
	goto b
a:
	m.StepsLeft = b
	return 0
H:
	m.StepsLeft = b - 1
	bn = Fn715(m, ao)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto c
	}
	goto I
o:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bK == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if U&1 != 0 {
		goto O
	}
	V = U
P:
	if V != 0 {
		y = V
		goto f
	}
	m.StepsLeft = b - 1
	Fn4465(m, l0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if W&1 == 0 {
		y = W
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+W)))
	y = bP
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = 0
	if base.B2i32(n == aC)|base.B2i32(h&33554432 == aC) != 0 {
		aa = bQ
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD != 0 {
		aa = aD
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = bR << 4
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(z) <= uint32(aE-X) {
		goto Q
	}
	aF = z + 16
	aG = aE - p
	if uint32(aG) < uint32(aF) {
		goto R
	}
	Y = aG
S:
	m.StepsLeft = b - 1
	k = Fn5014(m, Y)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int32)(unsafe.Add(a, _consts[8])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + Y
	aH = k + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + z
	q = aH
T:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A + bU
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	aI = 4
	bV = *(*int32)(unsafe.Add(a, uint32(B+aI)))
	r = q + A
	aJ = 8
	aK = *(*int32)(unsafe.Add(a, uint32(B+aJ)))
	*(*int32)(unsafe.Add(a, uint32(r+aJ))) = aK
	*(*int32)(unsafe.Add(a, uint32(r+aI))) = bV
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if aK&65280 != 0 {
		goto V
	}
W:
	aL = 12
	bX = *(*int32)(unsafe.Add(a, uint32(B+aL)))
	*(*int32)(unsafe.Add(a, uint32(r+aL))) = bX
	aM = 16
	if r+aM != q+bT<<4 {
		A = A + aM
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	aa = q
r:
	if h&100663296 == 0 {
		goto g
	}
	aN = 0
	ab = aN
	ac = aN
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ab) < uint32(bY) {
		goto Y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b4 == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = b6
	ae = b5 * 24
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto g
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C+8))))
	if b7 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if b8&16 == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	aP = y + b9<<4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if ca != 11 {
		goto h
	}
	m.StepsLeft = b - 1
	cb = Fn716(m, aP, af)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto c
	}
h:
	aQ = 24
	C = C + aQ
	ae = ae - aQ
	goto Z
J:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap != 0 {
		u = ap
		goto p
	}
	m.StepsLeft = b - 1
	bp = Fn712(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	u = bp
	goto p
L:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+19)))
	if bv&1 == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)+176))
	if aq == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = *(*int32)(unsafe.Add(a, uint32(bw+aq)))
	if ar != 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	bx = Fn712(m, j)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	v = bx
t:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if at == 0 {
		goto ac
	}
	O = at
ad:
	P = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	au = *(*int32)(unsafe.Add(a, uint32(P+(bB|O)<<2)))
	if au == -1 {
		goto u
	}
	Q = au + P
	av = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if av == e {
		S = Q
		goto v
	}
	w = Q
	x = av
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(bC != O) != 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw != bD {
		goto w
	}
	m.StepsLeft = b - 1
	bE = Fn18572(m, x+16, e+16, aw)
	a = m.M
	b = m.StepsLeft
	if bE == 0 {
		S = w
		goto v
	}
w:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ax == -1 {
		goto u
	}
	R = ax + P
	ay = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if ay != e {
		w = R
		x = ay
		goto ae
	}
	S = R
v:
	T = S
af:
	if T != 0 {
		goto ag
	}
	o = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bG != 11 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+24))
	az = bH
	aA = o
	goto M
s:
	v = j + 132
	goto t
aa:
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as != 0 {
		v = as
		goto t
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	bz = Fn4520(m, e)
	a = m.M
	b = m.StepsLeft
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = bA
	goto ad
u:
	T = 0
	goto af
ag:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	o = bF
	goto ah
N:
	y = 0
	goto f
O:
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+U)))
	V = bM
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(p))) = X + z
	q = X
	goto T
R:
	Y = aF
	goto S
V:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW + 1
	goto W
g:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cd != 2 {
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ce&16 == 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if cf == 0 {
		goto d
	}
	cg = m.G0
	d = cg - 48
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = b - 1
	Fn4539(m, c, aR, 131, aR)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aS == 0 {
		goto x
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cj != 2 {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, _consts[7]))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+aS)))
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = c
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if cm&1 == 0 {
		goto y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aU == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	aV = *(*int32)(unsafe.Add(a, uint32(cn+aU)))
	if aV != 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	co = Fn712(m, l0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	D = co
z:
	cq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	s = cr
	ag = cq * 24
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 0
	if ag == aX {
		bh = aX
		goto A
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if cs == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+12)))
	if ct&64 == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+56)))
	if aZ != a0 {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s+20)))
	E = l + 32
	if aZ == 4 {
		goto an
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+48))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a7 == 0 {
		goto ao
	}
	ah = a7
ap:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai+(cL|ah)<<2)))
	if a8 == -1 {
		goto B
	}
	aj = a8 + ai
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if a9 == f {
		al = aj
		goto C
	}
	H = aj
	I = a9
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if base.B2i32(I == 0)|base.B2i32(cM != ah) != 0 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ba != cN {
		goto D
	}
	m.StepsLeft = b - 1
	cO = Fn18572(m, I+16, f+16, ba)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		al = H
		goto C
	}
D:
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bb == -1 {
		goto B
	}
	ak = bb + ai
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bc != f {
		H = ak
		I = bc
		goto aq
	}
	al = ak
C:
	am = al
ar:
	if am != 0 {
		goto as
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l)+41)))
	if cP != 0 {
		goto at
	}
au:
	m.StepsLeft = b - 1
	cR = Fn4574(m, c, f, E)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
i:
	be = 24
	s = s + be
	ag = ag - be
	goto al
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ad = *(*int32)(unsafe.Add(a, uint32(bZ+ac)))
	if ad == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	aO = aa + (b0-32)&-16
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if b1 != 11 {
		goto E
	}
	m.StepsLeft = b - 1
	b2 = Fn716(m, aO, ad)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto c
	}
E:
	ab = ab + 1
	ac = ac + 4
	goto X
d:
	bi = h&-117444609 | 4096
	if n != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bi
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = c
	goto ai
y:
	D = l0 + 132
	goto z
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if aW != 0 {
		D = aW
		goto z
	}
	goto ak
A:
	m.G0 = d + 48
	if bh == -1 {
		bj = -1
		goto q
	}
	goto d
j:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cX&64 != 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = cY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4598(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if c0&128 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
k:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if bg == 0 {
		goto F
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c2 != 2 {
		goto F
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[7]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+bg)))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = 0
ax:
	bh = -1
	goto A
as:
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cV
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aT
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8794995, d+16)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto j
ay:
	cT = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8794995, d)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto j
am:
	cu = *(*int32)(unsafe.Add(a, uint32(a0<<2)+uint32(_consts[9])))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	cw = *(*int32)(unsafe.Add(a, uint32(cv<<2)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cw
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cu
	m.StepsLeft = b - 1
	Fn4507(m, 8509870, d+32)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto j
an:
	t = *(*int32)(unsafe.Add(a, uint32(l)+48))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cy&4 != 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = a3 + (cC|t)<<2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == -1 {
		goto l
	}
	F = a5 + a3
	cD = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if t == cD {
		goto aB
	}
aC:
	a4 = F + 12
	goto aA
aD:
	if G != 0 {
		goto ay
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+41)))
	if cF != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	cH = Fn4585(m, c, t, E)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto i
m:
	goto aD
l:
	G = 0
	goto m
az:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(cz) <= uint32(t) {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = cA + t<<4
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if cB != 0 {
		G = a2
		goto m
	}
	goto l
aB:
	cE = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if cE == 0 {
		G = F
		goto m
	}
	goto aC
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	cG = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cG + 1
	goto aF
ao:
	m.StepsLeft = b - 1
	cJ = Fn4520(m, f)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = cK
	goto ap
B:
	am = 0
	goto ar
at:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cQ + 1
	goto au
aw:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	goto ax
av:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bi
	goto b
}
func Fn1271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, f, i, r, k, L, x, N, s, O, P, y, as, t, Q int32
	var R, l, S, T, U, at, n, V, W, X, z, Y, A, B, Z, C int32
	var aa, D, o, ab, p, ac, E, u, ad, ae, F, af, q, ag, ah, G int32
	var v, ai, aj, h, j, H, I, ak, w, al, au, J, am, an, ao, av int32
	var d, e, g, K, ap, aq, ar int32
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	if l2 == b {
		goto n
	}
	c = l2 - b
	switch l0 {
	case 0:
		goto o
	default:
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
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	d = b + 1
	e = av
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2 + 1
	goto d
h:
	ap = 2
	if K != 255 {
		goto u
	}
	aq = ap
v:
	if K == 160 {
		goto w
	}
	ar = aq
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar + b
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 4
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 2
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	return 0
y:
	if u == 255 {
		goto j
	}
	g = E
	goto b
z:
	if p != 255 {
		d = F
		e = p
		goto a
	}
	g = F
	goto b
t:
	h = l1 + b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((j+95)&255) <= 93 {
		goto A
	}
	switch j - 142 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	if base.B2i32(j == 160)|base.B2i32(j == 255) != 0 {
		goto c
	}
	d = b + 1
	e = j
	goto a
s:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	ag = 255
	if base.B2i32(31 <= uint32((q+127)&ag))&base.B2i32(28 < uint32((q+32)&ag)) == 0 {
		goto D
	}
	ai = b + 1
	aj = base.I32_extend8_s(q)
	if base.B2i32(0 <= aj)|base.B2i32(uint32((aj+95)&255) < 63) != 0 {
		d = ai
		e = q
		goto a
	}
	g = ai
	goto b
q:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((p+95)&255) <= 93 {
		goto E
	}
	ae = 1
	F = b + ae
	af = p - 142
	if base.B2i32(18 < uint32(af))|base.B2i32(ae<<(uint(af)%32)&262147 == 0) != 0 {
		goto z
	}
	g = F
	goto b
r:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((C+127)&255) <= 125 {
		goto F
	}
	d = b + 1
	e = C
	goto a
p:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if uint32((z+127)&255) <= 125 {
		goto G
	}
	d = b + 1
	e = z
	goto a
o:
	f = l1 + b
	i = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	r = i & 255
	if 0 <= i {
		goto H
	}
	if uint32(i) <= 4294967233 {
		goto c
	}
	if uint32(i) <= 4294967263 {
		goto I
	}
	if uint32(i) <= 4294967279 {
		goto J
	}
	if uint32(i) <= 4294967284 {
		goto K
	}
	goto c
H:
	d = b + 1
	e = r
	goto a
I:
	if uint32(c) <= 1 {
		goto c
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -64 <= k {
		goto L
	}
	N = r << 6 & 1984
	if uint32(N) <= 127 {
		goto e
	}
	d = b + 2
	e = N | k&63
	goto a
L:
	if 0 <= k {
		x = 1
		goto k
	}
	if uint32(k) < 4294967234 {
		x = 2
		goto k
	}
	if uint32(k) < 4294967285 {
		goto M
	}
	L = 2
N:
	x = L
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + b
	goto d
M:
	L = 1
	goto N
J:
	if 3 <= uint32(c) {
		goto O
	}
	if c != 2 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	t = as
l:
	if base.B2i32(uint32((t+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(t)) != 0 {
		goto c
	}
	if uint32(c) < 3 {
		goto e
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if base.B2i32(0 <= Q)|base.B2i32(uint32((Q+62)&255) <= 50) != 0 {
		goto e
	}
	goto f
P:
	R = b + 3
	if base.B2i32(uint32(y) < 55296)|base.B2i32(57343 < uint32(P)) != 0 {
		d = R
		e = y | O&63
		goto a
	}
	g = R
	goto b
O:
	s = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < s {
		t = s
		goto l
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -64 <= O {
		t = s
		goto l
	}
	P = r << 12 & 61440
	y = P | s&63<<6
	if 2047 < uint32(y) {
		goto P
	}
	goto f
K:
	if 4 <= uint32(c) {
		goto Q
	}
	if uint32(c) < 2 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	n = at
g:
	if base.B2i32(uint32((n+62)&255) <= 50)|base.B2i32(0 <= base.I32_extend8_s(n)) != 0 {
		goto c
	}
	if c == 2 {
		goto e
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if base.B2i32(0 <= V)|base.B2i32(uint32((V+62)&255) <= 50) != 0 {
		goto e
	}
	if uint32(c) < 4 {
		goto f
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if base.B2i32(0 <= W)|base.B2i32(uint32((W+62)&255) <= 50) != 0 {
		goto f
	}
	goto i
R:
	X = 63
	d = b + 4
	e = T&X | S&X<<6 | U
	goto a
Q:
	l = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < l {
		n = l
		goto g
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if -65 < S {
		n = l
		goto g
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	if -64 <= T {
		n = l
		goto g
	}
	U = r<<18&1835008 | l&63<<12
	if 4293918719 < uint32(U-1114112) {
		goto R
	}
	goto i
G:
	Y = 1
	A = b + Y
	if uint32(c) <= uint32(Y) {
		g = A
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+l1))))
	Z = 255
	if base.B2i32(63 <= uint32((B+-64)&Z))&base.B2i32(93 < uint32((B+95)&Z)) != 0 {
		g = A
		goto b
	}
	d = b + 2
	e = z<<8 | B
	goto a
F:
	aa = 1
	D = b + aa
	if uint32(c) <= uint32(aa) {
		g = D
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(D+l1))))
	ab = 255
	if base.B2i32(63 <= uint32((o+-64)&ab))&base.B2i32(93 < uint32((o+95)&ab)) == 0 {
		goto S
	}
	if base.B2i32(o == 128)|base.B2i32(o == 255) == 0 {
		g = D
		goto b
	}
	goto e
S:
	d = b + 2
	e = C<<8 | o
	goto a
E:
	ac = 1
	E = b + ac
	if uint32(c) <= uint32(ac) {
		g = E
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1))))
	if uint32((u+95)&255) <= 93 {
		goto T
	}
	ad = u - 142
	if base.B2i32(18 < uint32(ad))|base.B2i32(int32(1)<<(uint(ad)%32)&262147 == 0) != 0 {
		goto y
	}
	goto j
T:
	d = b + 2
	e = p<<8 | u
	goto a
D:
	ah = 1
	G = b + ah
	if uint32(c) <= uint32(ah) {
		g = G
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(G+l1))))
	if base.B2i32(v == 127)|base.B2i32(188 < uint32((v+-64)&255)) == 0 {
		goto U
	}
	if uint32(v) <= 252 {
		g = G
		goto b
	}
	goto e
U:
	d = b + 2
	e = q<<8 | v
	goto a
A:
	if uint32(c) <= 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if 94 <= uint32((H+95)&255) {
		K = H
		goto h
	}
	d = b + 2
	e = j<<8 | H
	goto a
C:
	if 3 <= uint32(c) {
		goto V
	}
	if c != 2 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	J = au
m:
	am = 255
	an = J & am
	if base.B2i32(an == 160)|base.B2i32(an == am) == 0 {
		goto c
	}
	if 3 <= uint32(c) {
		goto W
	}
X:
	goto e
B:
	if uint32(c) <= 1 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if 63 <= uint32((I+95)&255) {
		K = I
		goto h
	}
	d = b + 2
	e = I | 36352
	goto a
V:
	ak = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+ak))))
	if uint32((w+ak)&255) < 162 {
		J = w
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if uint32((al+1)&255) < 162 {
		J = w
		goto m
	}
	d = b + 3
	e = w<<8 | al | 9371648
	goto a
W:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if base.B2i32(ao == 160)|base.B2i32(ao == 255) != 0 {
		goto f
	}
	goto X
u:
	aq = 1
	goto v
w:
	ar = ap
	goto x
}
func Fn1365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, cg, d, ch, ci, aS, aa, cj, aT, ck, cl, k, cm, aU, aV, c int32
	var cn, aW, F, co, aX, aY, cp, cq, cr, n, cs, aZ, a0, ct, h, cu int32
	var a1, o, G, a2, cv, cw, cx, a3, a4, ab, p, ac, q, ad, a5, cy int32
	var cz, ae, a6, a7, a8, af, ag, cA, cB, cC, r, a9, cD, ah, H, ai int32
	var ba, bb, bc, cE, bd, be, bf, bg, bh, aj, bi, bj, bk, bl, cF, bm int32
	var ak, bn, bo, cG, bp, cH, bq, br, cI, s, I, bs, bt, al, t, u int32
	var am, cJ, cK, bu, bv, bw, J, K, cL, cM, cN, bx, i, L, cO, by int32
	var cP, cQ, cR, e, an, v, bz, N, cS, bA, bB, ao, O, ap, aq, bC int32
	var bD, ar, bE, bF, bG, bH, bI, bJ, cT, cU, l, as, at, cV, P, cW int32
	var cX, cY, cZ, j, bK, c0, bL, c1, bM, c2, c3, c4, c5, c6, c7, Q int32
	var w, c8, bN, bO, R, c9, au, av, da, db, dc, bP, dd, de, bQ, aw int32
	var bR, ax, x, y, ay, df, dg, bS, bT, bU, S, T, dh, di, dj, f int32
	var dk, dl, dm, dn, do, bV, dp, bW, az, bX, aA, z, A, aB, dq, dr int32
	var bY, bZ, b0, U, V, ds, dt, du, b1, dv, dw, B, aC, b2, aD, aE int32
	var aF, W, b3, aG, aH, aI, b4, aJ, aK, aL, X, b5, aM, aN, dx, dy int32
	var b6, aO, b7, aP, C, D, aQ, dz, dA, b8, b9, ca, Y, Z, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, cb, cc, dM, cd, dN, dO, dP int32
	var ce, dQ, dR, cf, dS, dT, g int32
	var aR, dU, dV, dW, dX int64
	_, _, _, _, _ = cp, cu, da, db, dQ
	E = 0
	cg = m.G0
	d = cg - 32
	m.G0 = d
	ch = int32(*(*uint8)(unsafe.Add(b, _consts[10])))
	if ch != 1 {
		goto l
	}
	ci = int32(*(*uint8)(unsafe.Add(b, _consts[11])))
	if ci&1 != 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(b, _consts[12]))
	if aS != 0 {
		goto A
	}
	aa = 0
B:
	cj = *(*int32)(unsafe.Add(b, _consts[13]))
	aT = *(*int32)(unsafe.Add(b, _consts[14]))
	if aa != 0 {
		goto C
	}
	m.StepsLeft = a - 1
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, 2, 8436896, 0)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	g = -1
c:
	m.G0 = d + 32
	m.StepsLeft = a
	return g
l:
	k = -1
	switch l0 {
	case 0, 1, 2, 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	default:
		g = k
		goto c
	}
A:
	aa = aS + 16
	goto B
C:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = cj
	*(*int32)(unsafe.Add(b, uint32(d))) = aa
	m.StepsLeft = a - 1
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, 2, 8911836, d)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck == 0 {
		g = -1
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	g = 0
	goto c
g:
	cu = base.B2i32(l0 == 3)
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if l0&-2 != 2 {
		goto G
	}
	if l0 != 2 {
		goto m
	}
	cb = 58
	m.StepsLeft = a - 1
	cc = Fn18577(m, c, cb)
	b = m.M
	a = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(cc))))
	if dM == cb {
		goto H
	}
	cd = 0
I:
	if cd == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[dO].(func(*base.Module, int32, int32, int32))(m, 2, 8900422, 0)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	g = k
	goto c
n:
	h = F
	goto g
J:
	if int32(1)<<(uint(aX)%32)&8388639 == 0 {
		goto n
	}
	n = F
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 1 {
		goto o
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(n+c-2))))
	aZ = cs - 9
	if base.B2i32(23 < uint32(aZ))|base.B2i32(int32(1)<<(uint(aZ)%32)&8388639 == 0) != 0 {
		goto o
	}
	n = n - 1
	goto K
E:
	aY = *(*int32)(unsafe.Add(b, _consts[15]))
	if aY != 0 {
		goto L
	}
M:
	m.StepsLeft = a - 1
	Fn72(m, 13597312)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto d
D:
	aU = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aU == 0 {
		g = k
		goto c
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if aV == 0 {
		g = k
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn5024(m, aU, aV)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aW = 0
	F = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if F == aW {
		h = aW
		goto g
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(F+c-1))))
	aX = co - 9
	if uint32(aX) <= 23 {
		goto J
	}
	goto n
F:
	m.StepsLeft = a - 1
	Fn1366(m, l1)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto d
L:
	m.StepsLeft = a - 1
	cp = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, d+24, 4, 13597312)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto M
N:
	a0 = n - 1
	ct = 0
	*(*uint8)(unsafe.Add(b, uint32(a0+c))) = uint8(ct)
	h = a0
	goto g
o:
	goto N
G:
	if l0 == 3 {
		goto O
	}
	o = a1
P:
	G = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != G {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = h
	if uint32(h) < 5 {
		goto p
	}
	a3 = 8897226
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a4 != 0 {
		goto S
	}
	a8 = a3
T:
	af = a8
	ag = 0
q:
	m.StepsLeft = a - 1
	cA = Fn18479(m, ag)
	b = m.M
	a = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	m.StepsLeft = a - 1
	cC = Fn18479(m, cB)
	b = m.M
	a = m.StepsLeft
	if cA-cC != 0 {
		goto p
	}
	r = c + 1
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(r-1))))
	if a9 != 32 {
		goto V
	}
	cD = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if cD == 32 {
		goto r
	}
	ah = r
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = ah + 1
	ai = int32(*(*int8)(unsafe.Add(b, uint32(ah))))
	ba = ai & 255
	if base.B2i32(ba == 32)|base.B2i32(4294967290 < uint32(ai-14)) != 0 {
		ah = H
		goto W
	}
	bb = 1
	switch ba - 43 {
	case 0:
		bc = bb
		goto s
	default:
	case 2:
		goto X
	}
	bd = H - 1
	be = ai
	bf = bb
Y:
	bg = 0
	bh = be - 48
	if uint32(bh) <= 9 {
		goto Z
	}
	ak = bg
aa:
	if bf != 0 {
		goto ab
	}
	bn = ak
ac:
	bo = bn
ad:
	m.StepsLeft = a - 1
	Fn1366(m, bo)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(b, _consts[16]))
	if bp != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(b, _consts[16])) = c
	goto d
O:
	o = 0
	goto P
ag:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[dK].(func(*base.Module, int32, int32, int32))(m, 2, 8491939, 0)
	b = m.M
	a = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g = k
	goto c
R:
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(G+c))))
	switch a2 - 10 {
	case 0, 3:
		goto ah
	case 1, 2:
		goto ai
	default:
	}
	if a2 == 0 {
		goto ag
	}
ai:
	G = G + 1
	goto Q
ah:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[cw].(func(*base.Module, int32, int32, int32))(m, 2, 8727783, 0)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	g = k
	goto c
p:
	bq = 58
	m.StepsLeft = a - 1
	br = Fn18577(m, c, bq)
	b = m.M
	a = m.StepsLeft
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if cI == bq {
		goto aj
	}
	s = 0
ak:
	if s == 0 {
		goto t
	}
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(I)
	bs = 8666688
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bt == I {
		J = bs
		K = I
		goto h
	}
	al = c + 1
	t = bs
	u = bt
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if am == 0 {
		goto am
	}
	if u == am {
		goto u
	}
	m.StepsLeft = a - 1
	cJ = Fn18479(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cK = Fn18479(m, am)
	b = m.M
	a = m.StepsLeft
	if cJ == cK {
		goto u
	}
	J = t
	K = u
h:
	m.StepsLeft = a - 1
	cL = Fn18479(m, K)
	b = m.M
	a = m.StepsLeft
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	m.StepsLeft = a - 1
	cN = Fn18479(m, cM)
	b = m.M
	a = m.StepsLeft
	if cL-cN == 0 {
		goto an
	}
	bQ = 8614627
	aw = 0
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bR == aw {
		S = bQ
		T = aw
		goto i
	}
	ax = c + 1
	x = bQ
	y = bR
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ay == 0 {
		goto ap
	}
	if y == ay {
		goto v
	}
	m.StepsLeft = a - 1
	df = Fn18479(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dg = Fn18479(m, ay)
	b = m.M
	a = m.StepsLeft
	if df == dg {
		goto v
	}
	S = x
	T = y
i:
	m.StepsLeft = a - 1
	dh = Fn18479(m, T)
	b = m.M
	a = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	dj = Fn18479(m, di)
	b = m.M
	a = m.StepsLeft
	if dh-dj == 0 {
		goto aq
	}
	bW = 8570847
	az = 0
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bX == az {
		U = bW
		V = az
		goto j
	}
	aA = c + 1
	z = bW
	A = bX
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aB == 0 {
		goto as
	}
	if A == aB {
		goto w
	}
	m.StepsLeft = a - 1
	dq = Fn18479(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dr = Fn18479(m, aB)
	b = m.M
	a = m.StepsLeft
	if dq == dr {
		goto w
	}
	U = z
	V = A
j:
	m.StepsLeft = a - 1
	ds = Fn18479(m, V)
	b = m.M
	a = m.StepsLeft
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	m.StepsLeft = a - 1
	du = Fn18479(m, dt)
	b = m.M
	a = m.StepsLeft
	if ds-du == 0 {
		goto at
	}
	b6 = 8650245
	aO = 0
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if b7 == aO {
		Y = b6
		Z = aO
		goto k
	}
	aP = c + 1
	C = b6
	D = b7
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aQ == 0 {
		goto av
	}
	if D == aQ {
		goto x
	}
	m.StepsLeft = a - 1
	dz = Fn18479(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dA = Fn18479(m, aQ)
	b = m.M
	a = m.StepsLeft
	if dz == dA {
		goto x
	}
	Y = C
	Z = D
k:
	m.StepsLeft = a - 1
	dB = Fn18479(m, Z)
	b = m.M
	a = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	dD = Fn18479(m, dC)
	b = m.M
	a = m.StepsLeft
	if dB-dD != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1366(m, 401)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
b:
	dF = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if dF != c {
		goto t
	}
	dG = 58
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(dG)
t:
	if o != 0 {
		goto aw
	}
ax:
	m.StepsLeft = a - 1
	Fn1367(m, l0, d+24)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto d
S:
	ab = c + 1
	p = a3
	ac = 4
	q = a4
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	a5 = 0
	if base.B2i32(ad == a5)|base.B2i32(ac == a5) != 0 {
		af = p
		ag = q
		goto q
	}
	if q != ad {
		goto az
	}
aA:
	ae = 1
	a6 = p + ae
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if a7 != 0 {
		ab = ab + ae
		p = a6
		ac = ac - ae
		q = a7
		goto ay
	}
	a8 = a6
	goto T
az:
	m.StepsLeft = a - 1
	cy = Fn18479(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cz = Fn18479(m, ad)
	b = m.M
	a = m.StepsLeft
	if cy != cz {
		af = p
		ag = q
		goto q
	}
	goto aA
r:
	r = r + 1
	goto U
aB:
	bo = 200
	goto ad
V:
	if a9 == 0 {
		goto aB
	}
	goto r
s:
	cE = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	bd = H
	be = cE
	bf = bc
	goto Y
X:
	bc = 0
	goto s
Z:
	aj = bd + 1
	bi = bh
	bj = bg
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = 10
	bl = bj*bk - bi
	cF = int32(*(*int8)(unsafe.Add(b, uint32(aj))))
	bm = cF - 48
	if uint32(bm) < uint32(bk) {
		aj = aj + 1
		bi = bm
		bj = bl
		goto aC
	}
	ak = bl
	goto aa
ab:
	bn = 0 - ak
	goto ac
ae:
	m.StepsLeft = a - 1
	Fn4966(m, bp)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto af
aj:
	s = br
	goto ak
aD:
	J = bv
	K = I
	goto h
am:
	J = t
	K = u
	goto h
u:
	bu = 1
	bv = t + bu
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if bw != 0 {
		al = al + bu
		t = bv
		u = bw
		goto al
	}
	goto aD
an:
	bx = s + 1
	i = h + c - bx
	L = bx
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if cO == 32 {
		goto aF
	}
	m.StepsLeft = a - 1
	cP = Fn5023(m, L)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = cP
	cR = m.G0
	e = cR - 48
	m.G0 = e
	an = d + 20
	v = *(*int32)(unsafe.Add(b, uint32(an)))
	if v == 0 {
		j = E
		goto e
	}
	bz = *(*int32)(unsafe.Add(b, _consts[17]))
	if bz != 0 {
		goto aG
	}
	N = 8858368
aH:
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cS == 0 {
		j = E
		goto e
	}
	bA = 8896971
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bB == 0 {
		goto aI
	}
	ao = v + 1
	O = bA
	ap = 4
	aq = bB
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bC = 0
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if base.B2i32(ap == bC)|(base.B2i32(aq != bD)|base.B2i32(bD == bC)) != 0 {
		bG = O
		bH = aq
		goto aK
	}
	ar = 1
	bE = O + ar
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if bF != 0 {
		ao = ao + ar
		O = bE
		ap = ap - ar
		aq = bF
		goto aJ
	}
	bG = bE
	bH = 0
aK:
	bI = bG
	bJ = bH
aL:
	cT = int32(*(*uint8)(unsafe.Add(b, uint32(bI))))
	if bJ-cT != 0 {
		j = E
		goto e
	}
	m.StepsLeft = a - 1
	cU = Fn18593(m, v, 8851903)
	b = m.M
	a = m.StepsLeft
	if cU != 0 {
		j = E
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn18585(m, N)
	b = m.M
	a = m.StepsLeft
	if 4294967287 <= uint32(i) {
		goto aM
	}
	as = i + 9
	aR = base.I64_extend_i32_u(l) + base.I64_extend_i32_u(as)
	if 4294967296 <= uint64(aR) {
		goto aN
	}
	if aR == 4294967295 {
		goto aO
	}
	m.StepsLeft = a - 1
	at = Fn5014(m, base.I32_wrap_i64(aR)+1)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if i != 0 {
		goto aP
	}
aQ:
	P = i + at
	cW = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	*(*uint8)(unsafe.Add(b, uint32(P)+8)) = uint8(cW)
	dU = *(*int64)(unsafe.Add(b, _consts[19]))
	*(*int64)(unsafe.Add(b, uint32(P))) = dU
	if l != 0 {
		goto aR
	}
aS:
	cX = 0
	*(*uint8)(unsafe.Add(b, uint32(P+l+9))) = uint8(cX)
	cY = *(*int32)(unsafe.Add(b, uint32(an)))
	m.StepsLeft = a - 1
	Fn4966(m, cY)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(an))) = at
	j = as + l
e:
	m.G0 = e + 48
	c3 = *(*int32)(unsafe.Add(b, _consts[20]))
	if c3 == 0 {
		goto aT
	}
aU:
	if j == 0 {
		goto aV
	}
	Q = j + 15
	m.StepsLeft = a - 1
	w = Fn5014(m, Q)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bN = 14
	bO = j + bN
	if uint32(j) <= 4294967280 {
		goto aW
	}
	R = bO
aX:
	if R != 0 {
		goto aY
	}
aZ:
	c9 = 0
	*(*uint8)(unsafe.Add(b, uint32(R+w))) = uint8(c9)
	au = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	av = Fn18589(m, w, Q)
	b = m.M
	a = m.StepsLeft
	if av == Q {
		goto a0
	}
	m.StepsLeft = a - 1
	db = Fn18584(m, w+av, au, Q-av)
	b = m.M
	a = m.StepsLeft
a1:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = bO
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = w
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bP = au
a2:
	m.StepsLeft = a - 1
	Fn4966(m, bP)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = 0
	*(*uint8)(unsafe.Add(b, _consts[21])) = uint8(de)
	goto b
aF:
	by = 1
	i = i - by
	L = L + by
	goto aE
aO:
	bM = 1
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = bM
	*(*int64)(unsafe.Add(b, uint32(e)+32)) = -4294967295
	m.StepsLeft = a - 1
	Fn4501(m, bM, 8905009, e+32)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = as
	bL = 1
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = bL
	m.StepsLeft = a - 1
	Fn4501(m, bL, 8905009, e+16)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 9
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = i
	bK = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = bK
	m.StepsLeft = a - 1
	Fn4501(m, bK, 8905009, e)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	N = bz
	goto aH
aI:
	bI = bA
	bJ = 0
	goto aL
aP:
	base.MemoryCopy(m, at, v, i)
	goto aQ
aR:
	base.MemoryCopy(m, P+9, N, l)
	goto aS
aT:
	c4 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	m.StepsLeft = a - 1
	c5 = Fn5023(m, c4)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[20])) = c5
	goto aU
aV:
	c7 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	bP = c7
	goto a2
aW:
	R = bN
	goto aX
aY:
	base.MemoryCopy(m, w, int32(8951115), R)
	goto aZ
a0:
	m.StepsLeft = a - 1
	da = Fn18585(m, au)
	b = m.M
	a = m.StepsLeft
	goto a1
a3:
	S = bT
	T = aw
	goto i
ap:
	S = x
	T = y
	goto i
v:
	bS = 1
	bT = x + bS
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if bU != 0 {
		ax = ax + bS
		x = bT
		y = bU
		goto ao
	}
	goto a3
aq:
	m.StepsLeft = a - 1
	f = Fn4991(m)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 98784247808
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	dl = 0
	*(*uint8)(unsafe.Add(b, uint32(f)+39)) = uint8(dl)
	dV = *(*int64)(unsafe.Add(b, _consts[22]))
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = dV
	dW = *(*int64)(unsafe.Add(b, _consts[23]))
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = dW
	dX = *(*int64)(unsafe.Add(b, _consts[24]))
	*(*int64)(unsafe.Add(b, uint32(f)+31)) = dX
	m.StepsLeft = a - 1
	Fn321(m, f, 8896969)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if dn&64 != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(b, uint32(f)))
	bV = do - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = bV
	if bV != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
a4:
	U = bZ
	V = az
	goto j
as:
	U = z
	V = A
	goto j
w:
	bY = 1
	bZ = z + bY
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if b0 != 0 {
		aA = aA + bY
		z = bZ
		A = b0
		goto ar
	}
	goto a4
at:
	b1 = *(*int32)(unsafe.Add(b, _consts[25]))
	if base.B2i32(b1 == 201)|base.B2i32(4294967195 < uint32(b1-400)) != 0 {
		goto b
	}
	if o != 0 {
		goto a5
	}
	dw = *(*int32)(unsafe.Add(b, _consts[26]))
	if dw < 1001 {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, _consts[27]))
	if B == 0 {
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	b2 = int32(*(*uint8)(unsafe.Add(b, _consts[28])))
	if base.B2i32(aC == 0)|base.B2i32(aC != b2) != 0 {
		aG = aC
		aH = b2
		goto y
	}
	aD = B + 1
	aE = 8828319
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if W == 0 {
		aG = W
		aH = aF
		goto y
	}
	b3 = 1
	if W == aF {
		aD = aD + b3
		aE = aE + b3
		goto a6
	}
	aG = W
	aH = aF
y:
	if aG-aH == 0 {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	b4 = int32(*(*uint8)(unsafe.Add(b, _consts[29])))
	if base.B2i32(aI == 0)|base.B2i32(aI != b4) != 0 {
		aM = aI
		aN = b4
		goto z
	}
	aJ = B + 1
	aK = 8787375
a7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if X == 0 {
		aM = X
		aN = aL
		goto z
	}
	b5 = 1
	if X == aL {
		aJ = aJ + b5
		aK = aK + b5
		goto a7
	}
	aM = X
	aN = aL
z:
	if aM-aN == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn1366(m, 303)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
a5:
	m.StepsLeft = a - 1
	Fn1366(m, o)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn1366(m, 302)
	b = m.M
	a = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
a8:
	Y = b9
	Z = aO
	goto k
av:
	Y = C
	Z = D
	goto k
x:
	b8 = 1
	b9 = C + b8
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if ca != 0 {
		aP = aP + b8
		C = b9
		D = ca
		goto au
	}
	goto a8
aw:
	m.StepsLeft = a - 1
	Fn1366(m, o)
	b = m.M
	a = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto ax
m:
	ce = *(*int32)(unsafe.Add(b, _consts[15]))
	if ce != 0 {
		goto a9
	}
ba:
	if l0 == 3 {
		goto bb
	}
	cf = 0
bc:
	m.StepsLeft = a - 1
	Fn1368(m, c, h, cf)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto d
H:
	cd = cc
	goto I
a9:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = c
	m.StepsLeft = a - 1
	dQ = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, d+24, l0, 13597312)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto ba
bb:
	cf = a1
	goto bc
}
func Fn1816(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, o, w, aL, F, aM, G, j, C, aN, W, X, aO, Y, H, aP int32
	var aQ, aR, aS, Z, D, aT, aU, aV, e, aa, aW, aX, f, x, aY, aZ int32
	var a0, a1, ab, a2, a3, ac, I, J, K, a4, a5, L, a6, ad, a7, a8 int32
	var a9, ba, bb, bc, ae, bd, g, be, bf, bg, af, bh, ag, bi, N, p int32
	var q, y, ah, ai, bj, r, O, bk, bl, bm, aj, ak, al, am, d, bn int32
	var bo, bp, bq, P, k, an, ao, br, l, h, bs, ap, bt, aq, ar, bu int32
	var z, bv, bw, bx, by, bz, bA, bB, bC, as, bD, at, bE, bF, bG, bH int32
	var bI, bJ, au, av, bK, bL, c, Q, R, S, n, aw, bM, bN, bO, bP int32
	var bQ, bR, ax, bS, ay, bT, s, A, t, T, az, aA, bU, u, U, bV int32
	var bW, bX, aB, aC, aD, aE, bY, bZ, i, V, aF, b0, b1, E, aG, aH int32
	var aI, b2, v, b3, aJ, b4, b5, b6, b7, b8, b9, ca, cb int32
	var B, cc, cd, ce, cf int64
	_, _, _ = bI, b5, b7
	aK = m.G0
	o = aK - 32
	m.G0 = o
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aL&8 != 0 {
		goto p
	}
	if w != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
b:
	m.G0 = o + 32
	m.StepsLeft = b
	return
p:
	F = 0
	m.StepsLeft = b - 1
	Fn673(m, 10, w, F, F, F)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
q:
	G = l0 + 48
	j = G
	C = 0
	B = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C != w {
		goto s
	}
	if 33554432 <= uint64(B) {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	if w != 2 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aW == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if aX != 0 {
		goto c
	}
	f = e
	x = G
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aY&4 != 0 {
		goto w
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	I = a3 * 24
	J = ac
	K = ac + 20
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if ad&65280 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
	goto b
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if aN == 7 {
		aU = *(*int32)(unsafe.Add(a, uint32(j)))
		cc = int64(*(*uint32)(unsafe.Add(a, uint32(aU)+24)))
		j = j + 16
		C = C + 1
		B = B + cc
		goto r
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if W == 10 {
		goto z
	}
	Y = j
	H = W
A:
	switch H {
	case 0:
		Z = 8599186
		goto h
	default:
	case 2:
		goto B
	case 3:
		goto C
	case 8:
		goto D
	}
	m.StepsLeft = b - 1
	aS = Fn668(m, H)
	a = m.M
	b = m.StepsLeft
	D = aS
d:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	m.StepsLeft = b - 1
	Fn679(m, C+1, 8580129, o+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
z:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = X + 8
	H = aO
	goto A
h:
	D = Z
	goto d
C:
	Z = 8641412
	goto h
B:
	D = 8654103
	goto d
D:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	D = aR + 16
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(o))) = 33554432
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8417413, o)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
c:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a8&4 != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	d = Fn4543(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b - 1
	Fn4551(m, d)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = bp * 24
	k = bq
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		goto G
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if an == 0 {
		goto i
	}
	if an != 10 {
		l = k
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	if br != 1 {
		l = k
		goto j
	}
	l = ao + 8
j:
	h = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if bs != 0 {
		goto H
	}
I:
	if h != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	bI = Fn4587(m, d, l)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
i:
	au = 24
	P = P - au
	k = k + au
	goto F
u:
	f = aa
	x = l0 - -64
	goto v
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aZ != a0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if ab&65280 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
	goto b
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if a4 != 0 {
		goto K
	}
L:
	L = 24
	I = I - L
	J = J + L
	K = K + L
	goto x
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a5 == 0 {
		goto c
	}
	goto L
e:
	R = w - 1
	S = l0 - -64
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto N
	}
	if Q == 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = p
	av = 0
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = av
	bK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	bL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bL + (p - bK)
	c = g
	Q = av
	goto e
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a9 != ba {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if bb == 0 {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bc&192 != 0 {
		goto f
	}
	ae = 1
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if bd == ae {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		c = e
		Q = ae
		goto e
	}
f:
	m.StepsLeft = b - 1
	g = Fn4543(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b - 1
	Fn4549(m, g)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	af = 4
	bh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = bg << (uint(af) % 32)
	p = ag
	q = bi
	y = bh + ag<<(uint(af)%32)
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto O
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if ah != 10 {
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bj != 1 {
		r = q
		goto k
	}
	r = ai + 8
k:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bk != 0 {
		goto R
	}
	aj = O
S:
	cd = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	ak = p + 1
	al = y + 16
T:
	am = 16
	N = N - am
	p = ak
	q = q + am
	y = al
	goto P
Q:
	if ah != 0 {
		r = q
		goto k
	}
	ak = p
	al = y
	goto T
R:
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bl + 1
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = bm
	goto S
G:
	c = d
	Q = 0
	goto e
H:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt + 1
	goto I
J:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq + 1
	ce = *(*int64)(unsafe.Add(a, uint32(l)))
	ar = aq * 24
	bu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = ar + bu
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(z))) = ce
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bw&64 != 0 {
		goto U
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bx & -17
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if by&64 == 0 {
		goto V
	}
W:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bA == 0 {
		bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
		m.StepsLeft = b - 1
		bC = Fn4521(m, h+16, bB)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = bC
	}
U:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = h
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = as
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = (as | bD) << 2
	bE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(at+bE)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bG+at))) = ar
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bH + 1
	goto i
V:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
	goto W
N:
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = 0
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bM&4 == aw {
		goto l
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bN&4 == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn4559(m, c, bO+bP, 1)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ax = 4
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	s = bT
	A = bS + ay<<(uint(ax)%32)
	t = ay
	T = bR << (uint(ax) % 32)
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto Y
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if az != 0 {
		goto Z
	}
	aC = A
	aD = t
aa:
	aE = 16
	s = s + aE
	A = aC
	t = aD
	T = T - aE
	goto X
m:
	R = R - 1
	S = S + 16
	goto M
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ca + (t - b9)
	goto m
l:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i = bZ
	V = bY
	aF = aw
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 0 {
		goto m
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if b0&4 != 0 {
		goto ac
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	E = b1
	aG = i + 24
ad:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aH != 10 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if b2 != 1 {
		v = i
		goto n
	}
	v = aI + 8
n:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if b3 != 0 {
		goto af
	}
ag:
	if E != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	b7 = Fn4587(m, c, v)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
g:
	i = aG
	V = V - 1
	aF = E
	goto ab
Z:
	if az != 10 {
		u = s
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bU != 1 {
		u = s
		goto o
	}
	u = aA + 8
o:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if bV != 0 {
		goto ai
	}
	aB = U
aj:
	cf = *(*int64)(unsafe.Add(a, uint32(u)+4))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	aC = A + 16
	aD = t + 1
	goto aa
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bW + 1
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = bX
	goto aj
ac:
	E = aF
	aG = i + 16
	goto ad
ae:
	if aH != 0 {
		v = i
		goto n
	}
	goto g
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b4 + 1
	goto ag
ah:
	m.StepsLeft = b - 1
	b5 = Fn4572(m, c, E, v)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, i, E, aR, F, G, aS, H, I, J, aT, aU, aV, p, K, k int32
	var q, L, N, u, aW, v, O, P, Q, aX, aY, aZ, R, S, a0, a1 int32
	var T, U, V, W, X, Y, Z, aa, r, w, l, x, ab, b, d, g int32
	var e, j, f, a2, ac, ad, ae, a3, a4, a5, af, ag, ah, ai, y, aj int32
	var ak, al, a6, a7, a8, am, z, an, ao, ap, a9, ba, bb, aq, ar, as int32
	var A, at, au, av, bc, bd, be, aw, B, ax, ay, az, bf, bg, bh, aA int32
	var aB, aC, aD, bi, bj, bk, h, s, aE, aF, aG, aH, aI, aJ, bl, bm int32
	var bn, bo, aK, aL, aM, C, bp, aN, aO, aP, n, o, D, aQ, bq int32
	t = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	E = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if aR == E {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto p
	}
	R = t
	S = t
q:
	W = i
	X = R
	Y = p
	Z = S
	aa = 0
r:
	r = W
	w = aa
	l = X
	x = Y
	ab = Z
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w == 0 {
		goto s
	}
	h = r
	s = x
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(h) {
		goto u
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -64 <= aF {
		goto v
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aK = aF&63 | bo<<6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aK
	aL = 1
	aM = h + aL
	C = s - aL
	if C != 0 {
		h = aM
		s = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bp+l<<2))) = aK
	aN = aM
	aO = C
w:
	r = aN
	w = 0
	x = aO
	goto h
e:
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bq)
	m.StepsLeft = c
	return 15
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ
	goto e
a:
	m.StepsLeft = c
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	m.StepsLeft = c
	return 15
g:
	m.StepsLeft = c
	return D
n:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == F {
		D = E
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aS) < uint32(H+I) {
		goto e
	}
	J = H << 2
	if J != 0 {
		goto x
	}
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU + aV
	goto o
x:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aT+I<<2, G, J)
	goto y
j:
	W = U
	X = k
	Y = V
	Z = q
	aa = 1
	goto r
z:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u&63 | a1<<6
	T = 1
	U = i + T
	V = p - T
	goto j
p:
	if uint32(l2) <= uint32(i) {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(k) {
		D = 15
		goto g
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if N == L {
		U = i
		V = p
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(N) <= uint32(u) {
		goto B
	}
C:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(v)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == v {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(q) < uint32(P+k) {
		aQ = i
		goto i
	}
	Q = P << 2
	if Q != 0 {
		goto D
	}
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY + aZ
	R = k
	S = q
	goto q
A:
	K = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	m.StepsLeft = c
	return K
B:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(u) <= uint32(aW) {
		goto z
	}
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aX+k<<2, O, Q)
	goto E
c:
	r = o
	w = 1
	l = d
	x = n
	ab = g
	goto h
k:
	n = aP
	o = b + 1
	goto c
s:
	b = r
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(b) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		D = 0
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(d) {
		goto f
	}
	e = b + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = j & 255
	if 0 <= j {
		goto F
	}
	if uint32(j) <= 4294967263 {
		goto G
	}
	if uint32(j) <= 4294967279 {
		goto H
	}
	if uint32(j) <= 4294967284 {
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(aC+d) {
		goto f
	}
	aD = aC << 2
	if aD != 0 {
		goto J
	}
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bj + bk
	b = e
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a2+d<<2))) = f
	b = e
	goto b
G:
	if !(uint32(j) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 31
		af = 1
		n = af
		o = b + af
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ad+d) {
		goto f
	}
	ae = ad << 2
	if ae != 0 {
		goto L
	}
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4 + a5
	b = e
	goto b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a3+d<<2, ac, ae)
	goto M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 15
	if l2 == e {
		goto N
	}
	if f != 237 {
		goto O
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -96 <= am {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am&31 | 832
	n = 1
	o = b + 2
	goto c
N:
	if f == 224 {
		goto Q
	}
	if f != 237 {
		goto R
	}
	ag = 159
	ah = 128
S:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ah)
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934606
	m.StepsLeft = c
	return 14
Q:
	ag = 191
	ah = 160
	goto S
O:
	if f != 224 {
		goto T
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((ai - -64)&255) <= 223 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai & 63
	n = 1
	o = b + 2
	goto c
T:
	aP = 2
	goto k
U:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(y)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == y {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ak+d) {
		goto d
	}
	al = ak << 2
	if al != 0 {
		goto V
	}
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a7 + a8
	b = e
	goto b
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a6+d<<2, aj, al)
	goto W
P:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == z {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ao+d) {
		goto d
	}
	ap = ao << 2
	if ap != 0 {
		goto X
	}
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + bb
	b = e
	goto b
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a9+d<<2, an, ap)
	goto Y
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 7
	if l2 == e {
		goto Z
	}
	switch f - 240 {
	case 0:
		goto aa
	default:
		aP = 3
		goto k
	case 4:
		goto ab
	}
Z:
	switch f - 240 {
	case 0:
		aq = 191
		ar = 144
		goto l
	default:
	case 4:
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 12884901902
	m.StepsLeft = c
	return 14
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ar)
	goto ad
ac:
	aq = 143
	ar = 128
	goto l
m:
	aA = 2
	n = aA
	o = b + aA
	goto c
ab:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -112 <= aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw&15 | 256
	goto m
aa:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(uint32((as - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as & 63
		goto m
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(A)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == A {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(au+d) {
		goto d
	}
	av = au << 2
	if av != 0 {
		goto af
	}
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd + be
	b = e
	goto b
af:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bc+d<<2, at, av)
	goto ag
ae:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(B)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == B {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) < uint32(ay+d) {
		goto d
	}
	az = ay << 2
	if az != 0 {
		goto ah
	}
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg + bh
	b = e
	goto b
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bf+d<<2, ax, az)
	goto ai
J:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bi+d<<2, aB, aD)
	goto K
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aE = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	m.StepsLeft = c
	return aE
v:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == aG {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ab) < uint32(aI+l) {
		aQ = h
		goto i
	}
	aJ = aI << 2
	if aJ != 0 {
		goto aj
	}
ak:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bm + bn
	aN = h
	aO = s
	goto w
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bl+l<<2, aH, aJ)
	goto ak
}
func Fn4133(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aU, o, C, D, p, E, c, aV, aW, R, S, aX, T, q, U, r int32
	var V, aY, s, W, X, aZ, a0, t, a1, a2, a3, Y, a4, Z, a5, aa int32
	var d, ab, ac, a6, ad, a7, a8, a9, ae, ba, bb, bc, bd, F, be, bf int32
	var bg, e, bh, G, bi, bj, af, bk, ag, i, bl, H, u, j, bm, bn int32
	var ah, bo, bp, ai, I, aj, bq, ak, k, al, am, an, ao, ap, aq, ar int32
	var as, at, br, bs, au, J, av, aw, K, bt, bu, ax, v, bv, L, bw int32
	var w, bx, by, ay, bz, az, bA, aA, bB, bC, N, bD, x, bE, bF, aB int32
	var bG, aC, bH, aD, bI, bJ, bK, y, bL, bM, g, O, bN, z, bO, bP int32
	var aE, bQ, aF, bR, aG, bS, bT, aH, bU, aI, bV, bW, bX, aJ, bY, bZ int32
	var aK, aL, l, b0, aM, b1, aN, b2, b3, aO, b4, b5, b6, P, A, aP int32
	var b7, n, b8, aQ, b9, ca, cb, cc, cd, f, Q, ce, cf, cg, aR, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, B, ct, cu, aS, aT int32
	var h int32
	var cv, cw int64
	_, _, _, _, _ = cd, ci, ck, co, cq
	aU = m.G0
	o = aU - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto o
	}
	t = 0
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[30])) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a3&16 != 0 {
		goto q
	}
	Y = 216
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(a2+Y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Z
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if t != 0 {
		goto s
	}
	aa = 7
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aa
	if t != 0 {
		goto u
	}
	d = 10629580
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if a5&64 != 0 {
		goto w
	}
	ab = 262
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ab
	ac = C & 134217728
	if ac == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a6 == 0 {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(a9) < 2 {
		goto z
	}
	m.StepsLeft = b - 1
	ae = Fn4568(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ae
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bb&64 != 0 {
		F = ae
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bc - 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = bd
i:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn4606(m, F, be, 303)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4457(m, p)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bh == 2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = l0
	if D != 0 {
		goto B
	}
	g = o
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(O)+6)))
	if bN&260 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(O)+36))
	if z == 0 {
		goto c
	}
	if z&1 != 0 {
		goto D
	}
	aE = z
E:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bQ == 1 {
		goto F
	}
	aF = 13594256
G:
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aE + bR<<2
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bS == 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn143(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
c:
	aH = *(*int32)(unsafe.Add(a, _consts[31]))
	if aH != 0 {
		goto H
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aI = bU
I:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32))(m, l0, g)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[32]))
	if bW == l0 {
		goto J
	}
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[30])) = bZ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aK != 0 {
		goto L
	}
M:
	if ac != 0 {
		goto N
	}
O:
	if g != o {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4682(m, g)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
j:
	P = 1
	A = *(*int32)(unsafe.Add(a, _consts[30]))
	if A == 0 {
		h = P
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aP == 0 {
		h = P
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if C&131072|base.B2i32(b7 == 1) != 0 {
		h = P
		goto b
	}
	if C&2097152 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ == 0 {
		goto P
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ca&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4665(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
d:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if cc&4 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = l0
e:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = *(*int32)(unsafe.Add(a, _consts[34]))
	if ct != 0 {
		goto R
	}
	h = B + 28 | 1
b:
	m.G0 = o + 16
	m.StepsLeft = b
	return h
o:
	m.StepsLeft = b - 1
	c = Fn4543(m, E)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4549(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = l0 + 48
	S = 4
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = R
	U = T
	r = aX + T<<(uint(S)%32)
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = *(*int64)(unsafe.Add(a, uint32(q)))
	V = 8
	aY = *(*int32)(unsafe.Add(a, uint32(q+V)))
	*(*int32)(unsafe.Add(a, uint32(r+V))) = aY
	*(*int64)(unsafe.Add(a, uint32(r))) = cv
	s = U + 1
	W = 16
	X = q + W
	if X != R+E<<(uint(S)%32) {
		q = X
		U = s
		r = r + W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0 - aZ + s
	t = c
	goto p
a:
	m.StepsLeft = b
	return 0
q:
	Y = 220
	goto r
s:
	aa = 775
	goto t
u:
	d = t
	goto v
w:
	ab = 6
	goto x
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 775
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a8
	goto h
z:
	F = d
	goto i
A:
	G = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if G&1 != 0 {
		goto T
	}
	af = G
U:
	if af == 0 {
		goto V
	}
W:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(bl) < uint32(i) {
		goto X
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bs&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + i*28
k:
	au = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(i) < uint32(au) {
		goto Y
	}
Z:
	K = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if K&1 != 0 {
		goto aa
	}
	ax = K
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ax
	*(*int32)(unsafe.Add(a, _consts[30])) = l0
	v = *(*int32)(unsafe.Add(a, _consts[35]))
	if v == 1727 {
		goto ac
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if bD&260 != 0 {
		y = v
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if x == 0 {
		y = v
		goto f
	}
	if x&1 != 0 {
		goto ad
	}
	aB = x
ae:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bG == 1 {
		goto af
	}
	aC = 13594256
ag:
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB + bH<<2
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bI == 3 {
		y = v
		goto f
	}
	m.StepsLeft = b - 1
	Fn143(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[35]))
	y = bK
f:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bL | 131072
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto j
T:
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+G)))
	af = bj
	goto U
V:
	m.StepsLeft = b - 1
	Fn3317(m, e)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto W
X:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if bm&1 == 0 {
		goto ah
	}
ai:
	ah = H << 4
	bo = *(*int32)(unsafe.Add(a, uint32(u)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+60))
	ai = bo + bp
	if j == ai {
		goto aj
	}
	k = l0 + ah
	al = 0
	am = j - H
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = k + (ai-j)<<4
	ao = 40
	ap = k + ao
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(an+ao))) = aq
	ar = 32
	cw = *(*int64)(unsafe.Add(a, uint32(k+ar)))
	*(*int64)(unsafe.Add(a, uint32(an+ar))) = cw
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	as = al | aq
	at = am + 1
	if at != 0 {
		k = k - 16
		al = as
		am = at
		goto ak
	}
	if as&65280 == 0 {
		goto l
	}
al:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = br | 524288
l:
	goto k
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn + j*28
	goto ai
aj:
	I = l0 + ah + 41
	aj = j - H
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bq != 0 {
		goto al
	}
	ak = aj + 1
	if ak != 0 {
		I = I - 16
		aj = ak
		goto am
	}
	goto l
Y:
	J = i<<4 + l0 + 56
	av = i - au
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	aw = av + 1
	if aw != 0 {
		J = J + 16
		av = aw
		goto an
	}
	goto Z
aa:
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+K)))
	ax = bu
	goto ab
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if bw&260 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if w == 0 {
		goto g
	}
	if w&1 != 0 {
		goto ao
	}
	ay = w
ap:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bz == 1 {
		goto aq
	}
	az = 13594256
ar:
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = ay + bA<<2
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bB == 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn143(m, l0, aA)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
g:
	h = bv | 1
	goto b
ao:
	bx = *(*int32)(unsafe.Add(a, _consts[7]))
	by = *(*int32)(unsafe.Add(a, uint32(bx+w)))
	ay = by
	goto ap
aq:
	az = 13594260
	goto ar
ad:
	bE = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+x)))
	aB = bF
	goto ae
af:
	aC = 13594260
	goto ag
B:
	g = D
	goto C
D:
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+z)))
	aE = bP
	goto E
F:
	aF = 13594260
	goto G
H:
	aI = aH
	goto I
J:
	bX = *(*int32)(unsafe.Add(a, _consts[34]))
	if bX != 0 {
		goto as
	}
	aJ = g
at:
	m.StepsLeft = b - 1
	Fn147(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto K
as:
	aJ = 0
	goto at
L:
	aL = aK
	l = l0 + 48
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if b0 == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4681(m, b2)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
m:
	aO = aL - 1
	if aO != 0 {
		aL = aO
		l = l + 16
		goto au
	}
	goto M
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn3322(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4404(m, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
Q:
	cd = 13689592
	f = *(*int32)(unsafe.Add(a, _consts[36]))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, _consts[33])) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, _consts[37])) = cf
	*(*int32)(unsafe.Add(a, _consts[36])) = Q
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = cg - f
	if aR == 16384 {
		goto av
	}
	cm = *(*int32)(unsafe.Add(a, _consts[38]))
	if 31 < uint32(cm) {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, _consts[39]))
	if aR == cn {
		co = 13690700
		cp = *(*int32)(unsafe.Add(a, _consts[40]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = cp
		*(*int32)(unsafe.Add(a, _consts[40])) = f
		cq = 13690704
		cr = *(*int32)(unsafe.Add(a, _consts[38]))
		*(*int32)(unsafe.Add(a, _consts[38])) = cr + 1
		goto e
	}
n:
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto e
av:
	ch = *(*int32)(unsafe.Add(a, _consts[41]))
	if 31 < uint32(ch) {
		goto n
	}
	ci = 13690708
	cj = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cj
	*(*int32)(unsafe.Add(a, _consts[42])) = f
	ck = 13690712
	cl = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = cl + 1
	goto e
R:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if cu != 149 {
		goto aw
	}
	aT = B
ax:
	h = aT | 1
	goto b
aw:
	*(*int32)(unsafe.Add(a, _consts[43])) = B
	aS = 13689968
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	aT = aS
	goto ax
}
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, u, g, h, v, k, w, d, l, n, x, y, e, z int32
	var A, o, B, i, C, p, D, q, E, F, f, G, H, r, I, J int32
	var s, K int32
	var L, N, O int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v < 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 10 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = f
a:
	m.StepsLeft = b
	return l1 + 28
c:
	if h == 12 {
		goto e
	}
	d = g
	l = h
f:
	if l&255 == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	o = e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if C == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4681(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	d = k
	l = w
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = y
	goto h
b:
	m.StepsLeft = b
	return 0
d:
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if J == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	goto a
i:
	m.StepsLeft = b - 1
	Fn5010(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4822(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aJ, h, c, d, H, I, J, K, L, N, aK, aL, O, l, aM int32
	var P, aN, aO, aP, aQ, q, aR, aS, aT, aU, aV, aW, Q, e, aX, aY int32
	var aZ, a0, a1, R, a2, a3, S, a4, T, a5, a6, a7, U, a8, a9, i int32
	var ba, bb, V, bc, f, W, X, Y, x, Z, bd, be, bf, n, y, aa int32
	var bg, ab, bh, bi, bj, r, ac, ad, bk, ae, bl, af, s, bm, z, bn int32
	var bo, bp, ag, bq, br, bs, ah, bt, bu, ai, bv, g, aj, ak, al, A int32
	var am, bw, bx, by, o, B, an, bz, ao, bA, bB, bC, t, ap, aq, bD int32
	var ar, bE, as, p, at, bF, au, bG, bH, av, bI, bJ, bK, j, bL, aw int32
	var bM, bN, bO, bP, ax, bQ, bR, bS, bT, bU, ay, bV, az, aA, k, bW int32
	var bX, bY, aB, bZ, aC, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var C, D, E, u, cb, aD, F, cc, aE, aF, cd, ce, v, aG, aH, cf int32
	var cg, ch, ci, cj, ck, cl, w, cm, cn, co, cp, aI, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	G = 0
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == G {
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	H = d - 512
	if int32(1)<<(uint(H)%32)&327223 != 0 {
		goto l
	}
	I = 0
m:
	if I != 0 {
		goto e
	}
	J = d - 257
	if int32(1)<<(uint(J)%32)&266271 != 0 {
		goto n
	}
	K = 0
o:
	if int32(1)<<(uint(d)%32)&25 != 0 {
		goto p
	}
	L = 0
q:
	N = 2
	if K|L|(base.B2i32(uint32(d-128) < uint32(N))|base.B2i32(uint32(d-770) < uint32(N))) != 0 {
		goto e
	}
	if d == 64 {
		goto c
	}
	if base.B2i32(d == 69)|base.B2i32(d == 549)|base.B2i32(d == 1028) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8481087, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8572793, 0)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8673447, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8572737, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8481087, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8572635, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8761856, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8702461, 0)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8438895, 0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8418503, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8481663, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8499860, 0)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = h + 32
	m.StepsLeft = b
	return
e:
	switch d - 257 {
	case 0:
		goto C
	case 1, 2, 3:
		goto b
	case 4:
		goto D
	default:
	}
	switch d - 516 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	if d == 0 {
		goto G
	}
	if d == 69 {
		goto H
	}
	if d == 128 {
		goto I
	}
	if d == 275 {
		goto J
	}
	if d == 527 {
		goto K
	}
	if d != 770 {
		goto b
	}
E:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aL != 516 {
		goto L
	}
	O = 12
M:
	l = *(*int32)(unsafe.Add(a, uint32(O+c)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aM != 3 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if aN == 1 {
		goto N
	}
O:
	aQ = *(*int32)(unsafe.Add(a, _consts[44]))
	q = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aR&64 == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	aT = *(*int32)(unsafe.Add(a, _consts[44]))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	aV = Fn4833(m, aT, aU)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aV
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if aX != 516 {
		goto S
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if aY != 64 {
		goto t
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aZ != 6 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	m.StepsLeft = b - 1
	R = Fn4834(m, a0, a1, h+8)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a3 == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn4681(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a7&64 != 0 {
		goto T
	}
	U = 262
U:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if a8 != 1 {
		goto b
	}
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(a9)
b:
	m.StepsLeft = b - 1
	Fn605(m, c, 2816, l1)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto c
l:
	I = base.B2i32(uint32(H) <= 18)
	goto m
n:
	K = base.B2i32(uint32(J) <= 18)
	goto o
p:
	L = base.B2i32(uint32(d) <= 4)
	goto q
a:
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	Fn603(m, c)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn586(m, 2)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	goto b
S:
	m.StepsLeft = b - 1
	Fn4835(m, e)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if cq != 64 {
		goto r
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if cr == 6 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8674021, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cg&16 == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ch != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	ci = Fn4836(m, h+8, c, 2)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn603(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn577(m, 12)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 66
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto c
I:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = c + 12
	D = ca
	E = 0
	u = G
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto W
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if F != 4 {
		goto X
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+2)))
	v = base.B2i32(ce == 1)
Y:
	if base.B2i32(v == 0)&u != 0 {
		goto y
	}
	if E&1 != 0 {
		goto Z
	}
	aG = u
	aH = v
aa:
	C = C + 4
	D = D - 1
	E = aH
	u = aG
	goto V
K:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b3 == 0 {
		goto z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4835(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if b8 != 3 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8572496, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if b0 != 8 {
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b1 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8418456, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(av)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[0])) = bJ
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(av)+2)))
	m.StepsLeft = b - 1
	j = Fn4828(m, bI, bK, h+7)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	m.StepsLeft = b - 1
	bM = Fn4829(m, h+8, j, aw)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn603(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ay = 0
	bV = *(*int32)(unsafe.Add(a, _consts[45]))
	if bV != 0 {
		goto ac
	}
	az = ay
ad:
	if aw != 0 {
		goto ae
	}
	aA = az
af:
	m.StepsLeft = b - 1
	k = Fn577(m, 24)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aA)
	bX = 65
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bX)
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bY&64 != 0 {
		goto ag
	}
	aB = 262
ah:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bZ
	aC = k
ai:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	goto b
J:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bv != 64 {
		goto A
	}
	g = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, _consts[46]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+260))
	A = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aj == A {
		goto aj
	}
	o = aj
	B = ak
ak:
	an = *(*int32)(unsafe.Add(a, uint32(B)+264))
	bz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if bz == o {
		goto al
	}
	t = o
	ap = B
am:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if bD != t {
		goto an
	}
	ar = 16
	m.StepsLeft = b - 1
	bE = Fn4731(m, g+ar, t, aq+ar, t)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto ao
	}
	as = 3
ap:
	p = as
f:
	if p != 3 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8557252, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ba != 64 {
		goto B
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bb != 6 {
		goto ar
	}
as:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, _consts[46]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+260))
	x = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if W == x {
		goto at
	}
	n = W
	y = X
au:
	aa = *(*int32)(unsafe.Add(a, uint32(y)+264))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bg == n {
		goto av
	}
	r = n
	ac = y
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	bk = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bk != r {
		goto ax
	}
	ae = 16
	m.StepsLeft = b - 1
	bl = Fn4731(m, f+ae, r, ad+ae, r)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto ay
	}
	af = 3
az:
	s = af
g:
	switch s {
	case 0:
		goto aA
	default:
	case 3:
		goto aB
	}
i:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	bu = bt | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bu)
	goto b
L:
	O = 16
	goto M
N:
	aO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+2)))
	if aP == 1 {
		goto R
	}
	goto O
P:
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aS + 1
	goto Q
T:
	U = 6
	goto U
ar:
	V = 0
	m.StepsLeft = b - 1
	Fn4505(m, V, 8626493, V)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto as
aA:
	m.StepsLeft = b - 1
	z = Fn4830(m, i)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bo&64 != 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = bp - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
j:
	if f == z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	br = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(bs)
	if br&64 != 0 {
		goto aC
	}
	ah = 262
aD:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ah
	goto i
aB:
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8466692, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Z = 16
	m.StepsLeft = b - 1
	bd = Fn4731(m, f+Z, x, Y+Z, x)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, _consts[46]))
		bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
		n = bf
		y = be
		goto au
	}
	s = 1
	goto g
av:
	ab = 16
	m.StepsLeft = b - 1
	bh = Fn4731(m, f+ab, n, aa+ab, n)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		bi = *(*int32)(unsafe.Add(a, _consts[46]))
		bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
		r = bj
		ac = bi
		goto aw
	}
	s = 2
	goto g
ax:
	s = 0
	goto g
ay:
	af = 0
	goto az
aC:
	ah = 6
	goto aD
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
aE:
	m.StepsLeft = b - 1
	Fn4966(m, g)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto d
aj:
	am = 16
	m.StepsLeft = b - 1
	bw = Fn4731(m, g+am, A, al+am, A)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[46]))
		by = *(*int32)(unsafe.Add(a, uint32(g)+12))
		o = by
		B = bx
		goto ak
	}
	p = 1
	goto f
al:
	ao = 16
	m.StepsLeft = b - 1
	bA = Fn4731(m, g+ao, o, an+ao, o)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		bB = *(*int32)(unsafe.Add(a, _consts[46]))
		bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
		t = bC
		ap = bB
		goto am
	}
	p = 2
	goto f
an:
	p = 0
	goto f
ao:
	as = 0
	goto ap
aq:
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if at&64 != 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	au = bF - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto d
	}
	if at&128 == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn18598(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
ab:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bO&64 != 0 {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = bP - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4966(m, j)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn603(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bS = Fn579(m, h+8)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aC = bS
	goto ai
ac:
	az = 2048
	goto ad
ae:
	aA = ay
	goto af
ag:
	aB = 6
	goto ah
Z:
	if v != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8427268, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if u == 0 {
		goto b
	}
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cb)
	goto b
X:
	if F != 549 {
		goto aF
	}
	aE = 1
	aF = 0
	if E&aE == aF {
		aG = aE
		aH = aF
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8427268, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if F != 258 {
		v = 0
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8724150, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5015(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, be, bf, bg, bh, ag, bi, bj, bk, bl, d, bm, ah, f, o, ai int32
	var p, q, aj, g, bn, B, ak, C, al, am, bo, D, an, ao, ap, aq int32
	var r, E, bp, ar, bq, as, at, au, br, F, s, av, G, aw, ax, bs int32
	var H, ay, az, aA, t, I, bt, aB, bu, aC, aD, aE, bv, J, bw, aF int32
	var u, aG, bx, aH, aI, aJ, e, aK, v, aL, k, by, K, aM, bz, l int32
	var w, aN, bA, aO, aP, x, L, N, aQ, aR, bB, aS, O, P, aT, bC int32
	var Q, aU, bD, y, R, j, aV, i, n, S, bE, aW, T, U, aX, bF int32
	var V, aY, aZ, bG, bH, a0, bI, W, a1, bJ, X, a2, a3, bK, a4, a5 int32
	var z, Y, Z, a6, a7, bL, aa, ab, a8, ac, ad, ae, a9, bM, bN, h int32
	var ba, bO, bP, af, bQ, bb, A, bc, bR, bd, bS, bT int32
	c = *(*int32)(unsafe.Add(a, _consts[47]))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be != 0 {
		goto h
	}
	ag = l0 & 2097151
	if ag == 0 {
		goto i
	}
	d = l0 & -2097152
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == bm {
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh == 0 {
		m.StepsLeft = b
		return bg
	}
a:
	m.StepsLeft = b
	return 0
i:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bk = Fn4981(m, c, l0, l1, l1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b
	return bk
k:
	m.StepsLeft = b - 1
	bi = Fn4975(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b
	return bi
e:
	if f != 0 {
		goto l
	}
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ - g
	bb = ap + q<<2
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	if A != l0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4963(m, 8910559)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return 0
b:
	if uint32(h) < uint32(l1) {
		goto o
	}
	ba = l1
p:
	m.StepsLeft = b - 1
	bO = Fn4982(m, c, l0, f, ba)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.StepsLeft = b
	return bO
q:
	m.StepsLeft = b - 1
	Fn4963(m, 8910559)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ah = 8
	if uint32(l1) <= uint32(ah) {
		goto r
	}
	f = l1
s:
	o = int32(uint32(ag) >> 12)
	ai = d | o<<2
	p = *(*int32)(unsafe.Add(a, uint32(ai)+432))
	if p < 0 {
		goto t
	}
	if l0&4095|base.B2i32(uint32(p) <= 1073741823) != 0 {
		goto c
	}
	e = p << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto b
	}
	aK = f + 4095
	v = aK & 4190208
	if v == e {
		goto d
	}
	aL = ai + 432
	k = int32(uint32(aK) >> 12)
	if uint32(v) < uint32(e) {
		goto u
	}
	R = o + k
	if 512 < uint32(R) {
		h = e
		goto b
	}
	j = d + 368
	aV = int32(uint32(e) >> 12)
	i = aV + o
	n = int32(uint32(i) >> 5)
	S = k - aV
	if S == 1 {
		goto v
	}
	aW = i & 31
	T = R - 1
	U = int32(uint32(T) >> 5)
	if U != n {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	W = -1
	a1 = bI & (W << (uint(aW) % 32) & int32(uint32(W)>>(uint(T^W)%32)))
x:
	if a1 != 0 {
		h = e
		goto b
	}
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = bJ + (v - e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) < uint32(a2) {
		goto z
	}
	a3 = X
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bK - S
	if S == 1 {
		goto B
	}
	a4 = i & 31
	a5 = 5
	z = int32(uint32(i) >> (uint(a5) % 32))
	Y = R - 1
	Z = int32(uint32(Y) >> (uint(a5) % 32))
	if z != Z {
		goto C
	}
	ac = -1
	ad = z
	ae = ac << (uint(a4) % 32) & int32(uint32(ac)>>(uint(Y^ac)%32))
g:
	a9 = j + ad<<2
	bM = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bM | ae
	*(*int32)(unsafe.Add(a, uint32(aL))) = k | 1073741824
d:
	m.StepsLeft = b
	return l0
r:
	f = ah
	goto s
t:
	q = p & 31
	aj = q << 2
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[48])))
	if uint32(f) <= uint32(g) {
		goto D
	}
	if 3072 < uint32(l1) {
		h = g
		goto b
	}
	F = f - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 64 {
		goto E
	}
	av = base.I32_clz(F)
	G = int32(uint32(F)>>(uint(29-av)%32)) - av<<2 + 104
F:
	aw = G << 2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = ax + bs
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	if uint32(H) < uint32(s) {
		goto G
	}
	ay = H
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = c + 20
	aA = aw + az
	t = *(*int32)(unsafe.Add(a, uint32(aA)))
	if t != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	aE = Fn4976(m, c, G)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aE == 0 {
		goto f
	}
	J = aE
J:
	if g != 0 {
		goto K
	}
L:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw - g
	aF = az + q<<2
	u = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l0 == u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aG = l0 + g - 4
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = 16711935
	*(*int32)(unsafe.Add(a, uint32(aG))) = bx ^ (aG ^ (base.I32_rotr(u, int32(24))&aH | base.I32_rotr(u&aH, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(aF))) = l0
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aI) < uint32(s) {
		goto M
	}
	aJ = aI
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	m.StepsLeft = b
	return J
D:
	if q == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[49])))
	if uint32(bn) < uint32(f) {
		goto d
	}
	B = f - 1
	if uint32(l1) <= 64 {
		goto O
	}
	ak = base.I32_clz(B)
	C = int32(uint32(B)>>(uint(29-ak)%32)) - ak<<2 + 104
P:
	al = C << 2
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[48])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = am + bo
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) < uint32(an) {
		goto Q
	}
	ao = D
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	ap = c + 20
	aq = al + ap
	r = *(*int32)(unsafe.Add(a, uint32(aq)))
	if r != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	au = Fn4976(m, c, C)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if au != 0 {
		af = au
		goto e
	}
	goto f
O:
	C = int32(uint32(B) >> 3)
	goto P
Q:
	ao = an
	goto R
S:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(aq))) = E
	af = r
	goto e
T:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = r + am - 4
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bp ^ (bq ^ ar)
	at = 16711935
	if E != base.I32_rotr(as&at, int32(8))|base.I32_rotr(as, int32(24))&at {
		goto c
	}
	goto U
E:
	G = int32(uint32(F) >> 3)
	goto F
G:
	ay = s
	goto H
I:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	J = t
	goto J
V:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = t + ax - 4
	bu = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bt ^ (bu ^ aB)
	aD = 16711935
	if I != base.I32_rotr(aC&aD, int32(8))|base.I32_rotr(aC, int32(24))&aD {
		goto c
	}
	goto W
K:
	base.MemoryCopy(m, J, l0, g)
	goto L
M:
	aJ = s
	goto N
u:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = e - v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by - K
	*(*int32)(unsafe.Add(a, uint32(aL))) = k | 1073741824
	aM = int32(uint32(K) >> 12)
	bz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM + bz
	l = o + k
	w = d + 368
	if K == 4096 {
		goto X
	}
	aO = l & 31
	aP = 5
	x = int32(uint32(l) >> (uint(aP) % 32))
	L = l + aM - 1
	N = int32(uint32(L) >> (uint(aP) % 32))
	if x != N {
		goto Y
	}
	aU = w + x<<2
	bD = *(*int32)(unsafe.Add(a, uint32(aU)))
	y = -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bD & (y<<(uint(aO)%32)&int32(uint32(y)>>(uint(L^y)%32)) ^ y)
	m.StepsLeft = b
	return l0
X:
	aN = w + int32(uint32(l)>>3)&262140
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA & base.I32_rotl(int32(-2), l)
	m.StepsLeft = b
	return l0
Y:
	aQ = x << 2
	aR = w + aQ
	bB = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bB & int32(int64(aS<<(uint(aO)%32))^int64(aS))
	O = x - N + 1
	P = d + aQ + 372
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 0 {
		aT = w + N<<2
		bC = *(*int32)(unsafe.Add(a, uint32(aT)))
		Q = -1
		*(*int32)(unsafe.Add(a, uint32(aT))) = bC & (int32(uint32(Q)>>(uint(L^Q)%32)) ^ Q)
		m.StepsLeft = b
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	O = O + 1
	P = P + 4
	goto Z
v:
	bE = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if int32(uint32(bE)>>(uint(i)%32))&1 == 0 {
		goto y
	}
	h = e
	goto b
w:
	aX = n << 2
	bF = *(*int32)(unsafe.Add(a, uint32(j+aX)))
	if int32(uint32(bF)>>(uint(aW)%32)) != 0 {
		h = e
		goto b
	}
	V = d + aX + 372
	aY = n - U
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY + 1
	if aZ == 0 {
		bH = *(*int32)(unsafe.Add(a, uint32(j+U<<2)))
		a0 = -1
		a1 = bH & int32(uint32(a0)>>(uint(T^a0)%32))
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if bG == 0 {
		V = V + 4
		aY = aZ
		goto aa
	}
	h = e
	goto b
z:
	a3 = a2
	goto A
B:
	ad = int32(uint32(i) >> 5)
	ae = int32(1) << (uint(i) % 32)
	goto g
C:
	a6 = z << 2
	a7 = j + a6
	bL = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = int32(int64(bL) | int64(int32(-1)<<(uint(a4)%32)))
	aa = z - Z + 1
	ab = d + a6 + 372
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 0 {
		a8 = -1
		ad = Z
		ae = int32(uint32(a8) >> (uint(Y^a8) % 32))
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = -1
	aa = aa + 1
	ab = ab + 4
	goto ab
o:
	ba = h
	goto p
l:
	base.MemoryCopy(m, af, l0, f)
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	bc = l0 + g - 4
	bR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = 16711935
	*(*int32)(unsafe.Add(a, uint32(bc))) = bR ^ (bc ^ (base.I32_rotr(A, int32(24))&bd | base.I32_rotr(A&bd, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(bb))) = l0
	m.StepsLeft = b
	return af
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, f, bg, H, bh, q, bi, bj, bk, bl, v, bm, I, bn, bo, aj int32
	var bp, bq, ak, al, br, bs, l, n, d, bt, bu, am, bv, bw, an, bx int32
	var by, bz, bA, bB, bC, bD, bE, ao, ap, bF, bG, bH, bI, w, bJ, aq int32
	var bK, bL, bM, bN, c, ar, x, y, as, o, h, bO, at, bP, bQ, au int32
	var J, K, z, av, aw, A, L, ax, ay, r, N, O, P, az, aA, Q int32
	var s, aB, aC, aD, aE, aF, R, aG, S, bR, bS, B, bT, aH, T, aI int32
	var aJ, aK, U, V, bU, bV, bW, bX, bY, W, bZ, b0, b1, b2, b3, aL int32
	var aM, b4, b5, b6, b7, b8, aN, b9, i, X, ca, aO, aP, aQ, aR, cb int32
	var cc, cd, ce, cf, aS, Y, cg, Z, p, ch, ci, aT, aa, t, aU, aV int32
	var aW, aX, ab, aY, aZ, ac, cj, ck, C, cl, a0, ad, a1, a2, a3, ae int32
	var af, cm, cn, co, g, a4, ag, ah, a5, cp, a6, D, cq, cr, cs, ct int32
	var cu, cv, cw, E, cx, F, cy, u, a7, e, G, cz, cA, cB, cC, a8 int32
	var cD, cE, cF, cG, cH, cI, cJ, a9, ai, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, j, cX, ba, bb, cY, cZ, bc, c0, bd, c1 int32
	var be, c2, c3, c4, c5, c6 int32
	var k int64
	_, _ = bT, cl
	bf = m.G0
	f = bf - 48
	m.G0 = f
	if l0 == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bg == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if bh != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if q == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if bi != 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if bj != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if bk != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if bl != 0 {
		goto c
	}
m:
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	v = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 4, 522, 2, v, v, v, v, 8945258, f+32)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 0
c:
	I = 0
	if base.B2i32(l2 == I)|l3 != 0 {
		l = l1
		n = I
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bn != 0 {
		goto v
	}
	ak = 0
	m.StepsLeft = b - 1
	al = Fn5418(m, l1, l2, ak, ak)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if al != 0 {
		l = l1
		n = al
		goto i
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
b:
	m.G0 = f + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if d != 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bB != 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bH = Fn5451(m, ao, 0, n)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	w = bH
n:
	if w != 0 {
		c = w
		goto h
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
v:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	aj = Fn5546(m, bo, l2, l1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aj != 0 {
		l = aj
		n = I
		goto i
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
h:
	if 0 < l4 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = -1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch b4 - 1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aN != 0 {
		i = aN
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = b9
j:
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if X == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = c
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ca == 3 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aO == 0 {
		goto o
	}
	aP = 65535
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if uint32(aP) <= uint32(aQ) {
		goto F
	}
	aR = aQ
G:
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(aR)
o:
	m.StepsLeft = b - 1
	cb = Fn6093(m, l0, c)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb < 0 {
		goto H
	}
	if l7 != 0 {
		goto I
	}
	Y = l6
J:
	if l3 == 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cg != 0 {
		goto f
	}
	Z = c + 36
	p = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 == ch {
		g = p
		goto d
	}
	if l2 != 0 {
		goto K
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if a3 == 2147483647 {
		g = p
		goto d
	}
	ae = a3
	af = a2
L:
	cm = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if ae < cm {
		g = p
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+ae*20)))
	g = co
d:
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	if g != 0 {
		goto f
	}
	a4 = 8598245
	if l2 == a4 {
		goto M
	}
	if l2 == 0 {
		goto N
	}
	ag = l2
	ah = a4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a5 != cp {
		goto P
	}
	a6 = 1
	if a5 != 0 {
		ag = ag + a6
		ah = ah + a6
		goto O
	}
	D = 1
k:
	if D == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	cq = Fn5474(m, c, l2, Z)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if 0 <= cq {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
p:
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ct != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	cu = Fn5425(m, c, 0, l2)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto Q
	}
	if l2 != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	F = 0
	m.StepsLeft = b - 1
	Fn6051(m, l0, 3, 201, 1, F, F, F, F, 8972023, f+16)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
f:
	if 0 < Y {
		goto S
	}
T:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cY == 0 {
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cZ&1 != 0 {
		goto b
	}
	bc = l0 + 108
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bd = Fn5415(m, bc, c0)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if 0 < bd {
		goto q
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = be
	if be <= bd {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
q:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c3 = Fn5411(m, bc, c2)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = c3 & c5
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c6 | 1
	goto b
r:
	bK = *(*int32)(unsafe.Add(a, _consts[50]))
	if bK == 0 {
		c = d
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, _consts[51]))
	if bL == 0 {
		c = d
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[bM].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	c = d
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aq
	goto r
w:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = bu - am
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if bw != 0 {
		goto U
	}
	if n != 0 {
		aq = n
		goto s
	}
	m.StepsLeft = b - 1
	an = Fn5058(m, l)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	if an != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	m.T0[bz].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
U:
	aq = l
	goto s
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	bD = Fn5451(m, bC, 0, l)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	w = bD
	goto n
y:
	ap = 0
	m.StepsLeft = b - 1
	bF = Fn5450(m, ao, ap, l, ap)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	w = bF
	goto n
z:
	ar = l4
	x = l5
	y = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(x+4)))
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	h = Fn5425(m, 0, as, o)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if h != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aL = y
X:
	aM = ar - 1
	if aM != 0 {
		ar = aM
		x = x + 8
		y = aL
		goto V
	}
	goto A
W:
	if y == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h
Z:
	at = 0
	if base.B2i32(l3 == at)|base.B2i32(l2 != o) == at {
		goto aa
	}
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if o == bP {
		goto e
	}
	if o != 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if aK == 2147483647 {
		goto e
	}
	U = aJ
	V = aK
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if V < bU {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(bV+V*20))) = h
e:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bW != 0 {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bX == 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bY == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if W == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+44))
	if bZ == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	b0 = Fn5404(m, l0+108, W, c, l2, h, as)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b0 & b2
g:
	aL = h
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	goto ab
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+24))
	J = base.I32_rotl(au, int32(15))
	K = au ^ 15104
	z = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = o + z
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw == 0 {
		r = J
		N = K
		goto l
	}
	A = (K + aw) * 9
	L = base.I32_rotl(A+J, int32(7)) * 5
	if z == -2 {
		r = L
		N = A
		goto l
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	if ax == 0 {
		r = L
		N = A
		goto l
	}
	ay = (A + ax) * 9
	J = base.I32_rotl(ay+L, int32(7)) * 5
	K = ay
	z = z + 2
	goto ae
af:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	s = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if s == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aC = (s - 1) & aA
	aD = aB + aC<<3
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		goto e
	}
	aF = aE
	R = aD
	aG = aC
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if base.B2i32(S == 2147483647)|base.B2i32(aF != aA) == 0 {
		goto ah
	}
ai:
	B = aG + 1
	bT = base.B2i32(B == s)
	if B == s {
		goto aj
	}
	aH = B
ak:
	if B == s {
		goto al
	}
	T = R + 8
am:
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if aI != 0 {
		aF = aI
		R = T
		aG = aH
		goto ag
	}
	goto e
an:
	O = r ^ N + base.I32_rotl(r, int32(14))
	P = r ^ O + base.I32_rotl(O, int32(26))
	az = P ^ O + base.I32_rotl(P, int32(5))
	aA = az ^ P + base.I32_rotl(az, int32(24)) | -2147483648
	goto af
l:
	goto an
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+S<<3)))
	if bS == o {
		U = Q
		V = S
		goto ad
	}
	goto ai
aj:
	aH = 0
	goto ak
al:
	T = aB
	goto am
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+48))
	i = b8
	goto j
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+44))
	i = b6
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	goto E
F:
	aR = aP
	goto G
H:
	m.StepsLeft = b - 1
	Fn5470(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5431(m, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
I:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cf&4 != 0 {
		goto ao
	}
	aS = l7
ap:
	Y = l6 - aS
	goto J
ao:
	aS = 0
	goto ap
K:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	m.StepsLeft = b - 1
	aT = Fn5540(m, ci, l2)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	t = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if t == 0 {
		g = p
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aV = (t - 1) & aT
	aW = aU + aV<<3
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		g = p
		goto d
	}
	ab = aW
	aY = aV
	aZ = aX
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if base.B2i32(ac == 2147483647)|base.B2i32(aT != aZ) == 0 {
		goto ar
	}
as:
	C = aY + 1
	cl = base.B2i32(C == t)
	if C == t {
		goto at
	}
	a0 = C
au:
	if C == t {
		goto av
	}
	ad = ab + 8
aw:
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a1 != 0 {
		ab = ad
		aY = a0
		aZ = a1
		goto aq
	}
	g = p
	goto d
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+ac<<3)))
	if ck == l2 {
		ae = ac
		af = aa
		goto L
	}
	goto as
at:
	a0 = 0
	goto au
av:
	ad = aU
	goto aw
M:
	D = 1
	goto k
N:
	D = 0
	goto k
P:
	D = 0
	goto k
Q:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
R:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	m.StepsLeft = b - 1
	Fn6051(m, l0, 3, 201, 1, l2, E, E, E, 8972063, f)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto f
S:
	u = 0
	a7 = Y
	e = l8
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if G == 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if cz != 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if cA != 0 {
		goto ay
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = 0
	m.StepsLeft = b - 1
	ai = Fn5418(m, cJ, G, a9, a9)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if ai == 0 {
		goto az
	}
	cM = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cN = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	cO = Fn5240(m, l0, ai, 0, cM, cN)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	m.T0[cQ].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	j = cO
u:
	if j != 0 {
		goto aA
	}
	ba = u
aB:
	bb = a7 - 1
	if bb != 0 {
		u = ba
		a7 = bb
		e = e + 20
		goto ax
	}
	goto T
t:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	cT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cU = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	cV = Fn5240(m, l0, cS, G, cT, cU)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	j = cV
	goto u
ay:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	a8 = Fn5546(m, cB, G, cC)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if a8 == 0 {
		goto aC
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	cG = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	cH = Fn5240(m, l0, a8, 0, cF, cG)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	j = cH
	goto u
aC:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
az:
	m.StepsLeft = b - 1
	Fn6049(m, l0)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
aA:
	if u == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
aE:
	ba = j
	goto aB
aD:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(cX)+44)) = j
	goto aE
}
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bl, n, bm, Z, f, bn, u, d, i, g, e, aD, aE, aF, aG int32
	var bo, bp, bq, br, aH, aa, I, aI, aJ, E, aK, aL, aM, P, ab, aN int32
	var bs, bt, aO, J, ac, aP, aQ, ad, aR, aS, ae, aT, aU, aV, af, F int32
	var ag, aW, aX, p, bu, aY, aZ, a0, bv, a1, a2, a3, bw, j, bx, by int32
	var bz, bA, bB, a4, bC, bD, ah, v, bE, bF, bG, K, L, a5, a6, bH int32
	var bI, bJ, a7, bK, c, bL, a8, bM, bN, a9, ba, bO, bP, bQ, ai, Q int32
	var R, S, bR, bS, aj, ak, bb, T, bc, bd, q, G, H, o, l, N int32
	var bT, al, am, an, O, bU, bV, bW, bX, ao, U, bY, bZ, b0, ap, be int32
	var aq, ar, as, r, w, x, s, b1, b2, z, y, bf, b3, b4, at, bg int32
	var b5, b6, au, av, V, b7, h, b8, bh, b9, ca, cb, cc, cd, ce, bi int32
	var cf, k, cg, bj, ch, ci, cj, ck, cl, aw, ax, ay, cm, az, aA, aB int32
	var bk, cn, co, cp, A, cq, aC, cr, cs, ct, W, cu, X, Y int32
	var B, C, D int64
	_, _ = bs, bT
	t = 0
	bl = m.G0
	n = bl - 16
	m.G0 = n
	if l2 == t {
		az = t
		aA = t
		aB = n
		goto n
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bm == 0 {
		az = t
		aA = t
		aB = n
		goto n
	}
	Z = -1
	m.StepsLeft = b - 1
	f = Fn5159(m, 50)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if f == 0 {
		X = n
		Y = Z
		goto g
	}
	if l3 != 0 {
		goto H
	}
	bg = -1
	if f == 0 {
		au = bg
		goto o
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if b5&3 != 0 {
		au = bg
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	au = base.B2i32(b6 == 0)
o:
	if au != 0 {
		goto p
	}
	av = t
	V = 0
I:
	b7 = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	h = m.T0[b7].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if h == 0 {
		A = av
		goto b
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = bh
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 10697384
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 3
	b9 = *(*int32)(unsafe.Add(a, _consts[50]))
	if b9 == bh {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[51]))
	if ca == 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[cb].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l0
	m.StepsLeft = b - 1
	cd = Fn5161(m, f)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cd
	if V == 0 {
		aw = h
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = h
	ax = h
	ay = av
s:
	m.StepsLeft = b - 1
	Fn5162(m, f)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	az = ax
	aA = ay
	aB = n
n:
	if l1 != 0 {
		goto J
	}
K:
	X = aB
	Y = 0
g:
	m.G0 = X + 16
	m.StepsLeft = b
	return Y
h:
	if W == 0 {
		X = n
		Y = Z
		goto g
	}
	m.StepsLeft = b - 1
	Fn5436(m, W)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	X = n
	Y = Z
	goto g
i:
	m.StepsLeft = b - 1
	Fn5162(m, f)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	m.T0[cs].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	W = aC
	goto h
b:
	m.StepsLeft = b - 1
	Fn5162(m, f)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	W = A
	goto h
L:
	m.StepsLeft = b - 1
	Fn5431(m, k)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5162(m, f)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp == 0 {
		W = bi
		goto h
	}
a:
	m.StepsLeft = b
	return 0
r:
	ax = aw
	ay = aw
	goto s
p:
	bi = 0
	cf = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	k = m.T0[cf].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if k == 0 {
		A = bi
		goto b
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 10697384
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3
	m.StepsLeft = b - 1
	bj = Fn5058(m, 8993003)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = bj
	if bj == 0 {
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, _consts[50]))
	if ci == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, _consts[51]))
	if cj == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	m.T0[ck].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l0
	aw = k
	goto r
M:
	if y != 0 {
		ax = z
		ay = y
		goto s
	}
	goto p
H:
	u = l2
	d = l3
	i = t
	g = l2
	e = t
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aD != 38 {
		goto N
	}
	if u != g {
		goto O
	}
P:
	if 3 <= uint32(d) {
		goto Q
	}
	bs = base.B2i32(d == 1)
	if d == 1 {
		z = i
		y = e
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bt != 35 {
		goto R
	}
	if d == 2 {
		z = i
		y = e
		goto d
	}
S:
	aO = 0
	J = aO
	ac = aO
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = g + J
	aQ = aP + 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ad == 59 {
		goto U
	}
	if 9 < uint32((ad-48)&255) {
		goto V
	}
	aR = 1114112
	aS = ac*10 + ad - 48
	if aR <= aS {
		goto W
	}
	ae = aS
X:
	aT = J + 1
	if d-2 != aT {
		J = aT
		ac = ae
		goto T
	}
	q = d + g
	G = ae
	H = 0
j:
	if G == 0 {
		goto Y
	}
	o = n + 6
	if 1114111 < G {
		goto Z
	}
	l = G
aa:
	N = 0
	if base.B2i32(o == N)|base.B2i32(l < N) != 0 {
		ao = N
		goto u
	}
	if 128 <= uint32(l) {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(l)
	ao = 1
u:
	U = ao
k:
	bY = 0
	*(*uint8)(unsafe.Add(a, uint32(U+o))) = uint8(bY)
	m.StepsLeft = b - 1
	bZ = Fn5173(m, f, o)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		aq = q
		ar = H
		as = q
		goto v
	}
	A = e
	goto b
d:
	bf = -1
	if f == 0 {
		at = bf
		goto w
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if b3&3 != 0 {
		at = bf
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = base.B2i32(b4 == 0)
w:
	if at != 0 {
		goto M
	}
	av = y
	V = z
	goto I
c:
	if r == x {
		z = w
		y = s
		goto d
	}
	m.StepsLeft = b - 1
	b1 = Fn5172(m, f, r, x-r)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		A = s
		goto b
	}
	z = w
	y = s
	goto d
ac:
	r = af
	w = i
	x = ag + 1
	s = e
	goto c
N:
	if aD == 0 {
		r = u
		w = i
		x = g
		s = e
		goto c
	}
	aE = 1
	aF = g + aE
	aG = d - aE
	if aG != 0 {
		d = aG
		g = aF
		goto e
	}
	r = u
	w = i
	x = aF
	s = e
	goto c
O:
	m.StepsLeft = b - 1
	bo = Fn5172(m, f, u, g-u)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		A = e
		goto b
	}
	goto P
v:
	if ar != 0 {
		u = aq
		d = ar
		g = as
		goto e
	}
	r = aq
	w = i
	x = as
	s = e
	goto c
x:
	aq = ap
	ar = be
	as = ap
	goto v
V:
	ap = aQ
	be = d - J - 2
	goto x
ad:
	ap = aJ
	be = d - I - 3
	goto x
ae:
	bd = 4
	q = aI + bd
	G = aa
	H = d - I - bd
	goto j
y:
	aV = 1
	af = g + aV
	F = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = g + F
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ag+1))))
	if aW == 0 {
		goto ac
	}
	if aW == 59 {
		goto ag
	}
	aX = F + 1
	if d-aV != aX {
		F = aX
		goto af
	}
	r = af
	w = i
	x = d + g
	s = e
	goto c
R:
	if d == 1 {
		z = i
		y = e
		goto d
	}
	goto y
Q:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bq != 35 {
		goto y
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if br != 120 {
		goto S
	}
	if d == 3 {
		z = i
		y = e
		goto d
	}
	aH = 0
	aa = aH
	I = aH
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = g + I
	aJ = aI + 3
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if E == 59 {
		goto ae
	}
	aK = aa << 4
	aL = 48
	if uint32((E-aL)&255) <= 9 {
		P = E + aK - aL
		goto z
	}
	aM = aK + E
	if uint32((E-97)&255) <= 5 {
		P = aM - 87
		goto z
	}
	if 5 < uint32((E-65)&255) {
		goto ad
	}
	P = aM - 55
z:
	if 1114112 <= P {
		goto ai
	}
	ab = P
aj:
	aN = I + 1
	if d-3 != aN {
		aa = ab
		I = aN
		goto ah
	}
	q = d + g
	G = ab
	H = 0
	goto j
ai:
	ab = 1114112
	goto aj
U:
	aU = 3
	q = aP + aU
	G = ac
	H = d - J - aU
	goto j
W:
	ae = aR
	goto X
ag:
	if F != 0 {
		goto ak
	}
	aj = i
	ak = e
al:
	bb = 2
	T = ag + bb
	bc = d - F - bb
	if bc != 0 {
		u = T
		d = bc
		i = aj
		g = T
		e = ak
		goto e
	}
	r = T
	w = aj
	x = T
	s = ak
	goto c
ak:
	m.StepsLeft = b - 1
	p = Fn5057(m, af, F)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if p == 0 {
		A = e
		goto b
	}
	if l0 == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aY == 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if aZ == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	a0 = Fn5148(m, aZ, p)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		j = a0
		goto B
	}
A:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bv == 1 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a1 == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	if a2 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a3 = Fn5148(m, a2, p)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		j = a3
		goto B
	}
f:
	m.StepsLeft = b - 1
	bw = Fn5212(m, p)
	a = m.M
	b = m.StepsLeft
	j = bw
B:
	if j != 0 {
		goto am
	}
an:
	a4 = -1
	if f == 0 {
		ah = a4
		goto C
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if bC&3 != 0 {
		ah = a4
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = base.B2i32(bD == 0)
C:
	if ah != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	v = Fn5440(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if v == 0 {
		aC = e
		goto i
	}
	m.StepsLeft = b - 1
	bF = Fn5161(m, f)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = bF
	if i == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = v
	K = v
	L = e
D:
	if j == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if a5&1 != 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if a6 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = a5 | 8
	m.StepsLeft = b - 1
	bH = Fn5439(m, l0, j, a6, -1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+72))
	a7 = bJ & -9
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = a7
	if bH < 0 {
		aC = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = a7 | 1
l:
	bK = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	c = m.T0[bK].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if c != 0 {
		goto aq
	}
	a9 = p
	ba = 13188228
ar:
	bO = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, a9)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
E:
	if c == 0 {
		A = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	if j != 0 {
		goto as
	}
at:
	ai = 0
	if K == ai {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = c
	Q = ai
	R = c
	S = L
m:
	bR = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	m.T0[bR].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aj = R
	ak = S
	goto al
am:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if bx == 6 {
		goto av
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+72)))
	if bB&8 != 0 {
		Q = p
		R = i
		S = e
		goto m
	}
	goto an
av:
	by = *(*int32)(unsafe.Add(a, uint32(j)+40))
	m.StepsLeft = b - 1
	bz = Fn5173(m, f, by)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		Q = p
		R = i
		S = e
		goto m
	}
	aC = e
	goto i
ao:
	K = i
	L = e
	goto D
ap:
	K = v
	L = v
	goto D
aq:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a8
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	bM = *(*int32)(unsafe.Add(a, _consts[50]))
	if bM == a8 {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, _consts[51]))
	if bN == 0 {
		goto E
	}
	a9 = c
	ba = 13691320
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bQ
	goto at
au:
	Q = ai
	R = c
	S = c
	goto m
Y:
	if H != 0 {
		u = q
		d = H
		g = q
		goto e
	}
	r = q
	w = i
	x = q
	s = e
	goto c
Z:
	l = 65533
	goto aa
ab:
	bT = base.B2i32(uint32(l) < 2048)
	if uint32(l) < 2048 {
		goto aw
	}
	if uint32(l) < 65536 {
		goto ax
	}
	if 1114111 < uint32(l) {
		ao = 0
		goto u
	}
	al = 240
	am = 18
	an = 1
	O = 12
F:
	bU = al | int32(uint32(l)>>(uint(am)%32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bU)
	bV = int32(uint32(l)>>(uint(O)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(bV)
	if uint32(l) < 2048 {
		goto ay
	}
	bW = int32(uint32(l)>>(uint(O-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(bW)
	if an == 0 {
		goto az
	}
	bX = int32(uint32(l)>>(uint(O-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(bX)
	U = n + 10 - o
	goto k
aw:
	al = 192
	am = 6
	an = N
	O = 0
	goto F
ax:
	al = 224
	am = 12
	an = N
	O = 6
	goto F
ay:
	U = n + 8 - o
	goto k
az:
	U = n + 9 - o
	goto k
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bk != 0 {
		goto aA
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aA
	goto K
aA:
	m.StepsLeft = b - 1
	Fn5436(m, bk)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto G
	goto G
}
func Fn6913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, dc, dd, de, bo, df, dg, dh, di, dj, dk, bp, dl, dm, dn, do int32
	var bq, dp, dq, dr, ds, br, dt, du, bs, dv, dw, dx, dy, dz, l, Y int32
	var Z, aa, dA, bt, dB, ab, I, bu, bv, bw, ac, bx, by, ad, ae, bz int32
	var bA, af, ag, bB, ah, ai, bC, aj, ak, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, dC, al, bL, bM, am, bN, an, ao, bO, ap, aq, bP, ar, as, bQ int32
	var bR, w, at, dD, dE, dF, bS, bT, dG, dH, bU, dI, bV, dJ, bW, dK int32
	var c, dL, dM, dN, bX, j, x, J, au, bY, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, bZ, b0, y, b1, b2, dW, dX, k, z, A, b3, b4, B, av int32
	var b5, dY, dZ, d0, aw, b6, d1, d2, d3, d4, d5, d6, b7, d7, d8, p int32
	var C, s, D, d9, ea, eb, ec, E, b8, ed, ee, ef, eg, ax, eh, ei int32
	var ej, ek, e, f, el, b9, em, ca, ay, en, K, az, L, aA, cb, aB int32
	var cc, eo, ep, aC, aD, cd, aE, eq, er, aF, es, et, ce, cf, t, eu int32
	var ev, q, ew, h, ex, ey, ez, eA, eB, cg, eC, aG, aH, aI, eD, ch int32
	var eE, aJ, N, ci, cj, ck, aK, cl, cm, aL, aM, cn, co, aN, aO, cp int32
	var aP, aQ, cq, aR, aS, cr, cs, ct, cu, cv, cw, cx, cy, eF, aT, cz int32
	var cA, aU, cB, aV, aW, cC, aX, aY, cD, aZ, a0, cE, cF, n, O, eG int32
	var eH, eI, cG, cH, eJ, eK, i, cI, a1, eL, F, eM, u, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, cJ, G, eY, eZ, a2, a3, cK, a4 int32
	var e0, e1, e2, e3, a5, a6, e4, e5, e6, H, cL, e7, e8, cM, a7, cN int32
	var cO, r, a8, a9, cP, e9, fa, fb, ba, P, cQ, Q, R, v, S, bb int32
	var cR, fc, fd, fe, T, bc, bd, cS, cT, cU, cV, cW, be, ff, fg, bf int32
	var cX, fh, fi, cY, fj, fk, fl, cZ, c0, g, c1, fm, c2, bg, fn, U int32
	var bh, V, bi, c3, bj, c4, fo, fp, bk, bl, c5, bm, fq, fr, bn, fs int32
	var ft, c6, c7, W, fu, fv, fw, fx, X int32
	var c8, c9, da, o, db int64
	d = 0
	dc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dc <= d {
		goto C
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l3)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bo = de & 1
D:
	if bo != 0 {
		goto E
	}
	q = 0
	ew = m.G0
	h = ew - 192
	m.G0 = h
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ex&4 != 0 {
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ey&4 != 0 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if ez&4 == 0 {
		goto F
	}
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8547511)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cg = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 786689, cg, cg)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	X = q
f:
	m.G0 = h + 192
	m.StepsLeft = b
	return X
C:
	bo = 0
	goto D
E:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if df != 1 {
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dg != 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dh&4 != 0 {
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if di&4 != 0 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if dj&4 != 0 {
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if dl&4 == 0 {
		goto G
	}
H:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8708643)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bq = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 786689, bq, bq)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	t = 0
e:
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	eu = Fn6914(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	m.StepsLeft = b
	return eu
I:
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dq <= 0 {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l3)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	br = ds & 1
K:
	if br == 0 {
		goto L
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dw == 1 {
		goto M
	}
	l = bp
N:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = Z - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dA&4 != 0 {
		goto O
	}
	if Z == 0 {
		goto P
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(dC+aa<<2)))
	bL = 0
	bM = 16
	am = int32(uint32(al) >> (uint(bM) % 32))
	if am != 0 {
		goto Q
	}
	bN = bL
R:
	if am != 0 {
		goto S
	}
	an = al
T:
	ao = int32(uint32(an) >> 8)
	if ao != 0 {
		goto U
	}
	bO = 0
V:
	if ao != 0 {
		goto W
	}
	ap = an
X:
	aq = int32(uint32(ap) >> 4)
	if aq != 0 {
		goto Y
	}
	bP = 0
Z:
	if aq != 0 {
		goto aa
	}
	ar = ap
ab:
	as = int32(uint32(ar) >> 2)
	if as != 0 {
		goto ac
	}
	bQ = 0
ad:
	if as != 0 {
		goto ae
	}
	bR = ar
af:
	w = aa<<5 | base.B2i32(al != bL) | bN | bO | bP | bQ + base.B2i32(1 < uint32(bR))
i:
	if w == 0 {
		goto ag
	}
	if l == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn6432(m, l4)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bV = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bW = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if bW == 0 {
		e = d
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn6489(m)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if c == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	dM = Fn6491(m, c, l3, l4)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		e = c
		f = d
		goto b
	}
	if 2 <= w {
		goto aj
	}
	if l == 1 {
		goto j
	}
	E = bV
	b8 = l
ak:
	m.StepsLeft = b - 1
	ed = Fn6505(m, E, b8)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed == 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	ef = Fn6531(m, E, E, c, l4)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == 0 {
		e = c
		f = d
		goto b
	}
	ax = E
k:
	m.StepsLeft = b - 1
	eh = Fn6486(m, l0, ax, c, l4)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh != 0 {
		goto l
	}
	e = c
	f = d
b:
	m.StepsLeft = b - 1
	Fn6490(m, e)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if l4 != 0 {
		goto al
	}
m:
	t = f
	goto e
G:
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if dm&4 == 0 {
		goto I
	}
	goto H
a:
	m.StepsLeft = b
	return 0
J:
	br = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8708643)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 102, bs, bs)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	t = 0
	goto e
M:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = base.I32_rem_u_s(bp, dy)
	l = dz
	goto N
O:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < bt {
		goto am
	}
	bJ = Y
an:
	if Z != 0 {
		goto ao
	}
	bK = 0
ap:
	w = bK
	goto i
am:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = dB
	I = aa
	bu = Y
	bv = bt
	bw = Y
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto ar
	}
	ac = -1
as:
	bx = 0
	by = 16
	ad = *(*int32)(unsafe.Add(a, uint32(ab)))
	ae = int32(uint32(ad) >> (uint(by) % 32))
	if ae != 0 {
		goto at
	}
	bz = bx
au:
	bA = 0
	if ae != 0 {
		goto av
	}
	af = ad
aw:
	ag = int32(uint32(af) >> 8)
	if ag != 0 {
		goto ax
	}
	bB = bA
ay:
	if ag != 0 {
		goto az
	}
	ah = af
aA:
	ai = int32(uint32(ah) >> 4)
	if ai != 0 {
		goto aB
	}
	bC = 0
aC:
	if ai != 0 {
		goto aD
	}
	aj = ah
aE:
	ak = int32(uint32(aj) >> 2)
	if ak != 0 {
		goto aF
	}
	bD = 0
aG:
	if ak != 0 {
		goto aH
	}
	bE = aj
aI:
	if I != 0 {
		goto aJ
	}
	bF = bz | base.B2i32(ad != bA) | bB | bC | bD + base.B2i32(1 < uint32(bE))
aK:
	bG = (ac^-1)&32 + bu + bF
	bH = 1
	bI = bv - bH
	if bI != 0 {
		ab = ab + 4
		I = I - bH
		bu = bG
		bv = bI
		bw = ac
		goto aq
	}
	bJ = bG
	goto an
ar:
	ac = bw
	goto as
at:
	bz = by
	goto au
av:
	af = ae
	goto aw
ax:
	bB = 8
	goto ay
az:
	ah = ag
	goto aA
aB:
	bC = 4
	goto aC
aD:
	aj = ai
	goto aE
aF:
	bD = 2
	goto aG
aH:
	bE = ak
	goto aI
aJ:
	bF = bx
	goto aK
ao:
	bK = bJ
	goto ap
P:
	w = 0
	goto i
Q:
	bN = bM
	goto R
S:
	an = am
	goto T
U:
	bO = 8
	goto V
W:
	ap = ao
	goto X
Y:
	bP = 4
	goto Z
aa:
	ar = aq
	goto ab
ac:
	bQ = 2
	goto ad
ae:
	bR = as
	goto af
ag:
	at = 1
	dD = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if dD == at {
		goto aL
	}
aM:
	bS = 0
aN:
	if bS != 0 {
		goto aO
	}
	m.StepsLeft = b - 1
	dG = Fn6505(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	t = dG
	goto e
aL:
	dE = *(*int32)(unsafe.Add(a, uint32(l3)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF == at {
		bS = at
		goto aN
	}
	goto aM
aO:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bT
	t = 1
	goto e
ah:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bU
	t = 1
	goto e
ai:
	e = 0
	f = d
	goto b
l:
	e = c
	f = 1
	goto b
j:
	m.StepsLeft = b - 1
	ej = Fn6505(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		e = c
		f = d
		goto b
	}
	goto l
aj:
	bX = 1
	j = bV
	x = bW
	J = l
	au = bX
	bY = w - bX
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = base.I64_extend_i32_u(J)
	c9 = c8 * c8
	if base.B2i32(int64(uint64(c9)>>32) == 0) == 0 {
		goto aQ
	}
	bZ = base.I32_wrap_i64(c9)
	if au == 0 {
		b0 = bZ
		goto n
	}
	k = j
	z = x
	A = bZ
	b3 = 1
	b4 = 0
aR:
	B = bY - 1
	av = 0
	if B < av {
		aw = av
		goto o
	}
	b5 = int32(uint32(B) >> 5)
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if dY <= b5 {
		aw = av
		goto o
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ+b5<<2)))
	aw = int32(uint32(d0)>>(uint(B)%32)) & 1
o:
	if aw != 0 {
		goto aS
	}
	b6 = A
aT:
	p = k
	C = z
	s = b6
	D = b3
p:
	if 0 < B {
		j = p
		x = C
		J = s
		au = D
		bY = B
		goto aP
	}
	if s != 1 {
		goto aU
	}
	if D == 0 {
		ax = p
		goto k
	}
	goto j
q:
	m.StepsLeft = b - 1
	dW = Fn6483(m, y, y, y, c, l4)
	a = m.M
	b = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 0 {
		e = c
		f = d
		goto b
	}
	k = y
	z = b2
	A = b1
	b3 = 0
	b4 = 1
	goto aR
n:
	y = j
	b1 = b0
	b2 = x
	goto q
aV:
	b0 = 1
	goto n
aQ:
	if au != 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	dS = Fn6479(m, j, J)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS == 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	dU = Fn6460(m, 0, x, j, l3, l4)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		e = c
		f = d
		goto b
	}
	y = x
	b1 = 1
	b2 = j
	goto q
aW:
	m.StepsLeft = b - 1
	dO = Fn6505(m, j, J)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	dQ = Fn6531(m, j, j, c, l4)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ != 0 {
		goto aV
	}
	e = c
	f = d
	goto b
aX:
	if b4 == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	d5 = Fn6479(m, k, A)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		e = c
		f = d
		goto b
	}
	b7 = 0
	m.StepsLeft = b - 1
	d7 = Fn6460(m, b7, z, k, l3, l4)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 != 0 {
		p = z
		C = k
		s = l
		D = b7
		goto p
	}
	e = c
	f = d
	goto b
aS:
	da = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(A)
	if base.I32_wrap_i64(int64(uint64(da)>>32)) != 0 {
		goto aX
	}
	b6 = base.I32_wrap_i64(da)
	goto aT
aY:
	m.StepsLeft = b - 1
	d1 = Fn6505(m, k, A)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 == 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	d3 = Fn6531(m, k, k, c, l4)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d3 != 0 {
		p = k
		C = z
		s = l
		D = 0
		goto p
	}
	e = c
	f = d
	goto b
aU:
	if D != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	d9 = Fn6479(m, p, s)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	eb = Fn6460(m, 0, C, p, l3, l4)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb != 0 {
		ax = C
		goto k
	}
	e = c
	f = d
	goto b
aZ:
	E = p
	b8 = s
	goto ak
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if b9 != 0 {
		goto a0
	}
	em = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	ca = em - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = ca
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	en = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	K = *(*int32)(unsafe.Add(a, uint32(en+ca<<2)))
	if uint32(ay) <= uint32(K) {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	L = ay - K
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = az - L
	aA = 1
	cb = (az - aA) & 15
	if L&aA == 0 {
		aC = L
		aD = cb
		goto s
	}
	aB = 1
	cc = L - aB
	if az&15 != aB {
		aC = cc
		aD = cb - aB
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ep
	aC = cc
	aD = 15
s:
	if ay == K+aA {
		goto r
	}
	cd = aC
	aE = aD
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == 0 {
		goto a2
	}
	aF = aE - 1
a3:
	if aF != 0 {
		goto a4
	}
	es = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = et
	ce = 15
a5:
	cf = cd - 2
	if cf != 0 {
		cd = cf
		aE = ce
		goto a1
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = K
	goto m
a0:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = b9 - 1
	goto m
a2:
	eq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = er
	aF = 15
	goto a3
a4:
	ce = aF - 1
	goto a5
F:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = aH - 1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if eD&4 != 0 {
		goto a6
	}
	if aH == 0 {
		goto a7
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l2)))
	aT = *(*int32)(unsafe.Add(a, uint32(eF+aI<<2)))
	cz = 0
	cA = 16
	aU = int32(uint32(aT) >> (uint(cA) % 32))
	if aU != 0 {
		goto a8
	}
	cB = cz
a9:
	if aU != 0 {
		goto ba
	}
	aV = aT
bb:
	aW = int32(uint32(aV) >> 8)
	if aW != 0 {
		goto bc
	}
	cC = 0
bd:
	if aW != 0 {
		goto be
	}
	aX = aV
bf:
	aY = int32(uint32(aX) >> 4)
	if aY != 0 {
		goto bg
	}
	cD = 0
bh:
	if aY != 0 {
		goto bi
	}
	aZ = aX
bj:
	a0 = int32(uint32(aZ) >> 2)
	if a0 != 0 {
		goto bk
	}
	cE = 0
bl:
	if a0 != 0 {
		goto bm
	}
	cF = aZ
bn:
	n = aI<<5 | base.B2i32(aT != cz) | cB | cC | cD | cE + base.B2i32(1 < uint32(cF))
t:
	if n == 0 {
		goto bo
	}
	i = h + 12
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = cI
	o = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cI
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(i))) = o
	a1 = h + 32
	*(*int32)(unsafe.Add(a, uint32(a1)+16)) = 0
	db = 0
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(a1))) = db
	m.StepsLeft = b - 1
	Fn6432(m, l4)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = u
	if u == 0 {
		g = q
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if eO != 0 {
		goto bp
	}
	m.StepsLeft = b - 1
	eR = Fn6911(m, h+12, l3)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if 0 < eR {
		goto u
	}
	g = q
c:
	if l4 != 0 {
		goto bq
	}
v:
	W = h + 12
	if W == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn6498(m, W)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, h+32)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+48)))
	if fw&1 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn11740(m, W, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
w:
	X = g
	goto f
a6:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < ch {
		goto br
	}
	cx = aG
bs:
	if aH != 0 {
		goto bt
	}
	cy = 0
bu:
	n = cy
	goto t
br:
	eE = *(*int32)(unsafe.Add(a, uint32(l2)))
	aJ = eE
	N = aI
	ci = aG
	cj = ch
	ck = aG
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto bw
	}
	aK = -1
bx:
	cl = 0
	cm = 16
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aM = int32(uint32(aL) >> (uint(cm) % 32))
	if aM != 0 {
		goto by
	}
	cn = cl
bz:
	co = 0
	if aM != 0 {
		goto bA
	}
	aN = aL
bB:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto bC
	}
	cp = co
bD:
	if aO != 0 {
		goto bE
	}
	aP = aN
bF:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto bG
	}
	cq = 0
bH:
	if aQ != 0 {
		goto bI
	}
	aR = aP
bJ:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto bK
	}
	cr = 0
bL:
	if aS != 0 {
		goto bM
	}
	cs = aR
bN:
	if N != 0 {
		goto bO
	}
	ct = cn | base.B2i32(aL != co) | cp | cq | cr + base.B2i32(1 < uint32(cs))
bP:
	cu = (aK^-1)&32 + ci + ct
	cv = 1
	cw = cj - cv
	if cw != 0 {
		aJ = aJ + 4
		N = N - cv
		ci = cu
		cj = cw
		ck = aK
		goto bv
	}
	cx = cu
	goto bs
bw:
	aK = ck
	goto bx
by:
	cn = cm
	goto bz
bA:
	aN = aM
	goto bB
bC:
	cp = 8
	goto bD
bE:
	aP = aO
	goto bF
bG:
	cq = 4
	goto bH
bI:
	aR = aQ
	goto bJ
bK:
	cr = 2
	goto bL
bM:
	cs = aS
	goto bN
bO:
	ct = cl
	goto bP
bt:
	cy = cx
	goto bu
a7:
	n = 0
	goto t
a8:
	cB = cA
	goto a9
ba:
	aV = aU
	goto bb
bc:
	cC = 8
	goto bd
be:
	aX = aW
	goto bf
bg:
	cD = 4
	goto bh
bi:
	aZ = aY
	goto bj
bk:
	cE = 2
	goto bl
bm:
	cF = a0
	goto bn
bo:
	O = 1
	eG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if eG == O {
		goto bQ
	}
bR:
	cG = 0
bS:
	if cG != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	eJ = Fn6505(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	X = eJ
	goto f
bQ:
	eH = *(*int32)(unsafe.Add(a, uint32(l3)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if eI == O {
		cG = O
		goto bS
	}
	goto bR
bT:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cH
	X = O
	goto f
u:
	m.StepsLeft = b - 1
	eV = Fn6465(m, u, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 0 {
		g = q
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if eX == 0 {
		goto bU
	}
	if 671 < n {
		G = 6
		goto g
	}
	if 239 < n {
		G = 5
		goto g
	}
	if 79 < n {
		G = 4
		goto g
	}
	if n < 24 {
		a5 = 1
		goto bV
	}
	G = 3
g:
	m.StepsLeft = b - 1
	eY = Fn6912(m, F, u, u, h+12, l4)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		g = q
		goto c
	}
	a2 = h - -64
	a3 = 2
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = a2 + 4
	m.StepsLeft = b - 1
	a4 = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = a4
	if a4 == 0 {
		goto bX
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	e2 = Fn6912(m, a4, e1, F, h+12, l4)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		goto bY
	}
	if int32(uint32(a3)>>(uint(G-1)%32)) == 0 {
		a2 = cK
		a3 = a3 + 1
		goto bW
	}
	a5 = G
bV:
	if l2 == l0 {
		goto bZ
	}
	H = l2
b0:
	cL = 0
	m.StepsLeft = b - 1
	e7 = Fn6505(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		g = cL
		goto c
	}
	cM = cL
	a7 = n - 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = 1
	cO = cM & cN
	r = a7
	a8 = a7 - cN
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 0
	if r < a9 {
		ba = a9
		goto x
	}
	cP = int32(uint32(r) >> 5)
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if e9 <= cP {
		ba = a9
		goto x
	}
	fa = *(*int32)(unsafe.Add(a, uint32(H)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+cP<<2)))
	ba = int32(uint32(fb)>>(uint(r)%32)) & 1
x:
	if ba != 0 {
		goto b3
	}
	if cO != 0 {
		goto b4
	}
b5:
	bf = 1
	if r == 0 {
		g = bf
		goto c
	}
	r = r - bf
	a8 = a8 - bf
	goto b2
b6:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 0
	m.StepsLeft = b - 1
	eT = Fn6911(m, h+12, F)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT <= 0 {
		g = q
		goto c
	}
	goto u
bp:
	m.StepsLeft = b - 1
	eP = Fn6501(m, F, l3)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP != 0 {
		goto b6
	}
	g = q
	goto c
bU:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cJ
	g = 1
	goto c
bZ:
	m.StepsLeft = b - 1
	a6 = Fn6434(m, l4)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if a6 == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	e5 = Fn6501(m, a6, l2)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 != 0 {
		H = a6
		goto b0
	}
	g = 0
	goto c
bY:
	g = 0
	goto c
bX:
	g = 0
	goto c
b7:
	g = 0
	goto c
b8:
	g = cZ
	goto c
y:
	fj = *(*int32)(unsafe.Add(a, uint32(h - -64 + cW<<2)))
	m.StepsLeft = b - 1
	fk = Fn6912(m, l0, l0, fj, h+12, l4)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk == 0 {
		goto b9
	}
	cZ = 1
	c0 = r + (be ^ -1)
	if 0 <= c0 {
		cM = cZ
		a7 = c0
		goto b1
	}
	goto b8
ca:
	cX = be + 1
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fh = Fn6912(m, l0, l0, l0, h+12, l4)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh != 0 {
		goto cc
	}
	g = 0
	goto c
cd:
	g = 0
	goto c
b3:
	P = 0
	if base.B2i32(uint32(a5) < 2) == P {
		goto ce
	}
	cW = P
	be = P
cf:
	if cO == 0 {
		goto y
	}
	goto ca
ce:
	cQ = 1
	Q = cQ
	R = P
	v = a8
	S = cQ
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= v {
		goto ch
	}
	cU = R
	cV = S
ci:
	cW = cV >> 1
	be = cU
	goto cf
ch:
	bb = 0
	if v < bb {
		T = bb
		goto z
	}
	cR = int32(uint32(v) >> 5)
	fc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fc <= cR {
		T = bb
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+cR<<2)))
	T = int32(uint32(fe)>>(uint(v)%32)) & 1
z:
	if T != 0 {
		goto cj
	}
	bc = S
ck:
	if T != 0 {
		goto cl
	}
	bd = R
cm:
	cS = 1
	cT = Q + cS
	if a5 != cT {
		Q = cT
		R = bd
		v = v - cS
		S = bc
		goto cg
	}
	cU = bd
	cV = bc
	goto ci
cj:
	bc = int32(int64(S<<(uint(Q-R)%32)) | int64(int32(1)))
	goto ck
cl:
	bd = Q
	goto cm
b4:
	m.StepsLeft = b - 1
	ff = Fn6912(m, l0, l0, l0, h+12, l4)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		goto cd
	}
	goto b5
cc:
	cY = cX - 1
	if cY != 0 {
		cX = cY
		goto cb
	}
	goto y
b9:
	g = 0
	goto c
bq:
	c1 = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if c1 != 0 {
		goto cn
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	c2 = fm - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = c2
	bg = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	fn = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	U = *(*int32)(unsafe.Add(a, uint32(fn+c2<<2)))
	if uint32(bg) <= uint32(U) {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	V = bg - U
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bh - V
	bi = 1
	c3 = (bh - bi) & 15
	if V&bi == 0 {
		bk = V
		bl = c3
		goto B
	}
	bj = 1
	c4 = V - bj
	if bh&15 != bj {
		bk = c4
		bl = c3 - bj
		goto B
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fp
	bk = c4
	bl = 15
B:
	if bg == U+bi {
		goto A
	}
	c5 = bk
	bm = bl
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bm == 0 {
		goto cp
	}
	bn = bm - 1
cq:
	if bn != 0 {
		goto cr
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ft
	c6 = 15
cs:
	c7 = c5 - 2
	if c7 != 0 {
		c5 = c7
		bm = c6
		goto co
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = U
	goto v
cn:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = c1 - 1
	goto v
cp:
	fq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fr
	bn = 15
	goto cq
cr:
	c6 = bn - 1
	goto cs
}
func Fn7315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ej, b, be, A, bf, bg, aG, bh, aH, bi, bj, bk, bl, aI, aJ, f int32
	var g, bm, B, bn, bo, aK, bp, aL, bq, br, bs, bt, aM, aN, bu, c int32
	var bv, bw, bx, by, aO, X, bz, aw, aP, bA, aQ, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, h, bL, bM, bN, aR, bO, aS int32
	var bP, bQ, bR, aT, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN int32
	var C, aU, D, Y, Z, o, K, p, L, ax, q, aV, ay, ag, ah, aW int64
	var cw, N, cx, O, cy, ai, cz, aj, cA, cB, ak, eO, cC, aX, aY, cD int64
	var cE, cF, cG, cH, cI, cJ, eP, cK, cL, al, eQ, cM, cN, eR, cO, cP int64
	var cQ, eS, cR, cS, cT, eT, eU, cU, cV, eV, cW, cX, eW, eX, E, aZ int64
	var F, aa, ab, r, P, s, Q, az, t, a0, aA, am, an, a1, cY, R int64
	var cZ, S, c0, ao, c1, ap, c2, c3, aq, eY, c4, a2, a3, c5, c6, c7 int64
	var c8, c9, da, db, eZ, dc, dd, ar, e0, de, df, e1, dg, dh, di, e2 int64
	var dj, dk, dl, e3, e4, dm, dn, e5, do, dp, e6, e7, G, u, as, H int64
	var v, at, a4, T, w, ac, i, dq, d, dr, e, ad, a5, aB, a6, U int64
	var ds, j, dt, k, aC, du, dv, l, dw, a7, a8, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, n, dG, dH, dI, dJ, dK, aD, dL, dM, dN, dO, dP int64
	var dQ, dR, I, a9, J, ae, af, x, V, y, W, aE, z, ba, aF, au int64
	var av, bb, dS, dT, dU, dV, dW, dX, e8, dY, bc, bd, dZ, d0, d1, d2 int64
	var d3, d4, d5, e9, d6, d7, fa, d8, d9, fb, ea, eb, ec, fc, ed, ee int64
	var fd, fe, ef, eg, ff, eh, ei, fg, fh int64
	ej = m.G0
	b = ej - 48
	m.G0 = b
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 1
	C = base.I64_extend_i32_s(be << (uint(A) % 32))
	aU = base.I64_extend_i32_s(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = base.I64_extend_i32_s(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = base.I64_extend_i32_s(bg << (uint(A) % 32))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = base.I64_extend_i32_s(aG << (uint(A) % 32))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = base.I64_extend_i32_s(bh << (uint(A) % 32))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = base.I64_extend_i32_s(aH)
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = base.I64_extend_i32_s(bi << (uint(A) % 32))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bk = 19
	L = base.I64_extend_i32_s(bj * bk)
	ax = base.I64_extend_i32_s(bj)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aI = 38
	q = base.I64_extend_i32_s(bl * aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aV = base.I64_extend_i32_s(aJ << (uint(A) % 32))
	ay = base.I64_extend_i32_s(aG)
	ag = base.I64_extend_i32_s(bg)
	ah = base.I64_extend_i32_s(aJ * aI)
	aW = base.I64_extend_i32_s(aJ)
	cw = o*C + ag*ag + p*D + ah*aW + L*base.I64_extend_i32_s(aH<<(uint(A)%32)) + q*Z
	N = 33554432
	cx = cw + N
	O = 26
	cy = o*D + Y*aU + ay*p + L*aV + q*K + cx>>(uint(O)%64)
	ai = 16777216
	cz = cy + ai
	aj = 25
	cA = C*aU + D*Y + Z*o + K*p + L*ax + q*aV + cz>>(uint(aj)%64)
	cB = cA + N
	ak = 4227858432
	eO = cA - cB&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(eO)
	cC = base.I64_extend_i32_s(bh)
	aX = base.I64_extend_i32_s(aH * bk)
	aY = base.I64_extend_i32_s(bf << (uint(A) % 32))
	cD = base.I64_extend_i32_s(bi)
	cE = base.I64_extend_i32_s(aG*aI)*ay + cD*cD + aX*aY + C*ah + L*Y + o*q
	cF = cE + N
	cG = Z*aX + p*cC + D*ah + L*C + q*ag + cF>>(uint(O)%64)
	cH = cG + ai
	cI = p*ag + o*cC + aX*K + Z*ah + L*aY + q*C + cH>>(uint(aj)%64)
	cJ = cI + N
	eP = cI - cJ&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(eP)
	cK = Y*ay + D*C + o*K + p*aW + q*ax + cB>>(uint(O)%64)
	cL = cK + ai
	al = 4261412864
	eQ = cK - cL&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(eQ)
	cM = p*aU + o*ag + K*ah + L*Z + q*D + cJ>>(uint(O)%64)
	cN = cM + ai
	eR = cM - cN&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(eR)
	cO = base.I64_extend_i32_s(bl)
	cP = K*Y + D*D + C*Z + o*aV + p*ax + q*cO + cL>>(uint(aj)%64)
	cQ = cP + N
	eS = cP - cQ&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(eS)
	cR = -67108864
	cS = cw - cx&cR + cN>>(uint(aj)%64)
	cT = cS + N
	eT = cy - cz&al + int64(uint64(cT)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(eT)
	eU = cS - cT&ak
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(eU)
	cU = C*K + ay*aY + Y*aW + o*ax + p*cO + cQ>>(uint(O)%64)
	cV = cU + ai
	eV = cU - cV&al
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(eV)
	cW = cE - cF&cR + cV>>(uint(aj)%64)*19
	cX = cW + N
	eW = cG - cH&al + int64(uint64(cX)>>(uint(O)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(eW)
	eX = cW - cX&ak
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(eX)
	f = l0 + 80
	g = l1 + 40
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = 1
	E = base.I64_extend_i32_s(bm << (uint(B) % 32))
	aZ = base.I64_extend_i32_s(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	F = base.I64_extend_i32_s(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = base.I64_extend_i32_s(bo << (uint(B) % 32))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = base.I64_extend_i32_s(aK << (uint(B) % 32))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = base.I64_extend_i32_s(bp << (uint(B) % 32))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	P = base.I64_extend_i32_s(aL)
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	s = base.I64_extend_i32_s(bq << (uint(B) % 32))
	br = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bs = 19
	Q = base.I64_extend_i32_s(br * bs)
	az = base.I64_extend_i32_s(br)
	bt = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aM = 38
	t = base.I64_extend_i32_s(bt * aM)
	aN = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a0 = base.I64_extend_i32_s(aN << (uint(B) % 32))
	aA = base.I64_extend_i32_s(aK)
	am = base.I64_extend_i32_s(bo)
	an = base.I64_extend_i32_s(aN * aM)
	a1 = base.I64_extend_i32_s(aN)
	cY = r*E + am*am + s*F + an*a1 + Q*base.I64_extend_i32_s(aL<<(uint(B)%32)) + t*ab
	R = 33554432
	cZ = cY + R
	S = 26
	c0 = r*F + aa*aZ + aA*s + Q*a0 + t*P + cZ>>(uint(S)%64)
	ao = 16777216
	c1 = c0 + ao
	ap = 25
	c2 = E*aZ + F*aa + ab*r + P*s + Q*az + t*a0 + c1>>(uint(ap)%64)
	c3 = c2 + R
	aq = 4227858432
	eY = c2 - c3&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+24)) = uint32(eY)
	c4 = base.I64_extend_i32_s(bp)
	a2 = base.I64_extend_i32_s(aL * bs)
	a3 = base.I64_extend_i32_s(bn << (uint(B) % 32))
	c5 = base.I64_extend_i32_s(bq)
	c6 = base.I64_extend_i32_s(aK*aM)*aA + c5*c5 + a2*a3 + E*an + Q*aa + r*t
	c7 = c6 + R
	c8 = ab*a2 + s*c4 + F*an + Q*E + t*am + c7>>(uint(S)%64)
	c9 = c8 + ao
	da = s*am + r*c4 + a2*P + ab*an + Q*a3 + t*E + c9>>(uint(ap)%64)
	db = da + R
	eZ = da - db&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(eZ)
	dc = aa*aA + F*E + r*P + s*a1 + t*az + c3>>(uint(S)%64)
	dd = dc + ao
	ar = 4261412864
	e0 = dc - dd&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+28)) = uint32(e0)
	de = s*aZ + r*am + P*an + Q*ab + t*F + db>>(uint(S)%64)
	df = de + ao
	e1 = de - df&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+12)) = uint32(e1)
	dg = base.I64_extend_i32_s(bt)
	dh = P*aa + F*F + E*ab + r*a0 + s*az + t*dg + dd>>(uint(ap)%64)
	di = dh + R
	e2 = dh - di&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+32)) = uint32(e2)
	dj = -67108864
	dk = cY - cZ&dj + df>>(uint(ap)%64)
	dl = dk + R
	e3 = c0 - c1&ar + int64(uint64(dl)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+20)) = uint32(e3)
	e4 = dk - dl&aq
	*(*uint32)(unsafe.Add(a, uint32(f)+16)) = uint32(e4)
	dm = E*P + aA*a3 + aa*a1 + r*az + s*dg + di>>(uint(S)%64)
	dn = dm + ao
	e5 = dm - dn&ar
	*(*uint32)(unsafe.Add(a, uint32(f)+36)) = uint32(e5)
	do = c6 - c7&dj + dn>>(uint(ap)%64)*19
	dp = do + R
	e6 = c8 - c9&ar + int64(uint64(dp)>>(uint(S)%64))
	*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(e6)
	e7 = do - dp&aq
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(e7)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c = 1
	G = base.I64_extend_i32_s(bu << (uint(c) % 32))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	u = base.I64_extend_i32_s(bv << (uint(c) % 32))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	as = base.I64_extend_i32_s(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	H = base.I64_extend_i32_s(bx)
	by = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	v = base.I64_extend_i32_s(by << (uint(c) % 32))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	X = 38
	at = base.I64_extend_i32_s(aO * X)
	a4 = base.I64_extend_i32_s(aO)
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aw = 19
	T = base.I64_extend_i32_s(bz * aw)
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	w = base.I64_extend_i32_s(bA * X)
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	ac = base.I64_extend_i32_s(aQ << (uint(c) % 32))
	i = 1
	dq = (G*u + as*as + H*v + at*a4 + T*base.I64_extend_i32_s(aP<<(uint(c)%32)) + w*ac) << (uint(i) % 64)
	d = 33554432
	dr = dq + d
	e = 26
	ad = base.I64_extend_i32_s(bw << (uint(c) % 32))
	a5 = base.I64_extend_i32_s(bu)
	aB = base.I64_extend_i32_s(aQ)
	a6 = base.I64_extend_i32_s(aO << (uint(c) % 32))
	U = base.I64_extend_i32_s(aP)
	ds = dr>>(uint(e)%64) + (u*H+ad*a5+aB*v+T*a6+w*U)<<(uint(i)%64)
	j = 16777216
	dt = ds + j
	k = 25
	aC = base.I64_extend_i32_s(bz)
	du = dt>>(uint(k)%64) + (G*a5+H*ad+u*ac+v*U+T*aC+w*a6)<<(uint(i)%64)
	dv = du + d
	l = 4227858432
	bB = base.I32_wrap_i64(du - dv&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB
	dw = base.I64_extend_i32_s(by)
	a7 = base.I64_extend_i32_s(aP * aw)
	a8 = base.I64_extend_i32_s(bx << (uint(c) % 32))
	dx = (base.I64_extend_i32_s(aQ*X)*aB + dw*dw + a7*a8 + G*at + T*ad + u*w) << (uint(i) % 64)
	dy = dx + d
	dz = base.I64_extend_i32_s(bv)
	dA = dy>>(uint(e)%64) + (a7*ac+v*dz+H*at+T*G+w*as)<<(uint(i)%64)
	dB = dA + j
	dC = dB>>(uint(k)%64) + (v*as+u*dz+a7*U+ac*at+T*a8+w*G)<<(uint(i)%64)
	dD = dC + d
	bC = base.I32_wrap_i64(dC - dD&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bC
	dE = (ad*aB+H*G+u*U+v*a4+w*aC)<<(uint(i)%64) + dv>>(uint(e)%64)
	dF = dE + j
	n = 4261412864
	bD = base.I32_wrap_i64(dE - dF&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD
	dG = (v*a5+u*as+U*at+T*ac+w*H)<<(uint(i)%64) + dD>>(uint(e)%64)
	dH = dG + j
	bE = base.I32_wrap_i64(dG - dH&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE
	dI = base.I64_extend_i32_s(bA)
	dJ = (U*ad+H*H+G*ac+u*a6+v*aC+w*dI)<<(uint(i)%64) + dF>>(uint(k)%64)
	dK = dJ + d
	bF = base.I32_wrap_i64(dJ - dK&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bF
	aD = -67108864
	dL = dq - dr&aD + dH>>(uint(k)%64)
	dM = dL + d
	bG = base.I32_wrap_i64(ds - dt&n + int64(uint64(dM)>>(uint(e)%64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bG
	bH = base.I32_wrap_i64(dL - dM&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bH
	dN = (G*U+aB*a8+ad*a4+u*aC+v*dI)<<(uint(i)%64) + dK>>(uint(e)%64)
	dO = dN + j
	bI = base.I32_wrap_i64(dN - dO&n)
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bI
	dP = 19
	dQ = dx - dy&aD + dO>>(uint(k)%64)*dP
	dR = dQ + d
	bJ = base.I32_wrap_i64(dA - dB&n + int64(uint64(dR)>>(uint(e)%64)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bJ
	bK = base.I32_wrap_i64(dQ - dR&l)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bK
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	el = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ek + el
	em = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = em + en
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eo + ep
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eq + er
	es = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	et = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = es + et
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eu + ev
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ew + ex
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ey + ez
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eA + eB
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eC + eD
	h = l0 + 40
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = base.I64_extend_i32_s(bL << (uint(c) % 32))
	a9 = base.I64_extend_i32_s(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	J = base.I64_extend_i32_s(bM)
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = base.I64_extend_i32_s(bN << (uint(c) % 32))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	af = base.I64_extend_i32_s(aR << (uint(c) % 32))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = base.I64_extend_i32_s(bO << (uint(c) % 32))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+24))
	V = base.I64_extend_i32_s(aS)
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	y = base.I64_extend_i32_s(bP << (uint(c) % 32))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	W = base.I64_extend_i32_s(bQ * aw)
	aE = base.I64_extend_i32_s(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(h)+36))
	z = base.I64_extend_i32_s(bR * X)
	aT = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ba = base.I64_extend_i32_s(aT << (uint(c) % 32))
	aF = base.I64_extend_i32_s(aR)
	au = base.I64_extend_i32_s(bN)
	av = base.I64_extend_i32_s(aT * X)
	bb = base.I64_extend_i32_s(aT)
	dS = x*I + au*au + y*J + av*bb + W*base.I64_extend_i32_s(aS<<(uint(c)%32)) + z*af
	dT = dS + d
	dU = x*J + ae*a9 + aF*y + W*ba + z*V + dT>>(uint(e)%64)
	dV = dU + j
	dW = I*a9 + J*ae + af*x + V*y + W*aE + z*ba + dV>>(uint(k)%64)
	dX = dW + d
	e8 = dW - dX&l
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(e8)
	dY = base.I64_extend_i32_s(bO)
	bc = base.I64_extend_i32_s(aS * aw)
	bd = base.I64_extend_i32_s(bM << (uint(c) % 32))
	dZ = base.I64_extend_i32_s(bP)
	d0 = base.I64_extend_i32_s(aR*X)*aF + dZ*dZ + bc*bd + I*av + W*ae + x*z
	d1 = d0 + d
	d2 = af*bc + y*dY + J*av + W*I + z*au + d1>>(uint(e)%64)
	d3 = d2 + j
	d4 = y*au + x*dY + bc*V + af*av + W*bd + z*I + d3>>(uint(k)%64)
	d5 = d4 + d
	e9 = d4 - d5&l
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(e9)
	d6 = ae*aF + J*I + x*V + y*bb + z*aE + dX>>(uint(e)%64)
	d7 = d6 + j
	fa = d6 - d7&n
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(fa)
	d8 = y*a9 + x*au + V*av + W*af + z*J + d5>>(uint(e)%64)
	d9 = d8 + j
	fb = d8 - d9&n
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(fb)
	ea = base.I64_extend_i32_s(bR)
	eb = V*ae + J*J + I*af + x*ba + y*aE + z*ea + d7>>(uint(k)%64)
	ec = eb + d
	fc = eb - ec&l
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(fc)
	ed = dS - dT&aD + d9>>(uint(k)%64)
	ee = ed + d
	fd = dU - dV&n + int64(uint64(ee)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(fd)
	fe = ed - ee&l
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(fe)
	ef = I*V + aF*bd + ae*bb + x*aE + y*ea + ec>>(uint(e)%64)
	eg = ef + j
	ff = ef - eg&n
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(ff)
	eh = d0 - d1&aD + eg>>(uint(k)%64)*dP
	ei = eh + d
	fg = d2 - d3&n + int64(uint64(ei)>>(uint(e)%64))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(fg)
	fh = eh - ei&l
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(fh)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bU = bS + bT
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bX = bV + bW
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b0 = bY + bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b3 = b1 + b2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b6 = b4 + b5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b9 = b7 + b8
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = b9
	ca = b8 - b7
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ca
	cb = b5 - b4
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cb
	cc = b2 - b1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cc
	cd = bZ - bY
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cd
	ce = bW - bV
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ce
	cf = bT - bS
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ci = cg + ch
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cl = cj - ck
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cl
	cm = ck + cj
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cp = cn - co
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cp
	cq = cn + co
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ct = cr - cs
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ct
	cu = ch - cg
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cu
	cv = cr + cs
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cv
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eE - bU
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eF - bX
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eG - b0
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eH - b3
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eI - b6
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eJ - b9
	eK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eK - ci
	eL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eL - cm
	eM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = eM - cq
	eN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bI - ct
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bF - cp
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD - cl
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bB - cu
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bG - ca
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bH - cb
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bE - cc
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bC - cd
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bJ - ce
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bK - cf
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eN - cv
	m.G0 = b + 48
	return
}
func Fn7337(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a6, e, h, c, d, V, W, l, X, q, Y, j, p, Z, aa, ab int32
	var ac, ad, ae, af int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, n, ag, f, bg, ah, g, ai int64
	var bh, aj, ak, bi, al, bj, am, an, bk, ao, ap, bl, aq, ar, as, at int64
	var au, bm, av, aw, ax, ay, az, aA, aB, r, aC, k, aD, i, aE, aF int64
	var s, t, aG, aH, aI, u, v, aJ, aK, aL, w, x, aM, aN, bn, aO int64
	var y, aP, z, aQ, aR, aS, A, B, aT, aU, aV, C, D, aW, aX, E int64
	var F, G, o, H, aY, I, J, aZ, K, L, a0, N, O, a1, P, Q int64
	var a2, R, S, a3, T, U, bo, bp, bq, br, bs, bt, bu, bv, a4, a5 int64
	a6 = m.G0
	e = a6 - 256
	m.G0 = e
	h = e - -64
	m.StepsLeft = a - 1
	Fn7329(m, h, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, e, l1, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, h, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, e, l1, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, h, e)
	b = m.M
	a = m.StepsLeft
	c = e + 192
	m.StepsLeft = a - 1
	Fn7329(m, c, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, h, c)
	b = m.M
	a = m.StepsLeft
	d = e + 128
	m.StepsLeft = a - 1
	Fn7327(m, d, e, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, h, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, h, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, d, e, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, h, d, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, e, l1, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, e, h, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, h, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, h, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, d, h)
	b = m.M
	a = m.StepsLeft
	V = -110
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		W = e + 192
		l = e + 128
		m.StepsLeft = a - 1
		Fn7329(m, W, l)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn7329(m, l, W)
		b = m.M
		a = m.StepsLeft
		X = V + 2
		if X != 0 {
			V = X
			continue
		}
		break
		break
	}
	q = e - -64
	m.StepsLeft = a - 1
	Fn7327(m, e, q, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, l, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, q, l1, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, l, q)
	b = m.M
	a = m.StepsLeft
	Y = -222
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		j = e + 192
		p = e + 128
		m.StepsLeft = a - 1
		Fn7329(m, j, p)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn7329(m, p, j)
		b = m.M
		a = m.StepsLeft
		Z = Y + 2
		if Z != 0 {
			Y = Z
			continue
		}
		break
		break
	}
	aa = e - -64
	m.StepsLeft = a - 1
	Fn7327(m, aa, e, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7329(m, e, aa)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7327(m, p, e, l1)
	b = m.M
	a = m.StepsLeft
	a7 = *(*int64)(unsafe.Add(b, uint32(e)+120))
	*(*int64)(unsafe.Add(b, uint32(l0)+56)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(e)+112))
	*(*int64)(unsafe.Add(b, uint32(l0)+48)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(e)+104))
	*(*int64)(unsafe.Add(b, uint32(l0)+40)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(e)+96))
	*(*int64)(unsafe.Add(b, uint32(l0)+32)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(e)+88))
	*(*int64)(unsafe.Add(b, uint32(l0)+24)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(e)+80))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(e)+72))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(e)+64))
	*(*int64)(unsafe.Add(b, uint32(l0))) = be
	bf = *(*int64)(unsafe.Add(b, uint32(e)+184))
	n = 144115188075855870
	ag = bf + n
	f = 72057594037927935
	bg = *(*int64)(unsafe.Add(b, uint32(e)+176))
	ah = bg + n
	g = 56
	ai = ag&f + int64(uint64(ah)>>(uint(g)%64))
	bh = *(*int64)(unsafe.Add(b, uint32(e)+168))
	aj = bh + n
	ak = ah&f + int64(uint64(aj)>>(uint(g)%64))
	*(*int64)(unsafe.Add(b, uint32(e)+248)) = ai&f + int64(uint64(ak)>>(uint(g)%64))
	bi = *(*int64)(unsafe.Add(b, uint32(e)+152))
	al = bi + n
	bj = *(*int64)(unsafe.Add(b, uint32(e)+144))
	am = bj + n
	an = al&f + int64(uint64(am)>>(uint(g)%64))
	bk = *(*int64)(unsafe.Add(b, uint32(e)+136))
	ao = bk + n
	ap = am&f + int64(uint64(ao)>>(uint(g)%64))
	*(*int64)(unsafe.Add(b, uint32(e)+216)) = an&f + int64(uint64(ap)>>(uint(g)%64))
	bl = *(*int64)(unsafe.Add(b, uint32(e)+128))
	aq = bl + 144115188075855869
	ar = ao&f + int64(uint64(aq)>>(uint(g)%64))
	*(*int64)(unsafe.Add(b, uint32(e)+208)) = ap&f + int64(uint64(ar)>>(uint(g)%64))
	as = int64(uint64(ag) >> (uint(g) % 64))
	at = as + aq&f
	*(*int64)(unsafe.Add(b, uint32(e)+200)) = ar&f + int64(uint64(at)>>(uint(g)%64))
	au = int64(uint64(ai) >> (uint(g) % 64))
	*(*int64)(unsafe.Add(b, uint32(e)+192)) = au + at&f
	bm = *(*int64)(unsafe.Add(b, uint32(e)+160))
	av = bm + as + 144115188075855868
	aw = aj&f + int64(uint64(av)>>(uint(g)%64))
	*(*int64)(unsafe.Add(b, uint32(e)+240)) = ak&f + int64(uint64(aw)>>(uint(g)%64))
	ax = av&f + int64(uint64(al)>>(uint(g)%64)) + au
	*(*int64)(unsafe.Add(b, uint32(e)+232)) = aw&f + int64(uint64(ax)>>(uint(g)%64))
	*(*int64)(unsafe.Add(b, uint32(e)+224)) = ax&f + int64(uint64(an)>>(uint(g)%64))
	ay = *(*int64)(unsafe.Add(b, uint32(j)+56))
	az = int64(uint64(ay) >> (uint(g) % 64))
	aA = *(*int64)(unsafe.Add(b, uint32(j)))
	aB = az + aA&f
	r = aB - f
	aC = r & f
	k = 1
	aD = base.I64_extend_i32_u(base.B2i32(uint64(r) < uint64(aB))) - k
	i = 8
	aE = aD<<(uint(i)%64) | int64(uint64(r)>>(uint(g)%64))
	ab = e + 200
	aF = *(*int64)(unsafe.Add(b, uint32(ab)))
	s = aE + (aF&f + int64(uint64(aA)>>(uint(g)%64)))
	t = s - f
	aG = aD + base.I64_extend_i32_u(base.B2i32(uint64(s) < uint64(aE))) + base.I64_extend_i32_u(base.B2i32(uint64(t) < uint64(s))) - k
	aH = aG<<(uint(i)%64) | int64(uint64(t)>>(uint(g)%64))
	ac = e + 208
	aI = *(*int64)(unsafe.Add(b, uint32(ac)))
	u = aH + (aI&f + int64(uint64(aF)>>(uint(g)%64)))
	v = u - f
	aJ = aG>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(u) < uint64(aH))) + base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(u))) - k
	aK = aJ<<(uint(i)%64) | int64(uint64(v)>>(uint(g)%64))
	ad = e + 216
	aL = *(*int64)(unsafe.Add(b, uint32(ad)))
	w = aK + (aL&f + int64(uint64(aI)>>(uint(g)%64)))
	x = w - f
	aM = aJ>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(w) < uint64(aK))) + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(w))) - k
	aN = aM<<(uint(i)%64) | int64(uint64(x)>>(uint(g)%64))
	bn = *(*int64)(unsafe.Add(b, uint32(j)+32))
	aO = bn + az
	y = aN + (aO&f + int64(uint64(aL)>>(uint(g)%64)))
	aP = 72057594037927934
	z = y - aP
	aQ = aM>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(y) < uint64(aN))) + base.I64_extend_i32_u(base.B2i32(uint64(z) < uint64(y))) - k
	aR = aQ<<(uint(i)%64) | int64(uint64(z)>>(uint(g)%64))
	ae = e + 232
	aS = *(*int64)(unsafe.Add(b, uint32(ae)))
	A = aR + (aS&f + int64(uint64(aO)>>(uint(g)%64)))
	B = A - f
	aT = aQ>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(aR))) + base.I64_extend_i32_u(base.B2i32(uint64(B) < uint64(A))) - k
	aU = aT<<(uint(i)%64) | int64(uint64(B)>>(uint(g)%64))
	af = e + 240
	aV = *(*int64)(unsafe.Add(b, uint32(af)))
	C = aU + (aV&f + int64(uint64(aS)>>(uint(g)%64)))
	D = C - f
	aW = aT>>(uint(g)%64) + base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(aU))) + base.I64_extend_i32_u(base.B2i32(uint64(D) < uint64(C))) - k
	aX = aW<<(uint(i)%64) | int64(uint64(D)>>(uint(g)%64))
	E = aX + (ay&f + int64(uint64(aV)>>(uint(g)%64)))
	F = E - f
	G = (aW>>(uint(g)%64)+base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(aX)))+base.I64_extend_i32_u(base.B2i32(uint64(F) < uint64(E))))<<(uint(i)%64) | int64(uint64(F)>>(uint(g)%64)) - 256
	o = G & f
	H = aC + o
	*(*int64)(unsafe.Add(b, uint32(j))) = H & f
	aY = base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(aC)))<<(uint(i)%64) | int64(uint64(H)>>(uint(g)%64))
	I = aY + t&f
	J = I + o
	*(*int64)(unsafe.Add(b, uint32(ab))) = J & f
	aZ = (base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(aY)))+base.I64_extend_i32_u(base.B2i32(uint64(J) < uint64(I))))<<(uint(i)%64) | int64(uint64(J)>>(uint(g)%64))
	K = aZ + v&f
	L = K + o
	*(*int64)(unsafe.Add(b, uint32(ac))) = L & f
	a0 = (base.I64_extend_i32_u(base.B2i32(uint64(K) < uint64(aZ)))+base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K))))<<(uint(i)%64) | int64(uint64(L)>>(uint(g)%64))
	N = a0 + x&f
	O = N + o
	*(*int64)(unsafe.Add(b, uint32(ad))) = O & f
	a1 = (base.I64_extend_i32_u(base.B2i32(uint64(N) < uint64(a0)))+base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(N))))<<(uint(i)%64) | int64(uint64(O)>>(uint(g)%64))
	P = a1 + z&f
	Q = P + G&aP
	*(*int64)(unsafe.Add(b, uint32(j)+32)) = Q & f
	a2 = (base.I64_extend_i32_u(base.B2i32(uint64(P) < uint64(a1)))+base.I64_extend_i32_u(base.B2i32(uint64(Q) < uint64(P))))<<(uint(i)%64) | int64(uint64(Q)>>(uint(g)%64))
	R = a2 + B&f
	S = R + o
	*(*int64)(unsafe.Add(b, uint32(ae))) = S & f
	a3 = (base.I64_extend_i32_u(base.B2i32(uint64(R) < uint64(a2)))+base.I64_extend_i32_u(base.B2i32(uint64(S) < uint64(R))))<<(uint(i)%64) | int64(uint64(S)>>(uint(g)%64))
	T = a3 + D&f
	U = o + T
	*(*int64)(unsafe.Add(b, uint32(af))) = U & f
	*(*int64)(unsafe.Add(b, uint32(j)+56)) = ((base.I64_extend_i32_u(base.B2i32(uint64(T) < uint64(a3)))+base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(T))))<<(uint(i)%64) | int64(uint64(U)>>(uint(g)%64)) + F + G) & f
	bo = *(*int64)(unsafe.Add(b, uint32(e)+192))
	bp = *(*int64)(unsafe.Add(b, uint32(e)+200))
	bq = *(*int64)(unsafe.Add(b, uint32(e)+208))
	br = *(*int64)(unsafe.Add(b, uint32(e)+216))
	bs = *(*int64)(unsafe.Add(b, uint32(e)+224))
	bt = *(*int64)(unsafe.Add(b, uint32(e)+232))
	bu = *(*int64)(unsafe.Add(b, uint32(e)+240))
	bv = *(*int64)(unsafe.Add(b, uint32(e)+248))
	m.G0 = e + 256
	a4 = 0
	if bv|(bu|(bt|(bs|(br|(bq|(bo|bp)))))) == a4 {
		a5 = -1
	} else {
		a5 = a4
	}
	m.StepsLeft = a
	return a5
}
func Fn7345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cb, b, cc, ah, cd, ai, u, e, aj, ce, cf, F, A, G, cg, ak int32
	var ch, al, am, q, ci, r, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, v, f, t, H, y, B, az, C, D, cj, aA, ck, aB, aC int32
	var cl, aD, aE, cm, aF, I, cn, J, aG, aH, K, L, aI, z, aJ, E int32
	var aK, co, aL, N, cp, cq, aM, cr, aN, cs, ct, O, aO, aP, p, cu int32
	var aQ, g, aR, cv, cw int32
	var cx, cy, aS, cz, cA, s, aT, cB, cC, aU, cD, cE, aV, cF, cG, aW int64
	var cH, cI, aX, cJ, cK, aY, cL, cM, aZ, cN, cO, a0, cP, cQ, a1, cR int64
	var cS, a2, cT, cU, a3, cV, cW, a4, a5, cX, a6, cY, a7, a8, a9, ba int64
	var bb, d, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, cZ, c0, w, P, c1, c2, Q, c3 int64
	var c4, R, c5, c6, S, c7, c8, by, c9, da, T, db, dc, U, dd, de int64
	var h, i, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, df, dg int64
	var j, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, V, dx, dy, W, dz, dA, X, dB, dC, Y, dD, dE, bL, dF, dG int64
	var Z, dH, dI, aa, dJ, dK, k, l, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX, dL, dM, x, ab, dN, dO, ac, dP, dQ, ad, dR, dS int64
	var ae, dT, dU, bY, dV, dW, af, dX, dY, ag, dZ, d0, n, o, bZ, b0 int64
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, d1, d2, d3, d4, d5, d6 int64
	var d7, d8 int64
	_, _ = cc, cu
	cb = m.G0
	b = cb - 336
	m.G0 = b
	cc = 10817408
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = *(*int32)(unsafe.Add(a, _consts[54]))
	ai = ah + cd
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	cx = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	aS = cx + (cy + base.I64_extend_i32_u(base.B2i32(uint32(ai) < uint32(ah))))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aS)
	cz = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	s = 32
	aT = cz + (cA + int64(uint64(aS)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aT)
	cB = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	aU = cB + (cC + int64(uint64(aT)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aU)
	cD = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	aV = cD + (cE + int64(uint64(aU)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aV)
	cF = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	aW = cF + (cG + int64(uint64(aV)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aW)
	cH = int64(*(*uint32)(unsafe.Add(a, _consts[60])))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	aX = cH + (cI + int64(uint64(aW)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aX)
	cJ = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	aY = cJ + (cK + int64(uint64(aX)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aY)
	cL = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	aZ = cL + (cM + int64(uint64(aY)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aZ)
	cN = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	a0 = cN + (cO + int64(uint64(aZ)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(a0)
	cP = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+40)))
	a1 = cP + (cQ + int64(uint64(a0)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(a1)
	cR = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	a2 = cR + (cS + int64(uint64(a1)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(a2)
	cT = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+48)))
	a3 = cT + (cU + int64(uint64(a2)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(a3)
	cV = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	a4 = cV + (cW + int64(uint64(a3)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(a4)
	m.StepsLeft = c - 1
	Fn7339(m, b, b, 10795520, base.I32_wrap_i64(int64(uint64(a4)>>(uint(s)%64))))
	a = m.M
	c = m.StepsLeft
	u = l0 + 128
	e = l0 - -64
	aj = 0
	ce = m.G0
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	F = aj - cf&1
	*(*int32)(unsafe.Add(a, uint32(ce-16)+12)) = F
	A = aj
	a5 = 0
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = b + A
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	a6 = base.I64_extend_i32_u(cg&F) + (a5 + cX)
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(a6)
	ak = G + 4
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	a7 = 32
	a8 = base.I64_extend_i32_u(ch&F) + (cY + int64(uint64(a6)>>(uint(a7)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ak))) = uint32(a8)
	a9 = int64(uint64(a8) >> (uint(a7) % 64))
	al = A + 8
	if al != 56 {
		A = al
		a5 = a9
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = 31
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = am<<(uint(q)%32) | int32(uint32(ci)>>(uint(r)%32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an<<(uint(q)%32) | int32(uint32(ao)>>(uint(r)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao<<(uint(q)%32) | int32(uint32(am)>>(uint(r)%32))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap<<(uint(q)%32) | int32(uint32(an)>>(uint(r)%32))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq<<(uint(q)%32) | int32(uint32(ap)>>(uint(r)%32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar<<(uint(q)%32) | int32(uint32(aq)>>(uint(r)%32))
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as<<(uint(q)%32) | int32(uint32(ar)>>(uint(r)%32))
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at<<(uint(q)%32) | int32(uint32(as)>>(uint(r)%32))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au<<(uint(q)%32) | int32(uint32(at)>>(uint(r)%32))
	av = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av<<(uint(q)%32) | int32(uint32(au)>>(uint(r)%32))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw<<(uint(q)%32) | int32(uint32(av)>>(uint(r)%32))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax<<(uint(q)%32) | int32(uint32(aw)>>(uint(r)%32))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(a9)<<(uint(q)%32) | int32(uint32(ay)>>(uint(r)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay<<(uint(q)%32) | int32(uint32(ax)>>(uint(r)%32))
	v = b + 192
	f = b + 128
	t = 18
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if t != 18 {
		goto d
	}
e:
	H = t - 1
	y = 0
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	B = y * 90
	az = B + (t + 53)
	C = 3
	D = 536870908
	cj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(az)>>(uint(C)%32))&D)))
	aA = B + (t + 35)
	ck = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aA)>>(uint(C)%32))&D)))
	aB = 2
	aC = B + (t + 17)
	cl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aC)>>(uint(C)%32))&D)))
	aD = 1
	aE = B + H
	cm = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aE)>>(uint(C)%32))&D)))
	aF = int32(uint32(cj)>>(uint(az)%32))<<(uint(C)%32)&8 | (int32(uint32(ck)>>(uint(aA)%32))<<(uint(aB)%32)&4 | (int32(uint32(cl)>>(uint(aC)%32))<<(uint(aD)%32)&aB | int32(uint32(cm)>>(uint(aE)%32))&aD))
	I = B + (t + 71)
	if uint32(I) <= 445 {
		goto g
	}
	J = aF
h:
	aG = 0
	base.MemoryFill(m, b - -64, aG, int32(192))
	aH = int32(uint32(J)>>4) - 1
	K = (aH ^ J) & 15
	L = l1 + y*3072
	aI = aG
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if K != 0 {
		goto j
	}
	z = 255
k:
	aJ = z ^ -1
	E = 0
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aK = E + L
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	aL = b - -64
	N = aL + E
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	cq = cp | co&z
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aJ
	aM = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aM))))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aJ
	aN = N + aM
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ct = cs | cr&z
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ct)
	O = E + 2
	if O != 192 {
		E = O
		goto l
	}
	aO = 1
	aP = aI + aO
	if aP != 16 {
		K = K - aO
		L = O + L
		aI = aP
		goto i
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+128))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	d = base.I64_extend_i32_s(aH)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	bc = d & (bb ^ ba)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba ^ bc
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb ^ bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	be = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	bf = d & (be ^ bd)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd ^ bf
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = be ^ bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	bi = d & (bh ^ bg)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh ^ bi
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg ^ bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	bk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	bl = d & (bk ^ bj)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj ^ bl
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bk ^ bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	bo = d & (bn ^ bm)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bm ^ bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bn ^ bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	br = d & (bq ^ bp)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bp ^ br
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq ^ br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	bu = d & (bt ^ bs)
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs ^ bu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bt ^ bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	bx = d & (bw ^ bv)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv ^ bx
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw ^ bx
	p = b + 256
	cu = 10817344
	cZ = *(*int64)(unsafe.Add(a, _consts[70]))
	c0 = *(*int64)(unsafe.Add(a, uint32(v)))
	w = 144115188075855870
	P = cZ - c0 + w
	*(*int64)(unsafe.Add(a, uint32(p))) = P
	c1 = *(*int64)(unsafe.Add(a, _consts[71]))
	c2 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	Q = c1 - c2 + w
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = Q
	c3 = *(*int64)(unsafe.Add(a, _consts[72]))
	c4 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	R = c3 - c4 + w
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = R
	c5 = *(*int64)(unsafe.Add(a, _consts[73]))
	c6 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	S = c5 - c6 + w
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = S
	c7 = *(*int64)(unsafe.Add(a, _consts[74]))
	c8 = *(*int64)(unsafe.Add(a, uint32(v)+32))
	by = c7 - c8 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = by
	c9 = *(*int64)(unsafe.Add(a, _consts[75]))
	da = *(*int64)(unsafe.Add(a, uint32(v)+40))
	T = c9 - da + w
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = T
	db = *(*int64)(unsafe.Add(a, _consts[76]))
	dc = *(*int64)(unsafe.Add(a, uint32(v)+48))
	U = db - dc + w
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = U
	dd = *(*int64)(unsafe.Add(a, uint32(v)+56))
	de = *(*int64)(unsafe.Add(a, _consts[77]))
	h = 72057594037927935
	i = 56
	bz = S&h + int64(uint64(R)>>(uint(i)%64))
	bA = R&h + int64(uint64(Q)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bz&h + int64(uint64(bA)>>(uint(i)%64))
	bB = Q&h + int64(uint64(P)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bA&h + int64(uint64(bB)>>(uint(i)%64))
	bC = de - dd + w
	bD = bC&h + int64(uint64(U)>>(uint(i)%64))
	bE = U&h + int64(uint64(T)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = bD&h + int64(uint64(bE)>>(uint(i)%64))
	bF = int64(uint64(bC) >> (uint(i) % 64))
	bG = bF + P&h
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bB&h + int64(uint64(bG)>>(uint(i)%64))
	bH = int64(uint64(bD) >> (uint(i) % 64))
	*(*int64)(unsafe.Add(a, uint32(p))) = bH + bG&h
	bI = bF + by
	bJ = T&h + int64(uint64(bI)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = bE&h + int64(uint64(bJ)>>(uint(i)%64))
	bK = bI&h + int64(uint64(S)>>(uint(i)%64)) + bH
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bJ&h + int64(uint64(bK)>>(uint(i)%64))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bK&h + int64(uint64(bz)>>(uint(i)%64))
	df = *(*int64)(unsafe.Add(a, uint32(b)+192))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	j = d ^ -1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = df&j | dg&d
	dh = *(*int64)(unsafe.Add(a, uint32(b)+200))
	di = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dh&j | di&d
	dj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	dk = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dj&j | dk&d
	dl = *(*int64)(unsafe.Add(a, uint32(b)+216))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dl&j | dm&d
	dn = *(*int64)(unsafe.Add(a, uint32(b)+224))
	do = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dn&j | do&d
	dp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	dq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dp&j | dq&d
	dr = *(*int64)(unsafe.Add(a, uint32(b)+240))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dr&j | ds&d
	dt = *(*int64)(unsafe.Add(a, uint32(b)+248))
	du = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dt&j | du&d
	aQ = 0
	if base.B2i32(y == aQ)&base.B2i32(t == 18) == aQ {
		goto m
	}
	g = b - -64
	dv = *(*int64)(unsafe.Add(a, uint32(g)))
	dw = *(*int64)(unsafe.Add(a, uint32(f)))
	V = dv + dw
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	dx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(f)+8))
	W = dx + dy
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	dz = *(*int64)(unsafe.Add(a, uint32(g)+16))
	dA = *(*int64)(unsafe.Add(a, uint32(f)+16))
	X = dz + dA
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = X
	dB = *(*int64)(unsafe.Add(a, uint32(g)+24))
	dC = *(*int64)(unsafe.Add(a, uint32(f)+24))
	Y = dB + dC
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Y
	dD = *(*int64)(unsafe.Add(a, uint32(g)+32))
	dE = *(*int64)(unsafe.Add(a, uint32(f)+32))
	bL = dD + dE
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bL
	dF = *(*int64)(unsafe.Add(a, uint32(g)+40))
	dG = *(*int64)(unsafe.Add(a, uint32(f)+40))
	Z = dF + dG
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = Z
	dH = *(*int64)(unsafe.Add(a, uint32(g)+48))
	dI = *(*int64)(unsafe.Add(a, uint32(f)+48))
	aa = dH + dI
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aa
	dJ = *(*int64)(unsafe.Add(a, uint32(g)+56))
	dK = *(*int64)(unsafe.Add(a, uint32(f)+56))
	k = 72057594037927935
	l = 56
	bM = Y&k + int64(uint64(X)>>(uint(l)%64))
	bN = X&k + int64(uint64(W)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bM&k + int64(uint64(bN)>>(uint(l)%64))
	bO = W&k + int64(uint64(V)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bN&k + int64(uint64(bO)>>(uint(l)%64))
	bP = dJ + dK
	bQ = bP&k + int64(uint64(aa)>>(uint(l)%64))
	bR = aa&k + int64(uint64(Z)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = bQ&k + int64(uint64(bR)>>(uint(l)%64))
	bS = int64(uint64(bP) >> (uint(l) % 64))
	bT = bS + V&k
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bO&k + int64(uint64(bT)>>(uint(l)%64))
	bU = int64(uint64(bQ) >> (uint(l) % 64))
	*(*int64)(unsafe.Add(a, uint32(e))) = bU + bT&k
	bV = bS + bL
	bW = Z&k + int64(uint64(bV)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bR&k + int64(uint64(bW)>>(uint(l)%64))
	bX = bV&k + int64(uint64(Y)>>(uint(l)%64)) + bU
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bW&k + int64(uint64(bX)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bX&k + int64(uint64(bM)>>(uint(l)%64))
	dL = *(*int64)(unsafe.Add(a, uint32(f)))
	dM = *(*int64)(unsafe.Add(a, uint32(g)))
	x = 144115188075855870
	ab = dL - dM + x
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	dN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	dO = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ac = dN - dO + x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	dP = *(*int64)(unsafe.Add(a, uint32(f)+16))
	dQ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ad = dP - dQ + x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	dR = *(*int64)(unsafe.Add(a, uint32(f)+24))
	dS = *(*int64)(unsafe.Add(a, uint32(g)+24))
	ae = dR - dS + x
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	dT = *(*int64)(unsafe.Add(a, uint32(f)+32))
	dU = *(*int64)(unsafe.Add(a, uint32(g)+32))
	bY = dT - dU + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bY
	dV = *(*int64)(unsafe.Add(a, uint32(f)+40))
	dW = *(*int64)(unsafe.Add(a, uint32(g)+40))
	af = dV - dW + x
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = af
	dX = *(*int64)(unsafe.Add(a, uint32(f)+48))
	dY = *(*int64)(unsafe.Add(a, uint32(g)+48))
	ag = dX - dY + x
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ag
	dZ = *(*int64)(unsafe.Add(a, uint32(g)+56))
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	n = 72057594037927935
	o = 56
	bZ = ae&n + int64(uint64(ad)>>(uint(o)%64))
	b0 = ad&n + int64(uint64(ac)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bZ&n + int64(uint64(b0)>>(uint(o)%64))
	b1 = ac&n + int64(uint64(ab)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b0&n + int64(uint64(b1)>>(uint(o)%64))
	b2 = d0 - dZ + x
	b3 = b2&n + int64(uint64(ag)>>(uint(o)%64))
	b4 = ag&n + int64(uint64(af)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b3&n + int64(uint64(b4)>>(uint(o)%64))
	b5 = int64(uint64(b2) >> (uint(o) % 64))
	b6 = b5 + ab&n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b1&n + int64(uint64(b6)>>(uint(o)%64))
	b7 = int64(uint64(b3) >> (uint(o) % 64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7 + b6&n
	b8 = b5 + bY
	b9 = af&n + int64(uint64(b8)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b4&n + int64(uint64(b9)>>(uint(o)%64))
	ca = b8&n + int64(uint64(ae)>>(uint(o)%64)) + b7
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b9&n + int64(uint64(ca)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ca&n + int64(uint64(bZ)>>(uint(o)%64))
	m.StepsLeft = c - 1
	Fn7327(m, l0+192, e, l0)
	a = m.M
	c = m.StepsLeft
	d1 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = d2
	d3 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(u))) = d8
n:
	aR = y + 1
	if aR != 5 {
		y = aR
		goto f
	}
	if H != 0 {
		t = H
		goto c
	}
	m.StepsLeft = c - 1
	Fn6408(m, b - -64, 192)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6408(m, b, 56)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.G0 = b + 336
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	Fn7344(m, l0, l0, 0)
	a = m.M
	c = m.StepsLeft
	goto e
g:
	cn = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(I)>>3)&536870908)))
	J = int32(uint32(cn)>>(uint(I)%32))<<4&16 | aF
	goto h
j:
	z = 0
	goto k
m:
	m.StepsLeft = c - 1
	Fn7346(m, l0, aL, base.B2i32(y == 4)&base.B2i32(t != 1))
	a = m.M
	c = m.StepsLeft
	goto n
a:
	m.StepsLeft = c
	return
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ah, cx, t, cy, cz, cA, cB, cC, cD, cE, ai, cF, a3, cG, a4 int32
	var a5, cH, cI, g, a6, a7, a8, cJ, a9, aj, R, ak, cK, cL, cM, S int32
	var cN, cO, cP, ba, bb, bc, cQ, bd, z, al, am, cR, cS, cT, A, cU int32
	var cV, cW, cX, cY, cZ, be, bf, c0, bg, c1, c2, bh, c3, bi, B, an int32
	var ao, c4, c5, c6, C, c7, c8, c9, da, db, dc, bj, bk, dd, bl, c int32
	var T, ap, de, bm, bn, df, bo, aq, U, n, V, dg, bp, ar, as, bq int32
	var h, dh, at, au, di, dj, dk, i, dl, av, dm, br, D, aw, ax, dn int32
	var do, dp, W, dq, dr, ds, dt, bs, bt, du, bu, dv, bv, dw, bw, dx int32
	var bx, dy, by, E, dz, bz, dA, bA, bB, F, G, ay, az, dB, dC, dD int32
	var o, bC, dE, dF, dG, dH, bD, dI, bE, H, aA, aB, dJ, dK, dL, X int32
	var dM, bF, bG, dN, bH, bI, dO, bJ, dP, bK, dQ, aC, aD, dR, dS, bL int32
	var bM, dT, bN, dU, I, aE, dV, dW, dX, J, u, dY, f, dZ, d0, d1 int32
	var bO, bP, bQ, p, d2, bR, K, aF, d3, d4, d5, Y, d6, d7, d8, d9 int32
	var bS, ea, bT, bU, eb, bV, L, aG, aH, ec, ed, ee, d, bW, ef, bX int32
	var N, Z, aI, eg, eh, ei, e, bY, ej, bZ, aJ, aK, O, aa, aL, ek int32
	var b0, el, em, b1, en, eo, ab, ac, ad, aM, ep, b2, eq, er, b3, es int32
	var et, aN, aO, aP, b4, b5, aQ, eu, b6, ev, ew, ex, b7, aR, P, Q int32
	var b8, b9, ca, ey, ez, eA, eB, eC, eD, eE, eF, eG, ae, aS, eH, eI int32
	var eJ, eK, eL, eM, eN, cb, cc, aT, eO, cd, eP, eQ, eR, ce, cf, v int32
	var aU, aV, aW, eS, cg, eT, eU, ch, eV, eW, aX, j, ci, cj, eX, ck int32
	var cl, cm, eY, cn, co, eZ, e0, e1, cp, cq, e2, cr, w, cs, aY, k int32
	var x, aZ, ct, e3, q, r, s, a0, a1, a2, af, ag, cu, cv, cw, l int32
	y = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if ah&2 != 0 {
		l = y
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	if cx != 0 {
		l = y
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+21)))
	if cz&16 == 0 {
		goto H
	}
	if ah&64 == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cA&(t^-1) == 0 {
		l = y
		goto c
	}
n:
	cB = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	cD = Fn8453(m, cB, cC)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto I
	}
	a3 = 32
J:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	a4 = 256
	a5 = int32(uint32(cG)>>1)&a4 | a3 ^ a4
	m.StepsLeft = b - 1
	cH = Fn7675(m, l0, l3, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH != 0 {
		goto K
	}
	g = a5
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if a8 == 0 {
		goto M
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cJ
N:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	R = a7 + base.B2i32(a7 != a9-1)
	ak = 0
	if base.B2i32(aj == ak)|base.B2i32(R < ak) != 0 {
		S = ak
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cK <= R {
		S = 0
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+R<<2)))
	S = cM
o:
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	m.StepsLeft = b - 1
	cO = Fn7918(m, S, cN)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ba = 0
	if cO|base.B2i32(g&32 == ba) == ba {
		goto O
	}
	bb = R + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bc == 0 {
		goto P
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = cQ
Q:
	if bb < bd {
		goto R
	}
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+21)))
	if c2&16 == 0 {
		c = g
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh == 0 {
		goto T
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = c3
U:
	if bi <= 0 {
		c = g
		goto h
	}
	B = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = 0
	if base.B2i32(an == ao)|base.B2i32(B < ao) != 0 {
		C = ao
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c4 <= B {
		C = 0
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+B<<2)))
	C = c6
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+40))
	m.StepsLeft = b - 1
	c8 = Fn8453(m, c7, a6)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto q
	}
	da = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	m.StepsLeft = b - 1
	db = Fn7918(m, C, da)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	c = g | 4
h:
	T = 0
	if c&4 == T {
		l = T
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if ap&16 != 0 {
		q = l2
		r = c
		s = t
		goto f
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+132)))
	if de&16 != 0 {
		goto W
	}
	if ap&8 != 0 {
		q = l2
		r = c
		s = t
		goto f
	}
X:
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bn == 0 {
		goto Y
	}
	df = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = df
Z:
	if 0 < bo {
		goto aa
	}
	w = l2
	cs = l3
	aY = T
	k = c
	x = t
	aZ = bm
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+80))
	if ct != 0 {
		goto ac
	}
	if k&32 != 0 {
		a0 = w
		a1 = aY
		a2 = k
		af = x
		ag = aZ
		goto j
	}
	q = w
	r = k
	s = x
f:
	cu = q
	cv = s
	cw = r
ad:
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	l = cw
c:
	m.StepsLeft = b
	return l
H:
	if ah&96 == 0 {
		goto n
	}
	l = y
	goto c
a:
	m.StepsLeft = b
	return 0
I:
	ai = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+84)))
	if cF&32 == ai {
		l = ai
		goto c
	}
	a3 = ai
	goto J
K:
	g = a5 | 64
	goto L
M:
	a9 = -1
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	c = g | 28
	goto h
P:
	bd = -1
	goto Q
R:
	z = bb
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	am = 0
	if base.B2i32(al == am)|base.B2i32(z < am) != 0 {
		A = am
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if cR <= z {
		A = 0
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+z<<2)))
	A = cT
r:
	cU = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	cV = Fn8453(m, cU, a6)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto af
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	m.StepsLeft = b - 1
	cY = Fn7918(m, A, cX)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = A
		c = g | 12
		goto h
	}
af:
	be = z + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bf == 0 {
		goto ag
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = c0
ah:
	if be < bg {
		z = be
		goto ae
	}
	goto S
ag:
	bg = -1
	goto ah
T:
	bi = -1
	goto U
ai:
	c = g
	goto h
q:
	bj = B + 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bk == 0 {
		goto aj
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dd
ak:
	if bj < bl {
		B = bj
		goto V
	}
	goto ai
aj:
	bl = -1
	goto ak
j:
	if ag&(af^-1) == 0 {
		l = a1
		goto c
	}
	cu = a0
	cv = af | ag
	cw = a2 | 128
	goto ad
W:
	if ap&4 == 0 {
		goto X
	}
	q = l2
	r = c
	s = t
	goto f
Y:
	bo = -1
	goto Z
aa:
	aq = l2
	U = l3
	n = l4
	V = l5
	dg = l6
	bp = T
	ar = c
	as = t
	bq = bm
	h = y
	dh = c & 32
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)+160))
	au = 0
	if base.B2i32(at == au)|base.B2i32(h < au) != 0 {
		i = au
		goto s
	}
	di = *(*int32)(unsafe.Add(a, uint32(at)))
	if di <= h {
		i = 0
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+h<<2)))
	i = dk
s:
	dl = *(*int32)(unsafe.Add(a, uint32(U)+12))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if av != 0 {
		goto am
	}
	if dh == 0 {
		goto b
	}
an:
	dv = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if dv == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if bv == 0 {
		goto ao
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	dx = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw|base.B2i32(dx != 1) != 0 {
		I = bw
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if bx == 0 {
		goto ap
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dy
aq:
	m.StepsLeft = b - 1
	E = Fn6251(m, by)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if E != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(dg))) = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	q = aq
	r = ar
	s = as
	goto f
at:
	w = aq
	cs = U
	aY = bp
	k = ar
	x = as
	aZ = bq
	goto ab
b:
	cp = h + 1
	cq = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if cq == 0 {
		goto au
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = e2
av:
	if cp < cr {
		h = cp
		goto al
	}
	goto at
am:
	if av == 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	br = dm
ax:
	if br <= 0 {
		goto b
	}
	D = 0
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = 0
	if base.B2i32(aw == ax)|base.B2i32(D < ax) != 0 {
		W = ax
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dn <= D {
		W = 0
		goto t
	}
	do = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(do+D<<2)))
	W = dp
t:
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if dq == 4 {
		goto az
	}
aA:
	bs = D + 1
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bt == 0 {
		goto aB
	}
	du = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = du
aC:
	if bs < bu {
		D = bs
		goto ay
	}
	goto b
aw:
	br = -1
	goto ax
az:
	dr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	ds = Fn8453(m, dr, dl)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		goto an
	}
	goto aA
aB:
	bu = -1
	goto aC
g:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = aq
	a1 = bp
	a2 = ar
	af = as
	ag = e1 & bq
	goto j
k:
	aE = 0
	if base.B2i32(I == aE)|base.B2i32(h < aE) != 0 {
		J = aE
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	if dV <= h {
		J = 0
		goto u
	}
	dW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+h<<2)))
	J = dX
u:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(U)+80))
	f = *(*int32)(unsafe.Add(a, uint32(dY)))
	if f == 0 {
		goto g
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if dZ == 1 {
		goto aD
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d1 != 1 {
		goto aE
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bO == 0 {
		goto b
	}
	bP = u
	bQ = bO
aF:
	p = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if p == 0 {
		goto aG
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	bR = d2
aH:
	if bR <= 0 {
		goto b
	}
	K = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 0
	if base.B2i32(p == aF)|base.B2i32(K < aF) != 0 {
		Y = aF
		goto v
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d3 <= K {
		Y = 0
		goto v
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+K<<2)))
	Y = d5
v:
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if d6 == 4 {
		goto aJ
	}
aK:
	bS = K + 1
	if p == 0 {
		goto aL
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = ea
aM:
	if bS < bT {
		K = bS
		goto aI
	}
	goto b
ao:
	dw = *(*int32)(unsafe.Add(a, uint32(V)))
	I = dw
	goto k
w:
	*(*int32)(unsafe.Add(a, uint32(V))) = E
	I = E
	goto k
ap:
	by = -1
	goto aq
ar:
	bz = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if bz == 0 {
		goto aN
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = dA
aO:
	if bA <= 0 {
		goto w
	}
	bB = 0
	F = bB
	G = bB
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+160))
	az = 0
	if base.B2i32(ay == az)|base.B2i32(F < az) != 0 {
		o = az
		goto x
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dB <= F {
		o = 0
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+F<<2)))
	o = dD
x:
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if bC == 0 {
		goto aQ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if dE != 1 {
		goto aR
	}
	if 16 <= G {
		goto aS
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bD == 0 {
		goto aT
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = dI
aU:
	if bE <= 0 {
		goto y
	}
	H = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aB = 0
	if base.B2i32(aA == aB)|base.B2i32(H < aB) != 0 {
		X = aB
		goto z
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dJ <= H {
		X = 0
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+H<<2)))
	X = dL
z:
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	if dM != 4 {
		goto aW
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if bI != 0 {
		bJ = bI
		goto aX
	}
y:
	dO = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bJ = dO
aX:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	bK = Fn7793(m, dP, bJ)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bK == 0 {
		goto l
	}
	aC = bK
	aD = G + 1
A:
	m.StepsLeft = b - 1
	dR = Fn6261(m, E, aC)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR == 0 {
		goto l
	}
	bL = F + 1
	bM = *(*int32)(unsafe.Add(a, uint32(n)+160))
	if bM == 0 {
		goto aY
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = dT
aZ:
	if bL < bN {
		F = bL
		G = aD
		goto aP
	}
	goto w
aN:
	bA = -1
	goto aO
a0:
	m.StepsLeft = b - 1
	Fn6264(m, E, 3583)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto as
l:
	goto a0
aQ:
	aC = 0
	aD = G
	goto A
aR:
	aC = 0
	aD = G
	goto A
aS:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8496120)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11734(m, 11, 143, 8650555, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto l
aT:
	bE = -1
	goto aU
aW:
	bF = H + 1
	bG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bG == 0 {
		goto a1
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = dN
a2:
	if bF < bH {
		H = bF
		goto aV
	}
	goto y
a1:
	bH = -1
	goto a2
aY:
	bN = -1
	goto aZ
a3:
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if co == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	eZ = Fn8453(m, J, co)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ != 0 {
		goto b
	}
	goto g
aE:
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bU == 0 {
		goto a4
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = eb
a5:
	if bV <= 0 {
		goto b
	}
	L = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aH = 0
	if base.B2i32(aG == aH)|base.B2i32(L < aH) != 0 {
		d = aH
		goto B
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ec <= L {
		d = 0
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+L<<2)))
	d = ee
B:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bW == 0 {
		goto a7
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = ef
a8:
	if 0 < bX {
		goto a9
	}
ba:
	cl = L + 1
	cm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cm == 0 {
		goto bb
	}
	eY = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = eY
bc:
	if cl < cn {
		L = cl
		goto a6
	}
	goto b
aD:
	if J == 0 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d0 == 1 {
		goto a3
	}
	bP = f
	bQ = J
	goto aF
aG:
	bR = -1
	goto aH
aJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	d8 = Fn8453(m, bQ, d7)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 == 0 {
		goto g
	}
	goto aK
aL:
	bT = -1
	goto aM
a4:
	bV = -1
	goto a5
a7:
	bX = -1
	goto a8
a9:
	N = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 0
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(aI == Z)|base.B2i32(N < Z) != 0 {
		e = Z
		goto C
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if eg <= N {
		e = 0
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+N<<2)))
	e = ei
C:
	if base.B2i32(d == Z)|base.B2i32(e == 0) != 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if bY != ej {
		goto d
	}
	bZ = -1
	switch bY {
	case 0:
		goto be
	case 1, 2, 3, 6:
		goto bf
	case 4:
		goto bg
	case 5:
		goto bh
	case 7:
		goto bi
	case 8:
		goto bj
	default:
		v = bZ
	}
i:
	j = v
e:
	if j == 0 {
		goto g
	}
	ci = N + 1
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cj == 0 {
		goto bk
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = eX
bl:
	if ci < ck {
		N = ci
		goto bd
	}
	goto ba
bf:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)))
	eS = *(*int32)(unsafe.Add(a, uint32(aV)))
	cg = aW - eS
	if cg != 0 {
		aX = cg
		goto D
	}
	if aW != 0 {
		goto bm
	}
bn:
	eV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aX = eV - eW
D:
	j = aX
	goto e
d:
	j = -1
	goto e
bj:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = aT - eO
	if cd != 0 {
		goto bo
	}
	if aT == 0 {
		goto bp
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	m.StepsLeft = b - 1
	eR = Fn18572(m, eP, eQ, aT)
	a = m.M
	b = m.StepsLeft
	ce = eR
bq:
	cf = ce
br:
	v = cf
	goto i
bi:
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	eN = Fn6422(m, eL, eM)
	a = m.M
	b = m.StepsLeft
	j = eN
	goto e
bg:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	eJ = Fn8453(m, eH, eI)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	j = eJ
	goto e
be:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP == 0 {
		v = bZ
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = aQ - eu
	if b6 != 0 {
		goto bs
	}
	if aQ == 0 {
		goto bt
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	m.StepsLeft = b - 1
	ex = Fn18572(m, ev, ew, aQ)
	a = m.M
	b = m.StepsLeft
	b7 = ex
bu:
	aR = b7
bv:
	if aR != 0 {
		v = aR
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	b8 = 0
	b9 = -1
	if base.B2i32(P == b8)|base.B2i32(Q == b8) != 0 {
		ae = b9
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	ey = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ca != ey {
		ae = b9
		goto m
	}
	switch ca - 1 {
	case 0:
		goto bw
	default:
	case 4:
		ae = 0
		goto m
	case 5:
		goto bx
	}
	eE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	eG = Fn6422(m, eE, eF)
	a = m.M
	b = m.StepsLeft
	ae = eG
m:
	aS = ae
E:
	j = aS
	goto e
bh:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aJ == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aK == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(aK)))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aa == 0 {
		goto by
	}
	if O == 0 {
		j = 1
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	ek = *(*int32)(unsafe.Add(a, uint32(O)))
	b0 = aL - ek
	if b0 != 0 {
		ab = b0
		goto F
	}
	if aL != 0 {
		goto bz
	}
bA:
	en = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ab = en - eo
F:
	if ab != 0 {
		v = ab
		goto i
	}
bB:
	ac = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if ac == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if ad == 0 {
		v = -1
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	b2 = aM - ep
	if b2 != 0 {
		aN = b2
		goto G
	}
	if aM != 0 {
		goto bC
	}
bD:
	es = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aN = es - et
G:
	j = aN
	goto e
by:
	if O == 0 {
		goto bB
	}
	goto d
bz:
	el = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	em = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	b1 = Fn18572(m, el, em, aL)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		ab = b1
		goto F
	}
	goto bA
bC:
	eq = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	m.StepsLeft = b - 1
	b3 = Fn18572(m, eq, er, aM)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		aN = b3
		goto G
	}
	goto bD
bs:
	b7 = b6
	goto bu
bt:
	aR = 0
	goto bv
bw:
	eC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aS = eC - eD
	goto E
bx:
	ez = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	eB = Fn6542(m, ez, eA)
	a = m.M
	b = m.StepsLeft
	aS = eB
	goto E
bo:
	ce = cd
	goto bq
bp:
	cf = 0
	goto br
bm:
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	m.StepsLeft = b - 1
	ch = Fn18572(m, eT, eU, aW)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		aX = ch
		goto D
	}
	goto bn
bk:
	ck = -1
	goto bl
bb:
	cn = -1
	goto bc
au:
	cr = -1
	goto av
ac:
	if k&32 == 0 {
		q = w
		r = k
		s = x
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if e3 == 0 {
		a0 = w
		a1 = aY
		a2 = k
		af = x
		ag = aZ
		goto j
	}
	q = w
	r = k
	s = x
	goto f
}
func Fn8612(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var P, Z, ao, aa, ad, ab, ae, af, ap, Q, ag, ac int32
	var j, R, S, T, U, V, W, X, k, l, b, c, d, e, f, g int64
	var h, n, o, p, q, r, s, t, u, v, w, x, y, z, A, B int64
	var C, D, H, J, I, K, L, N, O, E, F, Y, aq, ar, as, at int64
	var G, ah, ai, aj, ak, al, am, an int64
	P = l1 + 80
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	ao = 128
	*(*uint8)(unsafe.Add(a, uint32(P+Z))) = uint8(ao)
	aa = Z + 1
	if uint32(aa) < 113 {
		goto c
	}
	ad = 127 - Z
	if ad != 0 {
		goto d
	}
e:
	m.StepsLeft = i - 1
	Fn8613(m, l1, P, 1)
	a = m.M
	i = m.StepsLeft
	ab = 0
f:
	ae = 0
	af = 112 - ab
	if af != 0 {
		goto g
	}
h:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	R = 56
	S = 65280
	T = 40
	U = 16711680
	V = 24
	W = 4278190080
	X = 8
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = j<<(uint(R)%64) | j&S<<(uint(T)%64) | (j&U<<(uint(V)%64) | j&W<<(uint(X)%64)) | (int64(uint64(j)>>(uint(X)%64))&W | int64(uint64(j)>>(uint(V)%64))&U | (int64(uint64(j)>>(uint(T)%64))&S | int64(uint64(j)>>(uint(R)%64))))
	k = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = k<<(uint(R)%64) | k&S<<(uint(T)%64) | (k&U<<(uint(V)%64) | k&W<<(uint(X)%64)) | (int64(uint64(k)>>(uint(X)%64))&W | int64(uint64(k)>>(uint(V)%64))&U | (int64(uint64(k)>>(uint(T)%64))&S | int64(uint64(k)>>(uint(R)%64))))
	m.StepsLeft = i - 1
	Fn8613(m, l1, P, 1)
	a = m.M
	i = m.StepsLeft
	if l0 == 0 {
		ac = ae
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	switch base.I32_rotl(ap-28, int32(30)) {
	case 0:
		goto i
	case 1:
		goto j
	default:
		ac = ae
	case 5:
		goto k
	case 9:
		goto l
	}
b:
	m.StepsLeft = i
	return ac
c:
	ab = aa
	goto f
d:
	base.MemoryFill(m, P+aa, int32(0), ad)
	goto e
g:
	base.MemoryFill(m, ab+P, int32(0), af)
	goto h
a:
	ac = 1
	goto b
l:
	Q = 0
m:
	i--
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1+Q)))
	ah = 56
	ai = 65280
	aj = 40
	ak = 16711680
	al = 24
	am = 4278190080
	an = 8
	*(*int64)(unsafe.Add(a, uint32(l0+Q))) = G<<(uint(ah)%64) | G&ai<<(uint(aj)%64) | (G&ak<<(uint(al)%64) | G&am<<(uint(an)%64)) | (int64(uint64(G)>>(uint(an)%64))&am | int64(uint64(G)>>(uint(al)%64))&ak | (int64(uint64(G)>>(uint(aj)%64))&ai | int64(uint64(G)>>(uint(ah)%64))))
	ag = Q + 8
	if ag != 64 {
		Q = ag
		goto m
	}
	goto a
i:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	H = 56
	J = 65280
	I = 40
	K = 16711680
	L = 24
	N = 4278190080
	O = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = D<<(uint(H)%64) | D&J<<(uint(I)%64) | (D&K<<(uint(L)%64) | D&N<<(uint(O)%64)) | (int64(uint64(D)>>(uint(O)%64))&N | int64(uint64(D)>>(uint(L)%64))&K | (int64(uint64(D)>>(uint(I)%64))&J | int64(uint64(D)>>(uint(H)%64))))
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E<<(uint(H)%64) | E&J<<(uint(I)%64) | (E&K<<(uint(L)%64) | E&N<<(uint(O)%64)) | (int64(uint64(E)>>(uint(O)%64))&N | int64(uint64(E)>>(uint(L)%64))&K | (int64(uint64(E)>>(uint(I)%64))&J | int64(uint64(E)>>(uint(H)%64))))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F<<(uint(H)%64) | F&J<<(uint(I)%64) | (F&K<<(uint(L)%64) | F&N<<(uint(O)%64)) | (int64(uint64(F)>>(uint(O)%64))&N | int64(uint64(F)>>(uint(L)%64))&K | (int64(uint64(F)>>(uint(I)%64))&J | int64(uint64(F)>>(uint(H)%64))))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	aq = int64(uint64(Y) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(aq)
	ar = int64(uint64(Y) >> (uint(I) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(ar)
	as = int64(uint64(Y) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(as)
	at = int64(uint64(Y) >> (uint(H) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(at)
	goto a
j:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = 56
	u = 65280
	v = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = s<<(uint(t)%64) | s&u<<(uint(v)%64) | (s&w<<(uint(x)%64) | s&y<<(uint(z)%64)) | (int64(uint64(s)>>(uint(z)%64))&y | int64(uint64(s)>>(uint(x)%64))&w | (int64(uint64(s)>>(uint(v)%64))&u | int64(uint64(s)>>(uint(t)%64))))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A<<(uint(t)%64) | A&u<<(uint(v)%64) | (A&w<<(uint(x)%64) | A&y<<(uint(z)%64)) | (int64(uint64(A)>>(uint(z)%64))&y | int64(uint64(A)>>(uint(x)%64))&w | (int64(uint64(A)>>(uint(v)%64))&u | int64(uint64(A)>>(uint(t)%64))))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B<<(uint(t)%64) | B&u<<(uint(v)%64) | (B&w<<(uint(x)%64) | B&y<<(uint(z)%64)) | (int64(uint64(B)>>(uint(z)%64))&y | int64(uint64(B)>>(uint(x)%64))&w | (int64(uint64(B)>>(uint(v)%64))&u | int64(uint64(B)>>(uint(t)%64))))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C<<(uint(t)%64) | C&u<<(uint(v)%64) | (C&w<<(uint(x)%64) | C&y<<(uint(z)%64)) | (int64(uint64(C)>>(uint(z)%64))&y | int64(uint64(C)>>(uint(x)%64))&w | (int64(uint64(C)>>(uint(v)%64))&u | int64(uint64(C)>>(uint(t)%64))))
	goto a
k:
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = l<<(uint(b)%64) | l&c<<(uint(d)%64) | (l&e<<(uint(f)%64) | l&g<<(uint(h)%64)) | (int64(uint64(l)>>(uint(h)%64))&g | int64(uint64(l)>>(uint(f)%64))&e | (int64(uint64(l)>>(uint(d)%64))&c | int64(uint64(l)>>(uint(b)%64))))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n<<(uint(b)%64) | n&c<<(uint(d)%64) | (n&e<<(uint(f)%64) | n&g<<(uint(h)%64)) | (int64(uint64(n)>>(uint(h)%64))&g | int64(uint64(n)>>(uint(f)%64))&e | (int64(uint64(n)>>(uint(d)%64))&c | int64(uint64(n)>>(uint(b)%64))))
	o = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o<<(uint(b)%64) | o&c<<(uint(d)%64) | (o&e<<(uint(f)%64) | o&g<<(uint(h)%64)) | (int64(uint64(o)>>(uint(h)%64))&g | int64(uint64(o)>>(uint(f)%64))&e | (int64(uint64(o)>>(uint(d)%64))&c | int64(uint64(o)>>(uint(b)%64))))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p<<(uint(b)%64) | p&c<<(uint(d)%64) | (p&e<<(uint(f)%64) | p&g<<(uint(h)%64)) | (int64(uint64(p)>>(uint(h)%64))&g | int64(uint64(p)>>(uint(f)%64))&e | (int64(uint64(p)>>(uint(d)%64))&c | int64(uint64(p)>>(uint(b)%64))))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q<<(uint(b)%64) | q&c<<(uint(d)%64) | (q&e<<(uint(f)%64) | q&g<<(uint(h)%64)) | (int64(uint64(q)>>(uint(h)%64))&g | int64(uint64(q)>>(uint(f)%64))&e | (int64(uint64(q)>>(uint(d)%64))&c | int64(uint64(q)>>(uint(b)%64))))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = r<<(uint(b)%64) | r&c<<(uint(d)%64) | (r&e<<(uint(f)%64) | r&g<<(uint(h)%64)) | (int64(uint64(r)>>(uint(h)%64))&g | int64(uint64(r)>>(uint(f)%64))&e | (int64(uint64(r)>>(uint(d)%64))&c | int64(uint64(r)>>(uint(b)%64))))
	goto a
}
func Fn8929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aA, aB, O, P, Q, z, aC, bO, bP, aD, A, R, S, T, U int32
	var V, e, f, c, l, W, X, B, aE, bQ, aF, bR, bS, aG, C, aH int32
	var aI, bT, aJ, bU, bV, aK, Y, aL, bW, bX, aM, Z, aN, bY, bZ, aO int32
	var aa, aP, b0, b1, aQ, D, aR, aS, aT, ab, r, s, aU, b2, b3, b4 int32
	var aV, b5, aW, b6, aX, b7, aY, b8, aZ, b9, a0, ca, a1, ac, a2, a3 int32
	var ad, E, F, j, n, cb, a4, cc, cd, a5, a6, t, a7, x, ae, ce int32
	var a8, cf, a9, ba, af, bb, cg, ch, bc, ag, ah, ai, aj, G, bd, be int32
	var ci, cj, H, ak, al, am, an, ao, g, h, d, o, ap, aq, I, bf int32
	var ck, bg, bh, cl, cm, J, bi, bj, cn, bk, bl, co, ar, bm, bn, cp int32
	var as, bo, bp, cq, at, bq, br, cr, K, bs, bt, bu, au, u, v, bv int32
	var cs, bw, ct, bx, by, cu, bz, bA, cv, bB, bC, cw, av, bD, bE, aw int32
	var L, N, k, p, cx, bF, bG, cy, cz, bH, w, bI, y, bJ, bK, bL int32
	var ax, cA, cB, ay, bM, bN, cC, cD, az, i int32
	q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if q < 0 {
		goto i
	}
	aA = 0
	aB = base.B2i32(q != aA) & base.B2i32(l2 != aA)
	if l6 != 0 {
		goto j
	}
	if aB != 0 {
		goto k
	}
	g = l0
	h = l1
	d = q
	o = l2
f:
	if (h|l4|g)&3 != 0 {
		goto l
	}
	if uint32(o) < 16 {
		L = g
		N = h
		k = d
		p = o
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if 15 < uint32(d) {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g+d)))
	bl = l4 + d
	co = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(h+d))) = bk ^ co
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk
	if 11 < uint32(d) {
		goto c
	}
	ar = d + 4
	bm = *(*int32)(unsafe.Add(a, uint32(g+ar)))
	bn = ar + l4
	cp = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(h+ar))) = bm ^ cp
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm
	if 7 < uint32(d) {
		goto c
	}
	as = d | 8
	bo = *(*int32)(unsafe.Add(a, uint32(g+as)))
	bp = as + l4
	cq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(h+as))) = bo ^ cq
	*(*int32)(unsafe.Add(a, uint32(bp))) = bo
	if 3 < uint32(d) {
		goto c
	}
	at = d + 12
	bq = *(*int32)(unsafe.Add(a, uint32(g+at)))
	br = at + l4
	cr = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(h+at))) = bq ^ cr
	*(*int32)(unsafe.Add(a, uint32(br))) = bq
c:
	K = 16
	bs = g + K
	bt = h + K
	bu = 0
	au = o - K
	if uint32(au) < uint32(K) {
		L = bs
		N = bt
		k = bu
		p = au
		goto g
	}
	u = bs
	v = bt
	bv = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	ct = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bw ^ ct
	*(*int32)(unsafe.Add(a, uint32(l4))) = bw
	bx = 4
	by = *(*int32)(unsafe.Add(a, uint32(u+bx)))
	cu = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(v+bx))) = by ^ cu
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = by
	bz = 8
	bA = *(*int32)(unsafe.Add(a, uint32(u+bz)))
	cv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(v+bz))) = bA ^ cv
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = bA
	bB = 12
	bC = *(*int32)(unsafe.Add(a, uint32(u+bB)))
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(v+bB))) = bC ^ cw
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = bC
	av = 16
	bD = u + av
	bE = v + av
	aw = bv - av
	if 15 < uint32(aw) {
		u = bD
		v = bE
		bv = aw
		goto m
	}
	L = bD
	N = bE
	k = bu
	p = aw
g:
	if p == 0 {
		i = k
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	if p&1 != 0 {
		goto n
	}
	w = k
	bI = p
o:
	if p == 1 {
		i = w
		goto a
	}
	y = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = y + (N + w)
	bK = y + (L + w)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	ax = y + (l4 + w)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cB = bL ^ cA
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bL)
	ay = 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bK+ay))))
	bN = ax + ay
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	cD = bM ^ cC
	*(*uint8)(unsafe.Add(a, uint32(bJ+ay))) = uint8(cD)
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(bM)
	az = y + 2
	if bI != az {
		y = az
		goto p
	}
	i = az + w
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l5))) = -1
	m.StepsLeft = b
	return
k:
	ah = l0
	ai = l1
	aj = l2
	G = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	be = l4 + G
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	cj = bd ^ ci
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cj)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(bd)
	H = 1
	ak = aj - H
	al = ai + H
	am = ah + H
	an = 15
	ao = (G + H) & an
	if G&an == an {
		g = am
		h = al
		d = ao
		o = ak
		goto f
	}
	if aj != 1 {
		ah = am
		ai = al
		aj = ak
		G = ao
		goto q
	}
	g = am
	h = al
	d = ao
	o = ak
	goto f
e:
	if (f|l4|e)&3 != 0 {
		goto r
	}
	if uint32(l) < 16 {
		E = e
		F = f
		j = c
		n = l
		goto h
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if 15 < uint32(c) {
		goto d
	}
	aJ = l4 + c
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bV = *(*int32)(unsafe.Add(a, uint32(e+c)))
	aK = bU ^ bV
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	*(*int32)(unsafe.Add(a, uint32(f+c))) = aK
	if 11 < uint32(c) {
		goto d
	}
	Y = c + 4
	aL = l4 + Y
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	bX = *(*int32)(unsafe.Add(a, uint32(e+Y)))
	aM = bW ^ bX
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	*(*int32)(unsafe.Add(a, uint32(f+Y))) = aM
	if 7 < uint32(c) {
		goto d
	}
	Z = c | 8
	aN = l4 + Z
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	bZ = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	aO = bY ^ bZ
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	*(*int32)(unsafe.Add(a, uint32(f+Z))) = aO
	if 3 < uint32(c) {
		goto d
	}
	aa = c + 12
	aP = l4 + aa
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b1 = *(*int32)(unsafe.Add(a, uint32(e+aa)))
	aQ = b0 ^ b1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	*(*int32)(unsafe.Add(a, uint32(f+aa))) = aQ
d:
	D = 16
	aR = e + D
	aS = f + D
	aT = 0
	ab = l - D
	if uint32(ab) < uint32(D) {
		E = aR
		F = aS
		j = aT
		n = ab
		goto h
	}
	r = aR
	s = aS
	aU = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = b3 ^ b4
	*(*int32)(unsafe.Add(a, uint32(l4))) = aV
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aW = 4
	b6 = *(*int32)(unsafe.Add(a, uint32(r+aW)))
	aX = b5 ^ b6
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(s+aW))) = aX
	b7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aY = 8
	b8 = *(*int32)(unsafe.Add(a, uint32(r+aY)))
	aZ = b7 ^ b8
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(s+aY))) = aZ
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	a0 = 12
	ca = *(*int32)(unsafe.Add(a, uint32(r+a0)))
	a1 = b9 ^ ca
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(s+a0))) = a1
	ac = 16
	a2 = r + ac
	a3 = s + ac
	ad = aU - ac
	if 15 < uint32(ad) {
		r = a2
		s = a3
		aU = ad
		goto s
	}
	E = a2
	F = a3
	j = aT
	n = ad
h:
	if n == 0 {
		i = j
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if n&1 != 0 {
		goto t
	}
	t = j
	a7 = n
u:
	if n == 1 {
		i = t
		goto a
	}
	x = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = x + (l4 + t)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	a8 = x + (E + t)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = ce ^ cf
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a9)
	ba = x + (F + t)
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(a9)
	af = 1
	bb = ae + af
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a8+af))))
	bc = cg ^ ch
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(ba+af))) = uint8(bc)
	ag = x + 2
	if a7 != ag {
		x = ag
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ag + t
	m.StepsLeft = b
	return
w:
	O = l0
	P = l1
	Q = l2
	z = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = l4 + z
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aD = bO ^ bP
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aD)
	A = 1
	R = Q - A
	S = P + A
	T = O + A
	U = 15
	V = (z + A) & U
	if z&U == U {
		e = T
		f = S
		c = V
		l = R
		goto e
	}
	if Q != 1 {
		O = T
		P = S
		Q = R
		z = V
		goto x
	}
	e = T
	f = S
	c = V
	l = R
	goto e
j:
	if aB != 0 {
		goto w
	}
	e = l0
	f = l1
	c = q
	l = l2
	goto e
r:
	if l == 0 {
		i = c
		goto a
	}
	W = e
	X = f
	B = c
	aE = l
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto z
	}
A:
	aF = l4 + B
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aG = bR ^ bS
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aG)
	C = 1
	aH = (B + C) & 15
	aI = aE - C
	if aI != 0 {
		W = W + C
		X = X + C
		B = aH
		aE = aI
		goto y
	}
	i = aH
	goto a
z:
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ == 0 {
		goto A
	}
b:
	m.StepsLeft = b
	return
t:
	a4 = l4 + j
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(E+j))))
	a5 = cc ^ cd
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(F+j))) = uint8(a5)
	a6 = 1
	t = j + a6
	a7 = n - a6
	goto u
l:
	if o == 0 {
		i = d
		goto a
	}
	ap = g
	aq = h
	I = d
	bf = o
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto C
	}
D:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bh = l4 + I
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cm = bg ^ cl
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(bg)
	J = 1
	bi = (I + J) & 15
	bj = bf - J
	if bj != 0 {
		ap = ap + J
		aq = aq + J
		I = bi
		bf = bj
		goto B
	}
	i = bi
	goto a
C:
	m.StepsLeft = b - 1
	m.T0[l7].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto D
n:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(L+k))))
	bG = l4 + k
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	cz = bF ^ cy
	*(*uint8)(unsafe.Add(a, uint32(N+k))) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(bF)
	bH = 1
	w = k + bH
	bI = p - bH
	goto o
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mU, f, c, d, dZ, d0, ab, e, n, N, mV, h, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, mW, aG, aH, ac, aI, cc, cd, ce, cf int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, p, eq int32
	var er, q, es, et, eu, ev, ew, ex, ey, r, ez, eA, s, eB, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, cg int32
	var ch, ci, eT, eU, eV, eW, eX, eY, eZ, e0, cj, ck, cl, e1, e2, e3 int32
	var e4, e5, e6, e7, cm, cn, co, e8, e9, fa, fb, fc, fd, cp, cq, cr int32
	var fe, ff, fg, fh, O, fi, ad, fj, fk, mX, fl, mY, mZ, cs, m0, m1 int32
	var m2, ct, aJ, m3, m4, m5, fm, fn, m6, m7, m8, m9, na, nb, cu, nc int32
	var nd, cv, ne, ae, fo, fp, fq, nf, fr, ng, fs, ft, fu, nh, ni, fv int32
	var cw, aK, fw, nj, nk, fx, af, fy, fz, fA, fB, fC, nl, nm, fD, nn int32
	var fE, fF, no, cx, aL, fG, np, fH, nq, cy, fI, nr, i, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, ns, aM, aN, ag, aO, cz, cA, cB int32
	var cC, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, t int32
	var f8, f9, u, ga, gb, gc, gd, ge, gf, gg, v, gh, gi, w, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var cD, cE, cF, gC, gD, gE, gF, gG, gH, gI, gJ, cG, cH, cI, gK, gL int32
	var gM, gN, gO, gP, gQ, cJ, cK, cL, gR, gS, gT, gU, gV, gW, cM, cN int32
	var cO, gX, gY, gZ, g0, P, g1, ah, g2, g3, nt, g4, nu, nv, cP, nw int32
	var nx, ny, cQ, aP, nz, nA, nB, g5, g6, nC, nD, nE, nF, nG, nH, cR int32
	var nI, nJ, aQ, ai, aR, g7, g8, aj, aS, aT, aU, g9, ha, nK, nL, j int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, nM, aV, aW, ak, aX int32
	var cS, cT, cU, cV, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, x, hA, hB, y, hC, hD, hE, hF, hG, hH, hI, z, hJ, hK int32
	var A, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, cW, cX, cY, h3, h4, h5, h6, h7, h8, h9, ia, cZ, c0 int32
	var c1, ib, ic, id, ie, ig, ih, ii, c2, c3, c4, ij, ik, il, im, in int32
	var io, c5, c6, c7, ip, iq, ir, is, Q, it, al, iu, iv, nN, iw, nO int32
	var nP, c8, nQ, nR, nS, c9, aY, nT, nU, nV, ix, aZ, iy, iz, am, a0 int32
	var a1, a2, iA, iB, a3, iC, iD, an, a4, a5, a6, iE, iF, nW, k, iG int32
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, nX, a7, a8, ao, a9, da int32
	var db, dc, dd, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, B, i5, i6, C, i7, i8, i9, ja, jb, jc, jd, D, je, jf, E int32
	var jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, de, df, dg, jy, jz, jA, jB, jC, jD, jE, jF, dh, di, dj int32
	var jG, jH, jI, jJ, jK, jL, jM, dk, dl, dm, jN, jO, jP, jQ, jR, jS int32
	var dn, do, dp, jT, jU, jV, jW, R, jX, ap, jY, jZ, nY, j0, nZ, n0 int32
	var dq, n1, n2, n3, dr, ba, n4, n5, n6, j1, bb, S, bc, j2, j3, aq int32
	var bd, be, bf, j4, j5, K, L, ds, j6, bg, j7, j8, ar, bh, bi, bj int32
	var j9, ka, n7, dt, n8, kb, n9, du, oa, kc, bk, kd, bl, ob, bm, oc int32
	var ke, od, oe, kf, of, og, kg, oh, oi, kh, ki, dv, kj, kk, o, F int32
	var bn, oj, l, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, ok, bo int32
	var bp, as, bq, dw, dx, dy, dz, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, G, kK, kL, H, kM, kN, kO, kP, kQ, kR, kS int32
	var I, kT, kU, J, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, lb, lc, dA, dB, dC, ld, le, lf, lg, lh, li, lj int32
	var lk, dD, dE, dF, ll, lm, ln, lo, lp, lq, lr, dG, dH, dI, ls, lt int32
	var lu, lv, lw, lx, dJ, dK, dL, ly, lz, lA, lB, T, lC, at, lD, lE int32
	var ol, lF, om, on, dM, oo, op, oq, dN, br, or, os, ot, lG, lH, ou int32
	var ov, ow, ox, oy, oz, dO, oA, oB, oC, lI, bs, au, bt, lJ, lK, av int32
	var bu, bv, bw, lL, lM, oD, lN, aw, bx, lO, lP, ax, by, bz, bA, lQ int32
	var lR, lS, oE, oF, oG, lT, bB, U, bC, lU, lV, ay, bD, bE, bF, lW int32
	var lX, oH, lY, oI, lZ, g, oJ, oK, oL, oM, oN, bG, l5, l6, az, bH int32
	var bI, bJ, l7, l8, bK, l9, ma, aA, bL, bM, bN, mb, mc, oO, oP, oQ int32
	var oR, oS, bO, dP, bP, md, dQ, oT, me, bQ, V, bR, mf, mg, aB, bS int32
	var bT, bU, mh, mi, oU, mj, oV, oW, mk, bV, W, bW, ml, mm, aC, bX int32
	var bY, bZ, mn, mo, b0, aD, b1, mp, mq, aE, b2, b3, b4, mr, ms, aF int32
	var oX, mt, oY, oZ, o0, o1, mu, mv, mw, b5, mx, b6, o2, b7, o3, my int32
	var o4, o5, mz, o6, o7, mA, o8, o9, mB, mC, X, b8, mD, b9, mE, ca int32
	var pa, cb, pb, mF, pc, pd, mG, pe, pf, mH, pg, ph, dR, dS, dT, mI int32
	var dU, dV, mJ, mK, pi, pj, mL, dW, mM, mN, dX, mO, dY, mP, Y, Z int32
	var aa int32
	var mQ, pk, pl, mR, pm, pn, po, pp, mS, mT, pq, pr, ps, pt, pu int64
	_, _ = oM, oQ
	mU = m.G0
	f = mU - 160
	m.G0 = f
	c = l0 + 376
	d = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	if dZ&2 != 0 {
		aw = dZ
		goto f
	}
	d0 = 0
	if base.B2i32(l1 == d0)|base.B2i32(d == -1) == d0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 0
	o = l0 + 304
	F = l0 + 256
	bn = l0 + 288
	oj = m.G0
	l = oj + -64
	kl = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	km = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(F)+28))
	kp = *(*int32)(unsafe.Add(a, uint32(F)+24))
	kq = *(*int32)(unsafe.Add(a, uint32(F)+20))
	kr = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ks = *(*int32)(unsafe.Add(a, uint32(F)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(F)))
	ok = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = o
	bp = 10847792
	as = 64
	bq = ok
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = kv
	dx = ku
	dy = kt
	dz = ks
	kw = bq
	kx = kr
	ky = kn
	kz = 1634760805
	kA = 857760878
	kB = 2036477234
	kC = kp
	kD = kl
	kE = ko
	kF = kq
	kG = km
	kH = 1797285236
	kI = 22
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = dz + kH
	G = 16
	kK = base.I32_rotl(kD^kJ, G)
	kL = kE + kK
	H = 12
	kM = base.I32_rotl(dz^kL, H)
	kN = kM + kJ
	kO = dw + kz
	kP = base.I32_rotl(kw^kO, G)
	kQ = kx + kP
	kR = base.I32_rotl(dw^kQ, H)
	kS = kR + kO
	I = 8
	kT = base.I32_rotl(kS^kP, I)
	kU = kT + kQ
	J = 7
	kV = base.I32_rotl(kU^kR, J)
	kW = kN + kV
	kX = dy + kB
	kY = base.I32_rotl(kG^kX, G)
	kZ = kC + kY
	k0 = base.I32_rotl(dy^kZ, H)
	k1 = k0 + kX
	k2 = base.I32_rotl(k1^kY, I)
	k3 = base.I32_rotl(kW^k2, G)
	k4 = dx + kA
	k5 = base.I32_rotl(ky^k4, G)
	k6 = kF + k5
	k7 = base.I32_rotl(dx^k6, H)
	k8 = k7 + k4
	k9 = base.I32_rotl(k8^k5, I)
	la = k9 + k6
	lb = k3 + la
	lc = base.I32_rotl(lb^kV, H)
	dA = lc + kW
	dB = base.I32_rotl(dA^k3, I)
	dC = dB + lb
	ld = base.I32_rotl(dC^lc, J)
	le = base.I32_rotl(kK^kN, I)
	lf = le + kL
	lg = base.I32_rotl(lf^kM, J)
	lh = k1 + lg
	li = base.I32_rotl(k9^lh, G)
	lj = kU + li
	lk = base.I32_rotl(lj^lg, H)
	dD = lk + lh
	dE = base.I32_rotl(dD^li, I)
	dF = dE + lj
	ll = base.I32_rotl(dF^lk, J)
	lm = kZ + k2
	ln = base.I32_rotl(lm^k0, J)
	lo = k8 + ln
	lp = base.I32_rotl(kT^lo, G)
	lq = lf + lp
	lr = base.I32_rotl(lq^ln, H)
	dG = lr + lo
	dH = base.I32_rotl(dG^lp, I)
	dI = dH + lq
	ls = base.I32_rotl(dI^lr, J)
	lt = base.I32_rotl(k7^la, J)
	lu = lt + kS
	lv = base.I32_rotl(le^lu, G)
	lw = lm + lv
	lx = base.I32_rotl(lw^lt, H)
	dJ = lx + lu
	dK = base.I32_rotl(dJ^lv, I)
	dL = dK + lw
	ly = base.I32_rotl(dL^lx, J)
	lz = 2
	lA = kI - lz
	if uint32(lz) < uint32(lA) {
		dw = ld
		dx = ly
		dy = ls
		dz = ll
		kw = dH
		kx = dF
		ky = dE
		kz = dJ
		kA = dG
		kB = dD
		kC = dL
		kD = dK
		kE = dI
		kF = dC
		kG = dB
		kH = dA
		kI = lA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = dK + kl
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = dB + km
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = dE + kn
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = dH + bq
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = dI + ko
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = dL + kp
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = dC + kq
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = dF + kr
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ll + ks
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ls + kt
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ly + ku
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ld + kv
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dA + 1797285236
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dD + 2036477234
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dG + 857760878
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ + 1634760805
	lB = 64
	if uint32(lB) <= uint32(as) {
		goto y
	}
	T = as
z:
	lC = 0
	if as != 1 {
		goto A
	}
	br = lC
B:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(br+l))))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(bp+br))))
	ot = or ^ os
	*(*uint8)(unsafe.Add(a, uint32(bo+br))) = uint8(ot)
C:
	lG = as - T
	if lG != 0 {
		bo = bo + T
		bp = bp + T
		as = lG
		bq = bq + 1
		goto w
	}
	lH = 0
	ou = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(o)+28))
	mS = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = mS
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ox
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mS
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lH
	oy = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oy & 268435455
	oz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dO = 268435452
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oz & dO
	oA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oA & dO
	oB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = lH
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = oB & dO
	mT = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = mT
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = mT
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	lI = oC | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(lI)
	if d == -1 {
		aw = lI
		goto f
	}
	bs = l0 + 644
	au = 13
	bt = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bt != 0 {
		goto D
	}
	bu = bs
	bv = au
E:
	bw = bv & 15
	if 16 <= uint32(bv) {
		goto F
	}
	lM = bu
G:
	if bw != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	lN = oD | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(lN)
	aw = lN
f:
	if l3 == 0 {
		goto I
	}
	if l1 == 0 {
		goto J
	}
	if aw&1 != 0 {
		goto K
	}
L:
	lZ = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = lZ
	if d != lZ {
		goto M
	}
	g = l4
N:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if oJ&2 != 0 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bK != 0 {
		goto P
	}
	bL = l3
	bM = g
Q:
	bN = bM & 15
	if 16 <= uint32(bM) {
		goto R
	}
	mc = bL
S:
	if bN != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
h:
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+4))
	m.StepsLeft = b - 1
	oQ = m.T0[oP].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0+128, l1, l3, g)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
U:
	ps = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = ps + base.I64_extend_i32_u(g)
	if l4 == g {
		dY = l4
		goto e
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	bO = l1 + g
	dP = oS
	bP = g
	md = 0
	dQ = g + l3
V:
	if dP&1 != 0 {
		goto W
	}
X:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	mk = oW & 15
	if mk != 0 {
		goto Y
	}
Z:
	b0 = l0 + 664
	aD = 16
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if b1 != 0 {
		goto aa
	}
	b2 = b0
	b3 = aD
ab:
	b4 = b3 & 15
	if 16 <= uint32(b3) {
		goto ac
	}
	ms = b2
ad:
	if b4 != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
i:
	aF = l0 + 628
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if oX&2 != 0 {
		goto af
	}
	mt = f
ag:
	m.StepsLeft = b - 1
	Fn9372(m, c, mt)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	o0 = oZ & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(o0)
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	mu = o1 & 2
	mv = 0
	if md|base.B2i32(dQ == mv) == mv {
		goto ah
	}
	if mu != 0 {
		Y = l4
		Z = 1
		goto b
	}
	X = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	if b8 == X {
		goto ai
	}
	mD = b8 & 3
	if 4 <= uint32(b8) {
		goto aj
	}
	dT = X
	mI = X
ak:
	dU = f + dT
	dV = aF + dT
	mJ = mI
	mK = mD
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	mL = pi ^ pj | mJ
	dW = 1
	mM = mK - dW
	if mM != 0 {
		dU = dU + dW
		dV = dV + dW
		mJ = mL
		mK = mM
		goto al
	}
	mN = mL
am:
	dX = mN & 255
an:
	if dX != 0 {
		goto ao
	}
	mO = l4
ap:
	Y = mO
	Z = base.B2i32(dX == 0)
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	aa = Z
c:
	m.G0 = f + 160
	m.StepsLeft = b
	return aa
v:
	ab = 0
	if l4 != d+16 {
		aa = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 0
	e = l0 + 256
	n = l0 + 288
	N = f - -64
	if uint32(d) <= 64 {
		goto aq
	}
	nr = m.G0
	i = nr + -64
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	ns = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = f
	aN = 10847792
	ag = 64
	aO = ns
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = fT
	cA = fS
	cB = fR
	cC = fQ
	fU = aO
	fV = fP
	fW = fL
	fX = 1634760805
	fY = 857760878
	fZ = 2036477234
	f0 = fN
	f1 = fJ
	f2 = fM
	f3 = fO
	f4 = fK
	f5 = 1797285236
	f6 = 22
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = cC + f5
	t = 16
	f8 = base.I32_rotl(f1^f7, t)
	f9 = f2 + f8
	u = 12
	ga = base.I32_rotl(cC^f9, u)
	gb = ga + f7
	gc = cz + fX
	gd = base.I32_rotl(fU^gc, t)
	ge = fV + gd
	gf = base.I32_rotl(cz^ge, u)
	gg = gf + gc
	v = 8
	gh = base.I32_rotl(gg^gd, v)
	gi = gh + ge
	w = 7
	gj = base.I32_rotl(gi^gf, w)
	gk = gb + gj
	gl = cB + fZ
	gm = base.I32_rotl(f4^gl, t)
	gn = f0 + gm
	gp = base.I32_rotl(cB^gn, u)
	gq = gp + gl
	gr = base.I32_rotl(gq^gm, v)
	gs = base.I32_rotl(gk^gr, t)
	gt = cA + fY
	gu = base.I32_rotl(fW^gt, t)
	gv = f3 + gu
	gw = base.I32_rotl(cA^gv, u)
	gx = gw + gt
	gy = base.I32_rotl(gx^gu, v)
	gz = gy + gv
	gA = gs + gz
	gB = base.I32_rotl(gA^gj, u)
	cD = gB + gk
	cE = base.I32_rotl(cD^gs, v)
	cF = cE + gA
	gC = base.I32_rotl(cF^gB, w)
	gD = base.I32_rotl(f8^gb, v)
	gE = gD + f9
	gF = base.I32_rotl(gE^ga, w)
	gG = gq + gF
	gH = base.I32_rotl(gy^gG, t)
	gI = gi + gH
	gJ = base.I32_rotl(gI^gF, u)
	cG = gJ + gG
	cH = base.I32_rotl(cG^gH, v)
	cI = cH + gI
	gK = base.I32_rotl(cI^gJ, w)
	gL = gn + gr
	gM = base.I32_rotl(gL^gp, w)
	gN = gx + gM
	gO = base.I32_rotl(gh^gN, t)
	gP = gE + gO
	gQ = base.I32_rotl(gP^gM, u)
	cJ = gQ + gN
	cK = base.I32_rotl(cJ^gO, v)
	cL = cK + gP
	gR = base.I32_rotl(cL^gQ, w)
	gS = base.I32_rotl(gw^gz, w)
	gT = gS + gg
	gU = base.I32_rotl(gD^gT, t)
	gV = gL + gU
	gW = base.I32_rotl(gV^gS, u)
	cM = gW + gT
	cN = base.I32_rotl(cM^gU, v)
	cO = cN + gV
	gX = base.I32_rotl(cO^gW, w)
	gY = 2
	gZ = f6 - gY
	if uint32(gY) < uint32(gZ) {
		cz = gC
		cA = gX
		cB = gR
		cC = gK
		fU = cK
		fV = cI
		fW = cH
		fX = cM
		fY = cJ
		fZ = cG
		f0 = cO
		f1 = cN
		f2 = cL
		f3 = cF
		f4 = cE
		f5 = cD
		f6 = gZ
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = cN + fJ
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = cE + fK
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = cH + fL
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = cK + aO
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = cL + fM
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = cO + fN
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = cF + fO
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cI + fP
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = gK + fQ
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = gR + fR
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = gX + fS
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gC + fT
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cD + 1797285236
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cG + 2036477234
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cJ + 857760878
	*(*int32)(unsafe.Add(a, uint32(i))) = cM + 1634760805
	g0 = 64
	if uint32(g0) <= uint32(ag) {
		goto at
	}
	P = ag
au:
	g1 = 0
	if ag != 1 {
		goto av
	}
	aP = g1
aw:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(aP+i))))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(aN+aP))))
	nB = nz ^ nA
	*(*uint8)(unsafe.Add(a, uint32(aM+aP))) = uint8(nB)
ax:
	g5 = ag - P
	if g5 != 0 {
		aM = aM + P
		aN = aN + P
		ag = g5
		aO = aO + 1
		goto ar
	}
	g6 = 0
	nC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mR = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = mR
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = nF
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mR
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g6
	nG = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nG & 268435455
	nH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = 268435452
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nH & cR
	nI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = nI & cR
	nJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = g6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = nJ & cR
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	aQ = l0 + 644
	ai = 16
	aR = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aR != 0 {
		goto ay
	}
	aS = aQ
	aT = ai
az:
	aU = aT & 15
	if 16 <= uint32(aT) {
		goto aA
	}
	ha = aS
aB:
	if aU != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if nK&2 != 0 {
		goto aD
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if a3 != 0 {
		goto aE
	}
	a4 = l3
	a5 = d
aF:
	a6 = a5 & 15
	if 16 <= uint32(a5) {
		goto aG
	}
	iF = a4
aH:
	if a6 != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
k:
	if d != 0 {
		goto aJ
	}
l:
	bb = 10847792
	S = (0 - d) & 15
	bc = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bc != 0 {
		goto aK
	}
	bd = bb
	be = S
aL:
	bf = be & 15
	if 16 <= uint32(be) {
		goto aM
	}
	j5 = bd
aN:
	if bf != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
m:
	K = 16
	L = N
	ds = N
	j6 = 64
aP:
	pm = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l0)+664))
	*(*int64)(unsafe.Add(a, uint32(ds))) = pn
	bg = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bg != 0 {
		goto aQ
	}
	bh = L
	bi = K
aR:
	bj = bi & 15
	if 16 <= uint32(bi) {
		goto aS
	}
	ka = bh
aT:
	if bj != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
n:
	m.StepsLeft = b - 1
	Fn6408(m, f, j6)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	dt = l0 + 628
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if n8&2 != 0 {
		goto aV
	}
	kb = L
aW:
	m.StepsLeft = b - 1
	Fn9372(m, c, kb)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = -1
	du = l1 + d
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if oa&2 != 0 {
		goto aX
	}
	kc = 0
	bk = kc
	kd = kc
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = L + bk
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = l3 + d + bk
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ke = 1
	od = int32(*(*uint8)(unsafe.Add(a, uint32(bl+ke))))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(bm+ke))))
	kf = 2
	of = int32(*(*uint8)(unsafe.Add(a, uint32(bl+kf))))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(bm+kf))))
	kg = 3
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(bl+kg))))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(bm+kg))))
	kh = kd | (ob ^ oc) | (od ^ oe) | (of ^ og) | (oh ^ oi)
	ki = bk + 4
	if 16 != ki {
		bk = ki
		kd = kh
		goto aY
	}
	if kh&255 != 0 {
		goto aZ
	}
	kk = l4 - 16
a0:
	*(*int32)(unsafe.Add(a, uint32(l2))) = kk
	aa = 1
	goto c
aq:
	mV = m.G0
	h = mV + -64
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	mW = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = f
	aH = 10847792
	ac = 128
	aI = mW
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = eb
	cd = ea
	ce = d9
	cf = d8
	ec = aI
	ed = d7
	ee = d3
	ef = 1634760805
	eg = 857760878
	eh = 2036477234
	ei = d5
	ej = d1
	ek = d4
	el = d6
	em = d2
	en = 1797285236
	eo = 22
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = cf + en
	p = 16
	eq = base.I32_rotl(ej^ep, p)
	er = ek + eq
	q = 12
	es = base.I32_rotl(cf^er, q)
	et = es + ep
	eu = cc + ef
	ev = base.I32_rotl(ec^eu, p)
	ew = ed + ev
	ex = base.I32_rotl(cc^ew, q)
	ey = ex + eu
	r = 8
	ez = base.I32_rotl(ey^ev, r)
	eA = ez + ew
	s = 7
	eB = base.I32_rotl(eA^ex, s)
	eC = et + eB
	eD = ce + eh
	eE = base.I32_rotl(em^eD, p)
	eF = ei + eE
	eG = base.I32_rotl(ce^eF, q)
	eH = eG + eD
	eI = base.I32_rotl(eH^eE, r)
	eJ = base.I32_rotl(eC^eI, p)
	eK = cd + eg
	eL = base.I32_rotl(ee^eK, p)
	eM = el + eL
	eN = base.I32_rotl(cd^eM, q)
	eO = eN + eK
	eP = base.I32_rotl(eO^eL, r)
	eQ = eP + eM
	eR = eJ + eQ
	eS = base.I32_rotl(eR^eB, q)
	cg = eS + eC
	ch = base.I32_rotl(cg^eJ, r)
	ci = ch + eR
	eT = base.I32_rotl(ci^eS, s)
	eU = base.I32_rotl(eq^et, r)
	eV = eU + er
	eW = base.I32_rotl(eV^es, s)
	eX = eH + eW
	eY = base.I32_rotl(eP^eX, p)
	eZ = eA + eY
	e0 = base.I32_rotl(eZ^eW, q)
	cj = e0 + eX
	ck = base.I32_rotl(cj^eY, r)
	cl = ck + eZ
	e1 = base.I32_rotl(cl^e0, s)
	e2 = eF + eI
	e3 = base.I32_rotl(e2^eG, s)
	e4 = eO + e3
	e5 = base.I32_rotl(ez^e4, p)
	e6 = eV + e5
	e7 = base.I32_rotl(e6^e3, q)
	cm = e7 + e4
	cn = base.I32_rotl(cm^e5, r)
	co = cn + e6
	e8 = base.I32_rotl(co^e7, s)
	e9 = base.I32_rotl(eN^eQ, s)
	fa = e9 + ey
	fb = base.I32_rotl(eU^fa, p)
	fc = e2 + fb
	fd = base.I32_rotl(fc^e9, q)
	cp = fd + fa
	cq = base.I32_rotl(cp^fb, r)
	cr = cq + fc
	fe = base.I32_rotl(cr^fd, s)
	ff = 2
	fg = eo - ff
	if uint32(ff) < uint32(fg) {
		cc = eT
		cd = fe
		ce = e8
		cf = e1
		ec = cn
		ed = cl
		ee = ck
		ef = cp
		eg = cm
		eh = cj
		ei = cr
		ej = cq
		ek = co
		el = ci
		em = ch
		en = cg
		eo = fg
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = cq + d1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ch + d2
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ck + d3
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = cn + aI
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = co + d4
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cr + d5
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ci + d6
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cl + d7
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = e1 + d8
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e8 + d9
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = fe + ea
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = eT + eb
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cg + 1797285236
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cj + 2036477234
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cm + 857760878
	*(*int32)(unsafe.Add(a, uint32(h))) = cp + 1634760805
	fh = 64
	if uint32(fh) <= uint32(ac) {
		goto a3
	}
	O = ac
a4:
	fi = 0
	if ac != 1 {
		goto a5
	}
	aJ = fi
a6:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+h))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+aJ))))
	m5 = m3 ^ m4
	*(*uint8)(unsafe.Add(a, uint32(aG+aJ))) = uint8(m5)
a7:
	fm = ac - O
	if fm != 0 {
		aG = aG + O
		aH = aH + O
		ac = fm
		aI = aI + 1
		goto a1
	}
	fn = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	mQ = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = mQ
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = m9
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = mQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fn
	na = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = na & 268435455
	nb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = 268435452
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nb & cu
	nc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = nc & cu
	nd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = nd & cu
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = base.I64_extend_i32_u(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = 13
	cv = f + 48
	pk = *(*int64)(unsafe.Add(a, uint32(l0)+644))
	*(*int64)(unsafe.Add(a, uint32(cv))) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l0)+652))
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = pl
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ne&2 != 0 {
		goto a8
	}
	if d == 0 {
		goto d
	}
	if d != 1 {
		goto a9
	}
	aL = ab
ba:
	fG = aL + N
	np = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aL))))
	*(*uint8)(unsafe.Add(a, uint32(fG))) = uint8(fH)
	nq = fH ^ np
	*(*uint8)(unsafe.Add(a, uint32(l1+aL))) = uint8(nq)
d:
	cy = (0 - d) & 15
	if cy != 0 {
		goto bb
	}
bc:
	fI = cy + d
	K = fI + 32
	L = cv
	ds = fI + N
	j6 = 128
	goto aP
a3:
	O = fh
	goto a4
a5:
	ad = fi
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = aG + ad
	fk = ad + h
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	fl = aH + ad
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	mZ = mX ^ mY
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(mZ)
	cs = 1
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(fk+cs))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(fl+cs))))
	m2 = m0 ^ m1
	*(*uint8)(unsafe.Add(a, uint32(fj+cs))) = uint8(m2)
	ct = ad + 2
	if O&126 != ct {
		ad = ct
		goto bd
	}
	if O&1 == 0 {
		goto a7
	}
	aJ = ct
	goto a6
a8:
	if d == 0 {
		goto d
	}
	if d != 1 {
		goto be
	}
	aK = ab
bf:
	fw = aK + N
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aK))))
	fx = nj ^ nk
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(fx)
	*(*uint8)(unsafe.Add(a, uint32(l1+aK))) = uint8(fx)
	goto d
be:
	ae = ab
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = l1 + ae
	fp = ae + f
	fq = fp - -64
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	fr = l3 + ae
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	fs = nf ^ ng
	*(*uint8)(unsafe.Add(a, uint32(fo))) = uint8(fs)
	*(*uint8)(unsafe.Add(a, uint32(fq))) = uint8(fs)
	ft = 1
	fu = fp + 65
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(fr+ft))))
	fv = nh ^ ni
	*(*uint8)(unsafe.Add(a, uint32(fo+ft))) = uint8(fv)
	*(*uint8)(unsafe.Add(a, uint32(fu))) = uint8(fv)
	cw = ae + 2
	if d&126 != cw {
		ae = cw
		goto bg
	}
	if d&1 == 0 {
		goto d
	}
	aK = cw
	goto bf
a9:
	af = ab
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = l1 + af
	fz = l3 + af
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	fB = af + f
	fC = fB - -64
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	nm = fA ^ nl
	*(*uint8)(unsafe.Add(a, uint32(fy))) = uint8(nm)
	*(*uint8)(unsafe.Add(a, uint32(fC))) = uint8(fA)
	fD = fB + 65
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	fE = 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fz+fE))))
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(fF)
	no = fF ^ nn
	*(*uint8)(unsafe.Add(a, uint32(fy+fE))) = uint8(no)
	cx = af + 2
	if d&126 != cx {
		af = cx
		goto bh
	}
	if d&1 == 0 {
		goto d
	}
	aL = cx
	goto ba
bb:
	base.MemoryFill(m, d+N, int32(0), cy)
	goto bc
at:
	P = g0
	goto au
av:
	ah = g1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = aM + ah
	g3 = ah + i
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	g4 = aN + ah
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	nv = nt ^ nu
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(nv)
	cP = 1
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(g3+cP))))
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(g4+cP))))
	ny = nw ^ nx
	*(*uint8)(unsafe.Add(a, uint32(g2+cP))) = uint8(ny)
	cQ = ah + 2
	if P&126 != cQ {
		ah = cQ
		goto bi
	}
	if P&1 == 0 {
		goto ax
	}
	aP = cQ
	goto aw
aC:
	if aU != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aU
	goto j
bl:
	base.MemoryCopy(m, g8, aQ, ai)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ai + aR
	goto j
ay:
	g7 = l0 + 584
	g8 = g7 + aR
	aj = 16 - aR
	if uint32(ai) < uint32(aj) {
		goto bl
	}
	if aj != 0 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	Fn9371(m, c, g7, 16, 1)
	a = m.M
	b = m.StepsLeft
	aS = aQ + aj
	aT = ai - aj
	goto az
bm:
	base.MemoryCopy(m, g8, aQ, aj)
	goto bn
aA:
	g9 = aT & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, aS, g9, 1)
	a = m.M
	b = m.StepsLeft
	ha = aS + g9
	goto aB
bj:
	base.MemoryCopy(m, l0+584, ha, aU)
	goto bk
aD:
	if d != 0 {
		goto bo
	}
bp:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if aZ != 0 {
		goto bq
	}
	a0 = l1
	a1 = d
br:
	a2 = a1 & 15
	if 16 <= uint32(a1) {
		goto bs
	}
	iB = a0
bt:
	if a2 != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
o:
	goto l
bo:
	nL = m.G0
	j = nL + -64
	hb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	he = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(e)))
	nM = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = l1
	aW = l3
	ak = d
	aX = nM
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = hl
	cT = hk
	cU = hj
	cV = hi
	hm = aX
	hn = hh
	ho = hd
	hp = 1634760805
	hq = 857760878
	hr = 2036477234
	hs = hf
	ht = hb
	hu = he
	hv = hg
	hw = hc
	hx = 1797285236
	hy = 22
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = cV + hx
	x = 16
	hA = base.I32_rotl(ht^hz, x)
	hB = hu + hA
	y = 12
	hC = base.I32_rotl(cV^hB, y)
	hD = hC + hz
	hE = cS + hp
	hF = base.I32_rotl(hm^hE, x)
	hG = hn + hF
	hH = base.I32_rotl(cS^hG, y)
	hI = hH + hE
	z = 8
	hJ = base.I32_rotl(hI^hF, z)
	hK = hJ + hG
	A = 7
	hL = base.I32_rotl(hK^hH, A)
	hM = hD + hL
	hN = cU + hr
	hO = base.I32_rotl(hw^hN, x)
	hP = hs + hO
	hQ = base.I32_rotl(cU^hP, y)
	hR = hQ + hN
	hS = base.I32_rotl(hR^hO, z)
	hT = base.I32_rotl(hM^hS, x)
	hU = cT + hq
	hV = base.I32_rotl(ho^hU, x)
	hW = hv + hV
	hX = base.I32_rotl(cT^hW, y)
	hY = hX + hU
	hZ = base.I32_rotl(hY^hV, z)
	h0 = hZ + hW
	h1 = hT + h0
	h2 = base.I32_rotl(h1^hL, y)
	cW = h2 + hM
	cX = base.I32_rotl(cW^hT, z)
	cY = cX + h1
	h3 = base.I32_rotl(cY^h2, A)
	h4 = base.I32_rotl(hA^hD, z)
	h5 = h4 + hB
	h6 = base.I32_rotl(h5^hC, A)
	h7 = hR + h6
	h8 = base.I32_rotl(hZ^h7, x)
	h9 = hK + h8
	ia = base.I32_rotl(h9^h6, y)
	cZ = ia + h7
	c0 = base.I32_rotl(cZ^h8, z)
	c1 = c0 + h9
	ib = base.I32_rotl(c1^ia, A)
	ic = hP + hS
	id = base.I32_rotl(ic^hQ, A)
	ie = hY + id
	ig = base.I32_rotl(hJ^ie, x)
	ih = h5 + ig
	ii = base.I32_rotl(ih^id, y)
	c2 = ii + ie
	c3 = base.I32_rotl(c2^ig, z)
	c4 = c3 + ih
	ij = base.I32_rotl(c4^ii, A)
	ik = base.I32_rotl(hX^h0, A)
	il = ik + hI
	im = base.I32_rotl(h4^il, x)
	in = ic + im
	io = base.I32_rotl(in^ik, y)
	c5 = io + il
	c6 = base.I32_rotl(c5^im, z)
	c7 = c6 + in
	ip = base.I32_rotl(c7^io, A)
	iq = 2
	ir = hy - iq
	if uint32(iq) < uint32(ir) {
		cS = h3
		cT = ip
		cU = ij
		cV = ib
		hm = c3
		hn = c1
		ho = c0
		hp = c5
		hq = c2
		hr = cZ
		hs = c7
		ht = c6
		hu = c4
		hv = cY
		hw = cX
		hx = cW
		hy = ir
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = c6 + hb
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = cX + hc
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = c0 + hd
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = c3 + aX
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = c4 + he
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = c7 + hf
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = cY + hg
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = c1 + hh
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ib + hi
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ij + hj
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ip + hk
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h3 + hl
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cW + 1797285236
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cZ + 2036477234
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c2 + 857760878
	*(*int32)(unsafe.Add(a, uint32(j))) = c5 + 1634760805
	is = 64
	if uint32(is) <= uint32(ak) {
		goto bx
	}
	Q = ak
by:
	it = 0
	if ak != 1 {
		goto bz
	}
	aY = it
bA:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(aY+j))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(aW+aY))))
	nV = nT ^ nU
	*(*uint8)(unsafe.Add(a, uint32(aV+aY))) = uint8(nV)
bB:
	ix = ak - Q
	if ix != 0 {
		aV = aV + Q
		aW = aW + Q
		ak = ix
		aX = aX + 1
		goto bv
	}
	goto bp
bx:
	Q = is
	goto by
bz:
	al = it
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = aV + al
	iv = al + j
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(iv))))
	iw = aW + al
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	nP = nN ^ nO
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(nP)
	c8 = 1
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(iv+c8))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(iw+c8))))
	nS = nQ ^ nR
	*(*uint8)(unsafe.Add(a, uint32(iu+c8))) = uint8(nS)
	c9 = al + 2
	if Q&126 != c9 {
		al = c9
		goto bC
	}
	if Q&1 == 0 {
		goto bB
	}
	aY = c9
	goto bA
bu:
	if a2 != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = a2
	goto o
bF:
	if d != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = d + aZ
	goto o
bq:
	iy = l0 + 584
	iz = iy + aZ
	am = 16 - aZ
	if uint32(d) < uint32(am) {
		goto bF
	}
	if am != 0 {
		goto bI
	}
bJ:
	m.StepsLeft = b - 1
	Fn9371(m, c, iy, 16, 1)
	a = m.M
	b = m.StepsLeft
	a0 = l1 + am
	a1 = d - am
	goto br
bI:
	base.MemoryCopy(m, iz, l1, am)
	goto bJ
bs:
	iA = a1 & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, a0, iA, 1)
	a = m.M
	b = m.StepsLeft
	iB = a0 + iA
	goto bt
bG:
	base.MemoryCopy(m, iz, l1, d)
	goto bH
bD:
	base.MemoryCopy(m, l0+584, iB, a2)
	goto bE
aI:
	if a6 != 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = a6
	goto k
bM:
	if d != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = d + a3
	goto k
aE:
	iC = l0 + 584
	iD = iC + a3
	an = 16 - a3
	if uint32(d) < uint32(an) {
		goto bM
	}
	if an != 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b - 1
	Fn9371(m, c, iC, 16, 1)
	a = m.M
	b = m.StepsLeft
	a4 = l3 + an
	a5 = d - an
	goto aF
bP:
	base.MemoryCopy(m, iD, l3, an)
	goto bQ
aG:
	iE = a5 & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, a4, iE, 1)
	a = m.M
	b = m.StepsLeft
	iF = a4 + iE
	goto aH
bN:
	base.MemoryCopy(m, iD, l3, d)
	goto bO
bK:
	base.MemoryCopy(m, l0+584, iF, a6)
	goto bL
aJ:
	nW = m.G0
	k = nW + -64
	iG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	iM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(e)))
	nX = *(*int32)(unsafe.Add(a, uint32(n)))
	a7 = l1
	a8 = l3
	ao = d
	a9 = nX
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = iQ
	db = iP
	dc = iO
	dd = iN
	iR = a9
	iS = iM
	iT = iI
	iU = 1634760805
	iV = 857760878
	iW = 2036477234
	iX = iK
	iY = iG
	iZ = iJ
	i0 = iL
	i1 = iH
	i2 = 1797285236
	i3 = 22
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = dd + i2
	B = 16
	i5 = base.I32_rotl(iY^i4, B)
	i6 = iZ + i5
	C = 12
	i7 = base.I32_rotl(dd^i6, C)
	i8 = i7 + i4
	i9 = da + iU
	ja = base.I32_rotl(iR^i9, B)
	jb = iS + ja
	jc = base.I32_rotl(da^jb, C)
	jd = jc + i9
	D = 8
	je = base.I32_rotl(jd^ja, D)
	jf = je + jb
	E = 7
	jg = base.I32_rotl(jf^jc, E)
	jh = i8 + jg
	ji = dc + iW
	jj = base.I32_rotl(i1^ji, B)
	jk = iX + jj
	jl = base.I32_rotl(dc^jk, C)
	jm = jl + ji
	jn = base.I32_rotl(jm^jj, D)
	jo = base.I32_rotl(jh^jn, B)
	jp = db + iV
	jq = base.I32_rotl(iT^jp, B)
	jr = i0 + jq
	js = base.I32_rotl(db^jr, C)
	jt = js + jp
	ju = base.I32_rotl(jt^jq, D)
	jv = ju + jr
	jw = jo + jv
	jx = base.I32_rotl(jw^jg, C)
	de = jx + jh
	df = base.I32_rotl(de^jo, D)
	dg = df + jw
	jy = base.I32_rotl(dg^jx, E)
	jz = base.I32_rotl(i5^i8, D)
	jA = jz + i6
	jB = base.I32_rotl(jA^i7, E)
	jC = jm + jB
	jD = base.I32_rotl(ju^jC, B)
	jE = jf + jD
	jF = base.I32_rotl(jE^jB, C)
	dh = jF + jC
	di = base.I32_rotl(dh^jD, D)
	dj = di + jE
	jG = base.I32_rotl(dj^jF, E)
	jH = jk + jn
	jI = base.I32_rotl(jH^jl, E)
	jJ = jt + jI
	jK = base.I32_rotl(je^jJ, B)
	jL = jA + jK
	jM = base.I32_rotl(jL^jI, C)
	dk = jM + jJ
	dl = base.I32_rotl(dk^jK, D)
	dm = dl + jL
	jN = base.I32_rotl(dm^jM, E)
	jO = base.I32_rotl(js^jv, E)
	jP = jO + jd
	jQ = base.I32_rotl(jz^jP, B)
	jR = jH + jQ
	jS = base.I32_rotl(jR^jO, C)
	dn = jS + jP
	do = base.I32_rotl(dn^jQ, D)
	dp = do + jR
	jT = base.I32_rotl(dp^jS, E)
	jU = 2
	jV = i3 - jU
	if uint32(jU) < uint32(jV) {
		da = jy
		db = jT
		dc = jN
		dd = jG
		iR = dl
		iS = dj
		iT = di
		iU = dn
		iV = dk
		iW = dh
		iX = dp
		iY = do
		iZ = dm
		i0 = dg
		i1 = df
		i2 = de
		i3 = jV
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = do + iG
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = df + iH
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = di + iI
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = dl + a9
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = dm + iJ
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = dp + iK
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dg + iL
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = dj + iM
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = jG + iN
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = jN + iO
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = jT + iP
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = jy + iQ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = de + 1797285236
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dh + 2036477234
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dk + 857760878
	*(*int32)(unsafe.Add(a, uint32(k))) = dn + 1634760805
	jW = 64
	if uint32(jW) <= uint32(ao) {
		goto bT
	}
	R = ao
bU:
	jX = 0
	if ao != 1 {
		goto bV
	}
	ba = jX
bW:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba+k))))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+ba))))
	n6 = n4 ^ n5
	*(*uint8)(unsafe.Add(a, uint32(a7+ba))) = uint8(n6)
bX:
	j1 = ao - R
	if j1 != 0 {
		a7 = a7 + R
		a8 = a8 + R
		ao = j1
		a9 = a9 + 1
		goto bR
	}
	goto l
bT:
	R = jW
	goto bU
bV:
	ap = jX
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = a7 + ap
	jZ = ap + k
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	j0 = a8 + ap
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	n0 = nY ^ nZ
	*(*uint8)(unsafe.Add(a, uint32(jY))) = uint8(n0)
	dq = 1
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ+dq))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(j0+dq))))
	n3 = n1 ^ n2
	*(*uint8)(unsafe.Add(a, uint32(jY+dq))) = uint8(n3)
	dr = ap + 2
	if R&126 != dr {
		ap = dr
		goto bY
	}
	if R&1 == 0 {
		goto bX
	}
	ba = dr
	goto bW
aO:
	if bf != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bf
	goto m
b1:
	if S != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = S + bc
	goto m
aK:
	j2 = l0 + 584
	j3 = j2 + bc
	aq = 16 - bc
	if uint32(S) < uint32(aq) {
		goto b1
	}
	if aq != 0 {
		goto b4
	}
b5:
	m.StepsLeft = b - 1
	Fn9371(m, c, j2, 16, 1)
	a = m.M
	b = m.StepsLeft
	bd = bb + aq
	be = S - aq
	goto aL
b4:
	base.MemoryCopy(m, j3, bb, aq)
	goto b5
aM:
	j4 = be & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, bd, j4, 1)
	a = m.M
	b = m.StepsLeft
	j5 = bd + j4
	goto aN
b2:
	base.MemoryCopy(m, j3, bb, S)
	goto b3
bZ:
	base.MemoryCopy(m, l0+584, j5, bf)
	goto b0
aU:
	if bj != 0 {
		goto b6
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bj
	goto n
b8:
	if K != 0 {
		goto b9
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = K + bg
	goto n
aQ:
	j7 = l0 + 584
	j8 = j7 + bg
	ar = 16 - bg
	if uint32(K) < uint32(ar) {
		goto b8
	}
	if ar != 0 {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	Fn9371(m, c, j7, 16, 1)
	a = m.M
	b = m.StepsLeft
	bh = L + ar
	bi = K - ar
	goto aR
cb:
	base.MemoryCopy(m, j8, L, ar)
	goto cc
aS:
	j9 = bi & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, bh, j9, 1)
	a = m.M
	b = m.StepsLeft
	ka = bh + j9
	goto aT
b9:
	base.MemoryCopy(m, j8, L, K)
	goto ca
b6:
	base.MemoryCopy(m, l0+584, ka, bj)
	goto b7
a:
	m.StepsLeft = b
	return 0
aV:
	kb = dt
	goto aW
aX:
	po = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(du))) = pp
	kk = l4
	goto a0
aZ:
	dv = 0
	if uint32(l4) < 17 {
		aa = dv
		goto c
	}
	kj = l4 - 16
	if kj == 0 {
		aa = dv
		goto c
	}
	base.MemoryFill(m, du-l4+16, int32(0), kj)
	aa = dv
	goto c
y:
	T = lB
	goto z
A:
	at = lC
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lD = bo + at
	lE = at + l
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	lF = bp + at
	om = int32(*(*uint8)(unsafe.Add(a, uint32(lF))))
	on = ol ^ om
	*(*uint8)(unsafe.Add(a, uint32(lD))) = uint8(on)
	dM = 1
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(lE+dM))))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(lF+dM))))
	oq = oo ^ op
	*(*uint8)(unsafe.Add(a, uint32(lD+dM))) = uint8(oq)
	dN = at + 2
	if T&126 != dN {
		at = dN
		goto cd
	}
	if T&1 == 0 {
		goto C
	}
	br = dN
	goto B
H:
	if bw != 0 {
		goto ce
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bw
	goto g
cg:
	base.MemoryCopy(m, lK, bs, au)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = au + bt
	goto g
D:
	lJ = l0 + 584
	lK = lJ + bt
	av = 16 - bt
	if uint32(au) < uint32(av) {
		goto cg
	}
	if av != 0 {
		goto ch
	}
ci:
	m.StepsLeft = b - 1
	Fn9371(m, c, lJ, 16, 1)
	a = m.M
	b = m.StepsLeft
	bu = bs + av
	bv = au - av
	goto E
ch:
	base.MemoryCopy(m, lK, bs, av)
	goto ci
F:
	lL = bv & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, bu, lL, 1)
	a = m.M
	b = m.StepsLeft
	lM = bu + lL
	goto G
ce:
	base.MemoryCopy(m, l0+584, lM, bw)
	goto cf
p:
	mP = 0
	Y = mP
	Z = mP
	goto b
e:
	Y = dY
	Z = 1
	goto b
I:
	bO = l1
	dP = aw
	bP = d
	md = base.B2i32(l4 == d)
	dQ = 0
	goto V
J:
	pq = *(*int64)(unsafe.Add(a, uint32(l0)+672))
	if pq != 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bx != 0 {
		goto cj
	}
	by = l3
	bz = l4
ck:
	bA = bz & 15
	if 16 <= uint32(bz) {
		goto cl
	}
	lR = by
cm:
	if bA != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
q:
	pr = *(*int64)(unsafe.Add(a, uint32(l0)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = pr + base.I64_extend_i32_u(l4)
	lS = 1
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	oF = oE | lS
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oF)
	Y = l4
	Z = lS
	goto b
cn:
	if bA != 0 {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bA
	goto q
cq:
	if l4 != 0 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l4 + bx
	goto q
cj:
	lO = l0 + 584
	lP = lO + bx
	ax = 16 - bx
	if uint32(l4) < uint32(ax) {
		goto cq
	}
	if ax != 0 {
		goto ct
	}
cu:
	m.StepsLeft = b - 1
	Fn9371(m, c, lO, 16, 1)
	a = m.M
	b = m.StepsLeft
	by = l3 + ax
	bz = l4 - ax
	goto ck
ct:
	base.MemoryCopy(m, lP, l3, ax)
	goto cu
cl:
	lQ = bz & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, by, lQ, 1)
	a = m.M
	b = m.StepsLeft
	lR = by + lQ
	goto cm
cr:
	base.MemoryCopy(m, lP, l3, l4)
	goto cs
co:
	base.MemoryCopy(m, l0+584, lR, bA)
	goto cp
K:
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	lT = oG & 15
	if lT != 0 {
		goto cv
	}
	lY = aw
cw:
	oI = lY & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oI)
	goto L
cv:
	bB = 10847792
	U = 16 - lT
	bC = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bC != 0 {
		goto cx
	}
	bD = bB
	bE = U
cy:
	bF = bE & 15
	if 16 <= uint32(bE) {
		goto cz
	}
	lX = bD
cA:
	if bF != 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
r:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	lY = oH
	goto cw
cB:
	if bF != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bF
	goto r
cE:
	if U != 0 {
		goto cF
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = U + bC
	goto r
cx:
	lU = l0 + 584
	lV = lU + bC
	ay = 16 - bC
	if uint32(U) < uint32(ay) {
		goto cE
	}
	if ay != 0 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	Fn9371(m, c, lU, 16, 1)
	a = m.M
	b = m.StepsLeft
	bD = bB + ay
	bE = U - ay
	goto cy
cH:
	base.MemoryCopy(m, lV, bB, ay)
	goto cI
cz:
	lW = bE & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, bD, lW, 1)
	a = m.M
	b = m.StepsLeft
	lX = bD + lW
	goto cA
cF:
	base.MemoryCopy(m, lV, bB, U)
	goto cG
cC:
	base.MemoryCopy(m, l0+584, lX, bF)
	goto cD
M:
	if l4 != d+16 {
		goto p
	}
	g = d
	goto N
O:
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	m.StepsLeft = b - 1
	oM = m.T0[oL].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0+128, l1, l3, g)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bG != 0 {
		goto cJ
	}
	bH = l1
	bI = g
cK:
	bJ = bI & 15
	if 16 <= uint32(bI) {
		goto cL
	}
	l8 = bH
cM:
	if bJ != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
s:
	goto U
cN:
	if bJ != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bJ
	goto s
cQ:
	if g != 0 {
		goto cR
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = g + bG
	goto s
cJ:
	l5 = l0 + 584
	l6 = l5 + bG
	az = 16 - bG
	if uint32(g) < uint32(az) {
		goto cQ
	}
	if az != 0 {
		goto cT
	}
cU:
	m.StepsLeft = b - 1
	Fn9371(m, c, l5, 16, 1)
	a = m.M
	b = m.StepsLeft
	bH = l1 + az
	bI = g - az
	goto cK
cT:
	base.MemoryCopy(m, l6, l1, az)
	goto cU
cL:
	l7 = bI & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, bH, l7, 1)
	a = m.M
	b = m.StepsLeft
	l8 = bH + l7
	goto cM
cR:
	base.MemoryCopy(m, l6, l1, g)
	goto cS
cO:
	base.MemoryCopy(m, l0+584, l8, bJ)
	goto cP
T:
	if bN != 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bN
	goto h
cX:
	if g != 0 {
		goto cY
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = g + bK
	goto h
P:
	l9 = l0 + 584
	ma = l9 + bK
	aA = 16 - bK
	if uint32(g) < uint32(aA) {
		goto cX
	}
	if aA != 0 {
		goto c0
	}
c1:
	m.StepsLeft = b - 1
	Fn9371(m, c, l9, 16, 1)
	a = m.M
	b = m.StepsLeft
	bL = l3 + aA
	bM = g - aA
	goto Q
c0:
	base.MemoryCopy(m, ma, l3, aA)
	goto c1
R:
	mb = bM & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, bL, mb, 1)
	a = m.M
	b = m.StepsLeft
	mc = bL + mb
	goto S
cY:
	base.MemoryCopy(m, ma, l3, g)
	goto cZ
cV:
	base.MemoryCopy(m, l0+584, mc, bN)
	goto cW
W:
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+664))
	me = oT & 15
	if me != 0 {
		goto c2
	}
	mj = dP
c3:
	oV = mj & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(oV)
	goto X
c2:
	bQ = 10847792
	V = 16 - me
	bR = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bR != 0 {
		goto c4
	}
	bS = bQ
	bT = V
c5:
	bU = bT & 15
	if 16 <= uint32(bT) {
		goto c6
	}
	mi = bS
c7:
	if bU != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
t:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	mj = oU
	goto c3
c8:
	if bU != 0 {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bU
	goto t
db:
	if V != 0 {
		goto dc
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = V + bR
	goto t
c4:
	mf = l0 + 584
	mg = mf + bR
	aB = 16 - bR
	if uint32(V) < uint32(aB) {
		goto db
	}
	if aB != 0 {
		goto de
	}
df:
	m.StepsLeft = b - 1
	Fn9371(m, c, mf, 16, 1)
	a = m.M
	b = m.StepsLeft
	bS = bQ + aB
	bT = V - aB
	goto c5
de:
	base.MemoryCopy(m, mg, bQ, aB)
	goto df
c6:
	mh = bT & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, bS, mh, 1)
	a = m.M
	b = m.StepsLeft
	mi = bS + mh
	goto c7
dc:
	base.MemoryCopy(m, mg, bQ, V)
	goto dd
c9:
	base.MemoryCopy(m, l0+584, mi, bU)
	goto da
Y:
	bV = 10847792
	W = 16 - mk
	bW = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bW != 0 {
		goto dg
	}
	bX = bV
	bY = W
dh:
	bZ = bY & 15
	if 16 <= uint32(bY) {
		goto di
	}
	mo = bX
dj:
	if bZ != 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 0
u:
	goto Z
dk:
	if bZ != 0 {
		goto dl
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = bZ
	goto u
dn:
	if W != 0 {
		goto do
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = W + bW
	goto u
dg:
	ml = l0 + 584
	mm = ml + bW
	aC = 16 - bW
	if uint32(W) < uint32(aC) {
		goto dn
	}
	if aC != 0 {
		goto dq
	}
dr:
	m.StepsLeft = b - 1
	Fn9371(m, c, ml, 16, 1)
	a = m.M
	b = m.StepsLeft
	bX = bV + aC
	bY = W - aC
	goto dh
dq:
	base.MemoryCopy(m, mm, bV, aC)
	goto dr
di:
	mn = bY & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, bX, mn, 1)
	a = m.M
	b = m.StepsLeft
	mo = bX + mn
	goto dj
do:
	base.MemoryCopy(m, mm, bV, W)
	goto dp
dl:
	base.MemoryCopy(m, l0+584, mo, bZ)
	goto dm
ae:
	if b4 != 0 {
		goto ds
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = b4
	goto i
du:
	base.MemoryCopy(m, mq, b0, aD)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aD + b1
	goto i
aa:
	mp = l0 + 584
	mq = mp + b1
	aE = 16 - b1
	if uint32(aD) < uint32(aE) {
		goto du
	}
	if aE != 0 {
		goto dv
	}
dw:
	m.StepsLeft = b - 1
	Fn9371(m, c, mp, 16, 1)
	a = m.M
	b = m.StepsLeft
	b2 = b0 + aE
	b3 = aD - aE
	goto ab
dv:
	base.MemoryCopy(m, mq, b0, aE)
	goto dw
ac:
	mr = b3 & -16
	m.StepsLeft = b - 1
	Fn9371(m, c, b2, mr, 1)
	a = m.M
	b = m.StepsLeft
	ms = b2 + mr
	goto ad
ds:
	base.MemoryCopy(m, l0+584, ms, b4)
	goto dt
af:
	mt = aF
	goto ag
dx:
	dY = l4 - 16
	goto e
ah:
	if mu != 0 {
		goto dy
	}
	mw = 0
	b5 = mw
	mx = mw
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = f + b5
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	b7 = dQ + b5
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	my = 1
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+my))))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+my))))
	mz = 2
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+mz))))
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+mz))))
	mA = 3
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+mA))))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+mA))))
	mB = mx | (o2 ^ o3) | (o4 ^ o5) | (o6 ^ o7) | (o8 ^ o9)
	mC = b5 + 4
	if 16 != mC {
		b5 = mC
		mx = mB
		goto dz
	}
	if mB&255 == 0 {
		goto dx
	}
	if bP != 0 {
		goto dA
	}
dB:
	Y = 0
	Z = 0
	goto b
dy:
	pt = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = pu
	dY = l4
	goto e
dA:
	base.MemoryFill(m, bO-bP, int32(0), bP)
	goto dB
ai:
	dX = 0
	goto an
aj:
	b9 = X
	mE = X
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = f + b9
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	cb = aF + b9
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	mF = 1
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(ca+mF))))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(cb+mF))))
	mG = 2
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ca+mG))))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(cb+mG))))
	mH = 3
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(ca+mH))))
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(cb+mH))))
	dR = mE | (pa ^ pb) | (pc ^ pd) | (pe ^ pf) | (pg ^ ph)
	dS = b9 + 4
	if b8&-4 != dS {
		b9 = dS
		mE = dR
		goto dC
	}
	if mD == 0 {
		mN = dR
		goto am
	}
	dT = dS
	mI = dR
	goto ak
ao:
	mO = X
	goto ap
}
func Fn11430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var bJ, b, L, d, G, c, x, y, o, N, h, O, P, Q, R, S int32
	var T, U, V, W, H, z, j, f, X, bK, Y, Z, aa, bL, ab, ac int32
	var ad, bM, ae, af, ag, bN, ah, ai, aj, bO, ak, al, am, an, bP, ao int32
	var ap, aq, ar, bQ, as, at, au, av, bR, aw, ax, ay, k, bS, r, bT int32
	var q, az, bU, aA, aB, bV, aC, aD, bW, aE, aF, aG, aH, bX, aI, aJ int32
	var bY, aK, aL, bZ, aM, aN, aO, b0, aP, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, s, t, aQ, p, aR, i, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, A, I, l, g, a1, cq, a2, a3, a4, cr, a5, a6, a7, cs, a8 int32
	var a9, ba, ct, bb, bc, bd, cu, be, bf, bg, bh, cv, bi, bj, bk, bl int32
	var cw, bm, bn, bo, bp, cx, bq, B, u, cy, br, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, v, w, n, cY, C, cZ, D, bs, c0, bt, bu, c1 int32
	var bv, bw, c2, bx, by, bz, bA, c3, bB, bC, c4, bD, bE, c5, bF, bG int32
	var bH, bI, E, F int32
	var J, K int64
	bJ = m.G0
	b = bJ - 32
	m.G0 = b
	if 4294967232 <= uint32(l2-65) {
		goto F
	}
G:
	m.G0 = b + 32
	m.StepsLeft = e
	return
F:
	L = 8
	d = base.I32_div_s(l2+7, L)
	G = base.I32_div_s(l2, L)
	c = l2 - G<<3
	x = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l6 != 0 {
		goto H
	}
	if uint32(l3) < uint32(d) {
		E = y
		F = x
		goto a
	}
	p = 8 - c
	aR = d - 1
	i = b + G
	aS = i + 2
	aT = i + 3
	aU = i + 4
	aV = i + 5
	aW = i + 6
	aX = i + 7
	aY = l0
	aZ = l1
	a0 = l3
	A = x
	I = y
I:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	m.StepsLeft = e - 1
	Fn9270(m, b+24, l4, 1)
	a = m.M
	e = m.StepsLeft
	l = aY + d
	g = 0
	switch aR {
	case 0:
		bm = l
		bn = g
		bo = g
		goto d
	case 1:
		bi = l
		bj = g
		bk = g
		goto e
	case 2:
		be = l
		bf = g
		bg = g
		goto f
	case 3:
		bb = l
		bc = g
		goto g
	case 4:
		a8 = l
		a9 = g
		goto h
	case 5:
		a5 = l
		a6 = g
		goto i
	case 6:
		a2 = l
		a3 = g
		goto j
	case 7:
		goto J
	default:
		bq = l
		B = g
		u = g
	}
K:
	if l2 == 32 {
		goto L
	}
	if base.B2i32(l2 != 64) == 0 {
		v = u
		w = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if c != 0 {
		goto M
	}
	K = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	v = base.I32_wrap_i64(K)
	w = base.I32_wrap_i64(int64(uint64(K) >> 32))
b:
	n = aZ + d
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	C = cY ^ B
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = cZ ^ u
	switch aR {
	case 0:
		bF = n
		goto k
	case 1:
		bD = n
		goto l
	case 2:
		bB = n
		goto m
	case 3:
		bz = n
		goto n
	case 4:
		bx = n
		goto o
	case 5:
		bv = n
		goto p
	case 6:
		bt = n
		goto q
	case 7:
		goto N
	default:
		bH = n
	}
O:
	bI = a0 - d
	if uint32(d) <= uint32(bI) {
		aY = bq + d
		aZ = bH + d
		a0 = bI
		A = w
		I = v
		goto I
	}
	E = v
	F = w
a:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l5))) = E
	goto G
H:
	if uint32(l3) < uint32(d) {
		E = y
		F = x
		goto a
	}
	o = 8 - c
	N = d - 1
	h = b + G
	O = h + 2
	P = h + 3
	Q = h + 4
	R = h + 5
	S = h + 6
	T = h + 7
	U = l0
	V = l1
	W = l3
	H = y
	z = x
P:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	m.StepsLeft = e - 1
	Fn9270(m, b+24, l4, 1)
	a = m.M
	e = m.StepsLeft
	j = U + d
	f = 0
	switch N {
	case 0:
		as = j
		at = f
		au = f
		goto r
	case 1:
		ao = j
		ap = f
		aq = f
		goto s
	case 2:
		ak = j
		al = f
		am = f
		goto t
	case 3:
		ah = j
		ai = f
		goto u
	case 4:
		ae = j
		af = f
		goto v
	case 5:
		ab = j
		ac = f
		goto w
	case 6:
		Y = j
		Z = f
		goto x
	case 7:
		goto Q
	default:
		aw = j
		ax = f
		ay = f
	}
R:
	k = V + d
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = bS ^ ax
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = bT ^ ay
	switch N {
	case 0:
		aM = k
		goto y
	case 1:
		aK = k
		goto z
	case 2:
		aI = k
		goto A
	case 3:
		aG = k
		goto B
	case 4:
		aE = k
		goto C
	case 5:
		aC = k
		goto D
	case 6:
		aA = k
		goto E
	case 7:
		goto S
	default:
		aO = k
	}
T:
	if l2 == 32 {
		goto U
	}
	if base.B2i32(l2 != 64) == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if c != 0 {
		goto W
	}
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	s = base.I32_wrap_i64(J)
	t = base.I32_wrap_i64(int64(uint64(J) >> 32))
c:
	aQ = W - d
	if uint32(d) <= uint32(aQ) {
		U = aw + d
		V = aO + d
		W = aQ
		H = s
		z = t
		goto P
	}
	E = s
	F = t
	goto a
r:
	av = as - 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = av
	ax = at
	ay = au | bR
	goto R
s:
	ar = ao - 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	as = ar
	at = ap
	au = bQ<<8 | aq
	goto r
t:
	an = ak - 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ao = an
	ap = al
	aq = bP<<16 | am
	goto s
u:
	aj = ah - 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = aj
	al = ai
	am = bO << 24
	goto t
v:
	ag = ae - 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = ag
	ai = af | bN
	goto u
w:
	ad = ab - 1
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = ad
	af = bM<<8 | ac
	goto v
x:
	aa = Y - 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = aa
	ac = bL<<16 | Z
	goto w
Q:
	X = j - 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = X
	Z = bK << 24
	goto x
y:
	aN = aM - 1
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(q)
	aO = aN
	goto T
z:
	aL = aK - 1
	bZ = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(bZ)
	aM = aL
	goto y
A:
	aJ = aI - 1
	bY = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bY)
	aK = aJ
	goto z
B:
	aH = aG - 1
	bX = int32(uint32(q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bX)
	aI = aH
	goto A
C:
	aF = aE - 1
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(r)
	aG = aF
	goto B
D:
	aD = aC - 1
	bW = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bW)
	aE = aD
	goto C
E:
	aB = aA - 1
	bV = int32(uint32(r) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bV)
	aC = aB
	goto D
S:
	az = k - 1
	bU = int32(uint32(r) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bU)
	aA = az
	goto E
U:
	s = z
	t = q
	goto c
V:
	s = q
	t = r
	goto c
W:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aP = h + 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	b2 = int32(int64(b0<<(uint(c)%32)) | int64(int32(uint32(b1)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	b5 = int32(int64(b3<<(uint(c)%32)) | int64(int32(uint32(b4)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(b5)
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	b8 = int32(int64(b6<<(uint(c)%32)) | int64(int32(uint32(b7)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(b8)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cb = int32(int64(b9<<(uint(c)%32)) | int64(int32(uint32(ca)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ce = int32(int64(cc<<(uint(c)%32)) | int64(int32(uint32(cd)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ch = int32(int64(cf<<(uint(c)%32)) | int64(int32(uint32(cg)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ck = int32(int64(ci<<(uint(c)%32)) | int64(int32(uint32(cj)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(ck)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	cn = int32(int64(cl<<(uint(c)%32)) | int64(int32(uint32(cm)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = co
	t = cp
	goto c
d:
	bp = bm - 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = bp
	B = bn
	u = bo | cx
	goto K
e:
	bl = bi - 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = bl
	bn = bj
	bo = cw<<8 | bk
	goto d
f:
	bh = be - 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = bh
	bj = bf
	bk = cv<<16 | bg
	goto e
g:
	bd = bb - 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = bd
	bf = bc
	bg = cu << 24
	goto f
h:
	ba = a8 - 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bb = ba
	bc = a9 | ct
	goto g
i:
	a7 = a5 - 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	a8 = a7
	a9 = cs<<8 | a6
	goto h
j:
	a4 = a2 - 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = a4
	a6 = cr<<16 | a3
	goto i
J:
	a1 = l - 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = a1
	a3 = cq << 24
	goto j
L:
	v = A
	w = u
	goto b
M:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	br = i + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	cA = int32(int64(cy<<(uint(c)%32)) | int64(int32(uint32(cz)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cD = int32(int64(cB<<(uint(c)%32)) | int64(int32(uint32(cC)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cG = int32(int64(cE<<(uint(c)%32)) | int64(int32(uint32(cF)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cG)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cJ = int32(int64(cH<<(uint(c)%32)) | int64(int32(uint32(cI)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cM = int32(int64(cK<<(uint(c)%32)) | int64(int32(uint32(cL)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cP = int32(int64(cN<<(uint(c)%32)) | int64(int32(uint32(cO)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cS = int32(int64(cQ<<(uint(c)%32)) | int64(int32(uint32(cR)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(cS)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	cV = int32(int64(cT<<(uint(c)%32)) | int64(int32(uint32(cU)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = cW
	w = cX
	goto b
k:
	bG = bF - 1
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(D)
	bH = bG
	goto O
l:
	bE = bD - 1
	c5 = int32(uint32(D) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(c5)
	bF = bE
	goto k
m:
	bC = bB - 1
	c4 = int32(uint32(D) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(c4)
	bD = bC
	goto l
n:
	bA = bz - 1
	c3 = int32(uint32(D) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(c3)
	bB = bA
	goto m
o:
	by = bx - 1
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(C)
	bz = by
	goto n
p:
	bw = bv - 1
	c2 = int32(uint32(C) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(c2)
	bx = bw
	goto o
q:
	bu = bt - 1
	c1 = int32(uint32(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(c1)
	bv = bu
	goto p
N:
	bs = n - 1
	c0 = int32(uint32(C) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(c0)
	bt = bs
	goto q
}
func Fn11542(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aE, aF, K, aG, L, aH, N, aI, O, P, aJ, Q, aK, e, aL int32
	var aM, aN, R, aO, S, aP, w, aQ, aR, aS, aT, T, U, V, aU, aV int32
	var aW, W, aX, aY, x, X, aZ, o, a0, Y, a1, i, a2, a3, a4, a5 int32
	var y, Z, a6, aa, a7, d, a8, ab, a9, ac, ba, ad, bb, ae, bc, bd int32
	var be, bf, z, g, bg, af, bh, j, bi, k, bj, ag, bk, ah, bl, p int32
	var bm, A, s, bn, l, f, bo, B, bp, C, c, bq, D, br, ai, E int32
	var aj, ak, al, am, an, t, bs, q, bt, u, ao, ap, bu, F, bv, G int32
	var aq, bw, bx, ar, by, bz, bA, H, bB, bC, bD, bE, I, as, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, h, bN, bO, n, bP, at, bQ, au, bR, av int32
	var bS, aw, bT, ax, bU, ay, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, az, b8, b9, ca, cb, aA, J, cc, r, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, aB, aC, aD int32
	var cm, cn, co, cp, cq, cr int64
	_ = aM
	v = l0 + 112
	m.StepsLeft = b - 1
	aE = Fn11550(m, v)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto m
	}
n:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	K = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	if K == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	L = Fn11547(m, l0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L != 0 {
		goto o
	}
	O = 0
p:
	if O == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn6372(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = P
	if P == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Q = Fn9747(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = Q
	if Q == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn11737(m, 52, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if e != 0 {
		goto q
	}
r:
	x = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = x
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	X = Fn6372(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = X
	if X == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn11736(m, 8, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if o != 0 {
		goto t
	}
u:
	y = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = y
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Z = Fn6372(m, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = Z
	if Z == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aa = Fn6372(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aa
	if aa == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn11737(m, 40, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ab = Fn6253(m, 7346)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	if ab == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ac = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	if ac == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ad = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	if ad == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	if ae != 0 {
		goto w
	}
d:
	m.StepsLeft = b - 1
	Fn11487(m, d)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	z = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = z
	if z == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn11737(m, 28, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if g != 0 {
		goto y
	}
z:
	A = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = A
	if A == 0 {
		goto b
	}
	s = 0
	bn = m.G0
	l = bn - 32
	m.G0 = l
	cm = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	m.StepsLeft = b - 1
	f = Fn11737(m, 20, 8993003, s)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if f == 0 {
		h = s
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	if B == 0 {
		goto g
	}
	C = l + 8
	m.StepsLeft = b - 1
	c = Fn11737(m, 48, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if c != 0 {
		goto B
	}
	ar = 0
C:
	I = ar
D:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	if I == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	as = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	if as == 0 {
		goto g
	}
	h = f
f:
	m.G0 = l + 32
	if h != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = h
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn6233(m, 3075, 3076)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if n != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = n
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	at = Fn6370(m)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = at
	if at == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	au = Fn11737(m, 28, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = au
	if au == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	av = Fn9747(m)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = av
	if av == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aw = Fn6370(m)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aw
	if aw == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn11737(m, 4, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ax
	if ax == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ay = Fn11737(m, 44, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ay
	if ay == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	bW = Fn6289(m, l0, 8537687, 1)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bY = Fn6289(m, l0, 8575267, 1)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	b0 = Fn6289(m, l0, 8479128, 1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	b2 = Fn6289(m, l0, 8420650, 1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	b4 = Fn6289(m, l0, 8420853, 1)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	b6 = Fn6289(m, l0, 8656125, 1)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto c
	}
	az = 1
	m.StepsLeft = b - 1
	b8 = Fn6293(m, l0, 8489871, az)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	ca = Fn6293(m, l0, 8549982, 1)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 2 {
		aA = az
		goto I
	}
c:
	aA = 0
I:
	if aA == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn6253(m, 7403)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if 1|base.B2i32(J == 0) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	r = Fn11736(m, 12, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	m.StepsLeft = b - 1
	ce = Fn6261(m, J, r)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11740(m, r, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = J
	m.StepsLeft = b
	return 1
k:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn11750(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aB) <= 255 {
		goto J
	}
K:
	base.MemoryFill(m, l0, int32(0), int32(164))
	goto n
j:
	m.StepsLeft = b - 1
	Fn11541(m, l0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto k
o:
	m.StepsLeft = b - 1
	N = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	O = base.B2i32(N != 0)
	goto p
b:
	m.StepsLeft = b - 1
	Fn11541(m, l0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6270(m, l0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto k
q:
	m.StepsLeft = b - 1
	aM = Fn11696(m, 262144)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn6295(m, 10819448)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	if R != 0 {
		goto L
	}
	W = 0
M:
	m.StepsLeft = b - 1
	Fn11740(m, W, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, e, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
L:
	m.StepsLeft = b - 1
	S = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S == 0 {
		goto i
	}
	w = e + 24
	m.StepsLeft = b - 1
	aQ = Fn11550(m, w)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aS = Fn11550(m, e+20)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		x = e
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(T) <= 255 {
		goto N
	}
i:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn11750(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = aW
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(w))) = 257
	U = T << 3
	V = 0
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[89]))) = V
	*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[90]))) = uint8(V)
	goto i
t:
	m.StepsLeft = b - 1
	Y = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	Fn11740(m, o, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto u
O:
	m.StepsLeft = b - 1
	i = Fn6233(m, 3411, 3412)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if i != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	if i != 0 {
		y = o
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn11750(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 3416
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 3415
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 3413
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 3414
	goto R
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	bf = be | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bf)
	z = d
	goto x
y:
	m.StepsLeft = b - 1
	af = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	m.StepsLeft = b - 1
	j = Fn6233(m, 3066, 3067)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if j != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	m.StepsLeft = b - 1
	k = Fn6233(m, 3066, 3067)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if k != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	m.StepsLeft = b - 1
	ag = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	m.StepsLeft = b - 1
	ah = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	p = 0
	if base.B2i32(k == p)|(base.B2i32(af == p)|base.B2i32(ag == p)|(base.B2i32(ah == p)|base.B2i32(j == p))) == p {
		A = g
		goto A
	}
	m.StepsLeft = b - 1
	Fn6283(m, g)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto z
S:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 3071
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 3070
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 3068
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 3069
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 3071
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 3070
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 3068
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3069
	goto V
g:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG&1 != 0 {
		h = s
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn6264(m, bH, 4163)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn6393(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11750(m, B)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, f, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	h = s
	goto f
e:
	m.StepsLeft = b - 1
	Fn11750(m, D)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn6271(m, bz)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if H != 0 {
		goto W
	}
X:
	m.StepsLeft = b - 1
	Fn11740(m, H, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, c, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	I = 0
	goto D
B:
	m.StepsLeft = b - 1
	D = Fn11748(m)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	if D == 0 {
		goto e
	}
	cp = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cr
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ai != 0 {
		goto Y
	}
	t = 16
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bs == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	q = Fn11737(m, 16, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	if q == 0 {
		goto e
	}
	u = t << 6
	ao = q + 4
	m.StepsLeft = b - 1
	ap = Fn11738(m, u, ao)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if ap != 0 {
		G = ap
		goto l
	}
	m.StepsLeft = b - 1
	F = Fn11736(m, u, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = F
	if F != 0 {
		G = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto e
Y:
	E = 1
	aj = ai - E
	ak = int32(uint32(aj)>>(uint(E)%32)) | aj
	al = int32(uint32(ak)>>2) | ak
	am = int32(uint32(al)>>4) | al
	an = int32(uint32(am)>>8) | am
	t = int32(uint32(an)>>16) | an + E
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3098
	goto ab
l:
	if u != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(t - 1)
	m.StepsLeft = b - 1
	aq = Fn11743(m)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	if aq == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bx == 0 {
		goto ae
	}
af:
	ar = c
	goto C
ac:
	base.MemoryFill(m, G, int32(0), u)
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3099
	goto af
W:
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	Fn11740(m, bB, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto X
E:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bO = bN | 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bO)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 3080
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 3079
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 3077
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 3078
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = 257
	aC = aB << 3
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[89]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[90]))) = uint8(aD)
	goto K
}
func Fn11947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, bk, B, bl, bm, bn, bo, bp, bq, br, bs, bt, C, bu, bv, ak int32
	var bw, D, bx, al, by, bz, bA, am, bB, bC, G, an, bD, bE, ao, bF int32
	var bG, r, bH, n, d, g, bI, ap, h, bJ, i, bK, aq, s, H, bL int32
	var bM, bN, I, bO, bP, ar, bQ, as, bR, at, bS, au, bT, av, bU, bV int32
	var bW, bX, bY, bZ, j, b0, b1, J, b2, b3, aw, b4, ax, b5, b6, b7 int32
	var b8, K, b9, ca, cb, ay, cc, cd, ce, cf, cg, L, ch, az, ci, cj int32
	var ck, aA, cl, cm, aB, cn, co, cp, o, aC, cq, cr, cs, aD, ct, cu int32
	var N, cv, O, cw, aE, cx, cy, cz, cA, cB, cC, cD, k, cE, cF, aF int32
	var cG, P, cH, cI, cJ, cK, cL, aG, cM, c, cN, cO, aH, cP, aI, t int32
	var Q, R, cQ, cR, cS, S, cT, aJ, cU, aK, cV, cW, T, aL, aM, cX int32
	var aN, aO, cY, aP, u, U, V, cZ, c0, c1, W, c2, c3, aQ, aR, c4 int32
	var aS, c5, c6, c7, c8, c9, aT, da, aU, v, X, Y, db, dc, dd, p int32
	var aV, de, df, dg, aW, aX, dh, aY, di, aZ, dj, a0, w, x, Z, aa int32
	var dk, dl, dm, ab, a1, ac, dn, do, dp, ad, a2, a3, dq, a4, dr, E int32
	var a5, ds, f, y, e, dt, a6, du, dv, a7, z, dw, a8, a9, dx, dy int32
	var ba, dz, dA, bb, bc, dB, bd, dC, dD, dE, ae, dF, dG, be, dH, dI int32
	var dJ, dK, dL, dM, l, dN, bf, A, af, dO, dP, dQ, ag, dR, dS, bg int32
	var dT, bh, dU, dV, bi, dW, ah, dX, dY, dZ, d0, d1, ai, d2, d3, d4 int32
	var F, q, d5, d6, bj, d7, d8 int32
	_, _, _, _, _, _ = bX, ct, cC, do, d0, d7
	if l1 != 0 {
		D = l1
		goto l
	}
	m.StepsLeft = b - 1
	aj = Fn11945(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aj != 0 {
		goto F
	}
G:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8446310)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11734(m, 46, 127, ak, ak)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
l:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	al = Fn6568(m, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	switch al - 21 {
	case 0:
		bj = D
		goto m
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	default:
	}
	if al == 1059 {
		goto M
	}
J:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8446310)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aF = 0
	m.StepsLeft = b - 1
	Fn11734(m, 46, 156, aF, aF)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
N:
	if l1 == 0 {
		goto O
	}
n:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
F:
	B = *(*int32)(unsafe.Add(a, uint32(aj)))
	if B == 0 {
		goto P
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bn == 32 {
		goto Q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	bs = Fn7101(m, bq, br)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	C = bs
o:
	if C != 0 {
		D = C
		goto l
	}
	goto G
P:
	m.StepsLeft = b - 1
	bl = Fn6314(m, 13248416)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	C = bl
	goto o
Q:
	m.StepsLeft = b - 1
	bo = Fn6314(m, 13230068)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	C = bo
	goto o
m:
	m.StepsLeft = b
	return bj
c:
	if q == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	d5 = Fn6336(m, q, D)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bj = d5
	goto m
M:
	ds = m.G0
	f = ds - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dt == 0 {
		goto R
	}
S:
	if l0 != 0 {
		goto T
	}
	a7 = 0
U:
	m.StepsLeft = b - 1
	z = Fn11920(m, e, a7, 1)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if z == 0 {
		goto V
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if a8 != 0 {
		goto W
	}
X:
	dM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dM == 0 {
		goto Y
	}
	l = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if l == 0 {
		goto Z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = dN
aa:
	if bf <= 0 {
		goto p
	}
	A = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 0
	if base.B2i32(l == af)|base.B2i32(A < af) != 0 {
		ag = af
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if dO <= A {
		ag = 0
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+A<<2)))
	ag = dQ
q:
	m.StepsLeft = b - 1
	dR = Fn11931(m, l0, ag)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if 0 < dR {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8550370)
	a = m.M
	b = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bi = 0
	m.StepsLeft = b - 1
	Fn11734(m, 46, 116, bi, bi)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
r:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	dX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Fn11742(m, dX, dY, 8993003, ah)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	d0 = Fn6315(m, z)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	F = ah
f:
	m.G0 = f + 16
	q = F
	goto c
H:
	P = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cI = Fn6568(m, cH)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI != 22 {
		goto ad
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		E = P
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if cO == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aH == 0 {
		goto ae
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cP
af:
	if 0 < aI {
		goto ag
	}
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aO == 0 {
		goto ai
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cY
aj:
	if 0 < aP {
		goto ak
	}
al:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.StepsLeft = b - 1
	c7 = Fn6568(m, c6)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 21 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < c9 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
t:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aT == 0 {
		goto am
	}
	da = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = da
an:
	if 0 < aU {
		goto ao
	}
ap:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < di {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aZ == 0 {
		goto aq
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = dj
ar:
	if a0 <= 0 {
		E = P
		goto g
	}
	w = P
	x = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 0
	if base.B2i32(Z == aa)|base.B2i32(x < aa) != 0 {
		ab = aa
		goto u
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dk <= x {
		ab = 0
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+x<<2)))
	ab = dm
u:
	if l0 != 0 {
		goto at
	}
	a1 = 0
au:
	m.StepsLeft = b - 1
	ac = Fn11951(m, ab, a1)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if ac != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn6340(m, w)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	E = 0
g:
	a5 = E
aw:
	q = a5
	goto c
I:
	r = 0
	bH = m.G0
	n = bH - 16
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l0 != 0 {
		goto ax
	}
	ap = r
ay:
	m.StepsLeft = b - 1
	h = Fn11920(m, g, ap, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto az
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aD
	if h == aD {
		k = r
		goto b
	}
	m.StepsLeft = b - 1
	ct = Fn6329(m, h, 129, 0, n+12)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if N == 0 {
		goto v
	}
	if N == 0 {
		goto aA
	}
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	O = cv
aB:
	if O == 0 {
		goto aC
	}
	cw = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aE = cw
aD:
	if aE&33554432 == 0 {
		goto aE
	}
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	m.StepsLeft = b - 1
	cA = Fn8536(m, cx, 40, 0, cz)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA <= 0 {
		goto v
	}
	k = h
b:
	m.G0 = n + 16
	q = k
	goto c
L:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if bD == 0 {
		goto w
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if bE == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 2
w:
	if l0 != 0 {
		goto aF
	}
	ao = 0
aG:
	m.StepsLeft = b - 1
	bF = Fn11920(m, an, ao, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	q = bF
	goto c
K:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if l0 != 0 {
		goto aH
	}
	am = 0
aI:
	m.StepsLeft = b - 1
	bB = Fn11951(m, bA, am)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = bB
	goto c
aH:
	am = l0 + 8
	goto aI
aF:
	ao = l0 + 8
	goto aG
ax:
	ap = l0 + 8
	goto ay
az:
	if h == 0 {
		k = r
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto aJ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = bK
aK:
	if aq <= 0 {
		goto x
	}
	s = r
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0
	if base.B2i32(i == H)|base.B2i32(s < H) != 0 {
		I = H
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if bL <= s {
		I = 0
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+s<<2)))
	I = bN
y:
	m.StepsLeft = b - 1
	bO = Fn11931(m, l0, I)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 0 < bO {
		goto aM
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, at, 8550298)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11734(m, 46, 116, au, au)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	bU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	Fn11742(m, bU, bV, 8993003, av)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	bX = Fn6315(m, h)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	k = at
	goto b
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 3 < bZ {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	b1 = Fn6265(m, b0)
	a = m.M
	b = m.StepsLeft
	if 0 < b1 {
		goto aN
	}
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	b8 = Fn6265(m, b7)
	a = m.M
	b = m.StepsLeft
	if b8 <= 0 {
		goto i
	}
	K = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	ca = Fn6266(m, b9, K)
	a = m.M
	b = m.StepsLeft
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb != 1 {
		goto aQ
	}
	o = 4
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
h:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aC
	cq = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	Fn11742(m, cq, cr, 8993003, aC)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	k = h
	goto b
aJ:
	aq = -1
	goto aK
aM:
	ar = s + 1
	if i == 0 {
		goto aR
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	as = bQ
aS:
	if ar < as {
		s = ar
		goto aL
	}
	goto x
aR:
	as = -1
	goto aS
i:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < ce {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cg = Fn6265(m, cf)
	a = m.M
	b = m.StepsLeft
	if 0 < cg {
		goto aT
	}
aU:
	aB = 2
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cn != 0 {
		o = aB
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if co != 0 {
		o = aB
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if cp == 2 {
		goto h
	}
	o = 0
	goto d
aN:
	J = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	b3 = Fn6266(m, b2, J)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(b3)))
	switch aw - 3 {
	case 0:
		goto aW
	case 1:
		o = aw
		goto d
	default:
	}
z:
	ax = J + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	b6 = Fn6265(m, b5)
	a = m.M
	b = m.StepsLeft
	if ax < b6 {
		J = ax
		goto aV
	}
	goto aO
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 < b4 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto z
aQ:
	ay = K + 1
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	cd = Fn6265(m, cc)
	a = m.M
	b = m.StepsLeft
	if ay < cd {
		K = ay
		goto aP
	}
	goto i
aX:
	o = 3
	goto d
aT:
	L = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	az = Fn6266(m, ch, L)
	a = m.M
	b = m.StepsLeft
	ci = *(*int32)(unsafe.Add(a, uint32(az)))
	switch ci {
	case 0:
		goto aZ
	default:
	case 3, 4:
		goto aX
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
a1:
	aA = L + 1
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cm = Fn6265(m, cl)
	a = m.M
	b = m.StepsLeft
	if aA < cm {
		L = aA
		goto aY
	}
	goto aU
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ck == 0 {
		goto a1
	}
	goto a0
v:
	m.StepsLeft = b - 1
	cC = Fn6315(m, h)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	k = r
	goto b
aA:
	O = 0
	goto aB
aC:
	aE = 0
	goto aD
aE:
	k = h
	goto b
ad:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8739165)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn11734(m, 46, 108, aG, aG)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a5 = 0
	goto aw
ae:
	aI = -1
	goto af
ag:
	t = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = 0
	if base.B2i32(Q == R)|base.B2i32(t < R) != 0 {
		S = R
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cQ <= t {
		S = 0
		goto A
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+t<<2)))
	S = cS
A:
	cT = *(*int32)(unsafe.Add(a, uint32(S)))
	switch cT - 2 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	default:
	}
e:
	aL = t + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM == 0 {
		goto a6
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cX
a7:
	if aL < aN {
		t = aL
		goto a2
	}
	goto ah
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	goto e
a3:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < cW {
		goto e
	}
	T = 3
	goto j
a4:
	aK = 4
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if cV < aK {
		T = aK
		goto j
	}
	goto e
a5:
	aJ = 5
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if cU < aJ {
		T = aJ
		goto j
	}
	goto e
a6:
	aN = -1
	goto a7
ai:
	aP = -1
	goto aj
ak:
	u = 0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = 0
	if base.B2i32(U == V)|base.B2i32(u < V) != 0 {
		W = V
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if cZ <= u {
		W = 0
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+u<<2)))
	W = c1
B:
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if c2 != 1 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 < c3 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
C:
	aQ = u + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aR == 0 {
		goto a9
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = c4
ba:
	if aQ < aS {
		u = aQ
		goto a8
	}
	goto al
a9:
	aS = -1
	goto ba
am:
	aU = -1
	goto an
ao:
	v = 0
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = 0
	if base.B2i32(X == Y)|base.B2i32(v < Y) != 0 {
		p = Y
		goto D
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if db <= v {
		p = 0
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+v<<2)))
	p = dd
D:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	de = *(*int32)(unsafe.Add(a, uint32(p)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if df == 1 {
		goto bc
	}
	if 0 < aV {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
k:
	aW = v + 1
	aX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aX == 0 {
		goto bd
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = dh
be:
	if aW < aY {
		v = aW
		goto bb
	}
	goto ap
bc:
	if aV <= 2 {
		goto bf
	}
bg:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 < dg {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto k
bf:
	*(*int32)(unsafe.Add(a, uint32(p))) = 3
	goto bg
bd:
	aY = -1
	goto be
aq:
	a0 = -1
	goto ar
at:
	a1 = l0 + 8
	goto au
av:
	if w == 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	do = Fn6336(m, w, ac)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ad = w
bi:
	a2 = x + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a3 == 0 {
		goto bj
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = dq
bk:
	if a2 < a4 {
		w = ad
		x = a2
		goto as
	}
	E = ad
	goto g
bh:
	ad = ac
	goto bi
bj:
	a4 = -1
	goto bk
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	du = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dv
	goto S
T:
	a7 = l0 + 8
	goto U
V:
	F = 0
	goto f
p:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Fn11742(m, d2, d3, 8993003, ai)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	F = z
	goto f
W:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a9
	m.StepsLeft = b - 1
	dx = Fn6329(m, z, 129, a9, f+12)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto r
	}
	ba = 524301
	dz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	if dA != 0 {
		goto bl
	}
	bb = 13449220
bm:
	m.StepsLeft = b - 1
	bc = Fn6582(m, a8, f+8, bb)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if bc <= 0 {
		ae = ba
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bd == 0 {
		ae = ba
		goto E
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	dD = Fn8538(m, dC, 0, f+4, bd, bc)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if 0 < dD {
		goto bn
	}
	ae = 111
E:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8756184)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	be = 0
	m.StepsLeft = b - 1
	Fn11734(m, 46, ae, be, be)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn11740(m, dI, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto r
bn:
	dK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn11740(m, dK, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto X
bl:
	bb = 13449172
	goto bm
Y:
	F = z
	goto f
Z:
	bf = -1
	goto aa
ac:
	bg = A + 1
	if l == 0 {
		goto bo
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	bh = dT
bp:
	if bg < bh {
		A = bg
		goto ab
	}
	goto p
bo:
	bh = -1
	goto bp
O:
	m.StepsLeft = b - 1
	d7 = Fn6315(m, D)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn11985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, aV, c, aa, aW, aX, ab, aY, x, aZ, a0, a1, a2, ac, y, ad int32
	var z, a3, a4, A, B, C, ae, D, af, E, a5, a6, F, a7, ag, ah int32
	var a8, a9, ba, G, bb, ai, aj, l, H, bc, bd, be, n, ak, al, I int32
	var am, J, bf, bg, K, an, L, ao, N, bh, bi, O, bj, bk, bl, bm int32
	var ap, bn, aq, P, bo, bp, bq, Q, o, ar, R, br, bs, bt, bu, bv int32
	var p, bw, bx, by, bz, bA, S, bB, bC, as, T, bD, bE, s, bF, bG int32
	var bH, bI, bJ, bK, at, bL, bM, bN, f, bO, au, bP, bQ, U, bR, bS int32
	var bT, bU, bV, t, bW, g, q, av, bX, bY, bZ, b0, b1, aw, b2, b3 int32
	var b4, b5, b6, b7, b8, ax, b9, ca, V, ay, cb, cc, W, cd, az, j int32
	var ce, cf, cg, aA, ch, ci, cj, ck, cl, cm, aB, aC, aD, cn, aE, co int32
	var cp, cq, cr, aF, cs, ct, aG, d, cu, cv, cw, cx, cy, u, cz, h int32
	var cA, cB, v, cC, cD, aH, cE, X, cF, cG, cH, aI, cI, aJ, cJ, cK int32
	var cL, cM, aK, cN, aL, cO, Y, Z, cP, cQ, aM, aN, cR, cS, cT, cU int32
	var cV, cW, aO, cX, cY, cZ, c0, c1, c2, c3, c4, aP, c5, k, c6, c7 int32
	var aQ, c8, c9, da, db, dc, aR, dd, de, df, aS, dg, dh, di, dj, dk int32
	var dl, aT, dm, aU, dn, w, e, do, dp, dq, dr, ds, r int32
	_, _, _ = a9, bs, bB
	i = 0
	aV = m.G0
	c = aV - 96
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	aa = -1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aa
	if l4|(l2|l3) == i {
		goto p
	}
	x = 0
	if base.B2i32(l2 == x)|base.B2i32(l3 == x) == x {
		goto q
	}
	if l3 == 0 {
		G = l1
		goto r
	}
s:
	if l1 == 0 {
		goto t
	}
	B = l1
u:
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C != 0 {
		goto v
	}
	ae = c + 4
	D = 0
	af = *(*int32)(unsafe.Add(b, uint32(l3)+200))
	if af == D {
		F = D
		goto h
	}
	E = *(*int32)(unsafe.Add(b, uint32(af)+12))
	if E == 0 {
		F = D
		goto h
	}
	if ae != 0 {
		goto w
	}
x:
	a6 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	F = a6
h:
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ag = a7
	ah = F
y:
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	a9 = Fn11983(m, c+80, l3, B, a8, ah, ag)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	G = B
r:
	if l4 == 0 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(b, uint32(l4)))
	ai = bb
A:
	if 0 < ai {
		goto B
	}
C:
	P = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if P == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	bo = Fn11984(m, c+84, P, 427, 2048, l0)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto i
	}
	e = 0
b:
	m.StepsLeft = a - 1
	Fn7995(m, e)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(b, uint32(c)+84))
	m.StepsLeft = a - 1
	Fn6264(m, dp, 7588)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(b, uint32(c)+80))
	m.StepsLeft = a - 1
	Fn6264(m, dr, 7589)
	b = m.M
	a = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	r = 0
d:
	m.G0 = c + 96
	m.StepsLeft = a
	return r
p:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8878409)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 104, ab, ab)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY == 0 {
		r = i
		goto d
	}
a:
	m.StepsLeft = a
	return 0
q:
	m.StepsLeft = a - 1
	aZ = Fn8466(m, l3, l2)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		r = i
		goto d
	}
	m.StepsLeft = a - 1
	a1 = Fn7914(m, l3, 13260788, c+16, c+12)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto s
	}
	r = i
	goto d
t:
	ac = c + 8
	y = 0
	ad = *(*int32)(unsafe.Add(b, uint32(l3)+200))
	if ad == y {
		A = y
		goto j
	}
	z = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if z == 0 {
		A = y
		goto j
	}
	if ac != 0 {
		goto D
	}
E:
	a4 = *(*int32)(unsafe.Add(b, uint32(z)+8))
	A = a4
j:
	B = A
	goto u
D:
	a3 = *(*int32)(unsafe.Add(b, uint32(z)))
	*(*int32)(unsafe.Add(b, uint32(ac))) = a3
	goto E
v:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = C
	ag = C
	ah = c + 16
	goto y
w:
	a5 = *(*int32)(unsafe.Add(b, uint32(E)))
	*(*int32)(unsafe.Add(b, uint32(ae))) = a5
	goto x
z:
	ai = -1
	goto A
B:
	aj = 0
	l = aj
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 0
	if base.B2i32(l4 == H)|base.B2i32(l < H) != 0 {
		n = H
		goto k
	}
	bc = *(*int32)(unsafe.Add(b, uint32(l4)))
	if bc <= l {
		n = 0
		goto k
	}
	bd = *(*int32)(unsafe.Add(b, uint32(l4)+4))
	be = *(*int32)(unsafe.Add(b, uint32(bd+l<<2)))
	n = be
k:
	ak = -1
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = ak
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = ak
	al = c + 92
	I = 0
	am = *(*int32)(unsafe.Add(b, uint32(n)+200))
	if am == I {
		K = I
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(am)+8))
	if J == 0 {
		K = I
		goto l
	}
	if al != 0 {
		goto G
	}
H:
	bg = *(*int32)(unsafe.Add(b, uint32(J)+8))
	K = bg
l:
	an = c + 88
	L = 0
	ao = *(*int32)(unsafe.Add(b, uint32(n)+200))
	if ao == L {
		O = L
		goto m
	}
	N = *(*int32)(unsafe.Add(b, uint32(ao)+12))
	if N == 0 {
		O = L
		goto m
	}
	if an != 0 {
		goto I
	}
J:
	bi = *(*int32)(unsafe.Add(b, uint32(N)+8))
	O = bi
m:
	bj = *(*int32)(unsafe.Add(b, uint32(c)+92))
	bk = *(*int32)(unsafe.Add(b, uint32(c)+88))
	m.StepsLeft = a - 1
	bl = Fn11983(m, c+80, n, K, bj, O, bk)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		e = aj
		goto b
	}
	ap = l + 1
	if l4 == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l4)))
	aq = bn
L:
	if ap < aq {
		l = ap
		goto F
	}
	goto C
G:
	bf = *(*int32)(unsafe.Add(b, uint32(J)))
	*(*int32)(unsafe.Add(b, uint32(al))) = bf
	goto H
I:
	bh = *(*int32)(unsafe.Add(b, uint32(N)))
	*(*int32)(unsafe.Add(b, uint32(an))) = bh
	goto J
K:
	aq = -1
	goto L
i:
	m.StepsLeft = a - 1
	Fn6264(m, P, 7589)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = Q
	if l2 == Q {
		W = Q
		goto n
	}
	o = c + 80
	ar = 0
	m.StepsLeft = a - 1
	R = Fn7905(m, l2)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if R == 0 {
		t = ar
		goto e
	}
	m.StepsLeft = a - 1
	bs = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bu = Fn6560(m, 427)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn8554(m, 0, bu, 0)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if p == 0 {
		goto M
	}
	S = p
N:
	m.StepsLeft = a - 1
	bB = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if S != 0 {
		goto O
	}
	as = 427
P:
	m.StepsLeft = a - 1
	T = Fn10797(m, as, S, l0, -1, 2048, R, 0)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if T == 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	s = Fn6587(m, 13250328)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if s != 0 {
		goto R
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8855646)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 524301, at, at)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7902(m, T)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8529(m, p)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = 0
o:
	m.StepsLeft = a - 1
	Fn7885(m, R)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if f == 0 {
		t = ar
		goto e
	}
	if o == 0 {
		g = f
		goto f
	}
	au = *(*int32)(unsafe.Add(b, uint32(o)))
	if au != 0 {
		goto S
	}
	m.StepsLeft = a - 1
	U = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = U
	if U != 0 {
		goto T
	}
U:
	t = f
e:
	m.StepsLeft = a - 1
	Fn7999(m, t)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	g = 0
f:
	if g == 0 {
		goto V
	}
	q = 0
	m.StepsLeft = a - 1
	av = Fn7906(m, l2, 417)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if 0 <= av {
		goto W
	}
X:
	m.StepsLeft = a - 1
	aw = Fn7906(m, l2, 856)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if 0 <= aw {
		goto Y
	}
Z:
	if G != 0 {
		goto aa
	}
ab:
	ax = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ax != 0 {
		goto ac
	}
ad:
	V = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if V == 0 {
		goto ae
	}
	ay = 0
	m.StepsLeft = a - 1
	cb = Fn11984(m, c+84, V, -1, ay, ay)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		e = q
		goto b
	}
	W = V
n:
	m.StepsLeft = a - 1
	Fn6264(m, W, 7589)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 0
	az = *(*int32)(unsafe.Add(b, uint32(c)+84))
	m.StepsLeft = a - 1
	j = Fn6587(m, 13250068)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if j == 0 {
		goto af
	}
	ci = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	cj = Fn6624(m, ci, 3)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj != 0 {
		goto ag
	}
ah:
	m.StepsLeft = a - 1
	Fn7995(m, j)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aG = 0
ai:
	d = aG
aj:
	if d == 0 {
		goto ak
	}
	cu = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	cv = Fn6649(m, az, 13250476, cu+20)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto al
	}
	m.StepsLeft = a - 1
	Fn6264(m, az, 7588)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = u
	cz = m.G0
	h = cz - 80
	m.G0 = h
	cA = *(*int32)(unsafe.Add(b, _consts[91]))
	cB = m.G0
	v = cB - 16
	m.G0 = v
	cC = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn6639(m, cC, 13250156)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	m.StepsLeft = a - 1
	aH = Fn6587(m, 13250156)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = aH
	if aH == 0 {
		k = u
		goto c
	}
	m.StepsLeft = a - 1
	X = Fn6420(m, 2)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(cG)+8)) = X
	if X == 0 {
		goto am
	}
	m.StepsLeft = a - 1
	cK = Fn6624(m, X, 2048)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto an
	}
	Y = 0
	m.StepsLeft = a - 1
	Z = Fn11736(m, 8, 8993003, Y)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(b, uint32(cQ)+4))
	*(*int32)(unsafe.Add(b, uint32(aM)+8)) = Z
	if Z == 0 {
		k = Y
		goto c
	}
	aN = 8
	*(*int32)(unsafe.Add(b, uint32(aM))) = aN
	cR = *(*int32)(unsafe.Add(b, uint32(d)+8))
	cS = *(*int32)(unsafe.Add(b, uint32(cR)+24))
	m.StepsLeft = a - 1
	cT = Fn8522(m, cS, Z, aN, 0)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT <= 0 {
		k = Y
		goto c
	}
	cV = *(*int32)(unsafe.Add(b, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(b, uint32(cV)))
	aO = v + 12
	if aO != 0 {
		goto ao
	}
ap:
	cY = *(*int32)(unsafe.Add(b, uint32(v)+12))
	m.StepsLeft = a - 1
	cZ = Fn6558(m, cA)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c1 = Fn8025(m, cY, cZ, 5, 0)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 0 {
		k = 1
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8764795)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 524301, aP, aP)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	k = 0
c:
	m.G0 = v + 16
	if k == 0 {
		goto aq
	}
	m.StepsLeft = a - 1
	c9 = Fn11759(m, d, l0, -1, h+16, h+12, 0)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		goto ar
	}
	de = *(*int32)(unsafe.Add(b, uint32(d)+4))
	df = *(*int32)(unsafe.Add(b, uint32(de)))
	aS = h + 8
	if aS != 0 {
		goto as
	}
at:
	dh = *(*int32)(unsafe.Add(b, uint32(h)+8))
	di = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	dj = Fn6576(m, dh, h+16, di)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj != 0 {
		w = 1
		goto g
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aT, 8764780)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aU = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 111, aU, aU)
	b = m.M
	a = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	w = aT
g:
	m.G0 = h + 80
	if w != 0 {
		r = d
		goto d
	}
	e = d
	goto b
M:
	m.StepsLeft = a - 1
	bx = Fn6560(m, 427)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bz = Fn8015(m, bx)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	S = bz
	goto N
O:
	as = -1
	goto P
Q:
	m.StepsLeft = a - 1
	Fn8529(m, p)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = 0
	goto o
R:
	m.StepsLeft = a - 1
	bG = Fn6558(m, 151)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = T
	*(*int32)(unsafe.Add(b, uint32(s))) = bG
	m.StepsLeft = a - 1
	Fn8529(m, p)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	f = s
	goto o
S:
	m.StepsLeft = a - 1
	bP = Fn6261(m, au, f)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		t = f
		goto e
	}
	g = f
	goto f
T:
	m.StepsLeft = a - 1
	bS = Fn6261(m, U, f)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		g = f
		goto f
	}
	bU = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	Fn6249(m, bU)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	goto U
V:
	e = 0
	goto b
W:
	m.StepsLeft = a - 1
	bY = Fn7907(m, l2, av)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b0 = Fn7465(m, g+8, bY)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		e = q
		goto b
	}
	goto X
Y:
	m.StepsLeft = a - 1
	b3 = Fn7907(m, l2, aw)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b5 = Fn7465(m, g+8, b3)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		e = q
		goto b
	}
	goto Z
aa:
	m.StepsLeft = a - 1
	b7 = Fn11762(m, g, G, -1)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		e = q
		goto b
	}
	goto ab
ac:
	m.StepsLeft = a - 1
	b9 = Fn11761(m, g, c+16, ax)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		e = q
		goto b
	}
	goto ad
ae:
	W = 0
	goto n
af:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8410943)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 524301, aA, aA)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d = 0
	goto aj
ag:
	m.StepsLeft = a - 1
	cl = Fn6558(m, 21)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(b, uint32(j)+8))
	*(*int32)(unsafe.Add(b, uint32(aB)+16)) = cl
	*(*int32)(unsafe.Add(b, uint32(aB)+24)) = 0
	aC = *(*int32)(unsafe.Add(b, uint32(j)+8))
	aD = *(*int32)(unsafe.Add(b, uint32(aC)+28))
	if aD != 0 {
		goto au
	}
av:
	m.StepsLeft = a - 1
	aE = Fn6420(m, 4)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(b, uint32(j)+8))
	*(*int32)(unsafe.Add(b, uint32(cp)+20)) = aE
	if aE != 0 {
		aG = j
		goto ai
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8410943)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aF = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 524301, aF, aF)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ah
au:
	m.StepsLeft = a - 1
	Fn11740(m, aD, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(aC)+28)) = 0
	goto av
ak:
	e = 0
	goto b
al:
	m.StepsLeft = a - 1
	Fn7995(m, d)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	e = 0
	goto b
am:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aI, 8764795)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 524301, aJ, aJ)
	b = m.M
	a = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	k = aI
	goto c
an:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, aK, 8764795)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 524301, aL, aL)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	k = aK
	goto c
ao:
	cX = *(*int32)(unsafe.Add(b, uint32(cW)))
	*(*int32)(unsafe.Add(b, uint32(aO))) = cX
	goto ap
aq:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8764780)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aQ = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 110, aQ, aQ)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	w = u
	goto g
ar:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8764780)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 109, aR, aR)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	w = u
	goto g
as:
	dg = *(*int32)(unsafe.Add(b, uint32(df)+4))
	*(*int32)(unsafe.Add(b, uint32(aS))) = dg
	goto at
}
func Fn12057(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, aC, c, aD, aE, aF, aG, aH, o, aI, aJ, aK, i, aL, e, aM int32
	var B, aN, C, aO, aP, aQ, y, D, aR, E, aS, aT, Q, aU, aV, F int32
	var aW, aX, aY, R, G, aZ, a0, S, a1, a2, H, a3, a4, a5, a6, p int32
	var a7, I, a8, T, U, g, a9, ba, bb, V, bc, bd, be, bf, bg, bh int32
	var bi, bj, W, bk, X, bl, Y, bm, bn, bo, bp, Z, bq, J, br, aa int32
	var q, K, bs, bt, bu, j, z, f, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, ab, bG, bH, r, bI, bJ, bK, bL, bM, ac, bN, bO, bP int32
	var bQ, ad, ae, af, bR, bS, ag, bT, ah, bU, ai, aj, k, bV, bW, ak int32
	var bX, L, bY, al, bZ, am, b0, b1, b2, b3, b4, b5, an, b6, b7, ao int32
	var ap, b8, aq, b9, ca, ar, cb, cc, as, cd, ce, cf, s, cg, at, N int32
	var ch, ci, l, O, au, cj, ck, A, av, aw, ax, cl, t, cm, cn, h int32
	var P, co, cp, cq, cr, ay, az, cs, aA, ct, aB, cu, cv, cw, cx, cy int32
	var cz, u, v, n, w, x, cA, cB, cC, cD, cE, cF, cG int32
	_, _, _ = cu, cB, cD
	d = 0
	aC = m.G0
	c = aC - 112
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = 5
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = d
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c+60))) = c + 96
	*(*int32)(unsafe.Add(b, uint32(c+56))) = c + 100
	*(*int32)(unsafe.Add(b, uint32(c+52))) = c + 104
	*(*int32)(unsafe.Add(b, uint32(c+48))) = c + 108
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = c + 80
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c + 84
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = c + 88
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = c + 92
	m.StepsLeft = a - 1
	aE = Fn710(m, aD, 8598489, c+32)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != -1 {
		goto B
	}
C:
	m.G0 = c + 112
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
B:
	aG = *(*int32)(unsafe.Add(b, uint32(c)+92))
	aH = *(*int32)(unsafe.Add(b, uint32(c)+88))
	m.StepsLeft = a - 1
	o = Fn11819(m, aG, aH, 1, 8542940)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(c)+84))
	aK = *(*int32)(unsafe.Add(b, uint32(c)+80))
	m.StepsLeft = a - 1
	i = Fn11819(m, aJ, aK, 2, 8414968)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	e = Fn6253(m, 0)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e == 0 {
		goto D
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+108))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(B)+8)))
	if aN == 7 {
		goto E
	}
	R = 0
	m.StepsLeft = a - 1
	G = Fn11806(m, B, c+79, 3, R, R)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if G == 0 {
		u = d
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+79)))
	if a0 != 0 {
		H = G
		goto j
	}
	m.StepsLeft = a - 1
	S = Fn7803(m, G)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if S != 0 {
		H = S
		goto j
	}
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	u = d
c:
	v = u
	n = e
	w = i
	x = d
d:
	m.StepsLeft = a - 1
	Fn7981(m, x)
	b = m.M
	a = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cB = Fn6315(m, o)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cD = Fn6315(m, w)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if n != 0 {
		goto F
	}
k:
	m.StepsLeft = a - 1
	Fn11971(m, v)
	b = m.M
	a = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto C
i:
	v = d
	n = d
	w = 0
	x = d
	goto d
D:
	v = d
	n = 0
	w = i
	x = d
	goto d
l:
	a6 = *(*int32)(unsafe.Add(b, uint32(c)+96))
	m.StepsLeft = a - 1
	p = Fn11970(m, a6)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if p == 0 {
		goto G
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+100))
	U = 0
	m.StepsLeft = a - 1
	g = Fn7980(m, U, U)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if g == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	bd = Fn7971(m, g, 23)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	bg = Fn6568(m, bf)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	switch bg - 23 {
	case 0:
		goto I
	case 1:
		X = 20
		goto n
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8535064)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 113, W, W)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	J = 0
o:
	if J == 0 {
		goto J
	}
	if e == 0 {
		goto K
	}
	br = *(*int32)(unsafe.Add(b, uint32(e)))
	aa = br
L:
	if aa <= 0 {
		goto p
	}
	q = d
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 0
	if base.B2i32(e == K)|base.B2i32(q < K) != 0 {
		j = K
		goto q
	}
	bs = *(*int32)(unsafe.Add(b, uint32(e)))
	if bs <= q {
		j = 0
		goto q
	}
	bt = *(*int32)(unsafe.Add(b, uint32(e)+4))
	bu = *(*int32)(unsafe.Add(b, uint32(bt+q<<2)))
	j = bu
q:
	z = 0
	m.StepsLeft = a - 1
	f = Fn6587(m, 13249164)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	bw = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	bx = Fn6624(m, bw, 0)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		k = z
		goto b
	}
	bz = *(*int32)(unsafe.Add(b, uint32(f)+4))
	bA = *(*int32)(unsafe.Add(b, uint32(j)+28))
	m.StepsLeft = a - 1
	bB = Fn6860(m, bz, bA)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		k = z
		goto b
	}
	bD = *(*int32)(unsafe.Add(b, uint32(f)+4))
	bE = *(*int32)(unsafe.Add(b, uint32(bD)+4))
	m.StepsLeft = a - 1
	Fn6418(m, bE)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn6416(m, j+4)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(bH)+4)) = ab
	if ab == 0 {
		k = z
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn8464(m, j)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if r == 0 {
		k = z
		goto b
	}
	m.StepsLeft = a - 1
	bJ = Fn8238(m, r, 8795922)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		k = -2
		goto b
	}
	m.StepsLeft = a - 1
	bL = Fn8238(m, r, 8832266)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto N
	}
	ad = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if ad != 0 {
		goto O
	}
r:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8450283)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 150, ak, ak)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	L = 0
s:
	if L <= 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	al = Fn6568(m, bY)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	switch al - 23 {
	case 0:
		goto P
	case 1:
		am = al
		goto t
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8551139)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 113, an, an)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	Fn6639(m, f, 13249164)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ao = 0
Q:
	if ao != 0 {
		goto R
	}
	ar = 120
S:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8410847)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, ar, as, as)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
m:
	m.StepsLeft = a - 1
	Fn6340(m, 0)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7981(m, g)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	s = 0
u:
	if s == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if at == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(b, uint32(at)))
	ch = *(*int32)(unsafe.Add(b, uint32(N)+20))
	ci = *(*int32)(unsafe.Add(b, uint32(N)+16))
	l = ci
	O = ch
	au = d
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		goto v
	}
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(N)+8)))
	if cj&4 != 0 {
		goto V
	}
	ck = *(*int32)(unsafe.Add(b, uint32(l)+20))
	A = ck
	av = l + 24
W:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(l)+8)))
	if aw != 6 {
		goto X
	}
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(t)+4)))
	if cm&64 != 0 {
		h = t
		goto w
	}
	cn = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(t))) = cn + 1
	h = t
w:
	if A != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = h + 16
	m.StepsLeft = a - 1
	cq = Fn6342(m, i, 8965463, c)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ay = cq
Z:
	az = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if az&64 != 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(b, uint32(h)))
	aA = cs - 1
	*(*int32)(unsafe.Add(b, uint32(h))) = aA
	if aA != 0 {
		goto f
	}
	if az&128 != 0 {
		goto aa
	}
	m.StepsLeft = a - 1
	Fn4966(m, h)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
f:
	if ay < 0 {
		goto x
	}
ab:
	l = av
	O = O - 1
	au = A
	goto U
E:
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	aO = *(*int32)(unsafe.Add(b, uint32(C)+8))
	aP = *(*int32)(unsafe.Add(b, uint32(C)+16))
	aQ = *(*int32)(unsafe.Add(b, uint32(C)+20))
	y = aP
	D = aQ
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(y+8))))
	if aR == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	E = Fn11806(m, y, c+79, 3, 1, 0)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if E == 0 {
		goto z
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+79)))
	if aT != 0 {
		F = E
		goto A
	}
	m.StepsLeft = a - 1
	Q = Fn7803(m, E)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if Q != 0 {
		F = Q
		goto A
	}
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
z:
	u = 0
	goto c
y:
	y = y + (aO<<1&8 ^ 24)
	D = D - 1
	goto ac
A:
	m.StepsLeft = a - 1
	aW = Fn6261(m, e, F)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 < aW {
		goto y
	}
	m.StepsLeft = a - 1
	Fn7802(m, F)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto z
j:
	m.StepsLeft = a - 1
	a3 = Fn6261(m, e, H)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 < a3 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn7802(m, H)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	u = d
	goto c
G:
	I = 0
	m.StepsLeft = a - 1
	Fn18325(m, I, 2, 8535298, I)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	u = I
	goto c
H:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8410847)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	V = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 524321, V, V)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	s = 0
	goto u
n:
	bl = *(*int32)(unsafe.Add(b, uint32(g)+20))
	Y = *(*int32)(unsafe.Add(b, uint32(bl+X)))
	m.StepsLeft = a - 1
	bm = Fn8565(m, p)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(b, uint32(Y)+12)) = p
	*(*int32)(unsafe.Add(b, uint32(Y)+16)) = g + 24
	J = 1
	goto o
I:
	X = 8
	goto n
ad:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8535064)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 144, Z, Z)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	J = 0
	goto o
J:
	ar = 121
	goto S
p:
	if T&4096 == 0 {
		goto ae
	}
af:
	s = g
	goto u
K:
	aa = -1
	goto L
b:
	L = k
	goto s
g:
	ai = 0
	aj = *(*int32)(unsafe.Add(b, uint32(j)+112))
	*(*int32)(unsafe.Add(b, uint32(j)+112)) = aj + 1
	if base.B2i32(ai < aj) == 0 {
		k = ai
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = j
	L = 1
	goto s
N:
	ac = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if ac == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	bN = Fn6558(m, 6)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bP = Fn8025(m, ac, bN, 5, 0)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP <= 0 {
		k = 0
		goto b
	}
	goto g
ag:
	m.StepsLeft = a - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, 2, 0, f)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if af == -2 {
		goto r
	}
	if 0 < af {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ag = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, ag, 8450283)
	b = m.M
	a = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 149, ah, ah)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	k = ag
	goto b
O:
	ae = *(*int32)(unsafe.Add(b, uint32(ad)+92))
	if ae != 0 {
		goto ag
	}
	goto r
t:
	b0 = *(*int32)(unsafe.Add(b, uint32(g)+20))
	b1 = *(*int32)(unsafe.Add(b, uint32(b0+am)))
	m.StepsLeft = a - 1
	b2 = Fn6261(m, b1, f)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = g + 24
	ao = f
	goto Q
P:
	am = 4
	goto t
R:
	ap = q + 1
	if e == 0 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(e)))
	aq = b8
ai:
	if ap < aq {
		q = ap
		goto M
	}
	goto p
ah:
	aq = -1
	goto ai
ae:
	m.StepsLeft = a - 1
	b9 = Fn11989(m, g, o, T)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto m
	}
	goto af
T:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	v = p
	n = e
	w = i
	x = d
	goto d
h:
	v = p
	n = e
	w = i
	x = s
	goto d
x:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto h
v:
	aB = 0
	m.StepsLeft = a - 1
	cu = Fn6329(m, o, 1, aB, aB)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(b, uint32(c)+100))
	m.StepsLeft = a - 1
	cx = Fn11987(m, i, s, o, cw)
	b = m.M
	a = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto h
V:
	A = au
	av = l + 16
	goto W
X:
	if aw == 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	ax = Fn4704(m, l)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ax != 0 {
		h = ax
		goto w
	}
	goto h
Y:
	P = 16
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h + P
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = A + P
	m.StepsLeft = a - 1
	co = Fn6342(m, i, 8964517, c+P)
	b = m.M
	a = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ay = co
	goto Z
aa:
	m.StepsLeft = a - 1
	Fn18598(m, h)
	b = m.M
	a = m.StepsLeft
	goto f
F:
	m.StepsLeft = a - 1
	Fn6264(m, n, 3584)
	b = m.M
	a = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn12197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, q, e, aX, ac, ad, aY, ae, af, ag, Q, aZ, a0, a1, a2, ah int32
	var a3, l, a4, s, a5, r, a6, a7, a8, a9, H, z, t, A, I, ai int32
	var R, aj, ak, ba, al, J, c, i, am, B, S, T, bb, bc, bd, an int32
	var ao, ap, be, bf, bg, bh, aq, bi, bj, bk, ar, bl, bm, bn, as, bo int32
	var d, bp, at, au, K, j, C, bq, U, br, bs, av, bt, bu, bv, u int32
	var bw, bx, v, by, bz, aw, ax, bA, bB, bC, bD, ay, bE, az, bF, aA int32
	var bG, aB, bH, bI, k, D, L, V, aC, aD, bJ, bK, bL, aE, bM, W int32
	var h, bN, aF, aG, bO, bP, bQ, N, bR, aH, aI, aJ, bS, X, aK, bT int32
	var aL, bU, aM, aN, bV, bW, bX, bY, f, Y, O, Z, bZ, b0, b1, aa int32
	var n, b2, b3, E, b4, b5, w, b6, aO, aP, aQ, aR, b7, b8, F, aS int32
	var b9, o, g, aT, P, x, G, ca, cb, aU, cc, p, cd, ce, ab, aV int32
	var aW int64
	_ = bi
	y = 0
	q = m.G0
	e = q + -64
	m.G0 = e
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ac == y {
		ae = y
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn12155(m, ac, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ad != 0 {
		ae = ad
		goto h
	}
	aV = 0
u:
	m.G0 = e - -64
	m.StepsLeft = b
	return aV
h:
	af = 0
	*(*int32)(unsafe.Add(a, _consts[92])) = af
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	Q = aX + 1
	if ag|base.B2i32(32 < uint32(Q)) == af {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	ah = Fn12140(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if ah != 0 {
		l = ah
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	ab = 0
j:
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(ag)
	aV = ab
	goto u
a:
	m.StepsLeft = b
	return 0
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = l + 56
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = l1 + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	a8 = Fn12144(m, a5, r, a6, 0, (a4^-1)<<11&1073741824, l, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	H = l4
	z = 0
	t = a8
	A = y
	I = y
	ai = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = A + r
	aj = 0
	if base.B2i32(H == aj)|base.B2i32(t < aj) != 0 {
		goto x
	}
	if t == 0 {
		goto y
	}
	al = t
z:
	J = 1 - H
	c = z
	i = al
	am = A
	B = I
	S = ai
	T = R
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bb) < uint32(bc) {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bd + 1
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	ap = Fn4543(m, i+base.B2i32(ao != 0))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	m.StepsLeft = b - 1
	bf = Fn12157(m, ap, r, s, ae, Q, i, ao, l6)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == -1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q + -16
	aq = q + -32
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = aq
	m.StepsLeft = b - 1
	bi = Fn3238(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, aq)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	if ar != 6 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	d = bl
E:
	if d == 0 {
		o = c
		g = i
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = bp + 24
	au = B - am + an
	aW = base.I64_extend_i32_u(at) + base.I64_extend_i32_u(au)
	if uint64(aW) < 4294967296 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	m.StepsLeft = b - 1
	Fn4501(m, aB, 8905009, e)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aZ = 1
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, _consts[96]))
	l = a0
	goto i
c:
	cd = *(*int32)(unsafe.Add(a, _consts[96]))
	if l == cd {
		ab = p
		goto j
	}
	m.StepsLeft = b - 1
	Fn12141(m, l)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ab = p
	goto j
k:
	G = 0
	if x == G {
		p = G
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if ca&64 != 0 {
		p = G
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = cb - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		p = G
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, x)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	p = G
	goto c
b:
	if g != -36 {
		goto G
	}
	P = 5
f:
	*(*int32)(unsafe.Add(a, _consts[92])) = P
	x = o
	goto k
g:
	if f == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = b1 - Y
	n = aa + O
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b2&64 != 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b3 != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	E = Fn5019(m, f, 1, n, 24)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = n
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = b5 & -513
	F = E
m:
	aS = F + 16
	if aa != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+n))) = uint8(b9)
	p = F
	goto c
x:
	if t == -1 {
		f = z
		Y = A
		O = I
		Z = R
		goto g
	}
	if H != 0 {
		o = z
		g = t
		goto b
	}
	f = z
	Y = A
	O = I
	Z = R
	goto g
y:
	ak = 0
	m.StepsLeft = b - 1
	Fn18325(m, ak, 8, 8488572, ak)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	al = Q
	goto z
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	bW = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	bX = Fn12144(m, bV, r, aM, aN, 1073741824, l, bW)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	H = 0 - J
	z = k
	t = bX
	A = h
	I = W
	ai = D
	goto w
K:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = bU
	aN = h
	goto n
L:
	if base.B2i32(N != -1)&base.B2i32(aF != 1) != 0 {
		o = k
		g = N
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aJ) <= uint32(h) {
		f = k
		Y = h
		O = W
		Z = aG
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if bS&8 != 0 {
		goto M
	}
	aL = 1
N:
	aM = aJ
	aN = aL + h
	goto n
B:
	*(*int32)(unsafe.Add(a, _consts[92])) = 1
	x = c
	goto k
C:
	m.StepsLeft = b - 1
	Fn4682(m, q+-32)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	o = c
	g = i
	goto b
o:
	m.StepsLeft = b - 1
	Fn4682(m, q+-16)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = as
	goto E
O:
	m.StepsLeft = b - 1
	bm = Fn4704(m, q+-16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	as = bm
	goto o
D:
	if ar != 0 {
		goto O
	}
	as = 0
	goto o
d:
	L = r + an - T
	if 0 < L {
		goto P
	}
	V = B
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aC != 0 {
		goto R
	}
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bK&64 != 0 {
		goto p
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = bL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
p:
	W = bJ + V
	h = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if h != bN {
		goto K
	}
	aF = J + 1
	aG = h + r
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bQ = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	N = Fn12144(m, bO, r, bP, h, -1073741816, l, bQ)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aH = 0
	if J != 0 {
		goto T
	}
	aI = aH
U:
	if aI != 0 {
		J = aF
		c = k
		i = N
		am = h
		B = W
		S = D
		T = aG
		goto A
	}
	goto L
q:
	k = v
	D = j
	goto d
e:
	o = 0
	g = i
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 24
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	m.StepsLeft = b - 1
	Fn4501(m, 1, 8905009, q+-48)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	K = base.I32_wrap_i64(aW) - 24
	if uint32(K) < uint32(S) {
		k = c
		D = S
		goto d
	}
	if 2147483636 <= uint32(K) {
		goto V
	}
	j = K << 1
	if c == 0 {
		goto W
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bu&64 != 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	u = Fn5031(m, c, 1, j, 24)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	bx = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bx & -513
	k = u
	D = j
	goto d
W:
	m.StepsLeft = b - 1
	C = Fn5026(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if C != 0 {
		goto X
	}
	U = 0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if br&64 != 0 {
		o = U
		g = i
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	av = bs - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		o = U
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	o = U
	g = i
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	k = C
	D = j
	goto d
s:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bC&64 != 0 {
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = bD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
t:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az&64 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto e
	}
	if az&128 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
r:
	m.StepsLeft = b - 1
	v = Fn5026(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if v == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = bz + 1
	if aw != 0 {
		goto Z
	}
aa:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bA&64 != 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bB - 1
	goto q
Z:
	ax = 16
	base.MemoryCopy(m, v+ax, c+ax, aw)
	goto aa
Y:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
P:
	if L != 0 {
		goto ab
	}
ac:
	V = L + B
	goto Q
ab:
	base.MemoryCopy(m, k+B+16, T, L)
	goto ac
R:
	aD = 16
	base.MemoryCopy(m, k+V+aD, d+aD, aC)
	goto S
T:
	aI = base.B2i32(aH <= N)
	goto U
M:
	X = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = X + 1
	bT = int32(*(*int8)(unsafe.Add(a, uint32(X+(h+(l1+17))))))
	if bT < -64 {
		X = aK
		goto ad
	}
	aL = aK
	goto N
H:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bZ&64 != 0 {
		p = l1
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b0 + 1
	p = l1
	goto c
l:
	m.StepsLeft = b - 1
	w = Fn5014(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(n) < uint32(aO) {
		goto ae
	}
	aP = aO
af:
	aQ = aP + 1
	if aQ != 0 {
		goto ag
	}
ah:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b7&64 != 0 {
		F = w
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 - 1
	F = w
	goto m
ae:
	aP = n
	goto af
ag:
	aR = 16
	base.MemoryCopy(m, w+aR, f+aR, aQ)
	goto ah
I:
	base.MemoryCopy(m, aS+O, Z, aa)
	goto J
ai:
	if uint32(g+23) < 21 {
		goto aj
	}
	aT = 1
ak:
	P = aT
	goto f
G:
	if g == -47 {
		P = 2
		goto f
	}
	if g != -53 {
		goto ai
	}
	P = 3
	goto f
aj:
	aT = 4
	goto ak
}
func Fn13907(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aQ, c, o, l, aR, p, aS, z, aT, ah, q, aU, h, n, i int32
	var aV, ai, aW, aX, aj, aY, aZ, a0, ak, a1, a2, a3, A, a4, a5, a6 int32
	var al, f, e, j, k, am, a7, a8, a9, ba, bb, bc, bd, be, an, bf int32
	var bg, bh, bi, ao, bj, bk, ap, bl, bm, g, bn, bo, bp, aq, B, bq int32
	var br, ar, C, as, bs, at, bt, au, bu, bv, bw, bx, by, av, D, aw int32
	var E, F, G, r, ax, H, I, ay, az, aA, aB, aC, aD, aE, J, bz int32
	var bA, bB, bC, aF, bD, bE, bF, bG, bH, bI, aG, bJ, K, s, t, u int32
	var bK, bL, aH, L, aI, aJ, bM, v, w, aK, bN, N, O, aL, P, Q int32
	var R, x, aM, S, T, bO, bP, bQ, U, bR, bS, bT, bU, bV, bW, V int32
	var bX, aN, y, bY, bZ, b0, b1, b2, W, b3, b4, b5, b6, b7, b8, X int32
	var b9, ca, cb, cc, cd, ce, Y, cf, cg, ch, ci, cj, ck, Z, cl, cm int32
	var cn, co, cp, cq, aa, cr, cs, ct, cu, cv, cw, aO, cx, cy, cz, cA int32
	var cB, cC, cD, cE, ab, cF, cG, cH, cI, cJ, cK, ac, cL, cM, ad, cN int32
	var cO, ae, cP, cQ, cR, cS, cT, cU, af, cV, cW, cX, cY, cZ, c0, aP int32
	var c1, c2, d int32
	ag = 0
	aQ = m.G0
	c = aQ - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	z = m.T0[aS].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if z < 0 {
		goto m
	}
	ah = (l - aR) >> 3
	if z < ah {
		goto n
	}
	q = ah
o:
	if q == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aU != 0 {
		goto c
	}
	h = l1 + 248
	n = l1 + 152
	i = l1 + 200
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if aV == 0 {
		goto p
	}
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(al) {
		goto r
	}
	f = al
	e = 0
	j = ag
	k = ag
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = f + 3
	if uint32(l) <= uint32(am) {
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	switch a7 {
	case 0, 9, 10, 12, 13, 32, 37, 40, 41, 47, 60, 62, 91, 93, 123, 125:
		goto t
	default:
	}
d:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bd].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l) <= uint32(an) {
		goto u
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bf != 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bg != 47 {
		s = e
		t = j
		u = k
		goto f
	}
	if uint32(l) <= uint32(f+2) {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bj].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ao) <= uint32(ap) {
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 9 < uint32((bl-48)&255) {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	g = m.T0[bm].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if g < 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = aq + 1
	if g < ao-B {
		goto v
	}
g:
	if bi != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 3
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	goto c
a:
	m.StepsLeft = b
	return
m:
	d = 3
	goto b
n:
	q = z
	goto o
p:
	ai = q + 6
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.StepsLeft = b - 1
	aj = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, i, ai, o)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aj != 0 {
		d = aj
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.StepsLeft = b - 1
	ak = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, n, ai, o)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ak != 0 {
		d = ak
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	A = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, h, 4, o)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	if A != 0 {
		d = A
		goto b
	}
	goto q
r:
	d = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = v
	if aK&255 != 0 {
		goto w
	}
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	m.StepsLeft = b - 1
	ab = m.T0[cE].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, 0, cB, cD)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	if ab != 0 {
		d = ab
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	m.StepsLeft = b - 1
	ac = m.T0[cK].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, 1, cH, cJ)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	if ac != 0 {
		d = ac
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	m.StepsLeft = b - 1
	ad = m.T0[cM].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, 0, 8635515, 8)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	if ad != 0 {
		d = ad
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	m.StepsLeft = b - 1
	ae = m.T0[cO].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, 0, c+4, 5)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	if ae != 0 {
		d = ae
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	m.StepsLeft = b - 1
	af = m.T0[cU].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, v, cR, cT)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	if af != 0 {
		d = af
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	m.StepsLeft = b - 1
	aP = m.T0[c0].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, v, cX, cZ)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if aP != 0 {
		d = aP
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	*(*int32)(unsafe.Add(a, uint32(l1)+148)) = c2 + 1
	goto c
e:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = bM
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
	goto e
x:
	if L != 0 {
		v = L
		w = aI
		aK = aJ
		goto i
	}
	d = 3
	goto b
j:
	goto x
t:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch a8 - 100 {
	case 0:
		goto y
	case 1:
	default:
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bb != 110 {
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bc == 100 {
		L = e
		aI = j
		aJ = k
		goto j
	}
	goto d
y:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if a9 != 101 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if base.B2i32(e == 0)|base.B2i32(ba != 102) != 0 {
		goto d
	}
	v = e
	w = j
	aK = k
	goto i
u:
	d = 3
	goto b
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(aH) < uint32(l) {
		f = aH
		e = s
		j = t
		k = u
		goto s
	}
	L = s
	aI = t
	aJ = u
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + aq + 1
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bq != 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if br != 0 {
		s = e
		t = j
		u = k
		goto f
	}
	ar = 1
	C = f + ar
	as = an - C
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	m.StepsLeft = b - 1
	at = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, e, C, as+ar)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = at
	if at != 0 {
		goto e
	}
	au = e << 2
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	bv = *(*int32)(unsafe.Add(a, uint32(au+bu)))
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(as+bv))) = uint8(bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bx == 46 {
		goto z
	}
	aB = j
	aC = k
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	aE = 0
	if base.B2i32(aD < aE)|base.B2i32(q+5 <= e) == aE {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	m.StepsLeft = b - 1
	aG = m.T0[bI].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, e, B, g)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	K = aG
C:
	if K != 0 {
		goto e
	}
	s = e + base.B2i32(K == 0)
	t = aB
	u = aC
	goto f
z:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	av = *(*int32)(unsafe.Add(a, uint32(by+au)))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if base.B2i32(D == 0)|base.B2i32(D != aw) != 0 {
		H = D
		I = aw
		goto k
	}
	E = 8635516
	F = av + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if r == 0 {
		H = r
		I = G
		goto k
	}
	ax = 1
	if r == G {
		E = E + ax
		F = F + ax
		goto D
	}
	H = r
	I = G
k:
	ay = H - I
	if ay != 0 {
		goto E
	}
	az = 1
F:
	if ay != 0 {
		goto G
	}
	aA = e
H:
	aB = aA
	aC = az
	goto A
E:
	az = k
	goto F
G:
	aA = j
	goto H
B:
	if uint32(g) <= uint32(aD) {
		goto h
	}
	m.StepsLeft = b - 1
	J = Fn13705(m, o, B, g, c+12)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bA != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	m.T0[bB].(func(*base.Module, int32, int32, int32))(m, J, g, 4330)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	m.StepsLeft = b - 1
	bE = m.T0[bD].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, e, J+aF, g-aF)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	m.StepsLeft = b - 1
	Fn13604(m, o, J)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = bH
	goto C
w:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	N = *(*int32)(unsafe.Add(a, uint32(bN)))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(O == 0)|base.B2i32(O != aL) != 0 {
		S = O
		T = aL
		goto l
	}
	P = 8635516
	Q = N + 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if x == 0 {
		S = x
		T = R
		goto l
	}
	aM = 1
	if x == R {
		P = P + aM
		Q = Q + aM
		goto I
	}
	S = x
	T = R
l:
	if S-T == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	m.StepsLeft = b - 1
	U = m.T0[bQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, 0, N, bP)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	if U != 0 {
		d = U
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	m.StepsLeft = b - 1
	V = m.T0[bW].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, 1, bT, bV)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	if V != 0 {
		d = V
		goto b
	}
	aN = 2
	y = w << (uint(aN) % 32)
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	bZ = *(*int32)(unsafe.Add(a, uint32(y+bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+y)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	m.StepsLeft = b - 1
	W = m.T0[b2].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, aN, bZ, b1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	if W != 0 {
		d = W
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+y)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+y)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	m.StepsLeft = b - 1
	X = m.T0[b8].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, 3, b5, b7)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	if X != 0 {
		d = X
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	m.StepsLeft = b - 1
	Y = m.T0[ce].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, w, cb, cd)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	if Y != 0 {
		d = Y
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	m.StepsLeft = b - 1
	Z = m.T0[ck].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, w, ch, cj)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	if Z != 0 {
		d = Z
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	m.StepsLeft = b - 1
	aa = m.T0[cq].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, 0, cn, cp)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	if aa != 0 {
		d = aa
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	m.StepsLeft = b - 1
	aO = m.T0[cw].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, 0, ct, cv)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aO != 0 {
		d = aO
		goto b
	}
	goto c
	goto c
}
func Fn14338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, q, S, d, bf, bg, K, r, T, bh, bi, A, bj, bk, U, V int32
	var W, X, Y, c, L, Z, bl, bm, aa, ab, N, ac, B, ad, ae, af int32
	var ag, ah, ai, bn, bo, bp, bq, aj, ak, f, k, br, bs, bt, bu, bv int32
	var al, bw, bx, by, bz, O, am, an, w, bA, bB, ao, ap, bC, bD, aq int32
	var ar, as, bE, at, bF, au, bG, av, aw, l, ax, bH, bI, bJ, bK, ay int32
	var bL, bM, az, aA, bN, bO, bP, bQ, aB, aC, g, n, bR, bS, bT, bU int32
	var bV, aD, bW, bX, bY, bZ, P, aE, aF, aG, aH, aI, aJ, aK, C, D int32
	var aL, b0, b1, aM, s, u, aN, aO, aP, aQ, b2, e, aR, x, b3, Q int32
	var b4, aS, b5, aT, b6, o, y, t, b7, b8, b9, ca, cb, aU, cc, aV int32
	var aW, h, p, cd, ce, cf, cg, ch, aX, ci, cj, ck, cl, E, aY, aZ int32
	var a0, a1, a2, a3, a4, cm, cn, a5, F, co, cp, i, a6, v, cq, a7 int32
	var a8, cr, a9, cs, ba, ct, cu, bb, G, H, cv, cw, bc, cx, cy, cz int32
	var I, R, cA, cB, cC, j, cD, z, bd, J int32
	be = m.G0
	q = be - 16
	m.G0 = q
	if 100 < uint32(l4) {
		J = 8
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if S == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = bf + bg
	r = K
	T = S
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	A = bh | bi<<8
	if uint32(A) <= uint32(l1) {
		goto s
	}
t:
	U = T - 1
	if U != 0 {
		r = r + 8
		T = U
		goto r
	}
a:
	if l4 != 0 {
		goto u
	}
	bd = 157
v:
	J = bd
i:
	m.G0 = q + 16
	m.StepsLeft = b
	return J
w:
	V = 8
	W = *(*int32)(unsafe.Add(a, uint32(r+4)))
	X = 16711935
	Y = base.I32_rotr(W&X, V) | base.I32_rotr(W, int32(24))&X
	if uint32(d-K) < uint32(Y) {
		J = V
		goto i
	}
	c = Y + K
	L = c + 8
	if uint32(d) < uint32(L) {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ab = 8
	switch (aa<<(uint(ab)%32)|int32(uint32(aa)>>(uint(ab)%32)))&65535 - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4, 18:
		goto B
	default:
		goto a
	}
C:
	goto w
s:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	if uint32(l1) <= uint32(bj|bk<<8) {
		goto C
	}
	goto t
c:
	if uint32(u) < uint32(s) {
		goto a
	}
	aN = 8
	aO = bl<<(uint(aN)%32) | bm
	aP = 16711935
	aQ = s + (base.I32_rotr(Z, int32(24))&aP | base.I32_rotr(Z&aP, aN))
	b2 = m.G0
	e = b2 - 16
	m.G0 = e
	aR = 6
	x = u - s
	if x == 0 {
		z = aR
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(b3) < uint32(x+aQ) {
		z = aR
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aS = Fn13677(m, Q, b4+aQ)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto d
	}
	if aS != 0 {
		z = aS
		goto e
	}
	m.StepsLeft = b - 1
	aT = Fn13684(m, Q, x, e+8)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto d
	}
	if aT != 0 {
		z = aT
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	y = o + x
	switch aO - 1 {
	case 0, 1, 7, 16:
		goto D
	default:
	case 4:
		goto f
	case 5, 6, 8, 17:
		goto E
	case 18:
		j = 7
		goto b
	}
F:
	j = 8
b:
	m.StepsLeft = b - 1
	Fn13686(m, Q, e+8)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto d
	}
	z = j
e:
	m.G0 = e + 16
	J = z
	goto i
B:
	if uint32(d) < uint32(c+24) {
		goto a
	}
	aA = 12
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c + aA
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	aB = q + aA
	aC = 6
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(d) < uint32(g+5) {
		P = aC
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(bS)
	bT = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(bT)
	bU = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(bV)
	aD = g + 8
	if uint32(d) < uint32(aD) {
		P = aC
		goto k
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	*(*uint16)(unsafe.Add(a, uint32(n)+10)) = uint16(bW)
	bX = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(bX)
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bZ)
	*(*uint16)(unsafe.Add(a, uint32(n)+14)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD
	P = 0
k:
	if P != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 16711935
	aH = base.I32_rotr(aF&aG, int32(8)) | base.I32_rotr(aF, int32(24))&aG
	aI = 1
	aJ = aE + 4
	if uint32((d-aJ)>>(uint(aI)%32)) <= uint32(aH-aI) {
		goto a
	}
	aK = bP<<24 + bO<<16 + bN<<8 + bQ
	C = aJ
	D = 0
	aL = aH
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if l1 != b0|b1<<8 {
		goto H
	}
	s = 0 - D
	u = aK - D
	goto c
A:
	ar = c + 12
	if base.B2i32(uint32(d) < uint32(ar))|base.B2i32(uint32(d) < uint32(c+16)) != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	at = bE << 8
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	au = bF << 16
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	av = bG << 24
	aw = 1
	if uint32((d-ar)>>2-aw) <= uint32(as|(at|(au|av))-aw) {
		goto a
	}
	l = c
	ax = au + av + at + as
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l+13))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l+12))))
	if l1 == bH|bI<<8 {
		goto J
	}
	az = ax - 1
	if az != 0 {
		l = l + 4
		ax = az
		goto I
	}
	goto a
z:
	w = L + (l1-A)<<1
	if uint32(d) < uint32(w+4) {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ao = 8
	ap = bA | bB<<(uint(ao)%32)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	aq = bC | bD<<(uint(ao)%32)
	if ap != aq {
		s = ap
		u = aq
		goto c
	}
	goto a
y:
	if uint32(d) < uint32(c+20) {
		goto a
	}
	ai = 12
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c + ai
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	aj = q + ai
	ak = 6
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(d) < uint32(f+5) {
		O = ak
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(bs)
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bt)
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bv)
	al = f + 8
	if uint32(d) < uint32(al) {
		O = ak
		goto l
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	*(*uint16)(unsafe.Add(a, uint32(k)+10)) = uint16(bw)
	bx = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bz)
	*(*uint16)(unsafe.Add(a, uint32(k)+14)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(aj))) = al
	O = 0
l:
	if O != 0 {
		goto a
	}
	am = bp<<16 | bq<<24 | bo<<8 | bn
	an = am * (l1 - A)
	s = an
	u = an + am
	goto c
x:
	N = L + (l1-A)<<2
	if uint32(d) < uint32(N+8) {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	B = 16711935
	ad = 8
	ae = 24
	af = base.I32_rotr(ac&B, ad) | base.I32_rotr(ac, ae)&B
	ag = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ah = base.I32_rotr(ag&B, ad) | base.I32_rotr(ag, ae)&B
	if af != ah {
		s = af
		u = ah
		goto c
	}
	goto a
J:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+19))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l+18))))
	ay = 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l+15))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l+14))))
	s = bL | bM<<(uint(ay)%32)
	u = bJ | bK<<(uint(ay)%32)
	goto c
H:
	aM = aL - 1
	if aM != 0 {
		C = C + 2
		D = D - aK
		aL = aM
		goto G
	}
	goto a
d:
	m.StepsLeft = b
	return 0
g:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if co == 0 {
		goto K
	}
L:
	if l5 != 0 {
		goto M
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	cB = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, cA, y, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto d
	}
	j = cB
	goto b
m:
	F = 9227
	goto g
N:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = cn + 1
	if uint32(y) < uint32(a5) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a5
	goto m
f:
	F = 9226
	goto g
n:
	aY = 9225
	switch aO - 1 {
	case 0, 5:
		F = aY
		goto g
	case 1, 6:
		goto P
	default:
		goto F
	case 4:
		goto f
	case 7:
		goto N
	case 8:
		goto m
	case 16, 17:
		j = 7
		goto b
	}
E:
	aV = e + 12
	aW = 6
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(y) < uint32(h+5) {
		E = aW
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ce)
	cf = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(cf)
	cg = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p)+8)) = uint16(ch)
	aX = h + 8
	if uint32(y) < uint32(aX) {
		E = aW
		goto o
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	*(*uint16)(unsafe.Add(a, uint32(p)+10)) = uint16(ci)
	cj = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(cj)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cl)
	*(*uint16)(unsafe.Add(a, uint32(p)+14)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX
	E = 0
o:
	if E != 0 {
		j = E
		goto b
	}
	goto n
D:
	if !(uint32(x) < 5) {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		b7 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(b7)
		b8 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
		*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(b8)
		b9 = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
		*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(b9)
		ca = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
		*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ca)
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
		*(*uint16)(unsafe.Add(a, uint32(t)+8)) = uint16(cb)
		aU = 0
		*(*int32)(unsafe.Add(a, uint32(t)+10)) = aU
		*(*uint16)(unsafe.Add(a, uint32(t)+14)) = uint16(aU)
		cc = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cc)
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + 5
		goto n
	}
	j = 6
	goto b
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+2)))
	a2 = 7
	a3 = 3
	a4 = int32(uint32(a1+a2)>>(uint(a3)%32)) * a0
	if uint32(a4) <= uint32(int32(uint32(a0*a1+a2)>>(uint(a3)%32))) {
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a4 == y-cm {
		F = aY
		goto g
	}
	goto f
O:
	j = 0
	goto b
K:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if cp != 0 {
		goto Q
	}
	R = 6
R:
	if R != 0 {
		j = R
		goto b
	}
	goto L
Q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+2)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
	a7 = 3
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if base.I32_popcnt(a8) != 1 {
		I = a7
		goto j
	}
	switch base.I32_ctz(a8) {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
		I = a7
	case 5:
		goto W
	}
j:
	R = I
	goto R
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	if l5 != 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+84))
	m.StepsLeft = b - 1
	bc = Fn13629(m, cw)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	if bc != 0 {
		I = bc
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cy == 0 {
		goto p
	}
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(cz)
p:
	I = 0
	goto j
q:
	G = bb
	H = 256
	goto h
W:
	cu = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cu)
	bb = v << 2
	goto q
V:
	ct = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ct)
	bb = v
	goto q
U:
	cs = 4
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cs)
	ba = 1
	G = int32(uint32(v+ba) >> (uint(ba) % 32))
	H = 16
	goto h
T:
	a9 = 3
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(a9)
	G = int32(uint32(v+a9) >> 2)
	H = 4
	goto h
S:
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(cr)
	G = int32(uint32(v+7) >> 3)
	H = 2
	goto h
M:
	j = 0
	goto b
u:
	bd = 21
	goto v
}
func Fn14429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cg, c, i, Y, ch, ci, cj, ck, cl, Z, B, cm, aH, aa, cn int32
	var r, ab, s, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ac, t, aR, aS int32
	var aT, aU, aV, aW, aX, aY, ad, ae, aZ, co, k, cp, a0, a1, cq, l int32
	var a2, cr, cs, n, ct, d, af, a3, o, cu, cv, a4, a5, a6, a7, a8 int32
	var f, a9, ag, ba, bb, p, cw, cx, C, u, cy, cz, cA, v, bc, x int32
	var j, cB, bd, be, cC, cD, bf, cE, cF, cG, bg, D, e, cH, cI, cJ int32
	var cK, cL, cM, bh, cN, bi, cO, bj, cP, cQ, cR, cS, bk, cT, bl, cU int32
	var ah, cV, bm, bn, cW, cX, cY, cZ, w, bo, bp, E, c0, bq, ai, br int32
	var bs, bt, c1, bu, bv, F, aj, c2, c3, bw, c4, ak, c5, bx, by, bz int32
	var c6, al, am, an, G, bA, bB, H, I, ao, bC, ap, bD, c7, J, bE int32
	var aq, c8, ar, bF, c9, K, bG, as, da, L, bH, bI, at, bJ, bK, N int32
	var au, av, aw, ax, bL, db, O, bM, ay, dc, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, az, b3, dd, aA, y, P int32
	var Q, z, R, b4, de, df, b5, dg, dh, S, T, aB, di, b6, dj, aC int32
	var aD, U, V, b7, W, b8, b9, aE, ca, dk, dl, dm, cb, dn, g, h int32
	var X, aF, cc, cd, ce, cf, A, do, aG, dp, dq int64
	_, _, _ = c8, da, dc
	q = 0
	cg = m.G0
	c = cg - 48
	m.G0 = c
	if base.B2i32(l0 == q)|base.B2i32(l1 == q) != 0 {
		g = 6
		h = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto r
	}
	Y = 0
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if ch == Y {
		g = Y
		h = c
		goto b
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if ci == 0 {
		g = Y
		h = c
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cj == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ck == 0 {
		g = 20
		h = c
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(cl-33) < 4294967265 {
		g = 6
		h = c
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto t
	}
	B = 0
	if i == B {
		ad = B
		goto c
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if cm == 0 {
		ad = B
		goto c
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aH == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	r = -1
	ab = B
	X = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(cn+ab<<1))))
	if s <= r {
		A = X
		goto g
	}
	aI = aa + s<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if (s-r)&1 == 0 {
		goto v
	}
	aL = r + 1
	aM = aa + aL<<3
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)))
	aP = aN
	aQ = aO
	ac = aL
	aF = (base.I64_extend_i32_s(aN)-base.I64_extend_i32_s(aK))*(base.I64_extend_i32_s(aO)+base.I64_extend_i32_s(aJ)) + X
w:
	if r == s-1 {
		A = aF
		goto g
	}
	t = aa + 12 + ac<<3
	aR = aP
	aS = aQ
	aT = s - ac
	cc = aF
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 4
	cd = int64(*(*int32)(unsafe.Add(a, uint32(t-aU))))
	aV = *(*int32)(unsafe.Add(a, uint32(t+aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(t+8)))
	ce = int64(*(*int32)(unsafe.Add(a, uint32(t))))
	cf = (cd+base.I64_extend_i32_s(aV))*(base.I64_extend_i32_s(aW)-ce) + ((base.I64_extend_i32_s(aS)+cd)*(ce-base.I64_extend_i32_s(aR)) + cc)
	aX = aT - 2
	if aX != 0 {
		t = t + 16
		aR = aW
		aS = aV
		aT = aX
		cc = cf
		goto x
	}
	A = cf
g:
	aY = ab + 1
	if aY != aH {
		r = s
		ab = aY
		X = A
		goto u
	}
	if 0 < A {
		goto y
	}
	if A == 0 {
		goto f
	}
	ae = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aZ
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	m.StepsLeft = b - 1
	k = Fn13649(m, Z, 8, c+44)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a0 != 0 {
		g = a0
		h = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	m.StepsLeft = b - 1
	a1 = Fn13668(m, i, 11338360, k)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if a1 != 0 {
		g = a1
		h = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if cr != 0 {
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = di
	dq = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c))) = dq
	m.StepsLeft = b - 1
	b6 = Fn14430(m, c, k, a2, l)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if b6 != 0 {
		g = b6
		h = c
		goto b
	}
	aC = c
A:
	aD = aC + 40
	U = *(*int32)(unsafe.Add(a, uint32(aD)))
	if U == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if b7 != 0 {
		goto B
	}
	cb = U
C:
	m.StepsLeft = b - 1
	Fn13604(m, V, cb)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
i:
	g = 0
	h = aC
b:
	m.G0 = h + 48
	m.StepsLeft = b
	return g
r:
	g = 20
	h = c
	goto b
s:
	g = 20
	h = c
	goto b
t:
	g = 32
	h = c
	goto b
c:
	ae = ad
	goto h
f:
	ad = 2
	goto c
v:
	aP = aK
	aQ = aJ
	ac = r
	aF = X
	goto w
y:
	ae = 1
	goto h
a:
	m.StepsLeft = b
	return 0
z:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs
	do = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = do
	n = c + 16
	ct = m.G0
	d = ct - 32
	m.G0 = d
	af = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = af
	a3 = 6
	if base.B2i32(k == af)|base.B2i32(l == af) != 0 {
		S = a3
		T = c
		aB = d
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		S = a3
		T = c
		aB = d
		goto j
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a4 != 0 {
		goto D
	}
	f = q
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = 0
	bb = d + 28
	m.StepsLeft = b - 1
	p = Fn13607(m, o, 24, ba, f, ba, bb)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cx != 0 {
		aA = c
		y = d
		P = f
		Q = o
		z = p
		goto k
	}
	C = 0
	m.StepsLeft = b - 1
	u = Fn13607(m, o, 4, C, f, C, bb)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cz != 0 {
		goto d
	}
	if f != 0 {
		goto F
	}
	bz = C
G:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bz
	if a9 <= 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cu != 0 {
		goto H
	}
	al = 0
I:
	am = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ag {
		goto K
	}
L:
	bZ = am + 1
	if bZ != a9 {
		am = bZ
		goto J
	}
d:
	if u == 0 {
		aA = c
		y = d
		P = f
		Q = o
		z = p
		goto k
	}
	b0 = c
	b1 = d
	b2 = f
	az = o
	b3 = p
M:
	m.StepsLeft = b - 1
	Fn13604(m, az, u)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aA = b0
	y = b1
	P = b2
	Q = az
	z = b3
k:
	if z == 0 {
		goto l
	}
	if P != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 97
l:
	dh = *(*int32)(unsafe.Add(a, uint32(y)+28))
	S = dh
	T = aA
	aB = y
j:
	m.G0 = aB + 32
	if S == 0 {
		aC = T
		goto A
	}
	g = S
	h = T
	goto b
D:
	a5 = a4
	a6 = q
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a8 != 0 {
		a5 = a8
		a6 = a7
		goto O
	}
	f = a7
	goto E
F:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = cA
	bc = C
	x = q
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = p + x*24
	if j != 0 {
		goto Q
	}
R:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cB
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = be
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(l)+16)))
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+18)))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cD)
	bf = 0
	m.StepsLeft = b - 1
	cE = Fn13607(m, o, be, bf, bd, bf, d+28)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cE
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cG != 0 {
		goto d
	}
	if v == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bg == 0 {
		goto m
	}
	D = 0
	e = bg
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	switch cH - 1 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
	}
m:
	bt = u + x<<2
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = c1
	bv = bt
W:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	F = bv
	aj = base.B2i32(bu == 1)
n:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	dp = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dp
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c3
	m.StepsLeft = b - 1
	bw = Fn14430(m, d+8, d+20, a2, j)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bw
	if bw != 0 {
		b0 = c
		b1 = d
		b2 = f
		az = o
		b3 = p
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bc
	if aj == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(F)))
	switch c5 - 1 {
	case 0:
		bx = 2
		goto p
	case 1:
		goto X
	default:
	}
o:
	by = x + 1
	if by != f {
		v = c2
		bc = ak
		x = by
		goto P
	}
	bz = ak
	goto G
Q:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aG
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(j))) = aG
	goto R
Y:
	bp = 2
	E = u + x<<(uint(bp)%32)
	c0 = base.B2i32(w <= 0)
	if w <= 0 {
		goto Z
	}
	bq = 1
aa:
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	br = 0
	if ai|base.B2i32(br < w) == br {
		goto ab
	}
	if c0|base.B2i32(ai != 1) != 0 {
		bu = ai
		bv = E
		goto W
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bs
	F = E
	aj = bs
	goto n
e:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if bo != 0 {
		D = w
		e = bo
		goto S
	}
	goto Y
V:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = 64
	cV = base.I32_div_s((bk+cT)*(bl-cU), ah)
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cW = base.I32_div_s((bk+bm)*(bn-bl), ah)
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cZ = base.I32_div_s((cX+bm)*(cY-bn), ah)
	w = D + cV + cW + cZ
	goto e
U:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = 64
	cP = base.I32_div_s((bh+cN)*(bi-cO), bj)
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cS = base.I32_div_s((cQ+bh)*(cR-bi), bj)
	w = D + cP + cS
	goto e
T:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	cM = base.I32_div_s((cI+cJ)*(cK-cL), int32(64))
	w = cM + D
	goto e
Z:
	bq = bp
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	F = E
	aj = 0
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	goto o
X:
	bx = 1
	goto p
H:
	al = -1
	goto I
K:
	an = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = ag*am + an
	if f != 0 {
		goto ad
	}
	bX = al
ae:
	*(*uint8)(unsafe.Add(a, uint32(G+c6))) = uint8(bX)
	bY = an + 1
	if bY != ag {
		an = bY
		goto ac
	}
	goto L
ad:
	if f == 1 {
		goto af
	}
	bB = 0
	H = p + 36
	I = u
	ao = 255
	bC = bB
	ap = bB
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = ao & 255
	c7 = *(*int32)(unsafe.Add(a, uint32(H-24)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c7+G))))
	if uint32(bD) < uint32(J) {
		goto ah
	}
	bE = J
ai:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	c8 = base.B2i32(aq == 1)
	if aq == 1 {
		goto aj
	}
	ar = bE
ak:
	bF = ar & 255
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c9+G))))
	if uint32(bF) < uint32(K) {
		goto al
	}
	bG = K
am:
	as = *(*int32)(unsafe.Add(a, uint32(I+4)))
	da = base.B2i32(as == 1)
	if as == 1 {
		goto an
	}
	L = bG
ao:
	bH = ap & 255
	if uint32(J) < uint32(bH) {
		goto ap
	}
	bI = J
aq:
	if aq == 1 {
		goto ar
	}
	at = ap
as:
	bJ = at & 255
	if uint32(K) < uint32(bJ) {
		goto at
	}
	bK = K
au:
	if as == 1 {
		goto av
	}
	N = at
aw:
	au = bC + 2
	if f&-2 != au {
		H = H + 48
		I = I + 8
		ao = L
		bC = au
		ap = N
		goto ag
	}
	if f&1 == 0 {
		bR = L
		bS = N
		goto ax
	}
	av = L
	aw = au
	ax = N
ay:
	bL = av & 255
	db = *(*int32)(unsafe.Add(a, uint32(p+aw*24)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(db+G))))
	if uint32(bL) < uint32(O) {
		goto az
	}
	bM = O
aA:
	ay = *(*int32)(unsafe.Add(a, uint32(u+aw<<2)))
	dc = base.B2i32(ay == 1)
	if ay == 1 {
		goto aB
	}
	bN = bM
aC:
	bO = ax & 255
	if uint32(O) < uint32(bO) {
		goto aD
	}
	bP = O
aE:
	if ay == 1 {
		goto aF
	}
	bQ = ax
aG:
	bR = bN
	bS = bQ
ax:
	bT = 255
	bU = bS & bT
	bV = bR & bT
	if uint32(bU) < uint32(bV) {
		goto aH
	}
	bW = bV
aI:
	bX = bW ^ al
	goto ae
af:
	bA = 0
	av = 255
	aw = bA
	ax = bA
	goto ay
ah:
	bE = bD
	goto ai
aj:
	ar = ao
	goto ak
al:
	bG = bF
	goto am
an:
	L = ar
	goto ao
ap:
	bI = bH
	goto aq
ar:
	at = bI
	goto as
at:
	bK = bJ
	goto au
av:
	N = bK
	goto aw
az:
	bM = bL
	goto aA
aB:
	bN = av
	goto aC
aD:
	bP = bO
	goto aE
aF:
	bQ = bP
	goto aG
aH:
	bW = bU
	goto aI
N:
	R = z + 12
	b4 = P
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	Fn13604(m, Q, de)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	b5 = b4 - 1
	if b5 != 0 {
		R = R + 24
		b4 = b5
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn13604(m, Q, z)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto l
B:
	W = b7
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if b9 != 0 {
		goto aL
	}
q:
	m.StepsLeft = b - 1
	Fn13604(m, V, W)
	a = m.M
	b = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if b8 != 0 {
		W = b8
		goto aK
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	cb = dm
	goto C
aL:
	aE = b9
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aE)+36))
	m.StepsLeft = b - 1
	Fn13604(m, V, aE)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if ca != 0 {
		aE = ca
		goto aM
	}
	goto q
	goto q
}
func Fn15447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, ct, d, bm, cu, bn, bo, cv, bp, e, bq, c, r, h, br, bs int32
	var cw, cx, cy, f, cz, at, au, B, i, bt, bu, bv, bw, bx, by, C int32
	var cA, av, bz, aw, ax, D, ay, az, cB, bA, bB, bC, aA, aB, E, aC int32
	var aD, cC, aE, bD, aF, aG, s, t, j, aH, cD, bE, bF, cE, F, cF int32
	var aI, cG, cH, G, H, bG, aJ, cI, cJ, cK, cL, I, J, bH, aK, cM int32
	var cN, aL, bI, aM, aN, u, k, bJ, bK, bL, bM, bN, bO, v, aO, K int32
	var aP, cO, bP, bQ, bR, aQ, o, w, aR, aS, L, aT, bS, bT, N, cP int32
	var cQ, O, P, bU, aU, cR, cS, cT, cU, Q, R, bV, aV, cV, cW, S int32
	var bW, cX, cY, bX, aW, bY, bZ, T, cZ, c0, U, V, b0, aX, c1, c2 int32
	var c3, c4, W, X, b1, aY, c5, c6, c7, c8, c9, da, db, Y, aZ, Z int32
	var a0, dc, b2, b3, b4, b5, q, b6, b7, dd, de, a1, l, x, a2, a3 int32
	var y, g, a4, b8, b9, aa, df, dg, ab, ac, ca, a5, dh, di, dj, dk int32
	var ad, ae, cb, a6, dl, dm, af, cc, dn, do, cd, a7, ce, cf, ag, dp int32
	var dq, ah, ai, cg, a8, dr, ds, dt, du, aj, ak, ch, a9, dv, dw, dx int32
	var dy, dz, dA, dB, dC, ci, dD, cj, z, ba, al, bb, dE, ck, bc, dF int32
	var dG, am, an, cl, bd, dH, dI, dJ, dK, ao, ap, cm, be, dL, dM, bf int32
	var bg, cn, co, bh, bi, A, bj, aq, bk, ar, bl, dN, cp, cq, cr, n int32
	var p, cs, dO, dP, dQ, dR int32
	as = 0
	ct = m.G0
	d = ct - 1088
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+1084)) = l2
	*(*int32)(unsafe.Add(b, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = l1
	*(*int64)(unsafe.Add(b, uint32(d)+20)) = 0
	m.StepsLeft = a - 1
	bm = Fn5014(m, l2+18)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = l5
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = l6
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = bm
	bn = bm + 16
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = bn
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = bn + l2 + 1
	bo = d + 816
	cv = l0
	bp = l2
	e = l3
	bq = l4
	c = d
	r = as
	h = as
	br = bo | 4
	bs = d + 812
	cw = 0 - l0
	cx = bo + l0<<2
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bp != 0 {
		goto R
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+36))
	*(*int64)(unsafe.Add(b, uint32(q))) = 94489280513
	b6 = 0
	*(*int32)(unsafe.Add(b, uint32(q)+8)) = b6
	b7 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(q)+12)) = b7 - q - 16
	*(*uint8)(unsafe.Add(b, uint32(b7))) = uint8(b6)
	if bq != 12087632 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if dd == 4 {
		goto h
	}
	de = *(*int32)(unsafe.Add(b, uint32(q)+4))
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = de | 512
h:
	m.G0 = c + 1088
	m.StepsLeft = a
	return q
b:
	m.StepsLeft = a
	return 0
a:
	cs = c + 48
	dO = *(*int32)(unsafe.Add(b, uint32(c)+1084))
	dP = *(*int32)(unsafe.Add(b, uint32(bq)+36))
	m.StepsLeft = a - 1
	m.T0[dP].(func(*base.Module, int32, int32, int32, int32))(m, cs, (n-cs)>>2, c+12, base.B2i32(dO == 0))
	b = m.M
	a = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	dR = *(*int32)(unsafe.Add(b, uint32(c)+1084))
	bp = dR
	r = n
	h = p
	goto Q
S:
	bh = c + 816
	bi = f
	A = c + 48
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi == 0 {
		n = A
		p = h
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, uint32(bh)))
	if uint32(bj) < 16777216 {
		goto U
	}
	cq = bj
V:
	*(*int32)(unsafe.Add(b, uint32(A))) = cq
	cr = A + 4
W:
	bh = bh + 4
	bi = bi - 1
	A = cr
	goto T
X:
	a1 = br
	l = c + 48
	x = 0
	a2 = 1
	a3 = bs
	y = h
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == x {
		goto Z
	}
	g = *(*int32)(unsafe.Add(b, uint32(c+816+x<<2)))
	if 16777216 <= uint32(g) {
		goto aa
	}
	if y != 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	ci = Fn15456(m, g, 12187920, 40, 12188000, 136)
	b = m.M
	a = m.StepsLeft
	if ci == -1 {
		goto ac
	}
	cj = ci
ad:
	z = cj
ae:
	if 16777216 <= uint32(z) {
		goto af
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = z
ag:
	bc = l + 4
ah:
	dF = int32(*(*uint16)(unsafe.Add(b, _consts[100])))
	dG = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	am = dF - 1
	an = dG
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if am < an {
		goto j
	}
	cl = int32(uint32(am+an) >> 1)
	bd = cl & 2147483646
	dH = *(*int32)(unsafe.Add(b, uint32(cl<<2|4)+uint32(_consts[102])))
	if uint32(dH) < uint32(g) {
		goto ai
	}
	dI = *(*int32)(unsafe.Add(b, uint32(bd<<2)+uint32(_consts[102])))
	if uint32(dI) <= uint32(g) {
		goto j
	}
	am = bd - 2
	goto i
R:
	cy = *(*int32)(unsafe.Add(b, uint32(e)+32))
	m.StepsLeft = a - 1
	f = m.T0[cy].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+40, c+1084, c+816, 64, c+44)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	switch cv - 1 {
	case 0:
		goto aj
	case 1:
		goto X
	case 2:
		goto S
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 6:
		goto an
	default:
	}
	aM = cx
	aN = f + cw
	u = c + 48
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aN == 0 {
		n = u
		p = h
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(aM)))
	if uint32(k) < 16777216 {
		goto ap
	}
	bQ = k
aq:
	*(*int32)(unsafe.Add(b, uint32(u))) = bQ
	bR = u + 4
ar:
	aM = aM + 4
	aN = aN - 1
	u = bR
	goto ao
aj:
	aQ = br
	o = c + 48
	w = 0
	aR = 1
	aS = bs
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == w {
		goto at
	}
	L = *(*int32)(unsafe.Add(b, uint32(c+816+w<<2)))
	if 16777216 <= uint32(L) {
		goto au
	}
	if L != 931 {
		goto c
	}
	aT = aS
	bS = aR
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = bS - 1
	if bT <= 0 {
		goto aw
	}
	N = *(*int32)(unsafe.Add(b, uint32(aT)))
	cP = int32(*(*uint16)(unsafe.Add(b, _consts[100])))
	cQ = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	O = cP - 1
	P = cQ
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O < P {
		goto l
	}
	bU = int32(uint32(O+P) >> 1)
	aU = bU & 2147483646
	cR = *(*int32)(unsafe.Add(b, uint32(bU<<2|4)+uint32(_consts[102])))
	if uint32(cR) < uint32(N) {
		goto ax
	}
	cS = *(*int32)(unsafe.Add(b, uint32(aU<<2)+uint32(_consts[102])))
	if uint32(cS) <= uint32(N) {
		goto l
	}
	O = aU - 2
	goto k
am:
	aF = f
	aG = c + 816
	s = c + 48
	t = h
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aF == 0 {
		n = s
		p = t
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(aG)))
	if 16777216 <= uint32(j) {
		goto az
	}
	if t != 0 {
		goto aA
	}
	m.StepsLeft = a - 1
	bF = Fn15456(m, j, 12187920, 40, 12188000, 136)
	b = m.M
	a = m.StepsLeft
	if bF == -1 {
		goto aB
	}
	F = bF
aC:
	if uint32(F) < 16777216 {
		aI = F
		goto m
	}
	cF = *(*int32)(unsafe.Add(b, uint32(F&16777215<<2)+uint32(_consts[103])))
	aI = cF
m:
	*(*int32)(unsafe.Add(b, uint32(s))) = aI
	cG = int32(*(*uint16)(unsafe.Add(b, _consts[100])))
	cH = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	G = cG - 1
	H = cH
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G < H {
		goto o
	}
	bG = int32(uint32(G+H) >> 1)
	aJ = bG & 2147483646
	cI = *(*int32)(unsafe.Add(b, uint32(bG<<2|4)+uint32(_consts[102])))
	if uint32(cI) < uint32(j) {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(aJ<<2)+uint32(_consts[102])))
	if uint32(cJ) <= uint32(j) {
		goto o
	}
	G = aJ - 2
	goto n
an:
	aA = f
	aB = c + 816
	E = c + 48
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aA == 0 {
		n = E
		p = h
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, uint32(aB)))
	if 16777215 < uint32(aC) {
		aE = aC
		goto p
	}
	m.StepsLeft = a - 1
	aD = Fn18737(m, aC, e, 1606, 12175072, 308, 12174448, 180)
	b = m.M
	a = m.StepsLeft
	if uint32(aD) < 16777216 {
		aE = aD
		goto p
	}
	cC = *(*int32)(unsafe.Add(b, uint32(aD&16777215<<2)+uint32(_consts[103])))
	aE = cC
p:
	*(*int32)(unsafe.Add(b, uint32(E))) = aE
	bD = 4
	aA = aA - 1
	aB = aB + bD
	E = E + bD
	goto aE
al:
	aw = f
	ax = c + 816
	D = c + 48
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw == 0 {
		n = D
		p = h
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(ax)))
	if uint32(ay) <= 16777215 {
		goto aG
	}
	bB = ay
aH:
	*(*int32)(unsafe.Add(b, uint32(D))) = bB
	bC = 4
	aw = aw - 1
	ax = ax + bC
	D = D + bC
	goto aF
ak:
	at = f
	au = c + 816
	B = c + 48
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if at == 0 {
		n = B
		p = h
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(au)))
	if 16777215 < uint32(i) {
		av = i
		goto q
	}
	if uint32(i) <= 180 {
		goto aJ
	}
	m.StepsLeft = a - 1
	bw = Fn15456(m, i, 12147264, 306, 12147888, 1601)
	b = m.M
	a = m.StepsLeft
	if bw == -1 {
		goto aK
	}
	bx = bw
aL:
	by = bx
aM:
	C = by
aN:
	if uint32(C) < 16777216 {
		av = C
		goto q
	}
	cA = *(*int32)(unsafe.Add(b, uint32(C&16777215<<2)+uint32(_consts[103])))
	av = cA
q:
	*(*int32)(unsafe.Add(b, uint32(B))) = av
	bz = 4
	at = at - 1
	au = au + bz
	B = B + bz
	goto aI
aJ:
	if 25 < uint32(i-97) {
		by = i
		goto aM
	}
	bt = i - 32
	if e == 12094564 {
		goto aO
	}
	bu = bt
aP:
	if i == 105 {
		goto aQ
	}
	bv = bt
aR:
	C = bv
	goto aN
aO:
	bu = 304
	goto aP
aQ:
	bv = bu
	goto aR
aK:
	bx = i
	goto aL
aG:
	m.StepsLeft = a - 1
	az = Fn15455(m, ay, e)
	b = m.M
	a = m.StepsLeft
	if 16777216 <= uint32(az) {
		goto aS
	}
	bA = az
aT:
	bB = bA
	goto aH
aS:
	cB = *(*int32)(unsafe.Add(b, uint32(az&16777215<<2)+uint32(_consts[103])))
	bA = cB
	goto aT
e:
	bI = 4
	aF = aF - 1
	aG = aG + bI
	s = s + bI
	t = aL
	goto ay
az:
	*(*int32)(unsafe.Add(b, uint32(s))) = j
	aL = t
	goto e
aA:
	m.StepsLeft = a - 1
	aH = Fn15455(m, j, e)
	b = m.M
	a = m.StepsLeft
	if 16777216 <= uint32(aH) {
		goto aU
	}
	bE = aH
aV:
	aI = bE
	goto m
aU:
	cD = *(*int32)(unsafe.Add(b, uint32(aH&16777215<<2)+uint32(_consts[103])))
	bE = cD
	goto aV
aB:
	m.StepsLeft = a - 1
	cE = Fn15448(m, j, e)
	b = m.M
	a = m.StepsLeft
	F = cE
	goto aC
aW:
	if H <= G {
		aL = t
		goto e
	}
	cK = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	cL = int32(*(*uint16)(unsafe.Add(b, _consts[104])))
	I = cK - 1
	J = cL
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I < J {
		goto s
	}
	bH = int32(uint32(I+J) >> 1)
	aK = bH & 2147483646
	cM = *(*int32)(unsafe.Add(b, uint32(bH<<2|4)+uint32(_consts[102])))
	if uint32(cM) < uint32(j) {
		goto aX
	}
	cN = *(*int32)(unsafe.Add(b, uint32(aK<<2)+uint32(_consts[102])))
	if uint32(cN) <= uint32(j) {
		goto s
	}
	I = aK - 2
	goto r
o:
	goto aW
aD:
	H = aJ + 2
	goto n
aY:
	aL = base.B2i32(J <= I)
	goto e
s:
	goto aY
aX:
	J = aK + 2
	goto r
ap:
	if uint32(k) <= 180 {
		goto aZ
	}
	m.StepsLeft = a - 1
	bM = Fn15456(m, k, 12147264, 306, 12147888, 1601)
	b = m.M
	a = m.StepsLeft
	if bM == -1 {
		goto a0
	}
	bN = bM
a1:
	bO = bN
a2:
	v = bO
a3:
	if 16777216 <= uint32(v) {
		goto a4
	}
	bQ = v
	goto aq
aZ:
	if 25 < uint32(k-97) {
		bO = k
		goto a2
	}
	bJ = k - 32
	if e == 12094564 {
		goto a5
	}
	bK = bJ
a6:
	if k == 105 {
		goto a7
	}
	bL = bJ
a8:
	v = bL
	goto a3
a5:
	bK = 304
	goto a6
a7:
	bL = bK
	goto a8
a0:
	bN = k
	goto a1
a4:
	aO = v&16777215<<2 + 12144324
	K = u
	aP = int32(uint32(v) >> 24)
a9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aP == 0 {
		bR = K
		goto ar
	}
	cO = *(*int32)(unsafe.Add(b, uint32(aO)))
	*(*int32)(unsafe.Add(b, uint32(K))) = cO
	bP = 4
	aO = aO + bP
	K = K + bP
	aP = aP - 1
	goto a9
at:
	n = o
	p = h
	goto a
t:
	b4 = 4
	b5 = 1
	aQ = aQ + b4
	o = b3
	w = w + b5
	aR = aR + b5
	aS = aS + b4
	goto as
f:
	b3 = o + 4
	goto t
au:
	*(*int32)(unsafe.Add(b, uint32(o))) = L
	goto f
u:
	*(*int32)(unsafe.Add(b, uint32(o))) = 962
	goto f
c:
	m.StepsLeft = a - 1
	Y = Fn18737(m, L, e, 1508, 12162384, 838, 12160704, 191)
	b = m.M
	a = m.StepsLeft
	if 16777216 <= uint32(Y) {
		goto ba
	}
	*(*int32)(unsafe.Add(b, uint32(o))) = Y
	goto f
v:
	aW = aQ
	bY = w
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = bY + 1
	if uint32(f) <= uint32(bZ) {
		goto bc
	}
	T = *(*int32)(unsafe.Add(b, uint32(aW)))
	cZ = int32(*(*uint16)(unsafe.Add(b, _consts[100])))
	c0 = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	U = cZ - 1
	V = c0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U < V {
		goto x
	}
	b0 = int32(uint32(U+V) >> 1)
	aX = b0 & 2147483646
	c1 = *(*int32)(unsafe.Add(b, uint32(b0<<2|4)+uint32(_consts[102])))
	if uint32(c1) < uint32(T) {
		goto bd
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(aX<<2)+uint32(_consts[102])))
	if uint32(c2) <= uint32(T) {
		goto x
	}
	U = aX - 2
	goto w
aw:
	if r == 0 {
		goto y
	}
	S = r - 4
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(S) < uint32(o) {
		goto y
	}
	bW = *(*int32)(unsafe.Add(b, uint32(S)))
	m.StepsLeft = a - 1
	cX = Fn15446(m, bW, 35)
	b = m.M
	a = m.StepsLeft
	if cX != 0 {
		goto bf
	}
	m.StepsLeft = a - 1
	cY = Fn15446(m, bW, 36)
	b = m.M
	a = m.StepsLeft
	if cY != 0 {
		S = S - 4
		goto be
	}
y:
	bX = 0
bg:
	if bX == 0 {
		goto c
	}
	goto v
bh:
	cT = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	cU = int32(*(*uint16)(unsafe.Add(b, _consts[104])))
	Q = cT - 1
	R = cU
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q < R {
		goto A
	}
	bV = int32(uint32(Q+R) >> 1)
	aV = bV & 2147483646
	cV = *(*int32)(unsafe.Add(b, uint32(bV<<2|4)+uint32(_consts[102])))
	if uint32(cV) < uint32(N) {
		goto bi
	}
	cW = *(*int32)(unsafe.Add(b, uint32(aV<<2)+uint32(_consts[102])))
	if uint32(cW) <= uint32(N) {
		goto A
	}
	Q = aV - 2
	goto z
bj:
	if P <= O {
		aT = aT - 4
		bS = bT
		goto av
	}
	goto bh
l:
	goto bj
ax:
	P = aU + 2
	goto k
bk:
	if R <= Q {
		goto v
	}
	goto c
A:
	goto bk
bi:
	R = aV + 2
	goto z
bf:
	bX = 1
	goto bg
bc:
	c7 = *(*int32)(unsafe.Add(b, uint32(c)+40))
	c8 = *(*int32)(unsafe.Add(b, uint32(c)+1084))
	c9 = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	da = Fn15454(m, c7, c8, c9, e)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	if da == 0 {
		goto u
	}
	goto c
bl:
	c3 = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	c4 = int32(*(*uint16)(unsafe.Add(b, _consts[104])))
	W = c3 - 1
	X = c4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W < X {
		goto C
	}
	b1 = int32(uint32(W+X) >> 1)
	aY = b1 & 2147483646
	c5 = *(*int32)(unsafe.Add(b, uint32(b1<<2|4)+uint32(_consts[102])))
	if uint32(c5) < uint32(T) {
		goto bm
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(aY<<2)+uint32(_consts[102])))
	if uint32(c6) <= uint32(T) {
		goto C
	}
	W = aY - 2
	goto B
bn:
	if V <= U {
		aW = aW + 4
		bY = bZ
		goto bb
	}
	goto bl
x:
	goto bn
bd:
	V = aX + 2
	goto w
bo:
	if X <= W {
		goto c
	}
	goto u
C:
	goto bo
bm:
	X = aY + 2
	goto B
ba:
	aZ = Y&16777215<<2 + 12144324
	Z = o
	a0 = int32(uint32(Y) >> 24)
bp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a0 == 0 {
		b3 = Z
		goto t
	}
	dc = *(*int32)(unsafe.Add(b, uint32(aZ)))
	*(*int32)(unsafe.Add(b, uint32(Z))) = dc
	b2 = 4
	aZ = aZ + b2
	Z = Z + b2
	a0 = a0 - 1
	goto bp
Z:
	n = l
	p = y
	goto a
g:
	cn = 4
	co = 1
	a1 = a1 + cn
	l = bf
	x = x + co
	a2 = a2 + co
	a3 = a3 + cn
	y = bg
	goto Y
aa:
	*(*int32)(unsafe.Add(b, uint32(l))) = g
	bf = l + 4
	bg = y
	goto g
D:
	*(*int32)(unsafe.Add(b, uint32(l))) = 962
	goto ag
ab:
	if g != 931 {
		goto d
	}
	a4 = a3
	b8 = a2
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = b8 - 1
	if b9 <= 0 {
		goto br
	}
	aa = *(*int32)(unsafe.Add(b, uint32(a4)))
	df = int32(*(*uint16)(unsafe.Add(b, _consts[100])))
	dg = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	ab = df - 1
	ac = dg
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ab < ac {
		goto F
	}
	ca = int32(uint32(ab+ac) >> 1)
	a5 = ca & 2147483646
	dh = *(*int32)(unsafe.Add(b, uint32(ca<<2|4)+uint32(_consts[102])))
	if uint32(dh) < uint32(aa) {
		goto bs
	}
	di = *(*int32)(unsafe.Add(b, uint32(a5<<2)+uint32(_consts[102])))
	if uint32(di) <= uint32(aa) {
		goto F
	}
	ab = a5 - 2
	goto E
d:
	m.StepsLeft = a - 1
	dC = Fn18737(m, g, e, 1508, 12162384, 838, 12160704, 191)
	b = m.M
	a = m.StepsLeft
	z = dC
	goto ae
G:
	a7 = a1
	ce = x
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cf = ce + 1
	if uint32(f) <= uint32(cf) {
		goto bu
	}
	ag = *(*int32)(unsafe.Add(b, uint32(a7)))
	dp = int32(*(*uint16)(unsafe.Add(b, _consts[100])))
	dq = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	ah = dp - 1
	ai = dq
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah < ai {
		goto I
	}
	cg = int32(uint32(ah+ai) >> 1)
	a8 = cg & 2147483646
	dr = *(*int32)(unsafe.Add(b, uint32(cg<<2|4)+uint32(_consts[102])))
	if uint32(dr) < uint32(ag) {
		goto bv
	}
	ds = *(*int32)(unsafe.Add(b, uint32(a8<<2)+uint32(_consts[102])))
	if uint32(ds) <= uint32(ag) {
		goto I
	}
	ah = a8 - 2
	goto H
br:
	if r == 0 {
		goto J
	}
	af = r - 4
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(af) < uint32(l) {
		goto J
	}
	cc = *(*int32)(unsafe.Add(b, uint32(af)))
	m.StepsLeft = a - 1
	dn = Fn15446(m, cc, 35)
	b = m.M
	a = m.StepsLeft
	if dn != 0 {
		goto bx
	}
	m.StepsLeft = a - 1
	do = Fn15446(m, cc, 36)
	b = m.M
	a = m.StepsLeft
	if do != 0 {
		af = af - 4
		goto bw
	}
J:
	cd = 0
by:
	if cd == 0 {
		goto d
	}
	goto G
bz:
	dj = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	dk = int32(*(*uint16)(unsafe.Add(b, _consts[104])))
	ad = dj - 1
	ae = dk
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad < ae {
		goto L
	}
	cb = int32(uint32(ad+ae) >> 1)
	a6 = cb & 2147483646
	dl = *(*int32)(unsafe.Add(b, uint32(cb<<2|4)+uint32(_consts[102])))
	if uint32(dl) < uint32(aa) {
		goto bA
	}
	dm = *(*int32)(unsafe.Add(b, uint32(a6<<2)+uint32(_consts[102])))
	if uint32(dm) <= uint32(aa) {
		goto L
	}
	ad = a6 - 2
	goto K
bB:
	if ac <= ab {
		a4 = a4 - 4
		b8 = b9
		goto bq
	}
	goto bz
F:
	goto bB
bs:
	ac = a5 + 2
	goto E
bC:
	if ae <= ad {
		goto G
	}
	goto d
L:
	goto bC
bA:
	ae = a6 + 2
	goto K
bx:
	cd = 1
	goto by
bu:
	dx = *(*int32)(unsafe.Add(b, uint32(c)+40))
	dy = *(*int32)(unsafe.Add(b, uint32(c)+1084))
	dz = *(*int32)(unsafe.Add(b, uint32(c)+44))
	m.StepsLeft = a - 1
	dA = Fn15454(m, dx, dy, dz, e)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	if dA == 0 {
		goto D
	}
	goto d
bD:
	dt = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	du = int32(*(*uint16)(unsafe.Add(b, _consts[104])))
	aj = dt - 1
	ak = du
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aj < ak {
		goto N
	}
	ch = int32(uint32(aj+ak) >> 1)
	a9 = ch & 2147483646
	dv = *(*int32)(unsafe.Add(b, uint32(ch<<2|4)+uint32(_consts[102])))
	if uint32(dv) < uint32(ag) {
		goto bE
	}
	dw = *(*int32)(unsafe.Add(b, uint32(a9<<2)+uint32(_consts[102])))
	if uint32(dw) <= uint32(ag) {
		goto N
	}
	aj = a9 - 2
	goto M
bF:
	if ai <= ah {
		a7 = a7 + 4
		ce = cf
		goto bt
	}
	goto bD
I:
	goto bF
bv:
	ai = a8 + 2
	goto H
bG:
	if ak <= aj {
		goto d
	}
	goto D
N:
	goto bG
bE:
	ak = a9 + 2
	goto M
ac:
	m.StepsLeft = a - 1
	dD = Fn15448(m, g, e)
	b = m.M
	a = m.StepsLeft
	cj = dD
	goto ad
af:
	ba = z&16777215<<2 + 12144324
	al = l
	bb = int32(uint32(z) >> 24)
bH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bb == 0 {
		bc = al
		goto ah
	}
	dE = *(*int32)(unsafe.Add(b, uint32(ba)))
	*(*int32)(unsafe.Add(b, uint32(al))) = dE
	ck = 4
	ba = ba + ck
	al = al + ck
	bb = bb - 1
	goto bH
bI:
	if an <= am {
		bf = bc
		bg = y
		goto g
	}
	dJ = int32(*(*uint16)(unsafe.Add(b, _consts[101])))
	dK = int32(*(*uint16)(unsafe.Add(b, _consts[104])))
	ao = dJ - 1
	ap = dK
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ao < ap {
		goto P
	}
	cm = int32(uint32(ao+ap) >> 1)
	be = cm & 2147483646
	dL = *(*int32)(unsafe.Add(b, uint32(cm<<2|4)+uint32(_consts[102])))
	if uint32(dL) < uint32(g) {
		goto bJ
	}
	dM = *(*int32)(unsafe.Add(b, uint32(be<<2)+uint32(_consts[102])))
	if uint32(dM) <= uint32(g) {
		goto P
	}
	ao = be - 2
	goto O
j:
	goto bI
ai:
	an = bd + 2
	goto i
bK:
	bf = bc
	bg = base.B2i32(ap <= ao)
	goto g
P:
	goto bK
bJ:
	ap = be + 2
	goto O
U:
	m.StepsLeft = a - 1
	aq = Fn18737(m, bj, e, 1606, 12175072, 308, 12174448, 180)
	b = m.M
	a = m.StepsLeft
	if !(16777216 <= uint32(aq)) {
		cq = aq
		goto V
	}
	bk = aq&16777215<<2 + 12144324
	ar = A
	bl = int32(uint32(aq) >> 24)
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bl == 0 {
		cr = ar
		goto W
	}
	dN = *(*int32)(unsafe.Add(b, uint32(bk)))
	*(*int32)(unsafe.Add(b, uint32(ar))) = dN
	cp = 4
	bk = bk + cp
	ar = ar + cp
	bl = bl - 1
	goto bL
}
func Fn16153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bE, c, D, aD, bF, T, bG, bH, aE, bI, bJ, bK, E, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, bL, bM, e, j, k, aQ, bN int32
	var bO, bP, bQ, aR, bR, bS, aS, bT, bU, F, y, l, bV, U, bW, V int32
	var bX, bY, bZ, aT, b0, b1, b2, W, b3, b4, b5, b6, n, b7, b8, b9 int32
	var aU, ca, aV, cb, cc, G, cd, ce, aW, cf, cg, ch, ci, cj, o, ck int32
	var cl, cm, aX, cn, aY, co, cp, cq, aZ, cr, a0, cs, p, ct, cu, cv int32
	var a1, cw, a2, cx, a3, a4, a5, q, h, H, r, cy, cz, cA, cB, a6 int32
	var cC, cD, cE, X, a7, Y, Z, aa, I, a8, ab, ac, a9, cF, ad, cG int32
	var cH, cI, cJ, cK, cL, ba, cM, cN, d, i, g, ae, af, cO, bb, z int32
	var cP, ag, ah, bc, bd, s, J, cQ, cR, be, t, cS, cT, cU, cV, cW int32
	var ai, aj, cX, bf, A, cY, ak, al, bg, bh, u, K, cZ, c0, bi, v int32
	var L, c1, c2, c3, bj, c4, bk, c5, bl, bm, N, c6, c7, am, bn, c8 int32
	var c9, an, ao, da, bo, ap, bp, O, P, db, bq, dc, dd, br, aq, bs int32
	var ar, bt, as, de, df, bu, B, at, au, dg, Q, bv, C, dh, av, aw int32
	var bw, bx, w, R, di, dj, by, x, dk, dl, dm, dn, do, bz, dp, dq int32
	var dr, ds, bA, dt, bB, du, dv, ax, bC, ay, az, aA, S, bD, aB, aC int32
	var dw, dx, dy int32
	_, _, _, _, _, _, _ = cJ, cT, cV, c8, dl, dn, dq
	f = 0
	bE = m.G0
	c = bE - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = f
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= uint32(D) {
		goto B
	}
	if D == 0 {
		e = f
		j = f
		goto f
	}
	T = l0 + 48
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bG == 4 {
		goto C
	}
	aE = 1
	m.StepsLeft = b - 1
	bI = Fn697(m, T, c+120, aE)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto o
	}
	aJ = T
	aK = 0
	aL = aE
D:
	aM = aJ
	aN = aK
	aO = aL
	aP = 9
E:
	m.StepsLeft = b - 1
	Fn673(m, aP, aO, 0, aN, aM)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = k - 24
	bN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bN == 0 {
		goto F
	}
	aR = k - 52
	bR = *(*int32)(unsafe.Add(a, uint32(aR)))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aS = 1
	m.StepsLeft = b - 1
	bT = Fn16145(m, bR, bS, aS, aS)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+120))
	y = F & -16
	l = k - 48
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	U = k - 44
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	V = F & 15
	switch V - 7 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	case 3:
		goto I
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(cs) {
		goto J
	}
	if V != 0 {
		q = V
		h = y
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	a4 = a3&-16 | F
	a5 = a3 & 15
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = a4 | a5
	q = a5
	h = a4
g:
	H = k - 88
	r = k - 80
	cy = int32(*(*uint16)(unsafe.Add(a, _consts[105])))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(cy)
	cz = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	m.StepsLeft = b - 1
	cA = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cA
	if q == 12 {
		goto p
	}
	if h&96 == 0 {
		goto q
	}
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ba = 0
	m.StepsLeft = b - 1
	cM = Fn16147(m, H, c+104, cL|h, ba, ba, c+88)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	i = d + 16
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h&64 != 0 {
		goto K
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < ai {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai <= 47 {
		goto L
	}
M:
	bf = c + 72
	A = 0
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ak = base.B2i32(cY == 45)
	al = int32(*(*int8)(unsafe.Add(a, uint32(i+ak))))
	if base.B2i32(al == 48)&base.B2i32(2 <= uint32(aj)) != 0 {
		v = A
		goto c
	}
	bg = aj - ak
	bh = 10
	if base.B2i32(bh < bg)|base.B2i32(bg == bh)&base.B2i32(51 <= al) != 0 {
		v = A
		goto c
	}
	u = al - 48
	K = ak + 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = u
	if aj == K {
		goto O
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+K))))
	bi = (c0 - 48) & 255
	if 9 < uint32(bi) {
		v = A
		goto c
	}
	u = u*10 + bi
	K = K + 1
	goto N
P:
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = E
	j = bM
	goto f
B:
	aD = 0
	m.StepsLeft = b - 1
	Fn672(m, aD, 3)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF == 0 {
		aM = f
		aN = aD
		aO = f
		aP = 1
		goto E
	}
a:
	m.StepsLeft = b
	return
o:
	if D == 1 {
		e = f
		j = f
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bK != 1 {
		goto Q
	}
	E = 0
R:
	aF = 3
	if D != aF {
		e = E
		j = f
		goto f
	}
	aG = l0 + 80
	aH = 7
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aI == aH {
		goto P
	}
	if aI == 1 {
		e = E
		j = f
		goto f
	}
	aJ = aG
	aK = aH
	aL = aF
	goto D
C:
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bH
	goto o
Q:
	E = l0 - -64
	goto R
F:
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8719778, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
G:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(cj) {
		goto S
	}
	if e != 0 {
		goto T
	}
	if F&96 != 0 {
		goto U
	}
	a0 = 0
V:
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	q = 7
	h = y
	goto g
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b6 != 2 {
		goto W
	}
	if e == 0 {
		goto X
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	m.StepsLeft = b - 1
	cd = Fn772(m, e, G, G, G, l, c+104)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto Y
	}
	q = 10
	h = y
	goto g
H:
	if e != 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[107]))
	W = b2
aa:
	if j == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if b3 == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+188))
	if b4 == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = j
s:
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	q = 8
	h = y
	goto g
Z:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bX != 6 {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	aT = Fn3245(m, bZ)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aT != 0 {
		W = aT
		goto aa
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8472678, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
ac:
	m.StepsLeft = b - 1
	Fn678(m, 2, 4, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
ab:
	m.StepsLeft = b - 1
	Fn680(m, 3, 8518795, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
W:
	m.StepsLeft = b - 1
	n = Fn3227(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	m.StepsLeft = b - 1
	Fn4508(m, 8583714, c+48)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aU&64 != 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = ca - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto b
	}
	if aU&128 != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn4966(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
ad:
	m.StepsLeft = b - 1
	Fn18598(m, n)
	a = m.M
	b = m.StepsLeft
	goto b
X:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8582584, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aW != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn4507(m, 8608780, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aW
	m.StepsLeft = b - 1
	Fn4507(m, 8515931, c+32)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn4966(m, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	o = Fn3227(m)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	m.StepsLeft = b - 1
	Fn4508(m, 8583312, c - -64)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aX&64 != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	aY = cn - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto b
	}
	if aX&128 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn4966(m, o)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
af:
	m.StepsLeft = b - 1
	Fn18598(m, o)
	a = m.M
	b = m.StepsLeft
	goto b
T:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cp != 4 {
		goto ag
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ < 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	q = 7
	h = y
	goto g
ag:
	m.StepsLeft = b - 1
	Fn678(m, 2, 0, e)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
ah:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8896230, 0)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
U:
	a0 = -1
	goto V
J:
	m.StepsLeft = b - 1
	p = Fn3227(m)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b - 1
	Fn4508(m, 8583383, c+16)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a1&64 != 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = cw - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto b
	}
	if a1&128 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4966(m, p)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
ai:
	m.StepsLeft = b - 1
	Fn18598(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.StepsLeft = b - 1
	Fn16197(m, dx, H)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cD = Fn16146(m, H, a6, a6, cC)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if base.B2i32(X == 0)|base.B2i32(X != a7) != 0 {
		ab = X
		ac = a7
		goto u
	}
	Y = r + 1
	Z = 8894990
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if I == 0 {
		ab = I
		ac = aa
		goto u
	}
	a8 = 1
	if I == aa {
		Y = Y + a8
		Z = Z + a8
		goto aj
	}
	ab = I
	ac = aa
u:
	if ab-ac != 0 {
		goto t
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	*(*int32)(unsafe.Add(a, uint32(U))) = bW
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if base.B2i32(ax == 0)|base.B2i32(ax != bC) != 0 {
		aB = ax
		aC = bC
		goto v
	}
	ay = r + 1
	az = 8894990
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if S == 0 {
		aB = S
		aC = aA
		goto v
	}
	bD = 1
	if S == aA {
		ay = ay + bD
		az = az + bD
		goto ak
	}
	aB = S
	aC = aA
v:
	if aB-aC == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4682(m, l1)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = c + 104
	cF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ad = 0
	m.StepsLeft = b - 1
	cG = Fn16147(m, H, a9, cF, ad, ad, ad)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	cJ = Fn4587(m, cI, a9)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto q
l:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c)+97)))
	if ds == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	dt = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dt - 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	if bB != 0 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn4966(m, du)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto k
K:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < ae {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae <= 47 {
		goto al
	}
am:
	bb = c + 72
	z = 0
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ag = base.B2i32(cP == 45)
	ah = int32(*(*int8)(unsafe.Add(a, uint32(i+ag))))
	if base.B2i32(ah == 48)&base.B2i32(2 <= uint32(af)) != 0 {
		t = z
		goto d
	}
	bc = af - ag
	bd = 10
	if base.B2i32(bd < bc)|base.B2i32(bc == bd)&base.B2i32(51 <= ah) != 0 {
		t = z
		goto d
	}
	s = ah - 48
	J = ag + 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = s
	if af == J {
		goto ao
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(i+J))))
	be = (cR - 48) & 255
	if 9 < uint32(be) {
		t = z
		goto d
	}
	s = s*10 + be
	J = J + 1
	goto an
i:
	m.StepsLeft = b - 1
	cV = Fn4572(m, g, d, c+104)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto l
al:
	if ae != 45 {
		goto i
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((cO-58)&255) < 246 {
		goto i
	}
	goto am
ap:
	if t == 0 {
		goto i
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	cT = Fn4588(m, g, cS, c+104)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto l
d:
	goto ap
ao:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cQ == 45 {
		goto aq
	}
	if s < 0 {
		t = z
		goto d
	}
ar:
	t = 1
	goto d
aq:
	if s-1 < 0 {
		t = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0 - s
	goto ar
w:
	if as != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	de = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = de
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+88))
	at = int32(*(*int8)(unsafe.Add(a, uint32(B)+16)))
	if 57 < at {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if at <= 47 {
		goto at
	}
au:
	Q = B + 16
	bv = c + 124
	C = 0
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	av = base.B2i32(dh == 45)
	aw = int32(*(*int8)(unsafe.Add(a, uint32(Q+av))))
	if base.B2i32(aw == 48)&base.B2i32(2 <= uint32(au)) != 0 {
		x = C
		goto e
	}
	bw = au - av
	bx = 10
	if base.B2i32(bx < bw)|base.B2i32(bw == bx)&base.B2i32(51 <= aw) != 0 {
		x = C
		goto e
	}
	w = aw - 48
	R = av + 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = w
	if au == R {
		goto aw
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R))))
	by = (dj - 48) & 255
	if 9 < uint32(by) {
		x = C
		goto e
	}
	w = w*10 + by
	R = R + 1
	goto av
h:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn == 0 {
		goto ax
	}
	an = bn
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	da = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ao+(da|an)<<2)))
	if bo == -1 {
		goto x
	}
	ap = bo + ao
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if bp == d {
		ar = ap
		goto y
	}
	O = ap
	P = bp
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if base.B2i32(P == 0)|base.B2i32(db != an) != 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bq != dc {
		goto z
	}
	m.StepsLeft = b - 1
	dd = Fn18572(m, P+16, d+16, bq)
	a = m.M
	b = m.StepsLeft
	if dd == 0 {
		ar = O
		goto y
	}
z:
	br = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if br == -1 {
		goto x
	}
	aq = br + ao
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bs != d {
		O = aq
		P = bs
		goto az
	}
	ar = aq
y:
	bt = ar
aA:
	as = bt
	goto w
L:
	if ai != 45 {
		goto h
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((cX-58)&255) < 246 {
		goto h
	}
	goto M
aB:
	if v == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if c1&4 != 0 {
		goto aC
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = bk + (c5|L)<<2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm == -1 {
		goto m
	}
	N = bm + bk
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if L == c6 {
		goto aE
	}
aF:
	bl = N + 12
	goto aD
c:
	goto aB
O:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cZ == 45 {
		goto aG
	}
	if u < 0 {
		v = A
		goto c
	}
aH:
	v = 1
	goto c
aG:
	if u-1 < 0 {
		v = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0 - u
	goto aH
aI:
	as = am
	goto w
n:
	goto aI
m:
	am = 0
	goto n
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(c2) <= uint32(L) {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bj = c3 + L<<4
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+8)))
	if c4 != 0 {
		am = bj
		goto n
	}
	goto m
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if c7 == 0 {
		am = N
		goto n
	}
	goto aF
ax:
	m.StepsLeft = b - 1
	c8 = Fn4520(m, d)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = c9
	goto ay
x:
	bt = 0
	goto aA
as:
	bz = as
aJ:
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	m.StepsLeft = b - 1
	dq = Fn4586(m, dp, c+104)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto l
A:
	bz = c + 72
	goto aJ
j:
	m.StepsLeft = b - 1
	dn = Fn4572(m, bu, B, c+72)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto A
at:
	if at != 45 {
		goto j
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if uint32((dg-58)&255) < 246 {
		goto j
	}
	goto au
aK:
	if x == 0 {
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	dl = Fn4588(m, bu, dk, c+72)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto A
e:
	goto aK
aw:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if di == 45 {
		goto aL
	}
	if w < 0 {
		x = C
		goto e
	}
aM:
	x = 1
	goto e
aL:
	if w-1 < 0 {
		x = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0 - w
	goto aM
}
func Fn16432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, aW, i, n, W, aX, aY, F, X, Y, Z, aa, z, ab, G int32
	var ac, aZ, j, q, ad, H, a0, ae, a1, af, a2, a3, a4, a5, o, A int32
	var I, a6, ag, a7, a8, k, p, B, c, a9, ba, bb, bc, l, ah, bd int32
	var be, J, ai, s, K, bf, L, N, O, P, aj, bg, ak, al, bh, bi int32
	var am, bj, bk, an, ao, bl, bm, bn, bo, ap, bp, bq, br, bs, bt, bu int32
	var bv, t, bw, bx, by, Q, aq, ar, bz, bA, bB, bC, bD, d, bE, as int32
	var bF, bG, r, bH, bI, bJ, bK, C, bL, at, au, bM, R, av, aw, D int32
	var bN, ax, S, T, ay, az, U, aA, aB, aC, aD, bO, aE, aF, aG, bP int32
	var aH, bQ, bR, u, bS, bT, bU, bV, bW, e, f, aI, bX, bY, bZ, b0 int32
	var aJ, b1, aK, b2, aL, aM, v, b3, aN, b4, E int32
	var V, w, b5, aO, aP, aQ, aR, aS, b6, aT, x, aU, aV int64
	var y, b7 float64
	_, _, _, _ = a2, bq, bt, bQ
	g = l2
	h = 0
	aW = m.G0
	i = aW - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	n = l1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch W - 173 {
	case 0, 8:
		goto r
	default:
		F = W
	case 3:
		goto s
	}
t:
	X = F & 255
	if X != 174 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch A - 154 {
	case 0, 2:
		goto v
	default:
	}
w:
	m.StepsLeft = b - 1
	bC = Fn16432(m, l0, o, g, l3, i+28)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if bC|base.B2i32(d == 0) != 0 {
		e = d
		f = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn16606(m, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if as&8 != 0 {
		goto x
	}
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	if aV == int64(-9223372036854775807-1) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0 - aV
j:
	m.StepsLeft = b - 1
	Fn16566(m, d, base.I32_extend8_s(l3), g)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	e = d
	f = h
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	E = f
h:
	m.G0 = i + 32
	m.StepsLeft = b
	return E
s:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	F = aY
	goto t
r:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	n = aX
	goto q
k:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if bX != 0 {
		goto f
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if bY != 0 {
		goto f
	}
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+83)) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < b0 {
		goto z
	}
A:
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(aJ)
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = b1 + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if aK == aJ {
		goto f
	}
	m.StepsLeft = b - 1
	Fn16295(m, aK, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = 7
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+164))
	if aM == 0 {
		goto f
	}
	v = aM
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 7
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+40))
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = b3 + 1
	aN = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if aN != 0 {
		v = aN
		goto B
	}
f:
	m.StepsLeft = b - 1
	Fn16351(m, aI)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	E = 7
	goto h
i:
	aI = 0
	goto k
C:
	m.StepsLeft = b - 1
	u = Fn16309(m, l0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if u == 0 {
		goto D
	}
	bT = 4
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+4)))
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(base.B2i32(bV == 0))
	m.StepsLeft = b - 1
	Fn16566(m, u, base.I32_extend8_s(l3), g)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = u
	f = h
	goto b
E:
	m.StepsLeft = b - 1
	C = Fn16309(m, l0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = 2
	m.StepsLeft = b - 1
	bM = Fn18585(m, at+au)
	a = m.M
	b = m.StepsLeft
	R = bM & 1073741823
	av = 1
	aw = base.I32_div_s(R-av, au)
	m.StepsLeft = b - 1
	D = Fn16258(m, l0, base.I64_extend_i32_u(aw+av))
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if D != 0 {
		goto F
	}
G:
	aH = 0
	m.StepsLeft = b - 1
	bQ = Fn16299(m, C, D, base.I64_extend_i32_u(aw), aH, 10717)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(C)+18)) = uint8(g)
	e = C
	f = aH
	goto b
H:
	m.StepsLeft = b - 1
	r = Fn16309(m, l0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if r == 0 {
		goto i
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if bI&144 != 0 {
		goto I
	}
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bK)
	e = r
	f = h
	goto b
g:
	switch p&255 - 118 {
	case 0, 36, 38:
		goto J
	default:
		e = 0
		f = h
		goto b
	case 4:
		goto H
	case 37:
		goto E
	case 53:
		goto C
	}
u:
	if X != 36 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z == 0 {
		goto L
	}
	aa = 0
	z = 67
	ab = Z
	G = Y + 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 66
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab&255)+uint32(_consts[108]))))
	j = aZ | aa<<8
	if j <= 1668050785 {
		goto N
	}
	if base.B2i32(j == 1668050786)|base.B2i32(j == 1952807028) != 0 {
		q = ac
		goto d
	}
l:
	if base.B2i32(j != 1919246700)&base.B2i32(j != 1718382433)&base.B2i32(j != 1685026146)|base.B2i32(z&255 != 67) == 0 {
		goto O
	}
	if j&16777215 != 6909556 {
		q = z
		goto d
	}
	H = 68
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	ae = Fn16432(m, l0, a0, g, 65, l4)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l4)))
	if af == 0 {
		E = ae
		goto h
	}
	m.StepsLeft = b - 1
	a2 = Fn16567(m, af, H&255, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	Fn16566(m, a4, base.I32_extend8_s(l3), g)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	E = ae
	goto h
K:
	k = n
	p = F
	B = 8993003
	w = 1
	goto g
L:
	H = 67
	goto m
P:
	H = q
	goto m
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ad != 0 {
		aa = j
		z = q
		ab = ad
		G = G + 1
		goto M
	}
	goto P
Q:
	switch z&255 - 67 {
	case 0, 2:
		q = 65
		goto d
	default:
		goto l
	}
N:
	if j == 1651273570 {
		goto Q
	}
	if j != 1667785074 {
		goto l
	}
	q = ac
	goto d
O:
	q = 69
	goto d
a:
	m.StepsLeft = b
	return 0
v:
	I = 8903239
	V = -1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if a6&8 != 0 {
		k = o
		p = A
		B = I
		w = V
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a7 != 48 {
		k = o
		p = A
		B = I
		w = V
		goto g
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if a8&223 == 88 {
		goto w
	}
	k = o
	p = A
	B = I
	w = V
	goto g
J:
	m.StepsLeft = b - 1
	c = Fn16309(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if ba&8 != 0 {
		goto R
	}
	if p&255 != 156 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ah = i + 16
	aP = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bd != 48 {
		goto o
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if be|32 != 120 {
		goto o
	}
	J = 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	s = J + ai
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+J+ai))))
	if K == 48 {
		J = s
		goto S
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[109]))))
	if bf&8 == 0 {
		goto T
	}
	L = s
	N = K
	aQ = aP
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	aR = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(N<<(uint(O)%32)))>>7)&9+N)&15) | aQ<<4
	P = L + O
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+L+O))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[109]))))
	if bg&8 != 0 {
		L = P
		N = aj
		aQ = aR
		goto U
	}
	ak = P
	aS = aR
	al = l + P
V:
	*(*int64)(unsafe.Add(a, uint32(ah))) = aS
	if 16 < ak-s {
		an = 2
		goto p
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	ao = base.B2i32(bh != 0)
W:
	if ao != 0 {
		goto n
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	aT = b6 * w
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if bl&144 != 0 {
		goto X
	}
	bn = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
e:
	if l3 == 65 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn16566(m, c, base.I32_extend8_s(l3), 1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
c:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if Q&44 != 0 {
		goto Z
	}
	ar = Q
aa:
	if g == 1 {
		e = c
		f = h
		goto b
	}
	if ar&2 == 0 {
		goto ab
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if g == bz {
		e = c
		f = h
		goto b
	}
	m.StepsLeft = b - 1
	bA = Fn16365(m, c, g)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = c
	f = bA
	goto b
ac:
	bv = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bv)
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	goto e
R:
	b5 = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	aO = w * b5
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if bb&144 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn16298(m, c, aO)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto e
n:
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	m.StepsLeft = b - 1
	ap = Fn16394(m, l0, 8504366, i)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ap == 0 {
		aI = c
		goto k
	}
	m.StepsLeft = b - 1
	bq = Fn16299(m, c, ap, -1, 1, 10717)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if p&255 != 154 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	bt = Fn16461(m, bs, c)
	a = m.M
	b = m.StepsLeft
	bu = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bu)
	goto e
p:
	ao = an
	goto W
o:
	m.StepsLeft = b - 1
	bi = Fn18592(m, l, 8853897)
	a = m.M
	b = m.StepsLeft
	am = bi & 1073741823
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l+am))))
	m.StepsLeft = b - 1
	bk = Fn16391(m, l, ah, am+base.B2i32(bj != 0), 1)
	a = m.M
	b = m.StepsLeft
	an = bk
	goto p
T:
	ak = s
	aS = aP
	al = l + s
	goto V
X:
	m.StepsLeft = b - 1
	Fn16298(m, c, aT)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto e
Y:
	if p&255 != 156 {
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if t&4 != 0 {
		goto c
	}
	if t&40 == 0 {
		goto ad
	}
	if t&32 == 0 {
		goto ae
	}
af:
	bx = t&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bx)
	goto c
ad:
	if t&2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16389(m, c, 1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto c
ae:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(y, float64(-9.223372036854775e+18)) == 0 {
		goto ag
	}
	x = int64(-9223372036854775807 - 1)
ah:
	aU = 0
	if base.B2i32(x == aU)&base.B2i32(base.I64_reinterpret_f64(y) < aU)|(base.B2i32(x == 9223372036854775807)|base.F64_ne(y, base.F64_convert_i64_s(x))) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	goto af
ag:
	if base.F64_gt(y, float64(9.223372036854775e+18)) != 0 {
		goto c
	}
	x = base.I64_trunc_sat_f64_s(y)
	goto ah
Z:
	aq = Q & 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aq)
	ar = aq
	goto aa
ab:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(g)
	e = c
	f = h
	goto b
x:
	b7 = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_neg(b7)
	goto j
y:
	*(*int64)(unsafe.Add(a, uint32(d))) = 4890909195324358656
	bF = as&62016 | 8
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bF)
	goto j
I:
	m.StepsLeft = b - 1
	Fn16300(m, r)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	e = r
	f = h
	goto b
F:
	ax = 0
	if 3 <= uint32(R) {
		goto ai
	}
	aG = ax
aj:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(D+aG))) = uint8(bP)
	goto G
ai:
	S = ax
	T = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = T + at
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+3))))
	U = 1
	aA = 7
	aB = 9
	aC = 2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ay+aC))))
	bO = (int32(uint32(base.I32_extend8_s(az<<(uint(U)%32)))>>(uint(aA)%32))&aB+az)&15 | (int32(uint32(base.I32_extend8_s(aD<<(uint(U)%32)))>>(uint(aA)%32))&aB+aD)<<4
	*(*uint8)(unsafe.Add(a, uint32(D+S))) = uint8(bO)
	aE = S + U
	aF = T + aC
	if aF < R-2 {
		S = aE
		T = aF
		goto ak
	}
	aG = aE
	goto aj
D:
	e = 0
	f = h
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = 1
	goto A
}
func Fn16588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, c, i, w, F, x, aB, aC, d, G, j, H, aD, k, I, J int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, K, L, q, N, aN, O, P int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, Q, aW, y, z, aX, aY, aZ, a0 int32
	var a1, R, a2, a3, a4, S, a5, T, U, A, l, a6, V, a7, B, a8 int32
	var a9, ba, bb, bc, bd, W, g, be, bf, bg, bh, X, h, n, bi, bj int32
	var bk, bl, bm, bn, Y, bo, bp, bq, br, bs, bt, r, Z, bu, bv, bw int32
	var bx, by, bz, aa, bA, bB, ab, bC, f, bD, ac, bE, bF, bG, bH, ad int32
	var ae, bI, bJ, af, ag, bK, bL, ah, bM, bN, bO, C, bP, ai, bQ, bR int32
	var bS, aj, bT, ak, bU, bV, bW, bX, bY, al, bZ, b0, b1, b2, am, b3 int32
	var b4, b5, o, b6, s, b7, b8, b9, ca, an, t, ao, ap, D, aq, p int32
	var cb, u, cc, cd, ce, cf, v, E, ar, cg, as, ch, ci, at, cj, au int32
	var av, aw, ck, cl, cm, ax, ay, cn, az, co, e int32
	var cp, cq int64
	aA = m.G0
	c = aA - 112
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F != 0 {
		goto n
	}
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if uint32(G) <= uint32(j) {
		goto p
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+64))
	J = I + j<<1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aI < 0 {
		goto q
	}
	K = G
	L = I
r:
	q = aH + (aE<<8|aF)&aG
	if uint32(q) < uint32(L+K&65535) {
		goto s
	}
	O = 0
	P = l1 & 2
	if P == O {
		y = O
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aO == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)+40))
	aU = base.I32_div_u_s(aT<<1, int32(3))
	if aU < aP+aR+2 {
		goto g
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if aV != 1 {
		y = 1
		goto f
	}
g:
	m.StepsLeft = b - 1
	Q = Fn16533(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if Q != 0 {
		e = Q
		goto b
	}
	y = 0
f:
	z = l0 + 116
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aX != 0 {
		goto h
	}
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	a0 = aZ & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a1 != 0 {
		goto c
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	if R == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if a3 == 0 {
		goto c
	}
	a4 = R - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(a4)
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if T&32 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if U != 0 {
		goto t
	}
u:
	a7 = T & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(a7)
v:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	if ba == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if W != 0 {
		goto w
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+72))
	n = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if bi&4 == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(bj) < uint32(bk) {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+104))
	if bl == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	bm = Fn16321(m, h)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	r = bm
k:
	if r != 0 {
		e = r
		goto b
	}
x:
	Z = c + 80
	bu = *(*int32)(unsafe.Add(a, uint32(d)+80))
	m.StepsLeft = b - 1
	m.T0[bu].(func(*base.Module, int32, int32, int32))(m, d, q, Z)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+96)))
	if bw != bx {
		goto y
	}
	aa = 0
z:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aa
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+98)))
	m.StepsLeft = b - 1
	Fn16620(m, d, j, bA, c+108)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if ab != 0 {
		e = ab
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bC == 0 {
		goto A
	}
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	if b2<<1 < b0*3 {
		goto C
	}
D:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if k < b4 {
		goto E
	}
F:
	if y != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	aw = Fn16593(m, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if P != 0 {
		goto H
	}
I:
	if aw != 16 {
		goto J
	}
	ax = 0
K:
	e = ax
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return e
L:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 84069
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8557890
	az = 11
	m.StepsLeft = b - 1
	Fn16233(m, az, 8777808, c+32)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e = az
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 84056
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8557890
	ay = 11
	m.StepsLeft = b - 1
	Fn16233(m, ay, 8777808, c - -64)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	e = ay
	goto b
n:
	if uint32(F) < 3 {
		goto M
	}
	m.StepsLeft = b - 1
	x = Fn16421(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = x
	if x != 0 {
		e = x
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aC != 0 {
		e = 0
		goto b
	}
	goto o
a:
	m.StepsLeft = b
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 84065
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8557890
	H = 11
	m.StepsLeft = b - 1
	Fn16233(m, H, 8777808, c+48)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = H
	goto b
q:
	m.StepsLeft = b - 1
	aJ = Fn16618(m, d)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto L
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	K = aM
	L = aL
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 84072
	*(*int32)(unsafe.Add(a, uint32(c))) = 8557890
	N = 11
	m.StepsLeft = b - 1
	Fn16233(m, N, 8777808, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = N
	goto b
c:
	m.StepsLeft = b - 1
	S = Fn16591(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if S != 0 {
		e = S
		goto b
	}
	goto h
l:
	m.StepsLeft = b - 1
	B = Fn16340(m, l, A, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = B
	if B != 0 {
		e = B
		goto b
	}
	goto i
t:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = U
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != l {
		goto O
	}
P:
	V = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if V != 0 {
		l = V
		goto N
	}
	if l0 == 0 {
		goto v
	}
	goto u
O:
	if A == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+64))
	if a6 == A {
		goto l
	}
	goto P
w:
	g = W
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if be&16 == 0 {
		goto e
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if bg != bb {
		goto e
	}
	cq = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if cq != cp {
		goto e
	}
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bh)
e:
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if X != 0 {
		g = X
		goto Q
	}
	goto d
j:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if Y != 0 {
		e = Y
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)+156))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if uint32(bp) < uint32(bo) {
		goto R
	}
	m.StepsLeft = b - 1
	bs = Fn16323(m, h)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	r = bs
	goto k
R:
	m.StepsLeft = b - 1
	bq = Fn16322(m, h)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	r = bq
	goto k
y:
	m.StepsLeft = b - 1
	by = Fn16619(m, d, q, Z)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aa = by
	goto z
A:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bD < 0 {
		goto S
	}
T:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	ad = 1
	ae = bG + bH<<(uint(ad)%32)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ae-2))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae-ad))))
	af = bF & (bI<<8 | bJ)
	if uint32(af) <= 3 {
		goto U
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if k < bL-1 {
		goto V
	}
	ah = z
W:
	bM = *(*int32)(unsafe.Add(a, uint32(ah)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+56))
	C = bO + af
	bP = *(*int32)(unsafe.Add(a, uint32(f)+76))
	m.StepsLeft = b - 1
	ai = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, f, C)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)+84))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+72))
	m.StepsLeft = b - 1
	aj = Fn16331(m, bS)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj
	if aj == 0 {
		goto X
	}
Y:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	m.StepsLeft = b - 1
	Fn16620(m, f, bX-1, ai, c+108)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if al != 0 {
		e = al
		goto b
	}
	goto B
S:
	m.StepsLeft = b - 1
	ac = Fn16618(m, f)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if ac != 0 {
		e = ac
		goto b
	}
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 84163
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8557890
	ag = 11
	m.StepsLeft = b - 1
	Fn16233(m, ag, 8777808, c+16)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = ag
	goto b
V:
	ah = l0 + k<<2 + 124
	goto W
X:
	ak = 4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	m.StepsLeft = b - 1
	bV = Fn16624(m, d, j, C-ak, ai-base.B2i32(bU == 2)+ak, bR, bN)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bV
	goto Y
C:
	m.StepsLeft = b - 1
	am = Fn16623(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if am != 0 {
		e = am
		goto b
	}
	goto D
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if b6&32 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn16289(m, o)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
aa:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	an = ca - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(an)
	t = base.I32_extend8_s(an)
	if k < t {
		goto ab
	}
	ar = t
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+ar<<2+120)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cg
	m.StepsLeft = b - 1
	as = Fn16623(m, l0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if as != 0 {
		e = as
		goto b
	}
	goto F
Z:
	s = *(*int32)(unsafe.Add(a, uint32(o)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+144))
	*(*int32)(unsafe.Add(a, uint32(s)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+128))
	*(*int32)(unsafe.Add(a, uint32(s)+128)) = b8 - 1
	goto aa
ab:
	ao = t
	ap = t
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = ap - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(D)
	aq = *(*int32)(unsafe.Add(a, uint32(l0+120+ao<<2)))
	if aq == 0 {
		v = D
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if cb&32 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn16289(m, p)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	v = cf
m:
	E = base.I32_extend8_s(v)
	if k < E {
		ao = E
		ap = v
		goto ad
	}
	ar = E
	goto ac
ae:
	u = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+144))
	*(*int32)(unsafe.Add(a, uint32(u)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(u)+128))
	*(*int32)(unsafe.Add(a, uint32(u)+128)) = cd - 1
	v = D
	goto m
G:
	ci = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ci)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if uint32(at) <= uint32(j) {
		goto af
	}
	au = 1
ag:
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	e = av
	goto b
af:
	cj = at - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(cj)
	au = -1
	goto ag
H:
	m.StepsLeft = b - 1
	Fn16534(m, l0)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cm)
	goto I
J:
	ax = aw
	goto K
}
func Fn16706(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cr, g, cs, N, d, o, p, bd, be, aa, bf, ab, v, bg, bh int32
	var ct, bi, bj, ac, cu, cv, cw, bk, bl, i, cx, cy, cz, cA, cB, cC int32
	var cD, ad, ae, w, cE, af, cF, ag, ah, bm, bn, ai, cG, cH, aj, ak int32
	var cI, x, y, bo, bp, cJ, bq, z, O, c, q, br, al, am, bs, cK int32
	var an, ao, cL, ap, A, bt, bu, cM, bv, bw, aq, cN, cO, cP, bx, by int32
	var j, cQ, cR, cS, cT, cU, cV, cW, ar, as, B, cX, at, cY, au, av int32
	var bz, bA, P, cZ, aw, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, bB, bC, e, r, s, bD, bE, ax, bF, ay, C int32
	var bG, bH, dg, bI, bJ, az, dh, di, dj, bK, bL, k, dk, dl, dm, dn int32
	var do, dp, dq, aA, aB, D, dr, aC, ds, aD, aE, bM, bN, aF, dt, du int32
	var aG, aH, dv, E, F, bO, bP, dw, dx, G, f, t, bQ, bR, aI, bS int32
	var dy, aJ, Q, bT, dz, aK, H, bU, bV, dA, bW, bX, aL, dB, dC, dD int32
	var bY, bZ, l, dE, dF, dG, dH, dI, dJ, dK, aM, aN, I, dL, aO, dM int32
	var aP, aQ, b0, b1, R, dN, aR, aS, dO, aT, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, b2, aU, b3, S, b4, d5 int32
	var aV, u, n, d6, d7, d8, d9, ea, eb, ec, aW, ed, ee, ef, aX, T int32
	var aY, aZ, J, b5, b6, b7, K, eg, a0, a1, b8, eh, ei, ej, b9, a2 int32
	var U, a3, ek, ca, a4, cb, a5, L, V, a6, cc, cd, el, a7, a8, W int32
	var a9, em, ba, ce, en, eo, ep, X, Y, bb, eq, cf, cg, ch, er, ci int32
	var es, Z int32
	var cj, ck, cl, cm, cn, co, cp, cq, bc, et, eu, ev, ew, ex int64
	_, _, _, _ = c4, c6, dT, dV
	h = 0
	cr = m.G0
	g = cr - 16
	m.G0 = g
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if cs != 0 {
		goto J
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bC == 12 {
		goto K
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = dw
	f = dx
L:
	if uint32(G) <= uint32(f) {
		goto i
	}
	t = l0 + 176
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+f))))
	aI = int32(uint32(bR) >> 4)
	if 192 <= uint32(bR) {
		goto M
	}
	aJ = aI
	Q = 1
N:
	bT = aJ & 255
	cp = base.I64_extend_i32_u(Q) + (base.I64_extend_i32_u(f) + base.I64_extend_i32_u(aJ)&255)
	if uint64(cp) <= uint64(base.I64_extend_i32_u(G)) {
		aR = Q
		aS = bT
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint64(cp) <= uint64(base.I64_extend_i32_u(G-dz)) {
		aR = Q
		aS = bT
		goto j
	}
i:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = *(*int32)(unsafe.Add(a, uint32(dO)+8))
	if aT != 0 {
		goto O
	}
P:
	m.StepsLeft = b - 1
	dZ = Fn16263(m, 8806922, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = dZ
	m.StepsLeft = b - 1
	Fn16697(m, l0)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	if d4 != 0 {
		goto Q
	}
	b2 = 7
R:
	Z = b2
k:
	m.G0 = g + 16
	m.StepsLeft = b
	return Z
r:
	if cg&255 != 11 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ch == 0 {
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ci = er + ch*24 - 8
	ex = *(*int64)(unsafe.Add(a, uint32(ci)))
	*(*int64)(unsafe.Add(a, uint32(ci))) = ex + 1
s:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es + 1
	Z = cf
	goto k
t:
	b3 = al&15 - 13
	if 4294967294 <= uint32(b3) {
		goto S
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = ek + (aU + c)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ca
	a4 = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cb == a4 {
		bb = a4
		goto u
	}
	a5 = ca
	L = a4
	V = cb
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cc = V * 24
	cd = a6 + cc
	el = *(*int32)(unsafe.Add(a, uint32(cd-16)))
	if uint32(el) <= uint32(a5) {
		goto U
	}
	if uint32(b3) < 4294967294 {
		bb = L
		goto u
	}
	ce = V
V:
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	eo = *(*int32)(unsafe.Add(a, uint32(a6+ce*24-20)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(en+eo))))
	X = ep & 15
	Y = L
l:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(X)
	bb = Y
u:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	cf = bb
	cg = eq
	goto r
J:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if N == 12 {
		goto W
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = cJ
	O = bq
	c = bq
X:
	if uint32(z) <= uint32(c) {
		goto b
	}
	q = l0 + 176
	br = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(br+c))))
	am = int32(uint32(al) >> 4)
	if 192 <= uint32(al) {
		goto Y
	}
	an = am
	ao = 1
Z:
	cl = base.I64_extend_i32_u(ao) + (base.I64_extend_i32_u(c) + base.I64_extend_i32_u(an)&255)
	if uint64(base.I64_extend_i32_u(z)) < uint64(cl) {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an & 255
	aU = ao
	goto t
b:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if aw != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	da = Fn16263(m, 8806922, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = da
	m.StepsLeft = b - 1
	Fn16697(m, l0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if df != 0 {
		goto ae
	}
	bB = 7
af:
	Z = bB
	goto k
W:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(o) <= uint32(d) {
		x = h
		y = h
		goto c
	}
	p = l0 + 176
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+d))))
	aa = int32(uint32(be) >> 4)
	if 192 <= uint32(be) {
		goto ag
	}
	aj = 1
	ak = aa
ah:
	ck = base.I64_extend_i32_u(aj) + (base.I64_extend_i32_u(d) + base.I64_extend_i32_u(ak)&255)
	if uint64(base.I64_extend_i32_u(o)) < uint64(ck) {
		goto ai
	}
aj:
	x = aj
	y = ak & 255
c:
	bo = y + d + x
	if uint32(bo) < uint32(o) {
		goto ak
	}
	bp = d
al:
	z = o
	O = d
	c = bp
	goto X
ag:
	if aa == 12 {
		goto am
	}
	ab = g + 12
	v = *(*int32)(unsafe.Add(a, uint32(p)+4))
	switch aa - 13 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	bk = d + 8
	if uint32(v) <= uint32(bk) {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	i = bl + d
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if cx != 0 {
		goto d
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if cy != 0 {
		goto d
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if cz != 0 {
		goto d
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if cA != 0 {
		ag = 0
		ah = 0
		goto v
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	ad = cB<<16 | cC<<24 | cD<<8
	ae = bk + bl
	w = 9
w:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = ad | cE
	cj = base.I64_extend_i32_u(w) + (base.I64_extend_i32_u(af) + base.I64_extend_i32_u(d))
	if uint64(cj) <= uint64(base.I64_extend_i32_u(v)) {
		ag = w
		ah = af
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if uint64(base.I64_extend_i32_u(v-cF)) < uint64(cj) {
		goto m
	}
	ag = w
	ah = af
v:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ah
	ai = ag
x:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = ai
	y = cG
	goto c
ap:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bf+bd))))
	aj = 2
	ak = cH
	goto ah
am:
	bf = d + 1
	if uint32(bf) < uint32(o) {
		goto ap
	}
	x = 0
	y = h
	goto c
d:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = bn
	ai = bn
	goto x
m:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = bm
	ai = bm
	goto x
ao:
	bi = d + 4
	if uint32(v) <= uint32(bi) {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = bj + d
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ac+3))))
	ad = cu<<16 | cv<<24 | cw<<8
	ae = bi + bj
	w = 5
	goto w
an:
	bg = d + 2
	if uint32(v) <= uint32(bg) {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d+bh+1))))
	ad = ct << 8
	ae = bg + bh
	w = 3
	goto w
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint64(base.I64_extend_i32_u(o-cI)) < uint64(ck) {
		x = 0
		y = h
		goto c
	}
	goto aj
ak:
	bp = bo
	goto al
aq:
	ap = g + 8
	A = *(*int32)(unsafe.Add(a, uint32(q)+4))
	switch am - 13 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	bx = c + 8
	if uint32(A) <= uint32(bx) {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	j = by + c
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if cQ != 0 {
		goto e
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	if cR != 0 {
		goto e
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if cS != 0 {
		goto e
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if cT != 0 {
		au = 0
		av = 0
		goto y
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	ar = cU<<16 | cV<<24 | cW<<8
	as = bx + by
	B = 9
z:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = ar | cX
	cm = base.I64_extend_i32_u(B) + (base.I64_extend_i32_u(at) + base.I64_extend_i32_u(c))
	if uint64(cm) <= uint64(base.I64_extend_i32_u(A)) {
		au = B
		av = at
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if uint64(base.I64_extend_i32_u(A-cY)) < uint64(cm) {
		goto n
	}
	au = B
	av = at
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = av
	P = au
A:
	if P != 0 {
		aU = P
		goto t
	}
	goto b
Y:
	if am != 12 {
		goto aq
	}
	bs = c + 1
	if uint32(z) <= uint32(bs) {
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bs+br))))
	an = cK
	ao = 2
	goto Z
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint64(base.I64_extend_i32_u(z-cL)) < uint64(cl) {
		goto b
	}
	goto ab
e:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA
	P = bA
	goto A
n:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz
	P = bz
	goto A
as:
	bv = c + 4
	if uint32(A) <= uint32(bv) {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = bw + c
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aq+2))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	ar = cN<<16 | cO<<24 | cP<<8
	as = bv + bw
	B = 5
	goto z
ar:
	bt = c + 2
	if uint32(A) <= uint32(bt) {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c+bu+1))))
	ar = cM << 8
	as = bt + bu
	B = 3
	goto z
ac:
	c0 = *(*int32)(unsafe.Add(a, _consts[110]))
	if c0 != 0 {
		goto at
	}
au:
	c8 = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[c8].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ad
at:
	c1 = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 == 0 {
		c4 = 13710252
		c5 = *(*int32)(unsafe.Add(a, _consts[113]))
		*(*int32)(unsafe.Add(a, _consts[113])) = c5 - c2
		c6 = 13710288
		c7 = *(*int32)(unsafe.Add(a, _consts[114]))
		*(*int32)(unsafe.Add(a, _consts[114])) = c7 - 1
		goto au
	}
a:
	m.StepsLeft = b
	return 0
ae:
	bB = 1
	goto af
K:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(r) <= uint32(e) {
		E = h
		F = h
		goto f
	}
	s = l0 + 176
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+e))))
	ax = int32(uint32(bE) >> 4)
	if 192 <= uint32(bE) {
		goto av
	}
	aG = 1
	aH = ax
aw:
	co = base.I64_extend_i32_u(aG) + (base.I64_extend_i32_u(e) + base.I64_extend_i32_u(aH)&255)
	if uint64(base.I64_extend_i32_u(r)) < uint64(co) {
		goto ax
	}
ay:
	E = aH & 255
	F = aG
f:
	bO = E + e + F
	if uint32(bO) < uint32(r) {
		goto az
	}
	bP = e
aA:
	G = r
	f = bP
	goto L
av:
	if ax == 12 {
		goto aB
	}
	ay = g + 12
	C = *(*int32)(unsafe.Add(a, uint32(s)+4))
	switch ax - 13 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	bK = e + 8
	if uint32(C) <= uint32(bK) {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	k = bL + e
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if dk != 0 {
		goto g
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if dl != 0 {
		goto g
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if dm != 0 {
		goto g
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if dn != 0 {
		aD = 0
		aE = 0
		goto B
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	aA = do<<16 | dp<<24 | dq<<8
	aB = bK + bL
	D = 9
C:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = aA | dr
	cn = base.I64_extend_i32_u(D) + (base.I64_extend_i32_u(aC) + base.I64_extend_i32_u(e))
	if uint64(cn) <= uint64(base.I64_extend_i32_u(C)) {
		aD = D
		aE = aC
		goto B
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if uint64(base.I64_extend_i32_u(C-ds)) < uint64(cn) {
		goto o
	}
	aD = D
	aE = aC
B:
	*(*int32)(unsafe.Add(a, uint32(ay))) = aE
	aF = aD
D:
	dt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = dt
	F = aF
	goto f
aE:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bF+bD))))
	aG = 2
	aH = du
	goto aw
aB:
	bF = e + 1
	if uint32(bF) < uint32(r) {
		goto aE
	}
	E = h
	F = 0
	goto f
g:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN
	aF = bN
	goto D
o:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = bM
	aF = bM
	goto D
aD:
	bI = e + 4
	if uint32(C) <= uint32(bI) {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	az = bJ + e
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(az+2))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(az+1))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(az+3))))
	aA = dh<<16 | di<<24 | dj<<8
	aB = bI + bJ
	D = 5
	goto C
aC:
	bG = e + 2
	if uint32(C) <= uint32(bG) {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(e+bH+1))))
	aA = dg << 8
	aB = bG + bH
	D = 3
	goto C
ax:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if uint64(base.I64_extend_i32_u(r-dv)) < uint64(co) {
		E = h
		F = 0
		goto f
	}
	goto ay
az:
	bP = bO
	goto aA
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + aR + aS
	cf = 0
	cg = bC
	goto r
aF:
	aK = g + 8
	H = *(*int32)(unsafe.Add(a, uint32(t)+4))
	switch aI - 13 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	bY = f + 8
	if uint32(H) <= uint32(bY) {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	l = bZ + f
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if dE != 0 {
		goto h
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if dF != 0 {
		goto h
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if dG != 0 {
		goto h
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if dH != 0 {
		aP = 0
		aQ = 0
		goto E
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	aM = dI<<16 | dJ<<24 | dK<<8
	aN = bY + bZ
	I = 9
F:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = aM | dL
	cq = base.I64_extend_i32_u(I) + (base.I64_extend_i32_u(aO) + base.I64_extend_i32_u(f))
	if uint64(cq) <= uint64(base.I64_extend_i32_u(H)) {
		aP = I
		aQ = aO
		goto E
	}
	dM = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if uint64(base.I64_extend_i32_u(H-dM)) < uint64(cq) {
		goto p
	}
	aP = I
	aQ = aO
E:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aQ
	R = aP
G:
	if R == 0 {
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = R
	aS = dN
	goto j
M:
	if aI != 12 {
		goto aF
	}
	bS = f + 1
	if uint32(G) <= uint32(bS) {
		goto i
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bS+bQ))))
	aJ = dy
	Q = 2
	goto N
h:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = b1
	R = b1
	goto G
p:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0
	R = b0
	goto G
aH:
	bW = f + 4
	if uint32(H) <= uint32(bW) {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = bX + f
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aL+2))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aL+3))))
	aM = dB<<16 | dC<<24 | dD<<8
	aN = bW + bX
	I = 5
	goto F
aG:
	bU = f + 2
	if uint32(H) <= uint32(bU) {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(f+bV+1))))
	aM = dA << 8
	aN = bU + bV
	I = 3
	goto F
O:
	dP = *(*int32)(unsafe.Add(a, _consts[110]))
	if dP != 0 {
		goto aI
	}
aJ:
	dX = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[dX].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto P
aI:
	dQ = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = 13710252
	dU = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = dU - dR
	dV = 13710288
	dW = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = dW - 1
	goto aJ
Q:
	b2 = 1
	goto R
S:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(S) < uint32(b4) {
		goto aK
	}
	aV = b4<<1 + 3
	bc = base.I64_extend_i32_u(aV) * 24
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == 0 {
		goto aL
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+364))
	if uint32(d8) <= uint32(n) {
		goto q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+356))
	if uint32(d9) <= uint32(n) {
		goto aM
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u)+360))
	if uint32(n) < uint32(ea) {
		goto q
	}
	et = int64(*(*uint16)(unsafe.Add(a, uint32(u)+318)))
	if uint64(bc) <= uint64(et) {
		aX = S
		T = n
		aY = O
		aZ = N
		goto H
	}
q:
	m.StepsLeft = b - 1
	eb = Fn16259(m, u, n, bc)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	aW = eb
aN:
	if aW == 0 {
		goto aO
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aX = ef
	T = aW
	aY = ee
	aZ = ed
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aV
	J = aX
	b5 = T
	b6 = aY
	b7 = aZ
aP:
	K = b5 + J*24
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = -1
	eg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*uint32)(unsafe.Add(a, uint32(K)+12)) = uint32(eu)
	a0 = aU + c
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = eg + a0
	a1 = 0
	if J == a1 {
		a2 = J
		U = a1
		goto I
	}
	b8 = 0
	if b7&255 == b8 {
		a2 = J
		U = b8
		goto I
	}
	m.StepsLeft = b - 1
	Fn16707(m, l0)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if ej != 0 {
		goto aQ
	}
	b9 = 0
aR:
	a2 = ei
	U = b9
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	a3 = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a3
	if a3 == 0 {
		X = a1
		Y = U
		goto l
	}
	a5 = a0
	L = U
	V = a3
	goto T
aK:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = S
	b5 = d5
	b6 = O
	b7 = N
	goto aP
aL:
	m.StepsLeft = b - 1
	d6 = Fn16258(m, u, bc)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	aW = d6
	goto aN
aM:
	if 6 <= uint32(aV) {
		goto q
	}
	aX = S
	T = n
	aY = O
	aZ = N
	goto H
aO:
	Z = 7
	goto k
aQ:
	b9 = 7
	goto aR
U:
	a7 = V - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a7
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(cd-12))))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ev
	a8 = 0
	if a7 == a8 {
		X = a8
		Y = L
		goto l
	}
	W = a6 + cc - 40
	a9 = a7
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(a5) < uint32(em) {
		goto aT
	}
	ba = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ba
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(W+4))))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = ew
	if ba != 0 {
		W = W - 24
		a9 = ba
		goto aS
	}
	X = a8
	Y = L
	goto l
aT:
	ce = a9
	goto V
}
func Fn16710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, c, d, E, e, ap, l, K, L, aq, a8, N, O, a9, P, x int32
	var ar, as, ba, at, au, Q, bb, bc, bd, av, aw, n, be, bf, bg, bh int32
	var bi, bj, bk, R, S, y, bl, T, bm, U, V, ax, ay, F, az, bn int32
	var bo, o, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, p, i int32
	var G, z, A, aA, aB, bB, bC, W, X, bD, aC, aD, Y, aE, bE, aF int32
	var aG, bF, H, Z, bG, bH, bI, aH, aI, bJ, bK, B, bL, bM, bN, bO int32
	var bP, t, bQ, bR, bS, bT, C, aJ, g, bU, aK, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, u, cd, ce int32
	var cf, cg, ch, ci, D, cj, ck, cl, cm, j, aL, h, v, aa, aM, aN int32
	var f, aO, aP, cn, co, ab, aQ, aR, cp, cq, cr, I, ac, ad, cs, ct int32
	var cu, cv, q, ae, aS, aT, af, cw, cx, cy, cz, cA, cB, cC, aU, cD int32
	var aV, cE, cF, aW, cG, cH, r, aX, cI, cJ int32
	var aY, aZ, a0, J, ag, w, ah, k, a1, a2, a3, a4, s int64
	var ai, aj, ak, al, am, a5, a6, an, ao float64
	_, _, _, _, _, _, _ = bn, bE, bN, b7, b9, cE, cI
	a7 = m.G0
	c = a7 - 208
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) <= uint32(l1) {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ap + l1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	L = int32(uint32(K) >> 4)
	if 192 <= uint32(K) {
		goto t
	}
	N = 1
	O = L
u:
	aY = base.I64_extend_i32_u(N) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(O)&255)
	if uint64(base.I64_extend_i32_u(E)) < uint64(aY) {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	o = N
x:
	switch K & 15 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3, 4:
		goto B
	case 5, 6:
		goto C
	case 7, 10:
		goto D
	case 8, 9:
		goto E
	case 11, 12:
		goto F
	default:
		r = d
	}
c:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aX
	m.StepsLeft = b - 1
	cI = Fn16299(m, r, 8806922, -1, aX, -1)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
b:
	m.G0 = c + 208
	m.StepsLeft = b
	return
e:
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = az
	m.StepsLeft = b - 1
	bn = Fn16299(m, d, 8806922, -1, az, -1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
G:
	P = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch L - 13 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	av = l1 + 8
	if uint32(x) <= uint32(av) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = aw + l1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if be != 0 {
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if bf != 0 {
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	if bg != 0 {
		goto f
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if bh != 0 {
		U = 0
		V = 0
		goto n
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(n+7))))
	R = bi<<16 | bj<<24 | bk<<8
	S = av + aw
	y = 9
o:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = R | bl
	aZ = base.I64_extend_i32_u(y) + (base.I64_extend_i32_u(T) + base.I64_extend_i32_u(l1))
	if uint64(aZ) <= uint64(base.I64_extend_i32_u(x)) {
		U = y
		V = T
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(x-bm)) < uint64(aZ) {
		goto i
	}
	U = y
	V = T
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = V
	F = U
p:
	if F != 0 {
		o = F
		goto x
	}
	goto e
t:
	if L != 12 {
		goto G
	}
	aq = l1 + 1
	if uint32(E) <= uint32(aq) {
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+ap))))
	N = 2
	O = a8
	goto u
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(E-a9)) < uint64(aY) {
		goto e
	}
	goto w
f:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = ay
	F = ay
	goto p
i:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	F = ax
	goto p
I:
	at = l1 + 4
	if uint32(x) <= uint32(at) {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = au + l1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	R = bb<<16 | bc<<24 | bd<<8
	S = at + au
	y = 5
	goto o
H:
	ar = l1 + 2
	if uint32(x) <= uint32(ar) {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1+as+1))))
	R = ba << 8
	S = ar + as
	y = 3
	goto o
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn16364(m, l2)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
F:
	switch l3 {
	case 0:
		goto J
	default:
	case 2:
		goto j
	}
K:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = s
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cC + o
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	cD = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(cD)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 42
	aV = c + 16
	m.StepsLeft = b - 1
	cE = Fn16732(m, c+144, aU, aV)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aW = 0
	m.StepsLeft = b - 1
	Fn16733(m, aV, aW, aW)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
E:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = base.I64_extend_i32_u(D) + 1
	if e != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	cl = Fn16244(m, a4)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	j = cl
M:
	if j == 0 {
		goto g
	}
	aL = 0
	if D != 0 {
		goto N
	}
	af = aL
O:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(af+j))) = uint8(cw)
	m.StepsLeft = b - 1
	Fn16362(m, l2, j, af, 1, 10717)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
D:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn16362(m, l2, o+l, ch, 1, -1)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
C:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		r = d
		goto c
	}
	aJ = o + l
	if aJ == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn16258(m, e, base.I64_extend_i32_s(C)+1)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	if C != 0 {
		goto P
	}
Q:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(g+C))) = uint8(aK)
	m.StepsLeft = b - 1
	bV = Fn16461(m, g, c+16)
	a = m.M
	b = m.StepsLeft
	if e == aK {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(bW) <= uint32(g) {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(bX) <= uint32(g) {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(g) < uint32(bZ) {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = g
k:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bV <= 0 {
		r = u
		goto c
	}
	ao = *(*float64)(unsafe.Add(a, uint32(c)+16))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if cd&144 != 0 {
		goto S
	}
	cf = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(cf)
T:
	if base.F64_ne(ao, ao) != 0 {
		goto b
	}
	cg = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(cg)
	*(*float64)(unsafe.Add(a, uint32(u))) = ao
	goto b
B:
	p = o + l
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = 0
	if i == 0 {
		goto U
	}
	G = 2
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	A = base.B2i32(z == 43) | base.B2i32(z == 45)
	aA = A | G
	if uint32(i) <= uint32(aA) {
		goto l
	}
	aB = p + A
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bB != 48 {
		goto l
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if bC|32 != 120 {
		goto l
	}
	J = a0
	ai = float64(1)
	W = aA
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p+W))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[109]))))
	if bD&8 == 0 {
		H = G
		goto h
	}
	if 1152921504606846976 <= uint64(J) {
		goto W
	}
	ag = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(X<<1))>>7)&9+X)&15) | J<<4
	aj = ai
X:
	aC = W + 1
	if uint32(aC) < uint32(i) {
		J = ag
		ai = aj
		W = aC
		goto V
	}
	k = ag
	am = aj
Y:
	if base.F64_gt(am, float64(1)) == 0 {
		goto Z
	}
aa:
	a5 = base.F64_mul(am, base.F64_convert_i64_u(k))
	if z != 45 {
		goto ab
	}
	a6 = base.F64_neg(a5)
ac:
	*(*float64)(unsafe.Add(a, uint32(c+144))) = a6
	Z = 1
s:
	switch Z {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		r = d
		goto c
	}
A:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bx != 0 {
		r = d
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if by&144 != 0 {
		goto af
	}
	bA = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bA)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto b
z:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bt != 0 {
		r = d
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if bu&144 != 0 {
		goto ag
	}
	bw = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	goto b
y:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bp != 0 {
		r = d
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if bq&144 == 0 {
		bs = 1
		*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bs)
		goto b
	}
	m.StepsLeft = b - 1
	Fn16300(m, d)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
ag:
	m.StepsLeft = b - 1
	Fn16298(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
af:
	m.StepsLeft = b - 1
	Fn16298(m, d, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
ae:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aI = p + (base.B2i32(aH == 45) | base.B2i32(aH == 43))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bJ == 48 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	B = Fn16258(m, e, base.I64_extend_i32_s(i)+1)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if B == 0 {
		goto g
	}
	if i != 0 {
		goto aj
	}
ak:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(i+B))) = uint8(bM)
	m.StepsLeft = b - 1
	bN = Fn16461(m, B, c+144)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16260(m, e, B)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = bP
al:
	an = *(*float64)(unsafe.Add(a, uint32(c)+144))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if bQ&144 != 0 {
		goto am
	}
	bS = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(bS)
an:
	if base.F64_ne(an, an) != 0 {
		goto b
	}
	bT = 8
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(bT)
	*(*float64)(unsafe.Add(a, uint32(t))) = an
	goto b
ad:
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if bG&144 != 0 {
		goto ao
	}
	bI = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bI)
	*(*int64)(unsafe.Add(a, uint32(d))) = a3
	goto b
U:
	Z = 2
	goto s
h:
	Z = H
	goto s
l:
	if uint32(i) <= uint32(A) {
		H = G
		goto h
	}
	aD = i - A
	w = a0
	ak = float64(1)
	Y = p + A
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if uint32((aE-58)&255) < 246 {
		H = G
		goto h
	}
	bE = base.B2i32(uint64(w) < 1152921504606846976)
	if uint64(w) < 1152921504606846976 {
		goto aq
	}
	al = base.F64_mul(ak, float64(10))
ar:
	if uint64(w) < 1152921504606846976 {
		goto as
	}
	ah = w
at:
	aF = 1
	aG = aD - aF
	if aG != 0 {
		aD = aG
		w = ah
		ak = al
		Y = Y + aF
		goto ap
	}
	k = ah
	am = al
	goto Y
W:
	ag = J
	aj = base.F64_mul(ai, float64(16))
	goto X
aq:
	al = ak
	goto ar
as:
	ah = w*10 + base.I64_extend_i32_u(aE)&255 - 48
	goto at
au:
	if k == int64(-9223372036854775807-1) {
		goto av
	}
	a1 = 0 - k
aw:
	if z != 45 {
		goto ax
	}
	a2 = a1
ay:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = a2
	H = 0
	goto h
Z:
	bF = base.B2i32(z != 45)
	if base.B2i32(bF|base.B2i32(k != int64(-9223372036854775807-1)) == 0)|base.B2i32(0 <= k) != 0 {
		goto au
	}
	goto aa
ab:
	a6 = a5
	goto ac
av:
	a1 = k
	goto aw
ax:
	a2 = k
	goto ay
ao:
	m.StepsLeft = b - 1
	Fn16298(m, d, a3)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
ah:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	if bK|32 == 120 {
		t = d
		goto al
	}
	goto ai
aj:
	base.MemoryCopy(m, B, p, i)
	goto ak
am:
	m.StepsLeft = b - 1
	Fn16300(m, t)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto an
P:
	base.MemoryCopy(m, g, aJ, C)
	goto Q
q:
	b3 = *(*int32)(unsafe.Add(a, _consts[110]))
	if b3 != 0 {
		goto az
	}
aA:
	cb = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[cb].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto k
r:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if b1 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn16238(m, e, g)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto k
R:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = g
	goto k
az:
	b4 = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = 13710252
	b8 = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = b8 - b5
	b9 = 13710288
	ca = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ca - 1
	goto aA
S:
	m.StepsLeft = b - 1
	Fn16300(m, u)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto T
L:
	m.StepsLeft = b - 1
	cj = Fn16258(m, e, a4)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	j = cj
	goto M
N:
	h = aL
	v = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = v + (o + l)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aM == 92 {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(aM)
	ae = h + 1
	aS = v
aD:
	aT = aS + 1
	if uint32(aT) < uint32(D) {
		h = ae
		v = aT
		goto aB
	}
	af = ae
	goto O
aC:
	m.StepsLeft = b - 1
	aN = Fn16722(m, aa, D-v, c+16)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto aE
	}
	if 127 < uint32(f) {
		goto aF
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(h+j))) = uint8(f)
	q = h + 1
d:
	ae = q
	aS = v + aN - 1
	goto aD
aF:
	if uint32(f) <= 2047 {
		goto aG
	}
	if uint32(f) <= 65535 {
		goto aH
	}
	if f == 629145 {
		q = h
		goto d
	}
	I = h + j
	ac = 63
	ad = 128
	cs = f&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(I+3))) = uint8(cs)
	ct = int32(uint32(f)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ct)
	cu = int32(uint32(f)>>6)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(I+2))) = uint8(cu)
	cv = int32(uint32(f)>>12)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(I+1))) = uint8(cv)
	q = h + 4
	goto d
aE:
	if v+aN != D {
		goto m
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aa+1))))
	switch aO - 10 {
	case 0, 3:
		q = h
		goto d
	case 1, 2:
		goto m
	default:
	}
	if aO != 226 {
		goto m
	}
	q = h
	goto d
aG:
	aP = h + j
	cn = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aP+1))) = uint8(cn)
	co = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(co)
	q = h + 2
	goto d
aH:
	ab = h + j
	aQ = 63
	aR = 128
	cp = f&aQ | aR
	*(*uint8)(unsafe.Add(a, uint32(ab+2))) = uint8(cp)
	cq = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cq)
	cr = int32(uint32(f)>>6)&aQ | aR
	*(*uint8)(unsafe.Add(a, uint32(ab+1))) = uint8(cr)
	q = h + 3
	goto d
j:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn16362(m, l2, l, cA+o, 0, -1)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
J:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+8)))
	if cz&16 == 0 {
		goto K
	}
	goto j
	goto j
}
func Fn17061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, b, v, w, ai, x, aj, ak, al, j, e, am, an, y, k, z int32
	var d, f, A, ao, l, ap, aq, B, C, ar, D, as, at, au, E, n int32
	var F, G, av, aw, ax, H, ay, az, aA, aB, I, i, h, aC, J, K int32
	var aD, aE, aF, aG, aH, L, aI, aJ, aK, o, N, aL, p, q, aM, O int32
	var aN, aO, aP, r, P, Q, aQ, aR, aS, R, aT, aU, S, aV, T, U int32
	var aW, aX, aY, V, W, aZ, a0, X, Y, a1, a2, a3, a4, s, Z, a5 int32
	var a6, aa, t, a7, ab, ac, a8, a9, ba, u, bb, bc, bd, ad, be, bf int32
	var bg, g, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, ae, bz, af, bA, bB, bC, bD, bE, ag int32
	var bF, bG, bH int64
	_, _ = bs, bu
	ah = m.G0
	b = ah - 256
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if v != 0 {
		goto n
	}
	w = l0
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+241)))
	if ai != 2 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+83)))
	if ak == 0 {
		goto p
	}
	j = 13710664
q:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if am != 0 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+68)))
	y = 48
	k = l2 + an*y + 8
	z = 1
	d = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	f = *(*int32)(unsafe.Add(a, uint32(d)+40))
	A = f & y
	if A != 0 {
		l = z
		goto g
	}
	if f&1024 == 0 {
		goto r
	}
s:
	l = base.B2i32(l4&3 != 0)
g:
	ap = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4294967296000000100
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if l != 0 {
		goto t
	}
	B = 8809005
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	if aq&4 != 0 {
		goto v
	}
	C = 8993003
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 128
	m.StepsLeft = c - 1
	Fn16253(m, b+232, 8504532, b+112)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if f&1280 == 0 {
		goto x
	}
	s = 0
	if base.B2i32(f&256 == s)|base.B2i32(f&15 == s) == s {
		goto y
	}
	if f&1024 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ac = ab + 21
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(a8) <= uint32(ac) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ac
	ba = *(*int32)(unsafe.Add(a, uint32(b)+236))
	u = ba + ab
	bF = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(u)+13)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(u))) = bH
A:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	if bb&4 != 0 {
		goto B
	}
	ad = 8506039
C:
	m.StepsLeft = c - 1
	Fn16253(m, b+232, ad, b+48)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
b:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if bf&8 != 0 {
		goto D
	}
E:
	g = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if g == 0 {
		goto c
	}
	if e == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+364))
	if uint32(bh) <= uint32(g) {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(bi) <= uint32(g) {
		goto F
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(g) < uint32(bk) {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = g
c:
	by = 249
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(by)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ae == 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+bz))) = uint8(af)
	bA = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bA == af {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+253)))
	if bB&4 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	bC = Fn16261(m, b+232)
	a = m.M
	c = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ag = bC
G:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ag
f:
	m.G0 = b + 256
	m.StepsLeft = c
	return
n:
	w = v
	goto o
p:
	al = *(*int32)(unsafe.Add(a, uint32(x)+104))
	j = al + l1*20
	goto q
r:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if ao != 0 {
		l = z
		goto g
	}
	goto s
t:
	B = 8816283
	goto u
v:
	C = 8795299
	goto w
a:
	m.StepsLeft = c
	return
x:
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	as = *(*int32)(unsafe.Add(a, uint32(k)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+28)))
	if at&128 != 0 {
		goto H
	}
I:
	if f&131072 != 0 {
		n = 8782174
		goto e
	}
	if f&16384 != 0 {
		n = 8782207
		goto e
	}
	if f&67108928 != 0 {
		goto J
	}
	E = 8510847
K:
	n = E
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+248))
	G = F + 7
	av = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(av) <= uint32(G) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = G
	ax = *(*int32)(unsafe.Add(a, uint32(b)+236))
	H = ax + F
	ay = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(H)+3)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(H))) = az
M:
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	m.StepsLeft = c - 1
	Fn16253(m, b+232, n, b+32)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+46)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if h == 0 {
		goto N
	}
O:
	J = *(*int32)(unsafe.Add(a, uint32(b)+248))
	K = J + 2
	aD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(aD) <= uint32(K) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = K
	aF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aG = 10272
	*(*uint16)(unsafe.Add(a, uint32(aF+J))) = uint16(aG)
Q:
	if h == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	switch L - 65534 {
	case 0:
		o = 8836084
		goto k
	case 1:
		goto R
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+base.I32_extend16_s(L)*12)))
	o = aK
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if I != 0 {
		goto S
	}
	N = 8835769
T:
	m.StepsLeft = c - 1
	Fn16253(m, b+232, N, b+16)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if h == 1 {
		goto j
	}
	p = 2
	q = 1
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(aM+p))))
	switch O - 65534 {
	case 0:
		r = 8836084
		goto l
	case 1:
		goto V
	default:
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_extend16_s(O)*12)))
	r = aP
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Q = P + 5
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(aQ) <= uint32(Q) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Q
	aS = *(*int32)(unsafe.Add(a, uint32(b)+236))
	R = aS + P
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if uint32(q) < uint32(I) {
		goto Y
	}
	S = 8835769
Z:
	m.StepsLeft = c - 1
	Fn16253(m, b+232, S, b)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	T = q + 1
	if h != T {
		p = p + 2
		q = T
		goto U
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if U&32 != 0 {
		goto aa
	}
	V = h
	W = U
ab:
	if W&16 != 0 {
		goto ac
	}
ad:
	X = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Y = X + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if uint32(a1) <= uint32(Y) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Y
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a4 = 41
	*(*uint8)(unsafe.Add(a, uint32(a3+X))) = uint8(a4)
	goto b
af:
	if l == 0 {
		goto b
	}
	n = 8780105
	goto e
H:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(D)+55)))
	if au&3 == 2 {
		goto af
	}
	goto I
J:
	E = 8510838
	goto K
L:
	m.StepsLeft = c - 1
	Fn16248(m, b+232, 8949153, 7)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto M
N:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aC&48 == 0 {
		goto b
	}
	goto O
P:
	m.StepsLeft = c - 1
	Fn16248(m, b+232, 8924623, 2)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto Q
R:
	o = 8717463
	goto k
S:
	N = 8907164
	goto T
V:
	r = 8717463
	goto l
W:
	m.StepsLeft = c - 1
	Fn16248(m, b+232, 8949561, 5)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto X
Y:
	S = 8907164
	goto Z
aa:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	m.StepsLeft = c - 1
	Fn17101(m, b+232, i, aW, h, h, 8851839)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	V = 1
	W = aY
	goto ab
ac:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	m.StepsLeft = c - 1
	Fn17101(m, b+232, i, aZ, h, V, 8852215)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn16248(m, b+232, 8924471, 1)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8717463
	Z = b + 232
	m.StepsLeft = c - 1
	Fn16253(m, Z, 8506664, b+96)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if f&5 != 0 {
		t = 61
		goto m
	}
	if A == 48 {
		goto ag
	}
	if f&32 != 0 {
		goto ah
	}
	aa = 60
ai:
	t = aa
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	m.StepsLeft = c - 1
	Fn16253(m, b+232, 8915415, b - -64)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8717463
	m.StepsLeft = c - 1
	Fn16253(m, Z, 8510951, b+80)
	a = m.M
	c = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = 60
	goto m
ah:
	aa = 62
	goto ai
z:
	m.StepsLeft = c - 1
	Fn16248(m, b+232, 8948381, 21)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto A
B:
	ad = 8504939
	goto C
D:
	m.StepsLeft = c - 1
	Fn16253(m, b+232, 8807964, 0)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto E
h:
	bo = *(*int32)(unsafe.Add(a, _consts[110]))
	if bo != 0 {
		goto aj
	}
ak:
	bw = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = c - 1
	m.T0[bw].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
i:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+536))
	if bm == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn16238(m, e, g)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto c
F:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+352)) = g
	goto c
aj:
	bp = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 13710252
	bt = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = bt - bq
	bu = 13710288
	bv = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = bv - 1
	goto ak
d:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ag = bE
	goto G
}
func Fn17107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aE, c, aF, h, u, j, E, ai, aG, aH, aI, aJ, aK, aL, aM int32
	var aj, aN, F, aO, o, g, G, H, v, ak, aP, aQ, aR, aS, al, i int32
	var w, am, aT, an, aU, I, aV, r, d, aW, aX, aY, J, aZ, a0, a1 int32
	var a2, K, a3, a4, a5, a6, L, p, a7, a8, N, O, a9, P, ba, Q int32
	var R, bb, S, bc, bd, x, ao, be, ap, T, bf, bg, bh, bi, U, bj int32
	var bk, bl, bm, V, k, bn, W, bo, X, bp, Y, Z, bq, aa, br, bs int32
	var bt, l, aq, bu, f, bv, ar, bw, bx, as, by, bz, bA, bB, y, bC int32
	var bD, e, at, z, ab, au, bE, bF, bG, av, A, ac, aw, bH, bI, B int32
	var bJ, s, ax, ad, ay, bK, bL, ae, bM, az, bN, bO, bP, C, aA, aB int32
	var af, ag, bQ, bR, bS, aC, bT, bU, bV, bW, bX, bY, aD int32
	var n, q, D, ah int64
	_, _, _, _ = bN, bQ, bT, bW
	t = 0
	aE = m.G0
	c = aE - 176
	m.G0 = c
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aF&8 == t {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if l1 != h+8 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = c + 108
	ai = 0
	base.MemoryFill(m, E, ai, int32(68))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	aH = Fn16847(m, u, aG, ai)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c + 48
	m.StepsLeft = b - 1
	Fn16851(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aL == 0 {
		goto n
	}
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aj != 0 {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < aO {
		goto r
	}
	f = t
s:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bv != 0 {
		goto d
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ar
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	bw = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if bw == ar {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l2
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(by)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	m.StepsLeft = b - 1
	bz = Fn16818(m, c+8, f)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+83)))
	if bB != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bD = m.G0
	e = bD - 32
	m.G0 = e
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10814
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10786
	if f == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at <= 0 {
		goto b
	}
	z = at
	ab = f + 8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if au != 0 {
		goto w
	}
	if z < 2 {
		goto f
	}
x:
	z = z - 1
	ab = ab + 16
	goto v
e:
	m.G0 = c + 176
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn16853(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn16416(m, u, aj)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto q
r:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = t
	G = t
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = F + 8 + G<<4
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	if v == 0 {
		l = g
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak != 180 {
		goto z
	}
A:
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if aS <= 0 {
		l = g
		goto c
	}
	al = 0
	i = g
	w = al
	am = al
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = aT + w
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(an+10))))
	if aU&2 != 0 {
		x = i
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(an)))
	if I != 0 {
		goto C
	}
	r = 0
D:
	m.StepsLeft = b - 1
	d = Fn16258(m, o, base.I64_extend_i32_u(r+53))
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if d != 0 {
		goto E
	}
F:
	if i == 0 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a3 <= K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	L = i + K<<4
	*(*int32)(unsafe.Add(a, uint32(L+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(L+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(L+8))) = d
	p = i
h:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+83)))
	if a7 != 0 {
		x = p
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	N = p + a8<<4 - 8
	O = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a9+w)))
	if P == O {
		S = O
		goto i
	}
	m.StepsLeft = b - 1
	ba = Fn18585(m, P)
	a = m.M
	b = m.StepsLeft
	Q = ba + 1
	m.StepsLeft = b - 1
	R = Fn16258(m, o, base.I64_extend_i32_u(Q))
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if R == 0 {
		S = O
		goto i
	}
	if Q != 0 {
		goto I
	}
J:
	S = R
i:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = S
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(N)+9)))
	bd = bc & 65532
	*(*uint16)(unsafe.Add(a, uint32(N)+9)) = uint16(bd)
	x = p
g:
	ao = am + 1
	be = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	if ao < be {
		i = x
		w = w + 12
		am = ao
		goto B
	}
	l = x
c:
	aq = G + 1
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if aq < bu {
		g = l
		G = aq
		goto y
	}
	f = l
	goto s
j:
	ap = 0
	m.StepsLeft = b - 1
	T = Fn16828(m, o, v, ap, ap)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if g == 0 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bj <= U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	V = g + U<<4
	*(*int32)(unsafe.Add(a, uint32(V+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(V+8))) = T
	k = g
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+83)))
	if bn != 0 {
		l = k
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if W == 0 {
		l = k
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	X = k + bo<<4 - 8
	m.StepsLeft = b - 1
	bp = Fn18585(m, W)
	a = m.M
	b = m.StepsLeft
	Y = bp + 1
	m.StepsLeft = b - 1
	Z = Fn16258(m, o, base.I64_extend_i32_u(Y))
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aa = 0
	if base.B2i32(Z == aa)|base.B2i32(Y == aa) == aa {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Z
	br = int32(*(*uint16)(unsafe.Add(a, uint32(X)+9)))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(H)+9)))
	bt = br&65532 | bs&3
	*(*uint16)(unsafe.Add(a, uint32(X)+9)) = uint16(bt)
	l = k
	goto c
z:
	if ak != 142 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if aQ != 180 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8500670, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto A
C:
	m.StepsLeft = b - 1
	aV = Fn18585(m, I)
	a = m.M
	b = m.StepsLeft
	r = aV & 1073741823
	goto D
E:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	aX = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+34)) = uint16(aX)
	aY = 60
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aY)
	J = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	if r != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(r+J))) = uint8(aZ)
	goto F
O:
	base.MemoryCopy(m, J, I, r)
	goto P
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a1 = Fn16770(m, a0, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	p = a1
	goto h
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	a5 = Fn16839(m, a4, i, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	p = a5
	goto h
I:
	base.MemoryCopy(m, R, P, Q)
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bh = Fn16770(m, bg, T)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	k = bh
	goto k
L:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bl = Fn16839(m, bk, g, T)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	k = bl
	goto k
M:
	base.MemoryCopy(m, Z, W, Y)
	goto N
d:
	if f != 0 {
		goto Q
	}
l:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aD
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(aD)
	goto e
t:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = bx
	as = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = as + 1
	goto u
b:
	m.G0 = e + 32
	B = bC + 1
	*(*int32)(unsafe.Add(a, uint32(h)+100)) = B
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y + bJ + 2
	if y <= 0 {
		goto R
	}
	s = B
	ax = y
	ad = f + 8
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn16938(m, l0, ay, s)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bL = Fn16909(m, ay)
	a = m.M
	b = m.StepsLeft
	if bL != 69 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if bM <= ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = ae + 1
	bP = *(*int32)(unsafe.Add(a, uint32(j)+104))
	C = bP + ae*20
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(C))) = 88
m:
	aA = 1
	aB = ax - aA
	if aB != 0 {
		s = s + aA
		ax = aB
		ad = ad + 16
		goto S
	}
	af = y
U:
	ag = B + af
	m.StepsLeft = b - 1
	bQ = Fn16676(m, j, 98, B, af, ag)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aC = ag + 1
	m.StepsLeft = b - 1
	bT = Fn16675(m, j, 128, bS, aC)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)+92))
	m.StepsLeft = b - 1
	bW = Fn16676(m, j, 129, bV, ag, aC)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
V:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	if bG == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10763
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10815
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av <= 0 {
		goto b
	}
	A = av
	ac = f + 8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aw != 0 {
		goto X
	}
	if A < 2 {
		goto b
	}
Y:
	A = A - 1
	ac = ac + 16
	goto W
f:
	goto V
w:
	m.StepsLeft = b - 1
	bE = Fn16396(m, e, au)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto f
	}
	if 1 < z {
		goto x
	}
	goto f
X:
	m.StepsLeft = b - 1
	bH = Fn16396(m, e, aw)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto b
	}
	if 1 < A {
		goto Y
	}
	goto b
R:
	af = 0
	goto U
T:
	az = 0
	m.StepsLeft = b - 1
	bN = Fn16410(m, j, 88, s, az, az)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
Q:
	m.StepsLeft = b - 1
	Fn16416(m, u, f)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn17244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, Y, aN, aO, aP, aQ, x, y, aR, aS, Z, aT, aU, aV, j int32
	var aW, aa, z, aX, ab, s, D, k, ac, E, F, aY, aZ, ad, G, H int32
	var ae, a0, a1, I, J, K, af, ag, ah, L, ai, N, aj, l, ak, al int32
	var am, O, a2, an, ao, ap, t, a3, aq, f, P, ar, as, a4, n, h int32
	var a5, a6, a7, a8, at, a9, ba, bb, e, bc, bd, be, bf, bg, Q, bh int32
	var bi, bj, R, bk, au, av, bl, bm, bn, d, aw, S, bo, bp, c, bq int32
	var br, bs, bt, A, ax, bu, bv, bw, bx, by, u, T, bz, bA, ay, az int32
	var bB, bC, bD, v, bE, aA, bF, bG, bH, bI, bJ, aB, U, bK, bL, bM int32
	var bN, V, bO, W, aC, bP, bQ, bR, bS, aD, bT, bU, bV, bW, bX, aE int32
	var bY, bZ, b0, aF, aG, b1, b2, w, o, B, b3, b4, b5, g, b6, b7 int32
	var b8, r int32
	var X, aH, aI, aJ, aK, p, q, aL, b9, ca, aM int64
	_, _ = bi, bZ
	i = 0
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	X = int64(1) << (uint(base.I64_extend_i32_u(C)) % 64)
	if X&-6148914691236517206 != 0 {
		r = i
		goto d
	}
	if base.B2i32(X&1125899907104772 == 0)|base.B2i32(3 < uint32(l2)) != 0 {
		f = i
		goto c
	}
	Y = 514
	if C&Y != Y {
		goto i
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aN != 1 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = aO
v:
	if x == 0 {
		f = i
		goto c
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if y&2 == 0 {
		goto j
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if aR != 1 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = aS
e:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+232))
	if aa == 0 {
		f = i
		goto c
	}
	z = aa
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aX == -429938 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ab != 0 {
		z = ab
		goto w
	}
	f = i
c:
	P = l2 & 2
	if P != 0 {
		goto y
	}
	ar = l0
z:
	as = l2 & 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	h = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a7 != 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = bm
D:
	if d == 0 {
		goto E
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	if h == aw {
		c = d
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = base.I64_extend_i32_u(S)
	if n == 0 {
		aF = S
		aG = d
		aM = aL
		goto l
	}
	m.StepsLeft = b - 1
	bo = Fn16258(m, n, aL)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	w = S
	o = d
	B = bo
F:
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B == 0 {
		goto G
	}
	if w != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+37)))
	*(*uint8)(unsafe.Add(a, uint32(o)+37)) = uint8(b4)
	m.StepsLeft = b - 1
	Fn16739(m, h)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return o
d:
	m.StepsLeft = b
	return r
i:
	if C&1 != 0 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	aP = Fn16251(m, l1, 1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ == 0 {
		x = aP
		goto v
	}
a:
	m.StepsLeft = b
	return 0
j:
	if y&16 != 0 {
		goto J
	}
	if y&1 != 0 {
		j = 0
		goto e
	}
	m.StepsLeft = b - 1
	aU = Fn16357(m, l1, 1)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	j = aU
	goto e
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y&1024 == 0 {
		j = Z
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = aT + Z
	goto e
x:
	s = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if s == 0 {
		f = i
		goto c
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if k <= D {
		l = D
		goto f
	}
	ac = s + 8
	E = D
	F = ac
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if aZ == x {
		l = E
		goto f
	}
	ad = E + 1
	if k != ad {
		E = ad
		F = F + 4
		goto K
	}
	G = 0
	H = ac
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if j == a0 {
		goto M
	}
N:
	aj = G + 1
	if k != aj {
		G = aj
		H = H + 4
		goto L
	}
	f = 0
	goto c
f:
	if k <= l {
		goto O
	}
	ak = k - 1
	if ak <= l {
		goto P
	}
	al = s + 8
	am = 2
	O = al + l<<(uint(am)%32)
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	an = (k + (l ^ -1)) << (uint(am) % 32)
	if an != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(al+k<<2-4))) = a2
	ao = ak
S:
	ap = 0
	t = *(*int32)(unsafe.Add(a, uint32(s+ao<<2+8)))
	if t == ap {
		f = ap
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = a3 + aq
	if l2&aq == 0 {
		r = t
		goto d
	}
	f = t
	goto c
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	I = 0
	if j == I {
		N = I
		goto m
	}
	J = a1
	K = x
	af = j
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ag == ah {
		goto U
	}
	N = ag - ah
m:
	if N == 0 {
		l = G
		goto f
	}
	goto N
U:
	L = 1
	ai = af - L
	if ai != 0 {
		J = J + L
		K = K + L
		af = ai
		goto T
	}
	N = I
	goto m
O:
	f = 0
	goto c
P:
	ao = l
	goto S
Q:
	base.MemoryCopy(m, O, O+4, an)
	goto R
y:
	ar = 0
	goto z
g:
	r = 0
	goto d
b:
	m.StepsLeft = b - 1
	Fn16739(m, h)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16739(m, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16364(m, l0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto g
l:
	m.StepsLeft = b - 1
	b1 = Fn16244(m, aM)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	w = aF
	o = aG
	B = b1
	goto F
V:
	if P != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn16739(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bZ = Fn16299(m, bY, 8806922, -1, aE, -1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto g
k:
	if X&281474976776193 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bq = Fn16699(m, l1, c)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto n
	}
	if as == 0 {
		r = c
		goto d
	}
	m.StepsLeft = b - 1
	bs = Fn16719(m, c, 0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		g = c
		goto b
	}
	r = c
	goto d
B:
	m.StepsLeft = b - 1
	a5 = Fn16258(m, n, 60)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = a5
	goto D
C:
	a8 = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	at = m.T0[a8].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(ba) <= 59 {
		goto X
	}
Y:
	aH = *(*int64)(unsafe.Add(a, _consts[125]))
	if aH <= 0 {
		goto o
	}
	aI = int64(*(*uint32)(unsafe.Add(a, _consts[113])))
	aJ = base.I64_extend_i32_s(at)
	if aH-aJ <= aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = 0
o:
	bb = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	e = m.T0[bb].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if e == 0 {
		g = 0
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[113]))
	Q = be + bg
	*(*int32)(unsafe.Add(a, _consts[113])) = Q
	bh = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(bh) < uint32(Q) {
		goto aa
	}
ab:
	bi = 13710288
	bj = *(*int32)(unsafe.Add(a, _consts[114]))
	R = bj + 1
	*(*int32)(unsafe.Add(a, _consts[114])) = R
	bk = *(*int32)(unsafe.Add(a, _consts[128]))
	if uint32(bk) < uint32(R) {
		goto ac
	}
ad:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = p
	au = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	if h == au {
		c = e
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = av
	aG = e
	aM = base.I64_extend_i32_u(av)
	goto l
X:
	*(*int32)(unsafe.Add(a, _consts[124])) = 60
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[126])) = 1
	aK = *(*int64)(unsafe.Add(a, _consts[129]))
	if base.B2i32(aK == 0)|base.B2i32(aI < aK-aJ) != 0 {
		goto o
	}
	g = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, _consts[127])) = Q
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[128])) = R
	goto ad
E:
	g = 0
	goto b
n:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	ax = 514
	if A&ax != ax {
		goto p
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if bu != 1 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = A
	T = bv
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	if u&2 == 0 {
		goto r
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if bz != 1 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = bA
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+83)))
	if bE == 0 {
		goto ae
	}
	g = c
	goto b
p:
	if A&1 != 0 {
		u = A
		T = 0
		goto q
	}
	m.StepsLeft = b - 1
	bw = Fn16251(m, l1, 1)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	u = by
	T = bw
	goto q
s:
	goto V
ae:
	if v == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	bG = Fn16713(m, c, ar)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto af
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	U = 0
	if base.B2i32(aB&18 == U)|base.B2i32(aB&4096 == U) == U {
		goto ag
	}
ah:
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	bL = *(*int32)(unsafe.Add(a, _consts[130]))
	if bL != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bM = Fn16243(m)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto t
	}
	g = c
	goto b
ai:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n)+83)))
	if bF == aA {
		goto s
	}
	g = c
	goto b
r:
	ay = u & 65535
	if u&16 != 0 {
		goto aj
	}
	if ay&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	bC = Fn16357(m, l1, 1)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	v = bC
	goto h
aj:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ay&1024 == 0 {
		v = az
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = bB + az
	goto h
af:
	if P != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn16739(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto g
ak:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(bI)
	m.StepsLeft = b
	return c
u:
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bT)
	m.StepsLeft = b - 1
	bU = Fn16737(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 7 {
		goto al
	}
	if as != 0 {
		h = c
		goto A
	}
	r = c
	goto d
am:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = bS - 8
	ca = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = ca + 1
	goto u
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bK == 10716 {
		goto am
	}
	goto ah
t:
	m.StepsLeft = b - 1
	V = Fn16244(m, b9+9)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if V == 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(V))) = 1
	W = V + 8
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aC != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(W+bQ))) = uint8(bR)
	goto u
an:
	g = c
	goto b
ao:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, W, bP, aC)
	goto ap
al:
	g = c
	goto b
W:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(bW)
	m.StepsLeft = b
	return c
G:
	g = o
	goto b
H:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, B, b3, w)
	goto I
}
func Fn17606(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bt, c, bu, aq, bv, A, bw, bx, ar, by, bz, bA, i, p, bB int32
	var as, P, bC, bD, bE, bF, r, Q, bG, bH, bI, at, bJ, au, bK, av int32
	var aw, B, bL, bM, j, s, R, bN, bO, bP, ax, bQ, ay, bR, az, aA int32
	var C, bS, bT, q, bU, bV, bW, bX, bY, bZ, t, b0, b1, aB, b2, e int32
	var u, b3, b4, b5, b6, aC, b7, aD, b8, aE, b9, aF, ca, h, cb, v int32
	var cc, cd, aG, ce, f, d, cf, cg, ch, ci, aH, S, cj, aI, ck, T int32
	var cl, aJ, cm, aK, aL, cn, co, U, V, cp, aM, W, aN, D, E, cq int32
	var aO, cr, cs, aP, X, aQ, Y, Z, ct, w, aR, cu, aS, cv, cw, cx int32
	var cy, aT, cz, aU, cA, aV, cB, aW, cC, cD, F, aX, cE, aY, cF, aZ int32
	var x, cG, a0, a1, cH, a2, cI, l, a3, cJ, cK, aa, ab, cL, a4, ac int32
	var a5, G, H, cM, a6, cN, cO, a7, ad, a8, ae, af, cP, cQ, cR, cS int32
	var cT, cU, a9, ba, cV, bb, ag, cW, cX, cY, cZ, bc, I, c0, c1, g int32
	var n, k, c2, c3, bd, ah, J, be, ai, y, K, aj, c4, ak, al, am int32
	var bf, bg, bh, an, bi, ao, c5, c6, c7, bj, c8, c9, da, db, bk, bl int32
	var dc, bm, z, dd, ap, de, df, dg, dh, di, bn, L, dj, dk, N, dl int32
	var dm, dn, O, do, dp, bo, dq, dr, ds, bp, bq, br, bs, dt int32
	_, _, _, _, _, _, _, _, _ = bE, bV, b5, cn, cx, cJ, cS, c6, da
	o = 0
	bt = m.G0
	c = bt - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = o
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bu != 2 {
		goto F
	}
	A = l0 - -64
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch bw - 4 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	}
	ar = 2
	m.StepsLeft = b - 1
	by = Fn704(m, A, c+76, c+72, ar)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto e
	}
	bp = 9
	bq = 28
	br = A
	bs = ar
I:
	m.StepsLeft = b - 1
	Fn673(m, bp, bs, 0, bq, br)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
F:
	aq = 2
	m.StepsLeft = b - 1
	Fn672(m, aq, aq)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv == 0 {
		bp = 1
		bq = o
		br = o
		bs = o
		goto I
	}
a:
	m.StepsLeft = b
	return
e:
	i = l0 + 48
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bB - 6 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	cU = *(*int32)(unsafe.Add(a, _consts[131]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a9 == 10 {
		goto M
	}
	bb = i
	ag = a9
N:
	switch ag {
	case 0:
		bc = 8599186
		goto m
	default:
	case 2:
		goto O
	case 3:
		goto P
	case 8:
		goto Q
	}
	m.StepsLeft = b - 1
	cZ = Fn668(m, ag)
	a = m.M
	b = m.StepsLeft
	I = cZ
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn683(m, cU, 1, 8580992, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto b
H:
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bA
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bx
	goto e
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bd = c2 + int32(uint32(c3)>>14)&1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if J != 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bj < 0 {
		goto S
	}
	if uint32(bj) < uint32(bd) {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	da = Fn507(m, c9, 8711702, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
o:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if dn&4 != 0 {
		goto T
	}
p:
	if k == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4682(m, i)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	g = P
	n = c1
	k = o
	goto c
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	cG = *(*int32)(unsafe.Add(a, _consts[132]))
	if x == cG {
		goto V
	}
	a2 = x + 44
	cI = *(*int32)(unsafe.Add(a, _consts[46]))
	l = *(*int32)(unsafe.Add(a, uint32(cI)+100))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a3 == 0 {
		goto W
	}
	aa = a3
X:
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab+(cL|aa)<<2)))
	if a4 == -1 {
		goto q
	}
	ac = a4 + ab
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if a5 == l {
		ae = ac
		goto r
	}
	G = ac
	H = a5
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if base.B2i32(H == 0)|base.B2i32(cM != aa) != 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if a6 != cN {
		goto s
	}
	m.StepsLeft = b - 1
	cO = Fn18572(m, H+16, l+16, a6)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		ae = G
		goto r
	}
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if a7 == -1 {
		goto q
	}
	ad = a7 + ab
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a8 != l {
		G = ad
		H = a8
		goto Y
	}
	ae = ad
r:
	af = ae
Z:
	if af != 0 {
		goto aa
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8682592
	cR = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	cS = Fn528(m, cR, 0, 8422991, c - -64)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
K:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = 0
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bG&4 != 0 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = au + (bK|Q)<<2
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == -1 {
		goto g
	}
	B = aw + au
	bL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if Q == bL {
		goto ad
	}
ae:
	av = B + 12
	goto ac
J:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	P = Fn3315(m, as)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if P != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	bD = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	bE = Fn528(m, bD, 0, 8423118, c+16)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
af:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch bX - 6 {
	case 0:
		goto ag
	default:
	case 2:
		goto ah
	}
	m.StepsLeft = b - 1
	aB = Fn4704(m, j)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if aB == 0 {
		goto b
	}
	e = aB
t:
	m.StepsLeft = b - 1
	u = Fn3245(m, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if u == 0 {
		goto ai
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aE&64 != 0 {
		h = u
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		h = u
		goto d
	}
	if aE&128 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	h = u
d:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if cb == 6 {
		goto ak
	}
	m.StepsLeft = b - 1
	aG = Fn4704(m, q)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	f = aG
u:
	m.StepsLeft = b - 1
	d = Fn4765(m, f, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cg != 8 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, _consts[132]))
	if h != ch {
		T = 0
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, _consts[46]))
	aH = *(*int32)(unsafe.Add(a, uint32(ci)+100))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != cj {
		T = 0
		goto w
	}
	aI = 16
	m.StepsLeft = b - 1
	ck = Fn4731(m, d+aI, S, aH+aI, S)
	a = m.M
	b = m.StepsLeft
	T = base.B2i32(ck == 0)
w:
	if T == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	aJ = Fn183(m, cl)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aJ != 0 {
		w = aJ
		goto al
	}
v:
	aK = h + 44
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL == 0 {
		goto am
	}
	U = aL
an:
	V = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V+(cp|U)<<2)))
	if aM == -1 {
		goto x
	}
	W = aM + V
	aN = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aN == d {
		Y = W
		goto y
	}
	D = W
	E = aN
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if base.B2i32(E == 0)|base.B2i32(cq != U) != 0 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aO != cr {
		goto z
	}
	m.StepsLeft = b - 1
	cs = Fn18572(m, E+16, d+16, aO)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		Y = D
		goto y
	}
z:
	aP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aP == -1 {
		goto x
	}
	X = aP + V
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aQ != d {
		D = X
		E = aQ
		goto ao
	}
	Y = X
y:
	Z = Y
ap:
	if Z == 0 {
		goto aq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = ct
al:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aR&64 != 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = cu - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto h
	}
	if aR&128 == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
h:
	F = 0
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX&64 != 0 {
		g = w
		n = h
		k = F
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = cE - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		g = w
		n = h
		k = F
		goto c
	}
	if aX&128 != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	g = w
	n = h
	k = F
	goto c
at:
	if j != 0 {
		goto au
	}
av:
	bU = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	bV = Fn507(m, bU, 8910703, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
i:
	goto at
g:
	j = 0
	goto i
ab:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(bH) <= uint32(Q) {
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	at = bI + 0
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+8)))
	if bJ != 0 {
		j = at
		goto i
	}
	goto g
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if bM == 0 {
		j = B
		goto i
	}
	goto ae
au:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	R = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bN&4 != 0 {
		goto aw
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	az = ay + (bR|R)<<2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == -1 {
		goto j
	}
	C = aA + ay
	bS = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if R == bS {
		goto ay
	}
az:
	az = C + 12
	goto ax
aA:
	if q != 0 {
		goto af
	}
	goto av
k:
	goto aA
j:
	q = 0
	goto k
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(bO) <= uint32(R) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ax = bP + 16
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if bQ != 0 {
		q = ax
		goto k
	}
	goto j
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bT == 0 {
		q = C
		goto k
	}
	goto az
ag:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if b0&64 != 0 {
		e = t
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
	e = t
	goto t
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	h = bZ
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	b4 = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	b5 = Fn528(m, b4, 0, 8423178, c+32)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC&64 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = b7 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto b
	}
	if aC&128 != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
aB:
	m.StepsLeft = b - 1
	Fn18598(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
aj:
	m.StepsLeft = b - 1
	Fn18598(m, e)
	a = m.M
	b = m.StepsLeft
	h = u
	goto d
ak:
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cc&64 != 0 {
		f = v
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cd + 1
	f = v
	goto u
ar:
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto h
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	cw = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	cx = Fn528(m, cw, 0, 8423085, c+48)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aT&64 != 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = cz - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto l
	}
	if aT&128 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV&64 != 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto b
	}
	if aV&128 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
am:
	m.StepsLeft = b - 1
	cn = Fn4520(m, d)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = co
	goto an
x:
	Z = 0
	goto ap
aC:
	m.StepsLeft = b - 1
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
	goto l
aD:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
as:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	g = w
	n = h
	k = F
	goto c
V:
	a0 = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	cH = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cH + a0
	g = aZ + 48
	n = x
	k = a0
	goto c
W:
	m.StepsLeft = b - 1
	cJ = Fn4520(m, l)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = cK
	goto X
q:
	af = 0
	goto Z
aa:
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	g = cP
	n = x
	k = o
	goto c
M:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	bb = ba + 8
	ag = cV
	goto N
m:
	I = bc
	goto f
P:
	bc = 8641412
	goto m
O:
	I = 8654103
	goto f
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(bb)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	I = cY + 16
	goto f
n:
	bk = p - 16
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl != 0 {
		goto aE
	}
aF:
	bm = p - 32
	m.StepsLeft = b - 1
	z = Fn4988(m)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ah + ap*20
	de = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(base.B2i32(uint32(ap) < uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(p-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = z
	*(*int32)(unsafe.Add(a, uint32(p-12))) = n
	m.StepsLeft = b - 1
	Fn4682(m, bm)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if k != 0 {
		goto aG
	}
	bn = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(p-24))) = bn
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4682(m, L+32)
	a = m.M
	b = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	N = *(*int32)(unsafe.Add(a, uint32(ah+dk*20)))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = N
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if dl&64 != 0 {
		goto aI
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dm + 1
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = 262
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	be = 0
	ai = ah
	y = be
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == be-bd {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(ai)))
	if K == 0 {
		goto B
	}
	if J == K {
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aj != c4 {
		goto B
	}
	ak = 0
	if aj == ak {
		ao = ak
		goto D
	}
	al = J + 16
	am = K + 16
	bf = aj
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bg == bh {
		goto aL
	}
	ao = bg - bh
D:
	if ao == 0 {
		goto C
	}
B:
	ai = ai + 20
	y = y - 1
	goto aJ
A:
	c5 = *(*int32)(unsafe.Add(a, _consts[131]))
	m.StepsLeft = b - 1
	c6 = Fn507(m, c5, 8712304, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto o
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0 - y
	if y != 1 {
		goto n
	}
	goto A
C:
	goto aM
aL:
	an = 1
	bi = bf - an
	if bi != 0 {
		al = al + an
		am = am + an
		bf = bi
		goto aK
	}
	ao = ak
	goto D
S:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8896230, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto o
aE:
	m.StepsLeft = b - 1
	Fn17608(m, bl)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto aF
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(p-28))) = di
	*(*int32)(unsafe.Add(a, uint32(bm))) = dh
	bn = dg
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = 6
	goto b
T:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if do&64 != 0 {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(O)))
	bo = dp - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn4966(m, O)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	Fn4457(m, g)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto p
	goto p
}
