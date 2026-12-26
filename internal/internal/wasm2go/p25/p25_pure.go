package p25

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p19"
	"unsafe"
)

func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn4978(m, l2&-8+24)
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
	Fn4647(m, l0)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	r = Fn4978(m, q&-8+24)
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
	Fn4930(m, be)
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
	ag = 12715472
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
	i = Fn10579(m, f+3, N, 16)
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
	aF = Fn506(m, aE, 8560003, 0)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4647(m, l0)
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
	az = Fn506(m, ay, 8566158, 0)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4647(m, l0)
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
	Fn4464(m, 128, 8667114, d)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
n:
	m.StepsLeft = c - 1
	aT = Fn10580(m, d+12, 0, 8)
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
	aY = Fn10580(m, d+12, 0, 16)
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
	a4 = 12715472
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
func Fn714(m *base.Module, l0 int32) int32 {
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
	bl = Fn712(m, l0)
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
	bI = Fn713(m, aA, e, az)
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
	bn = Fn714(m, ao)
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
	Fn4430(m, l0)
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
	k = Fn4978(m, Y)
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
	cb = Fn715(m, aP, af)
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
	bp = Fn711(m, l0)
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
	bx = Fn711(m, j)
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
	bE = Fn10583(m, x+16, e+16, aw)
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
	bz = Fn4485(m, e)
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
	c = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = b - 1
	Fn4504(m, c, aR, 131, aR)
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
	co = Fn711(m, l0)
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
	cO = Fn10583(m, I+16, f+16, ba)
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
	cR = Fn4539(m, c, f, E)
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
	b2 = Fn715(m, aO, ad)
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
	Fn4563(m, c)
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
	Fn4930(m, c)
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
	Fn4470(m, 0, 8625738, d+16)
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
	Fn4470(m, 0, 8625738, d)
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
	Fn4472(m, 8457504, d+32)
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
	cH = Fn4550(m, c, t, E)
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
	cJ = Fn4485(m, f)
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
	Fn10608(m, c)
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
func Fn1266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn1360(m *base.Module, l0 int32, l1 int32) int32 {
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
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, 2, 8413520, 0)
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
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, 2, 8692871, d)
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
	cc = Fn10588(m, c, cb)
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
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[dO].(func(*base.Module, int32, int32, int32))(m, 2, 8684054, 0)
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
	Fn72(m, 12623920)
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
	c = Fn4988(m, aU, aV)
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
	Fn1361(m, l1)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto d
L:
	m.StepsLeft = a - 1
	cp = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, d+24, 4, 12623920)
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
	a3 = 8680973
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
	cA = Fn10497(m, ag)
	b = m.M
	a = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	m.StepsLeft = a - 1
	cC = Fn10497(m, cB)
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
	Fn1361(m, bo)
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
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[dK].(func(*base.Module, int32, int32, int32))(m, 2, 8448086, 0)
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
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[cw].(func(*base.Module, int32, int32, int32))(m, 2, 8581822, 0)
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
	br = Fn10588(m, c, bq)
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
	bs = 8549171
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
	cJ = Fn10497(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cK = Fn10497(m, am)
	b = m.M
	a = m.StepsLeft
	if cJ == cK {
		goto u
	}
	J = t
	K = u
h:
	m.StepsLeft = a - 1
	cL = Fn10497(m, K)
	b = m.M
	a = m.StepsLeft
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	m.StepsLeft = a - 1
	cN = Fn10497(m, cM)
	b = m.M
	a = m.StepsLeft
	if cL-cN == 0 {
		goto an
	}
	bQ = 8518812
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
	df = Fn10497(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dg = Fn10497(m, ay)
	b = m.M
	a = m.StepsLeft
	if df == dg {
		goto v
	}
	S = x
	T = y
i:
	m.StepsLeft = a - 1
	dh = Fn10497(m, T)
	b = m.M
	a = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	dj = Fn10497(m, di)
	b = m.M
	a = m.StepsLeft
	if dh-dj == 0 {
		goto aq
	}
	bW = 8492282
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
	dq = Fn10497(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dr = Fn10497(m, aB)
	b = m.M
	a = m.StepsLeft
	if dq == dr {
		goto w
	}
	U = z
	V = A
j:
	m.StepsLeft = a - 1
	ds = Fn10497(m, V)
	b = m.M
	a = m.StepsLeft
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	m.StepsLeft = a - 1
	du = Fn10497(m, dt)
	b = m.M
	a = m.StepsLeft
	if ds-du == 0 {
		goto at
	}
	b6 = 8541097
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
	dz = Fn10497(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dA = Fn10497(m, aQ)
	b = m.M
	a = m.StepsLeft
	if dz == dA {
		goto x
	}
	Y = C
	Z = D
k:
	m.StepsLeft = a - 1
	dB = Fn10497(m, Z)
	b = m.M
	a = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	dD = Fn10497(m, dC)
	b = m.M
	a = m.StepsLeft
	if dB-dD != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1361(m, 401)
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
	Fn1362(m, l0, d+24)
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
	cy = Fn10497(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cz = Fn10497(m, ad)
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
	Fn4930(m, bp)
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
	cP = Fn4987(m, L)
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
	N = 8666661
aH:
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cS == 0 {
		j = E
		goto e
	}
	bA = 8680757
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
	cU = Fn10604(m, v, 8664344)
	b = m.M
	a = m.StepsLeft
	if cU != 0 {
		j = E
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn10596(m, N)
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
	at = Fn4978(m, base.I32_wrap_i64(aR)+1)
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
	Fn4930(m, cY)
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
	w = Fn4978(m, Q)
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
	av = Fn10600(m, w, Q)
	b = m.M
	a = m.StepsLeft
	if av == Q {
		goto a0
	}
	m.StepsLeft = a - 1
	db = Fn10595(m, w+av, au, Q-av)
	b = m.M
	a = m.StepsLeft
a1:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = bO
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = w
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bP = au
a2:
	m.StepsLeft = a - 1
	Fn4930(m, bP)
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
	Fn4466(m, bM, 8688021, e+32)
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
	Fn4466(m, bL, 8688021, e+16)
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
	Fn4466(m, bK, 8688021, e)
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
	c5 = Fn4987(m, c4)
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
	base.MemoryCopy(m, w, int32(8723499), R)
	goto aZ
a0:
	m.StepsLeft = a - 1
	da = Fn10596(m, au)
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
	f = Fn4955(m)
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
	Fn320(m, f, 8680755)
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
	Fn4930(m, f)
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
	aE = 8646712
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
	aK = 8618647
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
	Fn1361(m, 303)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto b
a5:
	m.StepsLeft = a - 1
	Fn1361(m, o)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn1361(m, 302)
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
	Fn1361(m, o)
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
	Fn1363(m, c, h, cf)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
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
	dQ = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, d+24, l0, 12623920)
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
func Fn1811(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
b:
	m.G0 = o + 32
	m.StepsLeft = b
	return
p:
	F = 0
	m.StepsLeft = b - 1
	Fn672(m, 10, w, F, F, F)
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
		Z = 8510066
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
	aS = Fn667(m, H)
	a = m.M
	b = m.StepsLeft
	D = aS
d:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	m.StepsLeft = b - 1
	Fn678(m, C+1, 8497358, o+16)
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
	Z = 8535465
	goto h
B:
	D = 8542427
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
	Fn4470(m, 0, 8402301, o)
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
	d = Fn4508(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b - 1
	Fn4516(m, d)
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
	bI = Fn4552(m, d, l)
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
	g = Fn4508(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b - 1
	Fn4514(m, g)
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
		bC = Fn4486(m, h+16, bB)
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
	Fn4524(m, c, bO+bP, 1)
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
	b7 = Fn4552(m, c, v)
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
	b5 = Fn4537(m, c, E, v)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1861(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bv, c, i, ar, bw, bx, as, L, by, f, bz, at, au, bA, av, N int32
	var bB, bC, bD, bE, aw, w, bF, j, bG, O, P, ax, x, bH, ay, az int32
	var bI, aA, Q, bJ, bK, bL, bM, aB, y, bN, bO, bP, bQ, p, R, S int32
	var T, aC, z, bR, aD, aE, bS, aF, U, bT, bU, bV, bW, aG, A, bX int32
	var aH, bY, aI, bZ, d, B, V, q, r, b0, b1, b2, aJ, b3, aK, aL int32
	var b4, aM, W, b5, b6, b7, b8, aN, C, b9, X, ca, cb, cc, s, Y int32
	var aO, aP, aQ, cd, ce, e, D, Z, cf, aa, ab, ac, aR, aS, aT, ad int32
	var aU, ae, cg, ch, aV, ci, cj, ck, aW, cl, cm, cn, aX, co, af, cp int32
	var aY, cq, aZ, k, E, cr, a0, a1, cs, a2, ag, ct, cu, cv, cw, a3 int32
	var F, cx, cy, cz, a4, cA, cB, a5, cC, G, ah, cD, cE, cF, t, ai int32
	var a6, a7, cG, cH, n, a8, cI, cJ, cK, cL, a9, cM, cN, cO, cP, cQ int32
	var aj, cR, cS, ba, bb, H, g, ak, bc, cT, cU, cV, I, bd, be, bf int32
	var bg, bh, cW, cX, cY, o, h, bi, cZ, c0, al, am, c1, bj, an, bk int32
	var J, K, c2, bl, c3, c4, bm, ao, bn, ap, bo, bp, c5, c6, c7, c8 int32
	var l, c9, da, u, bq, aq, db, br, dc, bs, bt, dd, de, bu, df int32
	var v, dg int64
	_, _ = cI, cZ
	bv = m.G0
	c = bv - 160
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto C
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if bx&8 == 0 {
		goto D
	}
	as = 10
E:
	L = 0
	m.StepsLeft = b - 1
	Fn672(m, as, i, L, L, L)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
b:
	m.G0 = c + 160
	m.StepsLeft = b
	return
D:
	f = l0 + 48
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bz != 7 {
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+24))
	switch bG {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	k = l0 - -64
	E = 1
	v = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != i {
		goto J
	}
	if v == 0 {
		goto K
	}
	if 33554432 <= uint64(v) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	a5 = 0
	m.StepsLeft = b - 1
	Fn4504(m, c+116, base.I32_wrap_i64(v), a5, a5)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	G = 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != i {
		goto N
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	m.StepsLeft = b - 1
	cP = Fn4508(m, cO)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cP
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	ba = 0
	bb = ba
	H = ba
	g = cS
	ak = cR
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = c + 116
	if ak != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4563(m, c+116)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
C:
	ar = 1
	m.StepsLeft = b - 1
	Fn671(m, ar, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw == 0 {
		as = ar
		goto E
	}
a:
	m.StepsLeft = b
	return
F:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if at == 10 {
		goto Q
	}
	av = f
	N = at
R:
	switch N {
	case 0:
		aw = 8510066
		goto n
	default:
	case 2:
		goto S
	case 3:
		goto T
	case 8:
		goto U
	}
	m.StepsLeft = b - 1
	bE = Fn667(m, N)
	a = m.M
	b = m.StepsLeft
	w = bE
g:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = w
	m.StepsLeft = b - 1
	Fn678(m, 1, 8497358, c+80)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
Q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	av = au + 8
	N = bA
	goto R
n:
	w = aw
	goto g
T:
	aw = 8535465
	goto n
S:
	w = 8542427
	goto g
U:
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	w = bD + 16
	goto g
H:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	p = bP
	R = bQ
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 0 {
		goto W
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if aH == 6 {
		goto X
	}
	if aH != 0 {
		goto Y
	}
	p = p + (bO<<1&8 ^ 24)
	R = R - 1
	goto V
G:
	O = 1
	P = f
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == i {
		goto aa
	}
	ax = O + 1
	x = P + 16
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(P+24))))
	if bH == 7 {
		O = ax
		P = x
		goto Z
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ay == 10 {
		goto ab
	}
	aA = x
	Q = ay
ac:
	switch Q {
	case 0:
		aB = 8510066
		goto o
	default:
	case 2:
		goto ad
	case 3:
		goto ae
	case 8:
		goto af
	}
	m.StepsLeft = b - 1
	bM = Fn667(m, Q)
	a = m.M
	b = m.StepsLeft
	y = bM
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	m.StepsLeft = b - 1
	Fn678(m, ax, 8497358, c+32)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
ab:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	aA = az + 8
	Q = bI
	goto ac
o:
	y = aB
	goto h
ae:
	aB = 8535465
	goto o
ad:
	y = 8542427
	goto h
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	y = bL + 16
	goto h
p:
	V = 0
	q = 1
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != i {
		goto ah
	}
	if d == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cm&64 != 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
i:
	if V != 0 {
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	if aY&65280 == 0 {
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cq + 1
	goto b
Y:
	m.StepsLeft = b - 1
	aI = Fn4671(m, p)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d = aI
	B = aI
	goto p
X:
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	d = 0
	B = bY
	goto p
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
W:
	S = 1
	T = f
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == i {
		goto aj
	}
	aC = S + 1
	z = T + 16
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(T+24))))
	if bR == 7 {
		S = aC
		T = z
		goto ak
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aD == 10 {
		goto al
	}
	aF = z
	U = aD
am:
	switch U {
	case 0:
		aG = 8510066
		goto q
	default:
	case 2:
		goto an
	case 3:
		goto ao
	case 8:
		goto ap
	}
	m.StepsLeft = b - 1
	bW = Fn667(m, U)
	a = m.M
	b = m.StepsLeft
	A = bW
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	m.StepsLeft = b - 1
	Fn678(m, aC, 8497358, c+48)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
al:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	aF = aE + 8
	U = bS
	goto am
q:
	A = aG
	goto j
ao:
	aG = 8535465
	goto q
an:
	A = 8542427
	goto j
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	A = bV + 16
	goto j
r:
	V = aZ
	q = q + 1
	goto ag
c:
	aZ = 1
	goto r
ah:
	r = f + q<<4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if b0 != 7 {
		goto aq
	}
	if V != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+20))
	s = cb
	Y = cc
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 0
	if Y == aO {
		aZ = aO
		goto r
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aP != 6 {
		goto as
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	e = 0
	D = ce
at:
	if B != D {
		goto au
	}
av:
	if e == 0 {
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cg&64 != 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = ch - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto c
aq:
	if d == 0 {
		goto k
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b1&64 != 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
k:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aK == 10 {
		goto aw
	}
	aM = r
	W = aK
ax:
	switch W {
	case 0:
		aN = 8510066
		goto s
	default:
	case 2:
		goto ay
	case 3:
		goto az
	case 8:
		goto aA
	}
	m.StepsLeft = b - 1
	b8 = Fn667(m, W)
	a = m.M
	b = m.StepsLeft
	C = b8
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = C
	m.StepsLeft = b - 1
	Fn678(m, q+1, 8497358, c - -64)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
aw:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	aM = aL + 8
	W = b4
	goto ax
s:
	C = aN
	goto l
az:
	aN = 8535465
	goto s
ay:
	C = 8542427
	goto l
aA:
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	C = b7 + 16
	goto l
d:
	s = s + (ca<<1&8 ^ 24)
	Y = Y - 1
	goto ar
t:
	if e == 0 {
		goto d
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cj&64 != 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = ck - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto d
as:
	if aP == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	aQ = Fn4671(m, s)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	e = aQ
	D = aQ
	goto at
au:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if Z != cf {
		goto t
	}
	aa = 0
	if Z == aa {
		ae = aa
		goto u
	}
	ab = B + 16
	ac = D + 16
	aR = Z
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aS == aT {
		goto aC
	}
	ae = aS - aT
u:
	if ae != 0 {
		goto t
	}
	goto av
aC:
	ad = 1
	aU = aR - ad
	if aU != 0 {
		ab = ab + ad
		ac = ac + ad
		aR = aU
		goto aB
	}
	ae = aa
	goto u
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
J:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if cr == 7 {
		cy = *(*int32)(unsafe.Add(a, uint32(k)))
		dg = int64(*(*uint32)(unsafe.Add(a, uint32(cy)+24)))
		k = k + 16
		E = E + 1
		v = v + dg
		goto I
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a0 == 10 {
		goto aD
	}
	a2 = k
	ag = a0
aE:
	switch ag {
	case 0:
		a3 = 8510066
		goto v
	default:
	case 2:
		goto aF
	case 3:
		goto aG
	case 8:
		goto aH
	}
	m.StepsLeft = b - 1
	cw = Fn667(m, ag)
	a = m.M
	b = m.StepsLeft
	F = cw
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	m.StepsLeft = b - 1
	Fn678(m, E+1, 8497358, c+16)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
aD:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = a1 + 8
	ag = cs
	goto aE
v:
	F = a3
	goto m
aG:
	a3 = 8535465
	goto v
aF:
	F = 8542427
	goto m
aH:
	ct = *(*int32)(unsafe.Add(a, uint32(a2)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	F = cv + 16
	goto m
K:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if a4&65280 == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cA + 1
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 33554432
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8402301, c)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
N:
	ah = *(*int32)(unsafe.Add(a, uint32(f+G<<4)))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	t = cE
	ai = cF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aJ
	}
	G = G + 1
	goto M
e:
	t = t + (cD<<1&8 ^ 24)
	ai = ai - 1
	goto aI
w:
	m.StepsLeft = b - 1
	cI = Fn4536(m, c+116, a8, c+96)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cK&64 != 0 {
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto e
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	n = 0
	a8 = cH
	goto w
aJ:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if a6 == 6 {
		goto aK
	}
	if a6 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	a7 = Fn4671(m, t)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	n = a7
	a8 = a7
	goto w
f:
	bb = I
	H = bd
	g = bf
	ak = ak - 1
	goto O
x:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bi == 0 {
		goto aL
	}
	al = bi
aM:
	am = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(am+(c1|al)<<2)))
	if bj == -1 {
		goto y
	}
	an = bj + am
	bk = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if bk == h {
		ap = an
		goto z
	}
	J = an
	K = bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if base.B2i32(K == 0)|base.B2i32(c2 != al) != 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bl != c3 {
		goto A
	}
	m.StepsLeft = b - 1
	c4 = Fn10583(m, K+16, h+16, bl)
	a = m.M
	b = m.StepsLeft
	if c4 == 0 {
		ap = J
		goto z
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bm == -1 {
		goto y
	}
	ao = bm + am
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bn != h {
		J = ao
		K = bn
		goto aN
	}
	ap = ao
z:
	bo = ap
aO:
	if bo == 0 {
		goto aP
	}
aQ:
	if o == 0 {
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dd&64 != 0 {
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	bu = de - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto f
aR:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 0
	h = cY
	goto x
P:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if cT&4 != 0 {
		goto aS
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = cU
	bd = H
	be = cV
	bf = g + 24
aT:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bg == 6 {
		goto aR
	}
	if bg == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	bh = Fn4671(m, g)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	o = bh
	h = bh
	goto x
aS:
	I = bb
	bd = H + 1
	be = H
	bf = g + 16
	goto aT
aL:
	m.StepsLeft = b - 1
	cZ = Fn4485(m, h)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = c0
	goto aM
y:
	bo = 0
	goto aO
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	c7 = Fn4550(m, bp, be, g)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	l = c7
aV:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if c9 == 0 {
		goto B
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(da != 10)|base.B2i32(bq != 1) == 0 {
		goto aW
	}
	bs = bq
	bt = u
aX:
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
B:
	goto aQ
aU:
	m.StepsLeft = b - 1
	c5 = Fn4539(m, bp, I, g)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	l = c5
	goto aV
aW:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if br&65280 == 0 {
		goto B
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	bs = dc
	bt = aq
	goto aX
}
func Fn1868(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, ao, bd, be, ap, K, bf, n, bg, r, bh, x, j, c, L int32
	var d, f, N, aq, ar, bi, s, as, y, bj, bk, bl, bm, bn, g, bo int32
	var at, au, av, aw, ax, ay, az, o, aA, aB, O, P, aC, aD, aE, bp int32
	var bq, br, bs, aF, aG, bt, bu, e, Q, aH, aI, bv, bw, bx, by, bz int32
	var bA, bB, bC, h, bD, aJ, aK, aL, aM, aN, aO, aP, p, bE, bF, k int32
	var bG, aQ, aR, aS, bH, R, S, T, aT, z, bI, A, U, bJ, V, bK int32
	var aU, t, B, W, bL, aV, C, aW, bM, aX, D, E, F, bN, aY, bO int32
	var bP, bQ, G, aZ, a0, u, X, H, bR, bS, bT, Y, a1, bU, bV, v int32
	var i, bW, Z, aa, ab, bX, a2, bY, a3, bZ, a4, I, ac, ad, ae, J int32
	var b0, af, b1, ag, b2, a5, b3, a6, a7, b4, ah, ai, q, b5, a8, b6 int32
	var a9, b7, ba, b8, bb, bc, b9, ca, cb, cc, cd, ce, aj, ak, al, am int32
	var an int32
	var cf, cg, ch, ci, cj, ck, cl, cm int64
	_, _, _ = bo, bD, bE
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == l {
		goto j
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if be&8 == 0 {
		goto k
	}
	ap = 10
l:
	K = 0
	m.StepsLeft = b - 1
	Fn672(m, ap, w, K, K, K)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	n = Fn4986(m, w, 4)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn4986(m, w, 4)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	x = l0 + 48
	j = l
	c = 4
	L = l
	d = l
	f = l
	N = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != w {
		goto n
	}
	aF = 1
	if uint32(d) <= uint32(aF) {
		goto o
	}
	aG = d
p:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	e = *(*int32)(unsafe.Add(a, uint32(bu)+24))
	Q = n + 4
	aH = aG
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = aH - 1
	if aI == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	if bx == e {
		Q = Q + 4
		aH = aI
		goto q
	}
	m.StepsLeft = b - 1
	Fn4474(m, 8412783, 0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	ao = 1
	m.StepsLeft = b - 1
	Fn671(m, ao, -1)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd == 0 {
		ap = ao
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	x = x + 16
	j = j + 1
	c = aj
	L = ak
	d = al
	f = am
	N = an
	goto m
r:
	if e == 0 {
		goto s
	}
	h = 4
	bD = base.B2i32(c != h)
	switch f&-9 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	case 4:
		goto v
	case 5:
		goto w
	}
	if c != h {
		goto x
	}
	aP = 625
y:
	p = aP
b:
	*(*int32)(unsafe.Add(a, uint32(r+d<<2-h))) = p
	bE = 12631752
	bF = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = r
	m.StepsLeft = b - 1
	k = Fn4981(m, e, 4, 0)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aQ = 24
	aR = d*aQ + aQ
	m.StepsLeft = b - 1
	aS = Fn4981(m, e, aR, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	R = e
	S = k
	T = aS
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != 0 {
		goto A
	}
	aT = 0
	m.StepsLeft = b - 1
	z = Fn4981(m, d, 4, aT)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	A = aT
	U = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 0 {
		goto C
	}
	t = l
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == t {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(z+t<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if bM&4 != 0 {
		goto F
	}
	a0 = 0
	u = aW
	X = a0
	H = a0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(bR) <= uint32(X) {
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if bS != 0 {
		goto H
	}
	a1 = H
I:
	u = u + 24
	X = X + 1
	H = a1
	goto G
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if aq == 10 {
		goto J
	}
	s = x
	as = aq
K:
	switch as&255 - 4 {
	case 0:
		goto L
	default:
	case 3:
		goto M
	}
	m.StepsLeft = b - 1
	Fn678(m, j+1, 8530092, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
L:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = P & -9
	if uint32(aC) <= 6 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn679(m, j+1, 8530066, 0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
M:
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bj) < 2 {
		goto h
	}
	m.StepsLeft = b - 1
	bk = Fn4533(m, y)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bm&64 != 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bn - 1
h:
	if j != 0 {
		goto O
	}
	aA = c
	aB = f
P:
	*(*int32)(unsafe.Add(a, uint32(n+d<<2))) = s
	O = 1
	aj = aA
	ak = O
	al = d + O
	am = aB
	an = O
	goto e
J:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	s = ar + 8
	as = bi
	goto K
O:
	g = 4
	bo = base.B2i32(c != g)
	switch f&-9 - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	case 4:
		goto S
	case 5:
		goto T
	}
	if c != g {
		goto U
	}
	az = 625
V:
	o = az
c:
	*(*int32)(unsafe.Add(a, uint32(r+d<<2-g))) = o
	aA = 4
	aB = 0
	goto P
S:
	if c != g {
		goto W
	}
	ay = 623
X:
	o = ay
	goto c
T:
	if f&8 != 0 {
		goto Y
	}
	if c != g {
		goto Z
	}
	ax = 621
aa:
	o = ax
	goto c
R:
	if f&8 != 0 {
		goto ab
	}
	if c != g {
		goto ac
	}
	av = 617
ad:
	o = av
	goto c
Q:
	if c != g {
		goto ae
	}
	at = 613
af:
	o = at
	goto c
ae:
	at = 612
	goto af
ab:
	if c != g {
		goto ag
	}
	au = 615
ah:
	o = au
	goto c
ag:
	au = 614
	goto ah
ac:
	av = 616
	goto ad
Y:
	if c != g {
		goto ai
	}
	aw = 619
aj:
	o = aw
	goto c
ai:
	aw = 618
	goto aj
Z:
	ax = 620
	goto aa
W:
	ay = 622
	goto X
U:
	az = 624
	goto V
N:
	if int32(1)<<(uint(aC)%32)&103 == 0 {
		goto ak
	}
	if L == 1 {
		aj = c
		ak = 0
		al = d
		am = P
		an = N
		goto e
	}
	m.StepsLeft = b - 1
	Fn678(m, j+1, 8594963, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto d
ak:
	if N == 1 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn678(m, j+1, 8594963, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
al:
	aD = 3
	if P == aD {
		goto am
	}
	aE = 4
an:
	aj = aE
	ak = L
	al = d
	am = f
	an = 0
	goto e
am:
	aE = aD
	goto an
o:
	aG = aF
	goto p
s:
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
v:
	if c != h {
		goto ao
	}
	aO = 623
ap:
	p = aO
	goto b
w:
	if f&8 != 0 {
		goto aq
	}
	if c != h {
		goto ar
	}
	aN = 621
as:
	p = aN
	goto b
u:
	if f&8 != 0 {
		goto at
	}
	if c != h {
		goto au
	}
	aL = 617
av:
	p = aL
	goto b
t:
	if c != h {
		goto aw
	}
	aJ = 613
ax:
	p = aJ
	goto b
aw:
	aJ = 612
	goto ax
at:
	if c != h {
		goto ay
	}
	aK = 615
az:
	p = aK
	goto b
ay:
	aK = 614
	goto az
au:
	aL = 616
	goto av
aq:
	if c != h {
		goto aA
	}
	aM = 619
aB:
	p = aM
	goto b
aA:
	aM = 618
	goto aB
ar:
	aN = 620
	goto as
ao:
	aO = 622
	goto ap
x:
	aP = 624
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	R = R - 1
	S = S + 4
	T = T + aR
	goto z
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(A+n)))
	V = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(A+z))) = V
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + aU
	A = A + 4
	U = U - aU
	goto B
aC:
	m.StepsLeft = b - 1
	Fn68(m, k, e, 4, 632, 633)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[31]))
	if bV == 0 {
		goto aD
	}
aE:
	ah = z
	ai = d
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, aS)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, r)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = bF
	m.StepsLeft = b
	return
E:
	B = 0
	W = k
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == e {
		goto aC
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	aV = bL + d*24
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 0
	B = B + 1
	W = W + 4
	goto aH
g:
	t = t + 1
	goto D
F:
	aX = 0
	D = aW
	E = aX
	F = aX
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(bN) <= uint32(E) {
		goto g
	}
	aY = D + 8
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if bO != 0 {
		goto aJ
	}
	aZ = F
aK:
	D = D + 16
	E = E + 1
	F = aZ
	goto aI
aJ:
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	cf = *(*int64)(unsafe.Add(a, uint32(D)))
	bQ = *(*int32)(unsafe.Add(a, uint32(k+F<<2)))
	G = bQ + t*24
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(G))) = cf
	aZ = F + 1
	goto aK
H:
	bT = *(*int32)(unsafe.Add(a, uint32(k+H<<2)))
	Y = bT + t*24
	cg = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = ci
	a1 = H + 1
	goto I
aD:
	v = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == d {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto aE
	}
	i = *(*int32)(unsafe.Add(a, uint32(z+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bW&4 != 0 {
		goto aM
	}
	a4 = 0
	I = a4
	ac = k
	ad = e
	ae = 1
	J = a4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad != 0 {
		goto aO
	}
	if ae != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn4519(m, i)
	a = m.M
	b = m.StepsLeft
i:
	v = v + 1
	goto aL
aM:
	Z = e
	aa = k
	ab = 8
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	a2 = bX + v*24
	cj = *(*int64)(unsafe.Add(a, uint32(a2)))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a3 = bY + ab
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bZ
	*(*int64)(unsafe.Add(a, uint32(a3-8))) = cj
	Z = Z - 1
	aa = aa + 4
	ab = ab + 16
	goto aQ
aO:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	af = b0 + I
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ag = b1 + v*24
	ck = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(af))) = cm
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a5 = b2 + I
	b3 = *(*int32)(unsafe.Add(a, uint32(a5+20)))
	if b3 != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a5+16))) = J
	a6 = ae
	a7 = J + 1
aS:
	I = I + 24
	ac = ac + 4
	ad = ad - 1
	ae = a6
	J = a7
	goto aN
aR:
	a6 = 0
	a7 = J
	goto aS
aP:
	m.StepsLeft = b - 1
	Fn4523(m, i)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto i
aG:
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 == 0 {
		goto aT
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a9 == 26 {
		goto aU
	}
	bb = q
	bc = a9
aV:
	if bc&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4630(m, bb)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
f:
	ah = ah + 4
	ai = ai - 1
	goto aF
aT:
	m.StepsLeft = b - 1
	Fn4565(m, q)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto f
aU:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if b7&2 == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = ba
	bc = b8
	goto aV
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4098(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[32])) = a1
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
	d = 10397548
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
	ae = Fn4533(m, d)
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
	Fn4571(m, F, be, 303)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4422(m, p)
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
	*(*int32)(unsafe.Add(a, _consts[32])) = l0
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
	aF = 12620864
G:
	bR = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = aE + bR<<2
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bS == 3 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn142(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
c:
	aH = *(*int32)(unsafe.Add(a, _consts[33]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[34]))
	if bW == l0 {
		goto J
	}
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[32])) = bZ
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
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
j:
	P = 1
	A = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn4630(m, n)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = l0
e:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = *(*int32)(unsafe.Add(a, _consts[31]))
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
	c = Fn4508(m, E)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4514(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[32])) = l0
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	if v == 1720 {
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
	aC = 12620864
ag:
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB + bH<<2
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bI == 3 {
		y = v
		goto f
	}
	m.StepsLeft = b - 1
	Fn142(m, l0, aD)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[36]))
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
	Fn3282(m, e)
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
	az = 12620864
ar:
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = ay + bA<<2
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bB == 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn142(m, l0, aA)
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
	az = 12620868
	goto ar
ad:
	bE = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+x)))
	aB = bF
	goto ae
af:
	aC = 12620868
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
	aF = 12620868
	goto G
H:
	aI = aH
	goto I
J:
	bX = *(*int32)(unsafe.Add(a, _consts[31]))
	if bX != 0 {
		goto as
	}
	aJ = g
at:
	m.StepsLeft = b - 1
	Fn146(m, l0, aJ)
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
	Fn4646(m, b2)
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
	Fn3287(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4369(m, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
Q:
	cd = 12716200
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, _consts[35])) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, _consts[38])) = cf
	*(*int32)(unsafe.Add(a, _consts[37])) = Q
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = cg - f
	if aR == 16384 {
		goto av
	}
	cm = *(*int32)(unsafe.Add(a, _consts[39]))
	if 31 < uint32(cm) {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, _consts[40]))
	if aR == cn {
		co = 12717308
		cp = *(*int32)(unsafe.Add(a, _consts[41]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = cp
		*(*int32)(unsafe.Add(a, _consts[41])) = f
		cq = 12717312
		cr = *(*int32)(unsafe.Add(a, _consts[39]))
		*(*int32)(unsafe.Add(a, _consts[39])) = cr + 1
		goto e
	}
n:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto e
av:
	ch = *(*int32)(unsafe.Add(a, _consts[42]))
	if 31 < uint32(ch) {
		goto n
	}
	ci = 12717316
	cj = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cj
	*(*int32)(unsafe.Add(a, _consts[43])) = f
	ck = 12717320
	cl = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = cl + 1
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
	*(*int32)(unsafe.Add(a, _consts[44])) = B
	aS = 12716576
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	aT = aS
	goto ax
}
func Fn4459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ag, c, y, e, i, ah, n, o, p, ai, z, A, B, aj, f int32
	var ak, al, am, an, ao, C, D, E, g, q, F, ap, aq, G, r, j int32
	var k, ar, as, H, I, at, J, K, h, L, au, av, aw, ax, N, s int32
	var ay, O, az, aA, P, aB, aC, aD, aE, aF, aG, aH, aI, aJ, Q, aK int32
	var aL, aM, aN, R, aO, aP, t, aQ, aR, S, aS, aT, T, aU, U, V int32
	var aV, W, aW, X, u, v, Y, Z, aX, aY, w, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var x, aa, bk, ab, bl, bm int32
	var l, bn, bo, ac, bp, ad, ae, af, bq, br, bs int64
	_, _, _, _, _, _ = ai, aQ, aS, aX, aZ, a0
	d = 0
	l = 0
	ag = m.G0
	c = ag - 112
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[45]))
	if y != 0 {
		goto n
	}
	e = l0 & 30719
	i = l0 & 4437
	if i == 0 {
		goto o
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	if o != 0 {
		goto p
	}
	if n&1 == 0 {
		j = d
		k = d
		goto e
	}
h:
	m.StepsLeft = b - 1
	f = Fn4952(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if al&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if an&64 == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	D = *(*int32)(unsafe.Add(a, _consts[47]))
	E = D + 1
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(g) < uint32(E) {
		goto u
	}
	G = C
	r = D
v:
	*(*int32)(unsafe.Add(a, uint32(G+r<<2))) = f
	*(*int32)(unsafe.Add(a, _consts[47])) = E
	if i == 0 {
		goto c
	}
	j = r
	k = g
e:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if ar == 1 {
		goto w
	}
x:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = H
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	if I == H {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[52]))
	if at == 2 {
		goto i
	}
	if i == 0 {
		goto b
	}
	J = 12716208
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h == K {
		s = K
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L != 0 {
		goto z
	}
A:
	J = h + 32
	goto y
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, _consts[45])) = y + 1
	goto c
o:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ah != 0 {
		goto h
	}
	j = d
	k = d
	goto e
p:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = p
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(p)
	ai = 12716392
	z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = p
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	Fn4460(m, o, B)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = B
	*(*int32)(unsafe.Add(a, _consts[49])) = A
	*(*int32)(unsafe.Add(a, _consts[47])) = o
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[53])) = z
	if n&1 != 0 {
		goto h
	}
	j = z
	k = A
	goto e
a:
	m.StepsLeft = b
	return
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = am + 1
	goto r
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + 1
	goto t
u:
	if g != 0 {
		goto B
	}
	q = 2
C:
	m.StepsLeft = b - 1
	F = Fn4979(m, C, q<<2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = q
	*(*int32)(unsafe.Add(a, _consts[48])) = F
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
	G = F
	r = aq
	goto v
B:
	q = int32(uint32(g)>>1) + g
	goto C
w:
	m.StepsLeft = b - 1
	Fn4647(m, 12716160)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto x
b:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aD == 1 {
		goto D
	}
E:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if aF == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, _consts[53]))
	if aG&e == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, _consts[56]))
	if aH == 0 {
		goto F
	}
k:
	aI = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	if e != 4 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	if x == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aa == 0 {
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bk == 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+24)))
	if bl != 73 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bm == 1 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, _consts[58])) = 255
	goto c
i:
	if i == 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if az&1 == 0 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if aA&1 == 0 {
		goto b
	}
	P = 0
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	m.StepsLeft = b - 1
	Fn491(m, 12716160, P, aB<<1&2, P)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn501(m, I, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = O
	if s == O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	goto b
G:
	av = *(*int32)(unsafe.Add(a, _consts[44]))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+24)))
	if ax == 149 {
		goto H
	}
	N = 0
I:
	s = N
	goto j
z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if au != 1 {
		goto G
	}
	goto A
H:
	N = av
	goto I
D:
	m.StepsLeft = b - 1
	Fn150(m, e, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto E
F:
	if base.I32_popcnt(e) != 1 {
		goto l
	}
	Q = base.I32_ctz(e)
	if base.B2i32(7 < uint32(Q))|base.B2i32(int32(1)<<(uint(Q)%32)&245 == 0) != 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if aM&64 == 0 {
		goto J
	}
	R = 6
K:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = R
	if l1 == 0 {
		t = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aO&64 != 0 {
		t = 6
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP + 1
	t = 262
m:
	aQ = 12716408
	aR = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aR
	bn = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	S = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if S != 1 {
		goto L
	}
	aS = 12715464
	aT = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	T = *(*int32)(unsafe.Add(a, _consts[64]))
	if T != 0 {
		goto M
	}
	U = d
	ac = l
N:
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	if V != 0 {
		goto O
	}
	W = d
	ad = l
P:
	aW = 0
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(aW)
	X = aT
	u = V
	v = T
	Y = U
	Z = W
	ae = ac
	af = ad
Q:
	aX = 12717140
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(w)
	aZ = 12717144
	bq = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, _consts[47])) = 0
	a0 = 12717152
	a1 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = w
	*(*int64)(unsafe.Add(a, uint32(c))) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1
	m.StepsLeft = b - 1
	a2 = Fn3202(m, w, c+16, c+32, 4, c+48)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(aY)
	br = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[47])) = br
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[48])) = a4
	if a2 == 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if a9 != 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
g:
	if S != 0 {
		goto S
	}
T:
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if bh == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto f
J:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN + 1
	R = 262
	goto K
L:
	X = 0
	u = j
	v = k
	Y = d
	Z = d
	ae = l
	af = l
	goto Q
M:
	bo = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[67])) = 0
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	aU = *(*int32)(unsafe.Add(a, _consts[68]))
	U = aU
	ac = bo
	goto N
O:
	bp = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	aV = *(*int32)(unsafe.Add(a, _consts[71]))
	W = aV
	ad = bp
	goto P
R:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	switch a5 {
	case 0:
		goto g
	default:
	case 2:
		goto V
	}
W:
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto g
V:
	a6 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto W
S:
	*(*int32)(unsafe.Add(a, _consts[63])) = X
	if v != 0 {
		goto X
	}
Y:
	if u != 0 {
		goto Z
	}
aa:
	be = 1
	*(*uint8)(unsafe.Add(a, _consts[62])) = uint8(be)
	goto T
X:
	m.StepsLeft = b - 1
	Fn419(m, 12715448)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[66])) = ae
	*(*int32)(unsafe.Add(a, _consts[64])) = v
	*(*int32)(unsafe.Add(a, _consts[68])) = Y
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn419(m, 12715740)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[69])) = af
	*(*int32)(unsafe.Add(a, _consts[65])) = u
	*(*int32)(unsafe.Add(a, _consts[71])) = Z
	goto aa
U:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, _consts[55])) = bi
	bs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, _consts[61])) = bs
	goto f
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, U, V, L, W, aS, X, k, aT, aU, Y, aV, aW, aX, aY, aZ int32
	var Z, a0, a1, E, a2, aa, a3, y, F, g, a4, ab, ac, a5, N, a6 int32
	var v, a7, a8, a9, ba, bb, ad, bc, bd, ae, be, af, bf, bg, ag, bh int32
	var O, c, d, G, e, f, w, bi, bj, p, bk, ah, bl, ai, bm, aj int32
	var bn, ak, al, bo, bp, am, an, bq, z, br, bs, q, bt, ao, bu, ap int32
	var bv, aq, bw, ar, as, bx, by, at, au, bz, P, Q, av, bA, aw, bB int32
	var bC, bD, ax, bE, ay, bF, r, bG, bH, s, bI, az, bJ, aA, bK, aB int32
	var bL, aC, aD, bM, bN, aE, bO, A, bP, bQ, x, bR, bS, aF, aG, bT int32
	var bU, B, aH, bV, bW, aI, bX, i, bY, aJ, bZ, t, b0, aK, b1, aL int32
	var b2, aM, b3, aN, aO, b4, h, j, l, n, b5, aP, b6, H, I, R int32
	var S, J, K, b7, b8, aQ, b9, o, C, T, ca, cb, aR, cc, u int32
	D = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch U - 6 {
	case 0:
		goto z
	default:
		X = U
		k = l1
	case 4:
		goto A
	}
B:
	if X != 8 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	if Y == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aV = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto f
	}
j:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return u
l:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w == 0 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(-25-z) < uint32(w) {
		goto E
	}
	r = w + z
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l0 == G {
		goto F
	}
	m.StepsLeft = b - 1
	i = Fn4978(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	if w != 0 {
		goto G
	}
H:
	if l0 != l1 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bZ == 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aL == 26 {
		goto J
	}
	aN = t
	aO = aL
K:
	if aO&-1008 != 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, aN)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	h = i
	j = c
	l = e
	n = f
c:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b5 | Q&bG&512
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	aP = h + 16
	if z != 0 {
		goto L
	}
M:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+r))) = uint8(b6)
	H = j
	I = l
	R = n
q:
	if R == 0 {
		o = H
		C = I
		goto g
	}
	J = H
	K = I
N:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b7&64 != 0 {
		o = J
		C = K
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		o = J
		C = K
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	o = J
	C = K
g:
	if C == 0 {
		goto j
	}
	T = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ca&64 != 0 {
		u = T
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = cb - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		u = T
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	u = T
	goto b
m:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch a4 - 6 {
	case 0:
		N = l2
		goto r
	default:
		v = l2
	case 4:
		goto O
	}
P:
	if F != 0 {
		goto s
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a7&64 != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a8 + 1
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if a9 != 8 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(bb)+92))
	if ad == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bc = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, y, v)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto j
	}
t:
	m.StepsLeft = b - 1
	ae = Fn4668(m, v)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ae != 0 {
		goto Q
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bf&64 != 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = bg - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
u:
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
R:
	y = k
	F = aa
	g = E
	goto m
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = l1
	F = D
	g = a3
	goto m
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = V + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if W != 6 {
		X = W
		k = L
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	y = L
	F = D
	g = aS
	goto m
f:
	m.StepsLeft = b - 1
	E = Fn4668(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if E == 0 {
		goto S
	}
	aa = 1
	if base.B2i32(l0 != k)|base.B2i32(l2 != k) != 0 {
		goto R
	}
	O = l2
	c = E
	d = E
	G = l2
	e = D
	f = aa
	goto l
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX != 8 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	if Z == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	a0 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, 8, l0, k, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto j
	}
	goto f
a:
	m.StepsLeft = b
	return 0
S:
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = N
	c = a6
	d = g
	G = y
	e = D
	f = F
	goto l
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = ab + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if a5 != 6 {
		v = ac
		goto P
	}
	N = ac
	goto r
Q:
	af = 1
	O = v
	c = ae
	d = g
	G = y
	e = af
	f = af
	goto l
n:
	S = 0
	if f == S {
		u = S
		goto b
	}
	J = c
	K = S
	goto N
C:
	if l0 == O {
		goto T
	}
U:
	if l0 != l1 {
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bj == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = bk - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah == 0 {
		goto V
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ai == 26 {
		goto W
	}
	ak = p
	al = ai
X:
	if al&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, ak)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = bp & 64
	if e != 0 {
		goto Y
	}
	if am != 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	goto n
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bi == 6 {
		H = c
		I = e
		R = f
		goto q
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4646(m, p)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto d
W:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if bm&2 == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = aj
	al = bn
	goto X
Y:
	if am != 0 {
		goto aa
	}
	an = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	goto n
aa:
	an = 6
	goto ab
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	goto n
D:
	if l0 == G {
		goto ac
	}
ad:
	if l0 != l1 {
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bs == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = bt - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao == 0 {
		goto ae
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ap == 26 {
		goto af
	}
	ar = q
	as = ap
ag:
	if as&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, ar)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = by & 64
	if at != 0 {
		goto ah
	}
	au = 262
ai:
	if f != 0 {
		P = au
		goto v
	}
	if at != 0 {
		P = 6
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
	P = 262
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	o = c
	C = e
	goto g
ac:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if br == 6 {
		H = c
		I = e
		R = f
		goto q
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4646(m, q)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
af:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if bv&2 == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = aq
	as = bw
	goto ag
ah:
	au = 6
	goto ai
E:
	av = 0
	if f&base.B2i32(Q&64 == av) == av {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = bA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
w:
	if e == 0 {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bC&64 != 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
o:
	ay = 0
	m.StepsLeft = b - 1
	Fn4470(m, ay, 8400700, ay)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l0 == l1 {
		u = -1
		goto b
	}
	goto k
h:
	h = B
	j = B
	l = 0
	n = aH
	goto c
F:
	if f != 0 {
		goto aj
	}
	aE = Q
ak:
	if aE&64 != 0 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO != 1 {
		goto x
	}
	m.StepsLeft = b - 1
	A = Fn4983(m, d, 1, r, 24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bQ & -513
	B = A
y:
	aH = 0
	if c != d {
		h = B
		j = c
		l = e
		n = aH
		goto c
	}
	if e == 0 {
		goto h
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bV&64 != 0 {
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bW - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto h
x:
	m.StepsLeft = b - 1
	x = Fn4978(m, r&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	bS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = bS + 1
	if aF != 0 {
		goto al
	}
am:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bT&64 != 0 {
		B = x
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bU - 1
	B = x
	goto y
aj:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bH == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	az = bI - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az == 0 {
		goto an
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aA == 26 {
		goto ao
	}
	aC = s
	aD = aA
ap:
	if aD&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4630(m, aC)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = bN
	goto ak
an:
	m.StepsLeft = b - 1
	Fn4646(m, s)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
ao:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if bK&2 == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = aB
	aD = bL
	goto ap
al:
	aG = 16
	base.MemoryCopy(m, x+aG, d+aG, aF)
	goto am
G:
	aJ = 16
	base.MemoryCopy(m, i+aJ, d+aJ, w)
	goto H
I:
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	h = i
	j = c
	l = e
	n = f
	goto c
J:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if b2&2 == 0 {
		h = i
		j = c
		l = e
		n = f
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = aM
	aO = b3
	goto K
L:
	base.MemoryCopy(m, aP+w, j+16, z)
	goto M
}
func Fn4786(m *base.Module, l0 int32, l1 int32) {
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
	Fn4466(m, 64, 8442346, 0)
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
	Fn4466(m, 64, 8493168, 0)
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
	Fn4466(m, 64, 8553486, 0)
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
	Fn4466(m, 64, 8493112, 0)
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
	Fn4466(m, 64, 8442346, 0)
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
	Fn4466(m, 64, 8493010, 0)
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
	Fn4466(m, 64, 8605681, 0)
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
	Fn4466(m, 64, 8566045, 0)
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
	Fn4466(m, 64, 8415242, 0)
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
	Fn4466(m, 64, 8402804, 0)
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
	Fn4466(m, 64, 8442709, 0)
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
	Fn4466(m, 64, 8451895, 0)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[72]))
	q = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aR&64 == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	aT = *(*int32)(unsafe.Add(a, _consts[72]))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m.StepsLeft = b - 1
	aV = Fn4797(m, aT, aU)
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
	R = Fn4798(m, a0, a1, h+8)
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
	Fn4646(m, a5)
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
	Fn604(m, c, 2809, l1)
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
	Fn602(m, c)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn585(m, 2)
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
	Fn4799(m, e)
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
	Fn4466(m, 64, 8553764, 0)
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
	ci = Fn4800(m, h+8, c, 2)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn602(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn576(m, 12)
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
	Fn4799(m, b4)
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
	Fn4466(m, 64, 8492871, 0)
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
	Fn4466(m, 64, 8402757, 0)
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
	j = Fn4792(m, bI, bK, h+7)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	m.StepsLeft = b - 1
	bM = Fn4793(m, h+8, j, aw)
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
	Fn602(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ay = 0
	bV = *(*int32)(unsafe.Add(a, _consts[73]))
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
	k = Fn576(m, 24)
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
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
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
	bE = Fn4695(m, g+ar, t, aq+ar, t)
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
	Fn4466(m, 64, 8484932, 0)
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
	X = *(*int32)(unsafe.Add(a, _consts[74]))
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
	bl = Fn4695(m, f+ae, r, ad+ae, r)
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
	Fn4470(m, V, 8526221, V)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto as
aA:
	m.StepsLeft = b - 1
	z = Fn4794(m, i)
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
	Fn4930(m, f)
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
	Fn4466(m, 64, 8433274, 0)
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
	bd = Fn4695(m, f+Z, x, Y+Z, x)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		be = *(*int32)(unsafe.Add(a, _consts[74]))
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
	bh = Fn4695(m, f+ab, n, aa+ab, n)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		bi = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn4930(m, g)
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
	bw = Fn4695(m, g+am, A, al+am, A)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		bx = *(*int32)(unsafe.Add(a, _consts[74]))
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
	bA = Fn4695(m, g+ao, o, an+ao, o)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		bB = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn10608(m, g)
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
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn602(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bS = Fn578(m, h+8)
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
	Fn4466(m, 64, 8408299, 0)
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
	Fn4466(m, 64, 8408299, 0)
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
	Fn4466(m, 64, 8579610, 0)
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
func Fn4920(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, b, c, f int32
	e = *(*int32)(unsafe.Add(d, _consts[75]))
	b = 0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + e
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(d, uint32(c)))
	if l0 != f {
		b = b + 4
		goto a
	}
c:
	m.StepsLeft = a
	return b >> 2
b:
	m.StepsLeft = a
	return -1
	goto c
}
func Fn4979(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[76]))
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
	Fn4927(m, 8580814)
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
	bk = Fn4945(m, c, l0, l1, l1)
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
	bi = Fn4939(m, c, l1)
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
	Fn4927(m, 8691954)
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
	bO = Fn4946(m, c, l0, f, ba)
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
	Fn4927(m, 8691954)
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
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[77])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[77])))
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
	aE = Fn4940(m, c, G)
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
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[78])))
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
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
	au = Fn4940(m, c, C)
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
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bg, bh, bi, bj, ai, bk, bl, bm, bn, d, bo, aj, f, o, ak int32
	var p, q, al, g, bp, B, am, C, an, ao, bq, D, ap, aq, ar, as int32
	var r, E, br, at, bs, au, av, aw, bt, F, s, ax, G, ay, az, bu int32
	var H, aA, aB, aC, t, I, bv, aD, bw, aE, aF, aG, bx, J, K, by int32
	var aH, u, aI, bz, aJ, aK, aL, e, aM, v, aN, k, bA, L, aO, bB int32
	var l, w, aP, bC, aQ, aR, x, N, O, aS, aT, bD, aU, P, Q, aV int32
	var bE, R, aW, bF, y, S, j, aX, i, n, T, bG, aY, U, V, aZ int32
	var bH, W, a0, a1, bI, bJ, a2, bK, X, a3, bL, Y, a4, a5, bM, a6 int32
	var a7, z, Z, aa, a8, a9, bN, ab, ac, ba, ad, ae, af, bb, bO, bP int32
	var h, bc, bQ, bR, ag, ah, bS, bd, A, be, bT, bf, bU, bV int32
	c = *(*int32)(unsafe.Add(a, _consts[76]))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg != 0 {
		goto h
	}
	ai = l0 & 2097151
	if ai == 0 {
		goto i
	}
	d = l0 & -2097152
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == bo {
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj == 0 {
		m.StepsLeft = b
		return bi
	}
a:
	m.StepsLeft = b
	return 0
i:
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	bm = Fn4945(m, c, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b
	return bm
k:
	m.StepsLeft = b - 1
	bk = Fn4939(m, c, l1)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b
	return bk
e:
	if uint32(f) < uint32(l2) {
		goto l
	}
	ah = l2
m:
	if ah != 0 {
		goto n
	}
o:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS - g
	bd = ar + q<<2
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	if A != l0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b
	return 0
b:
	if uint32(h) < uint32(l2) {
		goto q
	}
	bc = l2
r:
	m.StepsLeft = b - 1
	bQ = Fn4946(m, c, l0, f, bc)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	m.StepsLeft = b
	return bQ
s:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = 8
	if uint32(l1) <= uint32(aj) {
		goto t
	}
	f = l1
u:
	o = int32(uint32(ai) >> 12)
	ak = d | o<<2
	p = *(*int32)(unsafe.Add(a, uint32(ak)+432))
	if p < 0 {
		goto v
	}
	if l0&4095|base.B2i32(uint32(p) <= 1073741823) != 0 {
		goto c
	}
	e = p << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto b
	}
	aM = f + 4095
	v = aM & 4190208
	if v == e {
		goto d
	}
	aN = ak + 432
	k = int32(uint32(aM) >> 12)
	if uint32(v) < uint32(e) {
		goto w
	}
	S = o + k
	if 512 < uint32(S) {
		h = e
		goto b
	}
	j = d + 368
	aX = int32(uint32(e) >> 12)
	i = aX + o
	n = int32(uint32(i) >> 5)
	T = k - aX
	if T == 1 {
		goto x
	}
	aY = i & 31
	U = S - 1
	V = int32(uint32(U) >> 5)
	if V != n {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	X = -1
	a3 = bK & (X << (uint(aY) % 32) & int32(uint32(X)>>(uint(U^X)%32)))
z:
	if a3 != 0 {
		h = e
		goto b
	}
A:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = bL + (v - e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(Y) < uint32(a4) {
		goto B
	}
	a5 = Y
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a5
	bM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bM - T
	if T == 1 {
		goto D
	}
	a6 = i & 31
	a7 = 5
	z = int32(uint32(i) >> (uint(a7) % 32))
	Z = S - 1
	aa = int32(uint32(Z) >> (uint(a7) % 32))
	if z != aa {
		goto E
	}
	ad = -1
	ae = z
	af = ad << (uint(a6) % 32) & int32(uint32(ad)>>(uint(Z^ad)%32))
g:
	bb = j + ae<<2
	bO = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bO | af
	*(*int32)(unsafe.Add(a, uint32(aN))) = k | 1073741824
d:
	m.StepsLeft = b
	return l0
t:
	f = aj
	goto u
v:
	q = p & 31
	al = q << 2
	g = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
	if uint32(f) <= uint32(g) {
		goto F
	}
	if 3072 < uint32(l1) {
		h = g
		goto b
	}
	F = f - 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l1) <= 64 {
		goto G
	}
	ax = base.I32_clz(F)
	G = int32(uint32(F)>>(uint(29-ax)%32)) - ax<<2 + 104
H:
	ay = G << 2
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[77])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = az + bu
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	if uint32(H) < uint32(s) {
		goto I
	}
	aA = H
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	aB = c + 20
	aC = ay + aB
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	if t != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	aG = Fn4940(m, c, G)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aG == 0 {
		goto f
	}
	J = aG
L:
	if uint32(g) < uint32(l2) {
		goto M
	}
	K = l2
N:
	if K != 0 {
		goto O
	}
P:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = by - g
	aH = aB + q<<2
	u = *(*int32)(unsafe.Add(a, uint32(aH)))
	if l0 == u {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aI = l0 + g - 4
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = 16711935
	*(*int32)(unsafe.Add(a, uint32(aI))) = bz ^ (aI ^ (base.I32_rotr(u, int32(24))&aJ | base.I32_rotr(u&aJ, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(aH))) = l0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aK) < uint32(s) {
		goto Q
	}
	aL = aK
R:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	m.StepsLeft = b
	return J
F:
	if q == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	if uint32(bp) < uint32(f) {
		goto d
	}
	B = f - 1
	if uint32(l1) <= 64 {
		goto S
	}
	am = base.I32_clz(B)
	C = int32(uint32(B)>>(uint(29-am)%32)) - am<<2 + 104
T:
	an = C << 2
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[77])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = ao + bq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) < uint32(ap) {
		goto U
	}
	aq = D
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	ar = c + 20
	as = an + ar
	r = *(*int32)(unsafe.Add(a, uint32(as)))
	if r != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	aw = Fn4940(m, c, C)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aw != 0 {
		ag = aw
		goto e
	}
	goto f
S:
	C = int32(uint32(B) >> 3)
	goto T
U:
	aq = ap
	goto V
W:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(as))) = E
	ag = r
	goto e
X:
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = r + ao - 4
	bs = *(*int32)(unsafe.Add(a, uint32(at)))
	au = br ^ (bs ^ at)
	av = 16711935
	if E != base.I32_rotr(au&av, int32(8))|base.I32_rotr(au, int32(24))&av {
		goto c
	}
	goto Y
G:
	G = int32(uint32(F) >> 3)
	goto H
I:
	aA = s
	goto J
K:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(aC))) = I
	J = t
	goto L
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = t + az - 4
	bw = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bv ^ (bw ^ aD)
	aF = 16711935
	if I != base.I32_rotr(aE&aF, int32(8))|base.I32_rotr(aE, int32(24))&aF {
		goto c
	}
	goto aa
M:
	K = g
	goto N
O:
	base.MemoryCopy(m, J, l0, K)
	goto P
Q:
	aL = s
	goto R
w:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = e - v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA - L
	*(*int32)(unsafe.Add(a, uint32(aN))) = k | 1073741824
	aO = int32(uint32(L) >> 12)
	bB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aO + bB
	l = o + k
	w = d + 368
	if L == 4096 {
		goto ab
	}
	aQ = l & 31
	aR = 5
	x = int32(uint32(l) >> (uint(aR) % 32))
	N = l + aO - 1
	O = int32(uint32(N) >> (uint(aR) % 32))
	if x != O {
		goto ac
	}
	aW = w + x<<2
	bF = *(*int32)(unsafe.Add(a, uint32(aW)))
	y = -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = bF & (y<<(uint(aQ)%32)&int32(uint32(y)>>(uint(N^y)%32)) ^ y)
	m.StepsLeft = b
	return l0
ab:
	aP = w + int32(uint32(l)>>3)&262140
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC & base.I32_rotl(int32(-2), l)
	m.StepsLeft = b
	return l0
ac:
	aS = x << 2
	aT = w + aS
	bD = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bD & int32(int64(aU<<(uint(aQ)%32))^int64(aU))
	P = aS + d + 372
	Q = x - O + 1
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		aV = w + O<<2
		bE = *(*int32)(unsafe.Add(a, uint32(aV)))
		R = -1
		*(*int32)(unsafe.Add(a, uint32(aV))) = bE & (int32(uint32(R)>>(uint(N^R)%32)) ^ R)
		m.StepsLeft = b
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	P = P + 4
	Q = Q + 1
	goto ad
x:
	bG = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if int32(uint32(bG)>>(uint(i)%32))&1 == 0 {
		goto A
	}
	h = e
	goto b
y:
	aZ = n << 2
	bH = *(*int32)(unsafe.Add(a, uint32(j+aZ)))
	if int32(uint32(bH)>>(uint(aY)%32)) != 0 {
		h = e
		goto b
	}
	W = d + aZ + 372
	a0 = n - V
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 + 1
	if a1 == 0 {
		bJ = *(*int32)(unsafe.Add(a, uint32(j+V<<2)))
		a2 = -1
		a3 = bJ & int32(uint32(a2)>>(uint(U^a2)%32))
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if bI == 0 {
		W = W + 4
		a0 = a1
		goto ae
	}
	h = e
	goto b
B:
	a5 = a4
	goto C
D:
	ae = int32(uint32(i) >> 5)
	af = int32(1) << (uint(i) % 32)
	goto g
E:
	a8 = z << 2
	a9 = j + a8
	bN = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = int32(int64(bN) | int64(int32(-1)<<(uint(a6)%32)))
	ab = d + a8 + 372
	ac = z - aa + 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		ba = -1
		ae = aa
		af = int32(uint32(ba) >> (uint(Z^ba) % 32))
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = -1
	ab = ab + 4
	ac = ac + 1
	goto af
q:
	bc = h
	goto r
l:
	ah = f
	goto m
n:
	base.MemoryCopy(m, ag, l0, ah)
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	be = l0 + g - 4
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = 16711935
	*(*int32)(unsafe.Add(a, uint32(be))) = bT ^ (be ^ (base.I32_rotr(A, int32(24))&bf | base.I32_rotr(A&bf, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(bd))) = l0
	m.StepsLeft = b
	return ag
}
func Fn5058(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, bx, X, s, e, by, d, bz, ay, C, bA, D, bB, bC, az, aA int32
	var Y, bD, bE, aB, bF, E, aC, Z, aD, aE, bG, F, aF, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, aa, aG, bP, ab, aH, bQ, bR, aI, bS, bT, c int32
	var aJ, bU, aK, G, aL, ac, H, t, bV, aM, bW, bX, aN, bY, bZ, b0 int32
	var b1, aO, b2, h, ad, aP, ae, j, b3, I, f, af, b4, ag, aQ, u int32
	var v, b5, J, b6, ah, K, b7, aR, b8, b9, aS, ca, k, cb, aT, aU int32
	var ai, aj, aV, cc, aW, aX, cd, ce, L, aY, cf, l, n, aZ, o, w int32
	var N, cg, ak, a0, al, am, O, a1, a2, g, a3, ch, ci, a4, cj, ck int32
	var cl, a5, cm, an, a6, P, cn, co, cp, a7, i, x, a8, a9, ba, p int32
	var bb, bc, bd, be, bf, ao, bg, ap, bh, bi, bj, y, q, aq, ar, bk int32
	var Q, as, bl, cq, z, bm, A, bn, cr, cs, R, ct, r, bo, S, at int32
	var bp, au, cu, bq, T, br, U, bs, av, V, B, cv, bt, cw, cx, bu int32
	var cy, cz, cA, cB, bv, cC, W, aw, bw int32
	ax = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bx == ax {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if X <= 0 {
		N = X
		goto g
	}
	s = ax
	e = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(by+s<<2)))
	if d == 0 {
		c = e
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bz != 1 {
		c = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	switch ay - 2 {
	case 0, 3:
		c = e
		goto a
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if bA != 0 {
		c = e
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if base.B2i32(D < 0)|base.B2i32(s == D) != 0 {
		c = e
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if base.B2i32(ay == 1)|base.B2i32(0 <= bB) != 0 {
		c = e
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if 0 <= bC {
		c = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if az <= 0 {
		goto m
	}
	aA = az
	Y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aB = 2
	bF = *(*int32)(unsafe.Add(a, uint32(bE+Y<<(uint(aB)%32))))
	E = *(*int32)(unsafe.Add(a, uint32(bD+bF<<(uint(aB)%32))))
	aC = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if 0 < aC {
		goto v
	}
	ab = aA
w:
	aH = Y + 1
	if aH < ab {
		aA = ab
		Y = aH
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bQ != 2 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = 2
	bS = *(*int32)(unsafe.Add(a, uint32(bR+D<<(uint(aI)%32))))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aI
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = bT
a:
	aJ = s + 1
	if aJ < c {
		s = aJ
		e = c
		goto t
	}
	if c <= 0 {
		N = c
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aK = 0
	G = aK
	aL = aK
	ac = c
	H = bU
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if t == 0 {
		h = ac
		ad = H
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if bV != 5 {
		h = ac
		ad = H
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if aM != 0 {
		goto y
	}
z:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if aN != 0 {
		goto A
	}
B:
	b0 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[b0].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(aO+G))) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = b2
	ad = aO
n:
	aP = aL + 1
	if aP < h {
		G = G + 4
		aL = aP
		ac = h
		H = ad
		goto x
	}
	if h <= 0 {
		N = h
		goto g
	}
	ae = h
	j = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = ae - 1
	f = *(*int32)(unsafe.Add(a, uint32(b3+I<<2)))
	if f == 0 {
		o = j
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if af == 0 {
		goto D
	}
	if af <= 0 {
		o = j
		goto d
	}
	ag = 8
	aQ = 0
	u = af
	v = j
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	J = b5 + ag
	b6 = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if b6 != 0 {
		l = u
		n = v
		goto e
	}
	ah = J - 4
	K = *(*int32)(unsafe.Add(a, uint32(ah)))
	if K < 0 {
		l = u
		n = v
		goto e
	}
	if I == K {
		goto F
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if 0 <= b7 {
		l = u
		n = v
		goto e
	}
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(ah))) = -2
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn5063(m, l0, I, K, b8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aS = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(ca+K<<2)))
	if k == aS {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cb) < 2 {
		goto h
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aU <= aT {
		goto h
	}
	ai = 4
	aj = aU
	aV = aS
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aW = cc + ai
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX < 0 {
		L = aj
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	if cd != 0 {
		L = aj
		goto o
	}
	m.StepsLeft = b - 1
	Fn5064(m, l0, aX)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(k)+24))
	L = ce
o:
	aY = aV + 1
	if aY < L {
		ai = ai + 20
		aj = L
		aV = aY
		goto G
	}
h:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = cf
	n = aR
e:
	aZ = aQ + 1
	if aZ < l {
		ag = ag + 20
		aQ = aZ
		u = l
		v = n
		goto E
	}
	o = n
d:
	if 1 < ae {
		ae = I
		j = o
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o != 0 {
		goto H
	}
	N = w
g:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = N
	x = cg
I:
	a8 = 0
	if i <= a8 {
		y = i
		q = x
		aq = a8
		goto p
	}
	a9 = i & 3
	ba = 0
	if 4 <= uint32(i) {
		goto J
	}
	bg = ba
K:
	ap = x + bg<<2
	bh = a9
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bi != 0 {
		goto M
	}
N:
	bj = bh - 1
	if bj != 0 {
		ap = ap + 4
		bh = bj
		goto L
	}
O:
	y = i
	q = x
	aq = 1
p:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if ar == 0 {
		goto q
	}
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bk
	Q = ar
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 2
	as = 0
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if as < bl {
		goto Q
	}
	S = as
R:
	if S != 0 {
		goto S
	}
	if y < 2 {
		T = S
		goto i
	}
	at = q + 4
	bp = y - bk
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != 0 {
		goto U
	}
V:
	bq = bp - 1
	if bq != 0 {
		at = at + 4
		bp = bq
		goto T
	}
q:
	if aq == 0 {
		goto l
	}
	br = 0
	U = br
	bs = br
	av = y
	V = q
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(U+V)))
	if B == 0 {
		W = av
		aw = V
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if cv != 0 {
		W = av
		aw = V
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if bt != 0 {
		goto X
	}
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if bu != 0 {
		goto Z
	}
s:
	cA = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(bv+U))) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	W = cC
	aw = bv
r:
	bw = bs + 1
	if bw < W {
		U = U + 4
		bs = bw
		av = W
		V = aw
		goto W
	}
l:
	m.StepsLeft = b
	return
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = 0
	if w <= a0 {
		y = w
		q = ak
		aq = a0
		goto p
	}
	al = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if am == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if O <= 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+28))
	a2 = 0
	if O != 1 {
		goto ab
	}
	a6 = a2
ac:
	P = a1 + a6*20
	cn = *(*int32)(unsafe.Add(a, uint32(P)))
	if cn != 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if 0 <= co {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if cp < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = -1
c:
	a7 = al + 1
	if a7 != w {
		al = a7
		goto aa
	}
	i = w
	x = ak
	goto I
v:
	Z = 12
	aD = 0
	aE = aC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)+28))
	F = bG + Z
	aF = F - 8
	bH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if s == bH {
		goto ae
	}
	aa = aE
af:
	aG = aD + 1
	if aG < aa {
		Z = Z + 20
		aD = aG
		aE = aa
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ab = bP
	goto w
ae:
	*(*int32)(unsafe.Add(a, uint32(aF))) = -1
	bI = *(*int32)(unsafe.Add(a, uint32(F-12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+D<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(F-4)))
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn5062(m, l0, E, bI, bK, bL, bM)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(E)+24))
		aa = bO
		goto af
	}
b:
	m.StepsLeft = b
	return
y:
	bW = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[bW].(func(*base.Module, int32))(m, aM)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto z
A:
	bY = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[bY].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	goto B
D:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b4 == 2 {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	o = j
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(ah))) = -1
	l = u
	n = v
	goto e
ab:
	g = a1
	a3 = a2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	if ch != 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if 0 <= ci {
		goto j
	}
	a4 = g + 4
	cj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cj < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = -1
j:
	ck = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if ck != 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if 0 <= cl {
		goto k
	}
	a5 = g + 24
	cm = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cm < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = -1
k:
	an = a3 + 2
	if O&2147483646 != an {
		g = g + 40
		a3 = an
		goto ag
	}
	if O&1 == 0 {
		goto c
	}
	a6 = an
	goto ac
J:
	p = x
	bb = ba
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if bc != 0 {
		goto ai
	}
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bd != 0 {
		goto ak
	}
al:
	be = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if be != 0 {
		goto am
	}
an:
	bf = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bf != 0 {
		goto ao
	}
ap:
	ao = bb + 4
	if i&2147483644 != ao {
		p = p + 16
		bb = ao
		goto ah
	}
	if a9 == 0 {
		goto O
	}
	bg = ao
	goto K
ai:
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 0
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 0
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = 0
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = 0
	goto ap
M:
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = 0
	goto N
Q:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	z = cq
	bm = bl
	A = as
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bn < 0 {
		r = A
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if cr == 0 {
		goto ar
	}
as:
	R = *(*int32)(unsafe.Add(a, uint32(q+bn<<2)))
	if R == 0 {
		r = A
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if ct != 0 {
		r = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1
	r = R
f:
	bo = bm - 1
	if bo != 0 {
		z = z + 20
		bm = bo
		A = r
		goto aq
	}
	S = r
	goto R
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cs < 0 {
		r = A
		goto f
	}
	goto as
i:
	if T != 0 {
		Q = T
		goto P
	}
	goto q
S:
	T = S
	goto i
U:
	cu = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cu == 1 {
		T = au
		goto i
	}
	goto V
X:
	cw = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[cw].(func(*base.Module, int32))(m, bt)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto Y
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[cy].(func(*base.Module, int32))(m, bu)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	goto s
	goto s
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ae, D, E, a0, q, t, h, r, af, ag, e, ah, s, u, ai int32
	var L, aj, ak, al, am, an, ao, N, ap, aq, ar, as, at, a1, x, y int32
	var z, a2, a3, O, au, F, a4, P, av, aw, ax, ay, a5, az, Q, aA int32
	var aB, aC, a6, G, aD, j, a7, aE, R, S, a8, T, aF, U, a9, A int32
	var ba, bb, bc, bd, be, V, aG, H, aH, bf, W, bg, aI, bh, X, B int32
	var bi, w, aJ, aK, bj, aL, Y, I, Z, v, bk, aa, C, bl, ab, J int32
	var aM, bm, l, k, n, o, g, aN, bn, bo, bp, bq, aO, aP, br, i int32
	var bs, aQ, bt, aR, aS, aT, bu, K, bv, bw, bx, by, ac, aU, bz, bA int32
	var p, aV, bB, ad, aW, aX, f, aY, bC, bD, aZ, d int32
	_, _, _ = a0, a3, bm
	c = 0
	if l0 == l1 {
		goto h
	}
	ae = 0
	if base.B2i32(l0 == ae)|base.B2i32(l1 == ae) != 0 {
		d = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == 6 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 6 {
		goto h
	}
	a0 = base.B2i32(uint32(E) < uint32(D))
	if uint32(E) < uint32(D) {
		goto r
	}
	q = l0
s:
	t = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(E) < uint32(D) {
		goto t
	}
	h = l1
u:
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	af = 1
	ag = 6
	if base.B2i32(t == r)|base.B2i32(uint32(t-af) < uint32(ag))|base.B2i32(uint32(r-af) < uint32(ag)) != 0 {
		goto c
	}
	if uint32(r) < uint32(t) {
		goto v
	}
	e = r
w:
	if uint32(t) < uint32(r) {
		goto x
	}
	ah = r
y:
	switch ah - 7 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 4:
		goto B
	case 6:
		goto C
	case 8:
		goto D
	case 93:
		goto E
	case 94, 95, 96, 97, 98, 100, 101, 102, 104, 105, 106, 108, 109, 110, 111, 112, 113, 114, 116, 117, 118, 120, 121, 122, 123, 125, 126, 127, 128:
		d = c
		goto a
	case 99:
		goto F
	case 103:
		goto G
	case 107:
		goto H
	case 115:
		goto I
	case 119:
		goto J
	case 124:
		goto K
	}
c:
	switch t - 2 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	case 3:
		goto N
	}
h:
	d = 1
a:
	m.StepsLeft = b
	return d
r:
	q = l1
	goto s
t:
	h = l0
	goto u
v:
	e = t
	goto w
I:
	if 125 < uint32(e) {
		d = c
		goto a
	}
	goto c
K:
	if uint32(e) < 136 {
		goto c
	}
	d = c
	goto a
J:
	if uint32(e) < 131 {
		goto c
	}
	d = c
	goto a
H:
	if uint32(e) < 122 {
		goto c
	}
	d = c
	goto a
G:
	if uint32(e) < 114 {
		goto c
	}
	d = c
	goto a
F:
	if uint32(e) < 110 {
		goto c
	}
	d = c
	goto a
E:
	if uint32(e) < 106 {
		goto c
	}
	d = c
	goto a
D:
	if base.B2i32(uint32(e-114) < 22)|base.B2i32(uint32(e-106) < 4) != 0 {
		d = c
		goto a
	}
	if e != 14 {
		goto c
	}
	d = c
	goto a
C:
	switch e - 14 {
	case 0, 1, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121:
		d = c
		goto a
	default:
		goto c
	}
B:
	if base.B2i32(uint32(e-114) < 22)|base.B2i32(uint32(e-106) < 4) != 0 {
		d = c
		goto a
	}
	if e != 12 {
		goto c
	}
	d = c
	goto a
A:
	if uint32(e-106) < 30 {
		d = c
		goto a
	}
	if e != 10 {
		goto c
	}
	d = c
	goto a
z:
	if base.B2i32(uint32(e-100) < 22)|base.B2i32(uint32(e-126) < 5) != 0 {
		d = c
		goto a
	}
	if e != 8 {
		goto c
	}
	d = c
	goto a
x:
	ah = t
	goto y
b:
	aY = 0
	bC = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bC == bD {
		goto O
	}
	aZ = base.B2i32(f == aY)
P:
	if aZ == 0 {
		d = aY
		goto a
	}
	goto h
M:
	if r != 3 {
		goto Q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if aK <= 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aL = aK
	Y = 0
	I = bj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < I {
		goto T
	}
	ad = aL
	aW = I
U:
	aX = Y + 1
	if aX < ad {
		aL = ad
		Y = aX
		I = aW
		goto S
	}
	f = 0
	goto b
L:
	j = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if r == 2 {
		goto V
	}
	aE = 0
	if j <= 255 {
		goto W
	}
	if base.B2i32(uint32(j) < 55296)|base.B2i32(uint32(j-57344) < 8190)|base.B2i32(uint32(j-65536) <= 1048575) != 0 {
		goto j
	}
	w = -1
i:
	if w < 0 {
		goto X
	}
	aJ = w
Y:
	f = aJ
	goto b
N:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if l2 == 0 {
		goto Z
	}
	if u == 0 {
		goto m
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ai == 0 {
		goto m
	}
	L = u
	aj = ai
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 124 == aj {
		goto ab
	}
	ak = L + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al != 0 {
		L = ak
		aj = al
		goto aa
	}
m:
	am = 0
ac:
	an = 0
	if s == an {
		goto n
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ao == 0 {
		goto n
	}
	N = s
	ap = ao
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 124 == ap {
		goto ae
	}
	aq = N + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ar != 0 {
		N = aq
		ap = ar
		goto ad
	}
n:
	as = 0
af:
	if base.B2i32(am != an) == base.B2i32(as == 0) {
		d = c
		goto a
	}
	if u == s {
		goto ag
	}
	at = 0
	if base.B2i32(u == at)|base.B2i32(s == at) != 0 {
		G = c
		goto k
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	x = u
	y = s
	z = a1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a2 != z {
		goto ai
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	az = x
	Q = a5
	aA = y + 1
aj:
	aB = az + 1
	if Q != 0 {
		x = aB
		y = aA
		z = Q
		goto ah
	}
	aC = aB
ak:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	G = base.B2i32(a6 == 0)
k:
	aD = G
al:
	f = aD
	goto b
Z:
	f = base.B2i32(u != s)
	goto b
ab:
	am = L
	goto ac
ae:
	as = N
	goto af
ag:
	aD = 1
	goto al
ai:
	a3 = base.B2i32(z == 42)
	if z == 42 {
		goto am
	}
	O = y
an:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if au == 0 {
		G = c
		goto k
	}
	if z == 42 {
		goto ao
	}
	F = x
ap:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a4 != 42 {
		G = c
		goto k
	}
	P = O
	av = au
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 124
	if av == aw {
		az = F
		Q = aw
		aA = P
		goto aj
	}
	ax = P + 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay != 0 {
		P = ax
		av = ay
		goto aq
	}
	aC = F + 1
	goto ak
am:
	O = x
	goto an
ao:
	F = y
	goto ap
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	f = base.B2i32(j == a7)
	goto b
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+32))
	w = base.B2i32(j == bi)
	goto i
g:
	w = B
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(R-100) < 37 {
		goto o
	}
	switch R - 1 {
	case 0, 3, 4:
		B = -1
		goto g
	case 1:
		goto ar
	case 2:
		goto as
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto o
	default:
		X = aE
	}
p:
	B = X
	goto g
W:
	if 31 < j {
		goto j
	}
	if base.B2i32(int32(1)<<(uint(j)%32)&9728 == 0)|base.B2i32(13 < uint32(j)) != 0 {
		B = -1
		goto g
	}
	goto j
o:
	W = 0
	bg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	aI = Fn5099(m, R, j, W, W, bg)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bh == W {
		X = aI
		goto p
	}
	X = base.B2i32(aI == 0)
	goto p
as:
	S = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if a8 <= S {
		B = S
		goto g
	}
	T = S
	aF = 0
	U = aE
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	A = *(*int32)(unsafe.Add(a, uint32(a9+U)))
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	bb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	be = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	V = Fn5099(m, bb, j, bc, bd, be)
	a = m.M
	b = m.StepsLeft
	switch ba {
	case 0:
		goto au
	default:
	case 2:
		goto av
	}
	if V == 0 {
		H = 1
		goto l
	}
	w = 0
	goto i
aw:
	B = H
	goto g
l:
	aH = aF + 1
	bf = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if aH < bf {
		T = H
		aF = aH
		U = U + 4
		goto at
	}
	goto aw
au:
	if V != 0 {
		goto ax
	}
	aG = T
ay:
	H = aG
	goto l
av:
	if V == 0 {
		H = T
		goto l
	}
	w = 0
	goto i
ax:
	aG = 1
	goto ay
X:
	aJ = 1
	goto Y
Q:
	f = 1
	goto b
R:
	f = 0
	goto b
T:
	Z = 0
	v = I
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(q)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(bk+Y<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if base.B2i32(C == 3)|base.B2i32(C&-2 == 4) != 0 {
		p = v
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(bl+Z<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aM = 3
	if uint32(J-aM) < uint32(aM) {
		p = v
		goto f
	}
	bm = base.B2i32(uint32(J) < uint32(C))
	if uint32(J) < uint32(C) {
		goto aA
	}
	l = ab
aB:
	k = 1
	if uint32(J) < uint32(C) {
		goto aC
	}
	n = aa
aD:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 6 {
		i = k
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if g == 6 {
		i = k
		goto d
	}
	aN = 1
	if base.B2i32(o == aN)|base.B2i32(g == aN) != 0 {
		p = v
		goto f
	}
	if g == o {
		goto aE
	}
	if o != 2 {
		goto aF
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if br == 0 {
		goto aG
	}
	if aP != 0 {
		goto q
	}
aH:
	aR = 0
	aS = 1
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bu < aT {
		p = v
		goto f
	}
	K = aT
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	by = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.StepsLeft = b - 1
	ac = Fn5099(m, bv, K, bw, bx, by)
	a = m.M
	b = m.StepsLeft
	if 0 <= ac {
		goto aK
	}
aL:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+52))
	p = bA
f:
	aV = Z + 1
	if aV < p {
		Z = aV
		v = p
		goto az
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+52))
	ad = bB
	aW = p
	goto U
aA:
	l = aa
	goto aB
q:
	aR = 1
	aS = 0
	goto aI
d:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(bs == aQ) != base.B2i32(bt == aQ) {
		goto aM
	}
	if i == 0 {
		p = v
		goto f
	}
	f = 1
	goto b
aC:
	n = ab
	goto aD
e:
	i = 0
	goto d
aE:
	if o != 2 {
		i = k
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bn < bo {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i = base.B2i32(bq <= bp)
	goto d
aN:
	switch o - 100 {
	case 0:
		goto aO
	default:
	case 6:
		goto aP
	case 10:
		goto aQ
	case 14:
		goto aR
	case 22:
		goto aS
	case 26:
		goto aT
	case 31:
		goto aU
	}
	if 135 < uint32(g) {
		f = k
		goto b
	}
	goto e
aV:
	if g == 16 {
		goto e
	}
	f = k
	goto b
aW:
	if g == 14 {
		goto e
	}
	f = k
	goto b
aX:
	if g == 12 {
		goto e
	}
	f = k
	goto b
aY:
	if g == 10 {
		goto e
	}
	f = k
	goto b
aZ:
	if g == 8 {
		goto e
	}
	f = k
	goto b
aF:
	aO = 136
	if base.B2i32(o == aO)|base.B2i32(g == aO) != 0 {
		f = k
		goto b
	}
	if base.B2i32(99 < uint32(g))&base.B2i32(100 <= uint32(o)) != 0 {
		goto aN
	}
	switch o - 7 {
	case 0:
		goto aZ
	default:
		f = k
		goto b
	case 2:
		goto aY
	case 4:
		goto aX
	case 6:
		goto aW
	case 8:
		goto aV
	}
aG:
	if aP != 0 {
		goto aH
	}
	goto q
aU:
	i = base.B2i32(uint32(g-132) < 3)
	goto d
aT:
	i = base.B2i32(uint32(g-127) < 4)
	goto d
aS:
	i = base.B2i32(uint32(g-123) < 3)
	goto d
aR:
	i = base.B2i32(uint32(g-115) < 7)
	goto d
aQ:
	i = base.B2i32(uint32(g-111) < 3)
	goto d
aP:
	i = base.B2i32(uint32(g-107) < 3)
	goto d
aO:
	i = base.B2i32(uint32(g-101) < 5)
	goto d
aM:
	if i != 0 {
		p = v
		goto f
	}
	f = 1
	goto b
aK:
	aU = 1
	if aS&base.B2i32(ac == 0)|aR&base.B2i32(ac == aU) != 0 {
		f = aU
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.B2i32(bz <= K) == 0 {
		K = K + 1
		goto aJ
	}
	goto aL
O:
	aZ = f
	goto P
}
func Fn5093(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, f, g, J, D, ah, d, ai, v, aj, ak, al, E, am, an, ao int32
	var K, L, N, n, ap, aq, w, ar, i, O, as, P, Q, R, o, at int32
	var au, x, av, aw, F, ax, S, T, U, p, ay, az, y, aA, V, aB int32
	var W, X, Y, q, aC, aD, z, aE, aF, Z, G, aG, aa, ab, ac, r int32
	var aH, aI, A, aJ, s, aK, c, aL, B, aM, ad, ae, aN, aO, aP, af int32
	var aQ, aR, u, t, aS, aT, aU, aV, h, H, aW, e, aX, C, aY, aZ int32
	var a0, I, a1, a2, a3 int32
	var j, k, l int64
	_, _, _ = am, aT, a1
	ag = m.G0
	f = ag - 80
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 92 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if i != 80 {
		goto j
	}
	V = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if aB != 123 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 3
	m.StepsLeft = b - 1
	Fn5096(m, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Z != 0 {
		goto l
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aG != 125 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
b:
	m.G0 = f + 80
	m.StepsLeft = b
	return
i:
	if J == 46 {
		goto o
	}
	K = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 8614331
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	n = 0
	m.StepsLeft = b - 1
	ap = Fn5494(m, n, n, n, n, n, 14, K, 3, n, N, L, n, g-L, 8735765, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	w = 0
	m.StepsLeft = b - 1
	Fn5484(m, w, w, w, 14, w)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ak != 3 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 0
	m.StepsLeft = b - 1
	am = Fn5095(m, l0, D, al, 6, E, E, E)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao + 1
	goto b
p:
	ah = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	d = m.T0[ah].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	goto f
a:
	m.StepsLeft = b
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	v = 0
	m.StepsLeft = b - 1
	Fn5484(m, v, v, v, 14, v)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	goto f
r:
	if i&252 == 40 {
		goto g
	}
	switch i - 33 {
	case 0, 1, 2, 3, 4, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 77, 81, 83, 84, 90, 91, 92, 93:
		goto g
	default:
	case 34:
		goto s
	case 35:
		goto t
	case 40:
		goto u
	case 50:
		goto v
	case 54:
		goto w
	case 66:
		goto x
	case 67:
		goto y
	case 72:
		goto z
	case 82:
		h = 7
		goto c
	case 86:
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	m.StepsLeft = b - 1
	Fn5061(m, l0, 8707106)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
j:
	if i != 112 {
		goto r
	}
	O = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if as != 123 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 3
	m.StepsLeft = b - 1
	Fn5096(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ax != 125 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F + 1
	goto b
B:
	P = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = 8702599
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = R
	o = 0
	m.StepsLeft = b - 1
	at = Fn5494(m, o, o, o, o, o, 14, P, 3, o, R, Q, o, O-Q, 8735765, f+32)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if 0 <= at {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	x = 0
	m.StepsLeft = b - 1
	Fn5484(m, x, x, x, 14, x)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
C:
	S = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 8702581
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	p = 0
	m.StepsLeft = b - 1
	ay = Fn5494(m, p, p, p, p, p, 14, S, 3, p, U, T, p, F-T, 8735765, f+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	y = 0
	m.StepsLeft = b - 1
	Fn5484(m, y, y, y, 14, y)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
k:
	W = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = 8702599
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Y
	q = 0
	m.StepsLeft = b - 1
	aC = Fn5494(m, q, q, q, q, q, 14, W, 3, q, Y, X, q, V-X, 8735765, f - -64)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 0 <= aC {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	z = 0
	m.StepsLeft = b - 1
	Fn5484(m, z, z, z, 14, z)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = 1
	goto m
n:
	aa = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 8702581
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ac
	r = 0
	m.StepsLeft = b - 1
	aH = Fn5494(m, r, r, r, r, r, 14, aa, 3, r, ac, ab, r, G-ab, 8735765, f+48)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	A = 0
	m.StepsLeft = b - 1
	Fn5484(m, A, A, A, 14, A)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if H == 0 {
		goto D
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aZ != 3 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = 0
	m.StepsLeft = b - 1
	a1 = Fn5095(m, l0, H, a0, h, I, I, I)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
w:
	h = 16
	goto c
A:
	h = 15
	goto c
t:
	h = 14
	goto c
y:
	h = 13
	goto c
s:
	h = 12
	goto c
x:
	h = 11
	goto c
u:
	h = 10
	goto c
z:
	h = 9
	goto c
v:
	h = 8
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aP != 3 {
		goto d
	}
	switch i - 110 {
	case 0:
		goto F
	default:
		u = s
		t = i
	case 4:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	}
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aT = Fn5095(m, l0, u, aS, 2, t, t, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aV + 1
	goto b
E:
	aK = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	c = m.T0[aK].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if c == 0 {
		goto J
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	ad = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	switch i - 110 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	case 6:
		goto M
	case 7:
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	m.StepsLeft = b - 1
	Fn5484(m, B, B, B, 14, B)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto d
N:
	m.StepsLeft = b - 1
	ae = Fn5097(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ae < 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aO)+32)) = ae
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 13
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 10
	goto d
I:
	m.StepsLeft = b - 1
	af = Fn5097(m, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if af < 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = aR
	t = af
	goto e
H:
	u = s
	t = 9
	goto e
G:
	u = s
	t = 13
	goto e
F:
	u = s
	t = 10
	goto e
D:
	aW = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	e = m.T0[aW].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if e == 0 {
		goto O
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	C = 0
	m.StepsLeft = b - 1
	Fn5484(m, C, C, C, 14, C)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, s, hd, i, he, jN, t, hf, jO, u, v, w, hg, jP, jQ, x int32
	var y, z, hh, jR, A, B, C, hi, jS, jT, D, E, F, e, G, H int32
	var jU, I, hj, jV, J, K, L, hk, jW, jX, N, O, P, hl, jY, Q int32
	var R, S, hm, jZ, j0, T, U, V, j1, W, hn, j2, X, Y, Z, ho int32
	var j3, j4, aa, ab, ac, hp, j5, ad, ae, af, hq, j6, j7, ag, ah, ai int32
	var k, hr, hs, j8, aj, ht, j9, ak, al, am, hu, ka, kb, an, ao, ap int32
	var hv, kc, aq, ar, as, hw, kd, ke, at, au, av, l, kf, aw, hx, kg int32
	var ax, ay, az, hy, kh, ki, aA, aB, aC, hz, kj, aD, aE, aF, hA, kk int32
	var kl, aG, aH, n, km, aI, hB, kn, aJ, aK, aL, hC, ko, kp, aM, aN int32
	var aO, hD, kq, aP, aQ, aR, hE, kr, ks, aS, aT, o, kt, aU, hF, ku int32
	var aV, aW, aX, hG, kv, kw, aY, aZ, a0, hH, kx, a1, a2, a3, hI, ky int32
	var kz, a4, a5, a6, kA, a7, hJ, kB, a8, a9, ba, hK, kC, kD, bb, bc int32
	var bd, hL, kE, be, bf, bg, hM, kF, kG, bh, bi, bj, kH, bk, hN, kI int32
	var bl, bm, bn, hO, kJ, kK, bo, bp, bq, hP, kL, br, bs, bt, hQ, kM int32
	var kN, bu, bv, bw, kO, bx, hR, kP, by, bz, bA, hS, kQ, kR, bB, bC int32
	var bD, hT, kS, bE, bF, bG, hU, kT, kU, bH, bI, bJ, kV, bK, hV, kW int32
	var bL, bM, bN, hW, kX, kY, bO, bP, bQ, hX, kZ, bR, bS, bT, hY, k0 int32
	var k1, bU, bV, bW, k2, bX, hZ, k3, bY, bZ, b0, h0, k4, k5, b1, b2 int32
	var b3, h1, k6, b4, b5, b6, h2, k7, k8, b7, b8, b9, k9, ca, h3, la int32
	var cb, cc, cd, h4, lb, lc, ce, cf, cg, h5, ld, ch, ci, cj, h6, le int32
	var lf, ck, cl, cm, lg, cn, h7, lh, co, cp, cq, h8, li, lj, cr, cs int32
	var ct, h9, lk, cu, cv, cw, ia, ll, lm, cx, cy, cz, ln, cA, ib, lo int32
	var cB, cC, cD, ic, lp, lq, cE, cF, cG, id, lr, cH, cI, cJ, ie, ls int32
	var lt, cK, cL, cM, lu, cN, ig, lv, cO, cP, cQ, ih, lw, lx, cR, cS int32
	var cT, ii, ly, cU, cV, cW, ij, lz, lA, cX, cY, cZ, lB, c0, ik, lC int32
	var c1, c2, c3, il, lD, lE, c4, c5, c6, im, lF, c7, c8, c9, in, lG int32
	var lH, da, db, dc, lI, dd, io, lJ, de, df, dg, ip, lK, lL, dh, di int32
	var dj, iq, lM, dk, dl, dm, ir, lN, lO, dn, do, dp, is, lP, dq, it int32
	var lQ, dr, ds, dt, iu, lR, lS, du, dv, dw, iv, lT, dx, dy, dz, iw int32
	var lU, lV, dA, dB, dC, lW, dD, ix, lX, dE, dF, dG, iy, lY, lZ, dH int32
	var dI, dJ, iz, l5, dK, dL, dM, iA, l6, l7, dN, dO, dP, iB, iC, iD int32
	var iE, l8, dQ, iF, l9, dR, dS, dT, iG, ma, mb, dU, dV, dW, iH, mc int32
	var dX, dY, dZ, iI, md, me, d0, d1, d2, mf, d3, iJ, mg, d4, d5, d6 int32
	var iK, mh, mi, d7, d8, d9, iL, mj, ea, eb, ec, iM, mk, ml, ed, ee int32
	var ef, mm, eg, iN, mn, eh, ei, ej, iO, mo, mp, ek, el, em, iP, mq int32
	var en, eo, ep, iQ, mr, ms, eq, er, es, et, iR, iS, mt, eu, iT, mu int32
	var ev, ew, ex, iU, mv, mw, ey, ez, eA, iV, mx, eB, eC, eD, iW, my int32
	var mz, eE, eF, eG, mA, eH, iX, mB, eI, eJ, eK, iY, mC, mD, eL, eM int32
	var eN, iZ, mE, eO, eP, eQ, i0, mF, mG, eR, eS, eT, p, j, mH, eU int32
	var i1, mI, eV, eW, eX, i2, mJ, mK, eY, eZ, e0, i3, mL, e1, e2, e3 int32
	var i4, mM, mN, e4, e5, e6, mO, e7, i5, mP, e8, e9, fa, i6, mQ, mR int32
	var fb, fc, fd, i7, mS, fe, ff, fg, i8, mT, mU, fh, fi, fj, mV, fk int32
	var i9, mW, fl, fm, fn, ja, mX, mY, fo, fp, fq, jb, mZ, fr, fs, ft int32
	var jc, m0, m1, fu, fv, fw, m2, fx, jd, m3, fy, fz, fA, je, m4, m5 int32
	var fB, fC, fD, jf, m6, fE, fF, fG, jg, m7, m8, fH, fI, fJ, m9, fK int32
	var jh, na, fL, fM, fN, ji, nb, nc, fO, fP, fQ, jj, nd, fR, fS, fT int32
	var jk, ne, nf, fU, fV, fW, ng, fX, jl, nh, fY, fZ, f0, jm, ni, nj int32
	var f1, f2, f3, jn, nk, f4, f5, f6, jo, nl, nm, f7, f8, f9, nn, ga int32
	var jp, no, gb, gc, gd, jq, np, nq, ge, gf, gg, jr, nr, gh, gi, gj int32
	var js, ns, nt, gk, gl, gm, jt, ju, gn, gp, gq, h, jv, gr, jw, jx int32
	var gs, gt, gu, q, jy, gv, gw, r, nu, gx, gy, gz, jz, nv, gA, gB int32
	var gC, jA, nw, nx, gD, gE, gF, jB, ny, gG, gH, gI, jC, nz, nA, gJ int32
	var gK, gL, jD, jE, f, nB, gM, jF, nC, gN, gO, gP, jG, nD, nE, gQ int32
	var gR, gS, jH, nF, gT, gU, gV, jI, nG, nH, gW, gX, gY, nI, gZ, jJ int32
	var nJ, g0, g1, g2, jK, nK, nL, g3, g4, g5, jL, nM, g6, g7, g8, jM int32
	var nN, nO, g9, ha, hb, c, d, hc int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jN, jU, j1, j8, kf, km, kt, kA, kH, kO, kV, k2, k9, lg, ln, lu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lB, lI, lP, lW, l8, mf, mm, mt, mA, mH, mO, mV, m2, m9, ng, nn
	_, _, _ = nu, nB, nI
	g = 0
	switch l0 - 1 {
	case 0, 2, 3, 4:
		hc = -1
		goto e
	case 1:
		goto aE
	case 5:
		goto aF
	case 6:
		s = g
		goto N
	case 7:
		goto aG
	case 8:
		i = g
		goto O
	case 9:
		goto aH
	case 10:
		e = g
		goto P
	case 11:
		goto aI
	case 12:
		hs = g
		goto Q
	case 13:
		goto aJ
	case 14:
		goto aK
	case 15:
		l = g
		goto R
	default:
		f = g
	case 99:
		goto aL
	case 100:
		goto aM
	case 101:
		goto aN
	case 102:
		goto aO
	case 103:
		goto aP
	case 104:
		goto aQ
	case 105:
		goto aR
	case 106:
		goto aS
	case 107:
		goto aT
	case 108:
		goto aU
	case 109:
		goto aV
	case 110:
		goto aW
	case 111:
		goto aX
	case 112:
		goto aY
	case 113:
		goto aZ
	case 114:
		goto a0
	case 115:
		goto a1
	case 116:
		goto a2
	case 117:
		goto a3
	case 118:
		goto a4
	case 119:
		goto a5
	case 120:
		goto a6
	case 121:
		goto a7
	case 122:
		goto a8
	case 123:
		goto a9
	case 124:
		goto ba
	case 125:
		goto bb
	case 126:
		goto bc
	case 127:
		goto bd
	case 128:
		goto be
	case 129:
		goto bf
	case 130:
		goto bg
	case 131:
		goto bh
	case 132:
		goto bi
	case 133:
		goto bj
	case 135:
		goto bk
	}
b:
	m.StepsLeft = a
	return f
e:
	m.StepsLeft = a
	return hc
a:
	if d == 0 {
		hc = c
		goto e
	}
	hc = base.B2i32(c == 0)
	goto e
S:
	if l1 == 95 {
		c = k
		d = e
		goto a
	}
	if 256 <= l1 {
		goto bl
	}
	c = base.B2i32(l1 == 183)
	d = e
	goto a
bm:
	if l1 == 171 {
		f = et
		goto b
	}
	m.StepsLeft = a
	return base.B2i32(l1 == 8249)
T:
	m.StepsLeft = a
	return base.B2i32(l1 == 1114109)
bn:
	if int32(1)<<(uint(hr)%32)&8195 == 0 {
		goto S
	}
	c = k
	d = e
	goto a
bo:
	switch l1 - 1048573 {
	case 0, 3:
		f = jt
		goto b
	default:
		goto T
	}
bk:
	ju = 0
	if l4 == ju {
		jE = -1
		goto bp
	}
	gn = ju
	gp = 127
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = base.I32_div_s(gn+gp, int32(2))
	h = gq * 20
	jv = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[81])))
	gr = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	jw = int32(*(*uint8)(unsafe.Add(b, uint32(jv))))
	if base.B2i32(gr == 0)|base.B2i32(gr != jw) != 0 {
		gv = gr
		gw = jw
		goto U
	}
	jx = 1
	gs = l4 + jx
	gt = jv + jx
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gu = int32(*(*uint8)(unsafe.Add(b, uint32(gt))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(gs))))
	if q == 0 {
		gv = q
		gw = gu
		goto U
	}
	jy = 1
	if q == gu {
		gs = gs + jy
		gt = gt + jy
		goto br
	}
	gv = q
	gw = gu
U:
	r = gv - gw
	if r != 0 {
		goto bs
	}
	if h+10413556 == 0 {
		goto c
	}
	if uint32(l1) <= 65535 {
		goto bt
	}
	gF = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[82])))
	jB = 0
	if base.B2i32(gF == jB)|base.B2i32(gF <= jB) != 0 {
		goto c
	}
	ny = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[83])))
	gG = gF - 1
	gH = 0
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gI = int32(uint32(gG+gH) >> 1)
	jC = ny + gI<<3
	nz = *(*int32)(unsafe.Add(b, uint32(jC)))
	if uint32(l1) < uint32(nz) {
		goto bv
	}
	nA = *(*int32)(unsafe.Add(b, uint32(jC)+4))
	if uint32(l1) <= uint32(nA) {
		goto bw
	}
	gJ = gG
	gK = gI + 1
bx:
	if gK <= gJ {
		gG = gJ
		gH = gK
		goto bu
	}
c:
	gL = 0
V:
	jD = gL
by:
	jE = jD
bp:
	f = jE
	goto b
bj:
	jt = 1
	if 1048572 < l1 {
		goto bo
	}
	if base.B2i32(l1 == 57344)|base.B2i32(l1 == 63743)|base.B2i32(l1 == 983040) != 0 {
		f = jt
		goto b
	}
	goto T
bi:
	nn = 10413456
	if uint32(l1) <= 65535 {
		goto bz
	}
	gg = *(*int32)(unsafe.Add(b, _consts[84]))
	jr = 0
	if base.B2i32(gg == jr)|base.B2i32(gg <= jr) != 0 {
		goto f
	}
	nr = *(*int32)(unsafe.Add(b, _consts[85]))
	gh = gg - 1
	gi = 0
bA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gj = int32(uint32(gh+gi) >> 1)
	js = nr + gj<<3
	ns = *(*int32)(unsafe.Add(b, uint32(js)))
	if uint32(l1) < uint32(ns) {
		goto bB
	}
	nt = *(*int32)(unsafe.Add(b, uint32(js)+4))
	if uint32(l1) <= uint32(nt) {
		goto bC
	}
	gk = gh
	gl = gj + 1
bD:
	if gl <= gk {
		gh = gk
		gi = gl
		goto bA
	}
f:
	gm = 0
W:
	m.StepsLeft = a
	return gm
bh:
	m.StepsLeft = a
	return base.B2i32(uint32(l1) < 32) | base.B2i32(uint32(l1-127) < 33)
bg:
	ng = 10402612
	if uint32(l1) <= 65535 {
		goto bE
	}
	f3 = *(*int32)(unsafe.Add(b, _consts[86]))
	jn = 0
	if base.B2i32(f3 == jn)|base.B2i32(f3 <= jn) != 0 {
		goto g
	}
	nk = *(*int32)(unsafe.Add(b, _consts[87]))
	f4 = f3 - 1
	f5 = 0
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f6 = int32(uint32(f4+f5) >> 1)
	jo = nk + f6<<3
	nl = *(*int32)(unsafe.Add(b, uint32(jo)))
	if uint32(l1) < uint32(nl) {
		goto bG
	}
	nm = *(*int32)(unsafe.Add(b, uint32(jo)+4))
	if uint32(l1) <= uint32(nm) {
		goto bH
	}
	f7 = f4
	f8 = f6 + 1
bI:
	if f8 <= f7 {
		f4 = f7
		f5 = f8
		goto bF
	}
g:
	f9 = 0
X:
	m.StepsLeft = a
	return f9
bf:
	m9 = 10412936
	if uint32(l1) <= 65535 {
		goto bJ
	}
	fQ = *(*int32)(unsafe.Add(b, _consts[88]))
	jj = 0
	if base.B2i32(fQ == jj)|base.B2i32(fQ <= jj) != 0 {
		goto h
	}
	nd = *(*int32)(unsafe.Add(b, _consts[89]))
	fR = fQ - 1
	fS = 0
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fT = int32(uint32(fR+fS) >> 1)
	jk = nd + fT<<3
	ne = *(*int32)(unsafe.Add(b, uint32(jk)))
	if uint32(l1) < uint32(ne) {
		goto bL
	}
	nf = *(*int32)(unsafe.Add(b, uint32(jk)+4))
	if uint32(l1) <= uint32(nf) {
		goto bM
	}
	fU = fR
	fV = fT + 1
bN:
	if fV <= fU {
		fR = fU
		fS = fV
		goto bK
	}
h:
	fW = 0
Y:
	m.StepsLeft = a
	return fW
be:
	m2 = 10412820
	if uint32(l1) <= 65535 {
		goto bO
	}
	fD = *(*int32)(unsafe.Add(b, _consts[90]))
	jf = 0
	if base.B2i32(fD == jf)|base.B2i32(fD <= jf) != 0 {
		goto i
	}
	m6 = *(*int32)(unsafe.Add(b, _consts[91]))
	fE = fD - 1
	fF = 0
bP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fG = int32(uint32(fE+fF) >> 1)
	jg = m6 + fG<<3
	m7 = *(*int32)(unsafe.Add(b, uint32(jg)))
	if uint32(l1) < uint32(m7) {
		goto bQ
	}
	m8 = *(*int32)(unsafe.Add(b, uint32(jg)+4))
	if uint32(l1) <= uint32(m8) {
		goto bR
	}
	fH = fE
	fI = fG + 1
bS:
	if fI <= fH {
		fE = fH
		fF = fI
		goto bP
	}
i:
	fJ = 0
Z:
	m.StepsLeft = a
	return fJ
bd:
	mV = 10412752
	if uint32(l1) <= 65535 {
		goto bT
	}
	fq = *(*int32)(unsafe.Add(b, _consts[92]))
	jb = 0
	if base.B2i32(fq == jb)|base.B2i32(fq <= jb) != 0 {
		goto j
	}
	mZ = *(*int32)(unsafe.Add(b, _consts[93]))
	fr = fq - 1
	fs = 0
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ft = int32(uint32(fr+fs) >> 1)
	jc = mZ + ft<<3
	m0 = *(*int32)(unsafe.Add(b, uint32(jc)))
	if uint32(l1) < uint32(m0) {
		goto bV
	}
	m1 = *(*int32)(unsafe.Add(b, uint32(jc)+4))
	if uint32(l1) <= uint32(m1) {
		goto bW
	}
	fu = fr
	fv = ft + 1
bX:
	if fv <= fu {
		fr = fu
		fs = fv
		goto bU
	}
j:
	fw = 0
aa:
	m.StepsLeft = a
	return fw
bc:
	mO = 10412464
	if uint32(l1) <= 65535 {
		goto bY
	}
	fd = *(*int32)(unsafe.Add(b, _consts[94]))
	i7 = 0
	if base.B2i32(fd == i7)|base.B2i32(fd <= i7) != 0 {
		goto k
	}
	mS = *(*int32)(unsafe.Add(b, _consts[95]))
	fe = fd - 1
	ff = 0
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fg = int32(uint32(fe+ff) >> 1)
	i8 = mS + fg<<3
	mT = *(*int32)(unsafe.Add(b, uint32(i8)))
	if uint32(l1) < uint32(mT) {
		goto b0
	}
	mU = *(*int32)(unsafe.Add(b, uint32(i8)+4))
	if uint32(l1) <= uint32(mU) {
		goto b1
	}
	fh = fe
	fi = fg + 1
b2:
	if fi <= fh {
		fe = fh
		ff = fi
		goto bZ
	}
k:
	fj = 0
ab:
	m.StepsLeft = a
	return fj
bb:
	mH = 10411744
	if uint32(l1) <= 65535 {
		goto b3
	}
	e0 = *(*int32)(unsafe.Add(b, _consts[96]))
	i3 = 0
	if base.B2i32(e0 == i3)|base.B2i32(e0 <= i3) != 0 {
		goto l
	}
	mL = *(*int32)(unsafe.Add(b, _consts[97]))
	e1 = e0 - 1
	e2 = 0
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e3 = int32(uint32(e1+e2) >> 1)
	i4 = mL + e3<<3
	mM = *(*int32)(unsafe.Add(b, uint32(i4)))
	if uint32(l1) < uint32(mM) {
		goto b5
	}
	mN = *(*int32)(unsafe.Add(b, uint32(i4)+4))
	if uint32(l1) <= uint32(mN) {
		goto b6
	}
	e4 = e1
	e5 = e3 + 1
b7:
	if e5 <= e4 {
		e1 = e4
		e2 = e5
		goto b4
	}
l:
	e6 = 0
ac:
	m.StepsLeft = a
	return e6
ba:
	m.StepsLeft = a
	return base.B2i32(l1 == 8233)
a9:
	m.StepsLeft = a
	return base.B2i32(l1 == 8232)
a8:
	p = 1
	if l1 <= 5759 {
		goto b8
	}
	if base.B2i32(l1 == 5760)|base.B2i32(l1 == 6158) != 0 {
		j = p
		goto d
	}
b9:
	if base.B2i32(l1 == 8239)|base.B2i32(uint32(l1+-8192) < 11)|base.B2i32(l1 == 8287) != 0 {
		j = p
		goto d
	}
	j = base.B2i32(l1 == 12288)
d:
	m.StepsLeft = a
	return j
a7:
	mA = 10402560
	if uint32(l1) <= 65535 {
		goto ca
	}
	eN = *(*int32)(unsafe.Add(b, _consts[98]))
	iZ = 0
	if base.B2i32(eN == iZ)|base.B2i32(eN <= iZ) != 0 {
		goto m
	}
	mE = *(*int32)(unsafe.Add(b, _consts[99]))
	eO = eN - 1
	eP = 0
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eQ = int32(uint32(eO+eP) >> 1)
	i0 = mE + eQ<<3
	mF = *(*int32)(unsafe.Add(b, uint32(i0)))
	if uint32(l1) < uint32(mF) {
		goto cc
	}
	mG = *(*int32)(unsafe.Add(b, uint32(i0)+4))
	if uint32(l1) <= uint32(mG) {
		goto cd
	}
	eR = eO
	eS = eQ + 1
ce:
	if eS <= eR {
		eO = eR
		eP = eS
		goto cb
	}
m:
	eT = 0
ad:
	m.StepsLeft = a
	return eT
a6:
	mt = 10411420
	if uint32(l1) <= 65535 {
		goto cf
	}
	eA = *(*int32)(unsafe.Add(b, _consts[100]))
	iV = 0
	if base.B2i32(eA == iV)|base.B2i32(eA <= iV) != 0 {
		goto n
	}
	mx = *(*int32)(unsafe.Add(b, _consts[101]))
	eB = eA - 1
	eC = 0
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eD = int32(uint32(eB+eC) >> 1)
	iW = mx + eD<<3
	my = *(*int32)(unsafe.Add(b, uint32(iW)))
	if uint32(l1) < uint32(my) {
		goto ch
	}
	mz = *(*int32)(unsafe.Add(b, uint32(iW)+4))
	if uint32(l1) <= uint32(mz) {
		goto ci
	}
	eE = eB
	eF = eD + 1
cj:
	if eF <= eE {
		eB = eE
		eC = eF
		goto cg
	}
n:
	eG = 0
ae:
	m.StepsLeft = a
	return eG
a5:
	iS = 1
	switch l1 - 8217 {
	case 0, 4:
		f = iS
		goto b
	case 1, 2, 3:
		goto ck
	default:
	}
	if l1 == 187 {
		f = iS
		goto b
	}
ck:
	m.StepsLeft = a
	return base.B2i32(l1 == 8250)
a4:
	et = 1
	iR = l1 - 8216
	if base.B2i32(7 < uint32(iR))|base.B2i32(et<<(uint(iR)%32)&153 == 0) != 0 {
		goto bm
	}
	f = et
	goto b
a3:
	mm = 10411140
	if uint32(l1) <= 65535 {
		goto cl
	}
	em = *(*int32)(unsafe.Add(b, _consts[102]))
	iP = 0
	if base.B2i32(em == iP)|base.B2i32(em <= iP) != 0 {
		goto o
	}
	mq = *(*int32)(unsafe.Add(b, _consts[103]))
	en = em - 1
	eo = 0
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ep = int32(uint32(en+eo) >> 1)
	iQ = mq + ep<<3
	mr = *(*int32)(unsafe.Add(b, uint32(iQ)))
	if uint32(l1) < uint32(mr) {
		goto cn
	}
	ms = *(*int32)(unsafe.Add(b, uint32(iQ)+4))
	if uint32(l1) <= uint32(ms) {
		goto co
	}
	eq = en
	er = ep + 1
cp:
	if er <= eq {
		en = eq
		eo = er
		goto cm
	}
o:
	es = 0
af:
	m.StepsLeft = a
	return es
a2:
	mf = 10410860
	if uint32(l1) <= 65535 {
		goto cq
	}
	d9 = *(*int32)(unsafe.Add(b, _consts[104]))
	iL = 0
	if base.B2i32(d9 == iL)|base.B2i32(d9 <= iL) != 0 {
		goto p
	}
	mj = *(*int32)(unsafe.Add(b, _consts[105]))
	ea = d9 - 1
	eb = 0
cr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ec = int32(uint32(ea+eb) >> 1)
	iM = mj + ec<<3
	mk = *(*int32)(unsafe.Add(b, uint32(iM)))
	if uint32(l1) < uint32(mk) {
		goto cs
	}
	ml = *(*int32)(unsafe.Add(b, uint32(iM)+4))
	if uint32(l1) <= uint32(ml) {
		goto ct
	}
	ed = ea
	ee = ec + 1
cu:
	if ee <= ed {
		ea = ed
		eb = ee
		goto cr
	}
p:
	ef = 0
ag:
	m.StepsLeft = a
	return ef
a1:
	l8 = 10410800
	if uint32(l1) <= 65535 {
		goto cv
	}
	dW = *(*int32)(unsafe.Add(b, _consts[106]))
	iH = 0
	if base.B2i32(dW == iH)|base.B2i32(dW <= iH) != 0 {
		goto q
	}
	mc = *(*int32)(unsafe.Add(b, _consts[107]))
	dX = dW - 1
	dY = 0
cw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dZ = int32(uint32(dX+dY) >> 1)
	iI = mc + dZ<<3
	md = *(*int32)(unsafe.Add(b, uint32(iI)))
	if uint32(l1) < uint32(md) {
		goto cx
	}
	me = *(*int32)(unsafe.Add(b, uint32(iI)+4))
	if uint32(l1) <= uint32(me) {
		goto cy
	}
	d0 = dX
	d1 = dZ + 1
cz:
	if d1 <= d0 {
		dX = d0
		dY = d1
		goto cw
	}
q:
	d2 = 0
ah:
	m.StepsLeft = a
	return d2
a0:
	iB = 1
	iC = l1 - 8255
	if iB<<(uint(iC)%32)&2097155 != 0 {
		goto cA
	}
	iD = 0
cB:
	if base.B2i32(l1 == 95)|base.B2i32(l1 == 12539)|iD|(base.B2i32(uint32(l1-65075) < 2)|base.B2i32(uint32(l1-65101) < 3)|base.B2i32(l1 == 65343)) != 0 {
		goto cC
	}
	iE = base.B2i32(l1 == 65381)
cD:
	m.StepsLeft = a
	return iE
aZ:
	lW = 10402192
	if uint32(l1) <= 65535 {
		goto cE
	}
	dJ = *(*int32)(unsafe.Add(b, _consts[108]))
	iz = 0
	if base.B2i32(dJ == iz)|base.B2i32(dJ <= iz) != 0 {
		goto r
	}
	l5 = *(*int32)(unsafe.Add(b, _consts[109]))
	dK = dJ - 1
	dL = 0
cF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dM = int32(uint32(dK+dL) >> 1)
	iA = l5 + dM<<3
	l6 = *(*int32)(unsafe.Add(b, uint32(iA)))
	if uint32(l1) < uint32(l6) {
		goto cG
	}
	l7 = *(*int32)(unsafe.Add(b, uint32(iA)+4))
	if uint32(l1) <= uint32(l7) {
		goto cH
	}
	dN = dK
	dO = dM + 1
cI:
	if dO <= dN {
		dK = dN
		dL = dO
		goto cF
	}
r:
	dP = 0
ai:
	m.StepsLeft = a
	return dP
aY:
	lP = 10410680
	if uint32(l1) <= 65535 {
		goto cJ
	}
	dw = *(*int32)(unsafe.Add(b, _consts[110]))
	iv = 0
	if base.B2i32(dw == iv)|base.B2i32(dw <= iv) != 0 {
		goto s
	}
	lT = *(*int32)(unsafe.Add(b, _consts[111]))
	dx = dw - 1
	dy = 0
cK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dz = int32(uint32(dx+dy) >> 1)
	iw = lT + dz<<3
	lU = *(*int32)(unsafe.Add(b, uint32(iw)))
	if uint32(l1) < uint32(lU) {
		goto cL
	}
	lV = *(*int32)(unsafe.Add(b, uint32(iw)+4))
	if uint32(l1) <= uint32(lV) {
		goto cM
	}
	dA = dx
	dB = dz + 1
cN:
	if dB <= dA {
		dx = dA
		dy = dB
		goto cK
	}
s:
	dC = 0
aj:
	m.StepsLeft = a
	return dC
aX:
	is = 3
	m.StepsLeft = a
	return base.B2i32(uint32(l1-5870) < uint32(is)) | base.B2i32(uint32(l1-12344) < uint32(is)) | (base.B2i32(l1 == 12295) | base.B2i32(uint32(l1-12321) < 9)) | base.B2i32(uint32(l1-8544) < 36) | base.B2i32(l1 == 66378)
aW:
	lI = 10402056
	if uint32(l1) <= 65535 {
		goto cO
	}
	dj = *(*int32)(unsafe.Add(b, _consts[112]))
	iq = 0
	if base.B2i32(dj == iq)|base.B2i32(dj <= iq) != 0 {
		goto t
	}
	lM = *(*int32)(unsafe.Add(b, _consts[113]))
	dk = dj - 1
	dl = 0
cP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dm = int32(uint32(dk+dl) >> 1)
	ir = lM + dm<<3
	lN = *(*int32)(unsafe.Add(b, uint32(ir)))
	if uint32(l1) < uint32(lN) {
		goto cQ
	}
	lO = *(*int32)(unsafe.Add(b, uint32(ir)+4))
	if uint32(l1) <= uint32(lO) {
		goto cR
	}
	dn = dk
	do = dm + 1
cS:
	if do <= dn {
		dk = dn
		dl = do
		goto cP
	}
t:
	dp = 0
ak:
	m.StepsLeft = a
	return dp
aV:
	lB = 10410448
	if uint32(l1) <= 65535 {
		goto cT
	}
	c6 = *(*int32)(unsafe.Add(b, _consts[114]))
	im = 0
	if base.B2i32(c6 == im)|base.B2i32(c6 <= im) != 0 {
		goto u
	}
	lF = *(*int32)(unsafe.Add(b, _consts[115]))
	c7 = c6 - 1
	c8 = 0
cU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c9 = int32(uint32(c7+c8) >> 1)
	in = lF + c9<<3
	lG = *(*int32)(unsafe.Add(b, uint32(in)))
	if uint32(l1) < uint32(lG) {
		goto cV
	}
	lH = *(*int32)(unsafe.Add(b, uint32(in)+4))
	if uint32(l1) <= uint32(lH) {
		goto cW
	}
	da = c7
	db = c9 + 1
cX:
	if db <= da {
		c7 = da
		c8 = db
		goto cU
	}
u:
	dc = 0
al:
	m.StepsLeft = a
	return dc
aU:
	if base.B2i32(l1 == 1758)|base.B2i32(uint32(l1-1160) < 2)|base.B2i32(uint32(l1-8413) < 4) != 0 {
		f = 1
		goto b
	}
	m.StepsLeft = a
	return base.B2i32(uint32(l1-8418) < 3)
aT:
	lu = 10410184
	if uint32(l1) <= 65535 {
		goto cY
	}
	cT = *(*int32)(unsafe.Add(b, _consts[116]))
	ii = 0
	if base.B2i32(cT == ii)|base.B2i32(cT <= ii) != 0 {
		goto v
	}
	ly = *(*int32)(unsafe.Add(b, _consts[117]))
	cU = cT - 1
	cV = 0
cZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cW = int32(uint32(cU+cV) >> 1)
	ij = ly + cW<<3
	lz = *(*int32)(unsafe.Add(b, uint32(ij)))
	if uint32(l1) < uint32(lz) {
		goto c0
	}
	lA = *(*int32)(unsafe.Add(b, uint32(ij)+4))
	if uint32(l1) <= uint32(lA) {
		goto c1
	}
	cX = cU
	cY = cW + 1
c2:
	if cY <= cX {
		cU = cX
		cV = cY
		goto cZ
	}
v:
	cZ = 0
am:
	m.StepsLeft = a
	return cZ
aS:
	ln = 10409696
	if uint32(l1) <= 65535 {
		goto c3
	}
	cG = *(*int32)(unsafe.Add(b, _consts[118]))
	id = 0
	if base.B2i32(cG == id)|base.B2i32(cG <= id) != 0 {
		goto w
	}
	lr = *(*int32)(unsafe.Add(b, _consts[119]))
	cH = cG - 1
	cI = 0
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cJ = int32(uint32(cH+cI) >> 1)
	ie = lr + cJ<<3
	ls = *(*int32)(unsafe.Add(b, uint32(ie)))
	if uint32(l1) < uint32(ls) {
		goto c5
	}
	lt = *(*int32)(unsafe.Add(b, uint32(ie)+4))
	if uint32(l1) <= uint32(lt) {
		goto c6
	}
	cK = cH
	cL = cJ + 1
c7:
	if cL <= cK {
		cH = cK
		cI = cL
		goto c4
	}
w:
	cM = 0
an:
	m.StepsLeft = a
	return cM
aR:
	lg = 10409168
	if uint32(l1) <= 65535 {
		goto c8
	}
	ct = *(*int32)(unsafe.Add(b, _consts[120]))
	h9 = 0
	if base.B2i32(ct == h9)|base.B2i32(ct <= h9) != 0 {
		goto x
	}
	lk = *(*int32)(unsafe.Add(b, _consts[121]))
	cu = ct - 1
	cv = 0
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cw = int32(uint32(cu+cv) >> 1)
	ia = lk + cw<<3
	ll = *(*int32)(unsafe.Add(b, uint32(ia)))
	if uint32(l1) < uint32(ll) {
		goto da
	}
	lm = *(*int32)(unsafe.Add(b, uint32(ia)+4))
	if uint32(l1) <= uint32(lm) {
		goto db
	}
	cx = cu
	cy = cw + 1
dc:
	if cy <= cx {
		cu = cx
		cv = cy
		goto c9
	}
x:
	cz = 0
ao:
	m.StepsLeft = a
	return cz
aQ:
	k9 = 10408144
	if uint32(l1) <= 65535 {
		goto dd
	}
	cg = *(*int32)(unsafe.Add(b, _consts[122]))
	h5 = 0
	if base.B2i32(cg == h5)|base.B2i32(cg <= h5) != 0 {
		goto y
	}
	ld = *(*int32)(unsafe.Add(b, _consts[123]))
	ch = cg - 1
	ci = 0
de:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cj = int32(uint32(ch+ci) >> 1)
	h6 = ld + cj<<3
	le = *(*int32)(unsafe.Add(b, uint32(h6)))
	if uint32(l1) < uint32(le) {
		goto df
	}
	lf = *(*int32)(unsafe.Add(b, uint32(h6)+4))
	if uint32(l1) <= uint32(lf) {
		goto dg
	}
	ck = ch
	cl = cj + 1
dh:
	if cl <= ck {
		ch = ck
		ci = cl
		goto de
	}
y:
	cm = 0
ap:
	m.StepsLeft = a
	return cm
aP:
	k2 = 10408040
	if uint32(l1) <= 65535 {
		goto di
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[124]))
	h1 = 0
	if base.B2i32(b3 == h1)|base.B2i32(b3 <= h1) != 0 {
		goto z
	}
	k6 = *(*int32)(unsafe.Add(b, _consts[125]))
	b4 = b3 - 1
	b5 = 0
dj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(uint32(b4+b5) >> 1)
	h2 = k6 + b6<<3
	k7 = *(*int32)(unsafe.Add(b, uint32(h2)))
	if uint32(l1) < uint32(k7) {
		goto dk
	}
	k8 = *(*int32)(unsafe.Add(b, uint32(h2)+4))
	if uint32(l1) <= uint32(k8) {
		goto dl
	}
	b7 = b4
	b8 = b6 + 1
dm:
	if b8 <= b7 {
		b4 = b7
		b5 = b8
		goto dj
	}
z:
	b9 = 0
aq:
	m.StepsLeft = a
	return b9
aO:
	kV = 10407984
	if uint32(l1) <= 65535 {
		goto dn
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[126]))
	hX = 0
	if base.B2i32(bQ == hX)|base.B2i32(bQ <= hX) != 0 {
		goto A
	}
	kZ = *(*int32)(unsafe.Add(b, _consts[127]))
	bR = bQ - 1
	bS = 0
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bT = int32(uint32(bR+bS) >> 1)
	hY = kZ + bT<<3
	k0 = *(*int32)(unsafe.Add(b, uint32(hY)))
	if uint32(l1) < uint32(k0) {
		goto dp
	}
	k1 = *(*int32)(unsafe.Add(b, uint32(hY)+4))
	if uint32(l1) <= uint32(k1) {
		goto dq
	}
	bU = bR
	bV = bT + 1
dr:
	if bV <= bU {
		bR = bU
		bS = bV
		goto do
	}
A:
	bW = 0
ar:
	m.StepsLeft = a
	return bW
aN:
	kO = 10406152
	if uint32(l1) <= 65535 {
		goto ds
	}
	bD = *(*int32)(unsafe.Add(b, _consts[128]))
	hT = 0
	if base.B2i32(bD == hT)|base.B2i32(bD <= hT) != 0 {
		goto B
	}
	kS = *(*int32)(unsafe.Add(b, _consts[129]))
	bE = bD - 1
	bF = 0
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(uint32(bE+bF) >> 1)
	hU = kS + bG<<3
	kT = *(*int32)(unsafe.Add(b, uint32(hU)))
	if uint32(l1) < uint32(kT) {
		goto du
	}
	kU = *(*int32)(unsafe.Add(b, uint32(hU)+4))
	if uint32(l1) <= uint32(kU) {
		goto dv
	}
	bH = bE
	bI = bG + 1
dw:
	if bI <= bH {
		bE = bH
		bF = bI
		goto dt
	}
B:
	bJ = 0
as:
	m.StepsLeft = a
	return bJ
aM:
	kH = 10404320
	if uint32(l1) <= 65535 {
		goto dx
	}
	bq = *(*int32)(unsafe.Add(b, _consts[130]))
	hP = 0
	if base.B2i32(bq == hP)|base.B2i32(bq <= hP) != 0 {
		goto C
	}
	kL = *(*int32)(unsafe.Add(b, _consts[131]))
	br = bq - 1
	bs = 0
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(uint32(br+bs) >> 1)
	hQ = kL + bt<<3
	kM = *(*int32)(unsafe.Add(b, uint32(hQ)))
	if uint32(l1) < uint32(kM) {
		goto dz
	}
	kN = *(*int32)(unsafe.Add(b, uint32(hQ)+4))
	if uint32(l1) <= uint32(kN) {
		goto dA
	}
	bu = br
	bv = bt + 1
dB:
	if bv <= bu {
		br = bu
		bs = bv
		goto dy
	}
C:
	bw = 0
at:
	m.StepsLeft = a
	return bw
aL:
	kA = 10402776
	if uint32(l1) <= 65535 {
		goto dC
	}
	bd = *(*int32)(unsafe.Add(b, _consts[132]))
	hL = 0
	if base.B2i32(bd == hL)|base.B2i32(bd <= hL) != 0 {
		goto D
	}
	kE = *(*int32)(unsafe.Add(b, _consts[133]))
	be = bd - 1
	bf = 0
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(uint32(be+bf) >> 1)
	hM = kE + bg<<3
	kF = *(*int32)(unsafe.Add(b, uint32(hM)))
	if uint32(l1) < uint32(kF) {
		goto dE
	}
	kG = *(*int32)(unsafe.Add(b, uint32(hM)+4))
	if uint32(l1) <= uint32(kG) {
		goto dF
	}
	bh = be
	bi = bg + 1
dG:
	if bi <= bh {
		be = bh
		bf = bi
		goto dD
	}
D:
	bj = 0
au:
	m.StepsLeft = a
	return bj
R:
	kf = 10402192
	if uint32(l1) <= 65535 {
		goto dH
	}
	aC = *(*int32)(unsafe.Add(b, _consts[108]))
	hz = 0
	if base.B2i32(aC == hz)|base.B2i32(aC <= hz) != 0 {
		goto E
	}
	kj = *(*int32)(unsafe.Add(b, _consts[109]))
	aD = aC - 1
	aE = 0
dI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(uint32(aD+aE) >> 1)
	hA = kj + aF<<3
	kk = *(*int32)(unsafe.Add(b, uint32(hA)))
	if uint32(l1) < uint32(kk) {
		goto dJ
	}
	kl = *(*int32)(unsafe.Add(b, uint32(hA)+4))
	if uint32(l1) <= uint32(kl) {
		goto dK
	}
	aG = aD
	aH = aF + 1
dL:
	if aH <= aG {
		aD = aG
		aE = aH
		goto dI
	}
E:
	n = 0
av:
	if n != 0 {
		c = n
		d = l
		goto a
	}
	km = 10402560
	if uint32(l1) <= 65535 {
		goto dM
	}
	aO = *(*int32)(unsafe.Add(b, _consts[98]))
	hD = 0
	if base.B2i32(aO == hD)|base.B2i32(aO <= hD) != 0 {
		goto F
	}
	kq = *(*int32)(unsafe.Add(b, _consts[99]))
	aP = aO - 1
	aQ = 0
dN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(uint32(aP+aQ) >> 1)
	hE = kq + aR<<3
	kr = *(*int32)(unsafe.Add(b, uint32(hE)))
	if uint32(l1) < uint32(kr) {
		goto dO
	}
	ks = *(*int32)(unsafe.Add(b, uint32(hE)+4))
	if uint32(l1) <= uint32(ks) {
		goto dP
	}
	aS = aP
	aT = aR + 1
dQ:
	if aT <= aS {
		aP = aS
		aQ = aT
		goto dN
	}
F:
	o = 0
aw:
	if o != 0 {
		c = o
		d = l
		goto a
	}
	kt = 10402612
	if uint32(l1) <= 65535 {
		goto dR
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[86]))
	hH = 0
	if base.B2i32(a0 == hH)|base.B2i32(a0 <= hH) != 0 {
		goto G
	}
	kx = *(*int32)(unsafe.Add(b, _consts[87]))
	a1 = a0 - 1
	a2 = 0
dS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(uint32(a1+a2) >> 1)
	hI = kx + a3<<3
	ky = *(*int32)(unsafe.Add(b, uint32(hI)))
	if uint32(l1) < uint32(ky) {
		goto dT
	}
	kz = *(*int32)(unsafe.Add(b, uint32(hI)+4))
	if uint32(l1) <= uint32(kz) {
		goto dU
	}
	a4 = a1
	a5 = a3 + 1
dV:
	if a5 <= a4 {
		a1 = a4
		a2 = a5
		goto dS
	}
G:
	a6 = 0
ax:
	c = a6
	d = l
	goto a
aK:
	l = 1
	goto R
Q:
	j8 = 10402056
	if uint32(l1) <= 65535 {
		goto dW
	}
	ap = *(*int32)(unsafe.Add(b, _consts[112]))
	hv = 0
	if base.B2i32(ap == hv)|base.B2i32(ap <= hv) != 0 {
		goto H
	}
	kc = *(*int32)(unsafe.Add(b, _consts[113]))
	aq = ap - 1
	ar = 0
dX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(uint32(aq+ar) >> 1)
	hw = kc + as<<3
	kd = *(*int32)(unsafe.Add(b, uint32(hw)))
	if uint32(l1) < uint32(kd) {
		goto dY
	}
	ke = *(*int32)(unsafe.Add(b, uint32(hw)+4))
	if uint32(l1) <= uint32(ke) {
		goto dZ
	}
	at = aq
	au = as + 1
d0:
	if au <= at {
		aq = at
		ar = au
		goto dX
	}
H:
	av = 0
ay:
	c = av
	d = hs
	goto a
aJ:
	hs = 1
	goto Q
P:
	if l1 <= 255 {
		goto d1
	}
	H = 1
	jU = 10401492
	if uint32(l1) <= 65535 {
		goto d2
	}
	P = *(*int32)(unsafe.Add(b, _consts[134]))
	hl = 0
	if base.B2i32(P == hl)|base.B2i32(P <= hl) != 0 {
		goto I
	}
	jY = *(*int32)(unsafe.Add(b, _consts[135]))
	Q = P - 1
	R = 0
d3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(uint32(Q+R) >> 1)
	hm = jY + S<<3
	jZ = *(*int32)(unsafe.Add(b, uint32(hm)))
	if uint32(l1) < uint32(jZ) {
		goto d4
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(hm)+4))
	if uint32(l1) <= uint32(j0) {
		goto d5
	}
	T = Q
	U = S + 1
d6:
	if U <= T {
		Q = T
		R = U
		goto d3
	}
I:
	V = 0
az:
	if V|base.B2i32(l1 == 12295)|(base.B2i32(uint32(l1-19968) < 20902)|base.B2i32(uint32(l1-12321) < 9)) != 0 {
		c = H
		d = e
		goto a
	}
	j1 = 10401976
	if uint32(l1) <= 65535 {
		goto d7
	}
	ac = *(*int32)(unsafe.Add(b, _consts[136]))
	hp = 0
	if base.B2i32(ac == hp)|base.B2i32(ac <= hp) != 0 {
		goto J
	}
	j5 = *(*int32)(unsafe.Add(b, _consts[137]))
	ad = ac - 1
	ae = 0
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(uint32(ad+ae) >> 1)
	hq = j5 + af<<3
	j6 = *(*int32)(unsafe.Add(b, uint32(hq)))
	if uint32(l1) < uint32(j6) {
		goto d9
	}
	j7 = *(*int32)(unsafe.Add(b, uint32(hq)+4))
	if uint32(l1) <= uint32(j7) {
		goto ea
	}
	ag = ad
	ah = af + 1
eb:
	if ah <= ag {
		ad = ag
		ae = ah
		goto d8
	}
J:
	ai = 0
aA:
	if ai != 0 {
		c = H
		d = e
		goto a
	}
	k = H
ec:
	hr = l1 - 45
	if uint32(hr) <= 13 {
		goto bn
	}
	goto S
aI:
	e = 1
	goto P
O:
	if l1 <= 255 {
		goto ed
	}
	jN = 10401492
	if uint32(l1) <= 65535 {
		goto ee
	}
	z = *(*int32)(unsafe.Add(b, _consts[134]))
	hh = 0
	if base.B2i32(z == hh)|base.B2i32(z <= hh) != 0 {
		goto K
	}
	jR = *(*int32)(unsafe.Add(b, _consts[135]))
	A = z - 1
	B = 0
ef:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(uint32(A+B) >> 1)
	hi = jR + C<<3
	jS = *(*int32)(unsafe.Add(b, uint32(hi)))
	if uint32(l1) < uint32(jS) {
		goto eg
	}
	jT = *(*int32)(unsafe.Add(b, uint32(hi)+4))
	if uint32(l1) <= uint32(jT) {
		goto eh
	}
	D = A
	E = C + 1
ei:
	if E <= D {
		A = D
		B = E
		goto ef
	}
K:
	F = 0
aB:
	if F|base.B2i32(l1 == 12295)|(base.B2i32(uint32(l1-19968) < 20902)|base.B2i32(uint32(l1-12321) < 9)) != 0 {
		c = 1
		d = i
		goto a
	}
ej:
	c = base.B2i32(l1 == 58)
	d = i
	goto a
aH:
	i = 1
	goto O
N:
	if uint32(l1) <= 13 {
		goto ek
	}
el:
	c = base.B2i32(l1 == 32)
	d = s
	goto a
aG:
	s = 1
	goto N
aE:
	m.StepsLeft = a
	return base.B2i32(l1 <= l3) & base.B2i32(l2 <= l1)
aF:
	m.StepsLeft = a
	return base.B2i32(l1 != 10) & base.B2i32(l1 != 13)
ek:
	hd = 1
	if hd<<(uint(l1)%32)&9728 != 0 {
		c = hd
		d = s
		goto a
	}
	goto el
ed:
	he = 1
	if base.B2i32(uint32(l1-192) < 23)|base.B2i32(uint32(l1&-33-65) < 26)|(base.B2i32(l1 == 95)|base.B2i32(247 < l1)) != 0 {
		c = he
		d = i
		goto a
	}
	if 31 <= uint32(l1-216) {
		goto ej
	}
	c = he
	d = i
	goto a
ee:
	t = *(*int32)(unsafe.Add(b, _consts[138]))
	hf = 0
	if base.B2i32(t == hf)|base.B2i32(t <= hf) != 0 {
		goto K
	}
	jO = *(*int32)(unsafe.Add(b, _consts[139]))
	u = t - 1
	v = 0
em:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(uint32(u+v) >> 1)
	hg = jO + w<<2
	jP = int32(*(*uint16)(unsafe.Add(b, uint32(hg))))
	if l1 < jP {
		goto en
	}
	jQ = int32(*(*uint16)(unsafe.Add(b, uint32(hg)+2)))
	if uint32(l1&65535) <= uint32(jQ) {
		goto eo
	}
	x = u
	y = w + 1
ep:
	if y <= x {
		u = x
		v = y
		goto em
	}
	goto K
en:
	x = w - 1
	y = v
	goto ep
eo:
	F = 1
	goto aB
eg:
	D = C - 1
	E = B
	goto ei
eh:
	F = 1
	goto aB
d1:
	G = 1
	if base.B2i32(uint32(l1-192) < 23)|base.B2i32(uint32(l1&-33-65) < 26)|(base.B2i32(uint32(l1-48) < 10)|base.B2i32(247 < l1)) != 0 {
		c = G
		d = e
		goto a
	}
	if 31 <= uint32(l1-216) {
		k = G
		goto ec
	}
	c = G
	d = e
	goto a
d2:
	I = *(*int32)(unsafe.Add(b, _consts[138]))
	hj = 0
	if base.B2i32(I == hj)|base.B2i32(I <= hj) != 0 {
		goto I
	}
	jV = *(*int32)(unsafe.Add(b, _consts[139]))
	J = I - 1
	K = 0
eq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(uint32(J+K) >> 1)
	hk = jV + L<<2
	jW = int32(*(*uint16)(unsafe.Add(b, uint32(hk))))
	if l1 < jW {
		goto er
	}
	jX = int32(*(*uint16)(unsafe.Add(b, uint32(hk)+2)))
	if uint32(l1&65535) <= uint32(jX) {
		goto es
	}
	N = J
	O = L + 1
et:
	if O <= N {
		J = N
		K = O
		goto eq
	}
	goto I
er:
	N = L - 1
	O = K
	goto et
es:
	V = 1
	goto az
d4:
	T = S - 1
	U = R
	goto d6
d5:
	V = 1
	goto az
d7:
	W = *(*int32)(unsafe.Add(b, _consts[140]))
	hn = 0
	if base.B2i32(W == hn)|base.B2i32(W <= hn) != 0 {
		goto J
	}
	j2 = *(*int32)(unsafe.Add(b, _consts[141]))
	X = W - 1
	Y = 0
eu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(uint32(X+Y) >> 1)
	ho = j2 + Z<<2
	j3 = int32(*(*uint16)(unsafe.Add(b, uint32(ho))))
	if l1 < j3 {
		goto ev
	}
	j4 = int32(*(*uint16)(unsafe.Add(b, uint32(ho)+2)))
	if uint32(l1&65535) <= uint32(j4) {
		goto ew
	}
	aa = X
	ab = Z + 1
ex:
	if ab <= aa {
		X = aa
		Y = ab
		goto eu
	}
	goto J
ev:
	aa = Z - 1
	ab = Y
	goto ex
ew:
	ai = 1
	goto aA
d9:
	ag = af - 1
	ah = ae
	goto eb
ea:
	ai = 1
	goto aA
dW:
	aj = *(*int32)(unsafe.Add(b, _consts[142]))
	ht = 0
	if base.B2i32(aj == ht)|base.B2i32(aj <= ht) != 0 {
		goto H
	}
	j9 = *(*int32)(unsafe.Add(b, _consts[143]))
	ak = aj - 1
	al = 0
ey:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(uint32(ak+al) >> 1)
	hu = j9 + am<<2
	ka = int32(*(*uint16)(unsafe.Add(b, uint32(hu))))
	if l1 < ka {
		goto ez
	}
	kb = int32(*(*uint16)(unsafe.Add(b, uint32(hu)+2)))
	if uint32(l1&65535) <= uint32(kb) {
		goto eA
	}
	an = ak
	ao = am + 1
eB:
	if ao <= an {
		ak = an
		al = ao
		goto ey
	}
	goto H
ez:
	an = am - 1
	ao = al
	goto eB
eA:
	av = 1
	goto ay
dY:
	at = as - 1
	au = ar
	goto d0
dZ:
	av = 1
	goto ay
dH:
	aw = *(*int32)(unsafe.Add(b, _consts[144]))
	hx = 0
	if base.B2i32(aw == hx)|base.B2i32(aw <= hx) != 0 {
		goto E
	}
	kg = *(*int32)(unsafe.Add(b, _consts[145]))
	ax = aw - 1
	ay = 0
eC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(uint32(ax+ay) >> 1)
	hy = kg + az<<2
	kh = int32(*(*uint16)(unsafe.Add(b, uint32(hy))))
	if l1 < kh {
		goto eD
	}
	ki = int32(*(*uint16)(unsafe.Add(b, uint32(hy)+2)))
	if uint32(l1&65535) <= uint32(ki) {
		goto eE
	}
	aA = ax
	aB = az + 1
eF:
	if aB <= aA {
		ax = aA
		ay = aB
		goto eC
	}
	goto E
eD:
	aA = az - 1
	aB = ay
	goto eF
eE:
	n = 1
	goto av
dJ:
	aG = aF - 1
	aH = aE
	goto dL
dK:
	n = 1
	goto av
dM:
	aI = *(*int32)(unsafe.Add(b, _consts[146]))
	hB = 0
	if base.B2i32(aI == hB)|base.B2i32(aI <= hB) != 0 {
		goto F
	}
	kn = *(*int32)(unsafe.Add(b, _consts[147]))
	aJ = aI - 1
	aK = 0
eG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(uint32(aJ+aK) >> 1)
	hC = kn + aL<<2
	ko = int32(*(*uint16)(unsafe.Add(b, uint32(hC))))
	if l1 < ko {
		goto eH
	}
	kp = int32(*(*uint16)(unsafe.Add(b, uint32(hC)+2)))
	if uint32(l1&65535) <= uint32(kp) {
		goto eI
	}
	aM = aJ
	aN = aL + 1
eJ:
	if aN <= aM {
		aJ = aM
		aK = aN
		goto eG
	}
	goto F
eH:
	aM = aL - 1
	aN = aK
	goto eJ
eI:
	o = 1
	goto aw
dO:
	aS = aR - 1
	aT = aQ
	goto dQ
dP:
	o = 1
	goto aw
dR:
	aU = *(*int32)(unsafe.Add(b, _consts[148]))
	hF = 0
	if base.B2i32(aU == hF)|base.B2i32(aU <= hF) != 0 {
		goto G
	}
	ku = *(*int32)(unsafe.Add(b, _consts[149]))
	aV = aU - 1
	aW = 0
eK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aX = int32(uint32(aV+aW) >> 1)
	hG = ku + aX<<2
	kv = int32(*(*uint16)(unsafe.Add(b, uint32(hG))))
	if l1 < kv {
		goto eL
	}
	kw = int32(*(*uint16)(unsafe.Add(b, uint32(hG)+2)))
	if uint32(l1&65535) <= uint32(kw) {
		goto eM
	}
	aY = aV
	aZ = aX + 1
eN:
	if aZ <= aY {
		aV = aY
		aW = aZ
		goto eK
	}
	goto G
eL:
	aY = aX - 1
	aZ = aW
	goto eN
eM:
	a6 = 1
	goto ax
dT:
	a4 = a3 - 1
	a5 = a2
	goto dV
dU:
	a6 = 1
	goto ax
dC:
	a7 = *(*int32)(unsafe.Add(b, _consts[150]))
	hJ = 0
	if base.B2i32(a7 == hJ)|base.B2i32(a7 <= hJ) != 0 {
		goto D
	}
	kB = *(*int32)(unsafe.Add(b, _consts[151]))
	a8 = a7 - 1
	a9 = 0
eO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(uint32(a8+a9) >> 1)
	hK = kB + ba<<2
	kC = int32(*(*uint16)(unsafe.Add(b, uint32(hK))))
	if l1 < kC {
		goto eP
	}
	kD = int32(*(*uint16)(unsafe.Add(b, uint32(hK)+2)))
	if uint32(l1&65535) <= uint32(kD) {
		goto eQ
	}
	bb = a8
	bc = ba + 1
eR:
	if bc <= bb {
		a8 = bb
		a9 = bc
		goto eO
	}
	goto D
eP:
	bb = ba - 1
	bc = a9
	goto eR
eQ:
	bj = 1
	goto au
dE:
	bh = bg - 1
	bi = bf
	goto dG
dF:
	bj = 1
	goto au
dx:
	bk = *(*int32)(unsafe.Add(b, _consts[152]))
	hN = 0
	if base.B2i32(bk == hN)|base.B2i32(bk <= hN) != 0 {
		goto C
	}
	kI = *(*int32)(unsafe.Add(b, _consts[153]))
	bl = bk - 1
	bm = 0
eS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = int32(uint32(bl+bm) >> 1)
	hO = kI + bn<<2
	kJ = int32(*(*uint16)(unsafe.Add(b, uint32(hO))))
	if l1 < kJ {
		goto eT
	}
	kK = int32(*(*uint16)(unsafe.Add(b, uint32(hO)+2)))
	if uint32(l1&65535) <= uint32(kK) {
		goto eU
	}
	bo = bl
	bp = bn + 1
eV:
	if bp <= bo {
		bl = bo
		bm = bp
		goto eS
	}
	goto C
eT:
	bo = bn - 1
	bp = bm
	goto eV
eU:
	bw = 1
	goto at
dz:
	bu = bt - 1
	bv = bs
	goto dB
dA:
	bw = 1
	goto at
ds:
	bx = *(*int32)(unsafe.Add(b, _consts[154]))
	hR = 0
	if base.B2i32(bx == hR)|base.B2i32(bx <= hR) != 0 {
		goto B
	}
	kP = *(*int32)(unsafe.Add(b, _consts[155]))
	by = bx - 1
	bz = 0
eW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(uint32(by+bz) >> 1)
	hS = kP + bA<<2
	kQ = int32(*(*uint16)(unsafe.Add(b, uint32(hS))))
	if l1 < kQ {
		goto eX
	}
	kR = int32(*(*uint16)(unsafe.Add(b, uint32(hS)+2)))
	if uint32(l1&65535) <= uint32(kR) {
		goto eY
	}
	bB = by
	bC = bA + 1
eZ:
	if bC <= bB {
		by = bB
		bz = bC
		goto eW
	}
	goto B
eX:
	bB = bA - 1
	bC = bz
	goto eZ
eY:
	bJ = 1
	goto as
du:
	bH = bG - 1
	bI = bF
	goto dw
dv:
	bJ = 1
	goto as
dn:
	bK = *(*int32)(unsafe.Add(b, _consts[156]))
	hV = 0
	if base.B2i32(bK == hV)|base.B2i32(bK <= hV) != 0 {
		goto A
	}
	kW = *(*int32)(unsafe.Add(b, _consts[157]))
	bL = bK - 1
	bM = 0
e0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = int32(uint32(bL+bM) >> 1)
	hW = kW + bN<<2
	kX = int32(*(*uint16)(unsafe.Add(b, uint32(hW))))
	if l1 < kX {
		goto e1
	}
	kY = int32(*(*uint16)(unsafe.Add(b, uint32(hW)+2)))
	if uint32(l1&65535) <= uint32(kY) {
		goto e2
	}
	bO = bL
	bP = bN + 1
e3:
	if bP <= bO {
		bL = bO
		bM = bP
		goto e0
	}
	goto A
e1:
	bO = bN - 1
	bP = bM
	goto e3
e2:
	bW = 1
	goto ar
dp:
	bU = bT - 1
	bV = bS
	goto dr
dq:
	bW = 1
	goto ar
di:
	bX = *(*int32)(unsafe.Add(b, _consts[158]))
	hZ = 0
	if base.B2i32(bX == hZ)|base.B2i32(bX <= hZ) != 0 {
		goto z
	}
	k3 = *(*int32)(unsafe.Add(b, _consts[159]))
	bY = bX - 1
	bZ = 0
e4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(uint32(bY+bZ) >> 1)
	h0 = k3 + b0<<2
	k4 = int32(*(*uint16)(unsafe.Add(b, uint32(h0))))
	if l1 < k4 {
		goto e5
	}
	k5 = int32(*(*uint16)(unsafe.Add(b, uint32(h0)+2)))
	if uint32(l1&65535) <= uint32(k5) {
		goto e6
	}
	b1 = bY
	b2 = b0 + 1
e7:
	if b2 <= b1 {
		bY = b1
		bZ = b2
		goto e4
	}
	goto z
e5:
	b1 = b0 - 1
	b2 = bZ
	goto e7
e6:
	b9 = 1
	goto aq
dk:
	b7 = b6 - 1
	b8 = b5
	goto dm
dl:
	b9 = 1
	goto aq
dd:
	ca = *(*int32)(unsafe.Add(b, _consts[160]))
	h3 = 0
	if base.B2i32(ca == h3)|base.B2i32(ca <= h3) != 0 {
		goto y
	}
	la = *(*int32)(unsafe.Add(b, _consts[161]))
	cb = ca - 1
	cc = 0
e8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = int32(uint32(cb+cc) >> 1)
	h4 = la + cd<<2
	lb = int32(*(*uint16)(unsafe.Add(b, uint32(h4))))
	if l1 < lb {
		goto e9
	}
	lc = int32(*(*uint16)(unsafe.Add(b, uint32(h4)+2)))
	if uint32(l1&65535) <= uint32(lc) {
		goto fa
	}
	ce = cb
	cf = cd + 1
fb:
	if cf <= ce {
		cb = ce
		cc = cf
		goto e8
	}
	goto y
e9:
	ce = cd - 1
	cf = cc
	goto fb
fa:
	cm = 1
	goto ap
df:
	ck = cj - 1
	cl = ci
	goto dh
dg:
	cm = 1
	goto ap
c8:
	cn = *(*int32)(unsafe.Add(b, _consts[162]))
	h7 = 0
	if base.B2i32(cn == h7)|base.B2i32(cn <= h7) != 0 {
		goto x
	}
	lh = *(*int32)(unsafe.Add(b, _consts[163]))
	co = cn - 1
	cp = 0
fc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(uint32(co+cp) >> 1)
	h8 = lh + cq<<2
	li = int32(*(*uint16)(unsafe.Add(b, uint32(h8))))
	if l1 < li {
		goto fd
	}
	lj = int32(*(*uint16)(unsafe.Add(b, uint32(h8)+2)))
	if uint32(l1&65535) <= uint32(lj) {
		goto fe
	}
	cr = co
	cs = cq + 1
ff:
	if cs <= cr {
		co = cr
		cp = cs
		goto fc
	}
	goto x
fd:
	cr = cq - 1
	cs = cp
	goto ff
fe:
	cz = 1
	goto ao
da:
	cx = cw - 1
	cy = cv
	goto dc
db:
	cz = 1
	goto ao
c3:
	cA = *(*int32)(unsafe.Add(b, _consts[164]))
	ib = 0
	if base.B2i32(cA == ib)|base.B2i32(cA <= ib) != 0 {
		goto w
	}
	lo = *(*int32)(unsafe.Add(b, _consts[165]))
	cB = cA - 1
	cC = 0
fg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cD = int32(uint32(cB+cC) >> 1)
	ic = lo + cD<<2
	lp = int32(*(*uint16)(unsafe.Add(b, uint32(ic))))
	if l1 < lp {
		goto fh
	}
	lq = int32(*(*uint16)(unsafe.Add(b, uint32(ic)+2)))
	if uint32(l1&65535) <= uint32(lq) {
		goto fi
	}
	cE = cB
	cF = cD + 1
fj:
	if cF <= cE {
		cB = cE
		cC = cF
		goto fg
	}
	goto w
fh:
	cE = cD - 1
	cF = cC
	goto fj
fi:
	cM = 1
	goto an
c5:
	cK = cJ - 1
	cL = cI
	goto c7
c6:
	cM = 1
	goto an
cY:
	cN = *(*int32)(unsafe.Add(b, _consts[166]))
	ig = 0
	if base.B2i32(cN == ig)|base.B2i32(cN <= ig) != 0 {
		goto v
	}
	lv = *(*int32)(unsafe.Add(b, _consts[167]))
	cO = cN - 1
	cP = 0
fk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cQ = int32(uint32(cO+cP) >> 1)
	ih = lv + cQ<<2
	lw = int32(*(*uint16)(unsafe.Add(b, uint32(ih))))
	if l1 < lw {
		goto fl
	}
	lx = int32(*(*uint16)(unsafe.Add(b, uint32(ih)+2)))
	if uint32(l1&65535) <= uint32(lx) {
		goto fm
	}
	cR = cO
	cS = cQ + 1
fn:
	if cS <= cR {
		cO = cR
		cP = cS
		goto fk
	}
	goto v
fl:
	cR = cQ - 1
	cS = cP
	goto fn
fm:
	cZ = 1
	goto am
c0:
	cX = cW - 1
	cY = cV
	goto c2
c1:
	cZ = 1
	goto am
cT:
	c0 = *(*int32)(unsafe.Add(b, _consts[168]))
	ik = 0
	if base.B2i32(c0 == ik)|base.B2i32(c0 <= ik) != 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(b, _consts[169]))
	c1 = c0 - 1
	c2 = 0
fo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c3 = int32(uint32(c1+c2) >> 1)
	il = lC + c3<<2
	lD = int32(*(*uint16)(unsafe.Add(b, uint32(il))))
	if l1 < lD {
		goto fp
	}
	lE = int32(*(*uint16)(unsafe.Add(b, uint32(il)+2)))
	if uint32(l1&65535) <= uint32(lE) {
		goto fq
	}
	c4 = c1
	c5 = c3 + 1
fr:
	if c5 <= c4 {
		c1 = c4
		c2 = c5
		goto fo
	}
	goto u
fp:
	c4 = c3 - 1
	c5 = c2
	goto fr
fq:
	dc = 1
	goto al
cV:
	da = c9 - 1
	db = c8
	goto cX
cW:
	dc = 1
	goto al
cO:
	dd = *(*int32)(unsafe.Add(b, _consts[142]))
	io = 0
	if base.B2i32(dd == io)|base.B2i32(dd <= io) != 0 {
		goto t
	}
	lJ = *(*int32)(unsafe.Add(b, _consts[143]))
	de = dd - 1
	df = 0
fs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dg = int32(uint32(de+df) >> 1)
	ip = lJ + dg<<2
	lK = int32(*(*uint16)(unsafe.Add(b, uint32(ip))))
	if l1 < lK {
		goto ft
	}
	lL = int32(*(*uint16)(unsafe.Add(b, uint32(ip)+2)))
	if uint32(l1&65535) <= uint32(lL) {
		goto fu
	}
	dh = de
	di = dg + 1
fv:
	if di <= dh {
		de = dh
		df = di
		goto fs
	}
	goto t
ft:
	dh = dg - 1
	di = df
	goto fv
fu:
	dp = 1
	goto ak
cQ:
	dn = dm - 1
	do = dl
	goto cS
cR:
	dp = 1
	goto ak
cJ:
	dq = *(*int32)(unsafe.Add(b, _consts[170]))
	it = 0
	if base.B2i32(dq == it)|base.B2i32(dq <= it) != 0 {
		goto s
	}
	lQ = *(*int32)(unsafe.Add(b, _consts[171]))
	dr = dq - 1
	ds = 0
fw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dt = int32(uint32(dr+ds) >> 1)
	iu = lQ + dt<<2
	lR = int32(*(*uint16)(unsafe.Add(b, uint32(iu))))
	if l1 < lR {
		goto fx
	}
	lS = int32(*(*uint16)(unsafe.Add(b, uint32(iu)+2)))
	if uint32(l1&65535) <= uint32(lS) {
		goto fy
	}
	du = dr
	dv = dt + 1
fz:
	if dv <= du {
		dr = du
		ds = dv
		goto fw
	}
	goto s
fx:
	du = dt - 1
	dv = ds
	goto fz
fy:
	dC = 1
	goto aj
cL:
	dA = dz - 1
	dB = dy
	goto cN
cM:
	dC = 1
	goto aj
cE:
	dD = *(*int32)(unsafe.Add(b, _consts[144]))
	ix = 0
	if base.B2i32(dD == ix)|base.B2i32(dD <= ix) != 0 {
		goto r
	}
	lX = *(*int32)(unsafe.Add(b, _consts[145]))
	dE = dD - 1
	dF = 0
fA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dG = int32(uint32(dE+dF) >> 1)
	iy = lX + dG<<2
	lY = int32(*(*uint16)(unsafe.Add(b, uint32(iy))))
	if l1 < lY {
		goto fB
	}
	lZ = int32(*(*uint16)(unsafe.Add(b, uint32(iy)+2)))
	if uint32(l1&65535) <= uint32(lZ) {
		goto fC
	}
	dH = dE
	dI = dG + 1
fD:
	if dI <= dH {
		dE = dH
		dF = dI
		goto fA
	}
	goto r
fB:
	dH = dG - 1
	dI = dF
	goto fD
fC:
	dP = 1
	goto ai
cG:
	dN = dM - 1
	dO = dL
	goto cI
cH:
	dP = 1
	goto ai
cA:
	iD = base.B2i32(uint32(iC) <= 21)
	goto cB
cC:
	iE = iB
	goto cD
cv:
	dQ = *(*int32)(unsafe.Add(b, _consts[172]))
	iF = 0
	if base.B2i32(dQ == iF)|base.B2i32(dQ <= iF) != 0 {
		goto q
	}
	l9 = *(*int32)(unsafe.Add(b, _consts[173]))
	dR = dQ - 1
	dS = 0
fE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dT = int32(uint32(dR+dS) >> 1)
	iG = l9 + dT<<2
	ma = int32(*(*uint16)(unsafe.Add(b, uint32(iG))))
	if l1 < ma {
		goto fF
	}
	mb = int32(*(*uint16)(unsafe.Add(b, uint32(iG)+2)))
	if uint32(l1&65535) <= uint32(mb) {
		goto fG
	}
	dU = dR
	dV = dT + 1
fH:
	if dV <= dU {
		dR = dU
		dS = dV
		goto fE
	}
	goto q
fF:
	dU = dT - 1
	dV = dS
	goto fH
fG:
	d2 = 1
	goto ah
cx:
	d0 = dZ - 1
	d1 = dY
	goto cz
cy:
	d2 = 1
	goto ah
cq:
	d3 = *(*int32)(unsafe.Add(b, _consts[174]))
	iJ = 0
	if base.B2i32(d3 == iJ)|base.B2i32(d3 <= iJ) != 0 {
		goto p
	}
	mg = *(*int32)(unsafe.Add(b, _consts[175]))
	d4 = d3 - 1
	d5 = 0
fI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = int32(uint32(d4+d5) >> 1)
	iK = mg + d6<<2
	mh = int32(*(*uint16)(unsafe.Add(b, uint32(iK))))
	if l1 < mh {
		goto fJ
	}
	mi = int32(*(*uint16)(unsafe.Add(b, uint32(iK)+2)))
	if uint32(l1&65535) <= uint32(mi) {
		goto fK
	}
	d7 = d4
	d8 = d6 + 1
fL:
	if d8 <= d7 {
		d4 = d7
		d5 = d8
		goto fI
	}
	goto p
fJ:
	d7 = d6 - 1
	d8 = d5
	goto fL
fK:
	ef = 1
	goto ag
cs:
	ed = ec - 1
	ee = eb
	goto cu
ct:
	ef = 1
	goto ag
cl:
	eg = *(*int32)(unsafe.Add(b, _consts[176]))
	iN = 0
	if base.B2i32(eg == iN)|base.B2i32(eg <= iN) != 0 {
		goto o
	}
	mn = *(*int32)(unsafe.Add(b, _consts[177]))
	eh = eg - 1
	ei = 0
fM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ej = int32(uint32(eh+ei) >> 1)
	iO = mn + ej<<2
	mo = int32(*(*uint16)(unsafe.Add(b, uint32(iO))))
	if l1 < mo {
		goto fN
	}
	mp = int32(*(*uint16)(unsafe.Add(b, uint32(iO)+2)))
	if uint32(l1&65535) <= uint32(mp) {
		goto fO
	}
	ek = eh
	el = ej + 1
fP:
	if el <= ek {
		eh = ek
		ei = el
		goto fM
	}
	goto o
fN:
	ek = ej - 1
	el = ei
	goto fP
fO:
	es = 1
	goto af
cn:
	eq = ep - 1
	er = eo
	goto cp
co:
	es = 1
	goto af
cf:
	eu = *(*int32)(unsafe.Add(b, _consts[178]))
	iT = 0
	if base.B2i32(eu == iT)|base.B2i32(eu <= iT) != 0 {
		goto n
	}
	mu = *(*int32)(unsafe.Add(b, _consts[179]))
	ev = eu - 1
	ew = 0
fQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ex = int32(uint32(ev+ew) >> 1)
	iU = mu + ex<<2
	mv = int32(*(*uint16)(unsafe.Add(b, uint32(iU))))
	if l1 < mv {
		goto fR
	}
	mw = int32(*(*uint16)(unsafe.Add(b, uint32(iU)+2)))
	if uint32(l1&65535) <= uint32(mw) {
		goto fS
	}
	ey = ev
	ez = ex + 1
fT:
	if ez <= ey {
		ev = ey
		ew = ez
		goto fQ
	}
	goto n
fR:
	ey = ex - 1
	ez = ew
	goto fT
fS:
	eG = 1
	goto ae
ch:
	eE = eD - 1
	eF = eC
	goto cj
ci:
	eG = 1
	goto ae
ca:
	eH = *(*int32)(unsafe.Add(b, _consts[146]))
	iX = 0
	if base.B2i32(eH == iX)|base.B2i32(eH <= iX) != 0 {
		goto m
	}
	mB = *(*int32)(unsafe.Add(b, _consts[147]))
	eI = eH - 1
	eJ = 0
fU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eK = int32(uint32(eI+eJ) >> 1)
	iY = mB + eK<<2
	mC = int32(*(*uint16)(unsafe.Add(b, uint32(iY))))
	if l1 < mC {
		goto fV
	}
	mD = int32(*(*uint16)(unsafe.Add(b, uint32(iY)+2)))
	if uint32(l1&65535) <= uint32(mD) {
		goto fW
	}
	eL = eI
	eM = eK + 1
fX:
	if eM <= eL {
		eI = eL
		eJ = eM
		goto fU
	}
	goto m
fV:
	eL = eK - 1
	eM = eJ
	goto fX
fW:
	eT = 1
	goto ad
cc:
	eR = eQ - 1
	eS = eP
	goto ce
cd:
	eT = 1
	goto ad
b8:
	if l1 == 32 {
		j = p
		goto d
	}
	if l1 != 160 {
		goto b9
	}
	j = p
	goto d
b3:
	eU = *(*int32)(unsafe.Add(b, _consts[180]))
	i1 = 0
	if base.B2i32(eU == i1)|base.B2i32(eU <= i1) != 0 {
		goto l
	}
	mI = *(*int32)(unsafe.Add(b, _consts[181]))
	eV = eU - 1
	eW = 0
fY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eX = int32(uint32(eV+eW) >> 1)
	i2 = mI + eX<<2
	mJ = int32(*(*uint16)(unsafe.Add(b, uint32(i2))))
	if l1 < mJ {
		goto fZ
	}
	mK = int32(*(*uint16)(unsafe.Add(b, uint32(i2)+2)))
	if uint32(l1&65535) <= uint32(mK) {
		goto f0
	}
	eY = eV
	eZ = eX + 1
f1:
	if eZ <= eY {
		eV = eY
		eW = eZ
		goto fY
	}
	goto l
fZ:
	eY = eX - 1
	eZ = eW
	goto f1
f0:
	e6 = 1
	goto ac
b5:
	e4 = e3 - 1
	e5 = e2
	goto b7
b6:
	e6 = 1
	goto ac
bY:
	e7 = *(*int32)(unsafe.Add(b, _consts[182]))
	i5 = 0
	if base.B2i32(e7 == i5)|base.B2i32(e7 <= i5) != 0 {
		goto k
	}
	mP = *(*int32)(unsafe.Add(b, _consts[183]))
	e8 = e7 - 1
	e9 = 0
f2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fa = int32(uint32(e8+e9) >> 1)
	i6 = mP + fa<<2
	mQ = int32(*(*uint16)(unsafe.Add(b, uint32(i6))))
	if l1 < mQ {
		goto f3
	}
	mR = int32(*(*uint16)(unsafe.Add(b, uint32(i6)+2)))
	if uint32(l1&65535) <= uint32(mR) {
		goto f4
	}
	fb = e8
	fc = fa + 1
f5:
	if fc <= fb {
		e8 = fb
		e9 = fc
		goto f2
	}
	goto k
f3:
	fb = fa - 1
	fc = e9
	goto f5
f4:
	fj = 1
	goto ab
b0:
	fh = fg - 1
	fi = ff
	goto b2
b1:
	fj = 1
	goto ab
bT:
	fk = *(*int32)(unsafe.Add(b, _consts[184]))
	i9 = 0
	if base.B2i32(fk == i9)|base.B2i32(fk <= i9) != 0 {
		goto j
	}
	mW = *(*int32)(unsafe.Add(b, _consts[185]))
	fl = fk - 1
	fm = 0
f6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fn = int32(uint32(fl+fm) >> 1)
	ja = mW + fn<<2
	mX = int32(*(*uint16)(unsafe.Add(b, uint32(ja))))
	if l1 < mX {
		goto f7
	}
	mY = int32(*(*uint16)(unsafe.Add(b, uint32(ja)+2)))
	if uint32(l1&65535) <= uint32(mY) {
		goto f8
	}
	fo = fl
	fp = fn + 1
f9:
	if fp <= fo {
		fl = fo
		fm = fp
		goto f6
	}
	goto j
f7:
	fo = fn - 1
	fp = fm
	goto f9
f8:
	fw = 1
	goto aa
bV:
	fu = ft - 1
	fv = fs
	goto bX
bW:
	fw = 1
	goto aa
bO:
	fx = *(*int32)(unsafe.Add(b, _consts[186]))
	jd = 0
	if base.B2i32(fx == jd)|base.B2i32(fx <= jd) != 0 {
		goto i
	}
	m3 = *(*int32)(unsafe.Add(b, _consts[187]))
	fy = fx - 1
	fz = 0
ga:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fA = int32(uint32(fy+fz) >> 1)
	je = m3 + fA<<2
	m4 = int32(*(*uint16)(unsafe.Add(b, uint32(je))))
	if l1 < m4 {
		goto gb
	}
	m5 = int32(*(*uint16)(unsafe.Add(b, uint32(je)+2)))
	if uint32(l1&65535) <= uint32(m5) {
		goto gc
	}
	fB = fy
	fC = fA + 1
gd:
	if fC <= fB {
		fy = fB
		fz = fC
		goto ga
	}
	goto i
gb:
	fB = fA - 1
	fC = fz
	goto gd
gc:
	fJ = 1
	goto Z
bQ:
	fH = fG - 1
	fI = fF
	goto bS
bR:
	fJ = 1
	goto Z
bJ:
	fK = *(*int32)(unsafe.Add(b, _consts[188]))
	jh = 0
	if base.B2i32(fK == jh)|base.B2i32(fK <= jh) != 0 {
		goto h
	}
	na = *(*int32)(unsafe.Add(b, _consts[189]))
	fL = fK - 1
	fM = 0
ge:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fN = int32(uint32(fL+fM) >> 1)
	ji = na + fN<<2
	nb = int32(*(*uint16)(unsafe.Add(b, uint32(ji))))
	if l1 < nb {
		goto gf
	}
	nc = int32(*(*uint16)(unsafe.Add(b, uint32(ji)+2)))
	if uint32(l1&65535) <= uint32(nc) {
		goto gg
	}
	fO = fL
	fP = fN + 1
gh:
	if fP <= fO {
		fL = fO
		fM = fP
		goto ge
	}
	goto h
gf:
	fO = fN - 1
	fP = fM
	goto gh
gg:
	fW = 1
	goto Y
bL:
	fU = fT - 1
	fV = fS
	goto bN
bM:
	fW = 1
	goto Y
bE:
	fX = *(*int32)(unsafe.Add(b, _consts[148]))
	jl = 0
	if base.B2i32(fX == jl)|base.B2i32(fX <= jl) != 0 {
		goto g
	}
	nh = *(*int32)(unsafe.Add(b, _consts[149]))
	fY = fX - 1
	fZ = 0
gi:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f0 = int32(uint32(fY+fZ) >> 1)
	jm = nh + f0<<2
	ni = int32(*(*uint16)(unsafe.Add(b, uint32(jm))))
	if l1 < ni {
		goto gj
	}
	nj = int32(*(*uint16)(unsafe.Add(b, uint32(jm)+2)))
	if uint32(l1&65535) <= uint32(nj) {
		goto gk
	}
	f1 = fY
	f2 = f0 + 1
gl:
	if f2 <= f1 {
		fY = f1
		fZ = f2
		goto gi
	}
	goto g
gj:
	f1 = f0 - 1
	f2 = fZ
	goto gl
gk:
	f9 = 1
	goto X
bG:
	f7 = f6 - 1
	f8 = f5
	goto bI
bH:
	f9 = 1
	goto X
bz:
	ga = *(*int32)(unsafe.Add(b, _consts[190]))
	jp = 0
	if base.B2i32(ga == jp)|base.B2i32(ga <= jp) != 0 {
		goto f
	}
	no = *(*int32)(unsafe.Add(b, _consts[191]))
	gb = ga - 1
	gc = 0
gm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gd = int32(uint32(gb+gc) >> 1)
	jq = no + gd<<2
	np = int32(*(*uint16)(unsafe.Add(b, uint32(jq))))
	if l1 < np {
		goto gn
	}
	nq = int32(*(*uint16)(unsafe.Add(b, uint32(jq)+2)))
	if uint32(l1&65535) <= uint32(nq) {
		goto gp
	}
	ge = gb
	gf = gd + 1
gq:
	if gf <= ge {
		gb = ge
		gc = gf
		goto gm
	}
	goto f
gn:
	ge = gd - 1
	gf = gc
	goto gq
gp:
	gm = 1
	goto W
bB:
	gk = gj - 1
	gl = gi
	goto bD
bC:
	gm = 1
	goto W
bs:
	nu = base.B2i32(r < 0)
	if r < 0 {
		goto gr
	}
	gx = gq + 1
gs:
	if r < 0 {
		goto gt
	}
	gy = gp
gu:
	if gx <= gy {
		gn = gx
		gp = gy
		goto bq
	}
	jD = -1
	goto by
gr:
	gx = gn
	goto gs
gt:
	gy = gq - 1
	goto gu
bt:
	gz = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[192])))
	jz = 0
	if base.B2i32(gz == jz)|base.B2i32(gz <= jz) != 0 {
		goto c
	}
	nv = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[193])))
	gA = gz - 1
	gB = 0
gv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gC = int32(uint32(gA+gB) >> 1)
	jA = nv + gC<<2
	nw = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	if l1 < nw {
		goto gw
	}
	nx = int32(*(*uint16)(unsafe.Add(b, uint32(jA)+2)))
	if uint32(l1&65535) <= uint32(nx) {
		goto gx
	}
	gD = gA
	gE = gC + 1
gy:
	if gE <= gD {
		gA = gD
		gB = gE
		goto gv
	}
	goto c
gw:
	gD = gC - 1
	gE = gB
	goto gy
gx:
	gL = 1
	goto V
bv:
	gJ = gI - 1
	gK = gH
	goto bx
bw:
	gL = 1
	goto V
bl:
	nB = 10401900
	if uint32(l1) <= 65535 {
		goto gz
	}
	gS = *(*int32)(unsafe.Add(b, _consts[194]))
	jH = 0
	if base.B2i32(gS == jH)|base.B2i32(gS <= jH) != 0 {
		goto L
	}
	nF = *(*int32)(unsafe.Add(b, _consts[195]))
	gT = gS - 1
	gU = 0
gA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gV = int32(uint32(gT+gU) >> 1)
	jI = nF + gV<<3
	nG = *(*int32)(unsafe.Add(b, uint32(jI)))
	if uint32(l1) < uint32(nG) {
		goto gB
	}
	nH = *(*int32)(unsafe.Add(b, uint32(jI)+4))
	if uint32(l1) <= uint32(nH) {
		goto gC
	}
	gW = gT
	gX = gV + 1
gD:
	if gX <= gW {
		gT = gW
		gU = gX
		goto gA
	}
L:
	gY = 0
aC:
	if gY != 0 {
		c = k
		d = e
		goto a
	}
	nI = 10402040
	if uint32(l1) <= 65535 {
		goto gE
	}
	g5 = *(*int32)(unsafe.Add(b, _consts[196]))
	jL = 0
	if base.B2i32(g5 == jL)|base.B2i32(g5 <= jL) != 0 {
		goto M
	}
	nM = *(*int32)(unsafe.Add(b, _consts[197]))
	g6 = g5 - 1
	g7 = 0
gF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g8 = int32(uint32(g6+g7) >> 1)
	jM = nM + g8<<3
	nN = *(*int32)(unsafe.Add(b, uint32(jM)))
	if uint32(l1) < uint32(nN) {
		goto gG
	}
	nO = *(*int32)(unsafe.Add(b, uint32(jM)+4))
	if uint32(l1) <= uint32(nO) {
		goto gH
	}
	g9 = g6
	ha = g8 + 1
gI:
	if ha <= g9 {
		g6 = g9
		g7 = ha
		goto gF
	}
M:
	hb = 0
aD:
	c = base.B2i32(hb != 0)
	d = e
	goto a
gz:
	gM = *(*int32)(unsafe.Add(b, _consts[198]))
	jF = 0
	if base.B2i32(gM == jF)|base.B2i32(gM <= jF) != 0 {
		goto L
	}
	nC = *(*int32)(unsafe.Add(b, _consts[199]))
	gN = gM - 1
	gO = 0
gJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gP = int32(uint32(gN+gO) >> 1)
	jG = nC + gP<<2
	nD = int32(*(*uint16)(unsafe.Add(b, uint32(jG))))
	if l1 < nD {
		goto gK
	}
	nE = int32(*(*uint16)(unsafe.Add(b, uint32(jG)+2)))
	if uint32(l1&65535) <= uint32(nE) {
		goto gL
	}
	gQ = gN
	gR = gP + 1
gM:
	if gR <= gQ {
		gN = gQ
		gO = gR
		goto gJ
	}
	goto L
gK:
	gQ = gP - 1
	gR = gO
	goto gM
gL:
	gY = 1
	goto aC
gB:
	gW = gV - 1
	gX = gU
	goto gD
gC:
	gY = 1
	goto aC
gE:
	gZ = *(*int32)(unsafe.Add(b, _consts[200]))
	jJ = 0
	if base.B2i32(gZ == jJ)|base.B2i32(gZ <= jJ) != 0 {
		goto M
	}
	nJ = *(*int32)(unsafe.Add(b, _consts[201]))
	g0 = gZ - 1
	g1 = 0
gN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g2 = int32(uint32(g0+g1) >> 1)
	jK = nJ + g2<<2
	nK = int32(*(*uint16)(unsafe.Add(b, uint32(jK))))
	if l1 < nK {
		goto gO
	}
	nL = int32(*(*uint16)(unsafe.Add(b, uint32(jK)+2)))
	if uint32(l1&65535) <= uint32(nL) {
		goto gP
	}
	g3 = g0
	g4 = g2 + 1
gQ:
	if g4 <= g3 {
		g0 = g3
		g1 = g4
		goto gN
	}
	goto M
gO:
	g3 = g2 - 1
	g4 = g1
	goto gQ
gP:
	hb = 1
	goto aD
gG:
	g9 = g8 - 1
	ha = g7
	goto gI
gH:
	hb = 1
	goto aD
}
func Fn5201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, c, d, aF, aG, h, aH, aI, aJ, aK, aL, aM, aN, S, aO, aP int32
	var i, aQ, aR, aS, aT, v, T, aU, aV, U, aW, aX, V, aY, aZ, W int32
	var a0, a1, a2, a3, w, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, X, bi, bj, bk, bl, bm, j, bn, q, bo, bp, bq, br int32
	var bs, bt, x, Y, bu, bv, Z, bw, bx, aa, by, bz, ab, bA, bB, bC int32
	var bD, bE, bF, bG, y, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, ac, ad, bT, bU, ae, l, bV, z, A, B, af, bW, ag, n, C int32
	var ah, D, E, F, G, ai, bX, aj, o, bY, ak, bZ, H, b0, al, b1 int32
	var b2, e, b3, b4, b5, b6, b7, b8, b9, ca, r, cb, cc, cd, ce, I int32
	var cf, cg, J, s, ch, am, an, ci, cj, ck, ao, cl, cm, cn, K, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, t, cG, cH, k, ap, L, N, aq, cI, ar, u, as, cJ, O, cK int32
	var cL, cM, cN, cO, cP, at, cQ, cR, cS, cT, cU, au, P, f, av, p int32
	var Q, cV, cW, aw, cX, R, ax, cY, cZ, ay, az, aA, c0, c1, aB, aC int32
	var c2, g, c3, c4, c5, aD, c6, c7 int32
	_, _, _ = cM, cT, c4
	aE = m.G0
	c = aE - 128
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn5385(m, l1, c+124)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d == 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if h == 0 {
		goto v
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bb != 120 {
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bc != 109 {
		goto e
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if bd != 108 {
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if be != 110 {
		goto e
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bf != 115 {
		goto e
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if bg != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bh != 0 {
		j = l2
		goto q
	}
	m.StepsLeft = b - 1
	X = Fn6065(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if X != 0 {
		j = X
		goto q
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bl = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, bk)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
c:
	m.G0 = c + 128
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
u:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto c
b:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if aD == 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[c6].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	e = Fn5410(m, b1, b2, d, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if e == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b5 == 0 {
		goto x
	}
	if l2 == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	r = Fn5404(m, ca, l2)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	if r == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
j:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cd == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ce == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if cf == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cg == 0 {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+64))
	if cw != 0 {
		goto A
	}
B:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	cz = Fn5366(m, l0+108, I, cy, e, l2)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cz & cB
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cC & -9
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 0
	goto i
v:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aH != 120 {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aI != 109 {
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aJ != 108 {
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aK != 110 {
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aL != 115 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aM != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN != 0 {
		i = l2
		goto r
	}
	m.StepsLeft = b - 1
	S = Fn6065(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if S != 0 {
		i = S
		goto r
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
r:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aQ == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	aR = Fn5150(m, i, c+120)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR < 0 {
		goto C
	}
D:
	v = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if v == 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if aV != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	U = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 100, 1, d, l2, U, U, 8740179, c+16)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+120))
	V = aX
G:
	m.StepsLeft = b - 1
	Fn5152(m, V)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	W = Fn5389(m, aZ, i, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if W == 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if a2 == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a3 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if a4 == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	a6 = Fn5368(m, l0+108, w, a5, l3, W, i)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = a6 & a8
g:
	if l2 == i {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
C:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	T = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 99, 1, d, l2, T, T, 8746310, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto s
F:
	V = v
	goto G
H:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto g
e:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bP = Fn5438(m, bO, h, c+120)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP < 0 {
		goto I
	}
J:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bS == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(bU)+44))
	if ae == 0 {
		goto i
	}
	l = ae
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if bV == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if d == z {
		goto M
	}
	if d == 0 {
		goto N
	}
	if z == 0 {
		goto O
	}
	A = d
	B = z
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if af != bW {
		goto Q
	}
	ag = 1
	if af != 0 {
		A = A + ag
		B = B + ag
		goto P
	}
	n = 1
l:
	if n == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if C != ah {
		goto R
	}
	ak = C
S:
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = d
	H = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 42, 3, d, H, H, H, 8744175, c+112)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bn == 0 {
		goto T
	}
U:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if bp == 0 {
		goto o
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bq == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	br = Fn5150(m, j, c+120)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br < 0 {
		goto V
	}
W:
	x = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if x == 0 {
		goto X
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if bv != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	Z = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 100, 1, d, l2, Z, Z, 8740179, c - -64)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aa = bx
Z:
	m.StepsLeft = b - 1
	Fn5152(m, aa)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
o:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	ab = Fn5389(m, bz, j, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bC = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, bB)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ab == 0 {
		goto aa
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bF == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bG == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if bH == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	bJ = Fn5368(m, l0+108, y, bI, l3, ab, l2)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bJ & bL
h:
	if l2 == j {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[bM].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
T:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 204, 2, d, q, q, q, 8732630, c+80)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	Y = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 99, 1, d, l2, Y, Y, 8746310, c+48)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto o
Y:
	aa = x
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto h
I:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto J
K:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = d
	ad = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 3, 201, 2, ac, d, ad, ad, 8744524, c+96)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto i
n:
	al = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if al != 0 {
		l = al
		goto L
	}
	goto i
M:
	n = 1
	goto l
N:
	n = 0
	goto l
O:
	n = 0
	goto l
Q:
	n = 0
	goto l
R:
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if D == E {
		goto ab
	}
	if D == 0 {
		goto ac
	}
	if E == 0 {
		goto ad
	}
	F = D
	G = E
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai != bX {
		goto af
	}
	aj = 1
	if ai != 0 {
		F = F + aj
		G = G + aj
		goto ae
	}
	o = 1
m:
	if o == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ak = bY
	goto S
ab:
	o = 1
	goto m
ac:
	o = 0
	goto m
ad:
	o = 0
	goto m
af:
	o = 0
	goto m
w:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
x:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	b7 = Fn5403(m, b6, e, l2, -1)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if 0 <= b7 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto j
y:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto j
k:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if cD&8 != 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+64))
	if cF != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cG != 3 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if cH != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)+40))
	ap = 8576362
	if l1 == ap {
		goto ag
	}
	if l1 == 0 {
		goto ah
	}
	L = l1
	N = ap
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aq != cI {
		goto aj
	}
	ar = 1
	if aq != 0 {
		L = L + ar
		N = N + ar
		goto ai
	}
	u = 1
p:
	if u != 0 {
		goto ak
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	at = Fn5351(m, cO, cP, e)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if at < 0 {
		goto al
	}
	if at != 0 {
		goto am
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = 0
	if e == f {
		g = f
		goto d
	}
	if au == 0 {
		goto an
	}
	p = au
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if Q == 0 {
		goto ap
	}
aq:
	if P == 0 {
		g = f
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cW == 13 {
		g = f
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aw != 0 {
		goto ar
	}
	R = 0
as:
	if Q == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	if ax == 0 {
		goto t
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	m.StepsLeft = b - 1
	ay = Fn5113(m, ax, cY, R, cZ)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		aC = ay
		goto at
	}
t:
	az = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if az == 0 {
		g = f
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
	if aA == 0 {
		g = f
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	m.StepsLeft = b - 1
	aB = Fn5113(m, aA, c0, R, c1)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		g = f
		goto d
	}
	aC = aB
at:
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	g = base.B2i32(uint32(c2-3) < 2)
d:
	if g == 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	c4 = Fn5355(m, l0+108, c3, k, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
z:
	J = l0 + 108
	m.StepsLeft = b - 1
	s = Fn6065(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	ao = Fn5364(m, J, an, am, l1, s)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ao == 0 {
		goto av
	}
	cm = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[cm].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	K = ao
aw:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	cq = Fn5366(m, J, co, cp, e, K)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cq & cs
	ct = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	m.T0[ct].(func(*base.Module, int32))(m, K)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
au:
	m.StepsLeft = b - 1
	ci = Fn5366(m, J, an, am, e, l2)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ci & ck
	goto b
av:
	K = s
	goto aw
A:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = cx | 8
	goto B
ag:
	u = 1
	goto p
ah:
	u = 0
	goto p
aj:
	u = 0
	goto p
ak:
	as = 1
	m.StepsLeft = b - 1
	cJ = Fn10729(m, k, as, as)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		goto ax
	}
ay:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cM = Fn5349(m, l0+108, cL, k, e)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	O = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 539, 2, k, O, O, O, 8741930, c+32)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ay
al:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
am:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cT = Fn5349(m, l0+108, cS, k, e)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
an:
	av = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if av == 0 {
		g = f
		goto d
	}
	p = av
	goto ao
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if cV == 0 {
		g = f
		goto d
	}
	goto aq
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	R = cX
	goto as
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	Fn6015(m, l0, 4, 522, 2, v, v, v, v, 8719647, f+32)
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
	al = Fn5382(m, l1, l2, ak, ak)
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
	Fn6013(m, l0)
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
	bH = Fn5415(m, ao, 0, n)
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
	Fn6013(m, l0)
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
	aj = Fn5510(m, bo, l2, l1)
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
	Fn6013(m, l0)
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
	cb = Fn6057(m, l0, c)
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
	a4 = 8509289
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
	cq = Fn5438(m, c, l2, Z)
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
	Fn6013(m, l0)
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
	cu = Fn5389(m, c, 0, l2)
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
	Fn6015(m, l0, 3, 201, 1, F, F, F, F, 8742838, f+16)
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
	bd = Fn5379(m, bc, c0)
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
	c3 = Fn5375(m, bc, c2)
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
	bK = *(*int32)(unsafe.Add(a, _consts[202]))
	if bK == 0 {
		c = d
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, _consts[203]))
	if bL == 0 {
		c = d
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, _consts[203]))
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
	an = Fn5022(m, l)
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
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[79]))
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
	bD = Fn5415(m, bC, 0, l)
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
	bF = Fn5414(m, ao, ap, l, ap)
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
	h = Fn5389(m, 0, as, o)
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
	Fn6013(m, l0)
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
	b0 = Fn5368(m, l0+108, W, c, l2, h, as)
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
	Fn5434(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5395(m, c)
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
	aT = Fn5504(m, ci, l2)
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
	Fn6013(m, l0)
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
	Fn6015(m, l0, 3, 201, 1, l2, E, E, E, 8742878, f)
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
	ai = Fn5382(m, cJ, G, a9, a9)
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
	cO = Fn5204(m, l0, ai, 0, cM, cN)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[79]))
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
	cV = Fn5204(m, l0, cS, G, cT, cU)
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
	a8 = Fn5510(m, cB, G, cC)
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
	cH = Fn5204(m, l0, a8, 0, cF, cG)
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
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
az:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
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
func Fn5403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn5123(m, 50)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[80]))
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 10465352
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 3
	b9 = *(*int32)(unsafe.Add(a, _consts[202]))
	if b9 == bh {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[203]))
	if ca == 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, _consts[203]))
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
	cd = Fn5125(m, f)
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
	Fn5126(m, f)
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
	Fn5400(m, W)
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
	Fn5126(m, f)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn5126(m, f)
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
	Fn5395(m, k)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5126(m, f)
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
	cf = *(*int32)(unsafe.Add(a, _consts[80]))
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
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 10465352
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3
	m.StepsLeft = b - 1
	bj = Fn5022(m, 8762000)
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
	ci = *(*int32)(unsafe.Add(a, _consts[202]))
	if ci == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, _consts[203]))
	if cj == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, _consts[203]))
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
	bZ = Fn5137(m, f, o)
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
	b1 = Fn5136(m, f, r, x-r)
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
	bo = Fn5136(m, f, u, g-u)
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
	p = Fn5021(m, af, F)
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
	a0 = Fn5112(m, aZ, p)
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
	a3 = Fn5112(m, a2, p)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		j = a3
		goto B
	}
f:
	m.StepsLeft = b - 1
	bw = Fn5176(m, p)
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
	v = Fn5404(m, l0, 0)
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
	bF = Fn5125(m, f)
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
	bH = Fn5403(m, l0, j, a6, -1)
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
	bK = *(*int32)(unsafe.Add(a, _consts[80]))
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
	ba = 12486676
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
	bR = *(*int32)(unsafe.Add(a, _consts[79]))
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
	bz = Fn5137(m, f, by)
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
	bM = *(*int32)(unsafe.Add(a, _consts[202]))
	if bM == a8 {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, _consts[203]))
	if bN == 0 {
		goto E
	}
	a9 = c
	ba = 12717928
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
	Fn5400(m, bk)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto G
	goto G
}
func Fn6080(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bt, bu, bv, bw, bx, by, bz, bA, y, bB, i, h, an, ao, ap int32
	var z, aq, ar, A, as, at, K, bC, au, av, bD, aw, bE, ax, L, N int32
	var O, bF, f, ay, az, bG, aA, P, Q, bH, aB, aC, aD, aE, R, bI int32
	var bJ, d, aF, aG, aH, bK, aI, aJ, bL, aK, bM, bN, bO, s, bP, aL int32
	var aM, bQ, bR, aN, S, B, T, aO, C, aP, aQ, D, aR, aS, aT, U int32
	var bS, t, aU, aV, bT, bU, j, aW, V, W, X, bV, Y, bW, aX, q int32
	var Z, bX, bY, E, bZ, aa, aY, aZ, a0, a1, b0, a2, b1, u, a3, b2 int32
	var b3, b4, b5, b6, F, b7, G, ab, a4, b8, e, a5, b9, a6, k, c int32
	var a7, a8, ca, ac, a9, ba, cb, bb, cc, cd, g, v, ce, ad, ae, af int32
	var w, cf, cg, ch, ci, ag, H, x, n, bc, cj, bd, ck, cl, cm, I int32
	var be, cn, co, cp, r, ah, cq, cr, J, cs, ai, bf, bg, bh, bi, ct int32
	var aj, bj, cu, bk, bl, bm, cv, bn, bo, cw, ak, al, cx, o, bp, cy int32
	var bq, cz, cA, am, cB, p, br, cC, bs, cD, cE, cF int32
	_, _, _ = by, b4, ce
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+52)))
	if bv&64 != 0 {
		y = l
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 249 < bw-bx {
		y = l
		goto i
	}
	m.StepsLeft = b - 1
	by = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = bA
i:
	bB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	i = y
	h = bB
	an = 0
	ao = bt
	ap = bu
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z != 10 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ax = h
	L = bE + 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = L
	O = ax + N
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bF == 10 {
		ax = O
		L = L + N
		goto u
	}
	h = O
	goto f
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = W
	b8 = m.G0
	e = b8 - 352
	m.G0 = e
	m.StepsLeft = b - 1
	a5 = Fn6024(m, l0, e+28)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if a5 == 2097152 {
		goto w
	}
	a6 = a5
x:
	k = 0
	c = a6
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(c == 38)|base.B2i32(c == 60) != 0 {
		goto c
	}
	if c <= 255 {
		goto z
	}
	if base.B2i32(uint32(c) < 55296)|base.B2i32(uint32(c-57344) < 8190) != 0 {
		goto j
	}
	if 1048576 <= uint32(c-65536) {
		goto c
	}
j:
	g = e + 32 + k
	v = 0
	if base.B2i32(g == v)|base.B2i32(c < v) != 0 {
		ag = v
		goto k
	}
	if 128 <= uint32(c) {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	ag = 1
k:
	H = ag
g:
	x = H + k
B:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cj == 10 {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = cl + 1
D:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bc + cm
	if x < 300 {
		goto E
	}
	I = 0
	be = e + 32
	*(*uint8)(unsafe.Add(a, uint32(be+x))) = uint8(I)
	m.StepsLeft = b - 1
	Fn6081(m, l0, be, x, I)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+52)))
	if cp&64 != 0 {
		aj = I
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if ah == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = cq - cr
	if uint32(J) < 81 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	ai = Fn5127(m, cs, J-80)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto F
	}
	bi = J
G:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	Fn5139(m, ct, r, bi)
	a = m.M
	b = m.StepsLeft
m:
	aj = I
l:
	m.StepsLeft = b - 1
	bj = Fn6024(m, l0, e+28)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if bj == 2097152 {
		goto H
	}
	bk = bj
I:
	k = aj
	c = bk
	goto y
J:
	f = i
	ay = z
	az = h
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aA = ay
	P = az
	Q = bG
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aA&255)+uint32(_consts[204]))))
	if bH != 0 {
		goto M
	}
	d = P
	aF = Q
N:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aG != 10 {
		goto O
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aN = d
	S = bR + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	T = aN + B
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aO == 10 {
		aN = T
		S = S + B
		goto P
	}
	aA = aO
	P = T
	Q = B
	goto L
t:
	if z == 32 {
		bD = *(*int32)(unsafe.Add(a, uint32(i)+32))
		aw = 1
		*(*int32)(unsafe.Add(a, uint32(i)+32)) = bD + aw
		h = h + aw
		goto f
	}
	if z != 60 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(h) <= uint32(aq) {
		goto b
	}
	ar = i + 16
	A = aq
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1000000000
	at = h - A
	if uint32(as) <= uint32(at) {
		goto R
	}
	K = at
S:
	*(*int32)(unsafe.Add(a, uint32(ar))) = A + K
	m.StepsLeft = b - 1
	Fn6081(m, l0, A, K, 1)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if uint32(av) < uint32(h) {
		ar = au + 16
		A = av
		goto Q
	}
	goto b
R:
	K = as
	goto S
h:
	aP = f + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if uint32(aQ) < uint32(d) {
		goto T
	}
	j = f
	aW = aP
	V = ao
	W = ap
U:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if X != 13 {
		goto V
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bV != 10 {
		goto n
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d + Y
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Y
	bW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bW + Y
	G = j
	ab = d + 2
W:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(31 < a4)|base.B2i32(uint32((a4-9)&255) < 2) != 0 {
		i = G
		h = ab
		an = C
		ao = V
		ap = W
		goto f
	}
	goto v
X:
	C = an
	goto h
M:
	aB = P
	aC = Q
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 1
	aE = aC + aD
	R = aB + aD
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[204]))))
	if bJ != 0 {
		aB = R
		aC = aE
		goto Y
	}
	d = R
	aF = aE
	goto N
O:
	if aG != 93 {
		goto X
	}
	aH = 1
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = bK - d
	if uint32(aI) < 2 {
		goto Z
	}
	aJ = 0
aa:
	if aJ != 0 {
		C = aH
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bL != 93 {
		s = f
		goto o
	}
	if uint32(aI) < 3 {
		goto ab
	}
	aK = 0
ac:
	if aK != 0 {
		C = aH
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bM != 62 {
		s = f
		goto o
	}
	m.StepsLeft = b - 1
	Fn6018(m, l0, 62, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = bO
o:
	bP = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bP + aL
	aM = d + aL
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	f = s
	ay = bQ
	az = aM
	goto K
Z:
	aJ = l1
	goto aa
ab:
	aK = l1
	goto ac
T:
	D = aQ
	aR = aP
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1000000000
	aT = d - D
	if uint32(aS) <= uint32(aT) {
		goto ae
	}
	U = aT
af:
	*(*int32)(unsafe.Add(a, uint32(aR))) = D + U
	m.StepsLeft = b - 1
	Fn6081(m, l0, D, U, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aU = t + 16
	aV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if uint32(aV) < uint32(d) {
		D = aV
		aR = aU
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(t)+32))
	j = t
	aW = aU
	V = bU
	W = bT
	goto U
ae:
	U = aS
	goto af
n:
	if C != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aX&64 != 0 {
		goto ag
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = bX - bY
	if uint32(E) < 81 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	m.StepsLeft = b - 1
	aa = Fn5127(m, bZ, E-80)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto ah
	}
	a1 = E
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	m.StepsLeft = b - 1
	Fn5139(m, b0, q, a1)
	a = m.M
	b = m.StepsLeft
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	u = a2
	a3 = b1
aj:
	if a3&64 != 0 {
		F = u
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if 249 < b2-b3 {
		F = u
		goto q
	}
	m.StepsLeft = b - 1
	b4 = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = b6
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	G = F
	ab = b7
	goto W
V:
	if base.B2i32(X == 38)|base.B2i32(X == 60) != 0 {
		goto b
	}
	goto n
ag:
	u = j
	a3 = aX
	goto aj
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(q)+36))
	aZ = aY + aa
	if uint32(aZ) < uint32(aY) {
		goto ak
	}
	a0 = aZ
al:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = a0
	a1 = E - aa
	goto ai
ak:
	a0 = -1
	goto al
w:
	a6 = 65533
	goto x
am:
	if k != 0 {
		goto an
	}
ao:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	if uint32(cw) <= uint32(bo) {
		goto d
	}
	if c <= 59 {
		goto ap
	}
	if base.B2i32(c == 60)|base.B2i32(c == 93) != 0 {
		goto d
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	am = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 9, 3, am, am, am, c, 8744928, e)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	br = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cC == 10 {
		goto aq
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = cE + 1
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = br + cF
d:
	m.G0 = e + 352
	goto b
c:
	goto am
e:
	*(*uint8)(unsafe.Add(a, uint32(e+32+k))) = uint8(c)
	x = k + 1
	goto B
as:
	if c == 93 {
		goto at
	}
	if 127 < uint32(c) {
		goto j
	}
	goto e
z:
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto au
	}
	a7 = 0
av:
	if a7 != 0 {
		goto e
	}
	if 31 < c {
		goto as
	}
	goto c
au:
	a7 = base.B2i32(uint32(c) <= 13)
	goto av
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	a9 = ca - ac
	if uint32(a9) < 2 {
		goto aw
	}
	ba = 0
ax:
	if ba != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if cb != 93 {
		goto e
	}
	if uint32(a9) < 3 {
		goto ay
	}
	bb = 0
az:
	if bb != 0 {
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if cc != 62 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6018(m, l0, 62, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto e
aw:
	ba = l1
	goto ax
ay:
	bb = l1
	goto az
A:
	ce = base.B2i32(uint32(c) < 2048)
	if uint32(c) < 2048 {
		goto aA
	}
	if uint32(c) < 65536 {
		goto aB
	}
	if 1114111 < uint32(c) {
		ag = 0
		goto k
	}
	ad = 240
	ae = 18
	af = 1
	w = 12
s:
	cf = ad | int32(uint32(c)>>(uint(ae)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cf)
	cg = int32(uint32(c)>>(uint(w)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cg)
	if uint32(c) < 2048 {
		goto aC
	}
	ch = int32(uint32(c)>>(uint(w-6)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ch)
	if af == 0 {
		goto aD
	}
	ci = int32(uint32(c)>>(uint(w-12)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(ci)
	H = g + 4 - g
	goto g
aA:
	ad = 192
	ae = 6
	af = v
	w = 0
	goto s
aB:
	ad = 224
	ae = 12
	af = v
	w = 6
	goto s
aC:
	H = g + 2 - g
	goto g
aD:
	H = g + 3 - g
	goto g
C:
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bd
	ck = *(*int32)(unsafe.Add(a, uint32(n)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ck + bd
	goto D
E:
	aj = x
	goto l
F:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+36))
	bg = bf + ai
	if uint32(bg) < uint32(bf) {
		goto aE
	}
	bh = bg
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = bh
	bi = J - ai
	goto G
aE:
	bh = -1
	goto aF
H:
	bk = 65533
	goto I
an:
	bl = e + 32
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(bl+k))) = uint8(bm)
	m.StepsLeft = b - 1
	Fn6081(m, l0, bl, k, bm)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto ao
aG:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if ak == 0 {
		goto r
	}
	if l1 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 9, 3, al, al, al, ak, 8745655, e+16)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cy == 10 {
		goto aH
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = cA + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bp + 1
	goto d
ap:
	if c == 0 {
		goto aG
	}
	if c != 38 {
		goto r
	}
	goto d
aH:
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bq
	cz = *(*int32)(unsafe.Add(a, uint32(o)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cz + bq
	goto aI
aq:
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bs
	cD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cD + bs
	goto ar
}
func Fn6140(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, c, ad, ae, af, ag, ah, ai, aj, ak, v, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, w, aX, aY, aZ, a0, a1, a2, a3, a4, x, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, y, bd, be, z, bf, A, g, bg, B, C, bh, D, bi int32
	var h, bj, E, bk, bl, F, bm, bn, bo, k, f, bp, d, bq, G, br int32
	var bs, bt, bu, bv, bw, H, I, bx, by, bz, bA, e, bB, J, bC, bD int32
	var bE, bF, bG, bH, K, L, bI, bJ, bK, bL, N, bM, bN, bO, bP, O int32
	var bQ, bR, bS, bT, l, n, o, p, P, Q, q, r, s, j, R, t int32
	var u, bU, bV, bW, i, bX, bY, bZ, S, b0, b1, b2, b3, b4, T, b5 int32
	var b6, U, b7, V int32
	var W, X, Y, Z, aa, ab int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, ag, aj, al, an, ap, ar, at, av, ax, az, aB, aD, aF, aH, aJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, aN, aP, aR, aT, aV, aX, aZ, a1, a3, a5, a7, a9, bt, bz, bE
	_, _, _, _, _, _ = bK, bO, bS, bY, b3, b7
	ac = m.G0
	c = ac - 528
	m.G0 = c
	m.StepsLeft = b - 1
	Fn6141(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ae = Fn400(m, 8633790, 14, 21504, 1, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ag = Fn402(m, 8633868, 21, 8670138, 1, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[205]))
	m.StepsLeft = b - 1
	aj = Fn402(m, 8633890, 21, ai, 1, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = 1
	m.StepsLeft = b - 1
	al = Fn400(m, 8630249, 14, v, v, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn400(m, 8617340, 12, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ap = Fn400(m, 8640932, 13, 8388608, 1, l1)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ar = Fn400(m, 8646640, 14, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	at = Fn400(m, 8628088, 14, 8, 1, l1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn400(m, 8645475, 15, 16, 1, l1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ax = Fn400(m, 8629547, 14, 32, 1, l1)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	az = Fn400(m, 8639641, 16, 64, 1, l1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aB = Fn400(m, 8627005, 15, 256, 1, l1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn400(m, 8644074, 15, 1024, 1, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aF = Fn400(m, 8634621, 14, 8192, 1, l1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aH = Fn400(m, 8647933, 14, 16384, 1, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn400(m, 8618586, 12, 2048, 1, l1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aL = Fn400(m, 8647109, 15, 128, 1, l1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aN = Fn400(m, 8618942, 14, 65536, 1, l1)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aP = Fn400(m, 8636067, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aR = Fn400(m, 8643934, 16, 524288, 1, l1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aT = Fn400(m, 8627387, 15, 4194304, 1, l1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn400(m, 8640043, 17, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	w = 1
	m.StepsLeft = b - 1
	aX = Fn400(m, 8641657, 20, w, w, l1)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aZ = Fn400(m, 8646368, 21, 8192, 1, l1)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a1 = Fn400(m, 8645026, 20, 4, 1, l1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a3 = Fn400(m, 8642237, 15, 0, 1, l1)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = 1
	m.StepsLeft = b - 1
	a5 = Fn400(m, 8639562, 18, x, x, l1)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a7 = Fn400(m, 8629245, 16, 2, 1, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn400(m, 8636447, 16, 3, 1, l1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, _consts[206]))
	m.StepsLeft = b - 1
	bc = Fn4501(m, bb, 8473773, 28)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, _consts[74]))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+336))
	z = 2
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	A = 0
	m.StepsLeft = b - 1
	g = Fn249(m, y+32, be, z, base.B2i32(bf != z), A, A)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[74]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+356))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = C
	bh = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bh&64 != 0 {
		goto g
	}
	D = 262
h:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = D
	bi = *(*int32)(unsafe.Add(a, uint32(B)+340))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bi
	m.StepsLeft = b - 1
	h = Fn4928(m, 72)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 210453397504
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	base.MemoryCopy(m, h+16, int32(8419582), int32(49))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+65)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	bk = *(*int32)(unsafe.Add(a, _consts[74]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bl
	F = c + 196
	base.MemoryFill(m, F, E, int32(332))
	bm = *(*int32)(unsafe.Add(a, _consts[207]))
	m.StepsLeft = b - 1
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, 8466760, 11, 1)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 10388308
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = bn
	m.StepsLeft = b - 1
	f = Fn760(m, F, k, k)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 0
	m.StepsLeft = b - 1
	d = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(G)
	br = int32(*(*uint8)(unsafe.Add(a, _consts[208])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bs
	W = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = W
	m.StepsLeft = b - 1
	bt = Fn771(m, f, d, c+176, 1, G, c+40)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bv&64 != 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	H = bw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
b:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = I
	X = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = X
	bx = *(*int32)(unsafe.Add(a, _consts[74]))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	m.StepsLeft = b - 1
	bz = Fn771(m, f, by, c+152, 1, I, c+32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	m.StepsLeft = b - 1
	e = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(J)
	bC = int32(*(*uint16)(unsafe.Add(a, _consts[210])))
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bD
	Y = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	m.StepsLeft = b - 1
	bE = Fn771(m, f, e, c+128, 1, J, c+24)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bG&64 != 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	K = bH - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
c:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = L
	Z = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = Z
	bI = *(*int32)(unsafe.Add(a, _consts[74]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	m.StepsLeft = b - 1
	bK = Fn771(m, f, bJ, c+104, 1, L, c+16)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = N
	aa = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aa
	bM = *(*int32)(unsafe.Add(a, _consts[74]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	m.StepsLeft = b - 1
	bO = Fn771(m, f, bN, c+80, 1, N, c+8)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	ab = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ab
	bQ = *(*int32)(unsafe.Add(a, _consts[74]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	m.StepsLeft = b - 1
	bS = Fn771(m, f, bR, c+56, 1, O, c)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[212])) = f
	l = *(*int32)(unsafe.Add(a, _consts[213]))
	if l == 0 {
		goto d
	}
	n = 10467536
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(p == 0)|base.B2i32(p != P) != 0 {
		t = p
		u = P
		goto e
	}
	Q = 1
	q = l + Q
	r = o + Q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == 0 {
		t = j
		u = s
		goto e
	}
	R = 1
	if j == s {
		q = q + R
		r = r + R
		goto j
	}
	t = j
	u = s
e:
	if t-u != 0 {
		n = n + 4
		goto i
	}
	bU = 1
	*(*uint8)(unsafe.Add(a, _consts[214])) = uint8(bU)
f:
	*(*int32)(unsafe.Add(a, _consts[215])) = 0
	*(*int32)(unsafe.Add(a, _consts[216])) = 3024
	*(*int32)(unsafe.Add(a, _consts[217])) = 3025
	*(*int32)(unsafe.Add(a, _consts[218])) = 3026
k:
	bW = m.G0
	i = bW - 16
	m.G0 = i
	bX = *(*int32)(unsafe.Add(a, _consts[219]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(i))) = 10466976
	m.StepsLeft = b - 1
	bY = Fn4548(m, 12710360, bX, i)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[220]))
	m.StepsLeft = b - 1
	b0 = Fn10596(m, S)
	a = m.M
	b = m.StepsLeft
	b1 = *(*int32)(unsafe.Add(a, _consts[219]))
	b2 = *(*int32)(unsafe.Add(a, _consts[221]))
	m.StepsLeft = b - 1
	b3 = Fn400(m, S, b0, b1, 1, b2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn408(m, 8617115, 15)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 == 0 {
		b6 = *(*int32)(unsafe.Add(a, uint32(T)))
		U = 1
		*(*int32)(unsafe.Add(a, uint32(T))) = b6 + U
		b7 = 11760648
		V = *(*int32)(unsafe.Add(a, _consts[219]))
		*(*int32)(unsafe.Add(a, _consts[219])) = V + U
		m.G0 = i + 16
		*(*int32)(unsafe.Add(a, _consts[222])) = V
		m.G0 = c + 528
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
g:
	D = 6
	goto h
d:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[214])))
	if bV == 0 {
		goto k
	}
	goto f
	goto f
}
func Fn6306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	ad = Fn6264(m, ac, l0)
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
	*(*int32)(unsafe.Add(a, _consts[223])) = af
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[224])))
	Q = aX + 1
	if ag|base.B2i32(32 < uint32(Q)) == af {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, _consts[225]))
	m.StepsLeft = b - 1
	ah = Fn6249(m, a1, a2)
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
	*(*int32)(unsafe.Add(a, _consts[223])) = 1
	ab = 0
j:
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(ag)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	a8 = Fn6253(m, a5, r, a6, 0, (a4^-1)<<11&1073741824, l, a7)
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
	ap = Fn4508(m, i+base.B2i32(ao != 0))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	m.StepsLeft = b - 1
	bf = Fn6266(m, ap, r, s, ae, Q, i, ao, l6)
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
	bi = Fn3203(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, aq)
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
	Fn4466(m, aB, 8688021, e)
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
	*(*uint8)(unsafe.Add(a, _consts[224])) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, _consts[227]))
	l = a0
	goto i
c:
	cd = *(*int32)(unsafe.Add(a, _consts[227]))
	if l == cd {
		ab = p
		goto j
	}
	m.StepsLeft = b - 1
	Fn6250(m, l)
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
	Fn4930(m, x)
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
	*(*int32)(unsafe.Add(a, _consts[223])) = P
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
	E = Fn4983(m, f, 1, n, 24)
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
	Fn10345(m, ak, 8, 8445609, ak)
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
	bW = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	bX = Fn6253(m, bV, r, aM, aN, 1073741824, l, bW)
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
	*(*int32)(unsafe.Add(a, _consts[223])) = 1
	x = c
	goto k
C:
	m.StepsLeft = b - 1
	Fn4647(m, q+-32)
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
	Fn4647(m, q+-16)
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
	bm = Fn4668(m, q+-16)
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
	Fn4930(m, d)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[226]))
	m.StepsLeft = b - 1
	N = Fn6253(m, bO, r, bP, h, -1073741816, l, bQ)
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
	Fn4466(m, 1, 8688021, q+-48)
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
	u = Fn4995(m, c, 1, j, 24)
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
	C = Fn4990(m, j&-8+24)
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
	Fn4930(m, d)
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
	Fn4930(m, d)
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
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
r:
	m.StepsLeft = b - 1
	v = Fn4990(m, j&-8+24)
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
	Fn10608(m, c)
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
	w = Fn4978(m, n&-8+24)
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
func Fn6323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bE, K, bF, C, bG, ab, bH, bI, bJ, bK, bL, bM, ac, ad, D, bN int32
	var ae, L, bO, af, N, bP, ag, ah, ai, E, aj, ak, l, al, bQ, bR int32
	var bS, bT, F, n, am, s, t, G, an, bU, bV, bW, bX, bY, bZ, y int32
	var o, ao, ap, b0, p, b1, aq, ar, b2, b3, as, at, b4, b5, au, av int32
	var b6, b7, aw, ax, b8, b9, ay, az, ca, cb, aA, aB, cc, cd, aC, aD int32
	var ce, cf, q, aE, z, cg, ch, r, u, v, aF, aG, H, O, ci, P int32
	var aH, A, cj, ck, cl, Q, aI, cm, cn, aJ, co, aK, cp, aL, cq, cr int32
	var R, aM, cs, aN, ct, cu, cv, B, aO, aP, aQ, cw, aR, cx, cy, cz int32
	var cA, cB, cC, cD, cE, w, S, aS, I, cF, T, aT, cG, U, aU, cH int32
	var cI, aV, aW, x, cJ, aX, aY, cK, aZ, cL, a0, cM, cN, cO, cP, a1 int32
	var cQ, cR, cS, V, cT, a2, a3, cU, cV, cW, W, X, cX, a4, cY, i int32
	var c, a5, a6, a7, cZ, c0, a8, c1, c2, a9, ba, c3, c4, c5, c6, bb int32
	var bc, bd, f, c7, c8, c9, da, db, dc, be, dd, de, df, bf, J, bg int32
	var Y, dg, bh, dh, j, d, bi, bj, bk, di, dj, bl, dk, dl, bm, bn int32
	var dm, dn, do, dp, bo, bp, bq, g, dq, dr, ds, dt, du, dv, br, dw int32
	var dx, dy, bs, dz, dA, dB, Z, dC, bt, dD, k, e, bu, bv, bw, dE int32
	var dF, bx, dG, dH, by, bz, dI, dJ, dK, dL, bA, bB, bC, h, dM, dN int32
	var dO, dP, dQ, dR, bD, dS, dT, dU, aa int32
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(bE) <= 261 {
		goto l
	}
m:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = 1
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+C+2))))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ac = bI & int32(int64(bK)^int64(bL<<(uint(bM)%32)))
	ad = bH + ac<<(uint(ab)%32)
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(bF+C&bG<<(uint(ab)%32)))) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ac
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(C)
	if D == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bN-262) < uint32(C-D) {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(L) < uint32(bO) {
		goto n
	}
	af = int32(uint32(ae) >> 2)
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ag = N - bP + 262
	if uint32(ag) <= uint32(N) {
		goto p
	}
	ah = 0
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ai) < uint32(E) {
		goto r
	}
	aj = E
s:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = ak + N
	al = L + l
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(al-1))))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = D
	n = L
	am = af
	s = bQ
	t = bR
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + ak
	an = G + n
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bU != s {
		r = n
		u = s
		v = t
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(an-1))))
	if bV != t {
		r = n
		u = s
		v = t
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bW != bX {
		r = n
		u = s
		v = t
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bY != bZ {
		r = n
		u = s
		v = t
		goto b
	}
	y = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = y + l
	ao = 3
	ap = o + ao
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	p = y + G
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+ao))))
	if b0 != b1 {
		q = ap
		goto a
	}
	aq = 4
	ar = o + aq
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(p+aq))))
	if b2 != b3 {
		q = ar
		goto a
	}
	as = 5
	at = o + as
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+as))))
	if b4 != b5 {
		q = at
		goto a
	}
	au = 6
	av = o + au
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+au))))
	if b6 != b7 {
		q = av
		goto a
	}
	aw = 7
	ax = o + aw
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+aw))))
	if b8 != b9 {
		q = ax
		goto a
	}
	ay = 8
	az = o + ay
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p+ay))))
	if ca != cb {
		q = az
		goto a
	}
	aA = 9
	aB = o + aA
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p+aA))))
	if cc != cd {
		q = aB
		goto a
	}
	aC = y + 8
	aD = 10
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(o+aD))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(p+aD))))
	if ce == cf {
		goto v
	}
w:
	q = aC + l + 2
a:
	aE = q - (l + 258)
	z = aE + 258
	if z <= n {
		r = n
		u = s
		v = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = F
	if aj <= z {
		goto x
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z+l))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aE+l+257))))
	r = z
	u = cg
	v = ch
b:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bT+F&bS<<1))))
	if uint32(aF) <= uint32(ah) {
		H = r
		goto f
	}
	aG = am - 1
	if aG != 0 {
		F = aF
		n = r
		am = aG
		s = u
		t = v
		goto t
	}
	H = r
f:
	if uint32(H) < uint32(E) {
		goto y
	}
	O = E
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = O
	P = O
A:
	if 3 <= uint32(P) {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(cH+cI))))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228]))) = aW + x
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[229])))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+cJ))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228]))) = aY + x
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[229])))
	*(*uint8)(unsafe.Add(a, uint32(aY+cK))) = uint8(aX)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228]))) = aZ + x
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[229])))
	*(*uint8)(unsafe.Add(a, uint32(aZ+cL))) = uint8(aV)
	a0 = l0 + 148 + aV<<2
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	cN = cM + x
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cO - x
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a1 = cP + x
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a1
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[230])))
	if cQ != cR {
		goto c
	}
	W = a1
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= X {
		goto C
	}
	a4 = 0
D:
	m.StepsLeft = b - 1
	Fn6312(m, l0, a4, W-X, 0)
	a = m.M
	b = m.StepsLeft
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cY
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	if a5 == 16 {
		goto E
	}
	if a5 < 8 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(ba+c3))) = uint8(c4)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[233]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))) = uint16(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	bb = c6 - 8
G:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231]))) = bb
F:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(bc) < uint32(bd) {
		goto H
	}
	f = bd
I:
	if f == 0 {
		goto h
	}
	if f != 0 {
		goto J
	}
K:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c9 + f
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = da + f
	db = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = db + f
	dc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dc - f
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = be - f
	if be != f {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dd
h:
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+16))
	if df != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
L:
	bf = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(bf) <= uint32(J) {
		goto M
	}
	bg = J
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[234]))) = bg
	if l1 == 4 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	if dB == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= Z {
		goto P
	}
	bt = 0
Q:
	m.StepsLeft = b - 1
	Fn6312(m, l0, bt, J-Z, 0)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dD
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	if bu == 16 {
		goto R
	}
	if bu < 8 {
		goto S
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bz + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(bz+dI))) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[233]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	bA = dL - 8
T:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231]))) = bA
S:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(bB) < uint32(bC) {
		goto U
	}
	h = bC
V:
	if h == 0 {
		goto j
	}
	if h != 0 {
		goto W
	}
X:
	dO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dO + h
	dP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dP + h
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dQ + h
	dR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dR - h
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bD - h
	if bD != h {
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dS
j:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	if dU != 0 {
		goto i
	}
	m.StepsLeft = b
	return 0
d:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	P = ci
	goto A
l:
	m.StepsLeft = b - 1
	Fn6319(m, l0)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1|base.B2i32(262 <= uint32(K)) == 0 {
		goto Y
	}
	if K == 0 {
		goto L
	}
	if uint32(K) < 3 {
		goto d
	}
	goto m
Y:
	m.StepsLeft = b
	return 0
n:
	af = ae
	goto o
p:
	ah = ag
	goto q
r:
	aj = ai
	goto s
v:
	if uint32(y+2) < 250 {
		y = aC
		goto u
	}
	goto w
x:
	H = z
	goto f
y:
	O = H
	goto z
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	V = cS + B
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = V
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = cT + V
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a3
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a2+1))))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cU & int32(int64(cV)^int64(a3<<(uint(cW)%32)))
	if aP != aQ {
		goto c
	}
	W = V
	goto g
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228]))) = aH + A
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[229])))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = ck - cl
	*(*uint8)(unsafe.Add(a, uint32(aH+cj))) = uint8(Q)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228]))) = aI + A
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[229])))
	cn = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aI+cm))) = uint8(cn)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228]))) = aJ + A
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[229])))
	aK = P - 3
	*(*uint8)(unsafe.Add(a, uint32(aJ+co))) = uint8(aK)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aK&255)+uint32(_consts[235]))))
	aL = l0 + 1176 + cp<<2
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	cr = cq + A
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(cr)
	R = (Q - A) & 65535
	if uint32(R) < 256 {
		goto aa
	}
	aM = int32(uint32(R)>>7) + 10602880
ab:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	aN = l0 + 2440 + cs<<2
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	cu = ct + 1
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aO = cv - B
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[230])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[228])))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if base.B2i32(uint32(aO) < 3)|base.B2i32(uint32(cw) < uint32(B)) != 0 {
		goto Z
	}
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B - aR
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	w = cx + aR
	S = B - 2
	aS = cy
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	I = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(w+cD+2))))
	T = int32(int64(cF)^int64(aS<<(uint(cE)%32))) & cC
	aT = cB + T<<(uint(I)%32)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	*(*uint16)(unsafe.Add(a, uint32(cA+w&cz<<(uint(I)%32)))) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = T
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(w)
	U = w + I
	aU = S - I
	if aU != -1 {
		w = U
		S = aU
		aS = T
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	if aP != aQ {
		goto c
	}
	W = U
	goto g
aa:
	aM = R + 10602624
	goto ab
C:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a4 = cX + X
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6 + a7
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(a6+cZ))) = uint8(c0)
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a8 + a7
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[233]))))
	*(*uint8)(unsafe.Add(a, uint32(a8+c1))) = uint8(c2)
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))) = uint16(a9)
	bb = a9
	goto G
H:
	f = bc
	goto I
J:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, c7, c8, f)
	goto K
M:
	bg = bf
	goto N
e:
	m.StepsLeft = b
	return aa
O:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= Y {
		goto ad
	}
	bh = 0
ae:
	m.StepsLeft = b - 1
	Fn6312(m, l0, bh, J-Y, 1)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dh
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	if bi == 16 {
		goto af
	}
	if bi < 8 {
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bn + 1
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(bn+dm))) = uint8(dn)
	do = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[233]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[232]))) = uint16(do)
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	bo = dp - 8
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231]))) = bo
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bp) < uint32(bq) {
		goto ai
	}
	g = bq
aj:
	if g == 0 {
		goto k
	}
	if g != 0 {
		goto ak
	}
al:
	ds = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ds + g
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dt + g
	du = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = du + g
	dv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dv - g
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = br - g
	if br != g {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dw
k:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	if dy == 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return 3
ad:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = dg + Y
	goto ae
af:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj + bk
	di = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(bj+di))) = uint8(dj)
	bl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bl + bk
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[233]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+dk))) = uint8(dl)
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[232]))) = uint16(bm)
	bo = bm
	goto ah
ai:
	g = bp
	goto aj
ak:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, dq, dr, g)
	goto al
am:
	bs = 2
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dz != 0 {
		aa = bs
		goto e
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dA != 0 {
		aa = bs
		goto e
	}
	goto an
i:
	aa = 1
	goto e
P:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bt = dC + Z
	goto Q
R:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bv + bw
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))))
	*(*uint8)(unsafe.Add(a, uint32(bv+dE))) = uint8(dF)
	bx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bx + bw
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[233]))))
	*(*uint8)(unsafe.Add(a, uint32(bx+dG))) = uint8(dH)
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))) = uint16(by)
	bA = by
	goto T
U:
	h = bB
	goto V
W:
	dM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, dM, dN, h)
	goto X
}
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, cE, e, p, ar, bk, cF, cG, cH, bl, cI, cJ, bm, cK, cL, cM int32
	var bn, bo, bp, bq, c, cN, d, as, f, x, t, at, cO, br, au, aS int32
	var av, cP, bs, aw, aT, ax, cQ, aU, ay, aV, az, cR, bt, bu, y, z int32
	var W, cS, aA, aW, cT, bv, bw, bx, by, aX, bz, aY, F, G, aB, bA int32
	var cU, bB, bC, l, q, aC, cV, cW, H, bD, I, cX, cY, aZ, cZ, bE int32
	var J, c0, c1, c2, c3, bF, bG, bH, bI, c4, a0, aD, h, a1, a2, bJ int32
	var bK, aE, X, bL, bM, n, a3, bN, i, a4, bO, bP, Y, c5, bQ, A int32
	var aF, aG, Z, c6, a5, K, bR, bS, bT, bU, L, g, B, bV, aa, aH int32
	var c7, c8, c9, bW, da, bX, N, db, dc, dd, de, a6, df, ab, bY, O int32
	var dg, dh, di, dj, dk, bZ, P, dl, dm, dn, do, b0, Q, dp, dq, dr int32
	var ds, r, a7, ac, b1, b2, R, dt, du, dv, dw, ad, dx, b3, ae, dy int32
	var af, dz, b4, j, b5, b6, ag, dA, dB, u, ah, b7, ai, aj, aI, b8 int32
	var a8, dC, dD, b9, S, dE, dF, dG, dH, a9, dI, dJ, ba, dK, ca, bb int32
	var T, cb, cc, cd, aJ, ce, aK, ak, cf, o, bc, cg, k, bd, ch, ci int32
	var al, dL, cj, C, aL, aM, am, dM, be, U, ck, cl, cm, cn, V, v int32
	var dN, w, an, co, cp, dO, bf, dP, aN, bg, cq, aO, dQ, cr, cs, bh int32
	var D, aP, E, ct, cu, dR, cv, dS, dT, dU, dV, cw, dW, dX, ao, bi int32
	var cx, cy, dY, dZ, aQ, d0, ap, d1, d2, cz, s, aq, d3, d4, cA, cB int32
	var d5, d6, bj, d7, cC, cD int32
	aR = 0
	cE = m.G0
	e = cE - 32
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 3 <= uint32(ar) {
		goto P
	}
	if ar != 2 {
		goto j
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bl = cH
Q:
	switch bl&255 - 254 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
j:
	if e != 0 {
		goto T
	}
	bo = 9
U:
	if bo == 0 {
		goto V
	}
W:
	cz = 10328920
X:
	s = cz
	aq = 0
r:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3 + aq
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d4 - aq
	*(*int32)(unsafe.Add(a, uint32(l2)+92)) = s
	cA = l2 + 4192
	if s != 0 {
		goto Y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if d5 == 0 {
		goto u
	}
Z:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if d6 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = 10784332
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	d7 = base.B2i32(s == bj)
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(d7)
	if s == bj {
		goto aa
	}
	cC = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cC
	if s == bj {
		goto ac
	}
	cD = cA
ad:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cD
	m.G0 = e + 32
	m.StepsLeft = b
	return
P:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bk != 239 {
		bl = bk
		goto Q
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cF != 187 {
		goto j
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if cG != 191 {
		goto j
	}
	s = 10328920
	aq = 3
	goto r
S:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cJ != 254 {
		goto j
	}
	s = 10328896
	aq = 2
	goto r
R:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cI != 255 {
		goto j
	}
	s = 10328872
	aq = 2
	goto r
T:
	m.StepsLeft = b - 1
	bm = Fn2362(m, e, 12, 8)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto d
	}
	if bm != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	cL = Fn2362(m, e+16, 12, 8)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto d
	}
	bn = cL
af:
	bo = bn
	goto U
d:
	m.StepsLeft = b
	return
ae:
	bn = bm
	goto af
V:
	bp = 1024
	if uint32(bp) <= uint32(ar) {
		goto ag
	}
	bq = ar
ah:
	c = p + bq
	cN = m.G0
	d = cN - 32
	m.G0 = d
	as = e + 16
	f = p
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 0
	if uint32(c) <= uint32(f) {
		w = x
		goto c
	}
	t = c - f
	at = 0
	if base.B2i32(f&3 == at)|base.B2i32(t == at) == at {
		goto ai
	}
	y = f
	z = t
	W = base.B2i32(t != at)
m:
	if W == 0 {
		goto v
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(60 == cS)|base.B2i32(uint32(z) < 4) == 0 {
		goto aj
	}
	bz = y
	aY = z
ak:
	if aY == 0 {
		goto v
	}
	F = bz
	G = aY
k:
	aB = F
	bA = G
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if 60 == cU {
		goto am
	}
	bB = 1
	bC = bA - bB
	if bC != 0 {
		aB = aB + bB
		bA = bC
		goto al
	}
v:
	l = 0
an:
	if l == 0 {
		w = x
		goto c
	}
	q = l + 1
	if q == c {
		w = x
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aC == 63 {
		an = q
		goto n
	}
	if aC != 47 {
		goto ao
	}
	if uint32(c) < uint32(l+5) {
		w = x
		goto c
	}
	aZ = l + 2
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 25 < uint32((cZ&223-65)&255) {
		an = aZ
		goto n
	}
	bb = aZ
w:
	T = bb
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(T) {
		w = x
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cc = cb - 9
	cd = 0
	if base.B2i32(23 < uint32(cc))|base.B2i32(int32(1)<<(uint(cc)%32)&8388635 == cd) == cd {
		goto aq
	}
	if cb != 62 {
		goto ar
	}
	f = T + 1
	goto b
o:
	m.StepsLeft = b - 1
	Fn7485(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto d
	}
	goto W
as:
	if w != 0 {
		goto o
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dO == 0 {
		goto o
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bf == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dP - aN
	if bg == 0 {
		ap = aR
		goto p
	}
	cq = aN + bg
	aO = aN
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cr = dQ - 9
	cs = 0
	if base.B2i32(23 < uint32(cr))|base.B2i32(int32(1)<<(uint(cr)%32)&8388635 == cs) == cs {
		goto au
	}
	D = aO
av:
	aP = cq
	E = aN + bg - D
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aP) <= uint32(D) {
		goto x
	}
	ct = 1
	cu = aP - ct
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cv = dR - 9
	if base.B2i32(23 < uint32(cv))|base.B2i32(ct<<(uint(cv)%32)&8388635 == 0) != 0 {
		goto x
	}
	aP = cu
	E = E - 1
	goto aw
ag:
	bq = bp
	goto ah
n:
	m.StepsLeft = b - 1
	co = Fn10582(m, an, 62, c-an)
	a = m.M
	b = m.StepsLeft
	if co != 0 {
		goto ax
	}
	cp = c
ay:
	f = cp
	goto b
c:
	m.G0 = d + 32
	goto as
ai:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cO == 60 {
		goto az
	}
	br = 1
	au = t - br
	aS = 0
	av = f + br
	if base.B2i32(av&3 == aS)|base.B2i32(au == aS) != 0 {
		y = av
		z = au
		W = base.B2i32(au != aS)
		goto m
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cP == 60 {
		F = av
		G = au
		goto k
	}
	bs = 2
	aw = t - bs
	aT = 0
	ax = f + bs
	if base.B2i32(ax&3 == aT)|base.B2i32(aw == aT) != 0 {
		y = ax
		z = aw
		W = base.B2i32(aw != aT)
		goto m
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cQ == 60 {
		F = ax
		G = aw
		goto k
	}
	aU = 3
	ay = t - aU
	aV = 0
	az = f + aU
	if base.B2i32(az&aU == aV)|base.B2i32(ay == aV) != 0 {
		y = az
		z = ay
		W = base.B2i32(ay != aV)
		goto m
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cR == 60 {
		F = az
		G = ay
		goto k
	}
	bt = 4
	bu = t - bt
	y = f + bt
	z = bu
	W = base.B2i32(bu != 0)
	goto m
az:
	F = f
	G = t
	goto k
aj:
	aA = y
	aW = z
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aA)))
	bv = cT ^ 1010580540
	bw = -2139062144
	if (16843008-bv|bv)&bw != bw {
		F = aA
		G = aW
		goto k
	}
	bx = 4
	by = aA + bx
	aX = aW - bx
	if 3 < uint32(aX) {
		aA = by
		aW = aX
		goto aA
	}
	bz = by
	aY = aX
	goto ak
am:
	l = aB
	goto an
aB:
	if uint32((aC&223-91)&255) < 230 {
		f = q
		goto b
	}
	if uint32(c) < uint32(l+7) {
		w = x
		goto c
	}
	bE = 4
	J = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != bE {
		goto aD
	}
aE:
	if base.B2i32(uint32(bE) <= uint32(J)) == 0 {
		bb = q
		goto w
	}
	bF = l + 6
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	bH = bG - 9
	if int32(1)<<(uint(bH)%32)&8388635 != 0 {
		goto aF
	}
	bI = 0
aG:
	if base.B2i32(bI == 0)&base.B2i32(bG != 47) != 0 {
		bb = bF
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != 0 {
		goto aH
	}
aI:
	a0 = 0
	aD = a0
	h = bF
	a1 = a0
	a2 = a0
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(h) {
		ba = h
		goto y
	}
	bJ = h
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = d + 28
	aE = d + 24
	X = d + 20
	bL = d + 16
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM
	*(*int32)(unsafe.Add(a, uint32(X))) = bM
	n = bJ
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(c) {
		goto aL
	}
	if n != c {
		goto z
	}
	g = n
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		ba = g
		goto y
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aa = bV - B
	if uint32(aa) < 7 {
		h = g
		goto a
	}
	aH = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(aH) < uint32(c7) {
		goto aN
	}
	m.StepsLeft = b - 1
	a6 = Fn2364(m, e)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto d
	}
	if a6 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(a6))) = B
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ab == 0 {
		h = g
		goto a
	}
	if aa == 10 {
		goto aO
	}
	b0 = 7
	Q = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != b0 {
		goto aQ
	}
aR:
	if uint32(b0) <= uint32(Q) {
		goto aS
	}
	b9 = 7
	S = 0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != b9 {
		goto aU
	}
aV:
	if base.B2i32(uint32(b9) <= uint32(S)) == 0 {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	a9 = Fn2364(m, as)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto d
	}
	if a9 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ab
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = dJ
	h = g
	a1 = 1
	goto a
ao:
	if aC != 33 {
		goto aB
	}
	if uint32(c) < uint32(l+6) {
		w = x
		goto c
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if cV != 45 {
		an = q
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	if cW != 45 {
		an = q
		goto n
	}
	H = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(H) {
		f = H
		goto b
	}
	m.StepsLeft = b - 1
	bD = Fn10582(m, H, 62, c-H)
	a = m.M
	b = m.StepsLeft
	if bD != 0 {
		goto aW
	}
	I = c
aX:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(I-3))))
	if cX != 45 {
		H = I
		goto A
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(I-2))))
	if cY != 45 {
		H = I
		goto A
	}
	f = I
	goto b
aW:
	I = bD + 1
	goto aX
aD:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(q+J))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[236]))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[237]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[236]))))
	if c1 == c3 {
		J = J + 1
		goto aC
	}
	goto aE
aF:
	bI = base.B2i32(uint32(bH) <= 23)
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto aI
q:
	w = 2
	goto c
aY:
	switch a1 {
	case 0:
		goto B
	default:
	case 2:
		goto aZ
	}
s:
	if ba != 0 {
		f = ba
		goto b
	}
	goto q
y:
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(bK))) = n
	i = n
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(c) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bP = i
a3:
	m.StepsLeft = b - 1
	Y = Fn7488(m, bP, c)
	a = m.M
	b = m.StepsLeft
	if Y == c {
		L = Y
		goto f
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if c5 != 61 {
		L = Y
		goto f
	}
	bQ = Y
a4:
	m.StepsLeft = b - 1
	A = Fn7488(m, bQ+1, c)
	a = m.M
	b = m.StepsLeft
	if A == c {
		L = A
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aF != 34 {
		goto a5
	}
a6:
	aG = A + 1
	if aG == c {
		L = aG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	Z = aG
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aF == c6 {
		goto a8
	}
	a5 = Z + 1
	if uint32(a5) < uint32(c) {
		Z = a5
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	g = a5
	goto e
z:
	goto a0
C:
	n = n + 1
	goto aK
a9:
	if a3 == 47 {
		goto C
	}
	if a3 != 62 {
		goto z
	}
	g = n + 1
	goto e
aL:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bN = a3 - 9
	if base.B2i32(23 < uint32(bN))|base.B2i32(int32(1)<<(uint(bN)%32)&8388635 == 0) != 0 {
		goto a9
	}
	goto C
D:
	i = i + 1
	goto a1
E:
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	g = i
	goto e
ba:
	if a4 != 47 {
		goto D
	}
	goto E
f:
	g = L
	goto e
a2:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch a4 - 61 {
	case 0:
		goto bb
	case 1:
		goto E
	default:
	}
	bO = a4 - 9
	if base.B2i32(23 < uint32(bO))|base.B2i32(int32(1)<<(uint(bO)%32)&8388635 == 0) != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bP = i + 1
	goto a3
bb:
	if n == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = i
	bQ = i
	goto a4
bc:
	*(*int32)(unsafe.Add(a, uint32(X))) = A
	K = A + 1
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K) < uint32(c) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	L = K
	goto f
a5:
	if aF == 62 {
		L = A
		goto f
	}
	if aF != 39 {
		goto bc
	}
	goto a6
a8:
	*(*int32)(unsafe.Add(a, uint32(bL))) = Z
	g = Z + 1
	goto e
bf:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bS - 1
	g = K
	goto e
F:
	goto bf
bg:
	if bT != 62 {
		K = bS
		goto bd
	}
	goto F
be:
	bR = 1
	bS = K + bR
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bU = bT - 9
	if base.B2i32(23 < uint32(bU))|base.B2i32(bR<<(uint(bU)%32)&8388635 == 0) != 0 {
		goto bg
	}
	goto F
aN:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = c8 + c9*aH
	da = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if aa == da-bX {
		goto bh
	}
bi:
	aH = aH + 1
	goto aM
bh:
	N = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != aa {
		goto bk
	}
bl:
	if uint32(aa) <= uint32(N) {
		bJ = g
		goto aJ
	}
	goto bi
bk:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bX+N))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[236]))))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(B+N))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[236]))))
	if dc == de {
		N = N + 1
		goto bj
	}
	goto bl
aO:
	bY = 10
	O = 0
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != bY {
		goto bn
	}
bo:
	if base.B2i32(uint32(bY) <= uint32(O)) == 0 {
		h = g
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dk-ab != 12 {
		h = g
		goto a
	}
	bZ = 12
	P = 0
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P != bZ {
		goto bq
	}
br:
	h = g
	a2 = base.B2i32(uint32(bZ) <= uint32(P)) | a2
	goto a
bn:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[238]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[236]))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(B+O))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[236]))))
	if dh == dj {
		O = O + 1
		goto bm
	}
	goto bo
bq:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[239]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[236]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ab+P))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[236]))))
	if dm == do {
		P = P + 1
		goto bp
	}
	goto br
aQ:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[240]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[236]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(B+Q))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[236]))))
	if dq == ds {
		Q = Q + 1
		goto aP
	}
	goto aR
aS:
	if aD != 0 {
		aD = 1
		h = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a7 = d + 24
	ac = ab
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = ac + 7
	if uint32(r) <= uint32(b1) {
		goto g
	}
	b2 = 7
	R = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R != b2 {
		goto bt
	}
bu:
	if base.B2i32(uint32(b2) <= uint32(R)) == 0 {
		ac = ac + 1
		goto G
	}
	ad = b1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ad) {
		goto bw
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	b3 = dx - 9
	if base.B2i32(23 < uint32(b3))|base.B2i32(int32(1)<<(uint(b3)%32)&8388635 == 0) != 0 {
		ae = ad
		goto H
	}
	ad = ad + 1
	goto bv
I:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aI
	b8 = 0
	if aI == b8 {
		aD = b8
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	a8 = Fn2364(m, as)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto d
	}
	if a8 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = aI
	dD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = dD
	aD = 1
	h = g
	a1 = 2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(a7))) = ai
	aI = aj
	goto I
g:
	aI = 0
	goto I
bx:
	af = ae + 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(af) {
		goto bz
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b4 = dz - 9
	if base.B2i32(23 < uint32(b4))|base.B2i32(int32(1)<<(uint(b4)%32)&8388635 == 0) != 0 {
		j = af
		goto J
	}
	af = af + 1
	goto by
bt:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[241]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[236]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ac+R))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[236]))))
	if du == dw {
		R = R + 1
		goto bs
	}
	goto bu
bA:
	if uint32(r) <= uint32(ae) {
		goto g
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dy != 61 {
		ac = ae
		goto G
	}
	goto bx
H:
	goto bA
bw:
	ae = r
	goto H
bB:
	if uint32(r) <= uint32(j) {
		goto g
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if base.B2i32(b5 != 39)&base.B2i32(b5 != 34) == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	u = j
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(u) {
		ai = u
		aj = j
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	b7 = 2
	if base.B2i32(uint32(ah-9) < uint32(b7))|base.B2i32(uint32(ah-12) < uint32(b7)) != 0 {
		ai = u
		aj = j
		goto l
	}
	switch ah - 32 {
	case 0:
		ai = u
		aj = j
		goto l
	case 1:
		goto bE
	case 2:
		goto g
	default:
	}
	if ah == 39 {
		goto g
	}
	if ah == 59 {
		ai = u
		aj = j
		goto l
	}
bE:
	u = u + 1
	goto bD
J:
	goto bB
bz:
	j = r
	goto J
bC:
	*(*int32)(unsafe.Add(a, uint32(a7))) = j
	b6 = j + 1
	ag = b6
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(ag) {
		goto g
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dA != dB {
		ag = ag + 1
		goto bF
	}
	ai = ag
	aj = b6
	goto l
aU:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[241]))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[236]))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(B+S))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[236]))))
	if dF == dH {
		S = S + 1
		goto aT
	}
	goto aV
B:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if c4 == dK {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if ca == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ca - 1
bG:
	goto s
aZ:
	if a2&1 != 0 {
		goto s
	}
	goto B
aq:
	aJ = T
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(aJ) {
		f = aJ
		goto b
	}
	ce = d + 12
	aK = d + 8
	ak = d + 4
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	*(*int32)(unsafe.Add(a, uint32(ak))) = cf
	o = aJ
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) < uint32(c) {
		goto bJ
	}
	if o != c {
		goto K
	}
	v = o
h:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if dN != 0 {
		aJ = v
		goto bH
	}
	f = v
	goto b
bK:
	*(*int32)(unsafe.Add(a, uint32(ce))) = o
	k = o
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(c) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	ci = k
bN:
	m.StepsLeft = b - 1
	al = Fn7488(m, ci, c)
	a = m.M
	b = m.StepsLeft
	if al == c {
		V = al
		goto i
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if dL != 61 {
		V = al
		goto i
	}
	cj = al
bO:
	m.StepsLeft = b - 1
	C = Fn7488(m, cj+1, c)
	a = m.M
	b = m.StepsLeft
	if C == c {
		V = C
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aL != 34 {
		goto bP
	}
bQ:
	aM = C + 1
	if aM == c {
		V = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM
	am = aM
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aL == dM {
		goto bS
	}
	be = am + 1
	if uint32(be) < uint32(c) {
		am = be
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	v = be
	goto h
K:
	goto bK
L:
	o = o + 1
	goto bI
bT:
	if bc == 47 {
		goto L
	}
	if bc != 62 {
		goto K
	}
	v = o + 1
	goto h
bJ:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	cg = bc - 9
	if base.B2i32(23 < uint32(cg))|base.B2i32(int32(1)<<(uint(cg)%32)&8388635 == 0) != 0 {
		goto bT
	}
	goto L
M:
	k = k + 1
	goto bL
N:
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	v = k
	goto h
bU:
	if bd != 47 {
		goto M
	}
	goto N
i:
	v = V
	goto h
bM:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch bd - 61 {
	case 0:
		goto bV
	case 1:
		goto N
	default:
	}
	ch = bd - 9
	if base.B2i32(23 < uint32(ch))|base.B2i32(int32(1)<<(uint(ch)%32)&8388635 == 0) != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	ci = k + 1
	goto bN
bV:
	if o == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = k
	cj = k
	goto bO
bW:
	*(*int32)(unsafe.Add(a, uint32(ak))) = C
	U = C + 1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) < uint32(c) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	V = U
	goto i
bP:
	if aL == 62 {
		V = C
		goto i
	}
	if aL != 39 {
		goto bW
	}
	goto bQ
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	v = am + 1
	goto h
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = cl - 1
	v = U
	goto h
O:
	goto bZ
b0:
	if cm != 62 {
		U = cl
		goto bX
	}
	goto O
bY:
	ck = 1
	cl = U + ck
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	cn = cm - 9
	if base.B2i32(23 < uint32(cn))|base.B2i32(ck<<(uint(cn)%32)&8388635 == 0) != 0 {
		goto b0
	}
	goto O
ar:
	T = T + 1
	goto ap
ax:
	cp = co + 1
	goto ay
p:
	if ap == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7485(m, e)
	a = m.M
	b = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto d
	}
	cz = ap
	goto X
au:
	bh = aO + 1
	if uint32(bh) < uint32(cq) {
		aO = bh
		goto at
	}
	D = bh
	goto av
b1:
	if aP == D {
		ap = aR
		goto p
	}
	dS = 10329312
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(D+E-1))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[236]))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[236]))))
	dW = *(*int32)(unsafe.Add(a, _consts[242]))
	dX = base.I32_rem_u_s(dU*(cw*cw)+E, dW)
	ao = dX<<4 + 10329328
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = 0
	cx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cx == bi {
		aQ = bi
		goto t
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if E == cy {
		goto b3
	}
	if uint32(E) < uint32(cy) {
		aQ = bi
		goto t
	}
b4:
	dZ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ao = dS + dZ<<4
	goto b2
x:
	goto b1
b5:
	if aQ == 0 {
		ap = aR
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ap = d0
	goto p
t:
	goto b5
b3:
	m.StepsLeft = b - 1
	dY = Fn2579(m, cx, D, E)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto b4
	}
	aQ = ao
	goto t
Y:
	cB = 44
	base.MemoryFill(m, l2+cB, int32(0), cB)
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cA
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = s
	goto Z
aa:
	cC = p
	goto ab
ac:
	cD = 0
	goto ad
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bb, d, u, v, i, L, bc, al, am, an, k, bd, ao, N, be int32
	var bf, bg, ap, bh, w, aq, ar, bi, as, at, au, bj, O, P, av, bk int32
	var Q, bl, aw, ax, ay, bm, R, az, bn, S, bo, bp, bq, br, l, aA int32
	var bs, x, aB, aC, bt, aD, aE, aF, bu, n, bv, o, bw, T, U, aG int32
	var bx, V, by, aH, aI, aJ, bz, W, aK, bA, X, bB, bC, bD, bE, Y int32
	var bF, y, aL, aM, aN, bG, bH, z, Z, A, B, aO, e, bI, aP, aQ int32
	var aR, g, aS, aT, aa, h, p, f, aU, ab, C, q, aV, bJ, D, aW int32
	var ac, ad, aX, bK, aY, j, ae, E, aZ, a0, F, a1, a2, af, ag, r int32
	var G, a3, a4, ah, a5, bL, bM, a6, ai, bN, bO, bP, bQ, bR, bS, bT int32
	var a7, bU, a8, H, bV, bW, bX, aj, bY, bZ, b0, c int32
	var ak, b1, b2, s, a9, b3, b4, I, J, K, b5, ba float64
	t = 0
	ak = float64(0)
	bb = m.G0
	d = bb - 48
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != v {
		goto s
	}
	N = 0
	be = *(*int32)(unsafe.Add(a, _consts[31]))
	if be != 0 {
		c = N
		goto b
	}
	if l1&268435456 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = N
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return c
v:
	if l2 == 0 {
		goto w
	}
	ap = 46
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	w = Fn4501(m, bh, 8513154, 7)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		l = ap
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aq == 10 {
		goto x
	}
	as = w
	at = aq
y:
	if at&255 != 6 {
		l = ap
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bj != 1 {
		goto z
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(au)+16)))
	l = br
d:
	aA = 8686396
	bs = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	x = Fn4501(m, bs, 8574411, 8)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		n = aA
		goto e
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aB == 10 {
		goto A
	}
	aD = x
	aE = aB
B:
	if aE != 6 {
		n = aA
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aD)))
	bu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if bu == 0 {
		goto C
	}
	n = aF + 16
e:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	o = Fn4501(m, bv, 8560225, 9)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		s = ak
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bw != 5 {
		goto D
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(o)))
	s = b1
f:
	Y = base.B2i32(o == 0)
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	y = Fn4501(m, bF, 8560215, 9)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto E
	}
	aL = l
	aM = n
	aN = Y
	a9 = s
F:
	z = aL
	Z = aM
	A = aN
	B = 1
	I = a9
	J = ak
g:
	aO = k + v
	m.StepsLeft = b - 1
	e = Fn4978(m, v-i+k+1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aO == i {
		goto G
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch aP - 43 {
	case 0, 2:
		goto H
	default:
	}
G:
	aQ = an
	aR = e
I:
	g = aO + u + 16
	aS = aR
	aT = aQ
	aa = 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = aS
	p = 0
	f = aT
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(f) {
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 9 < uint32((aU-48)&255) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aU)
	ab = 1
	h = h + ab
	p = p + ab
	f = f + ab
	goto K
s:
	L = i + u
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	al = bc - 9
	if int32(1)<<(uint(al)%32)&8388631 != 0 {
		goto L
	}
	am = 0
M:
	if am != 0 {
		goto N
	}
	an = L + 16
	k = t
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v+u+k+15))))
	ao = bd - 9
	if base.B2i32(23 < uint32(ao))|base.B2i32(int32(1)<<(uint(ao)%32)&8388631 == 0) != 0 {
		goto v
	}
	k = k - 1
	goto O
L:
	am = base.B2i32(uint32(al) <= 23)
	goto M
N:
	i = i + 1
	goto r
t:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		c = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = N
	goto b
E:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bG == 5 {
		goto P
	}
	m.StepsLeft = b - 1
	b4 = Fn4670(m, y)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	z = l
	Z = n
	A = Y
	B = t
	I = s
	J = b4
	goto g
w:
	aL = 46
	aM = 8686396
	aN = 1
	a9 = ak
	goto F
x:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bi
	goto y
z:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	if P == O {
		R = O
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bk == 1 {
		ay = av
		goto j
	}
	m.StepsLeft = b - 1
	Q = Fn3189(m, P)
	a = m.M
	b = m.StepsLeft
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch bl - 1 {
	case 0:
		ay = Q
		goto j
	case 1:
		goto Q
	default:
		R = O
	}
i:
	az = R
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	m.StepsLeft = b - 1
	Fn4474(m, 8522882, d+16)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	S = 0
	bo = *(*int32)(unsafe.Add(a, _consts[31]))
	if bo != 0 {
		c = S
		goto b
	}
	if l1&268435456 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = S
	goto b
j:
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	R = bm + 16
	goto i
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aw != 0 {
		goto U
	}
	ax = 8496529
V:
	az = ax
	goto R
U:
	ax = aw + 16
	goto V
S:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = S
	goto b
D:
	m.StepsLeft = b - 1
	b2 = Fn4670(m, o)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = b2
	goto f
C:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[32]))
	if U == T {
		W = T
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bx == 1 {
		aJ = aG
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3189(m, U)
	a = m.M
	b = m.StepsLeft
	by = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch by - 1 {
	case 0:
		aJ = V
		goto l
	case 1:
		goto W
	default:
		W = T
	}
k:
	aK = W
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	m.StepsLeft = b - 1
	Fn4474(m, 8390121, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	X = 0
	bB = *(*int32)(unsafe.Add(a, _consts[31]))
	if bB != 0 {
		c = X
		goto b
	}
	if l1&268435456 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = X
	goto b
A:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	aD = aC + 8
	aE = bt
	goto B
l:
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	W = bz + 16
	goto k
W:
	aH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aH != 0 {
		goto aa
	}
	aI = 8496529
ab:
	aK = aI
	goto X
aa:
	aI = aH + 16
	goto ab
Y:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = X
	goto b
P:
	b3 = *(*float64)(unsafe.Add(a, uint32(y)))
	z = l
	Z = n
	A = Y
	B = t
	I = s
	J = b3
	goto g
H:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aP)
	aQ = L + 17
	aR = e + 1
	goto I
c:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aj = 0
	bY = *(*int32)(unsafe.Add(a, _consts[31]))
	if bY != 0 {
		c = aj
		goto b
	}
	if l1&268435456 != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if l1&134217728 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = aj
	goto b
ae:
	if (ae|32)&255 == 101 {
		goto af
	}
	ah = j
	a5 = E
ag:
	if g != a5 {
		goto c
	}
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bL)
	bM = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 57 < bM {
		goto c
	}
	a6 = ah - e
	ai = 0
	m.StepsLeft = b - 1
	bN = Fn4653(m, e, a6, d+44, d+32, ai, ai, ai)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	switch bN - 4 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
		goto c
	}
aj:
	if g == f {
		goto ak
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if z == C {
		q = f
		goto m
	}
	if C&255|32 != 101 {
		goto al
	}
	q = f
m:
	if (aa|base.B2i32(p == 3))&1 == 0 {
		goto c
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if aV != z {
		goto am
	}
	bJ = 46
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bJ)
	D = 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = h + D
	ac = D + q
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(9 < uint32((ad-48)&255))|base.B2i32(uint32(g) <= uint32(ac)) != 0 {
		j = aW
		ae = ad
		E = ac
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(ad)
	D = D + 1
	goto an
h:
	goto aj
n:
	goto ae
al:
	if l1&8192 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aX = Fn10588(m, Z, C)
	a = m.M
	b = m.StepsLeft
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bK == C&255 {
		goto ao
	}
	aY = 0
ap:
	if aY == 0 {
		goto c
	}
	if aa&1 != 0 {
		goto aq
	}
	if p != 3 {
		goto c
	}
ar:
	aS = h
	aT = f + 1
	aa = 0
	goto J
ak:
	q = g
	goto m
am:
	j = h
	ae = aV
	E = q
	goto n
ao:
	aY = aX
	goto ap
aq:
	if 4294967293 <= uint32(p-4) {
		goto ar
	}
	goto c
af:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	aZ = 1
	a0 = j + aZ
	F = E + aZ
	if uint32(g) <= uint32(F) {
		af = F
		ag = a0
		goto o
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch a1 - 43 {
	case 0, 2:
		goto as
	default:
		af = F
		ag = a0
	}
o:
	r = af
	G = ag
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(r) {
		goto p
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 9 < uint32((a3-48)&255) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a3)
	a4 = 1
	r = r + a4
	G = G + a4
	goto at
as:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(a1)
	a2 = 2
	af = E + a2
	ag = j + a2
	goto o
au:
	ah = G
	a5 = r
	goto ag
p:
	goto au
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = ba
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = 0
	goto b
ai:
	K = *(*float64)(unsafe.Add(a, uint32(d)+32))
	if base.B2i32(a6 < 2)|base.F64_ne(K, float64(0)) == 0 {
		goto av
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		goto c
	}
aw:
	H = 0
	if base.B2i32(B|base.B2i32(base.F64_lt(J, K) == H) == H)|base.B2i32(A|base.B2i32(base.F64_gt(I, K) == H) == H) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	ba = b5
	goto q
ah:
	if A == 0 {
		goto ax
	}
ay:
	if B == 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ba = base.F64_convert_i32_s(bS)
	goto q
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.F64_gt(I, base.F64_convert_i32_s(bP)) != 0 {
		goto c
	}
	goto ay
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if base.F64_lt(J, base.F64_convert_i32_s(bQ)) != 0 {
		goto c
	}
	goto aA
av:
	m.StepsLeft = b - 1
	bT = Fn10591(m, e, 8665277)
	a = m.M
	b = m.StepsLeft
	a7 = bT + e
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if bU != 0 {
		goto aB
	}
	a8 = 0
aC:
	if a8 != 0 {
		goto c
	}
	goto aw
aB:
	a8 = a7
	goto aC
ac:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = -1
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = aj
	goto b
}
func Fn7684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, A, d, B, C, D, k, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, l, ax, n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, p, e, bC, q, r, bD, s int32
	var bE, c, bF, i, t, bG, bH, bI, f, bJ, j, u, bK, v, bL, bM int32
	var bN, w, bO, bP, bQ, bR, h, bS, bT, bU, x, y, bV, bW, bX, bY int32
	var z, bZ, b0 int32
	var b1, b2, b3, b4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = C, E, G, I, K, N, P, R, T, V, X, Z, ab, ad, af, ah
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aj, al, an, ap, ar, at, av, az, aB, aD, aF, aH, aJ, aL, aN, aP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aR, aT, aV, aX, aZ, a1, a3, a5, a7, a9, bb, bd, bf, bh, bj, bl
	_, _, _, _, _, _ = bn, bp, br, bt, bv, bx
	g = 0
	A = m.G0
	d = A - 336
	m.G0 = d
	*(*int32)(unsafe.Add(b, _consts[243])) = 516
	*(*int32)(unsafe.Add(b, _consts[244])) = g
	*(*int32)(unsafe.Add(b, _consts[245])) = g
	*(*int32)(unsafe.Add(b, _consts[246])) = g
	*(*int32)(unsafe.Add(b, _consts[247])) = g
	*(*int32)(unsafe.Add(b, _consts[248])) = g
	m.StepsLeft = a - 1
	Fn315(m, 10808672, l1, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn400(m, 8616607, 10, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 1
	m.StepsLeft = a - 1
	E = Fn400(m, 8618640, 9, k, k, l1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn400(m, 8643837, 12, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn400(m, 8616322, 9, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn400(m, 8629957, 12, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn400(m, 8642336, 16, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn400(m, 8631264, 21, 33554432, 1, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn400(m, 8615331, 20, 16777216, 1, l1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn400(m, 8615352, 18, 67108864, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn400(m, 8642008, 22, 134217728, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn400(m, 8641984, 23, 268435456, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn400(m, 8617182, 19, 257, 1, l1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn400(m, 8634572, 23, 258, 1, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn400(m, 8635234, 20, 258, 1, l1)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn400(m, 8619011, 21, 259, 1, l1)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn400(m, 8631419, 22, 272, 1, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn400(m, 8634042, 22, 277, 1, l1)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn400(m, 8635071, 19, 273, 1, l1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn400(m, 8635988, 21, 274, 1, l1)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn400(m, 8631713, 18, 275, 1, l1)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ar = Fn400(m, 8647425, 19, 276, 1, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	at = Fn400(m, 8618124, 14, 516, 1, l1)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	av = Fn400(m, 8616263, 17, 516, 1, l1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn400(m, 8639411, 22, 513, 5, l1)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn400(m, 8646240, 24, 513, 5, l1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn400(m, 8646523, 23, 514, 1, l1)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aB = Fn400(m, 8626476, 29, 515, 1, l1)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aD = Fn400(m, 8626441, 34, 522, 1, l1)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aF = Fn400(m, 8635966, 21, 517, 1, l1)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aH = Fn400(m, 8635051, 19, 518, 1, l1)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aJ = Fn400(m, 8617155, 26, 519, 1, l1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aL = Fn400(m, 8618982, 28, 520, 1, l1)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aN = Fn400(m, 8627541, 27, 523, 1, l1)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aP = Fn400(m, 8637146, 15, 1024, 1, l1)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = 1
	m.StepsLeft = a - 1
	aR = Fn400(m, 8636408, 23, o, o, l1)
	b = m.M
	a = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aT = Fn400(m, 8615553, 21, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aV = Fn400(m, 8615742, 21, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aX = Fn400(m, 8638520, 22, 8, 1, l1)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aZ = Fn400(m, 8637044, 26, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a1 = Fn400(m, 8615764, 22, 16, 1, l1)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a3 = Fn400(m, 8638543, 23, 32, 1, l1)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a5 = Fn400(m, 8631611, 22, 64, 1, l1)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a7 = Fn400(m, 8627301, 28, 128, 1, l1)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a9 = Fn400(m, 8635503, 29, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bb = Fn400(m, 8633498, 26, 4096, 1, l1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bd = Fn400(m, 8645274, 26, 8192, 1, l1)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bf = Fn400(m, 8647276, 28, 16384, 1, l1)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bh = Fn400(m, 8646149, 25, 262144, 1, l1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bj = Fn400(m, 8646067, 26, 524288, 1, l1)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bl = Fn400(m, 8669523, 16, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bn = Fn400(m, 8667537, 16, 2097152, 1, l1)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bp = Fn400(m, 8643977, 24, 4194304, 1, l1)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	br = Fn400(m, 8643951, 25, 8388608, 1, l1)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bt = Fn400(m, 8644002, 24, 536870912, 1, l1)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bv = Fn400(m, 8643186, 20, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bx = Fn400(m, 8644446, 25, 1048576, 1, l1)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(b, _consts[74]))
	bA = *(*int32)(unsafe.Add(b, uint32(bz)+336))
	bB = *(*int32)(unsafe.Add(b, uint32(l)+12))
	p = 0
	m.StepsLeft = a - 1
	e = Fn249(m, l+24, bA, 2, base.B2i32(bB&-256 != 2147483392), p, p)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[74]))
	r = *(*int32)(unsafe.Add(b, uint32(q)+360))
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = r
	bD = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if bD&64 != 0 {
		goto c
	}
	s = 262
d:
	*(*int32)(unsafe.Add(b, uint32(e)+48)) = s
	bE = *(*int32)(unsafe.Add(b, uint32(q)+340))
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = bE
	m.StepsLeft = a - 1
	c = Fn4928(m, 48)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 128849018880
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+46)) = uint8(i)
	b1 = *(*int64)(unsafe.Add(b, _consts[249]))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = b1
	b2 = *(*int64)(unsafe.Add(b, _consts[250]))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = b2
	b3 = *(*int64)(unsafe.Add(b, _consts[251]))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = b3
	b4 = *(*int64)(unsafe.Add(b, _consts[252]))
	*(*int64)(unsafe.Add(b, uint32(c)+38)) = b4
	*(*int32)(unsafe.Add(b, uint32(e)+64)) = c
	*(*int32)(unsafe.Add(b, uint32(e)+72)) = 262
	t = *(*int32)(unsafe.Add(b, _consts[74]))
	bG = *(*int32)(unsafe.Add(b, uint32(t)+112))
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = bG
	bH = *(*int32)(unsafe.Add(b, uint32(t)+336))
	bI = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	f = Fn249(m, n+24, bH, 2, base.B2i32(bI&-256 != 2147483392), i, i)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[74]))
	u = *(*int32)(unsafe.Add(b, uint32(j)+360))
	*(*int32)(unsafe.Add(b, uint32(f)+40)) = u
	bK = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if bK&64 != 0 {
		goto e
	}
	v = 262
f:
	*(*int32)(unsafe.Add(b, uint32(f)+48)) = v
	bL = *(*int32)(unsafe.Add(b, uint32(j)+340))
	*(*int32)(unsafe.Add(b, uint32(f)+32)) = bL
	*(*int32)(unsafe.Add(b, uint32(f)+64)) = c
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if bM&64 != 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = bN + 1
	w = 262
h:
	*(*int32)(unsafe.Add(b, uint32(f)+72)) = w
	bO = *(*int32)(unsafe.Add(b, uint32(j)+112))
	*(*int32)(unsafe.Add(b, uint32(f)+56)) = bO
	bP = int32(*(*uint8)(unsafe.Add(b, _consts[253])))
	if bP == 1 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, _consts[254])) = 4012
	*(*int32)(unsafe.Add(b, _consts[255])) = 4011
j:
	bR = *(*int32)(unsafe.Add(b, _consts[256]))
	h = d + 4
	base.MemoryFill(m, h, int32(0), int32(332))
	bS = *(*int32)(unsafe.Add(b, _consts[207]))
	m.StepsLeft = a - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, 8485742, 22, 1)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(b, uint32(d)+324)) = x
	*(*int32)(unsafe.Add(b, uint32(d)+244)) = 10388308
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bT
	m.StepsLeft = a - 1
	y = Fn760(m, h, bR, x)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[257])) = y
	base.MemoryFill(m, h, int32(0), int32(332))
	bW = *(*int32)(unsafe.Add(b, _consts[207]))
	m.StepsLeft = a - 1
	bX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, 8486521, 28, 1)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(b, uint32(d)+324)) = z
	*(*int32)(unsafe.Add(b, uint32(d)+244)) = 10388308
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = bX
	m.StepsLeft = a - 1
	bZ = Fn760(m, h, y, z)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 == 0 {
		*(*int32)(unsafe.Add(b, _consts[258])) = bZ
		m.G0 = d + 336
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	s = 6
	goto d
e:
	v = 6
	goto f
g:
	w = 6
	goto h
i:
	bQ = *(*int32)(unsafe.Add(b, _consts[32]))
	if bQ != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e2, c, e, e3, d, e4, e5, y, z, p, A, u, I, cj, ck, e6 int32
	var cl, e7, J, cm, e8, cn, e9, co, fa, cp, fb, cq, bq, br, cr, B int32
	var v, K, cs, ct, fc, cu, fd, L, cv, fe, cw, ff, cx, fg, cy, fh int32
	var cz, bs, bt, cA, l, i, N, r, n, O, bu, cB, cC, aM, al, aN int32
	var cD, cE, cF, cG, fi, am, bv, fj, fk, an, bw, fl, cH, cI, cJ, ao int32
	var bx, cK, cL, cM, aO, by, cN, ap, ad, bz, fm, cO, cP, bA, cQ, cR int32
	var bB, fn, cS, cT, bC, cU, cV, aP, aQ, cW, cX, aR, cY, cZ, c0, c1 int32
	var c2, fo, fp, s, aq, bD, aS, c3, c4, c5, ar, aT, Z, fq, fr, fs int32
	var ft, as, fu, fv, c6, fw, ae, c7, c8, P, bE, c9, da, bF, db, dc int32
	var at, fx, fy, fz, fA, au, fB, fC, dd, fD, af, de, df, Q, bG, dg int32
	var dh, bH, di, dj, av, bI, bJ, dk, dl, dm, dn, do, fE, fF, aw, t int32
	var bK, aU, dp, dq, dr, ax, aV, aa, fG, fH, fI, fJ, ay, fK, fL, ds int32
	var fM, ag, dt, du, R, bL, dv, dw, bM, dx, dy, az, fN, fO, fP, fQ int32
	var aA, fR, fS, dz, fT, ah, dA, dB, S, bN, dC, dD, bO, dE, dF, aB int32
	var bP, bQ, dG, C, D, q, E, w, T, dH, dI, fU, dJ, fV, U, dK int32
	var fW, dL, fX, dM, fY, dN, fZ, dO, bR, bS, dP, F, x, V, dQ, dR int32
	var f0, dS, f1, W, dT, f2, dU, f3, dV, f4, dW, f5, dX, bT, bU, dY int32
	var o, k, f, j, bV, dZ, d0, d1, aW, bW, d2, aC, ai, bX, f6, d3 int32
	var d4, bY, d5, d6, bZ, f7, d7, d8, b0, d9, ea, aX, aY, eb, ec, aZ int32
	var a0, ed, ee, aj, a1, ef, ak, b1, eg, eh, a2, aD, a3, f8, aE, b2 int32
	var f9, ei, ej, ek, aF, ga, a4, b3, el, a5, a6, b4, em, en, b5, eo int32
	var ep, b6, a7, eq, er, es, et, a8, eu, gb, aG, b7, gc, ev, ew, ex int32
	var aH, gd, a9, b8, ey, ba, bb, b9, ez, eA, ca, eB, eC, cb, bc, eD int32
	var eE, eF, eG, bd, eH, cc, be, eI, eJ, eK, eL, bf, eM, cd, bg, eN int32
	var eO, eP, eQ, bh, eR int32
	var eS, eT, eU, eV, G, aI, ge, gf, gg, aJ, gh, ce, g, gi, bi, bj float64
	var gj, gk, gl, gm, ab, gn, bk, bl, gp, gq, gr, gs, ac, cf, eW, eX float64
	var eY, eZ, H, aK, gt, gu, gv, aL, gw, cg, h, gx, bm, bn, gy, gz float64
	var gA, gB, X, gC, bo, bp, gD, gE, gF, gG, Y float64
	var e0, ch, e1, ci int64
	_, _ = ga, gd
	e2 = m.G0
	c = e2 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	if l5 == -7 {
		goto E
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[261])))
	C = c + 12
	D = c + 8
	q = c + 4
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[262])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[263])))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if T < E {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if w < T {
		goto G
	}
	if w < U {
		goto H
	}
	if E <= U {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	dO = dN - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(dN-fZ), base.F64_convert_i32_s(U-T)), base.F64_convert_i32_s(U-E)))
I:
	bR = dO
	bS = E
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
m:
	dP = 1
J:
	if dP == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[264])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[265])))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if V < F {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if x < V {
		goto L
	}
	if x < W {
		goto M
	}
	if F <= W {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	f5 = *(*int32)(unsafe.Add(a, uint32(C)))
	dX = dW - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(dW-f5), base.F64_convert_i32_s(W-V)), base.F64_convert_i32_s(W-F)))
N:
	bT = dX
	bU = F
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
n:
	dY = 1
O:
	if dY == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == j {
		goto P
	}
	if k == o {
		goto Q
	}
	a0 = k - o
	ed = 31
	ee = a0 >> (uint(ed) % 32)
	aj = a0 ^ ee - ee
	H = base.F64_convert_i32_u(aj)
	a1 = f - j
	ef = a1 >> (uint(ed) % 32)
	ak = a1 ^ ef - ef
	aK = base.F64_convert_i32_u(ak)
	if base.F64_eq(aK, aK)&base.F64_eq(H, H) == 0 {
		goto R
	}
	e1 = base.I64_reinterpret_f64(aK)
	b1 = base.I32_wrap_i64(int64(uint64(e1) >> 32))
	eg = base.I32_wrap_i64(e1)
	if b1-1072693248|eg == 0 {
		goto S
	}
	eh = int32(uint32(b1)>>30) & 2
	ci = base.I64_reinterpret_f64(H)
	a2 = eh | base.I32_wrap_i64(int64(uint64(ci)>>63))
	aD = base.I32_wrap_i64(int64(uint64(ci)>>32)) & 2147483647
	if aD|base.I32_wrap_i64(ci) == 0 {
		goto T
	}
	a3 = b1 & 2147483647
	if a3|eg == 0 {
		goto U
	}
	if a3 == 2146435072 {
		goto V
	}
	if base.B2i32(aD != 2146435072)&base.B2i32(uint32(aD) <= uint32(a3+67108864)) == 0 {
		goto W
	}
	if eh != 0 {
		goto X
	}
Y:
	m.StepsLeft = b - 1
	gv = Fn10506(m, base.F64_abs(base.F64_div(H, aK)))
	a = m.M
	b = m.StepsLeft
	aL = gv
Z:
	switch a2 - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		cg = aL
	}
s:
	h = cg
a:
	if uint32(aj) <= uint32(ak) {
		goto ad
	}
	gb = m.G0
	aG = gb - 16
	m.G0 = aG
	b7 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(b7) <= 1072243195 {
		goto ae
	}
	if 2146435072 <= uint32(b7) {
		goto af
	}
	m.StepsLeft = b - 1
	gc = Fn10509(m, h, aG)
	a = m.M
	b = m.StepsLeft
	bo = *(*float64)(unsafe.Add(a, uint32(aG)+8))
	bp = *(*float64)(unsafe.Add(a, uint32(aG)))
	switch gc&3 - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
	m.StepsLeft = b - 1
	gD = Fn10510(m, bp, bo, 1)
	a = m.M
	b = m.StepsLeft
	Y = gD
e:
	m.G0 = aG + 16
	if base.F64_ne(Y, float64(0)) != 0 {
		goto aj
	}
	aH = 1
ak:
	gd = base.B2i32(k < o)
	if k < o {
		goto al
	}
	a9 = j
am:
	b8 = base.I32_div_s(aH, int32(2))
	ey = a9 - b8
	if o < k {
		goto an
	}
	ba = k
ao:
	bb = ey
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb < ey+aH {
		goto aq
	}
	if k < o {
		goto ar
	}
	b9 = k
as:
	ez = 1
	eA = (ak - aj) << (uint(ez) % 32)
	ca = ak << (uint(ez) % 32)
	eB = ca - aj
	if k < o {
		goto at
	}
	eC = a1
au:
	if 0 < eC {
		goto av
	}
	cc = ba
	be = eB
	eI = a9
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cc == b9 {
		goto c
	}
	eJ = cc + 1
	eK = eI + (be^-1)>>31
	eL = eK - b8
	bf = eL
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf < eL+aH {
		goto ay
	}
	if 0 <= be {
		goto az
	}
	eM = ca
aA:
	cc = eJ
	be = eM + be
	eI = eK
	goto aw
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
E:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[259])))
	e3 = m.G0
	d = e3 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[260])))
	if e4 == 0 {
		goto aB
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[261])))
	y = d + 12
	z = d + 8
	p = d + 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[262])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[263])))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I < A {
		goto aC
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if u < I {
		goto aD
	}
	if u < J {
		goto aE
	}
	if A <= J {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	fb = *(*int32)(unsafe.Add(a, uint32(z)))
	cq = cp - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(cp-fb), base.F64_convert_i32_s(J-I)), base.F64_convert_i32_s(J-A)))
aF:
	bq = cq
	br = A
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	*(*int32)(unsafe.Add(a, uint32(p))) = br
o:
	cr = 1
aG:
	if cr == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[264])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[265])))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K < B {
		goto aH
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if v < K {
		goto aI
	}
	if v < L {
		goto aJ
	}
	if B <= L {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	fh = *(*int32)(unsafe.Add(a, uint32(y)))
	cz = cy - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(cy-fh), base.F64_convert_i32_s(L-K)), base.F64_convert_i32_s(L-B)))
aK:
	bs = cz
	bt = B
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
p:
	cA = 1
aL:
	if cA == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = l - i
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = r - n
	if N|O == 0 {
		goto aM
	}
	G = base.F64_convert_i32_s(O)
	aI = base.F64_convert_i32_s(N)
	if base.F64_eq(aI, aI)&base.F64_eq(G, G) == 0 {
		goto aN
	}
	e0 = base.I64_reinterpret_f64(aI)
	bu = base.I32_wrap_i64(int64(uint64(e0) >> 32))
	cB = base.I32_wrap_i64(e0)
	if bu-1072693248|cB == 0 {
		goto aO
	}
	cC = int32(uint32(bu)>>30) & 2
	ch = base.I64_reinterpret_f64(G)
	aM = cC | base.I32_wrap_i64(int64(uint64(ch)>>63))
	al = base.I32_wrap_i64(int64(uint64(ch)>>32)) & 2147483647
	if al|base.I32_wrap_i64(ch) == 0 {
		goto aP
	}
	aN = bu & 2147483647
	if aN|cB == 0 {
		goto aQ
	}
	if aN == 2146435072 {
		goto aR
	}
	if base.B2i32(al != 2146435072)&base.B2i32(uint32(al) <= uint32(aN+67108864)) == 0 {
		goto aS
	}
	if cC != 0 {
		goto aT
	}
aU:
	m.StepsLeft = b - 1
	gg = Fn10506(m, base.F64_abs(base.F64_div(G, aI)))
	a = m.M
	b = m.StepsLeft
	aJ = gg
aV:
	switch aM - 1 {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	default:
		ce = aJ
	}
v:
	g = ce
b:
	cD = 31
	cE = O >> (uint(cD) % 32)
	cF = N >> (uint(cD) % 32)
	cG = base.B2i32(uint32(N^cF-cF) <= uint32(O^cE-cE))
	if cG == 0 {
		goto aZ
	}
	fk = m.G0
	an = fk - 16
	m.G0 = an
	bw = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if uint32(bw) <= 1072243195 {
		goto a0
	}
	if 2146435072 <= uint32(bw) {
		goto a1
	}
	m.StepsLeft = b - 1
	fl = Fn10509(m, g, an)
	a = m.M
	b = m.StepsLeft
	bk = *(*float64)(unsafe.Add(a, uint32(an)+8))
	bl = *(*float64)(unsafe.Add(a, uint32(an)))
	switch fl&3 - 1 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	default:
	}
	m.StepsLeft = b - 1
	gp = Fn10510(m, bl, bk, 1)
	a = m.M
	b = m.StepsLeft
	ac = gp
f:
	m.G0 = an + 16
	cf = ac
a5:
	if base.F64_eq(cf, float64(0)) != 0 {
		goto a6
	}
	cH = 1
	cI = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(e5), base.F64_abs(cf)))
	if uint32(cI) <= uint32(cH) {
		goto a7
	}
	cJ = cI
a8:
	ao = cJ
a9:
	if N == 0 {
		goto ba
	}
	if O == 0 {
		goto bb
	}
	if cG == 0 {
		goto bc
	}
	if 0 <= O {
		goto bd
	}
	dk = n
	dl = l
	dm = r
	dn = n - r
	do = i - l
be:
	fE = base.I32_div_s(ao, int32(-2))
	fF = base.I32_div_s(do<<16, dn)
	aw = dl
	t = dm
	bK = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dk < t {
		goto d
	}
	aU = aw + fE
	dp = aU + ao
	if aU < dp {
		goto bg
	}
	dq = aU
bh:
	dr = 255
	ax = int32(uint32(bK)>>8) & dr
	aV = ax ^ dr
	aa = aU
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa != dq {
		goto bj
	}
	aB = fF + bK
	if 65536 <= aB {
		goto bk
	}
	if 0 <= aB {
		bP = aw
		bQ = aB
		goto w
	}
	bP = aw - 1
	bQ = aB + 65536
w:
	aw = bP
	t = t + 1
	bK = bQ
	goto bf
d:
	m.G0 = d + 16
	goto c
aB:
	m.StepsLeft = b - 1
	Fn7730(m, l0, l1, l2, l3, l4, e)
	a = m.M
	b = m.StepsLeft
	goto d
x:
	cr = 0
	goto aG
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if cj < A {
		goto x
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	eS = base.F64_div(base.F64_convert_i32_s(e6-ck), base.F64_convert_i32_s(cj-I))
	*(*int32)(unsafe.Add(a, uint32(z))) = ck - base.I32_trunc_sat_f64_s(base.F64_mul(eS, base.F64_convert_i32_s(I-A)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if cl <= u {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = e7 + base.I32_trunc_sat_f64_s(base.F64_mul(eS, base.F64_convert_i32_s(u-cl)))
	br = u
	goto t
aD:
	if u < J {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = base.F64_div(base.F64_convert_i32_s(e8-cm), base.F64_convert_i32_s(J-I))
	*(*int32)(unsafe.Add(a, uint32(z))) = cm + base.I32_trunc_sat_f64_s(base.F64_mul(eT, base.F64_convert_i32_s(u-I)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if A <= cn {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = e9 - base.I32_trunc_sat_f64_s(base.F64_mul(eT, base.F64_convert_i32_s(cn-A)))
	goto aF
aE:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	bq = co + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(co-fa), base.F64_convert_i32_s(J-I)), base.F64_convert_i32_s(u-J)))
	br = u
	goto t
y:
	cA = 0
	goto aL
aH:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if cs < B {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	fc = *(*int32)(unsafe.Add(a, uint32(p)))
	eU = base.F64_div(base.F64_convert_i32_s(fc-ct), base.F64_convert_i32_s(cs-K))
	*(*int32)(unsafe.Add(a, uint32(y))) = ct - base.I32_trunc_sat_f64_s(base.F64_mul(eU, base.F64_convert_i32_s(K-B)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if cu <= v {
		goto p
	}
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	bs = fd + base.I32_trunc_sat_f64_s(base.F64_mul(eU, base.F64_convert_i32_s(v-cu)))
	bt = v
	goto u
aI:
	if v < L {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	eV = base.F64_div(base.F64_convert_i32_s(fe-cv), base.F64_convert_i32_s(L-K))
	*(*int32)(unsafe.Add(a, uint32(y))) = cv + base.I32_trunc_sat_f64_s(base.F64_mul(eV, base.F64_convert_i32_s(v-K)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	if B <= cw {
		goto p
	}
	ff = *(*int32)(unsafe.Add(a, uint32(p)))
	cz = ff - base.I32_trunc_sat_f64_s(base.F64_mul(eV, base.F64_convert_i32_s(cw-B)))
	goto aK
aJ:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	fg = *(*int32)(unsafe.Add(a, uint32(y)))
	bs = cx + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(cx-fg), base.F64_convert_i32_s(L-K)), base.F64_convert_i32_s(v-L)))
	bt = v
	goto u
aM:
	m.StepsLeft = b - 1
	Fn7725(m, l0, i, n, e)
	a = m.M
	b = m.StepsLeft
	goto d
aN:
	g = base.F64_add(G, aI)
	goto b
aO:
	m.StepsLeft = b - 1
	ge = Fn10506(m, G)
	a = m.M
	b = m.StepsLeft
	g = ge
	goto b
aP:
	switch aM - 2 {
	case 0:
		goto bl
	case 1:
	default:
		ce = G
		goto v
	}
	g = float64(-3.141592653589793)
	goto b
bl:
	g = float64(3.141592653589793)
	goto b
aQ:
	g = base.F64_copysign(float64(1.5707963267948966), G)
	goto b
bm:
	gh = *(*float64)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[266])))
	ce = gh
	goto v
aR:
	if al != 2146435072 {
		goto bm
	}
	gf = *(*float64)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[267])))
	g = gf
	goto b
aS:
	g = base.F64_copysign(float64(1.5707963267948966), G)
	goto b
aT:
	if uint32(al+67108864) < uint32(aN) {
		aJ = float64(0)
		goto aV
	}
	goto aU
aY:
	g = base.F64_add(base.F64_add(aJ, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
aX:
	g = base.F64_sub(float64(3.141592653589793), base.F64_add(aJ, float64(-1.2246467991473532e-16)))
	goto b
aW:
	g = base.F64_neg(aJ)
	goto b
aZ:
	fi = m.G0
	am = fi - 16
	m.G0 = am
	bv = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if uint32(bv) <= 1072243195 {
		goto bn
	}
	if 2146435072 <= uint32(bv) {
		ab = base.F64_sub(g, g)
		goto g
	}
	m.StepsLeft = b - 1
	fj = Fn10509(m, g, am)
	a = m.M
	b = m.StepsLeft
	bi = *(*float64)(unsafe.Add(a, uint32(am)+8))
	bj = *(*float64)(unsafe.Add(a, uint32(am)))
	switch fj&3 - 1 {
	case 0:
		goto bo
	case 1:
		goto bp
	case 2:
		goto bq
	default:
	}
	m.StepsLeft = b - 1
	gj = Fn10508(m, bj, bi)
	a = m.M
	b = m.StepsLeft
	ab = gj
g:
	m.G0 = am + 16
	cf = ab
	goto a5
bn:
	if uint32(bv) < 1044816030 {
		ab = float64(1)
		goto g
	}
	m.StepsLeft = b - 1
	gi = Fn10508(m, g, float64(0))
	a = m.M
	b = m.StepsLeft
	ab = gi
	goto g
bq:
	m.StepsLeft = b - 1
	gm = Fn10510(m, bj, bi, 1)
	a = m.M
	b = m.StepsLeft
	ab = gm
	goto g
bp:
	m.StepsLeft = b - 1
	gl = Fn10508(m, bj, bi)
	a = m.M
	b = m.StepsLeft
	ab = base.F64_neg(gl)
	goto g
bo:
	m.StepsLeft = b - 1
	gk = Fn10510(m, bj, bi, 1)
	a = m.M
	b = m.StepsLeft
	ab = base.F64_neg(gk)
	goto g
a0:
	if uint32(bw) < 1045430272 {
		ac = g
		goto f
	}
	m.StepsLeft = b - 1
	gn = Fn10510(m, g, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	ac = gn
	goto f
a1:
	ac = base.F64_sub(g, g)
	goto f
a4:
	m.StepsLeft = b - 1
	gs = Fn10508(m, bl, bk)
	a = m.M
	b = m.StepsLeft
	ac = base.F64_neg(gs)
	goto f
a3:
	m.StepsLeft = b - 1
	gr = Fn10510(m, bl, bk, 1)
	a = m.M
	b = m.StepsLeft
	ac = base.F64_neg(gr)
	goto f
a2:
	m.StepsLeft = b - 1
	gq = Fn10508(m, bl, bk)
	a = m.M
	b = m.StepsLeft
	ac = gq
	goto f
a6:
	ao = 1
	goto a9
a7:
	cJ = cH
	goto a8
ba:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[261])))
	if 2 <= bx {
		goto br
	}
	if r < n {
		goto bs
	}
	cL = n
bt:
	if n < r {
		goto bu
	}
	cM = n
bv:
	aO = cL
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(cM < aO) {
		m.StepsLeft = b - 1
		Fn7725(m, l0, i, aO, e)
		a = m.M
		b = m.StepsLeft
		aO = aO + 1
		goto bw
	}
bx:
	goto d
br:
	cK = int32(uint32(bx) >> 1)
	m.StepsLeft = b - 1
	Fn7735(m, l0, i-cK, n, i+bx+(cK^-1), r, e)
	a = m.M
	b = m.StepsLeft
	goto bx
bs:
	cL = r
	goto bt
bu:
	cM = r
	goto bv
bb:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[261])))
	if 2 <= by {
		goto by
	}
	if l < i {
		goto bz
	}
	cW = i
bA:
	if i < l {
		goto bB
	}
	cX = i
bC:
	aR = cW
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(cX < aR) {
		m.StepsLeft = b - 1
		Fn7725(m, l0, aR, n, e)
		a = m.M
		b = m.StepsLeft
		aR = aR + 1
		goto bD
	}
z:
	goto d
by:
	cN = int32(uint32(by) >> 1)
	ap = n + by + (cN ^ -1)
	ad = n - cN
	if base.B2i32(i != l)|base.B2i32(ap != ad) == 0 {
		goto bE
	}
	if ap < ad {
		goto bF
	}
	bz = ap
bG:
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cO = fm - 1
	if bz < cO {
		goto bH
	}
	cP = cO
bI:
	if ad < ap {
		goto bJ
	}
	bA = ap
bK:
	cQ = 0
	if cQ < bA {
		goto bL
	}
	cR = cQ
bM:
	if l < i {
		goto bN
	}
	bB = l
bO:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cS = fn - 1
	if bB < cS {
		goto bP
	}
	cT = cS
bQ:
	if i < l {
		goto bR
	}
	bC = l
bS:
	cU = 0
	if cU < bC {
		goto bT
	}
	cV = cU
bU:
	aP = cV
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT < aP {
		goto z
	}
	aQ = cR
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ <= cP {
		goto bX
	}
	aP = aP + 1
	goto bV
bE:
	m.StepsLeft = b - 1
	Fn7725(m, l0, l, ad, e)
	a = m.M
	b = m.StepsLeft
	goto z
bF:
	bz = ad
	goto bG
bH:
	cP = bz
	goto bI
bJ:
	bA = ad
	goto bK
bL:
	cR = bA
	goto bM
bN:
	bB = i
	goto bO
bP:
	cT = bB
	goto bQ
bR:
	bC = i
	goto bS
bT:
	cV = bC
	goto bU
bX:
	m.StepsLeft = b - 1
	Fn7725(m, l0, aP, aQ, e)
	a = m.M
	b = m.StepsLeft
	aQ = aQ + 1
	goto bW
bz:
	cW = l
	goto bA
bB:
	cX = l
	goto bC
bc:
	if 0 <= N {
		goto bY
	}
	cY = i
	cZ = l
	c0 = r
	c1 = n - r
	c2 = i - l
bZ:
	fo = base.I32_div_s(ao, int32(-2))
	fp = base.I32_div_s(c1<<16, c2)
	s = cZ
	aq = c0
	bD = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cY < s {
		goto d
	}
	aS = aq + fo
	c3 = aS + ao
	if aS < c3 {
		goto b1
	}
	c4 = aS
b2:
	c5 = 255
	ar = int32(uint32(bD)>>8) & c5
	aT = ar ^ c5
	Z = aS
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z != c4 {
		goto b4
	}
	av = fp + bD
	if 65536 <= av {
		goto b5
	}
	if 0 <= av {
		bI = aq
		bJ = av
		goto A
	}
	bI = aq - 1
	bJ = av + 65536
A:
	s = s + 1
	aq = bI
	bD = bJ
	goto b0
bY:
	cY = l
	cZ = i
	c0 = n
	c1 = O
	c2 = N
	goto bZ
b1:
	c4 = c3
	goto b2
b4:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[264])))
	if Z < fq {
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[265])))
	if fr < Z {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[262])))
	if s < fs {
		goto h
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[263])))
	if ft < s {
		goto h
	}
	m.StepsLeft = b - 1
	as = Fn7727(m, l0, s, Z)
	a = m.M
	b = m.StepsLeft
	if as == e {
		goto h
	}
	if ar != 0 {
		goto b6
	}
b7:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[268])))
	c6 = 2
	fw = *(*int32)(unsafe.Add(a, uint32(fv+Z<<(uint(c6)%32))))
	ae = 255
	c7 = e & ae
	c8 = (as&ae - c7) * ar
	P = 8
	bE = 128
	c9 = int32(uint32(e)>>(uint(P)%32)) & ae
	da = (int32(uint32(as)>>(uint(P)%32))&ae - c9) * ar
	bF = 16
	db = int32(uint32(e)>>(uint(bF)%32)) & ae
	dc = (int32(uint32(as)>>(uint(bF)%32))&ae - db) * ar
	*(*int32)(unsafe.Add(a, uint32(fw+s<<(uint(c6)%32)))) = (c8+c8>>(uint(P)%32)+bE)>>(uint(P)%32) + c7 + (da+c9<<(uint(P)%32)+da>>(uint(P)%32)+bE)&-256 + (int32(uint32(dc+int32(uint32(dc)>>(uint(P)%32))+bE)>>(uint(P)%32))+db)<<(uint(bF)%32)
h:
	at = Z + 1
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[264])))
	if at < fx {
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[265])))
	if fy < at {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[262])))
	if s < fz {
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[263])))
	if fA < s {
		goto i
	}
	m.StepsLeft = b - 1
	au = Fn7727(m, l0, s, at)
	a = m.M
	b = m.StepsLeft
	if au == e {
		goto i
	}
	if aT != 0 {
		goto b8
	}
b9:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[268])))
	dd = 2
	fD = *(*int32)(unsafe.Add(a, uint32(fC+at<<(uint(dd)%32))))
	af = 255
	de = e & af
	df = (au&af - de) * aT
	Q = 8
	bG = 128
	dg = int32(uint32(e)>>(uint(Q)%32)) & af
	dh = (int32(uint32(au)>>(uint(Q)%32))&af - dg) * aT
	bH = 16
	di = int32(uint32(e)>>(uint(bH)%32)) & af
	dj = (int32(uint32(au)>>(uint(bH)%32))&af - di) * aT
	*(*int32)(unsafe.Add(a, uint32(fD+s<<(uint(dd)%32)))) = (df+df>>(uint(Q)%32)+bG)>>(uint(Q)%32) + de + (dh+dg<<(uint(Q)%32)+dh>>(uint(Q)%32)+bG)&-256 + (int32(uint32(dj+int32(uint32(dj)>>(uint(Q)%32))+bG)>>(uint(Q)%32))+di)<<(uint(bH)%32)
i:
	Z = at
	goto b3
b6:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[269])))
	if as == fu {
		goto h
	}
	goto b7
b8:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[269])))
	if au == fB {
		goto i
	}
	goto b9
b5:
	bI = aq + 1
	bJ = av - 65536
	goto A
bd:
	dk = r
	dl = i
	dm = n
	dn = O
	do = N
	goto be
bg:
	dq = dp
	goto bh
bj:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[264])))
	if t < fG {
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[265])))
	if fH < t {
		goto j
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[262])))
	if aa < fI {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[263])))
	if fJ < aa {
		goto j
	}
	m.StepsLeft = b - 1
	ay = Fn7727(m, l0, aa, t)
	a = m.M
	b = m.StepsLeft
	if ay == e {
		goto j
	}
	if ax != 0 {
		goto ca
	}
cb:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[268])))
	ds = 2
	fM = *(*int32)(unsafe.Add(a, uint32(fL+t<<(uint(ds)%32))))
	ag = 255
	dt = e & ag
	du = (ay&ag - dt) * ax
	R = 8
	bL = 128
	dv = int32(uint32(e)>>(uint(R)%32)) & ag
	dw = (int32(uint32(ay)>>(uint(R)%32))&ag - dv) * ax
	bM = 16
	dx = int32(uint32(e)>>(uint(bM)%32)) & ag
	dy = (int32(uint32(ay)>>(uint(bM)%32))&ag - dx) * ax
	*(*int32)(unsafe.Add(a, uint32(fM+aa<<(uint(ds)%32)))) = (du+du>>(uint(R)%32)+bL)>>(uint(R)%32) + dt + (dw+dv<<(uint(R)%32)+dw>>(uint(R)%32)+bL)&-256 + (int32(uint32(dy+int32(uint32(dy)>>(uint(R)%32))+bL)>>(uint(R)%32))+dx)<<(uint(bM)%32)
j:
	az = aa + 1
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[264])))
	if t < fN {
		goto k
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[265])))
	if fO < t {
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[262])))
	if az < fP {
		goto k
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[263])))
	if fQ < az {
		goto k
	}
	m.StepsLeft = b - 1
	aA = Fn7727(m, l0, az, t)
	a = m.M
	b = m.StepsLeft
	if aA == e {
		goto k
	}
	if aV != 0 {
		goto cc
	}
cd:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[268])))
	dz = 2
	fT = *(*int32)(unsafe.Add(a, uint32(fS+t<<(uint(dz)%32))))
	ah = 255
	dA = e & ah
	dB = (aA&ah - dA) * aV
	S = 8
	bN = 128
	dC = int32(uint32(e)>>(uint(S)%32)) & ah
	dD = (int32(uint32(aA)>>(uint(S)%32))&ah - dC) * aV
	bO = 16
	dE = int32(uint32(e)>>(uint(bO)%32)) & ah
	dF = (int32(uint32(aA)>>(uint(bO)%32))&ah - dE) * aV
	*(*int32)(unsafe.Add(a, uint32(fT+az<<(uint(dz)%32)))) = (dB+dB>>(uint(S)%32)+bN)>>(uint(S)%32) + dA + (dD+dC<<(uint(S)%32)+dD>>(uint(S)%32)+bN)&-256 + (int32(uint32(dF+int32(uint32(dF)>>(uint(S)%32))+bN)>>(uint(S)%32))+dE)<<(uint(bO)%32)
k:
	aa = az
	goto bi
ca:
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[269])))
	if ay == fK {
		goto j
	}
	goto cb
cc:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[269])))
	if aA == fR {
		goto k
	}
	goto cd
bk:
	bP = aw + 1
	bQ = aB - 65536
	goto w
B:
	dP = 0
	goto J
F:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if dH < E {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	eW = base.F64_div(base.F64_convert_i32_s(fU-dI), base.F64_convert_i32_s(dH-T))
	*(*int32)(unsafe.Add(a, uint32(D))) = dI - base.I32_trunc_sat_f64_s(base.F64_mul(eW, base.F64_convert_i32_s(T-E)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if dJ <= w {
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = fV + base.I32_trunc_sat_f64_s(base.F64_mul(eW, base.F64_convert_i32_s(w-dJ)))
	bS = w
	goto q
G:
	if w < U {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	eX = base.F64_div(base.F64_convert_i32_s(fW-dK), base.F64_convert_i32_s(U-T))
	*(*int32)(unsafe.Add(a, uint32(D))) = dK + base.I32_trunc_sat_f64_s(base.F64_mul(eX, base.F64_convert_i32_s(w-T)))
	*(*int32)(unsafe.Add(a, uint32(C))) = w
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	if E <= dL {
		goto m
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	dO = fX - base.I32_trunc_sat_f64_s(base.F64_mul(eX, base.F64_convert_i32_s(dL-E)))
	goto I
H:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	fY = *(*int32)(unsafe.Add(a, uint32(D)))
	bR = dM + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(dM-fY), base.F64_convert_i32_s(U-T)), base.F64_convert_i32_s(w-U)))
	bS = w
	goto q
C:
	dY = 0
	goto O
K:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dQ < F {
		goto C
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	f0 = *(*int32)(unsafe.Add(a, uint32(q)))
	eY = base.F64_div(base.F64_convert_i32_s(f0-dR), base.F64_convert_i32_s(dQ-V))
	*(*int32)(unsafe.Add(a, uint32(C))) = dR - base.I32_trunc_sat_f64_s(base.F64_mul(eY, base.F64_convert_i32_s(V-F)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if dS <= x {
		goto n
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(q)))
	bT = f1 + base.I32_trunc_sat_f64_s(base.F64_mul(eY, base.F64_convert_i32_s(x-dS)))
	bU = x
	goto r
L:
	if x < W {
		goto C
	}
	dT = *(*int32)(unsafe.Add(a, uint32(C)))
	f2 = *(*int32)(unsafe.Add(a, uint32(q)))
	eZ = base.F64_div(base.F64_convert_i32_s(f2-dT), base.F64_convert_i32_s(W-V))
	*(*int32)(unsafe.Add(a, uint32(C))) = dT + base.I32_trunc_sat_f64_s(base.F64_mul(eZ, base.F64_convert_i32_s(x-V)))
	*(*int32)(unsafe.Add(a, uint32(D))) = x
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if F <= dU {
		goto n
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	dX = f3 - base.I32_trunc_sat_f64_s(base.F64_mul(eZ, base.F64_convert_i32_s(dU-F)))
	goto N
M:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	f4 = *(*int32)(unsafe.Add(a, uint32(C)))
	bT = dV + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(dV-f4), base.F64_convert_i32_s(W-V)), base.F64_convert_i32_s(x-W)))
	bU = x
	goto r
P:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[261])))
	if 2 <= bV {
		goto ce
	}
	if k < o {
		goto cf
	}
	d0 = o
cg:
	if o < k {
		goto ch
	}
	d1 = o
ci:
	aW = d0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(d1 < aW) {
		m.StepsLeft = b - 1
		Fn7725(m, l0, f, aW, l5)
		a = m.M
		b = m.StepsLeft
		aW = aW + 1
		goto cj
	}
ck:
	goto c
ce:
	dZ = int32(uint32(bV) >> 1)
	m.StepsLeft = b - 1
	Fn7735(m, l0, f-dZ, o, f+bV+(dZ^-1), k, l5)
	a = m.M
	b = m.StepsLeft
	goto ck
cf:
	d0 = k
	goto cg
ch:
	d1 = k
	goto ci
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[261])))
	if 2 <= bW {
		goto cl
	}
	if f < j {
		goto cm
	}
	eb = j
cn:
	if j < f {
		goto co
	}
	ec = j
cp:
	aZ = eb
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(ec < aZ) {
		m.StepsLeft = b - 1
		Fn7725(m, l0, aZ, k, l5)
		a = m.M
		b = m.StepsLeft
		aZ = aZ + 1
		goto cq
	}
D:
	goto c
cl:
	d2 = int32(uint32(bW) >> 1)
	aC = k + bW + (d2 ^ -1)
	ai = k - d2
	if base.B2i32(j != f)|base.B2i32(aC != ai) == 0 {
		goto cr
	}
	if aC < ai {
		goto cs
	}
	bX = aC
ct:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d3 = f6 - 1
	if bX < d3 {
		goto cu
	}
	d4 = d3
cv:
	if ai < aC {
		goto cw
	}
	bY = aC
cx:
	d5 = 0
	if d5 < bY {
		goto cy
	}
	d6 = d5
cz:
	if f < j {
		goto cA
	}
	bZ = f
cB:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = f7 - 1
	if bZ < d7 {
		goto cC
	}
	d8 = d7
cD:
	if j < f {
		goto cE
	}
	b0 = f
cF:
	d9 = 0
	if d9 < b0 {
		goto cG
	}
	ea = d9
cH:
	aX = ea
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d8 < aX {
		goto D
	}
	aY = d6
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY <= d4 {
		goto cK
	}
	aX = aX + 1
	goto cI
cr:
	m.StepsLeft = b - 1
	Fn7725(m, l0, f, ai, l5)
	a = m.M
	b = m.StepsLeft
	goto D
cs:
	bX = ai
	goto ct
cu:
	d4 = bX
	goto cv
cw:
	bY = ai
	goto cx
cy:
	d6 = bY
	goto cz
cA:
	bZ = j
	goto cB
cC:
	d8 = bZ
	goto cD
cE:
	b0 = j
	goto cF
cG:
	ea = b0
	goto cH
cK:
	m.StepsLeft = b - 1
	Fn7725(m, l0, aX, aY, l5)
	a = m.M
	b = m.StepsLeft
	aY = aY + 1
	goto cJ
cm:
	eb = f
	goto cn
co:
	ec = f
	goto cp
R:
	h = base.F64_add(H, aK)
	goto a
S:
	m.StepsLeft = b - 1
	gt = Fn10506(m, H)
	a = m.M
	b = m.StepsLeft
	h = gt
	goto a
T:
	switch a2 - 2 {
	case 0:
		goto cL
	case 1:
	default:
		cg = H
		goto s
	}
	h = float64(-3.141592653589793)
	goto a
cL:
	h = float64(3.141592653589793)
	goto a
U:
	h = base.F64_copysign(float64(1.5707963267948966), H)
	goto a
cM:
	gw = *(*float64)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[266])))
	cg = gw
	goto s
V:
	if aD != 2146435072 {
		goto cM
	}
	gu = *(*float64)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[267])))
	h = gu
	goto a
W:
	h = base.F64_copysign(float64(1.5707963267948966), H)
	goto a
X:
	if uint32(aD+67108864) < uint32(a3) {
		aL = float64(0)
		goto Z
	}
	goto Y
ac:
	h = base.F64_add(base.F64_add(aL, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
ab:
	h = base.F64_sub(float64(3.141592653589793), base.F64_add(aL, float64(-1.2246467991473532e-16)))
	goto a
aa:
	h = base.F64_neg(aL)
	goto a
cN:
	cd = a5
	bg = eo
	eN = a4
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == b4 {
		goto c
	}
	eO = cd + 1
	eP = eN + (bg^-1)>>31
	eQ = eP - b3
	bh = eQ
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh < eQ+aF {
		goto cQ
	}
	if 0 <= bg {
		goto cR
	}
	eR = b5
cS:
	cd = eO
	bg = eR + bg
	eN = eP
	goto cO
ad:
	f8 = m.G0
	aE = f8 - 16
	m.G0 = aE
	b2 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(b2) <= 1072243195 {
		goto cT
	}
	if 2146435072 <= uint32(b2) {
		X = base.F64_sub(h, h)
		goto l
	}
	m.StepsLeft = b - 1
	f9 = Fn10509(m, h, aE)
	a = m.M
	b = m.StepsLeft
	bm = *(*float64)(unsafe.Add(a, uint32(aE)+8))
	bn = *(*float64)(unsafe.Add(a, uint32(aE)))
	switch f9&3 - 1 {
	case 0:
		goto cU
	case 1:
		goto cV
	case 2:
		goto cW
	default:
	}
	m.StepsLeft = b - 1
	gy = Fn10508(m, bn, bm)
	a = m.M
	b = m.StepsLeft
	X = gy
l:
	m.G0 = aE + 16
	if base.F64_ne(X, float64(0)) != 0 {
		goto cX
	}
	aF = 1
cY:
	ga = base.B2i32(f < j)
	if f < j {
		goto cZ
	}
	a4 = o
c0:
	b3 = base.I32_div_s(aF, int32(2))
	el = a4 - b3
	if j < f {
		goto c1
	}
	a5 = f
c2:
	a6 = el
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6 < el+aF {
		goto c4
	}
	if f < j {
		goto c5
	}
	b4 = f
c6:
	em = 1
	en = (aj - ak) << (uint(em) % 32)
	b5 = aj << (uint(em) % 32)
	eo = b5 - ak
	if f < j {
		goto c7
	}
	ep = a0
c8:
	if ep <= 0 {
		goto cN
	}
	b6 = a5
	a7 = eo
	eq = a4
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 == b4 {
		goto c
	}
	er = b6 + 1
	es = eq + int32(uint32(a7^-1)>>31)
	et = es - b3
	a8 = et
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 < et+aF {
		goto db
	}
	if 0 <= a7 {
		goto dc
	}
	eu = b5
dd:
	b6 = er
	a7 = eu + a7
	eq = es
	goto c9
cT:
	if uint32(b2) < 1044816030 {
		X = float64(1)
		goto l
	}
	m.StepsLeft = b - 1
	gx = Fn10508(m, h, float64(0))
	a = m.M
	b = m.StepsLeft
	X = gx
	goto l
cW:
	m.StepsLeft = b - 1
	gB = Fn10510(m, bn, bm, 1)
	a = m.M
	b = m.StepsLeft
	X = gB
	goto l
cV:
	m.StepsLeft = b - 1
	gA = Fn10508(m, bn, bm)
	a = m.M
	b = m.StepsLeft
	X = base.F64_neg(gA)
	goto l
cU:
	m.StepsLeft = b - 1
	gz = Fn10510(m, bn, bm, 1)
	a = m.M
	b = m.StepsLeft
	X = base.F64_neg(gz)
	goto l
cX:
	ei = 1
	ej = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(dG), X))
	if uint32(ej) <= uint32(ei) {
		goto de
	}
	ek = ej
df:
	aF = ek
	goto cY
de:
	ek = ei
	goto df
cZ:
	a4 = k
	goto c0
c1:
	a5 = j
	goto c2
c4:
	m.StepsLeft = b - 1
	Fn7725(m, l0, a5, a6, l5)
	a = m.M
	b = m.StepsLeft
	a6 = a6 + 1
	goto c3
c5:
	b4 = j
	goto c6
c7:
	ep = 0 - a0
	goto c8
db:
	m.StepsLeft = b - 1
	Fn7725(m, l0, er, a8, l5)
	a = m.M
	b = m.StepsLeft
	a8 = a8 + 1
	goto da
dc:
	eu = en
	goto dd
ae:
	if uint32(b7) < 1045430272 {
		Y = h
		goto e
	}
	m.StepsLeft = b - 1
	gC = Fn10510(m, h, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	Y = gC
	goto e
af:
	Y = base.F64_sub(h, h)
	goto e
ai:
	m.StepsLeft = b - 1
	gG = Fn10508(m, bp, bo)
	a = m.M
	b = m.StepsLeft
	Y = base.F64_neg(gG)
	goto e
ah:
	m.StepsLeft = b - 1
	gF = Fn10510(m, bp, bo, 1)
	a = m.M
	b = m.StepsLeft
	Y = base.F64_neg(gF)
	goto e
ag:
	m.StepsLeft = b - 1
	gE = Fn10508(m, bp, bo)
	a = m.M
	b = m.StepsLeft
	Y = gE
	goto e
aj:
	ev = 1
	ew = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(dG), Y))
	if uint32(ew) <= uint32(ev) {
		goto dg
	}
	ex = ew
dh:
	aH = ex
	goto ak
dg:
	ex = ev
	goto dh
al:
	a9 = f
	goto am
an:
	ba = o
	goto ao
aq:
	m.StepsLeft = b - 1
	Fn7725(m, l0, bb, ba, l5)
	a = m.M
	b = m.StepsLeft
	bb = bb + 1
	goto ap
ar:
	b9 = o
	goto as
at:
	eC = 0 - a1
	goto au
av:
	cb = ba
	bc = eB
	eD = a9
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb == b9 {
		goto c
	}
	eE = cb + 1
	eF = eD + int32(uint32(bc^-1)>>31)
	eG = eF - b8
	bd = eG
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bd < eG+aH {
		goto dk
	}
	if 0 <= bc {
		goto dl
	}
	eH = ca
dm:
	cb = eE
	bc = eH + bc
	eD = eF
	goto di
dk:
	m.StepsLeft = b - 1
	Fn7725(m, l0, bd, eE, l5)
	a = m.M
	b = m.StepsLeft
	bd = bd + 1
	goto dj
dl:
	eH = eA
	goto dm
ay:
	m.StepsLeft = b - 1
	Fn7725(m, l0, bf, eJ, l5)
	a = m.M
	b = m.StepsLeft
	bf = bf + 1
	goto ax
az:
	eM = eA
	goto aA
cQ:
	m.StepsLeft = b - 1
	Fn7725(m, l0, eO, bh, l5)
	a = m.M
	b = m.StepsLeft
	bh = bh + 1
	goto cP
cR:
	eR = en
	goto cS
}
func Fn8345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, c, t, h, z, A, o, n, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, N, aw, ax, ay, O, d, B, C, p, P, i, az int32
	var aA, aB, aC, aD, aE, w, aF, Q, aG, R, aH, S, aI, T, U, aJ int32
	var aK, aL, V, e, D, E, q, j, aM, aN, aO, aP, W, aQ, aR, aS int32
	var F, aT, X, aU, aV, aW, aX, aY, Y, aZ, a0, f, G, H, r, k int32
	var a1, a2, a3, a4, a5, a6, u, a7, Z, a8, x, a9, I, ba, aa, ab int32
	var bb, y, ac, bc, ad, g, J, K, s, l, bd, be, bf, bg, bh, bi int32
	var ae, bj, bk, bl, af, bm, ag, bn, ah, bo, bp, bq, L, v, ai, br int32
	var bs, bt int32
	aj = m.G0
	c = aj - 160
	m.G0 = c
	m.StepsLeft = b - 1
	Fn10630(m, c, l1, 128)
	a = m.M
	b = m.StepsLeft
	t = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if t == 32 {
			break
		}
		bt = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		*(*int32)(unsafe.Add(a, uint32(c+128+t))) = bt
		t = t + 4
		continue
		break
	}
	h = -64
	z = c
	A = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if h != 0 {
			o = c + 128
			n = 2
			ak = *(*int32)(unsafe.Add(a, uint32(z)))
			al = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[270]))))
			am = *(*int32)(unsafe.Add(a, uint32(al<<(uint(n)%32)+o)))
			an = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[271]))))
			ao = *(*int32)(unsafe.Add(a, uint32(an<<(uint(n)%32)+o)))
			ap = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[272]))))
			aq = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(n)%32)+o)))
			ar = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[273]))))
			as = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(n)%32)+o)))
			at = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[274]))))
			au = *(*int32)(unsafe.Add(a, uint32(at<<(uint(n)%32)+o)))
			av = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[275]))))
			N = *(*int32)(unsafe.Add(a, uint32(av<<(uint(n)%32)+o)))
			aw = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[276]))))
			ax = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(n)%32)+o)))
			ay = int32(*(*int16)(unsafe.Add(a, uint32(h)+uint32(_consts[277]))))
			O = *(*int32)(unsafe.Add(a, uint32(ay<<(uint(n)%32)+o)))
			*(*int32)(unsafe.Add(a, uint32(o+(A^-1)&7<<(uint(n)%32)))) = ak + base.I32_rotl(am, int32(21)) + base.I32_rotl(ao&aq^(as&au^N&ax)^N&O^O, int32(25))
			h = h + n
			z = z + 4
			A = A + 1
			continue
		}
		break
		break
	}
	d = -64
	B = 0
	C = 10880896
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d != 0 {
			p = c + 128
			P = -1
			i = 2
			az = *(*int32)(unsafe.Add(a, uint32(C)))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[278]))))
			aB = *(*int32)(unsafe.Add(a, uint32(c+aA<<(uint(i)%32))))
			aC = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[270]))))
			aD = *(*int32)(unsafe.Add(a, uint32(aC<<(uint(i)%32)+p)))
			aE = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[271]))))
			w = *(*int32)(unsafe.Add(a, uint32(aE<<(uint(i)%32)+p)))
			aF = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[273]))))
			Q = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(i)%32)+p)))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[272]))))
			R = *(*int32)(unsafe.Add(a, uint32(aG<<(uint(i)%32)+p)))
			aH = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[276]))))
			S = *(*int32)(unsafe.Add(a, uint32(aH<<(uint(i)%32)+p)))
			aI = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[275]))))
			T = *(*int32)(unsafe.Add(a, uint32(aI<<(uint(i)%32)+p)))
			U = S & T
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[277]))))
			aK = *(*int32)(unsafe.Add(a, uint32(aJ<<(uint(i)%32)+p)))
			aL = int32(*(*int16)(unsafe.Add(a, uint32(d)+uint32(_consts[274]))))
			V = *(*int32)(unsafe.Add(a, uint32(aL<<(uint(i)%32)+p)))
			*(*int32)(unsafe.Add(a, uint32(p+(B^P)&7<<(uint(i)%32)))) = az + (aB + base.I32_rotl(aD, int32(21))) + base.I32_rotl(w&(Q&(R^P))^Q&S^U&w^T&R^aK&w^V&w^U^V, int32(25))
			d = d + i
			B = B + 1
			C = C + 4
			continue
		}
		break
		break
	}
	e = -64
	D = 10881088
	E = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 0 {
			q = c + 128
			j = 2
			aM = *(*int32)(unsafe.Add(a, uint32(D)))
			aN = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[279]))))
			aO = *(*int32)(unsafe.Add(a, uint32(c+aN<<(uint(j)%32))))
			aP = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[276]))))
			W = *(*int32)(unsafe.Add(a, uint32(aP<<(uint(j)%32)+q)))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[272]))))
			aR = *(*int32)(unsafe.Add(a, uint32(aQ<<(uint(j)%32)+q)))
			aS = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[273]))))
			F = *(*int32)(unsafe.Add(a, uint32(aS<<(uint(j)%32)+q)))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[271]))))
			X = *(*int32)(unsafe.Add(a, uint32(aT<<(uint(j)%32)+q)))
			aU = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[277]))))
			aV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(j)%32)+q)))
			aW = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[275]))))
			aX = *(*int32)(unsafe.Add(a, uint32(aW<<(uint(j)%32)+q)))
			aY = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[274]))))
			Y = *(*int32)(unsafe.Add(a, uint32(aY<<(uint(j)%32)+q)))
			aZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[270]))))
			a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<(uint(j)%32)+q)))
			*(*int32)(unsafe.Add(a, uint32(q+(E^-1)&7<<(uint(j)%32)))) = aM + (aO + (base.I32_rotl(W&aR^F&(W&X)^aV&X^aX&F^F&Y^Y, int32(25)) + base.I32_rotl(a0, int32(21))))
			e = e + j
			D = D + 4
			E = E + 1
			continue
		}
		break
		break
	}
	f = -64
	G = 10881280
	H = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if f != 0 {
			r = c + 128
			k = 2
			a1 = *(*int32)(unsafe.Add(a, uint32(G)))
			a2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[280]))))
			a3 = *(*int32)(unsafe.Add(a, uint32(c+a2<<(uint(k)%32))))
			a4 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[270]))))
			a5 = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(k)%32)+r)))
			a6 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[271]))))
			u = *(*int32)(unsafe.Add(a, uint32(a6<<(uint(k)%32)+r)))
			a7 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[273]))))
			Z = *(*int32)(unsafe.Add(a, uint32(a7<<(uint(k)%32)+r)))
			a8 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[275]))))
			x = *(*int32)(unsafe.Add(a, uint32(a8<<(uint(k)%32)+r)))
			a9 = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[272]))))
			I = *(*int32)(unsafe.Add(a, uint32(a9<<(uint(k)%32)+r)))
			ba = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[274]))))
			aa = *(*int32)(unsafe.Add(a, uint32(ba<<(uint(k)%32)+r)))
			ab = aa & u
			bb = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[276]))))
			y = *(*int32)(unsafe.Add(a, uint32(bb<<(uint(k)%32)+r)))
			ac = u & x
			bc = int32(*(*int16)(unsafe.Add(a, uint32(f)+uint32(_consts[277]))))
			ad = *(*int32)(unsafe.Add(a, uint32(bc<<(uint(k)%32)+r)))
			*(*int32)(unsafe.Add(a, uint32(r+(H^-1)&7<<(uint(k)%32)))) = a1 + (a3 + base.I32_rotl(a5, int32(21))) + base.I32_rotl(u&Z^x&(I&Z)^ab&I^x&aa^y&ac^y&I^x&y^u&y^ad&u^ab^ac^ad, int32(25))
			f = f + k
			G = G + 4
			H = H + 1
			continue
		}
		break
		break
	}
	g = -64
	J = 10881472
	K = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if g != 0 {
			s = c + 128
			l = 2
			bd = *(*int32)(unsafe.Add(a, uint32(J)))
			be = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[281]))))
			bf = *(*int32)(unsafe.Add(a, uint32(c+be<<(uint(l)%32))))
			bg = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[270]))))
			bh = *(*int32)(unsafe.Add(a, uint32(bg<<(uint(l)%32)+s)))
			bi = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[277]))))
			ae = *(*int32)(unsafe.Add(a, uint32(bi<<(uint(l)%32)+s)))
			bj = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[275]))))
			bk = *(*int32)(unsafe.Add(a, uint32(bj<<(uint(l)%32)+s)))
			bl = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[274]))))
			af = *(*int32)(unsafe.Add(a, uint32(bl<<(uint(l)%32)+s)))
			bm = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[273]))))
			ag = *(*int32)(unsafe.Add(a, uint32(bm<<(uint(l)%32)+s)))
			bn = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[271]))))
			ah = *(*int32)(unsafe.Add(a, uint32(bn<<(uint(l)%32)+s)))
			bo = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[272]))))
			bp = *(*int32)(unsafe.Add(a, uint32(bo<<(uint(l)%32)+s)))
			bq = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[276]))))
			L = *(*int32)(unsafe.Add(a, uint32(bq<<(uint(l)%32)+s)))
			*(*int32)(unsafe.Add(a, uint32(s+(K^-1)&7<<(uint(l)%32)))) = bd + (bf + base.I32_rotl(bh, int32(21))) + base.I32_rotl(ae&bk^(af&ag^ah&bp)^af&L^ag&ah&ae&L^L, int32(25))
			g = g + l
			J = J + 4
			K = K + 1
			continue
		}
		break
		break
	}
	v = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if v != 32 {
			ai = l0 + v
			br = *(*int32)(unsafe.Add(a, uint32(ai)))
			bs = *(*int32)(unsafe.Add(a, uint32(c+128+v)))
			*(*int32)(unsafe.Add(a, uint32(ai))) = br + bs
			v = v + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, c, int32(0), int32(128))
	m.G0 = c + 160
	m.StepsLeft = b
	return
}
func Fn8484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, c, aF, aG, aH, aI, h, k, l, o, d, U, V, aJ, p, W int32
	var q, f, X, Y, aK, Z, z, aa, ab, ac, ad, r, ae, s, t, aL int32
	var aM, af, ag, ah, g, e, i, A, ai, u, aj, B, ak, C, al, am int32
	var an, ao, D, ap, v, aq, E, ar, F, as, at, au, av, G, aw, w int32
	var ax, H, ay, I, az, aA, aB, j, x, J, aN, aO, aP, aQ, K, aR int32
	var aS, aT, aU, aC, L, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, a4 int32
	var a5, N, a6, a7, O, a8, a9, ba, bb, P, bc, bd, Q, be, y, bf int32
	var bg, bh, R, bi, bj, bk, bl, bm, S, aD, bn, T, bo, bp, bq, br int32
	var bs, bt, bu int32
	aE = m.G0
	c = aE - 16
	m.G0 = c
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	m.StepsLeft = b - 1
	aH = Fn8421(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto b
	}
	h = l0
	k = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto s
	}
	if l3 == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aP = Fn8421(m, l2, c+12, c+8, 3)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = 66
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(aR)
	aS = 10267
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 3
j:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aU
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
t:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bp
	m.StepsLeft = b - 1
	Fn8668(m, d, 4531, l2)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bs
	m.StepsLeft = b - 1
	bt = Fn8421(m, l2, c+12, c+8, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		h = i
		k = e
		goto f
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	h = i
	k = e
	goto f
h:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bf != 128 {
		goto u
	}
	m.StepsLeft = b - 1
	bk = Fn8421(m, l2, c+12, c+8, e+2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = bm
v:
	aD = 8
	bn = y<<(uint(aD)%32) | int32(uint32(y&65280)>>(uint(aD)%32))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(bn)
	T = S + 2
	goto g
k:
	if uint32(n) <= 127 {
		goto w
	}
	if uint32(n-161) <= 62 {
		goto x
	}
	if 32382 < uint32(n) {
		goto t
	}
	y = n
	goto h
l:
	if d != 0 {
		goto y
	}
	L = 0
z:
	if L|base.B2i32(d == 0) != 0 {
		n = L
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aW
	m.StepsLeft = b - 1
	Fn8668(m, d, 4531, l2)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	m.StepsLeft = b - 1
	a0 = Fn8421(m, l2, c+12, c+8, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		h = i
		k = e
		goto f
	}
	goto b
s:
	l = k - 1
	o = h + 4
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(d) <= 1119 {
		goto A
	}
	U = d << 1
	if uint32(d+-8192) <= 4351 {
		p = U + 10905232
		goto i
	}
	if uint32(d-19968) <= 20991 {
		p = U + 10890384
		goto i
	}
	V = *(*int32)(unsafe.Add(a, _consts[282]))
	if uint32(d) < uint32(V) {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[283]))
	if uint32(aJ) <= uint32(d) {
		goto m
	}
	p = (d-V)<<1 + 10972304
i:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if W != 0 {
		q = W
		goto n
	}
m:
	switch d - 65504 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
	if d == 165 {
		goto E
	}
	if d != 8741 {
		goto F
	}
	f = 8514
c:
	if base.B2i32(l == 0)|base.B2i32(10 <= uint32(d-48)) != 0 {
		r = f
		goto o
	}
	X = f
	Y = 0
G:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if aK != 8419 {
		g = X
		e = l
		i = o
		goto e
	}
	if d == 48 {
		goto H
	}
	Z = d + 10101
I:
	if Y != 0 {
		goto J
	}
	z = Z
K:
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(z&aa, ab)
	ad = 8
	g = ac<<(uint(ad)%32) + (z-ac*ab+2849)&aa
	e = k - 2
	i = h + ad
e:
	if d == 169 {
		goto L
	}
	if d == 174 {
		goto M
	}
	if uint32(d-8194) <= 4759 {
		goto N
	}
	if uint32(d-126980) <= 1724 {
		goto O
	}
	if 1565 < uint32(d-1042477) {
		j = g
		goto d
	}
	av = d - 983040
	G = 14
	aw = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = aw
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G <= w {
		goto R
	}
	ax = w + (G - 1)
	H = int32(uint32(ax) >> 1)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax&-2)+uint32(_consts[284]))))
	if av < ay {
		goto S
	}
	if uint32(av) <= uint32(ay) {
		I = H
		goto p
	}
	w = H + 1
	goto Q
o:
	if base.B2i32(l == 0)|base.B2i32(18 < uint32(d-127464)) != 0 {
		g = r
		e = l
		i = o
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 19 < uint32(ae-127463) {
		g = r
		e = l
		i = o
		goto e
	}
	s = 11243248
	t = -40
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		g = r
		e = l
		i = o
		goto e
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aL+127397 == d {
		goto U
	}
V:
	s = s + 2
	t = t + 4
	goto T
W:
	if l == 0 {
		r = q
		goto o
	}
	X = q
	Y = 1
	goto G
n:
	if d == 35 {
		goto W
	}
	f = q
	goto c
A:
	p = d<<1 + 10919376
	goto i
D:
	f = 8780
	goto c
C:
	f = 8562
	goto c
B:
	f = 8561
	goto c
E:
	f = 8559
	goto c
X:
	f = 8541
	goto c
F:
	if d == 65293 {
		goto X
	}
	if d != 65340 {
		q = 0
		goto n
	}
	f = 8512
	goto c
H:
	Z = 10288
	goto I
J:
	z = 9660
	goto K
Y:
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	ag = 94
	ah = base.I32_div_u_s(af, ag)
	g = af - ah*ag + ah<<8 + 2849
	e = k - 2
	i = h + 8
	goto e
U:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(s+1))))
	if ae == aM+127397 {
		goto Y
	}
	goto V
L:
	y = 30549
	goto h
M:
	y = 30550
	goto h
d:
	if 4294925919 < uint32(j-41377) {
		n = j
		goto k
	}
	x = 11553
	J = 10972768
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 11647 {
		goto aa
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if d == aN {
		aC = x
		goto l
	}
	x = x + 1
	J = J + 2
	goto Z
N:
	A = 112
	ai = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = ai
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= u {
		goto ad
	}
	aj = u + (A - 1)
	B = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj&-2)+uint32(_consts[286]))))
	if d < ak {
		goto ae
	}
	if uint32(d) <= uint32(ak) {
		C = B
		goto q
	}
	u = B + 1
	goto ac
af:
	if C < 0 {
		j = g
		goto d
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[287]))))
	am = 94
	an = base.I32_div_u_s(al, am)
	j = an<<8 + (al-an*am+2849)&65535
	goto d
q:
	goto af
ad:
	C = -1
	goto q
ae:
	A = B
	ai = u
	goto ab
O:
	ao = d - 65536
	D = 508
	ap = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = ap
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D <= v {
		goto ai
	}
	aq = v + (D - 1)
	E = int32(uint32(aq) >> 1)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq&-2)+uint32(_consts[288]))))
	if ao < ar {
		goto aj
	}
	if uint32(ao) <= uint32(ar) {
		F = E
		goto r
	}
	v = E + 1
	goto ah
ak:
	if F < 0 {
		j = g
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[289]))))
	at = 94
	au = base.I32_div_u_s(as, at)
	j = au<<8 + (as-au*at+2849)&65535
	goto d
r:
	goto ak
ai:
	F = -1
	goto r
aj:
	D = E
	ap = v
	goto ag
al:
	if I < 0 {
		j = g
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[290]))))
	aA = 94
	aB = base.I32_div_u_s(az, aA)
	j = aB<<8 + (az-aB*aA+2849)&65535
	goto d
p:
	goto al
R:
	I = -1
	goto p
S:
	G = H
	aw = w
	goto P
aa:
	aC = 0
	goto l
y:
	L = aC
	goto z
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a2 == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	a4 = Fn8421(m, l2, c+12, c+8, e+4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = 66
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(a6)
	a7 = 10267
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	O = N + 3
an:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(n)
	T = O + 1
	goto g
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = a3
	goto an
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 32 {
		goto ao
	}
	m.StepsLeft = b - 1
	ba = Fn8421(m, l2, c+12, c+8, e+4)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = 73
	*(*uint8)(unsafe.Add(a, uint32(P)+2)) = uint8(bc)
	bd = 10267
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 32
	Q = P + 3
ap:
	be = n & 127
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(be)
	T = Q + 1
	goto g
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = a9
	goto ap
u:
	m.StepsLeft = b - 1
	bg = Fn8421(m, l2, c+12, c+8, e+5)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = 66
	*(*uint8)(unsafe.Add(a, uint32(R)+2)) = uint8(bi)
	bj = 9243
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 128
	S = R + 3
	goto v
}
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, R, S, f, e, v, c, T, aT, w int32
	var U, aU, n, V, x, W, X, Y, g, o, y, Z, z, l, aV, aa int32
	var ab, ac, aW, k, aX, ad, A, ae, af, ag, aY, aZ, a0, a1, a2, ah int32
	var p, q, a3, a4, a5, a6, a7, a8, a9, ba, bb, B, ai, r, aj, C int32
	var ak, D, al, am, an, ao, E, ap, s, aq, F, ar, G, as, at, au int32
	var av, H, aw, t, ax, I, ay, J, az, aA, aB, aC, bc, bd, be, bf int32
	var bg, bh, bi, aD, aE, aF, u, K, L, aG, j, i, h, aH, aI, bj int32
	var bk, bl, N, O, aJ, aK, aL, aM, P, Q, bm, bn int32
	aN = m.G0
	d = aN - 16
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	aR = Fn8421(m, l2, d+12, d+8, l1+base.B2i32(aQ != 0))
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto s
	}
	S = 0
t:
	f = l0
	e = l1
	v = S
	c = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto u
	}
	w = c << 1
	if uint32(c) <= 1119 {
		n = w + 10919376
		goto g
	}
	if uint32(c+-8192) <= 4351 {
		n = w + 10905232
		goto g
	}
	if uint32(c-19968) <= 20991 {
		n = w + 10890384
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[282]))
	if uint32(c) < uint32(U) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[283]))
	if uint32(aU) <= uint32(c) {
		goto k
	}
	n = (c-U)<<1 + 10972304
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		g = V
		goto a
	}
v:
	switch c - 65504 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	if c == 165 {
		g = 8559
		goto a
	}
	if c != 8741 {
		goto z
	}
	g = 8514
a:
	if base.B2i32(c == 0)|base.B2i32(4294934400 < uint32(g-32896)) != 0 {
		k = g
		goto f
	}
	o = 11553
	y = 10972768
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 11647 {
		goto B
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if c == aW {
		k = o
		goto f
	}
	o = o + 1
	y = y + 2
	goto A
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
C:
	S = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto C
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bn
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto h
u:
	if e == 0 {
		goto h
	}
	T = 1
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + 4
	e = e - T
	v = T
	c = aT
	goto j
f:
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) == 0 {
		goto E
	}
	if uint32(c-127464) <= 18 {
		goto F
	}
	if c == 169 {
		goto G
	}
	if c == 174 {
		goto H
	}
	if uint32(c-8194) <= 4759 {
		goto I
	}
	if uint32(c-126980) <= 1724 {
		goto J
	}
	if 1565 < uint32(c-1042477) {
		goto d
	}
	av = c - 983040
	H = 14
	aw = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = aw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H <= t {
		goto M
	}
	ax = t + (H - 1)
	I = int32(uint32(ax) >> 1)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax&-2)+uint32(_consts[284]))))
	if av < ay {
		goto N
	}
	if uint32(av) <= uint32(ay) {
		J = I
		goto l
	}
	t = I + 1
	goto L
O:
	g = 0
	goto a
y:
	g = 8780
	goto a
x:
	g = 8562
	goto a
w:
	g = 8561
	goto a
P:
	W = 65535
	X = 94
	Y = base.I32_div_u_s(x&W, X)
	k = (Y<<8 | (x - Y*X) + 32545) & W
	goto f
k:
	x = c - 57344
	if uint32(x) <= 1879 {
		goto P
	}
	goto v
Q:
	g = 8541
	goto a
z:
	if c == 65293 {
		goto Q
	}
	if c != 65340 {
		goto O
	}
	g = 8512
	goto a
B:
	Z = 0
	z = 10973296
	l = Z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 376 {
		k = Z
		goto f
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aV != c {
		z = z + 2
		l = l + 1
		goto R
	}
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(l&aa, ab)
	k = (l - ac*ab + ac<<8 + 31009) & aa
	goto f
m:
	goto D
i:
	f = P
	e = Q
	v = 0
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	P = aK
	Q = aL
	goto i
c:
	aH = int32(uint32(h)>>8) & 255
	if uint32(aH) < 95 {
		goto S
	}
	aI = 177
T:
	bj = int32(uint32(aH+511)>>1) + aI
	m.StepsLeft = b - 1
	bk = Fn8421(m, l2, d+12, d+8, i+2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = h & 255
	if h&256 != 0 {
		goto U
	}
	aJ = O + 126
V:
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bj)
	aK = j
	aL = i
	aM = N + 2
	goto n
o:
	if uint32(u) <= 255 {
		goto W
	}
	j = L
	i = K
	h = u
	goto c
X:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285])))
	aE = 94
	aF = base.I32_div_u_s(aD, aE)
	u = aF<<8 | (aD - aF*aE) + 8481
	K = e - 1
	L = f + 4
	goto o
d:
	if k != 0 {
		goto Y
	}
	aC = c
Z:
	if aC == 0 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	m.StepsLeft = b - 1
	Fn8668(m, c, 4540, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn8421(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
E:
	if e == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX != 8419 {
		goto d
	}
	if c == 48 {
		goto ac
	}
	ad = c + 10101
ad:
	if c == 35 {
		goto ae
	}
	A = ad
af:
	ae = 65535
	af = 94
	ag = base.I32_div_u_s(A&ae, af)
	j = f + 4
	i = e - 1
	h = (A - ag*af + ag<<8 + 8481) & ae
	goto c
ab:
	if l3 != 0 {
		goto d
	}
	goto m
ac:
	ad = 10288
	goto ad
ae:
	A = 9660
	goto af
F:
	if e == 0 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 19 < uint32(ah-127463) {
		goto p
	}
	p = 11243248
	q = -40
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto p
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if a3+127397 == c {
		goto ai
	}
aj:
	p = p + 2
	q = q + 4
	goto ah
ag:
	if l3 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	m.StepsLeft = b - 1
	Fn8668(m, c, 4540, l2)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	goto h
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6
	m.StepsLeft = b - 1
	Fn8668(m, c, 4540, l2)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	m.StepsLeft = b - 1
	ba = Fn8421(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
ai:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if ah == a4+127397 {
		goto X
	}
	goto aj
G:
	j = f
	i = e
	h = 36181
	goto c
H:
	j = f
	i = e
	h = 36182
	goto c
I:
	B = 112
	ai = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ai
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B <= r {
		goto am
	}
	aj = r + (B - 1)
	C = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj&-2)+uint32(_consts[286]))))
	if c < ak {
		goto an
	}
	if uint32(c) <= uint32(ak) {
		D = C
		goto q
	}
	r = C + 1
	goto al
ao:
	if D < 0 {
		goto d
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[287]))))
	am = 94
	an = base.I32_div_u_s(al, am)
	j = f
	i = e
	h = an<<8 + (al-an*am+33)&65535 + 8448
	goto c
q:
	goto ao
am:
	D = -1
	goto q
an:
	B = C
	ai = r
	goto ak
J:
	ao = c - 65536
	E = 508
	ap = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ap
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= s {
		goto ar
	}
	aq = s + (E - 1)
	F = int32(uint32(aq) >> 1)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq&-2)+uint32(_consts[288]))))
	if ao < ar {
		goto as
	}
	if uint32(ao) <= uint32(ar) {
		G = F
		goto r
	}
	s = F + 1
	goto aq
at:
	if G < 0 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[289]))))
	at = 94
	au = base.I32_div_u_s(as, at)
	j = f
	i = e
	h = au<<8 + (as-au*at+33)&65535 + 8448
	goto c
r:
	goto at
ar:
	G = -1
	goto r
as:
	E = F
	ap = s
	goto ap
au:
	if J < 0 {
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[290]))))
	aA = 94
	aB = base.I32_div_u_s(az, aA)
	j = f
	i = e
	h = aB<<8 + (az-aB*aA+33)&65535 + 8448
	goto c
l:
	goto au
M:
	J = -1
	goto l
N:
	H = I
	aw = t
	goto K
Y:
	aC = 0
	goto Z
aa:
	u = k
	K = e
	L = f
	goto o
W:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(u)
	aK = L
	aL = K
	aM = aG + 1
	goto n
S:
	aI = 113
	goto T
U:
	aJ = O - base.B2i32(uint32(O) < 96) + 32
	goto V
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, d, aO, aP, aQ, aR, aS, R, S, f, e, v, c, T, aT, w int32
	var U, aU, n, V, x, W, X, Y, g, o, y, Z, z, l, aV, aa int32
	var ab, ac, aW, k, aX, ad, A, ae, af, ag, aY, aZ, a0, a1, a2, ah int32
	var p, q, a3, a4, a5, a6, a7, a8, a9, ba, bb, B, ai, r, aj, C int32
	var ak, D, al, am, an, ao, E, ap, s, aq, F, ar, G, as, at, au int32
	var av, H, aw, t, ax, I, ay, J, az, aA, aB, aC, bc, bd, be, bf int32
	var bg, bh, bi, aD, aE, aF, u, K, L, aG, j, i, h, aH, aI, bj int32
	var bk, bl, N, O, aJ, aK, aL, aM, P, Q, bm, bn int32
	aN = m.G0
	d = aN - 16
	m.G0 = d
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	aR = Fn8421(m, l2, d+12, d+8, l1+base.B2i32(aQ != 0))
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R != 0 {
		goto s
	}
	S = 0
t:
	f = l0
	e = l1
	v = S
	c = R
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto u
	}
	w = c << 1
	if uint32(c) <= 1119 {
		n = w + 10919376
		goto g
	}
	if uint32(c+-8192) <= 4351 {
		n = w + 10905232
		goto g
	}
	if uint32(c-19968) <= 20991 {
		n = w + 10890384
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[282]))
	if uint32(c) < uint32(U) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[283]))
	if uint32(aU) <= uint32(c) {
		goto k
	}
	n = (c-U)<<1 + 10972304
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if V != 0 {
		g = V
		goto a
	}
v:
	switch c - 65504 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	if c == 165 {
		g = 8559
		goto a
	}
	if c != 8741 {
		goto z
	}
	g = 8514
a:
	if base.B2i32(c == 0)|base.B2i32(4294934400 < uint32(g-32896)) != 0 {
		k = g
		goto f
	}
	o = 11553
	y = 10972768
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 11647 {
		goto B
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if c == aW {
		k = o
		goto f
	}
	o = o + 1
	y = y + 2
	goto A
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
C:
	S = 1
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	goto C
h:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bn
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c
	goto h
u:
	if e == 0 {
		goto h
	}
	T = 1
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	f = f + 4
	e = e - T
	v = T
	c = aT
	goto j
f:
	if base.B2i32(c != 35)&base.B2i32(9 < uint32(c-48)) == 0 {
		goto E
	}
	if uint32(c-127464) <= 18 {
		goto F
	}
	if c == 169 {
		goto G
	}
	if c == 174 {
		goto H
	}
	if uint32(c-8482) <= 4471 {
		goto I
	}
	if uint32(c-126980) <= 1724 {
		goto J
	}
	if 2488 < uint32(c-1041605) {
		goto d
	}
	av = c - 983040
	H = 15
	aw = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = aw
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H <= t {
		goto M
	}
	ax = t + (H - 1)
	I = int32(uint32(ax) >> 1)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax&-2)+uint32(_consts[291]))))
	if av < ay {
		goto N
	}
	if uint32(av) <= uint32(ay) {
		J = I
		goto l
	}
	t = I + 1
	goto L
O:
	g = 0
	goto a
y:
	g = 8780
	goto a
x:
	g = 8562
	goto a
w:
	g = 8561
	goto a
P:
	W = 65535
	X = 94
	Y = base.I32_div_u_s(x&W, X)
	k = (Y<<8 | (x - Y*X) + 32545) & W
	goto f
k:
	x = c - 57344
	if uint32(x) <= 1879 {
		goto P
	}
	goto v
Q:
	g = 8541
	goto a
z:
	if c == 65293 {
		goto Q
	}
	if c != 65340 {
		goto O
	}
	g = 8512
	goto a
B:
	Z = 0
	z = 10973296
	l = Z
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 376 {
		k = Z
		goto f
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aV != c {
		z = z + 2
		l = l + 1
		goto R
	}
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(l&aa, ab)
	k = (l - ac*ab + ac<<8 + 31009) & aa
	goto f
m:
	goto D
i:
	f = P
	e = Q
	v = 0
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	P = aK
	Q = aL
	goto i
c:
	aH = int32(uint32(h)>>8) & 255
	if uint32(aH) < 95 {
		goto S
	}
	aI = 177
T:
	bj = int32(uint32(aH+511)>>1) + aI
	m.StepsLeft = b - 1
	bk = Fn8421(m, l2, d+12, d+8, i+2)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = h & 255
	if h&256 != 0 {
		goto U
	}
	aJ = O + 126
V:
	*(*uint8)(unsafe.Add(a, uint32(N)+1)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bj)
	aK = j
	aL = i
	aM = N + 2
	goto n
o:
	if uint32(u) <= 255 {
		goto W
	}
	j = L
	i = K
	h = u
	goto c
X:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292])))
	aE = 94
	aF = base.I32_div_u_s(aD, aE)
	u = aF<<8 | (aD - aF*aE) + 8481
	K = e - 1
	L = f + 4
	goto o
d:
	if k != 0 {
		goto Y
	}
	aC = c
Z:
	if aC == 0 {
		goto aa
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	m.StepsLeft = b - 1
	Fn8668(m, c, 4541, l2)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	m.StepsLeft = b - 1
	bh = Fn8421(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
E:
	if e == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX != 8419 {
		goto d
	}
	if c == 48 {
		goto ac
	}
	ad = c + 10226
ad:
	if c == 35 {
		goto ae
	}
	A = ad
af:
	ae = 65535
	af = 94
	ag = base.I32_div_u_s(A&ae, af)
	j = f + 4
	i = e - 1
	h = (ag<<8 | (A - ag*af) + 8481) & ae
	goto c
ab:
	if l3 != 0 {
		goto d
	}
	goto m
ac:
	ad = 10284
	goto ad
ae:
	A = 10263
	goto af
F:
	if e == 0 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 19 < uint32(ah-127463) {
		goto p
	}
	p = 11243248
	q = -40
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto p
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if a3+127397 == c {
		goto ai
	}
aj:
	p = p + 2
	q = q + 4
	goto ah
ag:
	if l3 == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aZ
	m.StepsLeft = b - 1
	Fn8668(m, c, 4541, l2)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a2
	goto h
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = a6
	m.StepsLeft = b - 1
	Fn8668(m, c, 4541, l2)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	m.StepsLeft = b - 1
	ba = Fn8421(m, l2, d+12, d+8, e)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		P = f
		Q = e
		goto i
	}
	goto e
ai:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(p+1))))
	if ah == a4+127397 {
		goto X
	}
	goto aj
G:
	j = f
	i = e
	h = 36464
	goto c
H:
	j = f
	i = e
	h = 36465
	goto c
I:
	B = 70
	ai = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = ai
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B <= r {
		goto am
	}
	aj = r + (B - 1)
	C = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj&-2)+uint32(_consts[293]))))
	if c < ak {
		goto an
	}
	if uint32(c) <= uint32(ak) {
		D = C
		goto q
	}
	r = C + 1
	goto al
ao:
	if D < 0 {
		goto d
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[294]))))
	am = 94
	an = base.I32_div_u_s(al, am)
	j = f
	i = e
	h = an<<8 + (al-an*am+33)&65535 + 8448
	goto c
q:
	goto ao
am:
	D = -1
	goto q
an:
	B = C
	ai = r
	goto ak
J:
	ao = c - 65536
	E = 387
	ap = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ap
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E <= s {
		goto ar
	}
	aq = s + (E - 1)
	F = int32(uint32(aq) >> 1)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq&-2)+uint32(_consts[295]))))
	if ao < ar {
		goto as
	}
	if uint32(ao) <= uint32(ar) {
		G = F
		goto r
	}
	s = F + 1
	goto aq
at:
	if G < 0 {
		goto d
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[296]))))
	at = 94
	au = base.I32_div_u_s(as, at)
	j = f
	i = e
	h = au<<8 + (as-au*at+33)&65535 + 8448
	goto c
r:
	goto at
ar:
	G = -1
	goto r
as:
	E = F
	ap = s
	goto ap
au:
	if J < 0 {
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[297]))))
	aA = 94
	aB = base.I32_div_u_s(az, aA)
	j = f
	i = e
	h = aB<<8 + (az-aB*aA+33)&65535 + 8448
	goto c
l:
	goto au
M:
	J = -1
	goto l
N:
	H = I
	aw = t
	goto K
Y:
	aC = 0
	goto Z
aa:
	u = k
	K = e
	L = f
	goto o
W:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(u)
	aK = L
	aL = K
	aM = aG + 1
	goto n
S:
	aI = 113
	goto T
U:
	aJ = O - base.B2i32(uint32(O) < 96) + 32
	goto V
}
func Fn8676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	bm = Fn4978(m, l2+18)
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
	if bq != 11556944 {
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
	ci = Fn8685(m, g, 11657232, 40, 11657312, 136)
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
	dF = int32(*(*uint16)(unsafe.Add(b, _consts[298])))
	dG = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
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
	dH = *(*int32)(unsafe.Add(b, uint32(cl<<2|4)+uint32(_consts[300])))
	if uint32(dH) < uint32(g) {
		goto ai
	}
	dI = *(*int32)(unsafe.Add(b, uint32(bd<<2)+uint32(_consts[300])))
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
	cP = int32(*(*uint16)(unsafe.Add(b, _consts[298])))
	cQ = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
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
	cR = *(*int32)(unsafe.Add(b, uint32(bU<<2|4)+uint32(_consts[300])))
	if uint32(cR) < uint32(N) {
		goto ax
	}
	cS = *(*int32)(unsafe.Add(b, uint32(aU<<2)+uint32(_consts[300])))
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
	bF = Fn8685(m, j, 11657232, 40, 11657312, 136)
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
	cF = *(*int32)(unsafe.Add(b, uint32(F&16777215<<2)+uint32(_consts[301])))
	aI = cF
m:
	*(*int32)(unsafe.Add(b, uint32(s))) = aI
	cG = int32(*(*uint16)(unsafe.Add(b, _consts[298])))
	cH = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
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
	cI = *(*int32)(unsafe.Add(b, uint32(bG<<2|4)+uint32(_consts[300])))
	if uint32(cI) < uint32(j) {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(aJ<<2)+uint32(_consts[300])))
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
	aD = Fn10641(m, aC, e, 1606, 11644384, 308, 11643760, 180)
	b = m.M
	a = m.StepsLeft
	if uint32(aD) < 16777216 {
		aE = aD
		goto p
	}
	cC = *(*int32)(unsafe.Add(b, uint32(aD&16777215<<2)+uint32(_consts[301])))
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
	bw = Fn8685(m, i, 11616576, 306, 11617200, 1601)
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
	cA = *(*int32)(unsafe.Add(b, uint32(C&16777215<<2)+uint32(_consts[301])))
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
	if e == 11563876 {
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
	az = Fn8684(m, ay, e)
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
	cB = *(*int32)(unsafe.Add(b, uint32(az&16777215<<2)+uint32(_consts[301])))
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
	aH = Fn8684(m, j, e)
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
	cD = *(*int32)(unsafe.Add(b, uint32(aH&16777215<<2)+uint32(_consts[301])))
	bE = cD
	goto aV
aB:
	m.StepsLeft = a - 1
	cE = Fn8677(m, j, e)
	b = m.M
	a = m.StepsLeft
	F = cE
	goto aC
aW:
	if H <= G {
		aL = t
		goto e
	}
	cK = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
	cL = int32(*(*uint16)(unsafe.Add(b, _consts[302])))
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
	cM = *(*int32)(unsafe.Add(b, uint32(bH<<2|4)+uint32(_consts[300])))
	if uint32(cM) < uint32(j) {
		goto aX
	}
	cN = *(*int32)(unsafe.Add(b, uint32(aK<<2)+uint32(_consts[300])))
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
	bM = Fn8685(m, k, 11616576, 306, 11617200, 1601)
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
	if e == 11563876 {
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
	aO = v&16777215<<2 + 11613636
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
	Y = Fn10641(m, L, e, 1508, 11631696, 838, 11630016, 191)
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
	cZ = int32(*(*uint16)(unsafe.Add(b, _consts[298])))
	c0 = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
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
	c1 = *(*int32)(unsafe.Add(b, uint32(b0<<2|4)+uint32(_consts[300])))
	if uint32(c1) < uint32(T) {
		goto bd
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(aX<<2)+uint32(_consts[300])))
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
	cX = Fn8675(m, bW, 35)
	b = m.M
	a = m.StepsLeft
	if cX != 0 {
		goto bf
	}
	m.StepsLeft = a - 1
	cY = Fn8675(m, bW, 36)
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
	cT = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
	cU = int32(*(*uint16)(unsafe.Add(b, _consts[302])))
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
	cV = *(*int32)(unsafe.Add(b, uint32(bV<<2|4)+uint32(_consts[300])))
	if uint32(cV) < uint32(N) {
		goto bi
	}
	cW = *(*int32)(unsafe.Add(b, uint32(aV<<2)+uint32(_consts[300])))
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
	da = Fn8683(m, c7, c8, c9, e)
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
	c3 = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
	c4 = int32(*(*uint16)(unsafe.Add(b, _consts[302])))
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
	c5 = *(*int32)(unsafe.Add(b, uint32(b1<<2|4)+uint32(_consts[300])))
	if uint32(c5) < uint32(T) {
		goto bm
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(aY<<2)+uint32(_consts[300])))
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
	aZ = Y&16777215<<2 + 11613636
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
	df = int32(*(*uint16)(unsafe.Add(b, _consts[298])))
	dg = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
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
	dh = *(*int32)(unsafe.Add(b, uint32(ca<<2|4)+uint32(_consts[300])))
	if uint32(dh) < uint32(aa) {
		goto bs
	}
	di = *(*int32)(unsafe.Add(b, uint32(a5<<2)+uint32(_consts[300])))
	if uint32(di) <= uint32(aa) {
		goto F
	}
	ab = a5 - 2
	goto E
d:
	m.StepsLeft = a - 1
	dC = Fn10641(m, g, e, 1508, 11631696, 838, 11630016, 191)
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
	dp = int32(*(*uint16)(unsafe.Add(b, _consts[298])))
	dq = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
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
	dr = *(*int32)(unsafe.Add(b, uint32(cg<<2|4)+uint32(_consts[300])))
	if uint32(dr) < uint32(ag) {
		goto bv
	}
	ds = *(*int32)(unsafe.Add(b, uint32(a8<<2)+uint32(_consts[300])))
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
	dn = Fn8675(m, cc, 35)
	b = m.M
	a = m.StepsLeft
	if dn != 0 {
		goto bx
	}
	m.StepsLeft = a - 1
	do = Fn8675(m, cc, 36)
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
	dj = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
	dk = int32(*(*uint16)(unsafe.Add(b, _consts[302])))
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
	dl = *(*int32)(unsafe.Add(b, uint32(cb<<2|4)+uint32(_consts[300])))
	if uint32(dl) < uint32(aa) {
		goto bA
	}
	dm = *(*int32)(unsafe.Add(b, uint32(a6<<2)+uint32(_consts[300])))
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
	dA = Fn8683(m, dx, dy, dz, e)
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
	dt = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
	du = int32(*(*uint16)(unsafe.Add(b, _consts[302])))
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
	dv = *(*int32)(unsafe.Add(b, uint32(ch<<2|4)+uint32(_consts[300])))
	if uint32(dv) < uint32(ag) {
		goto bE
	}
	dw = *(*int32)(unsafe.Add(b, uint32(a9<<2)+uint32(_consts[300])))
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
	dD = Fn8677(m, g, e)
	b = m.M
	a = m.StepsLeft
	cj = dD
	goto ad
af:
	ba = z&16777215<<2 + 11613636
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
	dJ = int32(*(*uint16)(unsafe.Add(b, _consts[299])))
	dK = int32(*(*uint16)(unsafe.Add(b, _consts[302])))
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
	dL = *(*int32)(unsafe.Add(b, uint32(cm<<2|4)+uint32(_consts[300])))
	if uint32(dL) < uint32(g) {
		goto bJ
	}
	dM = *(*int32)(unsafe.Add(b, uint32(be<<2)+uint32(_consts[300])))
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
	aq = Fn10641(m, bj, e, 1606, 11644384, 308, 11643760, 180)
	b = m.M
	a = m.StepsLeft
	if !(16777216 <= uint32(aq)) {
		cq = aq
		goto V
	}
	bk = aq&16777215<<2 + 11613636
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
func Fn8797(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cz, c, a8, cA, a9, cB, ba, aC, cC, cD, bb, bc, cE, bd, be, bf int32
	var bg, cF, aD, B, aE, aF, bh, cG, bi, e, aG, cH, bj, d, j, bk int32
	var cI, bl, bm, f, k, Y, cJ, Z, aH, aa, cK, ab, aI, ac, cL, bn int32
	var ad, aJ, ae, cM, bo, s, t, L, cN, af, aK, cO, bp, bq, br, bs int32
	var aL, bt, aM, C, D, ag, bu, cP, bv, bw, aN, l, ah, cQ, ai, aO int32
	var aj, cR, ak, aP, al, cS, bx, am, aQ, an, cT, by, u, v, N, cU int32
	var ao, aR, cV, bz, bA, bB, bC, aS, bD, aT, E, F, ap, bE, cW, bF int32
	var bG, w, cX, aU, cY, cZ, bH, c0, G, g, n, aq, c1, bI, ar, aV int32
	var as, c2, bJ, at, aW, au, c3, aX, av, aY, aw, c4, bK, bL, x, y int32
	var O, c5, ax, aZ, c6, bM, bN, bO, bP, a0, bQ, a1, H, I, ay, bR int32
	var c7, bS, bT, P, c8, c9, bU, o, z, da, az, bV, i, J, aA, a2 int32
	var db, a3, bW, bX, bY, bZ, dc, b0, b1, a4, a5, b2, b3, Q, dd, de int32
	var b4, p, df, dg, dh, di, dj, b5, dk, dl, dm, dn, R, b6, b7, b8 int32
	var b9, ca, do, dp, dq, dr, ds, cb, S, dt, cc, T, du, cd, ce, cf int32
	var dv, dw, dx, q, h, K, U, V, r, cg, ch, ci, dy, W, cj, a6 int32
	var ck, cl, dz, a7, dA, cm, cn, co, dB, cp, dC, dD, dE, aB, cq, cr int32
	var cs, dF, dG, dH, dI, dJ, dK, dL, X, ct, dM, cu, A, cv, dN, cw int32
	var cx, cy int32
	cz = m.G0
	c = cz - 576
	m.G0 = c
	a8 = 1
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cA != a8 {
		goto A
	}
	aC = l0 + 48
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cC == 6 {
		goto B
	}
	bb = 1
	m.StepsLeft = b - 1
	bc = Fn689(m, aC, bb)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if bc != 0 {
		aD = bc
		goto p
	}
	bd = bb
	be = aC
	bf = 9
	bg = 4
C:
	m.StepsLeft = b - 1
	Fn672(m, bf, bd, 0, bg, be)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
D:
	m.G0 = c + 576
	m.StepsLeft = b
	return
p:
	B = *(*int32)(unsafe.Add(a, _consts[303]))
	aE = aD + 16
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	bh = Fn4978(m, aF+17)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	bi = bh + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aF + bi
	e = aE + aF
	aG = e - 1
	cH = *(*int32)(unsafe.Add(a, _consts[304]))
	bj = aE
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = bj
	j = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(e) {
		goto F
	}
	b3 = 0
	Q = c + 12
	dd = *(*int32)(unsafe.Add(a, uint32(B)+36))
	m.StepsLeft = b - 1
	m.T0[dd].(func(*base.Module, int32, int32, int32, int32))(m, b3, b3, Q, 1)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b4 = 0
	p = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	df = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = df - p - 16
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(b4)
	if B != 11556944 {
		goto q
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if dh == 4 {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = di | 512
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	dj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dj&64 != 0 {
		goto G
	}
	b5 = 262
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b5
	goto D
A:
	a9 = 1
	m.StepsLeft = b - 1
	Fn671(m, a9, a9)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB == 0 {
		ba = 0
		bd = ba
		be = 0
		bf = a8
		bg = ba
		goto C
	}
a:
	m.StepsLeft = b
	return
B:
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = cD
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = z
	cq = aB - z
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = cq
	cr = cq
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cr != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	X = o + 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	ct = 0
	if uint32(e) <= uint32(X) {
		d = X
		j = ct
		goto c
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cu = dM - 9
	if base.B2i32(23 < uint32(cu))|base.B2i32(int32(1)<<(uint(cu)%32)&8388627 == 0) != 0 {
		d = X
		j = ct
		goto c
	}
	A = o + 3
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	cv = 1
	if uint32(e) <= uint32(A) {
		d = A
		j = cv
		goto c
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cw = dN - 9
	if base.B2i32(23 < uint32(cw))|base.B2i32(int32(1)<<(uint(cw)%32)&8388627 == 0) != 0 {
		d = A
		j = cv
		goto c
	}
	A = A + 1
	goto K
L:
	q = G
	h = z
	K = bV
	U = bV
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(o) {
		goto M
	}
	if U != 12 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = h + 1
	dD = int32(uint32(K) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(c)+572))
	aB = dE
	goto i
b:
	if j&1 != 0 {
		goto O
	}
P:
	switch bk - 10 {
	case 0, 3:
		goto r
	default:
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = dn + R
	if uint32(e) <= uint32(b6) {
		goto t
	}
	b7 = R + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	switch b8 - 10 {
	case 0, 3:
		goto t
	case 1, 2:
		R = b7
		goto s
	default:
	}
	if b8 != 61 {
		R = b7
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = R
	b9 = 1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 == 0 {
		goto r
	}
	ca = c + 48
	m.StepsLeft = b - 1
	do = m.T0[cH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+572, ca, 128, c+40)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)+36))
	m.StepsLeft = b - 1
	m.T0[dq].(func(*base.Module, int32, int32, int32, int32))(m, ca, do, c+12, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+572))
	b9 = ds
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
F:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bk != 61 {
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cI != 63 {
		goto b
	}
	bl = e - d
	if bl < 6 {
		goto b
	}
	bm = 2
	f = d + bm
	k = bl - bm
	Y = 0
	if base.B2i32(f&3 == Y)|base.B2i32(k == Y) == Y {
		goto S
	}
	s = f
	t = k
	L = base.B2i32(k != Y)
j:
	if L == 0 {
		goto u
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(63 == cN)|base.B2i32(uint32(t) < 4) == 0 {
		goto T
	}
	bt = s
	aM = t
U:
	if aM == 0 {
		goto u
	}
	C = bt
	D = aM
e:
	ag = C
	bu = D
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 63 == cP {
		goto W
	}
	bv = 1
	bw = bu - bv
	if bw != 0 {
		ag = ag + bv
		bu = bw
		goto V
	}
u:
	aN = 0
X:
	if base.B2i32(aN == 0)|base.B2i32(e-aN < 3) != 0 {
		goto b
	}
	l = e - f
	ah = 0
	if base.B2i32(f&3 == ah)|base.B2i32(l == ah) == ah {
		goto Y
	}
	u = f
	v = l
	N = base.B2i32(l != ah)
k:
	if N == 0 {
		goto v
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if base.B2i32(63 == cU)|base.B2i32(uint32(v) < 4) == 0 {
		goto Z
	}
	bD = u
	aT = v
aa:
	if aT == 0 {
		goto v
	}
	E = bD
	F = aT
f:
	ap = E
	bE = F
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 63 == cW {
		goto ac
	}
	bF = 1
	bG = bE - bF
	if bG != 0 {
		ap = ap + bF
		bE = bG
		goto ab
	}
v:
	w = 0
ad:
	if base.B2i32(w == 0)|base.B2i32(uint32(e) <= uint32(w+2)) != 0 {
		goto b
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if cX != 63 {
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn4988(m, f, w-f)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cZ = Fn10596(m, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bH = Fn8655(m, aU, cZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4930(m, aU)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if bH == 0 {
		goto b
	}
	G = w + 3
	if uint32(e-G) < 2 {
		goto m
	}
	g = G
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e-2) < uint32(g) {
		goto m
	}
	n = aG - g
	aq = 0
	if base.B2i32(g&3 == aq)|base.B2i32(n == aq) == aq {
		goto af
	}
	x = g
	y = n
	O = base.B2i32(n != aq)
l:
	if O == 0 {
		goto w
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(63 == c5)|base.B2i32(uint32(y) < 4) == 0 {
		goto ag
	}
	bQ = x
	a1 = y
ah:
	if a1 == 0 {
		goto w
	}
	H = bQ
	I = a1
g:
	ay = H
	bR = I
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if 63 == c7 {
		goto aj
	}
	bS = 1
	bT = bR - bS
	if bT != 0 {
		ay = ay + bS
		bR = bT
		goto ai
	}
w:
	P = 0
ak:
	if P == 0 {
		goto m
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if c8 != 61 {
		g = P + 1
		goto ae
	}
	o = P
x:
	m.StepsLeft = b - 1
	z = Fn4978(m, o-G)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = z
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if az != 66 {
		goto al
	}
am:
	bV = 0
	goto L
S:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cJ == 63 {
		goto an
	}
	Z = k - 1
	aH = 0
	cx = 3
	aa = d + cx
	if base.B2i32(aa&cx == aH)|base.B2i32(Z == aH) != 0 {
		s = aa
		t = Z
		L = base.B2i32(Z != aH)
		goto j
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cK == 63 {
		C = aa
		D = Z
		goto e
	}
	ab = k - 2
	aI = 0
	ac = d + 4
	if base.B2i32(ac&3 == aI)|base.B2i32(ab == aI) != 0 {
		s = ac
		t = ab
		L = base.B2i32(ab != aI)
		goto j
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cL == 63 {
		C = ac
		D = ab
		goto e
	}
	bn = 3
	ad = k - bn
	aJ = 0
	ae = d + 5
	if base.B2i32(ae&bn == aJ)|base.B2i32(ad == aJ) != 0 {
		s = ae
		t = ad
		L = base.B2i32(ad != aJ)
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cM == 63 {
		C = ae
		D = ad
		goto e
	}
	bo = k - 4
	s = d + 6
	t = bo
	L = base.B2i32(bo != 0)
	goto j
an:
	C = f
	D = k
	goto e
T:
	af = s
	aK = t
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	bp = cO ^ 1061109567
	bq = -2139062144
	if (16843008-bp|bp)&bq != bq {
		C = af
		D = aK
		goto e
	}
	br = 4
	bs = af + br
	aL = aK - br
	if 3 < uint32(aL) {
		af = bs
		aK = aL
		goto ao
	}
	bt = bs
	aM = aL
	goto U
W:
	aN = ag
	goto X
Y:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cQ == 63 {
		goto ap
	}
	ai = l - 1
	aO = 0
	cy = 3
	aj = d + cy
	if base.B2i32(aj&cy == aO)|base.B2i32(ai == aO) != 0 {
		u = aj
		v = ai
		N = base.B2i32(ai != aO)
		goto k
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cR == 63 {
		E = aj
		F = ai
		goto f
	}
	ak = l - 2
	aP = 0
	al = d + 4
	if base.B2i32(al&3 == aP)|base.B2i32(ak == aP) != 0 {
		u = al
		v = ak
		N = base.B2i32(ak != aP)
		goto k
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cS == 63 {
		E = al
		F = ak
		goto f
	}
	bx = 3
	am = l - bx
	aQ = 0
	an = d + 5
	if base.B2i32(an&bx == aQ)|base.B2i32(am == aQ) != 0 {
		u = an
		v = am
		N = base.B2i32(am != aQ)
		goto k
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cT == 63 {
		E = an
		F = am
		goto f
	}
	by = l - 4
	u = d + 6
	v = by
	N = base.B2i32(by != 0)
	goto k
ap:
	E = f
	F = l
	goto f
Z:
	ao = u
	aR = v
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	bz = cV ^ 1061109567
	bA = -2139062144
	if (16843008-bz|bz)&bA != bA {
		E = ao
		F = aR
		goto f
	}
	bB = 4
	bC = ao + bB
	aS = aR - bB
	if 3 < uint32(aS) {
		ao = bC
		aR = aS
		goto aq
	}
	bD = bC
	aT = aS
	goto aa
ac:
	w = ap
	goto ad
m:
	if uint32(e) <= uint32(G) {
		o = e
		goto x
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if c9 == 63 {
		goto ar
	}
	bU = e
as:
	o = bU
	goto x
af:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c1 == 63 {
		goto at
	}
	bI = 1
	ar = n - bI
	aV = 0
	as = g + bI
	if base.B2i32(as&3 == aV)|base.B2i32(ar == aV) != 0 {
		x = as
		y = ar
		O = base.B2i32(ar != aV)
		goto l
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if c2 == 63 {
		H = as
		I = ar
		goto g
	}
	bJ = 2
	at = n - bJ
	aW = 0
	au = g + bJ
	if base.B2i32(au&3 == aW)|base.B2i32(at == aW) != 0 {
		x = au
		y = at
		O = base.B2i32(at != aW)
		goto l
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if c3 == 63 {
		H = au
		I = at
		goto g
	}
	aX = 3
	av = n - aX
	aY = 0
	aw = g + aX
	if base.B2i32(aw&aX == aY)|base.B2i32(av == aY) != 0 {
		x = aw
		y = av
		O = base.B2i32(av != aY)
		goto l
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c4 == 63 {
		H = aw
		I = av
		goto g
	}
	bK = 4
	bL = n - bK
	x = g + bK
	y = bL
	O = base.B2i32(bL != 0)
	goto l
at:
	H = g
	I = n
	goto g
ag:
	ax = x
	aZ = y
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	bM = c6 ^ 1061109567
	bN = -2139062144
	if (16843008-bM|bM)&bN != bN {
		H = ax
		I = aZ
		goto g
	}
	bO = 4
	bP = ax + bO
	a0 = aZ - bO
	if 3 < uint32(a0) {
		ax = bP
		aZ = a0
		goto au
	}
	bQ = bP
	a1 = a0
	goto ah
aj:
	P = ay
	goto ak
ar:
	bU = aG
	goto as
av:
	i = G
	J = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(i) {
		aB = J
		goto i
	}
	aA = i + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a2 != 61 {
		goto aw
	}
	if o-aA < 2 {
		a4 = aA
		goto o
	}
	a3 = i + 3
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX)+uint32(_consts[305]))))
	if bY < 0 {
		goto y
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(bW)+uint32(_consts[305]))))
	if bZ < 0 {
		goto y
	}
	dc = bZ&15 | bY<<4
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(dc)
	a5 = a3
z:
	b2 = J + 1
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = b2
	i = a5
	J = b2
	goto n
al:
	if base.B2i32(az == 81)|base.B2i32(az == 113) != 0 {
		goto av
	}
	if az != 98 {
		goto R
	}
	goto am
o:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(a2)
	a5 = a4
	goto z
aw:
	if a2 != 95 {
		a4 = aA
		goto o
	}
	db = 32
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(db)
	a5 = aA
	goto z
y:
	b0 = i + 2
	switch bX - 10 {
	case 0:
		i = b0
		goto n
	default:
		a4 = a3
		goto o
	case 3:
	}
	if bW == 10 {
		goto ax
	}
	b1 = b0
ay:
	i = b1
	goto n
ax:
	b1 = a3
	goto ay
G:
	b5 = 6
	goto H
O:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 32
	dl = *(*int32)(unsafe.Add(a, uint32(B)+36))
	m.StepsLeft = b - 1
	m.T0[dl].(func(*base.Module, int32, int32, int32, int32))(m, c+48, 1, c+12, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto P
r:
	cb = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(e) <= uint32(S) {
		d = S
		j = cb
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch dt - 10 {
	case 0, 3:
	default:
		d = S
		j = cb
		goto c
	}
	cc = S
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = cc + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	if uint32(e) <= uint32(T) {
		bj = T
		goto E
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cd = du - 9
	if int32(1)<<(uint(cd)%32)&8388627 != 0 {
		goto aA
	}
	ce = 0
aB:
	if ce != 0 {
		cc = T
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 32
	cf = 0
	dv = *(*int32)(unsafe.Add(a, uint32(B)+36))
	m.StepsLeft = b - 1
	m.T0[dv].(func(*base.Module, int32, int32, int32, int32))(m, c+48, 1, c+12, cf)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d = dx
	j = cf
	goto c
aA:
	ce = base.B2i32(uint32(cd) <= 23)
	goto aB
M:
	V = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cg = r - 9
	if uint32(cg) <= 23 {
		goto aC
	}
aD:
	if r == 61 {
		q = V
		goto d
	}
	ch = r - 65
	if uint32(ch&255) < 26 {
		W = ch
		goto h
	}
	if uint32((r-97)&255) <= 25 {
		goto aE
	}
	if uint32((r-48)&255) <= 9 {
		goto aF
	}
	switch r - 43 {
	case 0:
		W = 62
		goto h
	default:
	case 4:
		goto aG
	}
	ci = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ci
	dy = 63
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dy)
	q = V
	h = ci
	goto d
aC:
	if int32(1)<<(uint(cg)%32)&8388627 != 0 {
		q = V
		goto d
	}
	goto aD
h:
	cj = 6
	a6 = K << (uint(cj) % 32)
	ck = a6 | W&255
	cl = U + cj
	if cl != 24 {
		q = V
		K = ck
		U = cl
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = h + 1
	dz = int32(uint32(a6) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dz)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+572))
	dA = int32(uint32(a6) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(dA)
	cm = a7 + 2
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = cm
	*(*uint8)(unsafe.Add(a, uint32(a7)+1)) = uint8(ck)
	cn = 0
	q = V
	h = cm
	K = cn
	U = cn
	goto d
aE:
	W = r - 71
	goto h
aF:
	W = r + 4
	goto h
aG:
	W = 63
	goto h
N:
	if U != 18 {
		aB = h
		goto i
	}
	co = 1
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = h + co
	dB = int32(uint32(K) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dB)
	cp = *(*int32)(unsafe.Add(a, uint32(c)+572))
	dC = int32(uint32(K) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(dC)
	aB = cp + co
	goto i
J:
	cs = c + 48
	dF = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	m.StepsLeft = b - 1
	dG = m.T0[dF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+572, c+568, cs, 128, c+40)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)+36))
	m.StepsLeft = b - 1
	m.T0[dI].(func(*base.Module, int32, int32, int32, int32))(m, cs, dG, c+12, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+568))
	cr = dK
	goto I
}
func Fn8897(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, c, aJ, S, aK, aL, T, u, f, n, aM, aN, aO, aP, aQ, aR int32
	var v, aS, aT, aU, aV, w, aW, U, V, aX, g, x, W, X, d, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, Y, a7, a8, a9, ba, bb, Z, bc int32
	var bd, o, be, bf, aa, bg, bh, bi, bj, bk, y, bl, bm, ab, z, bn int32
	var bo, bp, bq, A, br, bs, bt, bu, B, bv, bw, bx, by, ac, bz, bA int32
	var bB, ad, ae, bC, bD, bE, bF, bG, bH, bI, af, bJ, bK, h, bL, bM int32
	var bN, ag, bO, bP, C, bQ, bR, bS, bT, D, bU, ah, ai, aj, bV, bW int32
	var i, bX, bY, ak, bZ, b0, al, b1, b2, p, b3, b4, b5, E, b6, b7 int32
	var b8, b9, F, ca, cb, cc, cd, G, ce, cf, cg, ch, ci, cj, e, j int32
	var ck, am, an, H, I, ao, ap, cl, cm, aq, q, ar, r, as, cn, co int32
	var cp, cq, cr, cs, at, ct, au, av, cu, cv, cw, cx, J, cy, cz, cA int32
	var s, aw, cB, cC, cD, cE, cF, cG, cH, ax, K, L, cI, cJ, cK, cL int32
	var ay, cM, az, aA, cN, cO, aB, aC, cP, aD, cQ, aE, cR, cS, k, cT int32
	var cU, cV, N, cW, cX, cY, cZ, O, c0, c1, P, aF, aG, c2, c3, l int32
	var c4, c5, c6, Q, c7, c8, c9, da, R, db, aH, dc, t, dd, de, df int32
	var dg, dh, di, dj int32
	var dk, dl int64
	_, _, _ = bn, b6, cp
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ == 0 {
		goto w
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, _consts[31]))
	if aL != 0 {
		goto b
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = T + u*40
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	switch aM {
	case 0:
		goto x
	case 1:
		goto g
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		g = n
		x = u
		W = T
		goto h
	default:
		P = n
		aF = u
	}
A:
	if aF <= 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aG == 0 {
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = 0
	m.StepsLeft = b - 1
	Fn3205(m, aG, c2, c3, l, l, l, l, l)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c5 == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = 0
	if c6&16 == Q {
		R = Q
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	c8 = Fn498(m, c7)
	a = m.M
	b = m.StepsLeft
	if c8 != 0 {
		R = Q
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	da = Fn499(m, c9)
	a = m.M
	b = m.StepsLeft
	R = da ^ 1
j:
	if R == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
i:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH <= 0 {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = dc + aH*40
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if dd != P {
		goto d
	}
	dl = *(*int64)(unsafe.Add(a, uint32(t)+8))
	de = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(c))) = dl
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn99(m, P)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dh - 1
	goto d
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
w:
	S = 0
	m.StepsLeft = b - 1
	Fn4470(m, S, 8591515, S)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
B:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(di+dj*40)+28)) = 0
	goto b
k:
	goto B
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = g
	aF = c1
	goto A
z:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if al != 0 {
		goto D
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = 0
	m.StepsLeft = b - 1
	b6 = Fn114(m, b4, b5, f+36, 8501437, 11, c+16, E, E, E)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
E:
	b8 = *(*int32)(unsafe.Add(a, _consts[31]))
	if b8 != 0 {
		goto F
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ci != 8 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	if e == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, _consts[306]))
	if e == j {
		goto m
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ck&1 != 0 {
		goto G
	}
	aq = e
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(q == j)
	if q == j {
		r = ar
		goto e
	}
	if q != 0 {
		aq = q
		goto H
	}
	r = ar
e:
	as = r
I:
	if as != 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[307]))
	m.StepsLeft = b - 1
	cp = Fn506(m, co, 8464448, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ai != 0 {
		goto J
	}
	ak = ah
K:
	if ak != 1 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bZ+b0*40)+28)) = 3
	goto b
n:
	bp = *(*int32)(unsafe.Add(a, _consts[31]))
	if bp != 0 {
		goto L
	}
M:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if by == 0 {
		goto f
	}
	ac = c + 32
	m.StepsLeft = b - 1
	bz = Fn4685(m, ac)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, ac)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bz == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad != -1 {
		goto N
	}
O:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch bC {
	case 0, 2:
		goto P
	case 1:
		goto Q
	default:
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if af != 0 {
		goto R
	}
S:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(bM+bN*40)+28)) = ag
	bO = *(*int32)(unsafe.Add(a, _consts[31]))
	if bO == ag {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 0
	if bP&16 == C {
		D = C
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	bR = Fn498(m, bQ)
	a = m.M
	b = m.StepsLeft
	if bR != 0 {
		D = C
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	bT = Fn499(m, bS)
	a = m.M
	b = m.StepsLeft
	D = bT ^ 1
o:
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
T:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = bj + bk*40
	bl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ab = 32
	z = 0
	m.StepsLeft = b - 1
	bn = Fn114(m, bl, bm, y+ab, 8501453, 11, c+ab, z, z, z)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto n
U:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = bf - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa == 0 {
		goto V
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bh&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Z == 0 {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = 0
	m.StepsLeft = b - 1
	Fn3205(m, Z, bc, bd, c+32, o, o, o, o)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto n
h:
	X = x * 40
	d = *(*int32)(unsafe.Add(a, uint32(W+X)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+64))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a3 != x {
		goto U
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+X)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y == 0 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a8&-1008 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
p:
	if g != a5 {
		goto b
	}
	if a1 == -1 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba+bb*40)+28)) = 1
	goto g
x:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[31]))
	if aQ != 0 {
		goto X
	}
Y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(U+V*40)))
	g = aX
	x = V
	W = U
	goto h
X:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	if aR&16 == v {
		w = v
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	aT = Fn498(m, aS)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		w = v
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	aV = Fn499(m, aU)
	a = m.M
	b = m.StepsLeft
	w = aV ^ 1
q:
	if w == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto Y
W:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto p
V:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
L:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	if bq&16 == A {
		B = A
		goto r
	}
	br = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	bs = Fn498(m, br)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		B = A
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	bu = Fn499(m, bt)
	a = m.M
	b = m.StepsLeft
	B = bu ^ 1
r:
	if B == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto M
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+bw*40)+28)) = 0
	goto b
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bH != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI+ae*40)+28)) = 0
	goto c
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ad <= ae {
		goto aa
	}
	goto O
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bF+bG*40)+28)) = 2
	goto c
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bD+bE*40)+28)) = 3
	goto c
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = 0
	m.StepsLeft = b - 1
	Fn3205(m, af, bJ, bK, h, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto S
J:
	aj = 1
	if uint32(aj) < uint32(ah-aj) {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = 0
	m.StepsLeft = b - 1
	Fn3205(m, ai, bV, bW, i, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = bY
	goto K
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = 0
	m.StepsLeft = b - 1
	Fn3205(m, al, b1, b2, c+16, p, p, p, p)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto E
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = 0
	if b9&16 == F {
		G = F
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	cb = Fn498(m, ca)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		G = F
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	cd = Fn499(m, cc)
	a = m.M
	b = m.StepsLeft
	G = cd ^ 1
s:
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cg+ch*40)+28)) = 0
	goto c
m:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ct == at {
		goto ab
	}
	au = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(cr+cs*40)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av + 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cv = Fn4979(m, cu, av*40+80)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(e)+256))
	m.StepsLeft = b - 1
	J = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, e, c+16, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 40
	aw = cz + cA*s
	cB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dk
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cC+cD*s))) = J
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cE+cF*s)+24)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cG+cH*s)+28)) = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K <= 0 {
		goto t
	}
	L = ax + K*40
	cI = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if cI != 0 {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L-8)))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = cK + cL*40
	cM = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	aB = ay
	aC = cM
ad:
	*(*int32)(unsafe.Add(a, uint32(aB)+36)) = aC
	cP = *(*int32)(unsafe.Add(a, uint32(J)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(cP)+20))
	if aD != 0 {
		goto ae
	}
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aE == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = 0
	m.StepsLeft = b - 1
	Fn3205(m, aE, cR, cS, k, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[31]))
	if cU == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = 0
	if cV&16 == N {
		O = N
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	cX = Fn498(m, cW)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		O = N
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	cZ = Fn499(m, cY)
	a = m.M
	b = m.StepsLeft
	O = cZ ^ 1
v:
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto c
G:
	am = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if am == 0 {
		goto af
	}
	an = am + 1
	H = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = an - 1
	ao = 0
	ap = base.B2i32(I != ao)
	if I == ao {
		r = ap
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+288))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+H)))
	if cm != j {
		an = I
		H = H + 4
		goto ag
	}
	r = ap
	goto e
af:
	as = 0
	goto I
ab:
	au = at
	goto ac
t:
	az = 40
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(ax+K*az)+32)) = aA
	cN = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = cN + cO*az
	aC = aA
	goto ad
ae:
	m.StepsLeft = b - 1
	m.T0[aD].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn9495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, N, c, O, n, P, Q, o, R, S, T, U, V, p, i, W int32
	var X, q, Y, Z, r, aa, ab, ac, ad, ae, g, h, s, af, t, ag int32
	var u, ah, v, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, w, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, x, y, j, z, A, aR, f, aS, aT int32
	var aU, B, aV, aW, C, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, D, E, bj, bk, bl int32
	var bm, F, bn, bo, G, e, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, H, bC, bD, bE, bF, bG, bH, bI, I, J, K, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, k, L, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Y, aa, ai, ap, aA, aL, a3, bd, bs, bJ, bL, bP, bV, bZ, b8, cc
	_, _ = ce, ci
	l = 0
	N = m.G0
	c = N - 400
	m.G0 = c
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if O&16 != 0 {
		d = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	Q = Fn9373(m, n+16, P)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		d = l
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 47
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.StepsLeft = b - 1
	U = Fn1417(m, c+244, T+16, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	if W != 28 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(X) < 51 {
		goto d
	}
	q = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2 + q
	*(*int32)(unsafe.Add(a, uint32(c))) = i + q
	m.StepsLeft = b - 1
	Y = Fn4445(m, l3, 4096, 8506497, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn4930(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 400
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = l2 + 16
	ae = *(*int32)(unsafe.Add(a, uint32(c)+244))
	g = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = g
	h = -1
	m.StepsLeft = b - 1
	s = Fn4445(m, c+252, 0, 8454938, c+224)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 4096 <= uint32(s) {
		goto k
	}
	if s == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	aw = Fn1424(m, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto m
	}
	if l0 != 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+252))
	w = 0
	m.StepsLeft = b - 1
	aH = Fn3157(m, aG, w, c+256, w)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aJ + 16
	m.StepsLeft = b - 1
	aL = Fn4445(m, l3, 4096, 8430252, c+192)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn4930(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = h
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if 1 < uint32(p) {
		goto j
	}
	goto h
d:
	r = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i + r
	m.StepsLeft = b - 1
	aa = Fn4445(m, l3, 4096, 8466085, c+r)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)+252))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+50)) = uint8(ag)
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 16
	if 50 < uint32(ah) {
		goto n
	}
	v = 8506419
o:
	m.StepsLeft = b - 1
	ai = Fn4445(m, l3, 4096, v, c+32)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn4930(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = h
	goto b
n:
	v = 8506497
	goto o
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ao + 16
	m.StepsLeft = b - 1
	ap = Fn4445(m, l3, 4096, 8466085, c+48)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn4930(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = h
	goto b
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	az = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = ay + 16
	m.StepsLeft = b - 1
	aA = Fn4445(m, l3, 4096, 8426465, c+208)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn4930(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = h
	goto b
e:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+252))
	j = p - 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto q
	}
	z = j - 1
	A = z + g
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aR != 47 {
		j = z
		goto p
	}
	f = A
r:
	if f != 0 {
		goto s
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(x+y))) = uint8(aT)
t:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+252))
	B = 0
	m.StepsLeft = b - 1
	aV = Fn3157(m, aU, B, c+256, B)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+252))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if aX&8 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	a9 = Fn3156(m, C, 511, 1, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bb + 16
	m.StepsLeft = b - 1
	bd = Fn4445(m, l3, 4096, 8708640, c - -64)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn4930(m, bh)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = -1
	goto b
q:
	f = 0
	goto r
s:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(x+y+(f-g)+1))) = uint8(aS)
	goto t
c:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if f != 0 {
		goto v
	}
	bk = 47
	*(*uint8)(unsafe.Add(a, uint32(D+E))) = uint8(bk)
w:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn4930(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+252))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if bn&8 != 0 {
		goto x
	}
	G = 0
	m.StepsLeft = b - 1
	e = Fn3160(m, F, 8608572, 8, G, G)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if e == 0 {
		goto y
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+107)))
	if bw&1 != 0 {
		goto z
	}
	H = l1 + 72
A:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if bC == 0 {
		goto B
	}
C:
	m.StepsLeft = b - 1
	bE = Fn9365(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto f
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 0
	m.StepsLeft = b - 1
	bG = Fn9382(m, l1, c+240, 1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != -1 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	I = bI + 16
	J = *(*int32)(unsafe.Add(a, uint32(c)+252))
	K = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if K != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = I
	m.StepsLeft = b - 1
	bL = Fn4445(m, l3, 4096, 8468974, c+96)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
F:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, bN)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bP = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d = -1
	goto b
u:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aZ = Fn3156(m, C, aY&511, 1, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = a1 + 16
	m.StepsLeft = b - 1
	a3 = Fn4445(m, l3, 4096, 8708640, c+176)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+244))
	m.StepsLeft = b - 1
	Fn4930(m, a7)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = -1
	goto b
v:
	bj = 47
	*(*uint8)(unsafe.Add(a, uint32(D+E+(f-g)+1))) = uint8(bj)
	goto w
G:
	d = 0
	goto b
x:
	m.StepsLeft = b - 1
	Fn4930(m, F)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto G
y:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	br = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bq + 16
	m.StepsLeft = b - 1
	bs = Fn4445(m, l3, 4096, 8713162, c+80)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, bu)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = -1
	goto b
f:
	k = -1
	L = 0
	m.StepsLeft = b - 1
	bR = Fn9370(m, l1, L, L)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == -1 {
		goto H
	}
	m.StepsLeft = b - 1
	b1 = Fn9365(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	b4 = Fn3146(m, b1, e, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	ce = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 52
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cg + 16
	m.StepsLeft = b - 1
	ci = Fn4445(m, l3, 4096, 8591842, c+144)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = k
	goto b
z:
	bx = *(*int32)(unsafe.Add(a, _consts[308]))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+232))
	bA = *(*int32)(unsafe.Add(a, uint32(bx+bz*12)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	H = bA + bB<<3
	goto A
B:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if bD&240 != 0 {
		goto D
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = I
	m.StepsLeft = b - 1
	bJ = Fn4445(m, l3, 4096, 8458261, c+112)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto F
H:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bT + 16
	m.StepsLeft = b - 1
	bV = Fn4445(m, l3, 4096, 8469040, c+128)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bZ = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = k
	goto b
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = b6 + 16
	m.StepsLeft = b - 1
	b8 = Fn4445(m, l3, 4096, 8591789, c+160)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+252))
	m.StepsLeft = b - 1
	Fn4930(m, ca)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cc = Fn3120(m, e, 3)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = k
	goto b
}
func Fn9626(m *base.Module, l0 int32, l1 int32) {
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
	by = Fn703(m, A, c+76, c+72, ar)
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
	Fn672(m, bp, bs, 0, bq, br)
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
	Fn671(m, aq, aq)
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
	cU = *(*int32)(unsafe.Add(a, _consts[309]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if a9 == 10 {
		goto M
	}
	bb = i
	ag = a9
N:
	switch ag {
	case 0:
		bc = 8510066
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
	cZ = Fn667(m, ag)
	a = m.M
	b = m.StepsLeft
	I = cZ
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn682(m, cU, 1, 8498178, c)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[309]))
	m.StepsLeft = b - 1
	da = Fn506(m, c9, 8572775, 0)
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
	Fn4647(m, i)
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
	cG = *(*int32)(unsafe.Add(a, _consts[310]))
	if x == cG {
		goto V
	}
	a2 = x + 44
	cI = *(*int32)(unsafe.Add(a, _consts[74]))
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
	cO = Fn10583(m, H+16, l+16, a6)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8559564
	cR = *(*int32)(unsafe.Add(a, _consts[309]))
	m.StepsLeft = b - 1
	cS = Fn527(m, cR, 0, 8406026, c - -64)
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
	P = Fn3280(m, as)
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
	bD = *(*int32)(unsafe.Add(a, _consts[309]))
	m.StepsLeft = b - 1
	bE = Fn527(m, bD, 0, 8406153, c+16)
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
	aB = Fn4668(m, j)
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
	u = Fn3210(m, e)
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
	Fn4930(m, e)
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
	aG = Fn4668(m, q)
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
	d = Fn4729(m, f, 0)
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
	ch = *(*int32)(unsafe.Add(a, _consts[310]))
	if h != ch {
		T = 0
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, _consts[74]))
	aH = *(*int32)(unsafe.Add(a, uint32(ci)+100))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != cj {
		T = 0
		goto w
	}
	aI = 16
	m.StepsLeft = b - 1
	ck = Fn4695(m, d+aI, S, aH+aI, S)
	a = m.M
	b = m.StepsLeft
	T = base.B2i32(ck == 0)
w:
	if T == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	aJ = Fn182(m, cl)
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
	cs = Fn10583(m, E+16, d+16, aO)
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
	Fn10608(m, f)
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
	Fn4930(m, d)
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
	bU = *(*int32)(unsafe.Add(a, _consts[309]))
	m.StepsLeft = b - 1
	bV = Fn506(m, bU, 8692098, 0)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[309]))
	m.StepsLeft = b - 1
	b5 = Fn527(m, b4, 0, 8406213, c+32)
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
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
aB:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
aj:
	m.StepsLeft = b - 1
	Fn10608(m, e)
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
	Fn4930(m, f)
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
	cw = *(*int32)(unsafe.Add(a, _consts[309]))
	m.StepsLeft = b - 1
	cx = Fn527(m, cw, 0, 8406120, c+48)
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
	Fn4930(m, f)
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
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
am:
	m.StepsLeft = b - 1
	cn = Fn4485(m, d)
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
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto l
aD:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
as:
	m.StepsLeft = b - 1
	Fn10608(m, d)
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
	cJ = Fn4485(m, l)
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
	bc = 8535465
	goto m
O:
	I = 8542427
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
	z = Fn4952(m)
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
	Fn4647(m, bm)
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
	Fn4647(m, L+32)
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
	c5 = *(*int32)(unsafe.Add(a, _consts[309]))
	m.StepsLeft = b - 1
	c6 = Fn506(m, c5, 8573377, 0)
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
	Fn679(m, 2, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto o
aE:
	m.StepsLeft = b - 1
	Fn9628(m, bl)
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
	Fn4930(m, O)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
E:
	m.StepsLeft = b - 1
	Fn4422(m, g)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn9632(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, g, bv, bw, c, bx, w, aw, by, ax, bz, j, x, y, k int32
	var ay, bA, az, aA, bB, aB, l, n, z, o, A, bC, bD, bE, aC, B int32
	var d, C, bF, D, bG, E, bH, bI, bJ, aD, F, bK, bL, aE, G, bM int32
	var bN, p, H, e, I, aF, bO, bP, bQ, q, aG, h, aH, bR, J, aI int32
	var K, bS, L, bT, bU, aJ, bV, aK, aL, aM, bW, bX, N, bY, O, bZ int32
	var P, b0, b1, b2, Q, aN, b3, b4, b5, b6, R, b7, S, b8, T, b9 int32
	var ca, cb, U, aO, cc, cd, aP, r, V, aQ, aR, ce, W, cf, cg, s int32
	var aS, X, aT, aU, ch, Y, t, Z, aV, aa, ci, ab, cj, ck, aW, cl int32
	var aX, aY, aZ, cm, ac, a0, ad, cn, ae, co, cp, a1, cq, a2, a3, a4 int32
	var cr, cs, a5, af, ct, ag, cu, ah, cv, cw, cx, ai, a6, cy, cz, cA int32
	var aj, a7, ak, cB, al, cC, cD, a8, cE, a9, ba, bb, bc, cF, cG, cH int32
	var bd, u, am, be, an, cI, ao, cJ, cK, bf, cL, bg, bh, bi, bj, cM int32
	var ap, cN, aq, cO, ar, cP, cQ, cR, as, bk, cS, cT, bl, f, cU, v int32
	var at, bm, au, cV, av, cW, cX, bn, cY, bo, bp, bq, br, cZ, bs, c0 int32
	var bt, c1 int32
	_, _, _, _, _, _, _, _, _, _, _ = bH, bT, b0, b9, cj, co, cv, cC, cJ, cP, cW
	i = 0
	bu = m.G0
	g = bu - 32
	m.G0 = g
	m.StepsLeft = b - 1
	bv = Fn5016(m, l0, l1, -1)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch bx - 7 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	bl = 8762000
	m.StepsLeft = b - 1
	f = Fn605(m, bl, c+8, bl)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at != 0 {
		goto f
	}
	av = v
g:
	m.StepsLeft = b - 1
	cW = Fn5011(m, l0, av, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = av
	bp = bn
	bq = cY
h:
	if v != 0 {
		goto i
	}
j:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = bo
	bs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bs&64 != 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = c0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto c
	}
	if bs&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
c:
	m.G0 = g + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = a7 + 7
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ak) < uint32(cB) {
		a9 = aj
		ba = ak
		bb = a7
		goto m
	}
	al = ak
n:
	m.StepsLeft = b - 1
	cC = Fn5011(m, l0, al, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	a9 = a8
	ba = al
	bb = cE
m:
	bc = a9 + bb
	cF = *(*int32)(unsafe.Add(a, _consts[311]))
	*(*int32)(unsafe.Add(a, uint32(bc)+19)) = cF
	cG = *(*int32)(unsafe.Add(a, _consts[312]))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = ba
	bd = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	u = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		goto o
	}
	ao = u
p:
	m.StepsLeft = b - 1
	cJ = Fn5011(m, l0, ao, 0)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bg = ao
	bh = bf
	bi = cL
q:
	if u != 0 {
		goto r
	}
s:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = bg
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = cN + 1
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) < uint32(cO) {
		as = aq
		bk = ap
		goto u
	}
	ar = aq
v:
	m.StepsLeft = b - 1
	cP = Fn5011(m, l0, ar, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = ar
	bk = cR
u:
	cS = 41
	*(*uint8)(unsafe.Add(a, uint32(as+bk+15))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = as
	goto c
d:
	w = 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aw == 0 {
		d = w
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if by&4 != 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = bB * 24
	n = aB + 20
	z = aB
	o = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = base.B2i32(l == 0)
	if l == 0 {
		d = A
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if bC != 0 {
		goto y
	}
	aC = o
z:
	B = 24
	l = l - B
	n = n + B
	z = z + B
	o = aC
	goto x
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto A
	}
	E = w
B:
	m.StepsLeft = b - 1
	bH = Fn5011(m, l0, E, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = bJ
	F = E
C:
	bK = 91
	*(*uint8)(unsafe.Add(a, uint32(aD+F+15))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = F
	aE = g + 31
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(G)+16))
	p = 0
	H = 1
	e = bN
	I = bM
	aF = i
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto F
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = ct + 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ag) < uint32(cu) {
		ai = ag
		a6 = af
		goto G
	}
	ah = ag
H:
	m.StepsLeft = b - 1
	cv = Fn5011(m, l0, ah, 0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = ah
	a6 = cx
G:
	cy = 93
	*(*uint8)(unsafe.Add(a, uint32(ai+a6+15))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cz)+12)) = ai
	goto c
w:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aw == ax {
		d = w
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = ax << 4
	x = bz
	y = i
	k = i
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = base.B2i32(j == 0)
	if j == 0 {
		d = ay
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bA != 0 {
		goto J
	}
	az = k
K:
	aA = 16
	j = j - aA
	x = x + aA
	y = y + 1
	k = az
	goto I
J:
	if y != k {
		d = ay
		goto b
	}
	az = k + 1
	goto K
y:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if bD != 0 {
		d = A
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if bE != o {
		d = A
		goto b
	}
	aC = o + 1
	goto z
A:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bG) {
		aD = C
		F = D
		goto C
	}
	E = D
	goto B
E:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if bO&4 != 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q = bQ
	aG = p
	h = bP
	aH = e + 24
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bR != 0 {
		goto N
	}
	a5 = H
O:
	p = aG
	H = a5
	e = aH
	I = I - 1
	aF = h
	goto D
L:
	q = p
	aG = p + 1
	h = aF
	aH = e + 16
	goto M
N:
	if H&1 == 0 {
		goto P
	}
Q:
	if d == 0 {
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn9632(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	a5 = 0
	goto O
P:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = aI + 2
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(K) < uint32(bS) {
		aK = J
		aL = K
		aM = aI
		goto U
	}
	L = K
V:
	m.StepsLeft = b - 1
	bT = Fn5011(m, l0, L, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = aJ
	aL = L
	aM = bV
U:
	bW = 8236
	*(*uint16)(unsafe.Add(a, uint32(aK+aM)+16)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = aL
	goto Q
T:
	L = 2
	goto V
R:
	if h != 0 {
		goto W
	}
	if q < 0 {
		goto X
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(cg)
	s = q
	aS = aE
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = aS - 1
	aT = 10
	aU = base.I32_div_u_s(s, aT)
	ch = s - aU*aT | 48
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ch)
	if 9 < uint32(s) {
		s = aU
		aS = X
		goto Y
	}
	Y = X
Z:
	t = aE - Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != 0 {
		goto aa
	}
	ab = t
ab:
	m.StepsLeft = b - 1
	cj = Fn5011(m, l0, ab, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = ab
	aY = aW
	aZ = cl
ac:
	if t != 0 {
		goto ad
	}
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = aX
af:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = a0 + 4
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) < uint32(cn) {
		a2 = ac
		a3 = ad
		a4 = a0
		goto ah
	}
	ae = ad
ai:
	m.StepsLeft = b - 1
	co = Fn5011(m, l0, ae, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = a1
	a3 = ae
	a4 = cq
ah:
	*(*int32)(unsafe.Add(a, uint32(a2+a4)+16)) = 540949792
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = a3
	goto S
W:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bZ) {
		Q = O
		aN = N
		goto ak
	}
	P = O
al:
	m.StepsLeft = b - 1
	b0 = Fn5011(m, l0, P, 0)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = P
	aN = b2
ak:
	b3 = 39
	*(*uint8)(unsafe.Add(a, uint32(Q+aN+15))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn5012(m, l0, h+16, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto am
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = b7 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) < uint32(b8) {
		U = S
		aO = R
		goto an
	}
	T = S
ao:
	m.StepsLeft = b - 1
	b9 = Fn5011(m, l0, T, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = T
	aO = cb
an:
	cc = 39
	*(*uint8)(unsafe.Add(a, uint32(U+aO+15))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = U
	goto af
aj:
	P = 1
	goto al
am:
	T = 1
	goto ao
X:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aP)
	r = aP - q
	V = g + 30
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 10
	aR = base.I32_div_u_s(r, aQ)
	ce = r - aR*aQ | 48
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(ce)
	W = V - 1
	if 9 < uint32(r) {
		r = aR
		V = W
		goto ap
	}
	cf = 45
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cf)
	Y = W
	goto Z
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aV + t
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aa) < uint32(ci) {
		aX = aa
		aY = Z
		aZ = aV
		goto ac
	}
	ab = aa
	goto ab
ad:
	base.MemoryCopy(m, aY+aZ+16, Y, t)
	goto ae
ag:
	ae = 4
	goto ai
F:
	ah = 1
	goto H
l:
	al = 7
	goto n
o:
	be = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = be + u
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(an) < uint32(cI) {
		bg = an
		bh = am
		bi = be
		goto q
	}
	ao = an
	goto p
r:
	bj = 16
	base.MemoryCopy(m, bh+bi+bj, bd+bj, u)
	goto s
t:
	ar = 1
	goto v
f:
	bm = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = bm + v
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(au) < uint32(cV) {
		bo = au
		bp = at
		bq = bm
		goto h
	}
	av = au
	goto g
i:
	br = 16
	base.MemoryCopy(m, bp+bq+br, f+br, v)
	goto j
k:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
}
