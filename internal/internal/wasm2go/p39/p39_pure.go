package p39

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p33"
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
	l = Fn4984(m, l2&-8+24)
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
	Fn4652(m, l0)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	r = Fn4984(m, q&-8+24)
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
	Fn4936(m, be)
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
	ag = 13433712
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
	i = Fn17653(m, f+3, N, 16)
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
	aF = Fn507(m, aE, 8680073, 0)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4652(m, l0)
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
	az = Fn507(m, ay, 8699189, 0)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4652(m, l0)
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
	Fn4469(m, 128, 8853994, d)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
n:
	m.StepsLeft = c - 1
	aT = Fn17654(m, d+12, 0, 8)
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
	aY = Fn17654(m, d+12, 0, 16)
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
	a4 = 13433712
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
	Fn4435(m, l0)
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
	k = Fn4984(m, Y)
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
	bE = Fn17657(m, x+16, e+16, aw)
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
	bz = Fn4490(m, e)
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
	c = Fn4962(m)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = b - 1
	Fn4509(m, c, aR, 131, aR)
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
	cO = Fn17657(m, I+16, f+16, ba)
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
	cR = Fn4544(m, c, f, E)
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
	Fn4568(m, c)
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
	Fn4936(m, c)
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
	Fn4475(m, 0, 8790822, d+16)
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
	Fn4475(m, 0, 8790822, d)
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
	Fn4477(m, 8507981, d+32)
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
	cH = Fn4555(m, c, t, E)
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
	cJ = Fn4490(m, f)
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
	Fn17682(m, c)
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
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, 2, 8435715, 0)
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
	m.T0[aT].(func(*base.Module, int32, int32, int32))(m, 2, 8905812, d)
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
	cc = Fn17662(m, c, cb)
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[dO].(func(*base.Module, int32, int32, int32))(m, 2, 8894695, 0)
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
	Fn72(m, 13342160)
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
	c = Fn4994(m, aU, aV)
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
	cp = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, d+24, 4, 13342160)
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
	a3 = 8891499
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
	cA = Fn17569(m, ag)
	b = m.M
	a = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	m.StepsLeft = a - 1
	cC = Fn17569(m, cB)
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[dK].(func(*base.Module, int32, int32, int32))(m, 2, 8490294, 0)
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(b, _consts[14]))
	m.StepsLeft = a - 1
	m.T0[cw].(func(*base.Module, int32, int32, int32))(m, 2, 8724304, 0)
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
	br = Fn17662(m, c, bq)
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
	bs = 8663692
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
	cJ = Fn17569(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cK = Fn17569(m, am)
	b = m.M
	a = m.StepsLeft
	if cJ == cK {
		goto u
	}
	J = t
	K = u
h:
	m.StepsLeft = a - 1
	cL = Fn17569(m, K)
	b = m.M
	a = m.StepsLeft
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	m.StepsLeft = a - 1
	cN = Fn17569(m, cM)
	b = m.M
	a = m.StepsLeft
	if cL-cN == 0 {
		goto an
	}
	bQ = 8612287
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
	df = Fn17569(m, y)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dg = Fn17569(m, ay)
	b = m.M
	a = m.StepsLeft
	if df == dg {
		goto v
	}
	S = x
	T = y
i:
	m.StepsLeft = a - 1
	dh = Fn17569(m, T)
	b = m.M
	a = m.StepsLeft
	di = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	m.StepsLeft = a - 1
	dj = Fn17569(m, di)
	b = m.M
	a = m.StepsLeft
	if dh-dj == 0 {
		goto aq
	}
	bW = 8568675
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
	dq = Fn17569(m, A)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dr = Fn17569(m, aB)
	b = m.M
	a = m.StepsLeft
	if dq == dr {
		goto w
	}
	U = z
	V = A
j:
	m.StepsLeft = a - 1
	ds = Fn17569(m, V)
	b = m.M
	a = m.StepsLeft
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	m.StepsLeft = a - 1
	du = Fn17569(m, dt)
	b = m.M
	a = m.StepsLeft
	if ds-du == 0 {
		goto at
	}
	b6 = 8647368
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
	dz = Fn17569(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	dA = Fn17569(m, aQ)
	b = m.M
	a = m.StepsLeft
	if dz == dA {
		goto x
	}
	Y = C
	Z = D
k:
	m.StepsLeft = a - 1
	dB = Fn17569(m, Z)
	b = m.M
	a = m.StepsLeft
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	m.StepsLeft = a - 1
	dD = Fn17569(m, dC)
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
	cy = Fn17569(m, q)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	cz = Fn17569(m, ad)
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
	Fn4936(m, bp)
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
	cP = Fn4993(m, L)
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
	N = 8853302
aH:
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if cS == 0 {
		j = E
		goto e
	}
	bA = 8891283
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
	cU = Fn17678(m, v, 8846842)
	b = m.M
	a = m.StepsLeft
	if cU != 0 {
		j = E
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn17670(m, N)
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
	at = Fn4984(m, base.I32_wrap_i64(aR)+1)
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
	Fn4936(m, cY)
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
	w = Fn4984(m, Q)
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
	av = Fn17674(m, w, Q)
	b = m.M
	a = m.StepsLeft
	if av == Q {
		goto a0
	}
	m.StepsLeft = a - 1
	db = Fn17669(m, w+av, au, Q-av)
	b = m.M
	a = m.StepsLeft
a1:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = bO
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = w
	m.StepsLeft = a - 1
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bP = au
a2:
	m.StepsLeft = a - 1
	Fn4936(m, bP)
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
	Fn4471(m, bM, 8898985, e+32)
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
	Fn4471(m, bL, 8898985, e+16)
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
	Fn4471(m, bK, 8898985, e)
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
	c5 = Fn4993(m, c4)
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
	base.MemoryCopy(m, w, int32(8944446), R)
	goto aZ
a0:
	m.StepsLeft = a - 1
	da = Fn17670(m, au)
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
	f = Fn4961(m)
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
	Fn321(m, f, 8891281)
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
	Fn4936(m, f)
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
	aE = 8823259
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
	aK = 8783202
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
	Fn4936(m, c)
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
	dQ = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, d+24, l0, 13342160)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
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
		Z = 8596925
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
	Fn679(m, C+1, 8577895, o+16)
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
	Z = 8638543
	goto h
B:
	D = 8651226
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
	Fn4475(m, 0, 8416681, o)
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
	d = Fn4513(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b - 1
	Fn4521(m, d)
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
	bI = Fn4557(m, d, l)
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
	g = Fn4513(m, base.I32_wrap_i64(B))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b - 1
	Fn4519(m, g)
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
		bC = Fn4491(m, h+16, bB)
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
	Fn4529(m, c, bO+bP, 1)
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
	b7 = Fn4557(m, c, v)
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
	b5 = Fn4542(m, c, E, v)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4103(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = 10621884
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
	ae = Fn4538(m, d)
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
	Fn4576(m, F, be, 303)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4427(m, p)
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
	aF = 13339104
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
	Fn4652(m, g)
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
	Fn4635(m, n)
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
	c = Fn4513(m, E)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4519(m, c)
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
	aC = 13339104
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
	Fn3287(m, e)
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
	az = 13339104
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
	az = 13339108
	goto ar
ad:
	bE = *(*int32)(unsafe.Add(a, _consts[7]))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+x)))
	aB = bF
	goto ae
af:
	aC = 13339108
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
	aF = 13339108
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
	Fn4651(m, b2)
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
	Fn3292(m, b4)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4374(m, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
Q:
	cd = 13434440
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
		co = 13435548
		cp = *(*int32)(unsafe.Add(a, _consts[40]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = cp
		*(*int32)(unsafe.Add(a, _consts[40])) = f
		cq = 13435552
		cr = *(*int32)(unsafe.Add(a, _consts[38]))
		*(*int32)(unsafe.Add(a, _consts[38])) = cr + 1
		goto e
	}
n:
	m.StepsLeft = b - 1
	Fn4936(m, f)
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
	ci = 13435556
	cj = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cj
	*(*int32)(unsafe.Add(a, _consts[42])) = f
	ck = 13435560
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
	aS = 13434816
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	aT = aS
	goto ax
}
func Fn4985(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[44]))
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
	Fn4933(m, 8722785)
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
	bk = Fn4951(m, c, l0, l1, l1)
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
	bi = Fn4945(m, c, l1)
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
	Fn4933(m, 8904535)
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
	bO = Fn4952(m, c, l0, f, ba)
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
	Fn4933(m, 8904535)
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
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[45])))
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
	aE = Fn4946(m, c, G)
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
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[46])))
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
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[45])))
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
	au = Fn4946(m, c, C)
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
func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[44]))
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
	Fn4933(m, 8722785)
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
	bm = Fn4951(m, c, l0, l1, l2)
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
	bk = Fn4945(m, c, l1)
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
	Fn4933(m, 8904535)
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
	bQ = Fn4952(m, c, l0, f, bc)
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
	Fn4933(m, 8904535)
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
	g = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[45])))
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
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[45])))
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
	aG = Fn4946(m, c, G)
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
	bp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[46])))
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
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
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
	aw = Fn4946(m, c, C)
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
func Fn5207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d = Fn5391(m, l1, c+124)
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
	X = Fn6071(m, l0, l2)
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
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bl = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn6019(m, l0)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	e = Fn5416(m, b1, b2, d, 0)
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
	r = Fn5410(m, ca, l2)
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
	cz = Fn5372(m, l0+108, I, cy, e, l2)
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
	S = Fn6071(m, l0, l2)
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
	Fn6019(m, l0)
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
	aR = Fn5156(m, i, c+120)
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
	Fn6021(m, l0, 3, 100, 1, d, l2, U, U, 8962628, c+16)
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
	Fn5158(m, V)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	W = Fn5395(m, aZ, i, 0)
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
	a6 = Fn5374(m, l0+108, w, a5, l3, W, i)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn6019(m, l0)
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
	Fn6021(m, l0, 3, 99, 1, d, l2, T, T, 8969076, c)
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
	Fn6019(m, l0)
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
	bP = Fn5444(m, bO, h, c+120)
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
	Fn6021(m, l0, 1, 42, 3, d, H, H, H, 8966785, c+112)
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
	br = Fn5156(m, j, c+120)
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
	Fn6021(m, l0, 3, 100, 1, d, l2, Z, Z, 8962628, c - -64)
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
	Fn5158(m, aa)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
o:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	ab = Fn5395(m, bz, j, d)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bC = *(*int32)(unsafe.Add(a, _consts[47]))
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
	bJ = Fn5374(m, l0+108, y, bI, l3, ab, l2)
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
	bM = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn6021(m, l0, 3, 204, 2, d, q, q, q, 8954836, c+80)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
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
	Fn6021(m, l0, 3, 99, 1, d, l2, Y, Y, 8969076, c+48)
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
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto h
I:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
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
	Fn6021(m, l0, 3, 201, 2, ac, d, ad, ad, 8967134, c+96)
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
	Fn6019(m, l0)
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
	b7 = Fn5409(m, b6, e, l2, -1)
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
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto j
y:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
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
	ap = 8715894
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
	at = Fn5357(m, cO, cP, e)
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
	ay = Fn5119(m, ax, cY, R, cZ)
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
	aB = Fn5119(m, aA, c0, R, c1)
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
	c4 = Fn5361(m, l0+108, c3, k, e)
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
	s = Fn6071(m, l0, l2)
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
	ao = Fn5370(m, J, an, am, l1, s)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ao == 0 {
		goto av
	}
	cm = *(*int32)(unsafe.Add(a, _consts[47]))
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
	cq = Fn5372(m, J, co, cp, e, K)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cq & cs
	ct = *(*int32)(unsafe.Add(a, _consts[47]))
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
	ci = Fn5372(m, J, an, am, e, l2)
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
	cJ = Fn17891(m, k, as, as)
	a = m.M
	b = m.StepsLeft
	if cJ != 0 {
		goto ax
	}
ay:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cM = Fn5355(m, l0+108, cL, k, e)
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
	Fn6021(m, l0, 1, 539, 2, k, O, O, O, 8964446, c+32)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ay
al:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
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
	cT = Fn5355(m, l0+108, cS, k, e)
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
func Fn5209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	Fn6021(m, l0, 4, 522, 2, v, v, v, v, 8938688, f+32)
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
	al = Fn5388(m, l1, l2, ak, ak)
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
	Fn6019(m, l0)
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
	bH = Fn5421(m, ao, 0, n)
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
	Fn6019(m, l0)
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
	aj = Fn5516(m, bo, l2, l1)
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
	Fn6019(m, l0)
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
	cb = Fn6063(m, l0, c)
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
	a4 = 8595984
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
	cq = Fn5444(m, c, l2, Z)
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
	Fn6019(m, l0)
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
	cu = Fn5395(m, c, 0, l2)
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
	Fn6021(m, l0, 3, 201, 1, F, F, F, F, 8965354, f+16)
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
	bd = Fn5385(m, bc, c0)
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
	c3 = Fn5381(m, bc, c2)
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
	bK = *(*int32)(unsafe.Add(a, _consts[48]))
	if bK == 0 {
		c = d
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, _consts[49]))
	if bL == 0 {
		c = d
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, _consts[49]))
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
	an = Fn5028(m, l)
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
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[47]))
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
	bD = Fn5421(m, bC, 0, l)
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
	bF = Fn5420(m, ao, ap, l, ap)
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
	h = Fn5395(m, 0, as, o)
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
	Fn6019(m, l0)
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
	b0 = Fn5374(m, l0+108, W, c, l2, h, as)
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
	Fn5440(m, c)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5401(m, c)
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
	aT = Fn5510(m, ci, l2)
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
	Fn6019(m, l0)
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
	Fn6021(m, l0, 3, 201, 1, l2, E, E, E, 8965394, f)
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
	ai = Fn5388(m, cJ, G, a9, a9)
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
	cO = Fn5210(m, l0, ai, 0, cM, cN)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[47]))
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
	cV = Fn5210(m, l0, cS, G, cT, cU)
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
	a8 = Fn5516(m, cB, G, cC)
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
	cH = Fn5210(m, l0, a8, 0, cF, cG)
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
	Fn6019(m, l0)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
az:
	m.StepsLeft = b - 1
	Fn6019(m, l0)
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
func Fn5409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn5129(m, 50)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 10689688
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 3
	b9 = *(*int32)(unsafe.Add(a, _consts[48]))
	if b9 == bh {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, _consts[49]))
	if ca == 0 {
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, _consts[49]))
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
	cd = Fn5131(m, f)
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
	Fn5132(m, f)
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
	Fn5406(m, W)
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
	Fn5132(m, f)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn5132(m, f)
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
	Fn5401(m, k)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5132(m, f)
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
	cf = *(*int32)(unsafe.Add(a, _consts[50]))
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
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 10689688
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3
	m.StepsLeft = b - 1
	bj = Fn5028(m, 8986334)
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
	ci = *(*int32)(unsafe.Add(a, _consts[48]))
	if ci == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, _consts[49]))
	if cj == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, _consts[49]))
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
	bZ = Fn5143(m, f, o)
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
	b1 = Fn5142(m, f, r, x-r)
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
	bo = Fn5142(m, f, u, g-u)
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
	p = Fn5027(m, af, F)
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
	a0 = Fn5118(m, aZ, p)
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
	a3 = Fn5118(m, a2, p)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		j = a3
		goto B
	}
f:
	m.StepsLeft = b - 1
	bw = Fn5182(m, p)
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
	v = Fn5410(m, l0, 0)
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
	bF = Fn5131(m, f)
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
	bH = Fn5409(m, l0, j, a6, -1)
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
	bK = *(*int32)(unsafe.Add(a, _consts[50]))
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
	ba = 12935092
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
	bR = *(*int32)(unsafe.Add(a, _consts[47]))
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
	bz = Fn5143(m, f, by)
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
	bM = *(*int32)(unsafe.Add(a, _consts[48]))
	if bM == a8 {
		goto E
	}
	bN = *(*int32)(unsafe.Add(a, _consts[49]))
	if bN == 0 {
		goto E
	}
	a9 = c
	ba = 13436168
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
	Fn5406(m, bk)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto G
	goto G
}
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8545464)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cg = 0
	m.StepsLeft = b - 1
	Fn11704(m, 3, 786689, cg, cg)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8705236)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bq = 0
	m.StepsLeft = b - 1
	Fn11704(m, 3, 786689, bq, bq)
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
	eu = Fn6884(m, l0, l1, l2, l3, l4, 0)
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
	Fn6402(m, l4)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bV = Fn6404(m, l4)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bW = Fn6404(m, l4)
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
	c = Fn6459(m)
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
	dM = Fn6461(m, c, l3, l4)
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
	ed = Fn6475(m, E, b8)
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
	ef = Fn6501(m, E, E, c, l4)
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
	eh = Fn6456(m, l0, ax, c, l4)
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
	Fn6460(m, e)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8705236)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = 0
	m.StepsLeft = b - 1
	Fn11704(m, 3, 102, bs, bs)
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
	dG = Fn6475(m, l0, 1)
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
	ej = Fn6475(m, l0, 1)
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
	dW = Fn6453(m, y, y, y, c, l4)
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
	dS = Fn6449(m, j, J)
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
	dU = Fn6430(m, 0, x, j, l3, l4)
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
	dO = Fn6475(m, j, J)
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
	dQ = Fn6501(m, j, j, c, l4)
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
	d5 = Fn6449(m, k, A)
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
	d7 = Fn6430(m, b7, z, k, l3, l4)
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
	d1 = Fn6475(m, k, A)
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
	d3 = Fn6501(m, k, k, c, l4)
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
	d9 = Fn6449(m, p, s)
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
	eb = Fn6430(m, 0, C, p, l3, l4)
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
	Fn6402(m, l4)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn6404(m, l4)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn6404(m, l4)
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
	eR = Fn6881(m, h+12, l3)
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
	Fn6468(m, W)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6468(m, h+32)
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
	Fn11710(m, W, 8986334, 0)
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
	eJ = Fn6475(m, l0, 1)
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
	eV = Fn6435(m, u, l1, l3, l4)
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
	eY = Fn6882(m, F, u, u, h+12, l4)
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
	a4 = Fn6404(m, l4)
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
	e2 = Fn6882(m, a4, e1, F, h+12, l4)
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
	e7 = Fn6475(m, l0, 1)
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
	eT = Fn6881(m, h+12, F)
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
	eP = Fn6471(m, F, l3)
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
	a6 = Fn6404(m, l4)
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
	e5 = Fn6471(m, a6, l2)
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
	fk = Fn6882(m, l0, l0, fj, h+12, l4)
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
	fh = Fn6882(m, l0, l0, l0, h+12, l4)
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
	ff = Fn6882(m, l0, l0, l0, h+12, l4)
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
func Fn7285(m *base.Module, l0 int32, l1 int32) {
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
func Fn7307(m *base.Module, l0 int32, l1 int32) int64 {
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
	Fn7299(m, h, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, e, l1, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, h, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, e, l1, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, h, e)
	b = m.M
	a = m.StepsLeft
	c = e + 192
	m.StepsLeft = a - 1
	Fn7299(m, c, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, h, c)
	b = m.M
	a = m.StepsLeft
	d = e + 128
	m.StepsLeft = a - 1
	Fn7297(m, d, e, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, h, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, h, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, d, e, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, e, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, h, d, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, e, l1, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, e, h, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, h, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, h, e, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, d, h)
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
		Fn7299(m, W, l)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn7299(m, l, W)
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
	Fn7297(m, e, q, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, l, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, q, l1, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, l, q)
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
		Fn7299(m, j, p)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn7299(m, p, j)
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
	Fn7297(m, aa, e, p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7299(m, e, aa)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn7297(m, p, e, l1)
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
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cc = 10809712
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	cd = *(*int32)(unsafe.Add(a, _consts[51]))
	ai = ah + cd
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	cx = int64(*(*uint32)(unsafe.Add(a, _consts[52])))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	aS = cx + (cy + base.I64_extend_i32_u(base.B2i32(uint32(ai) < uint32(ah))))
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(aS)
	cz = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	s = 32
	aT = cz + (cA + int64(uint64(aS)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aT)
	cB = int64(*(*uint32)(unsafe.Add(a, _consts[54])))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	aU = cB + (cC + int64(uint64(aT)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(aU)
	cD = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	aV = cD + (cE + int64(uint64(aU)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(aV)
	cF = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	aW = cF + (cG + int64(uint64(aV)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(aW)
	cH = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	aX = cH + (cI + int64(uint64(aW)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(aX)
	cJ = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	aY = cJ + (cK + int64(uint64(aX)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(aY)
	cL = int64(*(*uint32)(unsafe.Add(a, _consts[59])))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	aZ = cL + (cM + int64(uint64(aY)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(aZ)
	cN = int64(*(*uint32)(unsafe.Add(a, _consts[60])))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	a0 = cN + (cO + int64(uint64(aZ)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(a0)
	cP = int64(*(*uint32)(unsafe.Add(a, _consts[61])))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+40)))
	a1 = cP + (cQ + int64(uint64(a0)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(a1)
	cR = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	a2 = cR + (cS + int64(uint64(a1)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(a2)
	cT = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+48)))
	a3 = cT + (cU + int64(uint64(a2)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+48)) = uint32(a3)
	cV = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	a4 = cV + (cW + int64(uint64(a3)>>(uint(s)%64)))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(a4)
	m.StepsLeft = c - 1
	Fn7309(m, b, b, 10787824, base.I32_wrap_i64(int64(uint64(a4)>>(uint(s)%64))))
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
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	a6 = base.I64_extend_i32_u(cg&F) + (a5 + cX)
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(a6)
	ak = G + 4
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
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
	cu = 10809648
	cZ = *(*int64)(unsafe.Add(a, _consts[67]))
	c0 = *(*int64)(unsafe.Add(a, uint32(v)))
	w = 144115188075855870
	P = cZ - c0 + w
	*(*int64)(unsafe.Add(a, uint32(p))) = P
	c1 = *(*int64)(unsafe.Add(a, _consts[68]))
	c2 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	Q = c1 - c2 + w
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = Q
	c3 = *(*int64)(unsafe.Add(a, _consts[69]))
	c4 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	R = c3 - c4 + w
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = R
	c5 = *(*int64)(unsafe.Add(a, _consts[70]))
	c6 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	S = c5 - c6 + w
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = S
	c7 = *(*int64)(unsafe.Add(a, _consts[71]))
	c8 = *(*int64)(unsafe.Add(a, uint32(v)+32))
	by = c7 - c8 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = by
	c9 = *(*int64)(unsafe.Add(a, _consts[72]))
	da = *(*int64)(unsafe.Add(a, uint32(v)+40))
	T = c9 - da + w
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = T
	db = *(*int64)(unsafe.Add(a, _consts[73]))
	dc = *(*int64)(unsafe.Add(a, uint32(v)+48))
	U = db - dc + w
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = U
	dd = *(*int64)(unsafe.Add(a, uint32(v)+56))
	de = *(*int64)(unsafe.Add(a, _consts[74]))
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
	Fn7297(m, l0+192, e, l0)
	a = m.M
	c = m.StepsLeft
	d1 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = d1
	d2 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = d2
	d3 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = d3
	d4 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = d4
	d5 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = d5
	d6 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = d7
	d8 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	Fn6378(m, b - -64, 192)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6378(m, b, 56)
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
	Fn7314(m, l0, l0, 0)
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
	Fn7316(m, l0, aL, base.B2i32(y == 4)&base.B2i32(t != 1))
	a = m.M
	c = m.StepsLeft
	goto n
a:
	m.StepsLeft = c
	return
}
func Fn8582(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8583(m, l1, P, 1)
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
	Fn8583(m, l1, P, 1)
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
func Fn8873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, d, z, bh, T, bi, U, bj, c, V, A, bk, W, bl, X, bm int32
	var bn, j, k, bo, Y, bp, Z, bq, br, aa, bs, ab, bt, f, ac, B int32
	var ad, ae, af, ag, ah, C, h, ai, aj, l, bu, bv, ak, bw, al, bx int32
	var by, bz, bA, bB, bC, am, bD, an, bE, bF, bG, bH, ao, bI, ap, aq int32
	var ar, v, as, D, bJ, n, at, au, av, aw, ax, E, ay, az, bK, bL int32
	var aA, bM, aB, F, aC, bN, aD, g, w, i, G, H, aE, aF, I, aG int32
	var s, aH, J, aI, bO, aJ, aK, bP, aL, K, aM, L, N, aN, O, bQ int32
	var aO, t, q, bR, aP, aQ, aR, bS, bT, aS, P, aT, bU, bV, aU, bW int32
	var u, bX, Q, x, aV, aW, aX, r, bY, bZ, b0, b1, b2, b3, aY, o int32
	var aZ, a0, b4, b5, b6, a1, b7, a2, b8, b9, ca, cb, cc, cd, a3, ce int32
	var a4, cf, R, y, cg, ch, ci, a5, cj, a6, ck, p, S, cl, a7, cm int32
	var a8, cn, co, cp, cq, cr, cs, ct, a9, cu, ba, cv, cw, cx, bb, bc int32
	var cy, bd, be, cz, cA, cB, bf, e int32
	_ = bR
	bg = m.G0
	d = bg - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if z&8 == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V != 0 {
		goto k
	}
	u = l0 + 72
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bX != 0 {
		goto l
	}
	aY = 0
	o = l5 & (aY - c)
	aZ = aY
m:
	a0 = 0
	if aZ != c {
		R = l1
		y = a0
		goto d
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if b4&3 == 1 {
		goto n
	}
o:
	if uint32(l3) < uint32(c) {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l0+16, c)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	R = l1 + c
	y = c
d:
	if o == 0 {
		bc = y
		goto e
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if cg&3 != 1 {
		p = o
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o != ch {
		p = o
		goto f
	}
	if uint32(o) < uint32(c) {
		goto r
	}
	p = o - c
f:
	S = y + p
	if uint32(l3) < uint32(S) {
		goto s
	}
	if p == 0 {
		bc = S
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	m.StepsLeft = b - 1
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, R, co, p)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cw + p
	cx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = cx - p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	bd = S
	be = bb
u:
	if be != 0 {
		goto v
	}
	bf = 1
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bd
	e = bf
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
j:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	T = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, T, 8646666)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 114, U, U)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj == 0 {
		e = T
		goto b
	}
a:
	m.StepsLeft = b
	return 0
k:
	A = 0
	if base.B2i32(base.B2i32(l4 == A)|base.B2i32(l1 != l4)|base.B2i32(uint32(l3) < uint32(l5)) == A)&(z&1) == A {
		goto x
	}
	if z&2 == 0 {
		goto y
	}
	bn = base.I32_rem_u_s(l5, c)
	j = c - bn
	k = j + l5
	if uint32(l3) < uint32(k) {
		goto z
	}
	if 257 <= uint32(j) {
		goto A
	}
	f = j - 1
	if V != 768 {
		goto B
	}
	aj = 0
	if base.B2i32(f == aj)|base.B2i32(uint32(j) < 2) == aj {
		goto C
	}
D:
	*(*uint8)(unsafe.Add(a, uint32(l1+l5+j-1))) = uint8(f)
	l = k
c:
	bu = base.I32_rem_u_s(l, c)
	if bu != 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bF != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	ao = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if bI&2 != 0 {
		e = ao
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aq = l0 + 88
	ar = l0 + 92
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	as = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch D - 768 {
	case 0:
		goto I
	case 1:
		goto J
	case 2, 3:
		goto g
	default:
	}
	switch D - 65277 {
	case 0, 2:
		goto g
	case 1:
		P = as
		goto h
	default:
	}
	if D != 256 {
		P = as
		goto h
	}
g:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = bM - c
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	F = l1 + c
	aC = aB
K:
	bN = base.B2i32(c != 1)
	aD = v + bN
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aD) <= uint32(g) {
		goto L
	}
	aS = 0
M:
	P = aS
h:
	aT = P
N:
	if aT != 0 {
		e = ao
		goto b
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8646666)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, aU, aU)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = 0
	goto b
x:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, W, 8646666)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, X, X)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = W
	goto b
y:
	l = l5
	goto c
z:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, Y, 8646666)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Z = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, Z, Z)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	e = Y
	goto b
A:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, aa, 8646666)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, ab, ab)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = aa
	goto b
B:
	if uint32(k) <= uint32(l5) {
		l = k
		goto c
	}
	ac = j & 7
	if ac != 0 {
		goto O
	}
	ah = l5
P:
	if uint32(j-1) < 7 {
		l = k
		goto c
	}
	C = ah
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = l1 + C
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(h+7))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(h+4))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(f)
	ai = C + 8
	if uint32(ai) < uint32(k) {
		C = ai
		goto Q
	}
	l = k
	goto c
O:
	B = l5
	ad = ac
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+B))) = uint8(f)
	ae = 1
	af = B + ae
	ag = ad - ae
	if ag != 0 {
		B = af
		ad = ag
		goto R
	}
	ah = af
	goto P
C:
	base.MemoryFill(m, l1+l5, int32(0), f)
	goto D
E:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, ak, 8646666)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, al, al)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = ak
	goto b
F:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, am, 8646666)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, an, an)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	e = am
	goto b
G:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn11710(m, bG, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto H
I:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = v + 1
	if uint32(at) <= uint32(n) {
		goto S
	}
	aA = 0
T:
	aT = aA
	goto N
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = l1
	aC = bJ
	goto K
S:
	au = 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n+l1-au))))
	aw = av + au
	ax = 0
	E = at + av
	ay = (c-aw)&(c^-1) | (n - E ^ E | (n ^ E) ^ n)
	if ax <= ay {
		goto U
	}
	az = ax
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n - az
	m.StepsLeft = b - 1
	bK = Fn8855(m, l2, n, l1, aq, ar, c, v, ay>>31^-1, ap)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aA = bK
	goto T
U:
	az = aw
	goto V
L:
	if c != 1 {
		goto W
	}
	aR = -1
X:
	m.StepsLeft = b - 1
	bS = Fn8855(m, l2, aC, F, aq, ar, c, v, aR, ap)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aS = bS
	goto M
W:
	w = g + F
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w-1))))
	G = i + aD
	H = (g - G ^ G | (g ^ G) ^ g ^ -1) >> 31
	if g == 0 {
		t = H
		goto i
	}
	aE = 0
	if g != 1 {
		goto Y
	}
	N = aE
	aN = H
Z:
	O = -1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(w+(N^O)))))
	if uint32(i) < uint32(N) {
		goto aa
	}
	aO = bQ ^ i ^ O
ab:
	t = aO & aN
i:
	q = 255
	bR = base.B2i32(t&q == q)
	if t&q == q {
		goto ac
	}
	aP = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + aP
	if t&q == q {
		goto ae
	}
	aQ = 0
af:
	aR = aQ
	goto X
Y:
	aF = 256
	if uint32(aF) <= uint32(g) {
		goto ag
	}
	I = g
ah:
	aG = 1
	s = aE
	aH = H
	J = w - aG
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = -1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32(i) < uint32(s) {
		goto aj
	}
	aJ = bO ^ i ^ aI | -256
ak:
	aK = -1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(w+(s^-2)))))
	if uint32(i) <= uint32(s) {
		goto al
	}
	aL = bP ^ i ^ aK | -256
am:
	K = aJ & aH & aL
	aM = 2
	L = s + aM
	if I&510 != L {
		s = L
		aH = K
		J = J - aM
		goto ai
	}
	if I&aG == 0 {
		t = K
		goto i
	}
	N = L
	aN = K
	goto Z
ag:
	I = aF
	goto ah
aj:
	aJ = aI
	goto ak
al:
	aL = aK
	goto am
aa:
	aO = O
	goto ab
ac:
	aP = i ^ -1
	goto ad
ae:
	aQ = -1
	goto af
l:
	Q = d + 12
	x = d + 8
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	aW = *(*int32)(unsafe.Add(a, uint32(u)))
	aX = c - aW
	if uint32(aV) < uint32(aX) {
		goto an
	}
	r = aX
ao:
	if r != 0 {
		goto ap
	}
aq:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ - r
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b0 + r
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1 + r
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = b2 & (0 - c)
	aZ = b3
	goto m
an:
	r = aV
	goto ao
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	base.MemoryCopy(m, l0+16+aW, bY, r)
	goto aq
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 == 0 {
		R = l1
		y = a0
		goto d
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	a1 = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, a1, 8646666)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	a2 = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 106, a2, a2)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	e = a1
	goto b
q:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a3 = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, a3, 8646666)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a4 = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, a4, a4)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e = a3
	goto b
e:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = bc
	be = cy
	goto u
r:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a5 = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, a5, 8646666)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a6 = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 106, a6, a6)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	e = a5
	goto b
s:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, a7, 8646666)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a8 = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 106, a8, a8)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	e = a7
	goto b
t:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a9 = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, a9, 8646666)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ba = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 102, ba, ba)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	e = a9
	goto b
v:
	m.StepsLeft = b - 1
	cz = Fn8857(m, l0+16, u, c, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
		bf = base.B2i32(cB == 0)
		goto w
	}
	e = 0
	goto b
}
func Fn8899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
func Fn9344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bp = 10840096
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
	Fn9342(m, c, mt)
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
	aN = 10840096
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
	bb = 10840096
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
	Fn6378(m, f, j6)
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
	Fn9342(m, c, kb)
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
	aH = 10840096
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
	Fn9341(m, c, g7, 16, 1)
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
	Fn9341(m, c, aS, g9, 1)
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
	Fn9341(m, c, iy, 16, 1)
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
	Fn9341(m, c, a0, iA, 1)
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
	Fn9341(m, c, iC, 16, 1)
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
	Fn9341(m, c, a4, iE, 1)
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
	Fn9341(m, c, j2, 16, 1)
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
	Fn9341(m, c, bd, j4, 1)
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
	Fn9341(m, c, j7, 16, 1)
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
	Fn9341(m, c, bh, j9, 1)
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
	Fn9341(m, c, lJ, 16, 1)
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
	Fn9341(m, c, bu, lL, 1)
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
	Fn9341(m, c, lO, 16, 1)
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
	Fn9341(m, c, by, lQ, 1)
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
	bB = 10840096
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
	Fn9341(m, c, lU, 16, 1)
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
	Fn9341(m, c, bD, lW, 1)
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
	Fn9341(m, c, l5, 16, 1)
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
	Fn9341(m, c, bH, l7, 1)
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
	Fn9341(m, c, l9, 16, 1)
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
	Fn9341(m, c, bL, mb, 1)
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
	bQ = 10840096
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
	Fn9341(m, c, mf, 16, 1)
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
	Fn9341(m, c, bS, mh, 1)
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
	bV = 10840096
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
	Fn9341(m, c, ml, 16, 1)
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
	Fn9341(m, c, bX, mn, 1)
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
	Fn9341(m, c, mp, 16, 1)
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
	Fn9341(m, c, b2, mr, 1)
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
func Fn11400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn9240(m, b+24, l4, 1)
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
	Fn9240(m, b+24, l4, 1)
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
func Fn11512(m *base.Module, l0 int32) int32 {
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
	aE = Fn11520(m, v)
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
	K = Fn11718(m)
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
	L = Fn11517(m, l0)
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
	P = Fn6342(m, l0)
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
	Q = Fn9717(m)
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
	e = Fn11707(m, 52, 8986334, 0)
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
	X = Fn6342(m, l0)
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
	o = Fn11706(m, 8, 8986334, 0)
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
	Z = Fn6342(m, l0)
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
	aa = Fn6342(m, l0)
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
	d = Fn11707(m, 40, 8986334, 0)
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
	ab = Fn6223(m, 7340)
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
	ac = Fn11718(m)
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
	ad = Fn6223(m, 0)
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
	ae = Fn11718(m)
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
	Fn11457(m, d)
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
	g = Fn11707(m, 28, 8986334, 0)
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
	cm = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	m.StepsLeft = b - 1
	f = Fn11707(m, 20, 8986334, s)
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
	B = Fn11718(m)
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
	c = Fn11707(m, 48, 8986334, 0)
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
	as = Fn6223(m, 0)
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
	n = Fn6203(m, 3068, 3069)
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
	at = Fn6340(m)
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
	au = Fn11707(m, 28, 8986334, 0)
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
	av = Fn9717(m)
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
	aw = Fn6340(m)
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
	ax = Fn11707(m, 4, 8986334, 0)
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
	ay = Fn11707(m, 44, 8986334, 0)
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
	bW = Fn6259(m, l0, 8535670, 1)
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
	bY = Fn6259(m, l0, 8573075, 1)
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
	b0 = Fn6259(m, l0, 8477638, 1)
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
	b2 = Fn6259(m, l0, 8419893, 1)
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
	b4 = Fn6259(m, l0, 8420096, 1)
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
	b6 = Fn6259(m, l0, 8653240, 1)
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
	b8 = Fn6263(m, l0, 8488266, az)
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
	ca = Fn6263(m, l0, 8547900, 1)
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
	J = Fn6223(m, 7397)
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
	r = Fn11706(m, 12, 8986334, 0)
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
	ce = Fn6231(m, J, r)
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
	Fn11710(m, r, 8986334, 0)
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
	Fn11720(m, ck)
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
	Fn11511(m, l0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto k
o:
	m.StepsLeft = b - 1
	N = Fn11718(m)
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
	Fn11511(m, l0)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6240(m, l0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto k
q:
	m.StepsLeft = b - 1
	aM = Fn11666(m, 262144)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn6265(m, 10811752)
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
	Fn11710(m, W, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, e, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto r
L:
	m.StepsLeft = b - 1
	S = Fn11718(m)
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
	aQ = Fn11520(m, w)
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
	aS = Fn11520(m, e+20)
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
	Fn11720(m, aU)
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
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[86]))) = V
	*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[87]))) = uint8(V)
	goto i
t:
	m.StepsLeft = b - 1
	Y = Fn11718(m)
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
	Fn11710(m, o, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto u
O:
	m.StepsLeft = b - 1
	i = Fn6203(m, 3405, 3406)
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
	Fn11720(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 3410
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 3409
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 3407
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 3408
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
	af = Fn11718(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	m.StepsLeft = b - 1
	j = Fn6203(m, 3059, 3060)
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
	k = Fn6203(m, 3059, 3060)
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
	ag = Fn6223(m, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ag
	m.StepsLeft = b - 1
	ah = Fn6223(m, 0)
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
	Fn6253(m, g)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto z
S:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 3064
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 3063
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 3061
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 3062
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 3064
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 3063
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 3061
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 3062
	goto V
g:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bG&1 != 0 {
		h = s
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn6234(m, bH, 4157)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn6363(m, bJ)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11720(m, B)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, f, 8986334, 0)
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
	Fn11720(m, D)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn6241(m, bz)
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
	Fn11710(m, H, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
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
	D = Fn11718(m)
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
	q = Fn11707(m, 16, 8986334, 0)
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
	ap = Fn11708(m, u, ao)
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
	F = Fn11706(m, u, 8986334, 0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3091
	goto ab
l:
	if u != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(t - 1)
	m.StepsLeft = b - 1
	aq = Fn11713(m)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3092
	goto af
W:
	bB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	Fn11710(m, bB, 8986334, 0)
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
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 3073
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 3072
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 3070
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 3071
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = 257
	aC = aB << 3
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[86]))) = aD
	*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[87]))) = uint8(aD)
	goto K
}
func Fn11955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a9 = Fn11953(m, c+80, l3, B, a8, ah, ag)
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
	bo = Fn11954(m, c+84, P, 427, 2048, l0)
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
	Fn7965(m, e)
	b = m.M
	a = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(b, uint32(c)+84))
	m.StepsLeft = a - 1
	Fn6234(m, dp, 7582)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(b, uint32(c)+80))
	m.StepsLeft = a - 1
	Fn6234(m, dr, 7583)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8873332)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 104, ab, ab)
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
	aZ = Fn8436(m, l3, l2)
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
	a1 = Fn7884(m, l3, 13007652, c+16, c+12)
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
	bl = Fn11953(m, c+80, n, K, bj, O, bk)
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
	Fn6234(m, P, 7583)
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
	R = Fn7875(m, l2)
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
	bs = Fn6280(m)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bu = Fn6530(m, 427)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn8524(m, 0, bu, 0)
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
	bB = Fn6281(m)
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
	T = Fn10767(m, as, S, l0, -1, 2048, R, 0)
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
	s = Fn6557(m, 12997192)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8850580)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, at, at)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7872(m, T)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8499(m, p)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	f = 0
o:
	m.StepsLeft = a - 1
	Fn7855(m, R)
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
	U = Fn6223(m, 0)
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
	Fn7969(m, t)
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
	av = Fn7876(m, l2, 417)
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
	aw = Fn7876(m, l2, 856)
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
	cb = Fn11954(m, c+84, V, -1, ay, ay)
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
	Fn6234(m, W, 7583)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 0
	az = *(*int32)(unsafe.Add(b, uint32(c)+84))
	m.StepsLeft = a - 1
	j = Fn6557(m, 12996932)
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
	cj = Fn6594(m, ci, 3)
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
	Fn7965(m, j)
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
	cv = Fn6619(m, az, 12997340, cu+20)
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
	Fn6234(m, az, 7582)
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
	cA = *(*int32)(unsafe.Add(b, _consts[88]))
	cB = m.G0
	v = cB - 16
	m.G0 = v
	cC = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	Fn6609(m, cC, 12997020)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 0
	m.StepsLeft = a - 1
	aH = Fn6557(m, 12997020)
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
	X = Fn6390(m, 2)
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
	cK = Fn6594(m, X, 2048)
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
	Z = Fn11706(m, 8, 8986334, Y)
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
	cT = Fn8492(m, cS, Z, aN, 0)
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
	cZ = Fn6528(m, cA)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c1 = Fn7995(m, cY, cZ, 5, 0)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8761185)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, aP, aP)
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
	c9 = Fn11729(m, d, l0, -1, h+16, h+12, 0)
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
	dj = Fn6546(m, dh, h+16, di)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aT = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, aT, 8761170)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aU = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 111, aU, aU)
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
	bx = Fn6530(m, 427)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bz = Fn7985(m, bx)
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
	Fn8499(m, p)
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
	bG = Fn6528(m, 151)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = T
	*(*int32)(unsafe.Add(b, uint32(s))) = bG
	m.StepsLeft = a - 1
	Fn8499(m, p)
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
	bP = Fn6231(m, au, f)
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
	bS = Fn6231(m, U, f)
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
	Fn6219(m, bU)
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
	bY = Fn7877(m, l2, av)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b0 = Fn7435(m, g+8, bY)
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
	b3 = Fn7877(m, l2, aw)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	b5 = Fn7435(m, g+8, b3)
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
	b7 = Fn11732(m, g, G, -1)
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
	b9 = Fn11731(m, g, c+16, ax)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410280)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aA = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, aA, aA)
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
	cl = Fn6528(m, 21)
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
	aE = Fn6390(m, 4)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8410280)
	b = m.M
	a = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aF = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, aF, aF)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto ah
au:
	m.StepsLeft = a - 1
	Fn11710(m, aD, 8986334, 0)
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
	Fn7965(m, d)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, aI, 8761185)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aJ = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, aJ, aJ)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aK = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, aK, 8761185)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aL = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 524301, aL, aL)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8761170)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aQ = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 110, aQ, aQ)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8761170)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aR = 0
	m.StepsLeft = a - 1
	Fn11704(m, 35, 109, aR, aR)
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
func Fn12167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	ad = Fn12125(m, ac, l0)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = af
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	Q = aX + 1
	if ag|base.B2i32(32 < uint32(Q)) == af {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	ah = Fn12110(m, a1, a2)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	ab = 0
j:
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(ag)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	a8 = Fn12114(m, a5, r, a6, 0, (a4^-1)<<11&1073741824, l, a7)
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
	ap = Fn4513(m, i+base.B2i32(ao != 0))
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	m.StepsLeft = b - 1
	bf = Fn12127(m, ap, r, s, ae, Q, i, ao, l6)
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
	bi = Fn3208(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, aq)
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
	Fn4471(m, aB, 8898985, e)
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
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, _consts[93]))
	l = a0
	goto i
c:
	cd = *(*int32)(unsafe.Add(a, _consts[93]))
	if l == cd {
		ab = p
		goto j
	}
	m.StepsLeft = b - 1
	Fn12111(m, l)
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
	Fn4936(m, x)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = P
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
	E = Fn4989(m, f, 1, n, 24)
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
	Fn17415(m, ak, 8, 8486979, ak)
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
	bW = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	bX = Fn12114(m, bV, r, aM, aN, 1073741824, l, bW)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = 1
	x = c
	goto k
C:
	m.StepsLeft = b - 1
	Fn4652(m, q+-32)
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
	Fn4652(m, q+-16)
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
	bm = Fn4674(m, q+-16)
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
	Fn4936(m, d)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	N = Fn12114(m, bO, r, bP, h, -1073741816, l, bQ)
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
	Fn4471(m, 1, 8898985, q+-48)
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
	u = Fn5001(m, c, 1, j, 24)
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
	C = Fn4996(m, j&-8+24)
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
	Fn4936(m, d)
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
	Fn4936(m, d)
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
r:
	m.StepsLeft = b - 1
	v = Fn4996(m, j&-8+24)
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
	Fn17682(m, c)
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
	w = Fn4984(m, n&-8+24)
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
func Fn13590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	C = c + 12
	D = c + 8
	q = c + 4
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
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
	gv = Fn17578(m, base.F64_abs(base.F64_div(H, aK)))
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
	gc = Fn17581(m, h, aG)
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
	gD = Fn17582(m, bp, bo, 1)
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	e3 = m.G0
	d = e3 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
	if e4 == 0 {
		goto aB
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	y = d + 12
	z = d + 8
	p = d + 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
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
	gg = Fn17578(m, base.F64_abs(base.F64_div(G, aI)))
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
	fl = Fn17581(m, g, an)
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
	gp = Fn17582(m, bl, bk, 1)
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
	Fn13590(m, l0, l1, l2, l3, l4, e)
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
	Fn13585(m, l0, i, n, e)
	a = m.M
	b = m.StepsLeft
	goto d
aN:
	g = base.F64_add(G, aI)
	goto b
aO:
	m.StepsLeft = b - 1
	ge = Fn17578(m, G)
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
	gh = *(*float64)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[101])))
	ce = gh
	goto v
aR:
	if al != 2146435072 {
		goto bm
	}
	gf = *(*float64)(unsafe.Add(a, uint32(aM<<3)+uint32(_consts[102])))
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
	fj = Fn17581(m, g, am)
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
	gj = Fn17580(m, bj, bi)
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
	gi = Fn17580(m, g, float64(0))
	a = m.M
	b = m.StepsLeft
	ab = gi
	goto g
bq:
	m.StepsLeft = b - 1
	gm = Fn17582(m, bj, bi, 1)
	a = m.M
	b = m.StepsLeft
	ab = gm
	goto g
bp:
	m.StepsLeft = b - 1
	gl = Fn17580(m, bj, bi)
	a = m.M
	b = m.StepsLeft
	ab = base.F64_neg(gl)
	goto g
bo:
	m.StepsLeft = b - 1
	gk = Fn17582(m, bj, bi, 1)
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
	gn = Fn17582(m, g, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	ac = gn
	goto f
a1:
	ac = base.F64_sub(g, g)
	goto f
a4:
	m.StepsLeft = b - 1
	gs = Fn17580(m, bl, bk)
	a = m.M
	b = m.StepsLeft
	ac = base.F64_neg(gs)
	goto f
a3:
	m.StepsLeft = b - 1
	gr = Fn17582(m, bl, bk, 1)
	a = m.M
	b = m.StepsLeft
	ac = base.F64_neg(gr)
	goto f
a2:
	m.StepsLeft = b - 1
	gq = Fn17580(m, bl, bk)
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
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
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
		Fn13585(m, l0, i, aO, e)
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
	Fn13595(m, l0, i-cK, n, i+bx+(cK^-1), r, e)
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
	by = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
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
		Fn13585(m, l0, aR, n, e)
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
	Fn13585(m, l0, l, ad, e)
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
	Fn13585(m, l0, aP, aQ, e)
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
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if Z < fq {
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	if fr < Z {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if s < fs {
		goto h
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if ft < s {
		goto h
	}
	m.StepsLeft = b - 1
	as = Fn13587(m, l0, s, Z)
	a = m.M
	b = m.StepsLeft
	if as == e {
		goto h
	}
	if ar != 0 {
		goto b6
	}
b7:
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if at < fx {
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	if fy < at {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if s < fz {
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if fA < s {
		goto i
	}
	m.StepsLeft = b - 1
	au = Fn13587(m, l0, s, at)
	a = m.M
	b = m.StepsLeft
	if au == e {
		goto i
	}
	if aT != 0 {
		goto b8
	}
b9:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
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
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
	if as == fu {
		goto h
	}
	goto b7
b8:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if t < fG {
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	if fH < t {
		goto j
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if aa < fI {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if fJ < aa {
		goto j
	}
	m.StepsLeft = b - 1
	ay = Fn13587(m, l0, aa, t)
	a = m.M
	b = m.StepsLeft
	if ay == e {
		goto j
	}
	if ax != 0 {
		goto ca
	}
cb:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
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
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if t < fN {
		goto k
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	if fO < t {
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if az < fP {
		goto k
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	if fQ < az {
		goto k
	}
	m.StepsLeft = b - 1
	aA = Fn13587(m, l0, az, t)
	a = m.M
	b = m.StepsLeft
	if aA == e {
		goto k
	}
	if aV != 0 {
		goto cc
	}
cd:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
	if ay == fK {
		goto j
	}
	goto cb
cc:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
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
		Fn13585(m, l0, f, aW, l5)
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
	Fn13595(m, l0, f-dZ, o, f+bV+(dZ^-1), k, l5)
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
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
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
		Fn13585(m, l0, aZ, k, l5)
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
	Fn13585(m, l0, f, ai, l5)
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
	Fn13585(m, l0, aX, aY, l5)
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
	gt = Fn17578(m, H)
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
	gw = *(*float64)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[101])))
	cg = gw
	goto s
V:
	if aD != 2146435072 {
		goto cM
	}
	gu = *(*float64)(unsafe.Add(a, uint32(a2<<3)+uint32(_consts[102])))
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
	f9 = Fn17581(m, h, aE)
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
	gy = Fn17580(m, bn, bm)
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
	gx = Fn17580(m, h, float64(0))
	a = m.M
	b = m.StepsLeft
	X = gx
	goto l
cW:
	m.StepsLeft = b - 1
	gB = Fn17582(m, bn, bm, 1)
	a = m.M
	b = m.StepsLeft
	X = gB
	goto l
cV:
	m.StepsLeft = b - 1
	gA = Fn17580(m, bn, bm)
	a = m.M
	b = m.StepsLeft
	X = base.F64_neg(gA)
	goto l
cU:
	m.StepsLeft = b - 1
	gz = Fn17582(m, bn, bm, 1)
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
	Fn13585(m, l0, a5, a6, l5)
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
	Fn13585(m, l0, er, a8, l5)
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
	gC = Fn17582(m, h, float64(0), 0)
	a = m.M
	b = m.StepsLeft
	Y = gC
	goto e
af:
	Y = base.F64_sub(h, h)
	goto e
ai:
	m.StepsLeft = b - 1
	gG = Fn17580(m, bp, bo)
	a = m.M
	b = m.StepsLeft
	Y = base.F64_neg(gG)
	goto e
ah:
	m.StepsLeft = b - 1
	gF = Fn17582(m, bp, bo, 1)
	a = m.M
	b = m.StepsLeft
	Y = base.F64_neg(gF)
	goto e
ag:
	m.StepsLeft = b - 1
	gE = Fn17580(m, bp, bo)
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
	Fn13585(m, l0, bb, ba, l5)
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
	Fn13585(m, l0, bd, eE, l5)
	a = m.M
	b = m.StepsLeft
	bd = bd + 1
	goto dj
dl:
	eH = eA
	goto dm
ay:
	m.StepsLeft = b - 1
	Fn13585(m, l0, bf, eJ, l5)
	a = m.M
	b = m.StepsLeft
	bf = bf + 1
	goto ax
az:
	eM = eA
	goto aA
cQ:
	m.StepsLeft = b - 1
	Fn13585(m, l0, eO, bh, l5)
	a = m.M
	b = m.StepsLeft
	bh = bh + 1
	goto cP
cR:
	eR = en
	goto cS
}
func Fn14536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	bm = Fn4984(m, l2+18)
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
	if bq != 11973904 {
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
	ci = Fn14545(m, g, 12074192, 40, 12074272, 136)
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
	dF = int32(*(*uint16)(unsafe.Add(b, _consts[105])))
	dG = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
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
	dH = *(*int32)(unsafe.Add(b, uint32(cl<<2|4)+uint32(_consts[107])))
	if uint32(dH) < uint32(g) {
		goto ai
	}
	dI = *(*int32)(unsafe.Add(b, uint32(bd<<2)+uint32(_consts[107])))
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
	cP = int32(*(*uint16)(unsafe.Add(b, _consts[105])))
	cQ = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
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
	cR = *(*int32)(unsafe.Add(b, uint32(bU<<2|4)+uint32(_consts[107])))
	if uint32(cR) < uint32(N) {
		goto ax
	}
	cS = *(*int32)(unsafe.Add(b, uint32(aU<<2)+uint32(_consts[107])))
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
	bF = Fn14545(m, j, 12074192, 40, 12074272, 136)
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
	cF = *(*int32)(unsafe.Add(b, uint32(F&16777215<<2)+uint32(_consts[108])))
	aI = cF
m:
	*(*int32)(unsafe.Add(b, uint32(s))) = aI
	cG = int32(*(*uint16)(unsafe.Add(b, _consts[105])))
	cH = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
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
	cI = *(*int32)(unsafe.Add(b, uint32(bG<<2|4)+uint32(_consts[107])))
	if uint32(cI) < uint32(j) {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(aJ<<2)+uint32(_consts[107])))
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
	aD = Fn17814(m, aC, e, 1606, 12061344, 308, 12060720, 180)
	b = m.M
	a = m.StepsLeft
	if uint32(aD) < 16777216 {
		aE = aD
		goto p
	}
	cC = *(*int32)(unsafe.Add(b, uint32(aD&16777215<<2)+uint32(_consts[108])))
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
	bw = Fn14545(m, i, 12033536, 306, 12034160, 1601)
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
	cA = *(*int32)(unsafe.Add(b, uint32(C&16777215<<2)+uint32(_consts[108])))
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
	if e == 11980836 {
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
	az = Fn14544(m, ay, e)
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
	cB = *(*int32)(unsafe.Add(b, uint32(az&16777215<<2)+uint32(_consts[108])))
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
	aH = Fn14544(m, j, e)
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
	cD = *(*int32)(unsafe.Add(b, uint32(aH&16777215<<2)+uint32(_consts[108])))
	bE = cD
	goto aV
aB:
	m.StepsLeft = a - 1
	cE = Fn14537(m, j, e)
	b = m.M
	a = m.StepsLeft
	F = cE
	goto aC
aW:
	if H <= G {
		aL = t
		goto e
	}
	cK = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
	cL = int32(*(*uint16)(unsafe.Add(b, _consts[109])))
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
	cM = *(*int32)(unsafe.Add(b, uint32(bH<<2|4)+uint32(_consts[107])))
	if uint32(cM) < uint32(j) {
		goto aX
	}
	cN = *(*int32)(unsafe.Add(b, uint32(aK<<2)+uint32(_consts[107])))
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
	bM = Fn14545(m, k, 12033536, 306, 12034160, 1601)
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
	if e == 11980836 {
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
	aO = v&16777215<<2 + 12030596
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
	Y = Fn17814(m, L, e, 1508, 12048656, 838, 12046976, 191)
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
	cZ = int32(*(*uint16)(unsafe.Add(b, _consts[105])))
	c0 = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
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
	c1 = *(*int32)(unsafe.Add(b, uint32(b0<<2|4)+uint32(_consts[107])))
	if uint32(c1) < uint32(T) {
		goto bd
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(aX<<2)+uint32(_consts[107])))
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
	cX = Fn14535(m, bW, 35)
	b = m.M
	a = m.StepsLeft
	if cX != 0 {
		goto bf
	}
	m.StepsLeft = a - 1
	cY = Fn14535(m, bW, 36)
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
	cT = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
	cU = int32(*(*uint16)(unsafe.Add(b, _consts[109])))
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
	cV = *(*int32)(unsafe.Add(b, uint32(bV<<2|4)+uint32(_consts[107])))
	if uint32(cV) < uint32(N) {
		goto bi
	}
	cW = *(*int32)(unsafe.Add(b, uint32(aV<<2)+uint32(_consts[107])))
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
	da = Fn14543(m, c7, c8, c9, e)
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
	c3 = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
	c4 = int32(*(*uint16)(unsafe.Add(b, _consts[109])))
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
	c5 = *(*int32)(unsafe.Add(b, uint32(b1<<2|4)+uint32(_consts[107])))
	if uint32(c5) < uint32(T) {
		goto bm
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(aY<<2)+uint32(_consts[107])))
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
	aZ = Y&16777215<<2 + 12030596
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
	df = int32(*(*uint16)(unsafe.Add(b, _consts[105])))
	dg = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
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
	dh = *(*int32)(unsafe.Add(b, uint32(ca<<2|4)+uint32(_consts[107])))
	if uint32(dh) < uint32(aa) {
		goto bs
	}
	di = *(*int32)(unsafe.Add(b, uint32(a5<<2)+uint32(_consts[107])))
	if uint32(di) <= uint32(aa) {
		goto F
	}
	ab = a5 - 2
	goto E
d:
	m.StepsLeft = a - 1
	dC = Fn17814(m, g, e, 1508, 12048656, 838, 12046976, 191)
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
	dp = int32(*(*uint16)(unsafe.Add(b, _consts[105])))
	dq = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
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
	dr = *(*int32)(unsafe.Add(b, uint32(cg<<2|4)+uint32(_consts[107])))
	if uint32(dr) < uint32(ag) {
		goto bv
	}
	ds = *(*int32)(unsafe.Add(b, uint32(a8<<2)+uint32(_consts[107])))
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
	dn = Fn14535(m, cc, 35)
	b = m.M
	a = m.StepsLeft
	if dn != 0 {
		goto bx
	}
	m.StepsLeft = a - 1
	do = Fn14535(m, cc, 36)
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
	dj = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
	dk = int32(*(*uint16)(unsafe.Add(b, _consts[109])))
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
	dl = *(*int32)(unsafe.Add(b, uint32(cb<<2|4)+uint32(_consts[107])))
	if uint32(dl) < uint32(aa) {
		goto bA
	}
	dm = *(*int32)(unsafe.Add(b, uint32(a6<<2)+uint32(_consts[107])))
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
	dA = Fn14543(m, dx, dy, dz, e)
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
	dt = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
	du = int32(*(*uint16)(unsafe.Add(b, _consts[109])))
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
	dv = *(*int32)(unsafe.Add(b, uint32(ch<<2|4)+uint32(_consts[107])))
	if uint32(dv) < uint32(ag) {
		goto bE
	}
	dw = *(*int32)(unsafe.Add(b, uint32(a9<<2)+uint32(_consts[107])))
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
	dD = Fn14537(m, g, e)
	b = m.M
	a = m.StepsLeft
	cj = dD
	goto ad
af:
	ba = z&16777215<<2 + 12030596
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
	dJ = int32(*(*uint16)(unsafe.Add(b, _consts[106])))
	dK = int32(*(*uint16)(unsafe.Add(b, _consts[109])))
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
	dL = *(*int32)(unsafe.Add(b, uint32(cm<<2|4)+uint32(_consts[107])))
	if uint32(dL) < uint32(g) {
		goto bJ
	}
	dM = *(*int32)(unsafe.Add(b, uint32(be<<2)+uint32(_consts[107])))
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
	aq = Fn17814(m, bj, e, 1606, 12061344, 308, 12060720, 180)
	b = m.M
	a = m.StepsLeft
	if !(16777216 <= uint32(aq)) {
		cq = aq
		goto V
	}
	bk = aq&16777215<<2 + 12030596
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
func Fn14657(m *base.Module, l0 int32, l1 int32) {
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
	bc = Fn690(m, aC, bb)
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
	Fn673(m, bf, bd, 0, bg, be)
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
	B = *(*int32)(unsafe.Add(a, _consts[110]))
	aE = aD + 16
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	m.StepsLeft = b - 1
	bh = Fn4984(m, aF+17)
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
	cH = *(*int32)(unsafe.Add(a, _consts[111]))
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
	if B != 11973904 {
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
	Fn672(m, a9, a9)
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
	Fn4936(m, z)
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
	Fn4936(m, z)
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
	aU = Fn4994(m, f, w-f)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cZ = Fn17670(m, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bH = Fn14515(m, aU, cZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4936(m, aU)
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
	z = Fn4984(m, o-G)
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
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX)+uint32(_consts[112]))))
	if bY < 0 {
		goto y
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(bW)+uint32(_consts[112]))))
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
func Fn15242(m *base.Module, l0 int32, l1 int32) {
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
	bT = Fn15234(m, bR, bS, aS, aS)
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
	cy = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint16)(unsafe.Add(a, uint32(r)+4)) = uint16(cy)
	cz = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	m.StepsLeft = b - 1
	cA = Fn4510(m)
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
	cM = Fn15236(m, H, c+104, cL|h, ba, ba, c+88)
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
	Fn4475(m, 0, 8716299, c)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[115]))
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
	aT = Fn3215(m, bZ)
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
	Fn679(m, 2, 8471257, 0)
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
	Fn680(m, 3, 8516906, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
W:
	m.StepsLeft = b - 1
	n = Fn3197(m)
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
	Fn4478(m, 8581480, c+48)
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
	Fn4936(m, n)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
ad:
	m.StepsLeft = b - 1
	Fn17682(m, n)
	a = m.M
	b = m.StepsLeft
	goto b
X:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8580350, 0)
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
	Fn4477(m, 8606455, 0)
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
	Fn4477(m, 8514042, c+32)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	Fn4936(m, cg)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	o = Fn3197(m)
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
	Fn4478(m, 8581078, c - -64)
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
	Fn4936(m, o)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
af:
	m.StepsLeft = b - 1
	Fn17682(m, o)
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
	Fn680(m, 2, 8890548, 0)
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
	p = Fn3197(m)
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
	Fn4478(m, 8581149, c+16)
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
	Fn4936(m, p)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
ai:
	m.StepsLeft = b - 1
	Fn17682(m, p)
	a = m.M
	b = m.StepsLeft
	goto b
t:
	dx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.StepsLeft = b - 1
	Fn15286(m, dx, H)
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
	cD = Fn15235(m, H, a6, a6, cC)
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
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if base.B2i32(X == 0)|base.B2i32(X != a7) != 0 {
		ab = X
		ac = a7
		goto u
	}
	Y = r + 1
	Z = 8889517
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
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if base.B2i32(ax == 0)|base.B2i32(ax != bC) != 0 {
		aB = ax
		aC = bC
		goto v
	}
	ay = r + 1
	az = 8889517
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
	Fn4652(m, l1)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10621884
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
	cG = Fn15236(m, H, a9, cF, ad, ad, ad)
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
	cJ = Fn4557(m, cI, a9)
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
	Fn4936(m, du)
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
	cV = Fn4542(m, g, d, c+104)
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
	cT = Fn4558(m, g, cS, c+104)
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
	de = Fn4510(m)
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
	dd = Fn17657(m, P+16, d+16, bq)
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
	c8 = Fn4490(m, d)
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
	dq = Fn4556(m, dp, c+104)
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
	dn = Fn4542(m, bu, B, c+72)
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
	dl = Fn4558(m, bu, dk, c+72)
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
func Fn15521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bC = Fn15521(m, l0, o, g, l3, i+28)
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
	Fn15696(m, d)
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
	Fn15656(m, d, base.I32_extend8_s(l3), g)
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
	Fn15384(m, aK, 8394575, 0)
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
	Fn15440(m, aI)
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
	u = Fn15398(m, l0)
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
	Fn15656(m, u, base.I32_extend8_s(l3), g)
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
	C = Fn15398(m, l0)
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
	bM = Fn17670(m, at+au)
	a = m.M
	b = m.StepsLeft
	R = bM & 1073741823
	av = 1
	aw = base.I32_div_s(R-av, au)
	m.StepsLeft = b - 1
	D = Fn15347(m, l0, base.I64_extend_i32_u(aw+av))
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
	bQ = Fn15388(m, C, D, base.I64_extend_i32_u(aw), aH, 10044)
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
	r = Fn15398(m, l0)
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
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab&255)+uint32(_consts[116]))))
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
	ae = Fn15521(m, l0, a0, g, 65, l4)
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
	a2 = Fn15657(m, af, H&255, g)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	Fn15656(m, a4, base.I32_extend8_s(l3), g)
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
	B = 8986334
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
	I = 8897215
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
	c = Fn15398(m, l0)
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[117]))))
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
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[117]))))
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
	Fn15656(m, c, base.I32_extend8_s(l3), 1)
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
	bA = Fn15454(m, c, g)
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
	Fn15387(m, c, aO)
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
	ap = Fn15483(m, l0, 8502477, i)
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
	bq = Fn15388(m, c, ap, -1, 1, 10044)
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
	bt = Fn15550(m, bs, c)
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
	bi = Fn17677(m, l, 8848836)
	a = m.M
	b = m.StepsLeft
	am = bi & 1073741823
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l+am))))
	m.StepsLeft = b - 1
	bk = Fn15480(m, l, ah, am+base.B2i32(bj != 0), 1)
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
	Fn15387(m, c, aT)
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
	Fn15478(m, c, 1)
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
	Fn15389(m, r)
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
func Fn15532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, v, K, L, N, O, n, o, ay, az, P, Q, R, S, T int32
	var U, V, p, aA, aB, w, x, y, W, aC, aD, X, Y, e, q, h int32
	var z, aE, aF, aG, r, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, Z, aa, A, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, ab int32
	var s, ac, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, ad, bg int32
	var bh, bi, t, bj, bk, bl, bm, bn, B, bo, bp, bq, C, br, bs, ae int32
	var bt, c, bu, i, af, D, ag, bv, j, bw, ah, bx, E, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, ai, bJ, aj, ak, al, am, k, d int32
	var an, bK, bL, f, ao, l, F, ap, aq, bM, bN, bO, g, ar, u, G int32
	var as, H, at int32
	var au, av, aw, ax int64
	_, _, _, _, _, _, _, _, _ = aN, aP, aY, a0, a8, ba, bp, bC, bE
	I = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J != 0 {
		goto i
	}
	n = I
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto k
	}
	Q = l0 + 4
	R = l0 + 8
l:
	S = 13453428
	T = *(*int32)(unsafe.Add(a, uint32(Q)))
	if T == 0 {
		e = S
		goto c
	}
	U = R
	V = T
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if n != aA {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	w = l1
	x = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if y == W {
		goto o
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[116]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[116]))))
	if aC != aD {
		goto f
	}
p:
	X = 1
	w = w + X
	x = x + X
	goto n
i:
	v = l1 + 1
	K = J
	L = I
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = (L + K&223) * -1640531535
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O != 0 {
		v = v + 1
		K = O
		L = N
		goto q
	}
	n = N
	goto j
k:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = base.I32_rem_u_s(n, ay)
	P = o + az<<3
	Q = P
	R = P + 4
	goto l
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q != 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
t:
	as = 0
u:
	m.StepsLeft = b
	return as
v:
	e = S
	goto c
f:
	Y = V - 1
	if Y != 0 {
		U = p
		V = Y
		goto m
	}
	goto v
o:
	if y != 0 {
		goto p
	}
	e = p
	goto c
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	m.StepsLeft = b
	return at
r:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
		m.StepsLeft = b
		return q
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
z:
	if h != 0 {
		goto A
	}
B:
	if o != 0 {
		goto C
	}
D:
	aJ = *(*int32)(unsafe.Add(a, _consts[118]))
	if aJ != 0 {
		goto E
	}
F:
	aR = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = aT - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	if Z != 0 {
		as = q
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A != 0 {
		goto G
	}
H:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	if aa != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	m.StepsLeft = b
	return q
y:
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	goto B
C:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = base.I32_rem_u_s(aE, aF)
	r = o + aG<<3
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if e == aH {
		goto K
	}
L:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aI - 1
	goto D
K:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	goto L
E:
	aK = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		aN = 13453036
		aO = *(*int32)(unsafe.Add(a, _consts[121]))
		*(*int32)(unsafe.Add(a, _consts[121])) = aO - aL
		aP = 13453072
		aQ = *(*int32)(unsafe.Add(a, _consts[122]))
		*(*int32)(unsafe.Add(a, _consts[122])) = aQ - 1
		goto F
	}
a:
	m.StepsLeft = b
	return 0
G:
	aU = *(*int32)(unsafe.Add(a, _consts[118]))
	if aU != 0 {
		goto M
	}
N:
	a2 = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto H
M:
	aV = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 13453036
	aZ = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aZ - aW
	a0 = 13453072
	a1 = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = a1 - 1
	goto N
I:
	s = aa
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = *(*int32)(unsafe.Add(a, _consts[118]))
	if a4 != 0 {
		goto P
	}
Q:
	bc = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[bc].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ac != 0 {
		s = ac
		goto O
	}
	goto J
P:
	a5 = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	a6 = m.T0[a5].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 13453036
	a9 = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = a9 - a6
	ba = 13453072
	bb = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = bb - 1
	goto Q
s:
	be = *(*int32)(unsafe.Add(a, _consts[118]))
	if be != 0 {
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	ae = m.T0[bs].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ae != 0 {
		c = ae
		goto e
	}
	m.StepsLeft = b
	return l2
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = bu + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if uint32(i) < 5 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(i) <= uint32(af<<1) {
		goto b
	}
	if 1024 < uint32(i*24) {
		goto S
	}
	D = i * 3
T:
	if D == af {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[124]))
	if ag != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	j = Fn15333(m, base.I64_extend_i32_u(D<<3))
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[125]))
	if ah != 0 {
		goto W
	}
X:
	if j == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	bI = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	ai = m.T0[bI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aj = int32(uint32(ai) >> 3)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	ak = ai & -8
	if ak != 0 {
		goto aa
	}
ab:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	if al == am {
		goto b
	}
	k = 0
	d = al
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = base.I32_rem_u_s(bK, aj)
	f = j + bL<<3
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if ao == 0 {
		goto ad
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	if F != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
af:
	ap = d
ag:
	if an != 0 {
		k = ap
		d = an
		goto ac
	}
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aq == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = base.I32_rem_u_s(bM, bN)
	g = aq + bO<<3
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = ar + 1
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	G = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if G != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
aj:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	goto t
R:
	bf = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	ad = m.T0[bf].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(bh) <= 19 {
		goto ak
	}
al:
	au = *(*int64)(unsafe.Add(a, _consts[128]))
	if au <= 0 {
		goto h
	}
	av = int64(*(*uint32)(unsafe.Add(a, _consts[121])))
	aw = base.I64_extend_i32_s(ad)
	if au-aw <= av {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
h:
	bi = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	t = m.T0[bi].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if t == 0 {
		goto an
	}
	bk = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[121]))
	B = bl + bn
	*(*int32)(unsafe.Add(a, _consts[121])) = B
	bo = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(bo) < uint32(B) {
		goto ao
	}
ap:
	bp = 13453072
	bq = *(*int32)(unsafe.Add(a, _consts[122]))
	C = bq + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = C
	br = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(C) <= uint32(br) {
		c = t
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = C
	c = t
	goto e
ak:
	*(*int32)(unsafe.Add(a, _consts[127])) = 20
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[129])) = 1
	ax = *(*int64)(unsafe.Add(a, _consts[132]))
	if base.B2i32(ax == 0)|base.B2i32(av < ax-aw) != 0 {
		goto h
	}
	m.StepsLeft = b
	return l2
an:
	m.StepsLeft = b
	return l2
ao:
	*(*int32)(unsafe.Add(a, _consts[130])) = B
	goto ap
S:
	D = 128
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto X
Y:
	by = *(*int32)(unsafe.Add(a, _consts[118]))
	if by != 0 {
		goto aq
	}
ar:
	bG = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto Z
aq:
	bz = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	bA = m.T0[bz].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = 13453036
	bD = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = bD - bA
	bE = 13453072
	bF = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = bF - 1
	goto ar
aa:
	base.MemoryFill(m, j, int32(0), ak)
	goto ab
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto af
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	ap = k
	goto ag
as:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	goto at
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(G))) = c
	goto aj
w:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	goto x
}
func Fn15678(m *base.Module, l0 int32, l1 int32) int32 {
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
	Q = Fn15623(m, l0)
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
	bm = Fn15410(m, h)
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
	Fn15710(m, d, j, bA, c+108)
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
	aw = Fn15683(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 84069
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8555764
	az = 11
	m.StepsLeft = b - 1
	Fn15322(m, az, 8774127, c+32)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e = az
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 84056
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8555764
	ay = 11
	m.StepsLeft = b - 1
	Fn15322(m, ay, 8774127, c - -64)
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
	x = Fn15510(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 84065
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8555764
	H = 11
	m.StepsLeft = b - 1
	Fn15322(m, H, 8774127, c+48)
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
	aJ = Fn15708(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 84072
	*(*int32)(unsafe.Add(a, uint32(c))) = 8555764
	N = 11
	m.StepsLeft = b - 1
	Fn15322(m, N, 8774127, c)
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
	S = Fn15681(m, l0)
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
	B = Fn15429(m, l, A, l0)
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
	bs = Fn15412(m, h)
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
	bq = Fn15411(m, h)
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
	by = Fn15709(m, d, q, Z)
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
	aj = Fn15420(m, bS)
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
	Fn15710(m, f, bX-1, ai, c+108)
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
	ac = Fn15708(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 84163
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8555764
	ag = 11
	m.StepsLeft = b - 1
	Fn15322(m, ag, 8774127, c+16)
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
	bV = Fn15714(m, d, j, C-ak, ai-base.B2i32(bU == 2)+ak, bR, bN)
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
	am = Fn15713(m, l0)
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
	Fn15378(m, o)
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
	as = Fn15713(m, l0)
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
	Fn15378(m, p)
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
	Fn15624(m, l0)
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
func Fn15682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, e, h, G, H, g, o, I, i, J, p, K, q, r, d, f int32
	var c, L, N, O, P, Q, R, S, s, T, j, t, k, u, U, V int32
	var W, l, v, n, w, X, Y, x, y, z, A, B, C, D, Z, aa int32
	var ab, ac, E int32
	F = m.G0
	e = F - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	o = Fn15757(m, G+g*56)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o == 0 {
		goto d
	}
	E = o
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return E
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = J + g
	if p <= 1 {
		goto f
	}
	q = 1
	r = 56
	d = i + (g|q)*r
	f = int32(uint32(p) >> (uint(q) % 32))
	c = i + g&65534*r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(h)+40))
	m.StepsLeft = b - 1
	s = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, h, e+12, O, P, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if s < 0 {
		goto c
	}
	if s|base.B2i32(uint32(d) <= uint32(c)) != 0 {
		goto h
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = 2
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = 56
	U = base.I32_div_s(c-k, u)
	*(*int32)(unsafe.Add(a, uint32(j+f<<(uint(t)%32)))) = U
	V = *(*int32)(unsafe.Add(a, uint32(j+(f^1)<<(uint(t)%32))))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	x = k + V*u
	y = k
	z = c
	A = j
i:
	B = int32(uint32(f) >> 1)
	if B != 0 {
		d = x
		f = B
		c = z
		goto g
	}
	C = y
	D = A
j:
	Z = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(C+Z*56)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.B2i32(aa == 0)
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+23)))
	E = ac
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = i
	D = K
	goto j
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = 56
	X = base.I32_div_s(d-n, w)
	*(*int32)(unsafe.Add(a, uint32(l+f<<(uint(v)%32)))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l+(f^1)<<(uint(v)%32))))
	x = d
	y = n
	z = n + Y*w
	A = l
	goto i
h:
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if W == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto a
}
func Fn15757(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, bq, br, af, aK, aL, aM, aN, s, H, d, aO, aP, aQ, aR, bs int64
	var ag, aS, t, I, ah, ai, J, K, u, L, aj, ak, N, O, v, w int64
	var bt, aT, bu, bv, aU, bw, aV, k int64
	var bx, e, c, by, aW, l, bz, aX, g, bA, al, aY, i, n, am, aZ int32
	var x, P, Q, bB, bC, bD, an, bE, h, bF, bG, f, bH, y, z, ao int32
	var R, bI, ap, aq, bJ, bK, a0, a1, o, ar, S, a2, bL, a3, a4, bM int32
	var bN, bO, a5, T, a6, a7, as, at, a8, bP, au, a9, av, j, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, aw, U, A, B, ax, p, ba, C, bb, bc int32
	var bY, bZ, b0, b1, ay, az, aA, bd, V, W, X, b2, D, E, aB, q int32
	var be, F, bf, bg, b3, b4, b5, b6, aC, aD, aE, bh, Y, Z, aa, b7 int32
	var bi, b8, r, aF, ab, G, bj, b9, ca, cb, cc, bk, bl, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, aG, aH, cn, bm, aI, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, aJ, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, ac, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, bn int32
	var cV, bo, cW, bp, cX, cY, ad int32
	_, _, _, _, _, _, _, _ = ch, cj, cs, cu, cC, cE, cO, cQ
	ae = 0
	bx = m.G0
	e = bx - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ae
	bq = *(*int64)(unsafe.Add(a, uint32(l0)))
	br = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if br <= bq {
		goto h
	}
i:
	m.StepsLeft = b - 1
	bo = Fn15759(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if bo != 0 {
		ad = bo
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bp
	m.StepsLeft = b - 1
	cX = Fn15760(m, l0, bp, l0+32)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	ad = cX
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return ad
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c != 0 {
		goto j
	}
k:
	bm = 0
l:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aI != 0 {
		goto m
	}
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aJ != 0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ac != 0 {
		goto q
	}
r:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	ad = bm
	goto b
s:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	bn = Fn15758(m, cU, l0, c+32, aV)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if bn != 0 {
		ad = bn
		goto b
	}
	goto i
j:
	by = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aK = base.I64_extend_i32_s(aX)
	m.StepsLeft = b - 1
	g = Fn15333(m, aK)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if g == 0 {
		goto t
	}
	aL = base.I64_rem_s(af, aK)
	aY = 0
	i = aX
	n = by
	aM = af - aL
	am = base.I32_wrap_i64(aL)
u:
	aZ = c + 48
	aN = base.I64_extend_i32_s(i)
	x = am
	P = aY
	Q = am
	s = aM
	H = ae
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	an = bB + bD*56
	bE = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if bE == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(an)+20))
	d = base.I64_extend_i32_s(h)
	aO = d
	aP = d + (s + base.I64_extend_i32_s(x))
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aP + 1
	aR = int64(uint64(aO) >> 7)
	if aR != 0 {
		aO = aR
		aP = aQ
		goto w
	}
	bs = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	if af+bs < aQ {
		goto c
	}
	if uint32(h) <= 127 {
		goto x
	}
	if uint32(h) <= 16383 {
		goto y
	}
	f = e + 22
	if uint64(d) <= 72057594037927935 {
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(d)
	av = base.I32_wrap_i64(d)
	j = 128
	bQ = int32(uint32(av)>>8) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(bQ)
	bR = int32(uint32(av)>>15) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bR)
	bS = int32(uint32(av)>>22) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(bS)
	bT = base.I32_wrap_i64(int64(uint64(d)>>29)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(bT)
	bU = base.I32_wrap_i64(int64(uint64(d)>>36)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bU)
	bV = base.I32_wrap_i64(int64(uint64(d)>>43)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bV)
	bW = base.I32_wrap_i64(int64(uint64(d)>>50)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bW)
	bX = base.I32_wrap_i64(int64(uint64(d)>>57)) | j
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bX)
	aw = 9
A:
	if aw <= 0 {
		V = x
		W = P
		X = Q
		J = s
		K = H
		goto d
	}
	U = aw
e:
	A = x
	B = U
	ax = P
	p = Q
	t = s
	I = H
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != 0 {
		V = A
		W = ax
		X = p
		J = t
		K = I
		goto d
	}
	ba = i - A
	if B < ba {
		goto C
	}
	C = ba
D:
	if C != 0 {
		goto E
	}
F:
	bb = A + C
	if i == bb {
		goto G
	}
	ay = bb
	az = 0
	aA = p
	ah = t
	ai = I
H:
	bd = B - C
	if 0 < bd {
		A = ay
		B = bd
		ax = az
		p = aA
		t = ah
		I = ai
		goto B
	}
	V = ay
	W = az
	X = aA
	J = ah
	K = ai
d:
	if h <= 0 {
		Y = V
		Z = W
		aa = X
		N = J
		O = K
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+32))
	D = V
	E = h
	aB = W
	q = X
	u = J
	L = K
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB != 0 {
		Y = D
		Z = aB
		aa = q
		N = u
		O = L
		goto f
	}
	be = i - D
	if E < be {
		goto J
	}
	F = be
K:
	if F != 0 {
		goto L
	}
M:
	bf = D + F
	if i == bf {
		goto N
	}
	aC = bf
	aD = 0
	aE = q
	aj = u
	ak = L
O:
	bh = E - F
	if 0 < bh {
		D = aC
		E = bh
		aB = aD
		q = aE
		u = aj
		L = ak
		goto I
	}
	Y = aC
	Z = aD
	aa = aE
	N = aj
	O = ak
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	bi = Fn15682(m, b7, e+16)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if bi == 0 {
		x = Y
		P = Z
		Q = aa
		s = N
		H = O
		goto v
	}
	r = Y
	aF = bi
	ab = Z
	G = aa
	v = N
	w = O
P:
	if ab == 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = v + base.I64_extend_i32_s(r)
	bv = *(*int64)(unsafe.Add(a, uint32(l)+80))
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = bv + w
	if g == 0 {
		aG = ab
		goto g
	}
	bl = ab
R:
	cd = *(*int32)(unsafe.Add(a, _consts[118]))
	if cd != 0 {
		goto S
	}
T:
	cl = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[cl].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aG = bl
g:
	aU = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bw
	if aF != 0 {
		goto U
	}
	aH = aG
V:
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aU == aV {
		goto W
	}
X:
	if aH != 0 {
		bm = aH
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cn == 0 {
		goto s
	}
	goto k
a:
	m.StepsLeft = b
	return 0
t:
	al = 0
	aY = 7
	i = al
	n = al
	aM = ae
	am = al
	goto u
Y:
	r = x
	aF = 0
	ab = P
	G = Q
	v = s
	w = H
	goto P
c:
	goto Y
x:
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(h)
	U = 1
	goto e
y:
	bF = h & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(bF)
	bG = int32(uint32(h)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(bG)
	U = 2
	goto e
z:
	bH = m.G0
	y = bH - 16
	ag = d
	z = 1
	ao = y + 3
	R = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = base.I32_wrap_i64(ag) | 128
	*(*uint8)(unsafe.Add(a, uint32(R+(y+6)))) = uint8(bI)
	ap = 1
	aq = R + ap
	aS = int64(uint64(ag) >> 7)
	if aS != 0 {
		ag = aS
		z = z + ap
		ao = ao + ap
		R = aq
		goto Z
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+6)))
	bK = bJ & 127
	*(*uint8)(unsafe.Add(a, uint32(y)+6)) = uint8(bK)
	a0 = z & 3
	a1 = 0
	if 4 <= uint32(z) {
		goto aa
	}
	a6 = R
	a7 = a1
ab:
	as = f + a7
	at = y + 6 + a6
	a8 = a0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bP)
	au = 1
	a9 = a8 - au
	if a9 != 0 {
		as = as + au
		at = at - au
		a8 = a9
		goto ac
	}
ad:
	aw = aq
	goto A
aa:
	o = ao
	ar = a1
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = f + ar
	a2 = 3
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o+a2))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bL)
	a3 = 1
	a4 = 2
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o+a4))))
	*(*uint8)(unsafe.Add(a, uint32(S+a3))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(o+a3))))
	*(*uint8)(unsafe.Add(a, uint32(S+a4))) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(S+a2))) = uint8(bO)
	a5 = 4
	T = ar + a5
	if z&-4 != T {
		o = o - a5
		ar = T
		goto ae
	}
	if a0 == 0 {
		goto ad
	}
	a6 = T ^ -1 + aq
	a7 = T
	goto ab
C:
	C = B
	goto D
E:
	base.MemoryCopy(m, A+g, e+22+(U-B), C)
	goto F
G:
	bc = i - p
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	m.StepsLeft = b - 1
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32, int64) int32)(m, n, p+g, bc, base.I64_extend_i32_s(p)+t)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ay = 0
	az = b0
	aA = 0
	ah = t + aN
	ai = I + base.I64_extend_i32_s(bc)
	goto H
J:
	F = E
	goto K
L:
	base.MemoryCopy(m, D+g, b2+(h-E), F)
	goto M
N:
	bg = i - q
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32, int64) int32)(m, n, q+g, bg, base.I64_extend_i32_s(q)+u)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aC = 0
	aD = b5
	aE = 0
	aj = u + aN
	ak = L + base.I64_extend_i32_s(bg)
	goto O
Q:
	if g == 0 {
		goto af
	}
	if G < r {
		goto ag
	}
	bk = 0
	aT = w
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = v + base.I64_extend_i32_s(r)
	bu = *(*int64)(unsafe.Add(a, uint32(l)+80))
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = bu + aT
	bl = bk
	goto R
af:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = v + base.I64_extend_i32_s(r)
	bt = *(*int64)(unsafe.Add(a, uint32(l)+80))
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = bt + w
	aG = 0
	goto g
ag:
	bj = r - G
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32, int64) int32)(m, n, G+g, bj, v+base.I64_extend_i32_s(G))
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bk = cb
	aT = w + base.I64_extend_i32_u(bj)
	goto ah
S:
	ce = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = 13453036
	ci = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = ci - cf
	cj = 13453072
	ck = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = ck - 1
	goto T
U:
	aH = aF
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	goto X
m:
	co = *(*int32)(unsafe.Add(a, _consts[118]))
	if co != 0 {
		goto ai
	}
aj:
	cw = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[cw].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto n
ai:
	cp = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = 13453036
	ct = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = ct - cq
	cu = 13453072
	cv = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = cv - 1
	goto aj
o:
	cy = *(*int32)(unsafe.Add(a, _consts[118]))
	if cy != 0 {
		goto ak
	}
al:
	cG = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[cG].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto p
ak:
	cz = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = 13453036
	cD = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = cD - cA
	cE = 13453072
	cF = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = cF - 1
	goto al
q:
	cI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	m.StepsLeft = b - 1
	Fn15643(m, cI)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, _consts[118]))
	if cK != 0 {
		goto am
	}
an:
	cS = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[cS].(func(*base.Module, int32))(m, ac)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto r
am:
	cL = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = 13453036
	cP = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = cP - cM
	cQ = 13453072
	cR = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = cR - 1
	goto an
}
func Fn15796(m *base.Module, l0 int32) int32 {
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
	dZ = Fn15352(m, 8802551, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d1)+8)) = dZ
	m.StepsLeft = b - 1
	Fn15787(m, l0)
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
	da = Fn15352(m, 8802551, 0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = da
	m.StepsLeft = b - 1
	Fn15787(m, l0)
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
	c0 = *(*int32)(unsafe.Add(a, _consts[118]))
	if c0 != 0 {
		goto at
	}
au:
	c8 = *(*int32)(unsafe.Add(a, _consts[119]))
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
	c1 = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 == 0 {
		c4 = 13453036
		c5 = *(*int32)(unsafe.Add(a, _consts[121]))
		*(*int32)(unsafe.Add(a, _consts[121])) = c5 - c2
		c6 = 13453072
		c7 = *(*int32)(unsafe.Add(a, _consts[122]))
		*(*int32)(unsafe.Add(a, _consts[122])) = c7 - 1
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
	dP = *(*int32)(unsafe.Add(a, _consts[118]))
	if dP != 0 {
		goto aI
	}
aJ:
	dX = *(*int32)(unsafe.Add(a, _consts[119]))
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
	dQ = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = 13453036
	dU = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = dU - dR
	dV = 13453072
	dW = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = dW - 1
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
	eb = Fn15348(m, u, n, bc)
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
	Fn15797(m, l0)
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
	d6 = Fn15347(m, u, bc)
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
func Fn15800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	cI = Fn15388(m, r, 8802551, -1, aX, -1)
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
	bn = Fn15388(m, d, 8802551, -1, az, -1)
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
	Fn15453(m, l2)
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
	cE = Fn15822(m, c+144, aU, aV)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aW = 0
	m.StepsLeft = b - 1
	Fn15823(m, aV, aW, aW)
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
	cl = Fn15333(m, a4)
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
	Fn15451(m, l2, j, af, 1, 10044)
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
	Fn15451(m, l2, o+l, ch, 1, -1)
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
	g = Fn15347(m, e, base.I64_extend_i32_s(C)+1)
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
	bV = Fn15550(m, g, c+16)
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
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[117]))))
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
	Fn15389(m, d)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
ag:
	m.StepsLeft = b - 1
	Fn15387(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
af:
	m.StepsLeft = b - 1
	Fn15387(m, d, 0)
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
	B = Fn15347(m, e, base.I64_extend_i32_s(i)+1)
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
	bN = Fn15550(m, B, c+144)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn15349(m, e, B)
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
	Fn15387(m, d, a3)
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
	Fn15389(m, t)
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
	b3 = *(*int32)(unsafe.Add(a, _consts[118]))
	if b3 != 0 {
		goto az
	}
aA:
	cb = *(*int32)(unsafe.Add(a, _consts[119]))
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
	Fn15327(m, e, g)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = 13453036
	b8 = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = b8 - b5
	b9 = 13453072
	ca = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = ca - 1
	goto aA
S:
	m.StepsLeft = b - 1
	Fn15389(m, u)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto T
L:
	m.StepsLeft = b - 1
	cj = Fn15347(m, e, a4)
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
	aN = Fn15812(m, aa, D-v, c+16)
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
	Fn15451(m, l2, l, cA+o, 0, -1)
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
func Fn15886(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, b3, d, c, b4, b5, aG, b6, aH, b7, b8, aI, aJ, b9, N, aK int32
	var O, P, ca, cb, cc, aL, cd, aM, ce, cf, cg, Q, ch, aN, ci, v int32
	var i, cj, aO, aP, R, ck, w, x, y, aQ, aR, cl, aS, aT, aU, cm int32
	var S, cn, co, cp, aV, cq, cr, cs, T, z, aW, A, j, ct, U, V int32
	var cu, B, C, D, aX, aY, cv, aZ, a0, a1, cw, cx, a2, h, r, E int32
	var F, W, cy, cz, a3, cA, a4, X, a5, a6, a7, a8, Y, cB, a9, cC int32
	var cD, ba, bb, bc, bd, be, bf, bg, G, cE, cF, Z, aa, ab, bh, cG int32
	var cH, bi, bj, ac, s, bk, bl, bm, k, o, ad, ae, af, bn, bo, bp int32
	var cI, t, bq, br, H, cJ, ag, ah, ai, bs, cK, cL, bt, I, aj, bu int32
	var cM, cN, bv, bw, ak, bx, by, bz, al, bA, cO, cP, bB, bC, bD, bE int32
	var bF, bG, bH, J, cQ, cR, am, an, ao, bI, cS, cT, bJ, bK, ap, bL int32
	var bM, aq, bN, K, ar, as, at, au, av, bO, cU, aw, cV, bP, ax, cW int32
	var bQ, cX, bR, ay, u, cY, cZ, c0, c1, bS, az, aA, aB, c2, bT, l int32
	var c3, bU, c4, aC, c5, aD, aE, aF, bV, c6, c7, bW, bX, bY, p, bZ int32
	var c8, c9, da, db, b0, b1, dc, L, b2, dd, e, f, n, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, g int32
	_, _, _ = c8, dp, dr
	q = 0
	b3 = m.G0
	d = b3 - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	if b4 != 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+77)))
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(b6)
	aH = l0 + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+78)))
	if b8&1 == 0 {
		goto w
	}
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 2 <= N {
		goto y
	}
z:
	if b7&1 == 0 {
		goto A
	}
B:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if cf == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg | 16
o:
	if l1 == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aN == 0 {
		g = d
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	i = Fn15347(m, ci, base.I64_extend_i32_u(v)+1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if i == 0 {
		g = d
		goto b
	}
	if v != 0 {
		goto F
	}
G:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(v+i))) = uint8(aO)
	aP = -1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(R)+uint32(_consts[117]))))
	if aO <= ck {
		h = i
		r = aP
		goto d
	}
	if R == 91 {
		goto H
	}
	w = R
I:
	x = i
	y = 1
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+i))))
	if w == aQ {
		goto K
	}
	aS = aQ
	aT = y
L:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aS)
	aU = 1
	x = x + aU
	y = aT + aU
	goto J
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	if e == 0 {
		g = n
		goto b
	}
	if f == 0 {
		goto p
	}
	de = *(*int32)(unsafe.Add(a, uint32(f)+364))
	if uint32(de) <= uint32(e) {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(df) <= uint32(e) {
		goto M
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+360))
	if uint32(e) < uint32(dh) {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = e
	g = n
	goto b
N:
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8717139, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e = k
	f = c
	n = d
	goto e
f:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bO <= 0 {
		e = K
		f = c
		n = d
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = l0
	cV = l1
	bP = av
	ax = bO
	cW = K
	bQ = c
	cX = ar
	bR = as
	ay = cU
	u = q
	cY = d
	cZ = at
	c0 = au
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(bR != u)&base.B2i32(0 <= bR) != 0 {
		L = ax
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	if bS == 0 {
		L = ax
		goto g
	}
	az = int32(1) << (uint(u) % 32)
	aA = bS
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+43)))
	if c2 == 1 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if bT == 0 {
		goto h
	}
	l = bT
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(cX == l)|(base.B2i32(cV == 0)|base.B2i32(aB == c0)) != 0 {
		goto i
	}
	if cZ != 0 {
		goto R
	}
S:
	if bP == 0 {
		goto c
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l)+52)))
	if bU == 0 {
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aC = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+aC<<2)))
	aD = bP
	aE = c5
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aF == bV {
		goto V
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[116]))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[116]))))
	if c6 != c7 {
		goto W
	}
X:
	bW = 1
	aD = aD + bW
	aE = aE + bW
	goto U
j:
	m.StepsLeft = b - 1
	bn = Fn15493(m, c, k, o)
	a = m.M
	b = m.StepsLeft
	bo = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bo < bp {
		goto Y
	}
Z:
	aq = 0
aa:
	if aq == 0 {
		goto ab
	}
	bN = aq
ac:
	K = k
	ar = bN
	as = ae
	at = af
	au = bn
	av = 0
	goto f
r:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a4 == 0 {
		goto ad
	}
	X = h + 1
	a5 = a4
	a6 = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = (a6 + a5&223) * -1640531535
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a8 != 0 {
		X = X + 1
		a5 = a8
		a6 = a7
		goto ae
	}
	Y = a7
af:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+452))
	if a9 != 0 {
		goto ag
	}
	bb = c + 444
	bc = c + 448
ah:
	bd = 13453428
	be = *(*int32)(unsafe.Add(a, uint32(bb)))
	if be == 0 {
		ac = bd
		goto k
	}
	bf = bc
	bg = be
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if Y != cE {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Z = h
	aa = cF
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ab == bh {
		goto ak
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[116]))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[116]))))
	if cG != cH {
		goto s
	}
al:
	bi = 1
	Z = Z + bi
	aa = aa + bi
	goto aj
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cA + 1
	g = d
	goto b
w:
	aI = 0
	m.StepsLeft = b - 1
	aJ = Fn15492(m, c, aI, aH, aI)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aJ != 0 {
		a3 = aJ
		goto t
	}
	goto x
a:
	m.StepsLeft = b
	return
y:
	aK = 4
	O = N + 1
	P = N<<(uint(aK)%32) - aK
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+P)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+78)))
	if cc&1 == 0 {
		goto an
	}
ao:
	aM = O - 1
	if 2 < uint32(aM) {
		O = aM
		P = P - 16
		goto am
	}
	goto z
an:
	m.StepsLeft = b - 1
	aL = Fn15492(m, c, O-2, aH, 0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aL != 0 {
		a3 = aL
		goto t
	}
	goto ao
A:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ce & -2
	goto B
C:
	Q = 0
	K = Q
	ar = Q
	as = -1
	at = q
	au = q
	av = Q
	goto f
d:
	E = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+h))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[133]))))
	if F == W {
		goto aq
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[116]))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[116]))))
	if cy != cz {
		goto r
	}
ar:
	E = E + 1
	goto ap
as:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cn != 0 {
		goto at
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+200)))
	T = l1
	z = cs
au:
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if aW == 0 {
		g = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.StepsLeft = b - 1
	j = Fn15347(m, c, base.I64_extend_i32_u(A)+1)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if j == 0 {
		g = d
		goto b
	}
	if A != 0 {
		goto av
	}
aw:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(A+j))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cu = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[117]))))
	if cu < U {
		goto ax
	}
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx+z<<4)))
	if a2 != 0 {
		k = j
		o = a2
		ad = U
		ae = z
		af = q
		goto j
	}
	h = j
	r = z
	goto d
D:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ch != 0 {
		goto as
	}
	goto E
F:
	base.MemoryCopy(m, i, aN, v)
	goto G
H:
	w = 93
	goto I
az:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(cm)
	h = i
	r = aP
	goto d
K:
	aR = y + 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(i+aR))))
	if w != cl {
		goto az
	}
	aS = w
	aT = aR
	goto L
at:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(S)+201)))
	if co != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	aV = Fn15900(m, S, l1)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if 0 <= aV {
		T = l2
		z = aV
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8783977, d)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	g = d
	goto b
aA:
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8652349, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	g = d
	goto b
av:
	base.MemoryCopy(m, j, aW, A)
	goto aw
ax:
	if V == 91 {
		goto aB
	}
	B = V
aC:
	C = j
	D = 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D+j))))
	if B == aX {
		goto aE
	}
	aZ = aX
	a0 = D
aF:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aZ)
	a1 = 1
	C = C + a1
	D = a0 + a1
	goto aD
aB:
	B = 93
	goto aC
aG:
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cw)
	goto ay
aE:
	aY = D + 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(j+aY))))
	if B != cv {
		goto aG
	}
	aZ = B
	a0 = aY
	goto aF
aq:
	if F != 0 {
		goto ar
	}
	goto r
ad:
	Y = 0
	goto af
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+440))
	cD = base.I32_rem_u_s(Y, cC)
	ba = a9 + cD<<3
	bb = ba
	bc = ba + 4
	goto ah
k:
	s = base.B2i32(F == W)
	bk = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bk == 0 {
		goto aH
	}
	bl = 0
	bm = 20
	if bk+cB*bm != bm {
		K = h
		ar = bl
		as = r
		at = s
		au = q
		av = h
		goto f
	}
	k = h
	o = bl
	ad = s
	ae = r
	af = s
	goto j
aI:
	ac = bd
	goto k
s:
	bj = bg - 1
	if bj != 0 {
		bf = G
		bg = bj
		goto ai
	}
	goto aI
ak:
	if ab != 0 {
		goto al
	}
	ac = G
	goto k
aH:
	k = h
	o = 0
	ad = s
	ae = r
	af = s
	goto j
Y:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = bo
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = base.B2i32(uint32(t) < 2)
	br = cI + (t^bq)<<4
	H = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if o == 0 {
		goto l
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(br)))
	ag = cJ
	ah = o
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai == bs {
		goto aL
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[116]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[116]))))
	if cK != cL {
		goto aM
	}
aN:
	bt = 1
	ag = ag + bt
	ah = ah + bt
	goto aK
m:
	bM = t + 1
	if bM != bp {
		t = bM
		goto aJ
	}
	goto Z
l:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bv == 0 {
		goto aO
	}
	bw = bv
	ak = k + 1
	bx = 0
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = (bx + bw&223) * -1640531535
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bz != 0 {
		bw = bz
		ak = ak + 1
		bx = by
		goto aP
	}
	al = by
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if bA != 0 {
		goto aR
	}
	bC = H + 28
	bD = H + 32
aS:
	bE = 13453428
	bF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bF == 0 {
		ap = bE
		goto n
	}
	bG = bD
	bH = bF
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(bG)))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if al != cQ {
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	am = cR
	an = k
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ao == bI {
		goto aV
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[116]))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[116]))))
	if cS != cT {
		goto u
	}
aW:
	bJ = 1
	am = am + bJ
	an = an + bJ
	goto aU
aM:
	if bq != t {
		goto m
	}
	I = 0
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[134]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(I+o))))
	if aj == bu {
		goto aY
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[116]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[116]))))
	if cM != cN {
		goto m
	}
aZ:
	I = I + 1
	goto aX
aL:
	if ai != 0 {
		goto aN
	}
	goto l
aY:
	if aj != 0 {
		goto aZ
	}
	goto l
aO:
	al = 0
	goto aQ
aR:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+24))
	cP = base.I32_rem_u_s(al, cO)
	bB = bA + cP<<3
	bC = bB
	bD = bB + 4
	goto aS
n:
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if bL != 0 {
		aq = bL
		goto aa
	}
	goto m
a0:
	ap = bE
	goto n
u:
	bK = bH - 1
	if bK != 0 {
		bG = J
		bH = bK
		goto aT
	}
	goto a0
aV:
	if ao != 0 {
		goto aW
	}
	ap = J
	goto n
ab:
	if base.B2i32(bn == 0)&(ad^1) != 0 {
		goto N
	}
	bN = 0
	goto ac
a1:
	e = cW
	f = bQ
	n = cY
	goto e
g:
	b2 = u + 1
	if b2 < L {
		ax = L
		ay = ay + 16
		u = b2
		goto O
	}
	goto a1
a2:
	dc = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	L = dc
	goto g
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b1 != 0 {
		aA = b1
		goto P
	}
	goto a2
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if b0 != 0 {
		l = b0
		goto Q
	}
	goto h
i:
	bY = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if bY != 0 {
		goto a3
	}
	p = aw
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if bZ&az != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = int32(int64(bZ) | int64(az))
	if u != 1 {
		goto v
	}
	m.StepsLeft = b - 1
	c8 = Fn15401(m, p)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
v:
	da = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = int32(int64(da) | int64(az))
	m.StepsLeft = b - 1
	Fn15928(m, aw, l, -1)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto c
R:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+56)))
	if c3&8 != 0 {
		goto i
	}
	goto S
W:
	bX = aC + 1
	if bX != bU {
		aC = bX
		goto T
	}
	goto c
V:
	if aF != 0 {
		goto X
	}
	goto i
a3:
	p = bY
	goto a4
p:
	dl = *(*int32)(unsafe.Add(a, _consts[118]))
	if dl != 0 {
		goto a5
	}
a6:
	dt = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[dt].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	g = n
	goto b
q:
	dj = *(*int32)(unsafe.Add(a, uint32(f)+536))
	if dj == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn15327(m, f, e)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g = n
	goto b
M:
	dg = *(*int32)(unsafe.Add(a, uint32(f)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+352)) = e
	g = n
	goto b
a5:
	dm = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = 13453036
	dq = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = dq - dn
	dr = 13453072
	ds = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = ds - 1
	goto a6
}
func Fn16151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	j = 13453448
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
	B = 8804588
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	if aq&4 != 0 {
		goto v
	}
	C = 8986334
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 128
	m.StepsLeft = c - 1
	Fn15342(m, b+232, 8502643, b+112)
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
	bF = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(u)+13)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[137]))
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
	ad = 8504150
C:
	m.StepsLeft = c - 1
	Fn15342(m, b+232, ad, b+48)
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
	bC = Fn15350(m, b+232)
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
	B = 8811584
	goto u
v:
	C = 8791126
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
		n = 8778334
		goto e
	}
	if f&16384 != 0 {
		n = 8778367
		goto e
	}
	if f&67108928 != 0 {
		goto J
	}
	E = 8508958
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
	ay = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(H)+3)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(H))) = az
M:
	aA = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	m.StepsLeft = c - 1
	Fn15342(m, b+232, n, b+32)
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
		o = 8831023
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
	N = 8830708
T:
	m.StepsLeft = c - 1
	Fn15342(m, b+232, N, b+16)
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
		r = 8831023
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
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(aT)
	aU = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(R))) = aU
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if uint32(q) < uint32(I) {
		goto Y
	}
	S = 8830708
Z:
	m.StepsLeft = c - 1
	Fn15342(m, b+232, S, b)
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
	n = 8776327
	goto e
H:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(D)+55)))
	if au&3 == 2 {
		goto af
	}
	goto I
J:
	E = 8508949
	goto K
L:
	m.StepsLeft = c - 1
	Fn15337(m, b+232, 8942500, 7)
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
	Fn15337(m, b+232, 8918560, 2)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto Q
R:
	o = 8714004
	goto k
S:
	N = 8901140
	goto T
V:
	r = 8714004
	goto l
W:
	m.StepsLeft = c - 1
	Fn15337(m, b+232, 8942892, 5)
	a = m.M
	c = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto X
Y:
	S = 8901140
	goto Z
aa:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	m.StepsLeft = c - 1
	Fn16191(m, b+232, i, aW, h, h, 8846778)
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
	Fn16191(m, b+232, i, aZ, h, V, 8847154)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn15337(m, b+232, 8918408, 1)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8714004
	Z = b + 232
	m.StepsLeft = c - 1
	Fn15342(m, Z, 8504775, b+96)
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
	Fn15342(m, b+232, 8909391, b - -64)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8714004
	m.StepsLeft = c - 1
	Fn15342(m, Z, 8509062, b+80)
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
	Fn15337(m, b+232, 8941790, 21)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto A
B:
	ad = 8503050
	goto C
D:
	m.StepsLeft = c - 1
	Fn15342(m, b+232, 8803547, 0)
	a = m.M
	c = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto E
h:
	bo = *(*int32)(unsafe.Add(a, _consts[118]))
	if bo != 0 {
		goto aj
	}
ak:
	bw = *(*int32)(unsafe.Add(a, _consts[119]))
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
	Fn15327(m, e, g)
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
	bp = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = c - 1
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 13453036
	bt = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = bt - bq
	bu = 13453072
	bv = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, _consts[122])) = bv - 1
	goto ak
d:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ag = bE
	goto G
}
func Fn16197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aH = Fn15937(m, u, aG, ai)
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
	Fn15941(m, l0, E, 0)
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
	bz = Fn15908(m, c+8, f)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10141
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10113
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
	Fn15943(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn15505(m, u, aj)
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
	d = Fn15347(m, o, base.I64_extend_i32_u(r+53))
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
	ba = Fn17670(m, P)
	a = m.M
	b = m.StepsLeft
	Q = ba + 1
	m.StepsLeft = b - 1
	R = Fn15347(m, o, base.I64_extend_i32_u(Q))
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
	T = Fn15918(m, o, v, ap, ap)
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
	bp = Fn17670(m, W)
	a = m.M
	b = m.StepsLeft
	Y = bp + 1
	m.StepsLeft = b - 1
	Z = Fn15347(m, o, base.I64_extend_i32_u(Y))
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
	Fn15384(m, l0, 8498919, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto A
C:
	m.StepsLeft = b - 1
	aV = Fn17670(m, I)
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
	a1 = Fn15860(m, a0, d)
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
	a5 = Fn15929(m, a4, i, d)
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
	bh = Fn15860(m, bg, T)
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
	bl = Fn15929(m, bk, g, T)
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
	Fn16028(m, l0, ay, s)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bL = Fn15999(m, ay)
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
	bQ = Fn15766(m, j, 98, B, af, ag)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aC = ag + 1
	m.StepsLeft = b - 1
	bT = Fn15765(m, j, 128, bS, aC)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)+92))
	m.StepsLeft = b - 1
	bW = Fn15766(m, j, 129, bV, ag, aC)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10090
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10142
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
	bE = Fn15485(m, e, au)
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
	bH = Fn15485(m, e, aw)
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
	bN = Fn15499(m, j, 88, s, az, az)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto m
Q:
	m.StepsLeft = b - 1
	Fn15505(m, u, f)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn16334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[118]))
	if a7 != 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, _consts[123]))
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
	bo = Fn15347(m, n, aL)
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
	Fn15829(m, h)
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
	aP = Fn15340(m, l1, 1)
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
	aU = Fn15446(m, l1, 1)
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
	Fn15829(m, h)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15829(m, g)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15453(m, l0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto g
l:
	m.StepsLeft = b - 1
	b1 = Fn15333(m, aM)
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
	Fn15829(m, c)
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
	bZ = Fn15388(m, bY, 8802551, -1, aE, -1)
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
	bq = Fn15789(m, l1, c)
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
	bs = Fn15809(m, c, 0)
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
	a5 = Fn15347(m, n, 60)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = a5
	goto D
C:
	a8 = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	at = m.T0[a8].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(ba) <= 59 {
		goto X
	}
Y:
	aH = *(*int64)(unsafe.Add(a, _consts[128]))
	if aH <= 0 {
		goto o
	}
	aI = int64(*(*uint32)(unsafe.Add(a, _consts[121])))
	aJ = base.I64_extend_i32_s(at)
	if aH-aJ <= aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
o:
	bb = *(*int32)(unsafe.Add(a, _consts[123]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[121]))
	Q = be + bg
	*(*int32)(unsafe.Add(a, _consts[121])) = Q
	bh = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(bh) < uint32(Q) {
		goto aa
	}
ab:
	bi = 13453072
	bj = *(*int32)(unsafe.Add(a, _consts[122]))
	R = bj + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = R
	bk = *(*int32)(unsafe.Add(a, _consts[131]))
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
	*(*int32)(unsafe.Add(a, _consts[127])) = 60
	goto Y
Z:
	*(*int32)(unsafe.Add(a, _consts[129])) = 1
	aK = *(*int64)(unsafe.Add(a, _consts[132]))
	if base.B2i32(aK == 0)|base.B2i32(aI < aK-aJ) != 0 {
		goto o
	}
	g = 0
	goto b
aa:
	*(*int32)(unsafe.Add(a, _consts[130])) = Q
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[131])) = R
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
	bw = Fn15340(m, l1, 1)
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
	bG = Fn15803(m, c, ar)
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
	bL = *(*int32)(unsafe.Add(a, _consts[142]))
	if bL != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bM = Fn15332(m)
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
	bC = Fn15446(m, l1, 1)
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
	Fn15829(m, c)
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
	bU = Fn15827(m, l0, c)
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
	if bK == 10043 {
		goto am
	}
	goto ah
t:
	m.StepsLeft = b - 1
	V = Fn15333(m, b9+9)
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
