package p38

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p32"
	"math"
	"unsafe"
)

func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn4470(m, ah, ai, 8787023, c+32)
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
	g = Fn4984(m, C)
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
	Fn4470(m, W, X, 8916945, c+80)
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
	Fn4470(m, ae, ad, 8787166, c+48)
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
	Fn4470(m, ac, ab, 8787227, c - -64)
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
	h = Fn4984(m, G)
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
	j = Fn4984(m, J)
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
	L = Fn387(m, d, l1, i, l3)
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
	Fn388(m, d, l1, i, l3, L)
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
	l = Fn4984(m, P)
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
	az = 8531150
ab:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if e&4 != 0 {
		goto ac
	}
	aA = 8724178
ad:
	if ay != 0 {
		goto ae
	}
	aB = aA
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aB
	m.StepsLeft = b - 1
	Fn4470(m, ax, aw, 8504664, c)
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
	az = 8986334
	goto ab
ac:
	aA = 8644962
	goto ad
ae:
	aB = 8758836
	goto af
S:
	m.StepsLeft = b - 1
	bE = Fn367(m, l4)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4974(m)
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
	bJ = Fn4556(m, bE, c+96)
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
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	f = Fn4984(m, v)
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
	aY = Fn4757(m, l2)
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
	cf = Fn4772(m, 8897472, ax, d+16, cb, ay)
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
	cy = Fn4542(m, l0+88, d, e+32)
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
	aQ = Fn4934(m, 40)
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
	Fn4471(m, 16, 8723139, 0)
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
	Fn4471(m, aM, 8392149, e+16)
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
	Fn4471(m, aL, 8660741, e)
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
	a7 = Fn17657(m, t+16, l1+16, Y)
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
	bI = Fn4985(m, aq, ap)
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
	as = Fn4991(m, bL, bM<<2)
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
	a2 = Fn4490(m, l1)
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
	bk = Fn4985(m, ah, ag)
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
	bs = Fn4481(m)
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
	Fn4652(m, a8+ab<<4)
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
	Fn4936(m, i)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	bd = Fn4564(m, r, l1)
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
	Fn17682(m, i)
	a = m.M
	b = m.StepsLeft
	goto b
ah:
	m.StepsLeft = b - 1
	bi = Fn4991(m, ah, ag)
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
	Fn4652(m, bu+(ak-32)&-16)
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
	Fn17682(m, n)
	a = m.M
	b = m.StepsLeft
d:
	m.StepsLeft = b - 1
	bz = Fn4564(m, r, l1)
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
	bG = Fn4991(m, aq, ap)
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
	b9 = Fn4772(m, au+av, b4, d+av, b5, aw)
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
	Fn4482(m, aF)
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
	Fn4482(m, aI)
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
func Fn1214(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn4506(m, l1, 8622473, 11)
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
	ab = 9416820
v:
	m.StepsLeft = b - 1
	ac = Fn1038(m, Z+16, aP, c+28, ab)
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
	aX = Fn983(m, ac+72)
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
	Fn978(m, ac)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn987(m, a3)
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
	a6 = Fn981(m)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a6
	J = -1
	m.StepsLeft = b - 1
	j = Fn4506(m, l1, 8408067, 1)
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
	a9 = Fn4665(m, j, 0)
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
	k = Fn4506(m, l1, 8593925, 1)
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
	bd = Fn4665(m, k, 0)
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
	l = Fn4506(m, l1, 8756799, 1)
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
	bh = Fn4665(m, l, 0)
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
	n = Fn4506(m, l1, 8617408, 1)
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
	bl = Fn4665(m, n, 0)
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
	o = Fn4506(m, l1, 8609485, 1)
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
	bp = Fn4665(m, o, 0)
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
	p = Fn4506(m, l1, 8514062, 1)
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
	bt = Fn4665(m, p, 0)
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
	q = Fn4506(m, l1, 8633409, 1)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto R
	}
S:
	r = -1
	m.StepsLeft = b - 1
	s = Fn4506(m, l1, 8407768, 7)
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
	bC = Fn4665(m, s, 0)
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
	u = Fn4506(m, l1, 8524637, 16)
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
	bG = Fn4665(m, u, 0)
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
	w = Fn4506(m, l1, 8631059, 17)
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
	bK = Fn4665(m, w, 0)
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
	y = Fn4506(m, l1, 8428285, 6)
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
	bO = Fn4665(m, y, 0)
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
	A = Fn4506(m, l1, 8458787, 4)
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
	az = Fn4677(m, A)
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
	cp = Fn17652(m, aA+16)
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
	Fn4936(m, e)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
b:
	R = 0
	m.StepsLeft = b - 1
	B = Fn4506(m, l1, 8657365, 12)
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
	b1 = Fn4665(m, B, 0)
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
	D = Fn4506(m, l1, 8431858, 14)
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
	aE = Fn4677(m, D)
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
	cq = Fn17652(m, aF+16)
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
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
c:
	h = 0
	m.StepsLeft = b - 1
	E = Fn4506(m, l1, 8636511, 21)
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
	cd = Fn4665(m, E, 0)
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
	G = Fn4506(m, l1, 8636533, 21)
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
	ch = Fn4665(m, G, 0)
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
	I = Fn4506(m, l1, 8597288, 13)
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
	Fn4475(m, 0, 8510383, c)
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
	Fn982(m, ag)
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
	Fn982(m, ah)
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
	cs = Fn4676(m, q)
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
	Fn4661(m, d)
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
	Fn4661(m, d)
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
	cm = Fn4665(m, I, 0)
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
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	I = y&1023<<2 + 13342576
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
	Fn17682(m, f)
	a = m.M
	b = m.StepsLeft
	goto k
G:
	ad = 1
	m.StepsLeft = b - 1
	q = Fn1423(m, l0, l1, e-ad, l3, l4, l5, ad, 0)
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
	bA = Fn17850(m, l0, i+8, am)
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
	bj = Fn17498(m, 0, aV, r+8)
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
	bB = Fn4984(m, h)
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
	Fn4936(m, j)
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
	g = Fn17681(m, Y)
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
	ay = Fn1423(m, l0, l1, av, l3, l4, l5, o&1, i+156)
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
	t = Fn17520(m, j, l0, 4096)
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
	au = Fn1423(m, l0, at, t, l3, l4, l5, o&at, i+156)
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
	u = Fn1423(m, l0, l1, e-aC, l3, l4, aD, 1, 0)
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
	Fn4936(m, j)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto u
	goto u
}
func Fn1582(m *base.Module, l0 int32, l1 int32) {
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
	ax = Fn690(m, V, aw)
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
	ay = 8986308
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
	bA = Fn697(m, X, j+12, az)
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
	Fn673(m, R, T, 0, U, S)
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
	Fn672(m, av, 4)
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
	F = Fn4998(m, i, aN, 24)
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
	A = Fn5001(m, e, 1, s, 24)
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
	aB = Fn690(m, Y, aA)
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
	aE = Fn694(m, aD, aC)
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
	Fn685(m, 3)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn680(m, 4, 8890260, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = b - 1
	q = Fn4998(m, i, 1, 24)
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
	E = Fn4998(m, af, c, i&-8+24)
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
	x = Fn5001(m, e, 1, G, 24)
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
	y = Fn4996(m, G&-8+24)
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
	t = Fn4996(m, s&-8+24)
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
func Fn1659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	F = Fn4994(m, l0, l1)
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
	af = Fn4734(m, l2, l3)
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
	bk = Fn4975(m)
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
	Fn4936(m, F)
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
	aI = Fn4985(m, Q, aj+1024)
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
	aP = Fn4985(m, c, am+1024)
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
	ao = Fn4984(m, Z+aR)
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
	bw = Fn17678(m, T, ao)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4936(m, ao)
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
	bd = Fn4985(m, c, av+1024)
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
	Fn4936(m, S)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	goto G
H:
	m.StepsLeft = a - 1
	Fn4936(m, ah)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	goto m
	goto m
}
func Fn2355(m *base.Module, l0 float64, l1 int32) int32 {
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
	bW = int32(*(*int16)(unsafe.Add(b, uint32(at)+uint32(_consts[10]))))
	*(*int32)(unsafe.Add(b, uint32(V)+8)) = bW
	ch = *(*int64)(unsafe.Add(b, uint32(at)+uint32(_consts[11])))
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
	aU = 9632624 - W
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
	ci = *(*int64)(unsafe.Add(b, uint32(aP)+uint32(_consts[12])))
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
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[13])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(ae<<3)+uint32(_consts[14])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(I&255*760+aF+Y<<2)+uint32(_consts[15])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[13])))
	if uint32(j) < uint32(aY) {
		F = P
		s = i
		goto f
	}
	ad = aY
	ae = P
	goto k
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[13])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[13])))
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
func Fn3293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4648(m, l2)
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
	Fn4648(m, l2)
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
	Fn4648(m, l2)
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
	Fn4648(m, l2)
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
	Fn4648(m, l2)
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
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn4648(m, l2)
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
	Fn4648(m, l2)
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
	Fn4648(m, l2)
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
	Fn4648(m, l2)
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
	Fn4648(m, l2)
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
func Fn5105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	jv = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[17])))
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
	if h+10637892 == 0 {
		goto c
	}
	if uint32(l1) <= 65535 {
		goto bt
	}
	gF = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[18])))
	jB = 0
	if base.B2i32(gF == jB)|base.B2i32(gF <= jB) != 0 {
		goto c
	}
	ny = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[19])))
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
	nn = 10637792
	if uint32(l1) <= 65535 {
		goto bz
	}
	gg = *(*int32)(unsafe.Add(b, _consts[20]))
	jr = 0
	if base.B2i32(gg == jr)|base.B2i32(gg <= jr) != 0 {
		goto f
	}
	nr = *(*int32)(unsafe.Add(b, _consts[21]))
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
	ng = 10626948
	if uint32(l1) <= 65535 {
		goto bE
	}
	f3 = *(*int32)(unsafe.Add(b, _consts[22]))
	jn = 0
	if base.B2i32(f3 == jn)|base.B2i32(f3 <= jn) != 0 {
		goto g
	}
	nk = *(*int32)(unsafe.Add(b, _consts[23]))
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
	m9 = 10637272
	if uint32(l1) <= 65535 {
		goto bJ
	}
	fQ = *(*int32)(unsafe.Add(b, _consts[24]))
	jj = 0
	if base.B2i32(fQ == jj)|base.B2i32(fQ <= jj) != 0 {
		goto h
	}
	nd = *(*int32)(unsafe.Add(b, _consts[25]))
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
	m2 = 10637156
	if uint32(l1) <= 65535 {
		goto bO
	}
	fD = *(*int32)(unsafe.Add(b, _consts[26]))
	jf = 0
	if base.B2i32(fD == jf)|base.B2i32(fD <= jf) != 0 {
		goto i
	}
	m6 = *(*int32)(unsafe.Add(b, _consts[27]))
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
	mV = 10637088
	if uint32(l1) <= 65535 {
		goto bT
	}
	fq = *(*int32)(unsafe.Add(b, _consts[28]))
	jb = 0
	if base.B2i32(fq == jb)|base.B2i32(fq <= jb) != 0 {
		goto j
	}
	mZ = *(*int32)(unsafe.Add(b, _consts[29]))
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
	mO = 10636800
	if uint32(l1) <= 65535 {
		goto bY
	}
	fd = *(*int32)(unsafe.Add(b, _consts[30]))
	i7 = 0
	if base.B2i32(fd == i7)|base.B2i32(fd <= i7) != 0 {
		goto k
	}
	mS = *(*int32)(unsafe.Add(b, _consts[31]))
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
	mH = 10636080
	if uint32(l1) <= 65535 {
		goto b3
	}
	e0 = *(*int32)(unsafe.Add(b, _consts[32]))
	i3 = 0
	if base.B2i32(e0 == i3)|base.B2i32(e0 <= i3) != 0 {
		goto l
	}
	mL = *(*int32)(unsafe.Add(b, _consts[33]))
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
	mA = 10626896
	if uint32(l1) <= 65535 {
		goto ca
	}
	eN = *(*int32)(unsafe.Add(b, _consts[34]))
	iZ = 0
	if base.B2i32(eN == iZ)|base.B2i32(eN <= iZ) != 0 {
		goto m
	}
	mE = *(*int32)(unsafe.Add(b, _consts[35]))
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
	mt = 10635756
	if uint32(l1) <= 65535 {
		goto cf
	}
	eA = *(*int32)(unsafe.Add(b, _consts[36]))
	iV = 0
	if base.B2i32(eA == iV)|base.B2i32(eA <= iV) != 0 {
		goto n
	}
	mx = *(*int32)(unsafe.Add(b, _consts[37]))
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
	mm = 10635476
	if uint32(l1) <= 65535 {
		goto cl
	}
	em = *(*int32)(unsafe.Add(b, _consts[38]))
	iP = 0
	if base.B2i32(em == iP)|base.B2i32(em <= iP) != 0 {
		goto o
	}
	mq = *(*int32)(unsafe.Add(b, _consts[39]))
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
	mf = 10635196
	if uint32(l1) <= 65535 {
		goto cq
	}
	d9 = *(*int32)(unsafe.Add(b, _consts[40]))
	iL = 0
	if base.B2i32(d9 == iL)|base.B2i32(d9 <= iL) != 0 {
		goto p
	}
	mj = *(*int32)(unsafe.Add(b, _consts[41]))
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
	l8 = 10635136
	if uint32(l1) <= 65535 {
		goto cv
	}
	dW = *(*int32)(unsafe.Add(b, _consts[42]))
	iH = 0
	if base.B2i32(dW == iH)|base.B2i32(dW <= iH) != 0 {
		goto q
	}
	mc = *(*int32)(unsafe.Add(b, _consts[43]))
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
	lW = 10626528
	if uint32(l1) <= 65535 {
		goto cE
	}
	dJ = *(*int32)(unsafe.Add(b, _consts[44]))
	iz = 0
	if base.B2i32(dJ == iz)|base.B2i32(dJ <= iz) != 0 {
		goto r
	}
	l5 = *(*int32)(unsafe.Add(b, _consts[45]))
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
	lP = 10635016
	if uint32(l1) <= 65535 {
		goto cJ
	}
	dw = *(*int32)(unsafe.Add(b, _consts[46]))
	iv = 0
	if base.B2i32(dw == iv)|base.B2i32(dw <= iv) != 0 {
		goto s
	}
	lT = *(*int32)(unsafe.Add(b, _consts[47]))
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
	lI = 10626392
	if uint32(l1) <= 65535 {
		goto cO
	}
	dj = *(*int32)(unsafe.Add(b, _consts[48]))
	iq = 0
	if base.B2i32(dj == iq)|base.B2i32(dj <= iq) != 0 {
		goto t
	}
	lM = *(*int32)(unsafe.Add(b, _consts[49]))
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
	lB = 10634784
	if uint32(l1) <= 65535 {
		goto cT
	}
	c6 = *(*int32)(unsafe.Add(b, _consts[50]))
	im = 0
	if base.B2i32(c6 == im)|base.B2i32(c6 <= im) != 0 {
		goto u
	}
	lF = *(*int32)(unsafe.Add(b, _consts[51]))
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
	lu = 10634520
	if uint32(l1) <= 65535 {
		goto cY
	}
	cT = *(*int32)(unsafe.Add(b, _consts[52]))
	ii = 0
	if base.B2i32(cT == ii)|base.B2i32(cT <= ii) != 0 {
		goto v
	}
	ly = *(*int32)(unsafe.Add(b, _consts[53]))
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
	ln = 10634032
	if uint32(l1) <= 65535 {
		goto c3
	}
	cG = *(*int32)(unsafe.Add(b, _consts[54]))
	id = 0
	if base.B2i32(cG == id)|base.B2i32(cG <= id) != 0 {
		goto w
	}
	lr = *(*int32)(unsafe.Add(b, _consts[55]))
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
	lg = 10633504
	if uint32(l1) <= 65535 {
		goto c8
	}
	ct = *(*int32)(unsafe.Add(b, _consts[56]))
	h9 = 0
	if base.B2i32(ct == h9)|base.B2i32(ct <= h9) != 0 {
		goto x
	}
	lk = *(*int32)(unsafe.Add(b, _consts[57]))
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
	k9 = 10632480
	if uint32(l1) <= 65535 {
		goto dd
	}
	cg = *(*int32)(unsafe.Add(b, _consts[58]))
	h5 = 0
	if base.B2i32(cg == h5)|base.B2i32(cg <= h5) != 0 {
		goto y
	}
	ld = *(*int32)(unsafe.Add(b, _consts[59]))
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
	k2 = 10632376
	if uint32(l1) <= 65535 {
		goto di
	}
	b3 = *(*int32)(unsafe.Add(b, _consts[60]))
	h1 = 0
	if base.B2i32(b3 == h1)|base.B2i32(b3 <= h1) != 0 {
		goto z
	}
	k6 = *(*int32)(unsafe.Add(b, _consts[61]))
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
	kV = 10632320
	if uint32(l1) <= 65535 {
		goto dn
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[62]))
	hX = 0
	if base.B2i32(bQ == hX)|base.B2i32(bQ <= hX) != 0 {
		goto A
	}
	kZ = *(*int32)(unsafe.Add(b, _consts[63]))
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
	kO = 10630488
	if uint32(l1) <= 65535 {
		goto ds
	}
	bD = *(*int32)(unsafe.Add(b, _consts[64]))
	hT = 0
	if base.B2i32(bD == hT)|base.B2i32(bD <= hT) != 0 {
		goto B
	}
	kS = *(*int32)(unsafe.Add(b, _consts[65]))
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
	kH = 10628656
	if uint32(l1) <= 65535 {
		goto dx
	}
	bq = *(*int32)(unsafe.Add(b, _consts[66]))
	hP = 0
	if base.B2i32(bq == hP)|base.B2i32(bq <= hP) != 0 {
		goto C
	}
	kL = *(*int32)(unsafe.Add(b, _consts[67]))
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
	kA = 10627112
	if uint32(l1) <= 65535 {
		goto dC
	}
	bd = *(*int32)(unsafe.Add(b, _consts[68]))
	hL = 0
	if base.B2i32(bd == hL)|base.B2i32(bd <= hL) != 0 {
		goto D
	}
	kE = *(*int32)(unsafe.Add(b, _consts[69]))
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
	kf = 10626528
	if uint32(l1) <= 65535 {
		goto dH
	}
	aC = *(*int32)(unsafe.Add(b, _consts[44]))
	hz = 0
	if base.B2i32(aC == hz)|base.B2i32(aC <= hz) != 0 {
		goto E
	}
	kj = *(*int32)(unsafe.Add(b, _consts[45]))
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
	km = 10626896
	if uint32(l1) <= 65535 {
		goto dM
	}
	aO = *(*int32)(unsafe.Add(b, _consts[34]))
	hD = 0
	if base.B2i32(aO == hD)|base.B2i32(aO <= hD) != 0 {
		goto F
	}
	kq = *(*int32)(unsafe.Add(b, _consts[35]))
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
	kt = 10626948
	if uint32(l1) <= 65535 {
		goto dR
	}
	a0 = *(*int32)(unsafe.Add(b, _consts[22]))
	hH = 0
	if base.B2i32(a0 == hH)|base.B2i32(a0 <= hH) != 0 {
		goto G
	}
	kx = *(*int32)(unsafe.Add(b, _consts[23]))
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
	j8 = 10626392
	if uint32(l1) <= 65535 {
		goto dW
	}
	ap = *(*int32)(unsafe.Add(b, _consts[48]))
	hv = 0
	if base.B2i32(ap == hv)|base.B2i32(ap <= hv) != 0 {
		goto H
	}
	kc = *(*int32)(unsafe.Add(b, _consts[49]))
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
	jU = 10625828
	if uint32(l1) <= 65535 {
		goto d2
	}
	P = *(*int32)(unsafe.Add(b, _consts[70]))
	hl = 0
	if base.B2i32(P == hl)|base.B2i32(P <= hl) != 0 {
		goto I
	}
	jY = *(*int32)(unsafe.Add(b, _consts[71]))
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
	j1 = 10626312
	if uint32(l1) <= 65535 {
		goto d7
	}
	ac = *(*int32)(unsafe.Add(b, _consts[72]))
	hp = 0
	if base.B2i32(ac == hp)|base.B2i32(ac <= hp) != 0 {
		goto J
	}
	j5 = *(*int32)(unsafe.Add(b, _consts[73]))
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
	jN = 10625828
	if uint32(l1) <= 65535 {
		goto ee
	}
	z = *(*int32)(unsafe.Add(b, _consts[70]))
	hh = 0
	if base.B2i32(z == hh)|base.B2i32(z <= hh) != 0 {
		goto K
	}
	jR = *(*int32)(unsafe.Add(b, _consts[71]))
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
	t = *(*int32)(unsafe.Add(b, _consts[74]))
	hf = 0
	if base.B2i32(t == hf)|base.B2i32(t <= hf) != 0 {
		goto K
	}
	jO = *(*int32)(unsafe.Add(b, _consts[75]))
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
	I = *(*int32)(unsafe.Add(b, _consts[74]))
	hj = 0
	if base.B2i32(I == hj)|base.B2i32(I <= hj) != 0 {
		goto I
	}
	jV = *(*int32)(unsafe.Add(b, _consts[75]))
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
	W = *(*int32)(unsafe.Add(b, _consts[76]))
	hn = 0
	if base.B2i32(W == hn)|base.B2i32(W <= hn) != 0 {
		goto J
	}
	j2 = *(*int32)(unsafe.Add(b, _consts[77]))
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
	aj = *(*int32)(unsafe.Add(b, _consts[78]))
	ht = 0
	if base.B2i32(aj == ht)|base.B2i32(aj <= ht) != 0 {
		goto H
	}
	j9 = *(*int32)(unsafe.Add(b, _consts[79]))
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
	aw = *(*int32)(unsafe.Add(b, _consts[80]))
	hx = 0
	if base.B2i32(aw == hx)|base.B2i32(aw <= hx) != 0 {
		goto E
	}
	kg = *(*int32)(unsafe.Add(b, _consts[81]))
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
	aI = *(*int32)(unsafe.Add(b, _consts[82]))
	hB = 0
	if base.B2i32(aI == hB)|base.B2i32(aI <= hB) != 0 {
		goto F
	}
	kn = *(*int32)(unsafe.Add(b, _consts[83]))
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
	aU = *(*int32)(unsafe.Add(b, _consts[84]))
	hF = 0
	if base.B2i32(aU == hF)|base.B2i32(aU <= hF) != 0 {
		goto G
	}
	ku = *(*int32)(unsafe.Add(b, _consts[85]))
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
	a7 = *(*int32)(unsafe.Add(b, _consts[86]))
	hJ = 0
	if base.B2i32(a7 == hJ)|base.B2i32(a7 <= hJ) != 0 {
		goto D
	}
	kB = *(*int32)(unsafe.Add(b, _consts[87]))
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
	bk = *(*int32)(unsafe.Add(b, _consts[88]))
	hN = 0
	if base.B2i32(bk == hN)|base.B2i32(bk <= hN) != 0 {
		goto C
	}
	kI = *(*int32)(unsafe.Add(b, _consts[89]))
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
	bx = *(*int32)(unsafe.Add(b, _consts[90]))
	hR = 0
	if base.B2i32(bx == hR)|base.B2i32(bx <= hR) != 0 {
		goto B
	}
	kP = *(*int32)(unsafe.Add(b, _consts[91]))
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
	bK = *(*int32)(unsafe.Add(b, _consts[92]))
	hV = 0
	if base.B2i32(bK == hV)|base.B2i32(bK <= hV) != 0 {
		goto A
	}
	kW = *(*int32)(unsafe.Add(b, _consts[93]))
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
	bX = *(*int32)(unsafe.Add(b, _consts[94]))
	hZ = 0
	if base.B2i32(bX == hZ)|base.B2i32(bX <= hZ) != 0 {
		goto z
	}
	k3 = *(*int32)(unsafe.Add(b, _consts[95]))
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
	ca = *(*int32)(unsafe.Add(b, _consts[96]))
	h3 = 0
	if base.B2i32(ca == h3)|base.B2i32(ca <= h3) != 0 {
		goto y
	}
	la = *(*int32)(unsafe.Add(b, _consts[97]))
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
	cn = *(*int32)(unsafe.Add(b, _consts[98]))
	h7 = 0
	if base.B2i32(cn == h7)|base.B2i32(cn <= h7) != 0 {
		goto x
	}
	lh = *(*int32)(unsafe.Add(b, _consts[99]))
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
	cA = *(*int32)(unsafe.Add(b, _consts[100]))
	ib = 0
	if base.B2i32(cA == ib)|base.B2i32(cA <= ib) != 0 {
		goto w
	}
	lo = *(*int32)(unsafe.Add(b, _consts[101]))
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
	cN = *(*int32)(unsafe.Add(b, _consts[102]))
	ig = 0
	if base.B2i32(cN == ig)|base.B2i32(cN <= ig) != 0 {
		goto v
	}
	lv = *(*int32)(unsafe.Add(b, _consts[103]))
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
	c0 = *(*int32)(unsafe.Add(b, _consts[104]))
	ik = 0
	if base.B2i32(c0 == ik)|base.B2i32(c0 <= ik) != 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(b, _consts[105]))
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
	dd = *(*int32)(unsafe.Add(b, _consts[78]))
	io = 0
	if base.B2i32(dd == io)|base.B2i32(dd <= io) != 0 {
		goto t
	}
	lJ = *(*int32)(unsafe.Add(b, _consts[79]))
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
	dq = *(*int32)(unsafe.Add(b, _consts[106]))
	it = 0
	if base.B2i32(dq == it)|base.B2i32(dq <= it) != 0 {
		goto s
	}
	lQ = *(*int32)(unsafe.Add(b, _consts[107]))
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
	dD = *(*int32)(unsafe.Add(b, _consts[80]))
	ix = 0
	if base.B2i32(dD == ix)|base.B2i32(dD <= ix) != 0 {
		goto r
	}
	lX = *(*int32)(unsafe.Add(b, _consts[81]))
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
	dQ = *(*int32)(unsafe.Add(b, _consts[108]))
	iF = 0
	if base.B2i32(dQ == iF)|base.B2i32(dQ <= iF) != 0 {
		goto q
	}
	l9 = *(*int32)(unsafe.Add(b, _consts[109]))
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
	d3 = *(*int32)(unsafe.Add(b, _consts[110]))
	iJ = 0
	if base.B2i32(d3 == iJ)|base.B2i32(d3 <= iJ) != 0 {
		goto p
	}
	mg = *(*int32)(unsafe.Add(b, _consts[111]))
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
	eg = *(*int32)(unsafe.Add(b, _consts[112]))
	iN = 0
	if base.B2i32(eg == iN)|base.B2i32(eg <= iN) != 0 {
		goto o
	}
	mn = *(*int32)(unsafe.Add(b, _consts[113]))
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
	eu = *(*int32)(unsafe.Add(b, _consts[114]))
	iT = 0
	if base.B2i32(eu == iT)|base.B2i32(eu <= iT) != 0 {
		goto n
	}
	mu = *(*int32)(unsafe.Add(b, _consts[115]))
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
	eH = *(*int32)(unsafe.Add(b, _consts[82]))
	iX = 0
	if base.B2i32(eH == iX)|base.B2i32(eH <= iX) != 0 {
		goto m
	}
	mB = *(*int32)(unsafe.Add(b, _consts[83]))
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
	eU = *(*int32)(unsafe.Add(b, _consts[116]))
	i1 = 0
	if base.B2i32(eU == i1)|base.B2i32(eU <= i1) != 0 {
		goto l
	}
	mI = *(*int32)(unsafe.Add(b, _consts[117]))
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
	e7 = *(*int32)(unsafe.Add(b, _consts[118]))
	i5 = 0
	if base.B2i32(e7 == i5)|base.B2i32(e7 <= i5) != 0 {
		goto k
	}
	mP = *(*int32)(unsafe.Add(b, _consts[119]))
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
	fk = *(*int32)(unsafe.Add(b, _consts[120]))
	i9 = 0
	if base.B2i32(fk == i9)|base.B2i32(fk <= i9) != 0 {
		goto j
	}
	mW = *(*int32)(unsafe.Add(b, _consts[121]))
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
	fx = *(*int32)(unsafe.Add(b, _consts[122]))
	jd = 0
	if base.B2i32(fx == jd)|base.B2i32(fx <= jd) != 0 {
		goto i
	}
	m3 = *(*int32)(unsafe.Add(b, _consts[123]))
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
	fK = *(*int32)(unsafe.Add(b, _consts[124]))
	jh = 0
	if base.B2i32(fK == jh)|base.B2i32(fK <= jh) != 0 {
		goto h
	}
	na = *(*int32)(unsafe.Add(b, _consts[125]))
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
	fX = *(*int32)(unsafe.Add(b, _consts[84]))
	jl = 0
	if base.B2i32(fX == jl)|base.B2i32(fX <= jl) != 0 {
		goto g
	}
	nh = *(*int32)(unsafe.Add(b, _consts[85]))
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
	ga = *(*int32)(unsafe.Add(b, _consts[126]))
	jp = 0
	if base.B2i32(ga == jp)|base.B2i32(ga <= jp) != 0 {
		goto f
	}
	no = *(*int32)(unsafe.Add(b, _consts[127]))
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
	gz = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[128])))
	jz = 0
	if base.B2i32(gz == jz)|base.B2i32(gz <= jz) != 0 {
		goto c
	}
	nv = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[129])))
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
	nB = 10626236
	if uint32(l1) <= 65535 {
		goto gz
	}
	gS = *(*int32)(unsafe.Add(b, _consts[130]))
	jH = 0
	if base.B2i32(gS == jH)|base.B2i32(gS <= jH) != 0 {
		goto L
	}
	nF = *(*int32)(unsafe.Add(b, _consts[131]))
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
	nI = 10626376
	if uint32(l1) <= 65535 {
		goto gE
	}
	g5 = *(*int32)(unsafe.Add(b, _consts[132]))
	jL = 0
	if base.B2i32(g5 == jL)|base.B2i32(g5 <= jL) != 0 {
		goto M
	}
	nM = *(*int32)(unsafe.Add(b, _consts[133]))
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
	gM = *(*int32)(unsafe.Add(b, _consts[134]))
	jF = 0
	if base.B2i32(gM == jF)|base.B2i32(gM <= jF) != 0 {
		goto L
	}
	nC = *(*int32)(unsafe.Add(b, _consts[135]))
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
	gZ = *(*int32)(unsafe.Add(b, _consts[136]))
	jJ = 0
	if base.B2i32(gZ == jJ)|base.B2i32(gZ <= jJ) != 0 {
		goto M
	}
	nJ = *(*int32)(unsafe.Add(b, _consts[137]))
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
	Fn6021(m, l0, bJ, bJ, 3, l1, R, R, R, 8951033, F)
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
	eP = Fn5336(m, k, d, 503, 2, af, bg, i, cL, 8954230, c+80)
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
	p = Fn5391(m, eR, c+92)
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
	e2 = Fn5113(m, ah, p, ai, bp, c8^bs+base.I32_rotl(c8, int32(24)), ak+12)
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
	e7 = Fn5336(m, k, d, 509, 2, db, ao, ao, ao, 8955549, c+16)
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
	fb = Fn5113(m, ap, p, aq, bC, dw^bF+base.I32_rotl(dw, int32(24)), as+12)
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
	fg = Fn5336(m, k, d, 509, 2, dz, aw, aw, aw, 8955549, c)
	a = m.M
	b = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	Q = aw
l:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fj = *(*int32)(unsafe.Add(a, _consts[138]))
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
	j = Fn5391(m, l1, f+12)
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
	dJ = Fn5113(m, S, j, T, aF, b9^aI+base.I32_rotl(b9, int32(24)), V+12)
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
	Fn5128(m, dQ, j, dR)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5340(m, q)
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
	dW = Fn5113(m, B, j, X, aQ, ct^aT+base.I32_rotl(ct, int32(24)), Z+12)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[139]))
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
	cv = Fn5028(m, j)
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
	ea = Fn5114(m, B, j, cw, e)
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
	eo = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn5490(m, ab, ab, ab, 23, ab)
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
	ax = Fn5107(m, 0, bN)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[138]))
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
	d1 = Fn5336(m, l, g, 509, 2, l1, aU, aU, aU, 8955549, f)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto f
aw:
	d8 = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn5340(m, e)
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
	cx = Fn5339(m, ee, l3)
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
	Fn5490(m, cy, ek, el, 23, cy)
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
	Fn6019(m, ei)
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
	eF = Fn5336(m, k, d, 503, 2, ad, a7, i, cG, 8954282, c+48)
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
	eD = Fn5336(m, k, d, 503, 2, ad, i, ae, ae, 8956316, c+32)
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
	eN = Fn5336(m, k, d, 503, 2, af, i, ag, ag, 8955792, c - -64)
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
	Fn5490(m, N, N, N, 23, N)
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
	Fn5490(m, bh, eW, eX, 23, bh)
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
	Fn6019(m, eU)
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
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c5 = *(*int32)(unsafe.Add(a, _consts[139]))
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
	Fn6019(m, l0)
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
	i = 8986334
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
	da = Fn6026(m, l0)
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
	dI = *(*int32)(unsafe.Add(a, _consts[140]))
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
	bn = Fn5133(m, dR, aJ-80)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto ab
	}
	cW = aJ
ac:
	dS = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	m.StepsLeft = b - 1
	Fn5145(m, dS, P, cW)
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
	dV = *(*int32)(unsafe.Add(a, _consts[139]))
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
	Fn6019(m, l0)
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
	co = Fn5239(m, l0, c, k)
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
	aE = 8986308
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
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[141]))))
	if bZ == 0 {
		ax = W
		goto h
	}
	b0 = 1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+uint32(_consts[142]))))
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
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an<<(uint(b2)%32))+uint32(_consts[143]))))
	ap = ao + 10650336
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[144]))))
	C = b3 & 63
	b4 = aS + X
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[145]))))
	b5 = dh - di
	if b5 != 0 {
		aq = b5
		goto u
	}
	b6 = ao + 10650338
	b7 = b4 + 1
	if uint32(al) < uint32(C) {
		goto ay
	}
	m.StepsLeft = b - 1
	dj = Fn17672(m, b7, b6, C-1)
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
	b8 = Fn17672(m, b7, b6, al-b0)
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
	a4 = Fn5241(m, l0)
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
	Fn6035(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn6032(m, l0, 31)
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
	dB = int32(*(*int16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[146]))))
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
	Fn6021(m, l0, 5, 114, 2, af, af, af, af, 8961493, e)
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
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	b1 = 8480841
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
	em = Fn5112(m, el, b1, q, ah, b2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	en = Fn5113(m, L, b1, q, ah, em, an+12)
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
	b4 = 8480841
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
	et = Fn5112(m, es, b4, r, b5, b6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eu = Fn5113(m, O, b4, r, b5, et, ao+12)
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
	ez = Fn5336(m, l0, l2, 533, 2, aq, as, as, as, 8955399, c)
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
	eM = Fn5336(m, l0, l2, 516, 2, ax, az, az, az, 8965661, c+192)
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
	eS = Fn5336(m, l0, l2, 500, 2, aC, aB, aD, aD, 8983489, c+160)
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
	fl = Fn5336(m, l0, l2, 502, 2, l5, aJ, aK, aK, 8951487, c - -64)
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
	fr = Fn5336(m, l0, l2, 508, 2, aM, aL, aN, aN, 8983867, c+32)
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
	dn = 8480841
au:
	ft = *(*int32)(unsafe.Add(a, uint32(e)+40))
	m.StepsLeft = b - 1
	fu = Fn5373(m, l0, l1, dn, ft, l5)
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
	g = Fn5388(m, bJ, l3, c+224, 50)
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
	bQ = 8480841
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
	dR = Fn5112(m, dQ, bQ, o, g, bR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dS = Fn5113(m, D, bQ, o, g, dR, ae+12)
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
	bT = 8480841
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
	dY = Fn5112(m, dX, bT, p, g, bU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dZ = Fn5113(m, F, bT, p, g, dY, af+12)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn5490(m, Y, Y, Y, 23, Y)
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
	Fn5490(m, bK, dw, dx, 23, bK)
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
	Fn6019(m, du)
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
	bL = 8480841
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
	dD = Fn5112(m, dC, aa, bL, g, bM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dE = Fn5113(m, y, aa, bL, g, dD, ab+12)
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
	bO = 8480841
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
	dK = Fn5112(m, dJ, aQ, bO, g, bP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dL = Fn5113(m, B, aQ, bO, g, dK, ac+12)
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
	bV = 8480841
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
	d8 = Fn5112(m, d7, aj, bV, ah, bW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d9 = Fn5113(m, G, aj, bV, ah, d8, ak+12)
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
	bY = 8480841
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
	ef = Fn5112(m, ee, aS, bY, bZ, b0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eg = Fn5113(m, J, aS, bY, bZ, ef, al+12)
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
	ex = Fn5336(m, l0, l2, 533, 2, aU, aq, ar, ar, 8955449, c+16)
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
	ch = Fn6073(m, l5, -1, s|2)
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
	aY = Fn6073(m, R, -1, cc)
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
	b9 = Fn6073(m, l5, -1, s)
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
	aV = Fn6073(m, l5, -1, s)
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
	aX = Fn6073(m, at, -1, s)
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
	a0 = Fn6073(m, av, -1, cc)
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
	eK = Fn5336(m, l0, l2, 516, 2, a1, ax, ay, ay, 8965717, c+208)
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
	eQ = Fn5336(m, l0, l2, 500, 2, a5, aC, aB, ck, 8983553, c+176)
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
	eX = Fn17663(m, cI, l5)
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
	e4 = Fn17663(m, c6, l5)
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
	fa = Fn5336(m, l0, l2, 537, 2, l5, aE, aF, aF, 8959911, c+128)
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
	ff = Fn5336(m, l0, l2, 527, 2, l5, aH, aI, aI, 8952721, c+96)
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
	e8 = Fn5336(m, l0, l2, 537, 2, l5, bs, aE, c9, 8959976, c+144)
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
	fd = Fn5336(m, l0, l2, 527, 2, l5, bx, aH, dd, 8952797, c+112)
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
	fj = Fn5336(m, l0, l2, 502, 2, l5, bE, aJ, di, 8951557, c+80)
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
	fp = Fn5336(m, l0, l2, 508, 2, bI, aM, aL, dl, 8983913, c+48)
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
func Fn5560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5532(m, C, x)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 8710092
	m.StepsLeft = b - 1
	Fn5527(m, l0, 10, 8958794, n)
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
	Fn5531(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5559(m, l0, 1)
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
	Fn5531(m, l0, g)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5559(m, l0, 1)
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
	Fn5532(m, aQ, z)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5532(m, aS, r)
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
	aE = Fn5562(m, l0, base.B2i32(l1 == 0), l2, g, e)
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
	aA = Fn5561(m, l0, l1, l2, e, g)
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
	aC = Fn5562(m, l0, l1, l2, e, g)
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
func Fn5562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn5532(m, aH, l3)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5532(m, aJ, l4)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 8662416
	m.StepsLeft = a - 1
	Fn5527(m, l0, 11, 8958794, e)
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
	Fn5531(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5564(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5531(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aF = Fn5560(m, l0, l1, l2)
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
	Fn5532(m, ac, l3)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5532(m, ae, l4)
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
	aa = Fn5561(m, l0, l1, l2, l3, l4)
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
	Fn5532(m, y, l3)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5532(m, A, l4)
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
	o = Fn5447(m, E)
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
	Fn5490(m, S, 0, T, 12, g+136)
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
	Fn5532(m, W, l3)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5532(m, Y, l4)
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
	G = Fn5558(m, l0, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5531(m, l0, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[138]))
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
	Fn5559(m, l0, s)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn5563(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5531(m, l0, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn5560(m, l0, l1, l2)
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
	q = Fn5447(m, ai)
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
	Fn5490(m, au, 0, av, 12, j+136)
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
	Fn5532(m, ay, l3)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn5532(m, aA, l4)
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
	ak = Fn5558(m, l0, q)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5531(m, l0, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, _consts[138]))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn5563(m, l0, l4)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5531(m, l0, ap)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	as = Fn5560(m, l0, l1, l2)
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
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = *(*int32)(unsafe.Add(a, _consts[140]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[140]))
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
	c0 = *(*int32)(unsafe.Add(a, _consts[140]))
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
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b6 = Fn5462(m, b5, l1, d+28)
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
	aM = Fn17670(m, aL)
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
	ab = Fn5028(m, cd)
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
	Fn5490(m, cg, aU, ch, 11, aU)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	r = d
d:
	dn = *(*int32)(unsafe.Add(a, uint32(r)+28))
	do = *(*int32)(unsafe.Add(a, _consts[138]))
	m.StepsLeft = b - 1
	m.T0[do].(func(*base.Module, int32))(m, dn)
	a = m.M
	b = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dr = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn5490(m, b9, aI, ca, 11, aI)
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 8702540
	if n != 0 {
		goto K
	}
	b1 = 0
L:
	m.StepsLeft = b - 1
	i = Fn5435(m, aE, 8652653, b1, 0)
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
	Fn5670(m, bQ)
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
	aX = Fn5177(m, K, e+12, e+4)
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
	a0 = Fn5177(m, l3, e+8, e)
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
	aQ = Fn17670(m, l3)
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
	Fn5667(m, y, l1, 1605, 8958159, cY)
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
	cV = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn5158(m, bM)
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
	bG = Fn5171(m, cR)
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
	aY = Fn5028(m, K)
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
	bb = Fn5028(m, 8986334)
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
	bE = Fn5028(m, 8986334)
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
	bC = Fn5174(m, S, 8897244)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[138]))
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
	be = Fn5028(m, at)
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
	bf = 8893984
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
	br = Fn17670(m, k)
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
	cG = *(*int32)(unsafe.Add(a, _consts[139]))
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
	cE = Fn17670(m, k)
	a = m.M
	b = m.StepsLeft
a4:
	m.StepsLeft = b - 1
	bo = Fn5174(m, k, 8897244)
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
	bl = Fn5028(m, 8893977)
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
	Fn5158(m, bN)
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
	Fn5670(m, y)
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
	c5 = Fn5453(m, l, 8702540, X+12)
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
	aD = Fn5178(m, aC)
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
	c8 = Fn5458(m, l, bZ, 8652653, aD)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, _consts[138]))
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
	bY = Fn5178(m, aC)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[138]))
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
	Fn5405(m, i)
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
func Fn6966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, P, aI, aJ, aK, Q, aL, aM, aN, aO, R, aP, h, aQ, S, v int32
	var aR, aS, T, aT, aU, aV, U, aW, V, aX, f, e, aY, aZ, W, a0 int32
	var X, a1, d, t, a2, a3, a4, a5, a6, Y, Z, a7, a8, a9, aa, ba int32
	var bb, u, bc, bd, be, ab, bf, bg, C, bh, bi, bj, bk, ac, bl, bm int32
	var ad, bn, bo, bp, ae, bq, br, k, bs, bt, bu, af, bv, bw, bx, by int32
	var y, bz, bA, bB, bC, bD, bE, bF, ag, w, z, bG, bH, ah, bI, bJ int32
	var ai, bK, bL, bM, aj, bN, bO, bP, bQ, D, bR, bS, bT, bU, bV, bW int32
	var ak, bX, bY, bZ, b0, E, b1, b2, b3, al, b4, b5, am, b6, b7, b8 int32
	var an, b9, ca, cb, cc, ao, cd, ce, cf, cg, ch, ci, cj, F, ck, l int32
	var cl, cm, G, x, cn, g, co, ap, cp, cq, cr, cs, n, i, ct, j int32
	var cu, cv, aq, cw, ar, A, cx, cy, cz, cA, cB, cC, H, cD, I, cE int32
	var J, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, as, cQ, at, cR int32
	var au, K, cS, cT, cU, av, cV, cW, aw, ax, ay, cX, az, aA, aB, cY int32
	var o, p, q, r, cZ, c0, aC, c1, L, N, O, c2, c3, c4, c5, c int32
	var c6, aD, c7, aE, c8, aF, aG, c9, B, da, aH int32
	s = 0
	if l1 == s {
		goto n
	}
	aM = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch aM {
	case 0:
		goto o
	case 1:
		goto p
	default:
		h = l1
	}
d:
	aQ = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if aQ == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = 1
	V = 0
	aX = m.G0
	f = aX - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f))) = V
	m.StepsLeft = a - 1
	e = Fn6557(m, 12975600)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = 1
	d = 524304
	if l0 == 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if t == 0 {
		c = d
		goto b
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	Fn6518(m, a2)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(t)+4))
	m.StepsLeft = a - 1
	Fn6582(m, a4)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)))
	Y = *(*int32)(unsafe.Add(b, uint32(a6)+4))
	m.StepsLeft = a - 1
	Z = Fn6528(m, Y)
	b = m.M
	a = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(t))) = Z
	if Z == 0 {
		goto s
	}
	switch Y - 406 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 131, ao, ao)
	b = m.M
	a = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	c = d
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aD = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, aD, 8472990)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, c, aE, aE)
	b = m.M
	a = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aF = aD
	aG = e
v:
	m.StepsLeft = a - 1
	Fn6609(m, aG, 12975600)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	B = aF
h:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = B
	if B != 0 {
		aH = h
		goto w
	}
i:
	m.StepsLeft = a - 1
	Fn6609(m, h, 12975752)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aH = 0
w:
	m.StepsLeft = a
	return aH
n:
	m.StepsLeft = a - 1
	P = Fn6557(m, 12975752)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if P != 0 {
		h = P
		goto d
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8472929)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524301, Q, Q)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
p:
	R = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if R == 0 {
		h = l1
		goto d
	}
	m.StepsLeft = a - 1
	Fn6609(m, R, 12975600)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 0
	h = l1
	goto d
o:
	aN = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	Fn6518(m, aN)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = 0
	h = l1
	goto d
q:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if S == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	v = Fn6528(m, S)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if v != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn6518(m, v)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8472929)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	U = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 167, U, U)
	b = m.M
	a = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto i
z:
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(b, uint32(h))) = 0
	m.StepsLeft = a
	return h
x:
	if v == 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(b, uint32(v)+12))
	T = aS
B:
	if T != 0 {
		goto z
	}
	goto y
A:
	T = 0
	goto B
r:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, W, 8472990)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524301, X, X)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aF = V
	aG = W
	goto v
s:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524296, aa, aa)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = d
	goto b
f:
	m.StepsLeft = a - 1
	Fn6468(m, F)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if l == 0 {
		c = d
		goto b
	}
	cl = *(*int32)(unsafe.Add(b, uint32(l)))
	if cl == 0 {
		c = d
		goto b
	}
	cm = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if cm == 0 {
		c = d
		goto b
	}
	G = 524291
	m.StepsLeft = a - 1
	x = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	g = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	ap = 0
	m.StepsLeft = a - 1
	cp = Fn8029(m, l0, ap, x, g, ap)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	cr = Fn8030(m, l0)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	n = int32(uint32(cr+7) >> 3)
	m.StepsLeft = a - 1
	i = Fn11706(m, n, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if i == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	j = Fn11706(m, n, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if j == 0 {
		goto E
	}
	if n < 0 {
		goto F
	}
	m.StepsLeft = a - 1
	cv = Fn6479(m, x, i, n, 0, 1)
	b = m.M
	a = m.StepsLeft
	aq = cv
G:
	if aq < 0 {
		o = g
		p = i
		q = j
		r = G
		goto c
	}
	if n < 0 {
		goto H
	}
	m.StepsLeft = a - 1
	cw = Fn6479(m, g, j, n, 0, 1)
	b = m.M
	a = m.StepsLeft
	ar = cw
I:
	if ar < 0 {
		o = g
		p = i
		q = j
		r = G
		goto c
	}
	A = 524301
	cx = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	cy = Fn6546(m, cx, i, n)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		o = g
		p = i
		q = j
		r = A
		goto c
	}
	cA = *(*int32)(unsafe.Add(b, uint32(l)+4))
	m.StepsLeft = a - 1
	cB = Fn6546(m, cA, j, n)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		o = g
		p = i
		q = j
		r = A
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(l)+8))
	cD = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if cD != 0 {
		goto J
	}
	m.StepsLeft = a - 1
	Fn6388(m, H)
	b = m.M
	a = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l)+8)) = 0
K:
	m.StepsLeft = a - 1
	Fn11710(m, i, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, j, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, x)
	b = m.M
	a = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, g)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if as == 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	at = Fn6899(m, l0, as, cQ, f, 0)
	b = m.M
	a = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if at == 0 {
		c = d
		goto b
	}
	au = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if au != 0 {
		av = au
		goto k
	}
	m.StepsLeft = a - 1
	K = Fn6390(m, 4)
	b = m.M
	a = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = K
	if K != 0 {
		av = K
		goto k
	}
	cT = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn11710(m, cT, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
l:
	c = 524301
	goto b
m:
	F = 0
	goto f
M:
	cf = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(E))) = cf
	cg = *(*int32)(unsafe.Add(b, uint32(k)+8))
	ch = *(*int32)(unsafe.Add(b, uint32(f)+8))
	*(*int32)(unsafe.Add(b, uint32(cg)+4)) = ch
	ci = *(*int32)(unsafe.Add(b, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(b, uint32(f)+4))
	*(*int32)(unsafe.Add(b, uint32(ci)+8)) = cj
	goto m
u:
	m.StepsLeft = a - 1
	k = Fn6557(m, 12975948)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = k
	if k == 0 {
		goto N
	}
	m.StepsLeft = a - 1
	bx = Fn8030(m, l0)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k))) = bx
	y = 0
	bz = *(*int32)(unsafe.Add(b, uint32(l0)))
	bA = *(*int32)(unsafe.Add(b, uint32(bz)+4))
	if bA != 407 {
		w = y
		goto e
	}
	bB = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if bB == 0 {
		w = y
		goto e
	}
	bC = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if bC == 0 {
		w = y
		goto e
	}
	bD = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if bD == 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if bE == 0 {
		w = y
		goto e
	}
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if bF != 0 {
		goto P
	}
	ag = 683
Q:
	w = ag
e:
	z = w
R:
	if z == 0 {
		goto S
	}
	m.StepsLeft = a - 1
	ai = Fn6528(m, z)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = ai
	if ai == 0 {
		goto T
	}
	switch z - 682 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	m.StepsLeft = a - 1
	am = Fn6557(m, 12971180)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = am
	if am != 0 {
		F = 0
		goto f
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524301, an, an)
	b = m.M
	a = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = d
	goto b
t:
	m.StepsLeft = a - 1
	u = Fn6223(m, 1)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if u == 0 {
		goto W
	}
	C = 0
	m.StepsLeft = a - 1
	bh = Fn8029(m, l0, u, C, C, C)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto X
	}
	m.StepsLeft = a - 1
	ad = Fn6596(m, u, 0)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = ad
	if ad != 0 {
		F = u
		goto f
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524301, ae, ae)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, u)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = d
	goto b
W:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ab = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524291, ab, ab)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = d
	goto b
X:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ac = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524304, ac, ac)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, u)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = d
	goto b
N:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524301, af, af)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = d
	goto b
O:
	z = 682
	goto R
P:
	ag = 0
	goto Q
S:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ah = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524304, ah, ah)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c = d
	goto b
T:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524296, aj, aj)
	b = m.M
	a = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c = d
	goto b
V:
	m.StepsLeft = a - 1
	bZ = Fn8046(m, l0, f+12, f+8, f+4)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		goto Y
	}
Z:
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = d
	goto b
U:
	m.StepsLeft = a - 1
	bP = Fn8045(m, l0, f+12)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto aa
	}
ab:
	m.StepsLeft = a - 1
	Fn6468(m, 0)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	c = d
	goto b
aa:
	m.StepsLeft = a - 1
	D = Fn6390(m, 2)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = D
	if D != 0 {
		goto ac
	}
ad:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524301, ak, ak)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto ab
ac:
	bS = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	bT = Fn6594(m, D, bS)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto m
	}
	goto ad
Y:
	m.StepsLeft = a - 1
	E = Fn6557(m, 12975852)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = E
	if E != 0 {
		goto M
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8715527)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524301, al, al)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto Z
g:
	m.StepsLeft = a - 1
	Fn11710(m, N, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, O, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, x)
	b = m.M
	a = m.StepsLeft
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, L)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c = d
	goto b
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8635002)
	b = m.M
	a = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, r, aC, aC)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	L = o
	N = p
	O = q
	goto g
j:
	o = 0
	p = s
	q = s
	r = G
	goto c
C:
	o = g
	p = s
	q = s
	r = 524304
	goto c
D:
	L = g
	N = 0
	O = s
	goto g
E:
	L = g
	N = i
	O = 0
	goto g
F:
	aq = -1
	goto G
H:
	ar = -1
	goto I
J:
	if H == 0 {
		goto ae
	}
	J = H
af:
	cF = *(*int32)(unsafe.Add(b, uint32(J)+12))
	*(*int32)(unsafe.Add(b, uint32(J)+12)) = 0 | cF&-16 | 8
	cG = *(*int32)(unsafe.Add(b, uint32(l)+8))
	cH = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	cI = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	cJ = Fn6546(m, cG, cH, cI)
	b = m.M
	a = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		o = g
		p = i
		q = j
		r = A
		goto c
	}
	goto K
ae:
	m.StepsLeft = a - 1
	I = Fn6390(m, 3)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l)+8)) = I
	if I == 0 {
		o = g
		p = i
		q = j
		r = A
		goto c
	}
	J = I
	goto af
L:
	c = 113
	goto b
k:
	cV = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn6389(m, av, cV, at)
	b = m.M
	a = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if aw == 0 {
		c = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	ay = Fn6596(m, aw, ax)
	b = m.M
	a = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = ay
	if ay == 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if az == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	aB = Fn6596(m, az, aA)
	b = m.M
	a = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = aB
	if aB != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = aA
	goto l
ag:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = ax
	goto l
ah:
	B = e
	goto h
ai:
	B = e
	goto h
}
func Fn7266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, kW, f, kX, T, kY, kZ, k0, fd, k1, b1, b2, b3, k2, fe, k3 int32
	var b4, aT, ff, fg, fh, b5, fi, fj, b6, b7, fk, fl, b8, b9, fm, ca int32
	var cb, fn, cc, cd, fo, fp, fq, fr, fs, ft, fu, fv, k4, ce, fw, fx int32
	var cf, fy, cg, ch, fz, ci, cj, fA, ck, cl, fB, fC, U, k5, k6, fD int32
	var k7, ap, cm, cn, co, k8, fE, k9, cp, aU, fF, fG, fH, cq, fI, fJ int32
	var cr, cs, fK, fL, ct, cu, fM, cv, cw, fN, cx, cy, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, la, cz, fW, fX, cA, fY, cB, cC, fZ, cD, cE, f0 int32
	var cF, cG, f1, f2, cH, lb, lc, f3, ld, e, le, d, lf, h, lg, f4 int32
	var c, lh, f5, f6, li, lj, J, lk, ll, lm, ln, V, W, cI, f7, f8 int32
	var lo, k, aV, aW, lp, lq, X, Y, s, cJ, cK, f9, ga, aq, ar, gb int32
	var gc, cL, gd, ge, cM, gf, gg, gh, gi, gj, cN, lr, gk, gl, cO, gm int32
	var cP, gn, gp, gq, gr, gs, aX, gt, ls, aY, gu, gv, cQ, cR, aZ, gw int32
	var gx, lt, a0, gy, gz, lu, a1, gA, gB, gC, gD, as, gE, lv, a2, gF int32
	var cS, cT, a3, gG, gH, lw, a4, gI, gJ, lx, a5, gK, gL, gM, at, cU int32
	var ly, lz, lA, lB, Z, aa, cV, gN, gO, lC, l, a6, a7, lD, lE, ab int32
	var ac, t, cW, cX, gP, gQ, au, av, gR, gS, cY, gT, gU, cZ, gV, gW int32
	var gX, gY, gZ, c0, lF, g0, g1, c1, g2, c2, g3, g4, g5, g6, g7, a8 int32
	var g8, lG, a9, g9, ha, c3, c4, ba, hb, hc, lH, bb, hd, he, lI, bc int32
	var hf, hg, hh, hi, aw, hj, lJ, bd, hk, c5, c6, be, hl, hm, lK, bf int32
	var hn, ho, lL, bg, hp, hq, hr, ax, c7, lM, lN, lO, lP, hs, ht, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, hu, l6, ay, i, x int32
	var y, l7, hv, l8, l9, ma, K, mb, mc, md, hw, me, mf, hx, mg, c8 int32
	var c9, da, mh, hy, mi, db, bh, hz, hA, hB, dc, hC, hD, dd, de, hE int32
	var hF, df, dg, hG, dh, di, hH, dj, dk, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, mj, dl, hQ, hR, dm, hS, dn, do, hT, dp, dq, hU, dr, ds, hV int32
	var hW, A, dt, du, dv, mk, hX, ml, dw, bi, hY, hZ, h0, dx, h1, h2 int32
	var dy, dz, h3, h4, dA, dB, h5, dC, dD, h6, dE, dF, h7, h8, h9, ia int32
	var ib, ic, id, ie, mm, dG, ig, ih, dH, ii, dI, dJ, ij, dK, dL, ik int32
	var dM, dN, il, im, B, mn, mo, mp, bj, mq, C, mr, ad, ms, S, mt int32
	var bk, mu, mv, mw, g, in, io, ae, ip, af, mx, dO, iq, ir, my, n int32
	var bl, bm, mz, mA, ag, ah, u, dP, dQ, is, it, az, aA, iu, iv, dR int32
	var iw, ix, dS, iy, iz, iA, iB, iC, dT, mB, iD, iE, dU, iF, dV, iG int32
	var iH, iI, iJ, iK, bn, iL, mC, bo, iM, iN, dW, dX, bp, iO, iP, mD int32
	var bq, iQ, iR, mE, br, iS, iT, iU, iV, aB, iW, mF, bs, iX, dY, dZ int32
	var bt, iY, iZ, mG, bu, i0, i1, mH, bv, i2, i3, i4, aC, d0, mI, mJ int32
	var d1, mK, mL, mM, mN, mO, d2, d3, i5, d4, mP, mQ, mR, mS, mT, d5 int32
	var i6, i7, mU, o, bw, bx, mV, mW, ai, aj, v, d6, d7, i8, i9, aD int32
	var aE, ja, jb, d8, jc, jd, d9, je, jf, jg, jh, ji, ea, mX, jj, jk int32
	var eb, jl, ec, jm, jn, jo, jp, jq, by, jr, mY, bz, js, jt, ed, ee int32
	var bA, ju, jv, mZ, bB, jw, jx, m0, bC, jy, jz, jA, jB, aF, jC, m1 int32
	var bD, jD, ef, eg, bE, jE, jF, m2, bF, jG, jH, m3, bG, jI, jJ, jK int32
	var aG, eh, m4, m5, ei, m6, m7, m8, m9, na, ej, ek, jL, el, nb, nc int32
	var nd, ne, nf, ng, aH, em, en, aI, eo, ep, bH, eq, er, es, nh, ni int32
	var D, et, jM, nj, nk, nl, eu, aJ, ev, jN, nm, nn, no, ew, ex, ey int32
	var jO, jP, jQ, jR, aK, jS, ez, jT, np, nq, nr, eA, jU, jV, ak, aL int32
	var eB, jW, ns, nt, nu, eC, aM, eD, jX, nv, nw, nx, eE, eF, eG, jY int32
	var jZ, j0, j1, aN, j2, eH, j3, ny, nz, nA, eI, j4, j5, al, aO, eJ int32
	var nB, nC, nD, eK, bI, j6, nE, nF, nG, eL, eM, eN, nH, nI, j7, r int32
	var p, eO, eP, nJ, j8, j9, nK, ka, eQ, nL, bJ, eR, bK, eS, kb, eT int32
	var kc, nM, nN, eU, eV, kd, eW, nO, nP, eX, nQ, nR, ke, kf, eY, bL int32
	var bM, z, eZ, bN, nS, nT, nU, am, e0, kg, kh, nV, q, bO, bP, nW int32
	var nX, an, ao, w, e1, e2, ki, kj, aP, aQ, kk, kl, e3, km, kn, e4 int32
	var ko, kp, kq, kr, ks, e5, nY, kt, ku, e6, kv, e7, kw, kx, ky, kz int32
	var kA, bQ, kB, nZ, bR, kC, kD, e8, e9, bS, kE, kF, n0, bT, kG, kH int32
	var n1, bU, kI, kJ, kK, kL, aR, kM, n2, bV, kN, fa, fb, bW, kO, kP int32
	var n3, bX, kQ, kR, n4, bY, kS, kT, kU, aS, fc, E, F, G, H, I int32
	var n5, n6, kV, n7, L, N, O, P, Q, R, n8, n9, oa, ob, bZ, b0 int32
	j = 0
	kW = m.G0
	f = kW - 16
	m.G0 = f
	kX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kX == j {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if T == 0 {
		goto p
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if kY != 0 {
		goto S
	}
p:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8399933)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	fd = 0
	m.StepsLeft = b - 1
	Fn11704(m, 10, 101, fd, fd)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	bZ = -1
	b0 = f
j:
	m.G0 = b0 + 16
	m.StepsLeft = b
	return bZ
S:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b3 = b2 - 1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if k2&4 != 0 {
		goto T
	}
	if b2 == 0 {
		goto U
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(T)))
	ce = *(*int32)(unsafe.Add(a, uint32(k4+b3<<2)))
	fw = 0
	fx = 16
	cf = int32(uint32(ce) >> (uint(fx) % 32))
	if cf != 0 {
		goto V
	}
	fy = fw
W:
	if cf != 0 {
		goto X
	}
	cg = ce
Y:
	ch = int32(uint32(cg) >> 8)
	if ch != 0 {
		goto Z
	}
	fz = 0
aa:
	if ch != 0 {
		goto ab
	}
	ci = cg
ac:
	cj = int32(uint32(ci) >> 4)
	if cj != 0 {
		goto ad
	}
	fA = 0
ae:
	if cj != 0 {
		goto af
	}
	ck = ci
ag:
	cl = int32(uint32(ck) >> 2)
	if cl != 0 {
		goto ah
	}
	fB = 0
ai:
	if cl != 0 {
		goto aj
	}
	fC = ck
ak:
	U = b3<<5 | base.B2i32(ce != fw) | fy | fz | fA | fB + base.B2i32(1 < uint32(fC))
q:
	if base.B2i32(U == 160)|base.B2i32(U == 224)|base.B2i32(U == 256) == 0 {
		goto al
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	co = cn - 1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if k8&4 != 0 {
		goto am
	}
	if cn == 0 {
		goto an
	}
	la = *(*int32)(unsafe.Add(a, uint32(ap)))
	cz = *(*int32)(unsafe.Add(a, uint32(la+co<<2)))
	fW = 0
	fX = 16
	cA = int32(uint32(cz) >> (uint(fX) % 32))
	if cA != 0 {
		goto ao
	}
	fY = fW
ap:
	if cA != 0 {
		goto aq
	}
	cB = cz
ar:
	cC = int32(uint32(cB) >> 8)
	if cC != 0 {
		goto as
	}
	fZ = 0
at:
	if cC != 0 {
		goto au
	}
	cD = cB
av:
	cE = int32(uint32(cD) >> 4)
	if cE != 0 {
		goto aw
	}
	f0 = 0
ax:
	if cE != 0 {
		goto ay
	}
	cF = cD
az:
	cG = int32(uint32(cF) >> 2)
	if cG != 0 {
		goto aA
	}
	f1 = 0
aB:
	if cG != 0 {
		goto aC
	}
	f2 = cF
aD:
	cH = co<<5 | base.B2i32(cz != fW) | fY | fZ | f0 | f1 + base.B2i32(1 < uint32(f2))
r:
	if 10001 <= cH {
		goto aE
	}
	m.StepsLeft = b - 1
	e = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn6223(m, 1)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	f4 = 0
	m.StepsLeft = b - 1
	c = Fn6397(m, f4)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(d == 0)|(base.B2i32(h == f4)|base.B2i32(c == 0)) != 0 {
		E = c
		F = f
		G = e
		H = d
		I = h
		goto c
	}
	f5 = f + 12
	f6 = f + 8
	if f5 != 0 {
		goto aF
	}
aG:
	if f6 != 0 {
		goto aH
	}
aI:
	J = 0
	lk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	if ll == J {
		L = J
		N = c
		O = f
		P = e
		Q = d
		R = h
		goto d
	}
	lm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+12))
	if ln != 0 {
		L = J
		N = c
		O = f
		P = e
		Q = d
		R = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cI = 0
	if W != 0 {
		goto aJ
	}
	f7 = cI
aK:
	if f7 == 0 {
		goto aL
	}
	lo = m.G0
	k = lo - 16
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if lp&4 == 0 {
		goto aM
	}
aN:
	X = *(*int32)(unsafe.Add(a, uint32(V)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X < Y {
		goto aO
	}
	s = Y
aP:
	if s <= 0 {
		aX = cI
		goto aQ
	}
	cJ = aW
	cK = aV
	f9 = s
	ga = cI
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ar = *(*int32)(unsafe.Add(a, uint32(cK)))
	gb = aq ^ ar
	gc = 31
	cL = (aq - ar ^ ar | gb ^ aq) >> (uint(gc) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cL
	gd = -1
	ge = cL ^ gd
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ge
	cM = (ar ^ (aq ^ (ar - aq) | gb)) >> (uint(gc) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cM
	gf = cM ^ gd
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gf
	gg = 1
	gh = gf&(cL|ga&ge) | cM&gg
	gi = 4
	gj = f9 - gg
	if gj != 0 {
		cJ = cJ + gi
		cK = cK + gi
		f9 = gj
		ga = gh
		goto aR
	}
	aX = gh
aQ:
	if X <= Y {
		as = aX
		goto s
	}
	gt = X - s
	if gt&1 != 0 {
		goto aS
	}
	cQ = aX
	cR = s
aT:
	if gt == 1 {
		as = cQ
		goto s
	}
	aZ = aW + cR<<2
	gw = X - cR
	gx = cQ
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if lt != 0 {
		goto aV
	}
	a0 = -1
aW:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a0
	gy = -1
	gz = a0 ^ gy
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gz
	lu = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if lu != 0 {
		goto aX
	}
	a1 = gy
aY:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a1
	gA = a1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gA
	gB = 1
	gC = gA&gB | a1&(gz&gB|gx&a0)
	gD = gw - 2
	if gD != 0 {
		aZ = aZ + 8
		gw = gD
		gx = gC
		goto aU
	}
	as = gC
s:
	if Y <= X {
		at = as
		goto e
	}
	gE = Y - s
	if gE&1 != 0 {
		goto aZ
	}
	cS = s
	cT = as
a0:
	if gE == 1 {
		at = cT
		goto e
	}
	a3 = aV + cS<<2
	gG = Y - cS
	gH = cT
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if lw != 0 {
		goto a2
	}
	a4 = -1
a3:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a4
	gI = -1
	gJ = a4 ^ gI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gJ
	lx = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if lx != 0 {
		goto a4
	}
	a5 = gI
a5:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a5
	gK = a5 ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gK
	gL = gK | a5&(gJ|gH&a4)
	gM = gG - 2
	if gM != 0 {
		a3 = a3 + 8
		gG = gM
		gH = gL
		goto a1
	}
	at = gL
e:
	cU = at
t:
	if 0 <= cU {
		L = J
		N = c
		O = f
		P = e
		Q = d
		R = h
		goto d
	}
	ly = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	if lz == 0 {
		L = J
		N = c
		O = f
		P = e
		Q = d
		R = h
		goto d
	}
	lA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+12))
	if lB != 0 {
		L = J
		N = c
		O = f
		P = e
		Q = d
		R = h
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cV = 0
	if aa != 0 {
		goto a6
	}
	gN = cV
a7:
	if gN == 0 {
		goto a8
	}
	lC = m.G0
	l = lC - 16
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if lD&4 == 0 {
		goto a9
	}
ba:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab < ac {
		goto bb
	}
	t = ac
bc:
	if t <= 0 {
		a8 = cV
		goto bd
	}
	cW = a7
	cX = a6
	gP = t
	gQ = cV
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(cW)))
	av = *(*int32)(unsafe.Add(a, uint32(cX)))
	gR = au ^ av
	gS = 31
	cY = (au - av ^ av | gR ^ au) >> (uint(gS) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cY
	gT = -1
	gU = cY ^ gT
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = gU
	cZ = (av ^ (au ^ (av - au) | gR)) >> (uint(gS) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cZ
	gV = cZ ^ gT
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = gV
	gW = 1
	gX = gV&(cY|gQ&gU) | cZ&gW
	gY = 4
	gZ = gP - gW
	if gZ != 0 {
		cW = cW + gY
		cX = cX + gY
		gP = gZ
		gQ = gX
		goto be
	}
	a8 = gX
bd:
	if ab <= ac {
		aw = a8
		goto u
	}
	g8 = ab - t
	if g8&1 != 0 {
		goto bf
	}
	c3 = a8
	c4 = t
bg:
	if g8 == 1 {
		aw = c3
		goto u
	}
	ba = a7 + c4<<2
	hb = ab - c4
	hc = c3
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if lH != 0 {
		goto bi
	}
	bb = -1
bj:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bb
	hd = -1
	he = bb ^ hd
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = he
	lI = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if lI != 0 {
		goto bk
	}
	bc = hd
bl:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bc
	hf = bc ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hf
	hg = 1
	hh = hf&hg | bc&(he&hg|hc&bb)
	hi = hb - 2
	if hi != 0 {
		ba = ba + 8
		hb = hi
		hc = hh
		goto bh
	}
	aw = hh
u:
	if ac <= ab {
		ax = aw
		goto f
	}
	hj = ac - t
	if hj&1 != 0 {
		goto bm
	}
	c5 = t
	c6 = aw
bn:
	if hj == 1 {
		ax = c6
		goto f
	}
	be = a6 + c5<<2
	hl = ac - c5
	hm = c6
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = *(*int32)(unsafe.Add(a, uint32(be)))
	if lK != 0 {
		goto bp
	}
	bf = -1
bq:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bf
	hn = -1
	ho = bf ^ hn
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ho
	lL = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if lL != 0 {
		goto br
	}
	bg = hn
bs:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bg
	hp = bg ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hp
	hq = hp | bg&(ho|hm&bf)
	hr = hl - 2
	if hr != 0 {
		be = be + 8
		hl = hr
		hm = hq
		goto bo
	}
	ax = hq
f:
	c7 = ax
v:
	if 0 <= c7 {
		L = J
		N = c
		O = f
		P = e
		Q = d
		R = h
		goto d
	}
	lM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	lO = Fn6451(m, d, lM, lN, c)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		E = c
		F = f
		G = e
		H = d
		I = h
		goto c
	}
	hs = int32(uint32(U) >> 3)
	if l1 < hs {
		goto bt
	}
	ht = hs
bu:
	m.StepsLeft = b - 1
	lQ = Fn6476(m, l0, ht, e)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if lQ == 0 {
		E = c
		F = f
		G = e
		H = d
		I = h
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	lT = Fn6441(m, e, e, d, lS, c)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == 0 {
		E = c
		F = f
		G = e
		H = d
		I = h
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	lX = Fn6441(m, d, lV, d, lW, c)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		E = c
		F = f
		G = e
		H = d
		I = h
		goto c
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+72)))
	if lZ&1 != 0 {
		goto bv
	}
	ay = J
bw:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	l7 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	hv = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	if hv != 0 {
		goto bx
	}
	ma = m.G0
	K = ma - 256
	m.G0 = K
	mb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if mb <= 0 {
		goto by
	}
	mc = *(*int32)(unsafe.Add(a, uint32(i)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	hw = md & 1
bz:
	if hw == 0 {
		goto bA
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	da = c9 - 1
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if mh&4 != 0 {
		goto bB
	}
	if c9 == 0 {
		goto bC
	}
	mj = *(*int32)(unsafe.Add(a, uint32(e)))
	dl = *(*int32)(unsafe.Add(a, uint32(mj+da<<2)))
	hQ = 0
	hR = 16
	dm = int32(uint32(dl) >> (uint(hR) % 32))
	if dm != 0 {
		goto bD
	}
	hS = hQ
bE:
	if dm != 0 {
		goto bF
	}
	dn = dl
bG:
	do = int32(uint32(dn) >> 8)
	if do != 0 {
		goto bH
	}
	hT = 0
bI:
	if do != 0 {
		goto bJ
	}
	dp = dn
bK:
	dq = int32(uint32(dp) >> 4)
	if dq != 0 {
		goto bL
	}
	hU = 0
bM:
	if dq != 0 {
		goto bN
	}
	dr = dp
bO:
	ds = int32(uint32(dr) >> 2)
	if ds != 0 {
		goto bP
	}
	hV = 0
bQ:
	if ds != 0 {
		goto bR
	}
	hW = dr
bS:
	A = da<<5 | base.B2i32(dl != hQ) | hS | hT | hU | hV + base.B2i32(1 < uint32(hW))
w:
	dt = 0
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = du - 1
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if mk&4 != 0 {
		goto bT
	}
	if du == 0 {
		goto bU
	}
	mm = *(*int32)(unsafe.Add(a, uint32(d)))
	dG = *(*int32)(unsafe.Add(a, uint32(mm+dv<<2)))
	ig = 0
	ih = 16
	dH = int32(uint32(dG) >> (uint(ih) % 32))
	if dH != 0 {
		goto bV
	}
	ii = ig
bW:
	if dH != 0 {
		goto bX
	}
	dI = dG
bY:
	dJ = int32(uint32(dI) >> 8)
	if dJ != 0 {
		goto bZ
	}
	ij = 0
b0:
	if dJ != 0 {
		goto b1
	}
	dK = dI
b2:
	dL = int32(uint32(dK) >> 4)
	if dL != 0 {
		goto b3
	}
	ik = 0
b4:
	if dL != 0 {
		goto b5
	}
	dM = dK
b6:
	dN = int32(uint32(dM) >> 2)
	if dN != 0 {
		goto b7
	}
	il = 0
b8:
	if dN != 0 {
		goto b9
	}
	im = dM
ca:
	B = dv<<5 | base.B2i32(dG != ig) | ii | ij | ik | il + base.B2i32(1 < uint32(im))
x:
	if A|B == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn6402(m, c)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ad = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+128)) = ad
	m.StepsLeft = b - 1
	S = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = S
	if S == 0 {
		r = j
		p = j
		goto b
	}
	if ay == 0 {
		goto cc
	}
	g = ay
cd:
	in = 6
	if 671 < A {
		ae = in
		goto k
	}
	if 239 < A {
		ae = 5
		goto k
	}
	if 79 < A {
		ae = 4
		goto k
	}
	if 23 < A {
		goto ce
	}
	io = 1
cf:
	ae = io
k:
	if 671 < B {
		af = in
		goto l
	}
	if 239 < B {
		goto cg
	}
	if 79 < B {
		goto ch
	}
	if 23 < B {
		goto ci
	}
	ip = 1
cj:
	af = ip
l:
	mx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if mx == 0 {
		goto ck
	}
cl:
	m.StepsLeft = b - 1
	mI = Fn6430(m, 0, ad, y, i, c)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	if mI == 0 {
		r = g
		p = j
		goto b
	}
	d1 = ad
cm:
	mK = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if mK == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	mL = Fn6501(m, ad, d1, g, c)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if mL == 0 {
		r = g
		p = j
		goto b
	}
	if 2 <= uint32(ae) {
		goto cn
	}
co:
	mT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if mT == 0 {
		goto cp
	}
cq:
	m.StepsLeft = b - 1
	m4 = Fn6430(m, 0, S, x, i, c)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	if m4 == 0 {
		goto m
	}
	ei = S
cr:
	m6 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if m6 == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	m7 = Fn6501(m, S, ei, g, c)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if m7 == 0 {
		r = g
		p = j
		goto b
	}
	if 2 <= uint32(af) {
		goto cs
	}
ct:
	m.StepsLeft = b - 1
	nf = Fn6501(m, C, 12935240, g, c)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	if nf == 0 {
		r = g
		p = j
		goto b
	}
	if B < A {
		goto cu
	}
	aH = B
cv:
	if 0 < aH {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	nH = Fn6456(m, h, C, g, c)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	r = g
	p = base.B2i32(nH != 0)
b:
	if ay != 0 {
		j8 = p
		goto cy
	}
	eO = r
	eP = p
z:
	m.StepsLeft = b - 1
	Fn6460(m, eO)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	j8 = eP
cy:
	if c != 0 {
		goto cz
	}
A:
	eY = j8
B:
	m.G0 = K + 256
	if eY == 0 {
		E = c
		F = f
		G = e
		H = d
		I = h
		goto c
	}
	bL = c
	bM = f
	z = e
	eZ = d
	bN = h
cA:
	nS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	m.StepsLeft = b - 1
	nT = Fn6430(m, 0, z, bN, nS, bL)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	if nT == 0 {
		E = bL
		F = bM
		G = z
		H = eZ
		I = bN
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	e0 = 0
	if am != 0 {
		goto cB
	}
	kg = e0
cC:
	if kg == 0 {
		goto cD
	}
	nV = m.G0
	q = nV - 16
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if nW&4 == 0 {
		goto cE
	}
cF:
	an = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an < ao {
		goto cG
	}
	w = ao
cH:
	if w <= 0 {
		bQ = e0
		goto cI
	}
	e1 = bP
	e2 = bO
	ki = w
	kj = e0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e2)))
	kk = aP ^ aQ
	kl = 31
	e3 = (aP - aQ ^ aQ | kk ^ aP) >> (uint(kl) % 32)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e3
	km = -1
	kn = e3 ^ km
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = kn
	e4 = (aQ ^ (aP ^ (aQ - aP) | kk)) >> (uint(kl) % 32)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e4
	ko = e4 ^ km
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ko
	kp = 1
	kq = ko&(e3|kj&kn) | e4&kp
	kr = 4
	ks = ki - kp
	if ks != 0 {
		e1 = e1 + kr
		e2 = e2 + kr
		ki = ks
		kj = kq
		goto cJ
	}
	bQ = kq
cI:
	if an <= ao {
		aR = bQ
		goto C
	}
	kB = an - w
	if kB&1 != 0 {
		goto cK
	}
	e8 = bQ
	e9 = w
cL:
	if kB == 1 {
		aR = e8
		goto C
	}
	bS = bP + e9<<2
	kE = an - e9
	kF = e8
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if n0 != 0 {
		goto cN
	}
	bT = -1
cO:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bT
	kG = -1
	kH = bT ^ kG
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = kH
	n1 = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	if n1 != 0 {
		goto cP
	}
	bU = kG
cQ:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bU
	kI = bU ^ -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = kI
	kJ = 1
	kK = kI&kJ | bU&(kH&kJ|kF&bT)
	kL = kE - 2
	if kL != 0 {
		bS = bS + 8
		kE = kL
		kF = kK
		goto cM
	}
	aR = kK
C:
	if ao <= an {
		aS = aR
		goto g
	}
	kM = ao - w
	if kM&1 != 0 {
		goto cR
	}
	fa = w
	fb = aR
cS:
	if kM == 1 {
		aS = fb
		goto g
	}
	bW = bO + fa<<2
	kO = ao - fa
	kP = fb
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if n3 != 0 {
		goto cU
	}
	bX = -1
cV:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bX
	kQ = -1
	kR = bX ^ kQ
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = kR
	n4 = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if n4 != 0 {
		goto cW
	}
	bY = kQ
cX:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bY
	kS = bY ^ -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = kS
	kT = kS | bY&(kR|kP&bX)
	kU = kO - 2
	if kU != 0 {
		bW = bW + 8
		kO = kU
		kP = kT
		goto cT
	}
	aS = kT
g:
	fc = aS
D:
	L = base.B2i32(fc == 0)
	N = bL
	O = bM
	P = z
	Q = eZ
	R = bN
d:
	m.StepsLeft = b - 1
	Fn6401(m, N)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6468(m, P)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6468(m, Q)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6468(m, R)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob == 0 {
		bZ = L
		b0 = O
		goto j
	}
a:
	m.StepsLeft = b
	return 0
T:
	fe = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 0 < fe {
		goto cY
	}
	fu = b1
cZ:
	if b2 != 0 {
		goto c0
	}
	fv = 0
c1:
	U = fv
	goto q
cY:
	k3 = *(*int32)(unsafe.Add(a, uint32(T)))
	b4 = k3
	aT = b3
	ff = b1
	fg = fe
	fh = b1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT != 0 {
		goto c3
	}
	b5 = -1
c4:
	fi = 0
	fj = 16
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b7 = int32(uint32(b6) >> (uint(fj) % 32))
	if b7 != 0 {
		goto c5
	}
	fk = fi
c6:
	fl = 0
	if b7 != 0 {
		goto c7
	}
	b8 = b6
c8:
	b9 = int32(uint32(b8) >> 8)
	if b9 != 0 {
		goto c9
	}
	fm = fl
da:
	if b9 != 0 {
		goto db
	}
	ca = b8
dc:
	cb = int32(uint32(ca) >> 4)
	if cb != 0 {
		goto dd
	}
	fn = 0
de:
	if cb != 0 {
		goto df
	}
	cc = ca
dg:
	cd = int32(uint32(cc) >> 2)
	if cd != 0 {
		goto dh
	}
	fo = 0
di:
	if cd != 0 {
		goto dj
	}
	fp = cc
dk:
	if aT != 0 {
		goto dl
	}
	fq = fk | base.B2i32(b6 != fl) | fm | fn | fo + base.B2i32(1 < uint32(fp))
dm:
	fr = (b5^-1)&32 + ff + fq
	fs = 1
	ft = fg - fs
	if ft != 0 {
		b4 = b4 + 4
		aT = aT - fs
		ff = fr
		fg = ft
		fh = b5
		goto c2
	}
	fu = fr
	goto cZ
c3:
	b5 = fh
	goto c4
c5:
	fk = fj
	goto c6
c7:
	b8 = b7
	goto c8
c9:
	fm = 8
	goto da
db:
	ca = b9
	goto dc
dd:
	fn = 4
	goto de
df:
	cc = cb
	goto dg
dh:
	fo = 2
	goto di
dj:
	fp = cd
	goto dk
dl:
	fq = fi
	goto dm
c0:
	fv = fu
	goto c1
U:
	U = 0
	goto q
V:
	fy = fx
	goto W
X:
	cg = cf
	goto Y
Z:
	fz = 8
	goto aa
ab:
	ci = ch
	goto ac
ad:
	fA = 4
	goto ae
af:
	ck = cj
	goto ag
ah:
	fB = 2
	goto ai
aj:
	fC = cl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8399933)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	fD = 0
	m.StepsLeft = b - 1
	Fn11704(m, 10, 102, fD, fD)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	bZ = -1
	b0 = f
	goto j
am:
	fE = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if 0 < fE {
		goto dn
	}
	fU = cm
do:
	if cn != 0 {
		goto dp
	}
	fV = 0
dq:
	cH = fV
	goto r
dn:
	k9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	cp = k9
	aU = co
	fF = cm
	fG = fE
	fH = cm
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU != 0 {
		goto ds
	}
	cq = -1
dt:
	fI = 0
	fJ = 16
	cr = *(*int32)(unsafe.Add(a, uint32(cp)))
	cs = int32(uint32(cr) >> (uint(fJ) % 32))
	if cs != 0 {
		goto du
	}
	fK = fI
dv:
	fL = 0
	if cs != 0 {
		goto dw
	}
	ct = cr
dx:
	cu = int32(uint32(ct) >> 8)
	if cu != 0 {
		goto dy
	}
	fM = fL
dz:
	if cu != 0 {
		goto dA
	}
	cv = ct
dB:
	cw = int32(uint32(cv) >> 4)
	if cw != 0 {
		goto dC
	}
	fN = 0
dD:
	if cw != 0 {
		goto dE
	}
	cx = cv
dF:
	cy = int32(uint32(cx) >> 2)
	if cy != 0 {
		goto dG
	}
	fO = 0
dH:
	if cy != 0 {
		goto dI
	}
	fP = cx
dJ:
	if aU != 0 {
		goto dK
	}
	fQ = fK | base.B2i32(cr != fL) | fM | fN | fO + base.B2i32(1 < uint32(fP))
dL:
	fR = (cq^-1)&32 + fF + fQ
	fS = 1
	fT = fG - fS
	if fT != 0 {
		cp = cp + 4
		aU = aU - fS
		fF = fR
		fG = fT
		fH = cq
		goto dr
	}
	fU = fR
	goto do
ds:
	cq = fH
	goto dt
du:
	fK = fJ
	goto dv
dw:
	ct = cs
	goto dx
dy:
	fM = 8
	goto dz
dA:
	cv = cu
	goto dB
dC:
	fN = 4
	goto dD
dE:
	cx = cw
	goto dF
dG:
	fO = 2
	goto dH
dI:
	fP = cy
	goto dJ
dK:
	fQ = fI
	goto dL
dp:
	fV = fU
	goto dq
an:
	cH = 0
	goto r
ao:
	fY = fX
	goto ap
aq:
	cB = cA
	goto ar
as:
	fZ = 8
	goto at
au:
	cD = cC
	goto av
aw:
	f0 = 4
	goto ax
ay:
	cF = cE
	goto az
aA:
	f1 = 2
	goto aB
aC:
	f2 = cG
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8399933)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	f3 = 0
	m.StepsLeft = b - 1
	Fn11704(m, 10, 103, f3, f3)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	bZ = -1
	b0 = f
	goto j
c:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8399933)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	kV = 0
	m.StepsLeft = b - 1
	Fn11704(m, 10, 524291, kV, kV)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	L = -1
	N = E
	O = F
	P = G
	Q = H
	R = I
	goto d
aF:
	li = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = li
	goto aG
aH:
	lj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(f6))) = lj
	goto aI
aJ:
	f7 = V
	goto aK
aL:
	f8 = 0
	cU = base.B2i32(W == f8) - base.B2i32(V == f8)
	goto t
dM:
	cN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gk = cN - lr
	if gk != 0 {
		at = gk
		goto e
	}
	gl = cN<<2 - 4
	cO = gl + aV
	gm = cN + 1
	cP = aW + gl
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = gm - 1
	if gn <= 0 {
		goto dO
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cO)))
	gq = *(*int32)(unsafe.Add(a, uint32(cP)))
	gr = 4
	if gq == gp {
		cO = cO - gr
		gm = gn
		cP = cP - gr
		goto dN
	}
	if uint32(gp) < uint32(gq) {
		goto dP
	}
	gs = -1
dQ:
	at = gs
	goto e
aM:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if lq&4 == 0 {
		goto dM
	}
	goto aN
aO:
	s = X
	goto aP
dO:
	cU = 0
	goto t
dP:
	gs = 1
	goto dQ
aS:
	ls = *(*int32)(unsafe.Add(a, uint32(aW+s<<2)))
	if ls != 0 {
		goto dR
	}
	aY = -1
dS:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aY
	gu = aY ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gu
	gv = 1
	cQ = gu&gv | aY&aX
	cR = s + gv
	goto aT
dR:
	aY = 0
	goto dS
aV:
	a0 = 0
	goto aW
aX:
	a1 = 0
	goto aY
aZ:
	lv = *(*int32)(unsafe.Add(a, uint32(aV+s<<2)))
	if lv != 0 {
		goto dT
	}
	a2 = -1
dU:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a2
	gF = a2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gF
	cS = s + 1
	cT = gF | a2&as
	goto a0
dT:
	a2 = 0
	goto dU
a2:
	a4 = 0
	goto a3
a4:
	a5 = 0
	goto a5
a6:
	gN = Z
	goto a7
a8:
	gO = 0
	c7 = base.B2i32(aa == gO) - base.B2i32(Z == gO)
	goto v
dV:
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	g0 = c0 - lF
	if g0 != 0 {
		ax = g0
		goto f
	}
	g1 = c0<<2 - 4
	c1 = g1 + a6
	g2 = c0 + 1
	c2 = a7 + g1
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g3 = g2 - 1
	if g3 <= 0 {
		goto dX
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	g6 = 4
	if g5 == g4 {
		c1 = c1 - g6
		g2 = g3
		c2 = c2 - g6
		goto dW
	}
	if uint32(g4) < uint32(g5) {
		goto dY
	}
	g7 = -1
dZ:
	ax = g7
	goto f
a9:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if lE&4 == 0 {
		goto dV
	}
	goto ba
bb:
	t = ab
	goto bc
dX:
	c7 = 0
	goto v
dY:
	g7 = 1
	goto dZ
bf:
	lG = *(*int32)(unsafe.Add(a, uint32(a7+t<<2)))
	if lG != 0 {
		goto d0
	}
	a9 = -1
d1:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9
	g9 = a9 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g9
	ha = 1
	c3 = g9&ha | a9&a8
	c4 = t + ha
	goto bg
d0:
	a9 = 0
	goto d1
bi:
	bb = 0
	goto bj
bk:
	bc = 0
	goto bl
bm:
	lJ = *(*int32)(unsafe.Add(a, uint32(a6+t<<2)))
	if lJ != 0 {
		goto d2
	}
	bd = -1
d3:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bd
	hk = bd ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = hk
	c5 = t + 1
	c6 = hk | bd&aw
	goto bn
d2:
	bd = 0
	goto d3
bp:
	bf = 0
	goto bq
br:
	bg = 0
	goto bs
bt:
	ht = l1
	goto bu
bv:
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	l5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = b - 1
	hu = Fn6463(m, l3+76, l4, l5, c)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if hu == 0 {
		E = c
		F = f
		G = e
		H = d
		I = h
		goto c
	}
	ay = hu
	goto bw
bx:
	m.StepsLeft = b - 1
	l8 = m.T0[hv].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l3, h, y, e, x, d, i, c, ay)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if l8 != 0 {
		bL = c
		bM = f
		z = e
		eZ = d
		bN = h
		goto cA
	}
	E = c
	F = f
	G = e
	H = d
	I = h
	goto c
by:
	hw = 0
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8432323)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	hx = 0
	m.StepsLeft = b - 1
	Fn11704(m, 3, 102, hx, hx)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	eY = j
	goto B
bB:
	hy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < hy {
		goto d4
	}
	hO = c8
d5:
	if c9 != 0 {
		goto d6
	}
	hP = 0
d7:
	A = hP
	goto w
d4:
	mi = *(*int32)(unsafe.Add(a, uint32(e)))
	db = mi
	bh = da
	hz = c8
	hA = hy
	hB = c8
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh != 0 {
		goto d9
	}
	dc = -1
ea:
	hC = 0
	hD = 16
	dd = *(*int32)(unsafe.Add(a, uint32(db)))
	de = int32(uint32(dd) >> (uint(hD) % 32))
	if de != 0 {
		goto eb
	}
	hE = hC
ec:
	hF = 0
	if de != 0 {
		goto ed
	}
	df = dd
ee:
	dg = int32(uint32(df) >> 8)
	if dg != 0 {
		goto ef
	}
	hG = hF
eg:
	if dg != 0 {
		goto eh
	}
	dh = df
ei:
	di = int32(uint32(dh) >> 4)
	if di != 0 {
		goto ej
	}
	hH = 0
ek:
	if di != 0 {
		goto el
	}
	dj = dh
em:
	dk = int32(uint32(dj) >> 2)
	if dk != 0 {
		goto en
	}
	hI = 0
eo:
	if dk != 0 {
		goto ep
	}
	hJ = dj
eq:
	if bh != 0 {
		goto er
	}
	hK = hE | base.B2i32(dd != hF) | hG | hH | hI + base.B2i32(1 < uint32(hJ))
es:
	hL = (dc^-1)&32 + hz + hK
	hM = 1
	hN = hA - hM
	if hN != 0 {
		db = db + 4
		bh = bh - hM
		hz = hL
		hA = hN
		hB = dc
		goto d8
	}
	hO = hL
	goto d5
d9:
	dc = hB
	goto ea
eb:
	hE = hD
	goto ec
ed:
	df = de
	goto ee
ef:
	hG = 8
	goto eg
eh:
	dh = dg
	goto ei
ej:
	hH = 4
	goto ek
el:
	dj = di
	goto em
en:
	hI = 2
	goto eo
ep:
	hJ = dk
	goto eq
er:
	hK = hC
	goto es
d6:
	hP = hO
	goto d7
bC:
	A = 0
	goto w
bD:
	hS = hR
	goto bE
bF:
	dn = dm
	goto bG
bH:
	hT = 8
	goto bI
bJ:
	dp = do
	goto bK
bL:
	hU = 4
	goto bM
bN:
	dr = dq
	goto bO
bP:
	hV = 2
	goto bQ
bR:
	hW = ds
	goto bS
bT:
	hX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < hX {
		goto et
	}
	id = dt
eu:
	if du != 0 {
		goto ev
	}
	ie = 0
ew:
	B = ie
	goto x
et:
	ml = *(*int32)(unsafe.Add(a, uint32(d)))
	dw = ml
	bi = dv
	hY = dt
	hZ = hX
	h0 = dt
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != 0 {
		goto ey
	}
	dx = -1
ez:
	h1 = 0
	h2 = 16
	dy = *(*int32)(unsafe.Add(a, uint32(dw)))
	dz = int32(uint32(dy) >> (uint(h2) % 32))
	if dz != 0 {
		goto eA
	}
	h3 = h1
eB:
	h4 = 0
	if dz != 0 {
		goto eC
	}
	dA = dy
eD:
	dB = int32(uint32(dA) >> 8)
	if dB != 0 {
		goto eE
	}
	h5 = h4
eF:
	if dB != 0 {
		goto eG
	}
	dC = dA
eH:
	dD = int32(uint32(dC) >> 4)
	if dD != 0 {
		goto eI
	}
	h6 = 0
eJ:
	if dD != 0 {
		goto eK
	}
	dE = dC
eL:
	dF = int32(uint32(dE) >> 2)
	if dF != 0 {
		goto eM
	}
	h7 = 0
eN:
	if dF != 0 {
		goto eO
	}
	h8 = dE
eP:
	if bi != 0 {
		goto eQ
	}
	h9 = h3 | base.B2i32(dy != h4) | h5 | h6 | h7 + base.B2i32(1 < uint32(h8))
eR:
	ia = (dx^-1)&32 + hY + h9
	ib = 1
	ic = hZ - ib
	if ic != 0 {
		dw = dw + 4
		bi = bi - ib
		hY = ia
		hZ = ic
		h0 = dx
		goto ex
	}
	id = ia
	goto eu
ey:
	dx = h0
	goto ez
eA:
	h3 = h2
	goto eB
eC:
	dA = dz
	goto eD
eE:
	h5 = 8
	goto eF
eG:
	dC = dB
	goto eH
eI:
	h6 = 4
	goto eJ
eK:
	dE = dD
	goto eL
eM:
	h7 = 2
	goto eN
eO:
	h8 = dF
	goto eP
eQ:
	h9 = h1
	goto eR
ev:
	ie = id
	goto ew
bU:
	B = 0
	goto x
bV:
	ii = ih
	goto bW
bX:
	dI = dH
	goto bY
bZ:
	ij = 8
	goto b0
b1:
	dK = dJ
	goto b2
b3:
	ik = 4
	goto b4
b5:
	dM = dL
	goto b6
b7:
	il = 2
	goto b8
b9:
	im = dN
	goto ca
cb:
	m.StepsLeft = b - 1
	mn = Fn6475(m, h, 1)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	eY = mn
	goto B
cc:
	m.StepsLeft = b - 1
	bk = Fn6459(m)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if bk == 0 {
		goto eS
	}
	m.StepsLeft = b - 1
	mv = Fn6461(m, bk, i, c)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if mv == 0 {
		eO = bk
		eP = j
		goto z
	}
	g = bk
	goto cd
eS:
	eO = 0
	eP = j
	goto z
ce:
	io = 3
	goto cf
cg:
	af = 5
	goto l
ch:
	af = 4
	goto l
ci:
	ip = 3
	goto cj
ck:
	dO = 0
	if i != 0 {
		goto eT
	}
	iq = dO
eU:
	if iq == 0 {
		goto eV
	}
	my = m.G0
	n = my - 16
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if mz&4 == 0 {
		goto eW
	}
eX:
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ag < ah {
		goto eY
	}
	u = ah
eZ:
	if u <= 0 {
		bn = dO
		goto e0
	}
	dP = bm
	dQ = bl
	is = u
	it = dO
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(dP)))
	aA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	iu = az ^ aA
	iv = 31
	dR = (az - aA ^ aA | iu ^ az) >> (uint(iv) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dR
	iw = -1
	ix = dR ^ iw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ix
	dS = (aA ^ (az ^ (aA - az) | iu)) >> (uint(iv) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dS
	iy = dS ^ iw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iy
	iz = 1
	iA = iy&(dR|it&ix) | dS&iz
	iB = 4
	iC = is - iz
	if iC != 0 {
		dP = dP + iB
		dQ = dQ + iB
		is = iC
		it = iA
		goto e1
	}
	bn = iA
e0:
	if ag <= ah {
		aB = bn
		goto E
	}
	iL = ag - u
	if iL&1 != 0 {
		goto e2
	}
	dW = bn
	dX = u
e3:
	if iL == 1 {
		aB = dW
		goto E
	}
	bp = bm + dX<<2
	iO = ag - dX
	iP = dW
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if mD != 0 {
		goto e5
	}
	bq = -1
e6:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bq
	iQ = -1
	iR = bq ^ iQ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iR
	mE = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if mE != 0 {
		goto e7
	}
	br = iQ
e8:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = br
	iS = br ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iS
	iT = 1
	iU = iS&iT | br&(iR&iT|iP&bq)
	iV = iO - 2
	if iV != 0 {
		bp = bp + 8
		iO = iV
		iP = iU
		goto e4
	}
	aB = iU
E:
	if ah <= ag {
		aC = aB
		goto h
	}
	iW = ah - u
	if iW&1 != 0 {
		goto e9
	}
	dY = u
	dZ = aB
fa:
	if iW == 1 {
		aC = dZ
		goto h
	}
	bt = bl + dY<<2
	iY = ah - dY
	iZ = dZ
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if mG != 0 {
		goto fc
	}
	bu = -1
fd:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bu
	i0 = -1
	i1 = bu ^ i0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i1
	mH = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if mH != 0 {
		goto fe
	}
	bv = i0
ff:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bv
	i2 = bv ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i2
	i3 = i2 | bv&(i1|iZ&bu)
	i4 = iY - 2
	if i4 != 0 {
		bt = bt + 8
		iY = i4
		iZ = i3
		goto fb
	}
	aC = i3
h:
	d0 = aC
F:
	if d0 < 0 {
		d1 = y
		goto cm
	}
	goto cl
eT:
	iq = y
	goto eU
eV:
	ir = 0
	d0 = base.B2i32(i == ir) - base.B2i32(y == ir)
	goto F
fg:
	dT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iD = dT - mB
	if iD != 0 {
		aC = iD
		goto h
	}
	iE = dT<<2 - 4
	dU = iE + bl
	iF = dT + 1
	dV = bm + iE
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = iF - 1
	if iG <= 0 {
		goto fi
	}
	iH = *(*int32)(unsafe.Add(a, uint32(dU)))
	iI = *(*int32)(unsafe.Add(a, uint32(dV)))
	iJ = 4
	if iI == iH {
		dU = dU - iJ
		iF = iG
		dV = dV - iJ
		goto fh
	}
	if uint32(iH) < uint32(iI) {
		goto fj
	}
	iK = -1
fk:
	aC = iK
	goto h
eW:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if mA&4 == 0 {
		goto fg
	}
	goto eX
eY:
	u = ag
	goto eZ
fi:
	d0 = 0
	goto F
fj:
	iK = 1
	goto fk
e2:
	mC = *(*int32)(unsafe.Add(a, uint32(bm+u<<2)))
	if mC != 0 {
		goto fl
	}
	bo = -1
fm:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bo
	iM = bo ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iM
	iN = 1
	dW = iM&iN | bo&bn
	dX = u + iN
	goto e3
fl:
	bo = 0
	goto fm
e5:
	bq = 0
	goto e6
e7:
	br = 0
	goto e8
e9:
	mF = *(*int32)(unsafe.Add(a, uint32(bl+u<<2)))
	if mF != 0 {
		goto fn
	}
	bs = -1
fo:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bs
	iX = bs ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iX
	dY = u + 1
	dZ = iX | bs&aB
	goto fa
fn:
	bs = 0
	goto fo
fc:
	bu = 0
	goto fd
fe:
	bv = 0
	goto ff
y:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j7
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j7
	r = g
	p = 1
	goto b
cn:
	m.StepsLeft = b - 1
	mN = Fn6453(m, bj, ad, ad, g, c)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if mN == 0 {
		r = g
		p = j
		goto b
	}
	d2 = K + 128
	d3 = 2
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = d2 + 4
	m.StepsLeft = b - 1
	d4 = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i5))) = d4
	if d4 == 0 {
		r = g
		p = j
		goto b
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.StepsLeft = b - 1
	mR = Fn6453(m, d4, mQ, bj, g, c)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	if mR == 0 {
		r = g
		p = j
		goto b
	}
	if int32(uint32(d3)>>(uint(ae-1)%32)) == 0 {
		d2 = i5
		d3 = d3 + 1
		goto fp
	}
	goto co
m:
	r = g
	p = 0
	goto b
cp:
	d5 = 0
	if i != 0 {
		goto fq
	}
	i6 = d5
fr:
	if i6 == 0 {
		goto fs
	}
	mU = m.G0
	o = mU - 16
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if mV&4 == 0 {
		goto ft
	}
fu:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ai < aj {
		goto fv
	}
	v = aj
fw:
	if v <= 0 {
		by = d5
		goto fx
	}
	d6 = bx
	d7 = bw
	i8 = v
	i9 = d5
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d6)))
	aE = *(*int32)(unsafe.Add(a, uint32(d7)))
	ja = aD ^ aE
	jb = 31
	d8 = (aD - aE ^ aE | ja ^ aD) >> (uint(jb) % 32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d8
	jc = -1
	jd = d8 ^ jc
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jd
	d9 = (aE ^ (aD ^ (aE - aD) | ja)) >> (uint(jb) % 32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d9
	je = d9 ^ jc
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = je
	jf = 1
	jg = je&(d8|i9&jd) | d9&jf
	jh = 4
	ji = i8 - jf
	if ji != 0 {
		d6 = d6 + jh
		d7 = d7 + jh
		i8 = ji
		i9 = jg
		goto fy
	}
	by = jg
fx:
	if ai <= aj {
		aF = by
		goto G
	}
	jr = ai - v
	if jr&1 != 0 {
		goto fz
	}
	ed = by
	ee = v
fA:
	if jr == 1 {
		aF = ed
		goto G
	}
	bA = bx + ee<<2
	ju = ai - ee
	jv = ed
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if mZ != 0 {
		goto fC
	}
	bB = -1
fD:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bB
	jw = -1
	jx = bB ^ jw
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jx
	m0 = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	if m0 != 0 {
		goto fE
	}
	bC = jw
fF:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bC
	jy = bC ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jy
	jz = 1
	jA = jy&jz | bC&(jx&jz|jv&bB)
	jB = ju - 2
	if jB != 0 {
		bA = bA + 8
		ju = jB
		jv = jA
		goto fB
	}
	aF = jA
G:
	if aj <= ai {
		aG = aF
		goto i
	}
	jC = aj - v
	if jC&1 != 0 {
		goto fG
	}
	ef = v
	eg = aF
fH:
	if jC == 1 {
		aG = eg
		goto i
	}
	bE = bw + ef<<2
	jE = aj - ef
	jF = eg
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if m2 != 0 {
		goto fJ
	}
	bF = -1
fK:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bF
	jG = -1
	jH = bF ^ jG
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jH
	m3 = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	if m3 != 0 {
		goto fL
	}
	bG = jG
fM:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bG
	jI = bG ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jI
	jJ = jI | bG&(jH|jF&bF)
	jK = jE - 2
	if jK != 0 {
		bE = bE + 8
		jE = jK
		jF = jJ
		goto fI
	}
	aG = jJ
i:
	eh = aG
H:
	if eh < 0 {
		ei = x
		goto cr
	}
	goto cq
fq:
	i6 = x
	goto fr
fs:
	i7 = 0
	eh = base.B2i32(i == i7) - base.B2i32(x == i7)
	goto H
fN:
	ea = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jj = ea - mX
	if jj != 0 {
		aG = jj
		goto i
	}
	jk = ea<<2 - 4
	eb = jk + bw
	jl = ea + 1
	ec = bx + jk
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = jl - 1
	if jm <= 0 {
		goto fP
	}
	jn = *(*int32)(unsafe.Add(a, uint32(eb)))
	jo = *(*int32)(unsafe.Add(a, uint32(ec)))
	jp = 4
	if jo == jn {
		eb = eb - jp
		jl = jm
		ec = ec - jp
		goto fO
	}
	if uint32(jn) < uint32(jo) {
		goto fQ
	}
	jq = -1
fR:
	aG = jq
	goto i
ft:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if mW&4 == 0 {
		goto fN
	}
	goto fu
fv:
	v = ai
	goto fw
fP:
	eh = 0
	goto H
fQ:
	jq = 1
	goto fR
fz:
	mY = *(*int32)(unsafe.Add(a, uint32(bx+v<<2)))
	if mY != 0 {
		goto fS
	}
	bz = -1
fT:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bz
	js = bz ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = js
	jt = 1
	ed = js&jt | bz&by
	ee = v + jt
	goto fA
fS:
	bz = 0
	goto fT
fC:
	bB = 0
	goto fD
fE:
	bC = 0
	goto fF
fG:
	m1 = *(*int32)(unsafe.Add(a, uint32(bw+v<<2)))
	if m1 != 0 {
		goto fU
	}
	bD = -1
fV:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bD
	jD = bD ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jD
	ef = v + 1
	eg = jD | bD&aF
	goto fH
fU:
	bD = 0
	goto fV
fJ:
	bF = 0
	goto fK
fL:
	bG = 0
	goto fM
cs:
	m.StepsLeft = b - 1
	m9 = Fn6453(m, bj, S, S, g, c)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	if m9 == 0 {
		r = g
		p = j
		goto b
	}
	ej = K
	ek = 2
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = ej + 4
	m.StepsLeft = b - 1
	el = Fn6404(m, c)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = el
	if el == 0 {
		r = g
		p = j
		goto b
	}
	nc = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.StepsLeft = b - 1
	nd = Fn6453(m, el, nc, bj, g, c)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	if nd == 0 {
		r = g
		p = j
		goto b
	}
	if int32(uint32(ek)>>(uint(af-1)%32)) == 0 {
		ej = jL
		ek = ek + 1
		goto fW
	}
	goto ct
cu:
	aH = A
	goto cv
cw:
	em = 0
	en = em
	aI = aH
	eo = j
	ep = aH - ae
	bH = 1
	eq = em
	er = em
	es = aH - af
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bH == 0 {
		goto fY
	}
fZ:
	D = aI - 1
	if eo != 0 {
		ak = eo
		aL = er
		goto n
	}
	et = 0
	if D < et {
		eu = et
		goto I
	}
	jM = int32(uint32(D) >> 5)
	nj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if nj <= jM {
		eu = et
		goto I
	}
	nk = *(*int32)(unsafe.Add(a, uint32(e)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk+jM<<2)))
	eu = int32(uint32(nl)>>(uint(D)%32)) & 1
I:
	if eu == 0 {
		goto f0
	}
	aJ = ep
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 0
	if aJ < ev {
		ew = ev
		goto J
	}
	jN = int32(uint32(aJ) >> 5)
	nm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if nm <= jN {
		ew = ev
		goto J
	}
	nn = *(*int32)(unsafe.Add(a, uint32(e)))
	no = *(*int32)(unsafe.Add(a, uint32(nn+jN<<2)))
	ew = int32(uint32(no)>>(uint(aJ)%32)) & 1
J:
	ex = aJ + 1
	if ew == 0 {
		aJ = ex
		goto f1
	}
	ey = 1
	jO = ex - ey
	jP = 2
	jQ = aI - jP
	jR = ex - jP
	if jQ <= jR {
		ak = ey
		aL = jO
		goto n
	}
	aK = jQ
	jS = ey
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = 0
	if aK < ez {
		eA = ez
		goto K
	}
	jT = int32(uint32(aK) >> 5)
	np = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if np <= jT {
		eA = ez
		goto K
	}
	nq = *(*int32)(unsafe.Add(a, uint32(e)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq+jT<<2)))
	eA = int32(uint32(nr)>>(uint(aK)%32)) & 1
K:
	jU = jS<<1 | base.B2i32(eA != 0)
	jV = aK - 1
	if jR < jV {
		aK = jV
		jS = jU
		goto f2
	}
	ak = jU
	aL = jO
n:
	if en != 0 {
		al = en
		aO = eq
		goto o
	}
	eB = 0
	if D < eB {
		eC = eB
		goto L
	}
	jW = int32(uint32(D) >> 5)
	ns = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ns <= jW {
		eC = eB
		goto L
	}
	nt = *(*int32)(unsafe.Add(a, uint32(d)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt+jW<<2)))
	eC = int32(uint32(nu)>>(uint(D)%32)) & 1
L:
	if eC == 0 {
		goto f3
	}
	aM = es
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 0
	if aM < eD {
		eE = eD
		goto M
	}
	jX = int32(uint32(aM) >> 5)
	nv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nv <= jX {
		eE = eD
		goto M
	}
	nw = *(*int32)(unsafe.Add(a, uint32(d)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw+jX<<2)))
	eE = int32(uint32(nx)>>(uint(aM)%32)) & 1
M:
	eF = aM + 1
	if eE == 0 {
		aM = eF
		goto f4
	}
	eG = 1
	jY = eF - eG
	jZ = 2
	j0 = aI - jZ
	j1 = eF - jZ
	if j0 <= j1 {
		al = eG
		aO = jY
		goto o
	}
	aN = j0
	j2 = eG
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = 0
	if aN < eH {
		eI = eH
		goto N
	}
	j3 = int32(uint32(aN) >> 5)
	ny = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ny <= j3 {
		eI = eH
		goto N
	}
	nz = *(*int32)(unsafe.Add(a, uint32(d)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+j3<<2)))
	eI = int32(uint32(nA)>>(uint(aN)%32)) & 1
N:
	j4 = j2<<1 | base.B2i32(eI != 0)
	j5 = aN - 1
	if j1 < j5 {
		aN = j5
		j2 = j4
		goto f5
	}
	al = j4
	aO = jY
o:
	if ak == 0 {
		goto f6
	}
	if D != aL {
		eK = ak
		bI = bH
		goto O
	}
	eJ = 0
	nB = *(*int32)(unsafe.Add(a, uint32(K+128+ak<<1&-4)))
	m.StepsLeft = b - 1
	nC = Fn6453(m, C, C, nB, g, c)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	if nC == 0 {
		r = g
		p = eJ
		goto b
	}
	eK = eJ
	bI = eJ
O:
	if al == 0 {
		goto f7
	}
	if D != aO {
		eL = al
		eM = bI
		goto P
	}
	j6 = 0
	nE = *(*int32)(unsafe.Add(a, uint32(K+al<<1&-4)))
	m.StepsLeft = b - 1
	nF = Fn6453(m, C, C, nE, g, c)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if nF == 0 {
		goto m
	}
	eL = j6
	eM = j6
P:
	eN = 1
	if uint32(eN) < uint32(aI) {
		en = eL
		aI = D
		eo = eK
		ep = ep - eN
		bH = eM
		eq = aO
		er = aL
		es = es - eN
		goto fX
	}
	goto cx
fY:
	m.StepsLeft = b - 1
	nh = Fn6453(m, C, C, C, g, c)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if nh == 0 {
		goto m
	}
	goto fZ
f0:
	ak = 0
	aL = er
	goto n
f3:
	al = 0
	aO = eq
	goto o
f6:
	eK = 0
	bI = bH
	goto O
f7:
	eL = 0
	eM = bI
	goto P
cz:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j9 != 0 {
		goto f8
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ka = nK - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ka
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(nL+ka<<2)))
	if uint32(eQ) <= uint32(bJ) {
		goto Q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = eQ - bJ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eR - bK
	eS = 1
	kb = (eR - eS) & 15
	if bK&eS == 0 {
		eU = bK
		eV = kb
		goto R
	}
	eT = 1
	kc = bK - eT
	if eR&15 != eT {
		eU = kc
		eV = kb - eT
		goto R
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nN
	eU = kc
	eV = 15
R:
	if eQ == bJ+eS {
		goto Q
	}
	kd = eU
	eW = eV
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eW == 0 {
		goto ga
	}
	eX = eW - 1
gb:
	if eX != 0 {
		goto gc
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nR
	ke = 15
gd:
	kf = kd - 2
	if kf != 0 {
		kd = kf
		eW = ke
		goto f9
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bJ
	goto A
f8:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j9 - 1
	goto A
ga:
	nO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nP
	eX = 15
	goto gb
gc:
	ke = eX - 1
	goto gd
cB:
	kg = z
	goto cC
cD:
	kh = 0
	fc = base.B2i32(am == kh) - base.B2i32(z == kh)
	goto D
ge:
	e5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	kt = e5 - nY
	if kt != 0 {
		aS = kt
		goto g
	}
	ku = e5<<2 - 4
	e6 = ku + bO
	kv = e5 + 1
	e7 = bP + ku
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = kv - 1
	if kw <= 0 {
		goto gg
	}
	kx = *(*int32)(unsafe.Add(a, uint32(e6)))
	ky = *(*int32)(unsafe.Add(a, uint32(e7)))
	kz = 4
	if ky == kx {
		e6 = e6 - kz
		kv = kw
		e7 = e7 - kz
		goto gf
	}
	if uint32(kx) < uint32(ky) {
		goto gh
	}
	kA = -1
gi:
	aS = kA
	goto g
cE:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if nX&4 == 0 {
		goto ge
	}
	goto cF
cG:
	w = an
	goto cH
gg:
	fc = 0
	goto D
gh:
	kA = 1
	goto gi
cK:
	nZ = *(*int32)(unsafe.Add(a, uint32(bP+w<<2)))
	if nZ != 0 {
		goto gj
	}
	bR = -1
gk:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bR
	kC = bR ^ -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = kC
	kD = 1
	e8 = kC&kD | bR&bQ
	e9 = w + kD
	goto cL
gj:
	bR = 0
	goto gk
cN:
	bT = 0
	goto cO
cP:
	bU = 0
	goto cQ
cR:
	n2 = *(*int32)(unsafe.Add(a, uint32(bO+w<<2)))
	if n2 != 0 {
		goto gl
	}
	bV = -1
gm:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bV
	kN = bV ^ -1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = kN
	fa = w + 1
	fb = kN | bV&aR
	goto cS
gl:
	bV = 0
	goto gm
cU:
	bX = 0
	goto cV
cW:
	bY = 0
	goto cX
}
func Fn8048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, dJ, c, a8, K, a9, dK, ba, bb, r, bc, dL, dM, dN, dO, L int32
	var f, bd, be, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, g, d4, N, w, d5, x, O, d6, P, d7, bf, bg, d8, bh int32
	var bi, d9, bj, y, ea, eb, bk, ec, k, ed, ee, ef, bl, Q, bm, eg int32
	var bn, bo, R, eh, ei, ej, d, ek, el, em, bp, en, eo, ep, eq, er int32
	var es, et, eu, bq, ev, ew, br, ex, bs, ey, bt, S, bu, ez, bv, bw int32
	var s, eA, eB, bx, eC, by, eD, eE, z, T, eF, U, eG, bz, bA, eH int32
	var bB, bC, eI, A, V, eJ, W, eK, bD, bE, eL, bF, eM, bG, eN, bH int32
	var eO, bI, X, bJ, eP, bK, bL, bM, eQ, eR, eS, bN, eT, bO, eU, bP int32
	var Y, bQ, eV, bR, bS, bT, eW, eX, eY, bU, eZ, bV, e0, bW, Z, bX int32
	var e1, bY, bZ, b0, e2, e3, e4, b1, e5, b2, e6, b3, e7, e8, e9, fa int32
	var b4, fb, b5, fc, t, aa, ab, ac, fd, b6, fe, ad, B, b7, b8, b9 int32
	var ae, ca, cb, af, ag, cc, cd, ah, ai, ce, aj, ak, cf, al, am, cg int32
	var ch, ci, cj, ck, cl, cm, cn, ff, an, co, cp, ao, cq, ap, aq, cr int32
	var ar, as, cs, at, au, ct, cu, C, fg, cv, fh, cw, fi, fj, fk, D int32
	var fl, cx, fm, fn, fo, cy, fp, fq, fr, fs, cz, ft, fu, cA, fv, cB int32
	var fw, e, cC, cD, av, cE, fx, cF, cG, u, fy, fz, fA, cH, fB, fC int32
	var fD, fE, fF, cI, aw, cJ, fG, cK, cL, o, fH, fI, fJ, fK, cM, fL int32
	var cN, p, fM, fN, fO, fP, fQ, E, cO, ax, cP, fR, cQ, cR, cS, fS int32
	var fT, fU, fV, fW, fX, v, ay, az, aA, fY, cT, fZ, aB, F, cU, cV int32
	var cW, aC, cX, cY, aD, aE, cZ, c0, aF, aG, c1, aH, aI, c2, aJ, aK int32
	var c3, c4, c5, c6, c7, c8, c9, da, f0, aL, db, dc, aM, dd, aN, aO int32
	var de, aP, aQ, df, aR, aS, dg, dh, aT, di, aU, dj, f1, dk, dl, aV int32
	var dm, f2, dn, f3, f4, f5, do, f6, f7, f8, dp, f9, ga, gb, gc, gd int32
	var ge, j, gf, gg, gh, gi, gj, gk, gl, gm, dq, gn, q, gp, gq, gr int32
	var aW, gs, G, gt, gu, H, dr, aX, ds, gv, dt, du, aY, dv, gw, gx int32
	var gy, gz, aZ, gA, gB, dw, gC, i, gD, dx, gE, dy, gF, gG, dz, gH int32
	var dA, gI, gJ, h, gK, dB, dC, gL, dD, a0, gM, I, a1, J, a2, dE int32
	var a3, dF, gN, gO, a4, a5, dG, a6, gP, gQ, a7, gR, gS, dH, dI, gT int32
	var gU, l int32
	n = 0
	dJ = m.G0
	c = dJ - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = -1
	if base.B2i32(l0 == n)|0 != 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a8 == 0 {
		goto h
	}
	K = l0
	a9 = a8
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	dK = Fn17663(m, 8542079, a9)
	b = m.M
	a = m.StepsLeft
	if dK == 0 {
		goto H
	}
	ba = K + 20
	bb = *(*int32)(unsafe.Add(b, uint32(ba)))
	if bb != 0 {
		K = ba
		a9 = bb
		goto G
	}
h:
	r = 0
I:
	if r != 0 {
		goto J
	}
	m.StepsLeft = a - 1
	d = Fn6397(m, l1)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if d == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	Fn6402(m, d)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ep = Fn6404(m, d)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ep
	m.StepsLeft = a - 1
	er = Fn6404(m, d)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = er
	m.StepsLeft = a - 1
	et = Fn6404(m, d)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = et
	m.StepsLeft = a - 1
	bq = Fn6404(m, d)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = bq
	if bq == 0 {
		goto L
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bt == 0 {
		goto i
	}
	S = l0
	bu = bt
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ez = Fn17663(m, 8657807, bu)
	b = m.M
	a = m.StepsLeft
	if ez == 0 {
		goto N
	}
	bv = S + 20
	bw = *(*int32)(unsafe.Add(b, uint32(bv)))
	if bw != 0 {
		S = bv
		bu = bw
		goto M
	}
i:
	s = 0
O:
	if s != 0 {
		goto P
	}
Q:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bx = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, bx, 8483823)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 103, by, by)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	h = bx
c:
	m.StepsLeft = a - 1
	Fn8016(m, h)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dB = 0
R:
	if d != 0 {
		goto S
	}
j:
	m.StepsLeft = a - 1
	Fn6401(m, d)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	l = dB
e:
	m.G0 = c + 32
	m.StepsLeft = a
	return l
k:
	m.StepsLeft = a - 1
	Fn8016(m, k)
	b = m.M
	a = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	l = 0
	goto e
l:
	gH = *(*int32)(unsafe.Add(b, uint32(p)))
	dA = *(*int32)(unsafe.Add(b, uint32(gH)+48))
	if dA != 0 {
		goto T
	}
U:
	m.StepsLeft = a - 1
	Fn11710(m, p, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	dB = dz
	goto R
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dx = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, dx, 8483823)
	b = m.M
	a = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dy = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, i, dy, dy)
	b = m.M
	a = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8016(m, e)
	b = m.M
	a = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dz = dx
	goto l
V:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483823)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dw = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 145, dw, dw)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto k
H:
	r = K
	goto I
J:
	bc = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = bc
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = bc
	dL = *(*int32)(unsafe.Add(b, uint32(r)+4))
	switch dL - 4 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	}
g:
	l = 0
	goto e
Y:
	m.StepsLeft = a - 1
	k = Fn6955(m, l1, y)
	b = m.M
	a = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if k == 0 {
		goto Z
	}
	m.StepsLeft = a - 1
	ee = Fn8047(m, k, l0)
	b = m.M
	a = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		goto k
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bl == 0 {
		goto m
	}
	Q = l0
	bm = bl
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	eg = Fn17663(m, 8445680, bm)
	b = m.M
	a = m.StepsLeft
	if eg == 0 {
		goto ab
	}
	bn = Q + 20
	bo = *(*int32)(unsafe.Add(b, uint32(bn)))
	if bo != 0 {
		Q = bn
		bm = bo
		goto aa
	}
m:
	R = 0
ac:
	if R == 0 {
		goto ad
	}
	m.StepsLeft = a - 1
	eh = Fn6674(m, R, c+4)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		goto V
	}
	ej = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(k)+24)) = base.B2i32(0 < ej)
	l = k
	goto e
n:
	bd = 0
	if f == bd {
		y = bd
		goto o
	}
	be = 0
	m.StepsLeft = a - 1
	dP = Fn17663(m, 8871644, f)
	b = m.M
	a = m.StepsLeft
	if dP == be {
		g = 12974160
		goto b
	}
	m.StepsLeft = a - 1
	dQ = Fn17663(m, 8871803, f)
	b = m.M
	a = m.StepsLeft
	if dQ == 0 {
		g = 12974168
		goto b
	}
	m.StepsLeft = a - 1
	dR = Fn17663(m, 8871629, f)
	b = m.M
	a = m.StepsLeft
	if dR == 0 {
		g = 12974176
		goto b
	}
	m.StepsLeft = a - 1
	dS = Fn17663(m, 8849346, f)
	b = m.M
	a = m.StepsLeft
	if dS == 0 {
		g = 12974184
		goto b
	}
	m.StepsLeft = a - 1
	dT = Fn17663(m, 8884226, f)
	b = m.M
	a = m.StepsLeft
	if dT == 0 {
		g = 12974192
		goto b
	}
	m.StepsLeft = a - 1
	dU = Fn17663(m, 8871638, f)
	b = m.M
	a = m.StepsLeft
	if dU == 0 {
		g = 12974200
		goto b
	}
	m.StepsLeft = a - 1
	dV = Fn17663(m, 8871797, f)
	b = m.M
	a = m.StepsLeft
	if dV == 0 {
		g = 12974208
		goto b
	}
	m.StepsLeft = a - 1
	dW = Fn17663(m, 8871623, f)
	b = m.M
	a = m.StepsLeft
	if dW == 0 {
		g = 12974216
		goto b
	}
	m.StepsLeft = a - 1
	dX = Fn17663(m, 8849340, f)
	b = m.M
	a = m.StepsLeft
	if dX == 0 {
		g = 12974224
		goto b
	}
	m.StepsLeft = a - 1
	dY = Fn17663(m, 8884220, f)
	b = m.M
	a = m.StepsLeft
	if dY == 0 {
		g = 12974232
		goto b
	}
	m.StepsLeft = a - 1
	dZ = Fn17663(m, 8874931, f)
	b = m.M
	a = m.StepsLeft
	if dZ == 0 {
		g = 12974240
		goto b
	}
	m.StepsLeft = a - 1
	d0 = Fn17663(m, 8867391, f)
	b = m.M
	a = m.StepsLeft
	if d0 == 0 {
		g = 12974248
		goto b
	}
	m.StepsLeft = a - 1
	d1 = Fn17663(m, 8859453, f)
	b = m.M
	a = m.StepsLeft
	if d1 == 0 {
		g = 12974256
		goto b
	}
	m.StepsLeft = a - 1
	d2 = Fn17663(m, 8866387, f)
	b = m.M
	a = m.StepsLeft
	if d2 == 0 {
		g = 12974264
		goto b
	}
	m.StepsLeft = a - 1
	d3 = Fn17663(m, 8884508, f)
	b = m.M
	a = m.StepsLeft
	if d3 != 0 {
		N = be
		goto ae
	}
	g = 12974272
b:
	d4 = *(*int32)(unsafe.Add(b, uint32(g)+4))
	N = d4
ae:
	if N != 0 {
		goto af
	}
	w = -656
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d5 = *(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[147])))
	x = d5
	O = f
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	m.StepsLeft = a - 1
	P = Fn6252(m, d6)
	b = m.M
	a = m.StepsLeft
	d7 = int32(*(*int8)(unsafe.Add(b, uint32(O))))
	m.StepsLeft = a - 1
	bf = Fn6252(m, d7)
	b = m.M
	a = m.StepsLeft
	if P != bf {
		bh = bf
		goto ai
	}
	bg = 1
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if d8 != 0 {
		x = x + bg
		O = O + bg
		goto ah
	}
	bh = P
ai:
	if P-bh == 0 {
		goto aj
	}
	bi = w + 8
	if bi != 0 {
		w = bi
		goto ag
	}
	y = 0
o:
	if y != 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8669046)
	b = m.M
	a = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bk = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 141, bk, bk)
	b = m.M
	a = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto g
W:
	L = *(*int32)(unsafe.Add(b, uint32(r)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = L
	if L == 0 {
		goto g
	}
	f = L
	goto n
X:
	m.StepsLeft = a - 1
	dM = Fn6700(m, r, c+28)
	b = m.M
	a = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		goto g
	}
	dO = *(*int32)(unsafe.Add(b, uint32(c)+28))
	f = dO
	goto n
a:
	m.StepsLeft = a
	return 0
af:
	bj = N
ak:
	y = bj
	goto o
aj:
	d9 = *(*int32)(unsafe.Add(b, uint32(w)+uint32(_consts[148])))
	bj = d9
	goto ak
Z:
	l = 0
	goto e
ab:
	R = Q
	goto ac
ad:
	*(*int32)(unsafe.Add(b, uint32(k)+24)) = 0
	l = k
	goto e
K:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483823)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524291, bp, bp)
	b = m.M
	a = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	l = n
	goto e
L:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	br = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, br, 8483823)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bs = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524291, bs, bs)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	h = br
	goto c
al:
	eE = *(*int32)(unsafe.Add(b, uint32(s)+8))
	z = eE
	T = 8711631
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eF = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	U = Fn6252(m, eF)
	b = m.M
	a = m.StepsLeft
	eG = int32(*(*int8)(unsafe.Add(b, uint32(T))))
	m.StepsLeft = a - 1
	bz = Fn6252(m, eG)
	b = m.M
	a = m.StepsLeft
	if U != bz {
		bB = bz
		goto an
	}
	bA = 1
	eH = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if eH != 0 {
		z = z + bA
		T = T + bA
		goto am
	}
	bB = U
an:
	bC = U - bB
	if bC == 0 {
		goto p
	}
	eI = *(*int32)(unsafe.Add(b, uint32(s)+8))
	A = eI
	V = 8711606
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eJ = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	m.StepsLeft = a - 1
	W = Fn6252(m, eJ)
	b = m.M
	a = m.StepsLeft
	eK = int32(*(*int8)(unsafe.Add(b, uint32(V))))
	m.StepsLeft = a - 1
	bD = Fn6252(m, eK)
	b = m.M
	a = m.StepsLeft
	if W != bD {
		bF = bD
		goto ap
	}
	bE = 1
	eL = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if eL != 0 {
		A = A + bE
		V = V + bE
		goto ao
	}
	bF = W
ap:
	if W-bF == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bG = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, bG, 8483823)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bH = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 131, bH, bH)
	b = m.M
	a = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	h = bG
	goto c
N:
	s = S
	goto O
P:
	eA = *(*int32)(unsafe.Add(b, uint32(s)+4))
	if eA == 4 {
		goto al
	}
	goto Q
p:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bI == 0 {
		goto q
	}
	X = l0
	bJ = bI
aq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	eP = Fn17663(m, 8773562, bJ)
	b = m.M
	a = m.StepsLeft
	if eP == 0 {
		goto ar
	}
	bK = X + 20
	bL = *(*int32)(unsafe.Add(b, uint32(bK)))
	if bL != 0 {
		X = bK
		bJ = bL
		goto aq
	}
q:
	bM = 0
as:
	m.StepsLeft = a - 1
	eQ = Fn6689(m, bM, c+20)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		goto at
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bP == 0 {
		goto r
	}
	Y = l0
	bQ = bP
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	eV = Fn17663(m, 8765211, bQ)
	b = m.M
	a = m.StepsLeft
	if eV == 0 {
		goto av
	}
	bR = Y + 20
	bS = *(*int32)(unsafe.Add(b, uint32(bR)))
	if bS != 0 {
		Y = bR
		bQ = bS
		goto au
	}
r:
	bT = 0
aw:
	m.StepsLeft = a - 1
	eW = Fn6689(m, bT, c+16)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if eW == 0 {
		goto ax
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto s
	}
	bW = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bW == 0 {
		goto s
	}
	Z = l0
	bX = bW
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	e1 = Fn17663(m, 8546494, bX)
	b = m.M
	a = m.StepsLeft
	if e1 == 0 {
		goto az
	}
	bY = Z + 20
	bZ = *(*int32)(unsafe.Add(b, uint32(bY)))
	if bZ != 0 {
		Z = bY
		bX = bZ
		goto ay
	}
s:
	b0 = 0
aA:
	m.StepsLeft = a - 1
	e2 = Fn6689(m, b0, c+24)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if bC == 0 {
		goto aC
	}
	fj = *(*int32)(unsafe.Add(b, uint32(c)+20))
	fk = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	D = Fn6952(m, b3, fj, fk, 0)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if D == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	cx = Fn8030(m, D)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if cx < 662 {
		e = D
		cC = cx
		goto u
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483823)
	b = m.M
	a = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cy = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 143, cy, cy)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	h = D
	goto c
ar:
	bM = X
	goto as
at:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bN = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, bN, 8483823)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bO = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 168, bO, bO)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	h = bN
	goto c
av:
	bT = Y
	goto aw
ax:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bU = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, bU, 8483823)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bV = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 169, bV, bV)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	h = bU
	goto c
az:
	b0 = Z
	goto aA
aB:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	b1 = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, b1, 8483823)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	b2 = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 172, b2, b2)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	h = b1
	goto c
u:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(b, uint32(l0)))
	if cD == 0 {
		goto v
	}
	av = l0
	cE = cD
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	fx = Fn17663(m, 8743739, cE)
	b = m.M
	a = m.StepsLeft
	if fx == 0 {
		goto aE
	}
	cF = av + 20
	cG = *(*int32)(unsafe.Add(b, uint32(cF)))
	if cG != 0 {
		av = cF
		cE = cG
		goto aD
	}
v:
	u = 0
aF:
	if u != 0 {
		goto aG
	}
aH:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto w
	}
	cI = *(*int32)(unsafe.Add(b, uint32(l0)))
	if cI == 0 {
		goto w
	}
	aw = l0
	cJ = cI
aI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	fG = Fn17663(m, 8519324, cJ)
	b = m.M
	a = m.StepsLeft
	if fG == 0 {
		goto aJ
	}
	cK = aw + 20
	cL = *(*int32)(unsafe.Add(b, uint32(cK)))
	if cL != 0 {
		aw = cK
		cJ = cL
		goto aI
	}
w:
	o = 0
aK:
	if o == 0 {
		goto x
	}
	fH = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if fH != 5 {
		goto x
	}
	fI = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if fI != 0 {
		goto aL
	}
x:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483823)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cM = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 173, cM, cM)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	h = e
	goto c
t:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cA = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, cA, 8483823)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cB = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 524304, cB, cB)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	h = cA
	goto c
aM:
	fq = *(*int32)(unsafe.Add(b, uint32(c)+24))
	fr = *(*int32)(unsafe.Add(b, uint32(c)+20))
	fs = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	cz = Fn6951(m, fq, fr, fs, d)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if cz != 0 {
		e = cz
		cC = C
		goto u
	}
	goto t
aC:
	e7 = *(*int32)(unsafe.Add(b, uint32(b3)+12))
	if base.B2i32(e7 != 0) == 0 {
		goto aN
	}
aO:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	b4 = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, b4, 8483823)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	b5 = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 172, b5, b5)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	h = b4
	goto c
aP:
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	aa = 0
	ab = *(*int32)(unsafe.Add(b, uint32(t)+4))
	ac = ab - 1
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(t)+16)))
	if fd&4 != 0 {
		goto aQ
	}
	if ab == 0 {
		goto aR
	}
	ff = *(*int32)(unsafe.Add(b, uint32(t)))
	an = *(*int32)(unsafe.Add(b, uint32(ff+ac<<2)))
	co = 0
	cp = 16
	ao = int32(uint32(an) >> (uint(cp) % 32))
	if ao != 0 {
		goto aS
	}
	cq = co
aT:
	if ao != 0 {
		goto aU
	}
	ap = an
aV:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto aW
	}
	cr = 0
aX:
	if aq != 0 {
		goto aY
	}
	ar = ap
aZ:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto a0
	}
	cs = 0
a1:
	if as != 0 {
		goto a2
	}
	at = ar
a3:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto a4
	}
	ct = 0
a5:
	if au != 0 {
		goto a6
	}
	cu = at
a7:
	C = ac<<5 | base.B2i32(an != co) | cq | cr | cs | ct + base.B2i32(1 < uint32(cu))
y:
	if C < 662 {
		goto aM
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cv = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, cv, 8483823)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cw = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 143, cw, cw)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	h = cv
	goto c
aN:
	e8 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	e9 = *(*int32)(unsafe.Add(b, uint32(e8)+4))
	if base.B2i32(e9 == 0) == 0 {
		goto aP
	}
	goto aO
aQ:
	b6 = *(*int32)(unsafe.Add(b, uint32(t)+8))
	if 0 < b6 {
		goto a8
	}
	cm = aa
a9:
	if ab != 0 {
		goto ba
	}
	cn = 0
bb:
	C = cn
	goto y
a8:
	fe = *(*int32)(unsafe.Add(b, uint32(t)))
	ad = fe
	B = ac
	b7 = aa
	b8 = b6
	b9 = aa
bc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B != 0 {
		goto bd
	}
	ae = -1
be:
	ca = 0
	cb = 16
	af = *(*int32)(unsafe.Add(b, uint32(ad)))
	ag = int32(uint32(af) >> (uint(cb) % 32))
	if ag != 0 {
		goto bf
	}
	cc = ca
bg:
	cd = 0
	if ag != 0 {
		goto bh
	}
	ah = af
bi:
	ai = int32(uint32(ah) >> 8)
	if ai != 0 {
		goto bj
	}
	ce = cd
bk:
	if ai != 0 {
		goto bl
	}
	aj = ah
bm:
	ak = int32(uint32(aj) >> 4)
	if ak != 0 {
		goto bn
	}
	cf = 0
bo:
	if ak != 0 {
		goto bp
	}
	al = aj
bq:
	am = int32(uint32(al) >> 2)
	if am != 0 {
		goto br
	}
	cg = 0
bs:
	if am != 0 {
		goto bt
	}
	ch = al
bu:
	if B != 0 {
		goto bv
	}
	ci = cc | base.B2i32(af != cd) | ce | cf | cg + base.B2i32(1 < uint32(ch))
bw:
	cj = (ae^-1)&32 + b7 + ci
	ck = 1
	cl = b8 - ck
	if cl != 0 {
		ad = ad + 4
		B = B - ck
		b7 = cj
		b8 = cl
		b9 = ae
		goto bc
	}
	cm = cj
	goto a9
bd:
	ae = b9
	goto be
bf:
	cc = cb
	goto bg
bh:
	ah = ag
	goto bi
bj:
	ce = 8
	goto bk
bl:
	aj = ai
	goto bm
bn:
	cf = 4
	goto bo
bp:
	al = ak
	goto bq
br:
	cg = 2
	goto bs
bt:
	ch = am
	goto bu
bv:
	ci = ca
	goto bw
ba:
	cn = cm
	goto bb
aR:
	C = 0
	goto y
aS:
	cq = cp
	goto aT
aU:
	ap = ao
	goto aV
aW:
	cr = 8
	goto aX
aY:
	ar = aq
	goto aZ
a0:
	cs = 4
	goto a1
a2:
	at = as
	goto a3
a4:
	ct = 2
	goto a5
a6:
	cu = au
	goto a7
aE:
	u = av
	goto aF
aG:
	fy = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if fy != 5 {
		goto bx
	}
	fC = *(*int32)(unsafe.Add(b, uint32(u)+8))
	fD = *(*int32)(unsafe.Add(b, uint32(u)+12))
	m.StepsLeft = a - 1
	fE = Fn8027(m, e, fC, fD)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE == 0 {
		h = e
		goto c
	}
	goto aH
bx:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8483823)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cH = 0
	m.StepsLeft = a - 1
	Fn11704(m, 16, 175, cH, cH)
	b = m.M
	a = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	h = e
	goto c
aL:
	cN = *(*int32)(unsafe.Add(b, uint32(o)+8))
	m.StepsLeft = a - 1
	p = Fn8020(m, e)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if p == 0 {
		h = e
		goto c
	}
	fN = int32(*(*uint8)(unsafe.Add(b, uint32(cN))))
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = fN & 254
	fO = *(*int32)(unsafe.Add(b, uint32(o)+12))
	m.StepsLeft = a - 1
	fP = Fn6898(m, e, p, cN, fO, d)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		i = 173
		goto d
	}
	E = 122
	if base.B2i32(l0 == 0)|0 != 0 {
		goto z
	}
	cO = *(*int32)(unsafe.Add(b, uint32(l0)))
	if cO == 0 {
		goto z
	}
	ax = l0
	cP = cO
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	fR = Fn17663(m, 8535381, cP)
	b = m.M
	a = m.StepsLeft
	if fR == 0 {
		goto bz
	}
	cQ = ax + 20
	cR = *(*int32)(unsafe.Add(b, uint32(cQ)))
	if cR != 0 {
		ax = cQ
		cP = cR
		goto by
	}
z:
	cS = 0
bA:
	m.StepsLeft = a - 1
	fS = Fn6689(m, cS, c+28)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS == 0 {
		i = E
		goto d
	}
	fU = *(*int32)(unsafe.Add(b, uint32(c)+28))
	fV = *(*int32)(unsafe.Add(b, uint32(fU)+12))
	if fV != 0 {
		i = E
		goto d
	}
	fW = *(*int32)(unsafe.Add(b, uint32(c)+28))
	fX = *(*int32)(unsafe.Add(b, uint32(fW)+4))
	if fX == 0 {
		i = E
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+28))
	ay = 0
	az = *(*int32)(unsafe.Add(b, uint32(v)+4))
	aA = az - 1
	fY = int32(*(*uint8)(unsafe.Add(b, uint32(v)+16)))
	if fY&4 != 0 {
		goto bB
	}
	if az == 0 {
		goto bC
	}
	f0 = *(*int32)(unsafe.Add(b, uint32(v)))
	aL = *(*int32)(unsafe.Add(b, uint32(f0+aA<<2)))
	db = 0
	dc = 16
	aM = int32(uint32(aL) >> (uint(dc) % 32))
	if aM != 0 {
		goto bD
	}
	dd = db
bE:
	if aM != 0 {
		goto bF
	}
	aN = aL
bG:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto bH
	}
	de = 0
bI:
	if aO != 0 {
		goto bJ
	}
	aP = aN
bK:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto bL
	}
	df = 0
bM:
	if aQ != 0 {
		goto bN
	}
	aR = aP
bO:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto bP
	}
	dg = 0
bQ:
	if aS != 0 {
		goto bR
	}
	dh = aR
bS:
	aT = aA<<5 | base.B2i32(aL != db) | dd | de | df | dg + base.B2i32(1 < uint32(dh))
A:
	if cC+1 < aT {
		i = E
		goto d
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto B
	}
	di = *(*int32)(unsafe.Add(b, uint32(l0)))
	if di == 0 {
		goto B
	}
	aU = l0
	dj = di
bT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	f1 = Fn17663(m, 8517705, dj)
	b = m.M
	a = m.StepsLeft
	if f1 == 0 {
		goto bU
	}
	dk = aU + 20
	dl = *(*int32)(unsafe.Add(b, uint32(dk)))
	if dl != 0 {
		aU = dk
		dj = dl
		goto bT
	}
B:
	aV = 0
bV:
	if aV != 0 {
		goto bW
	}
	do = 0
bX:
	f6 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	f7 = Fn8023(m, e, p, f6, do)
	b = m.M
	a = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 == 0 {
		i = 173
		goto d
	}
	dp = 0
	f9 = *(*int32)(unsafe.Add(b, uint32(e)+32))
	ga = *(*int32)(unsafe.Add(b, uint32(e)+8))
	gb = *(*int32)(unsafe.Add(b, uint32(e)+4))
	gc = *(*int32)(unsafe.Add(b, uint32(e)+104))
	gd = *(*int32)(unsafe.Add(b, uint32(e)+108))
	ge = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	j = Fn8015(m, gc, gd, ge)
	b = m.M
	a = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if j == 0 {
		G = dp
		goto f
	}
	m.StepsLeft = a - 1
	gg = Fn8019(m, j, e)
	b = m.M
	a = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if gg == 0 {
		goto bY
	}
	gj = *(*int32)(unsafe.Add(b, uint32(j)+32))
	m.StepsLeft = a - 1
	Fn11710(m, gj, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(j)+32)) = 0
	m.StepsLeft = a - 1
	gl = Fn8023(m, j, gb, ga, 0)
	b = m.M
	a = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if gl == 0 {
		goto bZ
	}
	m.StepsLeft = a - 1
	dq = Fn6959(m, j, d)
	b = m.M
	a = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	if dq == 0 {
		aW = e
		goto C
	}
	m.StepsLeft = a - 1
	q = Fn6955(m, l1, dq)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if q == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(b, uint32(q)+20)) = 0
	if f9 != 0 {
		aW = q
		goto C
	}
	gq = *(*int32)(unsafe.Add(b, uint32(q)+32))
	m.StepsLeft = a - 1
	Fn11710(m, gq, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(q)+32)) = 0
	aW = q
C:
	m.StepsLeft = a - 1
	Fn8016(m, j)
	b = m.M
	a = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	H = aW
b1:
	if H == 0 {
		goto b2
	}
	if H == e {
		goto b3
	}
	m.StepsLeft = a - 1
	Fn8016(m, e)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	aZ = H
b4:
	*(*int32)(unsafe.Add(b, uint32(aZ)+24)) = 1
	dz = aZ
	goto l
aJ:
	o = aw
	goto aK
bz:
	cS = ax
	goto bA
bB:
	cT = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if 0 < cT {
		goto b5
	}
	c9 = ay
b6:
	if az != 0 {
		goto b7
	}
	da = 0
b8:
	aT = da
	goto A
b5:
	fZ = *(*int32)(unsafe.Add(b, uint32(v)))
	aB = fZ
	F = aA
	cU = ay
	cV = cT
	cW = ay
b9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != 0 {
		goto ca
	}
	aC = -1
cb:
	cX = 0
	cY = 16
	aD = *(*int32)(unsafe.Add(b, uint32(aB)))
	aE = int32(uint32(aD) >> (uint(cY) % 32))
	if aE != 0 {
		goto cc
	}
	cZ = cX
cd:
	c0 = 0
	if aE != 0 {
		goto ce
	}
	aF = aD
cf:
	aG = int32(uint32(aF) >> 8)
	if aG != 0 {
		goto cg
	}
	c1 = c0
ch:
	if aG != 0 {
		goto ci
	}
	aH = aF
cj:
	aI = int32(uint32(aH) >> 4)
	if aI != 0 {
		goto ck
	}
	c2 = 0
cl:
	if aI != 0 {
		goto cm
	}
	aJ = aH
cn:
	aK = int32(uint32(aJ) >> 2)
	if aK != 0 {
		goto co
	}
	c3 = 0
cp:
	if aK != 0 {
		goto cq
	}
	c4 = aJ
cr:
	if F != 0 {
		goto cs
	}
	c5 = cZ | base.B2i32(aD != c0) | c1 | c2 | c3 + base.B2i32(1 < uint32(c4))
ct:
	c6 = (aC^-1)&32 + cU + c5
	c7 = 1
	c8 = cV - c7
	if c8 != 0 {
		aB = aB + 4
		F = F - c7
		cU = c6
		cV = c8
		cW = aC
		goto b9
	}
	c9 = c6
	goto b6
ca:
	aC = cW
	goto cb
cc:
	cZ = cY
	goto cd
ce:
	aF = aE
	goto cf
cg:
	c1 = 8
	goto ch
ci:
	aH = aG
	goto cj
ck:
	c2 = 4
	goto cl
cm:
	aJ = aI
	goto cn
co:
	c3 = 2
	goto cp
cq:
	c4 = aK
	goto cr
cs:
	c5 = cX
	goto ct
b7:
	da = c9
	goto b8
bC:
	aT = 0
	goto A
bD:
	dd = dc
	goto bE
bF:
	aN = aM
	goto bG
bH:
	de = 8
	goto bI
bJ:
	aP = aO
	goto bK
bL:
	df = 4
	goto bM
bN:
	aR = aQ
	goto bO
bP:
	dg = 2
	goto bQ
bR:
	dh = aS
	goto bS
bU:
	aV = aU
	goto bV
bW:
	m.StepsLeft = a - 1
	dm = Fn6404(m, d)
	b = m.M
	a = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = dm
	dn = 171
	if dm == 0 {
		i = dn
		goto d
	}
	m.StepsLeft = a - 1
	f3 = Fn6689(m, aV, c+12)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	if f3 == 0 {
		i = dn
		goto d
	}
	f5 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	do = f5
	goto bX
f:
	m.StepsLeft = a - 1
	Fn8016(m, G)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8016(m, 0)
	b = m.M
	a = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	H = 0
	goto b1
bY:
	m.StepsLeft = a - 1
	Fn8016(m, j)
	b = m.M
	a = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	G = dp
	goto f
bZ:
	G = j
	goto f
b0:
	G = j
	goto f
b2:
	i = 174
	goto d
b3:
	if base.B2i32(l0 == 0)|0 != 0 {
		goto D
	}
	dr = *(*int32)(unsafe.Add(b, uint32(l0)))
	if dr == 0 {
		goto D
	}
	aX = l0
	ds = dr
cu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	gv = Fn17663(m, 8628021, ds)
	b = m.M
	a = m.StepsLeft
	if gv == 0 {
		goto cv
	}
	dt = aX + 20
	du = *(*int32)(unsafe.Add(b, uint32(dt)))
	if du != 0 {
		aX = dt
		ds = du
		goto cu
	}
D:
	aY = 0
cw:
	if aY != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = 0
	aZ = e
	goto b4
cv:
	aY = aX
	goto cw
cx:
	dv = 102
	m.StepsLeft = a - 1
	gw = Fn8012(m, aY, c+8)
	b = m.M
	a = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw == 0 {
		i = dv
		goto d
	}
	gy = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if gy == 1 {
		i = dv
		goto d
	}
	goto cy
T:
	m.StepsLeft = a - 1
	m.T0[dA].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	goto U
S:
	dC = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if dC != 0 {
		goto cz
	}
	gL = *(*int32)(unsafe.Add(b, uint32(d)+24))
	dD = gL - 1
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = dD
	a0 = *(*int32)(unsafe.Add(b, uint32(d)+32))
	gM = *(*int32)(unsafe.Add(b, uint32(d)+20))
	I = *(*int32)(unsafe.Add(b, uint32(gM+dD<<2)))
	if uint32(a0) <= uint32(I) {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	J = a0 - I
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a1 - J
	a2 = 1
	dE = (a1 - a2) & 15
	if J&a2 == 0 {
		a4 = J
		a5 = dE
		goto F
	}
	a3 = 1
	dF = J - a3
	if a1&15 != a3 {
		a4 = dF
		a5 = dE - a3
		goto F
	}
	gN = *(*int32)(unsafe.Add(b, uint32(d)+4))
	gO = *(*int32)(unsafe.Add(b, uint32(gN)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = gO
	a4 = dF
	a5 = 15
F:
	if a0 == I+a2 {
		goto E
	}
	dG = a4
	a6 = a5
cA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a6 == 0 {
		goto cB
	}
	a7 = a6 - 1
cC:
	if a7 != 0 {
		goto cD
	}
	gR = *(*int32)(unsafe.Add(b, uint32(d)+4))
	gS = *(*int32)(unsafe.Add(b, uint32(gR)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = gS
	dH = 15
cE:
	dI = dG - 2
	if dI != 0 {
		dG = dI
		a6 = dH
		goto cA
	}
E:
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = I
	goto j
cz:
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = dC - 1
	goto j
cB:
	gP = *(*int32)(unsafe.Add(b, uint32(d)+4))
	gQ = *(*int32)(unsafe.Add(b, uint32(gP)+320))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = gQ
	a7 = 15
	goto cC
cD:
	dH = a7 - 1
	goto cE
}
func Fn8502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, aJ, F, j, k, aK, G, aL, H, aM, aN, aO, aP, aQ, q int32
	var aR, l, g, I, r, aS, J, K, aT, aU, aV, aW, aX, aY, n, e int32
	var aZ, a0, a1, L, N, a2, a3, O, a4, a5, a6, P, a7, a8, a9, Q int32
	var ba, bb, bc, bd, s, be, R, bf, bg, S, T, t, bh, i, bi, U int32
	var V, bj, bk, bl, bm, bn, bo, bp, W, bq, X, br, f, h, bs, bt int32
	var bu, Y, Z, bv, bw, bx, by, bz, bA, bB, aa, bC, ab, ac, bD, bE int32
	var ad, bF, ae, bG, af, ag, ah, bH, bI, bJ, bK, bL, u, ai, aj, bM int32
	var bN, bO, ak, bP, bQ, bR, al, bS, am, bT, bU, bV, bW, an, bX, bY int32
	var ao, bZ, b0, ap, aq, b1, b2, b3, ar, b4, b5, b6, as, b7, at, b8 int32
	var b9, ca, cb, au, cc, cd, av, ce, cf, v, cg, ch, ci, w, cj, ck int32
	var cl, x, aw, ax, cm, cn, y, co, ay, cp, cq, az, cr, cs, z, ct int32
	var aA, cu, A, cv, aB, o, cw, cx, cy, aC, cz, B, aD, C, cA, cB int32
	var cC, aE, cD, D, cE, cF, cG, cH, cI, aF, aG, cJ, aH, cK, cL, aI int32
	var cM, cN, c int32
	var p int64
	_, _ = a0, bc
	E = m.G0
	d = E + -64
	m.G0 = d
	if l5 == -1 {
		goto r
	}
	F = base.B2i32(l5 != 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	j = F
s:
	if l1 == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2|aP != 0 {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aR != 2 {
		goto v
	}
	l = q
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if g == l {
		goto w
	}
	r = l
x:
	if g == 0 {
		n = r
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aS != 0 {
		n = r
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+72))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = J - K
	if K < J {
		n = r
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+60))
	m.StepsLeft = b - 1
	Fn11710(m, aT, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+68))
	m.StepsLeft = b - 1
	Fn11461(m, aV)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, g, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = aY
e:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = e
	if l1 == e {
		x = n
		goto y
	}
	if n != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if L == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	N = Fn11707(m, L, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = N
	if N == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = a3
D:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ch & 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ci&64 == 0 {
		aw = v
		goto E
	}
	w = 0
	m.StepsLeft = b - 1
	cj = Fn8506(m, l0, w, w, w)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj <= 0 {
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = cl
y:
	if x == 0 {
		c = e
		goto b
	}
	aw = x
E:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if base.B2i32(16 < uint32(ax))|base.B2i32(int32(1)<<(uint(ax)%32)&65794 == 0) != 0 {
		goto G
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if cm&1 != 0 {
		goto h
	}
	if l0 == 0 {
		goto H
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = cn
I:
	if y == 0 {
		goto J
	}
	co = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ay = co & 983047
K:
	if ay != 65538 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8601004)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	az = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 170, az, az)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	c = e
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return c
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = aJ
	goto s
G:
	m.StepsLeft = b - 1
	Fn6608(m, 8860683)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8601004)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aI = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 134, aI, aI)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	c = e
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	v = l1
	goto D
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = e
	goto b
i:
	be = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if be != 0 {
		f = s
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R != 0 {
		goto L
	}
	S = 8807104
M:
	T = 0
	m.StepsLeft = b - 1
	t = Fn8812(m, T, 2, S, 8986334, 4006, 4007, 4008)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if t == 0 {
		c = T
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if i == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bi != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+72))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = U - V
	if V < U {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+60))
	m.StepsLeft = b - 1
	Fn11710(m, bj, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)+68))
	m.StepsLeft = b - 1
	Fn11461(m, bl)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, i, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = t
	bo = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if bo != 0 {
		f = t
		goto j
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	W = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, W, 8601004)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 134, X, X)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = W
	goto b
v:
	if q == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if O != 0 {
		goto N
	}
	P = q
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	Fn11712(m, a7, a8, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = Q
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ba == Q {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	bc = Fn8498(m, l0)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
k:
	s = l1
	goto i
t:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto P
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2|aN != 0 {
		l = k
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aO == 2 {
		l = k
		goto d
	}
	s = k
	goto i
P:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, G, 8601004)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	H = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 131, H, H)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		c = G
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = aQ
	goto d
w:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	r = I
	goto x
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	a0 = Fn8498(m, l0)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	goto A
N:
	m.StepsLeft = b - 1
	a4 = m.T0[O].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
		P = a6
		goto O
	}
	c = 0
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if h != f {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if bA != 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+76))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if aa == 0 {
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)+108))
	ab = bC
T:
	m.StepsLeft = b - 1
	ac = m.T0[bB].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ac
	if ac != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, ad, 8601004)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 134, ae, ae)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	c = ad
	goto b
L:
	m.StepsLeft = b - 1
	bf = Fn6530(m, R)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	S = bf
	goto M
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bs == 0 {
		goto U
	}
V:
	if h == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bu != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+72))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = Y - Z
	if Z < Y {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	Fn11710(m, bv, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	Fn11461(m, bx)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, h, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = f
	goto R
U:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+72))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = bt + 1
	goto V
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if af&256 == 0 {
		goto m
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = af
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah != 0 {
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E + -4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d))) = 8628476
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	bK = Fn6712(m, bI, bJ, d)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		c = ag
		goto b
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if ap == 0 {
		goto Z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l3 != 0 {
		goto aa
	}
	au = 0
ab:
	if l4 != 0 {
		goto ac
	}
	av = 0
ad:
	m.StepsLeft = b - 1
	ce = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b9, l3, au, l4, av, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	c = ce
	goto b
S:
	ab = 0
	goto T
W:
	bH = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	if bH == 0 {
		goto m
	}
	goto X
Y:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+80))
	if ai == 0 {
		goto ae
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l3 != 0 {
		goto af
	}
	an = 0
ag:
	if l4 != 0 {
		goto ah
	}
	ao = 0
ai:
	m.StepsLeft = b - 1
	bZ = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bU, l3, an, l4, ao, 0)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	c = bZ
	goto b
ae:
	if l3 != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)+148))
	if aj == 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l4 != 0 {
		goto aj
	}
	ak = 0
ak:
	m.StepsLeft = b - 1
	bP = m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bM, 0, l4, ak, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = bP
	goto b
n:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, al, 8601004)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 134, am, am)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	c = al
	goto b
aj:
	m.StepsLeft = b - 1
	bN = Fn8533(m, l0)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ak = bN
	goto ak
af:
	m.StepsLeft = b - 1
	bV = Fn8541(m, l0)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	an = bV
	goto ag
ah:
	m.StepsLeft = b - 1
	bX = Fn8533(m, l0)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ao = bX
	goto ai
Z:
	if l3 != 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)+152))
	if aq == 0 {
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l4 != 0 {
		goto al
	}
	ar = 0
am:
	m.StepsLeft = b - 1
	b4 = m.T0[aq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b1, 0, l4, ar, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = b4
	goto b
o:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, as, 8601004)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 134, at, at)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	c = as
	goto b
al:
	m.StepsLeft = b - 1
	b2 = Fn8533(m, l0)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ar = b2
	goto am
aa:
	m.StepsLeft = b - 1
	ca = Fn8541(m, l0)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	au = ca
	goto ab
ac:
	m.StepsLeft = b - 1
	cc = Fn8533(m, l0)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	av = cc
	goto ad
h:
	if l0 == 0 {
		goto an
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = cs
ao:
	if z == 0 {
		goto ap
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aA = ct
aq:
	if aA&16 != 0 {
		goto c
	}
	if l0 == 0 {
		goto ar
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = cu
as:
	if A == 0 {
		goto at
	}
	cv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aB = cv & 983047
au:
	switch aB {
	case 0, 1:
		goto c
	case 2:
		goto p
	case 3, 4:
		goto av
	case 5:
		goto aw
	default:
		c = e
		goto b
	}
H:
	y = 0
	goto I
J:
	ay = 0
	goto K
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == 0 {
		goto ax
	}
q:
	cF = *(*int32)(unsafe.Add(a, uint32(D)+24))
	m.StepsLeft = b - 1
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l3, l4, j)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		c = e
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = cI
ay:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aG
	cJ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cJ - aH
	c = aH
	goto b
an:
	z = 0
	goto ao
ap:
	aA = 0
	goto aq
aw:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aD
	if l4 == aD {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn8533(m, l0)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if uint32(C-17) <= 4294967279 {
		goto az
	}
	if C == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+32, l4, C)
	goto c
p:
	m.StepsLeft = b - 1
	o = Fn8533(m, l0)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if 17 <= uint32(o) {
		goto aA
	}
	B = 0
	if base.B2i32(l4 == B)|base.B2i32(o == B) == B {
		goto aB
	}
aC:
	if o == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+32, l0+16, o)
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto p
ar:
	A = 0
	goto as
at:
	aB = 0
	goto au
aA:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8601004)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aC = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 194, aC, aC)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	c = e
	goto b
aB:
	base.MemoryCopy(m, l0+16, l4, o)
	goto aC
az:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8601004)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aE = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 194, aE, aE)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	c = e
	goto b
ax:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if cE&32 == 0 {
		aF = D
		goto ay
	}
	goto q
	goto q
}
func Fn9320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ag, ah, F, ai, bl, bm, aj, bn, d, q, ak, r, bo, al, bp int32
	var bq, am, br, b, an, bs, bt, bu, ao, s, t, u, G, bv, bw, bx int32
	var H, ap, aq, I, i, j, f, ar, n, as, by, at, J, bz, K, au int32
	var bA, bB, L, v, bC, av, bD, bE, bF, bG, aw, ax, ay, w, az, aA int32
	var bH, bI, bJ, aB, o, aC, aD, bK, aE, N, bL, aF, bM, aG, bN, O int32
	var P, aH, bO, aI, bP, bQ, bR, bS, Q, aJ, aK, bT, l int32
	var aL, bU, bV, bW, bX, aM, aN, bY, bZ, g, b0, R, e, b1, S, aO int64
	var aP, x, aQ, aR, y, aS, z, aT, aU, A, aV, aW, aX, aY, aZ, T int64
	var B, a0, a1, C, D, U, V, a2, a3, W, a4, a5, a6, a7, a8, b2 int64
	var b3, a9, ba, b4, b5, b6, b7, b8, b9, bb, ca, E, cb, X, cc, cd int64
	var ce, cf, Y, bc, cg, bd, p, ch, ci, cj, ck, cl, cm, be, h, Z int64
	var aa, ab, ac, ad, ae, af, bf, cn, bg, co, cp, bh, cq, bi, cr, cs int64
	var bj, bk, ct, cu, cv, cw, cx, cy, cz, cA int64
	k = 0
	aL = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ag == k {
		l = k
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	F = 0
	if base.B2i32(ah == F)|base.B2i32(uint32(l5) < 16)|(base.B2i32(l4 == F)|base.B2i32(l1 == F)) != 0 {
		l = k
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ai&4 == 0 {
		l = k
		goto b
	}
	if 16777217 <= uint32(l5) {
		goto e
	}
	d = l0 + 388
	q = l0 + 32
	ak = 1
	r = int32(uint32(ai)>>(uint(ak)%32)) & ak
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if bo != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if am != 0 {
		aK = am
		goto d
	}
	br = m.G0
	b = br - 32
	m.G0 = b
	if uint32(l5) < 16 {
		goto g
	}
	bU = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bV
	an = b + 16
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	m.T0[bt].(func(*base.Module, int32, int32, int32))(m, an, an, bs)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l5&15 != 0 {
		goto h
	}
	ao = l5
i:
	if r != 0 {
		goto j
	}
	s = ao
k:
	if 16 <= uint32(s) {
		goto l
	}
	i = l1
	j = l4
	f = s
	a7 = aL
	a8 = aL
m:
	if r != 0 {
		goto n
	}
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	E = 16
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	X = 24
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	Y = 8
	bc = 32
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	bd = 1
	p = bb<<63 | int64(uint64(base.I64_extend_i32_u(aw)|(ca<<(uint(E)%64)|cb<<(uint(X)%64)|(cc|(cd<<(uint(E)%64)|ce<<(uint(X)%64)|cf<<(uint(Y)%64)))<<(uint(bc)%64)|cg<<(uint(Y)%64)))>>(uint(bd)%64))
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	be = int64(uint64(ch<<40|(ci|(base.I64_extend_i32_u(ax<<24)|cj<<(uint(E)%64)))<<(uint(bc)%64)|ck<<(uint(X)%64)|cl<<(uint(E)%64)|cm<<(uint(Y)%64)|bb) >> (uint(bd) % 64))
	ay = 1
	if aw&ay != 0 {
		goto o
	}
	h = be
p:
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	bf = h<<(uint(Z)%64) | h&aa<<(uint(ab)%64) | (h&ac<<(uint(ad)%64) | h&ae<<(uint(af)%64)) | (int64(uint64(h)>>(uint(af)%64))&ae | int64(uint64(h)>>(uint(ad)%64))&ac | (int64(uint64(h)>>(uint(ab)%64))&aa | int64(uint64(h)>>(uint(Z)%64))))
	cn = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf ^ cn
	w = base.I32_wrap_i64(p)
	az = 8
	aA = 24
	bg = int64(uint64(p)>>(uint(ab)%64))&aa | (int64(uint64(p)>>(uint(af)%64))&ae | (int64(uint64(p)>>(uint(ad)%64))&ac | int64(uint64(p)>>(uint(Z)%64)))) | base.I64_extend_i32_u(w<<(uint(az)%32)&16711680|w<<(uint(aA)%32)|int32(uint32(w)>>(uint(az)%32))&65280|int32(uint32(w)>>(uint(aA)%32)))<<32
	co = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg ^ co
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	m.T0[bI].(func(*base.Module, int32, int32, int32))(m, b, b, bH)
	a = m.M
	c = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = cp ^ bf
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	cq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bi = cq ^ bg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi
	if f != 0 {
		goto q
	}
	bj = bh
	bk = bi
r:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bj ^ ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk ^ cu
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	m.T0[bR].(func(*base.Module, int32, int32, int32))(m, b, b, bQ)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = cv ^ cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx ^ cy
	Q = i
s:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = cA
t:
	aJ = 0
u:
	m.G0 = b + 32
	if aJ == 0 {
		goto c
	}
	l = k
b:
	m.StepsLeft = c
	return l
e:
	m.StepsLeft = c - 1
	Fn11702(m)
	a = m.M
	c = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn11703(m, 8986334, 0, 8533098)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aj = 0
	m.StepsLeft = c - 1
	Fn11704(m, 57, 148, aj, aj)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn == 0 {
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	l = 1
	goto b
d:
	m.StepsLeft = c - 1
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l4, l1, l5, ag, ah, q, r)
	a = m.M
	c = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if al != 0 {
		aK = al
		goto d
	}
	m.StepsLeft = c - 1
	bp = Fn8968(m, d, q, l4, l1, l5, r)
	a = m.M
	c = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto c
	}
	l = k
	goto b
g:
	aJ = -1
	goto u
h:
	ao = l5 - 16
	goto i
j:
	s = l5
	goto k
l:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	t = l1
	u = l4
	G = s
	aM = bW
	aN = bX
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bY = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY ^ aN
	bZ = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ ^ aM
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	m.T0[bw].(func(*base.Module, int32, int32, int32))(m, b, b, bv)
	a = m.M
	c = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b0 = *(*int64)(unsafe.Add(a, uint32(b)))
	R = g ^ b0
	*(*int64)(unsafe.Add(a, uint32(t))) = R
	e = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	S = e ^ b1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	if G == 16 {
		goto t
	}
	aO = 56
	aP = g << (uint(aO) % 64)
	x = 65280
	aQ = 40
	aR = aP | g&x<<(uint(aQ)%64)
	y = 16711680
	aS = 24
	z = 4278190080
	aT = 8
	aU = int64(uint64(g) >> (uint(aO) % 64))
	A = aR | (g&y<<(uint(aS)%64) | g&z<<(uint(aT)%64)) | (int64(uint64(g)>>(uint(aT)%64))&z | int64(uint64(g)>>(uint(aS)%64))&y | (aU | int64(uint64(g)>>(uint(aQ)%64))&x))
	aV = int64(uint64(A) >> 25)
	aW = int64(uint64(A) >> 9)
	aX = int64(uint64(aP) >> 57)
	if e&72057594037927936 == 0 {
		goto w
	}
	aY = aX ^ 225
x:
	aZ = aV&y | aW&z | (aV&255|(aW&x|(A<<7&y|A<<23&z)))<<32 | int64(uint64(aR)>>41)&x | aY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	T = 56
	B = 65280
	a0 = 40
	a1 = e<<(uint(T)%64) | e&B<<(uint(a0)%64)
	C = 16711680
	D = 24
	U = 4278190080
	V = 8
	a2 = a1 | (e&C<<(uint(D)%64) | e&U<<(uint(V)%64)) | (int64(uint64(e)>>(uint(V)%64))&U | int64(uint64(e)>>(uint(D)%64))&C | (int64(uint64(e)>>(uint(a0)%64))&B | int64(uint64(e)>>(uint(T)%64))))
	a3 = int64(uint64(a2) >> 1)
	W = a3 | aU<<63
	a4 = int64(uint64(W) >> (uint(D) % 64))
	a5 = int64(uint64(W) >> (uint(V) % 64))
	a6 = a4&C | a5&U | (a4&255|(a5&B|(a2<<7&C|a3<<(uint(D)%64))))<<32 | int64(uint64(a1)>>41)&B | int64(uint64(W)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	H = 16
	ap = u + H
	aq = t + H
	I = G - H
	if 15 < uint32(I) {
		t = aq
		u = ap
		G = I
		aM = a6
		aN = aZ
		goto v
	}
	i = aq
	j = ap
	f = I
	a7 = R
	a8 = S
	goto m
w:
	aY = aX
	goto x
n:
	if f != 0 {
		goto y
	}
	a9 = a7
	ba = a8
z:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9 ^ b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba ^ b5
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = c - 1
	m.T0[bF].(func(*base.Module, int32, int32, int32))(m, b, b, bE)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6 ^ b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8 ^ b9
	Q = i - 16
	goto s
y:
	ar = 0
	if f != 1 {
		goto A
	}
	v = ar
B:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(v+j))))
	av = v + b
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*uint8)(unsafe.Add(a, uint32(i+v))) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bC)
C:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)))
	a9 = b3
	ba = b2
	goto z
A:
	n = ar
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	as = n + j
	by = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = i + n
	J = n + b
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(by)
	K = 1
	au = J + K
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(as+K))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(at+K))) = uint8(bA)
	L = n + 2
	if f&14 != L {
		n = L
		goto D
	}
	if f&1 == 0 {
		goto C
	}
	v = L
	goto B
o:
	h = be&72057594037927935 | base.I64_extend_i32_u(int32(uint32(ax&254)>>(uint(ay)%32))^225)<<56
	goto p
q:
	aB = 0
	if f != 1 {
		goto E
	}
	P = aB
F:
	aH = P + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j+aH))))
	aI = P + b
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(i+aH))) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bO)
G:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(b)))
	bj = cs
	bk = cr
	goto r
E:
	o = aB
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = o + j
	aD = 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aC+aD))))
	aE = i + o
	N = o + b
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(aE+aD))) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bK)
	aF = 17
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aC+aF))))
	aG = N + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(aE+aF))) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bM)
	O = o + 2
	if f&14 != O {
		o = O
		goto H
	}
	if f&1 == 0 {
		goto G
	}
	P = O
	goto F
}
func Fn10076(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a9, c, ba, bb, ac, q, r, bc, bd, be, bf, f, bg, bh, y int32
	var bi, ad, s, z, ae, af, ag, ah, bj, d, bk, i, t, bl, bm, u int32
	var bn, bo, bp, A, ai, aj, bq, br, bs, bt, bu, B, ak, al, am, C int32
	var D, v, E, n, F, G, H, an, bv, ao, ap, aq, ar, as, at, au int32
	var av, I, aw, ax, bw, bx, by, ay, az, J, aA, aB, aC, aD, K, aE int32
	var aF, bz, L, N, O, o, P, Q, aG, aH, bA, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, R, aQ, aR, bB, bC, bD, aS, aT, S, aU, aV, aW, aX int32
	var T, aY, aZ, bE, U, a0, bF, bG, bH, bI, bJ, bK, V, a1, k, w int32
	var W, a2, a3, X, Y, a4, a5, bL, bM, a6, bN, bO, bP, a7, bQ, bR int32
	var bS, x, bT, p, bU, bV, a8, g, h, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, l int32
	var b7, b8, b9, ca, cb, cc, cd, ce, j, cf, cg, ch, ci, cj, ck, cl int64
	var cm, Z, aa, ab, cn, co, cp, cq, cr, cs, ct, cu int64
	e = 0
	a9 = m.G0
	c = a9 + -64
	m.G0 = c
	if l0 == e {
		l = e
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ba != 0 {
		l = e
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bb != 0 {
		l = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q != 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	m.StepsLeft = b - 1
	be = Fn8487(m, bc, c, 64, bd)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		l = e
		goto c
	}
h:
	m.StepsLeft = b - 1
	f = Fn8399(m)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if f == 0 {
		l = e
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	m.StepsLeft = b - 1
	y = Fn11706(m, bh, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if y != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6378(m, c, 64)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8400(m, f)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
j:
	m.StepsLeft = b - 1
	Fn10064(m, l0)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	l = 0
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return l
g:
	b7 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ca
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cb = *(*int64)(unsafe.Add(a, uint32(r)+24))
	cc = *(*int64)(unsafe.Add(a, uint32(r)+16))
	cd = *(*int64)(unsafe.Add(a, uint32(r)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ce
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cc
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cb
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l0 + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 56
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(s)+40))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = j
	ae = 9
	af = z << (uint(ae) % 32)
	ag = y + af
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	ah = ag + z*z<<(uint(ae)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ah + af
	bj = m.G0
	d = bj - 528
	m.G0 = d
	bk = *(*int32)(unsafe.Add(a, uint32(s)+32))
	i = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ad)
	cf = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ci
	t = 1
	m.StepsLeft = b - 1
	bl = Fn10077(m, d - -64, d+16, 33, f, l0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		g = t
		h = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cj = *(*int64)(unsafe.Add(a, uint32(d)+88))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(u))) = cm
	m.StepsLeft = b - 1
	bn = Fn10074(m, f, l0)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		g = t
		h = e
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bk == 1454 {
		goto k
	}
	A = 5359
l:
	ai = d + 15
	aj = d + 96
	m.StepsLeft = b - 1
	bq = Fn10080(m, bp, A, ai, aj, i, f, l0)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		g = t
		h = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	bt = Fn10080(m, bs, A, ai, aj, i, f, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		g = t
		h = e
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < i {
		goto m
	}
n:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	bJ = Fn8406(m, f, bI, 0)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto d
	}
	V = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 0
	k = a1
	w = d + 128
	W = a1
	Z = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = k + 12
	aa = int64(*(*uint16)(unsafe.Add(a, uint32(W+V))))
	if k <= 51 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = aa<<(uint(base.I64_extend_i32_u(k))%64) | Z
	a3 = w + 8
	if a2 == 64 {
		goto r
	}
	X = a3
	ab = int64(uint64(aa) >> (uint(base.I64_extend_i32_u(64-k)) % 64))
	Y = k - 52
e:
	a4 = 2
	a5 = W + a4
	if uint32(a5-a4) < 510 {
		k = Y
		w = X
		W = a5
		Z = ab
		goto p
	}
	m.StepsLeft = b - 1
	bL = Fn8407(m, f, d+128, 384)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto d
	}
	a6 = V + 512
	if uint32(a6) < uint32(B+bG<<9) {
		V = a6
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	bO = Fn8407(m, f, bN, 32)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto s
	}
d:
	g = 1
	h = e
b:
	m.StepsLeft = b - 1
	Fn6378(m, d+16, 33)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6378(m, d - -64, 64)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
f:
	m.G0 = d + 528
	m.StepsLeft = b - 1
	Fn6378(m, c, 64)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8400(m, f)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	l = 1
	goto c
k:
	A = 5358
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	am = i << 9
	C = i
	D = al + am
	v = B
	E = al
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	F = 10841936
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = n + v
	H = 2
	an = G + H
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ao = n + ak
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+H))))
	aq = n + E
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(aq+H))))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	au = bv + (ap*ar + as*at)
	av = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(au)*5039)>>24))*62207 + au
	I = base.I32_extend16_s(av - 3329)
	aw = 0
	if aw < I {
		goto w
	}
	ax = aw
x:
	bw = int32(uint32(I)>>15)&av | ax
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(bw)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	ay = ap * as
	az = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ay)*5039)>>24))*62207 + ay
	J = base.I32_extend16_s(az - 3329)
	aA = 0
	if aA < J {
		goto y
	}
	aB = aA
z:
	aC = bx + ar*at + by*((int32(uint32(J)>>15)&az|aB)&65535)
	aD = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aC)*5039)>>24))*62207 + aC
	K = base.I32_extend16_s(aD - 3329)
	aE = 0
	if aE < K {
		goto A
	}
	aF = aE
B:
	bz = int32(uint32(K)>>15)&aD | aF
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(bz)
	if uint32(n) < 508 {
		n = n + 4
		F = F + 2
		goto v
	}
	if base.B2i32(i == 1) == 0 {
		goto C
	}
D:
	U = 512
	a0 = 1
	if a0 < C {
		C = C - a0
		D = D + U
		v = v + U
		E = E + U
		goto u
	}
	goto n
w:
	ax = I
	goto x
y:
	aB = J
	goto z
A:
	aF = K
	goto B
C:
	L = ak
	N = D
	O = i
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 0
	P = 10841936
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = o + v
	aG = 2
	aH = Q + aG
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	aI = o + L
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+514))))
	aK = o + N
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aK+aG))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aI+512))))
	aO = bA + (aJ*aL + aM*aN)
	aP = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aO)*5039)>>24))*62207 + aO
	R = base.I32_extend16_s(aP - 3329)
	aQ = 0
	if aQ < R {
		goto G
	}
	aR = aQ
H:
	bB = int32(uint32(R)>>15)&aP | aR
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(bB)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	aS = aJ * aM
	aT = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aS)*5039)>>24))*62207 + aS
	S = base.I32_extend16_s(aT - 3329)
	aU = 0
	if aU < S {
		goto I
	}
	aV = aU
J:
	aW = bC + aL*aN + bD*((int32(uint32(S)>>15)&aT|aV)&65535)
	aX = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aW)*5039)>>24))*62207 + aW
	T = base.I32_extend16_s(aX - 3329)
	aY = 0
	if aY < T {
		goto K
	}
	aZ = aY
L:
	bE = int32(uint32(T)>>15)&aX | aZ
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(bE)
	if uint32(o) < 508 {
		o = o + 4
		P = P + 2
		goto F
	}
	if 2 < O {
		L = L + 512
		N = N + am
		O = O - 1
		goto E
	}
	goto D
G:
	aR = R
	goto H
I:
	aV = S
	goto J
K:
	aZ = T
	goto L
s:
	a7 = 1
	m.StepsLeft = b - 1
	bQ = Fn8409(m, f, bH, d+524)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		g = a7
		h = e
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+524))
	if bS != 32 {
		g = a7
		h = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cn = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(x))) = cq
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = bT + 32
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bU&8 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn6378(m, p, 32)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = a8
	g = a8
	h = 1
	goto b
q:
	X = w
	ab = aa<<(uint(base.I64_extend_i32_u(k))%64) | Z
	Y = a2
	goto e
r:
	X = a3
	ab = 0
	Y = 0
	goto e
M:
	cr = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(p))) = cu
	g = 0
	h = 1
	goto b
t:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8401087)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	m.StepsLeft = b - 1
	Fn11704(m, 15, 786691, 8402764, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn12003(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, a2, c, ab, ac, a3, n, ad, I, o, s, a4, ae, af, J, K int32
	var ag, ah, a5, a6, ai, t, aj, u, ak, a7, a8, al, a9, L, am, ba int32
	var an, ao, ap, bb, v, p, N, bc, aq, ar, as, bd, w, x, y, z int32
	var A, be, q, d, bf, bg, bh, at, au, O, bi, bj, bk, bl, bm, P int32
	var bn, bo, av, bp, bq, br, bs, bt, bu, bv, bw, aw, Q, bx, B, by int32
	var bz, R, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, S, ax, ay, bQ, C, bR, T, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, az, b0, i, U, b1, aA, aB, b2, b3, D, aC, b4, b5, aD, E int32
	var V, b6, b7, b8, aE, b9, ca, cb, cc, cd, aF, ce, cf, cg, ch, ci int32
	var cj, ck, cl, F, G, aG, aH, aI, aJ, aK, cm, f, cn, aL, W, co int32
	var cp, cq, aM, cr, aN, cs, ct, j, cu, aO, cv, aP, e, cw, cx, cy int32
	var r, aQ, X, cz, Y, cA, aR, aS, cB, cC, cD, cE, cF, cG, cH, g int32
	var cI, aT, cJ, H, aU, aV, k, Z, cK, cL, cM, l, cN, cO, cP, aW int32
	var cQ, cR, cS, cT, cU, cV, aX, cW, cX, cY, cZ, c0, c1, aY, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, aa, db, dc, dd, aZ, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, a0, do, dp, dq, a1, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bp, cf, cs, cO, cS, cU, cY, c0, c4, c6, c8, dl, ds, dy
	h = 0
	a2 = m.G0
	c = a2 - 320
	m.G0 = c
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(ab-3) <= 4294967293 {
		goto q
	}
	n = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ad == 8 {
		goto r
	}
	al = ad
s:
	if al&255 == 6 {
		goto t
	}
	L = 1
	m.StepsLeft = a - 1
	am = Fn690(m, n, L)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if am == 0 {
		goto u
	}
	an = am
v:
	v = 0
	p = an
e:
	N = 1
	if ab == N {
		q = N
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch bc - 2 {
	case 0:
		goto w
	case 1:
		q = N
		goto f
	default:
	}
	aq = 2
	ar = l0 - -64
	m.StepsLeft = a - 1
	as = Fn694(m, ar, aq)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if as == 2 {
		goto x
	}
	q = base.B2i32(as != 0)
f:
	m.StepsLeft = a - 1
	d = Fn11775(m, v, p, 1)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if d == 0 {
		goto y
	}
	m.StepsLeft = a - 1
	bg = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = bg
	at = *(*int32)(unsafe.Add(b, uint32(d)+40))
	au = 0
	m.StepsLeft = a - 1
	O = Fn6783(m, at, au, au)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8671177, 4, O)
	b = m.M
	a = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, O, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, l1, 8453308, at, q)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(b, uint32(d)+40))
	P = 0
	m.StepsLeft = a - 1
	bn = Fn8426(m, bm, P, P, P)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = bn
	av = c + 16
	m.StepsLeft = a - 1
	bp = Fn885(m, av, 32, 8408652, c)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8614006, 4, av)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(b, uint32(d)+28))
	m.StepsLeft = a - 1
	Fn11763(m, l1, 8526360, bs, q)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bu = Fn7905(m, d)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn722(m, l1, 8573075, 7, bu)
	b = m.M
	a = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aw = d + 4
	m.StepsLeft = a - 1
	Q = Fn6597(m, aw, 0)
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	B = Fn6520(m, Q)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6468(m, Q)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	R = Fn8450(m, 0, aw)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if R == 0 {
		goto z
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8537683, 12, R)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, R, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8411364, 15, B)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11710(m, B, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	Fn11764(m, l1, 8588446, bG)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(b, uint32(d)+36))
	m.StepsLeft = a - 1
	Fn11764(m, l1, 8552878, bI)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	dG = Fn11765(m, bK)
	b = m.M
	a = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn722(m, l1, 8457857, 16, base.I32_wrap_i64(dG))
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(b, uint32(d)+36))
	m.StepsLeft = a - 1
	dH = Fn11765(m, bN)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn722(m, l1, 8457842, 14, base.I32_wrap_i64(dH))
	b = m.M
	a = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	S = 0
	ax = *(*int32)(unsafe.Add(b, uint32(d)+200))
	if ax == S {
		C = S
		goto j
	}
	ay = *(*int32)(unsafe.Add(b, uint32(ax)+8))
	if ay == 0 {
		C = S
		goto j
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	C = bQ
j:
	if C != 0 {
		goto A
	}
B:
	m.StepsLeft = a - 1
	T = Fn7777(m, d)
	b = m.M
	a = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bT = Fn6530(m, T)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8802361, 15, bT)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bW = Fn6531(m, T)
	b = m.M
	a = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8803499, 15, bW)
	b = m.M
	a = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn722(m, l1, 8821494, 16, T)
	b = m.M
	a = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+312)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+304)) = az
	i = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, _consts[149]))
	if U != 0 {
		goto D
	}
	aB = 10
E:
	if i < aB {
		goto F
	}
	m.StepsLeft = a - 1
	Fn729(m, l1, 8492163, 8, c+304)
	b = m.M
	a = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ci = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+312)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+304)) = ci
	m.StepsLeft = a - 1
	ck = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+296)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+288)) = ck
	F = 0
	G = h
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = *(*int32)(unsafe.Add(b, uint32(d)+56))
	if aG != 0 {
		goto H
	}
	aK = 0
I:
	if F < aK {
		goto J
	}
	m.StepsLeft = a - 1
	Fn729(m, l1, 8480429, 10, c+304)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if 0 < G {
		goto K
	}
	m.StepsLeft = a - 1
	Fn4652(m, c+288)
	b = m.M
	a = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
L:
	if p == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7772(m, d)
	b = m.M
	a = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
c:
	m.G0 = c + 320
	m.StepsLeft = a
	return
w:
	q = 0
	goto f
d:
	m.StepsLeft = a - 1
	Fn673(m, A, z, w, y, x)
	b = m.M
	a = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto c
q:
	ac = 1
	m.StepsLeft = a - 1
	Fn672(m, ac, 2)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 == 0 {
		w = 0
		x = h
		y = h
		z = h
		A = ac
		goto d
	}
a:
	m.StepsLeft = a
	return
u:
	ao = 0
	ap = *(*int32)(unsafe.Add(b, _consts[150]))
	if ap == ao {
		goto M
	}
	bb = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	w = bb + 16
	x = n
	y = 0
	z = L
	A = 5
	goto d
r:
	I = *(*int32)(unsafe.Add(b, uint32(n)))
	o = *(*int32)(unsafe.Add(b, _consts[150]))
	if o == 0 {
		v = I
		p = h
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(I)+16))
	if s == o {
		v = I
		p = h
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(o)+16)))
	if a4&1 != 0 {
		goto N
	}
	ai = s
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	aj = base.B2i32(t == o)
	if t == o {
		u = aj
		goto g
	}
	if t != 0 {
		ai = t
		goto O
	}
	u = aj
g:
	ak = u
P:
	if ak != 0 {
		goto Q
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	al = a8
	goto s
N:
	ae = *(*int32)(unsafe.Add(b, uint32(s)+272))
	if ae == 0 {
		goto R
	}
	af = ae + 1
	J = 0
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = af - 1
	ag = 0
	ah = base.B2i32(K != ag)
	if K == ag {
		u = ah
		goto g
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(s)+288))
	a6 = *(*int32)(unsafe.Add(b, uint32(a5+J)))
	if a6 != o {
		af = K
		J = J + 4
		goto S
	}
	u = ah
	goto g
R:
	ak = 0
	goto P
Q:
	a7 = *(*int32)(unsafe.Add(b, uint32(n)))
	v = a7
	p = h
	goto e
t:
	a9 = *(*int32)(unsafe.Add(b, uint32(n)))
	an = a9
	goto v
M:
	w = ao
	x = n
	y = 34
	z = L
	A = 9
	goto d
x:
	w = 0
	x = ar
	y = aq
	z = 2
	A = 9
	goto d
y:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
k:
	dD = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn4570(m, dD)
	b = m.M
	a = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if p != 0 {
		goto T
	}
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
b:
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto k
z:
	m.StepsLeft = a - 1
	Fn11710(m, B, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
A:
	m.StepsLeft = a - 1
	Fn727(m, l1, 8500450, 5, C)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto B
D:
	if U == 0 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(U)))
	aA = b1
V:
	aB = aA + 10
	goto E
U:
	aA = -1
	goto V
F:
	m.StepsLeft = a - 1
	b2 = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = b2
	D = c + 16
	aC = 0
	if aC <= i {
		goto W
	}
	aD = 0
X:
	E = aD
Y:
	V = *(*int32)(unsafe.Add(b, uint32(E)))
	m.StepsLeft = a - 1
	b6 = Fn7886(m, d, V, 0)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn731(m, D, aC, base.B2i32(b6 != 0))
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aE = 1
	m.StepsLeft = a - 1
	b9 = Fn7886(m, d, V, aE)
	b = m.M
	a = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn731(m, D, aE, base.B2i32(b9 != 0))
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if q != 0 {
		goto Z
	}
	cd = *(*int32)(unsafe.Add(b, uint32(E)+16))
	aF = cd
aa:
	m.StepsLeft = a - 1
	Fn733(m, D, 2, aF)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cf = Fn4558(m, az, V, D)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	i = i + 1
	goto C
W:
	if !(uint32(i) <= 9) {
		b4 = *(*int32)(unsafe.Add(b, _consts[149]))
		m.StepsLeft = a - 1
		b5 = Fn6236(m, b4, i-10)
		b = m.M
		a = m.StepsLeft
		aD = b5
		goto X
	}
	E = i*28 + 12994944
	goto Y
Z:
	cc = *(*int32)(unsafe.Add(b, uint32(E)+20))
	aF = cc
	goto aa
h:
	m.StepsLeft = a - 1
	Fn4652(m, c+304)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4652(m, c+288)
	b = m.M
	a = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto k
m:
	m.StepsLeft = a - 1
	dy = Fn6285(m, e)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto h
H:
	m.StepsLeft = a - 1
	aH = Fn6235(m, aG)
	b = m.M
	a = m.StepsLeft
	aI = 0
	if aI < aH {
		goto ab
	}
	aJ = aI
ac:
	aK = aJ
	goto I
ab:
	aJ = aH
	goto ac
J:
	cm = *(*int32)(unsafe.Add(b, uint32(d)+56))
	m.StepsLeft = a - 1
	f = Fn7405(m, cm, F)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto ad
	}
	cn = *(*int32)(unsafe.Add(b, uint32(f)))
	aL = cn
ae:
	m.StepsLeft = a - 1
	W = Fn6538(m, aL)
	b = m.M
	a = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if W != 0 {
		goto af
	}
	aM = c + 16
	if f == 0 {
		goto ag
	}
	cr = *(*int32)(unsafe.Add(b, uint32(f)))
	aN = cr
ah:
	m.StepsLeft = a - 1
	cs = Fn6537(m, aM, 255, aN, 1)
	b = m.M
	a = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	j = aM
ai:
	if f == 0 {
		goto aj
	}
	cu = *(*int32)(unsafe.Add(b, uint32(f)+4))
	aO = base.B2i32(0 < cu)
ak:
	if aO != 0 {
		goto al
	}
	aP = G
am:
	m.StepsLeft = a - 1
	e = Fn6284(m, 12976932)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if e == 0 {
		goto an
	}
	if W == 85 {
		goto ao
	}
	m.StepsLeft = a - 1
	dh = Fn7538(m, e, f, 0)
	b = m.M
	a = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if 0 < dh {
		goto ap
	}
	if f != 0 {
		goto aq
	}
	a1 = 0
ar:
	m.StepsLeft = a - 1
	Fn11764(m, c+304, j, a1)
	b = m.M
	a = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
n:
	m.StepsLeft = a - 1
	ds = Fn6285(m, e)
	b = m.M
	a = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	F = F + 1
	G = aP
	goto G
ad:
	aL = 0
	goto ae
af:
	m.StepsLeft = a - 1
	cp = Fn6530(m, W)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	j = cp
	goto ai
ag:
	aN = 0
	goto ah
aj:
	aO = 0
	goto ak
al:
	m.StepsLeft = a - 1
	Fn738(m, c+288, j)
	b = m.M
	a = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aP = G + 1
	goto am
an:
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto h
ao:
	cy = m.G0
	r = cy - 16
	m.G0 = r
	aQ = -1
	m.StepsLeft = a - 1
	X = Fn7735(m, f)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if X == 0 {
		aa = aQ
		goto o
	}
	if f != 0 {
		goto as
	}
	Y = 0
at:
	cA = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = cA
	aR = *(*int32)(unsafe.Add(b, uint32(Y)))
	aS = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if aS != 0 {
		goto au
	}
	cF = *(*int32)(unsafe.Add(b, uint32(X)+20))
	m.StepsLeft = a - 1
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, 0, r+12, aR)
	b = m.M
	a = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	g = cG
av:
	if g == 0 {
		goto aw
	}
	aT = 0
	if g == aT {
		goto ax
	}
	cJ = *(*int32)(unsafe.Add(b, uint32(g)))
	H = cJ
ay:
	aU = 0
	if aU < H {
		goto az
	}
	aV = aU
aA:
	k = aT
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != aV {
		goto aC
	}
	m.StepsLeft = a - 1
	Fn6234(m, g, 3451)
	b = m.M
	a = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aa = 0
o:
	m.G0 = r + 16
	if aa != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	db = Fn6299(m, e, 115, 0, c+284)
	b = m.M
	a = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db <= 0 {
		goto m
	}
	m.StepsLeft = a - 1
	dd = Fn17670(m, j)
	b = m.M
	a = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+284))
	de = *(*int32)(unsafe.Add(b, uint32(aZ)+4))
	df = *(*int32)(unsafe.Add(b, uint32(aZ)))
	m.StepsLeft = a - 1
	Fn728(m, c+304, j, dd, de, df)
	b = m.M
	a = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto n
as:
	Y = f + 8
	goto at
au:
	m.StepsLeft = a - 1
	cB = m.T0[aS].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	cD = Fn6630(m, 0, r+12, aR, cB)
	b = m.M
	a = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g = cD
	goto av
aw:
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aa = aQ
	goto o
ax:
	H = -1
	goto ay
az:
	aV = H
	goto aA
aC:
	Z = 0
	if base.B2i32(g == Z)|base.B2i32(k < Z) != 0 {
		l = Z
		goto p
	}
	cK = *(*int32)(unsafe.Add(b, uint32(g)))
	if cK <= k {
		l = 0
		goto p
	}
	cL = *(*int32)(unsafe.Add(b, uint32(g)+4))
	cM = *(*int32)(unsafe.Add(b, uint32(cL+k<<2)))
	l = cM
p:
	cN = *(*int32)(unsafe.Add(b, uint32(l)))
	switch cN - 1 {
	case 0:
		goto aD
	case 1:
		goto aE
	default:
	case 5:
		goto aF
	}
	m.StepsLeft = a - 1
	c6 = Fn7452(m, e, l)
	b = m.M
	a = m.StepsLeft
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
i:
	if k < H-1 {
		goto aG
	}
aH:
	k = k + 1
	goto aB
aF:
	m.StepsLeft = a - 1
	c0 = Fn6300(m, e, 8848382)
	b = m.M
	a = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(b, uint32(l)+4))
	c2 = *(*int32)(unsafe.Add(b, uint32(aY)+8))
	c3 = *(*int32)(unsafe.Add(b, uint32(aY)))
	m.StepsLeft = a - 1
	c4 = Fn6296(m, e, c2, c3)
	b = m.M
	a = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto i
aE:
	m.StepsLeft = a - 1
	cU = Fn6300(m, e, 8848339)
	b = m.M
	a = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	cX = *(*int32)(unsafe.Add(b, uint32(aX)))
	m.StepsLeft = a - 1
	cY = Fn6296(m, e, cW, cX)
	b = m.M
	a = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto i
aD:
	m.StepsLeft = a - 1
	cO = Fn6300(m, e, 8847944)
	b = m.M
	a = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, uint32(l)+4))
	cQ = *(*int32)(unsafe.Add(b, uint32(aW)+8))
	cR = *(*int32)(unsafe.Add(b, uint32(aW)))
	m.StepsLeft = a - 1
	cS = Fn6296(m, e, cQ, cR)
	b = m.M
	a = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto i
aG:
	m.StepsLeft = a - 1
	c8 = Fn6300(m, e, 8945273)
	b = m.M
	a = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aH
ap:
	m.StepsLeft = a - 1
	dj = Fn6299(m, e, 115, 0, c+284)
	b = m.M
	a = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj <= 0 {
		goto aI
	}
	m.StepsLeft = a - 1
	dn = Fn17670(m, j)
	b = m.M
	a = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+284))
	do = *(*int32)(unsafe.Add(b, uint32(a0)+4))
	dp = *(*int32)(unsafe.Add(b, uint32(a0)))
	m.StepsLeft = a - 1
	Fn728(m, c+304, j, dn, do, dp)
	b = m.M
	a = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto n
aI:
	m.StepsLeft = a - 1
	dl = Fn6285(m, e)
	b = m.M
	a = m.StepsLeft
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto h
aq:
	a1 = f + 8
	goto ar
K:
	m.StepsLeft = a - 1
	Fn729(m, l1, 8480440, 18, c+288)
	b = m.M
	a = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto L
T:
	m.StepsLeft = a - 1
	Fn7772(m, d)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn12136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[151])) = p
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	az = bD + 1
	if ay|base.B2i32(uint32(ax) < uint32(az)) == p {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	aA = Fn12110(m, bG, bH)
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
	*(*int32)(unsafe.Add(a, _consts[151])) = 1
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
	bL = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	bM = Fn12114(m, bK, l2, l3, 0, (bJ^-1)<<11&1073741824, l, bL)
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
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, _consts[155]))
	l = bF
	goto l
a:
	m.StepsLeft = b
	return 0
b:
	cL = *(*int32)(unsafe.Add(a, _consts[155]))
	if cL != l {
		goto L
	}
m:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(ay)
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
	Fn4936(m, w)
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
	*(*int32)(unsafe.Add(a, _consts[151])) = ab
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
	aa = Fn4984(m, g&-8+24)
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
	Fn17415(m, aD, 8, 8486979, aD)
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
	cu = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	cv = Fn12114(m, ct, l2, l3, bs, 1073741824, l, cu)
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
	*(*int32)(unsafe.Add(a, _consts[151])) = 1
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
	Fn4471(m, 1, 8898985, c)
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
	r = Fn5001(m, d, 1, h, 24)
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
	D = Fn4996(m, h&-8+24)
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
	Fn4936(m, d)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto c
r:
	m.StepsLeft = b - 1
	s = Fn4996(m, h&-8+24)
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
	Fn17682(m, d)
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
	cp = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	Y = Fn12114(m, co, l2, l3, f, -1073741816, l, cp)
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
	G = Fn4989(m, e, 1, g, 24)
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
	t = Fn4984(m, g&-8+24)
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
	Fn12111(m, l)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn12183(m *base.Module, l0 int32, l1 int32) int32 {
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
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
	if 14 <= ab {
		goto H
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))))
	bV = int32(int64(gr) | int64(aa<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = uint16(bV)
	ay = bV
	ac = ab + 3
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156]))) = ac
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = uint16(az)
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156]))) = az
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b0 + A
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[158]))) = (gw-A)&7 + A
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
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	if b6 == 16 {
		goto K
	}
	if b6 < 8 {
		goto L
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cb + 1
	gS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(cb+gS))) = uint8(gT)
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = uint16(gU)
	gV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	cc = gV - 8
M:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = cc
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
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160])))
	if uint32(dV) <= 1 {
		goto Z
	}
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	if uint32(ia) <= uint32(aj) {
		a4 = aj
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = aj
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
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	dY = ig - dX
	if uint32(u) < uint32(dY) {
		goto ad
	}
	dZ = dY
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = dZ + dX
	a5 = dW
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a5
	v = a5
ag:
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[162])))
	if uint32(ih) < uint32(v) {
		goto ah
	}
ai:
	if a0 != 0 {
		goto aj
	}
	gg = 3
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[158]))) = 8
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
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))))
	bP = int32(int64(gm) | int64(aa<<(uint(ab)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = uint16(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bQ + bR
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(bQ+gn))) = uint8(bP)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bS + bR
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(bS+gp))) = uint8(gq)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
	bU = int32(uint32(aa&65535) >> (uint(16-bT) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = uint16(bU)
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
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(bY+gt))) = uint8(gu)
	goto e
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b7 + b8
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b7+gO))) = uint8(gP)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b9 + b8
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(b9+gQ))) = uint8(gR)
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = uint16(ca)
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
	hZ = Fn2092(m, hY, r, h)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160]))) = 2
	if I != 0 {
		goto aW
	}
aX:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = a1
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160]))) = dV + 1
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))) = v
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
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160])))
	if uint32(d2) <= 1 {
		goto a1
	}
a2:
	io = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d3 = io + ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	if uint32(ip) <= uint32(am) {
		V = d3
		W = am
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = am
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
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[162])))
	if uint32(jk) < uint32(Z) {
		goto a7
	}
a8:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ar = Z - by
	fJ = 65535
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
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
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
	if 14 <= at {
		goto bh
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))))
	fU = int32(int64(jw) | int64(Q<<(uint(at)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = uint16(fU)
	bz = fU
	au = at + 3
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156]))) = au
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
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = uint16(fZ)
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156]))) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f0 + R
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[158]))) = (jB-R)&7 + R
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
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	if f6 == 16 {
		goto bm
	}
	if f6 < 8 {
		goto bn
	}
	gb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = gb + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(gb+jQ))) = uint8(jR)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = uint16(jS)
	jT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	gc = jT - 8
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))) = gc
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160]))) = d2 + 1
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
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	fH = jj - fG
	if uint32(e) < uint32(fH) {
		goto bx
	}
	fI = fH
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161]))) = fI + fG
	Z = fF
	goto a6
bt:
	ir = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, w, ir, e)
	goto bu
bw:
	je = *(*int32)(unsafe.Add(a, uint32(n)+48))
	m.StepsLeft = b - 1
	jf = Fn2092(m, je, w, e)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[162]))) = Z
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
	js = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))))
	fO = int32(int64(js) | int64(Q<<(uint(at)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = uint16(fO)
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fP + fQ
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(fP+jt))) = uint8(fO)
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fR + fQ
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(fR+ju))) = uint8(jv)
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156])))
	fT = int32(uint32(Q&65535) >> (uint(16-fS) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = uint16(fT)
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
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[159]))))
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
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(f7+jM))) = uint8(jN)
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f9 + f8
	jO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(f9+jO))) = uint8(jP)
	ga = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))) = uint16(ga)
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
func Fn12803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	bu = Fn12375(m, p)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bw = Fn2367(m, h+16, 128, 20)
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
	cP = Fn2341(m, h+16, 0)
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
	by = Fn12804(m, h+16, G, aC, l2, aC, l5)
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
	S = C*40 + 11030048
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
	cr = *(*int32)(unsafe.Add(a, _consts[139]))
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
	cv = Fn5512(m, ct, o, cu)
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
	bi = Fn5426(m, l1, D, v)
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
	Fn5405(m, d)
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
	ag = Fn5428(m, l1, cd)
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
	cf = Fn5438(m, Y, ag)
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
	a0 = 11196056
	O = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if O != 37 {
		goto aa
	}
	a1 = 0
ab:
	if 36 < uint32(O) {
		goto ac
	}
	B = O*40 + 11030048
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
	cb = Fn5403(m, l1, P, a2, a3)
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
	aY = Fn5426(m, l1, ae, A)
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
	b0 = Fn5438(m, Y, u)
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
	L = z*40 + 11035744
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if 17 <= uint32(bF) {
		goto as
	}
	aL = L
at:
	m.StepsLeft = b - 1
	i = Fn5420(m, l1, 0, aL, 0)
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
	bI = Fn5438(m, Y, i)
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
		aa = 8617421
		ab = 13198592
		r = 26
		goto n
	default:
	}
	aa = 8596058
	ab = 13198584
	r = 28
n:
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	j = Fn4984(m, r&56+24)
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
	ac = Fn12377(m, p, aR, j)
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
	Fn4936(m, j)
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
	aa = 8806440
	ab = 13198588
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
	N = Fn5423(m, l1)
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
	Fn12406(m, l6, i)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12404(m, l6, i, N)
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
	bX = *(*int32)(unsafe.Add(a, _consts[139]))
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
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 10689688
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
	ch = Fn12804(m, h+16, Q, Z, aj, t, ah&1)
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
	bd = Fn17662(m, T, bc)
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
	cx = *(*int32)(unsafe.Add(a, _consts[139]))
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 10689688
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
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if base.B2i32(at == 0)|base.B2i32(at != bn) != 0 {
		ax = at
		ay = bn
		goto q
	}
	au = o + 1
	av = 8480842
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
	cC = Fn12378(m, p)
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
	cE = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = cE
	w = f
	x = g
	y = az
	goto d
aM:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if base.B2i32(an == 0)|base.B2i32(an != bl) != 0 {
		ar = an
		as = bl
		goto s
	}
	ao = o + 1
	ap = 8480842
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
	bp = Fn12382(m, p, 8480841, 8891307)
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
	bq = Fn12382(m, p, 8604121, 8604098)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = cG
	aA = bq
	goto aU
aR:
	m.StepsLeft = b - 1
	br = Fn12382(m, p, 8595984, 8702540)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, _consts[166]))
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = cI
	aB = br
	goto aS
aJ:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = d
	goto aK
aL:
	m.StepsLeft = b - 1
	cN = Fn5355(m, 0, l1, D, d)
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
func Fn13696(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn14416(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 11684368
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
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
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
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(J&2147483646<<(uint(ai)%32))+uint32(_consts[168]))))
	if uint32(l0) < uint32(bf) {
		goto A
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1|2)+uint32(_consts[168]))))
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
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap&-2)+uint32(_consts[169]))))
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
	be = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[170]))))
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
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(D)%32))+uint32(_consts[171]))))
	F = B + base.B2i32(l0 == 769)&(base.B2i32(E == 596)|base.B2i32(E == 652)|base.B2i32(uint32((E-601)&65535) < uint32(D)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(F<<(uint(D)%32))+uint32(_consts[172]))))
	if l0 == aL {
		goto K
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[173]))))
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
	A = 11660352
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
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[174]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[168]))))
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
	cL = Fn14523(m, l0, l1)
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
	bQ = Fn14523(m, l0, l1)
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
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am&-2)+uint32(_consts[175]))))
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
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[176]))))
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
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(S<<1)+uint32(_consts[177]))))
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
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[178]))))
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
func Fn15431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, h, c, ar, as, bq, br, at, bs, bt, bu, au, bv, d, av, bw int32
	var bx, by, N, bz, O, P, r, Q, bA, R, aw, ax, A, ay, v, B int32
	var az, bB, bC, aA, w, aB, bD, aC, S, aD, bE, bF, aE, C, bG, D int32
	var aF, T, U, E, F, G, bH, i, aG, bI, bJ, q, bK, aH, aI, bL int32
	var V, bM, bN, aJ, aK, bO, bP, aL, bQ, aM, W, bR, bS, f, j, bT int32
	var aN, k, aO, bU, bV, bW, bX, bY, aP, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, aQ, cb, cc, g, e, cd, aR, ce, aS, cf, cg int32
	var ch, ci, aT, cj, x, ck, y, cl, cm, cn, aU, co, cp, aV, aW, cq int32
	var z, s, aX, aY, X, aZ, a0, Y, Z, aa, H, a1, ab, ac, cr, ad int32
	var cs, ct, cu, a2, cv, a3, cw, a4, cx, cy, cz, I, a5, ae, a6, a7 int32
	var af, ag, ah, J, a8, ai, aj, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, ak, cK, a9, ba, bb, cL, cM, cN, bc, bd, cO, cP, be, t, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, K, bf, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, o, l, n, p, al, dd, de, bg int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, bh, dp, bi, dq, dr, ds int32
	var dt, bj, du, bk, am, dv, bl, bm, L int32
	var dw, dx, dy, dz, dA, dB, dC, an, ao, dD, dE, dF, dG, ap, dH, dI int64
	var bn, dJ, bo, bp, dK, dL, aq int64
	_, _, _, _, _, _, _, _, _, _, _ = cy, cE, cG, cM, cU, cW, c1, c7, c9, dj, dl
	u = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(dw)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bq = *(*int32)(unsafe.Add(a, uint32(as)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+24))
	m.StepsLeft = b - 1
	at = m.T0[br].(func(*base.Module, int32, int32) int32)(m, as, h+-24)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if at != 0 {
		E = at
		F = u
		G = u
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	dx = int64(*(*int32)(unsafe.Add(a, uint32(bu)+8)))
	m.StepsLeft = b - 1
	au = Fn15599(m, bt, dx+1, h+-40)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = 0
	if au|base.B2i32(d == av) == av {
		goto r
	}
	N = au
s:
	if N == 0 {
		goto t
	}
u:
	dy = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = dy
	T = N
	U = u
v:
	if T == 0 {
		i = U
		goto g
	}
	E = T
	F = d
	G = U
f:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bH)
	o = E
	l = F
	n = G
	p = l0 + 12
c:
	al = 0
	if base.B2i32(l1 == al)|base.B2i32(n == al) == al {
		goto w
	}
x:
	if l != 0 {
		goto y
	}
z:
	bh = 512
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dp != 0 {
		L = bh
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dq = *(*int32)(unsafe.Add(a, uint32(bi)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	m.StepsLeft = b - 1
	ds = m.T0[dr].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	b = m.StepsLeft
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds&4096 != 0 {
		L = bh
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	du = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(du)+44))
	if bk == 0 {
		L = 4096
		goto h
	}
	m.StepsLeft = b - 1
	am = m.T0[bk].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	b = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if 65536 <= uint32(am) {
		goto A
	}
	bl = am
B:
	if am < 32 {
		goto C
	}
	bm = bl
D:
	L = bm
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = L
	m.G0 = c - -64
	m.StepsLeft = b
	return o
g:
	m.StepsLeft = b - 1
	aG = Fn15546(m, l0, h+-44, -1)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bJ)
	q = l0 + 12
	if aG != 0 {
		o = aG
		l = d
		n = i
		p = q
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if 252 < uint32((bK-4)&255) {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	m.StepsLeft = b - 1
	V = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, aH, 21, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if base.B2i32(V == 0)|base.B2i32(V == 12) != 0 {
		goto k
	}
	o = V
	l = d
	n = i
	p = q
	goto c
a:
	m.StepsLeft = b
	return 0
r:
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	m.StepsLeft = b - 1
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, ar, d, 0, h+-36)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	N = bx
	goto s
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = 0
	O = l0 + 80
	P = base.B2i32(l1 == 0)
	r = u
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = *(*int64)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Q = Fn15600(m, l0, l1, dz, h+-28, h+-32)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if Q != 0 {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aw == -1 {
		goto G
	}
	A = aw
H:
	an = *(*int64)(unsafe.Add(a, uint32(O)))
	if l1|A != 0 {
		goto I
	}
	ao = base.I64_extend_i32_u(R)
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if ao+dD != an {
		v = A
		ap = ao
		goto l
	}
	dE = *(*int64)(unsafe.Add(a, uint32(c)+40))
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	dG = base.I64_div_s(dE-an, dF+8)
	ay = base.I32_wrap_i64(dG)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay
	v = ay
	ap = ao
l:
	if an != ap {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	az = Fn15423(m, l0, B)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if az != 0 {
		E = az
		F = d
		G = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if uint32(B) <= uint32(bC) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = B
m:
	if v == 0 {
		goto i
	}
	aA = P
	w = r
	aB = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA&1 == 0 {
		goto K
	}
L:
	aE = 0
	m.StepsLeft = b - 1
	C = Fn15601(m, l0, O, aE, 1, aE)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if C != 0 {
		goto M
	}
	D = 1
	aF = aB + D
	if aF != v {
		aA = D
		w = w + D
		aB = aF
		goto J
	}
	P = D
	r = v + r
	goto i
t:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bz != 0 {
		goto E
	}
	goto u
F:
	if Q == 101 {
		i = r
		goto g
	}
	E = Q
	F = d
	G = r
	goto f
G:
	dA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	dB = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	dC = base.I64_div_s(dA-base.I64_extend_i32_u(R), dB+8)
	ax = base.I32_wrap_i64(dC)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ax
	A = ax
	goto H
I:
	v = A
	ap = base.I64_extend_i32_u(R)
	goto l
N:
	dH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(O))) = dH
	P = 1
	r = w
	goto i
K:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bD + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if aC != 0 {
		goto O
	}
P:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	Fn15547(m, bE, 0)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto L
O:
	S = aC
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if aD != 0 {
		S = aD
		goto Q
	}
	goto P
M:
	if C == 101 {
		goto N
	}
	if C != 522 {
		T = C
		U = w
		goto v
	}
	i = w
	goto g
e:
	aM = 0
	m.StepsLeft = b - 1
	W = Fn15424(m, l0, base.B2i32(d != aM), aM)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if W|base.B2i32(d == 0) != 0 {
		o = W
		l = d
		n = i
		p = q
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bS == 0 {
		o = W
		l = d
		n = i
		p = q
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	m.StepsLeft = b - 1
	bT = Fn17670(m, d)
	a = m.M
	b = m.StepsLeft
	aN = bT & 1073741823
	if uint32(aN) < 12 {
		g = j
		goto b
	}
	k = d + aN
	aO = k - 12
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aO+2))))
	if bU^27949|(bV^106) != 0 {
		g = j
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k-3))))
	if bW != 57 {
		g = j
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k-9))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[179]))))
	if bY&8 == 0 {
		g = j
		goto b
	}
	aP = 8
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(k-aP))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[179]))))
	if b0&aP == 0 {
		g = j
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k-7))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[179]))))
	if b2&8 == 0 {
		g = j
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(k-6))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[179]))))
	if b4&8 == 0 {
		g = j
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(k-5))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[179]))))
	if b6&8 == 0 {
		g = j
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(k-4))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[179]))))
	if b8&8 == 0 {
		g = j
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k-2))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[179]))))
	if ca&8 == 0 {
		g = j
		goto b
	}
	aQ = 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(k-aQ))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[179]))))
	g = int32(uint32(cc)>>3) & aQ
b:
	if g == 0 {
		goto R
	}
	dI = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	bn = dI << 1
	m.StepsLeft = b - 1
	e = Fn15333(m, bn)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if e == 0 {
		goto S
	}
	aR = base.I32_wrap_i64(bn)
	if aR != 0 {
		goto T
	}
U:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	aS = m.T0[ce].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, d, e, 16385, 0)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aS != 0 {
		K = aS
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+24))
	m.StepsLeft = b - 1
	aT = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, e, h+-8)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if aT != 0 {
		K = aT
		goto j
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	x = Fn15333(m, dJ+6)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if x == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = x + 4
	cl = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	m.StepsLeft = b - 1
	aU = m.T0[cn].(func(*base.Module, int32, int32, int32, int64) int32)(m, e, y, cl, 0)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aU != 0 {
		t = aU
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(y+cp))) = uint8(aV)
	aW = 1
	cq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*uint8)(unsafe.Add(a, uint32(y+cq+aW))) = uint8(aV)
	bo = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if 0 < bo {
		goto W
	}
	ba = aW
X:
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb != 0 {
		goto Y
	}
Z:
	bc = 0
	if ba != 0 {
		t = bc
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bd == 0 {
		t = bc
		goto d
	}
	m.StepsLeft = b - 1
	cO = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, f, d, 0)
	a = m.M
	b = m.StepsLeft
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	t = cO
d:
	cQ = *(*int32)(unsafe.Add(a, _consts[180]))
	if cQ != 0 {
		goto aa
	}
ab:
	cY = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[cY].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	K = t
j:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf != 0 {
		goto ac
	}
ad:
	c3 = *(*int32)(unsafe.Add(a, _consts[180]))
	if c3 != 0 {
		goto ae
	}
af:
	db = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[db].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	o = K
	l = d
	n = i
	p = q
	goto c
k:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bN != 0 {
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aJ == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	m.StepsLeft = b - 1
	aL = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aK, aJ)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aL != 0 {
		o = aL
		l = d
		n = i
		p = q
		goto c
	}
	goto e
R:
	o = 0
	l = d
	n = i
	p = q
	goto c
S:
	o = 7
	l = d
	n = i
	p = q
	goto c
T:
	base.MemoryFill(m, e, int32(0), aR)
	goto U
V:
	K = 7
	goto j
n:
	t = be
	goto d
W:
	z = cg + e
	s = y
	aX = 0
	bp = bo
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if base.B2i32(X == 0)|base.B2i32(X != aZ) != 0 {
		ab = X
		ac = aZ
		goto o
	}
	a0 = 1
	Y = s + a0
	Z = aY + a0
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if H == 0 {
		ab = H
		ac = aa
		goto o
	}
	a1 = 1
	if H == aa {
		Y = Y + a1
		Z = Z + a1
		goto ah
	}
	ab = H
	ac = aa
o:
	if ab-ac != 0 {
		goto ai
	}
	aq = bp
	ak = 1
aj:
	m.StepsLeft = b - 1
	cK = Fn17670(m, s)
	a = m.M
	b = m.StepsLeft
	a9 = s + cK&1073741823 + 1
	if base.I64_extend_i32_s(a9-y) < aq {
		s = a9
		aX = ak
		bp = aq
		goto ag
	}
	ba = base.B2i32(ak == 0)
	goto X
ai:
	cr = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	ad = m.T0[cr].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, s, 0, h+-12)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if ad != 0 {
		t = ad
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ct == 0 {
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	a2 = m.T0[cu].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, s, z, 16385, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if a2 != 0 {
		be = a2
		goto n
	}
	dK = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	m.StepsLeft = b - 1
	a3 = Fn15599(m, z, dK+1, h+-16)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a4 != 0 {
		goto ak
	}
al:
	if a3 != 0 {
		be = a3
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == 0 {
		goto p
	}
	a5 = I - 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(ae == 0)|base.B2i32(ae != a6) != 0 {
		ai = ae
		aj = a6
		goto q
	}
	a7 = 1
	af = I + a7
	ag = d + a7
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if J == 0 {
		ai = J
		aj = ah
		goto q
	}
	a8 = 1
	if J == ah {
		af = af + a8
		ag = ag + a8
		goto am
	}
	ai = J
	aj = ah
q:
	cA = *(*int32)(unsafe.Add(a, _consts[180]))
	if cA != 0 {
		goto an
	}
ao:
	cI = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[cI].(func(*base.Module, int32))(m, a5)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if ai-aj == 0 {
		t = ad
		goto d
	}
p:
	dL = *(*int64)(unsafe.Add(a, uint32(c)+56))
	aq = dL
	ak = aX
	goto aj
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	m.StepsLeft = b - 1
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	goto al
an:
	cB = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, a5)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = 13453036
	cF = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = cF - cC
	cG = 13453072
	cH = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = cH - 1
	goto ao
Y:
	cL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto Z
aa:
	cR = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = 13453036
	cV = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = cV - cS
	cW = 13453072
	cX = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = cX - 1
	goto ab
ac:
	c0 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	m.StepsLeft = b - 1
	c1 = m.T0[c0].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ad
ae:
	c4 = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	c5 = m.T0[c4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = 13453036
	c8 = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = c8 - c5
	c9 = 13453072
	da = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = da - 1
	goto af
w:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn15322(m, 539, 8507510, c)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto x
y:
	bg = l - 4
	df = *(*int32)(unsafe.Add(a, _consts[180]))
	if df != 0 {
		goto ap
	}
aq:
	dn = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[dn].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto z
ap:
	dg = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	dh = m.T0[dg].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = 13453036
	dk = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = dk - dh
	dl = 13453072
	dm = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = dm - 1
	goto aq
A:
	bl = 65536
	goto B
C:
	bm = 512
	goto D
}
func Fn15538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aE, C, d, o, Y, bx, by, bz, s, bA, D, bB, bC, bD, Z, bE int32
	var bF, bG, bH, aa, bI, ab, e, bJ, bK, E, aF, aG, bL, bM, aH, p int32
	var ac, bN, g, c, k, aI, aJ, ad, bO, ae, bP, aK, aL, aM, aN, af int32
	var h, aO, bQ, F, G, w, bR, aP, aQ, aR, aS, H, I, J, aT, aU int32
	var aV, bS, aW, aX, bT, aY, bU, t, l, f, aZ, u, K, bV, bW, bX int32
	var bY, bZ, a0, ag, a1, ah, a2, L, ai, b0, aj, ak, al, a3, a4, a5 int32
	var am, a6, an, a7, ao, b1, b2, b3, b4, q, r, a8, b5, b6, b7, b8 int32
	var ap, b9, aq, v, x, y, ca, cb, cc, a9, N, O, ba, ar, bb, bc int32
	var as, at, au, P, bd, av, aw, be, cd, ce, Q, R, S, T, n, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ax, ay, az int32
	var z int32
	var U, bf, bg, bh, bi, aA, aB, bj, bk, bl, bm, bn, bo, bp, bq, V int64
	var br, ct, cu, W, aC, i, j, aD, bs, A, B, bt, bu, X, bv, bw int64
	_, _ = cn, cp
	aE = 0
	C = m.G0
	d = C + -64
	m.G0 = d
	m.StepsLeft = b - 1
	o = Fn17670(m, l1)
	a = m.M
	b = m.StepsLeft
	U = base.I64_extend_i32_u(o)
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Y&64 == aE {
		goto w
	}
	if uint32(o) < 5 {
		goto d
	}
x:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if by^1701603686|(bz^58) != 0 {
		goto d
	}
	bf = U & 3
	bg = U + 8
	if uint32(o-1) < 3 {
		goto y
	}
	s = l1
	bh = bg
	bi = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	D = 38
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aA = base.I64_extend_i32_u(base.B2i32(bA == D)) + (base.I64_extend_i32_u(base.B2i32(bB == D)) + (base.I64_extend_i32_u(base.B2i32(bC == D)) + (bh + base.I64_extend_i32_u(base.B2i32(bD == D)))))
	aB = bi + 4
	if U&4294967292 != aB {
		s = s + 4
		bh = aA
		bi = aB
		goto z
	}
	if bf == 0 {
		bp = aA
		goto A
	}
	bj = aA
	bk = aB
B:
	Z = l1 + base.I32_wrap_i64(bk)
	bl = bj
	bm = bf
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bn = bl + base.I64_extend_i32_u(base.B2i32(bE == 38))
	bo = bm - 1
	if bo != 0 {
		Z = Z + 1
		bl = bn
		bm = bo
		goto C
	}
	bp = bn
A:
	bF = *(*int32)(unsafe.Add(a, _consts[185]))
	if bF != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	bG = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto o
	}
	z = 7
e:
	m.G0 = d - -64
	m.StepsLeft = b
	return z
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ay
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	z = ax
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = T
	n = R - 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	if cf != 0 {
		goto i
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if cg != 0 {
		goto i
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if ch != 0 {
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ci == 0 {
		goto E
	}
i:
	n = n - 1
	goto D
j:
	ca = *(*int32)(unsafe.Add(a, _consts[185]))
	if ca == 0 {
		goto F
	}
G:
	a9 = 0
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if base.B2i32(v == a9)|base.B2i32(N == a9) != 0 {
		goto H
	}
	O = N
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if base.B2i32(ar == 0)|base.B2i32(ar != bb) != 0 {
		av = ar
		aw = bb
		goto p
	}
	bc = 1
	as = v + bc
	at = ba + bc
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if P == 0 {
		av = P
		aw = au
		goto p
	}
	bd = 1
	if P == au {
		as = as + bd
		at = at + bd
		goto J
	}
	av = P
	aw = au
p:
	if av-aw == 0 {
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if be != 0 {
		O = be
		goto I
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
M:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	m.StepsLeft = b - 1
	cd = Fn15352(m, 8509524, C+-48)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Q = 1
	R = x
	S = y
	T = cd
	goto f
d:
	b6 = *(*int32)(unsafe.Add(a, _consts[185]))
	if b6 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	b7 = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		goto q
	}
	z = 7
	goto e
w:
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[187])))
	if bx == 0 {
		goto d
	}
	if 4 < uint32(o) {
		goto x
	}
	goto d
y:
	bj = bg
	bk = 0
	goto B
o:
	m.StepsLeft = b - 1
	aa = Fn15333(m, bp)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aa == 0 {
		goto N
	}
	ab = Y | 64
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	e = aa + 4
	bq = 5
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bJ != 47 {
		W = bq
		goto k
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if bK != 47 {
		W = bq
		goto k
	}
	E = 0
	V = 7
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7+E))))
	aG = 0
	if base.B2i32(aF == aG)|base.B2i32(aF == 47) == aG {
		goto P
	}
	br = V - 7
	if 9 < uint64(br) {
		goto l
	}
	switch base.I32_wrap_i64(br) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto l
	case 8:
		goto Q
	default:
		W = V
	}
k:
	aH = aE
	aC = W
	i = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = base.I32_wrap_i64(i)
	ac = e + p
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+base.I32_wrap_i64(aC)))))
	g = bN
	c = aH
	j = aC
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = g & 255
	if base.B2i32(k == 0)|base.B2i32(k == 35) != 0 {
		goto S
	}
	aI = base.I32_wrap_i64(j)
	aJ = l1 + aI
	aD = j + 1
	if k != 37 {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+base.I32_wrap_i64(aD)))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[179]))))
	if bO&8 == 0 {
		goto m
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+2))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[179]))))
	if bP&8 == 0 {
		goto m
	}
	bs = j + 3
	aK = 1
	aL = 7
	aM = 9
	aN = (int32(uint32(base.I32_extend8_s(ae<<(uint(aK)%32)))>>(uint(aL)%32))&aM+ae)&15 | (int32(uint32(base.I32_extend8_s(ad<<(uint(aK)%32)))>>(uint(aL)%32))&aM+ad)<<4
	if aN&255 != 0 {
		aT = p
		aU = aN
		aV = c
		bv = i
		bw = bs
		goto r
	}
	af = l1 + 3 + aI
	A = bs
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aO = 0
	if base.B2i32(h == aO)|base.B2i32(h == 35)|base.B2i32(c == aO)&base.B2i32(h == 63) != 0 {
		g = h
		j = A
		goto b
	}
	if c == 1 {
		goto U
	}
	if c != 2 {
		goto s
	}
	if h == 38 {
		g = h
		j = A
		goto b
	}
s:
	af = af + 1
	A = A + 1
	goto T
a:
	m.StepsLeft = b
	return 0
N:
	z = 7
	goto e
P:
	E = E + 1
	V = V + 1
	goto O
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 7
	m.StepsLeft = b - 1
	bL = Fn15352(m, 8501597, d)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Q = 1
	R = e
	S = ab
	T = bL
	goto f
Q:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+7))
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	if base.B2i32(ct^8317981851476258668|(cu^116) == 0) == 0 {
		goto l
	}
	W = 16
	goto k
S:
	if c == 1 {
		goto V
	}
	aW = p
W:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(aW+e))) = aX
	m.StepsLeft = b - 1
	bT = Fn17670(m, e)
	a = m.M
	b = m.StepsLeft
	aY = bT + e + 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if bU == aX {
		v = l0
		x = e
		y = ab
		goto j
	}
	t = l0
	l = aY
	f = ab
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aZ = Fn17670(m, l)
	a = m.M
	b = m.StepsLeft
	u = l + aZ + 1
	m.StepsLeft = b - 1
	K = Fn17670(m, u)
	a = m.M
	b = m.StepsLeft
	switch aZ - 3 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		q = t
		r = f
	}
c:
	a8 = u + K + 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if b5 != 0 {
		t = q
		l = a8
		f = r
		goto X
	}
	v = q
	x = e
	y = r
	goto j
r:
	*(*uint8)(unsafe.Add(a, uint32(aT+e))) = uint8(aU)
	aH = aV
	aC = bw
	i = bv + 1
	goto R
g:
	aT = H
	aU = I
	aV = J
	bv = X
	bw = aD
	goto r
t:
	H = aR
	I = aS
	J = 1
	X = bu
	goto g
ab:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aQ)
	bt = i + 1
	aR = base.I32_wrap_i64(bt)
	aS = aQ
	bu = bt
	goto t
ac:
	aP = 0
	if base.B2i32(base.B2i32(c == aP)&base.B2i32(k == 63) == aP)&(base.B2i32(c != 2)|base.B2i32(k != 38)) != 0 {
		H = p
		I = g
		J = c
		X = i
		goto g
	}
	H = p
	I = 0
	J = 1
	X = i
	goto g
ad:
	if k == 38 {
		goto ab
	}
	H = p
	I = 0
	J = 2
	X = i
	goto g
m:
	if c != 1 {
		goto ac
	}
	if base.B2i32(k != 61)&base.B2i32(k != 38) != 0 {
		aR = p
		aS = g
		bu = i
		goto t
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ac-1))))
	if bQ == 0 {
		goto ae
	}
	goto ad
U:
	if base.B2i32(h == 38)|base.B2i32(h == 61) != 0 {
		g = h
		j = A
		goto b
	}
	goto s
ae:
	F = aJ
	B = aD
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(F+G))))
	if w == 0 {
		goto ag
	}
	if w == 35 {
		goto ah
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bR == 38 {
		goto ai
	}
	F = F + 1
	B = B + 1
	goto af
ag:
	g = w
	c = G
	j = B
	goto b
ah:
	g = w
	c = G
	j = B
	goto b
ai:
	g = w
	c = G
	j = B
	goto b
V:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bS)
	aW = base.I32_wrap_i64(i) + 1
	goto W
aj:
	if a0 < ao&-129 {
		goto ak
	}
	q = t
	r = ao | f&a1
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ag
	m.StepsLeft = b - 1
	b1 = Fn15352(m, 8511167, C+-32)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Q = 1
	R = e
	S = f
	T = b1
	goto f
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a2 == 0 {
		goto n
	}
	L = ah + 4
	ai = a2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	b0 = Fn17670(m, ai)
	a = m.M
	b = m.StepsLeft
	if b0 == K {
		goto am
	}
an:
	a7 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if a7 != 0 {
		L = L + 8
		ai = a7
		goto al
	}
	goto n
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bZ != 1701080941 {
		q = t
		r = f
		goto c
	}
	a0 = f & 135
	ag = 8469767
	a1 = -136
	ah = 12138224
	goto u
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if bX^1751343459|(bY^101) != 0 {
		q = t
		r = f
		goto c
	}
	a0 = 393216
	ag = 8679859
	a1 = -393217
	ah = 12138192
	goto u
Y:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if bV^26230|(bW^115) != 0 {
		q = t
		r = f
		goto c
	}
	q = u
	r = f
	goto c
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if ao != 0 {
		goto aj
	}
	goto n
am:
	aj = 0
	if K == aj {
		an = aj
		goto v
	}
	ak = u
	al = ai
	a3 = K
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a4 == a5 {
		goto aq
	}
	an = a4 - a5
v:
	if an == 0 {
		goto ao
	}
	goto an
aq:
	am = 1
	a6 = a3 - am
	if a6 != 0 {
		ak = ak + am
		al = al + am
		a3 = a6
		goto ap
	}
	an = aj
	goto v
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ag
	m.StepsLeft = b - 1
	b3 = Fn15352(m, 8511335, C+-16)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Q = 3
	R = e
	S = f
	T = b3
	goto f
q:
	m.StepsLeft = b - 1
	ap = Fn15333(m, U+8)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if ap == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = ap + 4
	if o != 0 {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(o+aq))) = 0
	v = l0
	x = aq
	y = Y & -65
	goto j
ar:
	z = 7
	goto e
as:
	base.MemoryCopy(m, aq, l1, o)
	goto at
H:
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	if N != 0 {
		ax = 0
		ay = x
		az = y
		goto h
	}
	goto M
F:
	m.StepsLeft = b - 1
	cb = Fn15332(m)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto L
	}
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	ax = 0
	ay = x
	az = y
	goto h
E:
	cj = *(*int32)(unsafe.Add(a, _consts[180]))
	if cj != 0 {
		goto au
	}
av:
	cr = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[cr].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ax = Q
	ay = 0
	az = S
	goto h
au:
	ck = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = 13453036
	co = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = co - cl
	cp = 13453072
	cq = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = cq - 1
	goto av
}
func Fn15979(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, az, b, s, aA, d, t, aB, P, z, A, e, Q, R, aC, S int32
	var T, aD, U, V, W, h, aE, aF, aG, aH, aI, B, u, aJ, X, aK int32
	var aL, aM, v, C, Y, Z, aa, w, ab, ac, ad, D, aN, aO, aP, aQ int32
	var l, ae, aR, af, aS, ag, ah, aT, k, ai, aU, aV, aj, E, x, F int32
	var ak, G, aW, aX, aY, aZ, n, al, H, a0, a1, a2, a3, o, am, an int32
	var ao, I, a4, a5, a6, ap, J, a7, a8, a9, ba, y, f, i, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, aq, bw, p, bx, ar, as, by, bz, bA, bB, q, at, bC int32
	var bD, bE, bF, au, K, bG, bH, bI, bJ, bK, L, av, N, bL, bM, bN int32
	var bO, r, aw, g, j, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ax, ca, ay, cb int32
	_, _, _, _, _, _, _, _, _, _ = aO, aX, a1, a8, bo, bq, bz, bM, b2, b4
	O = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if az <= O {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = l0 + 132
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	d = aA
	t = O
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aB != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(P)+20))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if A < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = base.B2i32(e != 1)
	if Q == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e <= U {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = W + e
	h = W + 1
e:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aE != 0 {
		goto k
	}
	B = 0
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ <= u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = aM + u*20
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(v))) = 35
	C = u
n:
	Y = 0
	Z = base.B2i32(e <= Y)
	if Z == Y {
		goto o
	}
p:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	if aR == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if af == 0 {
		goto q
	}
	ah = af - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ah)
	aT = *(*int32)(unsafe.Add(a, uint32(s+ah&255<<2)))
	k = aT
r:
	ai = 0
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aU == ai {
		goto s
	}
	aj = ai
t:
	if Z == 0 {
		goto u
	}
v:
	if k == 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(I) {
		goto f
	}
	a4 = I + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(s+I<<2))) = k
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = a5 + (a6 + t)
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a7 <= J {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	y = ba + J*20
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(y))) = 166
x:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(i)+83)))
	if bb != 0 {
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aq = bu + bv*20
	*(*int32)(unsafe.Add(a, uint32(aq-4))) = f
	bw = 248
	*(*uint8)(unsafe.Add(a, uint32(aq-19))) = uint8(bw)
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < p {
		goto z
	}
A:
	ar = C + 1
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	by = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if by <= p {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = bB + p*20
	at = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(q))) = 39
C:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+83)))
	if bE != 0 {
		goto D
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	au = bF + C*20
E:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bC
	if Q == 0 {
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e <= bH {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
b:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if z != 0 {
		goto G
	}
	L = 0
H:
	av = bJ + (bI + t)
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL <= N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N + 1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = bO + N*20
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(r))) = 169
J:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if bP != 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ax = b8 + b9*20
	*(*int32)(unsafe.Add(a, uint32(ax-4))) = g
	ca = 248
	*(*uint8)(unsafe.Add(a, uint32(ax-19))) = uint8(ca)
d:
	ay = t + 1
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ay < cb {
		d = d + 24
		t = ay
		goto h
	}
g:
	m.StepsLeft = c
	return
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if R != 0 {
		T = R - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(T)
		aD = *(*int32)(unsafe.Add(a, uint32(s+T&255<<2)))
		h = aD
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	S = aC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = S
	h = S
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U - e
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V + e
	h = V
	goto e
k:
	aF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	B = aH + base.B2i32(aI == 0)
	goto l
m:
	X = 0
	m.StepsLeft = c - 1
	aK = Fn15499(m, b, 35, A, X, X)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL == 0 {
		C = aK
		goto n
	}
a:
	m.StepsLeft = c
	return
o:
	aa = 1
	w = e
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = w + (h - aa)
	ac = w + (B - aa)
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN <= D {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = aQ + D*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l))) = 95
N:
	ae = w - 1
	if 0 < ae {
		w = ae
		goto L
	}
	goto p
M:
	m.StepsLeft = c - 1
	aO = Fn15499(m, b, 95, ad, ac, ab)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto N
q:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ag = aS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ag
	k = ag
	goto r
s:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	aj = base.B2i32(aV == 0)
	goto t
u:
	E = 1
	x = aj + B + e<<(uint(E)%32) - E
	F = e
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aW <= G {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = aZ + G*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(n))) = 95
Q:
	al = F + (h - E)
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a0 <= H {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = a3 + H*20
	am = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o))) = 186
S:
	an = 1
	ao = F - an
	if 0 < ao {
		x = x - an
		F = ao
		goto O
	}
	goto v
P:
	m.StepsLeft = c - 1
	aX = Fn15499(m, b, 95, ak, x, k)
	a = m.M
	c = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = c - 1
	a1 = Fn15499(m, b, 186, k, al, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto S
w:
	m.StepsLeft = c - 1
	a8 = Fn15499(m, b, 166, 0, h, ap)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto x
y:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bc&16 == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+364))
	if uint32(bd) <= uint32(f) {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(be) <= uint32(f) {
		goto U
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+360))
	if !(uint32(f) < uint32(bg)) {
		bh = *(*int32)(unsafe.Add(a, uint32(i)+344))
		*(*int32)(unsafe.Add(a, uint32(f))) = bh
		*(*int32)(unsafe.Add(a, uint32(i)+344)) = f
		goto c
	}
T:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+536))
	if bi != 0 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, _consts[180]))
	if bk != 0 {
		goto W
	}
X:
	bs = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = c - 1
	m.T0[bs].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
U:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	*(*int32)(unsafe.Add(a, uint32(i)+352)) = f
	goto c
V:
	m.StepsLeft = c - 1
	Fn15327(m, i, f)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto c
W:
	bl = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = c - 1
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 13453036
	bp = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = bp - bm
	bq = 13453072
	br = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = br - 1
	goto X
z:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(bx+p*20-18))) = uint16(e)
	goto A
B:
	m.StepsLeft = c - 1
	bz = Fn15499(m, b, 39, as, ar, 0)
	a = m.M
	c = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto C
D:
	au = 13453448
	goto E
F:
	if h == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(K) {
		goto b
	}
	bG = K + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(s+K<<2))) = h
	goto b
G:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	L = bK
	goto H
I:
	m.StepsLeft = c - 1
	bM = Fn15499(m, b, 169, av, L, 0)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto J
K:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bQ&16 == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+364))
	if uint32(bR) <= uint32(g) {
		goto Y
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+356))
	if uint32(bS) <= uint32(g) {
		goto Z
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+360))
	if !(uint32(g) < uint32(bU)) {
		bV = *(*int32)(unsafe.Add(a, uint32(j)+344))
		*(*int32)(unsafe.Add(a, uint32(g))) = bV
		*(*int32)(unsafe.Add(a, uint32(j)+344)) = g
		goto d
	}
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+536))
	if bW != 0 {
		goto aa
	}
	bY = *(*int32)(unsafe.Add(a, _consts[180]))
	if bY != 0 {
		goto ab
	}
ac:
	b6 = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = c - 1
	m.T0[b6].(func(*base.Module, int32))(m, g)
	a = m.M
	c = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto d
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+352))
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	*(*int32)(unsafe.Add(a, uint32(j)+352)) = g
	goto d
aa:
	m.StepsLeft = c - 1
	Fn15327(m, j, g)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto d
ab:
	bZ = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = c - 1
	b0 = m.T0[bZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = 13453036
	b3 = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = b3 - b0
	b4 = 13453072
	b5 = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = b5 - 1
	goto ac
}
func Fn16070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aC, d, aD, c, h, U, aE, aF, V, W, E, aG, aH, aI, aJ int32
	var aK, p, X, aL, aM, t, F, aN, Y, aO, aP, Z, aQ, u, aa, ab int32
	var aR, v, aS, G, aT, aU, aV, w, aW, q, aX, ac, aY, aZ, ad, a0 int32
	var a1, x, ae, y, j, a2, a3, af, a4, ag, H, I, a5, a6, a7, a8 int32
	var z, a9, J, ba, ah, bb, bc, bd, A, ai, aj, B, be, bf, ak, g int32
	var bg, K, bh, bi, bj, bk, bl, bm, al, bn, bo, bp, bq, e, br, bs int32
	var i, bt, bu, bv, L, bw, bx, by, f, bz, am, bA, bB, bC, an, N int32
	var O, P, ao, bD, ap, bE, bF, bG, Q, aq, bH, bI, bJ, bK, C, bL int32
	var bM, bN, bO, ar, bP, bQ, bR, as, at, bS, bT, bU, R, bV, au, bW int32
	var bX, bY, D, av, aw, S, bZ, b0, b1, ax, b2, r, ay, s int32
	var az, aA, k, l, n, o, aB int64
	_, _, _, _, _, _, _ = aH, a6, bb, bn, bS, bW, b0
	T = 0
	aC = m.G0
	d = aC - 96
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aD != 0 {
		s = T
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U&33554432 != 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = aM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U | 33554432
	F = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aN <= F {
		goto l
	}
	Z = F + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Z
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = aQ + F*20
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(u))) = 75
	ab = Z
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ab
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aR&64 != 0 {
		q = T
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aS <= v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = v + 1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	w = aV + v*20
	az = 0
	*(*int64)(unsafe.Add(a, uint32(w)+1)) = az
	aW = 15
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(w)+9)) = az
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	q = v
f:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aX
	if q != 0 {
		goto o
	}
	ac = 8942898
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
	m.StepsLeft = b - 1
	Fn15962(m, l0, 1, 8756234, d+16)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ad = base.B2i32(aZ != 139)
	if ad == 0 {
		goto q
	}
	x = 1
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = ae + x
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aA
	j = ae + 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = j
	if ad == 0 {
		goto s
	}
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(a9)
	J = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ba <= J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = J + 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)+104))
	A = bd + J*20
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(A))) = 72
d:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if aj != 0 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn15347(m, bq, 52)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	L = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	bw = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+34)) = uint16(bw)
	bx = 156
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 276826112
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = L
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f = Fn15347(m, by, 52)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if f == 0 {
		goto w
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(f))) = o
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = o
	am = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = am
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 1
	bA = 65535
	*(*uint16)(unsafe.Add(a, uint32(f)+34)) = uint16(bA)
	bB = 149
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bC & 4194824
	an = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if an <= am {
		P = f
		ao = L
		goto x
	}
	N = f
	O = an + 1
y:
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = O
	P = N
	ao = O
x:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(bD)+140))
	if ao <= ap {
		Q = P
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	m.StepsLeft = b - 1
	Fn15384(m, l0, 8906771, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Q = P
g:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = Q
h:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aq
	m.StepsLeft = b - 1
	bH = Fn15847(m, l0, h, d+40)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = C
	if q != 0 {
		goto A
	}
B:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if bP != 8 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if bQ == 0 {
		goto C
	}
D:
	R = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bV <= R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R + 1
	bY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = bY + R*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = 184
c:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	S = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bZ <= S {
		goto F
	}
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = S + ax
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	r = b2 + S*20
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(r))) = 68
i:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ay
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ay)
	s = C
b:
	m.G0 = d + 96
	m.StepsLeft = b
	return s
k:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aE
	m.StepsLeft = b - 1
	Fn15962(m, l0, 0, 8756255, d+32)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	E = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aG <= E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = E + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	p = aK + E*20
	X = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(p))) = 10
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = aL
	goto b
a:
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	aH = Fn15499(m, c, 10, W, V, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = aJ
	goto b
l:
	Y = 0
	m.StepsLeft = b - 1
	aO = Fn15499(m, c, 75, Y, t, Y)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ab = aO + 1
	goto m
n:
	G = 0
	m.StepsLeft = b - 1
	aT = Fn15499(m, c, 15, G, G, G)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	q = aT
	goto f
o:
	ac = 8986334
	goto p
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	x = a1
	goto r
s:
	a2 = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a3&1 == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if af == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if a4 == 0 {
		goto e
	}
	ag = y + x
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y + 1
	H = ag
H:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = x
	I = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if a5 <= I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = I + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	z = a8 + I*20
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(z))) = 76
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = j
	H = y
	goto H
I:
	m.StepsLeft = b - 1
	a6 = Fn15499(m, c, 76, 0, j, H)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
t:
	ah = 0
	m.StepsLeft = b - 1
	bb = Fn15499(m, c, 72, ah, j, ah)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
u:
	B = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if be&8 != 0 {
		goto J
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn15347(m, ak, 52)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if g != 0 {
		goto L
	}
	al = 0
M:
	m.StepsLeft = b - 1
	bn = Fn15940(m, l0, 10107, B)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = al
	goto h
J:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bf) < 2 {
		goto h
	}
	goto K
L:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(g))) = k
	K = 0
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = k
	bh = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 545261568
	bi = 17308
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bi)
	m.StepsLeft = b - 1
	bj = Fn15918(m, ak, B, K, K)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bl = Fn15838(m, l0, 53, bj, g)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	al = bl
	goto M
j:
	Q = 0
	goto g
w:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn15328(m, bF, e)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto j
v:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn15347(m, bs, 52)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(i))) = l
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = l
	bu = 65535
	*(*uint16)(unsafe.Add(a, uint32(i)+34)) = uint16(bu)
	bv = 149
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bv)
	N = i
	O = 1
	goto y
z:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(bJ)
	bK = 182
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bK)
	s = aq
	goto b
A:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+83)))
	if bN != 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ar = bO + q*20
O:
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bL
	goto B
N:
	ar = 13453448
	goto O
C:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = at
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = aB
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 10121
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = l0
	if as == at {
		goto c
	}
	m.StepsLeft = b - 1
	bS = Fn15485(m, d+68, as)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+88)))
	if bU == 0 {
		goto c
	}
	goto D
E:
	au = 0
	m.StepsLeft = b - 1
	bW = Fn15499(m, c, 184, C, au, au)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto c
F:
	m.StepsLeft = b - 1
	b0 = Fn15499(m, c, 68, aw, av, 1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn16133(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var be, bf, bg, c, aj, ak, al, v, w, am, an, ao, ap, h, x, bh int32
	var bi, d, I, bj, bk, y, bl, aq, z, bm, ar, J, as, A, bn, at int32
	var K, bo, bp, bq, br, bs, bt, bu, au, av, e, L, bv, aw, ax, ay int32
	var bw, az, aA, bx, by, N, bz, bA, bB, O, P, Q, aB, bC, bD, aC int32
	var k, bE, R, S, T, bF, bG, bH, aD, aE, aF, bI, bJ, bK, o, bL int32
	var bM, B, bN, p, aG, aH, l, U, C, bO, bP, j, aI, bQ, V, bR int32
	var aJ, bS, bT, bU, bV, aK, bW, W, X, bX, bY, bZ, D, b0, q, aL int32
	var aM, E, aN, aO, Y, aP, b1, b2, n, i, aQ, r, aR, aS, F, aT int32
	var aU, Z, b3, b4, b5, b6, f, aa, b7, aV, aW, b8, aX, b9, ca, cb int32
	var cc, aY, cd, ce, s, g, ab, cf, aZ, a0, cg, a1, ch, ci, cj, ck int32
	var a2, cl, cm, t, cn, a3, G, co, u, cp, a4, cq, ac, cr, cs, a5 int32
	var a6, ct, cu, ad, cv, ae, cw, af, ag, ah, a7, cx, cy, cz, a8, ai int32
	var cA, H, cB, cC, cD, cE, cF, a9, cG, ba, bb, bc, cH, bd, cI int32
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l0
	aj = be
	ak = bf
	al = bg
	v = l0 + 28
	w = l0 + 72
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = aj&255 - am
	ao = *(*int32)(unsafe.Add(a, uint32(v+an<<2)))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(w+an<<(uint(am)%32)))))
	h = ak
	x = al
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x < bh {
		goto t
	}
u:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bb != 0 {
		h = bb
		x = ba
		goto s
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if !(uint32(cH) <= uint32(bc)) {
		bd = bc + 1
		*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(bd)
		cI = *(*int32)(unsafe.Add(a, uint32(c)))
		aj = bd
		ak = cI
		al = ba
		goto r
	}
v:
	m.StepsLeft = b
	return 0
t:
	bi = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d = bi + x*48
	I = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bj != ao {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bk != ap {
		goto a
	}
	if base.B2i32(ap != -2) == 0 {
		goto x
	}
y:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if 2 <= uint32(bq) {
		goto z
	}
A:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if bt&8 == 0 {
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if 10 < uint32(bu) {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if av == 0 {
		goto b
	}
	e = av
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L&532480 != 0 {
		goto C
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	az = bw
D:
	if L&32|base.B2i32(az&255 != 168) != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	m.StepsLeft = b - 1
	N = Fn15519(m, by, au)
	a = m.M
	b = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	if N == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bA == 10061 {
		goto h
	}
	if aA == 0 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bB
	P = aA
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == aB {
		goto F
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[188]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[188]))))
	if bC != bD {
		goto b
	}
G:
	aC = 1
	O = O + aC
	P = P + aC
	goto E
a:
	a9 = I + 1
	cG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a9 < cG {
		d = d + 48
		I = a9
		goto w
	}
	goto u
x:
	y = 0
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if aq == y {
		J = y
		goto l
	}
	z = aq
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if bm&32 == 0 {
		J = z
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ar != 0 {
		z = ar
		goto H
	}
	J = 0
l:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		K = y
		goto m
	}
	A = as
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	if bn&32 == 0 {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if at != 0 {
		A = at
		goto I
	}
	K = y
m:
	m.StepsLeft = b - 1
	bo = Fn16079(m, 0, J, K, ao)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if bo != 0 {
		goto a
	}
	goto y
J:
	K = A
	goto m
c:
	m.StepsLeft = b
	return 0
z:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	if bs&1 != 0 {
		goto a
	}
	goto A
b:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o&bL == 0 {
		goto a
	}
	if o&256 != 0 {
		ai = o
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM == 0 {
		ai = o
		goto i
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(c)+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(bN)))
	if o&1 != 0 {
		goto K
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	r = Fn15999(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aR != 0 {
		goto L
	}
	if r == 0 {
		goto d
	}
	Z = r
M:
	if Z < 66 {
		goto d
	}
	if Z != 66 {
		goto N
	}
	if B != 66 {
		goto a
	}
d:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if b3 == 177 {
		goto O
	}
	m.StepsLeft = b - 1
	ct = Fn15519(m, p, i)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	ad = ct
P:
	if ad == 0 {
		goto Q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = cv
n:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = ae
	ag = cw
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah == a7 {
		goto S
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[188]))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[188]))))
	if cy != cz {
		goto a
	}
T:
	a8 = 1
	af = af + a8
	ag = ag + a8
	goto R
C:
	if L&524288 != 0 {
		goto U
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 114 {
		az = aw
		goto D
	}
	ax = e + 12
V:
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		e = ay
		goto B
	}
	goto b
U:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = bv + 8
	goto V
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if k == 0 {
		goto W
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	R = w
	S = v
	T = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if bE == bF {
		goto Y
	}
Z:
	aD = T + 1
	if k != aD {
		R = R + 2
		S = S + 4
		T = aD
		goto X
	}
aa:
	aF = 1
	bI = k + aF
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(v+k<<2))) = bJ
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	*(*uint16)(unsafe.Add(a, uint32(w+k<<(uint(aF)%32)))) = uint16(bK)
	goto b
F:
	if Q != 0 {
		goto G
	}
	goto h
o:
	if k != aE {
		goto b
	}
	goto aa
W:
	aE = 0
	goto o
Y:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	if bG == bH {
		aE = T
		goto o
	}
	goto Z
i:
	if ai&130 == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if H == 0 {
		goto f
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cB != 168 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)+28))
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if cC != cD {
		goto f
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(H)+32)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if cE == cF {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I + 1
	m.StepsLeft = b
	return d
K:
	aG = 0
	aH = m.G0
	l = aH + -64
	m.G0 = l
	U = B & 255
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if bO&16 != 0 {
		goto ab
	}
	D = C
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	q = Fn15999(m, b0)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if aL != 0 {
		goto ad
	}
	if q == 0 {
		goto e
	}
	Y = q
ae:
	if Y < 66 {
		goto e
	}
	if Y != 66 {
		goto af
	}
	if U == 66 {
		goto e
	}
	n = 0
g:
	m.G0 = l - -64
	if n != 0 {
		ae = n
		goto n
	}
	goto a
ab:
	bP = 54
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(C)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aI == 176 {
		goto ag
	}
	V = aI
ah:
	if V != 177 {
		goto ai
	}
	aJ = j
aj:
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if bT < 2 {
		W = j
		X = aG
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aK = bV - 1
	bW = *(*int32)(unsafe.Add(a, uint32(bU+aK<<4+8)))
	W = bW
	X = aK
p:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+X<<4+8)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bZ
	D = aH + -52
	goto ac
ag:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	V = bQ
	goto ah
ai:
	if V != 139 {
		W = j
		X = aG
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aJ = bR
	goto aj
e:
	m.StepsLeft = b - 1
	aP = Fn15519(m, p, D)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	if aP == 0 {
		n = 12118896
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	n = b2
	goto g
ad:
	aM = 65
	m.StepsLeft = b - 1
	E = Fn15999(m, aL)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(q < aM)|base.B2i32(E < aM) == 0 {
		goto ak
	}
	if E < 65 {
		goto al
	}
	aO = E
am:
	Y = aO | 64
	goto ae
ak:
	aN = 67
	if base.B2i32(uint32(q) < uint32(aN))&base.B2i32(uint32(E) < uint32(aN))|base.B2i32(66 < base.I32_extend8_s(U)) != 0 {
		goto e
	}
	n = 0
	goto g
al:
	aO = q
	goto am
af:
	if 66 < base.I32_extend8_s(U) {
		goto e
	}
	n = 0
	goto g
L:
	aS = 65
	m.StepsLeft = b - 1
	F = Fn15999(m, aR)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(r < aS)|base.B2i32(F < aS) == 0 {
		goto an
	}
	if F < 65 {
		goto ao
	}
	aU = F
ap:
	Z = aU | 64
	goto M
an:
	aT = 67
	if base.B2i32(uint32(r) < uint32(aT))&base.B2i32(uint32(F) < uint32(aT)) != 0 {
		goto d
	}
	if B <= 66 {
		goto a
	}
	goto d
ao:
	aU = r
	goto ap
N:
	if B <= 66 {
		goto a
	}
	goto d
O:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if b4 == 50 {
		goto aq
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aa == 139 {
		s = f
		goto j
	}
	if aa == 176 {
		goto ar
	}
	aV = aa
as:
	aW = aV & 255
	if aW != 177 {
		goto at
	}
	aX = f
au:
	b9 = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca < 2 {
		s = f
		goto j
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if cb == 139 {
		goto av
	}
	aY = f
aw:
	cd = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	s = ce
j:
	g = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ab == 139 {
		t = g
		goto k
	}
	if ab == 176 {
		goto ax
	}
	aZ = ab
ay:
	a0 = aZ & 255
	if a0 != 177 {
		goto az
	}
	a1 = g
aA:
	ch = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci < 2 {
		t = g
		goto k
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if cj == 139 {
		goto aB
	}
	a2 = g
aC:
	cl = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	t = cm
k:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	a3 = cn & 4
	if a3 != 0 {
		goto aD
	}
	G = s
aE:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if co&2 != 0 {
		goto aF
	}
	if a3 != 0 {
		goto aG
	}
	u = t
aH:
	if u != 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b - 1
	a4 = Fn15520(m, p, G)
	a = m.M
	b = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto c
	}
	if a4 != 0 {
		a5 = a4
		goto aK
	}
	ac = u
q:
	m.StepsLeft = b - 1
	cr = Fn15520(m, p, ac)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto c
	}
	a5 = cr
aK:
	a6 = a5
aL:
	ad = a6
	goto P
aq:
	m.StepsLeft = b - 1
	b5 = Fn15519(m, p, i)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto c
	}
	a6 = b5
	goto aL
ar:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aV = b7
	goto as
at:
	if aW != 139 {
		s = f
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = b8
	goto au
av:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = cc
	goto aw
ax:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aZ = cf
	goto ay
az:
	if a0 != 139 {
		t = g
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = cg
	goto aA
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a2 = ck
	goto aC
aD:
	G = t
	goto aE
aF:
	ac = G
	goto q
aG:
	u = s
	goto aH
aI:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if cp&2 != 0 {
		ac = u
		goto q
	}
	goto aJ
Q:
	ae = 12118896
	goto n
S:
	if ah != 0 {
		goto T
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	ai = cx
	goto i
	goto v
}
func Fn16339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ae, c, af, e, ag, H, w, I, x, y, C, J, ah, ai, aj int32
	var ak, n, al, am, d, an, ao, ap, aq, ar, as, K, at, au, av, aw int32
	var z, L, ax, ay, az, aA, aB, o, s, aC, aD, N, aE, aF, aG, p int32
	var aH, aI, aJ, aK, O, aL, aM, aN, f, g, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, A, a7, a8 int32
	var h, a9, ba, P, Q, bb, bc, bd, be, R, bf, bg, bh, bi, q, t int32
	var S, bj, bk, bl, bm, u, T, U, bn, bo, bp, V, bq, W, br, bs int32
	var bt, X, bu, bv, bw, Y, bx, Z, by, bz, bA, i, bB, bC, aa, bD int32
	var bE, bF, bG, r, v, ab, bH, bI, bJ, bK, D, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, B, bW, bX, j, bY, E, ac, bZ, b0, ad int32
	var b1, b2 int32
	var k, l, b3, b4, b5 int64
	var b6, b7, F float64
	_, _, _, _ = au, aM, aZ, a1
	G = l3
	ae = m.G0
	c = ae + -64
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	e = Fn16334(m, l0, af, base.B2i32(l1 != 1))
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	if 3 <= uint32(l1) {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn16335(m, l0, e)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn15829(m, e)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
k:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn15829(m, e)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15804(m, l0, n, ad)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto k
y:
	H = 1
	w = l2 + 8
	I = H
	x = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(w-4)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(C))%64)&-6148914691236517206 != 0 {
		E = x
		goto i
	}
	J = 514
	if C&J != J {
		goto m
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if ah != 1 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)+8))
	n = ai
B:
	if n != 0 {
		goto C
	}
D:
	m.StepsLeft = b - 1
	Fn15453(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
i:
	ac = I + 2
	if uint32(ac) < uint32(l1-H) {
		w = w + 8
		I = ac
		x = E
		goto A
	}
	goto z
C:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am != 36 {
		goto E
	}
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(an&63)+uint32(_consts[189]))))
	switch aq - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 13453560
J:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bP == 0 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+39)) = uint8(G)
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = bV
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = B
	*(*uint16)(unsafe.Add(a, uint32(e)+32)) = uint16(B)
	m.StepsLeft = b - 1
	bW = Fn15793(m, e, B, n+1, B)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	j = bW
j:
	m.StepsLeft = b - 1
	Fn15792(m, c)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if j == -2 {
		goto L
	}
	if 4294967290 < uint32(j) {
		ad = j
		goto l
	}
	E = j
	goto i
m:
	if C&1 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aj = Fn15340(m, y, 1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = aj
	goto B
E:
	ad = x
	goto l
c:
	m.StepsLeft = b - 1
	Fn15792(m, c)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto d
b:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	if bM == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn15453(m, l0)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto c
F:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if i&2 == 0 {
		goto n
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bB != 1 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = i
	v = bC
e:
	ab = 514
	if r&ab != ab {
		goto o
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bH != 1 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = bI
M:
	if D == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn15807(m, c, 3, base.I64_extend_i32_s(v), D)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
G:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if A&8 != 0 {
		goto N
	}
	if base.B2i32(A&18 == 0)|A&36 != 0 {
		h = A
		goto O
	}
	m.StepsLeft = b - 1
	b7 = Fn15339(m, d)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	F = b7
P:
	if base.F64_ne(F, F) != 0 {
		goto Q
	}
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	h = a8
O:
	if h&2 == 0 {
		goto p
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if a9 != 1 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = h
	t = ba
f:
	S = 514
	if q&S != S {
		goto q
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bj != 1 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = bk
R:
	if u == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if T != 45 {
		goto S
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if bt != 73 {
		goto r
	}
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint64(b5) < uint64(base.I64_extend_i32_u(X)+15) {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = 101
	*(*uint8)(unsafe.Add(a, uint32(bv+X))) = uint8(bw)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y + 7
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = Y + bx
	by = int32(*(*uint16)(unsafe.Add(a, _consts[190])))
	*(*uint16)(unsafe.Add(a, uint32(Z+5))) = uint16(by)
	bz = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(Z+1))) = bz
	goto b
H:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	L = 514
	if z&L != L {
		goto s
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if ax != 1 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = z
	s = ay
t:
	if o&2 == 0 {
		goto u
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if aC != 1 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = aD
g:
	if s == 0 {
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if aH&8 == 0 {
		goto v
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if aI != 74 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	m.StepsLeft = b - 1
	aJ = Fn15803(m, c, l0)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto b
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = O
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aM = Fn15388(m, aL, 8802551, -1, O, -1)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)+364))
	if uint32(aO) <= uint32(f) {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(aP) <= uint32(f) {
		goto U
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+360))
	if uint32(f) < uint32(aR) {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn15792(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
I:
	m.StepsLeft = b - 1
	ar = Fn15789(m, d, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto b
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	au = Fn15388(m, at, 8489126, -1, K, -1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15792(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
s:
	if z&1 != 0 {
		o = z
		s = 0
		goto t
	}
	m.StepsLeft = b - 1
	az = Fn15340(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	o = aB
	s = az
	goto t
u:
	if o&16 != 0 {
		goto V
	}
	if o&1 != 0 {
		p = 0
		goto g
	}
	m.StepsLeft = b - 1
	aF = Fn15446(m, d, 1)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	p = aF
	goto g
V:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o&1024 == 0 {
		p = N
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aE + N
	goto g
v:
	m.StepsLeft = b - 1
	Fn15807(m, c, 10, base.I64_extend_i32_s(p), s)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
w:
	aV = *(*int32)(unsafe.Add(a, _consts[180]))
	if aV != 0 {
		goto W
	}
X:
	a3 = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	m.T0[a3].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto h
x:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+536))
	if aT == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn15327(m, g, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto h
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+352))
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+352)) = f
	goto h
W:
	aW = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 13453036
	a0 = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, _consts[183])) = a0 - aX
	a1 = 13453072
	a2 = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = a2 - 1
	goto X
p:
	if h&16 != 0 {
		goto Y
	}
	if h&1 != 0 {
		q = h
		t = 0
		goto f
	}
	m.StepsLeft = b - 1
	bg = Fn15446(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	q = bi
	t = bg
	goto f
Q:
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint64(b3) < uint64(base.I64_extend_i32_u(P)+9) {
		goto Z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(bc+P))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = be + 1
	goto b
N:
	b6 = *(*float64)(unsafe.Add(a, uint32(d)))
	F = b6
	goto P
Z:
	Q = 0
	m.StepsLeft = b - 1
	Fn15814(m, c, Q, 0, Q)
	a = m.M
	b = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
Y:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h&1024 == 0 {
		q = h
		t = R
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	q = h
	t = bf + R
	goto f
q:
	if q&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bl = Fn15340(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	u = bl
	goto R
r:
	m.StepsLeft = b - 1
	Fn15807(m, c, 5, base.I64_extend_i32_s(t), u)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
S:
	if T != 73 {
		goto r
	}
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(uint64(b4) < uint64(base.I64_extend_i32_u(U)+14)) {
		bo = *(*int32)(unsafe.Add(a, uint32(c)))
		bp = 85
		*(*uint8)(unsafe.Add(a, uint32(bo+U))) = uint8(bp)
		V = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 6
		bq = *(*int32)(unsafe.Add(a, uint32(c)))
		W = V + bq
		br = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
		*(*uint8)(unsafe.Add(a, uint32(W+5))) = uint8(br)
		bs = *(*int32)(unsafe.Add(a, _consts[193]))
		*(*int32)(unsafe.Add(a, uint32(W+1))) = bs
		goto b
	}
	m.StepsLeft = b - 1
	Fn15814(m, c, 5, 5, 8848686)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
T:
	m.StepsLeft = b - 1
	Fn15814(m, c, 5, 6, 8848685)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
n:
	if i&16 != 0 {
		goto aa
	}
	if i&1 != 0 {
		r = i
		v = 0
		goto e
	}
	m.StepsLeft = b - 1
	bE = Fn15446(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	r = bG
	v = bE
	goto e
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i&1024 == 0 {
		r = i
		v = aa
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	r = i
	v = bD + aa
	goto e
o:
	if r&1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bJ = Fn15340(m, d, 1)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	D = bJ
	goto M
K:
	switch G - 2 {
	case 0, 2:
		goto ab
	default:
	case 3:
		j = -3
		goto j
	}
	j = 0
	goto j
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn15805(m, e, 0, bQ, bR, bS)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	j = x
	goto j
L:
	E = j
	goto i
}
func Fn17208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = 13435352
	av = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, _consts[195])) = av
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
	G = *(*int32)(unsafe.Add(a, _consts[195]))
	aF = *(*int32)(unsafe.Add(a, _consts[196]))
	if G == aF {
		goto p
	}
	h = G
q:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	aI = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = aI + 16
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
	K = *(*int32)(unsafe.Add(a, _consts[195]))
	aO = *(*int32)(unsafe.Add(a, _consts[196]))
	if K == aO {
		goto t
	}
	j = K
u:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	aR = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = aR + 16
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
	P = *(*int32)(unsafe.Add(a, _consts[195]))
	aX = *(*int32)(unsafe.Add(a, _consts[196]))
	if P == aX {
		goto x
	}
	l = P
y:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	a0 = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = a0 + 16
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
	T = *(*int32)(unsafe.Add(a, _consts[195]))
	a6 = *(*int32)(unsafe.Add(a, _consts[196]))
	if T == a6 {
		goto B
	}
	o = T
C:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	a9 = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = a9 + 16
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
	X = *(*int32)(unsafe.Add(a, _consts[195]))
	bf = *(*int32)(unsafe.Add(a, _consts[196]))
	if X == bf {
		goto F
	}
	q = X
G:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	bi = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bi + 16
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
	ab = *(*int32)(unsafe.Add(a, _consts[195]))
	bo = *(*int32)(unsafe.Add(a, _consts[196]))
	if ab == bo {
		goto J
	}
	s = ab
K:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	br = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = br + 16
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
	af = *(*int32)(unsafe.Add(a, _consts[195]))
	bx = *(*int32)(unsafe.Add(a, _consts[196]))
	if af == bx {
		goto N
	}
	u = af
O:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	bA = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bA + 16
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
	aj = *(*int32)(unsafe.Add(a, _consts[195]))
	bG = *(*int32)(unsafe.Add(a, _consts[196]))
	if aj == bG {
		goto R
	}
	w = aj
S:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	bJ = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bJ + 16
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
	an = *(*int32)(unsafe.Add(a, _consts[195]))
	bP = *(*int32)(unsafe.Add(a, _consts[196]))
	if an == bP {
		goto V
	}
	y = an
W:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	bS = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bS + 16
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
	ar = *(*int32)(unsafe.Add(a, _consts[195]))
	bY = *(*int32)(unsafe.Add(a, _consts[196]))
	if ar == bY {
		goto Z
	}
	A = ar
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	b1 = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = b1 + 16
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
	au = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	ci = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (ci - au) >> 4
	m.StepsLeft = b - 1
	cj = Fn4390(m, l0)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b
	return cj
l:
	C = *(*int32)(unsafe.Add(a, _consts[195]))
	aw = *(*int32)(unsafe.Add(a, _consts[196]))
	if C == aw {
		goto af
	}
	f = C
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	az = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = az + 16
	goto m
af:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		ay = *(*int32)(unsafe.Add(a, _consts[195]))
		f = ay
		goto ag
	}
a:
	m.StepsLeft = b
	return 0
n:
	E = *(*int32)(unsafe.Add(a, _consts[195]))
	aB = *(*int32)(unsafe.Add(a, _consts[196]))
	if E == aB {
		goto ah
	}
	g = E
ai:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	aE = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = aE + 16
	goto o
ah:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[195]))
	g = aD
	goto ai
p:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[195]))
	h = aH
	goto q
r:
	I = *(*int32)(unsafe.Add(a, _consts[195]))
	aK = *(*int32)(unsafe.Add(a, _consts[196]))
	if I == aK {
		goto aj
	}
	i = I
ak:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	aN = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = aN + 16
	goto s
aj:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[195]))
	i = aM
	goto ak
t:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[195]))
	j = aQ
	goto u
v:
	N = *(*int32)(unsafe.Add(a, _consts[195]))
	aT = *(*int32)(unsafe.Add(a, _consts[196]))
	if N == aT {
		goto al
	}
	k = N
am:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	aW = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = aW + 16
	goto w
al:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[195]))
	k = aV
	goto am
x:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[195]))
	l = aZ
	goto y
z:
	R = *(*int32)(unsafe.Add(a, _consts[195]))
	a2 = *(*int32)(unsafe.Add(a, _consts[196]))
	if R == a2 {
		goto an
	}
	n = R
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	a5 = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = a5 + 16
	goto A
an:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[195]))
	n = a4
	goto ao
B:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[195]))
	o = a8
	goto C
D:
	V = *(*int32)(unsafe.Add(a, _consts[195]))
	bb = *(*int32)(unsafe.Add(a, _consts[196]))
	if V == bb {
		goto ap
	}
	p = V
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	be = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = be + 16
	goto E
ap:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[195]))
	p = bd
	goto aq
F:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[195]))
	q = bh
	goto G
H:
	Z = *(*int32)(unsafe.Add(a, _consts[195]))
	bk = *(*int32)(unsafe.Add(a, _consts[196]))
	if Z == bk {
		goto ar
	}
	r = Z
as:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	bn = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bn + 16
	goto I
ar:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, _consts[195]))
	r = bm
	goto as
J:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, _consts[195]))
	s = bq
	goto K
L:
	ad = *(*int32)(unsafe.Add(a, _consts[195]))
	bt = *(*int32)(unsafe.Add(a, _consts[196]))
	if ad == bt {
		goto at
	}
	t = ad
au:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	bw = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bw + 16
	goto M
at:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[195]))
	t = bv
	goto au
N:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[195]))
	u = bz
	goto O
P:
	ah = *(*int32)(unsafe.Add(a, _consts[195]))
	bC = *(*int32)(unsafe.Add(a, _consts[196]))
	if ah == bC {
		goto av
	}
	v = ah
aw:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	bF = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bF + 16
	goto Q
av:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, _consts[195]))
	v = bE
	goto aw
R:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[195]))
	w = bI
	goto S
T:
	al = *(*int32)(unsafe.Add(a, _consts[195]))
	bL = *(*int32)(unsafe.Add(a, _consts[196]))
	if al == bL {
		goto ax
	}
	x = al
ay:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(x))) = ak
	bO = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bO + 16
	goto U
ax:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[195]))
	x = bN
	goto ay
V:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[195]))
	y = bR
	goto W
X:
	ap = *(*int32)(unsafe.Add(a, _consts[195]))
	bU = *(*int32)(unsafe.Add(a, _consts[196]))
	if ap == bU {
		goto az
	}
	z = ap
aA:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	bX = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = bX + 16
	goto Y
az:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[195]))
	z = bW
	goto aA
Z:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[195]))
	A = b0
	goto aa
ab:
	as = *(*int32)(unsafe.Add(a, _consts[195]))
	b3 = *(*int32)(unsafe.Add(a, _consts[196]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = b9 + 16
	goto ac
aB:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[195]))
	d = b5
	goto aC
ad:
	at = *(*int32)(unsafe.Add(a, _consts[195]))
	cb = *(*int32)(unsafe.Add(a, _consts[196]))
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
	ch = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, _consts[195])) = ch + 16
	goto ae
aD:
	m.StepsLeft = b - 1
	Fn4648(m, c)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[195]))
	e = cd
	goto aE
}
func Fn17547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[197])) = 5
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
