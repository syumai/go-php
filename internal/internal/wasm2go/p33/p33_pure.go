package p33

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p27"
	"math"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, t, Q, aD, aE, aF, R, aG, aH, aI, aJ, A, S, aK, T, U int64
	var aL, c, V, W, X, l, aM, u, aN, aO, B, C, aP, aQ, Y, n int32
	var aR, h, k, aS, Z, o, aT, aa, ab, D, ac, aU, aV, aW, aX, aY int32
	var i, j, aZ, E, a0, a1, a2, a3, F, a4, a5, e, a6, a7, a8, a9 int32
	var ba, bb, p, ad, ae, bc, bd, be, G, bf, H, bg, q, r, v, bh int32
	var d, af, ag, w, I, ah, ai, bi, bj, bk, aj, bl, bm, bn, ak, bo int32
	var bp, bq, al, am, br, bs, bt, an, ao, J, ap, K, aq, bu, L, bv int32
	var ar, s, as, bw, bx, by, x, N, bz, at, O, bA, bB, f, g, bC int32
	var bD, au, av, bE, aw, ax, bF, y, bG, ay, bH, az, bI, bJ, P, aA int32
	var aB, aC, bK, bL, bM, bN int32
	_, _, _, _ = aI, aR, aT, bG
	z = 0
	aL = m.G0
	c = aL - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = z
	V = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	W = l0
	X = V
	t = z
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(X) <= uint32(W) {
		goto e
	}
	l = c + 48
	aM = m.G0
	u = aM - 16
	m.G0 = u
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(aO) <= uint32(aN) {
		C = 0
		goto f
	}
	m.StepsLeft = b - 1
	B = Fn46(m, l, u+8)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		C = B
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(u)+8))
	aD = int64(uint64(Q) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(aD)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = base.I32_wrap_i64(Q) & 7
	C = B
f:
	m.G0 = u + 16
	if C == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch aP - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	e = c + 48
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch a6 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	case 5:
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = bb
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	ad = p
p:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(ae) < uint32(ad) {
		goto q
	}
r:
	A = t
g:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	W = bd
	X = bc
	t = A
	goto i
s:
	be = *(*int32)(unsafe.Add(a, uint32(c)+64))
	G = c - -64
	bf = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bf < 0 {
		goto t
	}
	H = G
u:
	bg = m.G0
	q = bg - 16
	m.G0 = q
	r = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	v = c + 36
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(r)
	*(*int32)(unsafe.Add(a, _consts[2])) = r
	S = *(*int64)(unsafe.Add(a, _consts[3]))
	if base.B2i32(S == 0)|base.B2i32(t != S) != 0 {
		x = 1
		goto c
	}
	bh = m.G0
	d = bh - 192
	m.G0 = d
	af = -1
	ag = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 1 {
		goto w
	}
	ai = ag
x:
	if ai == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 4
z:
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = ar
	s = *(*int32)(unsafe.Add(a, uint32(d)+188))
	m.G0 = d + 192
	as = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if as|base.B2i32(uint32(s) < 256) == ar {
		goto A
	}
	if as|base.B2i32(s == 4) != 1 {
		x = s
		goto c
	}
	by = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(by)
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	x = s
c:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[6])) = N
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if bz != 0 {
		goto B
	}
	at = x
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = at
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if O != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = O + N + 8
	bA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	Fn10406(m, v, 12726224, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.G0 = q + 16
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	f = c + 24
	m.StepsLeft = b - 1
	g = Fn42(m, c+12, v)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if au < 0 {
		goto F
	}
	av = au
G:
	if av != 0 {
		goto H
	}
I:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if bI < 0 {
		goto J
	}
K:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	T = base.I64_extend_i32_u(aA) | base.I64_extend_i32_u(P)<<32
M:
	U = T
N:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC != 0 {
		goto O
	}
P:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(v)+11)))
	if bK < 0 {
		goto Q
	}
R:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(G)+11)))
	if bM < 0 {
		goto S
	}
T:
	m.G0 = c + 80
	m.StepsLeft = b
	return U
e:
	goto s
k:
	h = c + 36
	k = c + 48
	aS = m.G0
	Z = 16
	o = aS - Z
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	m.StepsLeft = b - 1
	aT = Fn46(m, k, o+8)
	a = m.M
	b = m.StepsLeft
	aF = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + Z
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.I32_wrap_i64(aF)
	if uint32(aa) < uint32(ab+D) {
		goto U
	}
	m.StepsLeft = b - 1
	Fn10406(m, h, ab, D)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + D
V:
	aY = m.G0
	i = aY - 32
	m.G0 = i
	j = c - -64
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if aZ < 0 {
		goto W
	}
X:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a3
	aH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aH
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	m.G0 = i + 32
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+11)))
	if a4 < F {
		goto Y
	}
Z:
	A = t
	goto g
j:
	aQ = m.G0
	Y = 16
	n = aQ - Y
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	m.StepsLeft = b - 1
	aR = Fn46(m, c+48, n+8)
	a = m.M
	b = m.StepsLeft
	aE = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + Y
	A = aE
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	ac = 8762000
	m.StepsLeft = b - 1
	aU = Fn10596(m, ac)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10406(m, h, ac, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV == 0 {
		goto V
	}
a:
	m.StepsLeft = b
	return 0
W:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	R = 0
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+11)))
	if a0 < E {
		goto aa
	}
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a2
	aG = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aG
	goto X
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn10608(m, a1)
	a = m.M
	b = m.StepsLeft
	goto ab
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn10608(m, a5)
	a = m.M
	b = m.StepsLeft
	goto Z
o:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	p = ba + 4
	goto b
n:
	m.StepsLeft = b - 1
	aJ = Fn40(m, e)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	p = a9 + base.I32_wrap_i64(aJ)
	goto b
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	p = a8 + 8
	goto b
l:
	m.StepsLeft = b - 1
	aI = Fn40(m, e)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = a7
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	goto r
t:
	H = be
	goto u
w:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = w
	I = d + 16
	*(*int32)(unsafe.Add(a, _consts[4])) = I
	ah = d + 12
	if 0|base.B2i32(ah == w) == w {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ai = w
	goto x
ac:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ah
	goto ad
y:
	m.StepsLeft = b - 1
	bi = Fn10596(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn3213(m, H, bi)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	if bj != 0 {
		goto ae
	}
af:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if aj == 0 {
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if bl == 12621836 {
		goto ag
	}
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if bo == 2 {
		goto ah
	}
	am = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = am
	m.StepsLeft = b - 1
	Fn501(m, ak, 1)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto d
	}
h:
	m.StepsLeft = b - 1
	Fn1314(m)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs == 0 {
		goto z
	}
d:
	bt = int32(m.ExcTag)
	aK = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bt == 0 {
		goto aj
	}
	m.ExcPending = 1
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 2
	goto af
ag:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = bm | 256
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	goto h
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	if bp == bq {
		goto ak
	}
	al = 4
al:
	am = al
	goto ai
ak:
	al = 2
	goto al
aj:
	an = int32(aK)
	m.G0 = d
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	J = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = d + 12
	K = 0
	aq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if base.B2i32(aq == K)|base.B2i32(ap == K) == K {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if L == 0 {
		goto ao
	}
	af = L
	ag = ao
	goto v
am:
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if bu == ap {
		goto ap
	}
	L = 0
aq:
	goto an
ap:
	L = aq
	goto aq
ao:
	m.StepsLeft = b - 1
	Fn10404(m, J, ao)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bw = 1
	*(*uint8)(unsafe.Add(a, _consts[5])) = uint8(bw)
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	m.StepsLeft = b - 1
	Fn10395(m)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	x = s
	goto c
B:
	at = 3
	goto C
D:
	base.MemoryCopy(m, N+12726232, int32(21114848), O)
	goto E
F:
	av = bD
	goto G
H:
	m.StepsLeft = b - 1
	Fn47(m, f, 1, 2)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	if aw < 0 {
		goto ar
	}
	ax = aw
as:
	m.StepsLeft = b - 1
	Fn48(m, f, base.I64_extend_i32_u(ax))
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+11)))
	bG = base.B2i32(y < 0)
	if y < 0 {
		goto at
	}
	ay = g
au:
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y < 0 {
		goto av
	}
	az = y
aw:
	m.StepsLeft = b - 1
	Fn49(m, f, ay, az)
	a = m.M
	b = m.StepsLeft
	goto I
ar:
	ax = bE
	goto as
at:
	ay = bF
	goto au
av:
	az = bH
	goto aw
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn10608(m, bJ)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	if P == 0 {
		T = 0
		goto M
	}
	m.StepsLeft = b - 1
	Fn10608(m, P)
	a = m.M
	b = m.StepsLeft
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	U = 0
	goto N
O:
	m.StepsLeft = b - 1
	Fn10608(m, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto P
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn10608(m, bL)
	a = m.M
	b = m.StepsLeft
	goto R
S:
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn10608(m, bN)
	a = m.M
	b = m.StepsLeft
	goto T
}
func Fn68(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var h, b, D, j, f, l, n, E, ab, ac, ad, r, F, c, ae, af int32
	var s, G, i, ag, ah, H, ai, t, d, I, aj, u, ak, al, am, an int32
	var ao, ap, J, aq, ar, as, K, L, at, M, v, N, au, w, O, P int32
	var x, g, y, z, Q, R, A, B, e, av, aw, k, ax, ay, S, az int32
	var aA, T, U, aB, aC, V, C, o, W, aD, aE, aF, p, X, aG, aH int32
	var Y, q, Z, aI, aa, aJ int32
	h = 0 - l2
	b = l0
	D = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = b + l2
	f = D
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 16 < uint32(f) {
		goto i
	}
	switch f {
	case 0, 1:
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	w = 0 - l2
	O = b + l2*6
	P = b + l2
	x = b
	g = P
	y = 0
	z = b - l2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(O) <= uint32(g) {
		goto o
	}
	m.StepsLeft = a - 1
	aE = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, g+w, g)
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto d
	}
	p = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		Y = b
		goto q
	}
	X = p - l2
	m.StepsLeft = a - 1
	aG = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, p+z, g)
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if 0 < aG {
		p = X
		goto p
	}
	Y = X + g
q:
	q = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = q + l2
	if uint32(Z) <= uint32(Y) {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, Z, q)
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = q + w
	goto r
i:
	l = b + f*l2
	n = b + int32(uint32(f)>>1)*l2
	if 1024 <= uint32(f) {
		goto s
	}
	m.StepsLeft = a - 1
	Fn67(m, b, n, h+l, l3, l4)
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
t:
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, j, n)
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = h + l
	F = j + l2
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = F
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, j, c)
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 < ae {
		goto w
	}
	G = r + h
	if c == G {
		d = c
		goto c
	}
	i = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ag = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, i, j)
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 < ag {
		goto y
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, c, i)
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = l2 + c
	if i != t {
		r = i
		F = t
		goto u
	}
	d = t
c:
	I = d + h
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, j, I)
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	u = l - d
	if I-b < u {
		goto z
	}
	an = base.I32_div_u_s(u, l2)
	m.StepsLeft = a - 1
	Fn68(m, d, an, l2, l3, l4)
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = base.I32_div_u_s(d-b, l2)
	f = ap - 1
	goto h
s:
	E = int32(uint32(f)>>2) * l2
	m.StepsLeft = a - 1
	Fn66(m, b, b+E, n, E+n, h+l, l3, l4)
	a = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		goto t
	}
a:
	m.StepsLeft = a
	return
w:
	s = l2 + c
	if s != r {
		c = s
		goto v
	}
	d = s
	goto c
y:
	H = i + h
	if H != c {
		i = H
		goto x
	}
	d = c
	goto c
z:
	ak = base.I32_div_u_s(d-b, l2)
	m.StepsLeft = a - 1
	Fn68(m, b, ak-1, l2, l3, l4)
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = base.I32_div_u_s(u, l2)
	b = d
	D = am
	goto g
b:
	m.StepsLeft = a
	return
k:
	aa = b + l2
	m.StepsLeft = a - 1
	Fn67(m, b, aa, aa+l2, l3, l4)
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	M = b + l2
	v = l2 << 1
	N = b + v
	m.StepsLeft = a - 1
	Fn66(m, b, M, N, v+M, N+v, l3, l4)
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
l:
	K = b + l2
	L = l2 << 1
	m.StepsLeft = a - 1
	Fn65(m, b, K, b+L, K+L, l3, l4)
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
j:
	J = b + l2
	m.StepsLeft = a - 1
	aq = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b, J)
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, b, J)
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
o:
	Q = 0
	R = l2 << 2
	A = Q
	B = b + l2*5
	e = O
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b+l2*f) <= uint32(e) {
		goto b
	}
	m.StepsLeft = a - 1
	av = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e+w, e)
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		goto e
	}
	k = A
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ax = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, k+(b+l2*3), e)
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto C
	}
	if k == l2*-3 {
		C = b
		goto f
	}
	U = k - l2<<1
	if Q-R != U {
		k = U
		goto B
	}
	m.StepsLeft = a - 1
	aB = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, e, b)
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 < aB {
		goto D
	}
	V = b
E:
	C = V
f:
	o = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = o + e
	if uint32(W) <= uint32(C) {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[l4].(func(*base.Module, int32, int32))(m, W, o+B)
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	o = o - l2
	goto F
e:
	A = A + l2
	B = l2 + B
	e = l2 + e
	goto A
C:
	S = k + (b + R)
	m.StepsLeft = a - 1
	az = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, S, e)
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= 0 {
		goto G
	}
	T = 0
H:
	C = T + S
	goto f
G:
	T = l2
	goto H
D:
	V = P
	goto E
d:
	x = x + l2
	g = l2 + g
	y = y - l2
	z = l2 + z
	goto n
}
func Fn171(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, L, b, r, s, N, t, O, u, v, j, P, Q, w, e, g int32
	var R, S, x, y, k, z, T, U, V, n, A, W, X, Y, d, Z int32
	var aa, h, ab, ac, ad, ae, af, ag, ah, ai, B, aj, C, ak, al, am int32
	var an, ao, ap, aq, f, ar, as, at, au, av, l, aw, D, ax, ay, E int32
	var i, F, az, aA, o, p, G, aB, aC, aD, H, I, J, K, aE int32
	var aF, aG int64
	_, _ = W, ak
	q = 0
	L = m.G0
	b = L - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == q {
		goto i
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 8 {
		goto j
	}
	u = r - 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	if u != 0 {
		goto k
	}
	v = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if P&8 != 0 {
		goto m
	}
	w = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(j)+16))
	m.StepsLeft = c - 1
	R = Fn172(m, e, j, g)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = 48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	k = e + y
	z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 96
	if z&16777216 != 0 {
		goto o
	}
	m.StepsLeft = c - 1
	d = Fn4965(m)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.MemoryFill(m, d+8, int32(0), int32(40))
	*(*int64)(unsafe.Add(a, uint32(d))) = 73014444033
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa & 805306368
	h = d + 48
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	if ab != 1 {
		goto p
	}
	base.MemoryCopy(m, h, k, int32(92))
q:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = g
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ac == 1 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ae == 1 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if g == af {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ah | 67108864
	ai = *(*int32)(unsafe.Add(a, uint32(d)+104))
	m.StepsLeft = c - 1
	B = Fn4978(m, ai)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if C == 0 {
		goto d
	}
	base.MemoryFill(m, B, int32(0), C)
d:
	m.StepsLeft = c - 1
	ak = Fn3203(m, b+48, b+28)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if am == 1 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+7)))
	if ao&4 == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+84))
	m.StepsLeft = c - 1
	Fn4930(m, ap)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar != 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(d&-2097152)))
	if f == au {
		goto w
	}
	m.StepsLeft = c - 1
	Fn4927(m, 8580814)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	m.StepsLeft = c
	return
f:
	m.StepsLeft = c - 1
	Fn672(m, H, I, 0, K, J)
	a = m.M
	c = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
i:
	s = 1
	m.StepsLeft = c - 1
	Fn671(m, s, -1)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		t = 0
		H = s
		I = t
		J = t
		K = q
		goto f
	}
a:
	m.StepsLeft = c
	return
j:
	H = 9
	I = 1
	J = l0 + 48
	K = 18
	goto f
k:
	v = l0 - -64
	goto l
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = Q
	goto n
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if E == 0 {
		goto b
	}
	if E != 10 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F == 1 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F - 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	G = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	aB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	if G&65280 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
c:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	aG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aG
	goto b
o:
	T = *(*int32)(unsafe.Add(a, uint32(e)+208))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = c - 1
	Fn173(m, b+8, k, g, T, j, int32(uint32(z&8388608)>>23), U&805306368)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = 48
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + A
	m.StepsLeft = c - 1
	W = Fn3203(m, b+A, b+28)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y - 1
	goto g
p:
	base.MemoryCopy(m, h, k, int32(156))
	goto q
r:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ad
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	if ag&4 == 0 {
		goto d
	}
	goto u
h:
	goto g
v:
	as = *(*int32)(unsafe.Add(a, uint32(f)+212))
	m.StepsLeft = c - 1
	m.T0[as].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
y:
	m.StepsLeft = c - 1
	Fn4927(m, 8691954)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av - 224
	l = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if d == l {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = 16711935
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = aw ^ (d + 220 ^ (base.I32_rotr(l, int32(24))&D | base.I32_rotr(l&D, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d
	goto h
x:
	aF = *(*int64)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	m.StepsLeft = c - 1
	Fn4974(m, i)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cz, c, g, V, bq, br, bs, cA, e, j, f, W, bt, X, Y, Z int32
	var z, bu, aa, ab, bv, ac, ad, bw, bx, ae, by, af, ag, ah, A, bz int32
	var ai, aj, bA, ak, al, bB, bC, am, bD, an, ao, ap, B, bE, aq, ar int32
	var bF, as, at, bG, bH, au, bI, av, aw, ax, C, bJ, ay, az, bK, aA int32
	var aB, bL, bM, bN, aC, D, cB, E, aD, bO, bP, cC, cD, aE, aF, bQ int32
	var bR, aG, bS, aH, aI, aJ, F, bT, aK, aL, bU, aM, aN, bV, bW, aO int32
	var bX, aP, aQ, aR, G, bY, aS, aT, bZ, aU, aV, b0, b1, cE, aW, k int32
	var r, b2, b3, cF, l, n, aX, b4, aY, aZ, a0, H, b5, a1, a2, b6 int32
	var b7, cG, cH, a3, a4, b8, b9, o, cI, ca, I, a5, J, cJ, cb, K int32
	var a6, L, cK, a7, N, a8, O, cL, cc, cd, h, i, s, cM, P, a9 int32
	var cN, ce, cf, cg, ch, ba, ci, bb, p, q, Q, cj, cO, ck, cl, bc int32
	var t, bd, cm, be, bf, bg, R, cn, bh, bi, u, v, co, cp, cq, w int32
	var x, S, y, cr, cs, bj, T, bk, bl, U, ct, cP, cQ, bm, bn, cu int32
	var cv, cw, cR, cS, bo, bp, cx, cy, d int32
	_, _, _, _ = cC, cG, cP, cR
	cz = m.G0
	c = cz - 192
	m.G0 = c
	m.StepsLeft = a - 1
	g = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(b, _consts[12])))
	if l0 != 0 {
		goto v
	}
w:
	if V&1 != 0 {
		goto x
	}
	br = V
y:
	bs = 1
	cA = br | bs
	*(*uint8)(unsafe.Add(b, _consts[12])) = uint8(cA)
	e = *(*int32)(unsafe.Add(b, _consts[13]))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	f = *(*int32)(unsafe.Add(b, _consts[14]))
	if j|base.B2i32(f != bs) != 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bt = int32(*(*uint8)(unsafe.Add(b, _consts[15])))
	if base.B2i32(W == 0)|base.B2i32(W != bt) != 0 {
		aa = W
		ab = bt
		goto g
	}
	X = l1 + 1
	Y = 8714861
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if z == 0 {
		aa = z
		ab = Z
		goto g
	}
	bu = 1
	if z == Z {
		X = X + bu
		Y = Y + bu
		goto z
	}
	aa = z
	ab = Z
g:
	if aa-ab != 0 {
		goto f
	}
	bv = 11
	if l0 == 0 {
		d = bv
		goto a
	}
	ac = l0
	ad = 8555758
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	*(*uint8)(unsafe.Add(b, uint32(ac))) = uint8(bw)
	bx = 1
	if bw != 0 {
		ac = ac + bx
		ad = ad + bx
		goto A
	}
	d = bv
a:
	m.G0 = c + 192
	m.StepsLeft = a
	return d
h:
	if f != 1 {
		goto i
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	b4 = int32(*(*uint8)(unsafe.Add(b, _consts[16])))
	if base.B2i32(aX == 0)|base.B2i32(aX != b4) != 0 {
		a1 = aX
		a2 = b4
		goto j
	}
	aY = l1 + 1
	aZ = 8714472
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if H == 0 {
		a1 = H
		a2 = a0
		goto j
	}
	b5 = 1
	if H == a0 {
		aY = aY + b5
		aZ = aZ + b5
		goto B
	}
	a1 = H
	a2 = a0
j:
	if a1-a2 != 0 {
		goto i
	}
	b6 = 14
	if l0 == 0 {
		d = b6
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	b7 = c - -64
	m.StepsLeft = a - 1
	cG = Fn10564(m, b7, 120, 8615430, c)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto c
	}
	a3 = l0
	a4 = b7
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	*(*uint8)(unsafe.Add(b, uint32(a3))) = uint8(b8)
	b9 = 1
	if b8 != 0 {
		a3 = a3 + b9
		a4 = a4 + b9
		goto C
	}
	d = b6
	goto a
x:
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bS = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	if base.B2i32(aG == 0)|base.B2i32(aG != bS) != 0 {
		aK = aG
		aL = bS
		goto k
	}
	aH = l1 + 1
	aI = 8717647
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if F == 0 {
		aK = F
		aL = aJ
		goto k
	}
	bT = 1
	if F == aJ {
		aH = aH + bT
		aI = aI + bT
		goto D
	}
	aK = F
	aL = aJ
k:
	if aK-aL == 0 {
		goto E
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bX = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if base.B2i32(aO == 0)|base.B2i32(aO != bX) != 0 {
		aS = aO
		aT = bX
		goto l
	}
	aP = l1 + 1
	aQ = 8714571
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if G == 0 {
		aS = G
		aT = aR
		goto l
	}
	bY = 1
	if G == aR {
		aP = aP + bY
		aQ = aQ + bY
		goto F
	}
	aS = G
	aT = aR
l:
	if aS-aT == 0 {
		goto G
	}
	if uint32(g) < 2 {
		aW = l1
		k = g
		goto m
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if cE != 34 {
		aW = l1
		k = g
		goto m
	}
	aW = l1 + 1
	k = g - 2
m:
	if l0 == 0 {
		d = k
		goto a
	}
	r = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != r {
		goto I
	}
	cF = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+k))) = uint8(cF)
	d = k
	goto a
v:
	bq = 2
	if uint32(V) < uint32(bq) {
		br = bq
		goto y
	}
	goto w
f:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	by = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	if base.B2i32(ae == 0)|base.B2i32(ae != by) != 0 {
		ai = ae
		aj = by
		goto n
	}
	af = l1 + 1
	ag = 8717647
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if A == 0 {
		ai = A
		aj = ah
		goto n
	}
	bz = 1
	if A == ah {
		af = af + bz
		ag = ag + bz
		goto J
	}
	ai = A
	aj = ah
n:
	if ai-aj == 0 {
		goto K
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bD = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	if base.B2i32(am == 0)|base.B2i32(am != bD) != 0 {
		aq = am
		ar = bD
		goto o
	}
	an = l1 + 1
	ao = 8714571
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if B == 0 {
		aq = B
		ar = ap
		goto o
	}
	bE = 1
	if B == ap {
		an = an + bE
		ao = ao + bE
		goto L
	}
	aq = B
	ar = ap
o:
	if aq-ar == 0 {
		goto M
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	bI = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	if base.B2i32(au == 0)|base.B2i32(au != bI) != 0 {
		ay = au
		az = bI
		goto p
	}
	av = l1 + 1
	aw = 8707757
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	if C == 0 {
		ay = C
		az = ax
		goto p
	}
	bJ = 1
	if C == ax {
		av = av + bJ
		aw = aw + bJ
		goto N
	}
	ay = C
	az = ax
p:
	if ay-az == 0 {
		goto O
	}
	if uint32(g) < 2 {
		goto P
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bN != 34 {
		goto Q
	}
	aC = g - 2
	D = l1 + 1
R:
	if aC == 0 {
		goto S
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	E = aC
	aD = D
	bO = cB
T:
	if bO&255 != 39 {
		l = E
		n = aD
		goto h
	}
	if l0 != 0 {
		goto U
	}
V:
	d = E + 6
	goto a
K:
	bA = 9
	if l0 == 0 {
		d = bA
		goto a
	}
	ak = l0
	al = 8715147
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(bB)
	bC = 1
	if bB != 0 {
		ak = ak + bC
		al = al + bC
		goto W
	}
	d = bA
	goto a
M:
	bF = 9
	if l0 == 0 {
		d = bF
		goto a
	}
	as = l0
	at = 8718074
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	*(*uint8)(unsafe.Add(b, uint32(as))) = uint8(bG)
	bH = 1
	if bG != 0 {
		as = as + bH
		at = at + bH
		goto X
	}
	d = bF
	goto a
O:
	bK = 17
	if l0 == 0 {
		d = bK
		goto a
	}
	aA = l0
	aB = 8513685
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	*(*uint8)(unsafe.Add(b, uint32(aA))) = uint8(bL)
	bM = 1
	if bL != 0 {
		aA = aA + bM
		aB = aB + bM
		goto Y
	}
	d = bK
	goto a
P:
	aC = g
	D = l1
	goto R
Q:
	E = g
	aD = l1
	bO = bN
	goto T
S:
	l = 0
	n = D
	goto h
U:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = aD + 1
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = E - 2
	bP = c - -64
	m.StepsLeft = a - 1
	cC = Fn10564(m, bP, 120, 8708501, c+48)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto c
	}
	aE = l0
	aF = bP
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(aF))))
	*(*uint8)(unsafe.Add(b, uint32(aE))) = uint8(bQ)
	bR = 1
	if bQ != 0 {
		aE = aE + bR
		aF = aF + bR
		goto Z
	}
	goto V
c:
	m.StepsLeft = a
	return 0
E:
	bU = 3
	if l0 == 0 {
		d = bU
		goto a
	}
	aM = l0
	aN = 8715153
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	*(*uint8)(unsafe.Add(b, uint32(aM))) = uint8(bV)
	bW = 1
	if bV != 0 {
		aM = aM + bW
		aN = aN + bW
		goto aa
	}
	d = bU
	goto a
G:
	bZ = 9
	if l0 == 0 {
		d = bZ
		goto a
	}
	aU = l0
	aV = 8718074
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	*(*uint8)(unsafe.Add(b, uint32(aU))) = uint8(b0)
	b1 = 1
	if b0 != 0 {
		aU = aU + b1
		aV = aV + b1
		goto ab
	}
	d = bZ
	goto a
I:
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(aW+r))))
	if b2 == 39 {
		goto ac
	}
	b3 = b2
ad:
	*(*uint8)(unsafe.Add(b, uint32(l0+r))) = uint8(b3)
	r = r + 1
	goto H
ac:
	b3 = 34
	goto ad
i:
	o = 0
	if base.B2i32(e&3 == o)|base.B2i32(f == o) == o {
		goto ae
	}
	h = e
	i = f
	s = base.B2i32(f != o)
d:
	if s == 0 {
		goto q
	}
	cM = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(10 == cM)|base.B2i32(uint32(i) < 4) == 0 {
		goto af
	}
	ci = h
	bb = i
ag:
	if bb == 0 {
		goto q
	}
	p = ci
	q = bb
b:
	Q = p
	cj = q
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if 10 == cO {
		goto ai
	}
	ck = 1
	cl = cj - ck
	if cl != 0 {
		Q = Q + ck
		cj = cl
		goto ah
	}
q:
	bc = 0
aj:
	if bc != 0 {
		goto ak
	}
	t = f
al:
	if t == 0 {
		T = l
		bk = n
		bl = e
		U = o
		goto r
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	cm = int32(*(*uint8)(unsafe.Add(b, _consts[20])))
	if base.B2i32(bd == 0)|base.B2i32(bd != cm) != 0 {
		bh = bd
		bi = cm
		goto s
	}
	be = l1 + 1
	bf = 8714719
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(be))))
	if R == 0 {
		bh = R
		bi = bg
		goto s
	}
	cn = 1
	if R == bg {
		be = be + cn
		bf = bf + cn
		goto am
	}
	bh = R
	bi = bg
s:
	if bh-bi == 0 {
		goto an
	}
	if j == 39 {
		u = l
		v = n
		goto e
	}
	if j != 34 {
		w = l
		x = t
		S = n
		y = e
		goto t
	}
	u = l
	v = n
e:
	co = 1
	cp = e + co
	cq = t - co
	if cq == 0 {
		T = u
		bk = v
		bl = cp
		U = o
		goto r
	}
	w = u
	x = cq
	S = v
	y = cp
t:
	cr = 1
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(x+y-cr))))
	if base.B2i32(cs != 39)&base.B2i32(cs != 34) != 0 {
		goto ao
	}
	bj = x - cr
ap:
	if 34 <= uint32(bj) {
		goto aq
	}
	T = w
	bk = S
	bl = y
	U = bj
r:
	if l0 != 0 {
		goto ar
	}
as:
	d = T + U + 3
	goto a
aq:
	if l0 != 0 {
		goto at
	}
u:
	d = w + 36
	goto a
ae:
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if cI == 10 {
		goto au
	}
	ca = 1
	I = f - ca
	a5 = 0
	J = e + ca
	if base.B2i32(J&3 == a5)|base.B2i32(I == a5) != 0 {
		h = J
		i = I
		s = base.B2i32(I != a5)
		goto d
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if cJ == 10 {
		p = J
		q = I
		goto b
	}
	cb = 2
	K = f - cb
	a6 = 0
	L = e + cb
	if base.B2i32(L&3 == a6)|base.B2i32(K == a6) != 0 {
		h = L
		i = K
		s = base.B2i32(K != a6)
		goto d
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if cK == 10 {
		p = L
		q = K
		goto b
	}
	a7 = 3
	N = f - a7
	a8 = 0
	O = e + a7
	if base.B2i32(O&a7 == a8)|base.B2i32(N == a8) != 0 {
		h = O
		i = N
		s = base.B2i32(N != a8)
		goto d
	}
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if cL == 10 {
		p = O
		q = N
		goto b
	}
	cc = 4
	cd = f - cc
	h = e + cc
	i = cd
	s = base.B2i32(cd != 0)
	goto d
au:
	p = e
	q = f
	goto b
af:
	P = h
	a9 = i
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cN = *(*int32)(unsafe.Add(b, uint32(P)))
	ce = cN ^ 168430090
	cf = -2139062144
	if (16843008-ce|ce)&cf != cf {
		p = P
		q = a9
		goto b
	}
	cg = 4
	ch = P + cg
	ba = a9 - cg
	if 3 < uint32(ba) {
		P = ch
		a9 = ba
		goto av
	}
	ci = ch
	bb = ba
	goto ag
ai:
	bc = Q
	goto aj
ak:
	t = bc - e
	goto al
an:
	if j == 34 {
		goto aw
	}
	if j != 39 {
		w = l
		x = t
		S = n
		y = e
		goto t
	}
	u = 20
	v = 8525841
	goto e
aw:
	u = 20
	v = 8525862
	goto e
ao:
	bj = x
	goto ap
ar:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = bl
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = U
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bk
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = T
	ct = c - -64
	m.StepsLeft = a - 1
	cP = Fn10564(m, ct, 120, 8708489, c+16)
	b = m.M
	a = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	bm = l0
	bn = ct
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	*(*uint8)(unsafe.Add(b, uint32(bm))) = uint8(cu)
	cv = 1
	if cu != 0 {
		bm = bm + cv
		bn = bn + cv
		goto ax
	}
	goto as
at:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = 30
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = S
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = w
	cw = c - -64
	m.StepsLeft = a - 1
	cR = Fn10564(m, cw, 120, 8716693, c+32)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto c
	}
	bo = l0
	bp = cw
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(bp))))
	*(*uint8)(unsafe.Add(b, uint32(bo))) = uint8(cx)
	cy = 1
	if cx != 0 {
		bo = bo + cy
		bp = bp + cy
		goto ay
	}
	goto u
	goto u
}
func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aQ, dq, f, aR, aS, bK, bL, bM, aT, bN, bO, J, K, dr, ds, c int32
	var g, U, dt, bP, V, aU, W, du, bQ, X, aV, Y, dv, aW, Z, aX int32
	var aa, dw, bR, bS, n, o, L, dx, ab, aY, dy, bT, bU, bV, bW, aZ int32
	var bX, a0, x, y, ac, bY, dz, bZ, b0, N, dA, d, ad, dB, b1, ae int32
	var a1, af, dC, b2, ag, a2, ah, dD, a3, ai, a4, aj, dE, b3, b4, p int32
	var q, O, dF, ak, a5, dG, b5, b6, b7, b8, a6, b9, a7, z, A, al int32
	var ca, dH, cb, cc, l, am, dI, cd, an, a8, ao, dJ, ce, ap, a9, aq int32
	var dK, ba, ar, bb, as, dL, cf, cg, r, s, P, dM, at, bc, dN, ch int32
	var ci, cj, ck, bd, cl, be, B, C, au, cm, dO, cn, co, av, cp, dP int32
	var dQ, dR, dS, cq, cr, dT, cs, bf, bg, ct, cu, cv, bh, cw, cx, dU int32
	var cy, dV, dW, dX, bi, bj, cz, bk, bl, i, cA, cB, h, e, aw, dY int32
	var ax, bm, ay, dZ, az, bn, aA, d0, cC, aB, bo, aC, d1, cD, t, u int32
	var Q, d2, aD, bp, d3, cE, cF, cG, cH, bq, cI, br, D, E, aE, cJ int32
	var d4, cK, cL, F, R, d5, aF, bs, aG, d6, aH, bt, aI, d7, cM, aJ int32
	var bu, aK, d8, cN, v, w, S, d9, aL, bv, ea, cO, cP, cQ, cR, bw int32
	var cS, bx, G, H, aM, cT, eb, cU, cV, I, cW, by, bz, cX, cY, cZ int32
	var bA, c0, c1, ec, c2, ed, aN, bB, bC, bD, c3, c4, c5, bE, c6, c7 int32
	var c8, ee, c9, ef, da, eg, db, dc, bF, dd, eh, de, bG, df, aO, ei int32
	var ej, dg, ek, el, bH, em, en, bI, T, dh, k, eo, ep, eq, di, er int32
	var es, dj, dk, dl, aP, et, bJ, eu, ev, dm, ew, dn, ex, ey, j, do int32
	var dp int32
	var ez int64
	_, _ = ep, er
	aQ = 0
	dq = m.G0
	f = dq - 32
	m.G0 = f
	aR = l1
	aS = 8665106
	bK = 5
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(aR))))
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	if bL == bM {
		goto u
	}
	bO = bL - bM
v:
	if bO != 0 {
		j = aQ
		goto b
	}
	J = l1 + 5
	m.StepsLeft = a - 1
	K = Fn10596(m, J)
	b = m.M
	a = m.StepsLeft
	if uint32(K) < 2 {
		c = J
		g = K
		goto m
	}
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if dr != 47 {
		c = J
		g = K
		goto m
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+6)))
	if ds != 47 {
		c = J
		g = K
		goto m
	}
	c = l1 + 7
	g = K - 2
m:
	U = 0
	if base.B2i32(c&3 == U)|base.B2i32(g == U) == U {
		goto w
	}
	n = c
	o = g
	L = base.B2i32(g != U)
h:
	if L == 0 {
		goto o
	}
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if base.B2i32(44 == dx)|base.B2i32(uint32(o) < 4) == 0 {
		goto x
	}
	bX = n
	a0 = o
y:
	if a0 == 0 {
		goto o
	}
	x = bX
	y = a0
c:
	ac = x
	bY = y
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dz = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if 44 == dz {
		goto A
	}
	bZ = 1
	b0 = bY - bZ
	if b0 != 0 {
		ac = ac + bZ
		bY = b0
		goto z
	}
o:
	N = 0
B:
	if N == 0 {
		goto C
	}
	if c != N {
		goto D
	}
	m.StepsLeft = a - 1
	dW = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = dW
	db = g
E:
	dc = db
	bF = 0
F:
	dd = f + 8
	m.StepsLeft = a - 1
	Fn723(m, dd, 8669704, 6, bF)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	de = 1
	bG = dc - de
	df = N + de
	if bF != 0 {
		goto G
	}
	m.StepsLeft = a - 1
	bH = Fn4988(m, df, bG)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	en = Fn845(m, bH, bH, bG)
	b = m.M
	a = m.StepsLeft
	bI = bH
	T = 0
	dh = en
H:
	m.StepsLeft = a - 1
	k = Fn931(m, 0, -1)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if k != 0 {
		goto I
	}
J:
	if T != 0 {
		goto K
	}
	m.StepsLeft = a - 1
	Fn4930(m, bI)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	j = k
b:
	m.G0 = f + 32
	m.StepsLeft = a
	return j
u:
	aT = 1
	bN = bK - aT
	if bN != 0 {
		aR = aR + aT
		aS = aS + aT
		bK = bN
		goto t
	}
	bO = aQ
	goto v
w:
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dt == 44 {
		goto L
	}
	bP = 1
	V = g - bP
	aU = 0
	W = c + bP
	if base.B2i32(W&3 == aU)|base.B2i32(V == aU) != 0 {
		n = W
		o = V
		L = base.B2i32(V != aU)
		goto h
	}
	du = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if du == 44 {
		x = W
		y = V
		goto c
	}
	bQ = 2
	X = g - bQ
	aV = 0
	Y = c + bQ
	if base.B2i32(Y&3 == aV)|base.B2i32(X == aV) != 0 {
		n = Y
		o = X
		L = base.B2i32(X != aV)
		goto h
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if dv == 44 {
		x = Y
		y = X
		goto c
	}
	aW = 3
	Z = g - aW
	aX = 0
	aa = c + aW
	if base.B2i32(aa&aW == aX)|base.B2i32(Z == aX) != 0 {
		n = aa
		o = Z
		L = base.B2i32(Z != aX)
		goto h
	}
	dw = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if dw == 44 {
		x = aa
		y = Z
		goto c
	}
	bR = 4
	bS = g - bR
	n = c + bR
	o = bS
	L = base.B2i32(bS != 0)
	goto h
L:
	x = c
	y = g
	goto c
x:
	ab = n
	aY = o
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dy = *(*int32)(unsafe.Add(b, uint32(ab)))
	bT = dy ^ 741092396
	bU = -2139062144
	if (16843008-bT|bT)&bU != bU {
		x = ab
		y = aY
		goto c
	}
	bV = 4
	bW = ab + bV
	aZ = aY - bV
	if 3 < uint32(aZ) {
		ab = bW
		aY = aZ
		goto M
	}
	bX = bW
	a0 = aZ
	goto y
A:
	N = ac
	goto B
C:
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 61, 8635109, 0)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA == 0 {
		j = aQ
		goto b
	}
a:
	m.StepsLeft = a
	return 0
n:
	cz = g - d
	bk = bi
	bl = l
	i = bj
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cA = 0
	if base.B2i32(bl == cA)|base.B2i32(bl != i) == cA {
		goto O
	}
	if bk == 0 {
		db = cz
		goto E
	}
	m.StepsLeft = a - 1
	Fn4647(m, f+8)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	da = 0
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 61, 8635134, da)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	j = da
	goto b
D:
	d = N - c
	ad = 0
	if base.B2i32(c&3 == ad)|base.B2i32(d == ad) == ad {
		goto P
	}
	p = c
	q = d
	O = base.B2i32(d != ad)
i:
	if O == 0 {
		goto p
	}
	dF = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(59 == dF)|base.B2i32(uint32(q) < 4) == 0 {
		goto Q
	}
	b9 = p
	a7 = q
R:
	if a7 == 0 {
		goto p
	}
	z = b9
	A = a7
d:
	al = z
	ca = A
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if 59 == dH {
		goto T
	}
	cb = 1
	cc = ca - cb
	if cc != 0 {
		al = al + cb
		ca = cc
		goto S
	}
p:
	l = 0
U:
	am = 0
	if base.B2i32(c&3 == am)|base.B2i32(d == am) == am {
		goto V
	}
	r = c
	s = d
	P = base.B2i32(d != am)
j:
	if P == 0 {
		goto q
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(47 == dM)|base.B2i32(uint32(s) < 4) == 0 {
		goto W
	}
	cl = r
	be = s
X:
	if be == 0 {
		goto q
	}
	B = cl
	C = be
e:
	au = B
	cm = C
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dO = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if 47 == dO {
		goto Z
	}
	cn = 1
	co = cm - cn
	if co != 0 {
		au = au + cn
		cm = co
		goto Y
	}
q:
	av = 0
aa:
	if l|av == 0 {
		goto ab
	}
	m.StepsLeft = a - 1
	dQ = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 775
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = dQ
	if l == 0 {
		goto ac
	}
	cq = 0
	if base.B2i32(av == cq)|base.B2i32(uint32(l) <= uint32(av)) == cq {
		goto ad
	}
	if base.B2i32(d != 7)|base.B2i32(l != c) == 0 {
		goto ae
	}
af:
	m.StepsLeft = a - 1
	Fn4647(m, f+8)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cy = 0
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 61, 8548485, cy)
	b = m.M
	a = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	j = cy
	goto b
P:
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dB == 59 {
		goto ag
	}
	b1 = 1
	ae = d - b1
	a1 = 0
	af = c + b1
	if base.B2i32(af&3 == a1)|base.B2i32(ae == a1) != 0 {
		p = af
		q = ae
		O = base.B2i32(ae != a1)
		goto i
	}
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if dC == 59 {
		z = af
		A = ae
		goto d
	}
	b2 = 2
	ag = d - b2
	a2 = 0
	ah = c + b2
	if base.B2i32(ah&3 == a2)|base.B2i32(ag == a2) != 0 {
		p = ah
		q = ag
		O = base.B2i32(ag != a2)
		goto i
	}
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if dD == 59 {
		z = ah
		A = ag
		goto d
	}
	a3 = 3
	ai = d - a3
	a4 = 0
	aj = c + a3
	if base.B2i32(aj&a3 == a4)|base.B2i32(ai == a4) != 0 {
		p = aj
		q = ai
		O = base.B2i32(ai != a4)
		goto i
	}
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if dE == 59 {
		z = aj
		A = ai
		goto d
	}
	b3 = 4
	b4 = d - b3
	p = c + b3
	q = b4
	O = base.B2i32(b4 != 0)
	goto i
ag:
	z = c
	A = d
	goto d
Q:
	ak = p
	a5 = q
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dG = *(*int32)(unsafe.Add(b, uint32(ak)))
	b5 = dG ^ 993737531
	b6 = -2139062144
	if (16843008-b5|b5)&b6 != b6 {
		z = ak
		A = a5
		goto d
	}
	b7 = 4
	b8 = ak + b7
	a6 = a5 - b7
	if 3 < uint32(a6) {
		ak = b8
		a5 = a6
		goto ah
	}
	b9 = b8
	a7 = a6
	goto R
T:
	l = al
	goto U
V:
	dI = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if dI == 47 {
		goto ai
	}
	cd = 1
	an = d - cd
	a8 = 0
	ao = c + cd
	if base.B2i32(ao&3 == a8)|base.B2i32(an == a8) != 0 {
		r = ao
		s = an
		P = base.B2i32(an != a8)
		goto j
	}
	dJ = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if dJ == 47 {
		B = ao
		C = an
		goto e
	}
	ce = 2
	ap = d - ce
	a9 = 0
	aq = c + ce
	if base.B2i32(aq&3 == a9)|base.B2i32(ap == a9) != 0 {
		r = aq
		s = ap
		P = base.B2i32(ap != a9)
		goto j
	}
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if dK == 47 {
		B = aq
		C = ap
		goto e
	}
	ba = 3
	ar = d - ba
	bb = 0
	as = c + ba
	if base.B2i32(as&ba == bb)|base.B2i32(ar == bb) != 0 {
		r = as
		s = ar
		P = base.B2i32(ar != bb)
		goto j
	}
	dL = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if dL == 47 {
		B = as
		C = ar
		goto e
	}
	cf = 4
	cg = d - cf
	r = c + cf
	s = cg
	P = base.B2i32(cg != 0)
	goto j
ai:
	B = c
	C = d
	goto e
W:
	at = r
	bc = s
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dN = *(*int32)(unsafe.Add(b, uint32(at)))
	ch = dN ^ 791621423
	ci = -2139062144
	if (16843008-ch|ch)&ci != ci {
		B = at
		C = bc
		goto e
	}
	cj = 4
	ck = at + cj
	bd = bc - cj
	if 3 < uint32(bd) {
		at = ck
		bc = bd
		goto aj
	}
	cl = ck
	be = bd
	goto X
Z:
	av = au
	goto aa
ab:
	cp = 0
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 61, 8548485, cp)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	j = cp
	goto b
ac:
	m.StepsLeft = a - 1
	Fn727(m, f+8, 8545019, 9, c, d)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bi = 0
	bj = c
	goto n
ad:
	cr = l - c
	m.StepsLeft = a - 1
	Fn727(m, f+8, 8545019, 9, c, cr)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bi = d - cr
	bj = l
	goto n
ae:
	cs = 7
	bf = c
	bg = 8669703
	ct = cs
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	if cu == cv {
		goto al
	}
	cx = cu - cv
am:
	if cx == 0 {
		bi = cs
		bj = c
		goto n
	}
	goto af
al:
	bh = 1
	cw = ct - bh
	if cw != 0 {
		bf = bf + bh
		bg = bg + bh
		ct = cw
		goto ak
	}
	cx = 0
	goto am
O:
	cB = 1
	h = i + cB
	e = bk - cB
	aw = 0
	if base.B2i32(h&3 == aw)|base.B2i32(e == aw) == aw {
		goto an
	}
	t = h
	u = e
	Q = base.B2i32(e != aw)
k:
	if Q == 0 {
		goto r
	}
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if base.B2i32(61 == d2)|base.B2i32(uint32(u) < 4) == 0 {
		goto ao
	}
	cI = t
	br = u
ap:
	if br == 0 {
		goto r
	}
	D = cI
	E = br
f:
	aE = D
	cJ = E
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d4 = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if 61 == d4 {
		goto ar
	}
	cK = 1
	cL = cJ - cK
	if cL != 0 {
		aE = aE + cK
		cJ = cL
		goto aq
	}
r:
	F = 0
as:
	R = 0
	if base.B2i32(h&3 == R)|base.B2i32(e == R) == R {
		goto at
	}
	v = h
	w = e
	S = base.B2i32(e != R)
l:
	if S == 0 {
		goto s
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if base.B2i32(59 == d9)|base.B2i32(uint32(w) < 4) == 0 {
		goto au
	}
	cS = v
	bx = w
av:
	if bx == 0 {
		goto s
	}
	G = cS
	H = bx
g:
	aM = G
	cT = H
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if 59 == eb {
		goto ax
	}
	cU = 1
	cV = cT - cU
	if cV != 0 {
		aM = aM + cU
		cT = cV
		goto aw
	}
s:
	I = 0
ay:
	if base.B2i32(I == 0)|base.B2i32(uint32(F) <= uint32(I)) != 0 {
		goto az
	}
	cW = R
aA:
	if cW == 0 {
		goto aB
	}
	aN = F - h
	if I != 0 {
		goto aC
	}
	bB = e - aN
aD:
	if aN == 9 {
		goto aE
	}
aF:
	c8 = 1
	m.StepsLeft = a - 1
	Fn727(m, f+8, h, aN, F+c8, bB-c8)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
aG:
	c9 = aN + bB
	bk = e - c9
	bl = I
	i = h + c9
	goto N
an:
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if dY == 61 {
		goto aH
	}
	ax = e - 1
	bm = 0
	ay = i + 2
	if base.B2i32(ay&3 == bm)|base.B2i32(ax == bm) != 0 {
		t = ay
		u = ax
		Q = base.B2i32(ax != bm)
		goto k
	}
	dZ = int32(*(*uint8)(unsafe.Add(b, uint32(ay))))
	if dZ == 61 {
		D = ay
		E = ax
		goto f
	}
	az = e - 2
	bn = 0
	do = 3
	aA = i + do
	if base.B2i32(aA&do == bn)|base.B2i32(az == bn) != 0 {
		t = aA
		u = az
		Q = base.B2i32(az != bn)
		goto k
	}
	d0 = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	if d0 == 61 {
		D = aA
		E = az
		goto f
	}
	cC = 3
	aB = e - cC
	bo = 0
	aC = i + 4
	if base.B2i32(aC&cC == bo)|base.B2i32(aB == bo) != 0 {
		t = aC
		u = aB
		Q = base.B2i32(aB != bo)
		goto k
	}
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if d1 == 61 {
		D = aC
		E = aB
		goto f
	}
	cD = e - 4
	t = i + 5
	u = cD
	Q = base.B2i32(cD != 0)
	goto k
aH:
	D = h
	E = e
	goto f
ao:
	aD = t
	bp = u
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(aD)))
	cE = d3 ^ 1027423549
	cF = -2139062144
	if (16843008-cE|cE)&cF != cF {
		D = aD
		E = bp
		goto f
	}
	cG = 4
	cH = aD + cG
	bq = bp - cG
	if 3 < uint32(bq) {
		aD = cH
		bp = bq
		goto aI
	}
	cI = cH
	br = bq
	goto ap
ar:
	F = aE
	goto as
at:
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if d5 == 59 {
		goto aJ
	}
	aF = e - 1
	bs = 0
	aG = i + 2
	if base.B2i32(aG&3 == bs)|base.B2i32(aF == bs) != 0 {
		v = aG
		w = aF
		S = base.B2i32(aF != bs)
		goto l
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	if d6 == 59 {
		G = aG
		H = aF
		goto g
	}
	aH = e - 2
	bt = 0
	dp = 3
	aI = i + dp
	if base.B2i32(aI&dp == bt)|base.B2i32(aH == bt) != 0 {
		v = aI
		w = aH
		S = base.B2i32(aH != bt)
		goto l
	}
	d7 = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if d7 == 59 {
		G = aI
		H = aH
		goto g
	}
	cM = 3
	aJ = e - cM
	bu = 0
	aK = i + 4
	if base.B2i32(aK&cM == bu)|base.B2i32(aJ == bu) != 0 {
		v = aK
		w = aJ
		S = base.B2i32(aJ != bu)
		goto l
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if d8 == 59 {
		G = aK
		H = aJ
		goto g
	}
	cN = e - 4
	v = i + 5
	w = cN
	S = base.B2i32(cN != 0)
	goto l
aJ:
	G = h
	H = e
	goto g
au:
	aL = v
	bv = w
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ea = *(*int32)(unsafe.Add(b, uint32(aL)))
	cO = ea ^ 993737531
	cP = -2139062144
	if (16843008-cO|cO)&cP != cP {
		G = aL
		H = bv
		goto g
	}
	cQ = 4
	cR = aL + cQ
	bw = bv - cQ
	if 3 < uint32(bw) {
		aL = cR
		bv = bw
		goto aK
	}
	cS = cR
	bx = bw
	goto av
ax:
	I = aM
	goto ay
az:
	cW = F
	goto aA
aB:
	if e != 6 {
		goto aL
	}
	by = h
	bz = 8669704
	cX = 6
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cY = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	cZ = int32(*(*uint8)(unsafe.Add(b, uint32(bz))))
	if cY == cZ {
		goto aN
	}
	c1 = cY - cZ
aO:
	if c1 == 0 {
		dc = cz
		bF = 1
		goto F
	}
aL:
	m.StepsLeft = a - 1
	Fn4647(m, f+8)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	c2 = 0
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 64, 8469835, c2)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	j = c2
	goto b
aN:
	bA = 1
	c0 = cX - bA
	if c0 != 0 {
		by = by + bA
		bz = bz + bA
		cX = c0
		goto aM
	}
	c1 = 0
	goto aO
aC:
	bB = I - F
	goto aD
aE:
	bC = h
	bD = 8545019
	c3 = 9
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	if c4 == c5 {
		goto aQ
	}
	c7 = c4 - c5
aR:
	if c7 == 0 {
		goto aG
	}
	goto aF
aQ:
	bE = 1
	c6 = c3 - bE
	if c6 != 0 {
		bC = bC + bE
		bD = bD + bE
		c3 = c6
		goto aP
	}
	c7 = 0
	goto aR
G:
	m.StepsLeft = a - 1
	aO = Fn909(m, df, bG, 1)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if aO != 0 {
		el = *(*int32)(unsafe.Add(b, uint32(aO)+12))
		bI = aO + 16
		T = aO
		dh = el
		goto H
	}
	m.StepsLeft = a - 1
	Fn4647(m, dd)
	b = m.M
	a = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	dg = 0
	m.StepsLeft = a - 1
	Fn3059(m, l0, l5, l3, 70, 8564130, dg)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	j = dg
	goto b
I:
	m.StepsLeft = a - 1
	ep = Fn922(m, k, bI, dh)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = a - 1
	er = Fn926(m, k, di, di, f+28)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	dj = k + 66
	dk = 15
	m.StepsLeft = a - 1
	dl = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	if uint32(dk) <= uint32(dl) {
		goto aS
	}
	aP = dl
aT:
	if aP != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(b, uint32(k))) = 8830680
	et = 0
	*(*uint8)(unsafe.Add(b, uint32(dj+aP))) = uint8(et)
	bJ = *(*int32)(unsafe.Add(b, uint32(k)+4))
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if eu == 114 {
		goto aW
	}
	dm = 0
aX:
	*(*int32)(unsafe.Add(b, uint32(bJ)+8)) = dm
	ez = *(*int64)(unsafe.Add(b, uint32(f)+8))
	*(*int64)(unsafe.Add(b, uint32(bJ)+16)) = ez
	ew = *(*int32)(unsafe.Add(b, uint32(f)+16))
	*(*int32)(unsafe.Add(b, uint32(bJ)+24)) = ew
	goto J
aS:
	aP = dk
	goto aT
aU:
	base.MemoryCopy(m, dj, l2, aP)
	goto aV
aW:
	ev = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+1)))
	dm = base.B2i32(ev != 43)
	goto aX
K:
	dn = *(*int32)(unsafe.Add(b, uint32(T)+4))
	if dn&64 != 0 {
		j = k
		goto b
	}
	if dn&128 != 0 {
		goto aY
	}
	m.StepsLeft = a - 1
	Fn4930(m, T)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	j = k
	goto b
aY:
	m.StepsLeft = a - 1
	Fn10608(m, T)
	b = m.M
	a = m.StepsLeft
	j = k
	goto b
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, h, i, x, n, c, y, o, z, e, j, p, q, k, r, s int32
	var f, g, d, l, t, A, u, B, C, D, E, F, G, H int32
	var I, v int64
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if 245 < uint32((i-58)&255) {
		goto b
	}
	switch i - 43 {
	case 0, 2:
		goto b
	case 1:
		goto c
	default:
	}
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1034(m, l0, 519, 8610133)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	v = 0
g:
	m.StepsLeft = a
	return v
h:
	m.StepsLeft = a - 1
	c = Fn4986(m, 1, l2+2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 43
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(o)
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = z
	j = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch p - 43 {
	case 0:
		r = j
		goto e
	default:
	case 2:
		goto j
	}
	f = e
	g = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 246 <= uint32((g-58)&255) {
		goto l
	}
	if g != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1034(m, l0, 519, 8610133)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
b:
	goto h
c:
	n = h + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	h = n
	goto f
a:
	m.StepsLeft = a
	return 0
e:
	s = e + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	e = s
	j = r
	goto i
j:
	q = 43
	if j&255 == q {
		goto n
	}
	k = q
o:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(k)
	r = k
	goto e
n:
	k = 45
	goto o
p:
	*(*int32)(unsafe.Add(b, _consts[21])) = 0
	m.StepsLeft = a - 1
	I = Fn10578(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 68 {
		v = I
		goto g
	}
	m.StepsLeft = a - 1
	Fn1034(m, l0, 550, 8560631)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
l:
	d = 1
	l = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((l-48)&255))|base.B2i32(uint32(l2) <= uint32(d-1)) != 0 {
		goto p
	}
	t = f + d
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	*(*uint8)(unsafe.Add(b, uint32(d+c))) = uint8(l)
	A = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	d = d + 1
	l = A
	goto q
m:
	u = f + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	f = u
	g = B
	goto k
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, U, V, b, W, d, X, i, Y, Z, j, aa, f, k, ab, ac int32
	var l, ad, ae, n, af, ag, o, ah, p, ai, q, aj, ak, r, al, s int32
	var am, an, g, ao, t, u, ap, v, w, aq, x, ar, as, y, at, z int32
	var e, A, au, av, aw, ax, ay, az, aA, B, C, D, E, aB, F, G int64
	var aC, H, I, aD, J, K, aE, L, N, aF, O, P, aG, aH, aI, aJ int64
	var aK, aL, h, Q, aM, aN, R, S int64
	if l2&1 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if T == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if U != 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
c:
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	if A != -9999999 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if au != -9999999 {
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if av != -9999999 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aw != -9999999 {
		goto b
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if ax != -9999999 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if ay == -9999999 {
		goto i
	}
b:
	az = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if az == -9999999 {
		goto j
	}
k:
	if A == -9999999 {
		goto d
	}
l:
	aB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aB == -9999999 {
		goto m
	}
n:
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if aC == -9999999 {
		goto o
	}
p:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if aD == -9999999 {
		goto q
	}
r:
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if aE == -9999999 {
		goto s
	}
t:
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if aF == -9999999 {
		goto u
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if V != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if b == 0 {
		goto w
	}
	if l2&2 != 0 {
		g = b
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	d = Fn943(m, W)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aL
	h = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h
	Q = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = Q
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aM
	if h == 0 {
		goto x
	}
	m.StepsLeft = c - 1
	i = Fn4978(m, base.I32_wrap_i64(h)<<3)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = i
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	j = Fn4978(m, Z)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = j
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = f << 3
	if k != 0 {
		goto y
	}
z:
	if f != 0 {
		goto A
	}
B:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	R = aN
C:
	m.StepsLeft = c - 1
	l = Fn4978(m, base.I32_wrap_i64(R)*20)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = ae * 20
	if n != 0 {
		goto D
	}
E:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m.StepsLeft = c - 1
	o = Fn4978(m, ag)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = o
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p != 0 {
		goto F
	}
G:
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if S == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	q = Fn4978(m, base.I32_wrap_i64(S)<<4)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = q
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	r = ak << 4
	if r == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+96))
	base.MemoryCopy(m, q, al, r)
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto H
	}
I:
	g = d
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ao == -9999999 {
		goto J
	}
K:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ap == -9999999 {
		goto L
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aq != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if x != 0 {
		goto N
	}
	y = 0
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if at != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = z
h:
	m.StepsLeft = c
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	if D != -9999999 {
		goto P
	}
	E = 0
Q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto l
i:
	aA = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if aA != -9999999 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if B != -9999999 {
		goto R
	}
	C = 0
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = C
	goto d
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto k
R:
	C = B
	goto S
P:
	E = D
	goto Q
m:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F != -9999999 {
		goto T
	}
	G = 0
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	goto n
T:
	G = F
	goto U
o:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if H != -9999999 {
		goto V
	}
	I = 0
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	goto p
V:
	I = H
	goto W
q:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if J != -9999999 {
		goto X
	}
	K = 0
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	goto r
X:
	K = J
	goto Y
s:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if L != -9999999 {
		goto Z
	}
	N = 0
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	goto t
Z:
	N = L
	goto aa
u:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if O != -9999999 {
		goto ab
	}
	P = 0
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = P
	goto v
ab:
	P = O
	goto ac
w:
	g = 0
	goto f
a:
	m.StepsLeft = c
	return
x:
	R = Q
	goto C
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryCopy(m, i, ab, k)
	goto z
A:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	base.MemoryCopy(m, j, ac, f)
	goto B
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	base.MemoryCopy(m, l, af, n)
	goto E
F:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryCopy(m, o, ai, p)
	goto G
H:
	m.StepsLeft = c - 1
	am = Fn4987(m, s)
	a = m.M
	c = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = am
	goto I
J:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if t != -9999999 {
		goto ad
	}
	u = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = u
	goto K
ad:
	u = t
	goto ae
L:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if v != -9999999 {
		goto af
	}
	w = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	goto M
af:
	w = v
	goto ag
N:
	m.StepsLeft = c - 1
	ar = Fn4987(m, x)
	a = m.M
	c = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = ar
	goto O
}
func Fn1364(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, G, c, H, I, J, K, i, L, d, v, g, N, O, P, Q int32
	var R, S, T, U, V, W, w, n, X, j, Y, o, Z, aa, p, e int32
	var ab, h, ac, ad, x, ae, af, ag, ah, f, ai, y, aj, ak, al, am int32
	var z, A, an, ao, q, ap, aq, B, ar, as, C, at, au, av, aw, ax int32
	var ay, az, aA, k, r, s, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, l, aM, t, aN, D, aO int32
	var aP, aQ, E, F, aR, aS, aT int64
	_, _, _ = T, U, V
	u = 0
	G = m.G0
	c = G - 320
	m.G0 = c
	H = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if H != 0 {
		t = u
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if I&1 != 0 {
		t = u
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if J == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[25]))
	if K == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn1354(m, 0, c+312)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = i
	v = d + 14
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	if 4294967282 <= uint32(d) {
		goto k
	}
	if v == -1 {
		goto l
	}
	m.StepsLeft = b - 1
	g = Fn4978(m, d+15)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(g)+6)) = aP
	aQ = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(g))) = aQ
	if d != 0 {
		goto m
	}
n:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g+14))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	m.StepsLeft = b - 1
	Fn1362(m, 1, c+48)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
o:
	R = 0
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(R)
f:
	S = *(*int32)(unsafe.Add(a, _consts[29]))
	if S == 0 {
		goto b
	}
	T = 12624196
	E = *(*int64)(unsafe.Add(a, _consts[29]))
	F = 0
	*(*int64)(unsafe.Add(a, _consts[29])) = F
	U = 12624204
	aR = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, _consts[30])) = F
	V = 12624212
	W = *(*int32)(unsafe.Add(a, _consts[31]))
	w = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = w
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	n = base.I32_wrap_i64(E)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if X&4 == w {
		goto p
	}
	m.StepsLeft = b - 1
	j = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.MemoryCopy(m, j, n, int32(156))
	o = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if Z&64 != 0 {
		p = j
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aa + 1
	p = j
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = 0
	m.StepsLeft = b - 1
	Fn3205(m, p, e, ab, h, h, h, h, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ad - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn708(m, c+48)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if f == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ak&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	am = 1
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(am)
	z = *(*int32)(unsafe.Add(a, _consts[25]))
	if z == 0 {
		goto i
	}
	A = -1
	m.StepsLeft = b - 1
	an = m.T0[z].(func(*base.Module, int32) int32)(m, 12623920)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	switch an - 1 {
	case 0:
		goto s
	case 1:
		goto i
	case 2:
		goto t
	default:
		l = A
	}
d:
	m.StepsLeft = b - 1
	Fn1358(m)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	t = l
e:
	m.G0 = c + 320
	m.StepsLeft = b
	return t
l:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -4294967295
	m.StepsLeft = b - 1
	Fn4466(m, D, 8688021, c+16)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = 60129542145
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8688021, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, g+14, i, d)
	goto n
p:
	p = n
	goto h
q:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
t:
	aL = 0
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(aL)
	l = A
	goto d
i:
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	if q != 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	B = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = B
	m.StepsLeft = b - 1
	ar = Fn878(m, B, 255, 8615653, c+32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = ar
v:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = C
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	au = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32, int32))(m, c+312, at)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[35]))
	ax = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Fn74(m, 12623920, aw, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if az != 0 {
		goto w
	}
j:
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	aJ = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32))(m, 0, aI)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = 0
	goto d
s:
	l = 0
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = q
	m.StepsLeft = b - 1
	ap = Fn10596(m, q)
	a = m.M
	b = m.StepsLeft
	C = ap
	goto v
w:
	aA = m.G0
	k = aA - 16
	m.G0 = k
	r = c + 48
	m.StepsLeft = b - 1
	s = Fn1354(m, 14, k+12)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aC
	aS = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(s))) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(s)+6)) = aT
	m.G0 = k + 16
	aD = *(*int32)(unsafe.Add(a, _consts[34]))
	aE = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32, int32))(m, r, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4930(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1462(m *base.Module, l0 float64, l1 int32, l2 int32) float64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f := m.M
	var n, g, o, i, p, j, q, V, W, r, X int32
	var l, s int64
	var Y, Z, b, t, u, v, w, x, k, y, a, e, z, A, B, C float64
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, c float64
	var T, U, h float64
	_ = V
	n = m.G0
	g = n + -64
	m.G0 = g
	l = base.I64_reinterpret_f64(l0) & 9223372036854775807
	s = 9218868437227405312
	if base.B2i32(l1 == 0)&base.F64_eq(l0, base.F64_trunc(l0))|(base.B2i32(l == 0)|base.B2i32(l == s)|base.B2i32(uint64(s) < uint64(l))) != 0 {
		h = l0
		goto b
	}
	o = -2147483647
	if l1 <= o {
		goto d
	}
	i = l1
e:
	p = i >> 31
	j = i ^ p - p
	if 23 <= uint32(j) {
		goto f
	}
	Z = *(*float64)(unsafe.Add(f, uint32(j<<3)+uint32(_consts[36])))
	b = Z
g:
	if base.F64_ge(l0, float64(0)) != 0 {
		goto h
	}
	if 0 < l1 {
		goto i
	}
	v = base.F64_div(l0, b)
j:
	w = base.F64_ceil(v)
	x = w
	k = base.F64_add(w, float64(-1))
k:
	if 0 < l1 {
		goto l
	}
	y = base.F64_mul(b, k)
m:
	if base.F64_eq(y, l0) != 0 {
		goto n
	}
	a = x
o:
	if base.F64_ge(base.F64_abs(a), float64(1e+16)) != 0 {
		h = l0
		goto b
	}
	e = base.F64_abs(l0)
	switch l2 - 2 {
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
		c = a
		goto a
	case 6:
		goto u
	default:
	}
	z = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto v
	}
	A = base.F64_mul(b, z)
w:
	if base.F64_ge(e, base.F64_abs(A)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
a:
	if uint32(j) <= 22 {
		goto x
	}
	*(*float64)(unsafe.Add(f, uint32(g))) = c
	*(*int32)(unsafe.Add(f, uint32(g)+8)) = 0 - i
	q = n + -48
	m.StepsLeft = d - 1
	V = Fn880(m, q, 39, 8602945, g)
	f = m.M
	d = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	r = 0
	*(*uint8)(unsafe.Add(f, uint32(g)+55)) = uint8(r)
	m.StepsLeft = d - 1
	T = Fn288(m, q, r)
	f = m.M
	d = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if uint64(base.I64_reinterpret_f64(T)&9223372036854775807) < 9218868437227405312 {
		goto y
	}
	U = l0
z:
	h = U
b:
	m.G0 = g - -64
	m.StepsLeft = d
	return h
d:
	i = o
	goto e
f:
	m.StepsLeft = d - 1
	Y = Fn10526(m, float64(10), base.F64_convert_i32_u(j))
	f = m.M
	d = m.StepsLeft
	b = Y
	goto g
h:
	if 0 < l1 {
		goto A
	}
	t = base.F64_div(l0, b)
B:
	u = base.F64_floor(t)
	x = u
	k = base.F64_add(u, float64(1))
	goto k
A:
	t = base.F64_mul(l0, b)
	goto B
i:
	v = base.F64_mul(l0, b)
	goto j
l:
	y = base.F64_div(k, b)
	goto m
n:
	a = k
	goto o
r:
	P = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto C
	}
	Q = base.F64_mul(b, P)
D:
	R = base.F64_abs(Q)
	if base.F64_lt(R, e) != 0 {
		goto E
	}
	if base.F64_ne(e, R) != 0 {
		c = a
		goto a
	}
	S = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_ne(base.F64_sub(a, base.F64_add(S, S)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
q:
	K = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto F
	}
	L = base.F64_mul(b, K)
G:
	N = base.F64_abs(L)
	if base.F64_lt(N, e) != 0 {
		goto H
	}
	if base.F64_ne(e, N) != 0 {
		c = a
		goto a
	}
	O = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_eq(base.F64_sub(a, base.F64_add(O, O)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
u:
	if 0 < l1 {
		goto I
	}
	J = base.F64_mul(b, a)
J:
	if base.F64_gt(e, base.F64_abs(J)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
t:
	if 0 < l1 {
		goto K
	}
	G = base.F64_mul(b, a)
L:
	if base.F64_gt(e, base.F64_abs(G)) != 0 {
		goto M
	}
	H = a
N:
	if base.F64_lt(l0, float64(0)) != 0 {
		goto O
	}
	I = a
P:
	c = I
	goto a
s:
	if 0 < l1 {
		goto Q
	}
	D = base.F64_mul(b, a)
R:
	if base.F64_gt(e, base.F64_abs(D)) != 0 {
		goto S
	}
	E = a
T:
	if base.F64_gt(l0, float64(0)) != 0 {
		goto U
	}
	F = a
V:
	c = F
	goto a
p:
	B = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto W
	}
	C = base.F64_mul(b, B)
X:
	if base.F64_gt(e, base.F64_abs(C)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
v:
	A = base.F64_div(z, b)
	goto w
W:
	C = base.F64_div(B, b)
	goto X
Q:
	D = base.F64_div(a, b)
	goto R
S:
	E = base.F64_add(a, float64(1))
	goto T
U:
	F = E
	goto V
K:
	G = base.F64_div(a, b)
	goto L
M:
	H = base.F64_add(a, float64(-1))
	goto N
O:
	I = H
	goto P
I:
	J = base.F64_div(a, b)
	goto J
F:
	L = base.F64_div(K, b)
	goto G
H:
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
C:
	Q = base.F64_div(P, b)
	goto D
E:
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
x:
	if !(0 < l1) {
		h = base.F64_mul(b, c)
		goto b
	}
	h = base.F64_div(c, b)
	goto b
c:
	m.StepsLeft = d
	return float64(0)
y:
	U = T
	goto z
}
func Fn1491(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, ap, q, aq, G, ar, r, as, H, at, I, J, K, L int32
	var N, O, au, av, aw, P, Q, l, R, s, t, S, ax int32
	var ay, u, c, az, v, g, T, d, U, V, j, aA, aB, W, X, Y float64
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, Z, aL, aa, ab, aM, aN, aO float64
	var e, ac, ad, ae, n, aP, aQ, aR, aS, aT, aU, aV, af, o, aW, ag float64
	var ah, h, w, x, ai, aj, ak, y, z, i, al, am, p, aX, aY float64
	var k, A, B, f, an, ao, C int64
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto i
	}
	q = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 5 {
		goto j
	}
	G = 1
	m.StepsLeft = b - 1
	u = Fn699(m, q, G)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if base.F64_ne(u, u) != 0 {
		I = q
		J = G
		goto k
	}
	c = u
l:
	if E == 1 {
		goto m
	}
	r = l0 - -64
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as == 5 {
		goto n
	}
	H = 2
	m.StepsLeft = b - 1
	v = Fn699(m, r, H)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if base.F64_eq(v, v) != 0 {
		g = v
		goto e
	}
	I = r
	J = H
k:
	K = 9
	L = I
	N = J
	O = 20
o:
	m.StepsLeft = b - 1
	Fn672(m, K, N, 0, O, L)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	m.StepsLeft = b - 1
	aX = Fn10522(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aY = Fn10522(m, g)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(aX, aY)
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	if base.F64_eq(g, float64(10)) != 0 {
		goto r
	}
	if base.F64_eq(g, float64(1)) != 0 {
		goto s
	}
	if base.F64_le(g, float64(0)) == 0 {
		goto p
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	m.StepsLeft = b - 1
	aW = Fn10522(m, c)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l1))) = aW
	m.StepsLeft = b
	return
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw == 1 {
		goto g
	}
	if base.F64_ne(g, float64(2)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	k = base.I64_reinterpret_f64(c)
	if uint64(k-4606800540372828160) <= 581272283906047 {
		goto t
	}
	P = base.I32_wrap_i64(int64(uint64(k) >> 48))
	if uint32(P-32752) <= 4294934559 {
		goto u
	}
	A = k
v:
	B = A - 4604367669032910848
	l = base.I32_wrap_i64(int64(uint64(B)>>46)) & 63 << 4
	aL = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	aa = base.F64_add(aL, base.F64_convert_i64_s(B>>52))
	ab = *(*float64)(unsafe.Add(a, _consts[38]))
	aM = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	aN = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	aO = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	e = base.F64_mul(aM, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(A-B&-4503599627370496), aN), aO))
	ac = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & -4294967296)
	ad = base.F64_mul(ab, ac)
	ae = base.F64_add(aa, ad)
	n = base.F64_mul(e, e)
	aP = *(*float64)(unsafe.Add(a, _consts[42]))
	aQ = *(*float64)(unsafe.Add(a, _consts[43]))
	aR = *(*float64)(unsafe.Add(a, _consts[44]))
	aS = *(*float64)(unsafe.Add(a, _consts[45]))
	aT = *(*float64)(unsafe.Add(a, _consts[46]))
	aU = *(*float64)(unsafe.Add(a, _consts[47]))
	aV = *(*float64)(unsafe.Add(a, _consts[48]))
	af = base.F64_add(ae, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(base.F64_mul(n, n), base.F64_add(base.F64_mul(e, aP), aQ)), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(e, aR), aS)), base.F64_add(base.F64_mul(e, aT), aU)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(e, ac), ab), base.F64_mul(aV, e)), base.F64_add(ad, base.F64_sub(aa, ae)))))
w:
	o = af
b:
	*(*float64)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return
m:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != 1 {
		goto f
	}
	goto g
i:
	F = 1
	m.StepsLeft = b - 1
	Fn671(m, F, 2)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		K = F
		L = D
		N = D
		O = 0
		goto o
	}
a:
	m.StepsLeft = b
	return
j:
	ay = *(*float64)(unsafe.Add(a, uint32(q)))
	c = ay
	goto l
n:
	az = *(*float64)(unsafe.Add(a, uint32(r)))
	g = az
	goto e
t:
	T = *(*float64)(unsafe.Add(a, _consts[38]))
	d = base.F64_add(c, float64(-1))
	U = base.F64_reinterpret_i64(base.I64_reinterpret_f64(d) & -4294967296)
	V = base.F64_mul(T, U)
	j = base.F64_mul(d, d)
	aA = *(*float64)(unsafe.Add(a, _consts[49]))
	aB = *(*float64)(unsafe.Add(a, _consts[50]))
	W = base.F64_mul(j, base.F64_add(base.F64_mul(d, aA), aB))
	X = base.F64_add(V, W)
	Y = base.F64_mul(j, j)
	aC = *(*float64)(unsafe.Add(a, _consts[51]))
	aD = *(*float64)(unsafe.Add(a, _consts[52]))
	aE = *(*float64)(unsafe.Add(a, _consts[53]))
	aF = *(*float64)(unsafe.Add(a, _consts[54]))
	aG = *(*float64)(unsafe.Add(a, _consts[55]))
	aH = *(*float64)(unsafe.Add(a, _consts[56]))
	aI = *(*float64)(unsafe.Add(a, _consts[57]))
	aJ = *(*float64)(unsafe.Add(a, _consts[58]))
	aK = *(*float64)(unsafe.Add(a, _consts[48]))
	o = base.F64_add(X, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(Y, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(d, aC), aD)), base.F64_add(base.F64_mul(d, aE), aF))), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(d, aG), aH)), base.F64_add(base.F64_mul(d, aI), aJ)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(d, U), T), base.F64_mul(d, aK)), base.F64_add(W, base.F64_sub(V, X)))))
	goto b
u:
	if base.F64_eq(c, float64(0)) != 0 {
		o = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	if k == 9218868437227405312 {
		af = c
		goto w
	}
	Q = 32752
	if base.B2i32(P&Q != Q)&base.B2i32(0 <= k) != 0 {
		A = base.I64_reinterpret_f64(base.F64_mul(c, float64(4.503599627370496e+15))) - 234187180623265792
		goto v
	}
	Z = base.F64_sub(c, c)
	o = base.F64_div(Z, Z)
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	f = base.I64_reinterpret_f64(c)
	if f <= 4503599627370495 {
		goto x
	}
	if 9218868437227405311 < uint64(f) {
		am = c
		goto h
	}
	R = -1023
	an = int64(uint64(f) >> 32)
	if an != 1072693248 {
		goto y
	}
	if base.I32_wrap_i64(f) != 0 {
		C = f
		s = R
		t = 1072693248
		goto c
	}
	p = float64(0)
d:
	*(*float64)(unsafe.Add(a, uint32(l1))) = p
	m.StepsLeft = b
	return
h:
	p = am
	goto d
c:
	S = t + 614242
	ag = base.F64_convert_i32_s(int32(uint32(S)>>20) + s)
	ah = base.F64_mul(ag, float64(0.30102999566361177))
	h = base.F64_add(base.F64_reinterpret_i64(C&4294967295|base.I64_extend_i32_u(S&1048575+1072079006)<<32), float64(-1))
	w = base.F64_mul(h, base.F64_mul(h, float64(0.5)))
	x = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(h, w)) & -4294967296)
	ai = float64(0.4342944818781689)
	aj = base.F64_mul(x, ai)
	ak = base.F64_add(ah, aj)
	y = base.F64_div(h, base.F64_add(h, float64(2)))
	z = base.F64_mul(y, y)
	i = base.F64_mul(z, z)
	al = base.F64_add(base.F64_mul(y, base.F64_add(w, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(z, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(i, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(h, x), w))
	am = base.F64_add(ak, base.F64_add(base.F64_add(aj, base.F64_sub(ah, ak)), base.F64_add(base.F64_mul(al, ai), base.F64_add(base.F64_mul(ag, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(al, x), float64(2.5082946711645275e-11))))))
	goto h
z:
	ao = base.I64_reinterpret_f64(base.F64_mul(c, float64(1.8014398509481984e+16)))
	C = ao
	s = -1077
	t = base.I32_wrap_i64(int64(uint64(ao) >> 32))
	goto c
x:
	if base.F64_eq(c, float64(0)) != 0 {
		goto A
	}
	if 0 <= f {
		goto z
	}
	p = base.F64_div(base.F64_sub(c, c), float64(0))
	goto d
A:
	p = base.F64_div(float64(-1), base.F64_mul(c, c))
	goto d
y:
	C = f
	s = R
	t = base.I32_wrap_i64(an)
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	m.StepsLeft = b
	return
}
func Fn1555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var K, c, e, aL, aM, y, k, L, N, l, z, O, f, n, P, Q int32
	var R, S, T, U, aN, s, h, V, W, X, Y, aO, Z, aa, ab, ac int32
	var ad, t, d, i, o, ae, af, aP, ag, ah, A, ai, B, aj, ak, al int32
	var am, an, j, p, u, ao, ap, aQ, aq, ar, as, C, D, at, au, E int32
	var F, v, q, r, av, aR, aS, aw, ax, G, ay, H, az, I, aA, J int32
	var aB, aC, aD, aE, aF, aG, aH, w, aI, x, aT, aU, aJ, aK, g int32
	if l3 != 0 {
		goto f
	}
	K = 0
g:
	if K == 0 {
		goto h
	}
	c = l2 + l3
	e = l0 + l1
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	y = aL
	k = l0 + 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(y&255 != 48)|base.B2i32(uint32(e) <= uint32(k)) == 0 {
		goto j
	}
k:
	N = 1
	l = l2 + N
	z = aM
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(z&255 != 48)|base.B2i32(uint32(c) <= uint32(l)) == 0 {
		goto m
	}
n:
	f = k - N
	n = y
	P = z
	Q = l - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = n & 255
	S = R - 9
	T = 0
	if base.B2i32(23 < uint32(S))|base.B2i32(int32(1)<<(uint(S)%32)&8388639 == T) == T {
		goto o
	}
	s = P
	h = Q
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = s & 255
	W = V - 9
	X = 0
	if base.B2i32(23 < uint32(W))|base.B2i32(int32(1)<<(uint(W)%32)&8388639 == X) == X {
		goto q
	}
	Z = 48
	aa = 255
	ab = 9
	if base.B2i32(uint32(ab) < uint32((n-Z)&aa))|base.B2i32(uint32(ab) < uint32((s-Z)&aa)) == 0 {
		goto r
	}
	G = n
	ay = f
	H = s
	az = h
s:
	if l4 != 0 {
		goto t
	}
	aC = G
	aD = H
u:
	aE = 255
	aF = aC & aE
	aG = aD & aE
	if uint32(aF) < uint32(aG) {
		goto b
	}
	if uint32(aG) < uint32(aF) {
		goto v
	}
	aH = 1
	w = ay + aH
	aI = base.B2i32(uint32(e) <= uint32(w))
	x = az + aH
	if aI|base.B2i32(uint32(c) <= uint32(x)) == 0 {
		goto w
	}
	aJ = 1
	if uint32(e) <= uint32(w) {
		goto x
	}
	aK = aJ
y:
	g = aK
a:
	m.StepsLeft = a
	return g
f:
	K = l1
	goto g
h:
	m.StepsLeft = a
	return base.B2i32(uint32(l3) < uint32(l1)) - base.B2i32(uint32(l1) < uint32(l3))
j:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if uint32((L-48)&255) < 10 {
		y = L
		k = k + 1
		goto i
	}
	goto k
m:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if uint32((O-48)&255) < 10 {
		l = l + 1
		z = O
		goto l
	}
	goto n
b:
	m.StepsLeft = a
	return -1
o:
	U = f + 1
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	f = U
	n = aN
	goto d
q:
	Y = h + 1
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	s = aO
	h = Y
	goto p
r:
	ac = 48
	if base.B2i32(R == ac)|base.B2i32(V == ac) == 0 {
		goto z
	}
	j = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = j + h
	u = f + j
	ao = base.B2i32(u == e)
	if ao == 0 {
		goto B
	}
C:
	if p == c {
		goto D
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	aq = aQ - 58
	if ao|base.B2i32(uint32(aq&255) < 246) != 0 {
		goto E
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if 9 < uint32((ar-48)&255) {
		goto b
	}
	as = ar
F:
	C = 1
	if p == c {
		g = C
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if 9 < uint32((D-48)&255) {
		g = C
		goto a
	}
	at = as & 255
	if uint32(at) < uint32(D) {
		goto b
	}
	if uint32(D) < uint32(at) {
		g = C
		goto a
	}
	j = j + 1
	goto A
e:
	av = base.B2i32(q == e)
	if av|base.B2i32(r == c) == 0 {
		goto G
	}
	aw = 1
	if q == e {
		goto H
	}
	ax = aw
I:
	m.StepsLeft = a
	return ax
D:
	q = f + j
	r = j + h
	goto e
c:
	if v == 0 {
		q = E
		r = F
		goto e
	}
	g = v
	goto a
z:
	ad = 0
	t = ad
	d = ad
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t + h
	o = f + t
	ae = base.B2i32(o == e)
	if ae == 0 {
		goto K
	}
L:
	if i == c {
		goto M
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ag = aP - 58
	if ae|base.B2i32(uint32(ag&255) < 246) != 0 {
		goto N
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if 9 < uint32((ah-48)&255) {
		goto b
	}
	A = ah
O:
	ai = 1
	if i == c {
		g = ai
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if 9 < uint32((B-48)&255) {
		g = ai
		goto a
	}
	if d != 0 {
		goto P
	}
	aj = -1
Q:
	ak = 1
	if uint32(d) <= uint32(ak) {
		goto R
	}
	al = d
S:
	if uint32(B) < uint32(A) {
		goto T
	}
	am = d
U:
	if uint32(A) < uint32(B) {
		goto V
	}
	an = am
W:
	t = t + 1
	d = an
	goto J
M:
	E = o
	F = i
	v = d
	goto c
N:
	if 246 <= uint32(ag&255) {
		goto b
	}
	E = o
	F = i
	v = d
	goto c
K:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if uint32((af-48)&255) < 10 {
		A = af
		goto O
	}
	goto L
P:
	aj = d
	goto Q
R:
	al = ak
	goto S
T:
	am = al
	goto U
V:
	an = aj
	goto W
E:
	if 245 < uint32(aq&255) {
		goto X
	}
	au = 0
Y:
	E = u
	F = p
	v = au
	goto c
B:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if uint32((ap-48)&255) < 10 {
		as = ap
		goto F
	}
	goto C
X:
	au = -1
	goto Y
G:
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	G = aS
	ay = q
	H = aR
	az = r
	goto s
H:
	ax = av&base.B2i32(r == c) - aw
	goto I
t:
	I = G & 255
	if uint32(I-97) < 26 {
		goto Z
	}
	aA = I
aa:
	J = H & 255
	if uint32(J-97) < 26 {
		goto ab
	}
	aB = J
ac:
	aC = aA
	aD = aB
	goto u
Z:
	aA = I & 95
	goto aa
ab:
	aB = J & 95
	goto ac
v:
	m.StepsLeft = a
	return 1
w:
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	f = w
	n = aU
	P = aT
	Q = x
	goto d
x:
	aK = aI&base.B2i32(uint32(c) <= uint32(x)) - aJ
	goto y
}
func Fn1800(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, n, i, W, o, aM, aN, j, k, X, p, aO, aP int64
	var c, d, Y, Z, z, aQ, aR, q, A, e, aa, aS, ab, aT, aU, aV int32
	var ac, ad, aW, B, r, ae, s, aX, af, aY, aZ, C, a0, a1, ag, ah int32
	var D, E, a2, ai, a3, a4, aj, F, a5, ak, al, a6, am, a7, an, ao int32
	var a8, a9, ba, f, t, G, bb, H, ap, aq, ar, as, at, bc, I, J int32
	var K, g, au, u, bd, av, be, bf, aw, L, bg, bh, bi, bj, v, N int32
	var bk, ax, bl, ay, bm, bn, bo, h, w, O, bp, P, az, aA, aB, aC int32
	var Q, bq, aD, aE, x, R, br, S, bs, bt, aF, T, bu, aG, aH, bv int32
	var aI, bw, aJ, bx, by, bz, y, U, bA, aK, bB, aL int32
	l = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z&4 != 0 {
		goto l
	}
	if z&16 != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = aQ + 20
	A = aR
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A <= 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	if e != 0 {
		goto n
	}
o:
	q = q + 24
	A = A - 1
	goto m
a:
	m.StepsLeft = b
	return
e:
	V = base.I64_extend_i32_u(d)
	if ac&255 == 0 {
		goto p
	}
	ao = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[59]))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ba = *(*int32)(unsafe.Add(a, _consts[60]))
	f = a9
	t = ba
	G = a8 * 12
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if at == bc {
		goto f
	}
	I = 8
	J = at
	K = ao
	g = f
	j = l
	k = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(J)) <= uint64(j) {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = au + I
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bd != 0 {
		goto t
	}
	aD = J
	aE = g
	X = k
u:
	I = I + 16
	J = aD
	K = K + 1
	g = aE
	j = j + 1
	k = X
	goto s
l:
	ac = int32(uint32(z) >> 16)
	goto e
d:
	m.StepsLeft = b - 1
	Fn4523(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	ac = aV
	goto e
n:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = aS - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto c
	}
	if aa&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto o
v:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b
	return
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ad == aW {
		goto g
	}
	B = 8
	r = ad
	n = l
	i = l
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(base.I64_extend_i32_u(r)) <= uint64(n) {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = ae + B
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX != 0 {
		goto x
	}
	ah = r
	W = i
y:
	B = B + 16
	r = ah
	n = n + 1
	i = W
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	D = d - 1
	E = d<<4 - 8
	o = V - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	ai = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, Y, 0, D)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a4 != 0 {
		goto a
	}
	if base.I64_extend_i32_s(ai) != o {
		goto A
	}
B:
	D = D - 1
	E = E - 16
	o = o - 1
	goto z
x:
	if n != i {
		goto C
	}
	ag = r
D:
	ah = ag
	W = i + 1
	goto y
C:
	af = 4
	aY = *(*int32)(unsafe.Add(a, uint32(s-af)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s-8)))
	C = ae + base.I32_wrap_i64(i)<<(uint(af)%32)
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ag = a1
	goto D
A:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = aj + E
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	ak = ai << 4
	al = aj + ak
	aM = *(*int64)(unsafe.Add(a, uint32(al)))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	am = F - 8
	aN = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(am))) = aM
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = a7 + ak
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(an))) = aN
	goto B
r:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if c == bb {
		goto E
	}
	ar = f
F:
	as = 12
	f = ar
	t = t + as
	G = G - as
	goto q
E:
	H = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if uint32(H) < uint32(f) {
		goto G
	}
	ap = f
H:
	if uint32(H) < uint32(ao) {
		goto I
	}
	aq = ap
J:
	ar = aq
	goto F
G:
	ap = H
	goto H
I:
	aq = f
	goto J
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	x = d - 1
	R = d<<4 - 8
	p = V - 1
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	m.StepsLeft = b - 1
	S = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, Y, 0, x)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	if bt != 0 {
		goto a
	}
	if p == base.I64_extend_i32_s(S) {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = aF + R
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	aG = S << 4
	aH = aF + aG
	aO = *(*int64)(unsafe.Add(a, uint32(aH)))
	bv = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	aI = T - 8
	aP = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = aO
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = bw + aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(aJ))) = aP
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if bx == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, _consts[59]))
	bz = *(*int32)(unsafe.Add(a, _consts[60]))
	y = bz
	U = by * 12
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U != 0 {
		goto M
	}
h:
	x = x - 1
	R = R - 16
	p = p - 1
	goto K
t:
	if j == k {
		Q = g
		goto i
	}
	av = 4
	be = *(*int32)(unsafe.Add(a, uint32(u-av)))
	bf = *(*int32)(unsafe.Add(a, uint32(u-8)))
	aw = base.I32_wrap_i64(k)
	L = au + aw<<(uint(av)%32)
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if j != base.I64_extend_i32_s(g) {
		Q = g
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if bh != 0 {
		goto N
	}
O:
	bm = *(*int32)(unsafe.Add(a, _consts[59]))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bo = *(*int32)(unsafe.Add(a, _consts[60]))
	h = bn
	w = bo
	O = bm * 12
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O != 0 {
		goto Q
	}
	Q = h
i:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = bq
	aE = Q
	X = k + 1
	goto u
N:
	bi = *(*int32)(unsafe.Add(a, _consts[59]))
	bj = *(*int32)(unsafe.Add(a, _consts[60]))
	v = bj
	N = bi * 12
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if bk != c {
		goto j
	}
	ax = v + 4
	bl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bl != K {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
j:
	ay = 12
	v = v + ay
	N = N - ay
	goto R
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if c == bp {
		goto S
	}
	aB = h
T:
	aC = 12
	h = aB
	w = w + aC
	O = O - aC
	goto P
S:
	P = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(P) < uint32(h) {
		goto U
	}
	az = h
V:
	if uint32(P) < uint32(g+1) {
		goto W
	}
	aA = az
X:
	aB = aA
	goto T
U:
	az = P
	goto V
W:
	aA = h
	goto X
M:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if bA != c {
		goto k
	}
	aK = y + 4
	bB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bB != S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = x
k:
	aL = 12
	y = y + aL
	U = U - aL
	goto L
}
func Fn1957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	k := m.StepsLeft
	a := m.M
	var O, aC, P, aD, aE, aF, aG, aH, aI, aJ, aK, i, e, c, b, d int32
	var f, g, h, Q, R, S, T, U, V, W, j, X, Y, v, Z, w int32
	var aa, aL, aM, aN, x, l, ab, ac, ad, ae, af, ag, ah, y, z, n int32
	var ai, A, aO, aP, aQ, aj, B, aR, C, ak, al, aS, aT, aU, D, aV int32
	var aW, E, am, an, ao, ap, aq, ar, as, at, F, au, G, av, aw, ax int32
	var o, ay, H, I, J, K, L, N, az, aA, aB, p, q, r, s, t int32
	var u int32
	if l2 != 0 {
		goto p
	}
	O = 0
q:
	if O == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = aJ
	e = aE
	c = aH
	b = aI
	d = aK
	f = aF
	g = aG
	h = aD
a:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	switch e {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		y = c
		z = b
		n = h
		goto f
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	default:
		goto a
	}
p:
	O = l1
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aC != 0 {
		goto y
	}
	P = 0
z:
	m.StepsLeft = k
	return P
y:
	P = 4
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l4))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	m.StepsLeft = k
	return p
A:
	p = az
	q = 0
	r = aA
	s = b
	t = aB
	u = h
	goto b
g:
	goto A
d:
	e = H
	c = I
	b = J
	f = K
	g = L
	h = N
	goto a
c:
	ay = 0
	p = ay
	q = o
	r = ay
	s = b
	t = f
	u = h
	goto b
h:
	e = 5
	c = av
	b = aw
	d = ax
	goto a
i:
	au = 1
	G = 0
	i = G
	e = G
	c = c - au
	b = b + au
	d = G
	goto a
j:
	F = 1
	av = c - F
	aw = b + F
	ax = d + F
	goto h
k:
	p = 3
	q = at
	r = c
	s = b
	t = f
	u = h
	goto b
l:
	p = 2
	q = ap
	r = aq
	s = ar
	t = 0
	u = as
	goto b
m:
	ao = 1
	e = am
	c = c - ao
	b = b + ao
	d = an
	goto a
n:
	am = aj
	an = d
	goto m
x:
	D = 0
	if uint32(d) <= uint32(i) {
		i = D
		e = D
		d = D
		goto a
	}
	if f == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+i))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aW)
	E = 1
	i = i + E
	e = 6
	f = f - E
	g = g + E
	goto a
w:
	if c == 0 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B|base.B2i32(d != 1) == 0 {
		goto D
	}
E:
	C = 0
	if B == C {
		goto F
	}
G:
	al = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aS) <= uint32(d) {
		i = al
		e = C
		d = al
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	if aT != aU {
		e = 6
		goto a
	}
	goto j
v:
	if c == 0 {
		goto H
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aO) <= uint32(d) {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+d))))
	if A != aQ {
		goto o
	}
	am = 5
	an = d + 1
	goto m
f:
	if f == 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n)
	ai = 1
	H = 0
	I = y
	J = z
	K = f - ai
	L = g + ai
	N = n
	goto d
e:
	l = x & 255
	if base.B2i32(uint32(l-48) < 10)|base.B2i32(uint32(l|32-97) < 6) == 0 {
		at = e
		goto k
	}
	if 64 < uint32(l) {
		goto J
	}
	ab = -48
K:
	if 96 < uint32(l) {
		goto L
	}
	ac = ab
M:
	ad = ac + l | h<<4
	ae = 1
	af = c - ae
	ag = b + ae
	ah = 2
	if e != ah {
		e = ah
		c = af
		b = ag
		h = ad
		goto a
	}
	y = af
	z = ag
	n = ad
	goto f
u:
	if c == 0 {
		goto N
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = aN
	goto e
t:
	if c == 0 {
		goto O
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(j != 32)&base.B2i32(j != 9) == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	Z = base.B2i32(Y|d == v)
	if base.B2i32(Z == v)|base.B2i32(j != 13) == v {
		goto Q
	}
	aa = 0
	if base.B2i32(Z == aa)|base.B2i32(j != 10) == aa {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aL) <= uint32(d) {
		x = j
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+Y))))
	if j != aM {
		x = j
		goto e
	}
	goto j
s:
	if c == 0 {
		goto R
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 61 {
		goto S
	}
	T = 1
	U = f
	V = g
T:
	W = 1
	H = T
	I = c - W
	J = b + W
	K = U
	L = V
	N = h
	goto d
R:
	Q = 0
	az = Q
	aA = Q
	aB = f
	goto g
S:
	if f != 0 {
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(R)
		S = 1
		T = 0
		U = f - S
		V = g + S
		goto T
	}
	az = 2
	aA = c
	aB = 0
	goto g
O:
	o = 1
	goto c
P:
	X = 1
	H = 4
	I = c - X
	J = b + X
	K = f
	L = g
	N = h
	goto d
Q:
	w = 1
	av = c - w
	aw = b + w
	ax = w
	goto h
N:
	o = 2
	goto c
J:
	ab = -55
	goto K
L:
	ac = -87
	goto M
I:
	ap = 3
	aq = y
	ar = z
	as = n
	goto l
H:
	o = 4
	goto c
o:
	aj = 4
	if A == 32 {
		goto n
	}
	if A != 9 {
		at = aj
		goto k
	}
	goto n
C:
	o = 5
	goto c
D:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aR == 10 {
		goto i
	}
	goto E
F:
	ak = 0
	if d != 0 {
		i = ak
		e = C
		d = ak
		goto a
	}
	goto G
B:
	ap = 6
	aq = c
	ar = b
	as = h
	goto l
}
func Fn2142(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, at, c, y, N, au, r, av, O, P, aw, Q, ax, s, R, S int32
	var ay, T, U, t, z, az, aA, V, aB, aC, W, X, Y, Z, i, j int32
	var k, l, aD, n, aE, aF, aG, aH, aa, ab, aI, ac, A, aJ, u, ad int32
	var ae, v, aK, af, h, f, g, B, aL, aM, C, aN, aO, w, D, ag int32
	var o, p, aP, ah, aQ, E, F, ai, aR, aS, aT, aU, aj, aV, G, H int32
	var aW, aX, aY, d, I, ak, al, am, an, aZ, a0, a1, a2, ao, a3, a4 int32
	var e, a5, ap, x, J, K, a6, aq, a7, ar, as, L, a8, a9, ba, bb int32
	_, _ = aR, aT
	q = 0
	at = m.G0
	c = at - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(y-4) <= 4294967292 {
		goto h
	}
	r = l0 + 48
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if av != 6 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if Q != 0 {
		s = Q
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, 12))
	T = 0
	U = ax
j:
	t = 0
	if y == 1 {
		n = t
		goto c
	}
	z = l0 - -64
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if az == 4 {
		goto k
	}
	V = 2
	m.StepsLeft = b - 1
	aB = Fn696(m, z, c+12, V)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
	i = z
	j = t
	k = 9
	l = V
d:
	m.StepsLeft = b - 1
	Fn672(m, k, l, 0, j, i)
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
c:
	if U == 0 {
		goto l
	}
	if n != 0 {
		goto m
	}
	aa = 0
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 3 <= uint32(ab) {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[61])))
	A = 0
	aJ = m.G0
	u = aJ - 4112
	m.G0 = u
	ad = -1
	ae = c + 8
	if ae == A {
		d = ad
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn3158(m, T+16, 8, aa)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if v == 0 {
		d = ad
		goto e
	}
	af = 0
	h = A
	f = af
	g = af
	B = A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aL = Fn3159(m, v, u+15)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto q
	}
	if f == g {
		goto r
	}
	w = h
	D = g
s:
	ag = u + 15
	m.StepsLeft = b - 1
	o = Fn10596(m, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	p = Fn4978(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ah = p + 16
	if o != 0 {
		goto t
	}
u:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(o+ah))) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(w+B))) = p
	E = f + 1
	if 10 <= uint32(D) {
		goto v
	}
w:
	F = w
	ai = E - 1
x:
	m.StepsLeft = b - 1
	aR = Fn3120(m, v, 3)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	G = F
	H = ai
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn4930(m, F)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = -1
e:
	m.G0 = u + 4112
	if d < 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ao = Fn4508(m, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	m.StepsLeft = b - 1
	Fn4514(m, ao)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = a5 + ap<<4
	J = 0
	K = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != 0 {
		goto C
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	L = d + ap
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = L
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a9 + (L - a8)
	if d == as {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4930(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
h:
	N = 1
	m.StepsLeft = b - 1
	Fn671(m, N, 3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au == 0 {
		i = q
		j = q
		k = N
		l = q
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	R = 16
	S = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	ay = Fn10596(m, s+R)
	a = m.M
	b = m.StepsLeft
	if S == ay {
		T = s
		U = S
		goto j
	}
	i = r
	j = R
	k = 9
	l = 1
	goto d
i:
	O = 1
	m.StepsLeft = b - 1
	P = Fn689(m, r, O)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if P != 0 {
		s = P
		goto f
	}
	i = r
	j = 16
	k = 9
	l = O
	goto d
g:
	W = 3
	if y != W {
		n = t
		goto c
	}
	X = l0 + 80
	Y = 9
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == Y {
		goto D
	}
	if Z == 1 {
		n = t
		goto c
	}
	i = X
	j = 15
	k = Y
	l = W
	goto d
k:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	goto g
D:
	n = X
	goto c
l:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
m:
	aF = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	aG = Fn85(m, n, 8403716, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aa = aG
	goto n
o:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8433326, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	aT = Fn3120(m, v, 3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = h
	aj = 0
	if base.B2i32(ac == aj)|base.B2i32(f == aj) != 0 {
		d = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn10576(m, h, f, 4, ac)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = f
	goto e
r:
	if g != 0 {
		goto E
	}
	C = 10
F:
	m.StepsLeft = b - 1
	aN = Fn4983(m, h, C, 4, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	w = aN
	D = C
	goto s
E:
	if g < 0 {
		F = h
		ai = g
		goto x
	}
	C = g << 1
	goto F
t:
	base.MemoryCopy(m, ah, ag, o)
	goto u
v:
	if E != 0 {
		h = w
		f = E
		g = D
		B = B + 4
		goto p
	}
	goto w
z:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4930(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	G = G + 4
	H = H - 1
	goto y
A:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	if ak == 0 {
		goto G
	}
	am = ak
H:
	if uint32(I) <= 76 {
		goto I
	}
	an = 0
J:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[64]))))
	a0 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	a1 = Fn10499(m, aZ+11740984, a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8460127, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	al = 29503808
	*(*int32)(unsafe.Add(a, _consts[63])) = al
	am = al
	goto H
I:
	an = I
	goto J
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(a6+J)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if a7&64 != 0 {
		goto K
	}
	ar = 262
L:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = ar
	x = x + 16
	J = J + 4
	K = K - 1
	goto B
K:
	ar = 6
	goto L
}
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, l, q, r, A, B, s, t, u, n, C, v, w, D, P int32
	var E, Q, R, S, d, T, F, U, x, V, W, f, g, X, G, Y int32
	var h, i, Z, H, aa, j, ab, ac, e, ad, ae, af, ag, ah, ai, aj int32
	var ak, I, al, J, am, an, ao, ap, aq, ar, as, at, au, k, av, aw int32
	var K, ax, o, ay, az, y, aA, L, aB, aC, aD, aE, N, aF, p, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, z int32
	var aO, aP int64
	O = m.G0
	c = O - 112
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	if q == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if base.B2i32(r == 0)|base.B2i32(r != A) != 0 {
		v = r
		w = A
		goto c
	}
	B = 1
	s = l1 + B
	t = q + B
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if n == 0 {
		v = n
		w = u
		goto c
	}
	C = 1
	if n == u {
		s = s + C
		t = t + C
		goto j
	}
	v = n
	w = u
c:
	if v-w != 0 {
		goto b
	}
	D = 0
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 38, 8581052, D)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	z = D
d:
	m.G0 = c + 112
	m.StepsLeft = b
	return z
b:
	*(*int32)(unsafe.Add(a, _consts[65])) = l1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if Q|base.B2i32(l3&128 == 0) != 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if R&1 != 0 {
		goto e
	}
	S = 1
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(S)
e:
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	F = *(*int32)(unsafe.Add(a, uint32(l)+16))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
	x = d + 8
	m.StepsLeft = b - 1
	Fn2174(m, l, l5, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if W != 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(E)
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
m:
	m.StepsLeft = b - 1
	Fn4647(m, x)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	m.StepsLeft = b - 1
	Fn78(m, aL)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN == 0 {
		z = 0
		goto d
	}
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	f = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	G = g + 16
	if f != 0 {
		goto n
	}
o:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+G))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	h = Fn10596(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if h != 0 {
		goto p
	}
q:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(h+H))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	m.StepsLeft = b - 1
	j = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ac
	aO = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(ae)
	aP = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aP
	af = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(e)+23)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	ah = Fn3207(m, ag, e, c+96, 4, c+32)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aj&64 != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	I = ak - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	J = c + 80
	m.StepsLeft = b - 1
	Fn4647(m, c+48)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if ah == -1 {
		goto r
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if as == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	at = Fn4685(m, c+96)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	N = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE + N
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 78, 8592430, c+N)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = 0
h:
	m.StepsLeft = b - 1
	Fn4647(m, c+96)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, J)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[66])) = uint8(E)
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	if p != 0 {
		z = p
		goto d
	}
	goto m
n:
	base.MemoryCopy(m, G, l1, f)
	goto o
p:
	base.MemoryCopy(m, H, l2, h)
	goto q
g:
	m.StepsLeft = b - 1
	Fn4647(m, J)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto l
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 16
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 39, 8581118, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
s:
	m.StepsLeft = b - 1
	k = Fn3118(m, 9406072, d, 0, l2)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if base.B2i32(l4 == 0)|base.B2i32(aw != 10) != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if ax != 6 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ay&64 == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = y
	if L&65280 == 0 {
		p = k
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
	p = k
	goto h
t:
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = az + 1
	goto u
}
func Fn2630(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, af, c, q, B, r, e, s, C, D, j, E, F, ag, t, g int32
	var G, H, f, ah, k, d, u, ai, v, aj, I, ak, al, am, l, w int32
	var an, ao, J, ap, aq, h, K, L, ar, as, x, N, O, at, P, au int32
	var av, aw, i, Q, R, S, ax, T, ay, az, U, aA, y, V, W, aB int32
	var aC, z, aD, X, aE, aF, Y, aG, Z, aH, aI, aJ, n, aa, ab, ac int32
	var aK, ad, aL, aM, ae, aN, A, aO, o int32
	_, _, _ = al, au, aI
	p = 0
	af = m.G0
	c = af - 96
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == p {
		o = p
		goto b
	}
	B = l0 + 16
	r = B + q
	e = B
	s = q + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(e) {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(13 < uint32(C))|base.B2i32(int32(1)<<(uint(C)%32)&9728 == 0) != 0 {
		goto d
	}
	D = 1
	e = e + D
	s = s - D
	goto i
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return o
j:
	j = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(r) {
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ag != 91 {
		o = p
		goto b
	}
	t = s
	g = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(e) {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(13 < uint32(G))|base.B2i32(int32(1)<<(uint(G)%32)&9728 == 0) != 0 {
		goto e
	}
	H = 1
	t = t - H
	g = g - H
	goto m
d:
	goto j
c:
	m.StepsLeft = b - 1
	Fn4647(m, A)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	o = -1
	goto b
n:
	m.StepsLeft = b - 1
	Z = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	aI = Fn2629(m, Z, 3, 8762000, c+48)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8404970
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n != 0 {
		goto o
	}
	aa = 8762000
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	if n != 0 {
		goto q
	}
	ab = 8762000
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	if n != 0 {
		goto s
	}
	ac = 8762000
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	aK = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	ad = Fn527(m, aK, 0, 8454355, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ae = c + 80
	m.StepsLeft = b - 1
	Fn785(m, aM, ad, 8438180, 6, ae)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	A = ae
	goto c
f:
	goto n
u:
	if E == 92 {
		goto f
	}
	j = j + 1
	goto k
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = E - 35
	if base.B2i32(28 < uint32(F))|base.B2i32(int32(1)<<(uint(F)%32)&268439553 == 0) != 0 {
		goto u
	}
	goto f
v:
	m.StepsLeft = b - 1
	f = Fn4978(m, t)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = e
	d = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) <= uint32(k) {
		goto x
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if int32(1)<<(uint(y)%32)&9728 != 0 {
		goto y
	}
	V = 0
z:
	if V == 0 {
		goto A
	}
	W = d
B:
	k = k + 1
	d = W
	goto w
e:
	goto v
a:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b - 1
	aB = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8404970
	z = 8762000
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	aD = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	X = Fn527(m, aD, 0, 8454355, c+16)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = c + 80
	m.StepsLeft = b - 1
	Fn785(m, aF, X, 8438180, 6, Y)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	A = Y
	goto c
x:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(u)
	ai = m.G0
	v = ai - 32
	m.G0 = v
	if d == u {
		goto D
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj != 91 {
		l = f
		w = d
		goto g
	}
	I = f + d - 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ak != 93 {
		goto E
	}
	l = f + 1
	w = d - 2
g:
	m.StepsLeft = b - 1
	an = Fn2614(m, l, l+w, c+48)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	J = an
F:
	if v == 12710528 {
		goto G
	}
H:
	m.G0 = v + 32
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if J == 0 {
		o = u
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[73]))
	if h == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if K == 0 {
		goto I
	}
	L = K - 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	x = ar + as*L
J:
	if x == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+8))
	m.StepsLeft = b - 1
	O = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = P
	if N != 29 {
		goto K
	}
	i = P
L:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8404970
	if i != 0 {
		goto M
	}
	Q = 8762000
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q
	if i != 0 {
		goto O
	}
	R = 8762000
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	if i != 0 {
		goto Q
	}
	S = 8762000
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S
	ax = *(*int32)(unsafe.Add(a, _consts[72]))
	m.StepsLeft = b - 1
	T = Fn527(m, ax, 0, 8454355, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)+16))
	U = c + 80
	m.StepsLeft = b - 1
	Fn785(m, az, T, 8438180, 6, U)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	A = U
	goto c
h:
	goto C
D:
	l = f
	w = 0
	goto g
E:
	m.StepsLeft = b - 1
	al = Fn2596(m, I, 9)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = 12
	goto F
G:
	m.StepsLeft = b - 1
	Fn2587(m)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto H
I:
	x = 0
	goto J
K:
	m.StepsLeft = b - 1
	au = Fn2629(m, O, N, 8762000, c+76)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	i = aw
	goto L
M:
	Q = 8702574
	goto N
O:
	R = i
	goto P
Q:
	S = 8702443
	goto R
y:
	V = base.B2i32(uint32(y) <= 13)
	goto z
A:
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(y)
	W = d + 1
	goto B
o:
	aa = 8702574
	goto p
q:
	ab = n
	goto r
s:
	ac = 8702443
	goto t
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aj, ak, t, al, G, f, u, v, am, H, h, an, I, J, K int32
	var ao, L, l, N, ap, aq, ar, as, at, c, O, P, au, av, w, x int32
	var aw, Q, y, R, n, o, ax, S, ay, az, T, z, U, A, B, p int32
	var aA, aB, V, aC, C, D, W, X, aD, E, aE, aF, Y, aG, q, aH int32
	var aI, aJ, aK, aL, F, aM, aN, Z, e, aO, aP, aQ, aa, aR, ab, i int32
	var ac, ad, aS, aT, aU, ae, aV, aW, aX, aY, af, aZ, a0, j, k, a1 int32
	var ag, a2, a3, a4, g, a5, a6, r, a7, a8, a9, ah, ba, bb, bc, bd int32
	var be, ai, bf, bg, d, bh int32
	var bi int64
	_, _, _, _ = au, aH, a5, bb
	s = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aj&32 == s {
		f = s
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ak) <= uint32(int32(uint32(t-1)>>2)) {
		f = s
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[75]))
	G = *(*int32)(unsafe.Add(a, uint32(t+al)))
	if G != 0 {
		d = G
		goto a
	}
	f = t
h:
	if l1 != 0 {
		c = l1
		goto i
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == u {
		d = u
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if am == 92 {
		goto n
	}
	m.StepsLeft = b - 1
	as = Fn4729(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	c = as
i:
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == 0 {
		goto o
	}
	w = P
p:
	x = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x+(aw|w)<<2)))
	if Q == -1 {
		goto j
	}
	y = Q + x
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if R == c {
		A = y
		goto k
	}
	n = y
	o = R
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(ax != w) != 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != ay {
		goto l
	}
	m.StepsLeft = b - 1
	az = Fn10583(m, o+16, c+16, S)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		A = n
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if T == -1 {
		goto j
	}
	z = T + x
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if U != c {
		n = z
		o = U
		goto q
	}
	A = z
k:
	B = A
r:
	if B != 0 {
		goto s
	}
	if l2&128 == 0 {
		goto t
	}
u:
	F = 0
	if l1 != 0 {
		d = F
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&64 != 0 {
		d = F
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		d = F
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return p
a:
	m.StepsLeft = b
	return d
n:
	if v == 1 {
		d = u
		goto a
	}
	H = v - 1
	m.StepsLeft = b - 1
	h = Fn4978(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	J = h + 16
	K = l0 + 17
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = ao - 1
	l = I
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = K + l
	if uint32(N) < uint32(K+L) {
		goto w
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(J+L))) = uint8(ar)
	c = h
	goto i
b:
	m.StepsLeft = b
	return 0
w:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[77]))))
	*(*uint8)(unsafe.Add(a, uint32(J+l))) = uint8(aq)
	l = l + 1
	goto v
o:
	m.StepsLeft = b - 1
	au = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = av
	goto p
j:
	B = 0
	goto r
s:
	p = *(*int32)(unsafe.Add(a, uint32(B)))
	if l1 != 0 {
		goto e
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if C&8 == 0 {
		goto x
	}
	if f == 0 {
		goto c
	}
	if C&128 == 0 {
		goto y
	}
z:
	aK = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(aK+f))) = p
	goto c
x:
	if l2&1024 == 0 {
		goto A
	}
B:
	W = *(*int32)(unsafe.Add(a, _consts[78]))
	if W == 0 {
		goto C
	}
	Y = W
D:
	aG = m.G0
	q = aG - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	m.StepsLeft = b - 1
	aH = Fn4548(m, Y, p, q)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	m.G0 = q + 16
	goto c
A:
	D = 0
	if base.B2i32(l2&2048 == D)|base.B2i32(C&1048576 == D) != 0 {
		d = D
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	X = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = X
	E = 0
	m.StepsLeft = b - 1
	Fn4504(m, X, E, E, E)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[78]))
	Y = aF
	goto D
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if aJ&1 != 0 {
		goto c
	}
	goto z
E:
	e = 0
	aO = *(*int32)(unsafe.Add(a, _consts[80]))
	if aO == e {
		goto F
	}
	if l1 != 0 {
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aR&32 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != ab {
		goto H
	}
I:
	if uint32(ab) <= uint32(i) {
		goto f
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aT&64 != 0 {
		d = e
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aU - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		goto d
	}
	d = e
	goto a
t:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if aL == 0 {
		goto E
	}
	goto u
F:
	if l1 != 0 {
		d = e
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 != 0 {
		d = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa == 0 {
		goto d
	}
	d = e
	goto a
f:
	m.StepsLeft = b - 1
	aV = Fn4549(m, 12716248, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto J
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aZ == 92 {
		goto K
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a3&64 == 0 {
		goto L
	}
M:
	g = l0
N:
	a5 = 12717156
	bi = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, _consts[81])) = -4294967296
	a6 = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	r = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = bi
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if a8&64 != 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
m:
	m.StepsLeft = b - 1
	bb = Fn4559(m, 12716248, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if l1 != 0 {
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bd&64 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = be - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
g:
	if r == 0 {
		goto O
	}
	if f == 0 {
		d = r
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(bg+f))) = r
	d = r
	goto a
H:
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+(l0+16)))))
	aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ad)>>3)&28)+uint32(_consts[82])))
	if int32(uint32(aS)>>(uint(ad)%32))&ac != 0 {
		i = i + ac
		goto G
	}
	goto I
J:
	if l1 != 0 {
		d = e
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aX&64 != 0 {
		d = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aY - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		goto d
	}
	d = e
	goto a
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = a0 - 1
	m.StepsLeft = b - 1
	k = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if j != 0 {
		goto P
	}
Q:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ag))) = uint8(a2)
	g = k
	goto N
P:
	base.MemoryCopy(m, ag, l0+17, j)
	goto Q
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4 + 1
	goto M
O:
	m.StepsLeft = b
	return 0
}
func Fn3275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, d, B, i, f, ab, u, o, p, C, ac, ad, ae, af, ag, D int32
	var ah, v, q, r, w, ai, aj, ak, al, am, an, E, ao, ap, x, F int32
	var aq, ar, as, G, at, au, H, I, J, y, g, e, j, av, k, aw int32
	var K, L, ax, N, s, ay, az, aA, aB, z, aC, aD, aE, O, P, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, Q, aP, R, aQ, S, aR, T int32
	var aS, aT, aU, h, aV, aW, c, aX, l, aY, U, V, aZ, W, t, a0 int32
	var a1, a2, a3, A, a4, X, a5, a6, a7, a8, a9, Y, ba, Z, bb, n int32
	var bc, bd, be, bf, bg int64
	_, _, _ = aF, aL, a6
	aa = m.G0
	d = aa - 32
	m.G0 = d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B != 10 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = i + 8
	ab = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ab != 0 {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	v = ah
	q = f
n:
	r = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if int32(uint32(w)>>(uint(v)%32))&r != 0 {
		n = r
		goto b
	}
	if base.B2i32(w&29360128 == 0)|base.B2i32(v != 8) != 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	bd = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	m.StepsLeft = b - 1
	al = Fn3238(m, ai, d, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		n = r
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = an
p:
	m.StepsLeft = b - 1
	ao = Fn3229(m, E, q, l2, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		n = r
		goto b
	}
	h = q
c:
	if l3 == 0 {
		goto q
	}
	aW = m.G0
	c = aW - 48
	m.G0 = c
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	if aX != 0 {
		goto d
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bg
	m.StepsLeft = b - 1
	l = Fn4765(m, c+32)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if U == 10 {
		goto r
	}
	W = h
	t = U
s:
	if t == 0 {
		goto t
	}
	if t == 8 {
		goto u
	}
	m.StepsLeft = b - 1
	a3 = Fn667(m, t)
	a = m.M
	b = m.StepsLeft
	A = a3
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	a6 = Fn4767(m, a5, c+44, c+40, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	m.StepsLeft = b - 1
	Fn4472(m, 8624399, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Y&64 != 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = ba - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto d
	}
	if Y&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	m.G0 = c + 48
i:
	n = 0
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return n
e:
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if F&65280 != 0 {
		goto w
	}
x:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = d + 16
	m.StepsLeft = b - 1
	at = Fn3230(m, as, G)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn4647(m, d+16)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	h = f
	goto c
j:
	if base.B2i32(o&32 == 0)|base.B2i32(p != 4) != 0 {
		h = f
		goto c
	}
	goto e
l:
	v = B
	q = l1
	goto n
m:
	u = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if int32(uint32(o)>>(uint(p)%32))&u != 0 {
		n = u
		goto b
	}
	C = 0
	if base.B2i32(o&29360128 == C)|base.B2i32(p != 8) == C {
		goto z
	}
	if l2 != 0 {
		goto j
	}
	if p == 1 {
		h = f
		goto c
	}
A:
	if o&112 != 0 {
		goto e
	}
	D = 12
	if o&D != D {
		h = f
		goto c
	}
	goto e
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bc = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	m.StepsLeft = b - 1
	af = Fn3238(m, ac, d+8, ae)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		n = u
		goto b
	}
	if l2 == 0 {
		goto A
	}
	goto j
a:
	m.StepsLeft = b
	return 0
o:
	E = w
	goto p
w:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ar + 1
	goto x
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if I&1 != 0 {
		goto B
	}
	J = H + 24
C:
	y = *(*int32)(unsafe.Add(a, uint32(J)))
	g = m.G0
	e = g + -64
	m.G0 = e
	be = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = be
	m.StepsLeft = b - 1
	j = Fn4765(m, g+-16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bf
	m.StepsLeft = b - 1
	k = Fn4765(m, g+-24)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K == 10 {
		goto D
	}
	N = f
	s = K
E:
	if s == 0 {
		goto F
	}
	if s == 8 {
		goto G
	}
	m.StepsLeft = b - 1
	aB = Fn667(m, s)
	a = m.M
	b = m.StepsLeft
	z = aB
k:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	O = g + -4
	P = g + -8
	m.StepsLeft = b - 1
	aF = Fn4767(m, aE, O, P, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	aL = Fn4767(m, aK, O, P, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+-48))) = aJ
	*(*int32)(unsafe.Add(a, uint32(g+-40))) = k
	aN = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(g+-44))) = aN
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	m.StepsLeft = b - 1
	Fn4472(m, 8624553, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Q&64 != 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aP - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto f
	}
	if Q&128 != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if S&64 != 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aR - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto g
	}
	if S&128 != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
g:
	m.G0 = e - -64
	m.StepsLeft = b - 1
	Fn4647(m, G)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto i
B:
	J = I&-2 + 8
	goto C
D:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	s = ax
	goto E
F:
	z = 8510066
	goto k
G:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	z = aA + 16
	goto k
H:
	m.StepsLeft = b - 1
	Fn10608(m, j)
	a = m.M
	b = m.StepsLeft
	goto f
I:
	m.StepsLeft = b - 1
	Fn10608(m, k)
	a = m.M
	b = m.StepsLeft
	goto g
q:
	m.StepsLeft = b - 1
	Fn3239(m, l0, h)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto i
r:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	W = V + 8
	t = aZ
	goto s
t:
	A = 8510066
	goto h
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	A = a2 + 16
	goto h
v:
	m.StepsLeft = b - 1
	Fn10608(m, l)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn3472(m *base.Module, l0 int32, l1 int32) int32 {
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
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N)+8)))
	if ax != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, N, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aZ == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 1
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if a2 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	Fn4646(m, a4)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a6 + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	l = z
	o = X
	goto l
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(az) < 2 {
		goto s
	}
	m.StepsLeft = b - 1
	O = Fn4533(m, j)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = aC - 1
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aD
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, r, l0+aE, l0)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aG == 0 {
		f = e
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aH == 10 {
		goto t
	}
	t = e
u:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aO
	f = t
h:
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
	S = aV - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S == 0 {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aX&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+ag, ah, l1, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aa != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = 12715888
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, h, H, ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ae - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
w:
	H = G
	goto x
a:
	m.StepsLeft = b
	return 0
r:
	if o&255 != 10 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if aj == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ak = Fn3267(m, J)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if am == 0 {
		goto y
	}
z:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao&6 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ap)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4505(m)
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
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as + 1
	m.StepsLeft = b - 1
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	L = au - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto d
y:
	m.StepsLeft = b - 1
	Fn3270(m, K, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto z
s:
	r = j
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aI != 0 {
		goto A
	}
	P = s + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aN == 0 {
		f = P
		goto h
	}
	t = P
	goto u
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.StepsLeft = b - 1
	aL = Fn3273(m, e, p, 1, int32(uint32(aK)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	n = aL
	goto i
v:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3476(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n == 7 {
		goto l
	}
	if n == 10 {
		goto m
	}
	c = k
	p = n
n:
	switch p - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(p) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if a9 == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ba - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4646(m, bb)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 1
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bf + 56
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aI) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Q = Fn4533(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aM
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3461(m, t, aN, l0)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aQ == 0 {
		l = e
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aR == 10 {
		goto s
	}
	w = e
t:
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aY
	l = w
h:
	bg = *(*int64)(unsafe.Add(a, uint32(u)))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l))) = bg
	o = l
u:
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
	T = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T == 0 {
		goto v
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a6&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, j)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
l:
	d = k
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	p = C
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, aj, l0+ak, l1, l0)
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
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
p:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y + D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if Z == D {
		goto w
	}
	F = 0
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3458(m, g, E+F, l0+aa, l1, l0)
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
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ae - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
j:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	I = ah - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
w:
	F = 16
	goto x
a:
	m.StepsLeft = b
	return 0
q:
	if n != 10 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if ar == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	as = Fn3267(m, L)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if av == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aw - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn4646(m, ax)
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
d:
	m.StepsLeft = b - 1
	h = Fn4505(m)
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
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, h)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto e
r:
	t = i
	goto g
s:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aS != 0 {
		goto y
	}
	R = v + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aX == 0 {
		l = R
		goto h
	}
	w = R
	goto t
y:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.StepsLeft = b - 1
	aV = Fn3273(m, e, u, 2, int32(uint32(aU)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	o = aV
	goto u
v:
	m.StepsLeft = b - 1
	Fn4646(m, j)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3480(m *base.Module, l0 int32, l1 int32) int32 {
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
	if p == 7 {
		goto l
	}
	if p == 10 {
		goto m
	}
	c = l
	r = p
n:
	switch r - 6 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	if uint32(r) <= 2 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aW)+8)) = 1
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if aY == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn4646(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a2 + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ar) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	J = Fn4533(m, j)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	u = av
h:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, u, l0+aw, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = l0 + K
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if ay == 0 {
		goto s
	}
	n = L
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aA == 0 {
		f = e
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aB == 10 {
		goto u
	}
	w = e
v:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	f = w
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aJ == 10 {
		goto w
	}
	q = n
x:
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
	Q = aR - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
l:
	d = l
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		d = C
		goto c
	}
	c = C
	r = D
	goto n
d:
	m.StepsLeft = b - 1
	Fn3458(m, h, l0+W, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
z:
	m.StepsLeft = b - 1
	Fn3270(m, E, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	t = 12715888
	goto d
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+Y, l0+Z, l1, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if F == 0 {
		goto z
	}
	if F != 10 {
		t = s
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X + 8
	goto d
a:
	m.StepsLeft = b
	return 0
q:
	if p != 10 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if ab == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn3267(m, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae&6 == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+af)+8)) = 0
	goto b
e:
	m.StepsLeft = b - 1
	i = Fn4505(m)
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
	Fn3252(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	H = ak - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
r:
	u = j
	goto h
s:
	m.StepsLeft = b - 1
	Fn3270(m, K, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 12715888
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aC != 0 {
		goto A
	}
	N = v + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aH == 0 {
		f = N
		goto i
	}
	w = N
	goto v
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	m.StepsLeft = b - 1
	aF = Fn3273(m, e, n, 8, int32(uint32(aE)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	o = aF
	goto j
w:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aK + 8
	goto x
y:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3486(m *base.Module, l0 int32, l1 int32) int32 {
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
	if p == 7 {
		goto k
	}
	if p == 10 {
		goto l
	}
	c = l
	r = p
m:
	switch r - 6 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	if uint32(r) <= 2 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3460(m)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if as != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3270(m, K, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a3)+8)) = 1
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return a4 + 56
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(ay) < 2 {
		goto q
	}
	m.StepsLeft = b - 1
	N = Fn4533(m, j)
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
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aB - 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aC
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	e = Fn3465(m, u, l0+aD, l0)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	P = l0 + O
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if aF == 0 {
		goto r
	}
	n = P
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aH == 0 {
		f = e
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI == 10 {
		goto t
	}
	w = e
u:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aP
	f = w
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aQ == 10 {
		goto v
	}
	q = n
w:
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if R&65280 == 0 {
		o = f
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	o = f
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto j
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
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a0&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
k:
	d = l
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		d = B
		goto c
	}
	c = B
	r = C
	goto m
e:
	m.StepsLeft = b - 1
	Fn3458(m, h, E, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
y:
	m.StepsLeft = b - 1
	Fn3270(m, F, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = 12715888
	goto e
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn3459(m, c, l0+ab, l0+ac, l1, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if Y == 0 {
		goto z
	}
	E = D
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if G == 0 {
		goto y
	}
	if G != 10 {
		t = s
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aa + 8
	goto e
z:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		E = 12715888
		goto A
	}
a:
	m.StepsLeft = b
	return 0
p:
	if p != 10 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if ae == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn3267(m, H)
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
	if ah == 0 {
		goto B
	}
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj&6 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+8)) = 0
	goto b
f:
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
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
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
	goto d
B:
	m.StepsLeft = b - 1
	Fn3270(m, I, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto C
q:
	u = j
	goto g
r:
	m.StepsLeft = b - 1
	Fn3270(m, O, l0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = 12715888
	goto s
t:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aJ != 0 {
		goto D
	}
	Q = v + 8
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aO == 0 {
		f = Q
		goto h
	}
	w = Q
	goto u
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	m.StepsLeft = b - 1
	aM = Fn3273(m, e, n, 8, int32(uint32(aL)>>31), g+12)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	o = aM
	goto i
v:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	q = aR + 8
	goto w
x:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3498(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, f, c, e, P, ap, aq, p, ar, q, as, at, i, au, u, av int32
	var aw, d, v, ax, ay, az, aA, j, Q, aB, aC, R, S, aD, w, x int32
	var T, aE, U, y, V, r, s, aF, W, aG, aH, X, z, Y, A, B int32
	var Z, aI, aJ, aK, aa, aL, aM, aN, aO, aP, C, aQ, aR, D, ab, aS int32
	var E, aT, ac, aU, aV, ad, F, G, aW, aX, aY, g, aZ, a0, H, a1 int32
	var a2, a3, a4, a5, ae, a6, I, a7, h, J, a8, af, a9, n, ba, K int32
	var bb, bc, L, ag, bd, k, be, bf, bg, bh, bi, bj, bk, bl, N, bm int32
	var ah, o, ai, aj, ak, bn, O, al, bo, t, bp, am, bq, l, br, an int32
	var bs, bt, bu, bv int32
	var bw int64
	_, _ = az, aN
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if P != ar {
		k = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto m
	}
	if q < 0 {
		goto n
	}
	if q&4 == 0 {
		k = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aT&33554431 != 0 {
		goto o
	}
	ac = 0
p:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = aU
	F = ac
q:
	G = ad + e
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aW == 0 {
		k = e
		goto c
	}
	if F == 0 {
		g = G
		goto e
	}
	m.StepsLeft = b - 1
	aX = Fn3489(m, F, G, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	N = aX
r:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	ah = 0
	if base.B2i32(bm == ah)|base.B2i32(N == ah) != 0 {
		goto b
	}
	o = N
s:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ai&65280 == 0 {
		t = o
		goto f
	}
	if ai&255 == 10 {
		goto t
	}
	O = o
u:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bo + 1
	t = O
f:
	bw = *(*int64)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + bp
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(am))) = bw
b:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	an = br - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bt&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, l)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
d:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return bv + 56
c:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	m.StepsLeft = b - 1
	bk = m.T0[bj].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bf, c, bg+bh)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	N = bk
	goto r
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aZ == 0 {
		h = g
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if a0 == 10 {
		goto w
	}
	I = g
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	h = I
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if af&65280 == 0 {
		n = h
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	n = h
h:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = l0 + bc
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if ag&65280 == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = q
	F = as
	goto q
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto b
	}
	o = 12715888
	goto s
n:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(au) {
		goto z
	}
	d = e
	v = P
A:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if ax != 0 {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if ay&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	az = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto B
	}
C:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+204))
	if aI != 0 {
		k = d
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aJ&128 == 0 {
		k = d
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aK != 0 {
		goto D
	}
E:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aN = Fn4539(m, aM, i, c)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aP == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + aR
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if ab&65280 == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aS + 1
	goto b
z:
	m.StepsLeft = b - 1
	u = Fn4378(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if u == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = aw
	goto A
a:
	m.StepsLeft = b
	return 0
B:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Q) {
		goto F
	}
	w = j
G:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(T|aE)<<2)))
	if U == -1 {
		goto j
	}
	y = U + x
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == i {
		A = y
		goto k
	}
	r = y
	s = V
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if base.B2i32(s == 0)|base.B2i32(aF != T) != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W != aG {
		goto l
	}
	m.StepsLeft = b - 1
	aH = Fn10583(m, s+16, i+16, W)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		A = r
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if X == -1 {
		goto j
	}
	z = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != i {
		r = z
		s = Y
		goto H
	}
	A = z
k:
	B = A
I:
	if B != 0 {
		g = B
		goto e
	}
	goto C
F:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&64 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q - 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = aC
K:
	m.StepsLeft = b - 1
	S = Fn4533(m, R)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	w = S
	goto G
J:
	R = j
	goto K
j:
	B = 0
	goto I
D:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
	goto E
o:
	ac = E
	goto p
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a1 != 0 {
		goto L
	}
	ae = H + 8
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a6 == 0 {
		h = ae
		goto g
	}
	I = ae
	goto x
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	m.StepsLeft = b - 1
	a4 = Fn3273(m, g, c, 1, int32(uint32(a3)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	n = a4
	goto h
t:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = aj + 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if bn == 0 {
		t = ak
		goto f
	}
	O = ak
	goto u
v:
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, f, ap, c, e, P, aq, ar, o, as, p, at, au, h, av, u int32
	var aw, ax, d, v, ay, az, aA, aB, i, Q, aC, aD, R, S, aE, w int32
	var x, T, aF, U, y, V, q, r, aG, W, aH, aI, X, z, Y, A int32
	var B, Z, aJ, aK, aL, aM, aN, aO, C, aP, aQ, D, aa, aR, E, aS int32
	var ab, aT, aU, ac, F, G, aV, aW, aX, g, aY, aZ, H, a0, a1, a2 int32
	var a3, a4, ad, a5, I, a6, l, a7, s, a8, J, a9, ba, K, ae, bb int32
	var j, bc, bd, be, bf, bg, bh, bi, bj, L, bk, af, n, ag, ah, ai int32
	var bl, N, aj, bm, t, bn, ak, bo, bp, O, bq, al, br, am, bs, bt int32
	var k, bu, an, bv, bw, bx, by int32
	var bz, bA int64
	_, _ = aA, aM
	ao = m.G0
	f = ao - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + ap
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = aq + ar
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if P != as {
		j = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 16 <= p {
		goto m
	}
	if p < 0 {
		goto n
	}
	if p&4 == 0 {
		j = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aS&33554431 != 0 {
		goto o
	}
	ab = 0
p:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = aT
	F = ab
q:
	G = ac + e
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if aV == 0 {
		j = e
		goto c
	}
	if F == 0 {
		g = G
		goto e
	}
	m.StepsLeft = b - 1
	aW = Fn3489(m, F, G, c, f+12, 0, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	L = aW
r:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	af = 0
	if base.B2i32(bk == af)|base.B2i32(L == af) != 0 {
		goto f
	}
	n = L
s:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ag&65280 == 0 {
		t = n
		goto g
	}
	if ag&255 == 10 {
		goto t
	}
	N = n
u:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
	t = N
g:
	bA = *(*int64)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = l0 + bn
	bo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(ak))) = bA
f:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	O = l0 + bp
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if bq == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	am = br - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = b - 1
	Fn4646(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	an = bu - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bw&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return by + 56
c:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	m.StepsLeft = b - 1
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bd, c, be+bf)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = bi
	goto r
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aY == 0 {
		l = g
		goto h
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aZ == 10 {
		goto w
	}
	I = g
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a6
	l = I
h:
	bz = *(*int64)(unsafe.Add(a, uint32(c)))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l))) = bz
	s = l
y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + ba
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if ae&65280 == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = p
	F = at
	goto q
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto f
	}
	n = 12715888
	goto s
n:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 1073741824 <= uint32(av) {
		goto A
	}
	d = e
	v = P
B:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if ay != 0 {
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if az&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	aA = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto C
	}
D:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+204))
	if aJ != 0 {
		j = d
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if aK&128 == 0 {
		j = d
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	aM = Fn4539(m, aL, h, c)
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
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	if aa&65280 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aR + 1
	goto b
A:
	m.StepsLeft = b - 1
	u = Fn4378(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if u == 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = ax
	goto B
a:
	m.StepsLeft = b
	return 0
C:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(Q) {
		goto E
	}
	w = i
F:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(T|aF)<<2)))
	if U == -1 {
		goto j
	}
	y = U + x
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == h {
		A = y
		goto k
	}
	q = y
	r = V
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(aG != T) != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if W != aH {
		goto l
	}
	m.StepsLeft = b - 1
	aI = Fn10583(m, r+16, h+16, W)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		A = q
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X == -1 {
		goto j
	}
	z = X + x
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != h {
		q = z
		r = Y
		goto G
	}
	A = z
k:
	B = A
H:
	if B != 0 {
		g = B
		goto e
	}
	goto D
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aC&64 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q - 1
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	R = aD
J:
	m.StepsLeft = b - 1
	S = Fn4533(m, R)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = S
	w = S
	goto F
I:
	R = i
	goto J
j:
	B = 0
	goto H
o:
	ab = E
	goto p
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if a0 != 0 {
		goto K
	}
	ad = H + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if a5 == 0 {
		l = ad
		goto h
	}
	I = ad
	goto x
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	a3 = Fn3273(m, g, c, 2, int32(uint32(a2)>>31), f+12)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = a3
	goto y
t:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = ah + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if bl == 0 {
		t = ai
		goto g
	}
	N = ai
	goto u
v:
	m.StepsLeft = b - 1
	Fn4646(m, k)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ag, c, ah, ai, aj, G, ak, H, d, al, f, am, e, t, i int32
	var an, I, J, ao, u, ap, aq, ar, as, at, v, au, w, av, K, aw int32
	var ax, ay, az, j, L, aA, aB, N, O, aC, x, n, y, P, aD, Q int32
	var z, R, o, p, aE, S, aF, aG, T, A, U, B, C, V, aH, aI int32
	var D, aJ, W, aK, aL, k, aM, aN, q, aO, aP, aQ, aR, aS, X, aT int32
	var aU, l, Y, aV, r, aW, aX, aY, aZ, a0, a1, a2, a3, Z, a4, a5 int32
	var h, a6, E, a7, a8, F, aa, a9, g, ba, ab, bb, ac, bc, ad, bd int32
	var ae, af, be int32
	var bf int64
	s = 0
	ag = m.G0
	c = ag - 32
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch aj - 8 {
	case 0:
		H = l0
		goto h
	default:
	case 2:
		goto q
	}
r:
	m.StepsLeft = b - 1
	Fn3488(m, l0, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	l = s
g:
	Y = 12715888
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch aV - 12 {
	case 0:
		goto s
	default:
	case 3:
		h = Y
		goto d
	}
	Z = 0
	m.StepsLeft = b - 1
	Fn4470(m, Z, 8425892, Z)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = Y
d:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a6 == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = l4 + a8
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if aa&65280 == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = ba - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac == 26 {
		goto u
	}
	ae = g
	af = ac
v:
	if af&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, ae)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	l = e
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = ah + ai&-2
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == am {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+36))
	m.StepsLeft = b - 1
	D = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, V, 1, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if D == 0 {
		goto x
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aS != 15 {
		X = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
c:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	l = aT
	goto g
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if ak != 8 {
		goto r
	}
	H = G + 8
	goto h
w:
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 16 <= t {
		goto y
	}
	if 0 < t {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(L) {
		goto z
	}
	x = j
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	P = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y+(P|aD)<<2)))
	if Q == -1 {
		goto k
	}
	z = Q + y
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if R == n {
		B = z
		goto l
	}
	o = z
	p = R
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(aE != P) != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != aF {
		goto m
	}
	m.StepsLeft = b - 1
	aG = Fn10583(m, p+16, n+16, S)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		B = o
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if T == -1 {
		goto k
	}
	A = T + y
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U != n {
		o = A
		p = U
		goto B
	}
	B = A
l:
	C = B
C:
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	goto b
y:
	i = t + d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if an == 0 {
		goto f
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
	if I&128 == 0 {
		goto D
	}
E:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au == 8 {
		goto F
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ax&128 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn3236(m, e, 8395837)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto b
D:
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	if J == 0 {
		goto I
	}
	u = J
J:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if u == ap {
		goto K
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aq&8 == 0 {
		goto L
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+32))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	at = Fn4392(m, as, u)
	a = m.M
	b = m.StepsLeft
	v = at
n:
	if v != 0 {
		goto b
	}
	goto E
I:
	m.StepsLeft = b - 1
	ao = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	u = ao
	goto J
K:
	v = 1
	goto n
L:
	v = 0
	goto n
F:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if K&65280 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	goto b
G:
	m.StepsLeft = b - 1
	Fn3234(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		goto H
	}
a:
	m.StepsLeft = b
	return
z:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aA&64 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = L - 1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	N = aB
N:
	m.StepsLeft = b - 1
	O = Fn4533(m, N)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O
	x = O
	goto A
M:
	N = j
	goto N
k:
	C = 0
	goto C
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	goto c
x:
	W = c + 16
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	m.StepsLeft = b - 1
	k = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, V, 1, f, W)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if k == W {
		goto O
	}
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	if aR == 0 {
		X = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 15
	goto c
O:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aN != 10 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if aO != 1 {
		goto c
	}
	bf = *(*int64)(unsafe.Add(a, uint32(q)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(k))) = bf
	m.StepsLeft = b - 1
	Fn4974(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
s:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aW&1 == 0 {
		goto o
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aX == 10 {
		goto o
	}
	m.StepsLeft = b - 1
	aY = Fn3551(m, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	h = aY
	goto d
o:
	if l == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if a0&33554431 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	a1 = Fn3584(m, l, r, l2, c+12, l4)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = a1
	goto d
p:
	m.StepsLeft = b - 1
	Fn3552(m, r, l2, c+12)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = r
	goto d
t:
	m.StepsLeft = b - 1
	Fn4646(m, g)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto e
u:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if bc&2 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = ad
	af = bd
	goto v
}
func Fn3639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, j, X, k, Y, Z, e, f, s, aa, t, ab, u, v, ac, w int32
	var ad, ae, x, af, ag, y, ah, ai, z, h, aj, A, o, ak, B, al int32
	var C, am, an, D, E, ao, ap, aq, l, ar, as, c, at, n, au, av int32
	var aw, ax, d, F, ay, G, az, H, aA, aB, I, J, aC, K, aD, L int32
	var aE, aF, N, O, i, aG, P, p, aH, Q, aI, aJ, aK, R, aL, aM int32
	var S, aN, aO, aP, T, q, aQ, aR, r, aS, U, aT, V, aU, aV, aW int32
	var aX, g int32
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Y != 6 {
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = v + s
	m.StepsLeft = b - 1
	h = Fn4978(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	A = h + 16
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = ak + 1
	if B != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah&ai&512 | 22
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + al
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 262
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&64 != 0 {
		g = l1
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	D = an - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D == 0 {
		goto e
	}
	g = l1
b:
	m.StepsLeft = b
	return g + 28
e:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if E != 6 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ar&64 != 0 {
		c = l
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = as + 1
	c = l
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if at == 6 {
		goto r
	}
	m.StepsLeft = b - 1
	aw = Fn4671(m, j)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J == 0 {
		goto t
	}
	O = J + F
	m.StepsLeft = b - 1
	i = Fn4978(m, O&-8+24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	P = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto u
	}
v:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = aH + 1
	if Q != 0 {
		goto w
	}
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aK
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aI&aJ&512 | 22
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&64 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	T = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto c
	}
	q = d
i:
	m.StepsLeft = b - 1
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aS == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn4646(m, aU)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
j:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aW
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + aa
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ab&64 != 0 {
		goto y
	}
	u = 262
z:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	g = l1
	goto b
y:
	u = 6
	goto z
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ad&64 != 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
	x = 262
B:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if af&64 != 0 {
		g = l1
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ag - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		g = l1
		goto b
	}
	goto e
A:
	x = 6
	goto B
a:
	m.StepsLeft = b
	return 0
m:
	base.MemoryCopy(m, A, f+16, o)
	goto n
o:
	base.MemoryCopy(m, o+A, e+16, B)
	goto p
q:
	if E == 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	ap = Fn4671(m, k)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = ap
	goto f
C:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto D
r:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if au&64 != 0 {
		d = n
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	d = n
	goto g
s:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ay
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if az&64 != 0 {
		goto E
	}
	H = 262
F:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aA&64 != 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aB - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		q = c
		goto i
	}
	goto c
E:
	H = 6
	goto F
t:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + aC
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD&64 != 0 {
		goto G
	}
	L = 262
H:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = L
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aE&64 != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		q = d
		goto i
	}
	goto c
G:
	L = 6
	goto H
u:
	base.MemoryCopy(m, P, c+16, p)
	goto v
w:
	base.MemoryCopy(m, P+p, d+16, Q)
	goto x
}
func Fn3704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, f, ab, n, v, ac, F, ad, e, G, H, ae, o, af, ag, ah int32
	var w, ai, I, aj, J, ak, al, h, am, K, an, ao, x, ap, L, aq int32
	var c, ar, i, as, g, y, z, at, t, N, p, au, A, B, O, P int32
	var k, u, av, aw, Q, l, ax, ay, az, q, C, aA, aB, aC, aD, aE int32
	var R, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, aO, s, aP, aQ, aR int32
	var aS, aT, aU, S, aV, T, aW, aX, j, U, aY, aZ, a0, a1, a2, D int32
	var a3, V, a4, W, a5, a6, a7, X int32
	var a8, a9 int64
	var d, Y, E, Z float64
	_, _ = aL, a0
	aa = m.G0
	f = aa - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ab
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ac&1 != 0 {
		goto k
	}
	if v != 10 {
		c = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	K = am - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K == 0 {
		goto l
	}
	x = h + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if ap == 0 {
		c = x
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
	c = x
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch as - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	Fn3718(m, i)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aU == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aV - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = l0 + a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if a3 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	Fn4646(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = a7 + 28
t:
	m.G0 = f + 32
	m.StepsLeft = b
	return X
k:
	if v == 12 {
		goto u
	}
	e = n
	G = v
v:
	if G&255 == 10 {
		goto w
	}
	m.StepsLeft = b - 1
	o = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 111669149698
	a8 = *(*int64)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = o
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if ai == 0 {
		c = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aj - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		c = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = e
	goto b
u:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	e = F
	G = ad
	goto v
w:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	goto x
a:
	m.StepsLeft = b
	return 0
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a9
	m.StepsLeft = b - 1
	Fn4974(m, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = f + 16
	goto b
h:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	m.StepsLeft = b - 1
	a0 = Fn4553(m, aZ, U, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	U = j
	goto h
s:
	m.StepsLeft = b - 1
	Fn3261(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	j = aS
	goto c
o:
	j = 1
	goto c
n:
	j = 0
	goto c
q:
	d = *(*float64)(unsafe.Add(a, uint32(i)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto y
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto z
	}
	s = base.I32_trunc_sat_f64_s(d)
i:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(s)) != 0 {
		j = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn4657(m, d)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	j = s
	goto c
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	m.StepsLeft = b - 1
	aL = Fn4537(m, aK, r, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto f
m:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	if aD != 0 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, _consts[84]))
	r = aI
	goto e
p:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	j = ay
	goto c
r:
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < y {
		r = g
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y <= 47 {
		goto D
	}
E:
	t = g + 16
	N = f + 12
	p = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = base.B2i32(au == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(t+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		l = p
		goto d
	}
	O = z - A
	P = 10
	if base.B2i32(P < O)|base.B2i32(O == P)&base.B2i32(51 <= B) != 0 {
		l = p
		goto d
	}
	k = B - 48
	u = A + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = k
	if z == u {
		goto G
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	Q = (aw - 48) & 255
	if 9 < uint32(Q) {
		l = p
		goto d
	}
	k = k*10 + Q
	u = u + 1
	goto F
D:
	if y != 45 {
		r = g
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((at-58)&255) < 246 {
		r = g
		goto e
	}
	goto E
H:
	if l == 0 {
		r = g
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = ax
	goto h
d:
	goto H
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if av == 45 {
		goto I
	}
	if k < 0 {
		l = p
		goto d
	}
J:
	l = 1
	goto d
I:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0 - k
	goto J
A:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
	goto B
C:
	if C&65280 == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	R = aE - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R != 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
j:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = aH
	goto t
y:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = 0
	goto i
z:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Y = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), Y)), d)
	if base.F64_lt(E, float64(0)) != 0 {
		goto K
	}
	Z = E
L:
	s = base.I32_trunc_sat_f64_u(Z)
	goto i
K:
	Z = base.F64_add(base.F64_ceil(E), Y)
	goto L
}
func Fn3708(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, g, Y, o, v, Z, E, aa, e, F, G, ab, p, ac, ad, ae int32
	var w, af, H, ag, I, ah, ai, i, aj, J, ak, al, x, am, K, an int32
	var c, ao, f, ap, h, y, z, aq, t, L, q, ar, A, B, N, O int32
	var k, u, as, at, P, l, au, av, aw, ax, r, C, ay, az, aA, aB int32
	var aC, Q, aD, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, aO, n int32
	var aP, aQ, aR, aS, aT, aU, R, aV, S, aW, aX, j, T, aY, aZ, a0 int32
	var a1, a2, U int32
	var a3, a4 int64
	var d, V, D, W float64
	_, _ = aR, a0
	X = m.G0
	g = X - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + Y
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Z&1 != 0 {
		goto j
	}
	if v != 10 {
		c = o
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	J = aj - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J == 0 {
		goto k
	}
	x = i + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if am == 0 {
		c = x
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = an + 1
	c = x
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + ao
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch ap {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	default:
	case 9:
		goto t
	case 10:
		goto u
	}
	m.StepsLeft = b - 1
	Fn3718(m, f)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aU == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aV - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = a2 + 28
v:
	m.G0 = g + 32
	m.StepsLeft = b
	return U
j:
	if v == 12 {
		goto w
	}
	e = o
	F = v
x:
	if F&255 == 10 {
		goto y
	}
	m.StepsLeft = b - 1
	p = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 111669149698
	a3 = *(*int64)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = p
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if af == 0 {
		c = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ag - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		c = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = e
	goto b
w:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	e = E
	F = aa
	goto x
y:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
	goto z
a:
	m.StepsLeft = b
	return 0
k:
	a4 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a4
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = g + 16
	goto b
g:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	m.StepsLeft = b - 1
	a0 = Fn4553(m, aZ, T, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	T = j
	goto g
d:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	m.StepsLeft = b - 1
	aR = Fn4537(m, aQ, n, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[84]))
	n = aO
	goto d
t:
	m.StepsLeft = b - 1
	Fn3261(m, f)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	j = aM
	goto c
p:
	j = 1
	goto c
o:
	j = 0
	goto c
r:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto A
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto B
	}
	s = base.I32_trunc_sat_f64_s(d)
h:
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09))|base.F64_eq(d, base.F64_convert_i32_s(s)) != 0 {
		j = s
		goto c
	}
	m.StepsLeft = b - 1
	Fn4657(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = s
	goto c
n:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C&65280 != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	if aB != 0 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[84]))
	n = aG
	goto d
u:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aw + 8
	goto l
q:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	j = av
	goto c
s:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < y {
		n = h
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if y <= 47 {
		goto F
	}
G:
	t = h + 16
	L = g + 12
	q = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	A = base.B2i32(ar == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(t+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		l = q
		goto e
	}
	N = z - A
	O = 10
	if base.B2i32(O < N)|base.B2i32(N == O)&base.B2i32(51 <= B) != 0 {
		l = q
		goto e
	}
	k = B - 48
	u = A + 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	if z == u {
		goto I
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	P = (at - 48) & 255
	if 9 < uint32(P) {
		l = q
		goto e
	}
	k = k*10 + P
	u = u + 1
	goto H
F:
	if y != 45 {
		n = h
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((aq-58)&255) < 246 {
		n = h
		goto d
	}
	goto G
J:
	if l == 0 {
		n = h
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = au
	goto g
e:
	goto J
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if as == 45 {
		goto K
	}
	if k < 0 {
		l = q
		goto e
	}
L:
	l = 1
	goto e
K:
	if k-1 < 0 {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0 - k
	goto L
C:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
	goto D
E:
	if C&65280 == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = aC - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = aF
	goto v
A:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = 0
	goto h
B:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	V = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), V)), d)
	if base.F64_lt(D, float64(0)) != 0 {
		goto M
	}
	W = D
N:
	s = base.I32_trunc_sat_f64_u(W)
	goto h
M:
	W = base.F64_add(base.F64_ceil(D), V)
	goto N
}
func Fn3772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, i, az, g, O, aA, j, aB, aC, u, aD, v, aE int32
	var aF, d, P, Q, aG, w, aH, aI, R, S, x, T, U, V, aJ, l int32
	var aK, e, W, aL, aM, n, o, aN, aO, y, aP, X, z, A, B, Y int32
	var Z, aa, C, ab, D, aQ, E, F, ac, aR, ad, G, ae, p, q, aS int32
	var af, aT, aU, ag, H, ah, I, r, aV, aW, ai, aj, aX, h, ak, al int32
	var am, aY, J, an, aZ, s, a0, ao, a1, a2, a3, a4, a5, a6, c, a7 int32
	var a8, ap, aq, ar, a9, K, as, ba, t, bb, at, bc, bd, k, au, be int32
	var bf, L, N, bg, av, bh, bi int32
	var bj, bk, bl int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = ax + ay&-2
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if aw != az {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 16 <= g {
		ai = g
		goto e
	}
	if 0 < g {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if l == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	if g != -1 {
		goto n
	}
	E = l
o:
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(F+(ac|aR)<<2)))
	if ad == -1 {
		goto f
	}
	G = ad + F
	ae = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ae == e {
		I = G
		goto g
	}
	p = G
	q = ae
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(aS != ac) != 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if af != aT {
		goto h
	}
	m.StepsLeft = b - 1
	aU = Fn10583(m, q+16, e+16, af)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		I = p
		goto g
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == -1 {
		goto f
	}
	H = ag + F
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ah != e {
		p = H
		q = ah
		goto p
	}
	I = H
g:
	r = I
q:
	if r == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aW - r - 2
	h = r
d:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak&65280 == 0 {
		s = h
		goto i
	}
	if ak&255 == 10 {
		goto r
	}
	J = h
s:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
	s = J
i:
	bj = *(*int64)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = l0 + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(ao))) = bj
	m.StepsLeft = b
	return l1 + 28
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	m.StepsLeft = b - 1
	c = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, a3, 0, i, l0+a4)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != l0+a8 {
		goto t
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bd != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if au == 1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au - 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if av&65280 == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
b:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bi + 28
e:
	aj = ai + f
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if aX == 0 {
		goto a
	}
	h = aj
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g&2 != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(O)))
		ai = aJ
		goto e
	}
	if g&8 == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+36))
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+60))
	u = (aB+aC)<<4 + 48
	aD = *(*int32)(unsafe.Add(a, _consts[85]))
	v = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(aD-v) < uint32(u) {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = v + u
	d = v
	P = 776
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + aG
	w = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if w&1 != 0 {
		goto x
	}
	R = w
y:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = R
	*(*int32)(unsafe.Add(a, _consts[87])) = d
	S = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if S != 0 {
		goto z
	}
A:
	V = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	m.StepsLeft = b
	return V | 1
v:
	m.StepsLeft = b - 1
	aE = Fn3225(m, u)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		d = aE
		P = 262920
		goto w
	}
j:
	m.StepsLeft = b
	return 0
x:
	aH = *(*int32)(unsafe.Add(a, _consts[75]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+w)))
	R = aI
	goto y
z:
	x = d + 56
	T = S
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	U = T - 1
	if U != 0 {
		x = x + 16
		T = U
		goto B
	}
	goto A
n:
	W = -2 - g
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aL*24) <= uint32(W) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = aM + W
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if o == e {
		h = n
		goto d
	}
	if o == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN != aO {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != aP {
		goto c
	}
	X = 16
	z = 0
	if y == z {
		D = z
		goto k
	}
	A = o + X
	B = e + X
	Y = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Z == aa {
		goto D
	}
	D = Z - aa
k:
	if D == 0 {
		h = n
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	E = aQ
	goto o
D:
	C = 1
	ab = Y - C
	if ab != 0 {
		A = A + C
		B = B + C
		Y = ab
		goto C
	}
	D = z
	goto k
f:
	r = 0
	goto q
r:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	am = al + 8
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if aY == 0 {
		s = am
		goto i
	}
	J = am
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap&65280 == 0 {
		t = c
		goto l
	}
	if ap&255 == 10 {
		goto E
	}
	K = c
F:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ba + 1
	t = K
l:
	bk = *(*int64)(unsafe.Add(a, uint32(t)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(at))) = bk
	goto b
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aq + 8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+17)))
	if a9 == 0 {
		t = ar
		goto l
	}
	K = ar
	goto F
u:
	bl = *(*int64)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(c))) = bl
	m.StepsLeft = b - 1
	Fn4974(m, k)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn3969(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, o, aw, j, r, ax, f, ay, d, y, z, az, s, O, p, aA int32
	var A, B, P, Q, k, t, aB, aC, R, l, aD, S, q, aE, aF, aG int32
	var T, aH, U, aI, V, W, u, aJ, aK, C, aL, aM, aN, X, aO, aP int32
	var D, E, aQ, Y, F, Z, v, w, aR, aa, aS, aT, ab, G, ac, H int32
	var ad, h, ae, aU, I, af, aV, aW, n, aX, J, aY, ag, aZ, ah, a0 int32
	var a1, ai, a2, aj, ak, a3, al, a4, e, a5, a6, a7, am, an, K, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, g int32
	var i, bo, L, bp, ao, bq, ap, br, bs, bt, bu, aq, bv, ar, as, bw int32
	var at, bx, x, by, bz, c int32
	var N, bA, au float64
	_ = aO
	av = m.G0
	o = av - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + aw
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ax == 7 {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bj&1 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	bm = Fn3968(m, r, j, l0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	i = bm
f:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + bo
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if bp == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bq - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	if ap != 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn4646(m, br)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
m:
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	if bt != 0 {
		goto u
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq != 18 {
		goto v
	}
	if i != 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bw == 1 {
		x = as
		goto g
	}
	c = as
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return c
g:
	m.StepsLeft = b - 1
	by = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	c = by
	goto a
c:
	i = g ^ 1
	goto f
e:
	g = 1
	goto c
s:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch ay - 4 {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
	m.StepsLeft = b - 1
	aL = Fn3966(m, f, j, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	if aN == 0 {
		h = aL
		goto i
	}
	i = 0
	goto f
i:
	ae = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aU&ae == 0 {
		goto z
	}
	if h == 0 {
		i = ae
		goto f
	}
	e = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch a5 - 3 {
	case 0:
		goto e
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	default:
	}
I:
	g = 0
	goto c
h:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		goto J
	}
	D = X
K:
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E+(aQ|D)<<2)))
	if Y == -1 {
		goto n
	}
	F = Y + E
	Z = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if Z == d {
		H = F
		goto o
	}
	v = F
	w = Z
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if base.B2i32(w == 0)|base.B2i32(aR != D) != 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa != aS {
		goto p
	}
	m.StepsLeft = b - 1
	aT = Fn10583(m, w+16, d+16, aa)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		H = v
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ab == -1 {
		goto n
	}
	G = ab + E
	ac = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ac != d {
		v = G
		w = ac
		goto L
	}
	H = G
o:
	ad = H
M:
	h = ad
	goto i
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aE&4 != 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = U + (aI|q)<<2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == -1 {
		goto j
	}
	u = W + U
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if q == aJ {
		goto P
	}
Q:
	V = u + 12
	goto O
x:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	q = S
	goto q
y:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < y {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y <= 47 {
		goto R
	}
S:
	s = d + 16
	O = o + 12
	p = 0
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	A = base.B2i32(aA == 45)
	B = int32(*(*int8)(unsafe.Add(a, uint32(s+A))))
	if base.B2i32(B == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		l = p
		goto d
	}
	P = z - A
	Q = 10
	if base.B2i32(Q < P)|base.B2i32(P == Q)&base.B2i32(51 <= B) != 0 {
		l = p
		goto d
	}
	k = B - 48
	t = A + 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = k
	if z == t {
		goto U
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	R = (aC - 48) & 255
	if 9 < uint32(R) {
		l = p
		goto d
	}
	k = k*10 + R
	t = t + 1
	goto T
R:
	if y != 45 {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((az-58)&255) < 246 {
		goto h
	}
	goto S
V:
	if l == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = aD
	goto q
d:
	goto V
U:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB == 45 {
		goto W
	}
	if k < 0 {
		l = p
		goto d
	}
X:
	l = 1
	goto d
W:
	if k-1 < 0 {
		l = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - k
	goto X
Y:
	h = C
	goto i
k:
	goto Y
j:
	C = 0
	goto k
N:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(aF) <= uint32(q) {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = aG + q<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aH != 0 {
		C = T
		goto k
	}
	goto j
P:
	aK = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aK == 0 {
		C = u
		goto k
	}
	goto Q
b:
	m.StepsLeft = b
	return 0
J:
	m.StepsLeft = b - 1
	aO = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = aP
	goto K
n:
	ad = 0
	goto M
z:
	I = 0
	if h == I {
		n = I
		goto l
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if uint32(af) < 2 {
		n = I
		goto l
	}
	if af != 10 {
		n = 1
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	n = base.B2i32(aW != 1)
l:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if aY == 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	Fn4646(m, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai != 18 {
		goto Z
	}
	if n != 0 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a3 != 1 {
		c = ak
		goto a
	}
	x = ak
	goto g
ab:
	if n == 0 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a4 == 1 {
		x = al
		goto g
	}
	c = al
	goto a
Z:
	if ai == 34 {
		goto ab
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto ad
	}
	aj = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+a2)+8)) = aj
	c = l1 + 28
	goto a
ad:
	aj = 3
	goto ae
aa:
	c = l1 + 56
	goto a
ac:
	c = l1 + 56
	goto a
H:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bi + 8
	goto A
G:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	g = base.B2i32(bh != 0)
	goto c
F:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if bd == 17 {
		goto e
	}
	m.StepsLeft = b - 1
	be = Fn4686(m, e)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	g = be
	goto c
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	g = base.B2i32(ba != 0)
	goto c
D:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if 1 < uint32(an) {
		goto e
	}
	K = 0
	if an == K {
		g = K
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if a8 == 48 {
		g = K
		goto c
	}
	goto e
C:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(N, N) != 0 {
		goto af
	}
	au = N
ag:
	if base.F64_ne(au, float64(0)) != 0 {
		goto e
	}
	goto I
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	g = base.B2i32(a6 != 0)
	goto c
af:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	bA = *(*float64)(unsafe.Add(a, uint32(e)))
	au = bA
	goto ag
t:
	m.StepsLeft = b - 1
	bk = Fn3967(m, r, j, l0)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	i = bk
	goto f
u:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bu
	goto a
ah:
	if i == 0 {
		goto ai
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bx != 1 {
		c = at
		goto a
	}
	x = at
	goto g
v:
	if aq == 34 {
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto aj
	}
	ar = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+bv)+8)) = ar
	c = l1 + 28
	goto a
aj:
	ar = 3
	goto ak
w:
	c = l1 + 56
	goto a
ai:
	c = l1 + 56
	goto a
}
func Fn4010(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, l, v, w, x, V, W, c, p, y, X, d, z, A, Y, f int32
	var Z, aa, B, i, C, ab, D, ac, h, ad, E, ae, af, ag, ah, q int32
	var ai, aj, ak, r, al, am, an, ao, ap, aq, ar, as, F, at, g, au int32
	var av, G, j, H, aw, I, ax, s, k, J, ay, az, aA, K, aB, aC int32
	var aD, aE, n, aF, aG, L, aH, aI, aJ, aK, N, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, O, aT, P, Q, aU, R, t, aV, aW, aX, aY, S, o int32
	var aZ, a0, a1, a2, T, a3, u, a4, a5, a6, e int32
	var a7, a8, a9, ba int64
	_ = ao
	U = m.G0
	l = U - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x == 0 {
		goto j
	}
	c = w
	p = x
k:
	if p&255 == 10 {
		goto l
	}
	d = c
	z = p
m:
	switch z&255 - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P == 10 {
		goto p
	}
	R = d
	t = P
q:
	switch t {
	case 0:
		S = 8510066
		goto e
	default:
	case 2:
		goto r
	case 3:
		goto s
	case 8:
		goto t
	}
	m.StepsLeft = b - 1
	aY = Fn667(m, t)
	a = m.M
	b = m.StepsLeft
	o = aY
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8497988, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a0)+8)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+12)) = -1
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a2 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a3 != 1 {
		e = T
		goto b
	}
	u = T
f:
	m.StepsLeft = b - 1
	a4 = Fn3293(m, l0, u)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = a4
b:
	m.G0 = l + 16
	m.StepsLeft = b
	return e
j:
	m.StepsLeft = b - 1
	Fn3270(m, v, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		W = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
		c = 12715888
		p = W
		goto k
	}
a:
	m.StepsLeft = b
	return 0
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = a6
	goto b
o:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(r)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+256))
	if am == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	aQ = Fn3746(m, d, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	if aS != 0 {
		goto c
	}
	if aQ != 0 {
		goto v
	}
	e = l1 + 28
	goto b
n:
	if c != d {
		goto w
	}
	m.StepsLeft = b - 1
	f = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	a7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a7
	B = f
	i = f + 8
	C = 2
x:
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	a8 = *(*int64)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(D))) = a8
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ad) < 2 {
		goto y
	}
	m.StepsLeft = b - 1
	E = Fn4533(m, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if af&64 != 0 {
		q = E
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	q = ah
g:
	m.StepsLeft = b - 1
	ai = Fn4529(m, q, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ak)+12)) = ai
	e = l1 + 28
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	d = y + 8
	z = X
	goto m
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	B = A
	i = d
	C = Y + 1
	goto x
y:
	q = h
	goto g
u:
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(an) < 1073741824 {
		goto h
	}
	m.StepsLeft = b - 1
	ao = Fn4378(m, r)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	if aq == 0 {
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar&6 == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+as)+8)) = 0
	goto c
h:
	if c != d {
		goto z
	}
	m.StepsLeft = b - 1
	g = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a9
	G = g
	j = g + 8
	H = 2
A:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	ba = *(*int64)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(I))) = ba
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if k == 0 {
		n = s
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(J) < 2 {
		n = s
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ay&64 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J - 1
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+24))
	K = aA
C:
	m.StepsLeft = b - 1
	aB = Fn4533(m, K)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aD)+24)) = aB
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aE
i:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	m.StepsLeft = b - 1
	L = m.T0[aG].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if aI == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aM = Fn4529(m, L, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aO)+12)) = aM
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aP + 28
	goto b
z:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	G = F
	j = d
	H = at + 1
	goto A
B:
	K = k
	goto C
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aJ)+12)) = -1
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	if aK != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aL == 1 {
		u = N
		goto f
	}
	e = N
	goto b
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aT == 1 {
		u = O
		goto f
	}
	e = O
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	t = aU
	goto q
e:
	o = S
	goto d
s:
	S = 8535465
	goto e
r:
	o = 8542427
	goto d
t:
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	o = aX + 16
	goto d
}
func Fn4025(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, f, c, d, af, o, ag, ah, w, x, ai, aj, y, ak, al, am int32
	var z, h, an, p, l, i, ao, ap, A, aq, ar, B, q, C, as, D int32
	var j, E, F, G, H, I, J, K, L, N, at, au, O, r, P, Q int32
	var s, av, aw, R, ax, ay, az, aA, aB, S, k, T, aC, U, aD, V int32
	var aE, aF, W, t, aG, aH, aI, e, u, aJ, aK, aL, X, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, g, aZ, Y, a0, Z, a1 int32
	var aa, a2, ab, ac, a3, a4, v, a5, ad, n int32
	var a6 int64
	_, _, _, _, _ = aI, aN, aP, aT, aV
	ae = m.G0
	f = ae - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&536872960 == 0 {
		goto e
	}
	if o&2048 != 0 {
		goto j
	}
	w = o
k:
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if x|base.B2i32(w&536870912 == 0) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3249(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	y = aj
m:
	if y == 0 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak&6 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if S != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if t&134479872 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = c
b:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aY == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if Z == 26 {
		goto u
	}
	ab = g
	ac = Z
v:
	if ac&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a4 != 0 {
		goto w
	}
	n = l1 + 28
d:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
e:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if am == 2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[87])) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	m.T0[ay].(func(*base.Module, int32, int32))(m, c, f)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aA == 1 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[87])) = l0
	goto p
j:
	m.StepsLeft = b - 1
	Fn3247(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
		w = ah
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	y = x
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 0
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	z = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(an) < uint32(h) {
		goto A
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if au&1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + h*28
f:
	O = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(h) < uint32(O) {
		goto B
	}
C:
	s = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if s&1 != 0 {
		goto D
	}
	R = s
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int32)(unsafe.Add(a, _consts[87])) = c
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	n = ax | 1
	goto d
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	if ao&1 == 0 {
		goto F
	}
G:
	A = p << 4
	aq = *(*int32)(unsafe.Add(a, uint32(l)+44))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+60))
	B = aq + ar
	if i == B {
		goto H
	}
	j = c + A
	E = 0
	F = i - p
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = j + (B-i)<<4
	H = 40
	I = j + H
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(G+H))) = J
	K = 32
	a6 = *(*int64)(unsafe.Add(a, uint32(j+K)))
	*(*int64)(unsafe.Add(a, uint32(G+K))) = a6
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	L = E | J
	N = F + 1
	if N != 0 {
		j = j - 16
		E = L
		F = N
		goto I
	}
	if L&65280 == 0 {
		goto g
	}
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at | 524288
g:
	goto f
F:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + i*28
	goto G
H:
	q = c + A + 41
	C = i - p
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as != 0 {
		goto J
	}
	D = C + 1
	if D != 0 {
		q = q - 16
		C = D
		goto K
	}
	goto g
B:
	r = h<<4 + c + 56
	P = h - O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	Q = P + 1
	if Q != 0 {
		r = r + 16
		P = Q
		goto L
	}
	goto C
D:
	av = *(*int32)(unsafe.Add(a, _consts[75]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+s)))
	R = aw
	goto E
y:
	m.StepsLeft = b - 1
	Fn3279(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto z
q:
	k = c + 48
	T = S
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if aC == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aD - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	W = T - 1
	if W != 0 {
		k = k + 16
		T = W
		goto M
	}
	goto r
s:
	if t&134217728 != 0 {
		goto N
	}
O:
	if t&262144 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	goto b
N:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3287(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto O
P:
	aI = 12716200
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, _consts[86])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, _consts[85])) = aK
	*(*int32)(unsafe.Add(a, _consts[89])) = u
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = aL - e
	if X == 16384 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[90]))
	if 31 < uint32(aR) {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[91]))
	if X == aS {
		aT = 12717308
		aU = *(*int32)(unsafe.Add(a, _consts[92]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
		*(*int32)(unsafe.Add(a, _consts[92])) = e
		aV = 12717312
		aW = *(*int32)(unsafe.Add(a, _consts[90]))
		*(*int32)(unsafe.Add(a, _consts[90])) = aW + 1
		goto b
	}
i:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
Q:
	aM = *(*int32)(unsafe.Add(a, _consts[93]))
	if 31 < uint32(aM) {
		goto i
	}
	aN = 12717316
	aO = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	*(*int32)(unsafe.Add(a, _consts[94])) = e
	aP = 12717320
	aQ = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, _consts[93])) = aQ + 1
	goto b
t:
	m.StepsLeft = b - 1
	Fn4646(m, g)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if a1&2 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aa
	ac = a2
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+24)))
	if a5 == 149 {
		n = v
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = v
	ad = 12716576
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	n = ad
	goto d
}
func Fn4165(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if n&1 != 0 {
		goto i
	}
	o = n
j:
	if o != 0 {
		p = o
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w)+76))
	m.StepsLeft = b - 1
	k = Fn4533(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if y&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = k
	p = k
h:
	c = l0 + Z
	af = *(*int32)(unsafe.Add(a, uint32(p)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = af + z&-8
	if z&1 != 0 {
		goto l
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aP == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	T = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if U == 26 {
		goto n
	}
	W = i
	X = U
o:
	if X&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, W)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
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
b:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aX + 28
i:
	aa = *(*int32)(unsafe.Add(a, _consts[75]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+n)))
	o = ab
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	ae = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(ae+y))) = k
	p = k
	goto h
l:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ag != 10 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aC == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	L = aD - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 26 {
		goto r
	}
	P = h
	Q = N
s:
	if Q&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, P)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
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
	S = aM - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn4646(m, aN)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
p:
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if l == 0 {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l&6 != 0 {
		goto u
	}
	if l == 1 {
		f = j
		goto c
	}
	r = l0 + j
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if A != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn3722(m, j, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = 12715888
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	if B&65280 != 0 {
		goto w
	}
x:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ap&6 == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ar == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	D = as - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn4646(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
f:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if av == E {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F == 0 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == 26 {
		goto z
	}
	I = g
	J = G
A:
	if J&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4630(m, I)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto b
t:
	aY = *(*int64)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aY
	goto f
u:
	if l == 2 {
		goto B
	}
	q = l0 + j
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aj != 10 {
		f = q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	f = ak + 8
	goto c
B:
	f = l0 + j
	goto c
C:
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	f = am + 8
	goto c
v:
	if A == 10 {
		goto C
	}
	f = r
	goto c
w:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
	goto x
y:
	m.StepsLeft = b - 1
	Fn4646(m, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto g
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ay&2 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	J = az
	goto A
q:
	m.StepsLeft = b - 1
	Fn4646(m, h)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto e
r:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aF&2 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = O
	Q = aG
	goto s
m:
	m.StepsLeft = b - 1
	Fn4646(m, i)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
n:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if aS&2 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = V
	X = aT
	goto o
}
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, h, aA, d, aB, f, t, g, J, aC, aD, u, v, aE, K, w int32
	var L, k, l, aF, N, aG, aH, O, x, P, y, n, aI, Q, aJ, R int32
	var aK, aL, S, aM, T, U, aN, V, aO, aP, o, aQ, aR, aS, W, aT int32
	var X, aU, Y, Z, p, aV, aW, i, aa, aX, ab, ac, aY, ad, aZ, j int32
	var z, ae, a0, af, A, ag, q, r, a1, ah, a2, a3, ai, B, aj, C int32
	var s, ak, a4, al, am, a5, an, a6, a7, ao, D, E, F, a8, ap, a9 int32
	var aq, ba, bb, bc, G, bd, ar, be, as, bf, bg, bh, at, au, bi, bj int32
	var H, bk, I, bl, av, bm, aw, bn, bo, bp, ax, ay, bq, br, bs, e int32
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
	if t == 6 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aP != 0 {
		goto s
	}
	if uint32(t) <= 2 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = ao
	E = a7 * 24
	F = ao + 20
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto f
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if a8 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a9&64 != 0 {
		goto v
	}
	aq = 262
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	m.StepsLeft = b - 1
	ba = Fn4702(m, f, h)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	if ba != 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = l0 + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bd == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = be - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	Fn4646(m, bf)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
h:
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	if bh != 0 {
		goto i
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at == 18 {
		goto x
	}
	if at == 34 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bj)+8)) = 3
	c = l1 + 28
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	bt = Fn3293(m, l0, e)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	c = bt
	goto a
r:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if J == 0 {
		goto z
	}
	u = J
A:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(v+(aE|u)<<2)))
	if K == -1 {
		goto j
	}
	w = K + v
	L = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if L == g {
		y = w
		goto k
	}
	k = w
	l = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(aF != u) != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N != aG {
		goto l
	}
	m.StepsLeft = b - 1
	aH = Fn10583(m, l+16, g+16, N)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		y = k
		goto k
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O == -1 {
		goto j
	}
	x = O + v
	P = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if P != g {
		k = x
		l = P
		goto B
	}
	y = x
k:
	n = y
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aI == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4930(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S != 18 {
		goto D
	}
	if n != 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aN != 1 {
		c = U
		goto a
	}
	e = U
	goto b
z:
	m.StepsLeft = b - 1
	aC = Fn4485(m, g)
	a = m.M
	b = m.StepsLeft
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = aD
	goto A
j:
	n = 0
	goto C
c:
	m.StepsLeft = b
	return 0
F:
	if n == 0 {
		goto G
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aO == 1 {
		e = V
		goto b
	}
	c = V
	goto a
D:
	if S == 34 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto H
	}
	T = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = T
	c = l1 + 28
	goto a
H:
	T = 3
	goto I
E:
	c = l1 + 56
	goto a
G:
	c = l1 + 56
	goto a
i:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bs
	goto a
f:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = l0 + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if bl == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bm - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn4646(m, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
n:
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	if bp != 0 {
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax != 18 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bq == 1 {
		e = ay
		goto b
	}
	c = ay
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto f
s:
	if t != 4 {
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ&4 != 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = X + (aU|o)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == -1 {
		goto d
	}
	p = Z + X
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if o == aV {
		goto N
	}
O:
	Y = p + 12
	goto M
P:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 18 {
		goto Q
	}
	if i != 0 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aY == 1 {
		e = ac
		goto b
	}
	c = ac
	goto a
e:
	goto P
d:
	i = 0
	goto e
L:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aR) <= uint32(o) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = aS + o<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aT != 0 {
		i = W
		goto e
	}
	goto d
N:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aW == 0 {
		i = p
		goto e
	}
	goto O
S:
	if i == 0 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aZ == 1 {
		e = ad
		goto b
	}
	c = ad
	goto a
Q:
	if aa == 34 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto U
	}
	ab = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l0+aX)+8)) = ab
	c = l1 + 28
	goto a
U:
	ab = 3
	goto V
R:
	c = l1 + 56
	goto a
T:
	c = l1 + 56
	goto a
t:
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z+(ae|a0)<<2)))
	if af == -1 {
		goto o
	}
	A = af + z
	ag = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ag == j {
		C = A
		goto p
	}
	q = A
	r = ag
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if base.B2i32(r == 0)|base.B2i32(a1 != ae) != 0 {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ah != a2 {
		goto q
	}
	m.StepsLeft = b - 1
	a3 = Fn10583(m, r+16, j+16, ah)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		C = q
		goto p
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ai == -1 {
		goto o
	}
	B = ai + z
	aj = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aj != j {
		q = B
		r = aj
		goto W
	}
	C = B
p:
	s = C
X:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak != 18 {
		goto Y
	}
	if s != 0 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a5 == 1 {
		e = am
		goto b
	}
	c = am
	goto a
o:
	s = 0
	goto X
aa:
	if s == 0 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if a6 == 1 {
		e = an
		goto b
	}
	c = an
	goto a
Y:
	if ak == 34 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if s != 0 {
		goto ac
	}
	al = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = al
	c = l1 + 28
	goto a
ac:
	al = 3
	goto ad
Z:
	c = l1 + 56
	goto a
ab:
	c = l1 + 56
	goto a
x:
	c = l1 + 56
	goto a
g:
	H = 24
	D = D + H
	E = E - H
	F = F + H
	goto u
v:
	aq = 6
	goto w
y:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if bi == 1 {
		e = au
		goto b
	}
	c = au
	goto a
ae:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+br)+8)) = 2
	c = l1 + 28
	goto a
J:
	if ax != 34 {
		goto ae
	}
	c = l1 + 56
	goto a
}
func Fn4567(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, A, i, ah, j, h, q, r, k, ai, aj, B, C, D, E int32
	var ak, d, s, al, am, F, G, an, ao, ap, t, l, aq, H, I, J int32
	var K, ar, as, at, au, av, aw, n, e, u, v, o, ax, L, ay, N int32
	var az, O, w, P, Q, R, x, S, g, T, aA, U, aB, V, aC, aD int32
	var aE, aF, W, X, Y, aG, f, y, aH, aI, Z, aa, aJ, aK, aL, z int32
	var p, aM, ab, ac, ad, ae, aN, aO, aP, aQ, aR, aS, aT, aU, aV, af int32
	var aW, aX int32
	ag = m.G0
	c = ag - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ah&4 != 0 {
		goto i
	}
	n = i
	e = A + i*24
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto f
	}
	u = e - 24
	v = n - 1
	o = e - 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax == 0 {
		n = v
		e = u
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = e - 8
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(L+(ay|az)<<2)))
	w = v * 24
	if O != w {
		goto j
	}
	x = 0
k:
	S = e - 4
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	if g != 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if x != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(aC+(aD|aE)<<2))) = V
o:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF - W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = X - W
	aG = base.I32_div_u_s(w, int32(24))
	if Y != aG {
		goto a
	}
	f = Y
	y = X*24 - 40
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+y))))
	if aI == 0 {
		f = f - 1
		y = y - 24
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(Z) < uint32(f) {
		goto r
	}
	aa = f
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aJ == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[59]))
	aL = *(*int32)(unsafe.Add(a, _consts[60]))
	z = aK * 12
	p = aL
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == aM {
		goto u
	}
v:
	ae = 12
	z = z - ae
	p = p + ae
	goto t
f:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aT&8 != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = aU + aV<<2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aW&128 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, af)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
i:
	j = i
	h = A + i<<4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto f
	}
	q = h - 16
	r = j - 1
	k = h - 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ai == 0 {
		j = r
		h = q
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj - B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = C - B
	E = 24
	ak = base.I32_div_u_s(r*E, E)
	if D != ak {
		goto c
	}
	d = D
	s = C<<4 - 24
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	if d == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+s))))
	if am == 0 {
		d = d - 1
		s = s - 16
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(F) < uint32(d) {
		goto z
	}
	G = d
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if an == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[59]))
	ap = *(*int32)(unsafe.Add(a, _consts[60]))
	t = ao * 12
	l = ap
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == aq {
		goto C
	}
D:
	K = 12
	t = t - K
	l = l + K
	goto B
c:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ar != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
F:
	j = r
	h = q
	goto h
z:
	G = F
	goto A
C:
	H = l + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I) < uint32(d) {
		goto G
	}
	J = d
H:
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	goto D
G:
	J = I
	goto H
E:
	as = *(*int32)(unsafe.Add(a, uint32(h-12)))
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto F
	}
b:
	m.StepsLeft = b
	return
j:
	P = O
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + L
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R != w {
		P = R
		goto I
	}
	x = Q
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T&64 != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	U = aA - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto d
	}
	if T&128 != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto m
J:
	m.StepsLeft = b - 1
	Fn10608(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = V
	goto o
a:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aN != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
L:
	n = v
	e = u
	goto e
r:
	aa = Z
	goto s
u:
	ab = p + 4
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ac) < uint32(f) {
		goto M
	}
	ad = f
N:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	goto v
M:
	ad = ac
	goto N
K:
	aO = *(*int32)(unsafe.Add(a, uint32(e-20)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto L
w:
	m.StepsLeft = b - 1
	Fn10608(m, af)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn4677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, j, k, l, n, o, L, N, O, c, P, Q, d, p, q int32
	var R, e, f, r, s, t, u, v, w, S, T, U, V, x, W, X int32
	var Y, Z, y, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, z, al int32
	var am, an, A, B, C, D, ao, ap, g, h, i, E int32
	var F, G, aq, ar, H int64
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, I float64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	j = J | K<<4&240
	switch j - 68 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	switch j - 84 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	O = m.G0
	c = O - 32
	m.G0 = c
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P == 10 {
		goto n
	}
	d = l1
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p == 10 {
		goto p
	}
	e = l2
	f = p
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	s = (r<<4 | f) & 255
	switch s - 68 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	switch s - 84 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if r != 8 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	x = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if x == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	W = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, d, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
b:
	i = 0
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(I, base.F64_convert_i32_s(E))
	m.StepsLeft = b
	return 0
l:
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = N
	I = av
	goto h
k:
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = L
	I = au
	goto h
m:
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(at, as)
	m.StepsLeft = b
	return 0
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = base.I64_extend_i32_s(k) * base.I64_extend_i32_s(l)
	n = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) != n>>31 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = 4
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	m.StepsLeft = b
	return 0
v:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(k), base.F64_convert_i32_s(l))
	o = 5
	goto w
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Q + 8
	goto o
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	e = q + 8
	f = R
	goto q
t:
	az = *(*float64)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(az, base.F64_convert_i32_s(T))
	goto b
s:
	ay = *(*float64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ay, base.F64_convert_i32_s(S))
	goto b
u:
	aw = *(*float64)(unsafe.Add(a, uint32(e)))
	ax = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ax, aw)
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	G = base.I64_extend_i32_s(t) * base.I64_extend_i32_s(u)
	v = base.I32_wrap_i64(G)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) != v>>31 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = 4
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	goto b
x:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(t), base.F64_convert_i32_s(u))
	w = 5
	goto y
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ac&254 == 4 {
		goto z
	}
	m.StepsLeft = b - 1
	ae = Fn4674(m, d, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto A
	}
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag&254 == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	ai = Fn4674(m, e, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		goto i
	}
A:
	m.StepsLeft = b - 1
	Fn4675(m, 8686645, d, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = -1
	if l0 != d {
		g = 0
		h = z
		goto d
	}
	i = z
	goto g
f:
	if f != 8 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	if y == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	aa = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, d, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	i = h
	goto g
i:
	if l0 == d {
		goto D
	}
E:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	A = am | an<<4&240
	switch A - 68 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if A-85 != 0 {
		goto H
	}
	aA = *(*float64)(unsafe.Add(a, uint32(c)+16))
	aB = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aA, aB)
e:
	g = 5
	h = 0
	goto d
z:
	aq = *(*int64)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	goto B
C:
	ar = *(*int64)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	goto i
D:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto E
H:
	aD = *(*float64)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aD, base.F64_convert_i32_s(ap))
	goto e
G:
	aC = *(*float64)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aC, base.F64_convert_i32_s(ao))
	goto e
F:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	H = base.I64_extend_i32_s(B) * base.I64_extend_i32_s(C)
	D = base.I32_wrap_i64(H)
	if base.I32_wrap_i64(int64(uint64(H)>>32)) == D>>31 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		g = 4
		h = 0
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(B), base.F64_convert_i32_s(C))
	goto e
}
func Fn4791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, R, S, p, T, U, C, g, c, V, d, v, w, x, D int32
	var E, W, q, F, X, r, G, Y, Z, aa, H, I, ab, ac, i, ad int32
	var ae, af, s, ag, ah, k, ai, aj, J, ak, al, l, y, z, am, an int32
	var ao, ap, n, aq, ar, as, K, L, at, au, N, av, A, aw, ax, j int32
	var O, ay, az, aA, aB, aC, aD, t, aE, aF, aG, aH, u, aI, aJ, aK int32
	var o, aL, aM, aN, aO, B, aP, P, e, Q int32
	_ = ao
	h = *(*int32)(unsafe.Add(a, _consts[96]))
	f = *(*int32)(unsafe.Add(a, _consts[97]))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch R - 347 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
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
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	e = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	Q = 1
v:
	m.StepsLeft = b
	return Q
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if aP&64 != 0 {
		goto w
	}
	P = 262
x:
	e = P
	goto b
h:
	B = c
	goto g
a:
	e = 6
	goto b
e:
	aO = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto a
u:
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	if o != 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN
	goto a
q:
	if h == 0 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aH&2 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if aI&64 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	e = 262
	goto b
p:
	if h != 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG
	goto a
r:
	A = 0
	if base.B2i32(f == A)|base.B2i32(h == A) == A {
		goto A
	}
	if f == 0 {
		goto e
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aB&64 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
	e = 262
	goto b
t:
	K = *(*int32)(unsafe.Add(a, _consts[99]))
	if K != 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	goto a
s:
	if f == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if n == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aq&64 != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
	e = 262
	goto b
o:
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	c = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if g != 0 {
		goto D
	}
E:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(v)
	if g == v {
		goto F
	}
	w = d + g
	x = v
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = x + (w - 1)
	if uint32(D) < uint32(d) {
		goto H
	}
	E = x - 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if W == 47 {
		x = E
		goto G
	}
	q = E
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = q + w
	if uint32(d) <= uint32(F) {
		goto J
	}
	Z = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(Z)
	i = 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i != 1 {
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad != 46 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af != 1 {
		goto l
	}
	m.StepsLeft = b - 1
	s = Fn4983(m, c, 1, 4096, 24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 17592186044416
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ah & -513
	l = s
m:
	y = l + 16
	z = *(*int32)(unsafe.Add(a, _consts[101]))
	if y == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	an = Fn10596(m, z)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(an+1) {
		goto L
	}
	m.StepsLeft = b - 1
	ao = Fn10590(m, y, z)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	ap = Fn10596(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ap
	B = l
	goto g
n:
	p = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if T&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	e = 262
	goto b
c:
	m.StepsLeft = b
	return 0
D:
	base.MemoryCopy(m, d, C+16, g)
	goto E
F:
	i = 0
	goto d
H:
	ac = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ac)
	i = 1
	goto d
M:
	H = g + r
	I = 1
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(d+H+I))) = uint8(ab)
	i = H + I
	goto d
N:
	aa = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aa)
	i = 1
	goto d
J:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if X != 47 {
		q = q - 1
		goto I
	}
	r = q
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = r + w
	if uint32(G) < uint32(d) {
		goto N
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Y != 47 {
		goto M
	}
	r = r - 1
	goto O
l:
	m.StepsLeft = b - 1
	k = Fn4970(m, 4120)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = aj + 1
	if J != 0 {
		goto P
	}
Q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		l = k
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al - 1
	l = k
	goto m
P:
	base.MemoryCopy(m, k+16, d, J)
	goto Q
K:
	m.StepsLeft = b - 1
	am = Fn10592(m, z)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	goto f
L:
	*(*int32)(unsafe.Add(a, _consts[21])) = 68
	goto f
k:
	as = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	goto a
C:
	m.StepsLeft = b - 1
	L = Fn4875(m, K)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if au&64 != 0 {
		goto R
	}
	N = 262
S:
	e = N
	goto b
R:
	N = 6
	goto S
A:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aw != 0 {
		goto j
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if ax&64 != 0 {
		goto j
	}
	goto e
B:
	ay = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	az = Fn4756(m, ay, j)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	e = 262
	goto b
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aD&2 != 0 {
		Q = 0
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if aE&64 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aF + 1
	e = 262
	goto b
i:
	aK = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aL&64 != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aM + 1
	e = 262
	goto b
w:
	P = 6
	goto x
}
func Fn4908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, c, s, ae, k, t, af, l, g, n, ag, ah, ai, aj, u, ak int32
	var al, v, w, am, an, x, o, ao, p, y, z, A, h, ap, aq, ar int32
	var q, as, at, au, B, av, aw, C, D, E, F, e, ax, ay, G, H int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, I, r, i, aK, aL int32
	var aM, aN, f, J, aO, K, aP, aQ, L, N, O, P, Q, R, aR, S int32
	var aS, T, U, aT, V, W, aU, aV, X, Y, Z, aa, d, ab, j, aW int32
	var aX, ac, aY, aZ, a0 int32
	_ = ay
	ad = m.G0
	c = ad - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+64))
	k = ae - 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if t == 3 {
		goto h
	}
	r = 0
	m.StepsLeft = b - 1
	i = Fn4917(m, l1, l2, c+8, r, r, r)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4918(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[97]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	f = aN + k*28
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if J == 61 {
		goto i
	}
j:
	if l2 == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if P == 68 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, _consts[102]))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if R&8|base.B2i32(aR != 1) == 0 {
		goto k
	}
	U = 60
	if R&512 != 0 {
		d = U
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, _consts[103]))
	if aT != 1720 {
		d = U
		goto b
	}
	if Q&536872960 != 0 {
		goto l
	}
	V = -126
m:
	d = V
b:
	ab = 0
	m.StepsLeft = b - 1
	j = Fn4776(m, l0, d&255, ab, ab)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if base.B2i32(l4 != 0)&base.B2i32(l4 != 3)|base.B2i32(J == 68) != 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+27)))
	if aX != 4 {
		goto e
	}
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+27)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ac)
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aY == 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l3
	m.StepsLeft = b - 1
	Fn4919(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(t == 3)
p:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8492871, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(s)+68))
	l = af + k*28
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if g == 68 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ag != 1 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+2)))
	if ai != 1 {
		goto f
	}
	if g == 61 {
		goto q
	}
	x = 0
	m.StepsLeft = b - 1
	o = Fn4831(m, l0, 202, x, x)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if g == 69 {
		p = o
		goto g
	}
	if g != 59 {
		goto r
	}
	p = o
g:
	y = *(*int32)(unsafe.Add(a, _consts[97]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+56))
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = z + 4
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	goto c
f:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	m.StepsLeft = b - 1
	h = Fn4917(m, n, l2, c+27, 1, c+26, c+8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[97]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	q = ar + k*28
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if at == 61 {
		goto s
	}
t:
	F = 0
	m.StepsLeft = b - 1
	e = Fn4831(m, l0, 212, F, F)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 12715476
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = H + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H | as
	az = *(*int32)(unsafe.Add(a, _consts[97]))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	aB = Fn4797(m, az, aA)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	m.StepsLeft = b - 1
	aD = Fn4811(m, c+28)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aD
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aG != 0 {
		goto u
	}
	I = A
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -1
	goto c
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	u = aj + 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ak != 1 {
		goto w
	}
	v = u
x:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = v << 4
	w = 0
	m.StepsLeft = b - 1
	am = Fn4831(m, l0, 202, w, w)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = am
	goto g
w:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	v = al + u
	goto x
a:
	m.StepsLeft = b
	return 0
s:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	B = h + au + 3
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if av != 1 {
		goto y
	}
	E = B
z:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E << 4
	goto t
y:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(C) < uint32(h) {
		goto A
	}
	D = h
B:
	E = aw + B - D
	goto z
A:
	D = C
	goto B
u:
	m.StepsLeft = b - 1
	aH = Fn4778(m, c+8)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(aJ)
	I = aH
	goto v
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	K = i + aO + 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aP != 1 {
		goto C
	}
	O = K
D:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O << 4
	goto j
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	L = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(L) < uint32(i) {
		goto E
	}
	N = i
F:
	O = aQ + K - N
	goto D
E:
	N = L
	goto F
d:
	W = 60
	aU = *(*int32)(unsafe.Add(a, _consts[103]))
	if aU != 1720 {
		d = W
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[104]))
	if aV != 0 {
		d = W
		goto b
	}
	X = -125
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if Y == 69 {
		goto G
	}
	Z = 60
H:
	if Y == 59 {
		goto I
	}
	aa = Z
J:
	d = aa
	goto b
k:
	S = 60
	if P != 61 {
		d = S
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, _consts[104]))
	if aS != 0 {
		d = S
		goto b
	}
	if Q&536872960 != 0 {
		goto K
	}
	T = -127
L:
	d = T
	goto b
K:
	T = -125
	goto L
l:
	V = -125
	goto m
G:
	Z = X
	goto H
I:
	aa = X
	goto J
n:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	goto o
}
func Fn5328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, d, j, G, H, I, k, J, K, L, N, O, f, P, Q int32
	var R, S, y, T, U, V, W, X, Y, Z, aa, ab, ac, z, ad, ae int32
	var af, ag, ah, ai, r, aj, ak, al, am, an, ao, s, ap, aq, ar, as int32
	var at, au, av, A, B, aw, C, ax, h, t, ay, az, aA, l, aB, aC int32
	var aD, aE, aF, u, v, aG, n, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, D, aT, aU, aV, E, aW, g, aX, i, aY, w, aZ, a0 int32
	var a1, a2, a3, a4, a5, o, a6, a7, a8, a9, ba, bb, bc, bd, be, x int32
	var bf, p, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, q, bs int32
	var bt, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G, J, af, al, ar, aI, aL, aO, aR, a4, bc, bh, bk, bn, bq, bs
	e = 0
	F = m.G0
	d = F - 112
	m.G0 = d
	if l0 == e {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch I - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	q = 0
	m.StepsLeft = b - 1
	bs = Fn5330(m, l1, q, 1, 2, l2, q, q, q, 8733030, d+16)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c = e
b:
	m.G0 = d + 112
	m.StepsLeft = b
	return c
e:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	j = 0
	m.StepsLeft = b - 1
	G = Fn5330(m, l1, j, 1, 2, l2, j, j, j, 8734203, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		c = e
		goto b
	}
a:
	m.StepsLeft = b
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 2 <= uint32(D-3) {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	E = Fn5085(m, aU, aV, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = E
	g = E
k:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	i = Fn5084(m, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	w = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	a0 = Fn5328(m, aZ, l1, l2)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		c = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	a4 = Fn5085(m, a2, a3, i)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(w)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a6 == 4 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = g
	m.StepsLeft = b - 1
	a8 = Fn5328(m, o, l1, l2)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		c = e
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	bc = Fn5085(m, ba, bb, i)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	x = Fn5085(m, be, i, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = x
	p = 1
	switch D - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		c = p
		goto b
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 1 {
		goto r
	}
	h = A
s:
	t = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	az = Fn5328(m, ay, l1, l2)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if aB == 3 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	aD = Fn5328(m, l, l1, l2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		c = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	v = Fn5085(m, aF, u, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = v
	n = 1
	switch B - 2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		c = n
		goto b
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	f = Fn5382(m, N, O, d+48, 50)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch W - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	default:
	}
c:
	if f == d+48 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == at {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[au].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
d:
	c = 1
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l2
	k = 0
	m.StepsLeft = b - 1
	J = Fn5330(m, l1, k, 1, 2, l2, k, k, k, 8734246, d+32)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = e
	goto b
z:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if Q&2 != 0 {
		goto E
	}
	y = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5484(m, y, T, U, 23, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = e
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6013(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = e
	goto b
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	s = Fn5085(m, an, ao, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = s
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	ar = Fn5079(m, aq, s, s, f)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	r = Fn5079(m, ah, ai, 0, f)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = r
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	al = Fn5079(m, ak, r, r, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
B:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	z = Fn5079(m, ab, ac, 0, f)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = z
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	af = Fn5085(m, ae, L, z)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
A:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	Z = Fn5079(m, X, Y, 0, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = Z
	goto c
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	C = Fn5085(m, aw, A, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = C
	h = C
	goto s
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aC == 1 {
		t = l
		goto t
	}
	goto v
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	aR = Fn5085(m, aQ, u, h)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = n
	goto b
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	aL = Fn5085(m, aK, h, v)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	aO = Fn5085(m, aN, u, h)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = n
	goto b
w:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	aI = Fn5085(m, aH, h, v)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = n
	goto b
j:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	g = aT
	goto k
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a7 == 1 {
		w = o
		goto l
	}
	goto n
q:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	bq = Fn5085(m, bp, i, g)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = p
	goto b
p:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	bk = Fn5085(m, bj, g, x)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	bn = Fn5085(m, bm, i, g)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	c = p
	goto b
o:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	m.StepsLeft = b - 1
	bh = Fn5085(m, bg, g, x)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = p
	goto b
}
func Fn5378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bU, d, e, c, o, bV, x, bW, ar, as, f, y, v, at, au, bX int32
	var av, aw, p, k, ax, ay, az, aA, aB, aC, aD, D, aE, E, aF, aG int32
	var F, aH, aI, aJ, aK, G, H, I, J, aL, aM, K, aN, aO, aP, h int32
	var L, aQ, bY, aR, bZ, b0, b1, b2, b3, aS, N, O, aT, b4, q, aU int32
	var aV, aW, b5, b6, P, Q, aX, b7, b8, b9, ca, aY, r, l, aZ, a0 int32
	var a1, a2, a3, a4, a5, R, a6, S, a7, a8, T, a9, ba, bb, bc, U int32
	var V, W, X, bd, be, Y, bf, bg, bh, i, Z, bi, cb, bj, cc, cd int32
	var ce, cf, cg, bk, aa, ab, bl, ch, s, ci, bm, ac, cj, ck, z, cl int32
	var bn, bo, g, w, A, bp, bq, cm, br, bs, t, n, bt, bu, bv, bw int32
	var bx, by, bz, ad, bA, ae, bB, bC, af, bD, bE, bF, bG, ag, ah, ai int32
	var aj, bH, bI, ak, bJ, bK, bL, j, al, bM, cn, bN, co, cp, cq, cr int32
	var cs, bO, am, an, bP, ct, u, cu, bQ, ao, cv, cw, ap, aq, bR, cx int32
	var cy, cz, cA, cB, cC, bS, cD, cE, cF, B, cG, cH, cI, cJ, bT, cK int32
	var cL, cM, C, cN int32
	_, _, _ = b5, cj, cv
	bU = m.G0
	d = bU - 48
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)+40))
	switch ca - 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return 1
x:
	if c != 0 {
		goto y
	}
	C = 0
	m.StepsLeft = b - 1
	Fn5484(m, C, C, C, 23, C)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
u:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bV == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if x == 0 {
		goto x
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ar == 0 {
		goto f
	}
	as = ar
	f = x
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = as
	v = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = y & 255
	switch at {
	case 0, 9, 10, 13, 32:
		goto B
	default:
	}
	au = v + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	y = bX
	v = au
	goto A
a:
	m.StepsLeft = b
	return 0
f:
	b8 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
C:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aw == av {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(aw)+64))
	if p == 0 {
		goto l
	}
	k = 0
	if base.B2i32(p == k)|base.B2i32(f == k) != 0 {
		q = k
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ax == 0 {
		q = k
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	az = base.I32_rotl(ay, int32(15))
	aA = ay ^ 15104
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aB != 0 {
		goto D
	}
	F = aA
	aH = az
E:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = F * 81
	aK = 7
	G = 5
	H = base.I32_rotl(aJ+base.I32_rotl(aH+F*9, aK)*G, aK) * G
	I = H ^ aJ + base.I32_rotl(H, int32(14))
	J = I ^ H + base.I32_rotl(I, int32(26))
	aL = J ^ I + base.I32_rotl(J, G)
	aM = aL ^ J + base.I32_rotl(aL, int32(24))
	K = ax - 1
	aN = aM & K
	aO = aI + aN*20
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == 0 {
		q = k
		goto c
	}
	h = aO
	L = 0
	aQ = aP
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != aM|-2147483648 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if base.B2i32(bY == 0)|base.B2i32(aR != f) != 0 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bZ != 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b0 == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	b1 = Fn10589(m, aR, f)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b2 != 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if b3 == 0 {
		goto n
	}
g:
	aS = L + (aN + 1)
	if aS&K != 0 {
		goto G
	}
	N = aI
H:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		q = k
		goto c
	}
	aT = L + 1
	if uint32(aT) <= uint32((aS-O)&K) {
		h = N
		L = aT
		aQ = O
		goto F
	}
	q = k
c:
	if q != 0 {
		goto I
	}
l:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	aW = 0
	m.StepsLeft = b - 1
	b5 = Fn5330(m, c, aW, 536, 2, aU, f, aW, aV, 8759807, d)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
I:
	if at == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(y)
	P = y
	Q = v
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch P & 255 {
	case 0:
		goto f
	default:
		as = P
		f = Q
		goto z
	case 9, 10, 13, 32:
		goto K
	}
B:
	goto C
D:
	aC = aB
	aD = aA
	D = f + 1
	aE = az
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = (aD + aC&255) * 9
	aF = base.I32_rotl(E+aE, int32(7)) * 5
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aG != 0 {
		aC = aG
		aD = E
		D = D + 1
		aE = aF
		goto L
	}
	F = E
	aH = aF
	goto E
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = b4
	goto c
n:
	goto M
G:
	N = h + 20
	goto H
K:
	aX = Q + 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	P = b7
	Q = aX
	goto J
w:
	m.StepsLeft = b - 1
	z = Fn5022(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if z != 0 {
		goto N
	}
	if c != 0 {
		goto O
	}
	B = 0
	m.StepsLeft = b - 1
	Fn5484(m, B, B, B, 23, B)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto b
v:
	if e == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aY == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if r == 0 {
		goto h
	}
	l = 0
	if base.B2i32(r == l)|base.B2i32(e == l) != 0 {
		s = l
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aZ == 0 {
		s = l
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a1 = base.I32_rotl(a0, int32(15))
	a2 = a0 ^ 15104
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a3 != 0 {
		goto P
	}
	T = a2
	a9 = a1
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	bb = T * 81
	bc = 7
	U = 5
	V = base.I32_rotl(bb+base.I32_rotl(a9+T*9, bc)*U, bc) * U
	W = V ^ bb + base.I32_rotl(V, int32(14))
	X = W ^ V + base.I32_rotl(W, int32(26))
	bd = X ^ W + base.I32_rotl(X, U)
	be = bd ^ X + base.I32_rotl(bd, int32(24))
	Y = aZ - 1
	bf = be & Y
	bg = ba + bf*20
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if bh == 0 {
		s = l
		goto d
	}
	i = bg
	Z = 0
	bi = bh
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != be|-2147483648 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if base.B2i32(cb == 0)|base.B2i32(bj != e) != 0 {
		goto p
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cc != 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cd == 0 {
		goto q
	}
p:
	m.StepsLeft = b - 1
	ce = Fn10589(m, bj, e)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto i
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cf != 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cg == 0 {
		goto q
	}
i:
	bk = Z + (bf + 1)
	if bk&Y != 0 {
		goto S
	}
	aa = ba
T:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		s = l
		goto d
	}
	bl = Z + 1
	if uint32(bl) <= uint32((bk-ab)&Y) {
		i = aa
		Z = bl
		bi = ab
		goto R
	}
	s = l
d:
	if s != 0 {
		goto b
	}
h:
	ci = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bm
	m.StepsLeft = b - 1
	cj = Fn5330(m, c, ci, 536, 2, bm, e, ac, ac, 8759757, d+16)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto b
P:
	a4 = a3
	a5 = a2
	R = e + 1
	a6 = a1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = (a5 + a4&255) * 9
	a7 = base.I32_rotl(S+a6, int32(7)) * 5
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a8 != 0 {
		a4 = a8
		a5 = S
		R = R + 1
		a6 = a7
		goto U
	}
	T = S
	a9 = a7
	goto Q
V:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = ch
	goto d
q:
	goto V
S:
	aa = i + 20
	goto T
N:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bn == 0 {
		goto j
	}
	bo = bn
	g = z
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = g
	A = bo
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = A & 255
	switch bp {
	case 0, 9, 10, 13, 32:
		goto Y
	default:
	}
	bq = w + 1
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	w = bq
	A = cm
	goto X
j:
	cy = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[cy].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
Z:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bs == br {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(bs)+64))
	if t == 0 {
		goto r
	}
	n = 0
	if base.B2i32(t == n)|base.B2i32(g == n) != 0 {
		u = n
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bt == 0 {
		u = n
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bv = base.I32_rotl(bu, int32(15))
	bw = bu ^ 15104
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bx != 0 {
		goto aa
	}
	af = bw
	bD = bv
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = af * 81
	bG = 7
	ag = 5
	ah = base.I32_rotl(bF+base.I32_rotl(bD+af*9, bG)*ag, bG) * ag
	ai = ah ^ bF + base.I32_rotl(ah, int32(14))
	aj = ai ^ ah + base.I32_rotl(ai, int32(26))
	bH = aj ^ ai + base.I32_rotl(aj, ag)
	bI = bH ^ aj + base.I32_rotl(bH, int32(24))
	ak = bt - 1
	bJ = bI & ak
	bK = bE + bJ*20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if bL == 0 {
		u = n
		goto e
	}
	j = bK
	al = 0
	bM = bL
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM != bI|-2147483648 {
		goto k
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(cn == 0)|base.B2i32(bN != g) != 0 {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if co != 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cp == 0 {
		goto t
	}
s:
	m.StepsLeft = b - 1
	cq = Fn10589(m, bN, g)
	a = m.M
	b = m.StepsLeft
	if cq != 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cr != 0 {
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cs == 0 {
		goto t
	}
k:
	bO = al + (bJ + 1)
	if bO&ak != 0 {
		goto ad
	}
	am = bE
ae:
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 0 {
		u = n
		goto e
	}
	bP = al + 1
	if uint32(bP) <= uint32((bO-an)&ak) {
		j = am
		al = bP
		bM = an
		goto ac
	}
	u = n
e:
	if u != 0 {
		goto af
	}
r:
	cu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bQ
	m.StepsLeft = b - 1
	cv = Fn5330(m, c, cu, 536, 2, bQ, g, ao, ao, 8759706, d+32)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
af:
	if bp == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(A)
	ap = A
	aq = w
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch ap & 255 {
	case 0:
		goto j
	default:
		bo = ap
		g = aq
		goto W
	case 9, 10, 13, 32:
		goto ah
	}
Y:
	goto Z
aa:
	by = bx
	bz = bw
	ad = g + 1
	bA = bv
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = (bz + by&255) * 9
	bB = base.I32_rotl(ae+bA, int32(7)) * 5
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bC != 0 {
		by = bC
		bz = ae
		ad = ad + 1
		bA = bB
		goto ai
	}
	af = ae
	bD = bB
	goto ab
aj:
	ct = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = ct
	goto e
t:
	goto aj
ad:
	am = j + 20
	goto ae
ah:
	bR = aq + 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	ap = cx
	aq = bR
	goto ag
O:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cA&2 != 0 {
		goto ak
	}
	bS = 0
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5484(m, bS, cD, cE, 23, bS)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto o
ak:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6013(m, cB)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto o
y:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if cH&2 != 0 {
		goto al
	}
	bT = 0
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5484(m, bT, cK, cL, 23, bT)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
al:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn6013(m, cI)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5686(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, af, j, k, E, s, ag, t, F, u, v, ah, G, ai, H, h int32
	var l, aj, ak, I, al, am, J, an, ao, ap, w, aq, ar, as, at, K int32
	var au, L, N, av, x, aw, ax, O, ay, f, az, n, P, aA, Q, aB int32
	var aC, aD, aE, R, aF, y, aG, aH, o, aI, S, p, aJ, aK, aL, aM int32
	var aN, c, T, q, aO, U, z, V, aP, aQ, aR, aS, aT, W, r, aU int32
	var X, A, Y, Z, aV, aW, aX, d, aY, aZ, a0, aa, ab, a1, a2, a3 int32
	var ac, a4, ad, B, a5, i, a6, C, a7, a8, D, a9, ba, ae, bb, bc int32
	var bd, e int32
	var be int64
	_ = a9
	g = 0
	af = m.G0
	j = af - 16
	m.G0 = j
	k = 8618366
	m.StepsLeft = b - 1
	Fn10441(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	E = Fn10588(m, k, 61)
	a = m.M
	b = m.StepsLeft
	if k == E {
		goto k
	}
	s = E - k
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[106]))))
	if ag != 0 {
		h = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[107]))
	if t == 0 {
		h = g
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F == 0 {
		h = g
		goto c
	}
	u = F
	v = t + 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ah = Fn10598(m, k, u, s)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto m
	}
n:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H != 0 {
		u = H
		v = v + 4
		goto l
	}
	h = g
c:
	l = h
o:
	m.StepsLeft = b - 1
	Fn6010(m)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if ak == 0 {
		goto p
	}
q:
	if l0 == 0 {
		e = g
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ap != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 1000
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
	m.StepsLeft = b - 1
	w = Fn10579(m, l, j+12, 10)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[21]))
	if ar != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if at != 0 {
		goto f
	}
	if 0 <= w {
		goto r
	}
f:
	K = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, K, 1065, 8735348, l, K)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = g
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
k:
	l = 0
	goto o
s:
	h = G + 1
	goto c
m:
	G = u + s
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai == 61 {
		goto s
	}
	goto n
a:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	I = Fn5100(m, 10)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = I
	if I == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5677(m, 8449285, 2956, 2957, 2958, 2959, 2960)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = 0
	m.StepsLeft = b - 1
	Fn5677(m, 8679737, 2961, 2962, 2963, J, J)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(ao)
t:
	goto q
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if L != 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if O != 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if S != 0 {
		c = S
		goto e
	}
	p = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, p, 1022, 8740976, p, p)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = p
	goto b
r:
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = w
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	if c == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T == 0 {
		goto g
	}
	q = T
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aO == 1 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if U != 0 {
		q = U
		goto w
	}
g:
	z = 0
y:
	if z == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn5689(m, l0, z)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == 0 {
		goto h
	}
	r = W
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aU == 1 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if X != 0 {
		r = X
		goto A
	}
h:
	A = 0
C:
	if A == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	d = Fn5690(m, l0, A)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if d == 0 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		goto F
	}
G:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < a2 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if B == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a5 == 20 {
		D = B
		goto j
	}
	m.StepsLeft = b - 1
	i = Fn5692(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 20
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a8
	D = i
j:
	m.StepsLeft = b - 1
	a9 = Fn5693(m, l0, D)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	be = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = be
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bd != 1 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	e = d
	goto b
u:
	m.StepsLeft = b - 1
	N = Fn5688(m, l0, L)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if N != 0 {
		c = N
		goto e
	}
	x = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn5687(m, l0, x, 1065, 8735223, aw, x)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = x
	goto b
J:
	m.StepsLeft = b - 1
	aK = Fn5022(m, 8473124)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = aK
	m.StepsLeft = b - 1
	aM = Fn5022(m, 8473124)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aM
	c = y
	goto e
v:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	f = Fn6045(m)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto K
	}
	if n != 0 {
		goto L
	}
M:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if R != 0 {
		goto N
	}
O:
	m.StepsLeft = b - 1
	y = Fn6130(m, f, O, ay, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6044(m, f)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if y != 0 {
		goto J
	}
P:
	o = 0
	m.StepsLeft = b - 1
	Fn5687(m, l0, o, 1065, 8731867, o, o)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = o
	goto b
K:
	P = 0
	if n == P {
		goto Q
	}
	Q = P
R:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aB + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, n, Q, aC, 18, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto P
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = aA
	goto R
L:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto S
	}
T:
	goto M
S:
	*(*int32)(unsafe.Add(a, uint32(f)+500)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+496)) = n
	goto T
N:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if f != 0 {
		goto U
	}
V:
	goto O
U:
	*(*int32)(unsafe.Add(a, uint32(f)+508)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+504)) = R
	goto V
x:
	z = q
	goto y
z:
	V = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	Fn5687(m, l0, c, 1022, 8726456, aP, V)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	Fn5402(m, aR)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	e = V
	goto b
B:
	A = r
	goto C
D:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if Y != 0 {
		goto W
	}
	Z = 8453437
X:
	m.StepsLeft = b - 1
	Fn5687(m, l0, c, 1022, 8726456, Z, 0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	Fn5402(m, aW)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	e = 0
	goto b
W:
	Z = Y
	goto X
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	m.StepsLeft = b - 1
	Fn5402(m, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aa
	e = aa
	goto b
F:
	m.StepsLeft = b - 1
	Fn5115(m, ab, 2965, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn5668(m, d)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ac
	m.StepsLeft = b - 1
	Fn5402(m, c)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = ac
	goto b
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = a7
	goto j
}
func Fn5762(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, l, e, z, n, ab, A, B, ac, ad, ae, af, C, ag, ah, o int32
	var ai, p, aj, ak, al, am, D, an, ao, ap, q, aq, ar, E, k, c int32
	var as, F, G, at, H, I, t, J, K, au, av, aw, ax, L, N, O int32
	var ay, az, aA, aB, aC, u, aD, P, aE, Q, R, v, S, w, aF, g int32
	var T, aG, aH, f, U, aI, aJ, V, x, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, h, i, r, d, W, aS, aT, y, aU, aV, aW, aX, aY, X, Y int32
	var aZ, a0, s, Z, a1, j int32
	aa = m.G0
	l = aa + -64
	m.G0 = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 1 {
		goto n
	}
	E = z
o:
	k = 0
	if E != 2 {
		j = k
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c == 0 {
		j = k
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if as != 0 {
		j = k
		goto b
	}
	F = -1
	G = 0
	if base.B2i32(c == G)|base.B2i32(e == G) != 0 {
		v = F
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if at == 0 {
		goto p
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e
	ax = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+84))
	O = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if O != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	aB = Fn5050(m, N, L, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = aB
s:
	if u < 0 {
		goto t
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if R == Q {
		g = Q
		goto d
	}
	if R < 0 {
		S = -1
		goto i
	}
	v = 1
h:
	g = v
d:
	if g != 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if T == 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH != 0 {
		i = T
		goto j
	}
	if aG == 0 {
		goto c
	}
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(U)+212))
	if 1 < aI {
		h = f
		goto e
	}
	if f == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aJ != 0 {
		i = f
		goto j
	}
	V = f
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if x == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if aK == 0 {
		V = x
		goto w
	}
	h = f
e:
	if h == 0 {
		goto c
	}
	i = h
j:
	r = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	W = 0
	if base.B2i32(d == W)|base.B2i32(i == W) != 0 {
		s = r
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aS == 0 {
		s = r
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	y = Fn5712(m, d, aT)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if y == 0 {
		s = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	aW = Fn5719(m, d, aV)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto x
	}
	Y = r
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	Fn5715(m, d, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	s = Y
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = i
	Z = s
z:
	if Z != 1 {
		goto c
	}
	j = k
b:
	m.G0 = l - -64
	m.StepsLeft = b
	return j
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+104))
	if ab != 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if A != 0 {
		goto A
	}
B:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	ae = Fn5369(m, n+108, ac, e, ad)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(C)+100))
	*(*int32)(unsafe.Add(a, uint32(C)+100)) = ae & ag
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = ar
	goto o
C:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	o = Fn5382(m, ah, B, l, 50)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	al = Fn5369(m, p+108, ak, e, o)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = *(*int32)(unsafe.Add(a, uint32(D)+100))
	*(*int32)(unsafe.Add(a, uint32(D)+100)) = al & an
	if o == l {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[ao].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
A:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B != 0 {
		goto C
	}
	goto B
a:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	j = -1
	goto b
E:
	q = 0
	m.StepsLeft = b - 1
	Fn5484(m, q, q, q, 1, q)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto l
D:
	if p == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn6013(m, p)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto l
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = a1 + 1
	j = k
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
m:
	w = 0
	m.StepsLeft = b - 1
	Fn5706(m, c, 34, w, w, w)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = -1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aw
	g = S
	goto d
p:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I != 0 {
		goto G
	}
H:
	goto m
I:
	J = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if J == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	K = Fn5048(m, J, 2968, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if K == 0 {
		v = F
		goto h
	}
	m.StepsLeft = b - 1
	Fn5708(m, c, K)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto q
G:
	t = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if t != 0 {
		goto I
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t
	g = 0
	goto d
r:
	ay = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	az = Fn5054(m, N, L, ay, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = az
	goto s
t:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = 0
	m.StepsLeft = b - 1
	Fn5706(m, c, 38, aD, P, P)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = u
	goto i
u:
	Z = g
	goto z
K:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = aR
	goto e
k:
	aL = *(*int32)(unsafe.Add(a, uint32(U)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aL < aM {
		h = f
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aN == 3 {
		h = f
		goto e
	}
	m.StepsLeft = b - 1
	aO = Fn5755(m, l0)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ != 3 {
		goto v
	}
	goto K
x:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aY != 0 {
		goto L
	}
	X = 1
M:
	Y = X
	goto y
L:
	X = -1
	goto M
}
func Fn5778(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, Z, p, aa, ab, q, ac, r, ad, ae, s, af, t, ag, u int32
	var v, g, w, x, ah, y, ai, aj, h, z, ak, A, al, am, an, B int32
	var C, ao, e, D, ap, aq, E, ar, as, i, at, au, F, av, aw, G int32
	var d, ax, H, I, c, ay, az, aA, aB, aC, J, aD, K, aE, j, f int32
	var k, aF, aG, aH, aI, aJ, L, aK, N, aL, aM, O, aN, aO, P, aP int32
	var aQ, Q, aR, R, aS, aT, S, aU, aV, aW, aX, T, U, aY, aZ, a0 int32
	var l, a1, a2, a3, a4, V, a5, a6, W, a7, X, a8, a9, Y, ba, bb int32
	var bc int32
	_ = ar
	n = 0
	if l0 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o != 0 {
		goto k
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if p != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if q != 0 {
		goto o
	}
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if r != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if s != 0 {
		goto s
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if t != 0 {
		goto u
	}
v:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if u != 0 {
		goto w
	}
x:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != 0 {
		goto y
	}
	B = 0
z:
	if B != 0 {
		goto A
	}
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if a1 == a2 {
		goto C
	}
D:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a3&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6044(m, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if V != 0 {
		goto E
	}
F:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if W != 0 {
		goto G
	}
H:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if X != 0 {
		goto I
	}
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Y != 0 {
		goto K
	}
c:
	bb = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn5668(m, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
		goto l
	}
a:
	m.StepsLeft = b
	return
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aa == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto n
L:
	m.StepsLeft = b - 1
	Fn5725(m, p)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto M
o:
	m.StepsLeft = b - 1
	Fn5921(m, q)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if ad == 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto r
N:
	m.StepsLeft = b - 1
	Fn5815(m, r)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto O
s:
	m.StepsLeft = b - 1
	Fn5809(m, s)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto t
u:
	m.StepsLeft = b - 1
	Fn5659(m, t)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto v
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if 0 < v {
		goto P
	}
	A = u
Q:
	al = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto x
P:
	g = n
	w = v
	x = n
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	y = *(*int32)(unsafe.Add(a, uint32(ah+g)))
	if y != 0 {
		goto S
	}
	h = w
T:
	z = x + 1
	if z < h {
		g = g + 4
		w = h
		x = z
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	A = ak
	goto Q
S:
	m.StepsLeft = b - 1
	Fn5649(m, y)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	h = aj
	goto T
y:
	B = base.B2i32(an != 4)
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C != 0 {
		goto U
	}
V:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if D == 0 {
		d = e
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if ap <= 0 {
		d = e
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if 0 < aq {
		goto W
	}
	F = D
X:
	av = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, F)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(G)+156)) = 0
	d = G
e:
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 2
	ax = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if ax != 0 {
		goto f
	}
	H = 111
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if c == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ay != 0 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, _consts[110]))
	if az == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[111]))
	if aA == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if J != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if K != 0 {
		goto ab
	}
ac:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	f = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if base.B2i32(f == j)|base.B2i32(k == f) == j {
		goto ad
	}
ae:
	if k != 0 {
		goto af
	}
ag:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 0 {
		goto ah
	}
ai:
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if N != 0 {
		goto aj
	}
ak:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 0 {
		goto al
	}
am:
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if P != 0 {
		goto an
	}
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Q != 0 {
		goto ap
	}
aq:
	R = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if R != 0 {
		goto ar
	}
as:
	S = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if S != 0 {
		goto at
	}
au:
	aV = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[aV].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = aX
av:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U == 0 {
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aY&1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5265(m, U)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a0 - 1
h:
	goto B
U:
	m.StepsLeft = b - 1
	Fn5395(m, C)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto V
W:
	E = e
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn5372(m, E+108)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(i)+152))
	if 0 < at {
		E = i
		goto aw
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+160))
	F = au
	goto X
Y:
	T = I
	goto av
Z:
	m.StepsLeft = b - 1
	Fn5350(m, J)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5357(m, K)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5434(m, f)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	Fn5394(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto ae
af:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn5434(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b - 1
	Fn5394(m, k)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5764(m, l0, L)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto ai
aj:
	aL = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto ak
al:
	aN = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto am
an:
	aP = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[aP].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5392(m, Q)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto aq
ar:
	aS = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn5501(m, S)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto au
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto D
E:
	a5 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[a5].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn5126(m, W)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto H
I:
	a8 = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[a8].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5501(m, Y)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, L, r, i, s, t, N, O, P, Q, R, e, j, S, k int32
	var l, u, T, v, U, V, W, X, w, Y, Z, aa, ab, ac, f, x int32
	var y, ad, ae, af, ag, ah, ai, z, aj, ak, al, am, an, ao, ap, aq int32
	var A, ar, B, as, g, at, C, au, av, n, o, aw, ax, ay, az, aA int32
	var D, aB, aC, aD, E, aE, aF, aG, aH, aI, F, aJ, aK, aL, G, aM int32
	var H, aN, aO, aP, I, aQ, aR, aS, aT, aU, h, aV, p, aW, q, aX int32
	var J, aY, aZ int32
	var K int64
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, d+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l6 == 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	A = Fn5036(m, aq, l6)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	m.StepsLeft = b - 1
	B = Fn5036(m, A, 8756649)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = B
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = K
	m.StepsLeft = b - 1
	Fn5839(m, l0, l2, l1, 2, g, g, g, B, d+-32)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if J != 0 {
		goto n
	}
h:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	if l4 != 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	aT = Fn5036(m, aS, 8761975)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	h = aT
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aV == 2 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	q = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, l2, l1, 2, q, q, q, h, d+-48)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	az = Fn5042(m, d+-8)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn5036(m, ay, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	m.StepsLeft = b - 1
	aC = Fn5036(m, D, 8686400)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aC
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[aE].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	aw = Fn5022(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aw
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	if n != 0 {
		goto i
	}
	o = 0
	goto c
k:
	m.StepsLeft = b - 1
	au = Fn5036(m, C, 8695286)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = au
	goto j
m:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l3 != 0 {
		goto r
	}
	if r == 2 {
		goto s
	}
	m.StepsLeft = b - 1
	ao = Fn5036(m, i, 8685536)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	goto b
r:
	if r == 2 {
		goto t
	}
	s = 8721480
u:
	m.StepsLeft = b - 1
	t = Fn5036(m, i, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch O - 4 {
	case 0, 1:
		goto v
	default:
	case 10:
		goto w
	case 11:
		goto x
	}
d:
	e = 8721939
e:
	m.StepsLeft = b - 1
	j = Fn5036(m, t, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	if k&256 != 0 {
		l = 8548443
		goto l
	}
	if k&64 != 0 {
		l = 8545851
		goto l
	}
	if k&128 == 0 {
		v = j
		goto y
	}
	l = 8546834
l:
	m.StepsLeft = b - 1
	u = Fn5036(m, j, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	v = u
y:
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch U - 4 {
	case 0, 1:
		goto z
	default:
	case 10:
		goto A
	case 11:
		goto B
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	m.StepsLeft = b - 1
	w = Fn5036(m, v, 8707930)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if Z != 0 {
		goto C
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if y != 0 {
		goto D
	}
E:
	if x == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	af = Fn5022(m, 8389038)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ah = Fn5036(m, af, x)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn5036(m, ah, 8388869)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if f == 0 {
		C = z
		goto k
	}
	m.StepsLeft = b - 1
	ak = Fn5036(m, z, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = ak
	goto j
t:
	s = 8721527
	goto u
x:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+60)))
	if R&1 != 0 {
		goto d
	}
	e = 8721180
	goto e
w:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if Q&2 != 0 {
		goto d
	}
	e = 8721180
	goto e
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if P&8 != 0 {
		goto d
	}
	e = 8721180
	goto e
B:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+60)))
	if X&1 == 0 {
		goto b
	}
	goto f
A:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if W&2 != 0 {
		goto f
	}
	goto b
z:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+48)))
	if V&8 != 0 {
		goto f
	}
	goto b
C:
	m.StepsLeft = b - 1
	aa = Fn5036(m, w, 8664807)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aa
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = ac
	goto c
D:
	ad = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto E
F:
	if f != 0 {
		o = f
		goto c
	}
	C = 0
	goto k
s:
	m.StepsLeft = b - 1
	am = Fn5036(m, i, 8685572)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = am
	goto b
o:
	m.StepsLeft = b - 1
	aG = Fn5023(m, l4)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG
	aI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	F = Fn5036(m, aI, 8707788)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	m.StepsLeft = b - 1
	aK = Fn5042(m, d+-8)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn5036(m, F, aK)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if H != 0 {
		goto G
	}
	I = G
H:
	m.StepsLeft = b - 1
	aQ = Fn5036(m, I, 8756648)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = aQ
	goto p
G:
	aN = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[aN].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = aP
	goto H
q:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	m.StepsLeft = b - 1
	Fn5839(m, l0, l2, l1, 2, l5, p, p, h, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto g
n:
	aY = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	m.T0[aY].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6099(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, f, g, I, J, K, af, ag, c, w, j, L, ah, ai, N int32
	var aj, x, k, h, l, O, ak, al, am, an, ao, n, ap, y, aq, o int32
	var ar, P, d, Q, z, p, q, r, R, as, at, au, av, aw, A, ax int32
	var B, S, e, T, C, s, t, u, U, ay, az, aA, aB, aC, V, W int32
	var aD, aE, aF, aG, aH, X, aI, aJ, Y, D, Z, E, aK, aL, aM, aN int32
	var aa, F, ab, G, aO, aP, aQ, aR, ac, H, ad, v, aS int32
	_, _, _, _, _, _ = ah, an, av, aB, aL, aP
	i = 0
	ae = m.G0
	f = ae - 32
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = *(*int32)(unsafe.Add(a, uint32(g)+16))
	J = 9
	K = I + J
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = K
	af = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = af + J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	c = g
	w = base.B2i32(base.B2i32(ag == i) == i)
	j = K
	L = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto j
	}
	x = j
	k = j
	h = L
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l == 32 {
		goto c
	}
	if 2 <= uint32((l-9)&255) {
		goto l
	}
	if l != 10 {
		goto c
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak + O
m:
	ac = h + 1
	if ac < h {
		goto n
	}
	H = ac
o:
	ad = 1
	v = k + ad
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aS != 0 {
		x = x + ad
		k = v
		h = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	w = 0
	j = v
	L = H
	goto i
j:
	m.StepsLeft = b - 1
	ah = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		aj = *(*int32)(unsafe.Add(a, uint32(N)+16))
		c = N
		w = 1
		j = aj
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aR + 1
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if 5 <= h {
		goto q
	}
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8758587
	n = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 65, 3, n, n, n, n, 8461360, f+16)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	y = Fn6062(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if y == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = y
	P = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = Q
	p = Q
	q = P
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if r == 32 {
		goto d
	}
	if 2 <= uint32((r-9)&255) {
		goto v
	}
	if r != 10 {
		goto d
	}
	R = 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = R
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = as + R
w:
	aa = q + 1
	if aa < q {
		goto x
	}
	F = aa
y:
	ab = 1
	G = p + ab
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO != 0 {
		z = z + ab
		p = G
		q = F
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	m.StepsLeft = b - 1
	aP = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	P = F
	goto t
l:
	if l != 13 {
		goto p
	}
	goto c
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < am-x {
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8761466
	o = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 68, 3, o, o, o, o, 8461360, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
d:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aN + 1
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	if q < 5 {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if at&64 != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 249 < au-z {
		goto e
	}
	m.StepsLeft = b - 1
	av = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	A = Fn6082(m, l0, f+28, 1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if A|B != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = A
	S = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = T
	s = T
	t = S
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if u == 32 {
		goto f
	}
	if 2 <= uint32((u-9)&255) {
		goto E
	}
	if u != 10 {
		goto f
	}
	U = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ay + U
F:
	Y = t + 1
	if Y < t {
		goto G
	}
	D = Y
H:
	Z = 1
	E = s + Z
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aK != 0 {
		C = C + Z
		s = E
		t = D
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	m.StepsLeft = b - 1
	aL = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	S = D
	goto C
v:
	if r != 13 {
		goto z
	}
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 1
	goto B
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aJ + 1
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	if t < 5 {
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if az&64 != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 249 < aA-C {
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aD != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32, int32, int32))(m, aE, y, B, A)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if base.B2i32(X == 62)|base.B2i32(X == 91) == 0 {
		goto J
	}
K:
	m.G0 = f + 32
	m.StepsLeft = b
	return
E:
	if u != 13 {
		goto I
	}
	goto f
J:
	m.StepsLeft = b - 1
	Fn6018(m, l0, 61, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto K
G:
	D = 2147483647
	goto H
x:
	F = 2147483647
	goto y
n:
	H = 2147483647
	goto o
}
func Fn6252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, x, S, T, U, d, y, k, f, V, n, W, X, z, Y, Z int32
	var q, A, aa, B, ab, C, ac, D, h, l, ad, ae, r, af, i, E int32
	var F, G, s, ag, H, p, t, I, c, e, ah, o, ai, aj, J, ak int32
	var K, al, u, L, am, N, an, O, ao, P, ap, j, g, aq, ar, as int32
	var v, at, Q, R int32
	w = base.I32_div_s(l0, int32(128))
	x = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(x)%32))+uint32(_consts[112]))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S<<8+10513408+(l0-w<<7)<<(uint(x)%32)))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T*12)+uint32(_consts[113]))))
	d = l1
	y = 0
	k = U
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l3) <= uint32(d) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(l4 == 0)|base.B2i32(uint32(f) < 192) != 0 {
		h = f
		l = 1
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	n = V & 63
	if f&32 == 0 {
		goto f
	}
	if f&16 == 0 {
		goto g
	}
	if f&8 == 0 {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	q = 63
	A = Z & q
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	B = aa & q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	C = ab & q
	if f&4 == 0 {
		goto i
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	D = 6
	h = ac&63 | (f<<30&1073741824 | n<<24 | C<<18 | B<<12 | A<<(uint(D)%32))
	l = D
b:
	ad = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[114])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&33554430)+uint32(_consts[112]))))
	r = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8+10513408+h&127<<(uint(r)%32)))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(af*12)+uint32(_consts[113]))))
	E = 0
	if base.B2i32(int32(uint32(ad)>>(uint(i)%32))&r == E)|base.B2i32((base.B2i32(k != 13)|base.B2i32(i != 14)|y)&r == E) != 0 {
		goto c
	}
	F = 11
	if base.B2i32(k != F)|base.B2i32(i != F) == 0 {
		goto j
	}
k:
	v = 14
	at = base.B2i32(k == v)
	if k == v {
		goto l
	}
	Q = i
m:
	if i != 3 {
		goto n
	}
	R = Q
o:
	d = d + l
	y = at & base.B2i32(i == 13)
	k = R
	goto e
p:
	m.StepsLeft = b
	return d
c:
	goto p
f:
	h = f<<6&1984 | n
	l = 2
	goto b
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h = W&63 | (f<<12&61440 | n<<6)
	l = 3
	goto b
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	z = 63
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h = X&z | (f<<18&1835008 | n<<12 | Y&z<<6)
	l = 4
	goto b
i:
	h = f<<24&50331648 | n<<18 | C<<12 | B<<6 | A
	l = 5
	goto b
j:
	if l4 == 0 {
		goto q
	}
	G = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = G - 1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if ag < -64 {
		G = s
		goto r
	}
	H = s
s:
	p = H
	t = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(l2) {
		goto d
	}
	if l4 != 0 {
		goto u
	}
	P = p - 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	j = P
	g = ap
a:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&33554430)+uint32(_consts[112]))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<8+10513408+g&127<<1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar*12)+uint32(_consts[113]))))
	if as != 11 {
		goto d
	}
	p = j
	t = t + 1
	goto t
q:
	H = d - 1
	goto s
v:
	if t&1 != 0 {
		goto c
	}
	goto k
d:
	goto v
u:
	I = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = I - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e&192 == 128 {
		I = c
		goto w
	}
	if uint32(e) < 192 {
		j = c
		g = e
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	o = ah & 63
	if e&32 == 0 {
		goto x
	}
	if e&16 == 0 {
		goto y
	}
	if e&8 == 0 {
		goto z
	}
	K = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	u = 63
	L = al & u
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	N = am & u
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	O = an & u
	if e&K == 0 {
		goto A
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	j = c
	g = ao&63 | (e<<30&1073741824 | o<<24 | O<<18 | N<<12 | L<<6)
	goto a
x:
	j = c
	g = e<<6&1984 | o
	goto a
y:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	j = c
	g = ai&63 | (e<<12&61440 | o<<6)
	goto a
z:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	J = 63
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	j = c
	g = aj&J | (e<<18&1835008 | o<<12 | ak&J<<6)
	goto a
A:
	j = c
	g = e<<24&50331648 | o<<18 | O<<12 | N<<6 | L
	goto a
l:
	Q = v
	goto m
n:
	R = i
	goto o
}
func Fn6439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, V, u, g, W, X, h, Y, Z, i, aa, ab, ac, j, ad int32
	var k, v, ae, af, ag, ah, ai, l, aj, n, d, w, x, ak, al, am int32
	var y, an, ao, ap, aq, z, ar, as, at, A, B, C, au, av, aw, ax int32
	var D, o, E, e, F, ay, az, aA, G, aB, H, p, q, I, aC, J int32
	var aD, K, aE, aF, aG, L, N, r, aH, aI, aJ, aK, O, aL, aM, s int32
	var aN, aO, P, aP, Q, aQ, aR, aS, aT, R, aU, S, t, aV, aW, T int32
	var aX, c int32
	U = m.G0
	f = U - 16
	m.G0 = f
	m.StepsLeft = b - 1
	Fn6401(m, l3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l1 < 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) <= uint32(l1) {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = aj
l:
	d = l1 + n
	if d != 0 {
		goto m
	}
	w = 0
	m.StepsLeft = b - 1
	x = Fn6398(m, 1, w, w)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	D = x
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = E + d
	switch l2 - 1 {
	case 0:
		goto o
	case 1, 2, 3:
		goto p
	case 4:
		goto b
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	default:
	}
e:
	G = d + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = G - aB
	q = E + G
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != H {
		goto u
	}
	switch l2 - 3 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	aV = Fn6408(m, S, t)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		c = t
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = T
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = T
	c = t
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
m:
	A = 0
	if A < l1 {
		goto y
	}
	B = A
z:
	m.StepsLeft = b - 1
	C = Fn6398(m, n, B, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	if d != 0 {
		goto A
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = ax
	goto n
k:
	if l1 == l {
		goto C
	}
	if uint32(l1) <= uint32(l) {
		c = l1
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	y = Fn6398(m, am, l1, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = y
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = ap + aq
	if z == 0 {
		c = l1
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, as, at, z)
	c = l1
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(0-l1) <= uint32(u) {
		n = u
		goto l
	}
	switch l2 - 1 {
	case 0, 1, 2, 3, 4:
		goto D
	default:
	case 6:
		goto E
	case 7:
		goto F
	}
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ac = Fn6408(m, l0, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto G
	}
	k = 0
	m.StepsLeft = b - 1
	v = Fn6398(m, 1-l1, k, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	af = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = ai
	c = k
	goto c
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	c = 0
	goto c
F:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[115]))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	c = 0
	goto c
D:
	g = *(*int32)(unsafe.Add(a, _consts[115]))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	c = 0
	goto c
G:
	j = *(*int32)(unsafe.Add(a, _consts[115]))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	c = 0
	goto c
C:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	c = l1
	goto c
y:
	B = l1
	goto z
A:
	av = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, av, aw, d)
	goto B
h:
	m.StepsLeft = b - 1
	Fn6401(m, l3)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	goto b
f:
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	aM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	s = Fn6398(m, aL, aM, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	aO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(aO+d-P))) = uint8(P)
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Q = Fn6406(m, aP, s)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aS
	m.StepsLeft = b - 1
	Fn6401(m, f+12)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	R = Q
	goto h
i:
	N = 0
	m.StepsLeft = b - 1
	r = Fn6398(m, L+1, N, N)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aK
	R = r
	goto h
d:
	if d != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = aG
	goto i
o:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if aF <= 4 {
		goto b
	}
	goto d
q:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 < aA {
		goto d
	}
	goto e
r:
	if o != 1 {
		goto b
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if az <= 0 {
		goto e
	}
	goto d
s:
	if o != 0 {
		goto b
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if ay <= 0 {
		goto e
	}
	goto d
p:
	F = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 5 < F {
		goto d
	}
	if F == 5 {
		goto e
	}
	goto b
u:
	I = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aC == 0 {
		p = p + I
		q = q + I
		goto t
	}
	goto d
x:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if d == 0 {
		L = H
		goto i
	}
	K = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e-K))))
	if aE&129 == K {
		goto b
	}
	goto f
v:
	if d == 0 {
		goto b
	}
	J = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e-J))))
	if aD&J != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn6814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, n, L, N, O, P, Q, o, R, p, S, T, U, V, q int32
	var W, X, Y, Z, aa, ab, ac, ad, r, ae, s, af, ag, ah, ai, aj int32
	var ak, t, al, u, am, an, ao, ap, v, aq, w, x, y, ar, as, at int32
	var au, f, av, aw, ax, ay, az, h, aA, aB, aC, z, aD, aE, i, aF int32
	var aG, aH, aI, aJ, A, aK, B, aL, aM, aN, aO, g, aP, aQ, aR, aS int32
	var aT, j, aU, aV, aW, C, aX, aY, k, aZ, a0, D, E, a1, a2, a3 int32
	var a4, a5, a6, F, a7, a8, a9, G, ba, bb, bc, H, bd, be, l, bf int32
	var bg, bh, bi, bj, bk, I, bl, bm, bn, bo, J, bp, K, d int32
	_ = X
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto j
	}
	m.StepsLeft = b - 1
	X = Fn6744(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return l2
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return d
k:
	base.MemoryFill(m, I, int32(0), int32(48))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(bm)+40)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+44))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = bp | K
	d = c + K
	goto b
f:
	goto k
l:
	c = c + 1
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3482
	m.StepsLeft = b
	return c
m:
	bi = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[116])))
	if bi != 255 {
		goto l
	}
	m.StepsLeft = b - 1
	bj = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		d = l2
		goto b
	}
	goto d
n:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(aH)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+40))
	if aJ != aK {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = 2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B + aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = B
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = aO
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aP == aQ {
		D = g
		goto g
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aR&16 == 0 {
		goto o
	}
	j = g
p:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if aU&1 != 0 {
		goto q
	}
	C = j
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	k = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, l0, C, aX)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	if k != 0 {
		D = k
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a0 != 0 {
		d = l2
		goto b
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = 2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = y
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = au
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if av == aw {
		I = f
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ax&16 == 0 {
		goto s
	}
	h = f
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if aA&1 != 0 {
		goto u
	}
	z = h
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	i = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l0, z, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	if i != 0 {
		I = i
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aG != 0 {
		d = l2
		goto b
	}
	goto c
w:
	if e != 47 {
		goto x
	}
	m.StepsLeft = b - 1
	ag = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		d = l2
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	t = aj + ak + 2
	al = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	u = Fn6668(m, ai, t, al-t)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(an)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if ap != aq {
		goto d
	}
	w = v
	x = 3457
	goto h
j:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = e - 9
	if base.B2i32(23 < uint32(n))|base.B2i32(int32(1)<<(uint(n)%32)&8388635 == 0) != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	L = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		d = l2
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = P + Q + 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	p = Fn6668(m, O, o, R-o)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	U = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	W = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if V != W {
		goto d
	}
	w = q
	x = 3462
	goto h
a:
	m.StepsLeft = b
	return 0
x:
	if e != 62 {
		goto m
	}
	m.StepsLeft = b - 1
	Z = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		d = l2
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = ac + ad + 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	s = Fn6668(m, ab, r, ae-r)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if s != 0 {
		goto n
	}
	goto e
s:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = az
	goto t
u:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = aC
	goto v
g:
	E = 0
	base.MemoryFill(m, D, E, int32(48))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(a2)+40)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = c
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+44))
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = a7 | 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a8&16 == E {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(G)+44)))
	if ba&1 != 0 {
		goto A
	}
	H = G
B:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	l = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, l0, H, bd)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
	if l == 0 {
		goto C
	}
	base.MemoryFill(m, l, int32(0), int32(48))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bh
	m.StepsLeft = b
	return c + 1
o:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = aT
	goto p
q:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = aW
	goto r
y:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = bc
	goto B
C:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bg != 0 {
		d = l2
		goto b
	}
	goto c
	goto c
}
func Fn6895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, av, aw, ax, ay, d, az, aA, f, y, aB, aC, e, aD, K, L int32
	var aE, aF, aG, N, aH, aI, O, aJ, aK, aL, aM, P, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, p, aZ, a0, a1, Q, R, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, q, r, ba, bb, S, c, T, bc, bd, U int32
	var V, z, s, A, B, W, X, C, Y, Z, aa, ab, ac, ad, be, bf int32
	var ae, bg, h, bh, bi, k, l, D, bj, bk, bl, i, bm, bn, bo, bp int32
	var bq, br, bs, bt, E, F, af, ag, ah, bu, ai, aj, bv, bw, bx, G int32
	var H, ak, al, am, by, an, ao, bz, bA, t, u, ap, bB, bC, bD, bE int32
	var bF, bG, v, w, aq, bH, bI, bJ, bK, n, I, bL, bM, bN, j, bO int32
	var bP, bQ, bR, bS, bT, x, J, bU, ar, bV, bW, bX, bY, bZ, b0, as int32
	var b1, b2, g, o, at, b3, b4 int32
	_, _, _, _, _, _, _, _ = aF, aK, aQ, aS, aX, aZ, a3, a8
	au = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch au - 2 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	case 3:
		goto v
	}
w:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(as)+124))
	if b1 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3537
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 1
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if at != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = c
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b3
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = c
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b4)+60)) = c
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(ae)+52)) = g
	goto c
g:
	g = 2
	goto b
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bZ == b0 {
		goto d
	}
	goto w
h:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bW == 0 {
		goto C
	}
D:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bY)+144)) = 3
	m.StepsLeft = b
	return 1
t:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = x + bT
	if uint32(bS) <= uint32(J) {
		goto i
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ar = bU - 9
	if base.B2i32(23 < uint32(ar))|base.B2i32(int32(1)<<(uint(ar)%32)&8388627 == 0) != 0 {
		goto i
	}
	x = x + 1
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3537
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	d = Fn6910(m, l0, ay, 2)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if d != 0 {
		goto F
	}
	c = 0
G:
	if c == 0 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if T != 16 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bc != 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bd != 19 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+64))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if V == 0 {
		goto I
	}
	z = 8427134
	s = U
	A = 18
	B = V
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(A == W)|(base.B2i32(B != X)|base.B2i32(X == W)) != 0 {
		aa = s
		ab = B
		goto K
	}
	C = 1
	Y = s + C
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z != 0 {
		z = z + C
		s = Y
		A = A - C
		B = Z
		goto J
	}
	aa = Y
	ab = 0
K:
	ac = aa
	ad = ab
L:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad-be == 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 5)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+124))
	if bg != 0 {
		goto c
	}
	h = 1
	if T != 16 {
		g = h
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bh&4 != 0 {
		g = h
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bi == 0 {
		goto l
	}
	k = -24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bq == br {
		goto O
	}
P:
	k = k + 8
	goto M
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aw = Fn6915(m, l0, l1, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto h
	}
	goto d
a:
	m.StepsLeft = b
	return 0
F:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if y != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
m:
	m.StepsLeft = b - 1
	aS = Fn2567(m, d+56, f, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aU == 0 {
		goto n
	}
R:
	m.StepsLeft = b - 1
	aZ = Fn2567(m, d - -64, f, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if a1 != 0 {
		goto S
	}
	Q = 2
T:
	q = Q
e:
	r = q
f:
	if r != 0 {
		goto U
	}
	S = d
V:
	c = S
	goto G
o:
	r = 0
	goto f
n:
	r = 2
	goto f
W:
	R = d - -64
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	a3 = Fn2567(m, R, f, a2)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if a5 == 0 {
		q = N
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	m.StepsLeft = b - 1
	a8 = Fn2572(m, R, f, a6, a7)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto o
X:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	aX = Fn2572(m, L, f, aV, aW)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if p != 0 {
		goto W
	}
	goto R
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aC
	e = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if e == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if K != 33 {
		goto Y
	}
	O = d - -64
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	aK = Fn2567(m, O, f, aJ)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if aM == 0 {
		goto n
	}
	P = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN == P {
		q = P
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	aQ = Fn2572(m, O, f, aO, aP)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = 0
	goto f
Y:
	if K != 24 {
		goto m
	}
	L = d + 56
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	aF = Fn2567(m, L, f, aE)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	N = 2
	aH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aH == 0 {
		q = N
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aI != 0 {
		goto X
	}
	goto o
S:
	Q = 0
	goto T
U:
	m.StepsLeft = b - 1
	ba = Fn6687(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	S = ba
	goto V
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	goto h
I:
	ac = U
	ad = 0
	goto L
l:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bv == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bw != 58 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	G = 8570313
	H = bx
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[119]))))
	am = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[119]))))
	if base.B2i32(ak == am)|base.B2i32(al != an) == am {
		goto aa
	}
	if an == al {
		g = h
		goto b
	}
p:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bz == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bA == 0 {
		goto ab
	}
ac:
	v = 10778128
	w = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 2 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(aq) <= uint32(bH) {
		goto ae
	}
af:
	v = v + 8
	w = w + 1
	goto ad
N:
	l = -440
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(D) <= uint32(bj) {
		goto ah
	}
ai:
	l = l + 8
	goto ag
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	i = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != D {
		goto ak
	}
al:
	if uint32(D) <= uint32(i) {
		g = h
		goto b
	}
	goto ai
ak:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bk+i))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[119]))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bl+i))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[119]))))
	if bn == bp {
		i = i + 1
		goto aj
	}
	goto al
O:
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	E = bs
	F = bt
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[119]))))
	ah = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[119]))))
	if base.B2i32(af == ah)|base.B2i32(ag != ai) == ah {
		goto an
	}
	if ai == ag {
		g = h
		goto b
	}
	goto P
an:
	aj = 1
	E = E + aj
	F = F + aj
	goto am
aa:
	ao = 1
	G = G + ao
	H = H + ao
	goto Z
r:
	n = -16
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(I) <= uint32(bL) {
		goto ap
	}
aq:
	n = n + 8
	goto ao
ab:
	t = 10778128
	u = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 2 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(ap) <= uint32(bB) {
		goto as
	}
at:
	t = t + 8
	u = u + 1
	goto ar
au:
	if uint32(u) < 2 {
		g = h
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bF == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bG == 0 {
		goto r
	}
	goto ac
s:
	goto au
as:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	bE = Fn2578(m, bC, bD, ap)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto s
	}
	goto at
av:
	if uint32(w) < 2 {
		goto g
	}
	goto r
q:
	goto av
ae:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	bK = Fn2578(m, bI, bJ, aq)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		goto q
	}
	goto af
ap:
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != I {
		goto ax
	}
ay:
	if uint32(I) <= uint32(j) {
		goto g
	}
	goto aq
ax:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bM+j))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[119]))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bN+j))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119]))))
	if bP == bR {
		j = j + 1
		goto aw
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto B
aA:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = J
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bV + x
	goto az
i:
	goto aA
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto D
x:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 4)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+52)) = 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = c
	goto A
}
func Fn6924(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, j, f, az, cn, aA, co, t, aB, aC, cp, cq, u, cr, cs, aD int32
	var aE, ct, H, I, cu, aF, cv, cw, aG, J, cx, aH, K, L, g, p int32
	var cy, N, aI, aJ, cz, O, v, aK, cA, aL, aM, aN, aO, cB, aP, P int32
	var aQ, Q, aR, aS, aT, R, cC, aU, aV, aW, cD, aX, aY, cE, S, aZ int32
	var a0, w, cF, cG, cH, a1, cI, a2, T, cJ, cK, cL, cM, cN, a3, cO int32
	var x, a4, a5, a6, a7, cP, a8, U, a9, h, V, cQ, cR, ba, W, bb int32
	var bc, cS, bd, X, be, Y, bf, bg, bh, Z, cT, bi, bj, bk, cU, cV int32
	var bl, c, y, q, aa, r, ab, bm, bn, cW, ac, z, bo, cX, bp, bq int32
	var br, ad, bs, bt, bu, ae, bv, af, bw, bx, by, ag, cY, bz, bA, bB int32
	var cZ, bC, ah, bD, ai, bE, bF, bG, aj, c0, bH, bI, bJ, c1, bK, c2 int32
	var i, c3, bL, c4, A, c5, c6, c7, ak, c8, c9, al, bM, da, bN, bO int32
	var db, am, an, dc, B, dd, de, df, ao, dg, dh, ap, bP, di, bQ, dj int32
	var k, bR, bS, bT, dk, dl, l, dm, dn, do, bU, bV, C, dp, dq, dr int32
	var bW, ds, dt, du, dv, dw, bX, bY, dx, dy, dz, s, n, dA, dB, dC int32
	var o, dD, bZ, dE, e, dF, dG, d, dH, D, dI, dJ, dK, aq, dL, dM int32
	var ar, b0, dN, b1, dO, b2, dP, E, as, at, b3, b4, b5, dQ, b6, b7 int32
	var b8, b9, ca, dR, cb, au, cc, av, cd, ce, cf, aw, dS, cg, ch, ci int32
	var dT, ax, cj, dU, dV, F, ay, dW, ck, cl, dX, dY, cm, dZ int32
	_ = cw
	G = 0
	j = m.G0
	f = j + -64
	m.G0 = f
	az = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC != 0 {
		goto t
	}
	u = G
u:
	cr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cr != az {
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cs != 2 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = aE<<2 + ct - 4
	I = aE
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	if u != cu {
		H = H - 4
		I = I - 1
		goto v
	}
	aF = 1
x:
	if aF != 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	cw = Fn2339(m, cv)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = f - -64
	m.StepsLeft = b
	return
t:
	cp = *(*int32)(unsafe.Add(a, uint32(aB)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+aC<<2-4)))
	u = cq
	goto u
e:
	aG = 4
	J = G
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 7 < uint32(J&65535) {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	K = aA - aG + aH<<2
	L = aH
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	if g == 12719044 {
		goto f
	}
	p = L - 1
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cy != az {
		K = K - 4
		L = p
		goto z
	}
	N = j + -4
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aI)))
	O = aJ<<2 + cz - 4
	v = aJ
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto B
	}
	aK = v - 1
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if g != cA {
		O = O - 4
		v = aK
		goto A
	}
	if N != 0 {
		aM = aK
		goto i
	}
	aO = 1
C:
	if aO == 0 {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aX)))
	S = cE + aY<<2 - 4
	aZ = aY + 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = aZ - 1
	if a0 != 0 {
		goto F
	}
G:
	a1 = 0
H:
	if a1 == 0 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if T != 0 {
		goto J
	}
K:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 22)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	a3 = cN
L:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+60))
	x = cO
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	if uint32(a3) <= uint32(x) {
		goto N
	}
	a4 = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(t+x<<(uint(a4)%32))))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if base.B2i32(197 < uint32(a6))|base.B2i32(7 < uint32(a7)) == 0 {
		goto O
	}
	a8 = 0
P:
	U = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if base.B2i32(a8 != 0) == 0 {
		goto Q
	}
	a9 = U << 2
	h = *(*int32)(unsafe.Add(a, uint32(t+a9)))
	if h != 0 {
		goto R
	}
N:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	ba = V
	W = cQ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = W - 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+bc<<2)))
	if cS != g {
		ba = bb
		W = bc
		goto S
	}
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	Y = 0
	bf = X + 1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = bf - 1
	if bg == 0 {
		goto a
	}
	bh = 4
	Z = Y - bh
	cT = *(*int32)(unsafe.Add(a, uint32(Y+(be+X<<2)-bh)))
	if cT != g {
		Y = Z
		bf = bg
		goto U
	}
	bi = -4 - Z
	if bi != 0 {
		goto V
	}
W:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = cU - 1
a:
	goto f
w:
	aF = 0
	goto x
j:
	aO = aN
	goto C
i:
	*(*int32)(unsafe.Add(a, uint32(N))) = aM
	aN = base.B2i32(v != 0)
	goto j
B:
	aL = 0
	if N == aL {
		aN = aL
		goto j
	}
	aM = 0
	goto i
D:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 23)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Q = 0
	aR = P + 1
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = aR - 1
	if aS == 0 {
		goto Y
	}
	aT = 4
	R = Q - aT
	cC = *(*int32)(unsafe.Add(a, uint32(Q+(aQ+P<<2)-aT)))
	if cC != g {
		Q = R
		aR = aS
		goto X
	}
	aU = -4 - R
	if aU != 0 {
		goto Z
	}
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = cD - 1
Y:
	goto a
b:
	m.StepsLeft = b
	return
Z:
	aV = aQ + P<<2 + R
	base.MemoryCopy(m, aV, aV+4, aU)
	goto aa
F:
	w = *(*int32)(unsafe.Add(a, uint32(S)))
	if g == w {
		goto ab
	}
	cF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	cH = Fn6886(m, cF, cG, 8)
	a = m.M
	b = m.StepsLeft
	if cH == 0 {
		S = S - 4
		aZ = a0
		goto E
	}
	goto G
ab:
	a1 = w
	goto H
I:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 25)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	goto a
J:
	cJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+T<<2-4)))
	if g == cK {
		a3 = T
		goto L
	}
	goto K
R:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(t+cV<<2-4)))
	c = h
	y = a9 + (t - aG)
	q = p
	aa = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == aa {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(y)))
	if g != r {
		goto ad
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dc != 0 {
		goto ae
	}
af:
	bQ = j + -12
	dj = m.G0
	k = dj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	if bl != 0 {
		l = bl
		goto k
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if bT == bR {
		l = bR
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bS)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+bT<<2-4)))
	l = dl
k:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if dm != 1 {
		s = l
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dn != 2 {
		n = l
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bU = do - 178
	if base.B2i32(11 < uint32(bU))|base.B2i32(int32(1)<<(uint(bU)%32)&2371 == 0) != 0 {
		n = l
		goto g
	}
	m.StepsLeft = b - 1
	bV = Fn6853(m, l0, 181, k+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C = Fn6853(m, l0, 178, k+8)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto ag
	}
	if C != 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if ds == 0 {
		goto m
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bW)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	s = du
c:
	if s != 0 {
		n = s
		goto g
	}
	o = 0
d:
	m.G0 = k + 16
	if o == 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if dD == 1 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn6703(m, o, c)
	a = m.M
	b = m.StepsLeft
ai:
	bZ = j + -60
	base.MemoryFill(m, bZ, int32(0), int32(48))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
	dE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dE
	m.StepsLeft = b - 1
	e = Fn6908(m, l0, bZ, 2)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	if e == 0 {
		goto aj
	}
	dG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	d = dG
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto al
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if D == 0 {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if d == dI {
		goto am
	}
	aq = D
an:
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	if dL != d {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(aq)+36)) = dM
n:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b0 != 0 {
		goto ao
	}
ap:
	if ar != 0 {
		goto aq
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if b1 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
at:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	dO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dO
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = d
	d = dH
	goto ak
O:
	cP = *(*int32)(unsafe.Add(a, uint32(a6<<5+12487520+a7<<2)))
	a8 = cP & a4
	goto P
Q:
	x = U + 1
	goto M
V:
	bj = be + X<<2 + Z
	base.MemoryCopy(m, bj, bj+4, bi)
	goto W
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if b2 != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = e
av:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	dP = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dP
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(p) < uint32(as) {
		goto aw
	}
ax:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if uint32(q) < uint32(b8) {
		goto ay
	}
	b9 = b8
az:
	m.StepsLeft = b - 1
	ca = Fn2340(m, b7, b9, e)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ca
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	av = 0
	cd = au + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = cd - 1
	if ce == 0 {
		goto aB
	}
	cf = 4
	aw = av - cf
	dS = *(*int32)(unsafe.Add(a, uint32(av+(cc+au<<2)-cf)))
	if dS != g {
		av = aw
		cd = ce
		goto aA
	}
	cg = -4 - aw
	if cg != 0 {
		goto aC
	}
aD:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = dT - 1
aB:
	ax = j + -8
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(cj)))
	F = 0
	ay = dV
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F != dU {
		goto aF
	}
	ck = 0
	if ax == ck {
		goto h
	}
	cl = ck
aG:
	*(*int32)(unsafe.Add(a, uint32(ax))) = cl
h:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(f)+56))
	m.StepsLeft = b - 1
	cm = Fn2340(m, dX, dY+1, e)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cm
	if cm == 0 {
		J = J + 1
		goto y
	}
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto a
ad:
	ab = j + -12
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(bm)))
	ac = bn<<2 + cW - 4
	z = bn
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto aJ
	}
	bo = z - 1
	cX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r != cX {
		ac = ac - 4
		z = bo
		goto aI
	}
	if ab != 0 {
		bq = bo
		goto o
	}
	ad = 1
aK:
	bs = 0
	bt = aa + 1
	if base.B2i32(ad == bs)|base.B2i32(uint32(bt) < 4) == bs {
		goto aL
	}
	if ad == 0 {
		goto aM
	}
	bK = j + -60
	base.MemoryFill(m, bK, int32(0), int32(48))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	c2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = c2
	m.StepsLeft = b - 1
	i = Fn6908(m, l0, bK, 2)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto b
	}
	if i == 0 {
		goto aH
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(aA+bL<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if c4 != 0 {
		goto aN
	}
aO:
	if c == h {
		goto aP
	}
	bN = q
aQ:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bO != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	db = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = db
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = c
	am = i
	an = bN
p:
	c = am
	y = y - 4
	q = an
	aa = bt
	goto ac
q:
	ad = br
	goto aK
o:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bq
	br = base.B2i32(z != 0)
	goto q
aJ:
	bp = 0
	if ab == bp {
		br = bp
		goto q
	}
	bq = 0
	goto o
aL:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	af = 0
	bw = ae + 1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = bw - 1
	if bx == 0 {
		goto aU
	}
	by = 4
	ag = af - by
	cY = *(*int32)(unsafe.Add(a, uint32(af+(bv+ae<<2)-by)))
	if cY != r {
		af = ag
		bw = bx
		goto aT
	}
	bz = -4 - ag
	if bz != 0 {
		goto aV
	}
aW:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = cZ - 1
aU:
	am = c
	an = q
	goto p
aV:
	bA = bv + ae<<2 + ag
	base.MemoryCopy(m, bA, bA+4, bz)
	goto aW
aM:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ai = 0
	bE = ah + 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = bE - 1
	if bF == 0 {
		goto aY
	}
	bG = 4
	aj = ai - bG
	c0 = *(*int32)(unsafe.Add(a, uint32(ai+(bD+ah<<2)-bG)))
	if c0 != r {
		ai = aj
		bE = bF
		goto aX
	}
	bH = -4 - aj
	if bH != 0 {
		goto aZ
	}
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = c1 - 1
aY:
	am = c
	an = q
	goto p
aZ:
	bI = bD + ah<<2 + aj
	base.MemoryCopy(m, bI, bI+4, bH)
	goto a0
aN:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if A == 0 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if c == c5 {
		goto a1
	}
	ak = A
a2:
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if c8 != c {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ak)+36)) = c9
r:
	al = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bM != 0 {
		goto a3
	}
a4:
	if al != 0 {
		goto a5
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto aO
a1:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = c7
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = al
	goto a4
a5:
	da = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = da
	goto a6
aP:
	bN = bL + 1
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = c
	goto aS
ae:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B == 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if c == dd {
		goto a7
	}
	ao = B
a8:
	dg = *(*int32)(unsafe.Add(a, uint32(ao)+36))
	if dg != c {
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ao)+36)) = dh
s:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bP != 0 {
		goto a9
	}
ba:
	if ap != 0 {
		goto bb
	}
bc:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto af
a7:
	de = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = df
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(bP)+24)) = ap
	goto ba
bb:
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ap)+20)) = di
	goto bc
g:
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dA != 181 {
		o = n
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dB != 2 {
		o = n
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)+92))
	o = dC
	goto d
m:
	s = 0
	goto c
l:
	dv = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if dv != 0 {
		goto bd
	}
	dw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bX = dw - 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if uint32(dx) <= uint32(bX) {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bY)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+bX<<2)))
	s = dz
	goto c
ag:
	if C != 0 {
		goto be
	}
bf:
	dr = *(*int32)(unsafe.Add(a, uint32(bV)+92))
	o = dr
	goto d
be:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(dp) <= uint32(dq) {
		goto l
	}
	goto bf
bd:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	s = C
	goto c
ah:
	m.StepsLeft = b - 1
	Fn6705(m, o, c)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto a
am:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = dK
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b0)+24)) = ar
	goto ap
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = dN
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b1)+20)) = d
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b2)+20)) = e
	goto av
aw:
	at = p + 1
	if uint32(at) < uint32(as) {
		goto bg
	}
	b6 = p
bh:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = b6
	goto ax
bg:
	b3 = (as - at) << 2
	if b3 != 0 {
		goto bi
	}
bj:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b6 = dQ - 1
	goto bh
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	b5 = 2
	base.MemoryCopy(m, b4+p<<(uint(b5)%32), b4+at<<(uint(b5)%32), b3)
	goto bj
ay:
	b9 = q
	goto az
aC:
	ch = cc + au<<2 + aw
	base.MemoryCopy(m, ch, ch+4, cg)
	goto aD
aF:
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if h != dW {
		F = F + 1
		ay = ay + 4
		goto aE
	}
	if ax != 0 {
		cl = F
		goto aG
	}
	goto h
	goto h
}
func Fn7025(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, al, c, am, an, H, g, I, ao, ap, aq, q, ar, J, as, r int32
	var at, au, s, t, av, aw, u, ax, ay, K, az, aA, v, aB, aC, aD int32
	var aE, aF, aG, L, aH, aI, w, aJ, aK, aL, N, aM, x, aN, aO, O int32
	var aP, aQ, h, aR, aS, aT, P, aU, aV, aW, o, aX, aY, aZ, a0, Q int32
	var a1, a2, y, a3, a4, a5, R, a6, e, S, i, j, a7, z, a8, a9 int32
	var ba, T, bb, k, bc, U, bd, A, B, be, bf, bg, C, bh, bi, bj int32
	var V, bk, l, n, bl, bm, bn, W, bo, bp, D, bq, X, br, E, bs int32
	var bt, F, Y, bu, Z, aa, bv, ab, bw, ac, bx, ad, by, bz, ae, af int32
	var p, ag, bA, ah, ai, aj, G, bB, f, ak, bC, bD, bE, bF int32
	var bG int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn7037(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if g != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c
m:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	m.StepsLeft = b - 1
	q = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if J == 10 {
		goto n
	}
	s = q
	t = J
o:
	if t != 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	x = c + 8
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	m.StepsLeft = b - 1
	O = Fn6994(m, s, x, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if O != 0 {
		f = O
		goto d
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+56))
	switch aS - 10 {
	case 0:
		goto q
	default:
		e = h
	case 2:
		goto r
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if S == 22 {
		goto h
	}
	if S != 12 {
		goto c
	}
	i = c + 24
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch j - 124 {
	case 0:
		goto s
	case 1:
		goto c
	case 2:
		k = 1
		goto f
	default:
	}
	if j != 36 {
		goto t
	}
	k = 4
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if U != 0 {
		A = U
		B = i
		goto i
	}
b:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+52))
	m.StepsLeft = b
	return bF
a:
	m.StepsLeft = b
	return 0
k:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
l:
	I = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if I != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	ao = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = c
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = c
	goto v
n:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+56))
	s = r
	t = au
	goto o
c:
	ak = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = ak
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+51)) = uint8(bD)
	m.StepsLeft = b
	return ak
d:
	m.StepsLeft = b
	return f
h:
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(af)+24))
	ag = p & -261633
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA == 0 {
		G = ag | (p&261632 + 512)
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 262144 <= uint32(p) {
		goto w
	}
	ai = 512
	if ah != 1 {
		goto x
	}
	aj = p&511 | ai
y:
	G = aj
j:
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = G
z:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = 0
	goto d
g:
	bl = *(*int32)(unsafe.Add(a, uint32(l)+56))
	switch bl - 1 {
	case 0, 4:
		goto A
	default:
		goto c
	}
i:
	be = *(*int32)(unsafe.Add(a, uint32(A)+56))
	if be != 12 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bf != 61 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if bi != 10 {
		l = C
		n = B
		goto g
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if V != 0 {
		l = V
		n = B
		goto g
	}
	goto b
p:
	if t != 12 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if av != 124 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)+56))
	if ay != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 5
	K = 2
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.StepsLeft = b - 1
	v = Fn2358(m, aA, K)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if v == 0 {
		f = K
		goto d
	}
	aC = 42
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+1)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.StepsLeft = b - 1
	L = Fn6994(m, u, c+8, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L != 0 {
		f = L
		goto d
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if aK != 10 {
		e = w
		goto e
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if N != 0 {
		e = N
		goto e
	}
	goto b
r:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aV != 124 {
		e = h
		goto e
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if aY != 1 {
		goto B
	}
	bG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bG
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	m.StepsLeft = b - 1
	Q = Fn6994(m, o, x, a0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if Q != 0 {
		f = Q
		goto d
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if a4 != 10 {
		e = y
		goto e
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if R != 0 {
		e = R
		goto e
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if P != 0 {
		e = P
		goto e
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	A = o
	B = c + 24
	goto i
s:
	k = 2
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if a9 != 10 {
		l = z
		n = i
		goto g
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if T != 0 {
		l = T
		n = i
		goto g
	}
	goto b
D:
	k = 5
	goto f
t:
	if j == 42 {
		goto D
	}
	if j == 61 {
		goto C
	}
	if j != 94 {
		goto c
	}
	k = 3
	goto f
A:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	m.StepsLeft = b - 1
	W = Fn6994(m, l, n+8, bn)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if W != 0 {
		f = W
		goto d
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	D = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+56))
	if X == 10 {
		goto E
	}
	F = X
	Y = D
F:
	if F == 22 {
		goto h
	}
	if F != 1 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if Z != 105 {
		goto G
	}
	aa = 1
H:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aa
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if ac == 10 {
		goto I
	}
	ae = ac
J:
	if ae != 22 {
		goto c
	}
	goto h
E:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	E = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)+56))
	F = bt
	Y = E
	goto F
G:
	if Z != 115 {
		goto c
	}
	aa = 2
	goto H
I:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	ae = bz
	goto J
w:
	if ah != 1 {
		goto z
	}
	G = ag | 512
	goto j
x:
	aj = ai
	goto y
}
func Fn7526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ay, bh, o, bi, az, z, bj, aA, w, N, bk, aB, bl, aC, O int32
	var aD, P, Q, aE, bm, aF, A, aG, k, bn, bo, bp, bq, br, bs, d int32
	var bt, bu, bv, bw, bx, by, aH, R, aI, aJ, aK, bz, h, aL, i, B int32
	var bA, S, C, aM, T, bB, U, bC, bD, aN, bE, aO, aP, aQ, aR, V int32
	var W, bF, e, l, bG, bH, bI, x, bJ, bK, p, bL, aS, aT, aU, aV int32
	var bM, bN, bO, q, c, bP, g, X, bQ, r, Y, bR, Z, aa, aW, bS int32
	var aX, aY, aZ, ab, ac, bT, ad, a0, ae, af, a1, bU, ag, bV, a2, f int32
	var n, D, bW, j, ah, bX, bY, ai, aj, a3, bZ, a4, a5, a6, ak, al int32
	var b0, am, a7, E, F, b1, G, an, s, b2, t, ao, b3, ap, aq, a8 int32
	var b4, a9, ba, bb, ar, as, b5, at, bc, au, av, bd, b6, aw, ax, b7 int32
	var b8, u, b9, ca, cb, y, cc, cd, v, ce, be, cf, cg, ch, bf, H int32
	var ci, bg int32
	var I, J, K int64
	_ = bC
	L = 0
	if l0 == L {
		o = L
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ay == 0 {
		o = L
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	o = bh
g:
	if o == 0 {
		goto x
	}
	if o == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if az == 0 {
		goto h
	}
	z = az
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bj == 1 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if aA != 0 {
		z = aA
		goto y
	}
h:
	w = 0
A:
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	if w == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, _consts[125]))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if aB == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bl = Fn6525(m, aB, bk)
	a = m.M
	b = m.StepsLeft
	aC = bl
D:
	if aC == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aD = 8522088
	if O == aD {
		goto E
	}
	if O == 0 {
		goto F
	}
	P = O
	Q = aD
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aE != bm {
		goto H
	}
	aF = 1
	if aE != 0 {
		P = P + aF
		Q = Q + aF
		goto G
	}
	A = 1
c:
	if A == 0 {
		goto i
	}
	aG = w + 12
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	if k == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bn != 1 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	bp = Fn6526(m, k, bo)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	br = Fn5025(m, bq, 8554524)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto j
	}
k:
	aG = k + 24
	goto I
x:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
z:
	w = z
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	m.StepsLeft = b
	return 0
d:
	bP = *(*int32)(unsafe.Add(a, _consts[84]))
	if c != bP {
		goto J
	}
K:
	bf = c
L:
	H = bf
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	ci = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ci&64 != 0 {
		goto M
	}
	bg = 262
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bg
	m.StepsLeft = b
	return 0
m:
	bz = m.G0
	h = bz - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	aL = aK + 12
	i = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(aL)))
	if B != 0 {
		goto P
	}
	if i != 0 {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, _consts[84]))
	q = bO
b:
	m.G0 = h + 16
	c = q
	goto d
i:
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = bs
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bt != 1 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	bv = Fn6526(m, d, bu)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto R
	}
S:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if by != 1 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		d = aH
		goto e
	}
o:
	R = d
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if aI != 0 {
		d = aI
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aJ != 0 {
		R = aJ
		goto T
	}
	d = 0
	goto e
C:
	aC = 0
	goto D
E:
	A = 1
	goto c
F:
	A = 0
	goto c
H:
	A = 0
	goto c
U:
	if k != 0 {
		aK = k
		goto m
	}
	c = N
	goto d
j:
	goto U
V:
	if d == 0 {
		c = N
		goto d
	}
	aK = d
	goto m
n:
	goto V
R:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	bx = Fn5025(m, bw, 8554524)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto n
	}
	goto S
P:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if 1 < uint32(bA-3) {
		V = i
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if S == 0 {
		V = i
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn10596(m, S)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto W
	}
	U = C
X:
	m.StepsLeft = b - 1
	bC = Fn5011(m, h+8, U, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = aN
	aP = U
	aQ = bE
Y:
	if C != 0 {
		goto Z
	}
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = aP
	V = aR
p:
	aL = B + 24
	i = V
	goto O
W:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = aM + C
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(T) < uint32(bB) {
		aO = i
		aP = T
		aQ = aM
		goto Y
	}
	U = T
	goto X
Z:
	base.MemoryCopy(m, aO+aQ+16, S, C)
	goto aa
Q:
	W = 0
	bF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(i+bF)+16)) = uint8(W)
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == W {
		q = W
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(bG) <= uint32(l) {
		goto ab
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bH&64 != 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI != 1 {
		goto q
	}
	m.StepsLeft = b - 1
	x = Fn4983(m, e, 1, l, 24)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l
	bK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bK & -513
	q = x
	goto b
ab:
	q = e
	goto b
q:
	m.StepsLeft = b - 1
	p = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l) < uint32(aS) {
		goto ac
	}
	aT = aS
ad:
	aU = aT + 1
	if aU != 0 {
		goto ae
	}
af:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bM&64 != 0 {
		q = p
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bN - 1
	q = p
	goto b
ac:
	aT = l
	goto ad
ae:
	aV = 16
	base.MemoryCopy(m, p+aV, e+aV, aU)
	goto af
J:
	g = c + 16
	X = *(*int32)(unsafe.Add(a, _consts[127]))
	bQ = m.G0
	r = bQ - 32
	I = 0
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(r))) = I
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y == 0 {
		goto ag
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if bR != 0 {
		goto ah
	}
	af = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = af + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g+af))))
	if bU == Y {
		af = a1
		goto ai
	}
	ag = a1 - 1
r:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = g + bV
	f = ag + g
	n = g
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(a2) {
		goto aj
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(b8)
	u = n - g
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != b9 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ch & -513
	goto K
ag:
	ag = 0
	goto r
ah:
	Z = X + 1
	aa = Y
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = r + int32(uint32(aa)>>3)&28
	bS = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = int32(int64(bS) | int64(aX<<(uint(aa)%32)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aY != 0 {
		Z = Z + aX
		aa = aY
		goto al
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aZ == 0 {
		ae = g
		goto t
	}
	ab = g
	ac = aZ
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(ac)>>3)&28)))
	if int32(uint32(bT)>>(uint(ac)%32))&1 == 0 {
		ae = ab
		goto t
	}
	ad = ab + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a0 != 0 {
		ab = ad
		ac = a0
		goto am
	}
	ae = ad
t:
	ag = ae - g
	goto r
aj:
	D = *(*int32)(unsafe.Add(a, _consts[127]))
	bW = m.G0
	j = bW - 32
	m.G0 = j
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ah != 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	bY = Fn10588(m, f, base.I32_extend8_s(ah))
	a = m.M
	b = m.StepsLeft
	E = bY
f:
	m.G0 = j + 32
	F = E - f
	if f != n {
		goto ap
	}
	G = D
aq:
	an = n + F
	s = f + F
	b2 = m.G0
	t = b2 - 32
	K = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(t))) = K
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ao == 0 {
		goto ar
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if b3 != 0 {
		goto as
	}
	av = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = av + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+av))))
	if b6 == ao {
		av = bd
		goto at
	}
	aw = bd - 1
u:
	ax = aw + s
	if uint32(a2) <= uint32(ax) {
		f = ax
		n = an
		goto s
	}
	b7 = 32
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(b7)
	f = ax
	n = an + 1
	goto s
au:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(j))) = J
	ai = D + 1
	aj = ah
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = j + int32(uint32(aj)>>3)&28
	bZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = int32(int64(bZ) | int64(a4<<(uint(aj)%32)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if a5 != 0 {
		ai = ai + a4
		aj = a5
		goto av
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a6 == 0 {
		E = f
		goto f
	}
	ak = f
	al = a6
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(al)>>3)&28)))
	if int32(uint32(b0)>>(uint(al)%32))&1 != 0 {
		E = ak
		goto f
	}
	am = ak + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a7 != 0 {
		ak = am
		al = a7
		goto aw
	}
	E = am
	goto f
an:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if bX != 0 {
		goto au
	}
	goto ao
ap:
	if F != 0 {
		goto ax
	}
ay:
	b1 = *(*int32)(unsafe.Add(a, _consts[127]))
	G = b1
	goto aq
ax:
	base.MemoryCopy(m, n, f, F)
	goto ay
ar:
	aw = 0
	goto u
as:
	ap = G + 1
	aq = ao
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = t + int32(uint32(aq)>>3)&28
	b4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = int32(int64(b4) | int64(a9<<(uint(aq)%32)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if ba != 0 {
		ap = ap + a9
		aq = ba
		goto az
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bb == 0 {
		au = s
		goto v
	}
	ar = s
	as = bb
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(as)>>3)&28)))
	if int32(uint32(b5)>>(uint(as)%32))&1 == 0 {
		au = ar
		goto v
	}
	at = ar + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bc != 0 {
		ar = at
		as = bc
		goto aA
	}
	au = at
v:
	aw = au - s
	goto u
ak:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ca&64 != 0 {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb != 1 {
		goto w
	}
	m.StepsLeft = b - 1
	y = Fn4983(m, c, 1, u, 24)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = u
	cd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = cd & -513
	H = y
	goto l
w:
	m.StepsLeft = b - 1
	v = Fn4978(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	be = u + 1
	if be != 0 {
		goto aB
	}
aC:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cf&64 != 0 {
		bf = v
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg - 1
	H = v
	goto l
aB:
	base.MemoryCopy(m, v+16, g, be)
	goto aC
M:
	bg = 6
	goto N
}
func Fn7657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, ar, c, I, x, p, k, f, e, as, at, au, q, J, y, av int32
	var z, aw, ax, K, ay, r, L, N, O, A, az, aA, aB, P, aC, Q int32
	var R, aD, B, aE, S, s, C, T, U, V, aF, W, X, t, Y, u int32
	var aG, aH, aI, Z, aJ, aa, ab, ac, v, aK, aL, aM, aN, ad, aO, ae int32
	var af, g, aP, aQ, aR, ag, aS, aT, aU, w, ah, D, aV, E, aW, aX int32
	var ai, aY, aj, ak, al, aZ, a0, F, G, a1, n, d, h, a2, a3, a4 int32
	var o, a5, a6, l, a7, am, an, ao, ap, a8, a9, ba, i, j, aq int32
	_, _, _, _, _ = aw, aA, aH, aL, aW
	H = 0
	ar = m.G0
	c = ar - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if x == H {
		goto e
	}
	p = I + 16
	k = p
	f = H
	e = p
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = base.B2i32(uint32(p+x) <= uint32(e))
	if uint32(p+x) <= uint32(e) {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+at))))
	if au != 0 {
		goto h
	}
	af = k
	g = f
i:
	aP = *(*int32)(unsafe.Add(a, _consts[128]))
	if aP == 0 {
		k = af
		f = g
		e = e + 1
		goto f
	}
	if g != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[84]))
	i = aU
	j = 6
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	aq = as
l:
	m.G0 = c + 48
	m.StepsLeft = b
	return aq
e:
	aq = 1
	goto l
g:
	w = e - k
	if f != 0 {
		goto m
	}
	E = w
n:
	m.StepsLeft = b - 1
	aW = Fn5011(m, c+8, E, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	ak = aY
	al = E
o:
	if w != 0 {
		goto p
	}
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = al
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F != 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, _consts[84]))
	i = ba
	j = 262
	goto b
h:
	q = e - k
	if f != 0 {
		goto s
	}
	z = q
t:
	m.StepsLeft = b - 1
	aw = Fn5011(m, c+8, z, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = z
	L = K
	N = ay
u:
	if q != 0 {
		goto v
	}
w:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = r
	A = r + 2
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(az) <= uint32(A) {
		goto x
	}
	Q = O
	R = r
y:
	aD = 8998
	*(*uint16)(unsafe.Add(a, uint32(R+Q)+16)) = uint16(aD)
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(S)
	s = aE
	C = c + 16
	T = S
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 10
	V = base.I32_div_u_s(s, U)
	aF = s - V*U | 48
	*(*uint8)(unsafe.Add(a, uint32(C+30))) = uint8(aF)
	W = 1
	X = C - W
	t = T + W
	if 9 < uint32(s) {
		s = V
		C = X
		T = t
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B)+12))
	u = Y + t
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aG) <= uint32(u) {
		goto A
	}
	aa = Y
	ab = B
B:
	if t != 0 {
		goto C
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = u
	v = u + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(aK) <= uint32(v) {
		goto E
	}
	ad = ac
F:
	aO = 59
	*(*uint8)(unsafe.Add(a, uint32(ad+v+15))) = uint8(aO)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = v
	af = e + 1
	g = ae
	goto i
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = J + q
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(y) < uint32(av) {
		r = y
		L = f
		N = J
		goto u
	}
	z = y
	goto t
a:
	m.StepsLeft = b
	return 0
v:
	base.MemoryCopy(m, L+N+16, k, q)
	goto w
x:
	m.StepsLeft = b - 1
	aA = Fn5011(m, c+8, A, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = aC
	goto y
A:
	m.StepsLeft = b - 1
	aH = Fn5011(m, c+8, u, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aJ
	ab = Z
	goto B
C:
	base.MemoryCopy(m, aa+ab+16, X+31, t)
	goto D
E:
	m.StepsLeft = b - 1
	aL = Fn5011(m, c+8, v, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = aN
	goto F
j:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aQ&64 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = aR - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto k
m:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = ah + w
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(D) < uint32(aV) {
		aj = f
		ak = ah
		al = D
		goto o
	}
	E = D
	goto n
p:
	base.MemoryCopy(m, aj+ak+16, k, w)
	goto q
r:
	G = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*uint8)(unsafe.Add(a, uint32(F+a1)+16)) = uint8(G)
	n = 262
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == G {
		i = G
		j = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(a2) <= uint32(h) {
		goto G
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a3&64 != 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4 != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn4983(m, d, 1, h, 24)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a6 & -513
	i = o
	j = n
	goto b
G:
	i = d
	j = n
	goto b
d:
	m.StepsLeft = b - 1
	l = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(h) < uint32(am) {
		goto H
	}
	an = am
I:
	ao = an + 1
	if ao != 0 {
		goto J
	}
K:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a8&64 != 0 {
		i = l
		j = n
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a9 - 1
	i = l
	j = n
	goto b
H:
	an = h
	goto I
J:
	ap = 16
	base.MemoryCopy(m, l+ap, d+ap, ao)
	goto K
}
func Fn7807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, aR, c, Z, aS, h, d, aa, n, u, ab, D, ac, ad, ae, E int32
	var af, o, p, i, F, v, ag, G, H, q, I, w, J, K, ah, aT int32
	var aU, ai, r, L, aj, s, ak, N, al, x, aV, am, aW, j, an, y int32
	var O, P, ao, ap, aq, ar, z, Q, A, as, at, au, av, aw, R, S int32
	var ax, t, ay, T, az, U, aX, aY, e, f, k, V, aA, W, aB, B int32
	var aC, aD, aE, aZ, l, aF, aG, aH, aI, aJ, aK, aL, aM, C, aN, aO int32
	var aP, aQ, a0, a1, X int32
	var Y int64
	g = 0
	aR = m.G0
	c = aR - 256
	m.G0 = c
	if l1 != 0 {
		goto j
	}
	aS = 0
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(aS)
	X = g
c:
	m.G0 = c + 256
	m.StepsLeft = a
	return X
a:
	J = 0
	K = base.B2i32(w != J) & I
	*(*uint8)(unsafe.Add(b, uint32(G-K))) = uint8(J)
	ah = w - K
	if ah == J {
		X = g
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if aT != 0 {
		goto k
	}
	if q != 0 {
		goto l
	}
	ai = 32
m:
	if K != 0 {
		goto n
	}
	r = q
o:
	if r == 0 {
		goto d
	}
	if c != 0 {
		goto p
	}
q:
	am = 0
	aW = m.G0
	j = aW - 32
	Y = 0
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = Y
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = Y
	*(*int64)(unsafe.Add(b, uint32(j))) = Y
	an = r >> 31
	y = r ^ an - an
	O = j + 23
	P = am
	ao = am
	ap = 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 0
	if base.B2i32(y == aq)&base.B2i32(ap <= P) == aq {
		goto s
	}
	A = O
	as = ao
t:
	at = 0
	if base.B2i32(at <= r)|base.B2i32(uint32(A) <= uint32(j)) == at {
		goto u
	}
	aw = A
	R = as
v:
	S = c + 32
	if S != 0 {
		goto w
	}
x:
	aY = m.G0
	e = aY - 192
	m.G0 = e
	f = 0
	k = 8707513
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if V != 0 {
		goto z
	}
	aO = f
A:
	aP = 0
	*(*uint8)(unsafe.Add(b, uint32(aO+e))) = uint8(aP)
	if l0 == aP {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	if aQ == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l0, e)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto f
	}
g:
	m.G0 = e + 192
d:
	X = ah
	goto c
B:
	h = l2
	d = Z
	aa = l1
	n = g
	u = g
	ab = 1
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = base.B2i32(uint32(d) < 161) & base.B2i32(uint32((d-127)&255) < 162)
	if D == 0 {
		goto D
	}
	if ab == 0 {
		goto E
	}
	if n != 0 {
		goto F
	}
	af = d
G:
	o = h
	p = af
	i = u
	F = 1
h:
	v = aa + 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ag == 0 {
		G = o
		H = v
		q = p
		I = D
		w = i
		goto a
	}
	if uint32(i) < 79 {
		h = o
		d = ag
		aa = v
		n = p
		u = i
		ab = F
		goto C
	}
	G = o
	H = v
	q = p
	I = D
	w = i
	goto a
j:
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if Z != 0 {
		goto B
	}
	G = l2
	H = l1
	q = g
	I = 1
	w = g
	goto a
D:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(d)
	ac = 1
	o = h + ac
	p = n
	i = u + ac
	F = 0
	goto h
E:
	ad = 32
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(ad)
	if d == ad {
		goto H
	}
	ae = d
I:
	E = 1
	o = h + E
	p = ae
	i = u + E
	F = E
	goto h
H:
	ae = n
	goto I
F:
	af = n
	goto G
k:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8583429)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU == 0 {
		goto d
	}
f:
	m.StepsLeft = a
	return 0
l:
	ai = q
	goto m
n:
	r = ai
	goto o
p:
	L = 0
	if l1 == L {
		x = L
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aj == 0 {
		x = L
		goto b
	}
	s = 0
	ak = aj
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(s+c))) = uint8(ak)
	N = s + 1
	al = int32(*(*uint8)(unsafe.Add(b, uint32(s+(l1+1)))))
	if al == 0 {
		x = N
		goto b
	}
	if uint32(s) < 30 {
		s = N
		ak = al
		goto J
	}
	x = N
b:
	aV = 0
	*(*uint8)(unsafe.Add(b, uint32(x+c))) = uint8(aV)
	goto q
s:
	ar = 1
	z = O - ar
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(y&15)+uint32(_consts[129]))))
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(Q)
	if uint32(j) < uint32(z) {
		y = int32(uint32(y) >> 4)
		O = z
		P = P + ar
		ao = Q
		ap = 2
		goto r
	}
	A = z
	as = Q
	goto t
u:
	au = A - 1
	av = 45
	*(*uint8)(unsafe.Add(b, uint32(au))) = uint8(av)
	aw = au
	R = av
	goto v
w:
	ax = 0
	if R == ax {
		U = ax
		goto i
	}
	t = 0
	ay = R
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(t+S))) = uint8(ay)
	T = t + 1
	az = int32(*(*uint8)(unsafe.Add(b, uint32(t+(aw+1)))))
	if az == 0 {
		U = T
		goto i
	}
	if uint32(t) < 30 {
		t = T
		ay = az
		goto K
	}
	U = T
i:
	aX = 0
	*(*uint8)(unsafe.Add(b, uint32(S+U))) = uint8(aX)
	goto x
z:
	aA = 0
	if base.B2i32(c == aA)|base.B2i32(V != 64) == aA {
		goto L
	}
	aB = V
M:
	aK = k
	aL = aB
N:
	*(*uint8)(unsafe.Add(b, uint32(f+e))) = uint8(aL)
	aM = 1
	C = f + aM
	aN = aK + aM
O:
	if uint32(C) < 191 {
		f = C
		k = aN
		goto y
	}
	aO = C
	goto A
P:
	B = -1
	aC = c - 32
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = B + 1
	aE = aC + 32
	if B == 8 {
		goto R
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[130]))))
	if aZ != W {
		B = aD
		aC = aE
		goto Q
	}
R:
	if 7 < uint32(aD) {
		aK = k + 1
		aL = W
		goto N
	}
	l = 0
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(l+aE))))
	aG = 0
	if base.B2i32(aF == aG)|base.B2i32(31 < uint32(l)) == aG {
		goto T
	}
	aJ = l + f
U:
	C = aJ
	aN = k + 2
	goto O
L:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k)+1)))
	if W != 0 {
		goto P
	}
	aB = 64
	goto M
T:
	*(*uint8)(unsafe.Add(b, uint32(l+(f+e)))) = uint8(aF)
	aH = 191
	aI = l + 1
	if f+aI != aH {
		l = aI
		goto S
	}
	aJ = aH
	goto U
e:
	m.StepsLeft = a - 1
	Fn7788(m, e)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto f
	}
	goto g
	goto g
}
func Fn8105(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aV, d, aW, Z, aX, w, l, aY, aZ, x, a0, aa, ab, H, I int32
	var ac, ad, a1, a2, ae, y, af, z, ag, a3, J, ah, a4, K, a5, a6 int32
	var ai, a7, a8, L, a9, ba, aj, bb, bc, N, ak, bd, be, bf, bg, n int32
	var o, p, q, r, bh, O, bi, P, bj, Q, bk, bl, R, bm, c, bn int32
	var al, am, an, s, S, A, B, bo, bp, bq, br, bs, T, C, ao, ap int32
	var aq, bt, D, ar, as, at, au, av, aw, ax, ay int32
	var U, V float64
	var E, h, e, az, i, aA, F, aB, aC, t, aD, aE, W, aF, j, f float32
	var aG, k, aH, G, aI, aJ, u, aK, aL, X, aM, aN, aO, aP, Y, v float32
	var bu, bv, aQ, bw, bx, aR, aS, aT, aU float32
	var by, bz int64
	g = 0
	aV = m.G0
	d = aV - 48
	m.G0 = d
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aW != 4 {
		goto l
	}
	w = l0 + 48
	l = *(*int32)(unsafe.Add(a, _consts[131]))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aY == 8 {
		goto m
	}
	J = l
n:
	ah = 1
	if J == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n = 0
	o = w
	p = ah
	q = a4 + 16
	r = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, r, p, q, n, o)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if 256 <= uint32(O) {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if 256 <= uint32(P) {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if 256 <= uint32(Q) {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(bl-40)))
	bm = m.G0
	c = bm - 80
	m.G0 = c
	bn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
	if bn == 0 {
		goto s
	}
	ay = P<<8 + O<<16 + Q
t:
	m.G0 = c + 80
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	goto c
l:
	Z = 4
	m.StepsLeft = b - 1
	Fn671(m, Z, Z)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		n = 0
		o = g
		p = g
		q = g
		r = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	K = l0 - -64
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a5 == 4 {
		goto u
	}
	ai = 2
	m.StepsLeft = b - 1
	a7 = Fn696(m, K, d+44, ai)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto h
	}
	n = 0
	o = K
	p = ai
	q = g
	r = 9
	goto b
m:
	if l == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if x == l {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if a0&1 != 0 {
		goto v
	}
	ae = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = base.B2i32(y == l)
	if y == l {
		z = af
		goto e
	}
	if y != 0 {
		ae = y
		goto w
	}
	z = af
e:
	ag = z
x:
	if ag != 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[131]))
	J = a3
	goto n
v:
	aa = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aa == 0 {
		goto y
	}
	ab = aa + 1
	H = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ab - 1
	ac = 0
	ad = base.B2i32(I != ac)
	if I == ac {
		z = ad
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+288))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+H)))
	if a2 != l {
		ab = I
		H = H + 4
		goto z
	}
	z = ad
	goto e
y:
	ag = 0
	goto x
o:
	n = 18
	o = w
	p = ah
	q = g
	r = 9
	goto b
h:
	L = l0 + 80
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a9 == 4 {
		goto A
	}
	aj = 3
	m.StepsLeft = b - 1
	bb = Fn696(m, L, d+40, aj)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto i
	}
	n = 0
	o = L
	p = aj
	q = g
	r = 9
	goto b
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a6
	goto h
i:
	N = l0 + 96
	ak = 4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bd == ak {
		goto B
	}
	m.StepsLeft = b - 1
	bf = Fn696(m, N, d+36, 4)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto g
	}
	n = 0
	o = N
	p = ak
	q = g
	r = 9
	goto b
A:
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ba
	goto i
B:
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = be
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = 255
	m.StepsLeft = b - 1
	Fn679(m, 2, 8691698, d)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 3, 8691698, d+16)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 255
	m.StepsLeft = b - 1
	Fn679(m, 4, 8691698, d+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
s:
	al = *(*int32)(unsafe.Add(a, uint32(R)+12))
	am = 0
	if am < al {
		goto C
	}
	an = am
D:
	U = float64(255)
	s = R + 3088
	S = 1
	A = -1
	B = g
	E = float32(0)
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == an {
		ay = A
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if bo == 0 {
		goto F
	}
	aw = S
	ax = A
	aU = E
G:
	s = s + 4
	S = aw
	A = ax
	B = B + 1
	E = aU
	goto E
C:
	an = al
	goto D
F:
	bp = *(*int32)(unsafe.Add(a, uint32(s-1024)))
	bq = *(*int32)(unsafe.Add(a, uint32(s-3072)))
	br = *(*int32)(unsafe.Add(a, uint32(s-2048)))
	V = float64(255)
	*(*float32)(unsafe.Add(a, uint32(c)+72)) = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(br), V))
	*(*float32)(unsafe.Add(a, uint32(c)+68)) = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(bq), V))
	*(*float32)(unsafe.Add(a, uint32(c)+76)) = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(bp), V))
	*(*float32)(unsafe.Add(a, uint32(c)+64)) = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(Q), U))
	*(*float32)(unsafe.Add(a, uint32(c)+60)) = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(P), U))
	*(*float32)(unsafe.Add(a, uint32(c)+56)) = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(O), U))
	by = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	bs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bs
	T = c + 16
	C = c + 44
	h = *(*float32)(unsafe.Add(a, uint32(T)+4))
	e = *(*float32)(unsafe.Add(a, uint32(T)+8))
	if base.F32_lt(e, h) != 0 {
		goto H
	}
	az = e
I:
	i = *(*float32)(unsafe.Add(a, uint32(T)))
	if base.F32_lt(e, i) != 0 {
		goto J
	}
	aA = e
K:
	ao = base.F32_gt(h, i)
	if ao != 0 {
		goto L
	}
	F = aA
M:
	if base.F32_gt(e, i) != 0 {
		goto N
	}
	aB = e
O:
	if base.F32_gt(e, h) != 0 {
		goto P
	}
	aC = e
Q:
	if ao != 0 {
		goto R
	}
	t = aC
S:
	if base.F32_ne(F, t) != 0 {
		goto T
	}
	aF = float32(-1)
U:
	*(*float32)(unsafe.Add(a, uint32(C)+4)) = t
	*(*float32)(unsafe.Add(a, uint32(C))) = aF
	*(*float32)(unsafe.Add(a, uint32(C)+8)) = base.F32_sub(float32(1), F)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bt
	bz = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = bz
	D = c + 32
	j = *(*float32)(unsafe.Add(a, uint32(c)+4))
	f = *(*float32)(unsafe.Add(a, uint32(c)+8))
	if base.F32_lt(f, j) != 0 {
		goto V
	}
	aG = f
W:
	k = *(*float32)(unsafe.Add(a, uint32(c)))
	if base.F32_lt(f, k) != 0 {
		goto X
	}
	aH = f
Y:
	ar = base.F32_gt(j, k)
	if ar != 0 {
		goto Z
	}
	G = aH
aa:
	if base.F32_gt(f, k) != 0 {
		goto ab
	}
	aI = f
ac:
	if base.F32_gt(f, j) != 0 {
		goto ad
	}
	aJ = f
ae:
	if ar != 0 {
		goto af
	}
	u = aJ
ag:
	if base.F32_ne(G, u) != 0 {
		goto ah
	}
	aM = float32(-1)
ai:
	*(*float32)(unsafe.Add(a, uint32(D)+4)) = u
	*(*float32)(unsafe.Add(a, uint32(D))) = aM
	*(*float32)(unsafe.Add(a, uint32(D)+8)) = base.F32_sub(float32(1), G)
	aN = float32(0)
	aO = *(*float32)(unsafe.Add(a, uint32(C)))
	if base.F32_eq(aO, float32(-1)) != 0 {
		v = aN
		goto f
	}
	aP = *(*float32)(unsafe.Add(a, uint32(D)))
	if base.F32_eq(aP, float32(-1)) != 0 {
		v = aN
		goto f
	}
	Y = base.F32_abs(base.F32_sub(aO, aP))
	if base.F32_gt(Y, float32(3)) == 0 {
		v = Y
		goto f
	}
	v = base.F32_sub(float32(6), Y)
f:
	bu = *(*float32)(unsafe.Add(a, uint32(c)+48))
	bv = *(*float32)(unsafe.Add(a, uint32(c)+36))
	aQ = base.F32_sub(bu, bv)
	bw = *(*float32)(unsafe.Add(a, uint32(c)+52))
	bx = *(*float32)(unsafe.Add(a, uint32(c)+40))
	aR = base.F32_sub(bw, bx)
	aS = base.F32_add(base.F32_add(base.F32_mul(v, v), base.F32_mul(aQ, aQ)), base.F32_mul(aR, aR))
	au = S | base.F32_lt(aS, E)
	if au != 0 {
		goto aj
	}
	aT = E
ak:
	if au != 0 {
		goto al
	}
	av = A
am:
	aw = 0
	ax = av
	aU = aT
	goto G
H:
	az = h
	goto I
J:
	aA = i
	goto K
L:
	F = az
	goto M
N:
	aB = i
	goto O
P:
	aC = h
	goto Q
R:
	t = aB
	goto S
T:
	ap = base.F32_eq(h, t)
	if ap != 0 {
		goto an
	}
	aD = float32(1)
ao:
	aq = base.F32_eq(i, t)
	if aq != 0 {
		goto ap
	}
	aE = aD
aq:
	if aq != 0 {
		W = base.F32_sub(h, e)
		goto j
	}
	if ap != 0 {
		W = base.F32_sub(e, i)
		goto j
	}
	W = base.F32_sub(i, h)
j:
	aF = base.F32_sub(aE, base.F32_div(W, base.F32_sub(F, t)))
	goto U
an:
	aD = float32(5)
	goto ao
ap:
	aE = float32(3)
	goto aq
V:
	aG = j
	goto W
X:
	aH = k
	goto Y
Z:
	G = aG
	goto aa
ab:
	aI = k
	goto ac
ad:
	aJ = j
	goto ae
af:
	u = aI
	goto ag
ah:
	as = base.F32_eq(j, u)
	if as != 0 {
		goto ar
	}
	aK = float32(1)
as:
	at = base.F32_eq(k, u)
	if at != 0 {
		goto at
	}
	aL = aK
au:
	if at != 0 {
		X = base.F32_sub(j, f)
		goto k
	}
	if as != 0 {
		X = base.F32_sub(f, k)
		goto k
	}
	X = base.F32_sub(k, j)
k:
	aM = base.F32_sub(aL, base.F32_div(X, base.F32_sub(G, u)))
	goto ai
ar:
	aK = float32(5)
	goto as
at:
	aL = float32(3)
	goto au
aj:
	aT = aS
	goto ak
al:
	av = B
	goto am
}
func Fn8150(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a0, d, aa, a1, v, k, a2, a3, w, a4, ab, ac, F, G, ad int32
	var ae, a5, a6, af, x, ag, y, ah, a7, H, ai, I, a8, a9, aj, ba int32
	var bb, bc, J, bd, be, ak, bf, bg, K, al, bh, bi, bj, bk, L, bl int32
	var bm, am, bn, bo, N, bp, an, ao, bq, br, f, g, h, i, j, bs int32
	var bt, O, bu, bv, bw, P, bx, c, by, ap, n, bz, o, bA, p, bB int32
	var bC, Q, z, bD, bE, bF, bG, aq, ar, as, at, au, av, R, q, aw int32
	var ax, S, r, ay, az, T, s, aA, aB, U, t, aC, bH, u, aD, aE int32
	var aF, A, V, bI, W, aG, B, aH, X, Y, bJ, aI, aJ, aK, l, C int32
	var Z, D, E, bK, bL, aL, bM, aM, bN, aN, bO, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ int32
	e = 0
	a0 = m.G0
	d = a0 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aa-7) <= 4294967293 {
		goto k
	}
	v = l0 + 48
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a2 == 8 {
		goto l
	}
	H = k
m:
	ai = 1
	if H != 0 {
		goto n
	}
	f = 18
	g = v
	h = ai
	i = e
	j = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, j, h, i, f, g)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
o:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	P = 0
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	c = *(*int32)(unsafe.Add(a, uint32(bx-40)))
	if c == P {
		aY = P
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	if by != 0 {
		goto p
	}
	ap = 4102
q:
	n = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz <= n {
		aY = 1
		goto f
	}
	o = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o < bA {
		goto t
	}
	n = n + 1
	goto r
u:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = bt
	goto c
k:
	m.StepsLeft = b - 1
	Fn671(m, 5, 6)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 == 0 {
		f = 0
		g = e
		h = e
		i = e
		j = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	J = l0 + 80
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bd == 4 {
		goto v
	}
	ak = 3
	m.StepsLeft = b - 1
	bf = Fn696(m, J, d+28, ak)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf != 0 {
		goto h
	}
	f = 0
	g = J
	h = ak
	i = e
	j = 9
	goto a
n:
	bc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f = 0
	g = v
	h = ai
	i = bc + 16
	j = 3
	goto a
d:
	I = l0 - -64
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a8 == 4 {
		goto w
	}
	aj = 2
	m.StepsLeft = b - 1
	ba = Fn696(m, I, d+16, aj)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba != 0 {
		goto g
	}
	f = 0
	g = I
	h = aj
	i = e
	j = 9
	goto a
l:
	if k == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if w == k {
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if a4&1 != 0 {
		goto x
	}
	af = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = base.B2i32(x == k)
	if x == k {
		y = ag
		goto e
	}
	if x != 0 {
		af = x
		goto y
	}
	y = ag
e:
	ah = y
z:
	if ah != 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[131]))
	H = a7
	goto m
x:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if ab == 0 {
		goto A
	}
	ac = ab + 1
	F = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = ac - 1
	ad = 0
	ae = base.B2i32(G != ad)
	if G == ad {
		y = ae
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+288))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+F)))
	if a6 != k {
		ac = G
		F = F + 4
		goto B
	}
	y = ae
	goto e
A:
	ah = 0
	goto z
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a9
	goto g
h:
	K = l0 + 96
	al = 4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bh == al {
		goto C
	}
	m.StepsLeft = b - 1
	bj = Fn696(m, K, d+24, 4)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bj != 0 {
		goto i
	}
	f = 0
	g = K
	h = al
	i = e
	j = 9
	goto a
v:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = be
	goto h
i:
	L = l0 + 112
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bl == 4 {
		goto D
	}
	am = 5
	m.StepsLeft = b - 1
	bn = Fn696(m, L, d+20, am)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn != 0 {
		goto j
	}
	f = 0
	g = L
	h = am
	i = e
	j = 9
	goto a
C:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bi
	goto i
j:
	if aa == 5 {
		goto E
	}
	N = l0 + 128
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if bp == 4 {
		goto F
	}
	ao = 6
	m.StepsLeft = b - 1
	bq = Fn696(m, N, d+12, ao)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if bq != 0 {
		goto u
	}
	f = 0
	g = N
	h = ao
	i = e
	j = 9
	goto a
D:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bm
	goto j
E:
	O = 0
	goto c
F:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	O = an
	goto c
f:
	if aY == 1 {
		goto G
	}
	aZ = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	goto o
p:
	ap = 4101
	goto q
t:
	m.StepsLeft = b - 1
	p = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, o, n)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	if bC != 0 {
		goto I
	}
	z = p << 2
	bD = *(*int32)(unsafe.Add(a, uint32(c+6200+z)))
	bE = *(*int32)(unsafe.Add(a, uint32(z+(c+2064))))
	bF = *(*int32)(unsafe.Add(a, uint32(z+(c+1040))))
	bG = *(*int32)(unsafe.Add(a, uint32(z+(c+16))))
	aq = bE
	ar = bD
	as = bF
	at = bG
J:
	au = at + bu
	av = 0
	if av < au {
		goto K
	}
	R = av
L:
	if 255 <= R {
		goto M
	}
	q = R
N:
	aw = as + bv
	ax = 0
	if ax < aw {
		goto O
	}
	S = ax
P:
	if 255 <= S {
		goto Q
	}
	r = S
R:
	ay = aq + bw
	az = 0
	if az < ay {
		goto S
	}
	T = az
T:
	if 255 <= T {
		goto U
	}
	s = T
V:
	aA = O + ar
	aB = 0
	if aB < aA {
		goto W
	}
	U = aB
X:
	if 127 <= U {
		goto Y
	}
	t = U
Z:
	aC = 0
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	if bH == aC {
		goto aa
	}
	X = r<<8 + q<<16 + s + t<<24
ab:
	if X == -1 {
		goto ac
	}
	aX = X
ad:
	m.StepsLeft = b - 1
	Fn7725(m, c, o, n, aX)
	a = m.M
	b = m.StepsLeft
	o = o + 1
	goto s
I:
	Q = 255
	aq = p & Q
	ar = int32(uint32(p)>>24) & 127
	as = int32(uint32(p)>>8) & Q
	at = int32(uint32(p)>>16) & Q
	goto J
K:
	R = au
	goto L
M:
	q = 255
	goto N
O:
	S = aw
	goto P
Q:
	r = 255
	goto R
S:
	T = ay
	goto T
U:
	s = 255
	goto V
W:
	U = aA
	goto X
Y:
	t = 127
	goto Z
aa:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = 0
	if aD < u {
		goto ae
	}
	aE = aD
af:
	aF = c + 3088
	A = aC
	V = aF
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != aE {
		goto ah
	}
	if u == 256 {
		aH = -1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 1
	W = u
aj:
	aG = W << 2
	*(*int32)(unsafe.Add(a, uint32(aF+aG))) = 0
	B = c + aG
	*(*int32)(unsafe.Add(a, uint32(B+1040))) = r
	*(*int32)(unsafe.Add(a, uint32(B+16))) = q
	*(*int32)(unsafe.Add(a, uint32(B+2064))) = s
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133]))) = t
	aH = W
ai:
	X = aH
	goto ab
ae:
	aE = u
	goto af
ah:
	bI = *(*int32)(unsafe.Add(a, uint32(V)))
	if bI != 0 {
		W = A
		goto aj
	}
	A = A + 1
	V = V + 4
	goto ag
ac:
	Y = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	if bJ == Y {
		goto ak
	}
	aW = r<<8 + q<<16 + s + t<<24
al:
	aX = aW
	goto ad
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = 0
	if aJ < aI {
		goto am
	}
	aK = aJ
an:
	l = c + 6200
	C = -1
	Z = 1
	D = Y
	E = Y
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == aK {
		aW = C
		goto al
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if bK == 0 {
		goto ap
	}
	aT = C
	aU = Z
	aV = E
aq:
	l = l + 4
	C = aT
	Z = aU
	D = D + 1
	E = aV
	goto ao
am:
	aK = aI
	goto an
ap:
	bL = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	aL = bL - r
	bM = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	aM = bM - q
	bN = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	aN = bN - s
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = bO - t
	aP = aL*aL + aM*aM + aN*aN + aO*aO
	aQ = Z | base.B2i32(aP < E)
	if aQ != 0 {
		goto ar
	}
	aR = E
as:
	if aQ != 0 {
		goto at
	}
	aS = C
au:
	aT = aS
	aU = 0
	aV = aR
	goto aq
ar:
	aR = aP
	goto as
at:
	aS = D
	goto au
G:
	aZ = 3
	goto H
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ar, d, as, at, au, av, O, P, e, f, u, c, Q, aw, h, v int32
	var ax, R, S, T, w, ay, U, V, x, y, W, X, az, aA, k, l int32
	var n, o, Y, aB, aC, aD, z, i, A, Z, aa, B, ab, p, C, ac int32
	var D, aE, aF, q, aG, aH, r, ad, E, ae, s, af, F, ag, G, aI int32
	var H, ah, I, ai, t, aj, J, ak, K, aJ, g, al, aK, aL, aM, aN int32
	var aO, aP, aQ, am, j, an, ao, aR, aS, aT, L, N, ap, aq int32
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = as
	at = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = at
	m.StepsLeft = a - 1
	au = Fn8421(m, l2, d+12, d+8, l1)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if O != 0 {
		goto p
	}
	P = 0
q:
	e = l0
	f = l1
	u = P
	c = O
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto r
	}
	if base.B2i32(base.B2i32(c == 230)|base.B2i32(uint32(c-12363) < 9)|(base.B2i32(c == 12791)|base.B2i32(uint32(c-596) < 150)) == 0)&base.B2i32(29 < uint32(c-12459)) != 0 {
		k = e
		l = f
		goto d
	}
	h = 0
	v = 11243392
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == -25 {
		k = e
		l = f
		goto d
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	if ax == c {
		goto t
	}
	h = h - 1
	v = v + 4
	goto s
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
u:
	P = 1
	goto q
p:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
	goto u
e:
	Z = A & 65535
	if Z|base.B2i32(12287 < uint32(c-7680)) != 0 {
		r = Z
		goto f
	}
	aa = 0
	B = 409
	ab = aa
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = ab
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B <= p {
		goto x
	}
	C = p + (B - 1)
	ac = 1
	D = C >> (uint(ac) % 32)
	aE = int32(*(*uint16)(unsafe.Add(b, uint32(C&2147483646<<(uint(ac)%32))+uint32(_consts[134]))))
	if uint32(c) < uint32(aE) {
		goto y
	}
	aF = int32(*(*uint16)(unsafe.Add(b, uint32(C<<1|2)+uint32(_consts[134]))))
	if uint32(c&65535) <= uint32(aF) {
		q = D
		goto i
	}
	p = D + 1
	goto w
d:
	n = 11267408
	o = -20
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(b, uint32(n)))
	if uint32(c) < uint32(Y) {
		goto j
	}
	aB = *(*int32)(unsafe.Add(b, uint32(n+4)))
	if uint32(aB) < uint32(c) {
		goto j
	}
	aC = *(*int32)(unsafe.Add(b, uint32(o)+uint32(_consts[135])))
	aD = int32(*(*uint16)(unsafe.Add(b, uint32(aC+(c-Y)<<1))))
	z = k
	i = l
	A = aD
	goto e
k:
	az = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = az
	aA = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aA
	goto b
r:
	if f == 0 {
		goto k
	}
	Q = 1
	aw = *(*int32)(unsafe.Add(b, uint32(e)))
	e = e + 4
	f = f - Q
	u = Q
	c = aw
	goto h
B:
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = c
	goto k
t:
	if f == 0 {
		goto C
	}
	S = *(*int32)(unsafe.Add(b, uint32(e)))
	T = 2
	w = (base.B2i32(c == 596)|base.B2i32(c == 652)|base.B2i32(uint32(c-601) < uint32(T)))&base.B2i32(S == 769) - h
	ay = int32(*(*uint16)(unsafe.Add(b, uint32(w<<(uint(T)%32))+uint32(_consts[136]))))
	if S == ay {
		goto D
	}
	U = w
E:
	x = e
	y = f
	W = U<<1 + 11267344
F:
	X = int32(*(*uint16)(unsafe.Add(b, uint32(W))))
	if X != 0 {
		z = x
		i = y
		A = X
		goto e
	}
	k = x
	l = y
	goto d
D:
	V = 1
	x = e + 4
	y = f - V
	W = w<<(uint(V)%32) + 11243328
	goto F
C:
	R = 0
	if l3 == R {
		goto B
	}
	U = R - h
	goto E
A:
	z = k
	i = l
	A = 0
	goto e
j:
	n = n + 8
	o = o + 4
	goto z
f:
	if base.B2i32(42663 < uint32(c-131083))|r == 0 {
		goto G
	}
	H = r
H:
	if H != 0 {
		g = H
		goto c
	}
I:
	switch c - 65093 {
	case 0:
		j = 9022
		goto g
	case 1:
		goto J
	default:
	}
	ah = 0
	if 191 < uint32(c-63773) {
		g = ah
		goto c
	}
	I = 7
	ai = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = ai
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I <= t {
		goto M
	}
	aj = t + (I - 1)
	J = int32(uint32(aj) >> 1)
	ak = int32(*(*uint16)(unsafe.Add(b, uint32(aj&-2)+uint32(_consts[137]))))
	if c < ak {
		goto N
	}
	if uint32(c) <= uint32(ak) {
		K = J
		goto l
	}
	t = J + 1
	goto L
O:
	if q < 0 {
		r = aa
		goto f
	}
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(q<<1)+uint32(_consts[138]))))
	aH = int32(*(*uint16)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[134]))))
	r = c + aG - aH
	goto f
i:
	goto O
x:
	q = -1
	goto i
y:
	B = D
	ab = p
	goto v
m:
	e = z
	f = i
	u = 0
	goto h
n:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = aq
	goto m
g:
	an = int32(uint32(j)>>8) & 255
	if uint32(an) < 95 {
		goto P
	}
	ao = 177
Q:
	aR = int32(uint32(an+511)>>1) + ao
	m.StepsLeft = a - 1
	aS = Fn8421(m, l2, d+12, d+8, i+2)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	N = j & 255
	if j&256 != 0 {
		goto R
	}
	ap = N + 126
S:
	*(*uint8)(unsafe.Add(b, uint32(L)+1)) = uint8(ap)
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(aR)
	aq = L + 2
	goto n
J:
	j = 9021
	goto g
c:
	al = 0
	if base.B2i32(c == al)|g == al {
		goto T
	}
	if 255 < uint32(g) {
		j = g
		goto g
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*uint8)(unsafe.Add(b, uint32(am))) = uint8(g)
	aq = am + 1
	goto n
G:
	ad = c - 131072
	E = 303
	ae = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = ae
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E <= s {
		goto W
	}
	af = s + (E - 1)
	F = int32(uint32(af) >> 1)
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(af&-2)+uint32(_consts[139]))))
	if ad < ag {
		goto X
	}
	if uint32(ad) <= uint32(ag) {
		G = F
		goto o
	}
	s = F + 1
	goto V
Y:
	if G < 0 {
		goto I
	}
	aI = int32(*(*uint16)(unsafe.Add(b, uint32(G<<1)+uint32(_consts[140]))))
	H = aI
	goto H
o:
	goto Y
W:
	G = -1
	goto o
X:
	E = F
	ae = s
	goto U
Z:
	if K < 0 {
		g = ah
		goto c
	}
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(K<<1)+uint32(_consts[141]))))
	g = aJ
	goto c
l:
	goto Z
M:
	K = -1
	goto l
N:
	I = J
	ai = t
	goto K
T:
	aK = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = aK
	aL = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = aL
	m.StepsLeft = a - 1
	Fn8668(m, c, 4542, l2)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = aN
	aO = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = aO
	m.StepsLeft = a - 1
	aP = Fn8421(m, l2, d+12, d+8, i)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto m
	}
	goto b
P:
	ao = 113
	goto Q
R:
	ap = N - base.B2i32(uint32(N) < 96) + 32
	goto S
}
func Fn8521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, c, O, P, Q, R, i, j, k, z, d, A, S, q, B, T int32
	var l, r, s, C, D, E, t, F, G, H, n, u, f, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, g, v, w, I, J, x, ae, af, ag int32
	var e, y, K, ah, ai, o, aj, ak, p, al, L, am, an, h int32
	N = m.G0
	c = N - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	m.StepsLeft = b - 1
	Q = Fn8421(m, l2, c+12, c+8, l1<<1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 0 {
		goto d
	}
	i = l0
	j = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ag
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = z
	j = k
	goto h
e:
	m.StepsLeft = b - 1
	aj = Fn8421(m, l2, c+12, c+8, k<<1+3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if aj != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = 143
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(al)
	L = 128
	am = o | L
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(am)
	an = int32(uint32(o)>>8) | L
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(an)
	h = p + 3
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = 128
	ah = e | K
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(ah)
	ai = int32(uint32(e)>>8) | K
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ai)
	h = y + 2
	goto b
m:
	e = 8512
	goto a
n:
	e = 8514
	goto a
o:
	e = 8541
	goto a
p:
	e = 8561
	goto a
q:
	e = 8562
	goto a
r:
	e = 8780
	goto a
l:
	k = j - 1
	z = i + 4
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 8254 {
		goto s
	}
	if d == 175 {
		goto t
	}
	if d == 0 {
		goto u
	}
	q = d << 1
	if uint32(d) <= 1119 {
		l = q + 10919376
		goto f
	}
	if uint32(d+-8192) <= 4351 {
		l = q + 10905232
		goto f
	}
	if uint32(d-19968) <= 20991 {
		l = q + 10890384
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[142]))
	if uint32(d) < uint32(B) {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, _consts[143]))
	if uint32(T) <= uint32(d) {
		goto i
	}
	l = (d-B)<<1 + 10972304
f:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if r != 41713 {
		goto v
	}
	e = 11618
	goto a
w:
	J = g & 65535
	if uint32(J) <= 255 {
		goto x
	}
	if 32895 < uint32(J) {
		o = v
		goto e
	}
	e = v
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(w)
	h = I + 1
	goto b
s:
	w = 126
	goto g
t:
	o = 41652
	goto e
u:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(S)
	h = A + 1
	goto b
j:
	v = g & 65535
	if 127 < uint32(v) {
		goto w
	}
	w = g
	goto g
k:
	switch d - 65504 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	if d == 165 {
		goto y
	}
	if d == 8212 {
		goto z
	}
	if d == 8741 {
		goto n
	}
	if d == 65293 {
		goto o
	}
	if d == 65340 {
		goto m
	}
	n = 11553
	u = 10972768
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 11647 {
		goto B
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if d == V {
		e = n
		goto a
	}
	n = n + 1
	u = u + 2
	goto A
v:
	if r != 0 {
		g = r
		goto j
	}
	goto k
i:
	s = d - 57344
	if uint32(s) <= 939 {
		goto C
	}
	t = d - 58284
	if 939 < uint32(t) {
		goto k
	}
	F = 65535
	G = 94
	H = base.I32_div_u_s(t&F, G)
	o = (t-H*G-2655)&F + H<<8&65280
	goto e
C:
	C = 65535
	D = 94
	E = base.I32_div_u_s(s&C, D)
	e = (s - E*D + E<<8 + 29985) & C
	goto a
y:
	w = 92
	goto g
z:
	e = 8509
	goto a
D:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))))
	g = ad
	goto j
E:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = X
	m.StepsLeft = b - 1
	Fn8668(m, d, 4546, l2)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	m.StepsLeft = b - 1
	ab = Fn8421(m, l2, c+12, c+8, k<<1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab == 0 {
		i = z
		j = k
		goto h
	}
	goto d
B:
	f = -776
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto E
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))))
	if d == U {
		goto D
	}
	f = f + 2
	goto F
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(g)
	ae = 142
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ae)
	h = x + 2
	goto b
}
func Fn8536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, d, I, J, K, L, g, h, l, u, b, N, O, P, Q, i int32
	var n, o, p, q, v, R, w, x, S, T, U, V, W, y, X, Y int32
	var f, r, Z, z, A, B, C, D, E, e, j, k, s, F, aa, t int32
	var ab, ac, G, ad, ae, af, ag, ah, ai int32
	H = m.G0
	d = H - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	m.StepsLeft = c - 1
	K = Fn8421(m, l2, d+12, d+8, l1<<1)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K != 0 {
		goto e
	}
	g = l0
	h = l1
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if h != 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ac
e:
	m.G0 = d + 16
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ad
	m.StepsLeft = c - 1
	Fn8668(m, b, 4553, l2)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	m.StepsLeft = c - 1
	ah = Fn8421(m, l2, d+12, d+8, l<<1)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah == 0 {
		g = u
		h = l
		goto f
	}
	goto e
k:
	l = h - 1
	u = g + 4
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(b) <= 1105 {
		goto l
	}
	if uint32(b+-8192) <= 1602 {
		goto m
	}
	if uint32(b-12288) <= 981 {
		goto n
	}
	if uint32(b-19968) <= 20991 {
		goto o
	}
	i = b - 57344
	if uint32(i) <= 2148 {
		goto p
	}
	if b == 63733 {
		goto q
	}
	if uint32(b-63744) <= 302 {
		goto r
	}
	if uint32(b-65072) <= 31 {
		goto s
	}
	if uint32(b-65104) <= 31 {
		goto t
	}
	if 254 < uint32(b-65280) {
		goto d
	}
	y = b & 255
	if y == 4 {
		goto u
	}
	if y != 94 {
		goto v
	}
w:
	e = 41387
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < 129 {
		k = j
		s = e
		goto h
	}
	if e != 255 {
		goto x
	}
	k = j
	s = e
h:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(s)
	t = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	g = u
	h = l
	goto f
x:
	F = 8
	aa = e<<(uint(F)%32) | int32(uint32(e&65280)>>(uint(F)%32))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aa)
	t = j + 2
	goto i
y:
	z = b + 6970
	A = 65535
	B = 96
	C = base.I32_div_u_s(z&A, B)
	D = (z - C*B) & A
	if 62 < uint32(D) {
		goto z
	}
	E = 64
A:
	e = C<<8 + (E + D) + 41216
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b != 0 {
		G = r
		goto g
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(Z)
	t = r + 1
	goto i
a:
	if f != 0 {
		e = f
		goto b
	}
	goto d
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[146]))))
	f = N
	goto a
v:
	if uint32(b-65281) <= 92 {
		goto B
	}
	if 6 <= uint32(b-65504) {
		goto C
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[147]))))
	f = Y
	goto a
m:
	if b == 8254 {
		goto D
	}
	if b == 8764 {
		goto w
	}
	if b == 8728 {
		goto E
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[148]))))
	f = O
	goto a
D:
	e = 41982
	goto b
E:
	e = 41443
	goto b
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[149]))))
	f = P
	goto a
o:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[150]))))
	f = Q
	goto a
p:
	if 59238 <= uint32(b) {
		goto F
	}
	if 58565 < uint32(b) {
		goto y
	}
	w = base.I32_div_u_s(i&65535, int32(94))
	if uint32(i) < 564 {
		goto G
	}
	x = 242
H:
	e = (w+x)<<8 | (i-w*94+161)&65535
	goto b
I:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(q)+uint32(_consts[151]))))
	f = S + (b - v)
	goto a
F:
	n = 27
	o = 0
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(n) <= uint32(o) {
		goto d
	}
	p = int32(uint32(n+o) >> 1)
	q = p * 6
	v = int32(*(*uint16)(unsafe.Add(a, uint32(q)+uint32(_consts[152]))))
	if uint32(b) < uint32(v) {
		n = p
		goto j
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(q)+uint32(_consts[153]))))
	if uint32(b&65535) <= uint32(R) {
		goto I
	}
	o = p + 1
	goto j
G:
	x = 170
	goto H
q:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = T
	s = 255
	goto h
r:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[154]))))
	f = U
	goto a
s:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[155]))))
	f = V
	goto a
t:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[155]))))
	f = W
	goto a
u:
	e = 41447
	goto b
B:
	e = b - 23392
	goto b
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = X
	goto g
z:
	E = 65
	goto A
}
func Fn8545(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, o, c, y, z, A, B, C, D, E, F, i, G, H, I int32
	var J, p, K, f, q, r, j, L, N, O, P, s, Q, R, S, T int32
	var t, U, V, W, X, k, Y, Z, aa, ab, ac, ad, ae, af, u, g int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, l, as, at, au int32
	var av, aw, ax, ay, az, aA, v, e, aB, aC, aD, aE, w, aF, aG, aH int32
	var x, aI, aJ, aK, d int32
	h = l0 - 66
	n = l0 & -3
	o = l0 + -64
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c&15 - 1 {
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
	default:
	}
	switch l0 - 14 {
	case 0:
		e = 32
		goto c
	case 1:
		goto o
	default:
	}
	if l0 != 27 {
		goto p
	}
	e = c + 2
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
d:
	d = 0
b:
	m.StepsLeft = b
	return d
e:
	m.StepsLeft = b
	return -1
g:
	if uint32(l0) <= 127 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto r
	}
	x = -1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	aJ = m.T0[w].(func(*base.Module, int32, int32) int32)(m, x, aI)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		d = x
		goto b
	}
	goto d
s:
	if n == 64 {
		goto t
	}
	v = 144
u:
	e = v
	goto c
v:
	aA = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[156])))
	e = aA
	goto c
n:
	if base.B2i32(uint32(h) < 9)&int32(base.Ui32(int32(449))>>(uint(h)%32)) == 0 {
		goto w
	}
	goto v
m:
	if int32(1)<<(uint(o)%32)&21 != 0 {
		goto x
	}
	u = 1
y:
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	g = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai < 0 {
		d = g
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, 36, ak)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		d = g
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, 40, ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if 0 <= aq {
		goto f
	}
	d = g
	goto b
l:
	if n == 64 {
		goto z
	}
	if base.B2i32(l0 != 40) == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	k = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, k, Y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 0 {
		d = k
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, 36, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 <= ae {
		goto f
	}
	d = k
	goto b
k:
	switch l0 - 36 {
	case 0:
		goto B
	default:
	case 4:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	t = -1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, t, U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto f
	}
	d = t
	goto b
j:
	p = c & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	if uint32(l0-33) <= 93 {
		goto D
	}
	s = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, s, Q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 <= S {
		goto d
	}
	d = s
	goto b
p:
	if base.B2i32(l0 != 92)|base.B2i32(c != 16) == 0 {
		goto E
	}
	if base.B2i32(l0 != 126)|base.B2i32(c != 16) == 0 {
		goto F
	}
	i = l0 - 33
	if base.B2i32(c != 32)|base.B2i32(62 < uint32(i)) == 0 {
		goto G
	}
	if c != 128 {
		goto H
	}
	if 93 < uint32(i) {
		goto g
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	e = c + 1
	goto c
o:
	e = 0
	goto c
E:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 165, y)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if 0 <= A {
		goto d
	}
	goto e
a:
	m.StepsLeft = b
	return 0
F:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 8254, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		goto e
	}
	goto d
G:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l0+65344, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		goto e
	}
	goto d
H:
	if 93 < uint32(i) {
		goto g
	}
	if c == 144 {
		goto I
	}
	goto g
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + K*94 - 3135
	if p == 128 {
		goto J
	}
	if 7210 < uint32(f) {
		goto h
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[157]))))
	if r != 0 {
		j = r
		goto i
	}
h:
	j = -1
i:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, j, L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto e
	}
	goto d
J:
	if 7807 < uint32(f) {
		goto h
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[158]))))
	if q == 0 {
		goto h
	}
	j = q
	goto i
C:
	e = c + 3
	goto c
B:
	e = c + 1
	goto c
z:
	e = 128
	goto c
A:
	e = c + 1
	goto c
x:
	u = base.B2i32(4 < uint32(o))
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	l = -1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l, as)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 0 {
		d = l
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, 40, aw)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 <= ay {
		goto f
	}
	d = l
	goto b
t:
	v = 128
	goto u
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, aB)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		goto e
	}
	goto d
r:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	aG = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0+65216, aF)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		goto e
	}
	goto d
	goto d
}
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, b, T, U, V, W, q, g, e, j, k, l, i, h, f, d int32
	var X, r, Y, Z, w, x, aa, n, y, ab, z, s, ac, ad, A, B int32
	var ae, af, ag, ah, ai, t, C, aj, ak, al, am, D, E, an, p, ao int32
	var F, G, ap, aq, ar, as, at, H, au, av, I, u, J, K, aw, L int32
	var N, O, ax, ay, az, P, aA, Q, R, aB, aC int32
	var v, o int64
	S = m.G0
	b = S - 16
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	m.StepsLeft = c - 1
	V = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = l0
	e = l1
	j = q
	k = int32(uint32(q)>>1) & 7
	l = int32(uint32(q) >> 4)
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = j
	h = k
	f = l
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e != 0 {
		goto f
	}
	if l3 != 0 {
		goto g
	}
	Q = 1
	R = 255
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i&Q | h&R<<(uint(Q)%32) | f&R<<4
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aC
b:
	m.G0 = b + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(uint32(d-47) < 11)|base.B2i32(uint32(d&-33-65) < 26)|(base.B2i32(d == 0)|base.B2i32(d == 45)) != 0 {
		goto h
	}
	m.StepsLeft = c - 1
	X = Fn8593(m, d)
	a = m.M
	c = m.StepsLeft
	r = X
i:
	if i&1 != 0 {
		goto j
	}
	if r != 0 {
		goto k
	}
	if 1114112 <= uint32(d) {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = 43
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aw)
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + L
	i = L
	goto d
h:
	r = 1
	goto i
j:
	if r != 0 {
		goto m
	}
	z = g + 4
	s = e - 1
	if 1114112 <= uint32(d) {
		goto n
	}
	if 65536 <= uint32(d) {
		goto o
	}
	m.StepsLeft = c - 1
	al = Fn8421(m, l2, b+12, b+8, 4)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto b
	}
	D = 16
	v = base.I64_extend_i32_u(d | f&255<<(uint(D)%32))
	E = D
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = an
	o = base.I64_extend_i32_u(E+h) & 255
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 6 <= uint64(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = z
	e = s
	j = 1
	k = base.I32_wrap_i64(o)
	l = base.I32_wrap_i64(v)
	goto c
m:
	m.StepsLeft = c - 1
	Y = Fn8421(m, l2, b+12, b+8, e+2)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	w = h & 255
	if w != 0 {
		goto s
	}
t:
	n = 0
	if base.I32_wrap_i64(int64(base.Ui64(int64(-8935049847187167744))>>(uint(base.I64_extend_i32_u(d))%64)))&base.B2i32(uint32(d) < 64) != 0 {
		i = n
		h = n
		f = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 1
	i = 0
	h = n
	f = n
	goto d
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f<<(uint(6-w)%32)&63)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 1
	goto t
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ad
	A = 255
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h&A<<(uint(B)%32) | f&A<<4 | B
	m.StepsLeft = c - 1
	Fn8668(m, d, 4637, l2)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	m.StepsLeft = c - 1
	ah = Fn8421(m, l2, b+12, b+8, s)
	a = m.M
	c = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = 1
	g = z
	e = s
	j = t & C
	k = int32(uint32(t)>>(uint(C)%32)) & 7
	l = int32(uint32(t) >> 4)
	goto c
o:
	m.StepsLeft = c - 1
	aj = Fn8421(m, l2, b+12, b+8, 7)
	a = m.M
	c = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	v = base.I64_extend_i32_u(d&1023) | (base.I64_extend_i32_u((d<<6+62914560)&67043328) | base.I64_extend_i32_u(f)&255<<32) | 3623934976
	E = 32
	goto p
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(o+4294967290)%64)))&63)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ao)
	p = p + 1
	o = o - 6
	goto q
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(d)
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + G
	g = g + 4
	e = e - G
	j = 0
	k = h
	l = f
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aq
	m.StepsLeft = c - 1
	Fn8668(m, d, 4637, l2)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	H = e - 1
	m.StepsLeft = c - 1
	au = Fn8421(m, l2, b+12, b+8, H)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	I = 4
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = 1
	g = g + I
	e = H
	j = u & J
	k = int32(uint32(u)>>(uint(J)%32)) & 7
	l = int32(uint32(u) >> (uint(I) % 32))
	goto c
g:
	N = h & 255
	if N != 0 {
		goto u
	}
v:
	if i&1 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	ay = Fn8421(m, l2, b+12, b+8, 1)
	a = m.M
	c = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = 45
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 1
	goto e
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f<<(uint(6-N)%32)&63)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 1
	goto v
}
func Fn8719(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ac, c, ad, u, ae, j, af, ag, v, w, ah, d, k, ai, aj int32
	var x, ak, al, y, z, A, B, C, D, E, am, l, an, ao, ap, F int32
	var n, g, aq, o, ar, as, G, at, H, au, av, aw, ax, h, I, J int32
	var ay, p, az, aA, aB, aC, aD, K, L, q, i, N, r, O, e, aE int32
	var aF, aG, aH, s, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, P int32
	var Q, aT, R, S, T, aU, U, V, W, aV, aW, aX, aY, aZ, X, a0 int32
	var a1, a2, a3, a4, a5, f, Y, Z, a6, aa, ab int32
	var a7 int64
	_ = a3
	t = 0
	ac = m.G0
	c = ac - 560
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad != 2 {
		goto l
	}
	j = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 6 {
		goto m
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn689(m, j, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if w != 0 {
		d = w
		goto g
	}
	B = 9
	C = j
	D = v
	E = 4
n:
	m.StepsLeft = b - 1
	Fn672(m, B, D, 0, E, C)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = c + 560
	m.StepsLeft = b
	return
h:
	l = *(*int32)(unsafe.Add(a, _consts[160]))
	if l == 11569280 {
		goto o
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+556)))
	if ap&1 == 0 {
		goto d
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	if n == F {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[161]))
	if g == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn6261(m, 0, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if o == 0 {
		goto p
	}
	H = 0
	au = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	av = Fn6253(m, g, n, aq, H, H, o, au)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6262(m, o)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if av < 0 {
		goto e
	}
q:
	h = *(*int32)(unsafe.Add(a, _consts[26]))
	I = 59
	m.StepsLeft = b - 1
	J = Fn10588(m, h, I)
	a = m.M
	b = m.StepsLeft
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ay == I {
		goto r
	}
	p = 0
s:
	if p == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aB = Fn4988(m, h, p-h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	q = 1
	i = aB
i:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if N == 0 {
		goto f
	}
	r = c + 16
	O = -1
	e = *(*int32)(unsafe.Add(a, _consts[163]))
	if e == 0 {
		s = O
		goto j
	}
	switch int32(1) {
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
	default:
		s = O
	}
j:
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	m.StepsLeft = b - 1
	aI = Fn4445(m, c+528, 0, 8454784, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+528))
	m.StepsLeft = b - 1
	aL = Fn1359(m, aK, aI, 0, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == -1 {
		goto f
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(aN)
f:
	aO = 1
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(aO)
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	if aQ == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = 0
	a7 = *(*int64)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	Q = Fn4978(m, P+17)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = base.I64_rotl(a7, int64(32))
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = Q
	R = 16
	S = Q + R
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = P + S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + R
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	aU = *(*int32)(unsafe.Add(a, uint32(c)+556))
	U = aU & 8
	V = T
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto B
	}
	a3 = 12722556
	a4 = *(*int32)(unsafe.Add(a, _consts[166]))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	*(*int32)(unsafe.Add(a, _consts[166])) = a4 + a5
	f = *(*int32)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+528))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z - f - 16
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a6&64 != 0 {
		goto C
	}
	aa = 262
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
	if U == 0 {
		goto b
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = ab
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(ab)
	goto b
k:
	B = A
	C = y
	D = z
	E = 0
	goto n
l:
	u = 2
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		y = t
		z = t
		A = 1
		goto k
	}
a:
	m.StepsLeft = b
	return
g:
	k = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai == 4 {
		goto E
	}
	x = 2
	m.StepsLeft = b - 1
	ak = Fn696(m, k, c+556, x)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
	y = k
	z = x
	A = 9
	goto k
m:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	d = ag
	goto g
E:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = aj
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if an&64 == 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
e:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if aD == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[168]))
	if K != 0 {
		goto F
	}
	L = 8509392
G:
	q = F
	i = L
	goto i
p:
	m.StepsLeft = b - 1
	Fn6221(m, g)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn10345(m, G, 2, 8609853, G)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto q
r:
	p = J
	goto s
t:
	m.StepsLeft = b - 1
	az = Fn4987(m, h)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = 1
	i = az
	goto i
F:
	L = K
	goto G
c:
	s = 0
	goto j
y:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH | 8192
	goto c
x:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aG & -81
	goto c
w:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	goto c
v:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(r))) = e + 32
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aR&64 == 0 {
		aS = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
B:
	W = c + 16
	aV = *(*int32)(unsafe.Add(a, _consts[169]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+12, c+8, W, 128, 12722564)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	m.StepsLeft = b - 1
	m.T0[a0].(func(*base.Module, int32, int32, int32, int32))(m, W, aX, c+528, base.B2i32(aZ == X)&base.B2i32(U != X))
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = a2
	goto A
C:
	aa = 6
	goto D
}
func Fn8741(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, bT, h, aJ, bU, aj, bV, bW, aK, aL, bX, i, ak, bY, bZ, aM int32
	var aN, b0, f, al, aO, aP, aQ, b1, b2, L, b3, b4, u, b5, b6, b7 int32
	var aR, b8, am, b9, ca, aS, o, cb, aT, cc, an, cd, ce, aU, aV, cf int32
	var aW, aX, N, cg, ch, D, ci, cj, aY, ck, aZ, cl, cm, j, e, a0 int32
	var a1, a2, E, a3, F, c, d, v, w, k, O, cn, a4, P, ao, Q int32
	var co, a5, R, ap, S, cp, aq, T, ar, U, cq, a6, a7, p, q, G int32
	var a8, cr, V, as, cs, a9, ba, bb, bc, at, bd, au, x, y, W, be int32
	var ct, bf, bg, bh, bi, bj, bk, bl, bm, cu, g, z, l, X, cv, bn int32
	var Y, av, Z, cw, bo, aa, aw, ab, cx, ax, ac, ay, ad, cy, bp, bq int32
	var r, s, H, br, cz, ae, az, cA, bs, bt, bu, bv, aA, bw, aB, A int32
	var B, af, bx, cB, by, bz, C, cC, aC, aD, aE, bA, bB, bC, aF, bD int32
	var aG, cD, I, ag, ah, aH, cE, bE, bF, t, J, cF, cG, cH, cI, bG int32
	var ai, cJ, bH, aI, K, bI, cK, bJ, cL, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, cM int32
	n = 0
	bT = m.G0
	h = bT - 16
	m.G0 = h
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aJ&-2 != 2 {
		goto y
	}
	aj = l0 + 48
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bV == 6 {
		goto z
	}
	aK = 1
	m.StepsLeft = a - 1
	aL = Fn689(m, aj, aK)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aL == 0 {
		bK = aj
		bL = aK
		goto o
	}
	i = aL
A:
	ak = l0 - -64
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bY == 6 {
		goto B
	}
	aM = 2
	m.StepsLeft = a - 1
	aN = Fn689(m, ak, aM)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aN == 0 {
		bK = ak
		bL = aM
		goto o
	}
	f = aN
C:
	if aJ == 2 {
		L = n
		goto i
	}
	al = l0 + 80
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aO != 6 {
		goto D
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(al)))
	L = b2
i:
	b3 = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if b3 == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	u = Fn8721(m, L, 3)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(u)))
	if uint32(b6-21) <= 4 {
		goto F
	}
	aV = 0
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = aV
	cf = *(*int32)(unsafe.Add(b, uint32(i)+12))
	aW = 4
	aX = h + aW
	m.StepsLeft = a - 1
	N = Fn8667(m, i+16, cf, u, 11556944, aV, aW, aX)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	D = Fn8667(m, f+16, ch, u, 11556944, 0, 4, aX)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if cj != 0 {
		j = N
		e = D
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(N)+4))
	if aY&64 != 0 {
		goto p
	}
	if aY&128 != 0 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn4930(m, N)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
p:
	aZ = *(*int32)(unsafe.Add(b, uint32(D)+4))
	if aZ&64 != 0 {
		goto q
	}
	if aZ&128 != 0 {
		goto H
	}
	m.StepsLeft = a - 1
	Fn4930(m, D)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
q:
	m.StepsLeft = a - 1
	Fn684(m, 2)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
f:
	m.G0 = h + 16
	m.StepsLeft = a
	return
r:
	m.StepsLeft = a - 1
	Fn672(m, bS, bQ, 0, bR, bP)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto f
y:
	m.StepsLeft = a - 1
	Fn671(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU == 0 {
		bP = n
		bQ = n
		bR = n
		bS = 1
		goto r
	}
a:
	m.StepsLeft = a
	return
s:
	bP = bM
	bQ = bN
	bR = bO
	bS = 9
	goto r
o:
	bM = bK
	bN = bL
	bO = 4
	goto s
z:
	bW = *(*int32)(unsafe.Add(b, uint32(aj)))
	i = bW
	goto A
B:
	bZ = *(*int32)(unsafe.Add(b, uint32(ak)))
	f = bZ
	goto C
D:
	if aO == 1 {
		L = n
		goto i
	}
	aP = 3
	m.StepsLeft = a - 1
	aQ = Fn689(m, al, aP)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if aQ != 0 {
		L = aQ
		goto i
	}
	bM = al
	bN = aP
	bO = 5
	goto s
E:
	m.StepsLeft = a - 1
	Fn684(m, 2)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto f
b:
	a0 = *(*int32)(unsafe.Add(b, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(a0) < uint32(a1) {
		K = n
		goto c
	}
	a2 = 16
	E = e + a2
	a3 = j + a2
	F = a0 + a3
	c = a3
	d = a1
	v = n
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch d {
	case 0:
		ai = c
		goto j
	case 1:
		goto J
	default:
	}
	bi = F - c
	if uint32(bi) < uint32(d) {
		K = v
		goto c
	}
	if base.B2i32(1023 < uint32(bi))&base.B2i32(9 <= uint32(d)) == 0 {
		goto K
	}
	cD = m.G0
	I = cD - 1024
	m.G0 = I
	if uint32(F-c) <= uint32(d-1) {
		goto k
	}
	ag = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ag == 1024 {
		goto M
	}
	*(*int32)(unsafe.Add(b, uint32(ag+I))) = d + 1
	ag = ag + 4
	goto L
F:
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(i)+5)))
	if b7&2 != 0 {
		o = i
		goto l
	}
	aR = 0
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = aR
	b8 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	am = Fn8667(m, i+16, b8, u, 11556944, aR, 4, h+12)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if ca != 0 {
		o = am
		goto l
	}
	aS = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if aS&64 != 0 {
		o = am
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = aS | 512
	o = am
l:
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(f)+5)))
	if cb&2 != 0 {
		goto N
	}
	aT = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = aT
	cc = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	an = Fn8667(m, f+16, cc, u, 11556944, aT, 4, h+8)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if ce != 0 {
		j = o
		e = an
		goto b
	}
	aU = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if aU&64 != 0 {
		j = o
		e = an
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = aU | 512
	j = o
	e = an
	goto b
N:
	j = o
	e = f
	goto b
G:
	m.StepsLeft = a - 1
	Fn10608(m, N)
	b = m.M
	a = m.StepsLeft
	goto p
H:
	m.StepsLeft = a - 1
	Fn10608(m, D)
	b = m.M
	a = m.StepsLeft
	goto q
c:
	if j == i {
		goto m
	}
	bI = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if bI&64 != 0 {
		goto m
	}
	if bI&128 != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	Fn4930(m, j)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
m:
	if e == f {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if bJ&64 != 0 {
		goto n
	}
	if bJ&128 != 0 {
		goto P
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = K
	goto f
t:
	c = bH + aI
	d = aI
	v = v + 1
	goto I
j:
	if ai == 0 {
		K = v
		goto c
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(e)+12))
	bH = ai
	aI = cJ
	goto t
J:
	w = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	k = F - c
	O = 0
	if base.B2i32(c&3 == O)|base.B2i32(k == O) == O {
		goto Q
	}
	p = c
	q = k
	G = base.B2i32(k != O)
g:
	if G == 0 {
		goto u
	}
	a8 = w & 255
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(a8 == cr)|base.B2i32(uint32(q) < 4) == 0 {
		goto R
	}
	bd = p
	au = q
S:
	if au == 0 {
		goto u
	}
	x = bd
	y = au
d:
	W = x
	be = y
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if w&255 == ct {
		goto U
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		W = W + bf
		be = bg
		goto T
	}
u:
	bh = 0
V:
	ai = bh
	goto j
Q:
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if cn == w&255 {
		goto W
	}
	a4 = 1
	P = k - a4
	ao = 0
	Q = c + a4
	if base.B2i32(Q&3 == ao)|base.B2i32(P == ao) != 0 {
		p = Q
		q = P
		G = base.B2i32(P != ao)
		goto g
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if co == w&255 {
		x = Q
		y = P
		goto d
	}
	a5 = 2
	R = k - a5
	ap = 0
	S = c + a5
	if base.B2i32(S&3 == ap)|base.B2i32(R == ap) != 0 {
		p = S
		q = R
		G = base.B2i32(R != ap)
		goto g
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if cp == w&255 {
		x = S
		y = R
		goto d
	}
	aq = 3
	T = k - aq
	ar = 0
	U = c + aq
	if base.B2i32(U&aq == ar)|base.B2i32(T == ar) != 0 {
		p = U
		q = T
		G = base.B2i32(T != ar)
		goto g
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if cq == w&255 {
		x = U
		y = T
		goto d
	}
	a6 = 4
	a7 = k - a6
	p = c + a6
	q = a7
	G = base.B2i32(a7 != 0)
	goto g
W:
	x = c
	y = k
	goto d
R:
	V = p
	as = q
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cs = *(*int32)(unsafe.Add(b, uint32(V)))
	a9 = cs ^ a8*16843009
	ba = -2139062144
	if (16843008-a9|a9)&ba != ba {
		x = V
		y = as
		goto d
	}
	bb = 4
	bc = V + bb
	at = as - bb
	if 3 < uint32(at) {
		V = bc
		as = at
		goto X
	}
	bd = bc
	au = at
	goto S
U:
	bh = W
	goto V
K:
	bj = d - 2
	bk = F - d
	bl = 1
	bm = d - bl
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(E+bm))))
	g = c
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bk) < uint32(g) {
		K = v
		goto c
	}
	z = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	l = bk + bl - g
	X = 0
	if base.B2i32(g&3 == X)|base.B2i32(l == X) == X {
		goto Z
	}
	r = g
	s = l
	H = base.B2i32(l != X)
h:
	if H == 0 {
		goto v
	}
	br = z & 255
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if base.B2i32(br == cz)|base.B2i32(uint32(s) < 4) == 0 {
		goto aa
	}
	bw = r
	aB = s
ab:
	if aB == 0 {
		goto v
	}
	A = bw
	B = aB
e:
	af = A
	bx = B
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	if z&255 == cB {
		goto ad
	}
	by = 1
	bz = bx - by
	if bz != 0 {
		af = af + by
		bx = bz
		goto ac
	}
v:
	C = 0
ae:
	if C == 0 {
		K = v
		goto c
	}
	cC = int32(*(*uint8)(unsafe.Add(b, uint32(C+bm))))
	if cC == cu {
		goto af
	}
ag:
	g = C + 1
	goto Y
Z:
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if cv == z&255 {
		goto ah
	}
	bn = 1
	Y = l - bn
	av = 0
	Z = g + bn
	if base.B2i32(Z&3 == av)|base.B2i32(Y == av) != 0 {
		r = Z
		s = Y
		H = base.B2i32(Y != av)
		goto h
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if cw == z&255 {
		A = Z
		B = Y
		goto e
	}
	bo = 2
	aa = l - bo
	aw = 0
	ab = g + bo
	if base.B2i32(ab&3 == aw)|base.B2i32(aa == aw) != 0 {
		r = ab
		s = aa
		H = base.B2i32(aa != aw)
		goto h
	}
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if cx == z&255 {
		A = ab
		B = aa
		goto e
	}
	ax = 3
	ac = l - ax
	ay = 0
	ad = g + ax
	if base.B2i32(ad&ax == ay)|base.B2i32(ac == ay) != 0 {
		r = ad
		s = ac
		H = base.B2i32(ac != ay)
		goto h
	}
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if cy == z&255 {
		A = ad
		B = ac
		goto e
	}
	bp = 4
	bq = l - bp
	r = g + bp
	s = bq
	H = base.B2i32(bq != 0)
	goto h
ah:
	A = g
	B = l
	goto e
aa:
	ae = r
	az = s
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cA = *(*int32)(unsafe.Add(b, uint32(ae)))
	bs = cA ^ br*16843009
	bt = -2139062144
	if (16843008-bs|bs)&bt != bt {
		A = ae
		B = az
		goto e
	}
	bu = 4
	bv = ae + bu
	aA = az - bu
	if 3 < uint32(aA) {
		ae = bv
		az = aA
		goto ai
	}
	bw = bv
	aB = aA
	goto ab
ad:
	C = af
	goto ae
af:
	aC = 0
	if bj == aC {
		aG = aC
		goto w
	}
	aD = e + 17
	aE = C + 1
	bA = bj
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if bB == bC {
		goto ak
	}
	aG = bB - bC
w:
	if aG == 0 {
		bH = C
		aI = d
		goto t
	}
	goto ag
ak:
	aF = 1
	bD = bA - aF
	if bD != 0 {
		aD = aD + aF
		aE = aE + aF
		bA = bD
		goto aj
	}
	aG = aC
	goto w
al:
	ai = bG
	goto j
x:
	m.G0 = I + 1024
	goto al
k:
	bG = 0
	goto x
M:
	ah = d
	aH = E
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ah != 0 {
		goto an
	}
	bF = F - d
	t = c
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bF) < uint32(t) {
		goto k
	}
	J = 0
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == J {
		bG = t
		goto x
	}
	cF = int32(*(*uint8)(unsafe.Add(b, uint32(E+J))))
	cG = int32(*(*uint8)(unsafe.Add(b, uint32(t+J))))
	if cF == cG {
		J = J + 1
		goto ap
	}
	if t == bF {
		goto k
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(t+d))))
	cI = *(*int32)(unsafe.Add(b, uint32(I+cH<<2)))
	t = t + cI
	goto ao
an:
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	*(*int32)(unsafe.Add(b, uint32(I+cE<<2))) = ah
	bE = 1
	ah = ah - bE
	aH = aH + bE
	goto am
O:
	m.StepsLeft = a - 1
	Fn10608(m, j)
	b = m.M
	a = m.StepsLeft
	goto m
P:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto n
}
func Fn8778(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aj, c, A, ak, B, al, am, K, L, an, C, N, D, ao, ap int32
	var E, O, P, Q, aq, ar, g, as, R, S, T, at, i, j, p, au int32
	var q, av, aw, r, U, ax, V, W, ay, az, aA, h, s, aB, aC, aD int32
	var aE, X, t, e, aF, aG, aH, Y, aI, u, F, Z, G, v, aa, aJ int32
	var H, w, ab, ac, ad, aK, ae, af, x, y, aL, I, J, ag, z, ah int32
	var d, aM, aN, aO, aP, aQ, ai, aR, k, l, n, o, aS int32
	var aT int64
	f = 0
	aj = m.G0
	c = aj - 1856
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-5) <= 4294967292 {
		goto l
	}
	B = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 6 {
		goto m
	}
	K = 1
	m.StepsLeft = b - 1
	L = Fn689(m, B, K)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if L != 0 {
		C = L
		goto e
	}
	k = B
	l = 4
	n = K
	o = 9
b:
	m.StepsLeft = b - 1
	Fn672(m, o, n, 0, l, k)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	m.G0 = c + 1856
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		k = f
		l = 0
		n = f
		o = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	N = l0 - -64
	D = 9
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao != 7 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(N)))
	if A == 2 {
		i = f
		j = f
		goto c
	}
	E = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O != 6 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	g = ar
f:
	if A != 4 {
		i = g
		j = f
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch as - 2 {
	case 0:
		goto p
	case 1:
		i = g
		j = 1
		goto c
	default:
	}
	R = 4
	S = l0 + 96
	m.StepsLeft = b - 1
	T = Fn693(m, S, R)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if T == 2 {
		k = S
		l = 2
		n = R
		o = D
		goto b
	}
	i = g
	j = base.B2i32(T != 0)
c:
	m.StepsLeft = b - 1
	p = Fn8721(m, i, 3)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn8779(m, ap, c+4)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C + 16
	r = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aT = *(*int64)(unsafe.Add(a, _consts[165]))
	m.StepsLeft = b - 1
	U = Fn4978(m, r+17)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(aT, int64(32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = U
	V = U + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + V
	W = r
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W != 0 {
		goto r
	}
	z = c + 8
	ah = 0
	d = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM - d - 16
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(ah)
	if p != 11556944 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aO == 4 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP | 512
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ&64 != 0 {
		goto s
	}
	ai = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	m.StepsLeft = b - 1
	Fn4930(m, q)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto d
m:
	am = *(*int32)(unsafe.Add(a, uint32(B)))
	C = am
	goto e
n:
	k = N
	l = 6
	n = 2
	o = D
	goto b
o:
	if O == 1 {
		g = f
		goto f
	}
	P = 3
	m.StepsLeft = b - 1
	Q = Fn689(m, E, P)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if Q != 0 {
		g = Q
		goto f
	}
	k = E
	l = 5
	n = P
	o = D
	goto b
p:
	i = g
	j = 0
	goto c
r:
	ay = *(*int32)(unsafe.Add(a, uint32(p)+32))
	m.StepsLeft = b - 1
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+40, c+36, c+1728, 32, c+44)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	h = 0
	s = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == az {
		goto v
	}
	X = c - -64 + h
	t = *(*int32)(unsafe.Add(a, uint32(c+1728+s<<2)))
	e = q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q+aw<<2) <= uint32(e) {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aF) <= uint32(t) {
		goto y
	}
z:
	e = e + 16
	goto w
v:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+36))
	m.StepsLeft = b - 1
	m.T0[aC].(func(*base.Module, int32, int32, int32, int32))(m, c - -64, h>>2, c+8, base.B2i32(aB == 0))
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	W = aE
	goto q
h:
	h = ag + 4
	s = s + 1
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	ag = h
	goto h
A:
	aH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Y = 8
	aI = *(*int32)(unsafe.Add(a, uint32(e+Y)))
	*(*int64)(unsafe.Add(a, uint32(X))) = 150323855398
	u = aH & (aI + t)
	F = h + Y
	if j != 0 {
		goto B
	}
	if u == 0 {
		I = F
		goto i
	}
	H = 16
	w = u
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		ae = H
		af = F
		goto j
	}
	ab = H - 1
	ac = 10
	ad = base.I32_div_u_s(w, ac)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w-ad*ac)+uint32(_consts[170]))))
	*(*uint8)(unsafe.Add(a, uint32(ab+(c+48)))) = uint8(aK)
	H = ab
	w = ad
	goto C
y:
	aG = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(t) <= uint32(aG) {
		goto A
	}
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(J+(c - -64)))) = 59
	ag = J
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c - -64 + I))) = 48
	J = I + 4
	goto k
j:
	x = ae
	y = af
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 16 {
		goto E
	}
	J = y
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(c - -64 + F))) = 120
	Z = h + 12
	if u == 0 {
		I = Z
		goto i
	}
	G = 16
	v = u
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		ae = G
		af = Z
		goto j
	}
	aa = G - 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[171]))))
	*(*uint8)(unsafe.Add(a, uint32(aa+(c+48)))) = uint8(aJ)
	G = aa
	v = int32(uint32(v) >> 4)
	goto F
E:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+48+x))))
	*(*int32)(unsafe.Add(a, uint32(c - -64 + y))) = aL
	x = x + 1
	y = y + 4
	goto D
s:
	ai = 6
	goto t
}
func Fn8947(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, f, Q, R, d, S, q, T, l, r, g, n, U, s, V, h int32
	var W, X, Y, Z, i, aa, ab, ac, ad, c, ae, t, af, ag, u, o int32
	var ah, ai, v, aj, ak, al, w, am, an, x, ao, ap, aq, ar, as, y int32
	var at, au, av, aw, z, ax, A, B, ay, az, p, aA, aB, j, aC, aD int32
	var aE, aF, e, aG, aH, k, aI, C, aJ, D, aK, aL, aM, E, aN, aO int32
	var F, aP, aQ, G, aR, aS, H, I, aT, J, aU, aV, K, aW, L, aX int32
	var N, aY, aZ, O, a0 int32
	P = m.G0
	f = P - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q != 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if S == -1 {
		goto j
	}
	l = d - 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == 0 {
		goto k
	}
	g = d - 88
	n = d - 40
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if U&1 != 0 {
		goto l
	}
	switch r - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	m.StepsLeft = b - 1
	ac = Fn4671(m, g)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = ac
c:
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	if ae != 0 {
		goto b
	}
	t = d - 24
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	switch af {
	case 0, 5:
		goto o
	case 1, 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	default:
	}
d:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aW&2 != 0 {
		goto s
	}
t:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aY&64 != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	O = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
j:
	q = 0
	m.StepsLeft = b - 1
	Fn4470(m, q, 8591515, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	s = d - 72
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d+-64))))
	if V == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	Y = Fn4671(m, s)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto c
u:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if W&64 != 0 {
		c = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	c = h
	goto c
m:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aa&64 != 0 {
		c = i
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
	c = i
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn794(m, ay, az, 8418471, 11, 1, f+8)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aB == 6 {
		goto v
	}
	m.StepsLeft = b - 1
	aE = Fn4668(m, p)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = aE
g:
	aG = *(*int32)(unsafe.Add(a, uint32(d-32)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	k = Fn6275(m, aG, c, c+16, aH, e, -1, f+28)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if k == 0 {
		goto w
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aO&1 != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	aS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aS&64 != 0 {
		goto y
	}
	H = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = H
A:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&64 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aT - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto e
	}
	if I&128 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if aV != 0 {
		goto C
	}
	K = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto d
q:
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	au = *(*int32)(unsafe.Add(a, uint32(d-32)))
	av = *(*int32)(unsafe.Add(a, uint32(d-36)))
	m.StepsLeft = b - 1
	Fn6288(m, au, c, g, -1, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	z = 2
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	if uint32(A) < uint32(z) {
		goto E
	}
	B = 3
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	goto d
p:
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	ao = *(*int32)(unsafe.Add(a, uint32(d-32)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	aq = *(*int32)(unsafe.Add(a, uint32(d-36)))
	m.StepsLeft = b - 1
	Fn6263(m, ao, c, f+8, g, base.B2i32(ap == 2), aq, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < as {
		goto G
	}
	y = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto d
o:
	ag = *(*int32)(unsafe.Add(a, uint32(d-32)))
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.StepsLeft = b - 1
	o = Fn6261(m, 0, u)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if o == 0 {
		goto I
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = 0
	aj = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	ak = Fn6253(m, u, c+16, ai, v, v, o, aj)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 0 <= ak {
		goto J
	}
	w = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b - 1
	Fn6262(m, o)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	w = 3
	goto K
G:
	y = 3
	goto H
E:
	B = z
	goto F
v:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aC&64 != 0 {
		e = j
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
	e = j
	goto g
w:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C&64 != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	D = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto f
	}
	if C&128 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
f:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aL&64 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aM - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
L:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto f
x:
	F = d - 72
	m.StepsLeft = b - 1
	Fn4647(m, F)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aQ&64 != 0 {
		goto M
	}
	G = 262
N:
	*(*int32)(unsafe.Add(a, uint32(d+-64))) = G
	goto A
M:
	G = 6
	goto N
y:
	H = 6
	goto z
B:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto e
C:
	K = 3
	goto D
s:
	L = 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aX == L {
		goto O
	}
	N = L
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto t
O:
	N = 2
	goto P
}
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, r, s, H, I, J, j, K, L, t, N, O, P, d, Q int32
	var R, S, T, U, u, V, W, X, e, Y, Z, aa, ab, ac, v, ad int32
	var ae, af, f, ag, ah, ai, aj, ak, al, w, am, an, ao, k, ap, l int32
	var x, aq, ar, as, at, au, g, av, aw, ax, ay, y, az, aA, aB, h int32
	var aC, z, aD, aE, aF, aG, A, aH, aI, aJ, i, aK, aL, aM, aN, B int32
	var C, aO, aP, aQ, n, aR, D, E, aS, aT, aU, o, p, q, aV, F int32
	var aW, aX, aY int32
	c = 12717112
	G = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, _consts[173])) = G
	r = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if r != 0 {
		goto d
	}
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0-79))))
	if L != 0 {
		goto f
	}
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0-63))))
	if U != 0 {
		goto h
	}
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0-111))))
	if ac != 0 {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	switch ak - 2 {
	case 0, 1:
		goto l
	default:
	case 5:
		goto m
	case 8, 9:
		goto n
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	aW = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aW - F) >> 4
	m.StepsLeft = b - 1
	aX = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	m.StepsLeft = b
	return aX
d:
	s = *(*int32)(unsafe.Add(a, _consts[173]))
	H = *(*int32)(unsafe.Add(a, _consts[174]))
	if s == H {
		goto o
	}
	j = s
p:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	K = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = K + 16
	goto e
o:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[173]))
		j = J
		goto p
	}
a:
	m.StepsLeft = b
	return 0
f:
	t = *(*int32)(unsafe.Add(a, _consts[173]))
	N = *(*int32)(unsafe.Add(a, _consts[174]))
	if t == N {
		goto q
	}
	d = t
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l0-84)))
	R = *(*int32)(unsafe.Add(a, uint32(l0-88)))
	S = *(*int32)(unsafe.Add(a, uint32(l0-80)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	T = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = T + 16
	goto g
q:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[173]))
	d = P
	goto r
h:
	u = *(*int32)(unsafe.Add(a, _consts[173]))
	V = *(*int32)(unsafe.Add(a, _consts[174]))
	if u == V {
		goto s
	}
	e = u
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+-64)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	ab = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = ab + 16
	goto i
s:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[173]))
	e = X
	goto t
j:
	v = *(*int32)(unsafe.Add(a, _consts[173]))
	ad = *(*int32)(unsafe.Add(a, _consts[174]))
	if v == ad {
		goto u
	}
	f = v
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0-116)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0-120)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0-112)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	aj = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = aj + 16
	goto k
u:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[173]))
	f = af
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	aV = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = aV + 16
	goto b
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	if aN == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if B != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[173]))
	aS = *(*int32)(unsafe.Add(a, _consts[174]))
	if E == aS {
		goto y
	}
	o = E
z:
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	p = o
	q = 776
	goto c
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0-7))))
	if ay != 0 {
		goto A
	}
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0-23))))
	if aG == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[173]))
	aH = *(*int32)(unsafe.Add(a, _consts[174]))
	if A == aH {
		goto C
	}
	i = A
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	p = i
	q = aK
	goto c
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	w = *(*int32)(unsafe.Add(a, _consts[173]))
	am = *(*int32)(unsafe.Add(a, _consts[174]))
	if w == am {
		goto E
	}
	k = w
F:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	ap = *(*int32)(unsafe.Add(a, _consts[173]))
	l = ap + 16
	*(*int32)(unsafe.Add(a, _consts[173])) = l
	x = l0 - 32
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aq == 0 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0-31))))
	if ar == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[174]))
	if as == l {
		goto G
	}
	g = l
H:
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	p = g
	q = av
	goto c
E:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[173]))
	k = ao
	goto F
G:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[173]))
	g = au
	goto H
A:
	y = *(*int32)(unsafe.Add(a, _consts[173]))
	az = *(*int32)(unsafe.Add(a, _consts[174]))
	if y == az {
		goto I
	}
	h = y
J:
	aC = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	z = 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0-z)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	aF = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = aF + z
	goto B
I:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[173]))
	h = aB
	goto J
C:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[173]))
	i = aJ
	goto D
w:
	C = *(*int32)(unsafe.Add(a, _consts[173]))
	aO = *(*int32)(unsafe.Add(a, _consts[174]))
	if C == aO {
		goto K
	}
	n = C
L:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	aR = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int32)(unsafe.Add(a, _consts[173])) = aR + 16
	goto x
K:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[173]))
	n = aQ
	goto L
y:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[173]))
	o = aU
	goto z
}
func Fn9351(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aj, c, n, ak, al, t, K, am, an, ao, ap, L, N, O, aq int32
	var u, ar, P, Q, R, as, S, T, U, o, p, q, r, at, au, k int32
	var V, av, s, aw, W, v, ax, ay, az, w, aA, aB, aC, aD, X, aE int32
	var Y, d, aF, e, Z, aa, aG, aH, aI, aJ, aK, x, aL, aM, g, y int32
	var aN, f, ab, aO, aP, aQ, aR, aS, aT, aU, aV, aW, z, A, aX, aY int32
	var aZ, a0, a1, a2, B, C, ac, a3, ad, a4, a5, a6, a7, a8, ae, j int32
	var a9, ba, af, bb, ag, D, bc, E, bd, F, be, bf, bg, bh, bi, h int32
	var bj, bk, bl, bm, bn, l, bo, bp, ah, G, H, I, J int32
	var ai, bq, br, bs, bt, bu, bv, bw, bx int64
	_ = ax
	i = 0
	aj = m.G0
	c = aj - 80
	m.G0 = c
	base.MemoryFill(m, c+32, i, int32(48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if 4 <= uint32(n) {
		goto m
	}
	if n == 0 {
		s = i
		goto f
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al == 1 {
		goto n
	}
	K = l0 + 48
	m.StepsLeft = b - 1
	am = Fn707(m, K, c+32, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn708(m, c+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if n == 1 {
		s = i
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ap - 2 {
	case 0:
		goto q
	case 1:
		u = 1
		goto i
	default:
	}
	L = 2
	N = l0 - -64
	m.StepsLeft = b - 1
	O = Fn693(m, N, L)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if O == 2 {
		goto r
	}
	u = base.B2i32(O != 0)
i:
	if n != 3 {
		k = 0
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch ar - 2 {
	case 0:
		goto s
	case 1:
		k = 1
		goto g
	default:
	}
	P = 3
	Q = l0 + 80
	m.StepsLeft = b - 1
	R = Fn693(m, Q, P)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if R == 2 {
		goto t
	}
	k = base.B2i32(R != 0)
g:
	if u != 0 {
		s = k
		goto f
	}
	V = 0
	m.StepsLeft = b - 1
	Fn10345(m, V, 8, 8400392, V)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = k
f:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aw != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ai
	aD = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	X = Fn4501(m, aD, 8597276, 12)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto v
	}
	Y = 0
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
j:
	d = c + 8
	aF = m.G0
	e = aF - 32
	m.G0 = e
	Z = *(*int32)(unsafe.Add(a, _consts[176]))
	if Z != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aa = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[176])) = aa
	m.StepsLeft = b - 1
	Fn4504(m, aa, 1, 6, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[176]))
	m.StepsLeft = b - 1
	Fn4516(m, aI)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[176]))
	x = aK
y:
	aL = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+16))
	g = aM
	y = aL * 24
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto A
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if aN == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ab == 0 {
		goto B
	}
C:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aP != aQ {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aR != aS {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != aU {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab == aV {
		j = g
		goto c
	}
	m.StepsLeft = b - 1
	aW = Fn767(m, f, d)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		j = g
		goto c
	}
b:
	ae = 24
	g = g + ae
	y = y - ae
	goto z
h:
	m.G0 = c + 80
	m.StepsLeft = b
	return
s:
	k = 0
	goto g
d:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn672(m, o, r, at, q, p)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto h
m:
	m.StepsLeft = b - 1
	Fn671(m, 0, 3)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		o = 1
		p = i
		q = 0
		r = i
		goto d
	}
a:
	m.StepsLeft = b
	return
o:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 0 {
		goto D
	}
	T = 9
E:
	if S != 0 {
		goto F
	}
	U = 13
G:
	o = T
	p = K
	q = U
	r = 1
	goto d
n:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	goto p
q:
	u = 0
	goto i
r:
	o = 9
	p = N
	q = 2
	r = L
	goto d
t:
	o = 9
	p = Q
	q = 2
	r = P
	goto d
D:
	T = 11
	goto E
F:
	U = 0
	goto G
u:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto H
	}
	w = W
I:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aA != 1 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)+56))
	if aB != 5230 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8489063, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto h
H:
	v = 0
	m.StepsLeft = b - 1
	ax = Fn769(m, c+40, v, 2, v, c+8, v)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = az
	goto I
v:
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aE
	goto w
e:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto h
x:
	x = Z
	goto y
J:
	if j != 0 {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba == 12716880 {
		goto L
	}
M:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != 0 {
		goto N
	}
O:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E != 0 {
		goto P
	}
Q:
	F = *(*int32)(unsafe.Add(a, _consts[176]))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if be&128 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bh = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	h = bh
S:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bj
	bq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(h))) = br
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	m.StepsLeft = b - 1
	bk = Fn4551(m, F, e+8)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto k
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if bm&128 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
k:
	if s == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[176]))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(bo) < 2 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ah = 24
	G = bp*ah - ah
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	I = G + H
	bs = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bu
	if G != 0 {
		goto U
	}
V:
	J = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = bx
	m.StepsLeft = b - 1
	Fn4519(m, l)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	goto J
A:
	j = 0
	goto c
W:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	if aX&4 == 0 {
		goto l
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(z)+6)))
	if aY&4 == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aZ != a0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 != a2 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if B == C {
		j = g
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ac != a3 {
		goto b
	}
	ad = 16
	m.StepsLeft = b - 1
	a4 = Fn10583(m, B+ad, C+ad, ac)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		j = g
		goto c
	}
	goto b
B:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aO == 0 {
		goto W
	}
	goto C
l:
	if z != A {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 != a6 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a7 == a8 {
		j = g
		goto c
	}
	goto b
K:
	m.StepsLeft = b - 1
	Fn708(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto e
L:
	m.StepsLeft = b - 1
	af = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, af, ag, int32(156))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	goto M
N:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bc + 1
	goto O
P:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bd + 1
	goto Q
R:
	m.StepsLeft = b - 1
	bf = Fn4928(m, 20)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	h = bf
	goto S
T:
	m.StepsLeft = b - 1
	Fn10608(m, h)
	a = m.M
	b = m.StepsLeft
	goto k
U:
	base.MemoryCopy(m, H+24, H, G)
	goto V
}
func Fn9562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, bd, be, aD, r, bf, aE, L, bg, aF, B, bh, bi, ak, c, C int32
	var bj, aG, d, D, aH, f, N, bk, aI, O, al, P, bl, aJ, Q, am int32
	var R, bm, an, S, ao, T, bn, aK, aL, l, n, E, bo, U, ap, bp int32
	var aM, aN, aO, aP, aq, aQ, ar, s, t, V, aR, bq, aS, aT, u, br int32
	var aU, as, bs, bt, bu, bv, F, bw, aV, bx, v, w, G, H, W, g int32
	var x, X, Y, y, by, Z, bz, bA, bB, bC, bD, at, aW, h, aX, e int32
	var aa, o, i, ab, bE, aY, ac, au, ad, bF, aZ, ae, av, af, bG, aw int32
	var ag, ax, ah, bH, a0, a1, p, q, I, bI, ai, ay, bJ, a2, a3, a4 int32
	var a5, az, a6, aA, z, A, aj, a7, bK, a8, a9, j, bL, aB, k, bM int32
	var bN, bO, J, bP, bQ, K, bR, ba, bb, bc, bS, bT, bU, bV int32
	if base.B2i32(l2 == 0)|base.B2i32(uint32(l1) < 3) != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, _consts[177]))
	if aC == 0 {
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bd != 46 {
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if be != 47 {
		goto d
	}
	aD = l1 + aC + 1
	m.StepsLeft = b - 1
	r = Fn4978(m, aD&-8+24)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aD
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	L = *(*int32)(unsafe.Add(a, _consts[177]))
	if L == aE {
		ak = L
		c = r
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, _consts[178]))
	base.MemoryCopy(m, r+16, bg, L)
	ak = L
	c = r
k:
	C = l0 + l1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aG = base.B2i32(bj == 47)
	d = l0 + aG
	D = aG
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = l0 + D
	f = C - d
	N = 0
	if base.B2i32(d&3 == N)|base.B2i32(f == N) == N {
		goto r
	}
	l = d
	n = f
	E = base.B2i32(f != N)
e:
	if E == 0 {
		goto l
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(47 == bo)|base.B2i32(uint32(n) < 4) == 0 {
		goto s
	}
	aQ = l
	ar = n
t:
	if ar == 0 {
		goto l
	}
	s = aQ
	t = ar
b:
	V = s
	aR = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 47 == bq {
		goto v
	}
	aS = 1
	aT = aR - aS
	if aT != 0 {
		V = V + aS
		aR = aT
		goto u
	}
l:
	u = 0
w:
	if u == 0 {
		goto x
	}
	if u != aH {
		goto g
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if br != 47 {
		goto g
	}
	aU = 1
	d = u + aU
	D = D + aU
	goto q
d:
	aF = l1 + 2
	m.StepsLeft = b - 1
	B = Fn4978(m, aF&-8+24)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh == 0 {
		bi = 47
		*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(bi)
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
		ak = 1
		c = B
		goto k
	}
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[179]))
	m.StepsLeft = b
	return bV
g:
	v = c + 16
	w = u
	G = ak
	H = aH
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		k = G
		goto n
	}
	W = w
	g = G
	x = w - H
	X = H
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(x) {
		goto z
	}
A:
	if x == 1 {
		goto B
	}
C:
	if 2 <= uint32(g) {
		goto D
	}
	at = g
E:
	aW = x + 1
	if aW != 0 {
		goto F
	}
G:
	h = at + x
i:
	if W == C {
		k = h
		goto n
	}
	aX = W + 1
	e = aX
	aa = C - 1 - W
	o = aX
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = C - e
	ab = 0
	if base.B2i32(e&3 == ab)|base.B2i32(i == ab) == ab {
		goto I
	}
	p = e
	q = i
	I = base.B2i32(i != ab)
f:
	if I == 0 {
		goto o
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(47 == bI)|base.B2i32(uint32(q) < 4) == 0 {
		goto J
	}
	a6 = p
	aA = q
K:
	if aA == 0 {
		goto o
	}
	z = a6
	A = aA
c:
	aj = z
	a7 = A
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if 47 == bK {
		goto M
	}
	a8 = 1
	a9 = a7 - a8
	if a9 != 0 {
		aj = aj + a8
		a7 = a9
		goto L
	}
o:
	j = 0
N:
	if j != 0 {
		goto O
	}
	if aa != 0 {
		W = C
		g = h
		x = aa
		X = o
		goto y
	}
	w = j
	G = h
	H = o
	goto h
x:
	as = l0 + D
	switch l1 - D {
	case 0:
		goto g
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn4978(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	aV = F + 16
	if l1 != 0 {
		goto R
	}
S:
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+aV))) = uint8(bx)
	m.StepsLeft = b
	return F
r:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bk == 47 {
		goto T
	}
	aI = 1
	O = f - aI
	al = 0
	P = d + aI
	if base.B2i32(P&3 == al)|base.B2i32(O == al) != 0 {
		l = P
		n = O
		E = base.B2i32(O != al)
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bl == 47 {
		s = P
		t = O
		goto b
	}
	aJ = 2
	Q = f - aJ
	am = 0
	R = d + aJ
	if base.B2i32(R&3 == am)|base.B2i32(Q == am) != 0 {
		l = R
		n = Q
		E = base.B2i32(Q != am)
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bm == 47 {
		s = R
		t = Q
		goto b
	}
	an = 3
	S = f - an
	ao = 0
	T = d + an
	if base.B2i32(T&an == ao)|base.B2i32(S == ao) != 0 {
		l = T
		n = S
		E = base.B2i32(S != ao)
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bn == 47 {
		s = T
		t = S
		goto b
	}
	aK = 4
	aL = f - aK
	l = d + aK
	n = aL
	E = base.B2i32(aL != 0)
	goto e
T:
	s = d
	t = f
	goto b
s:
	U = l
	ap = n
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(U)))
	aM = bp ^ 791621423
	aN = -2139062144
	if (16843008-aM|aM)&aN != aN {
		s = U
		t = ap
		goto b
	}
	aO = 4
	aP = U + aO
	aq = ap - aO
	if 3 < uint32(aq) {
		U = aP
		ap = aq
		goto U
	}
	aQ = aP
	ar = aq
	goto t
v:
	u = V
	goto w
Q:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bt != 46 {
		goto j
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(as+1))))
	if bu != 46 {
		goto j
	}
	goto m
P:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bs != 46 {
		goto j
	}
	goto m
R:
	base.MemoryCopy(m, aV, l0, l1)
	goto S
V:
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(v+k))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bN&64 != 0 {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO != 1 {
		goto p
	}
	m.StepsLeft = b - 1
	J = Fn4983(m, c, 1, k, 24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = k
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bQ & -513
	m.StepsLeft = b
	return J
n:
	goto V
z:
	Y = x
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		goto X
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Y+(X-1)))))
	if bB == 46 {
		Y = Y - 1
		goto W
	}
	goto A
X:
	y = g
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(y) {
		goto Z
	}
	Z = base.B2i32(g != 0)
aa:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bz != 47 {
		goto ab
	}
	h = Z - base.B2i32(1 < uint32(y))
	goto i
ac:
	y = y - 1
	goto Y
Z:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y+(c+15)))))
	if by != 47 {
		goto ac
	}
	Z = y
	goto aa
ab:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(v+Z))) = uint8(bA)
	h = Z
	goto i
B:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bC == 46 {
		h = g
		goto i
	}
	goto C
D:
	bD = 47
	*(*uint8)(unsafe.Add(a, uint32(v+g))) = uint8(bD)
	at = g + 1
	goto E
F:
	base.MemoryCopy(m, v+at, X, aW)
	goto G
I:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bE == 47 {
		goto ad
	}
	aY = 1
	ac = i - aY
	au = 0
	ad = e + aY
	if base.B2i32(ad&3 == au)|base.B2i32(ac == au) != 0 {
		p = ad
		q = ac
		I = base.B2i32(ac != au)
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bF == 47 {
		z = ad
		A = ac
		goto c
	}
	aZ = 2
	ae = i - aZ
	av = 0
	af = e + aZ
	if base.B2i32(af&3 == av)|base.B2i32(ae == av) != 0 {
		p = af
		q = ae
		I = base.B2i32(ae != av)
		goto f
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bG == 47 {
		z = af
		A = ae
		goto c
	}
	aw = 3
	ag = i - aw
	ax = 0
	ah = e + aw
	if base.B2i32(ah&aw == ax)|base.B2i32(ag == ax) != 0 {
		p = ah
		q = ag
		I = base.B2i32(ag != ax)
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bH == 47 {
		z = ah
		A = ag
		goto c
	}
	a0 = 4
	a1 = i - a0
	p = e + a0
	q = a1
	I = base.B2i32(a1 != 0)
	goto f
ad:
	z = e
	A = i
	goto c
J:
	ai = p
	ay = q
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	a2 = bJ ^ 791621423
	a3 = -2139062144
	if (16843008-a2|a2)&a3 != a3 {
		z = ai
		A = ay
		goto c
	}
	a4 = 4
	a5 = ai + a4
	az = ay - a4
	if 3 < uint32(az) {
		ai = a5
		ay = az
		goto ae
	}
	a6 = a5
	aA = az
	goto K
M:
	j = aj
	goto N
O:
	if j != o {
		w = j
		G = h
		H = o
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bL != 47 {
		w = j
		G = h
		H = o
		goto h
	}
	aB = 1
	e = j + aB
	aa = aa - aB
	o = o + aB
	goto H
p:
	m.StepsLeft = b - 1
	K = Fn4978(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) < uint32(ba) {
		goto af
	}
	bb = ba
ag:
	bc = bb + 1
	if bc != 0 {
		goto ah
	}
ai:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bS&64 == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return K
af:
	bb = k
	goto ag
ah:
	base.MemoryCopy(m, K+16, v, bc)
	goto ai
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bT - 1
	goto ak
}
func Fn10312(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, g, e, ab, ac, ad, t, ae, af, ag, ah, c, u, ai, v, w int32
	var x, aj, k, ak, al, y, h, am, an, z, ao, ap, o, aq, A, ar int32
	var i, as, at, B, au, av, j, aw, ax, p, ay, az, aA, C, D, aB int32
	var aC, E, aD, aE, aF, aG, aH, aI, aJ, F, G, f, aK, H, aL, aM int32
	var l, I, aN, aO, J, K, aP, aQ, L, aR, N, q, aS, O, aT, aU int32
	var P, aV, Q, aW, aX, R, aY, aZ, S, a0, a1, r, s, T, a2, a3 int32
	var U, a4, a5, V, a6, a7, W, a8, a9, X, Y, Z, ba, d, aa int32
	_, _, _, _ = am, as, aw, aB
	n = 0
	g = m.G0
	e = g + -64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ad = *(*int32)(unsafe.Add(a, _consts[180]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(g+-48))) = g + -8
	*(*int32)(unsafe.Add(a, uint32(g+-44))) = g + -20
	*(*int32)(unsafe.Add(a, uint32(g+-40))) = g + -12
	*(*int32)(unsafe.Add(a, uint32(g+-36))) = g + -24
	*(*int32)(unsafe.Add(a, uint32(e))) = g + -28
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g + -4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g + -16
	if ac == 8 {
		goto f
	}
	t = n
g:
	m.StepsLeft = b - 1
	ae = Fn710(m, ab, t, 8718391, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	c = *(*int32)(unsafe.Add(a, uint32(ah-8)))
	if c == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+60))
	w = *(*int32)(unsafe.Add(a, uint32(e)+56))
	x = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aj = m.G0
	k = aj - 48
	m.G0 = k
	if c != 0 {
		goto i
	}
	y = 0
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 8760681
	h = 0
	m.StepsLeft = b - 1
	am = Fn5494(m, h, h, h, y, h, 25, 1, 3, h, h, h, h, h, 8461360, k)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = k + 48
	if d == -1 {
		goto k
	}
	aa = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aa
d:
	m.G0 = e - -64
	m.StepsLeft = b
	return
f:
	t = l0 + 16
	goto g
a:
	m.StepsLeft = b
	return
h:
	u = 0
	m.StepsLeft = b - 1
	Fn4470(m, u, 8424944, u)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	o = ap
o:
	if o == 0 {
		goto e
	}
	if o == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	A = aq
q:
	if A == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 8760429
	i = 0
	m.StepsLeft = b - 1
	as = Fn5494(m, i, i, i, ar, i, 25, 1, 3, i, i, i, i, i, 8461360, k+32)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = -1
	goto b
i:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = al
	goto j
e:
	if w != 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
c:
	f = -1
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	H = Fn5291(m, aK, 8664388)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if H < 0 {
		d = f
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	l = c + 28
	m.StepsLeft = b - 1
	I = Fn5260(m, aM, 1, l)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if I < 0 {
		d = f
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		goto s
	}
	J = 8679787
t:
	m.StepsLeft = b - 1
	K = Fn5291(m, aO, J)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if K < 0 {
		d = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	L = Fn5260(m, aQ, 1, l)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if L < 0 {
		d = f
		goto b
	}
	N = H + I + K + L
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aS != 0 {
		goto u
	}
	r = q
	s = N
v:
	if x != 0 {
		goto w
	}
	X = s
	Y = r
x:
	m.StepsLeft = b - 1
	Z = Fn5291(m, Y, 8753521)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if Z < 0 {
		d = f
		goto b
	}
	d = Z + X
	goto b
n:
	o = 0
	goto o
p:
	A = 0
	goto q
r:
	m.StepsLeft = b - 1
	B = Fn5241(m, w)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if B == 0 {
		goto y
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = B
	ay = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ay == 0 {
		goto z
	}
	D = p
A:
	m.StepsLeft = b - 1
	aB = Fn5244(m, D, 1)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if aD != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.StepsLeft = b - 1
	aH = Fn5022(m, aG)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aJ)+60)) = aH
	goto c
y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8739228
	j = 0
	m.StepsLeft = b - 1
	aw = Fn5494(m, j, j, j, av, j, 25, 32, 3, j, j, j, j, j, 8461360, k+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = -1
	goto b
z:
	m.StepsLeft = b - 1
	az = Fn5123(m, 4000)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = az
	D = C
	goto A
s:
	J = v
	goto t
u:
	m.StepsLeft = b - 1
	O = Fn5291(m, q, 8664454)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if O < 0 {
		d = f
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	P = Fn5260(m, aU, 1, l)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if P < 0 {
		d = f
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.StepsLeft = b - 1
	R = Fn5291(m, Q, aX)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if R < 0 {
		d = f
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	S = Fn5260(m, aZ, 1, l)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if S < 0 {
		d = f
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = a1
	s = O + N + P + R + S
	goto v
w:
	m.StepsLeft = b - 1
	T = Fn5291(m, r, 8664484)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if T < 0 {
		d = f
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	U = Fn5260(m, a3, 1, l)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if U < 0 {
		d = f
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	V = Fn5291(m, a5, x)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if V < 0 {
		d = f
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	W = Fn5260(m, a7, 1, l)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if W < 0 {
		d = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	X = T + s + U + V + W
	Y = a9
	goto x
k:
	aa = 2
	goto l
}
