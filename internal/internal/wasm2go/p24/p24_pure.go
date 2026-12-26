package p24

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p18"
	"math"
	"unsafe"
)

func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aL, c, e, R, aM, aN, q, S, B, T, U, C, g, aO, x int32
	var V, D, aP, aQ, aR, W, X, aS, aT, aU, aV, y, Y, Z, aa, aW int32
	var aX, ab, ac, aY, aZ, a0, a1, a2, a3, a4, a5, ad, ae, a6, a7, a8 int32
	var a9, ba, bb, af, ag, bc, bd, be, ah, ai, bf, bg, bh, bi, bj, bk int32
	var E, bl, bm, r, aj, F, ak, al, G, h, bn, s, bo, am, H, an int32
	var n, o, ao, t, bp, i, bq, br, bs, u, ap, I, aq, ar, J, j int32
	var bt, z, as, K, k, d, at, au, av, bu, bv, bw, aw, ax, bx, by int32
	var bz, bA, bB, ay, az, aA, aB, bC, L, bD, bE, bF, p, bG, aC, aD int32
	var bH, aE, bI, bJ, bK, bL, N, aF, bM, bN, v, aG, O, aH, aI, P int32
	var l, bO, w, bP, aJ, aK, Q, bQ, f int32
	_ = bJ
	A = 0
	aL = m.G0
	c = aL - 112
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e&2097220 == 4 {
		goto m
	}
	V = l6 & 4
	D = 0
	if base.B2i32(V == D)|base.B2i32(e&32 == D) == D {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		goto i
	}
	Y = 16
	Z = y & Y
	if Z != e&Y {
		goto o
	}
	af = 64
	if uint32(y&af) <= uint32(e&af) {
		goto i
	}
	if l6&2 != 0 {
		goto c
	}
	ag = 0
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bc == 2 {
		goto p
	}
	ah = ag
	ai = ag
q:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bg
	m.StepsLeft = b - 1
	Fn4465(m, ah, ai, 8621979, c+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 112
	m.StepsLeft = b
	return f
j:
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bQ | 8
	f = R
	goto b
d:
	Q = l0
	goto j
m:
	R = 2
	if l6&16 == 0 {
		f = R
		goto b
	}
	if base.B2i32(l6&1 == 0)|base.B2i32(l1 == l4) != 0 {
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aM&2 != 0 {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aN != 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 160 <= uint32(S-B) {
		goto r
	}
	T = 176
	U = S - q
	if uint32(U) <= uint32(T) {
		goto s
	}
	C = U
t:
	m.StepsLeft = b - 1
	g = Fn4978(m, C)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + C
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 176
	x = g + 16
u:
	base.MemoryCopy(m, x, l0, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = x
	Q = x
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 160
	x = B
	goto u
s:
	C = T
	goto t
a:
	m.StepsLeft = b
	return 0
c:
	f = 0
	goto b
n:
	if l6&2 != 0 {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aP == 2 {
		goto v
	}
	W = 0
	X = A
w:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aT
	m.StepsLeft = b - 1
	Fn4465(m, W, X, 8701577, c+80)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	W = aR
	X = aQ
	goto w
i:
	E = 0
	if base.B2i32(l6&16 == E)|base.B2i32(e&12 == E) == E {
		goto x
	}
	n = l6
	o = l0
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if ao != 0 {
		goto z
	}
	t = l2
A:
	if e&2097152 == 0 {
		i = l2
		goto k
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bp&64 != 0 {
		i = t
		goto k
	}
	f = 2
	goto b
o:
	if l6&2 != 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Z != 0 {
		goto B
	}
	if aa == 2 {
		goto C
	}
	ad = A
	ae = 0
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7
	m.StepsLeft = b - 1
	Fn4465(m, ae, ad, 8622122, c+48)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if aa == 2 {
		goto E
	}
	ab = A
	ac = 0
F:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aZ
	m.StepsLeft = b - 1
	Fn4465(m, ac, ab, 8622183, c - -64)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ab = aX
	ac = aW
	goto F
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ad = a5
	ae = a4
	goto D
p:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ah = be
	ai = bd
	goto q
x:
	if base.B2i32(l6&1 == 0)|base.B2i32(l1 == l4) != 0 {
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bl&2 != 0 {
		goto e
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bm != 2 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(aj-F) {
		goto G
	}
	ak = 176
	al = aj - r
	if uint32(al) <= uint32(ak) {
		goto H
	}
	G = al
I:
	m.StepsLeft = b - 1
	h = Fn4978(m, G)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = r
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + G
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 176
	s = h + 16
J:
	base.MemoryCopy(m, s, l0, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = l6 & 126
	H = s
	an = bo
K:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = an | 8
	n = am
	o = H
	goto y
e:
	am = l6
	H = l0
	an = y
	goto K
G:
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 160
	s = F
	goto J
H:
	G = ak
	goto I
z:
	t = ao
	goto A
k:
	if n&32 == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bq == t {
		goto l
	}
	if base.B2i32(n&1 == 0)|base.B2i32(l1 == l4) != 0 {
		goto f
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if br&2 != 0 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bs != 2 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 160 <= uint32(ap-I) {
		goto L
	}
	aq = 176
	ar = ap - u
	if uint32(ar) <= uint32(aq) {
		goto M
	}
	J = ar
N:
	m.StepsLeft = b - 1
	j = Fn4978(m, J)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, _consts[0])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + J
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 176
	z = j + 16
O:
	base.MemoryCopy(m, z, o, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = z
	as = n & -2
	K = z
P:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = t
	k = as
	d = K
Q:
	at = 0
	au = 7
	if base.B2i32(k&8 == at)|base.B2i32(uint32(y&au) <= uint32(e&au)) == at {
		goto R
	}
	if k&4 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	L = Fn386(m, d, l1, i, l3)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if k&2 != 0 {
		f = L
		goto b
	}
	switch L + 1 {
	case 0:
		goto S
	default:
	case 3:
		goto g
	}
	m.StepsLeft = b - 1
	Fn387(m, d, l1, i, l3, L)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
g:
	N = 2
	if k&64 == 0 {
		f = N
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aF&268435456 == 0 {
		f = N
		goto b
	}
	if base.B2i32(k&1 == 0)|base.B2i32(l1 == l4) != 0 {
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bM&2 != 0 {
		goto h
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bN != 2 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 160 <= uint32(aG-O) {
		goto T
	}
	aH = 176
	aI = aG - v
	if uint32(aI) <= uint32(aH) {
		goto U
	}
	P = aI
V:
	m.StepsLeft = b - 1
	l = Fn4978(m, P)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, _consts[0])) = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + P
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 176
	w = l + 16
W:
	base.MemoryCopy(m, w, d, int32(156))
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	bP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aJ = bP
	aK = w
X:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ & -268435457
	f = N
	goto b
l:
	k = n
	d = o
	goto Q
f:
	as = n
	K = o
	goto P
L:
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 160
	z = I
	goto O
M:
	J = aq
	goto N
R:
	if k&2 != 0 {
		goto c
	}
	av = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu == 2 {
		goto Y
	}
	aw = av
	ax = av
Z:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ay = e & 1
	if ay != 0 {
		goto aa
	}
	az = 8471890
ab:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if e&4 != 0 {
		goto ac
	}
	aA = 8581714
ad:
	if ay != 0 {
		goto ae
	}
	aB = aA
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	m.StepsLeft = b - 1
	Fn4465(m, ax, aw, 8455100, c)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+104))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aw = bw
	ax = bv
	goto Z
aa:
	az = 8762000
	goto ab
ac:
	aA = 8540116
	goto ad
ae:
	aB = 8606182
	goto af
S:
	m.StepsLeft = b - 1
	bE = Fn366(m, l4)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4968(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	aD = p + 160
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bH == aC {
		goto ag
	}
	base.MemoryCopy(m, aD, d, int32(156))
ah:
	aE = p + 4
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bI == 1 {
		goto ai
	}
	base.MemoryCopy(m, aE, i, int32(156))
aj:
	*(*int32)(unsafe.Add(a, uint32(p)+320)) = l3
	*(*int32)(unsafe.Add(a, uint32(p)+316)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = p
	m.StepsLeft = b - 1
	bJ = Fn4551(m, bE, c+96)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto g
ag:
	base.MemoryCopy(m, aD, d, int32(92))
	goto ah
ai:
	base.MemoryCopy(m, aE, i, int32(92))
	goto aj
h:
	aJ = aF
	aK = d
	goto X
T:
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 160
	w = O
	goto W
U:
	P = aH
	goto V
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, e, aO, J, K, aP, aQ, aR, k, L, u, N, O, v, f, aS int32
	var q, aT, aU, w, c, aV, aW, aX, aY, aZ, g, P, a0, x, Q, R int32
	var S, T, U, y, h, a1, r, V, a2, a3, z, A, a4, W, B, X int32
	var s, t, a5, Y, a6, a7, Z, C, aa, D, l, E, ab, a8, a9, i int32
	var ba, ac, bb, ad, bc, bd, be, bf, ae, af, bg, ag, ah, bh, bi, bj int32
	var bk, bl, F, ai, bm, aj, bn, bo, bp, bq, br, bs, bt, G, ak, bu int32
	var bv, n, bw, bx, by, al, bz, bA, bB, bC, bD, am, bE, an, ao, ap int32
	var aq, bF, bG, bH, bI, bJ, ar, bK, bL, bM, as, bN, bO, bP, bQ, H int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, at, b1, d, b2, b3, au int32
	var av, b4, b5, b6, b7, b8, aw, b9, ca, ax, cb, cc, cd, ce, ay, cf int32
	var cg, o, ch, ci, cj, az, ck, cl, cm, aA, aB, cn, aC, aD, j, aE int32
	var co, cp, aF, cq, cr, aG, aH, cs, p, ct, cu, cv, aI, cw, cx, aJ int32
	var aK, cy, cz, cA, cB, aL, cC, cD, cE, aM, cF, cG int32
	var cH, cI, I int64
	_, _, _, _, _ = aY, a2, bd, bz, cy
	aN = m.G0
	e = aN - 48
	m.G0 = e
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	J = aO & 33554431
	if J == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K | 256
	if l3&128 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K | 2097408
g:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aP == 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(k)+4))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 40 <= uint32(L-u) {
		goto s
	}
	N = 56
	O = L - k
	if uint32(O) <= uint32(N) {
		goto t
	}
	v = O
u:
	m.StepsLeft = b - 1
	f = Fn4978(m, v)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + v
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 56
	q = f + 16
v:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aT != 11 {
		c = q
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = aU & -4097
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	if l3&16 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w | 33554432
	c = q
e:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aV != 6 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if aX&64 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aY = Fn4751(m, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
h:
	g = l3 | base.B2i32(l3&7 == 0)
	if g&7297 == 129 {
		goto x
	}
	P = l3 & 7168
	if P == 0 {
		h = g
		goto i
	}
	if J == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g&7<<2)+uint32(_consts[1])))
	if uint32(P) < uint32(a0) {
		goto z
	}
	x = g & -7169
	Q = 1025
	if g&Q == Q {
		goto A
	}
	R = g
B:
	S = 2050
	if l3&S == S {
		goto C
	}
	T = R
D:
	U = 4100
	if l3&U == U {
		goto E
	}
	y = T
F:
	h = int32(uint32(y)>>7)&32 | y
i:
	if h&512 == 0 {
		goto j
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
c:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bT != 1 {
		d = l1
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+76)))
	if bV == 1 {
		goto G
	}
	at = l1
H:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if b1 != 0 {
		goto I
	}
	d = at
k:
	if h&1 != 0 {
		goto J
	}
	if h&4 != 0 {
		goto K
	}
	ax = 1
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cc == ax {
		goto L
	}
	ay = 0
M:
	m.StepsLeft = b - 1
	cf = Fn4766(m, 8686645, ax, d+16, cb, ay)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	o = cf
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ck != 1 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+76)))
	if cm != 1 {
		goto l
	}
	if base.I32_wrap_i64(int64(uint64(I)>>32))&4194304 == 0 {
		goto N
	}
	aA = base.I32_wrap_i64(I)
	aB = aA + 4
	cn = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = aB
	aD = aB + cn<<3
O:
	j = aC
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aE&16777216 != 0 {
		goto Q
	}
	if aE&4194304 == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = aG + 4
	cs = *(*int32)(unsafe.Add(a, uint32(aG)))
	p = aH
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	if ct&1 != 0 {
		goto S
	}
T:
	aJ = p + 8
	if uint32(aJ) < uint32(aH+cs<<3) {
		p = aJ
		goto R
	}
m:
	aK = j + 8
	if uint32(aK) < uint32(aD) {
		j = aK
		goto P
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	m.StepsLeft = b - 1
	cy = Fn4537(m, l0+88, d, e+32)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	m.G0 = e + 48
	m.StepsLeft = b
	return c
r:
	m.StepsLeft = b - 1
	aQ = Fn4928(m, 40)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR == 0 {
		c = aQ
		goto e
	}
a:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 40
	q = u
	goto v
t:
	v = N
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w | 67108864
	c = q
	goto e
I:
	m.StepsLeft = b - 1
	Fn4466(m, 16, 8581016, 0)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cE
	if cD == 1 {
		goto U
	}
	aM = 64
V:
	m.StepsLeft = b - 1
	Fn4466(m, aM, 8391454, e+16)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cA == 1 {
		goto W
	}
	aL = 64
X:
	m.StepsLeft = b - 1
	Fn4466(m, aL, 8547074, e)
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
	h = g | 2048
	goto i
A:
	R = x
	goto B
C:
	T = x
	goto D
E:
	y = x
	goto F
j:
	r = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto Y
	}
	z = V
Z:
	A = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A+(a4|z)<<2)))
	if W == -1 {
		goto n
	}
	B = W + A
	X = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if X == l1 {
		D = B
		goto o
	}
	s = B
	t = X
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if base.B2i32(t == 0)|base.B2i32(a5 != z) != 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if Y != a6 {
		goto p
	}
	m.StepsLeft = b - 1
	a7 = Fn10583(m, t+16, l1+16, Y)
	a = m.M
	b = m.StepsLeft
	if a7 == 0 {
		D = s
		goto o
	}
p:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if Z == -1 {
		goto n
	}
	C = Z + A
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa != l1 {
		s = C
		t = aa
		goto aa
	}
	D = C
o:
	l = D
ab:
	if h&16 != 0 {
		goto ac
	}
	if l != 0 {
		goto ad
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = bD<<(uint(am)%32) + 32
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	an = 1
	ao = bE + an
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = ao << (uint(am) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bF == an {
		goto ae
	}
	m.StepsLeft = b - 1
	bI = Fn4979(m, aq, ap)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ar = bI
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ar
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bK != 1 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	as = Fn4985(m, bL, bM<<2)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = as
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(as+bO<<2-4))) = c
q:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bP + (bQ-32)&-16
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(H))) = cI
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = base.B2i32(bS == 0)
	goto c
Y:
	m.StepsLeft = b - 1
	a2 = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = a3
	goto Z
n:
	l = 0
	goto ab
ac:
	if l != 0 {
		goto ag
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ae + af
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = bg << 4
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bh == af {
		goto ah
	}
	m.StepsLeft = b - 1
	bk = Fn4979(m, ah, ag)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	F = bk
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	ai = F
aj:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = ai + bm<<4
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(aj))) = cH
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bo != 0 {
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bp != 1 {
		d = l1
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+76)))
	if br != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	bs = Fn4476(m)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bs
	goto c
ag:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn4647(m, a8+ab<<4)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if i == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ba != l0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ac&64 != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = bb - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto b
	}
	if ac&128 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	bd = Fn4559(m, r, l1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ai = bf
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	goto b
ah:
	m.StepsLeft = b - 1
	bi = Fn4985(m, ah, ag)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	F = bi
	goto ai
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn4647(m, bu+(ak-32)&-16)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if n == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bw != l0 {
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bx&64 != 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	al = by - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn10608(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	bz = Fn4559(m, r, l1)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(bB+int32(uint32(bC-32)>>2)&1073741820))) = c
	goto q
ae:
	m.StepsLeft = b - 1
	bG = Fn4985(m, aq, ap)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ar = bG
	goto af
G:
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bX&64 == 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	bZ = m.T0[bW].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	at = bZ
	goto H
al:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bY + 1
	goto am
J:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b2&64 != 0 {
		o = d
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b3 + 1
	o = d
	goto f
K:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = 16
	b4 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b6 == 1 {
		goto an
	}
	aw = 0
ao:
	m.StepsLeft = b - 1
	b9 = Fn4766(m, au+av, b4, d+av, b5, aw)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	o = b9
	goto f
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+76)))
	aw = base.B2i32(b8 == 1)
	goto ao
L:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd)+76)))
	ay = base.B2i32(ce == 1)
	goto M
N:
	aC = c + 24
	aD = c + 32
	goto O
Q:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aF = m.T0[cp].(func(*base.Module, int32) int32)(m, co)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4477(m, aF)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	goto m
S:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aI = m.T0[cv].(func(*base.Module, int32) int32)(m, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4477(m, aI)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	goto T
W:
	aL = 16
	goto X
U:
	aM = 16
	goto V
}
func Fn1209(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, c, g, aO, Z, aP, aa, ab, ac, aQ, ad, aR, N, ae, aS, aT int32
	var aU, af, aV, ag, aW, aX, aY, aZ, i, a0, a1, a2, a3, a4, ah, a5 int32
	var a6, a7, j, ai, a8, a9, ba, aj, bb, k, ak, bc, bd, be, al, bf int32
	var l, am, bg, bh, bi, an, bj, n, ao, bk, bl, bm, ap, bn, o, aq int32
	var bo, bp, bq, ar, br, p, as, bs, bt, bu, at, bv, q, bw, bx, by int32
	var bz, O, bA, r, s, au, bB, bC, bD, t, bE, u, av, bF, bG, bH int32
	var v, bI, aw, w, ax, bJ, bK, bL, x, bM, P, y, ay, bN, bO, bP int32
	var z, bQ, A, Q, bR, bS, az, bT, e, aA, bU, bV, bW, bX, aB, bY int32
	var bZ, R, B, aC, b0, b1, b2, C, b3, D, aD, b4, aE, b5, f, aF int32
	var b6, b7, b8, b9, aG, ca, cb, h, E, aH, cc, cd, ce, F, cf, G int32
	var aI, cg, ch, ci, H, cj, I, ck, cl, cm, cn, aJ, co int32
	var J, S, T, K, U, V, L, W, X, cp, cq int64
	var cr, cs, aK, d, aL, Y, aM float64
	aN = m.G0
	c = aN - 32
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn4501(m, l1, 8525146, 11)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aO != 6 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa != 0 {
		goto u
	}
	ab = 9192484
v:
	m.StepsLeft = b - 1
	ac = Fn1033(m, Z+16, aP, c+28, ab)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 0 < aR {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	aX = Fn978(m, ac+72)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	aZ = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if a0&64 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
B:
	m.StepsLeft = b - 1
	Fn973(m, ac)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn982(m, a3)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
C:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	a6 = Fn976(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	J = -1
	m.StepsLeft = b - 1
	j = Fn4501(m, l1, 8398554, 1)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		S = J
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if 6 < uint32(ai) {
		S = J
		goto l
	}
	if ai == 4 {
		goto F
	}
	m.StepsLeft = b - 1
	a9 = Fn4660(m, j, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aj = a9
G:
	S = base.I64_extend_i32_s(aj)
l:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bb))) = S
	m.StepsLeft = b - 1
	k = Fn4501(m, l1, 8508342, 1)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		T = J
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if 6 < uint32(ak) {
		T = J
		goto m
	}
	if ak == 4 {
		goto H
	}
	m.StepsLeft = b - 1
	bd = Fn4660(m, k, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	al = bd
I:
	T = base.I64_extend_i32_s(al)
m:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = T
	K = -1
	m.StepsLeft = b - 1
	l = Fn4501(m, l1, 8604543, 1)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		U = K
		goto n
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if 6 < uint32(am) {
		U = K
		goto n
	}
	if am == 4 {
		goto J
	}
	m.StepsLeft = b - 1
	bh = Fn4660(m, l, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = bh
K:
	U = base.I64_extend_i32_s(an)
n:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = U
	m.StepsLeft = b - 1
	n = Fn4501(m, l1, 8522058, 1)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		V = K
		goto o
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if 6 < uint32(ao) {
		V = K
		goto o
	}
	if ao == 4 {
		goto L
	}
	m.StepsLeft = b - 1
	bl = Fn4660(m, n, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ap = bl
M:
	V = base.I64_extend_i32_s(ap)
o:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = V
	L = -1
	m.StepsLeft = b - 1
	o = Fn4501(m, l1, 8517847, 1)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		W = L
		goto p
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if 6 < uint32(aq) {
		W = L
		goto p
	}
	if aq == 4 {
		goto N
	}
	m.StepsLeft = b - 1
	bp = Fn4660(m, o, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ar = bp
O:
	W = base.I64_extend_i32_s(ar)
p:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(br)+32)) = W
	m.StepsLeft = b - 1
	p = Fn4501(m, l1, 8461380, 1)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		X = L
		goto q
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if 6 < uint32(as) {
		X = L
		goto q
	}
	if as == 4 {
		goto P
	}
	m.StepsLeft = b - 1
	bt = Fn4660(m, p, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	at = bt
Q:
	X = base.I64_extend_i32_s(at)
q:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bv)+40)) = X
	m.StepsLeft = b - 1
	q = Fn4501(m, l1, 8532197, 1)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto R
	}
S:
	r = -1
	m.StepsLeft = b - 1
	s = Fn4501(m, l1, 8398354, 7)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		t = r
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if 6 < uint32(au) {
		t = r
		goto d
	}
	if au == 4 {
		goto T
	}
	m.StepsLeft = b - 1
	bC = Fn4660(m, s, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	t = bC
d:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bE)+56)) = t
	m.StepsLeft = b - 1
	u = Fn4501(m, l1, 8467563, 16)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		v = r
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if 6 < uint32(av) {
		v = r
		goto e
	}
	if av == 4 {
		goto U
	}
	m.StepsLeft = b - 1
	bG = Fn4660(m, u, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	v = bG
e:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bI)+60)) = v
	aw = -1
	m.StepsLeft = b - 1
	w = Fn4501(m, l1, 8530669, 17)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		x = aw
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if 6 < uint32(ax) {
		x = aw
		goto f
	}
	if ax == 4 {
		goto V
	}
	m.StepsLeft = b - 1
	bK = Fn4660(m, w, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	x = bK
f:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bM)+64)) = x
	P = 0
	m.StepsLeft = b - 1
	y = Fn4501(m, l1, 8409665, 6)
	a = m.M
	b = m.StepsLeft
	if y == P {
		z = P
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if 6 < uint32(ay) {
		z = P
		goto g
	}
	if ay == 4 {
		goto W
	}
	m.StepsLeft = b - 1
	bO = Fn4660(m, y, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	z = bO
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bQ)+68)) = z
	m.StepsLeft = b - 1
	A = Fn4501(m, l1, 8428922, 4)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if Q == 2 {
		goto X
	}
	if 6 < uint32(Q) {
		goto r
	}
	if Q == 6 {
		goto Y
	}
	m.StepsLeft = b - 1
	az = Fn4671(m, A)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = az
	aA = az
Z:
	m.StepsLeft = b - 1
	cp = Fn10578(m, aA+16)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bV)+72)) = cp
	if e == 0 {
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bW&64 != 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
b:
	R = 0
	m.StepsLeft = b - 1
	B = Fn4501(m, l1, 8545124, 12)
	a = m.M
	b = m.StepsLeft
	if B == R {
		C = R
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if 6 < uint32(aC) {
		C = R
		goto h
	}
	if aC == 4 {
		goto aa
	}
	m.StepsLeft = b - 1
	b1 = Fn4660(m, B, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	C = b1
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b3)+80)) = C
	m.StepsLeft = b - 1
	D = Fn4501(m, l1, 8411262, 14)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto s
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if 6 < uint32(aD) {
		goto s
	}
	if aD == 6 {
		goto ab
	}
	m.StepsLeft = b - 1
	aE = Fn4671(m, D)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f = aE
	aF = aE
ac:
	m.StepsLeft = b - 1
	cq = Fn10578(m, aF+16)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b7)+88)) = cq
	if f == 0 {
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b8&64 != 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = b9 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
c:
	h = 0
	m.StepsLeft = b - 1
	E = Fn4501(m, l1, 8533906, 21)
	a = m.M
	b = m.StepsLeft
	if E == h {
		F = h
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if 6 < uint32(aH) {
		F = h
		goto i
	}
	if aH == 4 {
		goto ad
	}
	m.StepsLeft = b - 1
	cd = Fn4660(m, E, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	F = cd
i:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cf)+96)) = F
	m.StepsLeft = b - 1
	G = Fn4501(m, l1, 8533928, 21)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		H = h
		goto j
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if 6 < uint32(aI) {
		H = h
		goto j
	}
	if aI == 4 {
		goto ae
	}
	m.StepsLeft = b - 1
	ch = Fn4660(m, G, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	H = ch
j:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cj)+100)) = H
	m.StepsLeft = b - 1
	I = Fn4501(m, l1, 8510286, 13)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	if I != 0 {
		goto af
	}
ag:
	co = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(co)
	goto C
u:
	ab = aa
	goto v
a:
	m.StepsLeft = b
	return
w:
	N = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(N)+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if ae != 0 {
		goto ah
	}
	af = 32
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(af)
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8458783, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto B
ah:
	af = ae
	goto ai
x:
	m.StepsLeft = b - 1
	Fn977(m, ag)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto y
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
	goto A
D:
	m.StepsLeft = b - 1
	Fn977(m, ah)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto E
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = a8
	goto G
H:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	al = bc
	goto I
J:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	an = bg
	goto K
L:
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = bk
	goto M
N:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = bo
	goto O
P:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	at = bs
	goto Q
R:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bw == 5 {
		goto aj
	}
	m.StepsLeft = b - 1
	cs = Fn4670(m, q)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aK = cs
ak:
	d = base.F64_mul(aK, float64(1e+06))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(d)&9223372036854775807) {
		goto al
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto am
	}
	O = base.I32_trunc_sat_f64_s(d)
t:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bA)+48)) = base.I64_extend_i32_s(O)
	goto S
aj:
	cr = *(*float64)(unsafe.Add(a, uint32(q)))
	aK = cr
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	O = 0
	goto t
am:
	m.StepsLeft = b - 1
	Fn4656(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aL = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), aL)), d)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto an
	}
	aM = Y
ao:
	O = base.I32_trunc_sat_f64_u(aM)
	goto t
an:
	aM = base.F64_add(base.F64_ceil(Y), aL)
	goto ao
T:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	t = bB
	goto d
U:
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	v = bF
	goto e
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	x = bJ
	goto f
W:
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bN
	goto g
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bZ)+72)) = -1
	goto b
X:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(bR)+72)) = -9999999
	goto b
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	e = 0
	aA = bS
	goto Z
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = b0
	goto h
s:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(cb)+88)) = -1
	goto c
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	f = 0
	aF = b4
	goto ac
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	F = cc
	goto i
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	H = cg
	goto j
af:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ck == 4 {
		goto ap
	}
	m.StepsLeft = b - 1
	cm = Fn4660(m, I, 0)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aJ = cm
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	goto ag
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	aJ = cl
	goto aq
}
func Fn1418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aY, i, c, o, p, aZ, e, Z, a0, aa, a1, a2, ab, ac, ad int32
	var q, a3, v, E, a4, F, l, G, a5, a6, a7, a8, a9, w, ba, bb int32
	var bc, bd, ae, be, bf, bg, H, bh, bi, r, bj, x, y, bk, I, f int32
	var bl, bm, af, bn, bo, bp, bq, br, ag, bs, bt, bu, J, K, L, ah int32
	var ai, aj, N, ak, O, bv, bw, bx, al, by, bz, am, bA, s, h, bB int32
	var bC, an, j, ao, ap, bD, P, aq, t, ar, bE, bF, as, at, au, bG int32
	var av, aw, ax, Q, bH, ay, bI, az, R, bJ, aA, aB, aC, aD, u, bK int32
	var bL, S, z, aE, aF, aG, k, aH, aI, bM, T, U, V, aJ, aK, aL int32
	var W, aM, X, aN, Y, bN, aO, g, A, B, bO, C, aP, aQ, bP, bQ int32
	var aR, aS, bR, aT, bS, bT, n, bU, d int32
	var aU, aV, bV, aW, aX, bW, bX, bY int64
	_ = bj
	D = 0
	aY = m.G0
	i = aY - 160
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = D
	base.MemoryFill(m, i+8, D, int32(144))
	c = l2
	o = l6
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) <= uint32(l1) {
		goto x
	}
	p = c
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) <= uint32(l1) {
		goto z
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p-1))))
	if aZ == 47 {
		e = p
		goto h
	}
	p = p - 1
	goto y
a:
	m.G0 = i + 160
	m.StepsLeft = b
	return d
i:
	d = l1
	goto a
e:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(H)
	if base.B2i32(l1 == H)|base.B2i32(l5 == H) != 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	if bh == 0 {
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	if aU == 0 {
		goto A
	}
	aX = aU
B:
	x = l0
	y = -2128831035
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < uint32(l0+c) {
		goto D
	}
	I = y&1023<<2 + 12624336
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	if f == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	if bl == 0 {
		goto m
	}
	bW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if aX <= bW {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	af = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bn == bo {
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	ag = bq - (af + br) - 34
F:
	*(*int32)(unsafe.Add(a, _consts[6])) = ag
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
G:
	ad = 1
	m.StepsLeft = b - 1
	q = Fn1418(m, l0, l1, e-ad, l3, l4, l5, ad, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if base.B2i32(uint32(q) <= uint32(l1))|base.B2i32(q == -1) == 0 {
		goto H
	}
	if l1|q != 0 {
		d = q
		goto a
	}
	bf = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bf)
	bg = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bg)
	d = 2
	goto a
x:
	if l7 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto i
I:
	if c == e {
		goto n
	}
	Z = e + 1
	if c == Z {
		goto J
	}
	aa = Z
K:
	if e+2 != c {
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if a1 != 46 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aa))))
	if a2 != 46 {
		goto e
	}
	if l7 != 0 {
		goto L
	}
M:
	ab = l1 + 1
	if uint32(ab) < uint32(e) {
		goto G
	}
	if l1 != 0 {
		goto N
	}
	ac = c
O:
	d = ac
	goto a
h:
	goto I
z:
	e = l1
	goto h
n:
	c = e - base.B2i32(e != 0)
	o = 1
	goto w
J:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if a0 == 46 {
		goto n
	}
	aa = c
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto M
N:
	ac = l1
	goto O
b:
	m.StepsLeft = b
	return 0
H:
	v = q - 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(l1) {
		F = ab
		l = l1
		goto Q
	}
	E = v - 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+v))))
	if a4 != 47 {
		v = E
		goto P
	}
	F = E + 2
	l = E + 1
Q:
	if l1 != 0 {
		d = l
		goto a
	}
	if l == 0 {
		goto R
	}
	w = l0 + F
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba != 46 {
		d = l
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if bb != 46 {
		d = l
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if bc != 47 {
		d = l
		goto a
	}
	bd = 11822
	*(*uint16)(unsafe.Add(a, uint32(w+3))) = uint16(bd)
	ae = F + 5
	be = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+ae))) = uint8(be)
	d = ae
	goto a
R:
	G = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a5 != 46 {
		d = G
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a6 != 46 {
		d = G
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if a7 != 47 {
		d = G
		goto a
	}
	a8 = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(a8)
	a9 = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(a9)
	d = 5
	goto a
f:
	h = c + 1
	if 32769 <= uint32(h) {
		goto S
	}
	an = i - (c+16)&-16
	m.G0 = an
	j = an
T:
	ao = 0
	ap = base.B2i32(h == ao)
	if ap == ao {
		goto U
	}
V:
	if s == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+32))
	P = bD & 61440
	if P == 40960 {
		goto W
	}
	aA = base.B2i32(P == 16384)
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = aA
	if l7 != 0 {
		goto X
	}
Y:
	if o&base.B2i32(P != 16384) == 0 {
		goto o
	}
	aB = -1
	if 32769 <= uint32(h) {
		n = aB
		goto c
	}
	d = aB
	goto a
p:
	am = 1
	m.StepsLeft = b - 1
	bA = Fn10672(m, l0, i+8, am)
	a = m.M
	b = m.StepsLeft
	if 0 <= bA {
		s = am
		goto f
	}
	if l5 == 2 {
		d = -1
		goto a
	}
	s = 0
	goto f
j:
	if l5 == 0 {
		s = D
		goto f
	}
	goto p
A:
	bi = m.G0
	r = bi - 16
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	aV = 1000000000
	m.StepsLeft = b - 1
	bj = Fn10427(m, 0, aV, r+8)
	a = m.M
	b = m.StepsLeft
	bV = *(*int64)(unsafe.Add(a, uint32(r)+8))
	aW = base.I64_div_u_s(bV, aV)
	m.G0 = r + 16
	*(*int64)(unsafe.Add(a, uint32(l4))) = aW
	aX = aW
	goto B
D:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	x = x + 1
	y = bk ^ y*16777619
	goto C
Z:
	if f == 0 {
		goto p
	}
	if o&1 != 0 {
		goto aa
	}
ab:
	if l7 != 0 {
		goto ac
	}
ad:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	al = bx + 1
	if al != 0 {
		goto ae
	}
af:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	d = bz
	goto a
l:
	goto Z
m:
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if y != bs {
		goto q
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if c != bt {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = 0
	if c == J {
		O = J
		goto r
	}
	K = l0
	L = bu
	ah = c
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ai == aj {
		goto ah
	}
	O = ai - aj
r:
	if O == 0 {
		goto l
	}
q:
	I = f + 12
	goto k
E:
	bp = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = bp - af - 33
	goto F
ah:
	N = 1
	ak = ah - N
	if ak != 0 {
		K = K + N
		L = L + N
		ah = ak
		goto ag
	}
	O = J
	goto r
aa:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bv&1 == 0 {
		d = -1
		goto a
	}
	goto ab
ac:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bw & 1
	goto ad
ae:
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	base.MemoryCopy(m, l0, by, al)
	goto af
S:
	m.StepsLeft = b - 1
	bB = Fn4978(m, h)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	j = bB
	goto T
U:
	base.MemoryCopy(m, j, l0, h)
	goto V
c:
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	d = n
	goto a
g:
	aH = 0
	if base.B2i32(l1 == aH)|base.B2i32(s == aH) != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	if aI == 0 {
		goto d
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l4)))
	bM = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if c != k {
		goto s
	}
	T = 0
	if c == T {
		X = T
		goto t
	}
	U = j
	V = l0
	aJ = c
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aK == aL {
		goto aj
	}
	X = aK - aL
t:
	if X != 0 {
		goto s
	}
	aN = 0
	Y = c + 33
ak:
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = Y + bN
	if aI < aO {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn10607(m, Y)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	A = j
	B = -2128831035
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(A) < uint32(j+c) {
		goto am
	}
	C = g + 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if ap == 0 {
		goto an
	}
ao:
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(c)
	if aN == 0 {
		goto ap
	}
	aP = C + h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aP
	aQ = k + 1
	if aQ != 0 {
		goto aq
	}
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	aR = bP
	aS = bQ & -2
as:
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(k)
	*(*int32)(unsafe.Add(a, _consts[6])) = aO
	bR = aS | base.B2i32(0 < bM)
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(bR)
	bY = int64(*(*int32)(unsafe.Add(a, _consts[5])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bX + bY
	aT = aR & 1023 << 2
	bS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[7]))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bS
d:
	if 32769 <= uint32(h) {
		goto at
	}
u:
	d = k
	goto a
o:
	if uint32(l1+1) < uint32(e) {
		goto au
	}
	z = l1
av:
	if uint32(c+z) < uint32(e+4095) {
		goto aw
	}
ax:
	aE = -1
	if 32769 <= uint32(h) {
		n = aE
		goto c
	}
	d = aE
	goto a
W:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq + 1
	if aq <= 31 {
		goto ay
	}
az:
	ar = -1
	if uint32(h) < 32769 {
		d = ar
		goto a
	}
	n = ar
	goto c
aA:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+t))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bF == 47 {
		goto aB
	}
	av = e + t
	if 4095 <= uint32(av) {
		goto aC
	}
	ax = t + 1
	if ax != 0 {
		goto aD
	}
aE:
	Q = e - 1
	if Q != 0 {
		goto aF
	}
aG:
	bH = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+Q))) = uint8(bH)
	m.StepsLeft = b - 1
	ay = Fn1418(m, l0, l1, av, l3, l4, l5, o&1, i+156)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if ay != -1 {
		R = ay
		goto v
	}
	az = -1
	if 32769 <= uint32(h) {
		n = az
		goto c
	}
	d = az
	goto a
ay:
	m.StepsLeft = b - 1
	t = Fn10448(m, j, l0, 4096)
	a = m.M
	b = m.StepsLeft
	if t != -1 {
		goto aA
	}
	goto az
v:
	if l7 == 0 {
		k = R
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bJ
	k = R
	goto g
aB:
	as = -1
	at = 1
	m.StepsLeft = b - 1
	au = Fn1418(m, l0, at, t, l3, l4, l5, o&at, i+156)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if au != -1 {
		R = au
		goto v
	}
	if 32769 <= uint32(h) {
		n = as
		goto c
	}
	d = as
	goto a
aC:
	aw = -1
	if 32769 <= uint32(h) {
		n = aw
		goto c
	}
	d = aw
	goto a
aD:
	base.MemoryCopy(m, l0+e, l0, ax)
	goto aE
aF:
	base.MemoryCopy(m, l0, j, Q)
	goto aG
X:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aA
	goto Y
aw:
	aF = c - e
	aG = aF + 1
	if aG != 0 {
		goto aH
	}
aI:
	k = aF + z
	goto g
au:
	aC = 1
	if s != 0 {
		goto aJ
	}
	aD = l5
aK:
	m.StepsLeft = b - 1
	u = Fn1418(m, l0, l1, e-aC, l3, l4, aD, 1, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if base.B2i32(uint32(u) <= uint32(l1))|base.B2i32(u == -1) == 0 {
		goto aL
	}
	S = u
aM:
	if S == -1 {
		goto ax
	}
	z = S
	goto av
aJ:
	aD = aC
	goto aK
aL:
	bL = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+u))) = uint8(bL)
	S = u + 1
	goto aM
aH:
	base.MemoryCopy(m, l0+z, e+j, aG)
	goto aI
s:
	aN = 1
	Y = c + k + 34
	goto ak
aj:
	W = 1
	aM = aJ - W
	if aM != 0 {
		U = U + W
		V = V + W
		aJ = aM
		goto ai
	}
	X = T
	goto t
am:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	A = A + 1
	B = bO ^ B*16777619
	goto al
an:
	base.MemoryCopy(m, C, j, h)
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	aR = B
	aS = 0
	goto as
aq:
	base.MemoryCopy(m, aP, l0, aQ)
	goto ar
at:
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto u
	goto u
}
func Fn1577(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bt, j, N, av, bu, V, bv, bw, aw, ax, bx, o, W, ay, X int32
	var by, bz, az, bA, bB, Y, bC, bD, aA, aB, bE, Z, O, P, bF, aC int32
	var aD, aE, bG, c, h, p, i, bH, bI, aa, ab, bJ, q, bK, aF, aG int32
	var aH, ac, ad, bL, aI, k, u, B, aJ, ae, aK, aL, C, D, bM, af int32
	var E, bN, aM, bO, aN, F, bP, aO, aP, aQ, aR, aS, v, aT, d, e int32
	var w, ag, g, f, ah, ai, aj, bQ, bR, G, bS, bT, x, bU, bV, y int32
	var bW, bX, aU, aV, bY, bZ, aW, aX, b0, b1, z, r, aY, aZ, ak, a0 int32
	var b2, al, a1, a2, am, Q, an, ao, a3, a4, ap, a5, a6, a7, a8, a9 int32
	var ba, b3, bb, aq, n, ar, bc, bd, be, bf, bg, bh, bi, as, bj, bk int32
	var bl, at, s, bm, b4, b5, b6, A, b7, b8, t, b9, bn, ca, cb, au int32
	var bo, bp, bq, H, I, J, K, L, br, bs, R, S, T, U, cc int32
	l = 0
	bt = m.G0
	j = bt - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 75
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(N-5) <= 4294967291 {
		goto n
	}
	V = l0 + 48
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bv == 6 {
		goto o
	}
	aw = 1
	m.StepsLeft = b - 1
	ax = Fn689(m, V, aw)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if ax == 0 {
		br = V
		bs = aw
		goto h
	}
	o = ax
p:
	W = 1
	ay = 8761975
	if N == W {
		c = W
		h = ay
		p = l
		goto c
	}
	X = l0 - -64
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if by == 4 {
		goto q
	}
	az = 2
	m.StepsLeft = b - 1
	bA = Fn696(m, X, j+12, az)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto i
	}
	R = 9
	S = X
	T = az
	U = l
f:
	m.StepsLeft = b - 1
	Fn672(m, R, T, 0, U, S)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	m.StepsLeft = b
	return
n:
	av = 1
	m.StepsLeft = b - 1
	Fn671(m, av, 4)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu == 0 {
		R = av
		S = l
		T = l
		U = l
		goto f
	}
a:
	m.StepsLeft = b
	return
h:
	R = 9
	S = br
	T = bs
	U = 4
	goto f
o:
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	o = bw
	goto p
c:
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if i == 0 {
		goto r
	}
	if c == 0 {
		goto s
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.B2i32(p == aa)|base.B2i32(ab != aa) == aa {
		goto t
	}
	if base.B2i32(c != 1)|p == 0 {
		goto u
	}
	if 0 < ab {
		goto v
	}
	aN = c + 1
	m.StepsLeft = b - 1
	F = Fn4992(m, i, aN, 24)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	aO = i * aN
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aO
	aP = F
	aQ = i
	aR = aO
w:
	aS = 1
	v = o + 16
	aT = 0
	d = aT
	e = aP
	w = aT
	ag = aQ
	g = l
	f = l
	ah = aR + aS
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d < ai {
		goto y
	}
	if d != f {
		goto z
	}
	s = g
A:
	bm = e + 16
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+s))) = uint8(b4)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if b5&64 != 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b6 != 1 {
		goto j
	}
	m.StepsLeft = b - 1
	A = Fn4995(m, e, 1, s, 24)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b8 & -513
	au = A
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	goto b
i:
	if uint32(N) < 3 {
		c = W
		h = ay
		p = l
		goto c
	}
	Y = l0 + 80
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bC == 6 {
		goto B
	}
	aA = 3
	m.StepsLeft = b - 1
	aB = Fn689(m, Y, aA)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aB == 0 {
		br = Y
		bs = aA
		goto h
	}
	Z = aB
C:
	O = Z + 16
	P = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if N != 4 {
		c = P
		h = O
		p = l
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch bF - 2 {
	case 0:
		goto D
	case 1:
		c = P
		h = O
		p = 1
		goto c
	default:
	}
	aC = 4
	aD = l0 + 96
	m.StepsLeft = b - 1
	aE = Fn693(m, aD, aC)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aE != 2 {
		goto E
	}
	R = 9
	S = aD
	T = aC
	U = 2
	goto f
q:
	bz = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bz
	goto i
B:
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bD
	goto C
E:
	c = P
	h = O
	p = base.B2i32(aE != 0)
	goto c
D:
	c = P
	h = O
	p = 0
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH
	goto b
s:
	m.StepsLeft = b - 1
	Fn684(m, 3)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn679(m, 4, 8679824, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	q = Fn4992(m, i, 1, 24)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	aF = 16
	aG = o + aF
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ac = q + aF
	if i != 0 {
		goto F
	}
G:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ac))) = uint8(ad)
	bL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = ad
	u = aH
	B = ad
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k < bL {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
F:
	base.MemoryCopy(m, ac, aG, i)
	goto G
I:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+aG))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aJ == ae {
		goto J
	}
	aL = k - B
	if aJ == 32 {
		goto K
	}
	if base.B2i32(u == B)|base.B2i32(aL < aI) != 0 {
		C = u
		D = B
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(ac+u))) = uint8(ae)
	C = u
	D = u + 1
e:
	k = k + 1
	u = C
	B = D
	goto H
J:
	aK = k + 1
	C = aK
	D = aK
	goto e
K:
	if aL < aI {
		C = k
		D = B
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(k+q+16))) = uint8(ae)
	C = k
	D = k + 1
	goto e
v:
	bM = base.I32_div_u_s(i, ab)
	af = bM + 1
	m.StepsLeft = b - 1
	E = Fn4992(m, af, c, i&-8+24)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	aM = c * af
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i + aM
	bO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aP = E
	aQ = af
	aR = bO + aM
	goto w
d:
	d = H + 1
	e = z
	w = I
	ag = J
	g = K
	f = L
	ah = aZ
	goto x
l:
	H = d
	I = d
	J = bo
	K = bp
	L = bq
	goto d
y:
	if ag == 0 {
		goto L
	}
	z = e
	r = ag
	aY = ai
	aZ = ah
M:
	ak = d + v
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a0 != b2 {
		goto g
	}
	al = d + c
	if uint32(aY) < uint32(al) {
		goto g
	}
	if c == 0 {
		goto N
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a1 == 0 {
		goto O
	}
	a2 = 1
	am = ak + a2
	Q = h
	an = c - a2
	ao = a1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(an == a3)|(base.B2i32(ao != a4)|base.B2i32(a4 == a3)) != 0 {
		a7 = Q
		a8 = ao
		goto Q
	}
	ap = 1
	a5 = Q + ap
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a6 != 0 {
		am = am + ap
		Q = a5
		an = an - ap
		ao = a6
		goto P
	}
	a7 = a5
	a8 = 0
Q:
	a9 = a7
	ba = a8
R:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bb = ba - b3
S:
	if bb != 0 {
		goto g
	}
	aq = d - f + c
	if aq != 0 {
		goto T
	}
U:
	H = d + (c - aS)
	I = al
	J = r - 1
	K = aq + g
	L = al
	goto d
L:
	aj = 1
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bR = base.I32_div_u_s(ai-d+aj, bQ)
	G = ah + (bR+aj)*c + aj
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bS&64 != 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if bT != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	x = Fn4995(m, e, 1, G, 24)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = G
	bV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bV & -513
	aW = x
V:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b1 = base.I32_div_u_s(aX-d, b0)
	z = aW
	r = b1 + 1
	aY = aX
	aZ = G
	goto M
m:
	m.StepsLeft = b - 1
	y = Fn4990(m, G&-8+24)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = bX + 1
	if aU != 0 {
		goto W
	}
X:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bY&64 == 0 {
		goto Y
	}
Z:
	aW = y
	goto V
W:
	aV = 16
	base.MemoryCopy(m, y+aV, e+aV, aU)
	goto X
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ - 1
	goto Z
g:
	n = d - f
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a0 == 32 {
		goto aa
	}
	bf = 0
	if base.B2i32(p&base.B2i32(ar <= n) == bf)|base.B2i32(f < w) == bf {
		goto ab
	}
	if base.B2i32(n < ar)|base.B2i32(w <= f) != 0 {
		H = d
		I = w
		J = r
		K = g
		L = f
		goto d
	}
	bi = z + 16
	as = w - f
	if as != 0 {
		goto ac
	}
ad:
	bj = g + as
	if c != 0 {
		goto ae
	}
af:
	bk = 1
	bl = w + bk
	H = d
	I = bl
	J = r - bk
	K = c + bj
	L = bl
	goto d
N:
	bb = 0
	goto S
O:
	a9 = h
	ba = 0
	goto R
T:
	base.MemoryCopy(m, z+g+16, f+v, aq)
	goto U
aa:
	if n < ar {
		bo = r
		bp = g
		bq = f
		goto l
	}
	bc = z + 16
	if n != 0 {
		goto ag
	}
ah:
	bd = g + n
	if c != 0 {
		goto ai
	}
aj:
	be = 1
	bo = r - be
	bp = c + bd
	bq = d + be
	goto l
ag:
	base.MemoryCopy(m, bc+g, f+v, n)
	goto ah
ai:
	base.MemoryCopy(m, bc+bd, h, c)
	goto aj
ab:
	bg = z + 16
	if n != 0 {
		goto ak
	}
al:
	bh = g + n
	if c != 0 {
		goto am
	}
an:
	H = d
	I = d
	J = r - 1
	K = c + bh
	L = d
	goto d
ak:
	base.MemoryCopy(m, bg+g, f+v, n)
	goto al
am:
	base.MemoryCopy(m, bg+bh, h, c)
	goto an
ac:
	base.MemoryCopy(m, g+bi, f+v, as)
	goto ad
ae:
	base.MemoryCopy(m, bj+bi, h, c)
	goto af
z:
	at = d - f
	if at != 0 {
		goto ao
	}
ap:
	s = at + g
	goto A
ao:
	base.MemoryCopy(m, e+g+16, f+v, at)
	goto ap
j:
	m.StepsLeft = b - 1
	t = Fn4990(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	bn = s + 1
	if bn != 0 {
		goto aq
	}
ar:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ca&64 != 0 {
		au = t
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cb - 1
	au = t
	goto k
aq:
	base.MemoryCopy(m, t+16, bm, bn)
	goto ar
}
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ae, F, bi, af, bj, ay, bk, bl, ag, T, ah, az, aA, aB, aC, aD int32
	var aE, P, p, Y, G, Q, aF, aG, ai, aH, bm, aj, aI, bn, ak, aJ int32
	var bo, bp, aK, aL, d, s, u, t, v, c, al, U, R, aM, aN, bq int32
	var aO, am, aP, br, H, an, bs, aQ, aR, Z, ao, bt, ap, aq, I, V int32
	var J, W, aS, K, bu, aa, aT, aU, bv, bw, bx, by, aV, aW, bz, bA int32
	var aX, bB, f, i, g, j, L, N, y, bC, bD, bE, bF, aY, aZ, ab int32
	var a0, bG, bH, a1, a2, a3, ar, a4, k, l, n, o, bI, as, e, h int32
	var O, w, z, bJ, at, a5, bK, bL, X, au, bM, a6, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, q, r, a7, a8, a9, ba, bb, bc, x, av, bd, bV int32
	var aw, be, A, B, C, D, E, S, bW, bX, bY, bZ, ax, bf, bg, bh int32
	var ac, ad int32
	ae = 0
	m.StepsLeft = a - 1
	F = Fn4988(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	if l2 != 0 {
		goto u
	}
	ag = ae
	T = ae
	ah = ae
v:
	az = l1 - 1
	aA = 0
	aB = l0
	aC = ag
	aD = ag
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 0
	P = aA
	p = aB
	Y = aC
	G = aE
	Q = aD
	aF = aE
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(P) {
		S = Q
		goto f
	}
	aG = P + F
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(aG))))
	switch ai - 60 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	if ai == 0 {
		ac = p
		ad = G
		goto h
	}
y:
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(ai)
A:
	ac = p + 1
	ad = G
h:
	P = P + 1
	p = ac
	G = ad
	goto k
c:
	m.StepsLeft = a
	return 0
u:
	m.StepsLeft = a - 1
	af = Fn4728(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	if af != 0 {
		goto B
	}
	ay = l2
C:
	m.StepsLeft = a - 1
	bk = Fn4969(m)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	ag = bk
	T = ay
	ah = af
	goto v
B:
	ay = af
	goto C
l:
	aA = v + 1
	aB = bf
	aC = bg
	aD = bh
	goto w
i:
	bf = ax
	bg = H
	bh = H
	goto l
f:
	if uint32(p) < uint32(l0+l1) {
		goto D
	}
E:
	m.StepsLeft = a - 1
	Fn4930(m, F)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	if S != 0 {
		goto F
	}
G:
	if ah != 0 {
		goto H
	}
m:
	m.StepsLeft = a
	return p - l0
n:
	d = 0
	s = aK
	u = 60
	t = G
	v = P + 1
	c = aL
	al = aF
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(v) {
		S = c
		goto f
	}
	U = v + F
	R = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	switch R - 33 {
	case 0:
		goto I
	case 1, 6:
		goto J
	case 2, 3, 4, 5:
		x = d
		goto d
	default:
	}
	switch R - 60 {
	case 0:
		goto K
	case 1:
		x = d
		goto d
	case 2:
		goto L
	case 3:
		goto M
	default:
	}
	if R != 0 {
		x = d
		goto d
	}
	A = d
	B = s
	C = u
	D = t
	E = c
e:
	d = A
	s = B
	u = C
	t = D
	v = v + 1
	c = E
	goto j
z:
	if G != 0 {
		goto N
	}
	bp = 62
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(bp)
	ac = p + 1
	ad = 0
	goto h
x:
	if l4 != 0 {
		goto O
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG+1))))
	if base.B2i32(aH != 32)&base.B2i32(uint32((aH-14)&255) < 251) == 0 {
		bm = 60
		*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(bm)
		goto A
	}
O:
	if T == 0 {
		goto P
	}
	aj = Y - Q
	if 1023 <= aj {
		goto Q
	}
	ak = Y
	aJ = Q
R:
	bo = 60
	*(*uint8)(unsafe.Add(b, uint32(ak))) = uint8(bo)
	aK = ak + 1
	aL = aJ
	goto n
P:
	aK = Y
	aL = Q
	goto n
Q:
	m.StepsLeft = a - 1
	aI = Fn4979(m, Q, aj+1024)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	ak = aI + aj
	aJ = aI
	goto R
N:
	ac = p
	ad = G - 1
	goto h
d:
	if T == 0 {
		A = x
		B = s
		C = u
		D = t
		E = c
		goto e
	}
	av = s - c
	if 1023 <= av {
		goto S
	}
	aw = s
	be = c
T:
	*(*uint8)(unsafe.Add(b, uint32(aw))) = uint8(R)
	A = x
	B = aw + 1
	C = u
	D = t
	E = be
	goto e
J:
	if d == 0 {
		goto U
	}
	if R != d {
		goto V
	}
	bc = 0
W:
	x = bc
	goto d
o:
	P = ba
	Y = c
	G = bb
	Q = c
	aF = al
	goto k
p:
	ba = a9 + 2
	bb = a8
	goto o
I:
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(U-1))))
	if bI != 60 {
		x = d
		goto d
	}
	as = v + 3
	e = d
	h = t
	O = v
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == az {
		S = c
		goto f
	}
	w = O + (F - 5)
	z = int32(*(*uint8)(unsafe.Add(b, uint32(w+6))))
	if base.B2i32(z != 34)&base.B2i32(z != 39) == 0 {
		goto Y
	}
	if z == 45 {
		goto Z
	}
	if base.B2i32(z == 101)|base.B2i32(z == 69) != 0 {
		goto aa
	}
	if z != 62 {
		q = e
		r = h
		goto b
	}
	if h != 0 {
		goto ab
	}
	at = 0
	if e == at {
		a8 = at
		a9 = O
		goto p
	}
	q = e
	r = at
b:
	a7 = 1
	as = as + a7
	e = q
	h = r
	O = O + a7
	goto X
M:
	if v <= 0 {
		x = d
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(U-1))))
	if bB != 60 {
		x = d
		goto d
	}
	f = d
	i = 0
	g = u
	j = t
	L = v
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L == az {
		S = c
		goto f
	}
	N = L + F
	y = int32(*(*uint8)(unsafe.Add(b, uint32(N+1))))
	switch y - 34 {
	case 0, 5:
		goto ad
	case 1, 2, 3, 4:
		k = f
		l = i
		n = g
		o = j
		goto a
	case 6:
		goto ae
	case 7:
		goto af
	default:
	}
	if y == 62 {
		goto ag
	}
	if base.B2i32(y != 76)&base.B2i32(y != 108)|base.B2i32(uint32(L) < 4) != 0 {
		k = f
		l = i
		n = g
		o = j
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bC|32 != 109 {
		k = f
		l = i
		n = g
		o = j
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(N-1))))
	if bD|32 != 120 {
		k = f
		l = i
		n = g
		o = j
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(N-2))))
	if bE != 63 {
		k = f
		l = i
		n = g
		o = j
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(N-3))))
	if bF != 60 {
		k = f
		l = i
		n = g
		o = j
		goto a
	}
	d = f
	u = g
	t = j
	v = L + 2
	al = 1
	goto j
L:
	if t != 0 {
		goto ah
	}
	if d != 0 {
		goto ai
	}
	if al&255 == 0 {
		goto q
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(U-1))))
	if bq != 45 {
		goto q
	}
	aO = 0
	A = aO
	B = s
	C = 62
	D = aO
	E = c
	goto e
K:
	if d != 0 {
		A = d
		B = s
		C = u
		D = t
		E = c
		goto e
	}
	if l4 == 0 {
		goto aj
	}
ak:
	A = 0
	B = s
	C = u
	D = t + 1
	E = c
	goto e
aj:
	aM = 0
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(U)+1)))
	if base.B2i32(aN != 32)&base.B2i32(uint32((aN-14)&255) < 251) == aM {
		x = aM
		goto d
	}
	goto ak
ah:
	A = d
	B = s
	C = u
	D = t - 1
	E = c
	goto e
ai:
	A = d
	B = s
	C = u
	D = 0
	E = c
	goto e
q:
	if T == 0 {
		goto al
	}
	am = s - c
	if am < 1023 {
		goto am
	}
	m.StepsLeft = a - 1
	aP = Fn4979(m, c, am+1024)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	H = aP
	an = aP + am
an:
	bs = 62
	*(*uint16)(unsafe.Add(b, uint32(an))) = uint16(bs)
	aQ = an + 1
	if aQ == H {
		ax = p
		goto i
	}
	aR = 1
	Z = aQ - H
	m.StepsLeft = a - 1
	ao = Fn4978(m, Z+aR)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	ap = H - aR
	aq = 0
	I = ao
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 0
	J = ap
	W = aq
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V&1 == 0 {
		goto ao
	}
	bv = 62
	*(*uint16)(unsafe.Add(b, uint32(I))) = uint16(bv)
	m.StepsLeft = a - 1
	bw = Fn10604(m, T, ao)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4930(m, ao)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	if bw == 0 {
		ax = p
		goto i
	}
	if Z != 0 {
		goto ap
	}
aq:
	ax = p + Z
	goto i
al:
	bf = p
	bg = s
	bh = c
	goto l
am:
	H = c
	an = s
	goto an
ar:
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(aa)
	aX = 1
	ap = K
	aq = aX
	I = I + aX
	goto r
as:
	switch aa - 60 {
	case 0:
		goto at
	case 1:
		goto s
	case 2:
		V = 1
		J = K
		goto g
	default:
	}
	if aa != 47 {
		goto s
	}
	aV = 0
	aW = 1
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bz == 60 {
		V = aV
		J = K
		W = aW
		goto g
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(J+2))))
	if bA == 62 {
		V = aV
		J = K
		W = aW
		goto g
	}
s:
	goto ar
ao:
	aS = 1
	K = J + aS
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(bu)+uint32(_consts[9]))))
	aT = aa - 9
	if base.B2i32(23 < uint32(aT))|base.B2i32(aS<<(uint(aT)%32)&8388639 == 0) != 0 {
		goto as
	}
	aU = base.B2i32(W == 1)
	V = aU
	J = K
	W = aU
	goto g
ap:
	base.MemoryCopy(m, p, H, Z)
	goto aq
at:
	by = 60
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(by)
	ap = K
	aq = W
	I = I + 1
	goto r
a:
	f = k
	i = l
	g = n
	j = o
	L = L + 1
	goto ac
ad:
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bH == 92 {
		k = f
		l = i
		n = g
		o = j
		goto a
	}
	a1 = 92
	a2 = g & 255
	if a2 == a1 {
		goto au
	}
	a3 = y
av:
	if y != a2 {
		goto aw
	}
	ar = 0
ax:
	if f == 0 {
		goto ay
	}
	if y != f {
		goto az
	}
	a4 = 0
aA:
	k = a4
	l = i
	n = ar
	o = j
	goto a
ag:
	if j != 0 {
		goto aB
	}
	ab = 0
	if f|i != 0 {
		k = f
		l = i
		n = g
		o = ab
		goto a
	}
	a0 = 0
	if g&255 == 34 {
		goto aC
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bG != 63 {
		k = 0
		l = a0
		n = g
		o = ab
		goto a
	}
	a8 = ab
	a9 = L
	goto p
af:
	aZ = g & 255
	if base.B2i32(aZ == 34)|base.B2i32(aZ == 39) != 0 {
		k = f
		l = i
		n = g
		o = j
		goto a
	}
	k = f
	l = i - 1
	n = 41
	o = j
	goto a
ae:
	aY = g & 255
	if base.B2i32(aY == 34)|base.B2i32(aY == 39) != 0 {
		k = f
		l = i
		n = g
		o = j
		goto a
	}
	k = f
	l = i + 1
	n = 40
	o = j
	goto a
aB:
	k = f
	l = i
	n = g
	o = j - 1
	goto a
aC:
	k = 0
	l = a0
	n = 34
	o = ab
	goto a
au:
	a3 = a1
	goto av
aw:
	ar = a3
	goto ax
ay:
	k = y
	l = i
	n = ar
	o = j
	goto a
az:
	a4 = f
	goto aA
aa:
	if uint32(O) < 6 {
		q = e
		r = h
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(w+5))))
	if bP|32 != 112 {
		q = e
		r = h
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(w+4))))
	if bQ|32 != 121 {
		q = e
		r = h
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(w+3))))
	if bR|32 != 116 {
		q = e
		r = h
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(w+2))))
	if bS|32 != 99 {
		q = e
		r = h
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(w+1))))
	if bT|32 != 111 {
		q = e
		r = h
		goto b
	}
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bU|32 != 100 {
		q = e
		r = h
		goto b
	}
	d = e
	u = 33
	t = h
	v = O + 2
	goto j
Z:
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(w+5))))
	if bK != 45 {
		q = e
		r = h
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(w+4))))
	if bL != 33 {
		q = e
		r = h
		goto b
	}
	X = as
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = X - 1
	if uint32(l1) <= uint32(au) {
		S = c
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(au+F))))
	if base.B2i32(bM != 62)|e|base.B2i32(uint32(au) < 2) != 0 {
		goto t
	}
	a6 = X + F
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(a6-2))))
	if bN != 45 {
		goto t
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(a6-3))))
	if bO == 45 {
		ba = X
		bb = h
		goto o
	}
t:
	X = X + 1
	goto aD
aE:
	if e != z {
		goto aF
	}
	a5 = 0
aG:
	q = a5
	r = h
	goto b
Y:
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(w+5))))
	if bJ == 92 {
		q = e
		r = h
		goto b
	}
	if e != 0 {
		goto aE
	}
	q = z
	r = h
	goto b
ab:
	q = e
	r = h - 1
	goto b
aF:
	a5 = e
	goto aG
U:
	x = R
	goto d
V:
	bc = d
	goto W
S:
	m.StepsLeft = a - 1
	bd = Fn4979(m, c, av+1024)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	aw = bd + av
	be = bd
	goto T
D:
	bW = 0
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(bW)
	goto E
F:
	m.StepsLeft = a - 1
	Fn4930(m, S)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	goto G
H:
	m.StepsLeft = a - 1
	Fn4930(m, ah)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	goto m
	goto m
}
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aQ, c, aR, ad, aS, aT, O, ae, af, ag, P, ah, ai, y, r int32
	var z, A, B, aU, aV, aW, aj, s, f, C, ak, aX, aY, aZ, a0, Q int32
	var a1, R, a2, a3, d, a4, al, D, am, a5, j, an, a6, t, a7, ao int32
	var ap, a8, aq, S, a9, ba, bb, bc, ar, E, bd, k, be, as, at, bf int32
	var bg, bh, bi, bj, u, au, av, aw, bk, F, g, G, bl, ax, bm, bn int32
	var ay, n, l, T, bo, bp, az, aA, aB, bq, br, bs, bt, bu, U, bv int32
	var V, bw, bx, aC, v, H, by, W, h, aD, o, aE, bz, bA, X, bB int32
	var aF, p, aG, bC, bD, aH, bE, bF, q, I, bG, bH, bI, J, K, w int32
	var Y, Z, bJ, aI, bK, bL, bM, aJ, bN, aK, bO, x, bP, i, aL, aM int32
	var bQ, bR, bS, bT, bU, L, bV, bW, bX, aN, aa, ab, ac, bY, aO, bZ int32
	var b0, b1, b2, b3, b4, b5 int32
	var N, b6, aP, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl int64
	_, _, _, _, _ = aX, aY, aZ, bR, bT
	e = 0
	N = 0
	aQ = m.G0
	c = aQ - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = N
	if l2 == 1 {
		goto p
	}
	ae = 629
	if l3|l4 == 0 {
		goto q
	}
	af = 8532187
	ag = 628
	P = 0
	if base.B2i32(l3 == P)|l4 == P {
		y = af
		r = ae
		z = ag
		A = e
		B = P
		goto f
	}
	ah = 630
	ai = 0
	if l3|base.B2i32(l4 == ai) == ai {
		goto r
	}
	y = 8531849
	r = ah
	z = ag
	A = c + 184
	B = c + 136
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 136
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 284
	m.StepsLeft = b - 1
	aV = Fn709(m, aU, y, c+32)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto g
	}
	aj = r
	s = z
	f = B
	C = A
	ak = r
s:
	base.MemoryCopy(m, c+88, int32(12711528), int32(48))
	aX = 12711576
	b6 = *(*int64)(unsafe.Add(a, _consts[10]))
	aP = 0
	*(*int64)(unsafe.Add(a, _consts[10])) = aP
	aY = 12711584
	b7 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, _consts[11])) = aP
	aZ = 12711592
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = Q
	*(*uint8)(unsafe.Add(a, _consts[13])) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b7
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b6
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	R = Fn4981(m, a1, 4, Q)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	m.StepsLeft = b - 1
	d = Fn4981(m, a3, 4, 0)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	al = 0
	if base.B2i32(l3 == al)|base.B2i32(l2 != 1) == al {
		goto t
	}
	if uint32(l2) < 2 {
		goto i
	}
	if l4 == 0 {
		goto i
	}
	D = f
	am = C
u:
	base.MemoryCopy(m, int32(12711528), am, int32(48))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, _consts[12])) = a5
	b8 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, _consts[11])) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, _consts[10])) = b9
i:
	j = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+284))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(a6) <= uint32(j) {
		goto w
	}
	t = an + j<<4
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if a7 != 7 {
		goto x
	}
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+24))
	as = 24
	at = be*as + as
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bf&128 != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bi = Fn4978(m, at)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	u = bi
z:
	au = j << 2
	*(*int32)(unsafe.Add(a, uint32(d+au))) = u
	av = au + R
	*(*int32)(unsafe.Add(a, uint32(av))) = u
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bk&4 != 0 {
		goto A
	}
	n = aw
	l = u
	T = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(bo) <= uint32(T) {
		aA = l
		goto j
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if bp != 0 {
		goto C
	}
	az = l
D:
	n = n + 24
	l = az
	T = T + 1
	goto B
g:
	m.G0 = c + 288
	m.StepsLeft = b
	return
p:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 160
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 232
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 284
	if l3 != 0 {
		goto E
	}
	ad = 8686492
F:
	m.StepsLeft = b - 1
	aS = Fn709(m, aR, ad, c+16)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == -1 {
		goto g
	}
	if l3 != 0 {
		goto G
	}
	O = 617
H:
	aj = O
	s = O
	f = e
	C = e
	ak = 629
	goto s
E:
	ad = 8532187
	goto F
a:
	m.StepsLeft = b
	return
G:
	O = 628
	goto H
q:
	y = 8686492
	r = ae
	z = 617
	A = e
	B = 0
	goto f
r:
	y = af
	r = ah
	z = 617
	A = c + 232
	B = c + 160
	goto f
t:
	D = c + 160
	am = c + 232
	goto u
d:
	aN = 0
	aa = aN
	ab = aN
	ac = R
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(aa) < uint32(bY) {
		goto J
	}
	base.MemoryCopy(m, int32(12711528), c+88, int32(48))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, _consts[12])) = b3
	ck = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, _consts[11])) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, _consts[10])) = cl
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto g
w:
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	m.StepsLeft = b - 1
	bt = Fn4533(m, bs)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	U = base.B2i32(1 < uint32(l2))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	V = bv
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if bw == 0 {
		goto d
	}
	if U&base.B2i32(l4 != 0) != 0 {
		goto K
	}
L:
	aC = 1
	v = aC
	H = aC
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if uint32(H) < uint32(by) {
		goto N
	}
	if v == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	q = bF
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = q + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(q+32))))
	if bG == 0 {
		goto d
	}
	if l2 != 1 {
		goto O
	}
	m.StepsLeft = b - 1
	bH = m.T0[s].(func(*base.Module, int32, int32) int32)(m, q, I)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		q = I
		goto l
	}
P:
	V = q + 24
	goto k
x:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ao == 10 {
		goto Q
	}
	aq = t
	S = ao
R:
	switch S {
	case 0:
		ar = 8510066
		goto m
	default:
	case 2:
		goto S
	case 3:
		goto T
	case 8:
		goto U
	}
	m.StepsLeft = b - 1
	bc = Fn667(m, S)
	a = m.M
	b = m.StepsLeft
	E = bc
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	Fn678(m, j+1, 8497358, c)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = j
	goto d
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	aq = ap + 8
	S = a8
	goto R
m:
	E = ar
	goto h
T:
	ar = 8535465
	goto m
S:
	E = 8542427
	goto h
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	E = bb + 16
	goto h
y:
	m.StepsLeft = b - 1
	bg = Fn4928(m, at)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	u = bg
	goto z
j:
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if 2 <= uint32(aB) {
		goto V
	}
W:
	j = j + 1
	goto v
A:
	F = aw
	g = u
	G = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(bl) <= uint32(G) {
		aA = g
		goto j
	}
	ax = F + 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bm != 0 {
		goto Y
	}
	ay = g
Z:
	F = F + 16
	g = ay
	G = G + 1
	goto X
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	ca = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(g))) = ca
	ay = g + 24
	goto Z
C:
	cb = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cd
	az = l + 24
	goto D
V:
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	Fn68(m, bq, aB, 24, aj, 631)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto W
K:
	base.MemoryCopy(m, int32(12711528), C, int32(48))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, _consts[12])) = bx
	ce = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, _consts[11])) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, _consts[10])) = cf
	goto L
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	i = bP
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if aM == 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	bT = Fn4559(m, aL, aM)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
ac:
	L = i + 24
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i+32))))
	if bV == 0 {
		goto d
	}
	if l2 == 1 {
		goto ad
	}
	if U == 0 {
		i = L
		goto n
	}
ae:
	V = i + 24
	goto k
b:
	goto aa
c:
	v = x
	H = H + 1
	goto M
o:
	if aD == 0 {
		goto af
	}
	aI = 0
	switch l2 - 2 {
	case 0:
		goto b
	default:
		x = aI
		goto c
	case 4:
		goto ag
	}
e:
	if w != 0 {
		x = w
		goto c
	}
	Y = J
	Z = K
	goto o
N:
	W = d + H<<2
	h = *(*int32)(unsafe.Add(a, uint32(W)))
	aD = base.B2i32(l2 != 1)
	if aD == 0 {
		goto ah
	}
	if uint32(l2) < 2 {
		goto ai
	}
	p = h
	aG = v
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if bC == 0 {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aH = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, bD, p)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aH != 0 {
		goto al
	}
	Y = h
	Z = p
	goto o
ah:
	o = h
	aE = v
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if bz == 0 {
		J = o
		K = h
		w = aE
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	X = m.T0[s].(func(*base.Module, int32, int32) int32)(m, bA, o)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if X <= 0 {
		J = o
		K = h
		w = X
		goto e
	}
	aF = o + 24
	*(*int32)(unsafe.Add(a, uint32(W))) = aF
	o = aF
	aE = X
	goto am
ai:
	J = h
	K = h
	w = v
	goto e
ak:
	J = h
	K = p
	w = aG
	goto e
al:
	p = p + 24
	aG = aH
	goto aj
O:
	if U == 0 {
		q = I
		goto l
	}
	goto P
af:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if bJ == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 24
	goto b
ag:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if bK == 0 {
		x = aI
		goto c
	}
	if l3 != 0 {
		goto an
	}
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	aJ = m.T0[s].(func(*base.Module, int32, int32) int32)(m, bM, Z)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aK = 0
	if base.B2i32(l4 == 0)|base.B2i32(aJ == aK) == aK {
		goto ap
	}
	if aJ == 0 {
		goto b
	}
	x = -1
	goto c
an:
	base.MemoryCopy(m, int32(12711528), c+232, int32(48))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, _consts[12])) = bL
	cg = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, _consts[11])) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+160))
	*(*int64)(unsafe.Add(a, _consts[10])) = ch
	goto ao
ap:
	base.MemoryCopy(m, int32(12711528), C, int32(48))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, _consts[12])) = bO
	ci = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, _consts[11])) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, _consts[10])) = cj
	x = -1
	goto c
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	bR = Fn4562(m, aL, bQ)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = m.T0[s].(func(*base.Module, int32, int32) int32)(m, i, L)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		i = L
		goto n
	}
	goto ae
J:
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+284))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+ab)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	if b1&128 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn4930(m, aO)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
ar:
	aa = aa + 1
	ab = ab + 16
	ac = ac + 4
	goto I
aq:
	m.StepsLeft = b - 1
	Fn10608(m, aO)
	a = m.M
	b = m.StepsLeft
	goto ar
}
func Fn2087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var o, z, a8, a9, H, ab, ac, I, ad, ba, J, bb, K, ae, L, af int32
	var bc, bd, N, O, ag, P, ah, be, bf, ai, p, s, t, Q, aj, q int32
	var ak, al, am, an, ao, ap, bg, A, u, e, bh, v, bi, w, bj, x int32
	var y, bk, aq, bl, B, bm, bn, bo, bp, ar, bq, C, br, bs, bt, bu int32
	var as, bv, D, bw, bx, by, bz, at, bA, E, bB, bC, bD, bE, au, av int32
	var aw, r, ax, ay, az, aA, aB, bF, bG, bH, bI, bJ, aC, b, c, d int32
	var bK, aD, bL, aE, bM, aF, bN, aG, bO, aH, bP, aI, bQ, aJ, bR, aK int32
	var bS, aL, bT, aM, bU, aN, bV, aO, bW, aP, bX, aQ, bY, aR, bZ, aS int32
	var b0, aT, b1, aU, b2, aV, b3, R, F, S, f, aW, T, b4, j, i int32
	var b5, g, aX, b6, b7, aY, b8, b9, aZ, ca, cb, a0, cc, cd, a1, ce int32
	var cf, a2, cg, ch, a3, a4, ci, cj, a5, a6, U, k, l, G, ck, cl int32
	var V, cm, a7, cn, W, co, cp, X, cq, cr, Y, cs, ct, Z, cu, cv int32
	var aa, cw, cx, n int32
	o = 0
	if l1 == o {
		m.StepsLeft = h
		return 0
	}
	z = l0 ^ -1
	if 23 <= uint32(l2) {
		if l1&3 == 0 {
			p = l1
			s = l2
			t = z
		} else {
			a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			a9 = *(*int32)(unsafe.Add(a, uint32((a8^z)&255<<2)+uint32(_consts[14])))
			H = a9 ^ int32(uint32(z)>>8)
			ab = 1
			ac = l2 - ab
			I = 0
			ad = l1 + ab
			if base.B2i32(ac == I)|base.B2i32(ad&3 == I) == I {
				ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				J = 2
				bb = *(*int32)(unsafe.Add(a, uint32((ba^H)&255<<(uint(J)%32))+uint32(_consts[14])))
				K = bb ^ int32(uint32(H)>>8)
				ae = l2 - J
				L = 0
				af = l1 + J
				if base.B2i32(ae == L)|base.B2i32(af&3 == L) == L {
					bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					bd = *(*int32)(unsafe.Add(a, uint32((bc^K)&255<<2)+uint32(_consts[14])))
					N = bd ^ int32(uint32(K)>>8)
					O = 3
					ag = l2 - O
					P = 0
					ah = l1 + O
					if base.B2i32(ag == P)|base.B2i32(ah&O == P) == P {
						be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
						bf = *(*int32)(unsafe.Add(a, uint32((be^N)&255<<2)+uint32(_consts[14])))
						ai = 4
						p = l1 + ai
						s = l2 - ai
						t = bf ^ int32(uint32(N)>>8)
					} else {
						p = ah
						s = ag
						t = N
					}
				} else {
					p = af
					s = ae
					t = K
				}
			} else {
				p = ad
				s = ac
				t = H
			}
		}
		Q = base.I32_div_u_s(s, int32(20))
		aj = Q - 1
		if aj == 0 {
			r = p
			ax = t
			ay = 0
			az = o
			aA = o
			aB = o
		} else {
			q = p
			ak = t
			al = 0
			am = aj
			an = o
			ao = o
			ap = o
			for {
				h--
				if h < 0 {
					h = base.StepsOut(m, h)
				}
				bg = *(*int32)(unsafe.Add(a, uint32(q)))
				A = bg ^ ak
				u = 22
				e = 1020
				bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[15])))
				v = 14
				bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[16])))
				w = 6
				bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[17])))
				x = 255
				y = 2
				bk = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[18])))
				aq = bh ^ (bi ^ (bj ^ bk))
				bl = *(*int32)(unsafe.Add(a, uint32(q+16)))
				B = bl ^ an
				bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[15])))
				bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[16])))
				bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[17])))
				bp = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[18])))
				ar = bm ^ (bn ^ (bo ^ bp))
				bq = *(*int32)(unsafe.Add(a, uint32(q+12)))
				C = bq ^ ao
				br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[15])))
				bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[16])))
				bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[17])))
				bu = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[18])))
				as = br ^ (bs ^ (bt ^ bu))
				bv = *(*int32)(unsafe.Add(a, uint32(q+8)))
				D = bv ^ al
				bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[15])))
				bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[16])))
				by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[17])))
				bz = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[18])))
				at = bw ^ (bx ^ (by ^ bz))
				bA = *(*int32)(unsafe.Add(a, uint32(q+4)))
				E = bA ^ ap
				bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[15])))
				bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[16])))
				bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[17])))
				bE = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[18])))
				au = bB ^ (bC ^ (bD ^ bE))
				av = am - 1
				if av != 0 {
					q = q + 20
					ak = aq
					al = at
					am = av
					an = ar
					ao = as
					ap = au
					continue
				}
				break
				break
			}
			aw = 20
			r = p + Q*aw - aw
			ax = aq
			ay = at
			az = ar
			aA = as
			aB = au
		}
		bF = *(*int32)(unsafe.Add(a, uint32(r)+16))
		bG = *(*int32)(unsafe.Add(a, uint32(r)+12))
		bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
		bI = *(*int32)(unsafe.Add(a, uint32(r)+4))
		bJ = *(*int32)(unsafe.Add(a, uint32(r)))
		aC = bJ ^ ax
		b = 8
		c = 255
		d = 2
		bK = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[14])))
		aD = int32(uint32(aC)>>(uint(b)%32)) ^ bK
		bL = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[14])))
		aE = int32(uint32(aD)>>(uint(b)%32)) ^ bL
		bM = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[14])))
		aF = int32(uint32(aE)>>(uint(b)%32)) ^ bM
		bN = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[14])))
		aG = bI ^ (bN ^ aB) ^ int32(uint32(aF)>>(uint(b)%32))
		bO = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[14])))
		aH = int32(uint32(aG)>>(uint(b)%32)) ^ bO
		bP = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[14])))
		aI = int32(uint32(aH)>>(uint(b)%32)) ^ bP
		bQ = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[14])))
		aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bQ
		bR = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[14])))
		aK = bH ^ (bR ^ ay) ^ int32(uint32(aJ)>>(uint(b)%32))
		bS = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[14])))
		aL = int32(uint32(aK)>>(uint(b)%32)) ^ bS
		bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[14])))
		aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
		bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[14])))
		aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
		bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[14])))
		aO = bG ^ (bV ^ aA) ^ int32(uint32(aN)>>(uint(b)%32))
		bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[14])))
		aP = int32(uint32(aO)>>(uint(b)%32)) ^ bW
		bX = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[14])))
		aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bX
		bY = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[14])))
		aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bY
		bZ = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[14])))
		aS = bF ^ (bZ ^ az) ^ int32(uint32(aR)>>(uint(b)%32))
		b0 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[14])))
		aT = int32(uint32(aS)>>(uint(b)%32)) ^ b0
		b1 = *(*int32)(unsafe.Add(a, uint32(aT&c<<(uint(d)%32))+uint32(_consts[14])))
		aU = int32(uint32(aT)>>(uint(b)%32)) ^ b1
		b2 = *(*int32)(unsafe.Add(a, uint32(aU&c<<(uint(d)%32))+uint32(_consts[14])))
		aV = int32(uint32(aU)>>(uint(b)%32)) ^ b2
		b3 = *(*int32)(unsafe.Add(a, uint32(aV&c<<(uint(d)%32))+uint32(_consts[14])))
		R = r + 20
		F = s + Q*-20
		S = int32(uint32(aV)>>(uint(b)%32)) ^ b3
	} else {
		R = l1
		F = l2
		S = z
	}
	if 8 <= uint32(F) {
		f = R
		aW = F
		T = S
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			j = 255
			i = 2
			b5 = *(*int32)(unsafe.Add(a, uint32((b4^T)&j<<(uint(i)%32))+uint32(_consts[14])))
			g = 8
			aX = b5 ^ int32(uint32(T)>>(uint(g)%32))
			b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
			b7 = *(*int32)(unsafe.Add(a, uint32((b6^aX)&j<<(uint(i)%32))+uint32(_consts[14])))
			aY = int32(uint32(aX)>>(uint(g)%32)) ^ b7
			b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
			b9 = *(*int32)(unsafe.Add(a, uint32((b8^aY)&j<<(uint(i)%32))+uint32(_consts[14])))
			aZ = int32(uint32(aY)>>(uint(g)%32)) ^ b9
			ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
			cb = *(*int32)(unsafe.Add(a, uint32((ca^aZ)&j<<(uint(i)%32))+uint32(_consts[14])))
			a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ cb
			cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
			cd = *(*int32)(unsafe.Add(a, uint32((cc^a0)&j<<(uint(i)%32))+uint32(_consts[14])))
			a1 = int32(uint32(a0)>>(uint(g)%32)) ^ cd
			ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
			cf = *(*int32)(unsafe.Add(a, uint32((ce^a1)&j<<(uint(i)%32))+uint32(_consts[14])))
			a2 = int32(uint32(a1)>>(uint(g)%32)) ^ cf
			cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
			ch = *(*int32)(unsafe.Add(a, uint32((cg^a2)&j<<(uint(i)%32))+uint32(_consts[14])))
			a3 = int32(uint32(a2)>>(uint(g)%32)) ^ ch
			a4 = 7
			ci = int32(*(*uint8)(unsafe.Add(a, uint32(f+a4))))
			cj = *(*int32)(unsafe.Add(a, uint32((ci^a3)&j<<(uint(i)%32))+uint32(_consts[14])))
			a5 = int32(uint32(a3)>>(uint(g)%32)) ^ cj
			a6 = f + g
			U = aW - g
			if uint32(a4) < uint32(U) {
				f = a6
				aW = U
				T = a5
				continue
			}
			break
			break
		}
		k = a6
		l = U
		G = a5
	} else {
		k = R
		l = F
		G = S
	}
	if l == 0 {
		n = G
	} else {
		ck = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		cl = *(*int32)(unsafe.Add(a, uint32((ck^G)&255<<2)+uint32(_consts[14])))
		V = cl ^ int32(uint32(G)>>8)
		if l == 1 {
			n = V
		} else {
			cm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
			a7 = 2
			cn = *(*int32)(unsafe.Add(a, uint32((cm^V)&255<<(uint(a7)%32))+uint32(_consts[14])))
			W = cn ^ int32(uint32(V)>>8)
			if l == a7 {
				n = W
			} else {
				co = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
				cp = *(*int32)(unsafe.Add(a, uint32((co^W)&255<<2)+uint32(_consts[14])))
				X = cp ^ int32(uint32(W)>>8)
				if l == 3 {
					n = X
				} else {
					cq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
					cr = *(*int32)(unsafe.Add(a, uint32((cq^X)&255<<2)+uint32(_consts[14])))
					Y = cr ^ int32(uint32(X)>>8)
					if l == 4 {
						n = Y
					} else {
						cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
						ct = *(*int32)(unsafe.Add(a, uint32((cs^Y)&255<<2)+uint32(_consts[14])))
						Z = ct ^ int32(uint32(Y)>>8)
						if l == 5 {
							n = Z
						} else {
							cu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
							cv = *(*int32)(unsafe.Add(a, uint32((cu^Z)&255<<2)+uint32(_consts[14])))
							aa = cv ^ int32(uint32(Z)>>8)
							if l == 6 {
								n = aa
							} else {
								cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+6)))
								cx = *(*int32)(unsafe.Add(a, uint32((cw^aa)&255<<2)+uint32(_consts[14])))
								n = cx ^ int32(uint32(aa)>>8)
							}
						}
					}
				}
			}
		}
	}
	m.StepsLeft = h
	return n ^ -1
}
func Fn2350(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var bT, i, bU, bV, ao, c, T, g, v, ap, aq, U, w, V, ar, as int32
	var at, bW, bX, au, bY, n, av, o, d, x, C, W, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, j, k int32
	var bZ, aO, X, aP, aQ, b0, aR, aS, b1, b2, D, aT, aU, b3, aV, Y int32
	var aW, Z, b4, aX, aY, b5, b6, f, p, h, aZ, E, a0, s, aa, a1 int32
	var a2, b7, a3, a4, a5, ab, b8, b9, ac, a6, ca, cb, a7, a8, a9, F int32
	var ad, ba, bb, cc, G, bc, bd, be, ae, cd, H, ce, cf, bf, bg, bh int32
	var I, af, bi, bj, cg, J, bk, bl, l, bm int32
	var bn, ag, bo, q, bp, bq, K, ch, br, bs, bt, bu, ah, ai, bv, bw int64
	var bx, e, by, t, r, u, bz, bA, bB, aj, bC, bD, bE, bF, ak, y int64
	var z, bG, bH, bI, bJ, bK, bL, L, A, al, bM, am, ci, N, O, P int64
	var bN, bO, bP, bQ, bR, Q, an, cj, B, R, S, bS int64
	_ = bX
	bT = m.G0
	i = bT - 32
	m.G0 = i
	if base.F64_eq(l0, float64(0)) != 0 {
		goto k
	}
	bn = base.I64_reinterpret_f64(l0)
	if bn < 0 {
		goto l
	}
	c = l1
	T = 0
	ag = bn
m:
	g = l1 + 127
	bo = ag & 4503599627370495
	v = base.I32_wrap_i64(int64(uint64(ag)>>52)) & 2047
	if v != 0 {
		goto n
	}
	q = bo
o:
	bp = 1
	bq = q << (uint(bp) % 64)
	ap = 1
	if uint32(v) <= uint32(ap) {
		goto p
	}
	aq = v
q:
	if v != 0 {
		goto r
	}
	U = -1074
s:
	w = aq
	K = bq | bp
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K&9007199254740992 == 0 {
		goto u
	}
	V = i + 16
	*(*int32)(unsafe.Add(b, uint32(V)+12)) = 0
	ar = 3
	as = (base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(1025-w), float64(0.30102999566398114))))+347)>>(uint(ar)%32) + 1
	at = as << 4
	bW = int32(*(*int16)(unsafe.Add(b, uint32(at)+uint32(_consts[19]))))
	*(*int32)(unsafe.Add(b, uint32(V)+8)) = bW
	ch = *(*int64)(unsafe.Add(b, uint32(at)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(V))) = ch
	*(*int32)(unsafe.Add(b, uint32(i+12))) = 348 - as<<(uint(ar)%32)
	bX = base.B2i32(q == 4503599627370496)
	if q == 4503599627370496 {
		goto v
	}
	br = bq - 1
w:
	if q == 4503599627370496 {
		goto x
	}
	au = U - 1
y:
	bs = br << (uint(base.I64_extend_i32_u(au-w+1086)) % 64)
	bt = K << 10
	bY = *(*int32)(unsafe.Add(b, uint32(i)+24))
	bu = *(*int64)(unsafe.Add(b, uint32(i)+16))
	if q == 0 {
		goto z
	}
	ah = 0
	ai = q
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 <= ai {
		goto B
	}
	bw = ah & 4294967295
C:
	bx = q << (uint(bw) % 64)
	e = 32
	by = int64(uint64(bx) >> (uint(e) % 64))
	t = int64(uint64(bu) >> (uint(e) % 64))
	r = 4294967295
	u = bu & r
	bz = by * u
	bA = bx & r
	bB = bA * t
	aj = 2147483648
	bC = int64(uint64(bs) >> (uint(e) % 64))
	bD = u * bC
	bE = bs & r
	bF = t * bE
	ak = 1
	y = base.I64_extend_i32_u(1022 - (w + bY))
	z = ak << (uint(y) % 64)
	bG = z - ak
	bH = int64(uint64(bt) >> (uint(e) % 64))
	bI = u * bH
	bJ = 4294966272
	bK = bt & bJ
	bL = t * bK
	L = t*bH + int64(uint64(bI)>>(uint(e)%64)) + int64(uint64(bL)>>(uint(e)%64)) + int64(uint64(bI&r+int64(uint64(u*bK)>>(uint(e)%64))+bL&bJ+aj)>>(uint(e)%64)) - ak
	n = base.I32_wrap_i64(int64(uint64(L) >> (uint(y) % 64)))
	if uint32(n) < 10 {
		o = 1
		goto c
	}
	if uint32(n) < 100 {
		o = 2
		goto c
	}
	if uint32(n) < 1000 {
		o = 3
		goto c
	}
	if uint32(n) < 10000 {
		o = 4
		goto c
	}
	if uint32(n) < 100000 {
		o = 5
		goto c
	}
	if uint32(n) < 1000000 {
		o = 6
		goto c
	}
	if uint32(n) < 10000000 {
		o = 7
		goto c
	}
	if uint32(n) < 100000000 {
		o = 8
		goto c
	}
	if uint32(n) < 1000000000 {
		goto D
	}
	av = 10
E:
	o = av
c:
	A = L - (by*t + int64(uint64(bz)>>(uint(e)%64)) + int64(uint64(bB)>>(uint(e)%64)) + int64(uint64(bz&r+int64(uint64(u*bA)>>(uint(e)%64))+bB&r+aj)>>(uint(e)%64)))
	al = L + (int64(uint64(bD)>>(uint(e)%64)) + t*bC + int64(uint64(bF)>>(uint(e)%64)) + int64(uint64(bD&r+int64(uint64(u*bE)>>(uint(e)%64))+bF&r+aj)>>(uint(e)%64)) ^ -1)
	bM = L & bG
	d = n
	x = c
	C = o
	W = o << 3
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch C - 1 {
	case 0:
		j = d
		k = 0
		goto a
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	default:
	}
	D = x
	aT = C
	aU = 9408288 - W
	bO = al
	bP = bM
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = bP * 10
	bR = int64(uint64(bQ) >> (uint(y) % 64))
	if D == c {
		goto Q
	}
R:
	b3 = base.I32_wrap_i64(bR) + 48
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(b3)
	aV = D + 1
	if aV == g {
		goto f
	}
	Y = aV
S:
	aW = aU + 8
	Z = aT - 1
	Q = bQ & bG
	an = bO * 10
	if uint64(an) <= uint64(Q) {
		D = Y
		aT = Z
		aU = aW
		bO = an
		bP = Q
		goto P
	}
	b4 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = b4 + Z
	if -8 <= Z+1 {
		goto T
	}
	B = 0
U:
	aX = Y - c
	aY = c + aX - 1
	R = Q
	S = 0 - Q
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(an+S) < uint64(z))|base.B2i32(uint64(B) <= uint64(R)) != 0 {
		goto g
	}
	bS = R + z
	if base.B2i32(uint64(B+S) <= uint64(R+(z-B)))&base.B2i32(uint64(B) <= uint64(bS)) != 0 {
		goto g
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	b6 = b5 - 1
	*(*uint8)(unsafe.Add(b, uint32(aY))) = uint8(b6)
	R = bS
	S = S - z
	goto V
h:
	m.G0 = i + 32
	m.StepsLeft = a
	return bm
k:
	bU = 48
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(bU)
	bm = 1
	goto h
l:
	bV = 45
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(bV)
	ao = 1
	c = l1 + ao
	T = ao
	ag = base.I64_reinterpret_f64(l0) ^ int64(-9223372036854775807-1)
	goto m
n:
	q = bo | 4503599627370496
	goto o
p:
	aq = ap
	goto q
r:
	U = v - 1075
	goto s
u:
	w = w - 1
	K = K << 1
	goto t
v:
	br = 18014398509481983
	goto w
x:
	au = U - 2
	goto y
z:
	bw = 64
	goto C
B:
	bv = 1
	ah = ah + bv
	ai = ai << (uint(bv) % 64)
	goto A
D:
	av = 9
	goto E
e:
	p = *(*int32)(unsafe.Add(b, uint32(i)+12))
	h = p + f
	aZ = 0
	if base.B2i32(p < aZ)|base.B2i32(21 < h) == aZ {
		goto W
	}
	s = h - 1
	if uint32(s) <= 20 {
		goto X
	}
	a3 = 5
	if uint32(h+a3) <= uint32(a3) {
		goto Y
	}
	a6 = 1
	if f == a6 {
		goto Z
	}
	be = c + 2
	ae = f - 1
	if uint32(be+ae) < uint32(g) {
		goto aa
	}
d:
	l = f
b:
	bm = l + T
	goto h
f:
	f = g - c
	goto e
ab:
	b0 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = b0 + aQ
	aR = X - c
	ci = *(*int64)(unsafe.Add(b, uint32(aP)+uint32(_consts[21])))
	N = ci << (uint(y) % 64)
	aS = c + aR - 1
	O = am
	P = 0 - am
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(uint64(al+P) < uint64(N))|base.B2i32(uint64(A) <= uint64(O)) != 0 {
		goto i
	}
	bN = O + N
	if base.B2i32(uint64(A+P) <= uint64(O+(N-A)))&base.B2i32(uint64(A) <= uint64(bN)) != 0 {
		goto i
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	b2 = b1 - 1
	*(*uint8)(unsafe.Add(b, uint32(aS))) = uint8(b2)
	O = bN
	P = P - N
	goto ac
a:
	if x == c {
		goto ad
	}
ae:
	bZ = j + 48
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(bZ)
	aO = x + 1
	if aO == g {
		goto f
	}
	X = aO
af:
	aP = W - 8
	aQ = C - 1
	am = base.I64_extend_i32_u(k)<<(uint(y)%64) + bM
	if uint64(al) < uint64(am) {
		d = k
		x = X
		C = aQ
		W = aP
		goto F
	}
	goto ab
G:
	aM = 10
	aN = base.I32_div_u_s(d, aM)
	j = aN
	k = d - aN*aM
	goto a
H:
	aK = 100
	aL = base.I32_div_u_s(d, aK)
	j = aL
	k = d - aL*aK
	goto a
I:
	aI = 1000
	aJ = base.I32_div_u_s(d, aI)
	j = aJ
	k = d - aJ*aI
	goto a
J:
	aG = 10000
	aH = base.I32_div_u_s(d, aG)
	j = aH
	k = d - aH*aG
	goto a
K:
	aE = 100000
	aF = base.I32_div_u_s(d, aE)
	j = aF
	k = d - aF*aE
	goto a
L:
	aC = 1000000
	aD = base.I32_div_u_s(d, aC)
	j = aD
	k = d - aD*aC
	goto a
M:
	aA = 10000000
	aB = base.I32_div_u_s(d, aA)
	j = aB
	k = d - aB*aA
	goto a
N:
	ay = 100000000
	az = base.I32_div_u_s(d, ay)
	j = az
	k = d - az*ay
	goto a
O:
	aw = 1000000000
	ax = base.I32_div_u_s(d, aw)
	j = ax
	k = d - ax*aw
	goto a
ad:
	if j == 0 {
		X = c
		goto af
	}
	goto ae
ag:
	f = aR
	goto e
i:
	goto ag
Q:
	if bR&255 == 0 {
		Y = c
		goto S
	}
	goto R
T:
	cj = *(*int64)(unsafe.Add(b, uint32(aW)))
	B = cj * A
	goto U
ah:
	f = aX
	goto e
g:
	goto ah
W:
	if p == 0 {
		l = h
		goto b
	}
	E = c + f
	if uint32(E+p) < uint32(g) {
		goto ai
	}
	a0 = g - E
	if a0 == 0 {
		l = h
		goto b
	}
	base.MemoryFill(m, E, int32(48), a0)
	l = h
	goto b
ai:
	if p == 0 {
		l = h
		goto b
	}
	base.MemoryFill(m, E, int32(48), p)
	l = h
	goto b
aa:
	if ae != 0 {
		goto aj
	}
ak:
	cd = 46
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(cd)
	H = c + f
	ce = 101
	*(*uint8)(unsafe.Add(b, uint32(H+1))) = uint8(ce)
	if uint32(H+6) < uint32(g) {
		goto al
	}
	bl = 0
am:
	l = bl + f + 2
	goto b
X:
	aa = h + c
	a1 = aa + 1
	if uint32(g) <= uint32(a1-p) {
		goto d
	}
	a2 = 0 - p
	if a2 != 0 {
		goto an
	}
ao:
	b7 = 46
	*(*uint8)(unsafe.Add(b, uint32(aa))) = uint8(b7)
	l = f + 1
	goto b
an:
	base.MemoryCopy(m, a1, aa, a2)
	goto ao
Y:
	a4 = 2 - h
	a5 = c + a4
	if uint32(g) <= uint32(a5+f) {
		goto d
	}
	ab = c + 2
	if uint32(g) <= uint32(ab) {
		goto d
	}
	if f != 0 {
		goto ap
	}
aq:
	b8 = 48
	*(*uint8)(unsafe.Add(b, uint32(l1+T))) = uint8(b8)
	b9 = 46
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(b9)
	if h == 0 {
		goto j
	}
	ac = 0 - h
	if uint32(g) <= uint32(ab+ac) {
		goto d
	}
	if ac == 0 {
		goto j
	}
	base.MemoryFill(m, ab, int32(48), ac)
j:
	l = f + a4
	goto b
ap:
	base.MemoryCopy(m, a5, c, f)
	goto aq
Z:
	if uint32(g) <= uint32(c+1) {
		l = a6
		goto b
	}
	ca = 101
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(ca)
	if uint32(c+6) < uint32(g) {
		goto ar
	}
	bd = 0
as:
	l = bd + 2
	goto b
ar:
	cb = m.G0
	a7 = cb - 16
	if s < 0 {
		goto at
	}
	a8 = 43
au:
	*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(a8)
	a9 = s >> 31
	F = s ^ a9 - a9
	ad = 0
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = 10
	bb = base.I32_div_u_s(F, ba)
	cc = F - bb*ba | 48
	*(*uint8)(unsafe.Add(b, uint32(ad+a7+14))) = uint8(cc)
	G = ad - 1
	if 9 < uint32(F) {
		F = bb
		ad = G
		goto av
	}
	bc = 0 - G
	if bc != 0 {
		goto aw
	}
ax:
	bd = 1 - G
	goto as
at:
	a8 = 45
	goto au
aw:
	base.MemoryCopy(m, c+3, G+a7+15, bc)
	goto ax
aj:
	base.MemoryCopy(m, be, c+1, ae)
	goto ak
al:
	cf = m.G0
	bf = cf - 16
	if s < 0 {
		goto ay
	}
	bg = 43
az:
	*(*uint8)(unsafe.Add(b, uint32(H+2))) = uint8(bg)
	bh = s >> 31
	I = s ^ bh - bh
	af = 0
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = 10
	bj = base.I32_div_u_s(I, bi)
	cg = I - bj*bi | 48
	*(*uint8)(unsafe.Add(b, uint32(af+bf+14))) = uint8(cg)
	J = af - 1
	if 9 < uint32(I) {
		I = bj
		af = J
		goto aA
	}
	bk = 0 - J
	if bk != 0 {
		goto aB
	}
aC:
	bl = 1 - J
	goto am
ay:
	bg = 45
	goto az
aB:
	base.MemoryCopy(m, H+3, J+bf+15, bk)
	goto aC
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var b, af, a7, ag, ah, a8, ai, aj, a9, ak, ba, bb, bc, Q, bd, R int32
	var be, u, o, p, S, bf, bg, bh, bi, bj, bk, al, bl, am, bm, bn int32
	var bo, an, v, w, x, y, z, A, q, f, e, B, c, C, I, T int32
	var n, D, g, E, J, U, bp, ao, ap, bq, aq, ar, as, V, K, W int32
	var at, br, au, av, bs, X, bt, bu, bv, aw, bw, ax, ay, az, bx, aA int32
	var by, aB, aC, bz, aD, bA, bB, bC, aE, r, Y, h, aF, Z, aG, bD int32
	var bE, aH, bF, aI, aJ, bG, aK, bH, aL, aM, bI, aN, bJ, bK, bL, aO int32
	var bM, bN, bO, aP, bP, bQ, bR, aQ, bS, bT, aR, bU, bV, bW, L, bX int32
	var aS, bY, bZ, b0, aa, ab, b1, b2, aT, b3, ac, j, aU, F, s, G int32
	var b4, i, N, O, b5, aV, aW, aX, P, aY, ad, ae, b6, H, aZ, b7 int32
	var a0, a1, a2, b8, b9, ca, a3, cb, k, l, a4, t, a5, a6 int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	af = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if a7 == af {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if Q != 0 {
		goto n
	}
	v = b
	w = b
	x = b
	y = b
	z = b
	A = 2
e:
	f = A
	B = v
	C = w
	T = Q
	D = x
	E = y
	U = z
	q = f
	e = B
	c = C
	I = T
	n = D
	g = E
	J = U
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	switch q {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	}
	r = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	h = base.I32_extend8_s(Y)
	if uint32((Y-58)&255) <= 245 {
		goto s
	}
	if l2 != r {
		goto t
	}
	a5 = h
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(I)
v:
	a6 = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a6
	m.StepsLeft = d
	return a6
a:
	m.StepsLeft = d
	return 15
g:
	m.StepsLeft = d
	return 1
c:
	m.StepsLeft = d
	return t
l:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == ag {
		t = af
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a8) < uint32(ai+aj) {
		goto w
	}
	ak = ai << 2
	if ak != 0 {
		goto x
	}
y:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bb + bc
	goto m
w:
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a9)
	goto a
x:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ba+aj<<2, ah, ak)
	goto y
z:
	v = p
	w = o
	x = b
	y = b
	z = bn
	A = 4
	goto e
i:
	v = an
	w = o
	x = b
	y = b
	z = b
	A = 3
	goto e
n:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bd) {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(be) <= uint32(R) {
		t = 15
		goto c
	}
	u = l0 + 40
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if p != 0 {
		goto A
	}
	if o != 0 {
		goto B
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(am)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bm == am {
		goto C
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bo)
	an = Q
	goto i
A:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(S)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(S)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bf == S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R + 1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bh+R<<2))) = o
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bi == bj {
		goto E
	}
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bk)
	an = p
	goto i
D:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = p
	w = o
	x = bg
	y = b
	z = b
	A = 0
	goto e
E:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(p)
	m.StepsLeft = d
	return 15
B:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(al)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(al)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = p
	w = o
	x = b
	y = bl
	z = b
	A = 1
	goto e
C:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto z
t:
	f = 1
	C = h
	E = r
	q = f
	c = C
	g = E
	goto d
F:
	f = 0
	B = W
	D = K
	q = f
	e = B
	n = D
	goto d
G:
	a4 = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	t = a4
	goto c
b:
	f = 2
	C = k
	E = l
	q = f
	c = C
	g = E
	goto d
H:
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + aT
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ac = 255
	j = b3 + (I&ac*12600 + c&ac*1260 + e&ac*10) - 1687218
	aU = 0
	if base.B2i32(uint32(j-39419) < 149581)|base.B2i32(1237575 < uint32(j)) != 0 {
		H = 2097151
		goto j
	}
	if j == 7457 {
		H = 59335
		goto j
	}
	F = 207
	s = aU
	G = aU
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(F) <= uint32(G) {
		goto I
	}
	i = int32(uint32(F-G)>>1) + G
	N = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[22])))
	if uint32(N) < uint32(j) {
		goto J
	}
	if uint32(j) < uint32(N) {
		goto K
	}
	aV = i
	aW = N
L:
	ad = aW
	ae = aV
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(ae<<3)+uint32(_consts[23])))
	H = b6 + j - ad
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	if H == 2097151 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cb+a3<<2))) = H
	k = c
	l = g
	goto b
N:
	b1 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(b1)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(b2)
	goto a
h:
	f = 3
	B = aa
	D = ab
	q = f
	e = B
	n = D
	goto d
O:
	aR = aq << 2
	if aR != 0 {
		goto P
	}
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = bV + bW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bX) <= uint32(L) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L + 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bY+L<<2))) = c & 255
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b0) <= uint32(bZ) {
		goto N
	}
	aa = e
	ab = n
	goto h
S:
	if l2 != K {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(W)
	a5 = c
	goto u
T:
	aP = au << 2
	if aP != 0 {
		goto U
	}
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = bQ + bR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aQ) < uint32(bS) {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c)
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bT)
	goto a
r:
	if 0 <= base.I32_extend8_s(e) {
		goto X
	}
	ax = 255
	ay = e & ax
	if ay != ax {
		goto Y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == 0 {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(by) < uint32(aB+aC) {
		goto Z
	}
	aD = aB << 2
	if aD != 0 {
		goto aa
	}
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bB + bC
	k = c
	l = g
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(X) {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bu) <= uint32(bt) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aa = bv
	ab = n
	goto h
p:
	V = 1
	K = g + V
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 129 < uint32((W+V)&255) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		t = V
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au+av) <= uint32(br) {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c)
	bs = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bs)
	goto a
o:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 245 < uint32((bp-58)&255) {
		goto H
	}
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		t = ao
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aq+ar) <= uint32(bq) {
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(c)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(as)
	goto a
ac:
	m.StepsLeft = d
	return 0
X:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bw+aw<<2))) = e & 255
	k = c
	l = g
	goto b
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aE == l2 {
		goto G
	}
	f = 4
	T = e
	U = aE
	q = f
	I = T
	J = U
	goto d
Y:
	if ay != 128 {
		goto ad
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bx+az<<2))) = 8364
	k = c
	l = g
	goto b
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz - 1
	goto a
aa:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bA+aC<<2, aA, aD)
	goto ab
s:
	if base.B2i32(62 < uint32((h+-64)&255))&base.B2i32(-1 <= h) == 0 {
		goto ae
	}
	if 0 <= h {
		goto af
	}
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == 0 {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bH) < uint32(aL+aM) {
		goto ah
	}
	aN = aL << 2
	if aN != 0 {
		goto ai
	}
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK + bL
	k = h
	l = r
	goto b
ak:
	aO = aI << 2
	if aO != 0 {
		goto al
	}
am:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bN + bO
	k = h
	l = r
	goto b
ae:
	if uint32(h) < 127 {
		goto an
	}
	aF = -260
ao:
	Z = *(*int32)(unsafe.Add(a, uint32(I&255*760+aF+Y<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	if Z != 2097151 {
		goto ap
	}
	if 0 <= h {
		goto aq
	}
ar:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aI+aJ) <= uint32(bF) {
		goto ak
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bG)
	goto a
an:
	aF = -256
	goto ao
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aG + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bD+aG<<2))) = Z
	k = h
	l = r
	goto b
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bE - 1
	goto ar
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto ag
ah:
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bI)
	goto a
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bJ+aM<<2, aK, aN)
	goto aj
al:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bM+aJ<<2, aH, aO)
	goto am
U:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bP+av<<2, at, aP)
	goto V
W:
	aa = c
	ab = K
	goto h
P:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bU+ar<<2, ap, aR)
	goto Q
R:
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(c)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aS)
	goto a
K:
	aX = 0
	P = i - 1
	if P == aX {
		F = aX
		s = i
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[22])))
	if uint32(j) < uint32(aY) {
		F = P
		s = i
		goto f
	}
	ad = aY
	ae = P
	goto k
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[22])))
	aV = s
	aW = b4
	goto L
J:
	O = i + 1
	if uint32(F) <= uint32(O) {
		s = i
		G = O
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[22])))
	if uint32(b5) <= uint32(j) {
		s = i
		G = O
		goto f
	}
	ad = N
	ae = i
	goto k
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ == 0 {
		t = aT
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b7) < uint32(a0+a1) {
		goto a
	}
	a2 = a0 << 2
	if a2 != 0 {
		goto as
	}
at:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b9 + ca
	k = c
	l = g
	goto b
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, b8+a1<<2, aZ, a2)
	goto at
}
func Fn2805(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cp, e, cq, aU, cr, z, cs, ct, aV, aW, cu, aX, aY, aZ, a0 int32
	var cv, d, u, cw, A, a1, cx, cy, c, a2, a3, a4, r, a5, a6, a7 int32
	var B, C, D, E, cz, cA, a8, a9, F, cB, cC, f, G, ba, cD, bb int32
	var bc, bd, H, I, J, K, cE, cF, be, bf, L, cG, cH, g, N, bg int32
	var cI, bh, bi, bj, O, P, Q, R, cJ, cK, bk, bl, S, cL, cM, h int32
	var T, bm, cN, bn, bo, bp, U, V, W, X, cO, cP, bq, br, Y, cQ int32
	var cR, i, Z, bs, cS, bt, bu, bv, aa, ab, ac, ad, cT, cU, bw, bx int32
	var ae, cV, cW, j, af, by, cX, bz, bA, bB, ag, ah, ai, aj, cY, cZ int32
	var bC, bD, ak, c0, c1, k, al, bE, c2, bF, bG, bH, am, an, ao, ap int32
	var c3, c4, bI, bJ, aq, c5, c6, l, ar, bK, c7, bL, bM, bN, as, at int32
	var au, av, c8, c9, bO, bP, aw, da, db, n, ax, bQ, dc, bR, bS, bT int32
	var ay, az, aA, aB, dd, de, bU, bV, aC, df, dg, p, bW, bX, dh, bY int32
	var bZ, b0, aD, aE, aF, aG, di, dj, b1, b2, aH, dk, dl, dm, dn, do int32
	var b3, s, dp, b4, b5, b6, aI, aJ, aK, aL, dq, dr, b7, b8, aM, ds int32
	var dt, du, dv, dw, dx, v, dy, dz, q, dA, dB, dC, dD, dE, dF, dG int32
	var aN, dH, b9, dI, dJ, w, ca, dK, dL, aO, aP, dM, cb, dN, dO, dP int32
	var dQ, cc, dR, dS, dT, dU, dV, dW, dX, dY, dZ, o, d0, d1, d2, d3 int32
	var cd, d4, ce, d5, d6, cf, cg, t, d7, d8, aQ, d9, ea, ch, eb, ec int32
	var ed, ee, ci, cj, ef, eg, eh, ei, ej, ek, el, em, en, eo, ck, cl int32
	var x, cm, ep, eq, aR, aS, er, cn, es, et, eu, ev int32
	var ew, ex, ey int64
	var co, aT float64
	_, _ = dX, eu
	y = 0
	cp = m.G0
	e = cp - 16
	m.G0 = e
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cq != 2 {
		goto D
	}
	z = l0 - -64
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cs == 6 {
		goto E
	}
	aV = 2
	m.StepsLeft = b - 1
	aW = Fn689(m, z, aV)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aW != 0 {
		d = aW
		goto h
	}
	aX = aV
	aY = z
	aZ = 4
	a0 = 9
F:
	m.StepsLeft = b - 1
	Fn672(m, a0, aX, 0, aZ, aY)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if cw == 0 {
		goto G
	}
	A = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	cx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if a1&65280 == 0 {
		c = e
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cy + 1
	c = e
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+176))
	r = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if a2 == r {
		goto H
	}
	f = a2
	G = a3
I:
	ba = *(*int32)(unsafe.Add(a, uint32(G)+216))
	cD = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if cD == f {
		goto J
	}
	g = f
	N = G
K:
	bg = *(*int32)(unsafe.Add(a, uint32(N)+220))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if cI == g {
		goto L
	}
	h = g
	T = N
M:
	bm = *(*int32)(unsafe.Add(a, uint32(T)+180))
	cN = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if cN == h {
		goto N
	}
	i = h
	Z = T
O:
	bs = *(*int32)(unsafe.Add(a, uint32(Z)+120))
	cS = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if cS == i {
		goto P
	}
	j = i
	af = Z
Q:
	by = *(*int32)(unsafe.Add(a, uint32(af)+184))
	cX = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if cX == j {
		goto R
	}
	k = j
	al = af
S:
	bE = *(*int32)(unsafe.Add(a, uint32(al)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if c2 == k {
		goto T
	}
	l = k
	ar = al
U:
	bK = *(*int32)(unsafe.Add(a, uint32(ar)+212))
	c7 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	if c7 == l {
		goto V
	}
	n = l
	ax = ar
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)+172))
	dc = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	if dc == n {
		goto X
	}
	p = n
	bW = ax
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+248))
	dh = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if dh != p {
		goto j
	}
	bY = 16
	bZ = d + bY
	b0 = bX + bY
	if bZ == b0 {
		goto Z
	}
	aD = bZ
	aE = b0
	aF = p
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 0 {
		goto ab
	}
	aG = 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[9]))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[9]))))
	if b1 == b2 {
		aD = aD + aG
		aE = aE + aG
		aF = aF - aG
		goto aa
	}
	aH = b1 - b2
k:
	if aH != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4662(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
c:
	if c == e {
		goto ac
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
D:
	aU = 2
	m.StepsLeft = b - 1
	Fn671(m, aU, aU)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr == 0 {
		aX = y
		aY = y
		aZ = y
		a0 = 1
		goto F
	}
a:
	m.StepsLeft = b
	return
E:
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	d = ct
	goto h
G:
	c = u + 8
	goto i
m:
	dZ = m.G0
	o = dZ - 32
	m.G0 = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch d0 - 2 {
	case 0, 1:
		goto b
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	case 8:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
b:
	m.G0 = o + 32
	goto c
ak:
	dx = m.G0
	v = dx - 16
	m.G0 = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch dy - 1 {
	case 0:
		goto al
	default:
	case 4:
		goto am
	case 6:
		goto an
	case 7:
		goto g
	case 9:
		goto ao
	}
n:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dP
	ex = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(v))) = ex
	m.StepsLeft = b - 1
	Fn720(m, c)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	dR = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	m.StepsLeft = b - 1
	dT = m.T0[dS].(func(*base.Module, int32) int32)(m, cc)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, _consts[25]))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	m.StepsLeft = b - 1
	dX = Fn4539(m, dT, dW, v)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
g:
	m.G0 = v + 16
	goto c
ap:
	m.StepsLeft = b - 1
	Fn4669(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn4661(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn4659(m, c)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto c
H:
	a5 = 16
	a6 = d + a5
	a7 = a4 + a5
	if a6 == a7 {
		goto aq
	}
	B = a6
	C = a7
	D = r
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 0 {
		goto as
	}
	E = 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[9]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[9]))))
	if a8 == a9 {
		B = B + E
		C = C + E
		D = D - E
		goto ar
	}
	F = a8 - a9
q:
	if F == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = *(*int32)(unsafe.Add(a, _consts[25]))
	f = cB
	G = cC
	goto I
aq:
	F = 0
	goto q
as:
	F = base.B2i32(uint32(r) < uint32(r)) - base.B2i32(uint32(r) < uint32(r))
	goto q
J:
	bb = 16
	bc = d + bb
	bd = ba + bb
	if bc == bd {
		goto at
	}
	H = bc
	I = bd
	J = f
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 0 {
		goto av
	}
	K = 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[9]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[9]))))
	if be == bf {
		H = H + K
		I = I + K
		J = J - K
		goto au
	}
	L = be - bf
r:
	if L == 0 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cH = *(*int32)(unsafe.Add(a, _consts[25]))
	g = cG
	N = cH
	goto K
at:
	L = 0
	goto r
av:
	L = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto r
L:
	bh = 16
	bi = d + bh
	bj = bg + bh
	if bi == bj {
		goto aw
	}
	O = bi
	P = bj
	Q = g
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		goto ay
	}
	R = 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[9]))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[9]))))
	if bk == bl {
		O = O + R
		P = P + R
		Q = Q - R
		goto ax
	}
	S = bk - bl
s:
	if S == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cM = *(*int32)(unsafe.Add(a, _consts[25]))
	h = cL
	T = cM
	goto M
aw:
	S = 0
	goto s
ay:
	S = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto s
N:
	bn = 16
	bo = d + bn
	bp = bm + bn
	if bo == bp {
		goto az
	}
	U = bo
	V = bp
	W = h
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		goto aB
	}
	X = 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[9]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[9]))))
	if bq == br {
		U = U + X
		V = V + X
		W = W - X
		goto aA
	}
	Y = bq - br
t:
	if Y == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cR = *(*int32)(unsafe.Add(a, _consts[25]))
	i = cQ
	Z = cR
	goto O
az:
	Y = 0
	goto t
aB:
	Y = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto t
j:
	if c == e {
		goto aC
	}
aD:
	do = *(*int32)(unsafe.Add(a, _consts[25]))
	b3 = *(*int32)(unsafe.Add(a, uint32(do)+188))
	s = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != dp {
		goto u
	}
	b4 = 16
	b5 = d + b4
	b6 = b3 + b4
	if b5 == b6 {
		goto aE
	}
	aI = b5
	aJ = b6
	aK = s
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		goto aG
	}
	aL = 1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[9]))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[9]))))
	if b7 == b8 {
		aI = aI + aL
		aJ = aJ + aL
		aK = aK - aL
		goto aF
	}
	aM = b7 - b8
v:
	if aM != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4474(m, 8548327, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto d
aH:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dl == 6 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4664(m, c)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto c
P:
	bt = 16
	bu = d + bt
	bv = bs + bt
	if bu == bv {
		goto aI
	}
	aa = bu
	ab = bv
	ac = i
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 0 {
		goto aK
	}
	ad = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[9]))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[9]))))
	if bw == bx {
		aa = aa + ad
		ab = ab + ad
		ac = ac - ad
		goto aJ
	}
	ae = bw - bx
w:
	if ae == 0 {
		goto aH
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cW = *(*int32)(unsafe.Add(a, _consts[25]))
	j = cV
	af = cW
	goto Q
aI:
	ae = 0
	goto w
aK:
	ae = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto w
R:
	bz = 16
	bA = d + bz
	bB = by + bz
	if bA == bB {
		goto aL
	}
	ag = bA
	ah = bB
	ai = j
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 0 {
		goto aN
	}
	aj = 1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[9]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[9]))))
	if bC == bD {
		ag = ag + aj
		ah = ah + aj
		ai = ai - aj
		goto aM
	}
	ak = bC - bD
x:
	if ak == 0 {
		goto ap
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, _consts[25]))
	k = c0
	al = c1
	goto S
aL:
	ak = 0
	goto x
aN:
	ak = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto x
T:
	bF = 16
	bG = d + bF
	bH = bE + bF
	if bG == bH {
		goto aO
	}
	am = bG
	an = bH
	ao = k
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == 0 {
		goto aQ
	}
	ap = 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+uint32(_consts[9]))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[9]))))
	if bI == bJ {
		am = am + ap
		an = an + ap
		ao = ao - ap
		goto aP
	}
	aq = bI - bJ
y:
	if aq == 0 {
		goto ak
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c6 = *(*int32)(unsafe.Add(a, _consts[25]))
	l = c5
	ar = c6
	goto U
aO:
	aq = 0
	goto y
aQ:
	aq = base.B2i32(uint32(k) < uint32(k)) - base.B2i32(uint32(k) < uint32(k))
	goto y
V:
	bL = 16
	bM = d + bL
	bN = bK + bL
	if bM == bN {
		goto aR
	}
	as = bM
	at = bN
	au = l
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 0 {
		goto aT
	}
	av = 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[9]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[9]))))
	if bO == bP {
		as = as + av
		at = at + av
		au = au - av
		goto aS
	}
	aw = bO - bP
z:
	if aw == 0 {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+12))
	db = *(*int32)(unsafe.Add(a, _consts[25]))
	n = da
	ax = db
	goto W
aR:
	aw = 0
	goto z
aT:
	aw = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto z
X:
	bR = 16
	bS = d + bR
	bT = bQ + bR
	if bS == bT {
		goto aU
	}
	ay = bS
	az = bT
	aA = n
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 0 {
		goto aW
	}
	aB = 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[9]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[9]))))
	if bU == bV {
		ay = ay + aB
		az = az + aB
		aA = aA - aB
		goto aV
	}
	aC = bU - bV
A:
	if aC == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dg = *(*int32)(unsafe.Add(a, _consts[25]))
	p = df
	bW = dg
	goto Y
aU:
	aC = 0
	goto A
aW:
	aC = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto A
Z:
	aH = 0
	goto k
ab:
	aH = base.B2i32(uint32(p) < uint32(p)) - base.B2i32(uint32(p) < uint32(p))
	goto k
aC:
	m.StepsLeft = b - 1
	Fn4647(m, e)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aD
u:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8548422, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto d
aE:
	aM = 0
	goto v
aG:
	aM = base.B2i32(uint32(s) < uint32(s)) - base.B2i32(uint32(s) < uint32(s))
	goto v
am:
	co = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(co, co) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4663(m, 8)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto n
ao:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if ca == 1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ca - 1
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if cb&65280 == 0 {
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = dN + 1
	goto f
al:
	m.StepsLeft = b - 1
	Fn720(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto g
an:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	q = Fn4593(m, dz)
	a = m.M
	b = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if dB&64 != 0 {
		goto aY
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if dE != q {
		goto aZ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = dG - 1
	aN = q
B:
	dH = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	b9 = Fn4362(m, dH)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b9)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	goto g
aY:
	m.StepsLeft = b - 1
	dC = Fn4533(m, q)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aN = dC
	goto B
aZ:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aN = q
	goto B
aX:
	ew = *(*int64)(unsafe.Add(a, uint32(w)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dK
	*(*int64)(unsafe.Add(a, uint32(c))) = ew
	m.StepsLeft = b - 1
	Fn4974(m, w)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto f
aj:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if cm == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cm - 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if cn&65280 == 0 {
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = es + 1
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ef = *(*int32)(unsafe.Add(a, uint32(cj)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	m.StepsLeft = b - 1
	eh = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, cj, o+16, 18)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == -1 {
		goto a1
	}
a2:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ck&-2 != 2 {
		goto a3
	}
	cl = ck
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cl
	goto b
ag:
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+24))
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed != 0 {
		goto a5
	}
	ci = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci
	goto b
af:
	cg = 2
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	switch d7 {
	case 0:
		aQ = cg
		goto C
	case 1:
		goto a7
	default:
	}
a8:
	aQ = 3
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aQ
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if d9&64 != 0 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	ch = ea - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ch
	if ch != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, t)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto b
ae:
	aT = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(aT, aT) != 0 {
		goto a9
	}
ba:
	if base.F64_ne(aT, float64(0)) != 0 {
		goto bb
	}
	cf = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cf
	goto b
ad:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d4 != 0 {
		goto bd
	}
	ce = 2
be:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce
	goto b
ai:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 0 {
		goto bf
	}
	cd = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cd
	goto b
bf:
	cd = 3
	goto bg
bd:
	ce = 3
	goto be
a9:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto ba
bb:
	cf = 3
	goto bc
a7:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if d8 == 48 {
		aQ = cg
		goto C
	}
	goto a8
a5:
	ci = 3
	goto a6
a1:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+16))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	em = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8456687, o)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto a2
a3:
	cl = 3
	goto a4
a0:
	ey = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ep
	*(*int64)(unsafe.Add(a, uint32(c))) = ey
	m.StepsLeft = b - 1
	Fn4974(m, x)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto e
ac:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	eu = Fn773(m, et, e)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, V, W, aG, X, aH, aI, aJ, y, aK, aL, aM, z, Y, Z, aN int32
	var aO, aP, A, aQ, aR, d, aS, aa, aT, B, i, aU, ab, aV, aW, aX int32
	var q, aY, aZ, a0, a1, a2, C, a3, r, a4, a5, a6, s, t, a7, ac int32
	var a8, a9, ba, u, bb, bc, bd, be, bf, ad, bg, ae, bh, bi, bj, D int32
	var bk, E, bl, bm, af, ag, ah, ai, bn, bo, F, G, aj, ak, al, e int32
	var am, an, f, c, g, H, ao, bp, bq, h, l, br, ap, v, n, j int32
	var I, J, bs, aq, k, ar, bt, as, bu, bv, bw, w, bx, by, bz, bA int32
	var at, au, bB, av, bC, bD, bE, K, bF, bG, aw, L, bH, bI, bJ, o int32
	var N, ax, bK, bL, ay, bM, bN, bO, O, bP, bQ, az, bR, aA, bS, bT int32
	var bU, P, bV, aB, bW, bX, aC, aD, Q, R, bY, bZ, S, b0, b1, aE int32
	var T, b2, aF, b3, b4, b5, U, b6, b7, b8, b9, x int32
	var ca, cb int64
	p = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V == p {
		x = p
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if W&2097152 != 0 {
		goto t
	}
	z = V
	Y = W
u:
	if Y&4194304 != 0 {
		goto v
	}
	d = z
w:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aS == 1 {
		x = p
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa&1048576 == 0 {
		goto x
	}
	C = aa
y:
	if C&524288 == 0 {
		ad = C
		goto z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != a3<<(uint(r)%32)-a4<<(uint(r)%32) {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = bf
z:
	if ad&134217728 != 0 {
		goto C
	}
D:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E)+24)))
	if bl == 149 {
		goto E
	}
	af = E
F:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ah = af - ag
	ai = base.I32_div_s(ah, int32(28))
	if l1 != 0 {
		goto G
	}
	aC = ag
	aD = E
H:
	if aD == aC {
		goto e
	}
	Q = 8
	R = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if uint32(bY) <= uint32(R) {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+96))
	S = bZ + Q
	b0 = *(*int32)(unsafe.Add(a, uint32(S-4)))
	if uint32(ai) < uint32(b0) {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(b1) <= uint32(ai) {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(S-8)))
	if aE&6 != 0 {
		goto f
	}
	T = l0 + aE&-8
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if b2 == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aF == b3 {
		goto J
	}
	U = aF
K:
	cb = *(*int64)(unsafe.Add(a, uint32(T)))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(U))) = cb
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b7 + 16
f:
	Q = Q + 12
	R = R + 1
	goto I
c:
	m.StepsLeft = b
	return x
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if X == aH {
		goto L
	}
	y = X
M:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 16
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = aL
	Y = aM
	goto u
L:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI == 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = aJ
		goto M
	}
a:
	m.StepsLeft = b
	return 0
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if Z == aN {
		goto N
	}
	A = Z
O:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(A))) = z - 48
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ + 16
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = aR
	goto w
N:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = aP
	goto O
x:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+60))
	B = aT
	i = l0 + 57
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		C = a2
		goto y
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aU != 0 {
		goto Q
	}
R:
	B = B - 1
	i = i + 16
	goto P
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ab == aV {
		goto S
	}
	q = ab
T:
	aY = *(*int32)(unsafe.Add(a, uint32(i-5)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i-9)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i-1)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1 + 16
	goto R
S:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = aX
	goto T
m:
	s = s + 16
	goto A
B:
	t = s + (l0 + a5<<(uint(r)%32) + a6<<(uint(r)%32))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+57))))
	if a7 == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ac == a8 {
		goto U
	}
	u = ac
V:
	bb = *(*int32)(unsafe.Add(a, uint32(t+48)))
	bc = *(*int32)(unsafe.Add(a, uint32(t+52)))
	bd = *(*int32)(unsafe.Add(a, uint32(t+56)))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = be + 16
	goto m
U:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = ba
	goto V
C:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ae == bh {
		goto W
	}
	D = ae
X:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk + 16
	goto D
W:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = bj
	goto X
E:
	bm = *(*int32)(unsafe.Add(a, _consts[28]))
	af = bm
	goto F
e:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if b8&16 == 0 {
		x = p
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = b9
	goto c
G:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+68))
	F = bo + ah
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+24)))
	if uint32(G-68) < 2 {
		goto g
	}
	aj = G - 112
	if int32(1)<<(uint(aj)%32)&65603 != 0 {
		goto Y
	}
	ak = 0
Z:
	if ak != 0 {
		goto g
	}
	switch G - 59 {
	case 0, 2:
		goto g
	default:
		al = F
	}
aa:
	e = l1
	am = al
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = am
	c = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	switch g - 106 {
	case 0, 10, 11, 14:
		goto h
	case 1, 2, 3, 4, 5, 8, 9, 15, 16, 17, 18, 19, 20, 21:
		h = c
		goto b
	case 6, 7, 12, 22:
		goto n
	case 13:
		goto i
	case 23, 24, 25:
		goto j
	default:
	}
	H = g - 50
	if 19 < uint32(H) {
		goto o
	}
	ao = int32(1) << (uint(H) % 32)
	if ao&229377 != 0 {
		goto h
	}
	if ao&788992 != 0 {
		goto n
	}
	if H != 10 {
		goto o
	}
j:
	h = c + 1
b:
	f = f - 28
	c = h
	goto ac
g:
	al = F - 28
	goto aa
Y:
	ak = base.B2i32(uint32(aj) <= 16)
	goto Z
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = bW
	aD = bX
	goto H
ae:
	br = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if br == 0 {
		aq = f
		goto p
	}
	ap = g
	v = f - 28
	n = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = ap & 255
	I = j - 59
	if uint32(I) <= 10 {
		goto ag
	}
ah:
	switch j - 128 {
	case 0:
		goto k
	case 1, 2, 3:
		goto l
	default:
	}
	if base.B2i32(j == 118)|base.B2i32(uint32(j-112) < 2) != 0 {
		goto k
	}
	if j == 212 {
		goto l
	}
	if j != 202 {
		J = n
		goto q
	}
l:
	J = n + 1
q:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(v+24))))
	ap = bs
	v = v - 28
	n = J
	goto af
d:
	goto ae
i:
	if c == 0 {
		l = an
		goto d
	}
	h = c
	goto b
h:
	if c != 0 {
		h = c
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if bp == 1 {
		l = an
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f+8)))
	l = bq
	goto d
o:
	switch g - 199 {
	case 0:
		goto i
	case 1, 2:
		h = c
		goto b
	case 3:
		goto j
	default:
	}
	if g == 165 {
		goto i
	}
	if g == 185 {
		goto h
	}
	if g != 212 {
		h = c
		goto b
	}
	goto j
n:
	if c == 0 {
		l = 0
		goto d
	}
	h = c - 1
	goto b
p:
	if l != 0 {
		goto ai
	}
aj:
	au = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if au&2097152 != 0 {
		goto ak
	}
	aw = au
al:
	if aw&134217728 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+20))
	o = bI
	N = bJ
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 0 {
		goto r
	}
	ax = o + 8
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bK == 0 {
		goto s
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if bL == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ay == bM {
		goto an
	}
	O = ay
ao:
	ca = *(*int64)(unsafe.Add(a, uint32(o)))
	bP = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(O))) = ca
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bQ + 16
s:
	o = o + (bH<<1&8 ^ 24)
	N = N - 1
	goto am
k:
	if n == 0 {
		aq = v
		goto p
	}
	J = n - 1
	goto q
ag:
	if int32(1)<<(uint(I)%32)&1541 != 0 {
		goto k
	}
	if I == 1 {
		goto l
	}
	goto ah
ai:
	k = e + 57
	ar = l
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bt != 0 {
		goto aq
	}
ar:
	at = ar - 1
	if at != 0 {
		k = k + 16
		ar = at
		goto ap
	}
	goto aj
aq:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if as == bu {
		goto as
	}
	w = as
at:
	bx = *(*int32)(unsafe.Add(a, uint32(k-5)))
	by = *(*int32)(unsafe.Add(a, uint32(k-9)))
	bz = *(*int32)(unsafe.Add(a, uint32(k-1)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bA + 16
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = bw
	goto at
r:
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(az)+6)))
	if bR&64 != 0 {
		goto au
	}
av:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aB != 0 {
		e = aB
		am = aq
		goto ab
	}
	goto ad
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if av == bC {
		goto aw
	}
	K = av
ax:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bF + 16
	bG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = bG
	goto al
aw:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = bE
	goto ax
an:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = bO
	goto ao
au:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aA == bS {
		goto ay
	}
	P = aA
az:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(P))) = az - 48
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bV + 16
	goto av
ay:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = bU
	goto az
J:
	m.StepsLeft = b - 1
	Fn4643(m, l2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = b5
	goto K
}
func Fn4011(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bb, g, bc, W, ao, ap, bd, h, aq, be, bf, r, bg, X, ar, Y int32
	var as, bh, x, y, Z, bi, bj, bk, bl, bm, at, K, k, z, bn, bo int32
	var bp, bq, br, A, B, bs, bt, au, bu, i, av, bv, bw, d, bx, by int32
	var C, aw, o, D, ax, aa, ab, bz, ay, bA, az, bB, bC, bD, L, aA int32
	var bE, aB, bF, s, aC, E, bG, N, ac, bH, bI, O, ad, bJ, bK, aD int32
	var ae, aE, bL, j, P, bM, af, e, F, bN, bO, bP, bQ, t, bR, u int32
	var ag, aF, bS, bT, aG, aH, bU, G, bV, bW, bX, aI, aJ, bY, Q, bZ int32
	var b0, aK, aL, b1, b2, R, ah, b3, aM, b4, aN, aO, ai, H, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, v, cd, ce, aP, cf, aQ, cg, ch, aR, ci int32
	var cj, ck, aS, S, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var aj, cx, cy, cz, cA, cB, cC, ak, aT, cD, cE, cF, cG, cH, cI, aU int32
	var aV, cJ, aW, al, cK, cL, cM, cN, aX, T, cO, cP, cQ, cR, cS, aY int32
	var cT, cU, cV, cW, l, n, cX, cY, cZ, c0, p, c1, c2, aZ, c3, c4 int32
	var am, c5, c6, c7, c8, c9, da, I, J, db, a0, a1, dc, c, f, dd int32
	var w, de, df, dg, a2, U, an, dh, di, q, dj, a3, dk, a4, dl, a5 int32
	var dm, a6, a7, dn, a8, do, a9, dp, ba, dq, dr, V int32
	var ds, dt int64
	_ = c7
	bb = m.G0
	g = bb - 48
	m.G0 = g
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = l0 + bc
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if ao == 10 {
		goto y
	}
	h = W
	aq = ao
z:
	switch aq&255 - 7 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aU == 10 {
		goto C
	}
	aW = h
	al = aU
D:
	switch al {
	case 0:
		aX = 8510066
		goto n
	default:
	case 2:
		goto E
	case 3:
		goto F
	case 8:
		goto G
	}
	m.StepsLeft = b - 1
	cN = Fn667(m, al)
	a = m.M
	b = m.StepsLeft
	T = cN
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8497988, g)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
H:
	cP = *(*int32)(unsafe.Add(a, _consts[29]))
	if cP == 0 {
		goto d
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cQ&6 == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cR)+8)) = 0
c:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = dr
h:
	m.G0 = g + 48
	m.StepsLeft = b
	return V
b:
	if f&255 != 10 {
		goto I
	}
J:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if dg == 8 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	do = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = do + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+a9))) = dp
	ba = a9
L:
	*(*int32)(unsafe.Add(a, uint32(l0+ba)+8)) = 778
M:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = dq + 28
	goto h
e:
	cX = *(*int32)(unsafe.Add(a, _consts[30]))
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+cY)+12))
	*(*int32)(unsafe.Add(a, uint32(cX+cZ*12)+4)) = P + 1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if c0 == 0 {
		c = l
		f = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if p == 0 {
		goto N
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if c3 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	c7 = Fn4767(m, p, g+44, g+40, g+36)
	a = m.M
	b = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	da = *(*int32)(unsafe.Add(a, uint32(g)+40))
	I = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	J = Fn4978(m, I&-8+24)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	a0 = J + 16
	if I != 0 {
		goto P
	}
Q:
	a1 = l0 + c9
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(a1))) = J
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(I+a0))) = uint8(dc)
	c = l
	f = n
	goto b
i:
	l = j
	n = af
	goto e
R:
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cW + 1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 262
	c = k
	f = z
	goto b
d:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = l1 + cS
	cT = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if cT != 1 {
		V = aY
		goto h
	}
	m.StepsLeft = b - 1
	cU = Fn3293(m, l0, aY)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	V = cU
	goto h
B:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bu == 8762004 {
		goto S
	}
	i = 0
T:
	if i == 0 {
		goto U
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)+68))
	aS = ck + 1
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aS
	S = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if aS == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.StepsLeft = b - 1
	m.T0[cl].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, _consts[29]))
	if cn != 0 {
		goto V
	}
	cq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr != -1 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, _consts[29]))
	if ct == 0 {
		goto d
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cu&6 == 0 {
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cv)+8)) = 0
	goto c
A:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+be)+12))
	m.StepsLeft = b - 1
	r = Fn4532(m, bf, h)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if uint32(ar) < uint32(r) {
		goto W
	}
	Y = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(X)+16))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if bh&4 != 0 {
		goto Y
	}
	K = r
	k = as + r*24
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == Y {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z == 0 {
		goto aa
	}
	bn = *(*int32)(unsafe.Add(a, _consts[30]))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+bo)+12))
	*(*int32)(unsafe.Add(a, uint32(bn+bp*12)+4)) = K + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bq == 0 {
		c = k
		f = z
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + br
	B = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if B == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if bt&64 == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 6
	c = k
	f = z
	goto b
y:
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	h = ap + 8
	aq = bd
	goto z
a:
	m.StepsLeft = b
	return 0
W:
	Y = r
	goto X
Y:
	x = r
	y = as + r<<4
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == Y {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if Z == 0 {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, _consts[30]))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(l0+bj)+12))
	*(*int32)(unsafe.Add(a, uint32(bi+bk*12)+4)) = x + 1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		c = y
		f = Z
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = l0 + bm
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	c = y
	f = Z
	goto b
ad:
	x = x + 1
	y = y + 16
	goto ac
aa:
	K = K + 1
	k = k + 24
	goto Z
ab:
	bs = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	c = k
	f = z
	goto b
S:
	i = au
	goto T
U:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = *(*int32)(unsafe.Add(a, uint32(av)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	m.StepsLeft = b - 1
	d = m.T0[bw].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0+by)+12))
	aw = *(*int32)(unsafe.Add(a, _consts[30]))
	o = aw + C*12
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == d {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if C != ax {
		goto ae
	}
	L = D
af:
	if 4294967293 < uint32(L-1) {
		goto p
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(L)+10)))
	if aA == 255 {
		goto p
	}
	bE = aA - 1
	*(*uint8)(unsafe.Add(a, uint32(L)+10)) = uint8(bE)
p:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aB != 255 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aC) < uint32(s) {
		goto ai
	}
	E = aC
aj:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bG&4 != 0 {
		goto ak
	}
	O = s
	ad = s*24 + 8
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == E {
		ae = E
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+ad))))
	if bK != 0 {
		aD = O
		goto q
	}
	O = O + 1
	ad = ad + 24
	goto al
am:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = bL + aE*24
	P = aE
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(bM) <= uint32(P) {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if af == 0 {
		goto l
	}
	if af == 12 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+24))
	if ch == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if aR == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	ci = Fn4394(m, aQ, aR, 1)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto i
	}
l:
	j = j + 24
	P = P + 1
	goto an
j:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	goto am
ae:
	aa = ax
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == aa {
		m.StepsLeft = b - 1
		Fn4531(m, C)
		a = m.M
		b = m.StepsLeft
		bD = *(*int32)(unsafe.Add(a, uint32(o)))
		L = bD
		goto af
	}
	ab = aw + aa*12
	bz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if d != bz {
		bC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
		aa = bC
		goto ap
	}
	if 4294967293 < uint32(D-1) {
		goto r
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D)+10)))
	if ay == 255 {
		goto r
	}
	bA = ay - 1
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(bA)
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if az != 255 {
		goto aq
	}
ar:
	ds = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ds
	m.StepsLeft = b - 1
	Fn4531(m, C)
	a = m.M
	b = m.StepsLeft
	goto j
aq:
	bB = az + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bB)
	goto ar
ag:
	bF = aB + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bF)
	goto ah
ai:
	E = s
	goto aj
k:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ae
	goto j
q:
	ae = aD
	goto k
ak:
	N = s
	ac = s<<4 | 8
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == E {
		ae = E
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+ac))))
	if bI != 0 {
		aD = N
		goto q
	}
	N = N + 1
	ac = ac + 16
	goto as
ao:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F == 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	bO = *(*int32)(unsafe.Add(a, uint32(j+20)))
	m.StepsLeft = b - 1
	bP = Fn4394(m, bN, bO, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto l
	}
	if F&255 == 10 {
		l = e
		n = F
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	if bR&64 != 0 {
		goto at
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+184))
	aK = *(*int32)(unsafe.Add(a, uint32(b0+(e-t-32)>>2)))
	if aK != 0 {
		H = aK
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)+108))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)+104))
	R = b2
	ah = b1 * 24
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto av
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if b3 != 0 {
		goto aw
	}
ax:
	aN = 24
	R = R + aN
	ah = ah - aN
	goto au
s:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if b5&128 != 0 {
		goto ay
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if cc&33554431 == 0 {
		l = e
		n = F
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 111669149697
	dt = *(*int64)(unsafe.Add(a, uint32(e)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ce
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = dt
	aP = 778
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	m.StepsLeft = b - 1
	Fn3271(m, v+24, H)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	l = e
	n = aP
	goto e
t:
	if ai == 0 {
		l = e
		n = F
		goto e
	}
	H = ai
	goto s
at:
	u = t
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = (e - u - 32) >> 4
	if ag < 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if bS <= ag {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+184))
	aG = *(*int32)(unsafe.Add(a, uint32(bT+ag<<2)))
	if aG == 0 {
		aJ = u
		goto v
	}
	Q = aG
m:
	ai = Q
	goto t
v:
	m.StepsLeft = b - 1
	bY = Fn4370(m, aJ, e)
	a = m.M
	b = m.StepsLeft
	Q = bY
	goto m
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+184))
	aI = *(*int32)(unsafe.Add(a, uint32(bX+(e-G-32)>>2)))
	if aI != 0 {
		Q = aI
		goto m
	}
	aJ = G
	goto v
u:
	aH = 0
	bU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bU < aH {
		Q = aH
		goto m
	}
	m.StepsLeft = b - 1
	G = Fn4373(m, u)
	a = m.M
	b = m.StepsLeft
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(G)+15)))
	if bV&64 != 0 {
		u = G
		goto az
	}
	goto aA
aB:
	ai = aO
	goto t
w:
	goto aB
av:
	aO = 0
	goto w
aw:
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b4 == e-t {
		aO = aM
		goto w
	}
	goto ax
ay:
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b8
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b7
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8620357, g+16)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ca&6 == 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cb)+8)) = 0
	goto c
o:
	cw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b - 1
	aj = m.T0[cw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[29]))
	if cy != 0 {
		goto aC
	}
	if aj == 0 {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cB == 0 {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = l0 + cC
	aT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aT != 0 {
		goto aD
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH
x:
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	c = aj
	f = cI
	goto b
V:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if co&6 == 0 {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cp)+8)) = 0
	goto c
aC:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cz&6 == 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cA)+8)) = 0
	goto c
aD:
	m.StepsLeft = b - 1
	m.T0[aT].(func(*base.Module, int32, int32))(m, i, ak)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, _consts[29]))
	if cE == 0 {
		goto x
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cF&6 == 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cG)+8)) = 0
	goto c
C:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	aW = aV + 8
	al = cJ
	goto D
n:
	T = aX
	goto g
F:
	aX = 8535465
	goto n
E:
	T = 8542427
	goto g
G:
	cK = *(*int32)(unsafe.Add(a, uint32(aW)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	T = cM + 16
	goto g
N:
	c1 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = l0 + c2
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c1
	c = l
	f = n
	goto b
O:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + c4
	*(*int32)(unsafe.Add(a, uint32(am))) = p
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if c5&64 == 0 {
		c6 = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = c6 + 1
		*(*int32)(unsafe.Add(a, uint32(am)+8)) = 262
		c = l
		f = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 6
	c = l
	f = n
	goto b
P:
	base.MemoryCopy(m, a0, da, I)
	goto Q
I:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	w = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dd
	goto J
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = l0 + a2
	if U == c {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = dh + 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if di == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	a3 = dj - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 == 0 {
		goto aE
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if a4 == 26 {
		goto aF
	}
	a6 = q
	a7 = a4
aG:
	if a7&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4630(m, a6)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(U))) = an
	ba = a2
	goto L
aE:
	m.StepsLeft = b - 1
	Fn4646(m, q)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto f
aF:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if dl&2 == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = a5
	a7 = dm
	goto aG
}
func Fn4436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bK, e, i, bL, bM, bN, bO, aH, aI, bP, bQ, R, S, bR, aJ, T int32
	var aK, x, y, bS, aL, bT, bU, aM, U, aN, V, W, bV, bW, s, o int32
	var aO, aP, X, Y, aQ, bX, aR, f, bY, Z, aS, z, aT, aU, aa, bZ int32
	var b0, t, aV, aW, b1, b2, ab, aX, aY, A, aZ, a0, B, a1, ac, a2 int32
	var j, ad, b3, b4, ae, a3, k, a4, C, af, a5, b5, b6, D, E, b7 int32
	var b8, ag, b9, a6, ah, ai, aj, a7, a8, a9, ak, ba, al, ca, p, cb int32
	var cc, bb, cd, ce, cf, bc, cg, ch, ci, bd, cj, ck, cl, be, cm, cn int32
	var F, co, cp, am, u, cq, cr, bf, cs, bg, bh, G, an, ao, bi, ct int32
	var cu, ap, aq, cv, bj, ar, bk, H, I, cw, bl, cx, cy, bm, as, bn int32
	var at, v, cz, cA, q, bo, cB, cC, bp, cD, cE, bq, J, au, K, cF int32
	var cG, cH, cI, L, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, l, cS, cT int32
	var cU, cV, av, cW, br, cX, cY, bs, cZ, aw, bt, c0, c1, ax, ay, c2 int32
	var bu, az, bv, N, O, c3, bw, c4, c5, bx, aA, by, aB, aC, bz, g int32
	var c6, c7, bA, bB, aD, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, r, dk, dl, dm, bC, bD, dn, do, h, dp, dq, dr, bE, bF, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, n, dD, d, dE, dF, bG int32
	var dG, dH, dI, P, aE, dJ, dK, w, dL, dM, dN, Q, dO, bH, dP, dQ int32
	var dR, dS, dT, c int32
	var aF, dU, bI, aG, dV, bJ float64
	_, _, _ = bP, ct, c0
	bK = m.G0
	e = bK - 32
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i != bL {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = bM
	a4 = bN
N:
	if 16 <= k {
		am = k
		goto v
	}
	if k < 0 {
		goto O
	}
	if k == 0 {
		goto h
	}
	p = a4
w:
	if l2 == 2 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(cc)))
	if bb == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	ch = Fn4400(m, p, l1, bb, l0, e+16)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto R
	}
	if l2 == 1 {
		goto S
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if be == 1 {
		F = 0
		goto l
	}
	if be == 10 {
		goto T
	}
	F = 1
l:
	m.StepsLeft = b - 1
	Fn4647(m, e+16)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	c = F
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
m:
	aE = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dJ) < 1073741824 {
		c = aE
		goto b
	}
	if P != 0 {
		goto U
	}
V:
	m.StepsLeft = b - 1
	w = Fn4378(m, l0)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if w == 0 {
		c = aE
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+212))
	if dN == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Q = Fn4396(m, w, l1)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bH&8 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH | 8
	m.StepsLeft = b - 1
	dP = Fn4436(m, w, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR & -9
	c = dP
	goto b
y:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cF&-1073741824 != 1073741824 {
		goto n
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if cG&64 != 0 {
		goto W
	}
	L = l0
X:
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+19)))
	if cK&64 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	cL = Fn4396(m, L, l1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if cN&8 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	cO = Fn4436(m, L, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c = cO
	goto b
i:
	au = 0
	K = J
	goto y
e:
	bo = 1
	if l2 == bo {
		goto Y
	}
	if 0 < l2 {
		c = bo
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bp == 10 {
		goto Z
	}
	bq = bp
aa:
	c = base.B2i32(bq&255 != 1)
	goto b
o:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bi == 0 {
		goto ab
	}
	ap = bi
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aq+(cv|ap)<<2)))
	if bj == -1 {
		goto z
	}
	ar = bj + aq
	bk = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if bk == l1 {
		at = ar
		goto A
	}
	H = ar
	I = bk
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if base.B2i32(I == 0)|base.B2i32(cw != ap) != 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bl != cx {
		goto B
	}
	m.StepsLeft = b - 1
	cy = Fn10583(m, I+16, l1+16, bl)
	a = m.M
	b = m.StepsLeft
	if cy == 0 {
		at = H
		goto A
	}
B:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bm == -1 {
		goto z
	}
	as = bm + aq
	bn = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if bn != l1 {
		H = as
		I = bn
		goto ad
	}
	at = as
A:
	v = at
ae:
	if v == 0 {
		J = an
		goto i
	}
	if l3 == 0 {
		q = v
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cA - v - 2
	q = v
	goto e
p:
	bg = -1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bh == 0 {
		J = bg
		goto i
	}
	G = bh
	an = bg
	ao = l0 + 24
	goto o
q:
	if l3 == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto p
h:
	bf = 0
	cs = *(*int32)(unsafe.Add(a, _consts[29]))
	if cs == bf {
		J = bf
		goto i
	}
	c = 0
	goto b
v:
	u = l0 + am
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if cq != 0 {
		q = u
		goto e
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if cr&1 == 0 {
		au = u
		K = am
		goto y
	}
	P = u
	goto m
u:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bO != 0 {
		goto af
	}
ag:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bV != 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bW != 0 {
		goto h
	}
	goto q
ah:
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	o = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if o&14 == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, _consts[32]))
	if aO == 0 {
		goto ai
	}
	f = aO
aj:
	bY = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if bY == f {
		goto r
	}
	if o&8 != 0 {
		goto ak
	}
al:
	if o&4 != 0 {
		goto am
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(b2)+20))
	if f == 0 {
		goto an
	}
	aX = 1
	if ab == f {
		ac = aX
		goto C
	}
	aY = ab
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if f != A {
		goto ap
	}
	aZ = 0
aq:
	if aZ != 0 {
		aY = A
		goto ao
	}
	if A != 0 {
		ac = aX
		goto C
	}
	a0 = f
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if B != 0 {
		goto as
	}
	a1 = 0
at:
	if a1 != 0 {
		a0 = B
		goto ar
	}
	ac = base.B2i32(B != 0)
C:
	a2 = ac
au:
	if a2 == 0 {
		goto h
	}
	j = s
	ad = o
D:
	if ad&16 != 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if b3 != 0 {
		goto av
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if b4&33554431 != 0 {
		goto aw
	}
	ae = 0
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if l3 != 0 {
		goto ay
	}
az:
	k = a3
	a4 = ae
	goto N
af:
	aH = i + 88
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aI == 0 {
		goto aA
	}
	R = aI
aB:
	S = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(S+(bR|R)<<2)))
	if aJ == -1 {
		goto E
	}
	T = aJ + S
	aK = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if aK == l1 {
		V = T
		goto F
	}
	x = T
	y = aK
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if base.B2i32(y == 0)|base.B2i32(bS != R) != 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aL != bT {
		goto G
	}
	m.StepsLeft = b - 1
	bU = Fn10583(m, y+16, l1+16, aL)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		V = x
		goto F
	}
G:
	aM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aM == -1 {
		goto E
	}
	U = aM + S
	aN = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aN != l1 {
		x = U
		y = aN
		goto aC
	}
	V = U
F:
	W = V
aD:
	if W != 0 {
		goto ah
	}
	goto ag
aA:
	m.StepsLeft = b - 1
	bP = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = bQ
	goto aB
E:
	W = 0
	goto aD
r:
	j = s
	ad = o
	goto D
ai:
	aP = 12716208
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(aP)))
	if X == 0 {
		goto aF
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y != 0 {
		goto aG
	}
aH:
	aP = X + 32
	goto aE
aI:
	f = aR
	goto aj
H:
	goto aI
aF:
	aR = 0
	goto H
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aQ|base.B2i32(bX != 1) != 0 {
		aR = aQ
		goto H
	}
	goto aH
ak:
	Z = 0
	if base.B2i32(f == Z)|base.B2i32(f == i) != 0 {
		t = Z
		goto s
	}
	aS = i
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if f != z {
		goto aK
	}
	aT = 0
aL:
	if aT != 0 {
		aS = z
		goto aJ
	}
	if z == 0 {
		t = Z
		goto s
	}
	m.StepsLeft = b - 1
	aU = Fn4503(m, f+88, l1)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aU)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if bZ&4 == 0 {
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if b0 == f {
		t = aa
		goto s
	}
I:
	t = 0
s:
	if t != 0 {
		goto aM
	}
aN:
	if o&1 != 0 {
		goto r
	}
	goto al
aK:
	aT = z
	goto aL
aM:
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aW = 16
	if base.B2i32(aV&aW == 0)|o&aW != 0 {
		j = t
		ad = aV
		goto D
	}
	goto aN
am:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if b1 != i {
		goto q
	}
	goto h
an:
	a2 = 0
	goto au
ap:
	aZ = A
	goto aq
as:
	a1 = base.B2i32(ab != B)
	goto at
av:
	if l3 == 0 {
		p = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	p = j
	goto w
aw:
	ae = j
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto az
O:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == 0 {
		J = k
		goto i
	}
	af = l0 + 24
	if k == -1 {
		goto aO
	}
	a5 = -2 - k
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(b5*24) <= uint32(a5) {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	D = b6 + a5
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if E == l1 {
		q = D
		goto e
	}
	if E == 0 {
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b7 != b8 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag != b9 {
		goto j
	}
	a6 = 16
	ah = 0
	if ag == ah {
		al = ah
		goto J
	}
	ai = E + a6
	aj = l1 + a6
	a7 = ag
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a8 == a9 {
		goto aQ
	}
	al = a8 - a9
J:
	if al == 0 {
		q = D
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	G = ca
	an = k
	ao = af
	goto o
aO:
	G = C
	an = -1
	ao = af
	goto o
aQ:
	ak = 1
	ba = a7 - ak
	if ba != 0 {
		ai = ai + ak
		aj = aj + ak
		a7 = ba
		goto aP
	}
	al = ah
	goto J
t:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	am = cp
	goto v
P:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if cb&2 != 0 {
		c = 1
		goto b
	}
	goto t
Q:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if cd&2 == 0 {
		goto t
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	bc = 0
	m.StepsLeft = b - 1
	Fn4470(m, bc, 8620489, e)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg == 0 {
		c = bc
		goto b
	}
a:
	m.StepsLeft = b
	return 0
R:
	bd = 0
	cj = *(*int32)(unsafe.Add(a, _consts[29]))
	if cj == bd {
		goto t
	}
	c = bd
	goto b
S:
	m.StepsLeft = b - 1
	ck = Fn4685(m, e+16)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	F = ck
	goto l
T:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+16)))
	F = base.B2i32(cn != 1)
	goto l
ab:
	m.StepsLeft = b - 1
	ct = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = cu
	goto ac
z:
	v = 0
	goto ae
Y:
	m.StepsLeft = b - 1
	cB = Fn4685(m, q)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	c = cB
	goto b
Z:
	cD = *(*int32)(unsafe.Add(a, uint32(q)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+16)))
	bq = cE
	goto aa
n:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+212))
	if cR == 0 {
		P = au
		goto m
	}
	if l2 == 2 {
		c = 0
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn4396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cT&8 != 0 {
		P = au
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cU + 1
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cV | 8
	av = e + 16
	m.StepsLeft = b - 1
	Fn4402(m, l0, l1, av)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	br = Fn4685(m, av)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, av)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if base.B2i32(br == 0)|base.B2i32(l2 != 1) != 0 {
		d = br
		goto c
	}
	if 16 <= K {
		goto aR
	}
	if 0 <= K {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aw == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bt == 0 {
		goto aS
	}
	ax = bt
aT:
	ay = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ay+(c2|ax)<<2)))
	if bu == -1 {
		goto K
	}
	az = bu + ay
	bv = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if bv == l1 {
		aB = az
		goto L
	}
	N = az
	O = bv
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if base.B2i32(O == 0)|base.B2i32(c3 != ax) != 0 {
		goto M
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bw != c4 {
		goto M
	}
	m.StepsLeft = b - 1
	c5 = Fn10583(m, O+16, l1+16, bw)
	a = m.M
	b = m.StepsLeft
	if c5 == 0 {
		aB = N
		goto L
	}
M:
	bx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bx == -1 {
		goto K
	}
	aA = bx + ay
	by = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if by != l1 {
		N = aA
		O = by
		goto aU
	}
	aB = aA
L:
	aC = aB
aV:
	if aC == 0 {
		goto k
	}
	bz = aC
aW:
	g = bz
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch c6 - 3 {
	case 0:
		goto f
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	default:
	}
a5:
	d = 0
c:
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dE & -9
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = dF - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG
	if bG == 0 {
		goto a6
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dH&-1008 != 0 {
		c = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	c = d
	goto b
W:
	m.StepsLeft = b - 1
	cH = Fn4372(m, l0)
	a = m.M
	b = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	L = cI
	goto X
k:
	r = 0
	dk = *(*int32)(unsafe.Add(a, _consts[29]))
	if dk != 0 {
		d = r
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+200))
	if dm == 0 {
		d = r
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if bC&1 != 0 {
		d = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bC | 1
	bD = e + 16
	m.StepsLeft = b - 1
	Fn4403(m, l0, l1, bD)
	a = m.M
	b = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = do & -2
	h = bD
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch dp - 3 {
	case 0:
		goto g
	case 1:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4:
		goto bb
	case 5:
		goto bc
	case 6:
		goto bd
	case 7:
		goto be
	default:
		n = r
	}
d:
	m.StepsLeft = b - 1
	Fn4647(m, e+16)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	d = n
	goto c
aR:
	bs = l0 + K
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if cZ != 0 {
		bz = bs
		goto aW
	}
	goto k
aS:
	m.StepsLeft = b - 1
	c0 = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = c1
	goto aT
K:
	aC = 0
	goto aV
f:
	d = 1
	goto c
aY:
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	d = base.B2i32(dj != 0)
	goto c
a4:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	g = di + 8
	goto aX
a3:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	d = base.B2i32(dh != 0)
	goto c
a2:
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if dd == 17 {
		goto f
	}
	m.StepsLeft = b - 1
	de = Fn4686(m, g)
	a = m.M
	b = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	d = de
	goto c
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+24))
	d = base.B2i32(da != 0)
	goto c
a0:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if 1 < uint32(bB) {
		goto f
	}
	aD = 0
	if bB == aD {
		d = aD
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+16)))
	if c8 == 48 {
		d = aD
		goto c
	}
	goto f
aZ:
	aF = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_ne(aF, aF) != 0 {
		goto bf
	}
	bI = aF
bg:
	if base.F64_ne(bI, float64(0)) != 0 {
		goto f
	}
	goto a5
bf:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(g)))
	bI = dU
	goto bg
bh:
	n = 1
	goto d
g:
	goto bh
be:
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	h = dC + 8
	goto a7
bd:
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	n = base.B2i32(dB != 0)
	goto d
bc:
	dv = *(*int32)(unsafe.Add(a, uint32(h)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if dx == 17 {
		goto g
	}
	m.StepsLeft = b - 1
	dy = Fn4686(m, h)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	n = dy
	goto d
bb:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+24))
	n = base.B2i32(du != 0)
	goto d
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if 1 < uint32(bF) {
		goto g
	}
	if bF == 0 {
		n = r
		goto d
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+16)))
	if ds == 48 {
		n = r
		goto d
	}
	goto g
a9:
	aG = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_ne(aG, aG) != 0 {
		goto bi
	}
	bJ = aG
bj:
	if base.F64_ne(bJ, float64(0)) != 0 {
		goto g
	}
	n = r
	goto d
a8:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	n = base.B2i32(dq != 0)
	goto d
bi:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(h)))
	bJ = dV
	goto bj
a6:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	c = d
	goto b
U:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if dK&4 == 0 {
		c = aE
		goto b
	}
	goto V
x:
	m.StepsLeft = b - 1
	dS = Fn4436(m, w, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	c = dS
	goto b
}
func Fn5147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bH, l, bI, ar, bJ, as, at, au, c, w, n, D, e, E, d, F int32
	var bK, r, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, N int32
	var av, W, X, bY, aw, ax, ay, az, aA, bZ, b0, aB, b1, b2, b3, b4 int32
	var aC, b5, b6, b7, b8, b9, ca, Y, cb, cc, cd, ce, o, z, G, O int32
	var cf, P, cg, ch, ci, Z, Q, cj, ck, aD, A, cl, H, R, aa, aE int32
	var ab, S, ac, aF, aG, aH, aI, cm, j, aJ, ad, ae, cn, co, aK, cp int32
	var aL, aM, aN, aO, af, aP, ag, ah, cq, cr, aQ, cs, aR, aS, aT, aU int32
	var ai, aV, aj, ak, ct, cu, aW, cv, aX, aY, aZ, a0, a1, cw, a2, T int32
	var I, cx, cy, a3, p, x, al, cz, cA, cB, cC, cD, B, cE, cF, U int32
	var cG, cH, cI, cJ, a4, y, s, a5, am, a6, a7, J, a8, a9, q, h int32
	var k, cK, cL, ba, bb, cM, cN, cO, cP, cQ, cR, cS, bc, an, cT, bd int32
	var be, cU, bf, bg, cV, cW, K, bh, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, bi, da, db, dc, dd, de, df, dg, dh, di, bj int32
	var bk, dj, dk, dl, dm, dn, do, dp, dq, dr, bl, bm, ds, bn, bo, dt int32
	var du, dv, dw, dx, dy, bp, dz, dA, bq, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, br, dN, bs, ao, dO, dP, ap, bt, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, bu, en int32
	var eo, f, g, bv, i, L, V, ep, eq, er, bw, es, et, t, eu, C int32
	var ev, bx, ew, ex, by, ey, ez, eA, bz, u, v, eB, eC, bA, bB, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, bC, bD, bE, eN, eO, eP, bF int32
	var aq, bG int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bL, bO, bR, bW, bZ, b3, b6, cK, cM, cO, cR, cY, c1, c3, c8, dc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = df, dh, dj, dl, do, dq, du, dw, dC, dE, dH, dL, dR, dV, dY, d0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d3, d6, d9, ec, ee, eg, ej, el, en, eq, ez, eB, eD, eF, eI, eK
	_ = eO
	bH = m.G0
	l = bH - 32
	m.G0 = l
	m.StepsLeft = a - 1
	Fn6010(m)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ar = 0
	if base.B2i32(l0 == ar)|base.B2i32(l1 == ar) != 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	as = l1
	at = bJ
	au = 0
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = as
	D = at
	E = au
	F = 0
	c = w
	n = D
	e = E
	d = F
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch bK - 1 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	default:
		f = e
		g = d
	case 6:
		goto A
	case 7:
		goto B
	case 8, 12:
		goto C
	}
b:
	if l1 == c {
		goto i
	}
	bv = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bv != 0 {
		w = bv
		E = f
		F = g
		c = w
		e = E
		d = F
		goto j
	}
	i = n
	L = f
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(i)+20))
	ep = *(*int32)(unsafe.Add(b, uint32(i)+4))
	switch ep - 9 {
	case 0, 4:
		goto E
	default:
	}
	if l3 == 0 {
		goto o
	}
	bw = 0
	es = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if es != 0 {
		u = bw
		v = bw
		goto d
	}
	et = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	t = Fn5215(m, et)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if t == 0 {
		goto o
	}
	C = 1
	ev = int32(*(*uint8)(unsafe.Add(b, uint32(t)+10)))
	if ev != 0 {
		u = C
		v = t
		goto d
	}
	bx = *(*int32)(unsafe.Add(b, uint32(i)+16))
	ew = *(*int32)(unsafe.Add(b, uint32(bx)+4))
	switch ew - 3 {
	case 0, 2:
		u = C
		v = t
		goto d
	default:
	}
	ex = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if base.B2i32(bx == ex)&base.B2i32(i != L) != 0 {
		u = C
		v = t
		goto d
	}
	by = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if by == 0 {
		u = C
		v = t
		goto d
	}
	ey = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	if ey == 112 {
		u = C
		v = t
		goto d
	}
	m.StepsLeft = a - 1
	ez = Fn5260(m, l0, 1, 8761975)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	u = C
	v = t
d:
	m.StepsLeft = a - 1
	eB = Fn5260(m, l0, 2, 8680981)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(b, uint32(i)+36))
	if bA == 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(b, uint32(bA)+12))
	if bB == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	eD = Fn5291(m, l0, bB)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eF = Fn5260(m, l0, 1, 8665135)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
p:
	eH = *(*int32)(unsafe.Add(b, uint32(i)+8))
	m.StepsLeft = a - 1
	eI = Fn5291(m, l0, eH)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eK = Fn5260(m, l0, 1, 8664280)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if u == 0 {
		goto e
	}
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(v)+10)))
	if eM != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if bC == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(b, uint32(bC)+4))
	if base.B2i32(V == 0)|(base.B2i32(bD == 3)|base.B2i32(bD == 5)) != 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if bE == 0 {
		goto e
	}
	eN = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if eN == 112 {
		goto e
	}
	m.StepsLeft = a - 1
	eO = Fn5260(m, l0, 1, 8761975)
	b = m.M
	a = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
e:
	if i != L {
		goto F
	}
	bF = 0
G:
	aq = bF
H:
	if l1 == i {
		goto i
	}
	bG = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if bG == 0 {
		i = V
		L = aq
		goto D
	}
	as = bG
	at = V
	au = aq
	goto u
a:
	m.StepsLeft = a
	return
i:
	m.G0 = l + 32
	m.StepsLeft = a
	return
y:
	bu = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if bu == 0 {
		f = e
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	en = Fn5291(m, l0, bu)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	f = e
	g = d
	goto b
z:
	m.StepsLeft = a - 1
	eg = Fn5260(m, l0, 1, 8707933)
	b = m.M
	a = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	ej = Fn5291(m, l0, ei)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	el = Fn5260(m, l0, 1, 8664704)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	f = e
	g = d
	goto b
A:
	d2 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d2 == 0 {
		f = e
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	d3 = Fn5260(m, l0, 2, 8648525)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	d6 = Fn5291(m, l0, d5)
	b = m.M
	a = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if d8 != 0 {
		goto I
	}
J:
	m.StepsLeft = a - 1
	ee = Fn5260(m, l0, 1, 8664280)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	f = e
	g = d
	goto b
B:
	dU = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if dU == 0 {
		f = e
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	dV = Fn5260(m, l0, 4, 8686453)
	b = m.M
	a = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	dX = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	dY = Fn5291(m, l0, dX)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d0 = Fn5260(m, l0, 3, 8664082)
	b = m.M
	a = m.StepsLeft
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	f = e
	g = d
	goto b
x:
	ap = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if ap == 0 {
		f = e
		g = d
		goto b
	}
	bt = 0
	dQ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if base.B2i32(d == bt)&base.B2i32(dQ != 10465357) == bt {
		goto K
	}
	m.StepsLeft = a - 1
	Fn5259(m, l0, ap, -1, 4)
	b = m.M
	a = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	f = e
	g = 0
	goto b
w:
	m.StepsLeft = a - 1
	Fn5148(m, l0, c)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	f = e
	g = d
	goto b
v:
	b8 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if b8 == n {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if b9 == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn5147(m, l0, c, l2, l3)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f = e
	g = d
	goto b
C:
	r = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if r != 0 {
		goto L
	}
M:
	aC = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aC != 0 {
		goto N
	}
	m.StepsLeft = a - 1
	b6 = Fn5260(m, l0, 1, 8761975)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	f = e
	g = d
	goto b
L:
	m.StepsLeft = a - 1
	bL = Fn5260(m, l0, 10, 8722844)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(b, uint32(r)+8))
	m.StepsLeft = a - 1
	bO = Fn5291(m, l0, bN)
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(r)+52))
	if bQ != 0 {
		goto O
	}
	N = *(*int32)(unsafe.Add(b, uint32(r)+56))
	if N == 0 {
		goto k
	}
	av = 8427133
	if N != av {
		goto P
	}
Q:
	az = 0
R:
	aA = az
S:
	if aA == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	bZ = Fn5260(m, l0, 8, 8722595)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aB = r + 56
T:
	b1 = *(*int32)(unsafe.Add(b, uint32(aB)))
	m.StepsLeft = a - 1
	Fn5292(m, l0, b1)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
k:
	m.StepsLeft = a - 1
	b3 = Fn5260(m, l0, 2, 8753962)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto M
O:
	m.StepsLeft = a - 1
	bR = Fn5260(m, l0, 8, 8723008)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(b, uint32(r)+52))
	m.StepsLeft = a - 1
	Fn5292(m, l0, bT)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(b, uint32(r)+56))
	if bV == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	bW = Fn5260(m, l0, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aB = r + 56
	goto T
P:
	if N == 0 {
		goto U
	}
	W = N
	X = av
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	ax = bY - aw
	if ax != 0 {
		az = ax
		goto R
	}
	ay = 1
	if aw != 0 {
		W = W + ay
		X = X + ay
		goto V
	}
	goto Q
U:
	aA = -1
	goto S
N:
	b5 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if b5 == n {
		w = aC
		D = c
		c = w
		n = D
		goto j
	}
	f = e
	g = d
	goto b
q:
	Y = 0
	cb = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if cb == Y {
		goto W
	}
	o = Y
X:
	z = 1
	if l2 == 0 {
		q = Y
		h = e
		k = z
		goto c
	}
	G = l + 12
	O = 0
	cf = m.G0
	P = cf - 16
	m.G0 = P
	cg = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if cg != 1 {
		j = O
		goto h
	}
	ch = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	ci = Fn5028(m, ch, 8609020)
	b = m.M
	a = m.StepsLeft
	if ci != 0 {
		j = O
		goto h
	}
	m.StepsLeft = a - 1
	Z = Fn5145(m, c, P+12)
	b = m.M
	a = m.StepsLeft
	if Z == 0 {
		j = O
		goto h
	}
	Q = *(*int32)(unsafe.Add(b, uint32(Z)+12))
	if Q == 0 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	if cj != 3 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(b, uint32(Q)+24))
	if ck != 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(b, uint32(Q)+40))
	if aD != 0 {
		A = aD
		goto Y
	}
l:
	A = 8762000
Y:
	cl = *(*int32)(unsafe.Add(b, uint32(P)+12))
	if cl == 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	cm = Fn5143(m, A, l+20)
	b = m.M
	a = m.StepsLeft
	if cm == 0 {
		j = O
		goto h
	}
aa:
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = A
	*(*int32)(unsafe.Add(b, uint32(G))) = Z
	j = 1
h:
	m.G0 = P + 16
	aJ = 8635465
	if l2 != aJ {
		goto ab
	}
ac:
	aN = 0
ad:
	aO = aN
ae:
	if aO == 0 {
		q = j
		h = e
		k = z
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aP = 8602613
	if af != aP {
		goto af
	}
ag:
	aT = 0
ah:
	aU = aT
ai:
	if aU|base.B2i32(n == 0) != 0 {
		q = j
		h = e
		k = z
		goto c
	}
	ai = *(*int32)(unsafe.Add(b, uint32(n)+8))
	aV = 8509412
	if ai != aV {
		goto aj
	}
ak:
	aZ = 0
al:
	a0 = aZ
am:
	if a0 != 0 {
		q = j
		h = e
		k = z
		goto c
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(n)+20))
	if a1 == 0 {
		q = j
		h = e
		k = z
		goto c
	}
	cw = *(*int32)(unsafe.Add(b, uint32(a1)+20))
	if cw|e != 0 {
		q = j
		h = e
		k = z
		goto c
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if a2 == 0 {
		goto an
	}
	T = a2
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 0
	cx = *(*int32)(unsafe.Add(b, uint32(T)+8))
	m.StepsLeft = a - 1
	cy = Fn5028(m, cx, 8609020)
	b = m.M
	a = m.StepsLeft
	if cy != 0 {
		J = I
		goto m
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(T)+44))
	if a3 == 0 {
		J = I
		goto m
	}
	p = a3
	x = I
	al = I
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cz = *(*int32)(unsafe.Add(b, uint32(p)+36))
	if cz != 0 {
		y = x
		s = al
		goto f
	}
	cA = *(*int32)(unsafe.Add(b, uint32(p)+8))
	m.StepsLeft = a - 1
	cB = Fn5028(m, cA, 8421909)
	b = m.M
	a = m.StepsLeft
	if cB == 0 {
		goto aq
	}
	cC = *(*int32)(unsafe.Add(b, uint32(p)+8))
	m.StepsLeft = a - 1
	cD = Fn5028(m, cC, 8412904)
	b = m.M
	a = m.StepsLeft
	if cD != 0 {
		goto ar
	}
	B = p
as:
	cE = *(*int32)(unsafe.Add(b, uint32(p)+8))
	m.StepsLeft = a - 1
	cF = Fn5028(m, cE, 8401395)
	b = m.M
	a = m.StepsLeft
	if cF != 0 {
		y = x
		s = B
		goto f
	}
	U = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if U == 0 {
		y = x
		s = B
		goto f
	}
	cG = *(*int32)(unsafe.Add(b, uint32(U)+4))
	if cG != 3 {
		y = x
		s = B
		goto f
	}
	cH = *(*int32)(unsafe.Add(b, uint32(U)+24))
	if cH != 0 {
		y = x
		s = B
		goto f
	}
	cI = *(*int32)(unsafe.Add(b, uint32(U)+40))
	m.StepsLeft = a - 1
	cJ = Fn5028(m, cI, 8549171)
	b = m.M
	a = m.StepsLeft
	if cJ != 0 {
		goto at
	}
	a4 = 1
au:
	y = a4
	s = B
f:
	a5 = *(*int32)(unsafe.Add(b, uint32(p)+24))
	if a5 != 0 {
		p = a5
		x = y
		al = s
		goto ap
	}
	am = 0
	if base.B2i32(y == am)|base.B2i32(s == am) != 0 {
		J = am
		goto m
	}
	a6 = 1
	a7 = s
av:
	*(*int32)(unsafe.Add(b, uint32(l+8))) = a6
	J = a7
m:
	a8 = base.B2i32(J != 0)
	if J != 0 {
		q = j
		h = I
		k = a8
		goto c
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(T)+24))
	if a9 != 0 {
		T = a9
		goto ao
	}
	q = j
	h = c
	k = a8
c:
	m.StepsLeft = a - 1
	cK = Fn5260(m, l0, 1, 8664608)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if ba == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(b, uint32(ba)+12))
	if bb == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	cM = Fn5291(m, l0, bb)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cO = Fn5260(m, l0, 1, 8665135)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
r:
	cQ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	cR = Fn5291(m, l0, cQ)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if bc != 0 {
		goto aw
	}
ax:
	be = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if be != 0 {
		goto ay
	}
az:
	if o != 0 {
		goto aA
	}
aB:
	db = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if db != 0 {
		goto aC
	}
	if k == 0 {
		goto aD
	}
	m.StepsLeft = a - 1
	dh = Fn5260(m, l0, 3, 8680980)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
aE:
	bj = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bj == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(b, uint32(bj)+12))
	if bk == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	dj = Fn5291(m, l0, bk)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dl = Fn5260(m, l0, 1, 8665135)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
s:
	dn = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	do = Fn5291(m, l0, dn)
	b = m.M
	a = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
aF:
	m.StepsLeft = a - 1
	dq = Fn5260(m, l0, 1, 8664280)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bl = 0
	if base.B2i32(l3 == bl)|base.B2i32(o == bl) != 0 {
		f = h
		g = d
		goto b
	}
	bm = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bm == 0 {
		f = h
		g = d
		goto b
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(o)+10)))
	if ds != 0 {
		f = h
		g = d
		goto b
	}
	bn = *(*int32)(unsafe.Add(b, uint32(bm)+4))
	if base.B2i32(n == 0)|(base.B2i32(bn == 3)|base.B2i32(bn == 5)) != 0 {
		f = h
		g = d
		goto b
	}
	bo = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if bo == 0 {
		f = h
		g = d
		goto b
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	if dt == 112 {
		f = h
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	du = Fn5260(m, l0, 1, 8761975)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	f = h
	g = d
	goto b
W:
	cc = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	cd = Fn5215(m, cc)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	o = cd
	goto X
Z:
	m.StepsLeft = a - 1
	H = Fn10596(m, A)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto aG
	}
	R = 0
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(R+A))))
	if base.B2i32(aa != 32)&(base.B2i32(aa == 11)|base.B2i32(uint32((aa-14)&255) < 251)) != 0 {
		ab = R
		goto aI
	}
	aE = R + 1
	if H != aE {
		R = aE
		goto aH
	}
	ab = H
aI:
	S = H
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(S+(A-1)))))
	if base.B2i32(ac != 32)&(base.B2i32(ac == 11)|base.B2i32(uint32((ac-14)&255) < 251)) != 0 {
		aH = ab
		aI = S
		goto aK
	}
	aF = S - 1
	if aF != 0 {
		S = aF
		goto aJ
	}
	aG = ab
aL:
	aH = aG
	aI = 0
aK:
	*(*int32)(unsafe.Add(b, uint32(G)+16)) = H
	*(*int32)(unsafe.Add(b, uint32(G)+12)) = aI
	*(*int32)(unsafe.Add(b, uint32(G)+8)) = aH
	goto aa
aG:
	aG = 0
	goto aL
ab:
	if l2 == 0 {
		goto aM
	}
	ad = l2
	ae = aJ
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	co = int32(*(*uint8)(unsafe.Add(b, uint32(cn)+uint32(_consts[33]))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+uint32(_consts[33]))))
	aL = co - cp
	if aL != 0 {
		aN = aL
		goto ad
	}
	aM = 1
	if aK != 0 {
		ad = ad + aM
		ae = ae + aM
		goto aN
	}
	goto ac
aM:
	aO = -1
	goto ae
af:
	if af == 0 {
		goto aO
	}
	ag = af
	ah = aP
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(cq)+uint32(_consts[33]))))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(aQ)+uint32(_consts[33]))))
	aR = cr - cs
	if aR != 0 {
		aT = aR
		goto ah
	}
	aS = 1
	if aQ != 0 {
		ag = ag + aS
		ah = ah + aS
		goto aP
	}
	goto ag
aO:
	aU = -1
	goto ai
aj:
	if ai == 0 {
		goto aQ
	}
	aj = ai
	ak = aV
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(ct)+uint32(_consts[33]))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(aW)+uint32(_consts[33]))))
	aX = cu - cv
	if aX != 0 {
		aZ = aX
		goto al
	}
	aY = 1
	if aW != 0 {
		aj = aj + aY
		ak = ak + aY
		goto aR
	}
	goto ak
aQ:
	a0 = -1
	goto am
an:
	q = j
	h = c
	k = 0
	goto c
aq:
	a6 = 0
	a7 = p
	goto av
ar:
	B = al
	goto as
at:
	a4 = x
	goto au
aw:
	an = bc
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5294(m, l0, an, 0)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(b, uint32(an)))
	if bd != 0 {
		an = bd
		goto aS
	}
	goto ax
ay:
	cU = *(*int32)(unsafe.Add(b, uint32(l)+28))
	bf = *(*int32)(unsafe.Add(b, uint32(l)+24))
	bg = *(*int32)(unsafe.Add(b, uint32(l)+16))
	cV = *(*int32)(unsafe.Add(b, uint32(l)+20))
	cW = *(*int32)(unsafe.Add(b, uint32(l)+12))
	K = be
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == cW {
		goto aU
	}
	bh = 0
aV:
	if bh == 0 {
		goto aW
	}
	m.StepsLeft = a - 1
	cY = Fn5260(m, l0, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(K)+8))
	m.StepsLeft = a - 1
	c1 = Fn5291(m, l0, c0)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c3 = Fn5260(m, l0, 2, 8716243)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5259(m, l0, bg, cV, 5)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5259(m, l0, l2, -1, 5)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5259(m, l0, bf+bg, cU-bf, 5)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c8 = Fn5260(m, l0, 1, 8718297)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
aX:
	bi = *(*int32)(unsafe.Add(b, uint32(K)+24))
	if bi != 0 {
		K = bi
		goto aT
	}
	goto az
aU:
	bh = q
	goto aV
aW:
	m.StepsLeft = a - 1
	Fn5148(m, l0, K)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aX
aC:
	m.StepsLeft = a - 1
	dw = Fn5260(m, l0, 1, 8664280)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if l3 != 0 {
		goto aY
	}
aZ:
	if k != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	dE = Fn5260(m, l0, 15, 8716044)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5259(m, l0, l2, -1, 5)
	b = m.M
	a = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dH = Fn5260(m, l0, 2, 8664279)
	b = m.M
	a = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if l3 == 0 {
		goto n
	}
	dJ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	dK = *(*int32)(unsafe.Add(b, uint32(dJ)+4))
	switch dK - 3 {
	case 0, 2:
		goto n
	default:
	}
	m.StepsLeft = a - 1
	dL = Fn5260(m, l0, 1, 8761975)
	b = m.M
	a = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
n:
	if o == 0 {
		ao = d
		goto t
	}
g:
	br = 1
	dN = *(*int32)(unsafe.Add(b, uint32(o)+36))
	if br < dN {
		goto a0
	}
	bs = d
a1:
	ao = bs
t:
	dO = *(*int32)(unsafe.Add(b, uint32(c)+12))
	w = dO
	D = c
	E = h
	F = ao
	c = w
	n = D
	e = E
	d = F
	goto j
aA:
	da = int32(*(*uint8)(unsafe.Add(b, uint32(o)+7)))
	if da != 0 {
		goto aF
	}
	goto aB
aD:
	m.StepsLeft = a - 1
	dc = Fn5260(m, l0, 16, 8716043)
	b = m.M
	a = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5259(m, l0, l2, -1, 5)
	b = m.M
	a = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	df = Fn5260(m, l0, 4, 8680979)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aE
aY:
	if k != 0 {
		goto a2
	}
a3:
	m.StepsLeft = a - 1
	dC = Fn5260(m, l0, 1, 8761975)
	b = m.M
	a = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aZ
a2:
	if o == 0 {
		ao = d
		goto t
	}
	dy = int32(*(*uint8)(unsafe.Add(b, uint32(o)+10)))
	if dy != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(b, uint32(c)+12))
	dz = *(*int32)(unsafe.Add(b, uint32(bp)+4))
	switch dz - 3 {
	case 0, 2:
		goto g
	default:
	}
	dA = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if bp == dA {
		goto g
	}
	bq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if bq == 0 {
		goto g
	}
	dB = int32(*(*uint8)(unsafe.Add(b, uint32(bq))))
	if dB == 112 {
		goto g
	}
	goto a3
a0:
	bs = br
	goto a1
K:
	m.StepsLeft = a - 1
	dR = Fn5291(m, l0, ap)
	b = m.M
	a = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	f = e
	g = d
	goto b
I:
	m.StepsLeft = a - 1
	d9 = Fn5260(m, l0, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	ec = Fn5291(m, l0, eb)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto J
E:
	m.StepsLeft = a - 1
	eq = Fn5260(m, l0, 1, 8761975)
	b = m.M
	a = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aq = L
	goto H
o:
	bz = 0
	u = bz
	v = bz
	goto d
F:
	bF = L
	goto G
}
func Fn5195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, dA, F, bI, dB, R, bJ, dC, bK, l, g, t, dD, f, j, dE int32
	var bL, bM, dF, bN, ax, dG, B, bO, bP, S, T, U, dH, V, dI, bQ int32
	var bR, bS, bT, bU, bV, bW, ay, az, bX, bY, bZ, b0, W, aA, b1, b2 int32
	var b3, b4, aB, aC, b5, b6, aD, aE, aF, b7, b8, aG, aH, aI, b9, dJ int32
	var dK, dL, q, dM, dN, dO, dP, dQ, dR, dS, dT, G, X, Y, dU, Z int32
	var dV, ca, cb, cc, cd, ce, cf, cg, aJ, aK, ch, ci, cj, ck, aa, aL int32
	var cl, cm, cn, co, aM, aN, cp, cq, aO, aP, aQ, cr, cs, aR, aS, aT int32
	var ct, dW, dX, dY, u, dZ, d0, aU, d1, d2, cu, d3, d4, d5, e, d6 int32
	var cv, d7, d8, d9, cw, ea, eb, ec, h, ed, ee, cx, ef, eg, aV, eh int32
	var ei, ej, cy, ek, el, em, ab, en, ac, cz, eo, ep, d, eq, er, C int32
	var aW, es, k, aX, et, c, eu, aY, ev, cA, D, o, ew, aZ, ex, cB int32
	var i, v, w, ey, a0, a1, a2, cC, ez, cD, H, a3, eA, a4, a5, a6 int32
	var cE, eB, cF, I, ad, eC, a7, ae, eD, eE, cG, eF, eG, a8, eH, a9 int32
	var ba, bb, cH, eI, cI, J, eJ, bc, eK, bd, be, bf, cJ, eL, cK, K int32
	var af, eM, bg, ag, eN, eO, cL, eP, eQ, L, cM, n, cN, r, eR, p int32
	var eS, eT, eU, eV, bh, eW, eX, eY, N, eZ, cO, ah, ai, aj, e0, ak int32
	var e1, cP, cQ, cR, cS, cT, cU, cV, bi, bj, cW, cX, cY, cZ, al, bk int32
	var c0, c1, c2, c3, bl, bm, c4, c5, bn, bo, bp, c6, c7, bq, br, bs int32
	var c8, e2, e3, e4, x, am, an, bt, bu, c9, e5, da, O, e6, db, ao int32
	var e7, e8, s, dc, ap, aq, ar, e9, as, fa, dd, de, df, dg, dh, di int32
	var dj, bv, bw, dk, dl, dm, dn, at, bx, do, dp, dq, dr, by, bz, ds int32
	var dt, bA, bB, bC, du, dv, bD, bE, bF, dw, fb, fc, fd, y, au, av int32
	var bG, bH, dx, fe, dy, P, ff, dz, aw, fg, fh, Q, fi, fj, fk, z int32
	var fl int32
	var A int64
	_, _, _, _, _, _, _, _ = d1, es, eD, eF, eN, eP, e7, fg
	E = 0
	dA = m.G0
	F = dA - 16
	m.G0 = F
	if l0 == E {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bI == 0 {
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch dB - 1 {
	case 0:
		bK = 44
		goto w
	case 1:
		goto G
	default:
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	bJ = 1
	m.StepsLeft = b - 1
	Fn6015(m, l0, bJ, bJ, 3, l1, R, R, R, 8729417, F)
	a = m.M
	b = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
c:
	m.G0 = F + 16
	m.StepsLeft = b
	return
w:
	l = l0 + 108
	g = *(*int32)(unsafe.Add(a, uint32(bK+bI)))
	t = 0
	dD = m.G0
	f = dD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	if base.B2i32(g == t)|base.B2i32(l1 == t) != 0 {
		d = t
		goto g
	}
	switch l2 - 1 {
	case 0, 1:
		goto H
	case 2, 3:
		goto I
	default:
		d = t
	}
g:
	m.G0 = f + 16
	if d == 0 {
		goto J
	}
K:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if eq == 0 {
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if er == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)+44))
	es = base.B2i32(aW == 0)
	if aW == 0 {
		goto c
	}
	k = l0 + 108
	aX = 0
	et = m.G0
	c = et - 96
	m.G0 = c
	if C == aX {
		z = aX
		goto d
	}
	if aW == 0 {
		goto L
	}
M:
	if d == 0 {
		goto N
	}
	aY = 1
	ev = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ev != 3 {
		r = aY
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cA == 0 {
		r = aY
		goto h
	}
	D = aY
	o = cA
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if ew != 4 {
		r = D
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aZ == 0 {
		r = D
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ex != 2 {
		n = D
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cB == 0 {
		n = D
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	v = D
	w = cB
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)))
	if ey == 2 {
		goto Q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if a8 == 0 {
		n = v
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eH != 2 {
		n = v
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if a9 == i {
		goto R
	}
	if a9 == 0 {
		goto S
	}
	if i == 0 {
		goto T
	}
	ba = a9
	bb = i
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cH != eI {
		goto V
	}
	cI = 1
	if cH != 0 {
		ba = ba + cI
		bb = bb + cI
		goto U
	}
	J = 1
i:
	if J == 0 {
		L = v
		goto r
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(eJ)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eK)+24))
	if bc == bd {
		goto W
	}
	if bc == 0 {
		goto X
	}
	if bd == 0 {
		goto Y
	}
	be = bc
	bf = bd
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cJ != eL {
		goto aa
	}
	cK = 1
	if cJ != 0 {
		be = be + cK
		bf = bf + cK
		goto Z
	}
	K = 1
j:
	if K == 0 {
		L = v
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(eM)+24))
	if bg == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = af
	cL = 0
	m.StepsLeft = b - 1
	eP = Fn5330(m, k, d, 503, 2, af, bg, i, cL, 8732052, c+80)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	L = cL
r:
	cM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cM != 0 {
		v = L
		w = cM
		goto P
	}
	n = L
b:
	cN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cN != 0 {
		D = n
		o = cN
		goto O
	}
	r = n
h:
	eR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	p = Fn5385(m, eR, c+92)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if p == 0 {
		goto ac
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if cO == 0 {
		s = r
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(cO)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aj = 0
	e0 = m.G0
	ak = e0 - 16
	m.G0 = ak
	if base.B2i32(ah == aj)|base.B2i32(p == aj) != 0 {
		x = aj
		goto s
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if e1 == 0 {
		x = aj
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	cQ = base.I32_rotl(cP, int32(15))
	cR = cP ^ 15104
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cS != 0 {
		goto ad
	}
	cY = cQ
	cZ = cR
ae:
	al = cZ * 9
	bk = base.I32_rotl(cY+al, int32(7)) * 5
	if ai == 0 {
		bn = bk
		bo = al
		goto x
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if c0 == 0 {
		bn = bk
		bo = al
		goto x
	}
	c1 = c0
	c2 = bk
	c3 = al
	bl = ai + 1
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = (c3 + c1&255) * 9
	c4 = base.I32_rotl(bm+c2, int32(7)) * 5
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if c5 != 0 {
		c1 = c5
		c2 = c4
		c3 = bm
		bl = bl + 1
		goto af
	}
	bn = c4
	bo = bm
x:
	bp = 0
	c6 = bo * 9
	c7 = 5
	bq = base.I32_rotl(bn+c6, int32(7)) * c7
	br = bq ^ c6 + base.I32_rotl(bq, int32(14))
	bs = br ^ bq + base.I32_rotl(br, int32(26))
	c8 = bs ^ br + base.I32_rotl(bs, c7)
	m.StepsLeft = b - 1
	e2 = Fn5107(m, ah, p, ai, bp, c8^bs+base.I32_rotl(c8, int32(24)), ak+12)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if e3 == bp {
		x = bp
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e2)+16))
	x = e4
s:
	m.G0 = ak + 16
	if base.B2i32(x == 0)|base.B2i32(d == x) != 0 {
		s = r
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)+48))
	an = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if am != an {
		goto ag
	}
ah:
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if e6 == 0 {
		s = r
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = db
	ao = 0
	m.StepsLeft = b - 1
	e7 = Fn5330(m, k, d, 509, 2, db, ao, ao, ao, 8733343, c+16)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	s = ao
k:
	dc = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if dc == 0 {
		Q = s
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(dc)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ar = 0
	e9 = m.G0
	as = e9 - 16
	m.G0 = as
	if base.B2i32(ap == ar)|base.B2i32(p == ar) != 0 {
		y = ar
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if fa == 0 {
		y = ar
		goto t
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	de = base.I32_rotl(dd, int32(15))
	df = dd ^ 15104
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dg != 0 {
		goto ai
	}
	dm = de
	dn = df
aj:
	at = dn * 9
	bx = base.I32_rotl(dm+at, int32(7)) * 5
	if aq == 0 {
		bA = bx
		bB = at
		goto y
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if do == 0 {
		bA = bx
		bB = at
		goto y
	}
	dp = do
	dq = bx
	dr = at
	by = aq + 1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = (dr + dp&255) * 9
	ds = base.I32_rotl(bz+dq, int32(7)) * 5
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dt != 0 {
		dp = dt
		dq = ds
		dr = bz
		by = by + 1
		goto ak
	}
	bA = ds
	bB = bz
y:
	bC = 0
	du = bB * 9
	dv = 5
	bD = base.I32_rotl(bA+du, int32(7)) * dv
	bE = bD ^ du + base.I32_rotl(bD, int32(14))
	bF = bE ^ bD + base.I32_rotl(bE, int32(26))
	dw = bF ^ bE + base.I32_rotl(bF, dv)
	m.StepsLeft = b - 1
	fb = Fn5107(m, ap, p, aq, bC, dw^bF+base.I32_rotl(dw, int32(24)), as+12)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if fc == bC {
		y = bC
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+16))
	y = fd
t:
	m.G0 = as + 16
	if base.B2i32(y == 0)|base.B2i32(d == y) != 0 {
		Q = s
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)+48))
	av = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if au != av {
		goto al
	}
am:
	ff = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if ff == 0 {
		Q = s
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	aw = 0
	m.StepsLeft = b - 1
	fg = Fn5330(m, k, d, 509, 2, dz, aw, aw, aw, 8733343, c)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Q = aw
l:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fj = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[fj].(func(*base.Module, int32))(m, fi)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	z = Q
d:
	m.G0 = c + 96
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = fl & z
	goto c
G:
	bK = 48
	goto w
a:
	m.StepsLeft = b
	return
z:
	m.StepsLeft = b - 1
	j = Fn5385(m, l1, f+12)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if bL == 0 {
		goto an
	}
	B = bL
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bO == 0 {
		G = E
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+44))
	if bP == 0 {
		G = E
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = 0
	dH = m.G0
	V = dH - 16
	m.G0 = V
	if base.B2i32(S == U)|base.B2i32(j == U) != 0 {
		q = U
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if dI == 0 {
		q = U
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bR = base.I32_rotl(bQ, int32(15))
	bS = bQ ^ 15104
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bT != 0 {
		goto ap
	}
	bZ = bR
	b0 = bS
aq:
	W = b0 * 9
	aA = base.I32_rotl(bZ+W, int32(7)) * 5
	if T == 0 {
		aD = aA
		aE = W
		goto A
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b1 == 0 {
		aD = aA
		aE = W
		goto A
	}
	b2 = b1
	b3 = aA
	b4 = W
	aB = T + 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = (b4 + b2&255) * 9
	b5 = base.I32_rotl(aC+b3, int32(7)) * 5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if b6 != 0 {
		b2 = b6
		b3 = b5
		b4 = aC
		aB = aB + 1
		goto ar
	}
	aD = b5
	aE = aC
A:
	aF = 0
	b7 = aE * 9
	b8 = 5
	aG = base.I32_rotl(aD+b7, int32(7)) * b8
	aH = aG ^ b7 + base.I32_rotl(aG, int32(14))
	aI = aH ^ aG + base.I32_rotl(aH, int32(26))
	b9 = aI ^ aH + base.I32_rotl(aI, b8)
	m.StepsLeft = b - 1
	dJ = Fn5107(m, S, j, T, aF, b9^aI+base.I32_rotl(b9, int32(24)), V+12)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if dK == aF {
		q = aF
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	q = dL
u:
	m.G0 = V + 16
	if q == 0 {
		G = E
		goto m
	}
	dM = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if dM != 0 {
		G = E
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)+44))
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn5122(m, dQ, j, dR)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5334(m, q)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	G = dN
m:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = 0
	dU = m.G0
	Z = dU - 16
	m.G0 = Z
	if base.B2i32(B == Y)|base.B2i32(j == Y) != 0 {
		u = Y
		goto v
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dV == 0 {
		u = Y
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cb = base.I32_rotl(ca, int32(15))
	cc = ca ^ 15104
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cd != 0 {
		goto as
	}
	cj = cb
	ck = cc
at:
	aa = ck * 9
	aL = base.I32_rotl(cj+aa, int32(7)) * 5
	if X == 0 {
		aO = aL
		aP = aa
		goto B
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cl == 0 {
		aO = aL
		aP = aa
		goto B
	}
	cm = cl
	cn = aL
	co = aa
	aM = X + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = (co + cm&255) * 9
	cp = base.I32_rotl(aN+cn, int32(7)) * 5
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cq != 0 {
		cm = cq
		cn = cp
		co = aN
		aM = aM + 1
		goto au
	}
	aO = cp
	aP = aN
B:
	aQ = 0
	cr = aP * 9
	cs = 5
	aR = base.I32_rotl(aO+cr, int32(7)) * cs
	aS = aR ^ cr + base.I32_rotl(aR, int32(14))
	aT = aS ^ aR + base.I32_rotl(aS, int32(26))
	ct = aT ^ aS + base.I32_rotl(aT, cs)
	m.StepsLeft = b - 1
	dW = Fn5107(m, B, j, X, aQ, ct^aT+base.I32_rotl(ct, int32(24)), Z+12)
	a = m.M
	b = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if dX == aQ {
		u = aQ
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	u = dY
v:
	m.G0 = Z + 16
	if u != 0 {
		goto av
	}
	d5 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	e = m.T0[d5].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 15
	m.StepsLeft = b - 1
	cv = Fn5022(m, j)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cv
	if cv == 0 {
		goto aw
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cw
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	m.StepsLeft = b - 1
	ea = Fn5108(m, B, j, cw, e)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea <= 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = G
	h = e
C:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = l2
	if l3 == 0 {
		goto D
	}
	if l == 0 {
		goto E
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if ed&2 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = l3
D:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g
	eg = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = eg
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aV == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	ac = h
F:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cz == 0 {
		d = ac
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32))(m, cz)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	d = ac
	goto g
I:
	if l3 == 0 {
		d = t
		goto g
	}
	goto z
H:
	if l3 == 0 {
		goto z
	}
	d = t
	goto g
f:
	ac = 0
	goto F
e:
	if l != 0 {
		goto az
	}
	ab = 0
	m.StepsLeft = b - 1
	Fn5484(m, ab, ab, ab, 23, ab)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto f
an:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bM != 0 {
		goto aA
	}
	bN = 0
aB:
	m.StepsLeft = b - 1
	ax = Fn5101(m, 0, bN)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if ax == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = ax
	B = ax
	goto ao
aA:
	dF = *(*int32)(unsafe.Add(a, uint32(bM)+80))
	bN = dF
	goto aB
ap:
	bU = bT
	bV = bR
	bW = bS
	ay = j + 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = (bW + bU&255) * 9
	bX = base.I32_rotl(az+bV, int32(7)) * 5
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bY != 0 {
		bU = bY
		bV = bX
		bW = az
		ay = ay + 1
		goto aC
	}
	bZ = bX
	b0 = az
	goto aq
as:
	ce = cd
	cf = cb
	cg = cc
	aJ = j + 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = (cg + ce&255) * 9
	ch = base.I32_rotl(aK+cf, int32(7)) * 5
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if ci != 0 {
		ce = ci
		cf = ch
		cg = aK
		aJ = aJ + 1
		goto aD
	}
	cj = ch
	ck = aK
	goto at
av:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if dZ != 0 {
		goto aE
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cu == 0 {
		h = u
		goto C
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[d3].(func(*base.Module, int32))(m, cu)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	h = u
	goto C
aE:
	if l == 0 {
		goto f
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if d0&4 == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	aU = 0
	m.StepsLeft = b - 1
	d1 = Fn5330(m, l, g, 509, 2, l1, aU, aU, aU, 8733343, f)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto f
aw:
	d8 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[d8].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto e
ax:
	m.StepsLeft = b - 1
	Fn5334(m, e)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto e
E:
	ee = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	cx = Fn5333(m, ee, l3)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cx
	if cx == 0 {
		goto e
	}
	goto D
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	ac = h
	goto F
az:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l)+28)))
	if eh&2 != 0 {
		goto aF
	}
	cy = 0
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	el = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5484(m, cy, ek, el, 23, cy)
	a = m.M
	b = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto f
aF:
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn6013(m, ei)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto K
L:
	eu = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if eu == 0 {
		z = aX
		goto d
	}
	goto M
N:
	z = 1
	goto d
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if a0 == i {
		goto aG
	}
	if a0 == 0 {
		goto aH
	}
	if i == 0 {
		goto aI
	}
	a1 = a0
	a2 = i
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cC != ez {
		goto aK
	}
	cD = 1
	if cC != 0 {
		a1 = a1 + cD
		a2 = a2 + cD
		goto aJ
	}
	H = 1
n:
	if H == 0 {
		n = v
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(eA)+24))
	if a3 == a4 {
		goto aL
	}
	if a3 == 0 {
		goto aM
	}
	if a4 == 0 {
		goto aN
	}
	a5 = a3
	a6 = a4
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cE != eB {
		goto aP
	}
	cF = 1
	if cE != 0 {
		a5 = a5 + cF
		a6 = a6 + cF
		goto aO
	}
	I = 1
o:
	if I == 0 {
		n = v
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(eC)+24))
	if a7 == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	cG = 0
	m.StepsLeft = b - 1
	eF = Fn5330(m, k, d, 503, 2, ad, a7, i, cG, 8732104, c+48)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	n = cG
	goto b
aG:
	H = 1
	goto n
aH:
	H = 0
	goto n
aI:
	H = 0
	goto n
aK:
	H = 0
	goto n
aL:
	I = 1
	goto o
aM:
	I = 0
	goto o
aN:
	I = 0
	goto o
aP:
	I = 0
	goto o
aQ:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	m.StepsLeft = b - 1
	eD = Fn5330(m, k, d, 503, 2, ad, i, ae, ae, 8734110, c+32)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	n = ae
	goto b
R:
	J = 1
	goto i
S:
	J = 0
	goto i
T:
	J = 0
	goto i
V:
	J = 0
	goto i
W:
	K = 1
	goto j
X:
	K = 0
	goto j
Y:
	K = 0
	goto j
aa:
	K = 0
	goto j
ab:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	m.StepsLeft = b - 1
	eN = Fn5330(m, k, d, 503, 2, af, i, ag, ag, 8733586, c - -64)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	L = ag
	goto r
ac:
	if k != 0 {
		goto aR
	}
	N = 0
	m.StepsLeft = b - 1
	Fn5484(m, N, N, N, 23, N)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	z = N
	goto d
aR:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if eT&2 != 0 {
		goto aS
	}
	bh = 0
	eW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5484(m, bh, eW, eX, 23, bh)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	z = bh
	goto d
aS:
	eU = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn6013(m, eU)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	z = 0
	goto d
ad:
	cT = cS
	cU = cQ
	cV = cR
	bi = p + 1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = (cV + cT&255) * 9
	cW = base.I32_rotl(bj+cU, int32(7)) * 5
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cX != 0 {
		cT = cX
		cU = cW
		cV = bj
		bi = bi + 1
		goto aT
	}
	cY = cW
	cZ = bj
	goto ae
ag:
	if am == an {
		goto aU
	}
	if am == 0 {
		goto aV
	}
	if an == 0 {
		goto aW
	}
	bt = am
	bu = an
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if c9 != e5 {
		goto aY
	}
	da = 1
	if c9 != 0 {
		bt = bt + da
		bu = bu + da
		goto aX
	}
	O = 1
p:
	if O == 0 {
		s = r
		goto k
	}
	goto ah
aU:
	O = 1
	goto p
aV:
	O = 0
	goto p
aW:
	O = 0
	goto p
aY:
	O = 0
	goto p
ai:
	dh = dg
	di = de
	dj = df
	bv = p + 1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = (dj + dh&255) * 9
	dk = base.I32_rotl(bw+di, int32(7)) * 5
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dl != 0 {
		dh = dl
		di = dk
		dj = bw
		bv = bv + 1
		goto aZ
	}
	dm = dk
	dn = bw
	goto aj
al:
	if au == av {
		goto a0
	}
	if au == 0 {
		goto a1
	}
	if av == 0 {
		goto a2
	}
	bG = au
	bH = av
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dx != fe {
		goto a4
	}
	dy = 1
	if dx != 0 {
		bG = bG + dy
		bH = bH + dy
		goto a3
	}
	P = 1
q:
	if P == 0 {
		Q = s
		goto l
	}
	goto am
a0:
	P = 1
	goto q
a1:
	P = 0
	goto q
a2:
	P = 0
	goto q
a4:
	P = 0
	goto q
}
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, c2, e, j, c3, by, c4, c5, bz, c6, c7, aN, aO, bA, bB, c8 int32
	var w, H, bC, I, bD, bE, R, c9, aP, S, T, g, U, h, aQ, i int32
	var ai, d, aj, da, db, aR, bF, dc, bG, c, k, B, ak, J, f, x int32
	var dd, V, bH, de, bI, bJ, df, bK, bL, bM, bN, bO, bP, bQ, K, L int32
	var dg, bR, bS, bT, bU, bV, bW, aS, al, W, bX, bY, bZ, b0, b1, am int32
	var aT, X, Y, Z, b2, an, ao, ap, b3, C, b4, dh, di, b5, b6, b7 int32
	var b8, dj, aq, b9, aa, ca, aU, aV, aW, aX, cb, cc, cd, aY, ce, cf int32
	var cg, ch, ci, aZ, ar, cj, dk, ck, dl, as, at, a0, au, av, N, aw int32
	var dm, ax, a1, dn, cl, a2, a3, cm, cn, do, dp, a4, dq, dr, ds, dt int32
	var du, dv, dw, dx, co, dy, cp, cq, cr, cs, l, n, t, o, p, q int32
	var r, ct, dz, a5, a6, a7, a8, a9, ba, cu, cv, cw, cx, cy, cz, cA int32
	var cB, ay, az, aA, aB, aC, aD, aE, aF, aG, cC, bb, D, y, s, z int32
	var u, v, E, F, A, G, dA, dB, O, ab, dC, cD, cE, cF, bc, ac int32
	var dD, bd, be, cG, dE, cH, dF, cI, bf, bg, dG, cJ, cK, bh, bi, ad int32
	var cL, cM, ae, bj, af, dH, cN, cO, dI, cP, dJ, ag, bk, cQ, dK, aH int32
	var cR, dL, bl, aI, dM, cS, dN, dO, P, bm, dP, dQ, aJ, dR, bn, cT int32
	var cU, cV, cW, dS, dT, cX, bo, bp, bq, br, bs, cY, dU, Q, ah, bt int32
	var aK, bu, dV, aL, dW, dX, cZ, c0, dY, bv, bw, bx, c1 int32
	_, _ = da, dC
	aM = 0
	c2 = m.G0
	e = c2 - 32
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+52))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if by != 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	bz = m.T0[c5].(func(*base.Module, int32) int32)(m, 501)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if bz != 0 {
		aN = bz
		aO = 500
		goto j
	}
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c1 = aM
y:
	m.G0 = e + 32
	m.StepsLeft = b
	return c1
j:
	bA = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < c8 {
		Q = aM
		ah = aN
		bt = bA
		aK = aO
		bu = bB
		goto k
	}
	w = aM
	H = aN
	bC = bA
	I = aO
	bD = bB
	bE = c3 & 64
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = R
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+16))
	S = aP
	T = c9 - aP
	g = R
	U = R
	h = R
	aQ = bC
	i = 8762000
	ai = aP
	d = bD
	aj = bE
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj != 0 {
		goto B
	}
	if 64 < uint32(T) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	m.StepsLeft = b - 1
	da = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bF = ai - S + aR
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bF
	dc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bG = dc - aR
	c = aR
	k = bG
	B = bF
	ak = base.B2i32(T == bG)
l:
	J = 1
	if k == 0 {
		cC = aQ
		goto m
	}
	f = aQ + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 63 < uint32(x) {
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1+int32(uint32(x)>>3)&28)))
	if int32(uint32(dd)>>(uint(x)%32))&1 == 0 {
		goto d
	}
	if l2 == 0 {
		cC = f
		goto m
	}
	V = 0
	if k == 1 {
		goto D
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if de != 45 {
		goto d
	}
	if uint32(k) < 3 {
		goto E
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bI != 33 {
		goto F
	}
	bJ = 3
	if k == bJ {
		D = V
		y = c
		s = g
		z = bJ
		u = h
		v = f
		E = i
		F = J
		A = d
		G = 1
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if df != 62 {
		goto d
	}
	D = V
	y = c
	s = g
	z = 4
	u = h
	v = f
	E = i
	F = J
	A = d
	G = 1
c:
	if u <= 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	if s&-32 == 128 {
		goto H
	}
	if base.B2i32(s <= 0)|base.B2i32(1114111 < uint32(s))|base.B2i32(s&2147481600 == 55296) != 0 {
		ab = 65533
		goto I
	}
	O = s
J:
	if O < 128 {
		goto K
	}
	if uint32(O) < 2048 {
		goto L
	}
	ab = O
I:
	dC = base.B2i32(uint32(ab) < 65536)
	if uint32(ab) < 65536 {
		goto M
	}
	cD = 240
N:
	if uint32(ab) < 65536 {
		goto O
	}
	cE = 18
P:
	cF = cD
	bc = ab
	ac = cE
Q:
	dD = int32(uint32(bc)>>(uint(ac)%32)) | cF
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(dD)
	bd = 6
	be = 1
	cG = 255
	dE = base.I32_div_u_s((ac-be)&cG, bd)
	cH = 2
	dF = base.I32_div_u_s((ac-cH)&cG+be, bd)
	cI = dF + be
	bf = e + 29
	bg = ac - bd
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(uint32(bc)>>(uint(bg)%32))&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(dG)
	cJ = 1
	cK = cI - cJ
	if cK != 0 {
		cI = cK
		bf = bf + cJ
		bg = bg - 6
		goto R
	}
	bh = dE + cH
S:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bh
	bi = y - u
	ad = bh
	cL = u
	cM = e + 28
T:
	ae = bi - B
	bj = ae + ad
	if uint32(l4-w) < uint32(bj) {
		goto U
	}
	if uint32(bj) <= uint32(I-w) {
		goto V
	}
	cN = 1
	cO = (bj + w) << (uint(cN) % 32)
	dI = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	cP = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, H, cO|cN)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if cP == 0 {
		cZ = H
		c0 = I
		goto n
	}
	ag = cP
	bk = cO
W:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if bi != B {
		goto X
	}
	aH = w
	cR = cQ
Y:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cR + cL
	if 0 < ad {
		goto Z
	}
	bl = aH
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+52)))
	if dM&64 != 0 {
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if cS-dN < 501 {
		goto e
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if 499 < dO-cS {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if bm == 0 {
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aJ = dP - dQ
	if uint32(aJ) < 81 {
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	m.StepsLeft = b - 1
	bn = Fn5127(m, dR, aJ-80)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto ab
	}
	cW = aJ
ac:
	dS = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	m.StepsLeft = b - 1
	Fn5139(m, dS, P, cW)
	a = m.M
	b = m.StepsLeft
e:
	if F == 0 {
		goto ad
	}
	if G != 0 {
		goto ae
	}
	cX = v
af:
	Q = bl
	ah = ag
	bt = cX
	aK = bk
	bu = A
k:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bu
	dV = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	aL = m.T0[dV].(func(*base.Module, int32) int32)(m, Q+1)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if aL == 0 {
		cZ = ah
		c0 = aK
		goto n
	}
	if Q != 0 {
		goto ag
	}
ah:
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+Q))) = uint8(dX)
	bv = aL
	bw = ah
	bx = aK
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = bw
	c1 = bv
	goto y
x:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	aN = by
	aO = c4
	goto j
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bv = 0
	bw = cZ
	bx = c0
	goto o
ai:
	Q = bo
	ah = bp
	bt = bq
	aK = br
	bu = bs
	goto k
p:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dU < 2 {
		w = bo
		H = bp
		bC = bq
		I = br
		bD = bs
		bE = cY
		goto z
	}
	goto ai
m:
	bb = 0
	D = bb
	y = c
	s = g
	z = bb
	u = h
	v = cC
	E = i
	F = J
	A = d
	G = bb
	goto c
f:
	D = ay
	y = az
	s = aA
	z = aB
	u = aC
	v = aD
	E = aE
	F = aF
	A = aG
	G = 0
	goto c
q:
	ay = cu
	az = cv
	aA = cw
	aB = cB
	aC = cx
	aD = cy
	aE = cz
	aF = 0
	aG = cA
	goto f
aj:
	cu = 0
	cv = a5
	cw = a6
	cx = a7
	cy = a8
	cz = a9
	cA = ba
	cB = -1
	goto q
B:
	c = S
	k = T
	B = ai
	ak = aj
	goto l
C:
	c = S
	k = T
	B = ai
	ak = aj
	goto l
d:
	if U != 0 {
		goto ak
	}
	switch x {
	case 0:
		goto al
	default:
	case 10:
		goto am
	case 13:
		goto an
	case 38:
		goto ao
	}
	if 0 <= base.I32_extend8_s(x) {
		goto ap
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+52)))
	if dp&1 == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	co = Fn5233(m, l0, c, k)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if 0 < co {
		l = co
		n = g
		t = 0
		o = h
		p = f
		q = i
		r = d
		goto b
	}
al:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cp
	ay = cp
	az = c
	aA = g
	aB = -1
	aC = h
	aD = f
	aE = 8388622
	aF = 0
	aG = d
	goto f
D:
	bH = 1
	D = V
	y = c
	s = g
	z = bH
	u = h
	v = f
	E = i
	F = J
	A = d
	G = bH
	goto c
E:
	D = V
	y = c
	s = g
	z = 2
	u = h
	v = f
	E = i
	F = J
	A = d
	G = 1
	goto c
F:
	if bI != 62 {
		goto d
	}
	D = V
	y = c
	s = g
	z = 3
	u = h
	v = f
	E = i
	F = J
	A = d
	G = 1
	goto c
g:
	goto aj
b:
	ct = l + c
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if dz < 2 {
		S = ct
		T = k - l
		g = n
		U = t
		h = o
		aQ = p
		i = q
		ai = B
		d = r
		aj = ak
		goto A
	}
	a5 = ct
	a6 = n
	a7 = o
	a8 = p
	a9 = q
	ba = r
	goto g
ak:
	bK = x - 48
	if 9 < uint32(bK&255) {
		goto ar
	}
	bM = bK
as:
	bN = bM + g*U
	if 1114112 <= bN {
		goto at
	}
	bO = bN
au:
	bP = 1
	l = bP
	n = bO
	t = U
	o = h + bP
	p = f
	q = i
	r = d
	goto b
r:
	bQ = base.B2i32(x == 59)
	a5 = bQ + c
	a6 = g
	a7 = h + bQ
	a8 = f
	a9 = i
	ba = d
	goto g
ar:
	if U != 16 {
		goto r
	}
	bL = x | 32
	if 5 < uint32(bL-97) {
		goto r
	}
	bM = bL - 87
	goto as
at:
	bO = 1114112
	goto au
s:
	l = cr
	n = g
	t = 0
	o = h
	p = f
	q = cs
	r = d
	goto b
av:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cq
	cr = K
	cs = cq
	goto s
an:
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a3
	cm = -1
	cn = 0
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if do == 10 {
		ay = a3
		az = c
		aA = g
		aB = cm
		aC = h
		aD = f
		aE = i
		aF = cn
		aG = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 1
	ay = a3
	az = c
	aA = g
	aB = cm
	aC = h
	aD = f
	aE = 8761975
	aF = cn
	aG = d
	goto f
am:
	a2 = 1
	l = a2
	n = g
	t = 0
	o = h
	p = a2
	q = i
	r = d + a2
	goto b
ao:
	K = 1
	L = 0
	if l3 == L {
		l = K
		n = g
		t = L
		o = h
		p = f
		q = i
		r = d
		goto b
	}
	if k == 1 {
		goto t
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dg != 35 {
		goto t
	}
	if uint32(k) < 3 {
		l = K
		n = g
		t = L
		o = h
		p = f
		q = i
		r = d
		goto b
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bR&223 == 88 {
		goto aw
	}
	if 9 < uint32((bR-48)&255) {
		l = K
		n = g
		t = L
		o = h
		p = f
		q = i
		r = d
		goto b
	}
	bV = 2
	l = bV
	n = 0
	t = 10
	o = bV
	p = f
	q = i
	r = d
	goto b
t:
	bW = 1
	aS = c + bW
	al = k - bW
	W = 0
	if uint32(al) < 2 {
		ax = W
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if 25 < uint32(bX|32-97) {
		ax = W
		goto h
	}
	bY = bX & 63 * 3
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[37]))))
	if bZ == 0 {
		ax = W
		goto h
	}
	b0 = 1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+uint32(_consts[38]))))
	am = b1
	aT = b1 + bZ
	X = b0
	Y = W
	Z = W
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = 1
	an = int32(uint32(aT-am)>>(uint(b2)%32)) + am
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(b2)%32))+uint32(_consts[39]))))
	ap = ao + 10426000
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[40]))))
	C = b3 & 63
	b4 = aS + X
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[41]))))
	b5 = dh - di
	if b5 != 0 {
		aq = b5
		goto u
	}
	b6 = ao + 10426002
	b7 = b4 + 1
	if uint32(al) < uint32(C) {
		goto ay
	}
	m.StepsLeft = b - 1
	dj = Fn10598(m, b7, b6, C-1)
	a = m.M
	b = m.StepsLeft
	aq = dj
u:
	if aq < 0 {
		goto az
	}
	if aq != 0 {
		goto aA
	}
	b9 = 0
	aa = C + X
	ca = base.B2i32(uint32(al) <= uint32(aa))
	if ca == b9 {
		goto aB
	}
	aV = b9
aC:
	aW = aV
	aX = base.B2i32(uint32(aV-58) < 4294967286)
aD:
	cb = base.I32_extend8_s(b3)
	cc = base.B2i32(aW == 59)
	if cc == 0 {
		goto aE
	}
	aY = C + ap + 1
	ce = 2
	cf = cc + aa
aF:
	ch = aY
	ci = ce
	aZ = aY
	ar = cf
aG:
	if cb&64 == 0 {
		N = aZ
		aw = ar
		goto i
	}
	cj = ci + aZ
	if aX|ca != 0 {
		N = cj
		aw = ar
		goto i
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	ck = an + dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(C+ap)+2)))
	as = ck
	at = ck + dl
	a0 = aa
	au = cj
	av = ar
v:
	if uint32(as) < uint32(at) {
		am = as
		aT = at
		X = a0
		Y = au
		Z = av
		goto ax
	}
	N = au
	aw = av
i:
	if N == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aw
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int32)(unsafe.Add(a, uint32(e+24))) = dm
	ax = N + 1
h:
	a1 = ax
aI:
	if a1 == 0 {
		goto av
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cl = dn + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cl
	cu = cl
	cv = c
	cw = g
	cx = h
	cy = f
	cz = a1
	cA = d
	cB = -1
	goto q
aw:
	if k == 3 {
		l = K
		n = g
		t = L
		o = h
		p = f
		q = i
		r = d
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bT = 255
	if base.B2i32(10 <= uint32((bS-48)&bT))&base.B2i32(5 < uint32((bS|32-97)&bT)) != 0 {
		l = K
		n = g
		t = L
		o = h
		p = f
		q = i
		r = d
		goto b
	}
	bU = 3
	l = bU
	n = 0
	t = 16
	o = bU
	p = f
	q = i
	r = d
	goto b
ay:
	m.StepsLeft = b - 1
	b8 = Fn10598(m, b7, b6, al-b0)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		aq = b8
		goto u
	}
	N = Y
	aw = Z
	goto i
az:
	as = am
	at = an
	a0 = X
	au = Y
	av = Z
	goto v
aA:
	as = an + 1
	at = aT
	a0 = X
	au = Y
	av = Z
	goto v
aB:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aa))))
	if uint32(aU|32-97) < 26 {
		aW = aU
		aX = 0
		goto aD
	}
	aV = aU
	goto aC
w:
	ch = cg
	ci = 0
	aZ = Y
	ar = Z
	goto aG
aJ:
	cd = C + ap + 1
	if base.B2i32(aW != 61)&aX == 0 {
		cg = cd
		goto w
	}
	aY = cd
	ce = 2
	cf = aa
	goto aF
aE:
	if !(0 <= cb) {
		goto aJ
	}
	cg = C + ap + 1
	goto w
aH:
	a1 = 0
	goto aI
ap:
	cr = 1
	cs = i
	goto s
aq:
	if uint32(B) < uint32(c) {
		a5 = c
		a6 = g
		a7 = h
		a8 = f
		a9 = i
		ba = d
		goto g
	}
	m.StepsLeft = b - 1
	a4 = Fn5235(m, l0)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if a4 == 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	Fn6029(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dt].(func(*base.Module, int32))(m, a4)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
aL:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+52))
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = dv | 1
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+52))
	bo = w
	bp = H
	bq = f
	br = I
	bs = d
	cY = dx & 64
	goto p
aK:
	m.StepsLeft = b - 1
	Fn6026(m, l0, 31)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto aL
G:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bi = y
	ad = dA
	cL = D
	cM = E
	goto T
L:
	cF = 192
	bc = O
	ac = 6
	goto Q
K:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(O)
	bh = 1
	goto S
H:
	dB = int32(*(*int16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[42]))))
	O = dB
	goto J
M:
	cD = 224
	goto N
O:
	cE = 12
	goto P
U:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	af = 0
	m.StepsLeft = b - 1
	Fn6015(m, l0, 5, 114, 2, af, af, af, af, 8739063, e)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bv = af
	bw = H
	bx = I
	goto o
V:
	ag = H
	bk = I
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ae + cQ
	if ae != 0 {
		goto aM
	}
aN:
	dK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aH = ae + w
	cR = dK
	goto Y
aM:
	base.MemoryCopy(m, ag+w, B, ae)
	goto aN
Z:
	if ad != 0 {
		goto aO
	}
aP:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bl = dL + aH
	goto aa
aO:
	base.MemoryCopy(m, ag+aH, cM, ad)
	goto aP
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(P)+36))
	cU = cT + bn
	if uint32(cU) < uint32(cT) {
		goto aQ
	}
	cV = cU
aR:
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = cV
	cW = aJ - bn
	goto ac
aQ:
	cV = -1
	goto aR
ad:
	bo = bl
	bp = ag
	bq = v
	br = bk
	bs = A
	cY = ak
	goto p
ae:
	dT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dT + z
	cX = z + v
	goto af
ag:
	base.MemoryCopy(m, aL, ah, Q)
	goto ah
}
func Fn5368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, do, c, dp, dq, bJ, dr, g, ds, dt, du, dv, bK, dw, dx, dy int32
	var Y, dz, Z, aa, y, bL, z, dA, ab, dB, dC, bM, dD, dE, dF, dG int32
	var A, aP, bN, B, aQ, bO, C, dH, ac, dI, dJ, bP, dK, dL, dM, dN int32
	var ad, D, bQ, o, dO, ae, dP, dQ, bR, dR, dS, dT, dU, E, aR, bS int32
	var F, bT, p, dV, af, dW, dX, bU, dY, dZ, d0, d1, ag, i, d2, d3 int32
	var d4, ah, ai, aj, G, bV, H, d5, ak, d6, d7, bW, d8, d9, ea, eb int32
	var I, bX, J, aS, bY, bZ, K, ec, al, ed, ee, b0, ef, eg, eh, ei int32
	var am, L, b1, q, ej, an, ek, el, b2, em, en, eo, ep, N, b3, O int32
	var b4, r, b5, eq, ao, er, es, b6, et, eu, ev, ew, ap, aT, aq, aU int32
	var ar, ex, ey, as, ez, eA, e, eB, eC, s, P, aV, aW, b7, b8, at int32
	var eD, aX, au, eE, b9, eF, Q, R, eG, ca, cb, cc, aY, aZ, cd, av int32
	var ce, cf, a0, cg, eH, aw, eI, ch, eJ, d, S, ax, a1, ay, eK, eL int32
	var az, eM, eN, aA, eO, a2, a3, a4, ci, eP, cj, T, aB, aC, a5, ck int32
	var eQ, eR, aD, eS, eT, t, cl, cm, cn, u, l, co, cp, cq, cr, cs int32
	var ct, cu, a6, cv, a7, cw, cx, a8, cy, cz, cA, cB, a9, ba, bb, bc int32
	var cC, cD, bd, cE, cF, cG, j, be, cH, eU, cI, eV, eW, eX, eY, eZ int32
	var cJ, bf, bg, cK, e0, v, cL, w, n, cM, cN, cO, cP, cQ, cR, cS int32
	var bh, cT, bi, cU, cV, bj, cW, cX, cY, cZ, bk, bl, bm, bn, c0, c1 int32
	var bo, c2, c3, c4, k, bp, c5, e1, c6, e2, e3, e4, e5, e6, c7, bq int32
	var br, c8, e7, x, aE, bs, c9, e8, e9, aF, fa, fb, aG, bt, bu, bv int32
	var bw, da, fc, db, U, dc, aH, bx, dd, fd, fe, aI, ff, fg, by, fh int32
	var bz, de, df, bA, bB, bC, bD, dg, fi, dh, V, aJ, bE, di, fj, fk int32
	var aK, fl, fm, W, fn, bF, bG, bH, dj, fo, dk, X, aL, aM, bI, dl int32
	var fp, fq, aN, fr, fs, aO, dm, dn, ft, fu, fv, f int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ex, ez, eK, eM, eQ, eS, e8, fa, fd, ff, fj, fl, fp, fr
	h = 0
	do = m.G0
	c = do - 288
	m.G0 = c
	if l1 == h {
		f = h
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dp == 0 {
		goto O
	}
	if l2 == 0 {
		f = h
		goto c
	}
P:
	if l4 == 0 {
		f = h
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bJ == 0 {
		f = h
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dr == 0 {
		f = h
		goto c
	}
	if l3 != 0 {
		goto Q
	}
R:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aj != 0 {
		goto S
	}
	if ai == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if L == 0 {
		goto B
	}
	b1 = 8443007
	q = 0
	ej = m.G0
	an = ej - 16
	m.G0 = an
	if base.B2i32(L == q)|0 != 0 {
		N = q
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ek == 0 {
		N = q
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(L)+16))
	b2 = 0
	m.StepsLeft = b - 1
	em = Fn5106(m, el, b1, q, ah, b2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	en = Fn5107(m, L, b1, q, ah, em, an+12)
	a = m.M
	b = m.StepsLeft
	eo = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if eo == b2 {
		N = q
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(en)+16))
	N = ep
n:
	m.G0 = an + 16
	if N != 0 {
		e = N
		goto g
	}
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b3 == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b3)+44))
	if O == 0 {
		goto h
	}
	b4 = 8443007
	r = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eq = m.G0
	ao = eq - 16
	m.G0 = ao
	if base.B2i32(O == r)|0 != 0 {
		ap = r
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if er == 0 {
		ap = r
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(O)+16))
	b6 = 0
	m.StepsLeft = b - 1
	et = Fn5106(m, es, b4, r, b5, b6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eu = Fn5107(m, O, b4, r, b5, et, ao+12)
	a = m.M
	b = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if ev == b6 {
		ap = r
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+16))
	ap = ew
o:
	m.G0 = ao + 16
	aT = ap
T:
	if aT != 0 {
		e = aT
		goto g
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aU != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	as = 0
	m.StepsLeft = b - 1
	ez = Fn5330(m, l0, l2, 533, 2, aq, as, as, as, 8733193, c)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	f = as
c:
	m.G0 = c + 288
	m.StepsLeft = b
	return f
O:
	if l2 == 0 {
		f = h
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if dq != 0 {
		goto P
	}
	f = h
	goto c
g:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if l1 != 0 {
		goto V
	}
	s = 0
W:
	switch eB - 2 {
	case 0, 1, 3, 8:
		goto X
	case 2, 4:
		goto Y
	case 5:
		goto Z
	case 6, 7:
		goto aa
	default:
		d = 1
	}
b:
	S = d
i:
	if S != 0 {
		aA = 1
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if a1 != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(c)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ax
	az = 0
	m.StepsLeft = b - 1
	eM = Fn5330(m, l0, l2, 516, 2, ax, az, az, az, 8743082, c+192)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aA = az
C:
	eO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if eO != 4 {
		t = aA
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if l5 == a2 {
		goto ac
	}
	if l5 == 0 {
		goto ad
	}
	if a2 == 0 {
		goto ae
	}
	a3 = l5
	a4 = a2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if ci != eP {
		goto ag
	}
	cj = 1
	if ci != 0 {
		a3 = a3 + cj
		a4 = a4 + cj
		goto af
	}
	T = 1
j:
	if T != 0 {
		t = aA
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if a5 != 0 {
		goto ah
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = aC
	m.StepsLeft = b - 1
	eS = Fn5330(m, l0, l2, 500, 2, aC, aB, aD, aD, 8759190, c+160)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	t = aD
p:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cl == 10 {
		goto ai
	}
	bz = t
	de = cl
aj:
	if de != 9 {
		W = bz
		goto q
	}
	df = e + 52
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(df)))
	if bA != 0 {
		goto al
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bE != 0 {
		goto am
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l5
	m.StepsLeft = b - 1
	fl = Fn5330(m, l0, l2, 502, 2, l5, aJ, aK, aK, 8729871, c - -64)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	W = aK
q:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if fn != 4 {
		aO = W
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bF == l5 {
		goto an
	}
	if bF == 0 {
		goto ao
	}
	if l5 == 0 {
		goto ap
	}
	bG = bF
	bH = l5
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dj != fo {
		goto ar
	}
	dk = 1
	if dj != 0 {
		bG = bG + dk
		bH = bH + dk
		goto aq
	}
	X = 1
k:
	if X != 0 {
		aO = W
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bI != 0 {
		goto as
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aM
	m.StepsLeft = b - 1
	fr = Fn5330(m, l0, l2, 508, 2, aM, aL, aN, aN, 8759568, c+32)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	aO = aN
r:
	dm = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if dm != 0 {
		goto at
	}
	dn = 8443007
au:
	ft = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.StepsLeft = b - 1
	fu = Fn5367(m, l0, l1, dn, ft, l5)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	f = fu & aO
	goto c
Q:
	m.StepsLeft = b - 1
	g = Fn5382(m, bJ, l3, c+224, 50)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if g == 0 {
		goto av
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if aa != 0 {
		goto aw
	}
	if Z == 0 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	if D == 0 {
		goto D
	}
	bQ = 8443007
	o = 0
	dO = m.G0
	ae = dO - 16
	m.G0 = ae
	if base.B2i32(D == o)|0 != 0 {
		E = o
		goto s
	}
	dP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dP == 0 {
		E = o
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bR = 0
	m.StepsLeft = b - 1
	dR = Fn5106(m, dQ, bQ, o, g, bR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dS = Fn5107(m, D, bQ, o, g, dR, ae+12)
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if dT == bR {
		E = o
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dS)+16))
	E = dU
s:
	m.G0 = ae + 16
	if E != 0 {
		i = E
		goto d
	}
D:
	aR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bS == aR {
		i = aR
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(bS)+44))
	if F == 0 {
		i = aR
		goto d
	}
	bT = 8443007
	p = 0
	dV = m.G0
	af = dV - 16
	m.G0 = af
	if base.B2i32(F == p)|0 != 0 {
		ag = p
		goto t
	}
	dW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dW == 0 {
		ag = p
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bU = 0
	m.StepsLeft = b - 1
	dY = Fn5106(m, dX, bT, p, g, bU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dZ = Fn5107(m, F, bT, p, g, dY, af+12)
	a = m.M
	b = m.StepsLeft
	d0 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if d0 == bU {
		ag = p
		goto t
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ)+16))
	ag = d1
t:
	m.G0 = af + 16
	i = ag
d:
	if g == c+224 {
		goto E
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == d2 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[d3].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
E:
	if i != 0 {
		e = i
		goto g
	}
	goto R
a:
	m.StepsLeft = b
	return 0
av:
	if l0 != 0 {
		goto ax
	}
	Y = 0
	m.StepsLeft = b - 1
	Fn5484(m, Y, Y, Y, 23, Y)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f = h
	goto c
ax:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if dt&2 != 0 {
		goto ay
	}
	bK = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, bK, dw, dx, 23, bK)
	a = m.M
	b = m.StepsLeft
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	f = h
	goto c
ay:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6013(m, du)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	f = h
	goto c
aw:
	if Z == 0 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(Z)+44))
	if y == 0 {
		goto F
	}
	bL = 8443007
	z = 0
	dA = m.G0
	ab = dA - 16
	m.G0 = ab
	if base.B2i32(y == z)|base.B2i32(aa == z) != 0 {
		A = z
		goto u
	}
	dB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dB == 0 {
		A = z
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bM = 0
	m.StepsLeft = b - 1
	dD = Fn5106(m, dC, aa, bL, g, bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dE = Fn5107(m, y, aa, bL, g, dD, ab+12)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if dF == bM {
		A = z
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(dE)+16))
	A = dG
u:
	m.G0 = ab + 16
	if A != 0 {
		i = A
		goto d
	}
F:
	aP = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bN == aP {
		i = aP
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	if B == 0 {
		i = aP
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bO = 8443007
	C = 0
	dH = m.G0
	ac = dH - 16
	m.G0 = ac
	if base.B2i32(B == C)|base.B2i32(aQ == C) != 0 {
		ad = C
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dI == 0 {
		ad = C
		goto v
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bP = 0
	m.StepsLeft = b - 1
	dK = Fn5106(m, dJ, aQ, bO, g, bP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dL = Fn5107(m, B, aQ, bO, g, dK, ac+12)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if dM == bP {
		ad = C
		goto v
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	ad = dN
v:
	m.G0 = ac + 16
	i = ad
	goto d
S:
	if ai == 0 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(ai)+44))
	if G == 0 {
		goto G
	}
	bV = 8443007
	H = 0
	d5 = m.G0
	ak = d5 - 16
	m.G0 = ak
	if base.B2i32(G == H)|base.B2i32(aj == H) != 0 {
		I = H
		goto w
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if d6 == 0 {
		I = H
		goto w
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bW = 0
	m.StepsLeft = b - 1
	d8 = Fn5106(m, d7, aj, bV, ah, bW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d9 = Fn5107(m, G, aj, bV, ah, d8, ak+12)
	a = m.M
	b = m.StepsLeft
	ea = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if ea == bW {
		I = H
		goto w
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	I = eb
w:
	m.G0 = ak + 16
	if I != 0 {
		e = I
		goto g
	}
G:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bX == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	if J == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bY = 8443007
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = 0
	ec = m.G0
	al = ec - 16
	m.G0 = al
	if base.B2i32(J == K)|base.B2i32(aS == K) != 0 {
		am = K
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ed == 0 {
		am = K
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(J)+16))
	b0 = 0
	m.StepsLeft = b - 1
	ef = Fn5106(m, ee, aS, bY, bZ, b0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eg = Fn5107(m, J, aS, bY, bZ, ef, al+12)
	a = m.M
	b = m.StepsLeft
	eh = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if eh == b0 {
		am = K
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	am = ei
x:
	m.G0 = al + 16
	aT = am
	goto T
U:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	m.StepsLeft = b - 1
	ex = Fn5330(m, l0, l2, 533, 2, aU, aq, ar, ar, 8733243, c+16)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	f = ar
	goto c
V:
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	s = eC & 4
	goto W
az:
	S = base.B2i32(cd == 0)
	goto i
Z:
	aw = 0
	if l5 == aw {
		d = aw
		goto b
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if eI == 0 {
		d = aw
		goto b
	}
	m.StepsLeft = b - 1
	ch = Fn6067(m, l5, -1, s|2)
	a = m.M
	b = m.StepsLeft
	if ch == 0 {
		d = aw
		goto b
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	S = base.B2i32(eJ == 0)
	goto i
aa:
	Q = 0
	if l5 == Q {
		d = Q
		goto b
	}
	R = l5
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ca = eG - 9
	cb = 0
	if base.B2i32(23 < uint32(ca))|base.B2i32(int32(1)<<(uint(ca)%32)&8388627 == cb) == cb {
		goto aB
	}
	cc = s | 2
	m.StepsLeft = b - 1
	aY = Fn6067(m, R, -1, cc)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aY == 0)|base.B2i32(aY == R) != 0 {
		d = Q
		goto b
	}
	aZ = aY
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cd != 32 {
		goto az
	}
	av = aZ
	ce = 32
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = ce & 255
	if cf != 32 {
		goto aE
	}
	cg = av + 1
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	av = cg
	ce = eH
	goto aD
X:
	au = 0
	if l5 == au {
		d = au
		goto b
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if eE == 0 {
		d = au
		goto b
	}
	m.StepsLeft = b - 1
	b9 = Fn6067(m, l5, -1, s)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		d = au
		goto b
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	S = base.B2i32(eF == 0)
	goto i
Y:
	P = 0
	if l5 == P {
		d = P
		goto b
	}
	m.StepsLeft = b - 1
	aV = Fn6067(m, l5, -1, s)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(aV == 0)|base.B2i32(aV == l5) != 0 {
		d = P
		goto b
	}
	aW = aV
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if b7 != 32 {
		S = base.B2i32(b7 == 0)
		goto i
	}
	b8 = aW
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = b8 + 1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if eD == 32 {
		b8 = at
		goto aG
	}
	m.StepsLeft = b - 1
	aX = Fn6067(m, at, -1, s)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		d = P
		goto b
	}
	if aX != at {
		aW = aX
		goto aF
	}
	d = P
	goto b
aB:
	R = R + 1
	goto aA
aE:
	if cf == 0 {
		d = 1
		goto b
	}
	m.StepsLeft = b - 1
	a0 = Fn6067(m, av, -1, cc)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		d = Q
		goto b
	}
	if av != a0 {
		aZ = a0
		goto aC
	}
	d = Q
	goto b
ab:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = a1
	m.StepsLeft = b - 1
	eK = Fn5330(m, l0, l2, 516, 2, a1, ax, ay, ay, 8743138, c+208)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	aA = ay
	goto C
ac:
	T = 1
	goto j
ad:
	T = 0
	goto j
ae:
	T = 0
	goto j
ag:
	T = 0
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = a5
	ck = 0
	m.StepsLeft = b - 1
	eQ = Fn5330(m, l0, l2, 500, 2, a5, aC, aB, ck, 8759254, c+176)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	t = ck
	goto p
ai:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cn == 0 {
		goto H
	}
	u = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	if u == 0 {
		goto H
	}
	l = 0
	if base.B2i32(u == l)|base.B2i32(l5 == l) != 0 {
		v = l
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if co == 0 {
		v = l
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cq = base.I32_rotl(cp, int32(15))
	cr = cp ^ 15104
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if cs != 0 {
		goto aH
	}
	a8 = cr
	cy = cq
aI:
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	cA = a8 * 81
	cB = 7
	a9 = 5
	ba = base.I32_rotl(cA+base.I32_rotl(cy+a8*9, cB)*a9, cB) * a9
	bb = ba ^ cA + base.I32_rotl(ba, int32(14))
	bc = bb ^ ba + base.I32_rotl(bb, int32(26))
	cC = bc ^ bb + base.I32_rotl(bc, a9)
	cD = cC ^ bc + base.I32_rotl(cC, int32(24))
	bd = co - 1
	cE = cD & bd
	cF = cz + cE*20
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == 0 {
		v = l
		goto e
	}
	j = cF
	be = 0
	cH = cG
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH != cD|-2147483648 {
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(eU == 0)|base.B2i32(cI != l5) != 0 {
		goto I
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eV != 0 {
		goto I
	}
	eW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eW == 0 {
		goto J
	}
I:
	m.StepsLeft = b - 1
	eX = Fn10589(m, cI, l5)
	a = m.M
	b = m.StepsLeft
	if eX != 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eY != 0 {
		goto y
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eZ == 0 {
		goto J
	}
y:
	cJ = be + (cE + 1)
	if cJ&bd != 0 {
		goto aK
	}
	bf = cz
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == 0 {
		v = l
		goto e
	}
	cK = be + 1
	if uint32(cK) <= uint32((cJ-bg)&bd) {
		j = bf
		be = cK
		cH = bg
		goto aJ
	}
	v = l
e:
	if v != 0 {
		aG = t
		goto z
	}
H:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cL == 0 {
		goto K
	}
	w = *(*int32)(unsafe.Add(a, uint32(cL)+36))
	if w == 0 {
		goto K
	}
	n = 0
	if base.B2i32(w == n)|base.B2i32(l5 == n) != 0 {
		x = n
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cM == 0 {
		x = n
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cO = base.I32_rotl(cN, int32(15))
	cP = cN ^ 15104
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if cQ != 0 {
		goto aM
	}
	bj = cP
	cW = cO
aN:
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	cY = bj * 81
	cZ = 7
	bk = 5
	bl = base.I32_rotl(cY+base.I32_rotl(cW+bj*9, cZ)*bk, cZ) * bk
	bm = bl ^ cY + base.I32_rotl(bl, int32(14))
	bn = bm ^ bl + base.I32_rotl(bm, int32(26))
	c0 = bn ^ bm + base.I32_rotl(bn, bk)
	c1 = c0 ^ bn + base.I32_rotl(c0, int32(24))
	bo = cM - 1
	c2 = c1 & bo
	c3 = cX + c2*20
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if c4 == 0 {
		x = n
		goto f
	}
	k = c3
	bp = 0
	c5 = c4
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c5 != c1|-2147483648 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(e1 == 0)|base.B2i32(c6 != l5) != 0 {
		goto L
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e2 != 0 {
		goto L
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if e3 == 0 {
		goto M
	}
L:
	m.StepsLeft = b - 1
	e4 = Fn10589(m, c6, l5)
	a = m.M
	b = m.StepsLeft
	if e4 != 0 {
		goto A
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e5 != 0 {
		goto A
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if e6 == 0 {
		goto M
	}
A:
	c7 = bp + (c2 + 1)
	if c7&bo != 0 {
		goto aP
	}
	bq = cX
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == 0 {
		x = n
		goto f
	}
	c8 = bp + 1
	if uint32(c8) <= uint32((c7-br)&bo) {
		k = bq
		bp = c8
		c5 = br
		goto aO
	}
	x = n
f:
	if x != 0 {
		aG = t
		goto z
	}
K:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bs != 0 {
		goto aR
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l5
	m.StepsLeft = b - 1
	fa = Fn5330(m, l0, l2, 537, 2, l5, aE, aF, aF, 8737481, c+128)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aG = aF
z:
	if cm != 0 {
		goto aS
	}
aT:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if bx != 0 {
		goto aU
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l5
	m.StepsLeft = b - 1
	ff = Fn5330(m, l0, l2, 527, 2, l5, aH, aI, aI, 8730946, c+96)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	by = aI
N:
	fh = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bz = by
	de = fh
	goto aj
aH:
	ct = cs
	cu = cr
	a6 = l5 + 1
	cv = cq
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = (cu + ct&255) * 9
	cw = base.I32_rotl(a7+cv, int32(7)) * 5
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cx != 0 {
		ct = cx
		cu = a7
		a6 = a6 + 1
		cv = cw
		goto aV
	}
	a8 = a7
	cy = cw
	goto aI
aW:
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = e0
	goto e
J:
	goto aW
aK:
	bf = j + 20
	goto aL
aM:
	cR = cQ
	cS = cP
	bh = l5 + 1
	cT = cO
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = (cS + cR&255) * 9
	cU = base.I32_rotl(bi+cT, int32(7)) * 5
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cV != 0 {
		cR = cV
		cS = bi
		bh = bh + 1
		cT = cU
		goto aX
	}
	bj = bi
	cW = cU
	goto aN
aY:
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	x = e7
	goto f
M:
	goto aY
aP:
	bq = k + 20
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l5
	c9 = 0
	m.StepsLeft = b - 1
	e8 = Fn5330(m, l0, l2, 537, 2, l5, bs, aE, c9, 8737546, c+144)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	aG = c9
	goto z
aS:
	bt = cm
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if bu == l5 {
		goto a0
	}
	if bu == 0 {
		goto a1
	}
	if l5 == 0 {
		goto a2
	}
	bv = bu
	bw = l5
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if da != fc {
		goto a4
	}
	db = 1
	if da != 0 {
		bv = bv + db
		bw = bw + db
		goto a3
	}
	U = 1
l:
	if U != 0 {
		by = aG
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dc != 0 {
		bt = dc
		goto aZ
	}
	goto aT
a0:
	U = 1
	goto l
a1:
	U = 0
	goto l
a2:
	U = 0
	goto l
a4:
	U = 0
	goto l
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l5
	dd = 0
	m.StepsLeft = b - 1
	fd = Fn5330(m, l0, l2, 527, 2, l5, bx, aH, dd, 8731022, c+112)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	by = dd
	goto N
al:
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if bB == l5 {
		goto a5
	}
	if bB == 0 {
		goto a6
	}
	if l5 == 0 {
		goto a7
	}
	bC = bB
	bD = l5
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if dg != fi {
		goto a9
	}
	dh = 1
	if dg != 0 {
		bC = bC + dh
		bD = bD + dh
		goto a8
	}
	V = 1
m:
	if V == 0 {
		df = bA
		goto ak
	}
	W = bz
	goto q
a5:
	V = 1
	goto m
a6:
	V = 0
	goto m
a7:
	V = 0
	goto m
a9:
	V = 0
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l5
	di = 0
	m.StepsLeft = b - 1
	fj = Fn5330(m, l0, l2, 502, 2, l5, bE, aJ, di, 8729941, c+80)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	W = di
	goto q
an:
	X = 1
	goto k
ao:
	X = 0
	goto k
ap:
	X = 0
	goto k
ar:
	X = 0
	goto k
as:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bI
	dl = 0
	m.StepsLeft = b - 1
	fp = Fn5330(m, l0, l2, 508, 2, bI, aM, aL, dl, 8759614, c+48)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	aO = dl
	goto r
at:
	dn = dm
	goto au
}
func Fn5554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, au, n, C, l, D, o, v, E, F, av, w, aw, G, H, I int32
	var g, J, ax, K, L, e, N, O, P, x, ay, az, y, Q, R, aA int32
	var aB, S, aC, aD, aE, aF, aG, aH, p, T, U, V, aI, W, X, aJ int32
	var Y, aK, z, Z, aL, aM, q, aa, ab, ac, aN, ad, ae, aO, r, s int32
	var aP, af, t, A, ag, ah, ai, aj, ak, al, u, am, an, ao, ap, B int32
	var aq, c, aQ, aR, aS, aT, h int32
	var f, d, i, j, ar, as, at float64
	k = 0
	au = m.G0
	n = au - 16
	m.G0 = n
	if l0 == k {
		h = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		h = k
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l <= 0 {
		x = k
		goto d
	}
	D = 1
	o = l - D
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == D {
		goto h
	}
	w = 2
	aw = *(*int32)(unsafe.Add(a, uint32(v+l<<(uint(w)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aw
	G = l - w
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	H = o << (uint(w) % 32)
	I = v + H
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 1 {
		goto i
	}
	K = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = J + G<<2
	e = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if g != 0 {
		goto k
	}
	O = N
l:
	if O != 0 {
		goto m
	}
	if e != 0 {
		goto n
	}
	P = g
o:
	x = P
d:
	m.StepsLeft = b - 1
	Fn5526(m, C, x)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 8574439
	m.StepsLeft = b - 1
	Fn5521(m, l0, 10, 8736387, n)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	h = k
c:
	m.G0 = n + 16
	m.StepsLeft = b
	return h
m:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	switch y - 1 {
	case 0, 8:
		goto e
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	switch Q - 1 {
	case 0, 8:
		goto p
	default:
	case 2:
		z = e
		Z = y
		goto q
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p <= 0 {
		goto r
	}
	T = 1
	U = p - T
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != T {
		goto s
	}
	W = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	X = V + U<<2
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = aJ
u:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	z = Y
	Z = aK
q:
	if Z == 3 {
		r = g
		goto f
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q <= 0 {
		goto v
	}
	aa = 1
	ab = q - aa
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != aa {
		goto w
	}
	ad = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = ac + ab<<2
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	r = aO
f:
	s = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aP != 0 {
		c = s
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(z)+16))
	if base.F64_ne(f, f) != 0 {
		c = s
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(r)+16))
	if base.F64_ne(d, d) != 0 {
		c = s
		goto a
	}
	i = base.F64_abs(d)
	if base.F64_gt(f, float64(0)) != 0 {
		goto y
	}
	af = -1
z:
	j = base.F64_abs(f)
	if base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto A
	}
	t = 0
B:
	A = 0
	if base.B2i32(l1 == A)|base.B2i32(l2 == A) == A {
		goto C
	}
	ak = 0
	if base.B2i32(l1 == ak)|l2 == ak {
		goto D
	}
	if base.F64_gt(d, float64(0)) != 0 {
		goto E
	}
	al = -1
F:
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto G
	}
	u = 0
H:
	am = 0
	if l1|base.B2i32(l2 == am) == am {
		goto I
	}
	if l1|l2 != 0 {
		c = s
		goto a
	}
	if base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000)))&base.F64_gt(f, float64(0))|base.B2i32(u == -1) != 0 {
		c = 1
		goto a
	}
	at = math.Float64frombits(uint64(0x7ff0000000000000))
	c = base.F64_ne(i, at) & base.F64_ne(j, at) & base.F64_le(d, f)
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aQ, z)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, aS, r)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	h = c
	goto c
h:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = v + o<<2
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	x = av
	goto d
i:
	ax = *(*int32)(unsafe.Add(a, uint32(J+H-8)))
	K = ax
	goto j
k:
	O = e
	goto l
n:
	P = e
	goto o
b:
	m.StepsLeft = b
	return 0
g:
	switch S - 1 {
	case 0, 8:
		goto J
	default:
	}
	m.StepsLeft = b - 1
	aE = Fn5556(m, l0, base.B2i32(l1 == 0), l2, g, e)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	h = aE
	goto c
e:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	switch R - 1 {
	case 0, 8:
		goto K
	default:
		S = R
		goto g
	}
p:
	if y != 1 {
		S = Q
		goto g
	}
	goto e
K:
	m.StepsLeft = b - 1
	aA = Fn5555(m, l0, l1, l2, e, g)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	h = aA
	goto c
J:
	m.StepsLeft = b - 1
	aC = Fn5556(m, l0, l1, l2, e, g)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	h = aC
	goto c
r:
	Y = 0
	goto u
s:
	aI = *(*int32)(unsafe.Add(a, uint32(V+p<<2-8)))
	W = aI
	goto t
v:
	r = 0
	goto f
w:
	aN = *(*int32)(unsafe.Add(a, uint32(ac+q<<2-8)))
	ad = aN
	goto x
y:
	af = 1
	goto z
A:
	t = af
	goto B
C:
	ag = base.F64_ne(i, math.Float64frombits(uint64(0x7ff0000000000000)))
	ah = 0
	if base.B2i32(ag|base.F64_gt(d, float64(0)) == ah)|base.B2i32(t != -1) == ah {
		goto L
	}
	ai = 1
	aj = 0
	if base.B2i32(base.B2i32(base.F64_gt(d, float64(0)) == aj)|base.B2i32(t == ai) == aj)&base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = ai
		goto a
	}
	c = base.F64_gt(d, f) & ag & base.F64_ne(j, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
L:
	c = 1
	goto a
D:
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000)))&base.F64_gt(d, float64(0))|base.B2i32(t == -1) != 0 {
		c = 1
		goto a
	}
	ar = math.Float64frombits(uint64(0x7ff0000000000000))
	c = base.F64_ne(i, ar) & base.F64_ne(j, ar) & base.F64_ge(d, f)
	goto a
E:
	al = 1
	goto F
G:
	u = al
	goto H
I:
	an = 1
	ao = base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000)))
	ap = base.F64_gt(f, float64(0))
	B = 0
	aq = -1
	if ao&base.B2i32(base.B2i32(ap == B)|base.B2i32(u == an) == B)|base.B2i32(ao&(ap^aq) == B)&base.B2i32(u == aq) != 0 {
		c = an
		goto a
	}
	as = math.Float64frombits(uint64(0x7ff0000000000000))
	c = base.F64_ne(i, as) & base.F64_ne(j, as) & base.F64_lt(d, f)
	goto a
}
func Fn5556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, w, e, l, x, y, z, A, B, f, C, n, r, D, E, o int32
	var F, G, H, I, J, K, s, L, N, O, P, Q, R, g, S, T int32
	var U, t, V, h, W, X, Y, Z, aa, ab, ac, ad, ae, af, i, ag int32
	var p, u, ah, ai, q, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var j, au, av, aw, v, ax, k, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, d int32
	c = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(b, uint32(l3)))
	switch l - 1 {
	case 0, 8:
		goto g
	default:
		d = c
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
g:
	x = *(*int32)(unsafe.Add(b, uint32(l4)))
	switch x - 1 {
	case 0, 8:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	aH = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, aH, l3)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, aJ, l4)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 8548389
	m.StepsLeft = a - 1
	Fn5521(m, l0, 11, 8736387, e)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = c
	goto b
i:
	m.StepsLeft = a - 1
	Fn5525(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5558(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5525(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aF = Fn5554(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
	goto b
k:
	switch l - 1 {
	case 0, 8:
		goto l
	default:
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, ac, l3)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, ae, l4)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = c
	goto b
h:
	m.StepsLeft = a - 1
	aa = Fn5555(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
	goto b
j:
	switch l - 1 {
	case 0, 8:
		goto m
	default:
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, y, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, A, l4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = c
	goto b
m:
	f = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if f == 0 {
		h = c
		goto c
	}
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	if C <= 0 {
		h = c
		goto c
	}
	n = c
	r = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+8))
	E = *(*int32)(unsafe.Add(b, uint32(D+n)))
	m.StepsLeft = a - 1
	o = Fn5441(m, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)+132))
	T = *(*int32)(unsafe.Add(b, uint32(g)+128))
	m.StepsLeft = a - 1
	Fn5484(m, S, 0, T, 12, g+136)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	t = r + 1
	V = *(*int32)(unsafe.Add(b, uint32(f)))
	if t < V {
		n = n + 4
		r = t
		goto n
	}
	h = 0
c:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, W, l3)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, Y, l4)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		d = h
		goto b
	}
a:
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	G = Fn5552(m, l0, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5525(m, l0, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 1
	m.StepsLeft = a - 1
	Fn5553(m, l0, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn5557(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5525(m, l0, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn5554(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	h = s
	goto c
l:
	i = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if i == 0 {
		k = c
		goto d
	}
	ag = *(*int32)(unsafe.Add(b, uint32(i)))
	if ag <= 0 {
		k = c
		goto d
	}
	p = c
	u = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = *(*int32)(unsafe.Add(b, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+p)))
	m.StepsLeft = a - 1
	q = Fn5441(m, ai)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if q != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(b, uint32(j)+132))
	av = *(*int32)(unsafe.Add(b, uint32(j)+128))
	m.StepsLeft = a - 1
	Fn5484(m, au, 0, av, 12, j+136)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	v = u + 1
	ax = *(*int32)(unsafe.Add(b, uint32(i)))
	if v < ax {
		p = p + 4
		u = v
		goto p
	}
	k = 0
d:
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, ay, l3)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5526(m, aA, l4)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = k
	goto b
q:
	m.StepsLeft = a - 1
	ak = Fn5552(m, l0, q)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5525(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[34]))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn5557(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5525(m, l0, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn5554(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto f
	}
	k = 1
	goto d
}
func Fn5651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a0, a1, cd, ap, a2, f, e, d, g, r, L, j, k, l, n, b int32
	var o, aq, ce, a3, cf, cg, ah, ch, ci, ar, cj, ck, cl, cm, cn, as int32
	var co, cp, at, a4, au, a5, cq, cr, a6, a7, cs, av, ct, cu, cv, cw int32
	var cx, aw, cy, N, h, H, i, a8, a9, ba, cz, bb, cA, bc, ax, bd int32
	var ay, be, bf, bg, bh, cB, az, bi, O, bj, aA, aB, aC, t, S, bk int32
	var T, bl, cC, cD, aD, aE, bm, cE, bn, U, aF, aG, bo, cF, bp, V int32
	var aH, aI, bq, cG, br, W, bs, bt, bu, cH, bv, ai, cI, X, bw, cJ int32
	var bx, Y, cK, by, aJ, cL, cM, aK, cN, cO, aL, bz, bA, bB, cP, aj int32
	var bC, s, p, q, ak, cQ, bD, bE, bF, bG, I, u, J, v, bH, K int32
	var Z, bI, bJ, al, P, w, aa, bK, aM, bL, aN, aO, bM, cR, bN, ab int32
	var aP, cS, cT, aQ, aR, bO, cU, bP, ac, aS, aT, bQ, cV, bR, ad, bS int32
	var aU, bT, am, cW, ae, bU, cX, bV, af, cY, bW, aV, cZ, c0, aW, c1 int32
	var c2, aX, bX, bY, bZ, b0, c3, b1, aY, Q, R, an, c4, c5, x, y int32
	var z, A, B, C, D, E, F, G, b2, b3, b4, b5, aZ, b6, b7, b8 int32
	var b9, ca, cb, ag, cc, ao int32
	a0 = 0
	a1 = -1
	if l0 == a0 {
		ao = a1
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cd < 0 {
		ao = a1
		goto g
	}
	ap = 0
	a2 = base.B2i32(l2 == ap)
	f = l0
	e = l1
	d = l2
	g = l3
	r = ap
	L = a0
	j = a2
	k = base.B2i32(l3 == 2)
	l = a2 & (base.B2i32(l1 == ap) & base.B2i32(l3 == 1))
	n = base.B2i32(4294967293 < uint32(l3-3))
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b = f
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cr != 0 {
		goto E
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a6&1 == 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a7 != 0 {
		b = a7
		goto C
	}
	m.StepsLeft = c
	return r
a:
	m.StepsLeft = c
	return -1
g:
	m.StepsLeft = c
	return ao
G:
	ao = ag
	goto g
h:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc != 0 {
		f = cc
		r = ag
		goto s
	}
	goto G
t:
	ag = r
	goto h
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if cb != 0 {
		f = cb
		e = b2
		d = b3
		g = b4
		r = aZ
		L = b6
		j = b7
		k = b8
		l = b9
		n = ca
		goto s
	}
	ao = aZ
	goto g
E:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cu != -1 {
		goto H
	}
	if n != 0 {
		goto v
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if cw&64 != 0 {
		goto v
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx + 1
	x = e
	y = d
	z = g
	A = b
	B = r
	C = L
	D = j
	E = k
	F = l
	G = n
c:
	b2 = x
	b3 = y
	b4 = z
	b5 = A
	aZ = B
	b6 = C
	b7 = D
	b8 = E
	b9 = F
	ca = G
	goto u
F:
	if k != 0 {
		av = r
		goto w
	}
	if a6&6 != 0 {
		goto I
	}
J:
	av = 1
w:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ct + 1
	b2 = e
	b3 = d
	b4 = g
	b5 = b
	aZ = av
	b6 = L
	b7 = j
	b8 = k
	b9 = l
	ca = n
	goto u
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = -1
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if ce&128 == aq {
		goto t
	}
	a3 = 1
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch cf {
	case 0:
		ag = a3
		goto h
	case 1:
		goto K
	default:
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ar = cg
x:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cj&4 == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < ck {
		goto L
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cn = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = c - 1
	as = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, cm, 32)
	a = m.M
	c = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto p
	}
	if as == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = as
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = as
	a4 = cp << 3
M:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(at+a4))) = au
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(at+a5<<3+4))) = au
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if au < cq {
		ag = r
		goto h
	}
	goto a
K:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ch != 100 {
		ar = ah
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ci&1 != 0 {
		ag = a3
		goto h
	}
	ar = ah
	goto x
L:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = cl
	a4 = 0
	goto M
p:
	m.StepsLeft = c
	return 0
I:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cs != 0 {
		av = r
		goto w
	}
	goto J
H:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv + 1
	x = e
	y = d
	z = g
	A = b
	B = r
	C = L
	D = j
	E = k
	F = l
	G = n
	goto c
v:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aw {
		goto N
	}
	K = r
	Z = L
O:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	P = *(*int32)(unsafe.Add(a, uint32(al)))
	if P&4 != 0 {
		x = e
		y = d
		z = g
		A = b
		B = K
		C = Z
		D = j
		E = k
		F = l
		G = n
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(al)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aM&7 == 0 {
		goto q
	}
	if bI == 0 {
		goto P
	}
	if P&1 != 0 {
		goto q
	}
	if base.B2i32(aM&6 == 0)|base.B2i32(bJ != 2) != 0 {
		x = e
		y = d
		z = g
		A = b
		B = K
		C = Z
		D = j
		E = k
		F = l
		G = n
		goto c
	}
q:
	if g != bK {
		goto Q
	}
	if g == 100 {
		goto f
	}
	if aa == 0 {
		goto R
	}
	aP = 0
	if base.B2i32(e == aP)|base.B2i32(j^base.B2i32(w != aP) == aP) != 0 {
		goto i
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cS != cT {
		goto i
	}
	if aa == e {
		goto S
	}
	if aa == 0 {
		goto T
	}
	if e == 0 {
		goto U
	}
	aQ = aa
	aR = e
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bO != cU {
		goto W
	}
	bP = 1
	if bO != 0 {
		aQ = aQ + bP
		aR = aR + bP
		goto V
	}
	ac = 1
j:
	if ac == 0 {
		goto i
	}
	if d == w {
		goto f
	}
	if w == d {
		goto X
	}
	if w == 0 {
		goto Y
	}
	if d == 0 {
		goto Z
	}
	aS = w
	aT = d
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if bQ != cV {
		goto ab
	}
	bR = 1
	if bQ != 0 {
		aS = aS + bR
		aT = aT + bR
		goto aa
	}
	ad = 1
k:
	if ad != 0 {
		goto f
	}
i:
	bS = P & 2
ac:
	Q = K
	R = bS
	an = 1
r:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if c4&1 != 0 {
		x = e
		y = d
		z = g
		A = b
		B = Q
		C = R
		D = j
		E = k
		F = l
		G = n
		goto c
	}
	if base.B2i32(R == 0)&(an^-1) != 0 {
		goto ad
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c5
	x = e
	y = d
	z = g
	A = b
	B = Q
	C = R
	D = j
	E = k
	F = l
	G = n
	goto c
N:
	cy = *(*int32)(unsafe.Add(a, uint32(o)+16))
	N = 0
	h = r
	H = cy
	i = L
ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = H & 65536
	if a9 == 0 {
		goto af
	}
	bc = a8 + N<<3
	ax = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ax < 0 {
		I = N
		u = h
		J = H
		v = i
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ay < bd {
		I = N
		u = h
		J = H
		v = i
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be+ax<<4)))
	if bf&1|base.B2i32(ay <= bd) != 0 {
		az = ax
		bi = be
		O = N
		bj = ay
		aA = bf
		goto y
	}
	I = N
	u = h
	J = H
	v = i
d:
	bH = I + 1
	if bH < aw {
		N = bH
		h = u
		H = J
		i = v
		goto ae
	}
	K = u
	Z = v
	goto O
y:
	aB = bi + az<<4
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if g != aC {
		goto ag
	}
	if g == 100 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if S == 0 {
		goto ah
	}
	T = 1
	if e == 0 {
		s = T
		p = i
		q = h
		goto b
	}
	bl = 0
	if j^base.B2i32(t != bl) == bl {
		s = T
		p = i
		q = h
		goto b
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cC != cD {
		s = T
		p = i
		q = h
		goto b
	}
	if S == e {
		goto ai
	}
	if S == 0 {
		goto aj
	}
	if e == 0 {
		goto ak
	}
	aD = S
	aE = e
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bm != cE {
		goto am
	}
	bn = 1
	if bm != 0 {
		aD = aD + bn
		aE = aE + bn
		goto al
	}
	U = 1
l:
	if U == 0 {
		s = T
		p = i
		q = h
		goto b
	}
	if d == t {
		goto e
	}
	if t == d {
		goto an
	}
	if t == 0 {
		goto ao
	}
	if d == 0 {
		goto ap
	}
	aF = t
	aG = d
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bo != cF {
		goto ar
	}
	bp = 1
	if bo != 0 {
		aF = aF + bp
		aG = aG + bp
		goto aq
	}
	V = 1
m:
	if V != 0 {
		goto e
	}
	s = T
	p = i
	q = h
b:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ak&65536 != 0 {
		I = O
		u = q
		J = ak
		v = p
		goto d
	}
	if s|base.B2i32(p != 0) != 1 {
		goto as
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bD = q
	bE = ak
	bF = p
	bG = cQ
at:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bG + 1
	I = O
	u = bD
	J = bE
	v = bF
	goto d
au:
	bg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bb-8)))
	cB = *(*int32)(unsafe.Add(a, uint32(bg+bh<<4)))
	az = bh
	bi = bg
	O = aw
	bj = ba
	aA = cB
	goto y
af:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = a8 + cz<<3
	cA = *(*int32)(unsafe.Add(a, uint32(bb-4)))
	if ba <= cA {
		goto au
	}
	goto a
e:
	bs = aA & 2
	if bs != 0 {
		goto av
	}
	bt = 1
	bu = az + bt
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = cH + bt
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < ai {
		goto aw
	}
ax:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai < Y {
		goto ay
	}
	if Y <= 0 {
		goto az
	}
	if 268435455 < uint32(Y) {
		goto a
	}
	by = 1
	aJ = int32(uint32(Y+by)>>(uint(by)%32)) + Y
aA:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cM = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = c - 1
	aK = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, cL, aJ<<3)
	a = m.M
	c = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto p
	}
	if aK == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = aK
	bz = cO
aB:
	bA = 3
	*(*int32)(unsafe.Add(a, uint32(aL+bz<<(uint(bA)%32)))) = bu
	bB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB + 1
	*(*int32)(unsafe.Add(a, uint32(aL+bB<<(uint(bA)%32)+4))) = bv
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < cP {
		goto z
	}
	goto a
ag:
	if aC == 100 {
		goto e
	}
	if aC != 2 {
		I = O
		u = h
		J = H
		v = i
		goto d
	}
	if a9 == 0 {
		bD = h
		bE = H
		bF = i
		bG = bj
		goto at
	}
	I = O
	u = h
	J = H
	v = i
	goto d
aC:
	if t == d {
		goto aD
	}
	if t == 0 {
		goto aE
	}
	if d == 0 {
		goto aF
	}
	aH = t
	aI = d
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bq != cG {
		goto aH
	}
	br = 1
	if bq != 0 {
		aH = aH + br
		aI = aI + br
		goto aG
	}
	W = 1
n:
	if W != 0 {
		goto e
	}
	s = bk
	p = i
	q = h
	goto b
ah:
	if t == 0 {
		goto e
	}
	bk = 1
	if d != 0 {
		goto aC
	}
	s = bk
	p = i
	q = h
	goto b
ai:
	U = 1
	goto l
aj:
	U = 0
	goto l
ak:
	U = 0
	goto l
am:
	U = 0
	goto l
an:
	V = 1
	goto m
ao:
	V = 0
	goto m
ap:
	V = 0
	goto m
ar:
	V = 0
	goto m
aD:
	W = 1
	goto n
aE:
	W = 0
	goto n
aF:
	W = 0
	goto n
aH:
	W = 0
	goto n
av:
	s = 0
	p = bs
	q = 1
	goto b
z:
	aj = 0
	bC = 1
	if h == bC {
		s = aj
		p = aj
		q = bC
		goto b
	}
	s = aj
	p = aj
	q = int32(uint32(aA)>>5) & 1
	goto b
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = cI
	bw = ai
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if cJ < 0 {
		goto aJ
	}
	bx = bw - 1
	if bx != 0 {
		X = X + 8
		bw = bx
		goto aI
	}
	goto ax
aJ:
	*(*int32)(unsafe.Add(a, uint32(X))) = bu
	*(*int32)(unsafe.Add(a, uint32(X+4))) = bv
	goto z
ay:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aL = cK
	bz = ai
	goto aB
az:
	aJ = 4
	goto aA
as:
	I = O
	u = q
	J = ak
	v = 0
	goto d
P:
	if aM&6 == 0 {
		goto q
	}
	x = e
	y = d
	z = g
	A = b
	B = K
	C = Z
	D = j
	E = k
	F = l
	G = n
	goto c
A:
	if aU != 0 {
		goto aK
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < am {
		goto aL
	}
aM:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am < af {
		goto aN
	}
	if af <= 0 {
		goto aO
	}
	if 268435455 < uint32(af) {
		goto a
	}
	bW = 1
	aV = int32(uint32(af+bW)>>(uint(bW)%32)) + af
aP:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c0 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = c - 1
	aW = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, cZ, aV<<3)
	a = m.M
	c = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto p
	}
	if aW == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = aW
	bX = c2
aQ:
	bY = 3
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(aX+bX<<(uint(bY)%32)))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0 + bZ
	*(*int32)(unsafe.Add(a, uint32(aX+b0<<(uint(bY)%32)+4))) = bT
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < c3 {
		goto B
	}
	goto a
f:
	aU = P & 2
	goto A
Q:
	if k|base.B2i32(bK != 100) != 0 {
		x = e
		y = d
		z = g
		A = b
		B = K
		C = Z
		D = j
		E = k
		F = l
		G = n
		goto c
	}
	goto f
R:
	if w == 0 {
		goto f
	}
	if d == 0 {
		goto i
	}
	bL = P & 2
	if w == d {
		goto aR
	}
	if w == 0 {
		goto aS
	}
	if d == 0 {
		goto aT
	}
	aN = w
	aO = d
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bM != cR {
		goto aV
	}
	bN = 1
	if bM != 0 {
		aN = aN + bN
		aO = aO + bN
		goto aU
	}
	ab = 1
o:
	if ab != 0 {
		aU = bL
		goto A
	}
	bS = bL
	goto ac
aR:
	ab = 1
	goto o
aS:
	ab = 0
	goto o
aT:
	ab = 0
	goto o
aV:
	ab = 0
	goto o
S:
	ac = 1
	goto j
T:
	ac = 0
	goto j
U:
	ac = 0
	goto j
W:
	ac = 0
	goto j
X:
	ad = 1
	goto k
Y:
	ad = 0
	goto k
Z:
	ad = 0
	goto k
ab:
	ad = 0
	goto k
aK:
	Q = 1
	R = aU
	an = 0
	goto r
B:
	b1 = 1
	aY = 0
	if K == b1 {
		Q = b1
		R = aY
		an = aY
		goto r
	}
	Q = int32(uint32(P)>>5) & 1
	R = aY
	an = 0
	goto r
aL:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = cW
	bU = am
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cX < 0 {
		goto aX
	}
	bV = bU - 1
	if bV != 0 {
		ae = ae + 8
		bU = bV
		goto aW
	}
	goto aM
aX:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = bT
	goto B
aN:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = cY
	bX = am
	goto aQ
aO:
	aV = 4
	goto aP
ad:
	x = e
	y = d
	z = g
	A = b
	B = Q
	C = 0
	D = j
	E = k
	F = l
	G = n
	goto c
}
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b3, d, b4, b5, b6, b7, b8, b9, aI, ca, cb, J, Z, aa, aJ int32
	var cc, aK, z, aL, aM, aN, aO, aP, aQ, aR, aS, aT, cd, ab, ce, cf int32
	var cg, aU, ch, ci, K, cj, e, aV, ac, ad, aW, ck, ae, aX, cl, aY int32
	var cm, aZ, cn, a0, co, t, u, af, v, ag, ah, ai, cp, a1, a2, a3 int32
	var a4, aj, ak, al, am, an, cq, a5, a6, a7, a8, ao, cr, cs, ct, cu int32
	var ap, aq, ar, as, a9, cv, ba, A, bb, cw, bc, at, bd, be, cx, bf int32
	var cy, B, L, o, cz, bg, cA, N, au, bh, av, bi, O, cB, bj, P int32
	var aw, j, bk, k, cC, bl, cD, bm, bn, cE, bo, cF, bp, bq, br, bs int32
	var bt, C, D, cG, w, cH, bu, Q, bv, cI, cJ, bw, bx, ax, by, R int32
	var bz, bA, bB, x, cK, cL, cM, S, ay, bC, cN, cO, cP, bD, bE, cQ int32
	var bF, f, g, h, cR, bG, cS, bH, E, T, F, bI, G, H, bJ, bK int32
	var bL, bM, cT, az, aA, bN, cU, cV, cW, bO, y, U, V, p, cX, bP int32
	var cY, cZ, bQ, l, W, I, bR, aB, bS, bT, bU, bV, aC, c0, X, Y int32
	var c1, bW, c2, c3, bX, bY, c4, c5, c6, bZ, aD, c7, c8, c9, da, db int32
	var b0, q, dc, aE, n, dd, b1, i, de, s, df, dg, dh, di, dj, dk int32
	var dl, aF, aG, dm, r, dn, do, dp, dq, dr, ds, b2 int32
	var aH int64
	_, _ = cE, c5
	c = 0
	b3 = m.G0
	d = b3 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b4 == 1 {
		goto v
	}
	b2 = d
w:
	m.G0 = b2 + 32
	m.StepsLeft = b
	return
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	b6 = Fn5456(m, b5, l1, d+28)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 < 0 {
		goto x
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if J == 0 {
		aE = l2
		n = d
		goto j
	}
	if J == l3 {
		goto z
	}
	if J == 0 {
		goto A
	}
	if l3 == 0 {
		goto B
	}
	Z = J
	aa = l3
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aJ != cc {
		goto D
	}
	aK = 1
	if aJ != 0 {
		Z = Z + aK
		aa = aa + aK
		goto C
	}
	z = 1
e:
	if z != 0 {
		aE = l2
		n = d
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aL == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	aM = Fn10596(m, aL)
	a = m.M
	b = m.StepsLeft
	aN = 0
	if aN < aM {
		goto F
	}
	aO = aN
G:
	aP = aO
H:
	if aP <= 2000 {
		goto I
	}
J:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	ab = Fn5022(m, cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab
	if ab != 0 {
		bQ = l0
		l = l2
		W = ab
		I = d
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cf + 1
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aU = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, cg, aU, ch, 11, aU)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	r = d
d:
	dn = *(*int32)(unsafe.Add(a, uint32(r)+28))
	do = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[do].(func(*base.Module, int32))(m, dn)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dr = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[dr].(func(*base.Module, int32))(m, dq)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds == 0 {
		b2 = r
		goto w
	}
a:
	m.StepsLeft = b
	return
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, b9, aI, ca, 11, aI)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto y
j:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(n))) = aH
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 8568525
	if n != 0 {
		goto K
	}
	b1 = 0
L:
	m.StepsLeft = b - 1
	i = Fn5429(m, aE, 8543029, b1, 0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if i != 0 {
		goto M
	}
N:
	r = n
	goto d
z:
	z = 1
	goto e
A:
	z = 0
	goto e
B:
	z = 0
	goto e
D:
	z = 0
	goto e
m:
	if W == 0 {
		goto n
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bR == 0 {
		goto n
	}
	aB = W
	bS = bR
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 47 == bS {
		goto P
	}
	bT = aB + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if bU != 0 {
		aB = bT
		bS = bU
		goto O
	}
n:
	bV = 0
Q:
	if bV == 0 {
		aE = l
		n = I
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(I)+24))
	c0 = m.G0
	X = c0 - 16
	m.G0 = X
	if l == 0 {
		goto R
	}
	Y = -1
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch c1 - 1 {
	case 0, 1:
		goto S
	default:
		q = Y
	case 8, 12:
		goto T
	}
c:
	m.G0 = X + 16
	if 0 <= q {
		r = I
		goto d
	}
	m.StepsLeft = b - 1
	Fn5664(m, bQ)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	r = I
	goto d
U:
	K = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cj = m.G0
	e = cj - 16
	m.G0 = e
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	ac = 1
	ad = d + 24
	if ad == aV {
		y = l0
		U = l2
		V = ac
		p = d
		goto f
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = aW
	if K == aW {
		y = l0
		U = l2
		V = ac
		p = d
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ck == 0 {
		y = l0
		U = l2
		V = ac
		p = d
		goto f
	}
	ae = -1
	m.StepsLeft = b - 1
	aX = Fn5171(m, K, e+12, e+4)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if aX < 0 {
		G = ae
		H = c
		goto g
	}
	if aX != 0 {
		goto V
	}
	if l3 == 0 {
		goto o
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if cn == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	a0 = Fn5171(m, l3, e+8, e)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if a0 < 0 {
		G = ae
		H = c
		goto g
	}
	t = 0
	if a0 != 0 {
		f = c
		g = t
		h = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if af != ag {
		goto W
	}
X:
	a4 = 0
Y:
	aj = a4
p:
	if aj != 0 {
		f = c
		g = t
		h = c
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ak != al {
		goto Z
	}
aa:
	a8 = 0
ab:
	ao = a8
q:
	if ao != 0 {
		f = c
		g = t
		h = c
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if cr != cs {
		f = c
		g = t
		h = c
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ct != cu {
		f = c
		g = t
		h = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if ap == aq {
		goto ac
	}
	if ap == 0 {
		goto ad
	}
	if aq == 0 {
		goto ae
	}
	ar = ap
	as = aq
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if a9 != cv {
		goto ag
	}
	ba = 1
	if a9 != 0 {
		ar = ar + ba
		as = as + ba
		goto af
	}
	A = 1
h:
	if A != 0 {
		goto ah
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if bd == 0 {
		goto ai
	}
	if at == 0 {
		goto aj
	}
	B = at
	L = bd
	o = c
ak:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bg = 47
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(cz == bg) == base.B2i32(cA != bg) {
		f = c
		g = t
		h = o
		goto b
	}
	N = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = N + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N+B))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N+L))))
	if av == 0 {
		goto am
	}
	if bh == av {
		N = au
		goto al
	}
am:
	if bh == av {
		goto an
	}
	bi = 0
	if au == 1 {
		P = bi
		goto r
	}
	O = au - 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(O+B-1))))
	if cB == 47 {
		P = O
		goto r
	}
	bj = O - 1
	if bj != 0 {
		O = bj
		goto ao
	}
	P = 0
r:
	aw = P + L
	j = bi
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bk != 47 {
		goto aq
	}
	bn = j + 1
ar:
	aw = aw + 1
	j = bn
	goto ap
E:
	aP = 0
	goto H
F:
	aO = aM
	goto G
I:
	if l3 == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	aQ = Fn10596(m, l3)
	a = m.M
	b = m.StepsLeft
	aR = 0
	if aR < aQ {
		goto at
	}
	aS = aR
au:
	aT = aS
av:
	if aT < 2001 {
		goto U
	}
	goto J
as:
	aT = 0
	goto av
at:
	aS = aQ
	goto au
f:
	m.G0 = e + 16
	if V < 0 {
		goto aw
	}
	bP = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if bP != 0 {
		bQ = y
		l = U
		W = bP
		I = p
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.StepsLeft = b - 1
	Fn5661(m, y, l1, 1605, 8735812, cY)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	r = p
	goto d
s:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bN != 0 {
		goto ax
	}
ay:
	if az == 0 {
		goto az
	}
	cV = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cV].(func(*base.Module, int32))(m, aA)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bO = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	y = l0
	U = l2
	V = az
	p = d
	goto f
t:
	m.StepsLeft = b - 1
	Fn5152(m, bM)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	az = bK
	aA = bL
	goto s
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bJ == 0 {
		az = G
		aA = H
		goto s
	}
	bK = G
	bL = H
	bM = bJ
	goto t
i:
	if T == 0 {
		G = F
		H = E
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = 0
	bK = F
	bL = E
	bM = bI
	goto t
b:
	if g != 0 {
		E = f
		T = h
		F = g
		goto i
	}
	if f != 0 {
		E = f
		T = h
		F = g
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	bG = Fn5165(m, cR)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if bG != 0 {
		goto aB
	}
	bH = -1
aC:
	E = bG
	T = h
	F = bH
	goto i
V:
	m.StepsLeft = b - 1
	aY = Fn5022(m, K)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aY != 0 {
		goto aD
	}
	aZ = -1
aE:
	f = aY
	g = aZ
	h = c
	goto b
aD:
	aZ = 0
	goto aE
o:
	f = c
	g = 0
	h = c
	goto b
W:
	if af == 0 {
		goto aF
	}
	if ag == 0 {
		goto aG
	}
	ah = af
	ai = ag
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	a2 = cp - a1
	if a2 != 0 {
		a4 = a2
		goto Y
	}
	a3 = 1
	if a1 != 0 {
		ah = ah + a3
		ai = ai + a3
		goto aH
	}
	goto X
aF:
	aj = -1
	goto p
aG:
	aj = 1
	goto p
Z:
	if ak == 0 {
		goto aI
	}
	if al == 0 {
		goto aJ
	}
	am = ak
	an = al
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a6 = cq - a5
	if a6 != 0 {
		a8 = a6
		goto ab
	}
	a7 = 1
	if a5 != 0 {
		am = am + a7
		an = an + a7
		goto aK
	}
	goto aa
aI:
	ao = -1
	goto q
aJ:
	ao = 1
	goto q
ac:
	A = 1
	goto h
ad:
	A = 0
	goto h
ae:
	A = 0
	goto h
ag:
	A = 0
	goto h
ah:
	m.StepsLeft = b - 1
	bb = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if bb != 0 {
		goto aL
	}
	bc = -1
aM:
	f = bb
	g = bc
	h = c
	goto b
aL:
	bc = 0
	goto aM
an:
	m.StepsLeft = b - 1
	bE = Fn5022(m, 8762000)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if bE != 0 {
		goto aN
	}
	bF = -1
aO:
	f = bE
	g = bF
	h = o
	goto b
k:
	m.StepsLeft = b - 1
	bC = Fn5168(m, S, 8686464)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[cO].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if bC != 0 {
		goto aP
	}
	bD = -1
aQ:
	f = bC
	g = bD
	h = ay
	goto b
ai:
	m.StepsLeft = b - 1
	be = Fn5022(m, at)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if be == 0 {
		G = ae
		H = c
		goto g
	}
	S = be
	ay = c
	goto k
aj:
	bf = 8683458
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = bf
	cy = *(*int32)(unsafe.Add(a, uint32(u)+24))
	B = bf
	L = cy
	o = 1
	goto ak
aR:
	bq = 0
	if k == bq {
		goto aS
	}
	m.StepsLeft = b - 1
	br = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	bs = 0
	if bs < br {
		goto aT
	}
	bt = bs
aU:
	C = bt
aV:
	D = C + 1
	cG = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	w = m.T0[cG].(func(*base.Module, int32) int32)(m, D+j*3)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if w == 0 {
		E = bq
		T = o
		F = -1
		goto i
	}
	bu = j & 3
	if bu == 0 {
		goto aW
	}
	Q = w
	bv = bu
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 11822
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(cI)
	cJ = 47
	*(*uint8)(unsafe.Add(a, uint32(Q+2))) = uint8(cJ)
	bw = Q + 3
	bx = bv - 1
	if bx != 0 {
		Q = bw
		bv = bx
		goto aX
	}
	ax = bw
	by = j & -4
aY:
	if 4 <= uint32(j) {
		goto aZ
	}
	x = ax
a0:
	if base.B2i32(D == 0)|base.B2i32(uint32(x) <= uint32(w)) != 0 {
		goto u
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cK != 47 {
		goto u
	}
	if C != 0 {
		goto a1
	}
a2:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(x+D-2))) = uint8(cL)
	S = w
	ay = o
	goto k
a3:
	if k == 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	cE = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
a4:
	m.StepsLeft = b - 1
	bo = Fn5168(m, k, 8686464)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if bo != 0 {
		goto a5
	}
	bp = -1
a6:
	f = bo
	g = bp
	h = o
	goto b
aq:
	if bk != 0 {
		bn = j
		goto ar
	}
	k = P + B
	if j != 0 {
		goto aR
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cC != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	bl = Fn5022(m, 8683451)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if bl != 0 {
		goto a7
	}
	bm = -1
a8:
	f = bl
	g = bm
	h = o
	goto b
a7:
	bm = 0
	goto a8
a5:
	bp = 0
	goto a6
aS:
	C = 0
	goto aV
aT:
	bt = br
	goto aU
aW:
	ax = w
	by = j
	goto aY
aZ:
	R = ax
	bz = by
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(R))) = 3327649050063220270
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 791555631
	bA = R + 12
	bB = bz - 4
	if bB != 0 {
		R = bA
		bz = bB
		goto a9
	}
	x = bA
	goto a0
u:
	if D != 0 {
		goto ba
	}
bb:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(x+C))) = uint8(cM)
	S = w
	ay = o
	goto k
a1:
	base.MemoryCopy(m, x, k+1, C)
	goto a2
ba:
	base.MemoryCopy(m, x, k, D)
	goto bb
aP:
	bD = 0
	goto aQ
aN:
	bF = 0
	goto aO
aB:
	bH = 0
	goto aC
ax:
	m.StepsLeft = b - 1
	Fn5152(m, bN)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto ay
az:
	bO = aA
	goto aA
aw:
	m.StepsLeft = b - 1
	Fn5664(m, y)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	r = p
	goto d
P:
	bV = aB
	goto Q
R:
	q = -1
	goto c
S:
	m.StepsLeft = b - 1
	c5 = Fn5447(m, l, 8568525, X+12)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if bZ == 0 {
		q = Y
		goto c
	}
	m.StepsLeft = b - 1
	aD = Fn5172(m, aC)
	a = m.M
	b = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if aD == 0 {
		q = Y
		goto c
	}
	m.StepsLeft = b - 1
	c8 = Fn5452(m, l, bZ, 8543029, aD)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[da].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if c8 != 0 {
		goto bc
	}
	b0 = -1
bd:
	q = b0
	goto c
T:
	bW = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bW != 0 {
		goto be
	}
bf:
	if aC == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	bY = Fn5172(m, aC)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = bY
	if bY == 0 {
		q = Y
		goto c
	}
	q = 0
	goto c
be:
	c2 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[c2].(func(*base.Module, int32))(m, bW)
	a = m.M
	b = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto bf
bg:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = bX
	q = bX
	goto c
bc:
	b0 = 0
	goto bd
K:
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = dd
	goto L
M:
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s != 0 {
		goto bh
	}
bi:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aG != 0 {
		goto bj
	}
bk:
	if aF != 0 {
		goto bl
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	m.StepsLeft = b - 1
	Fn5399(m, i)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto N
bh:
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if df == 2 {
		goto bn
	}
	di = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if i == di {
		goto bo
	}
bp:
	dk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if dk != i {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dl
l:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	goto bi
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if dg != i {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+44)) = dh
	goto l
bo:
	dj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dj
	goto bp
bj:
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = aF
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = aG
	goto bm
}
func Fn6275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bC, ax, c, bD, ay, az, bE, bF, bG, bH, aA, bI, l, x, bJ int32
	var n, bK, bL, bM, bN, I, y, z, q, J, aB, ac, aC, aD, bO, aE int32
	var aF, d, aG, K, A, ad, ae, aH, bP, bQ, bR, af, bS, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, B, ag, k, aQ, aR, aS, aT, aU, L, N, aV int32
	var bT, aW, C, bU, ah, aX, O, bV, aY, P, bW, aZ, a0, bX, bY, a1 int32
	var bZ, a2, ai, a3, a4, b0, h, D, b1, b2, b3, r, b4, b5, s, b6 int32
	var b7, a5, a6, b8, b9, a7, ca, a8, cb, cc, i, E, Q, aj, ak, cd int32
	var a9, ce, j, al, am, R, S, ba, bb, T, U, bc, cf, bd, F, cg int32
	var an, be, V, ch, bf, W, bg, ci, bh, bi, ao, cj, ck, bj, bk, ap int32
	var cl, aq, cm, bl, X, ar, f, cn, bm, co, cp, Y, cq, bn, bo, bp int32
	var cr, as, bq, cs, br, bs, ct, cu, cv, cw, e, at, Z, au, bt, cx int32
	var cy, av, g, cz, cA, G, cB, cC, t, cD, bu, bv, bw, bx, cE, cF int32
	var aa, cG, u, by, cH, aw, v, bz, ab, w, H, cI, cJ, bA, cK, o int32
	var cL, cM, bB int32
	p = 0
	bC = m.G0
	ax = 32
	c = bC - ax
	m.G0 = c
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, _consts[43])) = p
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	az = bD + 1
	if ay|base.B2i32(uint32(ax) < uint32(az)) == p {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	aA = Fn6249(m, bG, bH)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aA != 0 {
		l = aA
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
	bB = 0
w:
	m.G0 = c + 32
	m.StepsLeft = b
	return bB
l:
	x = l4 + 16
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = l + 56
	bK = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	bM = Fn6253(m, bK, l2, l3, 0, (bJ^-1)<<11&1073741824, l, bL)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	I = l5
	y = p
	z = p
	q = bM
	J = p
	aB = p
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = l2 + z
	aC = 0
	if base.B2i32(I == aC)|base.B2i32(q < aC) != 0 {
		goto y
	}
	if q == 0 {
		goto z
	}
	aE = q
A:
	aF = I
	d = y
	aG = z
	K = aE
	A = J
	ad = aB
	ae = ac
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(bP) < uint32(aH) {
		goto C
	}
	if l6 != 0 {
		goto D
	}
	af = aH
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	bS = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aI = x + bS
	aJ = A - aG + af
	aK = x
	aL = 0
	aM = 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = aK
	aO = base.B2i32(aL == 92)
	aP = aM
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aN
	ag = aP
	k = aJ
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aI) <= uint32(B) {
		goto I
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(aQ != 92)&base.B2i32(aQ != 36) == 0 {
		goto J
	}
	a2 = ag
	ai = B
K:
	a3 = 1
	a4 = ai + a3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aJ = k + a3
	aK = a4
	aL = b0
	aM = a2
	goto F
v:
	bE = 1
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, _consts[47]))
	l = bF
	goto l
a:
	m.StepsLeft = b
	return 0
b:
	cL = *(*int32)(unsafe.Add(a, _consts[47]))
	if cL != l {
		goto L
	}
m:
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(ay)
	bB = o
	goto w
n:
	H = 0
	if w == H {
		o = H
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cI&64 != 0 {
		o = H
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	bA = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		o = H
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, w)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	o = H
	goto b
e:
	if v != -36 {
		goto M
	}
	ab = 5
f:
	*(*int32)(unsafe.Add(a, _consts[43])) = ab
	w = aw
	goto n
c:
	aw = 0
	v = K
	goto e
g:
	bt = 0
	if base.B2i32(l1 == bt)|e == bt {
		goto N
	}
	av = l3 - at
	g = av + Z
	if e != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	aa = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aa))) = 94489280513
	u = aa
h:
	by = u + 16
	if av != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(g+by))) = uint8(cH)
	o = u
	goto b
y:
	if q == -1 {
		e = y
		at = z
		Z = J
		au = ac
		goto g
	}
	if I != 0 {
		aw = y
		v = q
		goto e
	}
	e = y
	at = z
	Z = J
	au = ac
	goto g
z:
	aD = 0
	m.StepsLeft = b - 1
	Fn10345(m, aD, 8, 8445609, aD)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aE = az
	goto A
o:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	cv = Fn6253(m, ct, l2, l3, bs, 1073741824, l, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	I = X
	y = i
	z = f
	q = cv
	J = ar
	aB = E
	goto x
R:
	if X != 0 {
		goto S
	}
	bp = 0
T:
	if bp != 0 {
		aw = i
		v = Y
		goto e
	}
	if uint32(l3) <= uint32(f) {
		e = i
		at = f
		Z = ar
		au = bm
		goto g
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if cr&8 != 0 {
		goto U
	}
	br = 1
V:
	bs = br + f
	goto o
C:
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
	w = d
	goto n
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bQ + 1
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	af = bR
	goto E
W:
	if uint32(k) < uint32(ad) {
		i = d
		E = ad
		goto d
	}
	if uint32(k) < 2147483636 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8688021, c)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto W
J:
	if aO&1 != 0 {
		goto Y
	}
	aT = c + 24
	aU = c + 28
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if aV == L {
		P = L
		goto i
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aW = base.B2i32(aV != 123) | base.B2i32(bT != 36)
	if aW != 0 {
		goto Z
	}
	C = N + 1
aa:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	ah = (bU - 48) & 255
	if 9 < uint32(ah) {
		P = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if 9 < uint32((aX-48)&255) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah*10 + aX - 48
	O = C + 3
ac:
	if aW != 0 {
		goto ad
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bV != 125 {
		P = L
		goto i
	}
	aY = O + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aY
	P = 1
i:
	if P == 0 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aZ < K {
		goto ag
	}
	a1 = k
ah:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = bZ
	ag = 0
	k = a1
	goto H
Y:
	aR = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aR
	aS = 0
	aN = aR
	aO = aS
	aP = aS
	goto G
Z:
	C = N
	goto aa
ab:
	O = C + 2
	goto ac
ad:
	aY = O
	goto ae
af:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = 0
	ai = bW
	goto K
ag:
	a0 = n + aZ<<3
	bX = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = bX + k - bY
	goto ah
d:
	Q = l2 + af - ae
	if 0 < Q {
		goto ai
	}
	aj = A
aj:
	ak = i + aj + 16
	if ag&1 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	j = ak
	al = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = al
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aI) <= uint32(R) {
		goto al
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(S != 92)&base.B2i32(S != 36) == 0 {
		goto am
	}
	bh = R
	bi = S
an:
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bh + ao
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bi)
	cj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj-ao))))
	j = j + ao
	al = ck
	goto p
q:
	i = s
	E = h
	goto d
X:
	h = k << 1
	if d == 0 {
		goto ao
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b2&64 != 0 {
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3 != 1 {
		goto r
	}
	m.StepsLeft = b - 1
	r = Fn4995(m, d, 1, h, 24)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b5 & -513
	i = r
	E = h
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	i = D
	E = h
	goto d
ao:
	m.StepsLeft = b - 1
	D = Fn4990(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if D != 0 {
		goto ap
	}
	goto c
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a7&64 != 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = ca - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto c
	}
	if a7&128 != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	s = Fn4990(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if s == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = b7 + 1
	if a5 != 0 {
		goto ar
	}
as:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if b8&64 != 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b9 - 1
	goto q
ar:
	a6 = 16
	base.MemoryCopy(m, s+a6, d+a6, a5)
	goto as
aq:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
ai:
	if Q != 0 {
		goto at
	}
au:
	aj = Q + A
	goto aj
at:
	base.MemoryCopy(m, i+A+16, ae, Q)
	goto au
t:
	X = aF - 1
	ar = bl + aj
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if f != cn {
		goto av
	}
	bm = l2 + f
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	Y = Fn6253(m, co, l2, l3, f, -1073741816, l, cp)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bn = 0
	if X != 0 {
		goto aw
	}
	bo = bn
ax:
	if bo != 0 {
		aF = X
		d = i
		aG = f
		K = Y
		A = ar
		ad = E
		ae = bm
		goto B
	}
	goto R
ak:
	cd = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	a9 = cd + 1
	if a9 != 0 {
		goto ay
	}
az:
	ce = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bl = ce
	goto t
ay:
	base.MemoryCopy(m, ak, x, a9)
	goto az
al:
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(cm)
	bl = j - ak
	goto t
aA:
	cl = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	aq = cl - ap
	if aq != 0 {
		goto aB
	}
aC:
	j = aq + j
	al = am
	goto p
aD:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if K <= bj {
		goto j
	}
	bk = n + bj<<3
	ap = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ap == -1 {
		goto j
	}
	goto aA
am:
	if am&255 == 92 {
		goto aE
	}
	ba = c + 24
	bb = c + 28
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if bc == T {
		W = T
		goto k
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bd = base.B2i32(bc != 123) | base.B2i32(cf != 36)
	if bd != 0 {
		goto aF
	}
	F = U + 1
aG:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	an = (cg - 48) & 255
	if 9 < uint32(an) {
		W = T
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = an
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if 9 < uint32((be-48)&255) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = an*10 + be - 48
	V = F + 3
aI:
	if bd != 0 {
		goto aJ
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ch != 125 {
		W = T
		goto k
	}
	bf = V + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bf
	W = 1
k:
	if W != 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	bh = bg
	bi = ci
	goto an
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R + 1
	*(*uint8)(unsafe.Add(a, uint32(j-1))) = uint8(S)
	am = 0
	goto j
aF:
	F = U
	goto aG
aH:
	V = F + 2
	goto aI
aJ:
	bf = V
	goto aK
aB:
	base.MemoryCopy(m, j, l2+ap, aq)
	goto aC
av:
	bs = f
	goto o
aw:
	bo = base.B2i32(bn <= Y)
	goto ax
S:
	bp = base.B2i32(Y != -1)
	goto T
U:
	as = 0
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = as + 1
	cs = int32(*(*int8)(unsafe.Add(a, uint32(as+(f+(l2+1))))))
	if cs < -64 {
		as = bq
		goto aL
	}
	br = bq
	goto V
N:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if cx&64 != 0 {
		o = l1
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cy + 1
	o = l1
	goto b
O:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cz&64 != 0 {
		goto u
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if cA != 1 {
		goto u
	}
	m.StepsLeft = b - 1
	G = Fn4983(m, e, 1, g, 24)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	cC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cC & -513
	u = G
	goto h
u:
	m.StepsLeft = b - 1
	t = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(g) < uint32(bu) {
		goto aM
	}
	bv = bu
aN:
	bw = bv + 1
	if bw != 0 {
		goto aO
	}
aP:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if cE&64 != 0 {
		u = t
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cF - 1
	u = t
	goto h
aM:
	bv = g
	goto aN
aO:
	bx = 16
	base.MemoryCopy(m, t+bx, e+bx, bw)
	goto aP
P:
	base.MemoryCopy(m, by+Z, au, av)
	goto Q
aQ:
	if uint32(v+23) < 21 {
		goto aR
	}
	bz = 1
aS:
	ab = bz
	goto f
M:
	if v == -47 {
		ab = 2
		goto f
	}
	if v != -53 {
		goto aQ
	}
	ab = 3
	goto f
aR:
	bz = 4
	goto aS
L:
	m.StepsLeft = b - 1
	Fn6250(m, l)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn6322(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gh, bB, bC, bD, gi, bE, bF, S, bG, gj, bH, bI, bJ, y, bK, bL int32
	var bM, av, bN, l, gk, gl, aw, ax, bO, aa, ab, gm, bP, bQ, bR, gn int32
	var bS, gp, gq, bT, bU, gr, bV, ay, ac, bW, bX, gs, bY, gt, gu, bZ int32
	var gv, az, gw, b0, A, gx, b1, gy, b2, gz, gA, b3, gB, gC, gD, gE int32
	var gF, gG, gH, b4, gI, gJ, gK, b5, gL, gM, gN, q, c, b6, b7, b8 int32
	var gO, gP, b9, gQ, gR, ca, cb, gS, gT, gU, gV, cc, cd, ce, o, gW int32
	var gX, gY, gZ, g0, g1, cf, g2, t, g3, g4, g5, g6, g7, B, g8, g9 int32
	var ha, z, k, r, ad, h, hb, hc, hd, cg, C, D, he, aA, aB, ch int32
	var ci, cj, aC, ck, cl, cm, cn, co, aD, i, hf, cp, hg, cq, hh, cr int32
	var hi, cs, hj, ct, hk, cu, hl, cv, hm, cw, hn, cx, ho, cy, hp, cz int32
	var hq, cA, hr, cB, hs, cC, ht, cD, hu, aE, cE, cF, cG, ae, af, cH int32
	var aF, E, cI, cJ, cK, cL, f, cM, cN, cO, hv, cP, hw, cQ, hx, cR int32
	var hy, cS, hz, cT, hA, cU, hB, cV, hC, cW, hD, cX, hE, cY, hF, cZ int32
	var hG, c0, hH, c1, hI, c2, hJ, c3, c4, hK, ag, aG, c5, c6, ah, aH int32
	var T, aI, aJ, c7, c8, c9, aK, da, db, dc, aL, dd, de, hL, aM, df int32
	var dg, dh, di, aN, aO, dj, F, dk, dl, hM, dm, hN, dn, hO, do, hP int32
	var aP, dp, dq, dr, U, aQ, ds, hQ, dt, du, aR, dv, dw, dx, aS, dy int32
	var dz, hR, aT, dA, dB, dC, dD, aU, aV, dE, G, dF, dG, hS, dH, hT int32
	var dI, hU, dJ, hV, aW, dK, dL, dM, aX, aY, dN, hW, hX, dO, dP, dQ int32
	var aZ, hY, hZ, h0, h1, dR, h2, H, dS, h3, h4, h5, ai, a0, dT, h6 int32
	var u, I, h7, h8, a1, h9, a2, a3, dU, dV, aj, ia, a4, ib, ic, id int32
	var ie, dW, ig, dX, dY, dZ, a5, v, ih, ii, ij, ik, il, ak, im, in int32
	var d0, al, a6, d1, d2, io, d3, am, ip, V, W, n, a7, e, iq, w int32
	var ir, is, it, d4, J, K, iu, a8, a9, d5, d6, d7, ba, d8, d9, ea int32
	var eb, ec, bb, j, iv, ed, iw, ee, ix, ef, iy, eg, iz, eh, iA, ei int32
	var iB, ej, iC, ek, iD, el, iE, em, iF, en, iG, eo, iH, ep, iI, eq int32
	var iJ, er, iK, bc, es, et, eu, an, ao, ev, bd, L, ew, ex, ey, ez int32
	var g, eA, eB, eC, iL, eD, iM, eE, iN, eF, iO, eG, iP, eH, iQ, eI int32
	var iR, eJ, iS, eK, iT, eL, iU, eM, iV, eN, iW, eO, iX, eP, iY, eQ int32
	var iZ, eR, eS, i0, ap, be, eT, eU, aq, bf, X, bg, bh, eV, eW, eX int32
	var bi, eY, eZ, e0, bj, e1, e2, i1, bk, e3, e4, e5, e6, bl, bm, e7 int32
	var N, e8, e9, i2, fa, i3, fb, i4, fc, i5, bn, fd, fe, ff, Y, bo int32
	var fg, i6, fh, fi, bp, fj, fk, fl, bq, fm, fn, i7, br, fo, fp, fq int32
	var fr, bs, bt, fs, O, ft, fu, i8, fv, i9, fw, ja, fx, jb, bu, fy int32
	var fz, fA, bv, bw, fB, jc, jd, fC, fD, fE, bx, je, jf, jg, jh, ji int32
	var fF, jj, fG, fH, fI, Z, jk, by, ar, fJ, jl, jm, fK, P, fL, fM int32
	var as, jn, jo, x, fN, jp, jq, Q, jr, at, js, fO, fP, fQ, jt, fR int32
	var ju, jv, fS, fT, jw, fU, bz, au, fV, fW, jx, fX, jy, jz, fY, jA int32
	var fZ, jB, f0, R, jC, f1, jD, f2, jE, f3, jF, f4, f5, jG, jH, jI int32
	var jJ, jK, jL, s, d, f6, f7, f8, jM, jN, f9, jO, jP, ga, gb, jQ int32
	var jR, jS, jT, gc, gd, ge, p, jU, jV, jW, jX, jY, jZ, gf, j0, gg int32
	var bA int32
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = gh - 5
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bB) < uint32(bC) {
		goto w
	}
	bD = bC
x:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(gi)+4))
	bF = base.B2i32(l1 == 4)
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	bH = int32(uint32(gj+42) >> 3)
	if uint32(bG) < uint32(bH) {
		ai = S
		a0 = 1
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	y = bI - bJ
	if uint32(y) <= 65534 {
		goto z
	}
	av = 65535
A:
	bN = bG - bH
	if uint32(av) < uint32(bN) {
		goto B
	}
	l = bN
C:
	gk = base.B2i32(uint32(l) < uint32(y))
	if gk == 0 {
		goto D
	}
	aw = 0
E:
	if uint32(l) < uint32(bD) {
		goto F
	}
G:
	bO = 0
	aa = aw & bF
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	if 14 <= ab {
		goto H
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))))
	bV = int32(int64(gr) | int64(aa<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(bV)
	ay = bV
	ac = ab + 3
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = ac
	if 9 <= ac {
		goto J
	}
	if ac <= 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bZ + 1
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bZ+gv))) = uint8(ay)
e:
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(az)
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = az
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b0 + A
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = (gw-A)&7 + A
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(b0+gx))) = uint8(bO)
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b1 + A
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(b1+gy))) = uint8(az)
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b2 + A
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gA = 65535
	*(*uint8)(unsafe.Add(a, uint32(b2+gz))) = uint8(gA)
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b3 + A
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gC = 255
	*(*uint8)(unsafe.Add(a, uint32(b3+gB))) = uint8(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gD + bO
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(gE+gF-4))) = uint8(l)
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b4 = 8
	gI = int32(uint32(l) >> (uint(b4) % 32))
	*(*uint8)(unsafe.Add(a, uint32(gG+gH-3))) = uint8(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b5 = l ^ -1
	*(*uint8)(unsafe.Add(a, uint32(gJ+gK-2))) = uint8(b5)
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gN = int32(uint32(b5) >> (uint(b4) % 32))
	*(*uint8)(unsafe.Add(a, uint32(gL+gM-1))) = uint8(gN)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(q)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if b6 == 16 {
		goto K
	}
	if b6 < 8 {
		goto L
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cb + 1
	gS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(cb+gS))) = uint8(gT)
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = uint16(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	cc = gV - 8
M:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = cc
L:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if uint32(cd) < uint32(ce) {
		goto N
	}
	o = ce
O:
	if o == 0 {
		goto f
	}
	if o != 0 {
		goto P
	}
Q:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gY + o
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gZ + o
	g0 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = g0 + o
	g1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g1 - o
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cf - o
	if cf != o {
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g2
f:
	if bI != bJ {
		goto R
	}
	z = l
S:
	if z != 0 {
		goto T
	}
U:
	if aa == 0 {
		goto y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = h5
	a0 = 0
d:
	dT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if dT == bE {
		goto V
	}
	u = bE - dT
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(I) <= uint32(u) {
		goto W
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(u) < uint32(h9-a2) {
		a4 = a2
		goto g
	}
	a3 = a2 - I
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a3
	if a3 != 0 {
		goto X
	}
Y:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if uint32(dV) <= 1 {
		goto Z
	}
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if uint32(ia) <= uint32(aj) {
		a4 = aj
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = aj
	a4 = aj
g:
	if u != 0 {
		goto ab
	}
ac:
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dW = ie + u
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = dW
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	dY = ig - dX
	if uint32(u) < uint32(dY) {
		goto ad
	}
	dZ = dY
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = dZ + dX
	a5 = dW
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a5
	v = a5
ag:
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if uint32(ih) < uint32(v) {
		goto ah
	}
ai:
	if a0 != 0 {
		goto aj
	}
	gg = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = 8
	bA = gg
h:
	m.StepsLeft = b
	return bA
w:
	bD = bB
	goto x
z:
	bK = 65535
	bL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(bK-y) <= uint32(bL) {
		goto al
	}
	bM = bL + y
am:
	av = bM
	goto A
al:
	bM = bK
	goto am
B:
	l = av
	goto C
D:
	gl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aw = base.B2i32(gl == l-y)
	goto E
F:
	ax = 0
	if (bF|base.B2i32(l != ax))&base.B2i32(l1 != ax)&aw == ax {
		ai = S
		a0 = 1
		goto d
	}
	goto G
H:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))))
	bP = int32(int64(gm) | int64(aa<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bQ + bR
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bQ+gn))) = uint8(bP)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bS + bR
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(bS+gp))) = uint8(gq)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	bU = int32(uint32(aa&65535) >> (uint(16-bT) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(bU)
	ay = bU
	ac = bT - 13
	goto I
J:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bW + bX
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bW+gs))) = uint8(ay)
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bY + bX
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(bY+gt))) = uint8(gu)
	goto e
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7 + b8
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(b7+gO))) = uint8(gP)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b9 + b8
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(b9+gQ))) = uint8(gR)
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = uint16(ca)
	cc = ca
	goto M
N:
	o = cd
	goto O
P:
	gW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, gW, gX, o)
	goto Q
R:
	if uint32(l) < uint32(y) {
		goto an
	}
	t = y
ao:
	if t != 0 {
		goto ap
	}
aq:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g7 + t
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = g8 + t
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g9 - t
	ha = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ha + t
	z = l - t
	goto S
an:
	t = l
	goto ao
ap:
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, g4, g5+g6, t)
	goto aq
T:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ad != 0 {
		goto ar
	}
	H = k
	dS = r
as:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = z + dS
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h3 - z
	h4 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = h4 + z
	goto U
ar:
	if uint32(ad) < uint32(z) {
		goto at
	}
	h = z
au:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ad - h
	if h != 0 {
		goto av
	}
aw:
	hc = *(*int32)(unsafe.Add(a, uint32(k)+28))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+24))
	switch hd - 1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
i:
	h0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h0 + h
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h1 + h
	dR = *(*int32)(unsafe.Add(a, uint32(l0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	H = dR
	dS = h2
	goto as
at:
	h = ad
	goto au
av:
	hb = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, r, hb, h)
	goto aw
ay:
	hY = *(*int32)(unsafe.Add(a, uint32(k)+48))
	m.StepsLeft = b - 1
	hZ = Fn2087(m, hY, r, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hZ
	goto i
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(k)+48))
	C = cg & 65535
	D = int32(uint32(cg) >> 16)
	if h == 1 {
		goto az
	}
	if r != 0 {
		goto aA
	}
	dQ = 1
aB:
	aZ = dQ
j:
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aZ
	goto i
az:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aA = C + he
	if 65520 < uint32(aA) {
		goto aC
	}
	aB = aA
aD:
	ch = aB + D
	ci = ch << 16
	if 65520 < uint32(ch) {
		goto aE
	}
	cj = ci
aF:
	aZ = cj | aB
	goto j
aC:
	aB = aA - 65521
	goto aD
aE:
	cj = ci + 983040
	goto aF
aA:
	if 16 <= uint32(h) {
		goto aG
	}
	if h == 0 {
		U = C
		aQ = D
		goto k
	}
	c8 = h & 3
	if c8 == 0 {
		goto aH
	}
	c9 = h
	aK = r
	da = C
	db = D
	dc = c8
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	dd = aK + aL
	de = c9 - aL
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aM = da + hL
	df = aM + db
	dg = dc - aL
	if dg != 0 {
		c9 = de
		aK = dd
		da = aM
		db = df
		dc = dg
		goto aI
	}
	dh = de
	di = dd
	aN = aM
	aO = df
aJ:
	if uint32(h) < 4 {
		U = aN
		aQ = aO
		goto k
	}
	dj = dh
	F = di
	dk = aN
	dl = aO
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	dm = dk + hM
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	dn = dm + hN
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	do = dn + hO
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	aP = do + hP
	dp = aP + (do + (dn + (dm + dl)))
	dq = 4
	dr = dj - dq
	if dr != 0 {
		dj = dr
		F = F + dq
		dk = aP
		dl = dp
		goto aK
	}
	U = aP
	aQ = dp
k:
	ds = 65521
	hQ = base.I32_rem_u_s(aQ, ds)
	if 65520 < uint32(U) {
		goto aL
	}
	dt = U
aM:
	aZ = hQ<<16 | dt
	goto j
l:
	dQ = dP<<16 | dO
	goto aB
a:
	dN = 65521
	hW = base.I32_rem_u_s(aY, dN)
	hX = base.I32_rem_u_s(aX, dN)
	dO = hX
	dP = hW
	goto l
m:
	if uint32(T) < 4 {
		aX = aU
		aY = aV
		goto a
	}
	dE = dC
	G = dD
	dF = aU
	dG = aV
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	dH = dF + hS
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	dI = dH + hT
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	dJ = dI + hU
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	aW = dJ + hV
	dK = aW + (dJ + (dI + (dH + dG)))
	dL = 4
	dM = dE - dL
	if dM != 0 {
		dE = dM
		G = G + dL
		dF = aW
		dG = dK
		goto aN
	}
	aX = aW
	aY = dK
	goto a
aO:
	du = T
	aR = aH
	dv = aI
	dw = aJ
	dx = c7
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	dy = aR + aS
	dz = du - aS
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aT = dv + hR
	dA = aT + dw
	dB = dx - aS
	if dB != 0 {
		du = dz
		aR = dy
		dv = aT
		dw = dA
		dx = dB
		goto aP
	}
	dC = dz
	dD = dy
	aU = aT
	aV = dA
	goto m
aG:
	if 5552 <= uint32(h) {
		goto aQ
	}
	cI = r
	cJ = h
	cK = C
	cL = D
aR:
	f = cI
	cM = cJ
	cN = cK
	cO = cL
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	cP = cN + hv
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	cQ = cP + hw
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	cR = cQ + hx
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	cS = cR + hy
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cT = cS + hz
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cU = cT + hA
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cV = cU + hB
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	cW = cV + hC
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	cX = cW + hD
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	cY = cX + hE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(f+10))))
	cZ = cY + hF
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	c0 = cZ + hG
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	c1 = c0 + hH
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	c2 = c1 + hI
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+14))))
	c3 = c2 + hJ
	c4 = 15
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(f+c4))))
	ag = c3 + hK
	aG = cP + cO + cQ + cR + cS + cT + cU + cV + cW + cX + cY + cZ + c0 + c1 + c2 + c3 + ag
	c5 = 16
	c6 = f + c5
	ah = cM - c5
	if uint32(c4) < uint32(ah) {
		f = c6
		cM = ah
		cN = ag
		cO = aG
		goto aS
	}
	if ah == 0 {
		aX = ag
		aY = aG
		goto a
	}
	aH = c6
	T = ah
	aI = ag
	aJ = aG
aT:
	c7 = T & 3
	if c7 != 0 {
		goto aO
	}
	dC = T
	dD = aH
	aU = aI
	aV = aJ
	goto m
aQ:
	aC = r
	ck = h
	cl = C
	cm = D
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = cl
	co = cm
	aD = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = aC + aD
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cp = cn + hf
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	cq = cp + hg
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	cr = cq + hh
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	cs = cr + hi
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	ct = cs + hj
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	cu = ct + hk
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	cv = cu + hl
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	cw = cv + hm
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	cx = cw + hn
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	cy = cx + ho
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(i+10))))
	cz = cy + hp
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	cA = cz + hq
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	cB = cA + hr
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(i+13))))
	cC = cB + hs
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(i+14))))
	cD = cC + ht
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(i+15))))
	aE = cD + hu
	cE = cp + co + cq + cr + cs + ct + cu + cv + cw + cx + cy + cz + cA + cB + cC + cD + aE
	cF = aD + 16
	if cF != 5552 {
		cn = aE
		co = cE
		aD = cF
		goto aV
	}
	cG = 65521
	ae = base.I32_rem_u_s(cE, cG)
	af = base.I32_rem_u_s(aE, cG)
	cH = 5552
	aF = aC + cH
	E = ck - cH
	if 5551 < uint32(E) {
		aC = aF
		ck = E
		cl = af
		cm = ae
		goto aU
	}
	if E == 0 {
		dO = af
		dP = ae
		goto l
	}
	if uint32(E) < 16 {
		aH = aF
		T = E
		aI = af
		aJ = ae
		goto aT
	}
	cI = aF
	cJ = E
	cK = af
	cL = ae
	goto aR
aH:
	dh = h
	di = r
	aN = C
	aO = D
	goto aJ
aL:
	dt = U - ds
	goto aM
V:
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = h6
	goto ag
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = 2
	if I != 0 {
		goto aW
	}
aX:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a1
	a5 = a1
	goto af
aW:
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	base.MemoryCopy(m, h7, h8-I, I)
	goto aX
X:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, dU, I+dU, a3)
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = dV + 1
	goto aa
ab:
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ic = *(*int32)(unsafe.Add(a, uint32(l0)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	base.MemoryCopy(m, ib+a4, id-u, u)
	goto ac
ad:
	dZ = u
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = v
	goto ai
aY:
	m.StepsLeft = b
	return 0
aj:
	switch l1 {
	case 0, 4:
		goto n
	default:
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	if ij != 0 {
		goto n
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if v == ik {
		m.StepsLeft = b
		return 1
	}
n:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ak = il - v
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	in = *(*int32)(unsafe.Add(a, uint32(im)+4))
	if uint32(in) <= uint32(ak) {
		V = ak
		W = v
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d0 < al {
		V = ak
		W = v
		goto b
	}
	a6 = v - al
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d0 - al
	if a6 != 0 {
		goto aZ
	}
a0:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if uint32(d2) <= 1 {
		goto a1
	}
a2:
	io = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d3 = io + ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if uint32(ip) <= uint32(am) {
		V = d3
		W = am
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = am
	V = d3
	W = am
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(V) < uint32(a7) {
		goto a3
	}
	e = a7
a4:
	if e != 0 {
		goto a5
	}
	Z = W
a6:
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if uint32(jk) < uint32(Z) {
		goto a7
	}
a8:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ar = Z - by
	fJ = 65535
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	fK = jl - int32(uint32(jm+42)>>3)
	if uint32(fJ) <= uint32(fK) {
		goto a9
	}
	P = fK
ba:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(P) < uint32(fL) {
		goto bb
	}
	fM = fL
bc:
	if uint32(ar) < uint32(fM) {
		goto bd
	}
be:
	if uint32(ar) < uint32(P) {
		goto bf
	}
	x = P
bg:
	fN = 0
	if l1 != 4 {
		Q = fN
		goto o
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	if jq != 0 {
		Q = fN
		goto o
	}
	Q = base.B2i32(uint32(ar) <= uint32(P))
o:
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	if 14 <= at {
		goto bh
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))))
	fU = int32(int64(jw) | int64(Q<<(uint(at)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(fU)
	bz = fU
	au = at + 3
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = au
	if 9 <= au {
		goto bj
	}
	if au <= 0 {
		goto p
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fY + 1
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(fY+jA))) = uint8(bz)
p:
	fZ = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(fZ)
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f0 + R
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = (jB-R)&7 + R
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(f0+jC))) = uint8(x)
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f1 + R
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f2 = 8
	jE = int32(uint32(x) >> (uint(f2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f1+jD))) = uint8(jE)
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f3 + R
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f4 = x ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(f3+jF))) = uint8(f4)
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f5 + R
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jH = int32(uint32(f4) >> (uint(f2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(f5+jG))) = uint8(jH)
	if x != 0 {
		goto bk
	}
bl:
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jK + x
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = jL + x
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(s)+28))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if f6 == 16 {
		goto bm
	}
	if f6 < 8 {
		goto bn
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gb + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(gb+jQ))) = uint8(jR)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = uint16(jS)
	jT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	gc = jT - 8
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = gc
bn:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if uint32(gd) < uint32(ge) {
		goto bp
	}
	p = ge
bq:
	if p == 0 {
		goto q
	}
	if p != 0 {
		goto br
	}
bs:
	jW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = jW + p
	jX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jX + p
	jY = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = jY + p
	jZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = jZ - p
	gf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gf - p
	if gf != p {
		goto q
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j0
q:
	if Q == 0 {
		goto aY
	}
	gg = 2
	goto ak
aZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, d1, al+d1, a6)
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = d2 + 1
	goto a2
a3:
	e = V
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a7 - e
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = iq + W
	if e != 0 {
		goto bt
	}
bu:
	is = *(*int32)(unsafe.Add(a, uint32(n)+28))
	it = *(*int32)(unsafe.Add(a, uint32(is)+24))
	switch it - 1 {
	case 0:
		goto bv
	case 1:
		goto bw
	default:
	}
r:
	jg = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = jg + e
	jh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = jh + e
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	fF = ji + e
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = fF
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	fH = jj - fG
	if uint32(e) < uint32(fH) {
		goto bx
	}
	fI = fH
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = fI + fG
	Z = fF
	goto a6
bt:
	ir = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, w, ir, e)
	goto bu
bw:
	je = *(*int32)(unsafe.Add(a, uint32(n)+48))
	m.StepsLeft = b - 1
	jf = Fn2087(m, je, w, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = jf
	goto r
bv:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	J = d4 & 65535
	K = int32(uint32(d4) >> 16)
	if e == 1 {
		goto bz
	}
	if w != 0 {
		goto bA
	}
	fE = 1
bB:
	bx = fE
s:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bx
	goto r
bz:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a8 = J + iu
	if 65520 < uint32(a8) {
		goto bC
	}
	a9 = a8
bD:
	d5 = a9 + K
	d6 = d5 << 16
	if 65520 < uint32(d5) {
		goto bE
	}
	d7 = d6
bF:
	bx = d7 | a9
	goto s
bC:
	a9 = a8 - 65521
	goto bD
bE:
	d7 = d6 + 983040
	goto bF
bA:
	if 16 <= uint32(e) {
		goto bG
	}
	if e == 0 {
		Y = J
		bo = K
		goto t
	}
	eW = e & 3
	if eW == 0 {
		goto bH
	}
	eX = e
	bi = w
	eY = J
	eZ = K
	e0 = eW
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = 1
	e1 = bi + bj
	e2 = eX - bj
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bk = eY + i1
	e3 = bk + eZ
	e4 = e0 - bj
	if e4 != 0 {
		eX = e2
		bi = e1
		eY = bk
		eZ = e3
		e0 = e4
		goto bI
	}
	e5 = e2
	e6 = e1
	bl = bk
	bm = e3
bJ:
	if uint32(e) < 4 {
		Y = bl
		bo = bm
		goto t
	}
	e7 = e5
	N = e6
	e8 = bl
	e9 = bm
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	fa = e8 + i2
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	fb = fa + i3
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	fc = fb + i4
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	bn = fc + i5
	fd = bn + (fc + (fb + (fa + e9)))
	fe = 4
	ff = e7 - fe
	if ff != 0 {
		e7 = ff
		N = N + fe
		e8 = bn
		e9 = fd
		goto bK
	}
	Y = bn
	bo = fd
t:
	fg = 65521
	i6 = base.I32_rem_u_s(bo, fg)
	if 65520 < uint32(Y) {
		goto bL
	}
	fh = Y
bM:
	bx = i6<<16 | fh
	goto s
u:
	fE = fD<<16 | fC
	goto bB
c:
	fB = 65521
	jc = base.I32_rem_u_s(bw, fB)
	jd = base.I32_rem_u_s(bv, fB)
	fC = jd
	fD = jc
	goto u
v:
	if uint32(X) < 4 {
		bv = bs
		bw = bt
		goto c
	}
	fs = fq
	O = fr
	ft = bs
	fu = bt
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	fv = ft + i8
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	fw = fv + i9
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	fx = fw + ja
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	bu = fx + jb
	fy = bu + (fx + (fw + (fv + fu)))
	fz = 4
	fA = fs - fz
	if fA != 0 {
		fs = fA
		O = O + fz
		ft = bu
		fu = fy
		goto bN
	}
	bv = bu
	bw = fy
	goto c
bO:
	fi = X
	bp = bf
	fj = bg
	fk = bh
	fl = eV
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = 1
	fm = bp + bq
	fn = fi - bq
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	br = fj + i7
	fo = br + fk
	fp = fl - bq
	if fp != 0 {
		fi = fn
		bp = fm
		fj = br
		fk = fo
		fl = fp
		goto bP
	}
	fq = fn
	fr = fm
	bs = br
	bt = fo
	goto v
bG:
	if 5552 <= uint32(e) {
		goto bQ
	}
	ew = w
	ex = e
	ey = J
	ez = K
bR:
	g = ew
	eA = ex
	eB = ey
	eC = ez
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	eD = eB + iL
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	eE = eD + iM
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	eF = eE + iN
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	eG = eF + iO
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	eH = eG + iP
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	eI = eH + iQ
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	eJ = eI + iR
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	eK = eJ + iS
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	eL = eK + iT
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	eM = eL + iU
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(g+10))))
	eN = eM + iV
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(g+11))))
	eO = eN + iW
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	eP = eO + iX
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(g+13))))
	eQ = eP + iY
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+14))))
	eR = eQ + iZ
	eS = 15
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+eS))))
	ap = eR + i0
	be = eD + eC + eE + eF + eG + eH + eI + eJ + eK + eL + eM + eN + eO + eP + eQ + eR + ap
	eT = 16
	eU = g + eT
	aq = eA - eT
	if uint32(eS) < uint32(aq) {
		g = eU
		eA = aq
		eB = ap
		eC = be
		goto bS
	}
	if aq == 0 {
		bv = ap
		bw = be
		goto c
	}
	bf = eU
	X = aq
	bg = ap
	bh = be
bT:
	eV = X & 3
	if eV != 0 {
		goto bO
	}
	fq = X
	fr = bf
	bs = bg
	bt = bh
	goto v
bQ:
	ba = w
	d8 = e
	d9 = J
	ea = K
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = d9
	ec = ea
	bb = 0
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = ba + bb
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ed = eb + iv
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	ee = ed + iw
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	ef = ee + ix
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	eg = ef + iy
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	eh = eg + iz
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	ei = eh + iA
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	ej = ei + iB
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	ek = ej + iC
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	el = ek + iD
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	em = el + iE
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(j+10))))
	en = em + iF
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	eo = en + iG
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(j+12))))
	ep = eo + iH
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(j+13))))
	eq = ep + iI
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+14))))
	er = eq + iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(j+15))))
	bc = er + iK
	es = ed + ec + ee + ef + eg + eh + ei + ej + ek + el + em + en + eo + ep + eq + er + bc
	et = bb + 16
	if et != 5552 {
		eb = bc
		ec = es
		bb = et
		goto bV
	}
	eu = 65521
	an = base.I32_rem_u_s(es, eu)
	ao = base.I32_rem_u_s(bc, eu)
	ev = 5552
	bd = ba + ev
	L = d8 - ev
	if 5551 < uint32(L) {
		ba = bd
		d8 = L
		d9 = ao
		ea = an
		goto bU
	}
	if L == 0 {
		fC = ao
		fD = an
		goto u
	}
	if uint32(L) < 16 {
		bf = bd
		X = L
		bg = ao
		bh = an
		goto bT
	}
	ew = bd
	ex = L
	ey = ao
	ez = an
	goto bR
bH:
	e5 = e
	e6 = w
	bl = J
	bm = K
	goto bJ
bL:
	fh = Y - fg
	goto bM
bx:
	fI = e
	goto by
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = Z
	goto a8
a9:
	P = fJ
	goto ba
bb:
	fM = P
	goto bc
bd:
	as = 0
	if base.B2i32(l1 == as)|base.B2i32(base.B2i32(l1 == 4)|base.B2i32(Z != by) == as) != 0 {
		bA = as
		goto h
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l0)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	if jo != 0 {
		bA = as
		goto h
	}
	goto be
bf:
	x = ar
	goto bg
bh:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))))
	fO = int32(int64(js) | int64(Q<<(uint(at)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(fO)
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fP + fQ
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(fP+jt))) = uint8(fO)
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fR + fQ
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(fR+ju))) = uint8(jv)
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	fT = int32(uint32(Q&65535) >> (uint(16-fS) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = uint16(fT)
	bz = fT
	au = fS - 13
	goto bi
bj:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fV + fW
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(fV+jx))) = uint8(bz)
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fX + fW
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(fX+jy))) = uint8(jz)
	goto p
bk:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, jI+jJ, jr+by, x)
	goto bl
bm:
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f8 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f7 + f8
	jM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(f7+jM))) = uint8(jN)
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f9 + f8
	jO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(f9+jO))) = uint8(jP)
	ga = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = uint16(ga)
	gc = ga
	goto bo
bp:
	p = gd
	goto bq
br:
	jU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, jU, jV, p)
	goto bs
}
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bt, h, p, bu, bv, bw, bx, G, aC, by, bz, bA, aD, aE, aF int32
	var s, H, I, J, K, aG, aH, bB, bC, q, Y, c, bD, aI, aJ, bE int32
	var z, aK, L, bF, bG, aL, i, bH, bI, bJ, aM, aN, aO, aP, Z, bK int32
	var aa, ab, r, bL, j, bM, aQ, aR, ac, bN, bO, bP, aS, bQ, t, aT int32
	var bR, bS, N, bT, bU, bV, ad, aU, aV, bW, A, ae, aW, bX, k, bY int32
	var af, aX, aY, bZ, u, b0, b1, aZ, b2, b3, a0, O, a1, B, b4, b5 int32
	var b6, P, b7, b8, a2, b9, ca, a3, cb, cc, cd, ag, ce, cf, cg, a4 int32
	var a5, a6, ah, ai, aj, Q, ch, ci, cj, R, a7, f, g, e, n, a8 int32
	var ck, C, a9, S, ba, bb, cl, T, cm, bc, bd, cn, ak, be, o, co int32
	var al, bf, cp, cq, D, v, bg, cr, d, cs, ct, cu, cv, cw, cx, l int32
	var cy, am, bh, bi, cz, cA, E, bj, bk, an, bl, ao, ap, aq, U, bm int32
	var ar, as, at, bn, au, av, aw, V, bo, ax, ay, bp, cB, cC, cD, W int32
	var az, cE, bq, cF, cG, aA, br, cH, cI, aB, w, x, y, cJ, cK, cL int32
	var cM, cN, cO, X, cP, cQ, bs int32
	_, _, _, _ = bI, b0, cf, cP
	F = 0
	bt = m.G0
	h = bt - 32
	m.G0 = h
	if l6 != 0 {
		goto t
	}
	p = F
u:
	m.StepsLeft = b - 1
	bu = Fn6514(m, p)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bw = Fn2362(m, h+16, 128, 20)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto v
	}
	G = l0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G != 0 {
		goto x
	}
	aD = F
	aE = F
	aF = F
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	H = aD
	I = aE
	J = aF
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = h + 16
	aG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aG == 0 {
		goto z
	}
	aH = aG - 1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aH
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+12))
	q = bB + bC*aH
A:
	if q == 0 {
		X = s
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch bD - 1 {
	case 0:
		goto B
	default:
		goto b
	case 2:
		goto C
	case 7:
		goto D
	case 9:
		goto E
	}
t:
	p = l6 + 8
	goto u
a:
	m.StepsLeft = b
	return 0
k:
	m.G0 = h + 32
	m.StepsLeft = b
	return bs
v:
	bs = 4
	goto k
f:
	m.StepsLeft = b - 1
	cP = Fn2336(m, h+16, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bs = X
	goto k
c:
	X = 4
	goto f
x:
	aC = 0
	m.StepsLeft = b - 1
	by = Fn6944(m, h+16, G, aC, l2, aC, l5)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)+24))
	G = bA
	goto w
z:
	q = 0
	goto A
h:
	Q = ai
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != 0 {
		goto G
	}
	if s != 0 {
		X = s
		goto f
	}
	R = 0
	a7 = c - -64
	f = H
	g = I
	e = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(a7)))
	if n == 0 {
		aD = f
		aE = g
		aF = e
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if a8 == 0 {
		goto I
	}
	C = a8
J:
	if C != 37 {
		goto K
	}
	a9 = 0
L:
	if 36 < uint32(C) {
		goto M
	}
	S = C*40 + 10613120
N:
	ba = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bb = h + 12
	if bb != 0 {
		goto O
	}
P:
	if 17 <= uint32(ba) {
		goto Q
	}
	T = S
R:
	cm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cm != 0 {
		goto S
	}
	o = T
T:
	co = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if al == 0 {
		goto U
	}
	cp = *(*int32)(unsafe.Add(a, uint32(al)))
	cq = *(*int32)(unsafe.Add(a, uint32(al)+4))
	D = cp
	v = cq
V:
	if base.B2i32(2147483646 < uint32(co))|base.B2i32(2147483646 < uint32(v)) != 0 {
		s = 3
		H = f
		I = g
		J = e
		goto b
	}
	bg = 4
	cr = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	d = m.T0[cr].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if d == 0 {
		s = bg
		H = f
		I = g
		J = e
		goto b
	}
	base.MemoryFill(m, d, int32(0), int32(52))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	cv = Fn5506(m, ct, o, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cv
	if uint32(v) <= 7 {
		goto W
	}
	m.StepsLeft = b - 1
	bi = Fn5420(m, l1, D, v)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if bi != 0 {
		E = bi
		goto i
	}
X:
	m.StepsLeft = b - 1
	Fn5399(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	s = bg
	H = f
	I = g
	J = e
	goto b
l:
	ah = aI
	ai = aT
	aj = i
	goto h
D:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	ag = Fn5422(m, l1, cd)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if ag == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cf = Fn5432(m, Y, ag)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	a4 = 65535
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(a4) <= uint32(a5) {
		goto Y
	}
	a6 = a5
Z:
	*(*uint16)(unsafe.Add(a, uint32(ag)+56)) = uint16(a6)
	goto b
E:
	a0 = 10779128
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O != 37 {
		goto aa
	}
	a1 = 0
ab:
	if 36 < uint32(O) {
		goto ac
	}
	B = O*40 + 10613120
ad:
	if B == 0 {
		P = a0
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b4 == 0 {
		P = a0
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if uint32(b5) < 17 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	P = b6
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b8 != 0 {
		goto af
	}
	a2 = 0
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ca != 0 {
		goto ah
	}
	a3 = 0
ai:
	m.StepsLeft = b - 1
	cb = Fn5397(m, l1, P, a2, a3)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto c
	}
	goto b
C:
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 2147483646 < uint32(A) {
		goto aj
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aW = 0
	if base.B2i32(l3 == aW)|base.B2i32(7 < uint32(A)) == aW {
		goto ak
	}
	m.StepsLeft = b - 1
	aY = Fn5420(m, l1, ae, A)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if aY == 0 {
		goto c
	}
	u = aY
m:
	m.StepsLeft = b - 1
	b0 = Fn5432(m, Y, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aZ) < 65535 {
		goto al
	}
	b2 = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+56)) = uint16(b2)
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = b3
	goto b
B:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aJ != 0 {
		goto am
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = bE
an:
	if z != 198 {
		goto ao
	}
	aK = 0
ap:
	if 197 < uint32(z) {
		goto aq
	}
	L = z*40 + 10618816
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if 17 <= uint32(bF) {
		goto as
	}
	aL = L
at:
	m.StepsLeft = b - 1
	i = Fn5414(m, l1, 0, aL, 0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bI = Fn5432(m, Y, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aM = 65535
	aN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aM) <= uint32(aN) {
		goto au
	}
	aO = aN
av:
	*(*uint16)(unsafe.Add(a, uint32(i)+56)) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l4 == 0 {
		t = aP
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Z == bK {
		t = aP
		goto g
	}
	switch Z - 2 {
	case 0:
		t = bu
		goto g
	case 1:
		goto aw
	case 2:
		aa = 8522060
		ab = 12487472
		r = 26
		goto n
	default:
	}
	aa = 8509363
	ab = 12487464
	r = 28
n:
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	j = Fn4978(m, r&56+24)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aQ = j + 16
	if r != 0 {
		goto ax
	}
ay:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+r))) = uint8(aR)
	m.StepsLeft = b - 1
	ac = Fn6516(m, p, aR, j)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bO&64 != 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = bP - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
o:
	if ac == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bL
	t = ac
g:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bR != 181 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bS != 2 {
		goto l
	}
	if l4 != 0 {
		goto aA
	}
	ad = i
aB:
	aU = 1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aV == 0 {
		ah = aU
		ai = aT
		aj = ad
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	ah = aU
	ai = bW
	aj = ad
	goto h
am:
	z = aJ
	goto an
ao:
	aK = z
	goto ap
aq:
	L = aK
	goto ar
as:
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	aL = bG
	goto at
au:
	aO = aM
	goto av
aw:
	aa = 8635263
	ab = 12487468
	r = 34
	goto n
ax:
	base.MemoryCopy(m, aQ, aa, r)
	goto ay
az:
	t = 0
	goto g
aA:
	m.StepsLeft = b - 1
	N = Fn5417(m, l1)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = i
	m.StepsLeft = b - 1
	Fn6546(m, l6, i)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6544(m, l6, i, N)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ad = N
	goto aB
aj:
	X = 3
	goto f
ak:
	bX = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	k = m.T0[bX].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	af = 0
	base.MemoryFill(m, k, af, int32(60))
	aX = k + 44
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aX
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 10465352
	if base.B2i32(ae == af)|base.B2i32(A == af) != 0 {
		u = k
		goto m
	}
	base.MemoryCopy(m, aX, ae, A)
	u = k
	goto m
al:
	*(*uint16)(unsafe.Add(a, uint32(u)+56)) = uint16(aZ)
	goto b
aa:
	a1 = O
	goto ab
ac:
	B = a1
	goto ad
ae:
	P = B
	goto j
af:
	a2 = b7
	goto ag
ah:
	a3 = b9
	goto ai
Y:
	a6 = a4
	goto Z
G:
	m.StepsLeft = b - 1
	ch = Fn6944(m, h+16, Q, Z, aj, t, ah&1)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	Q = cj
	goto F
I:
	ck = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = ck
	goto J
K:
	a9 = C
	goto L
M:
	S = a9
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	goto P
Q:
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	T = cl
	goto R
S:
	bc = 58
	m.StepsLeft = b - 1
	bd = Fn10588(m, T, bc)
	a = m.M
	b = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cn == bc {
		goto aC
	}
	ak = 0
aD:
	if ak != 0 {
		goto aE
	}
	be = T
aF:
	o = be
	goto T
aC:
	ak = bd
	goto aD
aE:
	be = ak + 1
	goto aF
U:
	bf = 0
	D = bf
	v = bf
	goto V
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = d
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bk == 7 {
		goto aG
	}
	if bj == 0 {
		w = f
		x = g
		y = e
		goto d
	}
	switch bk - 5 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
		w = f
		x = g
		y = e
	}
d:
	if R == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
aK:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cJ != 2 {
		goto e
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if cK != 105 {
		goto e
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cL != 100 {
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cM != 0 {
		goto e
	}
	if aI&1 == 0 {
		goto aL
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
e:
	R = d
	a7 = n + 68
	f = w
	g = x
	e = y
	goto H
W:
	cx = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	l = m.T0[cx].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if l == 0 {
		goto X
	}
	am = 0
	base.MemoryFill(m, l, am, int32(60))
	bh = l + 44
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = bh
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 10465352
	if base.B2i32(D == am)|base.B2i32(v == am) != 0 {
		E = l
		goto i
	}
	base.MemoryCopy(m, bh, D, v)
	E = l
	goto i
aG:
	if bj == 0 {
		goto aM
	}
aN:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(at == 0)|base.B2i32(at != bn) != 0 {
		ax = at
		ay = bn
		goto q
	}
	au = o + 1
	av = 8443008
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if V == 0 {
		ax = V
		ay = aw
		goto q
	}
	bo = 1
	if V == aw {
		au = au + bo
		av = av + bo
		goto aO
	}
	ax = V
	ay = aw
q:
	if ax-ay != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	cC = Fn6517(m, p)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	W = cC
	az = e
r:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = W
	cE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cE
	w = f
	x = g
	y = az
	goto d
aM:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(an == 0)|base.B2i32(an != bl) != 0 {
		ar = an
		as = bl
		goto s
	}
	ao = o + 1
	ap = 8443008
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if U == 0 {
		ar = U
		as = aq
		goto s
	}
	bm = 1
	if U == aq {
		ao = ao + bm
		ap = ap + bm
		goto aQ
	}
	ar = U
	as = aq
s:
	if ar-as != 0 {
		w = f
		x = g
		y = e
		goto d
	}
	goto aN
aP:
	if e != 0 {
		W = e
		az = e
		goto r
	}
	m.StepsLeft = b - 1
	bp = Fn6521(m, p, 8443007, 8680781)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	W = bp
	az = bp
	goto r
aI:
	if g == 0 {
		goto aR
	}
	aB = g
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aB
	w = f
	x = aB
	y = e
	goto d
aH:
	if f == 0 {
		goto aT
	}
	aA = f
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA
	w = aA
	x = g
	y = e
	goto d
aT:
	m.StepsLeft = b - 1
	bq = Fn6521(m, p, 8514386, 8514363)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = cG
	aA = bq
	goto aU
aR:
	m.StepsLeft = b - 1
	br = Fn6521(m, p, 8509289, 8568525)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = cI
	aB = br
	goto aS
aJ:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = d
	goto aK
aL:
	m.StepsLeft = b - 1
	cN = Fn5349(m, 0, l1, D, d)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto e
	}
	goto p
	goto p
}
func Fn7742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, b0, b1, b2, b3, f, af, ag, b4, b5, b6, b7, b8, b9, aO, ca int32
	var cb, cc, cd, ce, H, aP, aQ, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var D, co, cp, cq, aR, cr, g, cs, aS, ah, ct, cu, cv, cw, cx, cy int32
	var aT, cz, cA, cB, cC, cD, I, ai, cE, cF, aU, q, aV, cG, aW, y int32
	var aX, aY, aZ, J, K, L, c, a0, E, a1, az, i, aj, cH, ak, cI int32
	var cJ, cK, cL, cM, cN, a2, cO, cP, cQ, cR, cS, N, a3, r, cT, cU int32
	var cV, cW, s, cX, cY, a4, cZ, al, a5, c0, c1, c2, c3, aA, c4, am int32
	var c5, c6, c7, c8, c9, a6, O, a7, aB, da, db, a8, dc, dd, a9, ba int32
	var bb, bc, bd, l, F, aC, z, aD, aE, an, j, de, ao, df, dg, dh int32
	var di, dj, dk, be, dl, dm, dn, do, dp, P, bf, t, dq, dr, ds, dt int32
	var u, du, dv, bg, dw, ap, bh, dx, dy, dz, dA, aF, dB, aq, dC, dD int32
	var dE, dF, dG, bi, Q, bj, bk, R, aG, S, dH, ar, dI, dJ, dK, dL int32
	var dM, dN, bl, dO, dP, dQ, dR, dS, T, bm, U, dT, dU, bn, dV, bo int32
	var n, bp, dW, dX, bq, dY, aH, br, A, as, at, dZ, d0, d1, d2, d3 int32
	var d4, bs, d5, d6, d7, d8, d9, V, G, bt, v, w, au, ea, eb, ec int32
	var ed, ee, ef, bu, eg, eh, ei, ej, ek, W, bv, el, bw, em, bx, en int32
	var eo, ep, eq, er, es, et, eu, ev, by, ew, h, ex, ey, ez, bz, bA int32
	var x, bB, eA, bC, B, bD, bE, X, Y, Z, d, bF, aI, bG, aa, k int32
	var av, eB, eC, eD, eE, eF, eG, bH, eH, eI, eJ, eK, eL, ab, bI, aJ int32
	var eM, eN, bJ, eO, bK, bL, bM, bN, bO, aK, o, e, aw, ax, eP, eQ int32
	var eR, eS, eT, eU, bP, eV, eW, eX, eY, eZ, ac, bQ, e0, e1, bR, e2 int32
	var bS, p, bT, e3, e4, bU, e5, aL, bV, aM, C, ay, e6, e7, e8, e9 int32
	var fa, fb, bW, fc, fd, fe, ff, fg, ad, bX, bY, bZ, aN, fh int32
	ae = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if b0 == ae {
		goto E
	}
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = 0
	if l3 == -5 {
		goto G
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if l2 < dZ {
		V = at
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if d0 < l2 {
		V = at
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if l1 < d1 {
		V = at
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if d2 < l1 {
		V = at
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if d3 != 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+l2<<2)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+l1))))
	V = d9
d:
	G = V
I:
	bt = 0
	if base.B2i32(G == l3)|base.B2i32(l1 < bt)|(base.B2i32(l2 < bt)|base.B2i32(as < l1))|base.B2i32(A < l2) != 0 {
		goto a
	}
	if uint32(as) <= 3 {
		goto J
	}
	m.StepsLeft = b - 1
	en = Fn7704(m, A, as)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto b
	}
	if en != 0 {
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	er = base.I32_div_s(ep*eq, int32(4))
	m.StepsLeft = b - 1
	es = Fn7704(m, 16, er)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto b
	}
	if es != 0 {
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	by = 4
	ew = base.I32_div_s(eu*ev, by)
	m.StepsLeft = b - 1
	h = Fn4990(m, ew<<(uint(by)%32))
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto b
	}
	if h == 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = ey * ez
	bA = l2 + 1
	if base.B2i32(bz < 4)|base.B2i32(A <= bA) == 0 {
		goto K
	}
	x = h
L:
	bB = 4
	eA = base.I32_div_s(bz, bB)
	if base.B2i32(A <= l2)|base.B2i32(uint32(h+eA<<(uint(bB)%32)) <= uint32(x)) == 0 {
		goto M
	}
	bC = x
N:
	B = bC
	bD = ae
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) <= uint32(h) {
		aN = h
		goto p
	}
	bE = B - 4
	X = *(*int32)(unsafe.Add(a, uint32(bE)))
	Y = B - 16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = X + Z
	bF = B - 8
	aI = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = B - 12
	aa = *(*int32)(unsafe.Add(a, uint32(bG)))
	k = aa
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k < 0 {
		goto r
	}
	av = 0
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if d < eB {
		ab = av
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if eC < d {
		ab = av
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if k < eD {
		ab = av
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if eE < k {
		ab = av
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if eF != 0 {
		goto Q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+d<<2)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+k))))
	ab = eL
e:
	bI = ab
R:
	if bI != G {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, k, d, l3)
	a = m.M
	b = m.StepsLeft
	k = k - 1
	goto P
c:
	m.StepsLeft = b
	return
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b1 <= l3 {
		goto c
	}
	goto F
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = b2
	goto c
p:
	m.StepsLeft = b - 1
	Fn4930(m, aN)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	goto a
G:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	if b3 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if l2 < b4 {
		H = ag
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if b5 < l2 {
		H = ag
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if l1 < b6 {
		H = ag
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if b7 < l1 {
		H = ag
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if b8 != 0 {
		goto S
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+l2<<2)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+l1))))
	H = ce
f:
	aP = H
T:
	aQ = 0
	if base.B2i32(aP == -5)|base.B2i32(l1 < aQ)|(base.B2i32(l2 < aQ)|base.B2i32(af < l1))|base.B2i32(f < l2) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cf = Fn7704(m, f, af)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	if cf != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cj = base.I32_div_s(ch*ci, int32(4))
	m.StepsLeft = b - 1
	ck = Fn7704(m, 16, cj)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if ck != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	D = Fn4991(m, cm*cn, 1)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if D == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aR = 4
	cr = base.I32_div_s(cp*cq, aR)
	m.StepsLeft = b - 1
	g = Fn4990(m, cr<<(uint(aR)%32))
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if g == 0 {
		goto U
	}
	aS = l2 + 1
	ah = 0
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if l2 < ct {
		I = ah
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if cu < l2 {
		I = ah
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if l1 < cv {
		I = ah
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if cw < l1 {
		I = ah
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if cx != 0 {
		goto V
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+l2<<2)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+l1))))
	I = cD
g:
	ai = I
W:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = cE * cF
	if base.B2i32(aU < 4)|base.B2i32(f <= aS) == 0 {
		goto X
	}
	q = g
Y:
	aV = 4
	cG = base.I32_div_s(aU, aV)
	if base.B2i32(f <= l2)|base.B2i32(uint32(g+cG<<(uint(aV)%32)) <= uint32(q)) == 0 {
		goto Z
	}
	aW = q
aa:
	y = aW
	aX = ae
	aY = ae
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(g) < uint32(y) {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4930(m, D)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	aN = g
	goto p
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	aO = 2
	ca = *(*int32)(unsafe.Add(a, uint32(b9+l2<<(uint(aO)%32))))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+l1<<(uint(aO)%32))))
	aP = cb
	goto T
b:
	m.StepsLeft = b
	return
U:
	aN = D
	goto p
V:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	aT = 2
	cz = *(*int32)(unsafe.Add(a, uint32(cy+l2<<(uint(aT)%32))))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+l1<<(uint(aT)%32))))
	ai = cA
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	q = g + 16
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	aW = q + 16
	goto aa
s:
	l = ba
	F = i
	aC = bd
	z = bb
	aD = bc
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC == 0 {
		goto ad
	}
	if az < F {
		goto ae
	}
	bk = az
af:
	R = F
	aG = D + (c + f*(F+1))
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == R {
		y = l
		aX = z
		aY = aD
		goto ab
	}
	S = R + 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dH == 0 {
		goto ah
	}
ai:
	R = S
	aG = aG + f
	goto ag
u:
	ba = a9
	bb = E + 1
	bc = aB
	bd = 0
	goto s
v:
	a9 = K
	goto u
aj:
	ba = K
	bb = aX
	bc = aY
	bd = 1
	goto s
ac:
	aZ = y - 4
	J = *(*int32)(unsafe.Add(a, uint32(aZ)))
	K = y - 16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	c = J + L
	a0 = y - 12
	E = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = y - 8
	az = *(*int32)(unsafe.Add(a, uint32(a1)))
	i = E
	aj = D + (c + f*E)
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i < 0 {
		goto q
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cH != 0 {
		goto q
	}
	ak = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if c < cI {
		N = ak
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if cJ < c {
		N = ak
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if i < cK {
		N = ak
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if cL < i {
		N = ak
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if cM != 0 {
		goto al
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+c<<2)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+i))))
	N = cS
h:
	a3 = N
am:
	if a3 != ai {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	if r == 0 {
		goto an
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cU = base.I32_rem_s(i, cT)
	cV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cW = base.I32_rem_s(c, cV)
	m.StepsLeft = b - 1
	s = Fn7727(m, r, cU, cW)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	if s == cX {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if cZ != 0 {
		goto ap
	}
	if a4 != 0 {
		goto aq
	}
	am = r + s<<2
	c5 = *(*int32)(unsafe.Add(a, uint32(am+16)))
	c6 = *(*int32)(unsafe.Add(a, uint32(am+1040)))
	c7 = *(*int32)(unsafe.Add(a, uint32(am+2064)))
	c8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[68])))
	m.StepsLeft = b - 1
	c9 = Fn7722(m, l0, c5, c6, c7, c8)
	a = m.M
	b = m.StepsLeft
	a6 = c9
ar:
	O = a6
i:
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a7)
	m.StepsLeft = b - 1
	Fn7725(m, l0, i, c, O)
	a = m.M
	b = m.StepsLeft
	i = i - a7
	aj = aj + (0 - f)
	goto ak
as:
	if E <= i {
		goto aj
	}
	aB = i + 1
	if E <= aB {
		goto v
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = 4
	dc = base.I32_div_s(da*db, a8)
	if base.B2i32(L < 0)|base.B2i32(uint32(g+dc<<(uint(a8)%32)) <= uint32(K))|base.B2i32(f <= L) != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = aB
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(a1))) = E - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0 - J
	a9 = y
	goto u
q:
	goto as
al:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	a2 = 2
	cO = *(*int32)(unsafe.Add(a, uint32(cN+c<<(uint(a2)%32))))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+i<<(uint(a2)%32))))
	a3 = cP
	goto am
an:
	O = -1
	goto i
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	O = cY
	goto i
ap:
	if a4 != 0 {
		a6 = s
		goto ar
	}
	al = r + s<<2
	a5 = 16
	c0 = *(*int32)(unsafe.Add(a, uint32(al+a5)))
	c1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[68])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al+1040)))
	c3 = *(*int32)(unsafe.Add(a, uint32(al+2064)))
	O = c0<<(uint(a5)%32) + c1<<24 + c2<<8 + c3
	goto i
aq:
	aA = 255
	m.StepsLeft = b - 1
	c4 = Fn7722(m, l0, int32(uint32(s)>>16)&aA, int32(uint32(s)>>8)&aA, s&aA, int32(uint32(s)>>24)&127)
	a = m.M
	b = m.StepsLeft
	O = c4
	goto i
at:
	br = R + 1
	F = R
	aC = 0
	z = br
	aD = br
	goto t
w:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bn = 4
	dV = base.I32_div_s(dT*dU, bn)
	if uint32(g+dV<<(uint(bn)%32)) <= uint32(l) {
		n = l
		goto x
	}
	bo = c + J
	if base.B2i32(bo < 0)|base.B2i32(f <= bo) != 0 {
		n = l
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U - 1
	n = l + 16
x:
	bp = az + 1
	if U <= bp {
		aH = n
		goto y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = 4
	dY = base.I32_div_s(dW*dX, bq)
	if base.B2i32(L < 0)|base.B2i32(uint32(g+dY<<(uint(bq)%32)) <= uint32(n))|base.B2i32(f <= L) != 0 {
		aH = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0 - J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = U - 1
	aH = n + 16
y:
	l = aH
	F = U
	aC = 1
	z = j
	goto t
z:
	U = j
	goto w
ad:
	if af < z {
		goto au
	}
	aE = af
av:
	an = D + (c + f*z)
	j = z
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == j {
		U = aE
		goto w
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if de != 0 {
		goto z
	}
	ao = 0
	df = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if c < df {
		P = ao
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if dg < c {
		P = ao
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if j < dh {
		P = ao
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if di < j {
		P = ao
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if dj != 0 {
		goto ax
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+c<<2)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+j))))
	P = dp
j:
	bf = P
ay:
	if bf != ai {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	if t == 0 {
		goto az
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dr = base.I32_rem_s(j, dq)
	ds = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dt = base.I32_rem_s(c, ds)
	m.StepsLeft = b - 1
	u = Fn7727(m, t, dr, dt)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	if u == du {
		goto aA
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if dw != 0 {
		goto aB
	}
	if bg != 0 {
		goto aC
	}
	aq = t + u<<2
	dC = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(aq+1040)))
	dE = *(*int32)(unsafe.Add(a, uint32(aq+2064)))
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	m.StepsLeft = b - 1
	dG = Fn7722(m, l0, dC, dD, dE, dF)
	a = m.M
	b = m.StepsLeft
	bi = dG
aD:
	Q = bi
k:
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bj)
	m.StepsLeft = b - 1
	Fn7725(m, l0, j, c, Q)
	a = m.M
	b = m.StepsLeft
	an = an + f
	j = j + bj
	goto aw
au:
	aE = z
	goto av
ax:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	be = 2
	dl = *(*int32)(unsafe.Add(a, uint32(dk+c<<(uint(be)%32))))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+j<<(uint(be)%32))))
	bf = dm
	goto ay
az:
	Q = -1
	goto k
aA:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	Q = dv
	goto k
aB:
	if bg != 0 {
		bi = u
		goto aD
	}
	ap = t + u<<2
	bh = 16
	dx = *(*int32)(unsafe.Add(a, uint32(ap+bh)))
	dy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[68])))
	dz = *(*int32)(unsafe.Add(a, uint32(ap+1040)))
	dA = *(*int32)(unsafe.Add(a, uint32(ap+2064)))
	Q = dx<<(uint(bh)%32) + dy<<24 + dz<<8 + dA
	goto k
aC:
	aF = 255
	m.StepsLeft = b - 1
	dB = Fn7722(m, l0, int32(uint32(u)>>16)&aF, int32(uint32(u)>>8)&aF, u&aF, int32(uint32(u)>>24)&127)
	a = m.M
	b = m.StepsLeft
	Q = dB
	goto k
ae:
	bk = F
	goto af
ah:
	ar = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if c < dI {
		T = ar
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if dJ < c {
		T = ar
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if S < dK {
		T = ar
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if dL < S {
		T = ar
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if dM != 0 {
		goto aE
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+c<<2)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+S))))
	T = dS
l:
	bm = T
aF:
	if bm == ai {
		goto at
	}
	goto ai
aE:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	bl = 2
	dO = *(*int32)(unsafe.Add(a, uint32(dN+c<<(uint(bl)%32))))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+S<<(uint(bl)%32))))
	bm = dP
	goto aF
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	bs = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+l2<<(uint(bs)%32))))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+l1<<(uint(bs)%32))))
	G = d6
	goto I
J:
	v = l2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = l1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 0
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if v < ea {
		W = au
		goto m
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if eb < v {
		W = au
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if w < ec {
		W = au
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if ed < w {
		W = au
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if ee != 0 {
		goto aI
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+v<<2)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej+w))))
	W = ek
m:
	bv = W
aJ:
	if bv != G {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, w, v, l3)
	a = m.M
	b = m.StepsLeft
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bw = 1
	if w < el-bw {
		w = w + bw
		goto aH
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = 1
	if v < em-bx {
		v = v + bx
		goto aG
	}
	goto a
aI:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	bu = 2
	eg = *(*int32)(unsafe.Add(a, uint32(ef+v<<(uint(bu)%32))))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+w<<(uint(bu)%32))))
	bv = eh
	goto aJ
K:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	x = h + 16
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(x))) = bA
	bC = x + 16
	goto N
aK:
	if aa <= k {
		goto aL
	}
	aJ = k + 1
	if aa <= aJ {
		goto A
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bJ = 4
	eO = base.I32_div_s(eM*eN, bJ)
	if base.B2i32(Z < 0)|base.B2i32(uint32(h+eO<<(uint(bJ)%32)) <= uint32(Y))|base.B2i32(A <= Z) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	*(*int32)(unsafe.Add(a, uint32(bF))) = aa - 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0 - X
	bK = B
aM:
	bL = bK
	bM = aa + 1
	bN = aJ
	bO = 0
aN:
	aK = bO
	o = bL
	e = bM
	aw = bN
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 0 {
		goto aO
	}
	if aI < e {
		goto aP
	}
	bV = aI
aQ:
	aM = e
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV == aM {
		B = o
		bD = aw
		goto O
	}
	C = aM + 1
	ay = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if d < e6 {
		ad = ay
		goto n
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if e7 < d {
		ad = ay
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if C < e8 {
		ad = ay
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if e9 < C {
		ad = ay
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if fa != 0 {
		goto aS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+d<<2)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+C))))
	ad = fg
n:
	bX = ad
aT:
	if bX != G {
		aM = C
		goto aR
	}
	bY = C
	bZ = C
aU:
	aK = 0
	e = bY
	aw = bZ
	goto B
r:
	goto aK
Q:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	bH = 2
	eH = *(*int32)(unsafe.Add(a, uint32(eG+d<<(uint(bH)%32))))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+k<<(uint(bH)%32))))
	bI = eI
	goto R
A:
	bK = Y
	goto aM
aL:
	bL = Y
	bM = k
	bN = bD
	bO = 1
	goto aN
aO:
	if as < e {
		goto aV
	}
	ax = 0
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
	if d < eP {
		ac = ax
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	if eQ < d {
		ac = ax
		goto o
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if e < eR {
		ac = ax
		goto o
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if eS < e {
		ac = ax
		goto o
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if eT != 0 {
		goto aW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+d<<2)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+e))))
	ac = eZ
o:
	bQ = ac
aX:
	if bQ == G {
		m.StepsLeft = b - 1
		Fn7725(m, l0, e, d, l3)
		a = m.M
		b = m.StepsLeft
		bY = e + 1
		bZ = aw
		goto aU
	}
aV:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bR = 4
	e2 = base.I32_div_s(e0*e1, bR)
	if uint32(h+e2<<(uint(bR)%32)) <= uint32(o) {
		p = o
		goto C
	}
	bS = d + X
	if base.B2i32(bS < 0)|base.B2i32(A <= bS) != 0 {
		p = o
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e - 1
	p = o + 16
C:
	bT = aI + 1
	if e <= bT {
		aL = p
		goto D
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = 4
	e5 = base.I32_div_s(e3*e4, bU)
	if base.B2i32(Z < 0)|base.B2i32(uint32(h+e5<<(uint(bU)%32)) <= uint32(p))|base.B2i32(A <= Z) != 0 {
		aL = p
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0 - X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e - 1
	aL = p + 16
D:
	aK = 1
	o = aL
	goto B
aW:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	bP = 2
	eV = *(*int32)(unsafe.Add(a, uint32(eU+d<<(uint(bP)%32))))
	eW = *(*int32)(unsafe.Add(a, uint32(eV+e<<(uint(bP)%32))))
	bQ = eW
	goto aX
aP:
	bV = e
	goto aQ
aS:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	bW = 2
	fc = *(*int32)(unsafe.Add(a, uint32(fb+d<<(uint(bW)%32))))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+C<<(uint(bW)%32))))
	bX = fd
	goto aT
}
func Fn7836(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var b, X, bv, h, A, t, B, Y, Z, u, n, C, aa, ab, bw, ac int32
	var ad, bx, ae, by, o, af, bz, D, ag, ah, ai, aj, E, ak, al, am int32
	var an, ao, v, p, F, ap, bA, bB, bC, aq, bD, q, bE, bF, G, ar int32
	var as, at, au, H, av, aw, ax, ay, w, I, i, az, bG, aA, aB, bH int32
	var aC, aD, bI, aE, aF, aG, bJ, J, aH, aI, aJ, aK, aL, aM, aN, bK int32
	var aO, bL, bM, bN, bO, K, bP, bQ, j, g, aP, bR, bS, bT, aQ, aR int32
	var bU, L, bV, bW, aS, aT, x, aU, aV, bX, d, e, aW, bY, bZ, b0 int32
	var b1, b2, b3, N, aX, b4, aY, b5, aZ, b6, a0, b7, O, b8, b9, a1 int32
	var ca, cb, cc, a2, P, a3, a4, a5, cd, ce, a6, a7, a8, a9, cf, ba int32
	var f, Q, bb, r, bc, bd, be, bf, bg, R, s, bh, bi, cg, bj, bk int32
	var ch, y, ci, bl, S, cj, bm, bn, T, bo, bp, ck, bq, cl, br, k int32
	var l, bs, cm, cn, U, V, co, cp, bt, cq, cr, cs, bu, W, z int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if X == 0 {
		goto k
	}
	if base.B2i32(l2 == 0)|base.B2i32(X != 2) != 0 {
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch bM - 8 {
	case 0:
		goto l
	default:
	case 8:
		goto m
	}
d:
	ca = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ca)
	cb = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	a2 = cc << 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(a2)
	P = a2 & 252
	if 8 <= uint32(P) {
		goto n
	}
	z = int32(uint32(P*b+7) >> 3)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
f:
	m.StepsLeft = c
	return
g:
	if l2 == 0 {
		goto f
	}
	switch bb - 8 {
	case 0:
		goto o
	default:
	case 8:
		goto p
	}
b:
	cq = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(cq)
	cr = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	bu = cs << 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(bu)
	W = bu & 254
	if 8 <= uint32(W) {
		goto q
	}
	z = int32(uint32(W*b+7) >> 3)
	goto e
a:
	Q = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	bb = Q
	r = f
	goto g
h:
	a9 = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if int32(uint32(cf)>>(uint(a7)%32))&a9 != 0 {
		goto r
	}
	ba = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(a6-a9))) = uint8(ba)
	f = t
	goto a
i:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	ce = int32(uint32(cd)>>(uint(a4)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(a3-1))) = uint8(ce)
	f = E
	goto a
k:
	if l2 != 0 {
		goto t
	}
	h = 0
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if 7 < uint32(A) {
		bb = A
		r = h
		goto g
	}
	switch A - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		f = h
		goto a
	case 3:
		goto x
	}
t:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	h = bv
	goto u
x:
	H = h & 15 * 17
	if b == 0 {
		f = H
		goto a
	}
	av = b << 2 & 4
	aw = 1
	ax = b - aw
	ay = l1 + int32(uint32(ax)>>(uint(aw)%32))
	if ax != 0 {
		goto y
	}
	aL = ay
	aM = av
	aN = l1 + b
z:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aO = int32(uint32(bK) >> (uint(aM) % 32))
	bL = aO&15 | aO<<4
	*(*uint8)(unsafe.Add(a, uint32(aN-1))) = uint8(bL)
	f = H
	goto a
w:
	E = h & 3 * 85
	if b == 0 {
		f = E
		goto a
	}
	ak = 1
	al = b - ak
	am = l1 + int32(uint32(al)>>2)
	an = 6
	ao = (b<<(uint(ak)%32) + an ^ -1) & an
	if al == 0 {
		goto A
	}
	v = l1 + b - 2
	p = ao
	F = am
	ap = b & -2
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bB = int32(uint32(bA)>>(uint(p)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(bB)
	bC = base.B2i32(p == 6)
	aq = F - bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if p == 6 {
		goto C
	}
	q = p + 2
D:
	bE = int32(uint32(bD)>>(uint(q)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bE)
	bF = base.B2i32(q == 6)
	if q == 6 {
		goto E
	}
	G = q + 2
F:
	ar = aq - bF
	as = 2
	at = v - as
	au = ap - as
	if au != 0 {
		v = at
		p = G
		F = ar
		ap = au
		goto B
	}
	if b&1 == 0 {
		f = E
		goto a
	}
	a3 = at + 2
	a4 = G
	a5 = ar
	goto i
v:
	if h&1 != 0 {
		goto G
	}
	t = 0
H:
	if b == 0 {
		f = t
		goto a
	}
	B = b - 1
	Y = l1 + int32(uint32(B)>>3)
	Z = (B ^ -1) & 7
	if B == 0 {
		goto I
	}
	u = l1 + b - 2
	n = Z
	C = Y
	aa = b & -2
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if int32(uint32(bw)>>(uint(n)%32))&ab != 0 {
		goto K
	}
	ac = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(u+ab))) = uint8(ac)
	ad = 0
	bx = base.B2i32(n == 7)
	ae = C - bx
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if n == 7 {
		goto M
	}
	o = n + 1
N:
	if int32(uint32(by)>>(uint(o)%32))&1 != 0 {
		goto O
	}
	af = ad
P:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(af)
	bz = base.B2i32(o == 7)
	if o == 7 {
		goto Q
	}
	D = o + 1
R:
	ag = ae - bz
	ah = 2
	ai = u - ah
	aj = aa - ah
	if aj != 0 {
		u = ai
		n = D
		C = ag
		aa = aj
		goto J
	}
	if b&1 == 0 {
		f = t
		goto a
	}
	a6 = ai + 2
	a7 = D
	a8 = ag
	goto h
G:
	t = 255
	goto H
I:
	a6 = l1 + b
	a7 = Z
	a8 = Y
	goto h
K:
	ac = -1
	goto L
M:
	o = ad
	goto N
O:
	af = -1
	goto P
Q:
	D = 0
	goto R
A:
	a3 = l1 + b
	a4 = ao
	a5 = am
	goto i
C:
	q = 0
	goto D
E:
	G = 0
	goto F
y:
	w = l1 + b - 2
	I = ay
	i = av
	az = b & -2
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aA = int32(uint32(bG) >> (uint(i) % 32))
	aB = 4
	bH = aA&15 | aA<<(uint(aB)%32)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(bH)
	aC = 0
	aD = I - base.B2i32(i != aC)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if i != 0 {
		goto T
	}
	aE = aB
U:
	aF = int32(uint32(bI) >> (uint(aE) % 32))
	aG = 4
	bJ = aF&15 | aF<<(uint(aG)%32)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bJ)
	if i != 0 {
		goto V
	}
	J = 0
W:
	aH = 2
	aI = w - aH
	aJ = aD - base.B2i32(i == 0)
	aK = az - aH
	if aK != 0 {
		w = aI
		I = aJ
		i = J
		az = aK
		goto S
	}
	if b&1 == 0 {
		f = H
		goto a
	}
	aL = aJ
	aM = J
	aN = aI + 2
	goto z
T:
	aE = aC
	goto U
V:
	J = aG
	goto W
m:
	if b == 0 {
		goto d
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	x = 8
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = bX + l1 - 6
	e = b<<3 + l1 - x
	aW = b
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if int32(uint32(aV)>>(uint(x)%32)) != bY {
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if bZ != aV&255 {
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if int32(uint32(aU)>>(uint(x)%32)) != b0 {
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if b1 != aU&255 {
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if int32(uint32(aT)>>(uint(x)%32)) != b2 {
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	if b3 == aT&255 {
		N = 0
		goto Y
	}
c:
	N = 255
Y:
	*(*uint8)(unsafe.Add(a, uint32(e+6))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(e+7))) = uint8(N)
	aX = 5
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aX))))
	*(*uint8)(unsafe.Add(a, uint32(e+aX))) = uint8(b4)
	aY = 4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+aY))) = uint8(b5)
	aZ = 3
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(e+aZ))) = uint8(b6)
	a0 = 2
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+a0))))
	*(*uint8)(unsafe.Add(a, uint32(e+a0))) = uint8(b7)
	O = 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	*(*uint8)(unsafe.Add(a, uint32(e+O))) = uint8(b8)
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b9)
	a1 = aW - O
	if a1 != 0 {
		d = d - 6
		e = e - 8
		aW = a1
		goto X
	}
	goto d
l:
	if b == 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	K = 255
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	j = b<<2 + l1 - 4
	g = bN + l1 - 3
	aP = b
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bR != bO&K {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if bS != bP&K {
		goto j
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if bT == bQ&K {
		aQ = 0
		goto aa
	}
j:
	aQ = 255
aa:
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(aQ)
	aR = 2
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g+aR))))
	*(*uint8)(unsafe.Add(a, uint32(j+aR))) = uint8(bU)
	L = 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g+L))))
	*(*uint8)(unsafe.Add(a, uint32(j+L))) = uint8(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bW)
	aS = aP - L
	if aS != 0 {
		j = j - 4
		g = g - 3
		aP = aS
		goto Z
	}
	goto d
n:
	z = int32(uint32(P)>>3) * b
	goto e
r:
	ba = -1
	goto s
p:
	if b == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = br + l1 - 2
	l = br<<1 + l1 - 4
	bs = b
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cm == int32(uint32(r)>>8) {
		goto ac
	}
ad:
	U = 255
ae:
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(U)
	V = 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k+V))))
	*(*uint8)(unsafe.Add(a, uint32(l+V))) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cp)
	bt = bs - V
	if bt != 0 {
		k = k - 2
		l = l - 4
		bs = bt
		goto ab
	}
	goto b
o:
	if b == 0 {
		goto b
	}
	bc = l1 + b
	bd = 1
	be = l1 + b<<(uint(bd)%32)
	if b != bd {
		goto af
	}
	bn = bc
	T = be
ag:
	bo = 1
	bp = bn - bo
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if ck != r&255 {
		goto ah
	}
	bq = 0
ai:
	*(*uint8)(unsafe.Add(a, uint32(T-bo))) = uint8(bq)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint8)(unsafe.Add(a, uint32(T-2))) = uint8(cl)
	goto b
af:
	bf = r & 255
	bg = b & -2
	R = bc
	s = be
aj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = 1
	bi = R - bh
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cg != bf {
		goto ak
	}
	bj = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(s-bh))) = uint8(bj)
	bk = 2
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(s-bk))) = uint8(ch)
	y = R - bk
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ci != bf {
		goto am
	}
	bl = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(s-3))) = uint8(bl)
	S = s - 4
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cj)
	bm = bg - 2
	if bm != 0 {
		bg = bm
		R = y
		s = S
		goto aj
	}
	if b&1 == 0 {
		goto b
	}
	bn = y
	T = S
	goto ag
ak:
	bj = -1
	goto al
am:
	bl = -1
	goto an
ah:
	bq = -1
	goto ai
ac:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if cn == r&255 {
		U = 0
		goto ae
	}
	goto ad
q:
	z = int32(uint32(W)>>3) * b
	goto e
}
func Fn8022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bD, g, c, bE, as, bF, d, bG, bH, bI, N, x, y, bJ, bK int32
	var at, bL, bM, au, av, aw, l, O, ax, ay, bN, az, bO, aA, bP, bQ int32
	var P, bR, aB, bS, bT, bU, aC, aD, Q, bV, bW, bX, bY, bZ, b0, z int32
	var b1, q, e, p, b2, b3, b4, b5, b6, b7, n, b8, b9, aE, ca, aF int32
	var cb, cc, cd, ce, aG, cf, aH, R, S, cg, ch, ci, cj, A, aI, ck int32
	var cl, cm, cn, aJ, T, aK, aL, aM, aN, aO, B, aP, co, cp, cq, cr int32
	var cs, aQ, U, ct, cu, cv, aR, cw, cx, o, V, cy, cz, s, aS, aT int32
	var W, X, cA, cB, cC, cD, cE, cF, aU, aV, cG, Y, Z, cH, aW, aX int32
	var aa, aY, aZ, cI, cJ, cK, cL, cM, cN, C, cO, h, a0, cP, cQ, a1 int32
	var ab, D, ac, cR, cS, ad, ae, af, a2, a3, a4, ag, a5, a6, E, a7 int32
	var a8, cT, cU, cV, cW, cX, cY, a9, ba, bb, ah, bc, ai, aj, cZ, bd int32
	var c0, c1, i, c2, c3, be, c4, c5, c6, c7, F, ak, c8, bf, c9, da int32
	var db, G, al, am, dc, dd, de, bg, bh, df, f, bi, dg, t, bj, dh int32
	var an, bk, bl, di, dj, bm, u, ao, dk, bn, dl, dm, dn, do, dp, v int32
	var dq, dr, bo, r, ds, bp, ap, dt, bq, du, dv, dw, dx, dy, dz, dA int32
	var j, br, dB, H, dC, dD, bs, bt, bu, aq, I, J, bv, dE, dF, bw int32
	var dG, K, dH, bx, dI, by, bz, L, ar, bA, dJ, bB, dK, bC, dL, dM int32
	var dN, dO, w int32
	_ = cX
	k = 0
	bD = m.G0
	g = bD - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	if l0 == k {
		w = k
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn4990(m, 52)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if c == 0 {
		w = k
		goto e
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(as)
	bF = m.G0
	d = bF - 96
	m.G0 = d
	m.StepsLeft = b - 1
	bG = Fn7775(m, d - -64, 18, l0)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG <= 17 {
		goto t
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+66)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(y)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+67)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bJ
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+69)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bK
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+71)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(at)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+72)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bL
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+74)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bM
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+76)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+78)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+81)))
	ax = O & 15
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(ax)
	ay = 1
	bN = int32(uint32(O)>>4) & ay
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(bN)
	az = -1
	bO = int32(uint32(O^az)>>5) & ay
	*(*uint8)(unsafe.Add(a, uint32(c)+35)) = uint8(bO)
	if aw != 0 {
		goto u
	}
	aA = av
v:
	if aA == 0 {
		goto w
	}
	if 2 <= uint32(x) {
		goto x
	}
	if 11 < uint32(y) {
		goto j
	}
	P = int32(1) << (uint(y) % 32)
	if P&514 == 0 {
		goto y
	}
	if base.B2i32(x != 1)|base.B2i32(l != 8) != 0 {
		goto k
	}
	aB = at - 15
	if 17 < uint32(aB) {
		goto k
	}
	if int32(1)<<(uint(aB)%32)&131587 != 0 {
		goto h
	}
k:
	m.StepsLeft = b - 1
	Fn7709(m, 4, 8742432, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
d:
	z = -1
i:
	m.G0 = d + 96
	if z < 0 {
		goto z
	}
	q = m.G0
	e = q + -64
	m.G0 = e
	p = -1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	b4 = Fn7704(m, b2, b3)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		i = p
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = b6 * b7
	m.StepsLeft = b - 1
	b8 = Fn7704(m, n, 4)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		i = p
		goto c
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aE
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ca == aE {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF <= 0 {
		i = p
		goto c
	}
	m.StepsLeft = b - 1
	cb = Fn7704(m, aF, 4)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		i = p
		goto c
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aG = Fn4990(m, ce<<2)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aG
	if aG == 0 {
		i = p
		goto c
	}
	aH = int32(uint32(cd+7) >> 3)
	R = 0
	S = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S < cg {
		goto B
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cu == 0 {
		goto l
	}
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(cv)
l:
	m.StepsLeft = b - 1
	aR = Fn4990(m, n<<2)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	if aR == 0 {
		i = p
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 253 <= uint32((cx-12)&255) {
		goto C
	}
	aW = 0
	if aW < n {
		goto D
	}
	aX = aW
E:
	aa = 0
	aY = aX + 1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY - 1
	if aZ == 0 {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	cJ = Fn8025(m, l0, c, cI+aa)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if 0 <= cJ {
		aa = aa + 4
		aY = aZ
		goto F
	}
f:
	i = -1
c:
	m.G0 = e - -64
	if i < 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	be = Fn7712(m, c2, c3)
	a = m.M
	b = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = be
	if be == 0 {
		goto n
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if c5 != 0 {
		goto G
	}
H:
	F = k
	ak = k
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if F < c8 {
		goto J
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	if df != 0 {
		goto K
	}
	if bh == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = 0
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	if dB != 0 {
		goto L
	}
	K = br
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dH <= K {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	by = *(*int32)(unsafe.Add(a, uint32(dI+K<<2)))
	bz = bx
	L = 0
	ar = bx - 1
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L < bz>>1 {
		goto O
	}
	K = K + 1
	goto M
e:
	m.G0 = g + 16
	m.StepsLeft = b
	return w
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	Fn7708(m, 8474400, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
u:
	aA = au
	goto v
w:
	m.StepsLeft = b - 1
	Fn7708(m, 8731174, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	z = az
	goto i
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	m.StepsLeft = b - 1
	Fn7709(m, 4, 8727836, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
h:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aC
	aD = 1
	if N == aC {
		z = aD
		goto i
	}
	m.StepsLeft = b - 1
	Q = Fn4990(m, N)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	if Q == 0 {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	bX = Fn7775(m, Q, bW, l0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bX == bZ {
		z = aD
		goto i
	}
	m.StepsLeft = b - 1
	Fn7708(m, 8418651, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	m.StepsLeft = b - 1
	Fn7709(m, 4, 8727875, d+16)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto d
P:
	if base.B2i32(l == 32)&base.B2i32(ax == 8)|(base.B2i32(l == 16)|base.B2i32(l == 24)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	m.StepsLeft = b - 1
	Fn7709(m, 4, 8727756, d+32)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto d
y:
	if P&1028 != 0 {
		goto P
	}
	if P&2056 == 0 {
		goto j
	}
	if l == 8 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l
	m.StepsLeft = b - 1
	Fn7709(m, 4, 8727796, d+48)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto d
z:
	m.StepsLeft = b - 1
	Fn8023(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	w = k
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	ch = Fn7775(m, e, aH, l0)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != aH {
		goto Q
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	aI = q + -32
	if 2 <= uint32(A-15) {
		goto R
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aK = 31
	aL = base.I32_div_u_s(int32(uint32(T)>>2)&aK*255, aK)
	if A == 32 {
		goto S
	}
	aO = aL << 16
T:
	B = 31
	aP = 255
	co = base.I32_div_u_s(int32(uint32(aJ|T<<8)>>5)&B*aP, B)
	cp = base.I32_div_u_s(aJ&B*aP, B)
	U = aO + co<<8 + cp
p:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(ct+R))) = U
	R = R + 4
	S = S + 1
	goto A
Q:
	m.StepsLeft = b - 1
	Fn7708(m, 8745398, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = p
	goto c
q:
	U = aQ
	goto p
U:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aQ = cq | (cr<<8 | cs<<16)
	goto q
R:
	if A == 24 {
		goto U
	}
	if A != 32 {
		aQ = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	U = ck | ((cl^-1)&254<<23 | cm<<16 | cn<<8)
	goto p
S:
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	aM = 0
	if aM <= base.I32_extend8_s(T) {
		goto V
	}
	aN = aM
W:
	aO = aL<<16 + aN
	goto T
V:
	aN = 2130706432
	goto W
m:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if cL == 0 {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cM == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cN == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn7777(m, l0)
	a = m.M
	b = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if C < 0 {
		goto b
	}
	h = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a0 = Fn7768(m, l0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if a0 != -1 {
		goto Y
	}
	if uint32(h) < 26 {
		goto b
	}
	ab = h
	D = 0
	ac = q + -32 + h
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != 26 {
		goto aa
	}
	ae = e | 8
	af = 10814272
	a2 = 18
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a3 == a4 {
		goto ac
	}
	a6 = a3 - a4
ad:
	if a6 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(E == 0)|base.B2i32(uint32(E) < uint32(C))|(base.B2i32(uint32(C^2147483647) < uint32(h))|base.B2i32(2147483153 < uint32(E))) != 0 {
		goto b
	}
	a7 = E + 494
	a8 = h + C
	if uint32(a8-26) <= uint32(a7) {
		goto b
	}
	m.StepsLeft = b - 1
	cT = Fn7776(m, l0, a7)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	cV = Fn7768(m, l0)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cX = Fn7776(m, l0, a8)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a9 = 1
	ba = cV + a9
	if a9<<(uint(ba)%32)&49 != 0 {
		goto ae
	}
	bb = 0
af:
	if bb != 0 {
		goto b
	}
	ah = 0
	if ah < n {
		goto ag
	}
	bc = ah
ah:
	ai = bc
	aj = ah
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai != 0 {
		goto aj
	}
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(c1)
b:
	i = 1
	goto c
C:
	o = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n <= o {
		goto m
	}
	m.StepsLeft = b - 1
	V = Fn7768(m, l0)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if V == -1 {
		goto ak
	}
	s = V & -129
	if n-o <= s {
		goto f
	}
	if V&128 == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	cE = Fn8025(m, l0, c, q+-32)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE < 0 {
		goto f
	}
	if s < 0 {
		goto am
	}
	aU = s
an:
	aV = aU + 1
	cG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Y = aV
	Z = o << 2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 0 {
		o = aV + o
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(cH+Z))) = cG
	Y = Y - 1
	Z = Z + 4
	goto ao
ak:
	m.StepsLeft = b - 1
	Fn7708(m, 8745543, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto f
al:
	if s < 0 {
		goto ap
	}
	aS = s
aq:
	aT = aS + 1
	W = aT
	X = o << 2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 0 {
		o = aT + o
		goto r
	}
	m.StepsLeft = b - 1
	cA = Fn8025(m, l0, c, q+-32)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA < 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(cC+X))) = cD
	W = W - 1
	X = X + 4
	goto ar
ap:
	aS = -1
	goto aq
am:
	aU = -1
	goto an
D:
	aX = n
	goto E
Y:
	cQ = base.I32_div_u_s(h, int32(26))
	*(*uint8)(unsafe.Add(a, uint32(q+-32+cQ*-26+h))) = uint8(a0)
	a1 = h + 1
	if a1 != 0 {
		h = a1
		goto X
	}
	goto b
aa:
	cR = base.I32_div_u_s(ab, int32(26))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ac+cR*-26))))
	*(*uint8)(unsafe.Add(a, uint32(D+e))) = uint8(cS)
	ad = 1
	ab = ab + ad
	D = D + ad
	ac = ac + ad
	goto Z
ac:
	ag = 1
	a5 = a2 - ag
	if a5 != 0 {
		ae = ae + ag
		af = af + ag
		a2 = a5
		goto ab
	}
	a6 = 0
	goto ad
ae:
	bb = base.B2i32(uint32(ba) <= 5)
	goto af
ag:
	bc = n
	goto ah
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bd = cZ + aj
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c0 & 16777215
	ai = ai - 1
	aj = aj + 4
	goto ai
n:
	m.StepsLeft = b - 1
	Fn8023(m, c)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	w = k
	goto e
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[60]))) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[69]))) = 1
	goto H
J:
	bf = 2
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[66])))
	db = *(*int32)(unsafe.Add(a, uint32(da+F<<(uint(bf)%32))))
	G = 0
	al = db
	am = ak << (uint(bf) % 32)
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if !(G < dc) {
		F = F + 1
		ak = G + ak
		goto I
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	de = *(*int32)(unsafe.Add(a, uint32(dd+am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = de
	bg = 4
	G = G + 1
	al = al + bg
	am = am + bg
	goto as
g:
	m.StepsLeft = b - 1
	Fn8023(m, c)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = dN
	goto e
K:
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bh != 0 {
		goto at
	}
	bi = 0
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	if dg != 0 {
		goto au
	}
	v = bi
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = base.I32_div_s(dq, int32(2))
	if dr <= v {
		goto s
	}
	bo = (v ^ -1) << 2
	r = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r < ds {
		goto ax
	}
	v = v + 1
	goto av
at:
	m.StepsLeft = b - 1
	Fn8018(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8019(m, f)
	a = m.M
	b = m.StepsLeft
	goto g
s:
	goto g
au:
	t = bi
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dh = base.I32_div_s(bj, int32(2))
	if dh <= t {
		goto s
	}
	an = 2
	bk = (t ^ -1) << (uint(an) % 32)
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	di = *(*int32)(unsafe.Add(a, uint32(bk+(bl+bj<<(uint(an)%32)))))
	dj = *(*int32)(unsafe.Add(a, uint32(bl+t<<(uint(an)%32))))
	bm = 0
	u = bm
	ao = bm
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(ao < dk) {
		t = t + 1
		goto ay
	}
	bn = u + dj
	dl = *(*int32)(unsafe.Add(a, uint32(bn)))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	do = *(*int32)(unsafe.Add(a, uint32(dm+dn<<2+bk)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+u)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = dp
	*(*int32)(unsafe.Add(a, uint32(u+di))) = dl
	u = u + 4
	ao = ao + 1
	goto az
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = 2
	dt = *(*int32)(unsafe.Add(a, uint32(bp+v<<(uint(ap)%32))))
	bq = dt + r
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(bp+dv<<(uint(ap)%32)+bo)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+r))))
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(dy+dz<<(uint(ap)%32)+bo)))
	*(*uint8)(unsafe.Add(a, uint32(dA+r))) = uint8(du)
	r = r + 1
	goto aw
o:
	goto g
L:
	H = br
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dC <= H {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	bs = 2
	bt = *(*int32)(unsafe.Add(a, uint32(dD+H<<(uint(bs)%32))))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = 0
	I = bt
	J = bt + bu<<(uint(bs)%32) - 4
	bv = bu
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(aq < bv>>1) {
		H = H + 1
		goto aA
	}
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dF
	*(*int32)(unsafe.Add(a, uint32(J))) = dE
	bw = 4
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = aq + 1
	I = I + bw
	J = J - bw
	bv = dG
	goto aB
O:
	bA = L + by
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	bB = ar + by
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(dK)
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(dJ)
	bC = 1
	dL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = dL
	L = L + bC
	ar = ar - bC
	goto N
}
func Fn8066(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cw, d, cx, aO, cy, K, l, cz, cA, L, cB, aP, aQ, aj, ak int32
	var aR, aS, cC, cD, aT, N, aU, O, aV, aW, al, aX, n, t, cE, cF int32
	var P, cG, aY, aZ, am, an, a0, a1, cH, cI, a2, Q, a3, R, a4, cJ int32
	var ao, a5, a6, cK, a7, a8, a9, cL, S, ap, cM, cN, ba, cO, cP, cQ int32
	var aq, bb, cR, cS, cT, cU, ar, cV, cW, bc, cX, cY, as, cZ, c0, bd int32
	var c1, c2, at, c3, c4, be, c5, c6, au, c7, c8, bf, c9, da, av, db int32
	var dc, bg, dd, de, aw, df, bh, bi, dg, dh, f, g, h, i, j, di int32
	var dj, ax, dk, bj, k, dl, u, bk, bl, bm, bn, bo, bp, bq, dm, c int32
	var dn, do, v, q, w, A, br, bs, B, o, C, D, bt, dp, E, dq int32
	var bu, ay, dr, ds, T, dt, bv, du, dv, dw, dx, dy, bw, U, dz, V int32
	var dA, dB, bx, dC, dD, dE, dF, dG, by, bz, bA, bB, bC, bD, dH, dI int32
	var dJ, bE, dK, bF, bG, bH, bI, bJ, bK, dL, dM, dN, bL, dO, bM, bN int32
	var p, F, bO, bP, bQ, x, bR, bS, bT, dP, dQ, dR, dS, G, bU, H int32
	var bV, W, dT, dU, dV, bW, az, bX, dW, dX, dY, I, bY, bZ, aA int32
	var b0, b1, b2, b3, X, aB, b4, b5, Y, aC, b6, b7, r, y, b8, b9 float32
	var ca, cb, cc, cd, ce, aD, cf, cg, Z, aE, z, ch, ci, cj, ck, cl float32
	var cm, cn, aF, co, cp, aa, aG, ab, ac, ad, J, ae, af, ag, s, ah float32
	var cq, cr, aH, aI, aJ, aK, ai, aL, aM, aN, cs, ct, cu, cv float32
	e = 0
	cw = m.G0
	d = cw - 32
	m.G0 = d
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cx != 10 {
		goto t
	}
	K = l0 + 48
	l = *(*int32)(unsafe.Add(a, _consts[70]))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cz == 8 {
		goto u
	}
	al = l
v:
	aX = 1
	if al != 0 {
		goto w
	}
	f = 18
	g = 9
	h = aX
	i = K
	j = e
a:
	m.StepsLeft = b - 1
	Fn672(m, g, h, j, f, i)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto b
	}
x:
	m.G0 = d + 32
	m.StepsLeft = b
	return
h:
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	bj = 40
	k = *(*int32)(unsafe.Add(a, uint32(dk-bj)))
	dl = *(*int32)(unsafe.Add(a, uint32(S)))
	u = *(*int32)(unsafe.Add(a, uint32(dl-bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dm = m.G0
	c = dm - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	dn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	if dn == 0 {
		goto y
	}
	v = c + 28
	q = c + 24
	w = c + 12
	A = c + 8
	br = c + 20
	bs = c + 16
	B = c + 4
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if C <= o {
		p = o
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(A)))
	if D <= 0 {
		p = o
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if bt <= 0 {
		p = o
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if dp <= 0 {
		p = o
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dq <= E {
		p = o
		goto c
	}
	bu = 0
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(E+C <= bu)|base.B2i32(dr <= ay)|base.B2i32(ay+D <= bu) != 0 {
		p = o
		goto c
	}
	if E < 0 {
		goto z
	}
	bw = E
	U = ay
A:
	if U < 0 {
		goto B
	}
	by = U
	bz = bw
C:
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	bB = bz + bA
	bC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bC < bB {
		goto D
	}
	bF = bA
	bG = by
E:
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	bI = bG + bH
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bJ < bI {
		goto F
	}
	bM = bH
	bN = bF
G:
	if bN <= 0 {
		p = o
		goto c
	}
	p = base.B2i32(0 < bM)
c:
	if p == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = F + bO
	if bP < F {
		goto H
	}
	bQ = bP
I:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bS = x + bR
	if bS < x {
		goto J
	}
	bT = bS
K:
	b0 = base.F32_convert_i32_s(bR)
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = base.F32_convert_i32_s(dP)
	b2 = base.F32_convert_i32_s(bO)
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	b3 = base.F32_convert_i32_s(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = F
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == bQ {
		goto e
	}
	bU = G - F
	X = base.F32_div(base.F32_mul(base.F32_convert_i32_s(bU+1), b3), b2)
	aB = base.F32_div(base.F32_mul(base.F32_convert_i32_s(bU), b3), b2)
	b4 = base.F32_sub(X, aB)
	b5 = base.F32_floor(X)
	H = x
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H != bT {
		goto N
	}
	G = G + 1
	goto L
O:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = dj
	goto h
t:
	aO = 10
	m.StepsLeft = b - 1
	Fn671(m, aO, aO)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy == 0 {
		f = 0
		g = 1
		h = e
		i = e
		j = e
		goto a
	}
b:
	m.StepsLeft = b
	return
i:
	aq = l0 + 96
	bb = 4
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cR == bb {
		goto P
	}
	m.StepsLeft = b - 1
	cT = Fn696(m, aq, d+8, 4)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	if cT != 0 {
		goto j
	}
	f = 0
	g = 9
	h = bb
	i = aq
	j = e
	goto a
w:
	cQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = 0
	g = 3
	h = aX
	i = K
	j = cQ + 16
	goto a
d:
	ap = l0 + 80
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if cM == 4 {
		goto Q
	}
	ba = 3
	m.StepsLeft = b - 1
	cO = Fn696(m, ap, d+12, ba)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	if cO != 0 {
		goto i
	}
	f = 0
	g = 9
	h = ba
	i = ap
	j = e
	goto a
R:
	cL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	f = 0
	g = 3
	h = a5
	i = t
	j = cL + 16
	goto a
k:
	f = a9
	g = 9
	h = a7
	i = a8
	j = e
	goto a
S:
	a6 = l0 - -64
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cK == 8 {
		S = a6
		goto d
	}
	a7 = 2
	a8 = a6
	a9 = 18
	goto k
l:
	t = l0 - -64
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if cE == 8 {
		goto T
	}
	ao = n
U:
	a5 = 2
	if ao != 0 {
		goto R
	}
	a7 = a5
	a8 = t
	a9 = 18
	goto k
u:
	if l == 0 {
		goto S
	}
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if L == l {
		n = l
		goto l
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cB&1 != 0 {
		goto V
	}
	aT = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = base.B2i32(N == l)
	if N == l {
		O = aU
		goto f
	}
	if N != 0 {
		aT = N
		goto W
	}
	O = aU
f:
	aV = O
X:
	aW = *(*int32)(unsafe.Add(a, _consts[70]))
	if aV != 0 {
		n = aW
		goto l
	}
	al = aW
	goto v
V:
	aP = *(*int32)(unsafe.Add(a, uint32(L)+272))
	if aP == 0 {
		goto Y
	}
	aQ = aP + 1
	aj = 0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = aQ - 1
	aR = 0
	aS = base.B2i32(ak != aR)
	if ak == aR {
		O = aS
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L)+288))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+aj)))
	if cD != l {
		aQ = ak
		aj = aj + 4
		goto Z
	}
	O = aS
	goto f
Y:
	aV = 0
	goto X
T:
	if n == 0 {
		S = t
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	P = *(*int32)(unsafe.Add(a, uint32(cF)+16))
	if P == n {
		S = t
		goto d
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if cG&1 != 0 {
		goto aa
	}
	a2 = P
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = base.B2i32(Q == n)
	if Q == n {
		R = a3
		goto g
	}
	if Q != 0 {
		a2 = Q
		goto ab
	}
	R = a3
g:
	a4 = R
ac:
	if a4 != 0 {
		S = t
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[70]))
	ao = cJ
	goto U
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(P)+272))
	if aY == 0 {
		goto ad
	}
	aZ = aY + 1
	am = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = aZ - 1
	a0 = 0
	a1 = base.B2i32(an != a0)
	if an == a0 {
		R = a1
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)+288))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+am)))
	if cI != n {
		aZ = an
		am = am + 4
		goto ae
	}
	R = a1
	goto g
ad:
	a4 = 0
	goto ac
Q:
	cN = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cN
	goto i
j:
	ar = l0 + 112
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if cV == 4 {
		goto af
	}
	bc = 5
	m.StepsLeft = b - 1
	cX = Fn696(m, ar, d+28, bc)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	if cX != 0 {
		goto m
	}
	f = 0
	g = 9
	h = bc
	i = ar
	j = e
	goto a
P:
	cS = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cS
	goto j
m:
	as = l0 + 128
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cZ == 4 {
		goto ag
	}
	bd = 6
	m.StepsLeft = b - 1
	c1 = Fn696(m, as, d+24, bd)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	if c1 != 0 {
		goto n
	}
	f = 0
	g = 9
	h = bd
	i = as
	j = e
	goto a
af:
	cW = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cW
	goto m
n:
	at = l0 + 144
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if c3 == 4 {
		goto ah
	}
	be = 7
	m.StepsLeft = b - 1
	c5 = Fn696(m, at, d+4, be)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	if c5 != 0 {
		goto o
	}
	f = 0
	g = 9
	h = be
	i = at
	j = e
	goto a
ag:
	c0 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c0
	goto n
o:
	au = l0 + 160
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+168)))
	if c7 == 4 {
		goto ai
	}
	bf = 8
	m.StepsLeft = b - 1
	c9 = Fn696(m, au, d, bf)
	a = m.M
	b = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	if c9 != 0 {
		goto p
	}
	f = 0
	g = 9
	h = bf
	i = au
	j = e
	goto a
ah:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c4
	goto o
p:
	av = l0 + 176
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if db == 4 {
		goto aj
	}
	bg = 9
	m.StepsLeft = b - 1
	dd = Fn696(m, av, d+20, bg)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	if dd != 0 {
		goto q
	}
	f = 0
	g = bg
	h = 9
	i = av
	j = e
	goto a
ai:
	c8 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	goto p
q:
	aw = l0 + 192
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	if df == 4 {
		goto ak
	}
	bi = 10
	m.StepsLeft = b - 1
	dg = Fn696(m, aw, d+16, bi)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	if dg != 0 {
		goto O
	}
	f = 0
	g = 9
	h = bi
	i = aw
	j = e
	goto a
aj:
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dc
	goto q
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bh
	ax = bh
	goto h
e:
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto x
y:
	m.StepsLeft = b - 1
	Fn7748(m, k, u, bk, bl, bm, bn, bo, bp, bq, ax)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	goto e
z:
	ds = *(*int32)(unsafe.Add(a, uint32(br)))
	T = 0
	dt = base.I32_div_u_s(T-E*bt, C)
	*(*int32)(unsafe.Add(a, uint32(br))) = ds + dt
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	dv = base.I32_div_s(T-bv*du, C)
	*(*int32)(unsafe.Add(a, uint32(B))) = bv - dv
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(w))) = dw + dx
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = T
	U = dy
	goto A
B:
	dz = *(*int32)(unsafe.Add(a, uint32(bs)))
	V = 0
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	dB = base.I32_div_s(V-U*dA, D)
	*(*int32)(unsafe.Add(a, uint32(bs))) = dz + dB
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	dD = base.I32_div_s(V-bx*dC, D)
	*(*int32)(unsafe.Add(a, uint32(c))) = bx - dD
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dE + dF
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	by = V
	bz = dG
	goto C
D:
	bD = *(*int32)(unsafe.Add(a, uint32(B)))
	dH = base.I32_div_s(bD*(bB-bC), C)
	*(*int32)(unsafe.Add(a, uint32(B))) = bD - dH
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	bE = dI - dJ
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	bF = bE
	bG = dK
	goto E
F:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = base.I32_div_s(bK*(bI-bJ), D)
	*(*int32)(unsafe.Add(a, uint32(c))) = bK - dL
	dM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	bL = dM - dN
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	bM = bL
	bN = dO
	goto G
H:
	bQ = F
	goto I
J:
	bT = x
	goto K
N:
	bV = H + 1
	Y = base.F32_div(base.F32_mul(base.F32_convert_i32_s(bV-x), b1), b0)
	aC = base.F32_div(base.F32_mul(base.F32_convert_i32_s(H-x), b1), b0)
	b6 = base.F32_sub(Y, aC)
	b7 = base.F32_floor(Y)
	r = float32(0)
	y = aB
	b8 = r
	b9 = r
	ca = r
	cb = r
	cc = r
	cd = r
	ce = r
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = base.F32_floor(y)
	if base.F32_eq(base.F32_floor(aB), aD) != 0 {
		goto am
	}
	if base.F32_ne(y, b5) != 0 {
		goto an
	}
	Z = y
	aE = base.F32_sub(X, b5)
r:
	z = aC
	ch = b8
	ci = b9
	cj = ca
	ck = cb
	cl = cc
	cm = cd
	cn = ce
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = base.F32_floor(z)
	if base.F32_eq(base.F32_floor(aC), aF) != 0 {
		goto ap
	}
	if base.F32_ne(z, b7) != 0 {
		goto aq
	}
	aa = z
	aG = base.F32_sub(Y, b7)
s:
	ab = base.F32_mul(aE, aG)
	m.StepsLeft = b - 1
	W = Fn7727(m, u, dS+base.I32_trunc_sat_f32_s(aa), dR+base.I32_trunc_sat_f32_s(Z))
	a = m.M
	b = m.StepsLeft
	dT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	if dT != 0 {
		goto ar
	}
	dU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	if W != dU {
		goto as
	}
	bW = 2130706432
at:
	az = u + W<<2
	bX = 16
	dW = *(*int32)(unsafe.Add(a, uint32(az+bX)))
	dX = *(*int32)(unsafe.Add(a, uint32(az+1040)))
	dY = *(*int32)(unsafe.Add(a, uint32(az+2064)))
	I = bW + dW<<(uint(bX)%32) + dX<<8 + dY
au:
	bY = 127
	bZ = int32(uint32(I)>>24) & bY
	ac = base.F32_add(cl, base.F32_mul(ab, base.F32_convert_i32_u(bZ)))
	ad = base.F32_mul(ab, base.F32_convert_i32_u(bZ^bY))
	J = base.F32_add(cm, ad)
	aA = 255
	ae = base.F32_add(cj, base.F32_mul(ad, base.F32_convert_i32_u(I&aA)))
	af = base.F32_add(ci, base.F32_mul(ad, base.F32_convert_i32_u(int32(uint32(I)>>8)&aA)))
	ag = base.F32_add(ch, base.F32_mul(ad, base.F32_convert_i32_u(int32(uint32(I)>>16)&aA)))
	s = base.F32_add(ck, ab)
	ah = base.F32_add(cn, ab)
	cq = base.F32_add(aa, float32(1))
	if base.F32_lt(cq, Y) != 0 {
		z = cq
		ch = ag
		ci = af
		cj = ae
		ck = s
		cl = ac
		cm = J
		cn = ah
		goto ao
	}
	cr = base.F32_add(Z, float32(1))
	if base.F32_lt(cr, X) != 0 {
		y = cr
		b8 = ag
		b9 = af
		ca = ae
		cb = s
		cc = ac
		cd = J
		ce = ah
		goto al
	}
	if base.F32_ne(s, float32(0)) != 0 {
		goto av
	}
	aH = ag
	aI = af
	aJ = ae
	aK = ac
aw:
	if base.F32_ne(J, float32(0)) != 0 {
		goto ax
	}
	aL = aH
	aM = aI
	aN = aJ
ay:
	if base.F32_ge(aN, float32(255.5)) != 0 {
		goto az
	}
	cs = base.F32_add(aN, float32(0.5))
aA:
	if base.F32_ge(aL, float32(255.5)) != 0 {
		goto aB
	}
	ct = base.F32_add(aL, float32(0.5))
aC:
	if base.F32_ge(aK, float32(127.5)) != 0 {
		goto aD
	}
	cu = base.F32_add(aK, float32(0.5))
aE:
	if base.F32_ge(aM, float32(255.5)) != 0 {
		goto aF
	}
	cv = base.F32_add(aM, float32(0.5))
aG:
	m.StepsLeft = b - 1
	Fn7725(m, k, H, G, base.I32_trunc_sat_f32_s(cs)+(base.I32_trunc_sat_f32_s(ct)<<16+base.I32_trunc_sat_f32_s(cu)<<24+base.I32_trunc_sat_f32_s(cv)<<8))
	a = m.M
	b = m.StepsLeft
	H = bV
	goto M
am:
	cf = base.F32_add(base.F32_sub(aD, y), float32(1))
	if base.F32_gt(cf, b4) != 0 {
		goto aH
	}
	cg = cf
aI:
	Z = aD
	aE = cg
	goto r
aH:
	cg = b4
	goto aI
an:
	Z = y
	aE = float32(1)
	goto r
ap:
	co = base.F32_add(base.F32_sub(aF, z), float32(1))
	if base.F32_gt(co, b6) != 0 {
		goto aJ
	}
	cp = co
aK:
	aa = aF
	aG = cp
	goto s
aJ:
	cp = b6
	goto aK
aq:
	aa = z
	aG = float32(1)
	goto s
ar:
	I = W
	goto au
as:
	dV = *(*int32)(unsafe.Add(a, uint32(u+W<<2)+uint32(_consts[68])))
	bW = dV << 24
	goto at
av:
	aH = base.F32_div(ag, s)
	aI = base.F32_div(af, s)
	aJ = base.F32_div(ae, s)
	aK = base.F32_div(ac, s)
	goto aw
ax:
	if base.F32_ne(ah, float32(0)) != 0 {
		goto aL
	}
	ai = J
aM:
	aL = base.F32_div(aH, ai)
	aM = base.F32_div(aI, ai)
	aN = base.F32_div(aJ, ai)
	goto ay
aL:
	ai = base.F32_div(J, ah)
	goto aM
az:
	cs = float32(255)
	goto aA
aB:
	ct = float32(255)
	goto aC
aD:
	cu = float32(127)
	goto aE
aF:
	cv = float32(255)
	goto aG
}
func Fn8094(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, bw, db, dc, dd, de, df, dg, Z, dh, o, di, dj, dk, dl int32
	var dm, aa, dn, ab, bx, by, bz, bA, bB, bC, t, do, k, E, dp, dq int32
	var dr, ds, dt, u, du, h, p, bD, ac, dv, dw, P, dx, dy, dz, i int32
	var dA, dB, dC, dD, dE, dF, dG, bE, bF, dH, dI, Q, aR, dJ, dK, d int32
	var aS, dL, c, aT, ad, ae, F, bG, bH, dM, q, aU, dN, bI, af, dO int32
	var dP, G, dQ, dR, bJ, dS, ag, dT, aV, dU, bK, ah, dV, dW, H, dX int32
	var dY, bL, dZ, bM, ai, d0, aj, aW, d1, bN, ak, d2, d3, I, d4, d5 int32
	var bO, d6, bP, bQ, al, l, d7, bR, aX, am, an, ao, bS, bT, aY, R int32
	var d8, d9, aZ, ea, ap, a0, bU, bV, a1, aq, a2, a3, bW, bX, a4, bY int32
	var bZ, b0, b1, b2, b3, eb, ec, ed, b4, S, b5, b6, e, ee, b7, a5 int32
	var T, J, b8, b9, U, v, ar, K, ef, a6, eg, ca, as, eh, ei, V int32
	var ej, cb, ek, el, em, en, cc, a7, cd, ce, eo, ep, eq, at, er, a8 int32
	var es, cf, au, et, eu, W, ev, cg, ew, ex, ey, a9, ez, ch, av, eA int32
	var eB, X, eC, ci, eD, eE, cj, ba, bb, ck, cl, cm, bc, cn, co, eF int32
	var bd, eG, eH, cp, be, cq, cr, eI, eJ, eK, aw, cs, eL, eM, eN, ax int32
	var bf, eO, ct, ay, eP, eQ, L, eR, eS, w, x, r, cu, bg, cv, cw int32
	var eT, eU, eV, az, cx, eW, cy, eX, eY, eZ, aA, e0, e1, cz, cA, e2 int32
	var cB, e3, bh, e4, aB, bi, e5, cC, aC, e6, e7, N, e8, e9, aD, y int32
	var z, fa, cD, fb, fc, fd, aE, fe, ff, cE, cF, fg, cG, fh, bj, fi int32
	var aF, bk, fj, cH, aG, fk, fl, O, fm, fn, A, B, s, cI, bl, cJ int32
	var cK, fo, fp, fq, aH, cL, fr, cM, fs, ft, fu, aI, fv, fw, cN, cO int32
	var fx, cP, fy, bm, fz, aJ, fA, cQ, bn, aK, aL, aM, cR, cS, bo, Y int32
	var fB, fC, bp, fD, aN, bq, cT, cU, br, aO, bs, bt, cV, cW, bu, cX int32
	var cY, cZ, c0, c1, c2, fE, C, c3, D, fF, c4, fG, fH, fI, aP, fJ int32
	var fK, c5, c6, fL, c7, fM, bv, c8, fN, fO, fP, fQ, fR, aQ, fS, g int32
	var c9, fT, da, j, fU, fV, fW, fX, fY, fZ int32
	var f0, f1 int64
	_, _, _ = ds, dD, fV
	n = m.G0
	f = n + -64
	m.G0 = f
	bw = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bw
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bw
	db = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(n+-48))) = n + -12
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 0
	dc = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n + -8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n + -16
	*(*int32)(unsafe.Add(a, uint32(f))) = n + -4
	m.StepsLeft = b - 1
	dd = Fn709(m, db, 8510938, f)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == -1 {
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	Z = *(*int32)(unsafe.Add(a, uint32(dg-40)))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+48))
	m.StepsLeft = b - 1
	o = Fn8086(m, dh, 2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if o == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if uint32(dj-10) <= 4294967284 {
		goto G
	}
	aa = n + -36
	if aa != 0 {
		goto H
	}
I:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dn
	ab = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ab < 0 {
		goto J
	}
	bx = 3
	if ab&16 != 0 {
		goto K
	}
	by = 1
L:
	bz = int32(uint32(ab)>>(uint(bx)%32))&28 | by
	if ab&2147483399 != 0 {
		goto M
	}
	bA = bz
N:
	bB = bA
O:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bB
	bC = n + -36
	t = 0
	do = m.G0
	k = do - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	if base.B2i32(Z == t)|base.B2i32(o == t) != 0 {
		goto d
	}
	if bC == 0 {
		goto P
	}
	E = bC
Q:
	m.StepsLeft = b - 1
	dp = Fn7926(m, E)
	a = m.M
	b = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dr == 0 {
		goto R
	}
	u = 0
	du = m.G0
	h = du - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	p = k + 8
	if p == u {
		j = u
		goto c
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if Z == bD {
		j = u
		goto c
	}
	if E == 0 {
		goto S
	}
	ac = E
T:
	m.StepsLeft = b - 1
	dv = Fn7926(m, ac)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		j = u
		goto c
	}
	m.StepsLeft = b - 1
	P = Fn7906(m, 2048, 0, 1)
	a = m.M
	b = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if P == 0 {
		j = u
		goto c
	}
	m.StepsLeft = b - 1
	dy = Fn7925(m, Z, P, ac)
	a = m.M
	b = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		goto U
	}
	aR = t
V:
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	m.T0[dJ].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if aR == 0 {
		j = u
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if d == 0 {
		j = aR
		goto c
	}
	aS = 0
	dL = m.G0
	c = dL - 32
	m.G0 = c
	aT = -6
	ad = h + 8
	if base.B2i32(ad == aS)|base.B2i32(p == aS) != 0 {
		g = aT
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		g = aT
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F < 0 {
		g = aT
		goto b
	}
	bG = 0
	if d == bG {
		g = bG
		goto b
	}
	bH = -1
	if uint32(F) < 8 {
		g = bH
		goto b
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(ae)))
	if f0 != 727905341920923785 {
		g = bH
		goto b
	}
	dM = 8531539
	q = c + 28
	aU = 0
	if q != 0 {
		goto W
	}
X:
	if base.B2i32(d == 0)|0 != 0 {
		G = aU
		goto i
	}
	dN = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if dN == 0 {
		G = aU
		goto i
	}
	bI = d
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bI)))
	if af == 0 {
		G = aU
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	dP = Fn10589(m, dO, dM)
	a = m.M
	b = m.StepsLeft
	if dP != 0 {
		goto Z
	}
	G = af
i:
	if G == 0 {
		goto aa
	}
	if q != 0 {
		goto ab
	}
ac:
	dR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bJ = dR
ad:
	dS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bJ != 0 {
		goto ae
	}
	ag = 0
af:
	dT = 8606623
	aV = 0
	if q != 0 {
		goto ag
	}
ah:
	if base.B2i32(d == 0)|0 != 0 {
		H = aV
		goto j
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if dU == 0 {
		H = aV
		goto j
	}
	bK = d
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ah == 0 {
		H = aV
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	dW = Fn10589(m, dV, dT)
	a = m.M
	b = m.StepsLeft
	if dW != 0 {
		goto aj
	}
	H = ah
j:
	if H == 0 {
		goto ak
	}
	if q != 0 {
		goto al
	}
am:
	dY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bL = dY
an:
	if bL != 0 {
		goto ao
	}
	ai = ag
ap:
	d0 = 8478889
	aj = c + 28
	aW = 0
	if aj != 0 {
		goto aq
	}
ar:
	if base.B2i32(d == 0)|0 != 0 {
		I = aW
		goto k
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if d1 == 0 {
		I = aW
		goto k
	}
	bN = d
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ak == 0 {
		I = aW
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	d3 = Fn10589(m, d2, d0)
	a = m.M
	b = m.StepsLeft
	if d3 != 0 {
		goto at
	}
	I = ak
k:
	if I == 0 {
		goto au
	}
	if aj != 0 {
		goto av
	}
aw:
	d5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bO = d5
ax:
	if bO != 0 {
		goto ay
	}
	bQ = ai
az:
	al = 0
	l = bQ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto aB
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = d7
aC:
	if uint32(al) < uint32(bR) {
		goto aD
	}
	b5 = -4
	if uint32(F^-1) < uint32(l) {
		g = b5
		goto b
	}
	b6 = l + F
	if b6 < 0 {
		g = b5
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4990(m, b6)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if e == 0 {
		goto aE
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(e))) = f1
	b7 = 8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b7
	a5 = aS
	T = b7
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) < uint32(T+12) {
		goto A
	}
	J = T + ae
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	b9 = 16711935
	U = base.I32_rotr(b8&b9, int32(8)) | base.I32_rotr(b8, int32(24))&b9
	if uint32(F-12-T) < uint32(U) {
		goto A
	}
	v = J + 4
	ar = U + 12
	K = J + 8
	ef = 8531539
	a6 = 0
	if base.B2i32(d == 0)|0 != 0 {
		V = a6
		goto l
	}
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if eg == 0 {
		V = a6
		goto l
	}
	ca = d
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ca)))
	if as == 0 {
		V = a6
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	ei = Fn10589(m, eh, ef)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		goto aH
	}
	V = as
l:
	if V == 0 {
		goto aI
	}
	ej = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cb = ej
aJ:
	if cb == 0 {
		goto B
	}
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	el = *(*int32)(unsafe.Add(a, _consts[74]))
	if ek == el {
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(v)))
	en = *(*int32)(unsafe.Add(a, _consts[75]))
	if base.B2i32(em == en) == 0 {
		goto B
	}
	cc = 8531539
	a7 = 0
	m.StepsLeft = b - 1
	cd = Fn10596(m, cc)
	a = m.M
	b = m.StepsLeft
	ce = cd + 17
	if uint32(U) <= uint32(ce) {
		at = a7
		goto m
	}
	m.StepsLeft = b - 1
	eo = Fn10583(m, K, 10813104, 17)
	a = m.M
	b = m.StepsLeft
	if eo != 0 {
		at = a7
		goto m
	}
	m.StepsLeft = b - 1
	ep = Fn10583(m, J+25, cc, cd)
	a = m.M
	b = m.StepsLeft
	if ep != 0 {
		at = a7
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(K+ce))))
	at = base.B2i32(eq == 0)
m:
	if at != 0 {
		goto e
	}
B:
	er = 8606623
	a8 = 0
	if base.B2i32(d == 0)|0 != 0 {
		W = a8
		goto n
	}
	es = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if es == 0 {
		W = a8
		goto n
	}
	cf = d
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(cf)))
	if au == 0 {
		W = a8
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	m.StepsLeft = b - 1
	eu = Fn10589(m, et, er)
	a = m.M
	b = m.StepsLeft
	if eu != 0 {
		goto aL
	}
	W = au
n:
	if W == 0 {
		goto aM
	}
	ev = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cg = ev
aN:
	if cg != 0 {
		goto aO
	}
aP:
	ey = 8478889
	a9 = 0
	if base.B2i32(d == 0)|0 != 0 {
		X = a9
		goto o
	}
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if ez == 0 {
		X = a9
		goto o
	}
	ch = d
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(ch)))
	if av == 0 {
		X = a9
		goto o
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	m.StepsLeft = b - 1
	eB = Fn10589(m, eA, ey)
	a = m.M
	b = m.StepsLeft
	if eB != 0 {
		goto aR
	}
	X = av
o:
	if X == 0 {
		goto aS
	}
	eC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ci = eC
aT:
	if ci == 0 {
		goto C
	}
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	eE = *(*int32)(unsafe.Add(a, _consts[76]))
	if eD == eE {
		goto aU
	}
aV:
	eG = *(*int32)(unsafe.Add(a, uint32(v)))
	eH = *(*int32)(unsafe.Add(a, _consts[75]))
	if base.B2i32(eG == eH) == 0 {
		goto C
	}
	cp = 8478889
	be = 0
	m.StepsLeft = b - 1
	cq = Fn10596(m, cp)
	a = m.M
	b = m.StepsLeft
	cr = cq + 17
	if uint32(U) <= uint32(cr) {
		aw = be
		goto p
	}
	m.StepsLeft = b - 1
	eI = Fn10583(m, K, 10813104, 17)
	a = m.M
	b = m.StepsLeft
	if eI != 0 {
		aw = be
		goto p
	}
	m.StepsLeft = b - 1
	eJ = Fn10583(m, J+25, cp, cq)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		aw = be
		goto p
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(K+cr))))
	aw = base.B2i32(eK == 0)
p:
	if aw != 0 {
		goto e
	}
C:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ar != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cs + ar
e:
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	eM = *(*int32)(unsafe.Add(a, _consts[77]))
	if base.B2i32(base.B2i32(eL == eM) == 0)|a5 != 0 {
		c8 = a5
		goto D
	}
	eN = 8531539
	ax = c + 28
	bf = 0
	if ax != 0 {
		goto aY
	}
aZ:
	if base.B2i32(d == 0)|0 != 0 {
		L = bf
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if eO == 0 {
		L = bf
		goto q
	}
	ct = d
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ay == 0 {
		L = bf
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	eQ = Fn10589(m, eP, eN)
	a = m.M
	b = m.StepsLeft
	if eQ != 0 {
		goto a1
	}
	L = ay
q:
	if L == 0 {
		goto a2
	}
	if ax != 0 {
		goto a3
	}
a4:
	eS = *(*int32)(unsafe.Add(a, uint32(L)+4))
	w = eS
a5:
	if w != 0 {
		goto a6
	}
a7:
	e4 = 8606623
	aB = c + 28
	bi = 0
	if aB != 0 {
		goto a8
	}
a9:
	if base.B2i32(d == 0)|0 != 0 {
		N = bi
		goto r
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if e5 == 0 {
		N = bi
		goto r
	}
	cC = d
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if aC == 0 {
		N = bi
		goto r
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	e7 = Fn10589(m, e6, e4)
	a = m.M
	b = m.StepsLeft
	if e7 != 0 {
		goto bb
	}
	N = aC
r:
	if N == 0 {
		goto bc
	}
	if aB != 0 {
		goto bd
	}
be:
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aD = e9
bf:
	if aD != 0 {
		goto bg
	}
bh:
	fi = 8478889
	aF = c + 28
	bk = 0
	if aF != 0 {
		goto bi
	}
bj:
	if base.B2i32(d == 0)|0 != 0 {
		O = bk
		goto s
	}
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if fj == 0 {
		O = bk
		goto s
	}
	cH = d
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if aG == 0 {
		O = bk
		goto s
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = b - 1
	fl = Fn10589(m, fk, fi)
	a = m.M
	b = m.StepsLeft
	if fl != 0 {
		goto bl
	}
	O = aG
s:
	if O == 0 {
		goto bm
	}
	if aF != 0 {
		goto bn
	}
bo:
	fn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	A = fn
bp:
	if A == 0 {
		goto bq
	}
	B = c + 24
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cI = 8478889
	bl = 0
	m.StepsLeft = b - 1
	cJ = Fn10596(m, cI)
	a = m.M
	b = m.StepsLeft
	cK = cJ + 17
	if uint32(s) <= uint32(cK) {
		aH = bl
		goto t
	}
	m.StepsLeft = b - 1
	fo = Fn10583(m, A, 10813104, 17)
	a = m.M
	b = m.StepsLeft
	if fo != 0 {
		aH = bl
		goto t
	}
	m.StepsLeft = b - 1
	fp = Fn10583(m, A+17, cI, cJ)
	a = m.M
	b = m.StepsLeft
	if fp != 0 {
		aH = bl
		goto t
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(A+cK))))
	aH = base.B2i32(fq == 0)
t:
	if aH != 0 {
		goto br
	}
	cL = 8428214
bs:
	if A == 0 {
		goto bt
	}
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	cM = 16711935
	*(*int32)(unsafe.Add(a, uint32(e+fr))) = base.I32_rotr(s, int32(24))&cM | base.I32_rotr(s&cM, int32(8))
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	ft = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(e+fs)+4)) = ft
	if s != 0 {
		goto bu
	}
bv:
	aI = 0
	m.StepsLeft = b - 1
	fv = Fn2088(m, aI, aI, aI)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(B)))
	cN = 4
	m.StepsLeft = b - 1
	cO = Fn2088(m, fv, e+fw+cN, s+cN)
	a = m.M
	b = m.StepsLeft
	fx = *(*int32)(unsafe.Add(a, uint32(B)))
	cP = 16711935
	*(*int32)(unsafe.Add(a, uint32(e+fx+s)+8)) = base.I32_rotr(cO, int32(24))&cP | base.I32_rotr(cO&cP, int32(8))
	fy = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = s + fy + 12
	bm = aI
bw:
	if bm != 0 {
		aQ = bm
		goto g
	}
bq:
	aJ = 0
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto by
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = fA
bz:
	if uint32(cQ) <= uint32(aJ) {
		goto bA
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	aK = c + 20
	aL = c + 16
	aM = c + 12
	if aK != 0 {
		goto bB
	}
bC:
	if aL != 0 {
		goto bD
	}
bE:
	if aM != 0 {
		goto bF
	}
bG:
	cR = -6
	if d == 0 {
		aN = cR
		goto u
	}
	cS = d
	bo = aJ
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(cS)))
	if Y == 0 {
		aN = cR
		goto u
	}
	if bo != 0 {
		goto bI
	}
	if aK != 0 {
		goto bJ
	}
bK:
	if aL != 0 {
		goto bL
	}
bM:
	bp = 0
	if aM == bp {
		aN = bp
		goto u
	}
	fD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = fD
	aN = bp
u:
	if aN != 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bq == 0 {
		goto v
	}
	cT = 8664718
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if cU == 0 {
		goto bN
	}
	br = bq + 1
	aO = cT
	bs = 8
	bt = cU
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if base.B2i32(bs == cV)|(base.B2i32(bt != cW)|base.B2i32(cW == cV)) != 0 {
		cZ = aO
		c0 = bt
		goto bP
	}
	bu = 1
	cX = aO + bu
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cY != 0 {
		br = br + bu
		aO = cX
		bs = bs - bu
		bt = cY
		goto bO
	}
	cZ = cX
	c0 = 0
bP:
	c1 = cZ
	c2 = c0
bQ:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if c2-fE != 0 {
		goto v
	}
	C = c + 24
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c3 == 0 {
		goto bR
	}
	fF = *(*int32)(unsafe.Add(a, uint32(C)))
	c4 = 16711935
	*(*int32)(unsafe.Add(a, uint32(e+fF))) = base.I32_rotr(D, int32(24))&c4 | base.I32_rotr(D&c4, int32(8))
	fG = *(*int32)(unsafe.Add(a, uint32(C)))
	fH = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(e+fG)+4)) = fH
	if D != 0 {
		goto bS
	}
bT:
	aP = 0
	m.StepsLeft = b - 1
	fJ = Fn2088(m, aP, aP, aP)
	a = m.M
	b = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(C)))
	c5 = 4
	m.StepsLeft = b - 1
	c6 = Fn2088(m, fJ, e+fK+c5, D+c5)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	c7 = 16711935
	*(*int32)(unsafe.Add(a, uint32(e+fL+D)+8)) = base.I32_rotr(c6, int32(24))&c7 | base.I32_rotr(c6&c7, int32(8))
	fM = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + fM + 12
	bv = aP
bU:
	if bv != 0 {
		aQ = bv
		goto g
	}
v:
	aJ = aJ + 1
	goto bx
f:
	m.G0 = f - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
G:
	m.StepsLeft = b - 1
	Fn679(m, 3, 8665484, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	m.T0[dl].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto f
H:
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aa))) = -4294967276
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 0
	goto I
J:
	bB = 1
	goto O
K:
	by = bx
	goto L
M:
	bA = bz | -2147483648
	goto N
d:
	m.G0 = k + 32
	fY = *(*int32)(unsafe.Add(a, uint32(o)+24))
	m.StepsLeft = b - 1
	m.T0[fY].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
P:
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = -4294967276
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
	E = k + 12
	goto Q
R:
	m.StepsLeft = b - 1
	ds = Fn7925(m, Z, o, E)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto d
c:
	m.G0 = h + 32
	if j == 0 {
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	fV = Fn7774(m, j, fU, o)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto d
S:
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967276
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	ac = h + 12
	goto T
U:
	i = *(*int32)(unsafe.Add(a, uint32(P)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dA != 0 {
		goto bV
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bF == bE {
		Q = t
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if dH == 0 {
		Q = t
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, bF)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Q = t
w:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	aR = Q
	goto V
bV:
	dB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if dB != 0 {
		goto bW
	}
bX:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = dG
	goto w
bW:
	dC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	dD = Fn7915(m, i, dC)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bX
b:
	m.G0 = c + 32
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g == 0 {
		j = c9
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c9)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	j = da
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto X
Z:
	bI = af + 12
	goto Y
aa:
	bJ = 0
	goto ad
ab:
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	goto ac
ae:
	ag = dS + 12
	goto af
x:
	g = -4
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto ah
aj:
	bK = ah + 12
	goto ai
ak:
	bL = 0
	goto an
al:
	dX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = dX
	goto am
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bM = dZ + 12
	if uint32(ag^-1) < uint32(bM) {
		goto x
	}
	ai = bM + ag
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	goto ar
at:
	bN = ak + 12
	goto as
au:
	bO = 0
	goto ax
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = d4
	goto aw
ay:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = d6 + 12
	if uint32(ai^-1) < uint32(bP) {
		goto x
	}
	bQ = bP + ai
	goto az
aB:
	bR = 0
	goto aC
aD:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX
	am = c + 24
	an = c + 20
	ao = c + 16
	if am != 0 {
		goto bY
	}
bZ:
	if an != 0 {
		goto b0
	}
b1:
	if ao != 0 {
		goto b2
	}
b3:
	bS = -6
	if d == 0 {
		ap = bS
		goto y
	}
	bT = d
	aY = al
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(bT)))
	if R == 0 {
		ap = bS
		goto y
	}
	if aY != 0 {
		goto b5
	}
	if am != 0 {
		goto b6
	}
b7:
	if an != 0 {
		goto b8
	}
b9:
	aZ = 0
	if ao == aZ {
		ap = aZ
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ea
	ap = aZ
y:
	if ap != 0 {
		S = l
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a0 == 0 {
		S = l
		goto h
	}
	bU = 8664718
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if bV == 0 {
		goto ca
	}
	a1 = a0 + 1
	aq = bU
	a2 = 8
	a3 = bV
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if base.B2i32(a2 == bW)|(base.B2i32(a3 != bX)|base.B2i32(bX == bW)) != 0 {
		b0 = aq
		b1 = a3
		goto cc
	}
	a4 = 1
	bY = aq + a4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if bZ != 0 {
		a1 = a1 + a4
		aq = bY
		a2 = a2 - a4
		a3 = bZ
		goto cb
	}
	b0 = bY
	b1 = 0
cc:
	b2 = b0
	b3 = b1
cd:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if b3-eb != 0 {
		S = l
		goto h
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ec == 0 {
		S = l
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = ed + 12
	if uint32(l^-1) < uint32(b4) {
		goto x
	}
	S = b4 + l
h:
	al = al + 1
	l = S
	goto aA
bY:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	goto b3
b5:
	bT = R + 12
	aY = aY - 1
	goto b4
b6:
	d8 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(am))) = d8
	goto b7
b8:
	d9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(an))) = d9
	goto b9
ca:
	b2 = bU
	b3 = 0
	goto cd
aE:
	g = -3
	goto b
g:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	g = aQ
	goto b
ce:
	fP = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn4930(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
	fR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(p))) = fR
	g = 0
	goto b
D:
	fN = *(*int32)(unsafe.Add(a, uint32(v)))
	fO = *(*int32)(unsafe.Add(a, _consts[79]))
	if base.B2i32(fN == fO) == 0 {
		a5 = c8
		T = T + ar
		goto aF
	}
	goto ce
A:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	g = -2
	goto b
aH:
	ca = as + 12
	goto aG
aI:
	cb = 0
	goto aJ
aL:
	cf = au + 12
	goto aK
aM:
	cg = 0
	goto aN
aO:
	ew = *(*int32)(unsafe.Add(a, uint32(v)))
	ex = *(*int32)(unsafe.Add(a, _consts[80]))
	if ew == ex {
		goto e
	}
	goto aP
aR:
	ch = av + 12
	goto aQ
aS:
	ci = 0
	goto aT
aU:
	cj = 0
	if uint32(U) < 18 {
		bd = cj
		goto E
	}
	ba = K
	bb = 10813072
	ck = 17
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cl == cm {
		goto cg
	}
	co = cl - cm
ch:
	if co != 0 {
		bd = cj
		goto E
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	bd = base.B2i32(eF == 0)
E:
	if bd != 0 {
		goto e
	}
	goto aV
cg:
	bc = 1
	cn = ck - bc
	if cn != 0 {
		ba = ba + bc
		bb = bb + bc
		ck = cn
		goto cf
	}
	co = 0
	goto ch
aW:
	base.MemoryCopy(m, cs+e, J, ar)
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	goto aZ
a1:
	ct = ay + 12
	goto a0
a2:
	w = 0
	goto a5
a3:
	eR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR
	goto a4
a6:
	x = c + 24
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cu = 8531539
	bg = 0
	m.StepsLeft = b - 1
	cv = Fn10596(m, cu)
	a = m.M
	b = m.StepsLeft
	cw = cv + 17
	if uint32(r) <= uint32(cw) {
		az = bg
		goto z
	}
	m.StepsLeft = b - 1
	eT = Fn10583(m, w, 10813104, 17)
	a = m.M
	b = m.StepsLeft
	if eT != 0 {
		az = bg
		goto z
	}
	m.StepsLeft = b - 1
	eU = Fn10583(m, w+17, cu, cv)
	a = m.M
	b = m.StepsLeft
	if eU != 0 {
		az = bg
		goto z
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(w+cw))))
	az = base.B2i32(eV == 0)
z:
	if az != 0 {
		goto ci
	}
	cx = 8532057
cj:
	if w == 0 {
		goto ck
	}
	eW = *(*int32)(unsafe.Add(a, uint32(x)))
	cy = 16711935
	*(*int32)(unsafe.Add(a, uint32(e+eW))) = base.I32_rotr(r, int32(24))&cy | base.I32_rotr(r&cy, int32(8))
	eX = *(*int32)(unsafe.Add(a, uint32(x)))
	eY = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(e+eX)+4)) = eY
	if r != 0 {
		goto cl
	}
cm:
	aA = 0
	m.StepsLeft = b - 1
	e0 = Fn2088(m, aA, aA, aA)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(x)))
	cz = 4
	m.StepsLeft = b - 1
	cA = Fn2088(m, e0, e+e1+cz, r+cz)
	a = m.M
	b = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	cB = 16711935
	*(*int32)(unsafe.Add(a, uint32(e+e2+r)+8)) = base.I32_rotr(cA, int32(24))&cB | base.I32_rotr(cA&cB, int32(8))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r + e3 + 12
	bh = aA
cn:
	if bh != 0 {
		aQ = bh
		goto g
	}
	goto a7
ci:
	cx = 8428209
	goto cj
ck:
	bh = -6
	goto cn
cl:
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	base.MemoryCopy(m, e+eZ+8, w, r)
	goto cm
a8:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	goto a9
bb:
	cC = aC + 12
	goto ba
bc:
	aD = 0
	goto bf
bd:
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = e8
	goto be
bg:
	y = c + 24
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aD == 0 {
		goto co
	}
	fa = *(*int32)(unsafe.Add(a, uint32(y)))
	cD = 16711935
	*(*int32)(unsafe.Add(a, uint32(e+fa))) = base.I32_rotr(z, int32(24))&cD | base.I32_rotr(z&cD, int32(8))
	fb = *(*int32)(unsafe.Add(a, uint32(y)))
	fc = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(e+fb)+4)) = fc
	if z != 0 {
		goto cp
	}
cq:
	aE = 0
	m.StepsLeft = b - 1
	fe = Fn2088(m, aE, aE, aE)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	cE = 4
	m.StepsLeft = b - 1
	cF = Fn2088(m, fe, e+ff+cE, z+cE)
	a = m.M
	b = m.StepsLeft
	fg = *(*int32)(unsafe.Add(a, uint32(y)))
	cG = 16711935
	*(*int32)(unsafe.Add(a, uint32(e+fg+z)+8)) = base.I32_rotr(cF, int32(24))&cG | base.I32_rotr(cF&cG, int32(8))
	fh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + fh + 12
	bj = aE
cr:
	if bj != 0 {
		aQ = bj
		goto g
	}
	goto bh
co:
	bj = -6
	goto cr
cp:
	fd = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, e+fd+8, aD, z)
	goto cq
bi:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	goto bj
bl:
	cH = aG + 12
	goto bk
bm:
	A = 0
	goto bp
bn:
	fm = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aF))) = fm
	goto bo
br:
	cL = 8428209
	goto bs
bt:
	bm = -6
	goto bw
bu:
	fu = *(*int32)(unsafe.Add(a, uint32(B)))
	base.MemoryCopy(m, e+fu+8, A, s)
	goto bv
by:
	cQ = 0
	goto bz
bA:
	c8 = 1
	goto D
bB:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	goto bG
bI:
	cS = Y + 12
	bo = bo - 1
	goto bH
bJ:
	fB = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fB
	goto bK
bL:
	fC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(aL))) = fC
	goto bM
bN:
	c1 = cT
	c2 = 0
	goto bQ
bR:
	bv = -6
	goto bU
bS:
	fI = *(*int32)(unsafe.Add(a, uint32(C)))
	base.MemoryCopy(m, e+fI+8, c3, D)
	goto bT
}
func Fn8556(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, A, aK, B, C, D, E, F, aL, f, aM, X, Y, Z, G int32
	var aa, j, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, ab, k, l, ac, a3, a4, a5, a6, a7, a8, a9, ba, n, o int32
	var ad, ae, bb, bc, bd, be, h, H, af, ag, I, ah, p, J, ai, K int32
	var bf, bg, q, bh, bi, r, aj, ak, L, al, s, am, N, an, O, bj int32
	var P, Q, ao, t, ap, R, aq, S, bk, d, bl, ar, as, bm, bn, bo int32
	var bp, bq, br, bs, bt, at, au, bu, bv, T, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var e, bS, av, aw, ax, ay, U, az, u, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, v, w, aA, b9, ca, cb, cc int32
	var cd, ce, cf, cg, ch, aB, aC, aD, aE, aF, V, aG, ci, W, aH, cj int32
	var ck, cl, cm, aI, x, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, y, z, aJ, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, c int32
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch g & 15 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
e:
	n = 11267408
	o = -20
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 0
	if o == ad {
		h = g
		H = ad
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 < ae {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bb < l0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc+(l0-ae)<<1))))
	h = g
	H = bd
k:
	af = H & 65535
	if af|base.B2i32(12287 < uint32(l0-7680)) != 0 {
		r = af
		goto f
	}
	ag = 0
	I = 409
	ah = ag
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ah
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I <= p {
		goto z
	}
	J = p + (I - 1)
	ai = 1
	K = J >> (uint(ai) % 32)
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(J&2147483646<<(uint(ai)%32))+uint32(_consts[82]))))
	if uint32(l0) < uint32(bf) {
		goto A
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1|2)+uint32(_consts[82]))))
	if uint32(l0&65535) <= uint32(bg) {
		q = K
		goto m
	}
	p = K + 1
	goto y
d:
	m.StepsLeft = b
	return -1
b:
	m.StepsLeft = b
	return c
c:
	c = 0
	goto b
f:
	aj = 0
	if base.B2i32(aj < r)|base.B2i32(42663 < uint32(l0-131083)) == aj {
		goto B
	}
	P = r
C:
	if 0 < P {
		d = P
		goto n
	}
D:
	switch l0 - 65093 {
	case 0:
		e = 9022
		goto g
	case 1:
		goto E
	default:
	}
	if 191 < uint32(l0-63773) {
		goto F
	}
	Q = 7
	ao = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = ao
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q <= t {
		goto I
	}
	ap = t + (Q - 1)
	R = int32(uint32(ap) >> 1)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap&-2)+uint32(_consts[83]))))
	if l0 < aq {
		goto J
	}
	if uint32(l0) <= uint32(aq) {
		S = R
		goto o
	}
	t = R + 1
	goto H
K:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[84]))))
	h = C
	H = be
	goto k
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 24 < uint32(B) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	C = g & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = C
	D = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(D)%32))+uint32(_consts[85]))))
	F = B + base.B2i32(l0 == 769)&(base.B2i32(E == 596)|base.B2i32(E == 652)|base.B2i32(uint32((E-601)&65535) < uint32(D)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(F<<(uint(D)%32))+uint32(_consts[86]))))
	if l0 == aL {
		goto K
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[87]))))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	X = *(*int32)(unsafe.Add(a, uint32(aM)))
	if X != 30 {
		goto L
	}
	aa = 128
	k = int32(uint32(f)>>8) + aa
	l = f&255 + aa
h:
	ac = -1
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, k, a3)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 < 0 {
		c = ac
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if 0 <= a9 {
		goto t
	}
	c = ac
	goto b
u:
	if base.B2i32(l0 == 12791)|base.B2i32(uint32(l0-12459) < 30)|(base.B2i32(uint32(l0-596) < 150)|base.B2i32(uint32(l0-12363) < 9)|base.B2i32(l0 == 230)) == 0 {
		goto e
	}
	i = 0
	A = 11243392
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 25 {
		goto e
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if aK != l0 {
		i = i + 1
		A = A + 4
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g + 1
	goto c
N:
	if C != 512 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	ab = 127
	k = int32(uint32(f)>>8) & ab
	l = f & ab
	goto h
L:
	if X != 37 {
		goto N
	}
	Y = 1
	Z = (int32(uint32(f)>>8)-Y)>>(uint(Y)%32) + 113
	G = f & 255
	if f&256 != 0 {
		k = Z
		l = G - base.B2i32(uint32(G) < 96) + 32
		goto h
	}
	k = Z
	l = G + 126
	goto h
O:
	j = -1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, 27, aN)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP < 0 {
		c = j
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aT = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, 36, aR)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT < 0 {
		c = j
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, 40, aV)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX < 0 {
		c = j
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, 81, aZ)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 0 {
		c = j
		goto b
	}
	goto P
a:
	m.StepsLeft = b
	return 0
l:
	n = n + 8
	o = o + 4
	goto w
Q:
	if q < 0 {
		r = ag
		goto f
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[88]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[82]))))
	r = l0 + bh - bi
	goto f
m:
	goto Q
z:
	q = -1
	goto m
A:
	I = K
	ah = p
	goto x
p:
	m.StepsLeft = b - 1
	cL = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL < 0 {
		goto d
	}
	goto c
R:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(ch)))
	if aB == 37 {
		goto S
	}
	aG = int32(uint32(d)>>8) & 255
	if uint32(aG-127) <= 25 {
		goto T
	}
	W = d
U:
	aH = d & 255
	if aB == 30 {
		goto V
	}
	if h&65280 != 768 {
		goto W
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 768
	y = W
	z = aH
i:
	aJ = -1
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cF = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, y, cD)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF < 0 {
		c = aJ
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, z, cH)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if 0 <= cJ {
		goto c
	}
	c = aJ
	goto b
g:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	av = *(*int32)(unsafe.Add(a, uint32(bS)))
	if av != 30 {
		goto X
	}
	az = 128
	v = int32(uint32(e)>>8) | az
	w = e&255 + az
j:
	aA = -1
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, v, b9)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb < 0 {
		c = aA
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cf = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, w, cd)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if 0 <= cf {
		goto c
	}
	c = aA
	goto b
Y:
	if 32511 < uint32(d) {
		goto R
	}
	e = d
	goto g
Z:
	if base.B2i32(ar != 37)|base.B2i32(62 < uint32(d-161)) == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	bQ = Fn8663(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ < 0 {
		goto d
	}
	goto c
r:
	au = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if base.B2i32(h&65280 == au)|base.B2i32(bv != 43) == au {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bK = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, at, bI)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if 0 <= bK {
		goto c
	}
	goto d
F:
	if l0 != 0 {
		goto p
	}
	at = 0
	goto r
n:
	if uint32(d) <= 127 {
		at = d
		goto r
	}
	if 255 < uint32(d) {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ar != 30 {
		goto Z
	}
	as = -1
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, 142, bm)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo < 0 {
		c = as
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if 0 <= bs {
		goto c
	}
	c = as
	goto b
B:
	ak = l0 - 131072
	L = 303
	al = 0
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = al
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L <= s {
		goto af
	}
	am = s + (L - 1)
	N = int32(uint32(am) >> 1)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am&-2)+uint32(_consts[89]))))
	if ak < an {
		goto ag
	}
	if uint32(ak) <= uint32(an) {
		O = N
		goto s
	}
	s = N + 1
	goto ae
ah:
	if O < 0 {
		goto D
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[90]))))
	P = bj
	goto C
s:
	goto ah
af:
	O = -1
	goto s
ag:
	L = N
	al = s
	goto ad
E:
	e = 9021
	goto g
ai:
	if S < 0 {
		goto p
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[91]))))
	d = bk
	goto n
o:
	goto ai
I:
	S = -1
	goto o
J:
	Q = R
	ao = t
	goto G
ab:
	T = -1
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	by = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, 27, bw)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by < 0 {
		c = T
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bC = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, 40, bA)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC < 0 {
		c = T
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bG = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, 66, bE)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG < 0 {
		c = T
		goto b
	}
	goto ac
aa:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO < 0 {
		goto d
	}
	goto c
aj:
	if h&65280 != 512 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	v = int32(uint32(e) >> 8)
	w = e & 255
	goto j
X:
	if av != 37 {
		goto aj
	}
	aw = 1
	if uint32(e) < 24320 {
		goto am
	}
	ax = 177
an:
	ay = int32(uint32(int32(uint32(e)>>8)-aw)>>(uint(aw)%32)) + ax
	U = e & 255
	if e&256 != 0 {
		v = ay
		w = U - base.B2i32(uint32(U) < 96) + 32
		goto j
	}
	v = ay
	w = U + 126
	goto j
am:
	ax = 113
	goto an
ak:
	u = -1
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bV = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, 27, bT)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV < 0 {
		c = u
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, 36, bX)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ < 0 {
		c = u
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, 40, b1)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 < 0 {
		c = u
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, 81, b5)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 < 0 {
		c = u
		goto b
	}
	goto al
S:
	aC = int32(uint32(d)>>8) & 255
	aD = 1
	if uint32(aC) < 95 {
		goto ao
	}
	aE = 177
ap:
	aF = (aC-aD)>>(uint(aD)%32) + aE
	V = d & 255
	if d&256 != 0 {
		goto aq
	}
	y = aF
	z = V + 126
	goto i
ao:
	aE = 113
	goto ap
aq:
	y = aF
	z = V - base.B2i32(uint32(V) < 96) + 32
	goto i
T:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[92]))))
	W = ci + 33
	goto U
V:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cl = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, 143, cj)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl < 0 {
		goto d
	}
	aI = 128
	y = W | aI
	z = aH | aI
	goto i
W:
	x = -1
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	co = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cp = m.T0[co].(func(*base.Module, int32, int32) int32)(m, 27, cn)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp < 0 {
		c = x
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ct = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, 36, cr)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct < 0 {
		c = x
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cx = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, 40, cv)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx < 0 {
		c = x
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, 80, cz)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB < 0 {
		c = x
		goto b
	}
	goto q
	goto q
}
func Fn8564(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, w, x, y, z, k, l, i, e, n, j, o, p, A, B int32
	var C, D, q, E, F, G, H, r, I, J, K, L, s, N, O, P int32
	var Q, t, R, S, T, U, f, d, V, W, X, Y, Z, aa, ab, ac int32
	var u, ad, ae, af, v, ag, ah, ai, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch c & 15 {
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
	}
a:
	g = 0
e:
	m.StepsLeft = b
	return g
f:
	m.StepsLeft = b
	return -1
g:
	if uint32(l0) <= 127 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-161) <= 62 {
		goto s
	}
	v = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	ah = m.T0[u].(func(*base.Module, int32, int32) int32)(m, v, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah < 0 {
		g = v
		goto e
	}
	goto a
c:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X < 0 {
		goto f
	}
	goto a
h:
	d = -1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f
	goto a
i:
	f = 128
	goto d
t:
	f = c + 1
	goto d
q:
	if l0&-9 == 66 {
		f = 0
		goto d
	}
	if l0 == 73 {
		f = 32
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	t = -1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, t, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if 0 <= T {
		goto a
	}
	g = t
	goto e
p:
	if l0&-3 == 64 {
		goto i
	}
	if l0 == 63 {
		f = 160
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	s = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, s, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= P {
		goto a
	}
	g = s
	goto e
o:
	if l0&-3 == 64 {
		goto i
	}
	if l0 == 40 {
		f = c + 1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	r = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, r, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 <= K {
		goto a
	}
	g = r
	goto e
n:
	switch l0 - 36 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c & -16
	q = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, q, E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if 0 <= G {
		goto a
	}
	g = q
	goto e
m:
	k = c & -16
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = k
	if uint32(l0-33) <= 93 {
		goto v
	}
	p = -1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, p, A)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if 0 <= C {
		goto a
	}
	g = p
	goto e
l:
	if l0 == 27 {
		f = c + 2
		goto d
	}
	h = l0 - 33
	if base.B2i32(c != 32)|base.B2i32(62 < uint32(h)) == 0 {
		goto w
	}
	if c != 128 {
		goto x
	}
	if 94 < uint32(h) {
		goto g
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	f = c + 1
	goto d
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0+65344, w)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if 0 <= y {
		goto a
	}
	goto f
b:
	m.StepsLeft = b
	return 0
x:
	if 94 < uint32(h) {
		goto g
	}
	if c == 160 {
		goto y
	}
	goto g
v:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + l*94
	if k == 128 {
		goto z
	}
	if 19 < uint32(l-33) {
		goto h
	}
	d = i + 54209
	goto c
z:
	e = i - 3102
	if e <= 170 {
		goto A
	}
	if 93 < uint32(e-1161) {
		goto j
	}
	j = e<<1 + 10970446
k:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if o != 0 {
		d = o
		goto c
	}
	goto h
j:
	n = i - 3135
	if uint32(n) <= 7807 {
		goto B
	}
	if 375 < uint32(e-8305) {
		goto h
	}
	j = e<<1 + 10956686
	goto k
A:
	switch e + -64 {
	case 0:
		d = 65340
		goto c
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
		goto j
	}
	d = 65506
	goto c
F:
	d = 65505
	goto c
E:
	d = 65504
	goto c
G:
	d = 65293
	goto c
D:
	d = 8741
	goto c
C:
	d = 65374
	goto c
B:
	j = n<<1 + 10889328
	goto k
u:
	f = c + 3
	goto d
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l0, Z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab < 0 {
		goto f
	}
	goto a
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	ae = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0+65216, ad)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae < 0 {
		goto f
	}
	goto a
	goto a
}
func Fn9522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aH, c, d, aI, t, aJ, aK, aL, aM, aN, J, K, u, v, w int32
	var x, aO, aP, L, N, y, aQ, aR, aS, O, aT, f, aU, P, aV, aW int32
	var aX, Q, aY, j, aZ, z, a0, R, a1, a2, a3, a4, a5, S, a6, a7 int32
	var a8, a9, ba, T, U, bb, V, bc, bd, l, W, X, Y, Z, A, be int32
	var aa, ab, bf, ac, bg, bh, n, bi, ad, bj, k, bk, bl, bm, ae, af int32
	var ag, bn, B, ah, bo, o, ai, aj, bp, ak, bq, br, al, bs, bt, bu int32
	var bv, bw, bx, C, am, by, bz, D, e, bA, bB, bC, an, bD, ao, bE int32
	var bF, bG, bH, p, bI, bJ, bK, bL, bM, ap, aq, ar, bN, bO, bP, E int32
	var g, bQ, bR, as, bS, bT, q, bU, bV, bW, bX, bY, bZ, r, b0, b1 int32
	var b2, at, b3, b4, b5, au, b6, b7, b8, b9, ca, cb, cc, cd, av, aw int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, F, cq, cr, cs int32
	var ct, cu, cv, ax, cw, G, H, ay, az, aA, I, aB, aC, cx, s, cy int32
	var aD, aE, cz, cA, aF, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, h int32
	var aG, cN, cO, cP int64
	_ = aZ
	i = 0
	aH = m.G0
	c = aH - 176
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn9521(m, l0, l5, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if d == 0 {
		h = i
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aK != 0 {
		goto r
	}
j:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 61, 8713001, c)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = i
b:
	m.G0 = c + 176
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
r:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aN == 4 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = l1
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 44, 8712822, c+160)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = i
	goto b
u:
	m.StepsLeft = b - 1
	Fn9559(m)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.StepsLeft = b - 1
	f = Fn4988(m, O+17, aT-1)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if P != 119 {
		goto v
	}
w:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	aX = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	Q = 0
	aY = m.G0
	j = aY - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	aG = 1000000000
	m.StepsLeft = b - 1
	aZ = Fn10427(m, Q, aG, j+8)
	a = m.M
	b = m.StepsLeft
	cN = *(*int64)(unsafe.Add(a, uint32(j)+8))
	cO = base.I64_div_u_s(cN, aG)
	m.G0 = j + 16
	m.StepsLeft = b - 1
	z = Fn9386(m, aW, f, aX, l2, Q, c+168, base.I32_wrap_i64(cO))
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = z
	if z == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	S = Fn3118(m, 11700396, z, 0, l2)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if l5 == 0 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if a9 == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	m.StepsLeft = b - 1
	T = Fn4501(m, ba, 8476768, 4)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+172))
	V = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if bc != 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if bd != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn4501(m, U, 8435283, 8)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if W == 12 {
		goto y
	}
	Z = W
	A = l
z:
	if Z != 4 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if be&-61441 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bf & -61441
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bg | bh
c:
	m.StepsLeft = b - 1
	n = Fn4501(m, U, 8609441, 8)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bi == 12 {
		goto A
	}
	k = n
B:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	m.StepsLeft = b - 1
	Fn9539(m, bl+24)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ae&65280 == 0 {
		o = k
		goto k
	}
	if ae&255 == 10 {
		goto C
	}
	B = k
D:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bo + 1
	o = B
k:
	cP = *(*int64)(unsafe.Add(a, uint32(o)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+32)) = bp
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = cP
	ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+236)))
	br = bq | 2
	*(*uint16)(unsafe.Add(a, uint32(ak)+236)) = uint16(br)
d:
	if l4 == 0 {
		h = S
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+172))
	bs = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bt
	m.StepsLeft = b - 1
	bw = Fn4447(m, 4096, 8619901, c+144)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bw
	h = S
	goto b
s:
	J = t + 16
	K = 8476768
	if J == K {
		goto E
	}
	u = J
	v = K
	w = 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 0 {
		goto G
	}
	x = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[9]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[9]))))
	if L == N {
		u = u + x
		v = v + x
		w = w - x
		goto F
	}
	y = L - N
l:
	if y == 0 {
		goto u
	}
	goto t
E:
	y = 0
	goto l
G:
	y = 0
	goto l
e:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	h = 0
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = l3 & 128
	if am == 0 {
		goto n
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if by != 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = 0
	m.StepsLeft = b - 1
	e = Fn9375(m, C+16, bz, D, D, D)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if e == 0 {
		goto H
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e)+236)))
	if an&96 != 0 {
		goto I
	}
	if an&256 != 0 {
		goto J
	}
	ap = e + 180
K:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != 0 {
		E = aq
		goto o
	}
	m.StepsLeft = b - 1
	ar = Fn9367(m, e)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if ar != 0 {
		E = ar
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bO
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 21, 8715738, c+96)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto e
v:
	if P != 114 {
		goto m
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if aV != 43 {
		goto m
	}
	goto w
x:
	R = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if R != 0 {
		goto L
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = f
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 22, 8715555, c+112)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = R
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 22, 8461360, c+128)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn4930(m, a2)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto e
y:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if Y == 0 {
		goto c
	}
	Z = Y
	A = X
	goto z
A:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if bj == 0 {
		goto d
	}
	k = ad
	goto B
C:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = af + 8
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if bn == 0 {
		o = ag
		goto k
	}
	B = ag
	goto D
p:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	cJ = Fn3118(m, 11700396, cI, 0, l2)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	h = cJ
	goto b
f:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto p
M:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+172))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+106)))
	if ce&1 != 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.StepsLeft = b - 1
	cg = Fn9566(m, av, cf, c+168, 2)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ci
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 68, 8461360, c+32)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn4930(m, ck)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	Fn9545(m, cm)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	h = i
	goto b
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if au != 0 {
		goto N
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 16, 8715510, c+48)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
O:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	h = i
	goto b
n:
	m.StepsLeft = b - 1
	b2 = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	at = 0
	m.StepsLeft = b - 1
	b3 = Fn9377(m, c+172, C, f, b2, 8477598, at, c+168, at)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == -1 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if b5 != 0 {
		goto M
	}
	goto g
H:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bB
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 71, 8534943, c+80)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
I:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = 0
	m.StepsLeft = b - 1
	bE = Fn9377(m, c+172, bD, 8480220, 14, 8477598, ao, c+168, ao)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == -1 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bG == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if l4 != 0 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto p
P:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bI&64 == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	goto Q
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ + 1
	goto S
o:
	m.StepsLeft = b - 1
	g = Fn4986(m, 1, 112)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = 0
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bR
	as = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(g)+106)))
	bT = bS | 33
	*(*uint16)(unsafe.Add(a, uint32(g)+106)) = uint16(bT)
	m.StepsLeft = b - 1
	q = Fn4986(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = q
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+237)))
	if bV&1 == 0 {
		goto T
	}
U:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = bY + 1
	m.StepsLeft = b - 1
	Fn836(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if l4 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if b0&64 == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto f
J:
	bL = *(*int32)(unsafe.Add(a, _consts[93]))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+232))
	ap = bL + bM*12
	goto K
T:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = bW + 1
	m.StepsLeft = b - 1
	Fn9543(m, e, E)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto U
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b1 + 1
	goto W
N:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = au
	m.StepsLeft = b - 1
	Fn3059(m, l0, l5, l3, 16, 8461360, c - -64)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn4930(m, b7)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto O
q:
	if am == 0 {
		goto h
	}
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if cp&1 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+172))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+48))
	cs = 1
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+236)))
	if cu&96 == 0 {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(cv)+48))
	cw = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if cw != 14 {
		goto i
	}
	G = ax + 16
	H = 8480220
	ay = 14
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if az == aA {
		goto Y
	}
	aC = az - aA
Z:
	if aC != 0 {
		goto i
	}
	cx = 0
	*(*uint8)(unsafe.Add(a, _consts[94])) = uint8(cx)
h:
	if l4 == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+172))
	cB = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	cD = *(*int32)(unsafe.Add(a, uint32(aF)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cC
	m.StepsLeft = b - 1
	cF = Fn4447(m, 4096, 8619901, c+16)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = cF
	goto f
i:
	s = cr + 16
	m.StepsLeft = b - 1
	cy = Fn10596(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn10584(m, s, 47, cy+1)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[95])) = 0
	goto h
Y:
	I = 1
	aB = ay - I
	if aB != 0 {
		G = G + I
		H = H + I
		ay = aB
		goto X
	}
	aC = 0
	goto Z
aa:
	aE = aD - s
	*(*int32)(unsafe.Add(a, _consts[96])) = aE
	m.StepsLeft = b - 1
	cz = Fn4988(m, s, aE)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = cz
	goto h
}
func Fn9761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bf, c, bg, e, al, bh, bi, am, bj, q, bk, G, bl, an, r int32
	var bm, ao, ap, H, I, aq, ar, bn, bo, as, s, at, t, au, bp, J int32
	var av, bq, br, K, aw, ax, ay, bs, L, bt, bu, az, bv, bw, bx, aA int32
	var by, aB, aC, bz, bA, N, aD, aE, bB, O, bC, aF, aG, bD, bE, bF int32
	var P, Q, R, S, T, bG, bH, u, bI, bJ, bK, aH, v, w, x, y int32
	var z, bL, aI, aJ, bM, bN, bO, bP, aK, bQ, bR, aL, d, bS, A, bT int32
	var bU, bV, aM, U, B, V, bW, h, bX, aN, bY, aO, bZ, aP, n, b0 int32
	var b1, b2, aQ, b3, k, aR, b4, W, b5, b6, b7, b8, b9, aS, aT, ca int32
	var cb, C, cc, cd, ce, aU, cf, aV, cg, aW, aX, D, ch, ci, X, Y int32
	var cj, aY, aZ, ck, cl, cm, cn, co, cp, cq, cr, cs, l, a0, ct, cu int32
	var a1, a2, cv, a3, cw, Z, aa, o, cx, a4, cy, ab, cz, p, cA, a5 int32
	var cB, cC, cD, ac, cE, cF, cG, cH, cI, E, cJ, a6, cK, F, ad, a7 int32
	var ae, af, ag, a8, a9, cL, ba, cM, j, ah, bb, g, cN, cO, bc, cP int32
	var ai, cQ, aj, cR, bd, cS, ak, cT, cU, i, cV int32
	var cW, be int64
	_, _, _, _ = bQ, bT, cb, cF
	f = 0
	bf = m.G0
	c = bf - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(bg-16)))
	if e == f {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l3 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if uint32(q-3) <= 4294967293 {
		goto w
	}
	aC = l0 + 48
	m.StepsLeft = b - 1
	bz = Fn707(m, aC, c+32, c+12, c+4)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn708(m, c+12)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if q == 1 {
		goto j
	}
	O = l0 - -64
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bC == 4 {
		goto y
	}
	aG = 2
	m.StepsLeft = b - 1
	bD = Fn696(m, O, c+8, aG)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = aG
	Q = 9
	R = bF
	S = O
	T = 0
k:
	m.StepsLeft = b - 1
	Fn672(m, Q, P, R, T, S)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
u:
	al = *(*int32)(unsafe.Add(a, _consts[29]))
	if al != 0 {
		goto z
	}
A:
	am = 0
	m.StepsLeft = b - 1
	Fn4470(m, am, 8425164, am)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
z:
	bh = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bi = *(*int32)(unsafe.Add(a, _consts[97]))
	if bh == bi {
		goto b
	}
	goto A
a:
	m.StepsLeft = b
	return
l:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bS == 0 {
		goto B
	}
	aM = aL
C:
	U = c + 40
	B = c + 12
	V = (aM | l2) & 255
	bW = m.G0
	h = bW - 48
	m.G0 = h
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aN = *(*int32)(unsafe.Add(a, _consts[26]))
	if base.B2i32(bX != 1)|base.B2i32(aN == e) == 0 {
		goto D
	}
	aP = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if n == 0 {
		goto F
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(n == aN)|base.B2i32(b0 != 1) != 0 {
		aP = n
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b1
	aQ = 0
	m.StepsLeft = b - 1
	Fn4470(m, aQ, 8622244, h+16)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	i = aQ
c:
	m.G0 = h + 48
	if i == 0 {
		goto G
	}
	if l3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
H:
	bO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if 0 <= bO {
		aL = aI
		d = J
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, _consts[97]))
	aK = 0
	m.StepsLeft = b - 1
	bQ = Fn527(m, bP, aK, 8389201, aK)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
m:
	bM = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	Fn682(m, bM, aJ, 8445978, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
f:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI&-25 == 0 {
		goto H
	}
	aJ = 3
	goto m
e:
	m.StepsLeft = b - 1
	Fn672(m, z, y, v, x, w)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
n:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = bK + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	v = aH
	w = G
	x = f
	y = 1
	z = 3
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if q&-2 != 2 {
		goto I
	}
	G = l0 + 48
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bl != 8 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	r = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if e != r {
		goto J
	}
	J = an
K:
	av = l0 - -64
	m.StepsLeft = b - 1
	bq = Fn707(m, av, c+32, c+12, c+4)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn708(m, c+12)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if q == 2 {
		goto f
	}
	L = l0 + 80
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bt == 4 {
		goto M
	}
	az = 3
	m.StepsLeft = b - 1
	bv = Fn696(m, L, c+8, az)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = bx
	w = L
	x = f
	y = az
	z = 9
	goto e
I:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	v = 0
	w = f
	x = f
	y = f
	z = 1
	goto e
J:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bm&1 != 0 {
		goto N
	}
	as = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = base.B2i32(s == e)
	if s == e {
		t = at
		goto g
	}
	if s != 0 {
		as = s
		goto O
	}
	t = at
g:
	au = t
P:
	if au == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	J = bp
	goto K
N:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if ao == 0 {
		goto Q
	}
	ap = ao + 1
	H = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ap - 1
	aq = 0
	ar = base.B2i32(I != aq)
	if I == aq {
		t = ar
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)+288))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+H)))
	if bo != e {
		ap = I
		H = H + 4
		goto R
	}
	t = ar
	goto g
Q:
	au = 0
	goto P
L:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K != 0 {
		goto S
	}
	aw = 12
T:
	ax = 2
	if K != 0 {
		goto U
	}
	ay = 9
V:
	v = K
	w = av
	x = aw
	y = ax
	z = ay
	goto e
S:
	aw = 0
	goto T
U:
	ay = ax
	goto V
M:
	bu = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	goto f
o:
	if u&-25 != 0 {
		aJ = 2
		goto m
	}
	if uint32(u) < 16 {
		aL = u
		d = f
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	Fn682(m, bI, 2, 8628994, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
j:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = bH
	goto o
w:
	aA = 1
	m.StepsLeft = b - 1
	Fn671(m, aA, 2)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aB = 0
	P = aB
	Q = aA
	R = f
	S = f
	T = aB
	goto k
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != 0 {
		goto W
	}
	aD = 9
X:
	if N != 0 {
		goto Y
	}
	aE = 12
Z:
	P = 1
	Q = aD
	R = N
	S = aC
	T = aE
	goto k
W:
	aD = 2
	goto X
Y:
	aE = 0
	goto Z
y:
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	u = aF
	goto o
B:
	A = 0
	m.StepsLeft = b - 1
	bT = Fn769(m, c+40, A, A, A, c+12, A)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = bV
	goto C
D:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	aO = 0
	m.StepsLeft = b - 1
	Fn4470(m, aO, 8512819, h)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	i = aO
	goto c
F:
	if d != 0 {
		goto aa
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cE&268435539 != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	cH = Fn714(m, e)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto ac
	}
p:
	i = 0
	goto c
q:
	if ah == 0 {
		i = j
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bb | -2147483648
	if V&1 != 0 {
		goto ad
	}
ae:
	m.StepsLeft = b - 1
	g = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cO
	cW = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cW
	be = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(g))) = be
	if base.I32_wrap_i64(be) == 12716880 {
		goto af
	}
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ai != 0 {
		goto ah
	}
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aj != 0 {
		goto aj
	}
ak:
	bd = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bd
	cS = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = cS
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak
	if bd&65280 != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ah
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(V)
	m.StepsLeft = b - 1
	Fn4377(m, j, g)
	a = m.M
	b = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	i = j
	goto c
ac:
	m.StepsLeft = b - 1
	E = Fn4362(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	F = cK
	ad = f
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = 4
	ae = F
	af = F<<2 - a7
	ag = E + 28 + F<<(uint(a7)%32)
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae <= 0 {
		j = E
		ah = ad
		goto q
	}
	a8 = ae - 1
	a9 = 4
	*(*int64)(unsafe.Add(a, uint32(ag-a9))) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(a6)+184))
	ba = *(*int32)(unsafe.Add(a, uint32(cL+af)))
	if ba == 0 {
		ae = a8
		af = af - a9
		ag = ag - 16
		goto ao
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(E+32+(cM-32)&-16)+12)) = 5
	F = a8
	ad = ad + 1
	goto an
aa:
	k = d
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aR == 0 {
		goto r
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+10)))
	if b4 == 0 {
		goto r
	}
	W = 0
	m.StepsLeft = b - 1
	Fn4470(m, W, 8490933, W)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	i = W
	goto c
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(aT) {
		goto ar
	}
	cb = 12716524
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if cc&4 != 0 {
		goto as
	}
	aV = *(*int32)(unsafe.Add(a, _consts[99]))
	cg = *(*int32)(unsafe.Add(a, _consts[100]))
	aW = aV + (cg|C)<<2
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == -1 {
		goto h
	}
	D = aX + aV
	ch = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if C == ch {
		goto au
	}
av:
	aW = D + 12
	goto at
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if b6&-1073741824 != 1073741824 {
		goto aq
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	if b7&64 != 0 {
		goto aw
	}
	aS = k
ax:
	k = aS
	goto ap
aw:
	m.StepsLeft = b - 1
	b8 = Fn4372(m, k)
	a = m.M
	b = m.StepsLeft
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aS = b9
	goto ax
d:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cs & -257
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != 0 {
		goto ay
	}
az:
	Z = f
	aa = f
	o = f
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if cx <= Z {
		j = d
		ah = o
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(a4)+184))
	ab = *(*int32)(unsafe.Add(a, uint32(cy+aa)))
	if ab == 0 {
		ac = o
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	p = d + 32 + (cz-32)&-16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cA != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5
	ac = o + 1
s:
	Z = Z + 1
	aa = aa + 4
	o = ac
	goto aA
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aT & 1073741823
	m.StepsLeft = b - 1
	Fn4374(m, d)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto d
aD:
	if X != 0 {
		goto aE
	}
	if 15 < uint32(V) {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY&256 != 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if ck == 2720 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aY | 256
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
	co = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	m.StepsLeft = b - 1
	m.T0[co].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq - 1
	cr = *(*int32)(unsafe.Add(a, _consts[29]))
	if cr != 0 {
		goto p
	}
	goto d
i:
	goto aD
h:
	X = 0
	goto i
as:
	cd = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(cd) <= uint32(C) {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, _consts[99]))
	aU = ce + C<<4
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+8)))
	if cf != 0 {
		X = aU
		goto i
	}
	goto h
au:
	ci = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ci == 0 {
		X = D
		goto i
	}
	goto av
aE:
	Y = 0
	m.StepsLeft = b - 1
	Fn4470(m, Y, 8576806, Y)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	i = Y
	goto c
aF:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+192))
	if cm == 0 {
		goto d
	}
	goto aG
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 2 <= uint32(a0) {
		goto aH
	}
	a3 = l
aI:
	m.StepsLeft = b - 1
	Fn4570(m, a3, 2723)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto az
aH:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ct&64 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a0 - 1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = cu
aK:
	m.StepsLeft = b - 1
	a2 = Fn4533(m, a1)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a2
	a3 = a2
	goto aI
aJ:
	a1 = l
	goto aK
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if a5&128 == 0 {
		goto t
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if cB&2 != 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if (cC|a5)&32 != 0 {
		ac = o
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn4358(m, d, p)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	goto aC
ab:
	m.StepsLeft = b - 1
	cF = Fn718(m, h+32, e)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto p
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bb | -1073741824
	goto ae
af:
	m.StepsLeft = b - 1
	bc = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	base.MemoryCopy(m, bc, int32(12716880), int32(156))
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	goto ag
ah:
	cQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cQ + 1
	goto ai
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR + 1
	goto ak
al:
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	goto am
G:
	m.StepsLeft = b - 1
	Fn708(m, B)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, av, B, C, aw, ax, ay, f, az, aA, D, E, aB, aC, aD, g int32
	var aE, F, G, aF, aG, aH, h, aI, aJ, H, I, aK, aL, aM, i, aN int32
	var J, K, aO, aP, aQ, j, aR, aS, L, N, aT, aU, aV, k, aW, O int32
	var P, aX, aY, aZ, l, a0, a1, Q, R, a2, a3, a4, n, a5, S, T int32
	var a6, a7, a8, o, a9, ba, U, V, bb, bc, bd, p, be, W, X, bf int32
	var bg, bh, q, bi, bj, Y, Z, bk, bl, bm, r, bn, aa, ab, bo, bp int32
	var bq, s, br, bs, ac, ad, bt, bu, bv, t, bw, ae, af, bx, by, bz int32
	var u, bA, bB, ag, ah, bC, bD, bE, v, bF, ai, aj, bG, bH, bI, w int32
	var bJ, bK, ak, al, bL, bM, bN, x, bO, am, an, bP, bQ, bR, y, bS int32
	var bT, ao, ap, bU, bV, bW, z, bX, aq, ar, bY, bZ, b0, A, b1, b2 int32
	var as, b3, b4, b5, d, b6, b7, b8, b9, ca, at, cb, cc, cd, e, ce int32
	var cf, cg, ch, au, ci, cj, ck int32
	c = 12717112
	av = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[104])) = av
	B = *(*int32)(unsafe.Add(a, uint32(l0-272)))
	if B != 0 {
		goto l
	}
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0-268)))
	if aA == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0-256)))
	if D != 0 {
		goto n
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0-252)))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[104]))
	aF = *(*int32)(unsafe.Add(a, _consts[105]))
	if G == aF {
		goto p
	}
	h = G
q:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	aI = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aI + 16
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0-248)))
	if aJ == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0-236)))
	if H != 0 {
		goto r
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0-232)))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[104]))
	aO = *(*int32)(unsafe.Add(a, _consts[105]))
	if K == aO {
		goto t
	}
	j = K
u:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	aR = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aR + 16
c:
	aS = *(*int32)(unsafe.Add(a, uint32(l0-228)))
	if aS == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0-216)))
	if L != 0 {
		goto v
	}
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0-212)))
	if O == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[104]))
	aX = *(*int32)(unsafe.Add(a, _consts[105]))
	if P == aX {
		goto x
	}
	l = P
y:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	a0 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = a0 + 16
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0-208)))
	if a1 == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0-196)))
	if Q != 0 {
		goto z
	}
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0-192)))
	if S == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[104]))
	a6 = *(*int32)(unsafe.Add(a, _consts[105]))
	if T == a6 {
		goto B
	}
	o = T
C:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	a9 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = a9 + 16
e:
	ba = *(*int32)(unsafe.Add(a, uint32(l0-188)))
	if ba == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0-176)))
	if U != 0 {
		goto D
	}
E:
	W = *(*int32)(unsafe.Add(a, uint32(l0-172)))
	if W == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[104]))
	bf = *(*int32)(unsafe.Add(a, _consts[105]))
	if X == bf {
		goto F
	}
	q = X
G:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	bi = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bi + 16
f:
	bj = *(*int32)(unsafe.Add(a, uint32(l0-168)))
	if bj == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0-156)))
	if Y != 0 {
		goto H
	}
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l0-152)))
	if aa == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[104]))
	bo = *(*int32)(unsafe.Add(a, _consts[105]))
	if ab == bo {
		goto J
	}
	s = ab
K:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	br = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = br + 16
g:
	bs = *(*int32)(unsafe.Add(a, uint32(l0-148)))
	if bs == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0-136)))
	if ac != 0 {
		goto L
	}
M:
	ae = *(*int32)(unsafe.Add(a, uint32(l0-132)))
	if ae == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	bx = *(*int32)(unsafe.Add(a, _consts[105]))
	if af == bx {
		goto N
	}
	u = af
O:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	bA = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bA + 16
h:
	bB = *(*int32)(unsafe.Add(a, uint32(l0-128)))
	if bB == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0-116)))
	if ag != 0 {
		goto P
	}
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0-112)))
	if ai == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, _consts[104]))
	bG = *(*int32)(unsafe.Add(a, _consts[105]))
	if aj == bG {
		goto R
	}
	w = aj
S:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	bJ = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bJ + 16
i:
	bK = *(*int32)(unsafe.Add(a, uint32(l0-108)))
	if bK == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if ak != 0 {
		goto T
	}
U:
	am = *(*int32)(unsafe.Add(a, uint32(l0-92)))
	if am == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, _consts[104]))
	bP = *(*int32)(unsafe.Add(a, _consts[105]))
	if an == bP {
		goto V
	}
	y = an
W:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	bS = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bS + 16
j:
	bT = *(*int32)(unsafe.Add(a, uint32(l0-88)))
	if bT == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0-76)))
	if ao != 0 {
		goto X
	}
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	if aq == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, _consts[104]))
	bY = *(*int32)(unsafe.Add(a, _consts[105]))
	if ar == bY {
		goto Z
	}
	A = ar
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	b1 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = b1 + 16
k:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0-55))))
	if b2 != 0 {
		goto ab
	}
ac:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0-39))))
	if ca != 0 {
		goto ad
	}
ae:
	au = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	ci = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (ci - au) >> 4
	m.StepsLeft = b - 1
	cj = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b
	return cj
l:
	C = *(*int32)(unsafe.Add(a, _consts[104]))
	aw = *(*int32)(unsafe.Add(a, _consts[105]))
	if C == aw {
		goto af
	}
	f = C
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	az = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = az + 16
	goto m
af:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[104]))
		f = ay
		goto ag
	}
a:
	m.StepsLeft = b
	return 0
n:
	E = *(*int32)(unsafe.Add(a, _consts[104]))
	aB = *(*int32)(unsafe.Add(a, _consts[105]))
	if E == aB {
		goto ah
	}
	g = E
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	aE = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aE + 16
	goto o
ah:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[104]))
	g = aD
	goto ai
p:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[104]))
	h = aH
	goto q
r:
	I = *(*int32)(unsafe.Add(a, _consts[104]))
	aK = *(*int32)(unsafe.Add(a, _consts[105]))
	if I == aK {
		goto aj
	}
	i = I
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	aN = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aN + 16
	goto s
aj:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[104]))
	i = aM
	goto ak
t:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[104]))
	j = aQ
	goto u
v:
	N = *(*int32)(unsafe.Add(a, _consts[104]))
	aT = *(*int32)(unsafe.Add(a, _consts[105]))
	if N == aT {
		goto al
	}
	k = N
am:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	aW = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = aW + 16
	goto w
al:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[104]))
	k = aV
	goto am
x:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[104]))
	l = aZ
	goto y
z:
	R = *(*int32)(unsafe.Add(a, _consts[104]))
	a2 = *(*int32)(unsafe.Add(a, _consts[105]))
	if R == a2 {
		goto an
	}
	n = R
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	a5 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = a5 + 16
	goto A
an:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[104]))
	n = a4
	goto ao
B:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[104]))
	o = a8
	goto C
D:
	V = *(*int32)(unsafe.Add(a, _consts[104]))
	bb = *(*int32)(unsafe.Add(a, _consts[105]))
	if V == bb {
		goto ap
	}
	p = V
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	be = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = be + 16
	goto E
ap:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[104]))
	p = bd
	goto aq
F:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[104]))
	q = bh
	goto G
H:
	Z = *(*int32)(unsafe.Add(a, _consts[104]))
	bk = *(*int32)(unsafe.Add(a, _consts[105]))
	if Z == bk {
		goto ar
	}
	r = Z
as:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	bn = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bn + 16
	goto I
ar:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, _consts[104]))
	r = bm
	goto as
J:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[104]))
	s = bq
	goto K
L:
	ad = *(*int32)(unsafe.Add(a, _consts[104]))
	bt = *(*int32)(unsafe.Add(a, _consts[105]))
	if ad == bt {
		goto at
	}
	t = ad
au:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	bw = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bw + 16
	goto M
at:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[104]))
	t = bv
	goto au
N:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[104]))
	u = bz
	goto O
P:
	ah = *(*int32)(unsafe.Add(a, _consts[104]))
	bC = *(*int32)(unsafe.Add(a, _consts[105]))
	if ah == bC {
		goto av
	}
	v = ah
aw:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	bF = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bF + 16
	goto Q
av:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, _consts[104]))
	v = bE
	goto aw
R:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[104]))
	w = bI
	goto S
T:
	al = *(*int32)(unsafe.Add(a, _consts[104]))
	bL = *(*int32)(unsafe.Add(a, _consts[105]))
	if al == bL {
		goto ax
	}
	x = al
ay:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	bO = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bO + 16
	goto U
ax:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[104]))
	x = bN
	goto ay
V:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[104]))
	y = bR
	goto W
X:
	ap = *(*int32)(unsafe.Add(a, _consts[104]))
	bU = *(*int32)(unsafe.Add(a, _consts[105]))
	if ap == bU {
		goto az
	}
	z = ap
aA:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	bX = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = bX + 16
	goto Y
az:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[104]))
	z = bW
	goto aA
Z:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[104]))
	A = b0
	goto aa
ab:
	as = *(*int32)(unsafe.Add(a, _consts[104]))
	b3 = *(*int32)(unsafe.Add(a, _consts[105]))
	if as == b3 {
		goto aB
	}
	d = as
aC:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0-60)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+-64)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	b9 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = b9 + 16
	goto ac
aB:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[104]))
	d = b5
	goto aC
ad:
	at = *(*int32)(unsafe.Add(a, _consts[104]))
	cb = *(*int32)(unsafe.Add(a, _consts[105]))
	if at == cb {
		goto aD
	}
	e = at
aE:
	ce = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	ch = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = ch + 16
	goto ae
aD:
	m.StepsLeft = b - 1
	Fn4643(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[104]))
	e = cd
	goto aE
}
func Fn10139(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, aG, J, c, aH, K, aI, L, N, aJ, aK, aL, O, aM, aN, aO int32
	var z, aP, d, aQ, P, aR, aS, aT, aU, e, aV, Q, aW, aX, aY, R int32
	var A, aZ, f, a0, S, a1, a2, a3, a4, g, a5, T, a6, a7, a8, U int32
	var B, a9, h, ba, V, bb, bc, bd, be, i, bf, W, bg, bh, bi, X int32
	var C, bj, j, bk, Y, bl, bm, bn, bo, k, bp, Z, bq, br, bs, aa int32
	var D, bt, l, bu, ab, bv, bw, bx, by, n, bz, ac, bA, bB, bC, ad int32
	var E, bD, o, bE, ae, bF, bG, bH, bI, p, bJ, af, bK, bL, bM, ag int32
	var F, bN, q, bO, ah, bP, bQ, bR, bS, r, bT, ai, bU, bV, bW, aj int32
	var G, bX, s, bY, ak, bZ, b0, b1, b2, t, b3, al, b4, b5, b6, am int32
	var H, b7, u, b8, an, b9, ca, cb, cc, v, cd, ao, ce, cf, cg, ap int32
	var I, ch, w, ci, aq, cj, ck, cl, cm, x, cn, ar, co, cp, cq, as int32
	var at, cr, y, cs, au, ct, cu, cv, cw int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	m.StepsLeft = b - 1
	Fn4647(m, l0-48)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0+-64)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	J = l0 - 280
	c = *(*int32)(unsafe.Add(a, uint32(J)))
	if c != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn10145(m, J)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = l0 - 268
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP != 0 {
		goto z
	}
A:
	A = l0 - 248
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aZ != 0 {
		goto B
	}
C:
	B = l0 - 228
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a9 != 0 {
		goto D
	}
E:
	C = l0 - 208
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if bj != 0 {
		goto F
	}
G:
	D = l0 - 188
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if bt != 0 {
		goto H
	}
I:
	E = l0 - 168
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if bD != 0 {
		goto J
	}
K:
	F = l0 - 148
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if bN != 0 {
		goto L
	}
M:
	G = l0 - 128
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	if bX != 0 {
		goto N
	}
O:
	H = l0 - 108
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if b7 != 0 {
		goto P
	}
Q:
	I = l0 - 88
	ch = *(*int32)(unsafe.Add(a, uint32(I)))
	if ch != 0 {
		goto R
	}
S:
	at = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if at != 0 {
		goto T
	}
U:
	y = *(*int32)(unsafe.Add(a, uint32(l0-272)))
	if y == 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	au = cs - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	if au == 0 {
		goto V
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if cu&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, y)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4360(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
x:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH == 0 {
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn4930(m, K)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
w:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N != 0 {
		goto W
	}
	O = L
X:
	m.StepsLeft = b - 1
	Fn6044(m, O)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto y
W:
	m.StepsLeft = b - 1
	Fn5402(m, N)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aL
	goto X
z:
	d = *(*int32)(unsafe.Add(a, uint32(l0-256)))
	if d == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aS&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn708(m, z)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-252)))
	if e == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aV - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q == 0 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aX&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	R = l0 - 264
	av = 0
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(R))) = av
	goto A
Y:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
Z:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
B:
	f = *(*int32)(unsafe.Add(a, uint32(l0-236)))
	if f == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	S = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S == 0 {
		goto aa
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2&-1008 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn708(m, A)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0-232)))
	if g == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	T = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T == 0 {
		goto ab
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a7&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	U = l0 - 244
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(U))) = aw
	goto C
aa:
	m.StepsLeft = b - 1
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto e
ab:
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
D:
	h = *(*int32)(unsafe.Add(a, uint32(l0-216)))
	if h == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	V = ba - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V == 0 {
		goto ac
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bc&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4630(m, h)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn708(m, B)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0-212)))
	if i == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	W = bf - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W == 0 {
		goto ad
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bh&-1008 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4630(m, i)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	X = l0 - 224
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(X))) = ax
	goto E
ac:
	m.StepsLeft = b - 1
	Fn4369(m, h)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto g
ad:
	m.StepsLeft = b - 1
	Fn4369(m, i)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto h
F:
	j = *(*int32)(unsafe.Add(a, uint32(l0-196)))
	if j == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = bk - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y == 0 {
		goto ae
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bm&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4630(m, j)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	Fn708(m, C)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0-192)))
	if k == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = bp - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z == 0 {
		goto af
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if br&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4630(m, k)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	aa = l0 - 204
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(aa))) = ay
	goto G
ae:
	m.StepsLeft = b - 1
	Fn4369(m, j)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto i
af:
	m.StepsLeft = b - 1
	Fn4369(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto j
H:
	l = *(*int32)(unsafe.Add(a, uint32(l0-176)))
	if l == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = bu - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab == 0 {
		goto ag
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bw&-1008 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4630(m, l)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn708(m, D)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0-172)))
	if n == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	ac = bz - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac == 0 {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bB&-1008 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4630(m, n)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	ad = l0 - 184
	az = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(ad))) = az
	goto I
ag:
	m.StepsLeft = b - 1
	Fn4369(m, l)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto k
ah:
	m.StepsLeft = b - 1
	Fn4369(m, n)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto l
J:
	o = *(*int32)(unsafe.Add(a, uint32(l0-156)))
	if o == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = bE - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae == 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bG&-1008 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4630(m, o)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
m:
	m.StepsLeft = b - 1
	Fn708(m, E)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0-152)))
	if p == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	af = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af == 0 {
		goto aj
	}
	bL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bL&-1008 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4630(m, p)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	ag = l0 - 164
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(ag))) = aA
	goto K
ai:
	m.StepsLeft = b - 1
	Fn4369(m, o)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto m
aj:
	m.StepsLeft = b - 1
	Fn4369(m, p)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto n
L:
	q = *(*int32)(unsafe.Add(a, uint32(l0-136)))
	if q == 0 {
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = bO - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah == 0 {
		goto ak
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bQ&-1008 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4630(m, q)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	Fn708(m, F)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0-132)))
	if r == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	ai = bT - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai == 0 {
		goto al
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bV&-1008 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4630(m, r)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aj = l0 - 144
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(aj))) = aB
	goto M
ak:
	m.StepsLeft = b - 1
	Fn4369(m, q)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto o
al:
	m.StepsLeft = b - 1
	Fn4369(m, r)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto p
N:
	s = *(*int32)(unsafe.Add(a, uint32(l0-116)))
	if s == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = bY - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak == 0 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if b0&-1008 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4630(m, s)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn708(m, G)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0-112)))
	if t == 0 {
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	al = b3 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al == 0 {
		goto an
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if b5&-1008 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4630(m, t)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	am = l0 - 124
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(am))) = aC
	goto O
am:
	m.StepsLeft = b - 1
	Fn4369(m, s)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto q
an:
	m.StepsLeft = b - 1
	Fn4369(m, t)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto r
P:
	u = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if u == 0 {
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	an = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an == 0 {
		goto ao
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ca&-1008 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4630(m, u)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
s:
	m.StepsLeft = b - 1
	Fn708(m, H)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0-92)))
	if v == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = cd - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao == 0 {
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cf&-1008 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4630(m, v)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	ap = l0 - 104
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(ap))) = aD
	goto Q
ao:
	m.StepsLeft = b - 1
	Fn4369(m, u)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto s
ap:
	m.StepsLeft = b - 1
	Fn4369(m, v)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto t
R:
	w = *(*int32)(unsafe.Add(a, uint32(l0-76)))
	if w == 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = ci - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq == 0 {
		goto aq
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ck&-1008 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4630(m, w)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
u:
	m.StepsLeft = b - 1
	Fn708(m, I)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	if x == 0 {
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = cn - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar == 0 {
		goto ar
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cp&-1008 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4630(m, x)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	as = l0 - 84
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(as))) = aE
	goto S
aq:
	m.StepsLeft = b - 1
	Fn4369(m, w)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto u
ar:
	m.StepsLeft = b - 1
	Fn4369(m, x)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto v
T:
	m.StepsLeft = b - 1
	Fn4930(m, at)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4369(m, y)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var d, b2, g, al, N, am, b3, an, w, n, ao, b4, O, ap, aq, ar int32
	var x, b5, as, at, P, au, b6, av, y, o, aw, b7, Q, ax, ay, az int32
	var z, b8, aA, aB, R, aC, b9, aD, A, p, aE, ca, S, aF, aG, aH int32
	var B, cb, aI, aJ, T, aK, cc, aL, C, q, aM, cd, U, aN, aO, aP int32
	var ce, aQ, cf, aR, f, i, j, V, aS, aT, aU, aV, W, aW, aX, aY int32
	var X, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var D, E, Y, Z, aa, be, bf, cg, k, l, r, ab, bg, ac, bh, bi int32
	var bj, bk, bl, bm, c, ch, bn, ci, bo, cj, bp, ck, bq, cl, br, cm int32
	var bs, cn, bt, co, cp, bu, bv, bw, e, bx, ad, by, cq, bz, F, s int32
	var bA, cr, ae, bB, bC, bD, G, cs, bE, bF, af, bG, ct, bH, H, t int32
	var bI, cu, ag, bJ, bK, bL, I, cv, bM, bN, ah, bO, cw, bP, J, u int32
	var bQ, cx, ai, bR, bS, bT, K, cy, bU, bV, aj, bW, cz, bX, L, v int32
	var bY, cA, ak, bZ, b0, b1, cB, b int32
	_, _, _, _, _, _, _, _ = b4, b7, ca, cd, cr, cu, cx, cA
	d = 0
	b2 = m.G0
	g = b2 - 16
	switch l0 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = 5
	m.StepsLeft = h
	return -1
a:
	m.StepsLeft = h
	return b
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aQ == 58 {
		goto i
	}
	aR = l1
j:
	f = 0
	i = aR
	j = -1
	V = aQ
k:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	aS = 0
	if base.B2i32(V&255 == 58)&base.B2i32(j < aS) == aS {
		goto l
	}
	X = 1
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<(uint(X)%32)))) = uint16(aZ)
	a0 = i + X
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if a1 == aZ {
		goto m
	}
	if f != 7 {
		bu = a0
		bv = f
		bw = a1
		goto e
	}
n:
	m.StepsLeft = h
	return 0
g:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	N = al - 48
	if 9 < uint32(N) {
		b = d
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if 9 < uint32(am-48) {
		goto o
	}
	if al == 48 {
		b = d
		goto a
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	an = 48
	w = b3 - an
	n = 10
	ao = N*n + am - an
	b4 = base.B2i32(uint32(w) < uint32(n))
	if uint32(w) < uint32(n) {
		goto p
	}
	O = ao
q:
	if 255 < uint32(O) {
		b = d
		goto a
	}
	if uint32(w) < uint32(n) {
		goto r
	}
	ap = 2
s:
	aq = O
	ar = ap
t:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aq)
	x = l1 + ar
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b5 != 46 {
		b = d
		goto a
	}
	as = x + 1
	at = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	P = at - 48
	if 9 < uint32(P) {
		b = d
		goto a
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(x)+2)))
	if 9 < uint32(au-48) {
		goto u
	}
	if at == 48 {
		b = d
		goto a
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(x)+3)))
	av = 48
	y = b6 - av
	o = 10
	aw = P*o + au - av
	b7 = base.B2i32(uint32(y) < uint32(o))
	if uint32(y) < uint32(o) {
		goto v
	}
	Q = aw
w:
	if 255 < uint32(Q) {
		b = d
		goto a
	}
	if uint32(y) < uint32(o) {
		goto x
	}
	ax = 2
y:
	ay = Q
	az = ax
z:
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(ay)
	z = az + as
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if b8 != 46 {
		b = d
		goto a
	}
	aA = z + 1
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	R = aB - 48
	if 9 < uint32(R) {
		b = d
		goto a
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	if 9 < uint32(aC-48) {
		goto A
	}
	if aB == 48 {
		b = d
		goto a
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(z)+3)))
	aD = 48
	A = b9 - aD
	p = 10
	aE = R*p + aC - aD
	ca = base.B2i32(uint32(A) < uint32(p))
	if uint32(A) < uint32(p) {
		goto B
	}
	S = aE
C:
	if 255 < uint32(S) {
		b = d
		goto a
	}
	if uint32(A) < uint32(p) {
		goto D
	}
	aF = 2
E:
	aG = S
	aH = aF
F:
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(aG)
	B = aH + aA
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cb != 46 {
		b = d
		goto a
	}
	aI = B + 1
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	T = aJ - 48
	if 9 < uint32(T) {
		b = d
		goto a
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	if uint32(aK-48) <= 9 {
		goto G
	}
	aO = 1
	aP = T
H:
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(aP)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aI))))
	m.StepsLeft = h
	return base.B2i32(ce == 0)
o:
	aq = N
	ar = 1
	goto t
p:
	O = w + ao*n
	goto q
r:
	ap = 3
	goto s
u:
	ay = P
	az = 1
	goto z
v:
	Q = y + aw*o
	goto w
x:
	ax = 3
	goto y
A:
	aG = R
	aH = 1
	goto F
B:
	S = A + aE*p
	goto C
D:
	aF = 3
	goto E
G:
	if aJ == 48 {
		b = d
		goto a
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	aL = 48
	C = cc - aL
	q = 10
	aM = T*q + aK - aL
	cd = base.B2i32(uint32(C) < uint32(q))
	if uint32(C) < uint32(q) {
		goto I
	}
	U = aM
J:
	if 255 < uint32(U) {
		b = d
		goto a
	}
	if uint32(C) < uint32(q) {
		goto K
	}
	aN = 2
L:
	aO = aN
	aP = U
	goto H
I:
	U = C + aM*q
	goto J
K:
	aN = 3
	goto L
i:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if cf == 58 {
		aR = l1 + 1
		goto j
	}
	m.StepsLeft = h
	return 0
M:
	e = 0
	bx = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	ad = bx - 48
	if 9 < uint32(ad) {
		b = e
		goto a
	}
	by = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32(by-48) {
		goto N
	}
	if bx == 48 {
		b = e
		goto a
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	bz = 48
	F = cq - bz
	s = 10
	bA = ad*s + by - bz
	cr = base.B2i32(uint32(F) < uint32(s))
	if uint32(F) < uint32(s) {
		goto O
	}
	ae = bA
P:
	if 255 < uint32(ae) {
		b = e
		goto a
	}
	if uint32(F) < uint32(s) {
		goto Q
	}
	bB = 2
R:
	bC = ae
	bD = bB
S:
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(bC)
	G = l + bD
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cs != 46 {
		b = e
		goto a
	}
	bE = G + 1
	bF = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	af = bF - 48
	if 9 < uint32(af) {
		b = e
		goto a
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if 9 < uint32(bG-48) {
		goto T
	}
	if bF == 48 {
		b = e
		goto a
	}
	ct = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	bH = 48
	H = ct - bH
	t = 10
	bI = af*t + bG - bH
	cu = base.B2i32(uint32(H) < uint32(t))
	if uint32(H) < uint32(t) {
		goto U
	}
	ag = bI
V:
	if 255 < uint32(ag) {
		b = e
		goto a
	}
	if uint32(H) < uint32(t) {
		goto W
	}
	bJ = 2
X:
	bK = ag
	bL = bJ
Y:
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(bK)
	I = bL + bE
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cv != 46 {
		b = e
		goto a
	}
	bM = I + 1
	bN = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	ah = bN - 48
	if 9 < uint32(ah) {
		b = e
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if 9 < uint32(bO-48) {
		goto Z
	}
	if bN == 48 {
		b = e
		goto a
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	bP = 48
	J = cw - bP
	u = 10
	bQ = ah*u + bO - bP
	cx = base.B2i32(uint32(J) < uint32(u))
	if uint32(J) < uint32(u) {
		goto aa
	}
	ai = bQ
ab:
	if 255 < uint32(ai) {
		b = e
		goto a
	}
	if uint32(J) < uint32(u) {
		goto ac
	}
	bR = 2
ad:
	bS = ai
	bT = bR
ae:
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(bS)
	K = bT + bM
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cy != 46 {
		b = e
		goto a
	}
	bU = K + 1
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	aj = bV - 48
	if 9 < uint32(aj) {
		b = e
		goto a
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if uint32(bW-48) <= 9 {
		goto af
	}
	b0 = 1
	b1 = aj
ag:
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(b1)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b0+bU))))
	b = base.B2i32(cB == 0)
	goto a
e:
	f = f + 1
	i = bu
	j = bv
	V = bw
	goto k
ah:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	bu = Y + 1
	bv = j
	bw = cp
	goto e
c:
	if r < 0 {
		goto d
	}
	bg = 1
	ac = g + r<<(uint(bg)%32)
	bh = (k-r)<<(uint(bg)%32) + 2
	if bh != 0 {
		goto ai
	}
aj:
	if 6 < k {
		goto d
	}
	bi = 1
	bj = 7 - k
	if bj <= bi {
		goto ak
	}
	bk = bj
al:
	bl = bk << 1
	if bl == 0 {
		goto d
	}
	base.MemoryFill(m, ac, int32(0), bl)
d:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	c = 8
	ch = bm<<(uint(c)%32) | int32(uint32(bm)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2))) = uint16(ch)
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	ci = bn<<(uint(c)%32) | int32(uint32(bn)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+2)) = uint16(ci)
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	cj = bo<<(uint(c)%32) | int32(uint32(bo)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cj)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	ck = bp<<(uint(c)%32) | int32(uint32(bp)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+6)) = uint16(ck)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	cl = bq<<(uint(c)%32) | int32(uint32(bq)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+8)) = uint16(cl)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	cm = br<<(uint(c)%32) | int32(uint32(br)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+10)) = uint16(cm)
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	cn = bs<<(uint(c)%32) | int32(uint32(bs)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+12)) = uint16(cn)
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	co = bt<<(uint(c)%32) | int32(uint32(bt)>>(uint(c)%32))
	*(*uint16)(unsafe.Add(a, uint32(l2)+14)) = uint16(co)
	if ab == 0 {
		goto M
	}
	m.StepsLeft = h
	return 1
b:
	*(*uint16)(unsafe.Add(a, uint32(g|f&7<<1))) = uint16(D)
	Y = i + E
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if Z == 0 {
		goto am
	}
	aa = 0
	if f == 7 {
		b = aa
		goto a
	}
	if Z == 58 {
		goto ah
	}
	if base.B2i32(j < 0)&base.B2i32(uint32(f) <= 5)|base.B2i32(Z != 46) != 0 {
		b = aa
		goto a
	}
	be = 1
	bf = f + be
	cg = 0
	*(*uint16)(unsafe.Add(a, uint32(g|bf&7<<(uint(be)%32)))) = uint16(cg)
	k = bf
	l = i
	r = j
	ab = aa
	goto c
f:
	a3 = 4
	a4 = a2 + W<<(uint(a3)%32)
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	a6 = a5 - 48
	if 10 <= uint32(a6) {
		goto an
	}
	a8 = a6
ao:
	a9 = a4<<(uint(a3)%32) + a8
	ba = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	bb = ba - 48
	if 10 <= uint32(bb) {
		goto ap
	}
	bd = bb
aq:
	D = a9<<4 + bd
	E = 4
	goto b
ar:
	a2 = aY - 87
	goto f
l:
	aT = base.I32_extend8_s(V)
	aU = aT - 48
	if 10 <= uint32(aU) {
		goto as
	}
	W = aU
at:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	aX = aW - 48
	if uint32(aX) < 10 {
		a2 = aX
		goto f
	}
	aY = aW | 32
	if uint32(aY-97) <= 5 {
		goto ar
	}
	D = W
	E = 1
	goto b
as:
	aV = aT | 32
	if 5 < uint32(aV-97) {
		goto n
	}
	W = aV - 87
	goto at
m:
	k = f
	l = a0
	r = f
	ab = X
	goto c
au:
	D = a9
	E = 3
	goto b
av:
	D = a4
	E = 2
	goto b
an:
	a7 = a5 | 32
	if 5 < uint32(a7-97) {
		goto av
	}
	a8 = a7 - 87
	goto ao
ap:
	bc = ba | 32
	if 5 < uint32(bc-97) {
		goto au
	}
	bd = bc - 87
	goto aq
am:
	if base.B2i32(f == 7)|base.B2i32(0 <= j) != 0 {
		k = f
		l = i
		r = j
		ab = 1
		goto c
	}
	m.StepsLeft = h
	return 0
ai:
	base.MemoryCopy(m, ac-k<<1+14, ac, bh)
	goto aj
ak:
	bk = bi
	goto al
N:
	bC = ad
	bD = 1
	goto S
O:
	ae = F + bA*s
	goto P
Q:
	bB = 3
	goto R
T:
	bK = af
	bL = 1
	goto Y
U:
	ag = H + bI*t
	goto V
W:
	bJ = 3
	goto X
Z:
	bS = ah
	bT = 1
	goto ae
aa:
	ai = J + bQ*u
	goto ab
ac:
	bR = 3
	goto ad
af:
	if bV == 48 {
		b = e
		goto a
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	bX = 48
	L = cz - bX
	v = 10
	bY = aj*v + bW - bX
	cA = base.B2i32(uint32(L) < uint32(v))
	if uint32(L) < uint32(v) {
		goto aw
	}
	ak = bY
ax:
	if 255 < uint32(ak) {
		b = e
		goto a
	}
	if uint32(L) < uint32(v) {
		goto ay
	}
	bZ = 2
az:
	b0 = bZ
	b1 = ak
	goto ag
aw:
	ak = L + bY*v
	goto ax
ay:
	bZ = 3
	goto az
}
